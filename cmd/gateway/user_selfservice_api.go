package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// userHasLinkedOAuth reports whether the user has at least one linked OAuth/SSO
// account. Used to decide whether local password changes are permitted: an
// externally-managed identity (OAuth/SSO or LDAP) must not have its password set
// through Privycs.
func (g *Gateway) userHasLinkedOAuth(ctx context.Context, userID string) bool {
	var n int
	err := g.connectionPool.GetDB().QueryRowContext(ctx,
		`SELECT COUNT(*) FROM user_oauth_accounts WHERE user_id = $1`, userID).Scan(&n)
	return err == nil && n > 0
}

// HandleSelfProfile returns the authenticated user's own profile
func (g *Gateway) HandleSelfProfile(w http.ResponseWriter, r *http.Request) {
	claims, ok := GetUserClaims(r)
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	user, err := g.authManager.GetAuthService().GetUserByID(r.Context(), claims.UserID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "User not found", nil)
		return
	}

	// Externally-managed identities (LDAP/AD or OAuth/SSO) must not change a local
	// password through Privycs. The frontend uses passwordChangeAllowed to disable
	// the Change Password card; the change endpoint enforces the same rule.
	oauthLinked := g.userHasLinkedOAuth(r.Context(), claims.UserID)
	passwordChangeAllowed := !user.LDAPSource && !oauthLinked

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"profile": map[string]interface{}{
			"id":                      user.ID,
			"email":                   user.Email,
			"first_name":              user.FirstName,
			"last_name":               user.LastName,
			"role":                    user.Role,
			"created_at":              user.CreatedAt,
			"ldap_source":             user.LDAPSource,
			"oauth_linked":            oauthLinked,
			"password_change_allowed": passwordChangeAllowed,
			"totp_enabled":            user.TOTPEnabled,
			"passkey_enabled":         user.PasskeyEnabled,
			"mfa_enabled":             user.MFAEnabled,
		},
	})
}

// HandleSelfUpdateProfile updates the authenticated user's own profile (name/email only)
func (g *Gateway) HandleSelfUpdateProfile(w http.ResponseWriter, r *http.Request) {
	claims, ok := GetUserClaims(r)
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	var req struct {
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Email     string `json:"email"`

		CurrentPassword string `json:"current_password"` // needed for a new address
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	db := g.connectionPool.GetDB()
	email, err := checkOwnEmail(r.Context(), db, claims.UserID, req.Email, req.CurrentPassword)
	if err == nil {
		err = repository.NewSelfServiceSQL(db).UpdateOwnProfile(r.Context(), req.FirstName, req.LastName, email, claims.UserID)
	}
	if err != nil {
		respondProfileError(w, claims.UserID, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "message": "Profile updated"})
}

// HandleSelfChangePassword changes the authenticated user's password
func (g *Gateway) HandleSelfChangePassword(w http.ResponseWriter, r *http.Request) {
	claims, ok := GetUserClaims(r)
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	var req struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.CurrentPassword == "" || req.NewPassword == "" {
		respondWithError(w, http.StatusBadRequest, "Both current and new password are required", nil)
		return
	}

	if res := NewPasswordValidator().ValidatePassword(req.NewPassword); !res.Valid {
		respondWithError(w, http.StatusBadRequest, (&passwordPolicyError{errs: res.Errors}).Error(), nil)
		return
	}

	// Verify current password
	authService := g.authManager.GetAuthService()
	user, err := authService.GetUserByID(r.Context(), claims.UserID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "User not found", nil)
		return
	}

	// SECURITY: never set a local password for an externally-managed identity.
	// LDAP/AD users authenticate via directory bind and OAuth/SSO users via their
	// provider; their passwords live in the external system, not Privycs. Setting
	// a local password here would create a confusing parallel credential and must
	// be refused regardless of what the client sends.
	if user.LDAPSource || g.userHasLinkedOAuth(r.Context(), claims.UserID) {
		respondWithError(w, http.StatusForbidden,
			"Your password is managed by your identity provider (LDAP/SSO) and cannot be changed here.", nil)
		return
	}

	if err := authService.VerifyPassword(user.PasswordHash, req.CurrentPassword); err != nil {
		// Not 401: the browser takes that for an expired session.
		respondWithError(w, http.StatusBadRequest, "Current password is incorrect", nil)
		return
	}

	// Hash and update new password
	hashedPassword, err := authService.HashPassword(req.NewPassword)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to process password", nil)
		return
	}

	err = repository.NewSelfServiceSQL(g.connectionPool.GetDB()).UpdateOwnPassword(r.Context(), hashedPassword, claims.UserID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update password", nil)
		return
	}
	g.afterPasswordChange(r, claims)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "message": "Password changed. All other sessions have been signed out."})
}

// HandleSelfDevices returns VPN peers/connections owned by the authenticated user
func (g *Gateway) HandleSelfDevices(w http.ResponseWriter, r *http.Request) {
	claims, ok := GetUserClaims(r)
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	devices, err := g.ownDevices(r.Context(), claims.UserID)
	if err != nil {
		logger.Error("Devices of user %s could not be read: %v", claims.UserID, err)
		respondWithError(w, http.StatusInternalServerError, "Your devices could not be loaded", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"devices": devices,
	})
}

func (g *Gateway) ownDevices(ctx context.Context, userID string) ([]map[string]interface{}, error) {
	rows, err := repository.NewSelfServiceSQL(g.connectionPool.GetDB()).ListOwnDevicesRows(ctx, userID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	devices := make([]map[string]interface{}, 0)
	for rows.Next() {
		var id int
		var name, kind, publicKey, address, interfaceName, agentID string
		var obfuscated, connected, hasConfig bool
		var lastSeen sql.NullTime
		if err := rows.Scan(&id, &name, &kind, &obfuscated, &publicKey, &address, &connected, &lastSeen,
			&interfaceName, &agentID, &hasConfig); err != nil {
			return nil, err
		}
		device := map[string]interface{}{
			"id":                  id,
			"name":                name,
			"type":                kind,
			"obfuscation_enabled": obfuscated,
			"address":             address,
			"is_connected":        connected,
			"last_seen":           fromNullTime(lastSeen),
			"interface":           interfaceName,
			"agent":               agentID,
			"has_config":          hasConfig,
		}
		if kind == "wireguard" {
			device["public_key"], device["allowed_ips"] = publicKey, address
		}
		devices = append(devices, device)
	}
	return devices, rows.Err()
}

// HandleSelfDeleteDevice removes a VPN peer/connection owned by the authenticated user
func (g *Gateway) HandleSelfDeleteDevice(w http.ResponseWriter, r *http.Request) {
	claims, ok := GetUserClaims(r)
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	vars := mux.Vars(r)
	deviceID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid device ID", nil)
		return
	}

	deviceType := r.URL.Query().Get("type")
	db := g.connectionPool.GetDB()

	var owner string
	switch deviceType {
	case "wireguard":
		owner, err = repository.NewWireGuardSQL(db).GetPeerUserID(r.Context(), deviceID)
	case "openvpn":
		owner, err = repository.NewOpenVPNSQL(db).GetClientUserID(r.Context(), deviceID)
	case "ipsec":
		owner, err = repository.NewIPSecSQL(db).GetConnectionUserID(r.Context(), deviceID)
	default:
		respondWithError(w, http.StatusBadRequest, "type parameter required (wireguard, openvpn or ipsec)", nil)
		return
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		logger.Error("Owner of %s device %d could not be read: %v", deviceType, deviceID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete device", nil)
		return
	}
	if err != nil || owner != claims.UserID {
		respondWithError(w, http.StatusNotFound, "Device not found or not owned by you", nil)
		return
	}

	// Off the site first, then out of the database: a device that is only
	// deleted here keeps its access.
	ctx := context.WithoutCancel(r.Context())
	switch {
	case deviceType == "wireguard":
		_, err = g.bulkDeletePeer(ctx, db, deviceID)
	case deviceType == "openvpn" && isManagedTwinClone(ctx, db, "openvpn", resolveOVPNClientInterface(ctx, db, deviceID)),
		deviceType == "ipsec" && isManagedTwinClone(ctx, db, "ipsec", resolveIPSecConnInterface(ctx, db, deviceID)):
		err = errors.New("it is a copy of a device on another site, remove that one")
	case deviceType == "openvpn":
		err = g.removeOpenVPNClient(ctx, deviceID)
	default:
		err = g.removeIPSecClient(ctx, deviceID)
	}
	if err != nil {
		logger.Error("User %s could not remove %s device %d: %v", claims.UserID, deviceType, deviceID, err)
		respondWithError(w, http.StatusBadGateway, "The device was not removed: "+err.Error(), nil)
		return
	}
	go g.refreshWebPKINginx()
	if g.authManager != nil && g.authManager.GetAuthService() != nil {
		g.authManager.GetAuthService().LogAuthEvent(ctx, claims.UserID, claims.Email, "device_removed", getClientIP(r), r.UserAgent(), true, "")
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "message": "Device removed"})
}

// HandleSelfSessions returns active sessions for the authenticated user
func (g *Gateway) HandleSelfSessions(w http.ResponseWriter, r *http.Request) {
	claims, ok := GetUserClaims(r)
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	rows, err := repository.NewSelfServiceSQL(g.connectionPool.GetDB()).ListOwnSessionsRows(r.Context(), claims.UserID, sessionTokenFromRequest(r))
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to load sessions", nil)
		return
	}
	defer rows.Close()

	sessions := make([]map[string]interface{}, 0)
	for rows.Next() {
		var id, ipAddress, userAgent string
		var createdAt, lastActivity interface{}
		var current bool
		if err := rows.Scan(&id, &ipAddress, &userAgent, &createdAt, &lastActivity, &current); err != nil {
			logger.Error("Sessions of user %s could not be read: %v", claims.UserID, err)
			respondWithError(w, http.StatusInternalServerError, "Failed to load sessions", nil)
			return
		}
		sessions = append(sessions, map[string]interface{}{
			"id":            id,
			"ip_address":    ipAddress,
			"user_agent":    userAgent,
			"created_at":    createdAt,
			"last_activity": lastActivity,
			"current":       current,
		})
	}
	if err := rows.Err(); err != nil {
		logger.Error("Sessions of user %s could not be read: %v", claims.UserID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to load sessions", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":  true,
		"sessions": sessions,
	})
}

// HandleSelfRevokeSession revokes one of the authenticated user's sessions
func (g *Gateway) HandleSelfRevokeSession(w http.ResponseWriter, r *http.Request) {
	claims, ok := GetUserClaims(r)
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	vars := mux.Vars(r)
	sessionID := vars["id"]

	rows, err := repository.NewSelfServiceSQL(g.connectionPool.GetDB()).RevokeOwnSession(r.Context(), sessionID, claims.UserID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to revoke session", nil)
		return
	}
	if rows == 0 {
		respondWithError(w, http.StatusNotFound, "Session not found", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "message": "Session revoked"})
}

// HandleSelfDeviceConfig returns the WireGuard config for a device owned by the user
func (g *Gateway) HandleSelfDeviceConfig(w http.ResponseWriter, r *http.Request) {
	claims, ok := GetUserClaims(r)
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	vars := mux.Vars(r)
	deviceID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid device ID", nil)
		return
	}

	if r.URL.Query().Get("type") == "openvpn" {
		g.downloadMyOpenVPNConfig(r.Context(), w, r, g.connectionPool.GetDB(), claims.UserID, deviceID)
		return
	}

	ss := repository.NewSelfServiceSQL(g.connectionPool.GetDB())

	// Get peer details (only if owned by this user)
	var peerName, allowedIPs, interfaceName, agentID string
	var privateKeyEnc, presharedKeyEnc, dns, endpoint sql.NullString
	var listenPort sql.NullInt64
	var peerAddress sql.NullString

	err = ss.GetOwnPeerConfigRow(r.Context(), deviceID, claims.UserID).Scan(
		&peerName, &privateKeyEnc, &presharedKeyEnc,
		&allowedIPs, &allowedIPs,
		&interfaceName, &agentID, &dns, &listenPort, &peerAddress,
		&endpoint)
	if err != nil {
		if err == sql.ErrNoRows {
			respondWithError(w, http.StatusNotFound, "Device not found or not owned by you", nil)
		} else {
			logger.Info("[SelfService] Config query failed: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Failed to load config", nil)
		}
		return
	}

	// The ownership check above passed. Build the configuration with the same
	// builder as the admin download: the portal used to assemble its own, with
	// no Address line, the peer's tunnel address as AllowedIPs (so nothing was
	// routed through the tunnel) and the agent's host name as Endpoint.
	cfg, _, cfgErr := g.buildPeerClientConfig(r.Context(), strconv.Itoa(deviceID), r.Host)
	if cfgErr != nil {
		if cfgErr.soft {
			respondWithError(w, http.StatusNotFound, "The private key of this device is not stored here. Ask your administrator for a new configuration.", nil)
		} else {
			cfgErr.respond(w)
		}
		return
	}
	config := renderWireGuardClientConf(cfg, peerName)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"config":  config,
		"name":    peerName,
	})
}

// HandleSelfActivity returns the authenticated user's own recent account
// activity (sign-ins, password changes and similar), sourced from the auth
// audit log and scoped strictly to the caller's user_id.
func (g *Gateway) HandleSelfActivity(w http.ResponseWriter, r *http.Request) {
	claims, ok := GetUserClaims(r)
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	rows, err := g.connectionPool.GetDB().QueryContext(r.Context(),
		`SELECT action, COALESCE(event_type, ''), COALESCE(host(ip_address), ''), success, created_at::timestamptz
		 FROM auth_audit_log
		 WHERE user_id = $1 AND action <> 'token_refresh'
		 ORDER BY created_at DESC
		 LIMIT 15`, claims.UserID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to load activity", nil)
		return
	}
	defer func() { _ = rows.Close() }()

	activity := make([]map[string]interface{}, 0)
	for rows.Next() {
		var action, eventType, ipAddress string
		var success bool
		var createdAt interface{}
		if err := rows.Scan(&action, &eventType, &ipAddress, &success, &createdAt); err != nil {
			continue
		}
		activity = append(activity, map[string]interface{}{
			"action":     action,
			"event_type": eventType,
			"ip_address": ipAddress,
			"success":    success,
			"created_at": createdAt,
		})
	}
	if err := rows.Err(); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to load activity", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":  true,
		"activity": activity,
	})
}

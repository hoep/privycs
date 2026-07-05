package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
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
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	err := repository.NewSelfServiceSQL(g.connectionPool.GetDB()).UpdateOwnProfile(r.Context(), req.FirstName, req.LastName, req.Email, claims.UserID)
	if err != nil {
		logger.Info("[SelfService] Failed to update profile for %s: %v", claims.UserID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update profile", nil)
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

	if len(req.NewPassword) < 8 {
		respondWithError(w, http.StatusBadRequest, "New password must be at least 8 characters", nil)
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
		respondWithError(w, http.StatusUnauthorized, "Current password is incorrect", nil)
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

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "message": "Password changed successfully"})
}

// HandleSelfDevices returns VPN peers/connections owned by the authenticated user
func (g *Gateway) HandleSelfDevices(w http.ResponseWriter, r *http.Request) {
	claims, ok := GetUserClaims(r)
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	ss := repository.NewSelfServiceSQL(g.connectionPool.GetDB())
	devices := make([]map[string]interface{}, 0)

	// WireGuard peers owned by this user
	rows, err := ss.ListOwnWireGuardDevicesRows(r.Context(), claims.UserID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var id int
			var peerName, publicKey, allowedIPs, interfaceName, agentID string
			var isConnected bool
			var lastHandshake interface{}
			if err := rows.Scan(&id, &peerName, &publicKey, &allowedIPs, &isConnected, &lastHandshake, &interfaceName, &agentID); err != nil {
				continue
			}
			devices = append(devices, map[string]interface{}{
				"id":             id,
				"name":           peerName,
				"type":           "wireguard",
				"public_key":     publicKey,
				"allowed_ips":    allowedIPs,
				"is_connected":   isConnected,
				"last_handshake": lastHandshake,
				"interface":      interfaceName,
				"agent":          agentID,
			})
		}
	}

	// IPSec connections owned by this user
	ipsecRows, err := ss.ListOwnIPSecDevicesRows(r.Context(), claims.UserID)
	if err == nil {
		defer ipsecRows.Close()
		for ipsecRows.Next() {
			var id int
			var connName, interfaceName, agentID string
			var isConnected bool
			var virtualIP interface{}
			if err := ipsecRows.Scan(&id, &connName, &isConnected, &virtualIP, &interfaceName, &agentID); err != nil {
				continue
			}
			devices = append(devices, map[string]interface{}{
				"id":           id,
				"name":         connName,
				"type":         "ipsec",
				"is_connected": isConnected,
				"virtual_ip":   virtualIP,
				"interface":    interfaceName,
				"agent":        agentID,
			})
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"devices": devices,
	})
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

	switch deviceType {
	case "wireguard":
		result, err := repository.NewWireGuardSQL(db).DeletePeerByOwner(r.Context(), deviceID, claims.UserID)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to delete device", nil)
			return
		}
		rows, _ := result.RowsAffected()
		if rows == 0 {
			respondWithError(w, http.StatusNotFound, "Device not found or not owned by you", nil)
			return
		}
	case "ipsec":
		result, err := repository.NewIPSecSQL(db).DeleteConnectionByOwner(r.Context(), deviceID, claims.UserID)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to delete device", nil)
			return
		}
		rows, _ := result.RowsAffected()
		if rows == 0 {
			respondWithError(w, http.StatusNotFound, "Device not found or not owned by you", nil)
			return
		}
	default:
		respondWithError(w, http.StatusBadRequest, "type parameter required (wireguard or ipsec)", nil)
		return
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

	rows, err := repository.NewSelfServiceSQL(g.connectionPool.GetDB()).ListOwnSessionsRows(r.Context(), claims.UserID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to load sessions", nil)
		return
	}
	defer rows.Close()

	sessions := make([]map[string]interface{}, 0)
	for rows.Next() {
		var id, ipAddress, userAgent string
		var createdAt, lastActivity interface{}
		if err := rows.Scan(&id, &ipAddress, &userAgent, &createdAt, &lastActivity); err != nil {
			continue
		}
		sessions = append(sessions, map[string]interface{}{
			"id":            id,
			"ip_address":    ipAddress,
			"user_agent":    userAgent,
			"created_at":    createdAt,
			"last_activity": lastActivity,
		})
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

	// Decrypt the private key with the TOLERANT accessor. Shielded / digital-twin
	// clones are sealed with the clone's own agent key (the cross-agent clone
	// path), which the master-only decryptKey() cannot open — it fails with
	// "cipher: message authentication failed". decryptKeyMaterial tries the
	// master-key AND agent-key envelopes (and passes legacy plaintext through),
	// so an overlay/shielded device's config downloads like any other.
	privateKey := ""
	if privateKeyEnc.Valid && privateKeyEnc.String != "" {
		privateKey = g.decryptKeyMaterial(agentID, privateKeyEnc.String)
	}

	if privateKey == "" {
		respondWithError(w, http.StatusNotFound, "Config not available (no private key stored)", nil)
		return
	}

	// Build WireGuard config
	config := fmt.Sprintf("[Interface]\n# %s\nPrivateKey = %s\n", peerName, privateKey)
	if dns.Valid && dns.String != "" {
		config += fmt.Sprintf("DNS = %s\n", dns.String)
	}

	config += fmt.Sprintf("\n[Peer]\n# %s\n", interfaceName)
	// Get server public key
	var serverPubKey string
	if err := ss.GetServerPublicKeyRow(r.Context(), interfaceName, agentID).Scan(&serverPubKey); err == nil {
		config += fmt.Sprintf("PublicKey = %s\n", serverPubKey)
	}
	// Add preshared key if available
	if presharedKeyEnc.Valid && presharedKeyEnc.String != "" {
		// Same tolerant accessor as the private key: an overlay/twin clone's PSK
		// is agent-key sealed, so a master-only decrypt would silently drop it
		// and hand the client a PSK-less config that cannot handshake.
		if psk := g.decryptKeyMaterial(agentID, presharedKeyEnc.String); psk != "" {
			config += fmt.Sprintf("PresharedKey = %s\n", psk)
		}
	}
	config += fmt.Sprintf("AllowedIPs = %s\n", allowedIPs)
	if endpoint.Valid && endpoint.String != "" {
		port := 51820
		if listenPort.Valid {
			port = int(listenPort.Int64)
		}
		config += fmt.Sprintf("Endpoint = %s:%d\n", endpoint.String, port)
	}
	config += "PersistentKeepalive = 25\n"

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
		`SELECT action, COALESCE(event_type, ''), COALESCE(ip_address::text, ''), success, created_at
		 FROM auth_audit_log
		 WHERE user_id = $1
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

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":  true,
		"activity": activity,
	})
}

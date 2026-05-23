package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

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

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"profile": map[string]interface{}{
			"id":         user.ID,
			"email":      user.Email,
			"first_name": user.FirstName,
			"last_name":  user.LastName,
			"role":       user.Role,
			"created_at": user.CreatedAt,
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

	db := g.connectionPool.GetDB()
	_, err := db.ExecContext(r.Context(), `UPDATE users SET first_name = COALESCE(NULLIF($1, ''), first_name),
		last_name = COALESCE(NULLIF($2, ''), last_name),
		email = COALESCE(NULLIF($3, ''), email),
		updated_at = CURRENT_TIMESTAMP WHERE id = $4`,
		req.FirstName, req.LastName, req.Email, claims.UserID)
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

	db := g.connectionPool.GetDB()
	_, err = db.ExecContext(r.Context(), `UPDATE users SET password_hash = $1, password_changed_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = $2`,
		hashedPassword, claims.UserID)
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

	db := g.connectionPool.GetDB()
	devices := make([]map[string]interface{}, 0)

	// WireGuard peers owned by this user
	rows, err := db.QueryContext(r.Context(), `
		SELECT wp.id, wp.peer_name, wp.public_key, wp.allowed_ips, wp.is_connected,
			wp.last_handshake, wi.interface_name, wi.agent_id
		FROM wireguard_peers wp
		JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
		WHERE wp.user_id = $1
		ORDER BY wp.peer_name`, claims.UserID)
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
	ipsecRows, err := db.QueryContext(r.Context(), `
		SELECT ic.id, ic.connection_name, ic.is_connected, ic.virtual_ip,
			ii.interface_name, ii.agent_id
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ic.user_id = $1
		ORDER BY ic.connection_name`, claims.UserID)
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
		result, err := db.ExecContext(r.Context(), `DELETE FROM wireguard_peers WHERE id = $1 AND user_id = $2`, deviceID, claims.UserID)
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
		result, err := db.ExecContext(r.Context(), `DELETE FROM ipsec_connections WHERE id = $1 AND user_id = $2`, deviceID, claims.UserID)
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

	db := g.connectionPool.GetDB()
	rows, err := db.QueryContext(r.Context(), `
		SELECT id, ip_address, user_agent, created_at, last_activity
		FROM user_sessions
		WHERE user_id = $1 AND revoked = false
		ORDER BY last_activity DESC`, claims.UserID)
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

	db := g.connectionPool.GetDB()
	result, err := db.ExecContext(r.Context(), `UPDATE user_sessions SET revoked = true, revoked_at = CURRENT_TIMESTAMP
		WHERE (id::text = $1 OR session_token = $1) AND user_id = $2`, sessionID, claims.UserID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to revoke session", nil)
		return
	}
	rows, _ := result.RowsAffected()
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

	db := g.connectionPool.GetDB()

	// Get peer details (only if owned by this user)
	var peerName, allowedIPs, interfaceName, agentID string
	var privateKeyEnc, presharedKeyEnc, dns, endpoint sql.NullString
	var listenPort sql.NullInt64
	var peerAddress sql.NullString

	err = db.QueryRowContext(r.Context(), `
		SELECT wp.peer_name, wp.private_key_encrypted, wp.preshared_key_encrypted,
			wp.allowed_ips, wp.allowed_ips,
			wi.interface_name, wi.agent_id, wi.dns, wi.listen_port, wi.address,
			(SELECT ac.agent_hostname FROM agent_configurations ac WHERE ac.agent_id = wi.agent_id LIMIT 1)
		FROM wireguard_peers wp
		JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
		WHERE wp.id = $1 AND wp.user_id = $2`, deviceID, claims.UserID).Scan(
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

	// Decrypt private key
	privateKey := ""
	if privateKeyEnc.Valid && privateKeyEnc.String != "" && g.agentKeyManager != nil {
		decrypted, decErr := g.agentKeyManager.decryptKey(privateKeyEnc.String)
		if decErr != nil {
			logger.Info("[SelfService] Failed to decrypt private key for peer %d: %v", deviceID, decErr)
			respondWithError(w, http.StatusInternalServerError, "Config not available (key encrypted)", nil)
			return
		}
		privateKey = decrypted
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
	if err := db.QueryRowContext(r.Context(), `SELECT public_key FROM wireguard_interfaces WHERE interface_name = $1 AND agent_id = $2`,
		interfaceName, agentID).Scan(&serverPubKey); err == nil {
		config += fmt.Sprintf("PublicKey = %s\n", serverPubKey)
	}
	// Add preshared key if available
	if presharedKeyEnc.Valid && presharedKeyEnc.String != "" && g.agentKeyManager != nil {
		if psk, pskErr := g.agentKeyManager.decryptKey(presharedKeyEnc.String); pskErr == nil && psk != "" {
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

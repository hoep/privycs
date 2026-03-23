package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

// HandleSelfProfile returns the authenticated user's own profile
func (g *Gateway) HandleSelfProfile(w http.ResponseWriter, r *http.Request) {
	claims, ok := GetUserClaims(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	user, err := g.authManager.GetAuthService().GetUserByID(claims.UserID)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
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
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req struct {
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Email     string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	db := g.connectionPool.GetDB()
	_, err := db.Exec(`UPDATE users SET first_name = COALESCE(NULLIF($1, ''), first_name),
		last_name = COALESCE(NULLIF($2, ''), last_name),
		email = COALESCE(NULLIF($3, ''), email),
		updated_at = CURRENT_TIMESTAMP WHERE id = $4`,
		req.FirstName, req.LastName, req.Email, claims.UserID)
	if err != nil {
		log.Printf("[SelfService] Failed to update profile for %s: %v", claims.UserID, err)
		http.Error(w, "Failed to update profile", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "message": "Profile updated"})
}

// HandleSelfChangePassword changes the authenticated user's password
func (g *Gateway) HandleSelfChangePassword(w http.ResponseWriter, r *http.Request) {
	claims, ok := GetUserClaims(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.CurrentPassword == "" || req.NewPassword == "" {
		http.Error(w, "Both current and new password are required", http.StatusBadRequest)
		return
	}

	if len(req.NewPassword) < 8 {
		http.Error(w, "New password must be at least 8 characters", http.StatusBadRequest)
		return
	}

	// Verify current password
	authService := g.authManager.GetAuthService()
	user, err := authService.GetUserByID(claims.UserID)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	if err := authService.VerifyPassword(user.PasswordHash, req.CurrentPassword); err != nil {
		http.Error(w, "Current password is incorrect", http.StatusUnauthorized)
		return
	}

	// Hash and update new password
	hashedPassword, err := authService.HashPassword(req.NewPassword)
	if err != nil {
		http.Error(w, "Failed to process password", http.StatusInternalServerError)
		return
	}

	db := g.connectionPool.GetDB()
	_, err = db.Exec(`UPDATE users SET password_hash = $1, password_changed_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = $2`,
		hashedPassword, claims.UserID)
	if err != nil {
		http.Error(w, "Failed to update password", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "message": "Password changed successfully"})
}

// HandleSelfDevices returns VPN peers/connections owned by the authenticated user
func (g *Gateway) HandleSelfDevices(w http.ResponseWriter, r *http.Request) {
	claims, ok := GetUserClaims(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	db := g.connectionPool.GetDB()
	devices := make([]map[string]interface{}, 0)

	// WireGuard peers owned by this user
	rows, err := db.Query(`
		SELECT wp.id, wp.peer_name, wp.public_key, wp.allowed_ips, wp.is_connected,
			wp.last_handshake, wi.interface_name, wi.agent_id
		FROM wireguard_peers wp
		JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
		WHERE wp.owner_user_id = $1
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
	ipsecRows, err := db.Query(`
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
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"devices": devices,
	})
}

// HandleSelfDeleteDevice removes a VPN peer/connection owned by the authenticated user
func (g *Gateway) HandleSelfDeleteDevice(w http.ResponseWriter, r *http.Request) {
	claims, ok := GetUserClaims(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	deviceID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid device ID", http.StatusBadRequest)
		return
	}

	deviceType := r.URL.Query().Get("type")
	db := g.connectionPool.GetDB()

	switch deviceType {
	case "wireguard":
		result, err := db.Exec(`DELETE FROM wireguard_peers WHERE id = $1 AND owner_user_id = $2`, deviceID, claims.UserID)
		if err != nil {
			http.Error(w, "Failed to delete device", http.StatusInternalServerError)
			return
		}
		rows, _ := result.RowsAffected()
		if rows == 0 {
			http.Error(w, "Device not found or not owned by you", http.StatusNotFound)
			return
		}
	case "ipsec":
		result, err := db.Exec(`DELETE FROM ipsec_connections WHERE id = $1 AND user_id = $2`, deviceID, claims.UserID)
		if err != nil {
			http.Error(w, "Failed to delete device", http.StatusInternalServerError)
			return
		}
		rows, _ := result.RowsAffected()
		if rows == 0 {
			http.Error(w, "Device not found or not owned by you", http.StatusNotFound)
			return
		}
	default:
		http.Error(w, "type parameter required (wireguard or ipsec)", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "message": "Device removed"})
}

// HandleSelfSessions returns active sessions for the authenticated user
func (g *Gateway) HandleSelfSessions(w http.ResponseWriter, r *http.Request) {
	claims, ok := GetUserClaims(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	db := g.connectionPool.GetDB()
	rows, err := db.Query(`
		SELECT id, ip_address, user_agent, created_at, last_activity
		FROM user_sessions
		WHERE user_id = $1 AND revoked = false
		ORDER BY last_activity DESC`, claims.UserID)
	if err != nil {
		http.Error(w, "Failed to load sessions", http.StatusInternalServerError)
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
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":  true,
		"sessions": sessions,
	})
}

// HandleSelfRevokeSession revokes one of the authenticated user's sessions
func (g *Gateway) HandleSelfRevokeSession(w http.ResponseWriter, r *http.Request) {
	claims, ok := GetUserClaims(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	sessionID := vars["id"]

	db := g.connectionPool.GetDB()
	result, err := db.Exec(`UPDATE user_sessions SET revoked = true, revoked_at = CURRENT_TIMESTAMP
		WHERE (id::text = $1 OR session_token = $1) AND user_id = $2`, sessionID, claims.UserID)
	if err != nil {
		http.Error(w, "Failed to revoke session", http.StatusInternalServerError)
		return
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		http.Error(w, "Session not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "message": "Session revoked"})
}

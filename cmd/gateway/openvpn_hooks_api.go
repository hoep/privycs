package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

// ============================================================================
// OpenVPN Hooks API Handlers
// ============================================================================

// HandleGetOpenVPNHooks returns all hooks for an interface.
// GET /api/v1/openvpn/interfaces/{interface_id}/hooks
func (g *Gateway) HandleGetOpenVPNHooks(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID, err := strconv.Atoi(vars["interface_id"])
	if err != nil {
		http.Error(w, "Invalid interface ID", http.StatusBadRequest)
		return
	}

	repo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := repo.GetByID(r.Context(), interfaceID)
	if err == sql.ErrNoRows {
		http.Error(w, "Interface not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("ERROR: Failed to get interface %d: %v", interfaceID, err)
		http.Error(w, "Failed to retrieve interface", http.StatusInternalServerError)
		return
	}

	// TODO: Fetch actual hooks from database or agent
	// For now, return empty list
	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"interface_id": iface.ID,
		"hooks":        []interface{}{},
	})
}

// HandleUpdateOpenVPNHook updates a hook for an interface.
// PUT /api/v1/openvpn/interfaces/{interface_id}/hooks/{hook_type}
func (g *Gateway) HandleUpdateOpenVPNHook(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID, err := strconv.Atoi(vars["interface_id"])
	if err != nil {
		http.Error(w, "Invalid interface ID", http.StatusBadRequest)
		return
	}

	hookType := vars["hook_type"]
	validHooks := map[string]bool{
		"client-connect":    true,
		"client-disconnect": true,
		"learn-address":     true,
		"auth-user-pass":    true,
	}

	if !validHooks[hookType] {
		http.Error(w, "Invalid hook type", http.StatusBadRequest)
		return
	}

	var req struct {
		Enabled bool   `json:"enabled"`
		Script  string `json:"script,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	repo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := repo.GetByID(r.Context(), interfaceID)
	if err == sql.ErrNoRows {
		http.Error(w, "Interface not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("ERROR: Failed to get interface %d: %v", interfaceID, err)
		http.Error(w, "Failed to retrieve interface", http.StatusInternalServerError)
		return
	}

	// TODO: Update hook configuration in database and notify agent
	// For now, return success
	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":      true,
		"message":      "Hook configuration updated",
		"interface_id": iface.ID,
		"hook_type":    hookType,
		"enabled":      req.Enabled,
	})
}

// HandleOpenVPNAuthHook processes authentication requests from OpenVPN auth-user-pass hook.
// POST /api/v1/openvpn/hooks/auth
func (g *Gateway) HandleOpenVPNAuthHook(w http.ResponseWriter, r *http.Request) {
	var authReq struct {
		InterfaceName string `json:"interface_name"`
		Username      string `json:"username"`
		Password      string `json:"password"`
		ClientIP      string `json:"client_ip"`
		AgentID       string `json:"agent_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&authReq); err != nil {
		log.Printf("ERROR: Invalid auth hook request: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if authReq.InterfaceName == "" || authReq.Username == "" || authReq.Password == "" || authReq.AgentID == "" {
		http.Error(w, "interface_name, username, password, and agent_id are required", http.StatusBadRequest)
		return
	}

	interfaceRepo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := interfaceRepo.GetByName(r.Context(), authReq.AgentID, authReq.InterfaceName)
	if err != nil {
		log.Printf("WARN: OpenVPN interface not found: %s on agent %s", authReq.InterfaceName, authReq.AgentID)
		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, map[string]interface{}{
			"authenticated": false,
			"reason":        "Interface not found",
		})
		return
	}

	if iface.AuthType != "user-pass" && iface.AuthType != "cert-user-pass" {
		log.Printf("WARN: Auth hook called for interface %s but auth type is %s", authReq.InterfaceName, iface.AuthType)
		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, map[string]interface{}{
			"authenticated": false,
			"reason":        "Authentication not enabled for this interface",
		})
		return
	}

	clientRepo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	client, err := clientRepo.GetByName(r.Context(), iface.ID, authReq.Username)
	if err != nil {
		log.Printf("WARN: OpenVPN client not found: %s on interface %d", authReq.Username, iface.ID)
		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, map[string]interface{}{
			"authenticated": false,
			"reason":        "Invalid credentials",
		})
		return
	}

	if client.CertificateRevoked {
		log.Printf("WARN: Authentication attempt for revoked client: %s", authReq.Username)
		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, map[string]interface{}{
			"authenticated": false,
			"reason":        "Certificate revoked",
		})
		return
	}

	// TODO: Implement actual password verification
	// For now, accept any password for demonstration
	authenticated := true

	log.Printf("INFO: OpenVPN auth: user=%s, interface=%s, ip=%s, result=%v",
		authReq.Username, authReq.InterfaceName, authReq.ClientIP, authenticated)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"authenticated": authenticated,
		"client_id":     client.ID,
		"client_name":   client.ClientName,
	})
}

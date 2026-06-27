package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/hoep/privycs/pkg/logger"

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
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}

	repo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := repo.GetByID(r.Context(), interfaceID)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get interface %d: %v", interfaceID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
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
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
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
		respondWithError(w, http.StatusBadRequest, "Invalid hook type", nil)
		return
	}

	var req struct {
		Enabled bool   `json:"enabled"`
		Script  string `json:"script,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	repo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := repo.GetByID(r.Context(), interfaceID)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get interface %d: %v", interfaceID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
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
		logger.Error("Invalid auth hook request: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if authReq.InterfaceName == "" || authReq.Username == "" || authReq.Password == "" || authReq.AgentID == "" {
		respondWithError(w, http.StatusBadRequest, "interface_name, username, password, and agent_id are required", nil)
		return
	}

	interfaceRepo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := interfaceRepo.GetByName(r.Context(), authReq.AgentID, authReq.InterfaceName)
	if err != nil {
		logger.Warning("OpenVPN interface not found: %s on agent %s", authReq.InterfaceName, authReq.AgentID)
		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, map[string]interface{}{
			"authenticated": false,
			"reason":        "Interface not found",
		})
		return
	}

	if iface.AuthType != "user-pass" && iface.AuthType != "cert-user-pass" {
		logger.Warning("Auth hook called for interface %s but auth type is %s", authReq.InterfaceName, iface.AuthType)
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
		logger.Warning("OpenVPN client not found: %s on interface %d", authReq.Username, iface.ID)
		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, map[string]interface{}{
			"authenticated": false,
			"reason":        "Invalid credentials",
		})
		return
	}

	if client.CertificateRevoked {
		logger.Warning("Authentication attempt for revoked client: %s", authReq.Username)
		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, map[string]interface{}{
			"authenticated": false,
			"reason":        "Certificate revoked",
		})
		return
	}

	// Password authentication is not implemented. This deployment is
	// certificate-based (openvpn_clients has no password column; no
	// OpenVPN server config emits auth-user-pass-verify). Fail closed:
	// never silently accept an unverified password.
	authenticated := false

	logger.Info("OpenVPN auth: user=%s, interface=%s, ip=%s, result=%v",
		authReq.Username, authReq.InterfaceName, authReq.ClientIP, authenticated)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"authenticated": authenticated,
		"client_id":     client.ID,
		"client_name":   client.ClientName,
	})
}

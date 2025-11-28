package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// ============================================================================
// OpenVPN Interface Control API Handlers
// ============================================================================

// HandleStartOpenVPNInterface starts an OpenVPN interface.
// POST /api/v1/openvpn/interfaces/{id}/start
func (g *Gateway) HandleStartOpenVPNInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid interface ID", http.StatusBadRequest)
		return
	}

	repo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := repo.GetByID(r.Context(), id)
	if err == sql.ErrNoRows {
		http.Error(w, "Interface not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("ERROR: Failed to get interface %d: %v", id, err)
		http.Error(w, "Failed to retrieve interface", http.StatusInternalServerError)
		return
	}

	agent := g.GetAgentByID(iface.AgentID)
	if agent == nil {
		http.Error(w, "Agent not found or not connected", http.StatusNotFound)
		return
	}

	msg := GatewayMessage{
		Type:      "openvpn_start",
		AgentID:   iface.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data:      map[string]interface{}{"interface_name": iface.InterfaceName},
	}

	_, err = g.sendCommandWithTimeout(agent, msg, 30*time.Second)
	if err != nil {
		g.logOpenVPNControlEvent(iface.AgentID, iface.InterfaceName, "start", r, false, err.Error())
		http.Error(w, "Failed to start interface: "+err.Error(), http.StatusInternalServerError)
		return
	}

	_ = repo.UpdateStatus(r.Context(), id, "running", nil)
	g.logOpenVPNControlEvent(iface.AgentID, iface.InterfaceName, "start", r, true, "")

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Interface started successfully",
	})
}

// HandleStopOpenVPNInterface stops an OpenVPN interface.
// POST /api/v1/openvpn/interfaces/{id}/stop
func (g *Gateway) HandleStopOpenVPNInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid interface ID", http.StatusBadRequest)
		return
	}

	repo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := repo.GetByID(r.Context(), id)
	if err == sql.ErrNoRows {
		http.Error(w, "Interface not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("ERROR: Failed to get interface %d: %v", id, err)
		http.Error(w, "Failed to retrieve interface", http.StatusInternalServerError)
		return
	}

	agent := g.GetAgentByID(iface.AgentID)
	if agent == nil {
		http.Error(w, "Agent not found or not connected", http.StatusNotFound)
		return
	}

	msg := GatewayMessage{
		Type:      "openvpn_stop",
		AgentID:   iface.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data:      map[string]interface{}{"interface_name": iface.InterfaceName},
	}

	_, err = g.sendCommandWithTimeout(agent, msg, 30*time.Second)
	if err != nil {
		g.logOpenVPNControlEvent(iface.AgentID, iface.InterfaceName, "stop", r, false, err.Error())
		http.Error(w, "Failed to stop interface: "+err.Error(), http.StatusInternalServerError)
		return
	}

	_ = repo.UpdateStatus(r.Context(), id, "stopped", nil)
	g.logOpenVPNControlEvent(iface.AgentID, iface.InterfaceName, "stop", r, true, "")

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Interface stopped successfully",
	})
}

// HandleRestartOpenVPNInterface restarts an OpenVPN interface.
// POST /api/v1/openvpn/interfaces/{id}/restart
func (g *Gateway) HandleRestartOpenVPNInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid interface ID", http.StatusBadRequest)
		return
	}

	repo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := repo.GetByID(r.Context(), id)
	if err == sql.ErrNoRows {
		http.Error(w, "Interface not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("ERROR: Failed to get interface %d: %v", id, err)
		http.Error(w, "Failed to retrieve interface", http.StatusInternalServerError)
		return
	}

	agent := g.GetAgentByID(iface.AgentID)
	if agent == nil {
		http.Error(w, "Agent not found or not connected", http.StatusNotFound)
		return
	}

	msg := GatewayMessage{
		Type:      "openvpn_restart",
		AgentID:   iface.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data:      map[string]interface{}{"interface_name": iface.InterfaceName},
	}

	_, err = g.sendCommandWithTimeout(agent, msg, 30*time.Second)
	if err != nil {
		g.logOpenVPNControlEvent(iface.AgentID, iface.InterfaceName, "restart", r, false, err.Error())
		http.Error(w, "Failed to restart interface: "+err.Error(), http.StatusInternalServerError)
		return
	}

	_ = repo.UpdateStatus(r.Context(), id, "running", nil)
	g.logOpenVPNControlEvent(iface.AgentID, iface.InterfaceName, "restart", r, true, "")

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Interface restarted successfully",
	})
}

// HandleReloadOpenVPNInterface reloads an OpenVPN interface configuration.
// POST /api/v1/openvpn/interfaces/{id}/reload
func (g *Gateway) HandleReloadOpenVPNInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid interface ID", http.StatusBadRequest)
		return
	}

	repo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := repo.GetByID(r.Context(), id)
	if err == sql.ErrNoRows {
		http.Error(w, "Interface not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("ERROR: Failed to get interface %d: %v", id, err)
		http.Error(w, "Failed to retrieve interface", http.StatusInternalServerError)
		return
	}

	agent := g.GetAgentByID(iface.AgentID)
	if agent == nil {
		http.Error(w, "Agent not found or not connected", http.StatusNotFound)
		return
	}

	msg := GatewayMessage{
		Type:      "openvpn_reload",
		AgentID:   iface.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data:      map[string]interface{}{"interface_name": iface.InterfaceName},
	}

	_, err = g.sendCommandWithTimeout(agent, msg, 30*time.Second)
	if err != nil {
		g.logOpenVPNControlEvent(iface.AgentID, iface.InterfaceName, "reload", r, false, err.Error())
		http.Error(w, "Failed to reload interface: "+err.Error(), http.StatusInternalServerError)
		return
	}

	g.logOpenVPNControlEvent(iface.AgentID, iface.InterfaceName, "reload", r, true, "")

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Interface configuration reloaded successfully",
	})
}

// HandleGetOpenVPNInterfaceStatus returns the current status of an OpenVPN interface.
// GET /api/v1/openvpn/interfaces/{id}/status
func (g *Gateway) HandleGetOpenVPNInterfaceStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid interface ID", http.StatusBadRequest)
		return
	}

	repo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := repo.GetByID(r.Context(), id)
	if err == sql.ErrNoRows {
		http.Error(w, "Interface not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("ERROR: Failed to get interface %d: %v", id, err)
		http.Error(w, "Failed to retrieve interface", http.StatusInternalServerError)
		return
	}

	agent := g.GetAgentByID(iface.AgentID)
	if agent == nil {
		http.Error(w, "Agent not found or not connected", http.StatusNotFound)
		return
	}

	msg := GatewayMessage{
		Type:      "openvpn_status",
		AgentID:   iface.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data:      map[string]interface{}{"interface_name": iface.InterfaceName},
	}

	response, err := g.sendCommandWithTimeout(agent, msg, 10*time.Second)
	if err != nil {
		http.Error(w, "Failed to get interface status: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, response.Data)
}

// HandleSetOpenVPNAutostart enables or disables autostart for an OpenVPN interface.
// PUT /api/v1/openvpn/interfaces/{id}/autostart
func (g *Gateway) HandleSetOpenVPNAutostart(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid interface ID", http.StatusBadRequest)
		return
	}

	var req struct {
		Autostart bool `json:"autostart"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	repo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := repo.GetByID(r.Context(), id)
	if err == sql.ErrNoRows {
		http.Error(w, "Interface not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("ERROR: Failed to get interface %d: %v", id, err)
		http.Error(w, "Failed to retrieve interface", http.StatusInternalServerError)
		return
	}

	agent := g.GetAgentByID(iface.AgentID)
	if agent == nil {
		http.Error(w, "Agent not found or not connected", http.StatusNotFound)
		return
	}

	msg := GatewayMessage{
		Type:      "openvpn_set_autostart",
		AgentID:   iface.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"interface_name": iface.InterfaceName,
			"autostart":      req.Autostart,
		},
	}

	_, err = g.sendCommandWithTimeout(agent, msg, 10*time.Second)
	if err != nil {
		g.logOpenVPNControlEvent(iface.AgentID, iface.InterfaceName, "set_autostart", r, false, err.Error())
		http.Error(w, "Failed to set autostart: "+err.Error(), http.StatusInternalServerError)
		return
	}

	_ = repo.SetAutostart(r.Context(), id, req.Autostart)
	g.logOpenVPNControlEvent(iface.AgentID, iface.InterfaceName, "set_autostart", r, true, "")

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":   true,
		"message":   "Autostart setting updated successfully",
		"autostart": req.Autostart,
	})
}

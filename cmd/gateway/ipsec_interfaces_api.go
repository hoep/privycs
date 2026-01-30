package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/lib/pq"
)

// ============================================================================
// IPSec Interface API Handlers
// ============================================================================

// HandleGetIPSecInterfaces returns all IPSec interfaces with optional filtering.
// GET /api/v1/ipsec/interfaces
func (g *Gateway) HandleGetIPSecInterfaces(w http.ResponseWriter, r *http.Request) {
	agentID := r.URL.Query().Get("agent_id")
	status := r.URL.Query().Get("status")
	interfaceType := r.URL.Query().Get("type")
	interfaceRole := r.URL.Query().Get("role")
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := 100
	offset := 0
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 1000 {
			limit = l
		}
	}
	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	filter := &IPSecInterfaceFilter{
		Limit:  limit,
		Offset: offset,
	}
	if agentID != "" {
		filter.AgentID = &agentID
	}
	if status != "" {
		filter.Status = &status
	}
	if interfaceType != "" {
		filter.InterfaceType = &interfaceType
	}
	if interfaceRole != "" {
		filter.InterfaceRole = &interfaceRole
	}

	interfaces, total, err := g.getIPSecInterfaces(r.Context(), filter)
	if err != nil {
		log.Printf("ERROR: Failed to get IPSec interfaces: %v", err)
		http.Error(w, "Failed to retrieve interfaces", http.StatusInternalServerError)
		return
	}

	response := make([]IPSecInterfaceResponse, 0, len(interfaces))
	for _, iface := range interfaces {
		response = append(response, convertIPSecInterfaceToResponse(iface))
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"interfaces": response,
		"total":      total,
		"limit":      limit,
		"offset":     offset,
	})
}

// HandleGetIPSecInterface returns a single IPSec interface by ID.
// GET /api/v1/ipsec/interfaces/{id}
func (g *Gateway) HandleGetIPSecInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid interface ID", http.StatusBadRequest)
		return
	}

	iface, err := g.getIPSecInterfaceByID(r.Context(), id)
	if err == sql.ErrNoRows {
		http.Error(w, "Interface not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("ERROR: Failed to get IPSec interface %d: %v", id, err)
		http.Error(w, "Failed to retrieve interface", http.StatusInternalServerError)
		return
	}

	// Get connections for this interface
	connections, _ := g.getIPSecConnectionsByInterfaceID(r.Context(), id)

	response := convertIPSecInterfaceToResponse(*iface)
	if connections != nil {
		response.Connections = make([]IPSecConnectionResponse, 0, len(connections))
		for _, conn := range connections {
			response.Connections = append(response.Connections, convertIPSecConnectionToResponse(conn))
		}
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, response)
}

// HandleCreateIPSecInterface creates a new IPSec interface.
// POST /api/v1/ipsec/interfaces
func (g *Gateway) HandleCreateIPSecInterface(w http.ResponseWriter, r *http.Request) {
	var req CreateIPSecInterfaceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if req.AgentID == "" || req.InterfaceName == "" {
		http.Error(w, "agent_id and interface_name are required", http.StatusBadRequest)
		return
	}

	if req.AuthMethod == "" {
		http.Error(w, "auth_method is required", http.StatusBadRequest)
		return
	}

	// Verify agent exists and is connected
	agent := g.GetAgentByID(req.AgentID)
	if agent == nil {
		http.Error(w, "Agent not found or not connected", http.StatusNotFound)
		return
	}

	// Check for existing interface with same name
	existing, _ := g.getIPSecInterfaceByName(r.Context(), req.AgentID, req.InterfaceName)
	if existing != nil {
		http.Error(w, "Interface with this name already exists", http.StatusConflict)
		return
	}

	// Set defaults
	if req.InterfaceType == "" {
		req.InterfaceType = "roadwarrior"
	}
	if req.InterfaceRole == "" {
		req.InterfaceRole = "server"
	}
	if req.InterfaceMode == "" {
		req.InterfaceMode = "server"
	}
	if req.IKEVersion == 0 {
		req.IKEVersion = 2 // Default to IKEv2
	}
	if req.ListenPort == 0 {
		req.ListenPort = 500 // IKE default port
	}

	// Send command to agent to create IPSec interface
	msg := GatewayMessage{
		Type:      "ipsec_create_interface",
		AgentID:   req.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"interface_name":  req.InterfaceName,
			"interface_id":    0, // Will be set after DB insert
			"interface_type":  req.InterfaceType,
			"interface_role":  req.InterfaceRole,
			"interface_mode":  req.InterfaceMode,
			"version":         req.IKEVersion,
			"listen_port":     req.ListenPort,
			"local_id":        req.LocalID,
			"remote_id":       req.RemoteID,
			"local_addrs":     req.LocalAddrs,
			"remote_addrs":    req.RemoteAddrs,
			"virtual_ip_pool": req.VirtualIPPool,
			"push_dns":        req.PushDNS,
			"push_routes":     req.PushRoutes,
			"auth_method":     req.AuthMethod,
			"ike_proposals":   req.IKEProposals,
			"ike_lifetime":    req.IKELifetime,
			"esp_proposals":   req.ESPProposals,
			"esp_lifetime":    req.ESPLifetime,
			"local_ts":        req.LocalTS,
			"remote_ts":       req.RemoteTS,
			"dpd_delay":       req.DPDDelay,
			"dpd_timeout":     req.DPDTimeout,
			"psk":             req.PSK,
			"ca_id":           req.CAID,
			"local_cert_id":   req.LocalCertID,
			"eap_identity":    req.EAPIdentity,
			"eap_method":      req.EAPMethod,
		},
	}

	log.Printf("INFO: Sending ipsec_create_interface command for interface %s", req.InterfaceName)
	resp, err := g.sendCommandWithTimeout(agent, msg, 60*time.Second)
	if err != nil {
		log.Printf("ERROR: Failed to create IPSec interface on agent: %v", err)
		http.Error(w, "Failed to create interface on agent: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if resp != nil && resp.Data != nil {
		if success, _ := resp.Data["success"].(bool); !success {
			errMsg, _ := resp.Data["error"].(string)
			log.Printf("ERROR: Agent reported failure: %s", errMsg)
			http.Error(w, "Interface creation failed: "+errMsg, http.StatusInternalServerError)
			return
		}
	}

	// Create interface in database
	created, err := g.createIPSecInterface(r.Context(), &req)
	if err != nil {
		log.Printf("ERROR: Failed to create IPSec interface in DB: %v", err)
		http.Error(w, "Failed to create interface", http.StatusInternalServerError)
		return
	}

	// Log control event
	g.logIPSecControlEvent(req.AgentID, req.InterfaceName, "create", r, true, "")

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	g.respondJSON(w, convertIPSecInterfaceToResponse(*created))
}

// HandleUpdateIPSecInterface updates an IPSec interface.
// PUT /api/v1/ipsec/interfaces/{id}
func (g *Gateway) HandleUpdateIPSecInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid interface ID", http.StatusBadRequest)
		return
	}

	var req UpdateIPSecInterfaceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Get existing interface
	existing, err := g.getIPSecInterfaceByID(r.Context(), id)
	if err == sql.ErrNoRows {
		http.Error(w, "Interface not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("ERROR: Failed to get IPSec interface %d: %v", id, err)
		http.Error(w, "Failed to retrieve interface", http.StatusInternalServerError)
		return
	}

	// Verify agent is connected
	agent := g.GetAgentByID(existing.AgentID)
	if agent == nil {
		http.Error(w, "Agent not connected", http.StatusServiceUnavailable)
		return
	}

	// Send update command to agent
	msg := GatewayMessage{
		Type:      "ipsec_update_interface",
		AgentID:   existing.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"interface_name":  existing.InterfaceName,
			"interface_id":    id,
			"listen_port":     req.ListenPort,
			"local_id":        req.LocalID,
			"remote_id":       req.RemoteID,
			"local_addrs":     req.LocalAddrs,
			"remote_addrs":    req.RemoteAddrs,
			"virtual_ip_pool": req.VirtualIPPool,
			"push_dns":        req.PushDNS,
			"push_routes":     req.PushRoutes,
			"ike_proposals":   req.IKEProposals,
			"ike_lifetime":    req.IKELifetime,
			"esp_proposals":   req.ESPProposals,
			"esp_lifetime":    req.ESPLifetime,
			"local_ts":        req.LocalTS,
			"remote_ts":       req.RemoteTS,
			"dpd_delay":       req.DPDDelay,
			"dpd_timeout":     req.DPDTimeout,
		},
	}

	log.Printf("INFO: Sending ipsec_update_interface command for interface %s", existing.InterfaceName)
	resp, err := g.sendCommandWithTimeout(agent, msg, 60*time.Second)
	if err != nil {
		log.Printf("ERROR: Failed to update IPSec interface on agent: %v", err)
		http.Error(w, "Failed to update interface on agent: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if resp != nil && resp.Data != nil {
		if success, _ := resp.Data["success"].(bool); !success {
			errMsg, _ := resp.Data["error"].(string)
			log.Printf("ERROR: Agent reported failure: %s", errMsg)
			http.Error(w, "Interface update failed: "+errMsg, http.StatusInternalServerError)
			return
		}
	}

	// Update interface in database
	updated, err := g.updateIPSecInterface(r.Context(), id, &req)
	if err != nil {
		log.Printf("ERROR: Failed to update IPSec interface in DB: %v", err)
		http.Error(w, "Failed to update interface", http.StatusInternalServerError)
		return
	}

	g.logIPSecControlEvent(existing.AgentID, existing.InterfaceName, "update", r, true, "")

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, convertIPSecInterfaceToResponse(*updated))
}

// HandleDeleteIPSecInterface deletes an IPSec interface.
// DELETE /api/v1/ipsec/interfaces/{id}
func (g *Gateway) HandleDeleteIPSecInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid interface ID", http.StatusBadRequest)
		return
	}

	// Get existing interface
	existing, err := g.getIPSecInterfaceByID(r.Context(), id)
	if err == sql.ErrNoRows {
		http.Error(w, "Interface not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("ERROR: Failed to get IPSec interface %d: %v", id, err)
		http.Error(w, "Failed to retrieve interface", http.StatusInternalServerError)
		return
	}

	// Verify agent is connected
	agent := g.GetAgentByID(existing.AgentID)
	if agent != nil {
		// Send delete command to agent
		msg := GatewayMessage{
			Type:      "ipsec_delete_interface",
			AgentID:   existing.AgentID,
			Timestamp: time.Now(),
			RequestID: uuid.New().String(),
			Data: map[string]interface{}{
				"interface_name": existing.InterfaceName,
				"interface_id":   id,
			},
		}

		log.Printf("INFO: Sending ipsec_delete_interface command for interface %s", existing.InterfaceName)
		resp, err := g.sendCommandWithTimeout(agent, msg, 60*time.Second)
		if err != nil {
			log.Printf("WARN: Failed to delete IPSec interface on agent (will delete from DB anyway): %v", err)
		} else if resp != nil && resp.Data != nil {
			if success, _ := resp.Data["success"].(bool); !success {
				errMsg, _ := resp.Data["error"].(string)
				log.Printf("WARN: Agent reported failure (will delete from DB anyway): %s", errMsg)
			}
		}
	} else {
		log.Printf("WARN: Agent not connected, deleting interface from DB only")
	}

	// Delete from database
	if err := g.deleteIPSecInterface(r.Context(), id); err != nil {
		log.Printf("ERROR: Failed to delete IPSec interface from DB: %v", err)
		http.Error(w, "Failed to delete interface", http.StatusInternalServerError)
		return
	}

	g.logIPSecControlEvent(existing.AgentID, existing.InterfaceName, "delete", r, true, "")

	w.WriteHeader(http.StatusNoContent)
}

// HandleStartIPSecInterface starts an IPSec interface.
// POST /api/v1/ipsec/interfaces/{id}/start
func (g *Gateway) HandleStartIPSecInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid interface ID", http.StatusBadRequest)
		return
	}

	// Get existing interface
	existing, err := g.getIPSecInterfaceByID(r.Context(), id)
	if err == sql.ErrNoRows {
		http.Error(w, "Interface not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("ERROR: Failed to get IPSec interface %d: %v", id, err)
		http.Error(w, "Failed to retrieve interface", http.StatusInternalServerError)
		return
	}

	// Verify agent is connected
	agent := g.GetAgentByID(existing.AgentID)
	if agent == nil {
		http.Error(w, "Agent not connected", http.StatusServiceUnavailable)
		return
	}

	// Send start command to agent
	msg := GatewayMessage{
		Type:      "ipsec_start_interface",
		AgentID:   existing.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"interface_name": existing.InterfaceName,
			"interface_id":   id,
		},
	}

	log.Printf("INFO: Sending ipsec_start_interface command for interface %s", existing.InterfaceName)
	resp, err := g.sendCommandWithTimeout(agent, msg, 60*time.Second)
	if err != nil {
		log.Printf("ERROR: Failed to start IPSec interface on agent: %v", err)
		http.Error(w, "Failed to start interface on agent: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if resp != nil && resp.Data != nil {
		if success, _ := resp.Data["success"].(bool); !success {
			errMsg, _ := resp.Data["error"].(string)
			log.Printf("ERROR: Agent reported failure: %s", errMsg)
			http.Error(w, "Interface start failed: "+errMsg, http.StatusInternalServerError)
			return
		}
	}

	// Update status in database
	if err := g.updateIPSecInterfaceStatus(r.Context(), id, "running"); err != nil {
		log.Printf("WARN: Failed to update interface status: %v", err)
	}

	g.logIPSecControlEvent(existing.AgentID, existing.InterfaceName, "start", r, true, "")

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Interface started successfully",
	})
}

// HandleStopIPSecInterface stops an IPSec interface.
// POST /api/v1/ipsec/interfaces/{id}/stop
func (g *Gateway) HandleStopIPSecInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid interface ID", http.StatusBadRequest)
		return
	}

	// Get existing interface
	existing, err := g.getIPSecInterfaceByID(r.Context(), id)
	if err == sql.ErrNoRows {
		http.Error(w, "Interface not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("ERROR: Failed to get IPSec interface %d: %v", id, err)
		http.Error(w, "Failed to retrieve interface", http.StatusInternalServerError)
		return
	}

	// Verify agent is connected
	agent := g.GetAgentByID(existing.AgentID)
	if agent == nil {
		http.Error(w, "Agent not connected", http.StatusServiceUnavailable)
		return
	}

	// Send stop command to agent
	msg := GatewayMessage{
		Type:      "ipsec_stop_interface",
		AgentID:   existing.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"interface_name": existing.InterfaceName,
			"interface_id":   id,
		},
	}

	log.Printf("INFO: Sending ipsec_stop_interface command for interface %s", existing.InterfaceName)
	resp, err := g.sendCommandWithTimeout(agent, msg, 60*time.Second)
	if err != nil {
		log.Printf("ERROR: Failed to stop IPSec interface on agent: %v", err)
		http.Error(w, "Failed to stop interface on agent: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if resp != nil && resp.Data != nil {
		if success, _ := resp.Data["success"].(bool); !success {
			errMsg, _ := resp.Data["error"].(string)
			log.Printf("ERROR: Agent reported failure: %s", errMsg)
			http.Error(w, "Interface stop failed: "+errMsg, http.StatusInternalServerError)
			return
		}
	}

	// Update status in database
	if err := g.updateIPSecInterfaceStatus(r.Context(), id, "stopped"); err != nil {
		log.Printf("WARN: Failed to update interface status: %v", err)
	}

	g.logIPSecControlEvent(existing.AgentID, existing.InterfaceName, "stop", r, true, "")

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Interface stopped successfully",
	})
}

// HandleRestartIPSecInterface restarts an IPSec interface.
// POST /api/v1/ipsec/interfaces/{id}/restart
func (g *Gateway) HandleRestartIPSecInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid interface ID", http.StatusBadRequest)
		return
	}

	// Get existing interface
	existing, err := g.getIPSecInterfaceByID(r.Context(), id)
	if err == sql.ErrNoRows {
		http.Error(w, "Interface not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("ERROR: Failed to get IPSec interface %d: %v", id, err)
		http.Error(w, "Failed to retrieve interface", http.StatusInternalServerError)
		return
	}

	// Verify agent is connected
	agent := g.GetAgentByID(existing.AgentID)
	if agent == nil {
		http.Error(w, "Agent not connected", http.StatusServiceUnavailable)
		return
	}

	// Send restart command to agent
	msg := GatewayMessage{
		Type:      "ipsec_restart_interface",
		AgentID:   existing.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"interface_name": existing.InterfaceName,
			"interface_id":   id,
		},
	}

	log.Printf("INFO: Sending ipsec_restart_interface command for interface %s", existing.InterfaceName)
	resp, err := g.sendCommandWithTimeout(agent, msg, 90*time.Second)
	if err != nil {
		log.Printf("ERROR: Failed to restart IPSec interface on agent: %v", err)
		http.Error(w, "Failed to restart interface on agent: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if resp != nil && resp.Data != nil {
		if success, _ := resp.Data["success"].(bool); !success {
			errMsg, _ := resp.Data["error"].(string)
			log.Printf("ERROR: Agent reported failure: %s", errMsg)
			http.Error(w, "Interface restart failed: "+errMsg, http.StatusInternalServerError)
			return
		}
	}

	// Update status in database
	if err := g.updateIPSecInterfaceStatus(r.Context(), id, "running"); err != nil {
		log.Printf("WARN: Failed to update interface status: %v", err)
	}

	g.logIPSecControlEvent(existing.AgentID, existing.InterfaceName, "restart", r, true, "")

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Interface restarted successfully",
	})
}

// HandleGetIPSecInterfaceStatus returns the real-time status of an IPSec interface.
// GET /api/v1/ipsec/interfaces/{id}/status
func (g *Gateway) HandleGetIPSecInterfaceStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid interface ID", http.StatusBadRequest)
		return
	}

	// Get existing interface
	existing, err := g.getIPSecInterfaceByID(r.Context(), id)
	if err == sql.ErrNoRows {
		http.Error(w, "Interface not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("ERROR: Failed to get IPSec interface %d: %v", id, err)
		http.Error(w, "Failed to retrieve interface", http.StatusInternalServerError)
		return
	}

	// Verify agent is connected
	agent := g.GetAgentByID(existing.AgentID)
	if agent == nil {
		// Return cached status from DB
		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, map[string]interface{}{
			"interface_id":   id,
			"interface_name": existing.InterfaceName,
			"status":         existing.Status,
			"agent_online":   false,
			"cached":         true,
		})
		return
	}

	// Send status command to agent
	msg := GatewayMessage{
		Type:      "ipsec_get_status",
		AgentID:   existing.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"interface_name": existing.InterfaceName,
			"interface_id":   id,
		},
	}

	resp, err := g.sendCommandWithTimeout(agent, msg, 30*time.Second)
	if err != nil {
		log.Printf("ERROR: Failed to get IPSec interface status from agent: %v", err)
		// Return cached status from DB
		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, map[string]interface{}{
			"interface_id":   id,
			"interface_name": existing.InterfaceName,
			"status":         existing.Status,
			"agent_online":   true,
			"cached":         true,
			"error":          err.Error(),
		})
		return
	}

	// Extract status from agent response
	var statusData map[string]interface{}
	if resp != nil && resp.Data != nil {
		if result, ok := resp.Data["result"].(map[string]interface{}); ok {
			statusData = result
		}
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"interface_id":   id,
		"interface_name": existing.InterfaceName,
		"status":         existing.Status,
		"agent_online":   true,
		"cached":         false,
		"live_status":    statusData,
	})
}

// HandleSetIPSecAutostart sets the autostart flag for an IPSec interface.
// PUT /api/v1/ipsec/interfaces/{id}/autostart
func (g *Gateway) HandleSetIPSecAutostart(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid interface ID", http.StatusBadRequest)
		return
	}

	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Get existing interface
	existing, err := g.getIPSecInterfaceByID(r.Context(), id)
	if err == sql.ErrNoRows {
		http.Error(w, "Interface not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("ERROR: Failed to get IPSec interface %d: %v", id, err)
		http.Error(w, "Failed to retrieve interface", http.StatusInternalServerError)
		return
	}

	// Update autostart in database
	if err := g.updateIPSecInterfaceAutostart(r.Context(), id, req.Enabled); err != nil {
		log.Printf("ERROR: Failed to update IPSec interface autostart: %v", err)
		http.Error(w, "Failed to update autostart", http.StatusInternalServerError)
		return
	}

	g.logIPSecControlEvent(existing.AgentID, existing.InterfaceName, "autostart", r, true,
		fmt.Sprintf("enabled=%v", req.Enabled))

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":   true,
		"autostart": req.Enabled,
	})
}

// ============================================================================
// Database Operations
// ============================================================================

func (g *Gateway) getIPSecInterfaces(ctx context.Context, filter *IPSecInterfaceFilter) ([]IPSecInterface, int, error) {
	db := g.dbManager.GetDB()

	// Build query
	query := `
		SELECT i.id, i.agent_id, i.interface_name, i.interface_type, i.interface_role, i.interface_mode,
		       i.listen_port, i.local_id, i.remote_id, i.local_addrs, i.remote_addrs,
		       i.virtual_ip_pool, i.push_dns, i.push_routes,
		       i.ike_version, i.ike_proposals, i.ike_lifetime, i.rekey_time, i.dpd_delay, i.dpd_timeout,
		       i.fragmentation, i.mobike, i.send_cert_request, i.send_cert,
		       i.esp_proposals, i.esp_lifetime, i.local_ts, i.remote_ts, i.start_action, i.close_action,
		       i.dpd_action, i.mode, i.replay_window, i.compress,
		       i.auth_method, i.local_auth_method, i.remote_auth_method, i.local_cert_id, i.remote_cert_id,
		       i.ca_id, i.psk_encrypted, i.local_key_encrypted, i.eap_identity, i.eap_method,
		       i.status, i.autostart, i.created_at, i.updated_at,
		       i.overlay_provider_interface_id, i.overlay_routing_policy,
		       COALESCE(ca.name, '') as ca_name,
		       COALESCE((SELECT COUNT(*) FROM ipsec_connections c WHERE c.interface_id = i.id), 0) as connection_count,
		       COALESCE((SELECT COUNT(*) FROM ipsec_connections c WHERE c.interface_id = i.id AND c.is_connected = true), 0) as connected_count
		FROM ipsec_interfaces i
		LEFT JOIN ipsec_certificate_authorities ca ON i.ca_id = ca.id
		WHERE 1=1
	`
	args := []interface{}{}
	argIdx := 1

	if filter.AgentID != nil {
		query += fmt.Sprintf(" AND i.agent_id = $%d", argIdx)
		args = append(args, *filter.AgentID)
		argIdx++
	}
	if filter.Status != nil {
		query += fmt.Sprintf(" AND i.status = $%d", argIdx)
		args = append(args, *filter.Status)
		argIdx++
	}
	if filter.InterfaceType != nil {
		query += fmt.Sprintf(" AND i.interface_type = $%d", argIdx)
		args = append(args, *filter.InterfaceType)
		argIdx++
	}
	if filter.InterfaceRole != nil {
		query += fmt.Sprintf(" AND i.interface_role = $%d", argIdx)
		args = append(args, *filter.InterfaceRole)
		argIdx++
	}

	// Get total count
	countQuery := "SELECT COUNT(*) FROM ipsec_interfaces i WHERE 1=1"
	countArgs := []interface{}{}
	countIdx := 1
	if filter.AgentID != nil {
		countQuery += fmt.Sprintf(" AND i.agent_id = $%d", countIdx)
		countArgs = append(countArgs, *filter.AgentID)
		countIdx++
	}
	if filter.Status != nil {
		countQuery += fmt.Sprintf(" AND i.status = $%d", countIdx)
		countArgs = append(countArgs, *filter.Status)
		countIdx++
	}
	if filter.InterfaceType != nil {
		countQuery += fmt.Sprintf(" AND i.interface_type = $%d", countIdx)
		countArgs = append(countArgs, *filter.InterfaceType)
		countIdx++
	}
	if filter.InterfaceRole != nil {
		countQuery += fmt.Sprintf(" AND i.interface_role = $%d", countIdx)
		countArgs = append(countArgs, *filter.InterfaceRole)
		countIdx++
	}

	var total int
	if err := db.QueryRowContext(ctx, countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Add pagination
	query += fmt.Sprintf(" ORDER BY i.created_at DESC LIMIT $%d OFFSET $%d", argIdx, argIdx+1)
	args = append(args, filter.Limit, filter.Offset)

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	interfaces := []IPSecInterface{}
	for rows.Next() {
		var iface IPSecInterface
		err := rows.Scan(
			&iface.ID, &iface.AgentID, &iface.InterfaceName, &iface.InterfaceType, &iface.InterfaceRole, &iface.InterfaceMode,
			&iface.ListenPort, &iface.LocalID, &iface.RemoteID, pq.Array(&iface.LocalAddrs), pq.Array(&iface.RemoteAddrs),
			&iface.VirtualIPPool, pq.Array(&iface.PushDNS), pq.Array(&iface.PushRoutes),
			&iface.IKEVersion, pq.Array(&iface.IKEProposals), &iface.IKELifetime, &iface.RekeyTime, &iface.DPDDelay, &iface.DPDTimeout,
			&iface.Fragmentation, &iface.MobIKE, &iface.SendCertRequest, &iface.SendCert,
			pq.Array(&iface.ESPProposals), &iface.ESPLifetime, pq.Array(&iface.LocalTS), pq.Array(&iface.RemoteTS), &iface.StartAction, &iface.CloseAction,
			&iface.DPDAction, &iface.Mode, &iface.ReplayWindow, &iface.Compress,
			&iface.AuthMethod, &iface.LocalAuthMethod, &iface.RemoteAuthMethod, &iface.LocalCertID, &iface.RemoteCertID,
			&iface.CAID, &iface.PSKEncrypted, &iface.LocalKeyEncrypted, &iface.EAPIdentity, &iface.EAPMethod,
			&iface.Status, &iface.Autostart, &iface.CreatedAt, &iface.UpdatedAt,
			&iface.OverlayProviderInterfaceID, &iface.OverlayRoutingPolicy,
			&iface.CAName, &iface.ConnectionCount, &iface.ConnectedCount,
		)
		if err != nil {
			log.Printf("ERROR: Failed to scan IPSec interface: %v", err)
			continue
		}
		interfaces = append(interfaces, iface)
	}

	return interfaces, total, nil
}

func (g *Gateway) getIPSecInterfaceByID(ctx context.Context, id int) (*IPSecInterface, error) {
	filter := &IPSecInterfaceFilter{Limit: 1}
	db := g.dbManager.GetDB()

	query := `
		SELECT i.id, i.agent_id, i.interface_name, i.interface_type, i.interface_role, i.interface_mode,
		       i.listen_port, i.local_id, i.remote_id, i.local_addrs, i.remote_addrs,
		       i.virtual_ip_pool, i.push_dns, i.push_routes,
		       i.ike_version, i.ike_proposals, i.ike_lifetime, i.rekey_time, i.dpd_delay, i.dpd_timeout,
		       i.fragmentation, i.mobike, i.send_cert_request, i.send_cert,
		       i.esp_proposals, i.esp_lifetime, i.local_ts, i.remote_ts, i.start_action, i.close_action,
		       i.dpd_action, i.mode, i.replay_window, i.compress,
		       i.auth_method, i.local_auth_method, i.remote_auth_method, i.local_cert_id, i.remote_cert_id,
		       i.ca_id, i.psk_encrypted, i.local_key_encrypted, i.eap_identity, i.eap_method,
		       i.status, i.autostart, i.created_at, i.updated_at,
		       i.overlay_provider_interface_id, i.overlay_routing_policy,
		       COALESCE(ca.name, '') as ca_name,
		       COALESCE((SELECT COUNT(*) FROM ipsec_connections c WHERE c.interface_id = i.id), 0) as connection_count,
		       COALESCE((SELECT COUNT(*) FROM ipsec_connections c WHERE c.interface_id = i.id AND c.is_connected = true), 0) as connected_count
		FROM ipsec_interfaces i
		LEFT JOIN ipsec_certificate_authorities ca ON i.ca_id = ca.id
		WHERE i.id = $1
	`

	var iface IPSecInterface
	err := db.QueryRowContext(ctx, query, id).Scan(
		&iface.ID, &iface.AgentID, &iface.InterfaceName, &iface.InterfaceType, &iface.InterfaceRole, &iface.InterfaceMode,
		&iface.ListenPort, &iface.LocalID, &iface.RemoteID, pq.Array(&iface.LocalAddrs), pq.Array(&iface.RemoteAddrs),
		&iface.VirtualIPPool, pq.Array(&iface.PushDNS), pq.Array(&iface.PushRoutes),
		&iface.IKEVersion, pq.Array(&iface.IKEProposals), &iface.IKELifetime, &iface.RekeyTime, &iface.DPDDelay, &iface.DPDTimeout,
		&iface.Fragmentation, &iface.MobIKE, &iface.SendCertRequest, &iface.SendCert,
		pq.Array(&iface.ESPProposals), &iface.ESPLifetime, pq.Array(&iface.LocalTS), pq.Array(&iface.RemoteTS), &iface.StartAction, &iface.CloseAction,
		&iface.DPDAction, &iface.Mode, &iface.ReplayWindow, &iface.Compress,
		&iface.AuthMethod, &iface.LocalAuthMethod, &iface.RemoteAuthMethod, &iface.LocalCertID, &iface.RemoteCertID,
		&iface.CAID, &iface.PSKEncrypted, &iface.LocalKeyEncrypted, &iface.EAPIdentity, &iface.EAPMethod,
		&iface.Status, &iface.Autostart, &iface.CreatedAt, &iface.UpdatedAt,
		&iface.OverlayProviderInterfaceID, &iface.OverlayRoutingPolicy,
		&iface.CAName, &iface.ConnectionCount, &iface.ConnectedCount,
	)
	if err != nil {
		return nil, err
	}

	_ = filter // Used for consistent pattern with list query
	return &iface, nil
}

func (g *Gateway) getIPSecInterfaceByName(ctx context.Context, agentID, name string) (*IPSecInterface, error) {
	db := g.dbManager.GetDB()
	query := `SELECT id FROM ipsec_interfaces WHERE agent_id = $1 AND interface_name = $2`
	var id int
	err := db.QueryRowContext(ctx, query, agentID, name).Scan(&id)
	if err != nil {
		return nil, err
	}
	return g.getIPSecInterfaceByID(ctx, id)
}

func (g *Gateway) createIPSecInterface(ctx context.Context, req *CreateIPSecInterfaceRequest) (*IPSecInterface, error) {
	db := g.dbManager.GetDB()

	query := `
		INSERT INTO ipsec_interfaces (
			agent_id, interface_name, interface_type, interface_role, interface_mode,
			listen_port, local_id, remote_id, local_addrs, remote_addrs,
			virtual_ip_pool, push_dns, push_routes,
			ike_version, ike_proposals, ike_lifetime, dpd_delay, dpd_timeout,
			esp_proposals, esp_lifetime, local_ts, remote_ts,
			auth_method, ca_id, local_cert_id, psk_encrypted, eap_identity, eap_method,
			status, autostart
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10,
			$11, $12, $13,
			$14, $15, $16, $17, $18,
			$19, $20, $21, $22,
			$23, $24, $25, $26, $27, $28,
			$29, $30
		) RETURNING id, created_at, updated_at
	`

	// Encrypt PSK if provided
	var pskEncrypted *string
	if req.PSK != nil && *req.PSK != "" {
		enc := *req.PSK // TODO: Implement proper encryption
		pskEncrypted = &enc
	}

	var id int
	var createdAt, updatedAt time.Time
	err := db.QueryRowContext(ctx, query,
		req.AgentID, req.InterfaceName, req.InterfaceType, req.InterfaceRole, req.InterfaceMode,
		req.ListenPort, req.LocalID, req.RemoteID, pq.Array(req.LocalAddrs), pq.Array(req.RemoteAddrs),
		req.VirtualIPPool, pq.Array(req.PushDNS), pq.Array(req.PushRoutes),
		req.IKEVersion, pq.Array(req.IKEProposals), req.IKELifetime, req.DPDDelay, req.DPDTimeout,
		pq.Array(req.ESPProposals), req.ESPLifetime, pq.Array(req.LocalTS), pq.Array(req.RemoteTS),
		req.AuthMethod, req.CAID, req.LocalCertID, pskEncrypted, req.EAPIdentity, req.EAPMethod,
		"stopped", req.Autostart,
	).Scan(&id, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}

	return g.getIPSecInterfaceByID(ctx, id)
}

func (g *Gateway) updateIPSecInterface(ctx context.Context, id int, req *UpdateIPSecInterfaceRequest) (*IPSecInterface, error) {
	db := g.dbManager.GetDB()

	query := `
		UPDATE ipsec_interfaces SET
			listen_port = COALESCE($2, listen_port),
			local_id = COALESCE($3, local_id),
			remote_id = COALESCE($4, remote_id),
			local_addrs = COALESCE($5, local_addrs),
			remote_addrs = COALESCE($6, remote_addrs),
			virtual_ip_pool = COALESCE($7, virtual_ip_pool),
			push_dns = COALESCE($8, push_dns),
			push_routes = COALESCE($9, push_routes),
			ike_proposals = COALESCE($10, ike_proposals),
			ike_lifetime = COALESCE($11, ike_lifetime),
			dpd_delay = COALESCE($12, dpd_delay),
			dpd_timeout = COALESCE($13, dpd_timeout),
			esp_proposals = COALESCE($14, esp_proposals),
			esp_lifetime = COALESCE($15, esp_lifetime),
			local_ts = COALESCE($16, local_ts),
			remote_ts = COALESCE($17, remote_ts),
			autostart = COALESCE($18, autostart),
			updated_at = NOW()
		WHERE id = $1
	`

	_, err := db.ExecContext(ctx, query, id,
		req.ListenPort, req.LocalID, req.RemoteID,
		pq.Array(req.LocalAddrs), pq.Array(req.RemoteAddrs),
		req.VirtualIPPool, pq.Array(req.PushDNS), pq.Array(req.PushRoutes),
		pq.Array(req.IKEProposals), req.IKELifetime, req.DPDDelay, req.DPDTimeout,
		pq.Array(req.ESPProposals), req.ESPLifetime, pq.Array(req.LocalTS), pq.Array(req.RemoteTS),
		req.Autostart,
	)
	if err != nil {
		return nil, err
	}

	return g.getIPSecInterfaceByID(ctx, id)
}

func (g *Gateway) deleteIPSecInterface(ctx context.Context, id int) error {
	db := g.dbManager.GetDB()

	// Delete connections first
	_, err := db.ExecContext(ctx, "DELETE FROM ipsec_connections WHERE interface_id = $1", id)
	if err != nil {
		log.Printf("WARN: Failed to delete connections for interface %d: %v", id, err)
	}

	// Delete interface
	_, err = db.ExecContext(ctx, "DELETE FROM ipsec_interfaces WHERE id = $1", id)
	return err
}

func (g *Gateway) updateIPSecInterfaceStatus(ctx context.Context, id int, status string) error {
	db := g.dbManager.GetDB()
	_, err := db.ExecContext(ctx, "UPDATE ipsec_interfaces SET status = $2, updated_at = NOW() WHERE id = $1", id, status)
	return err
}

func (g *Gateway) updateIPSecInterfaceAutostart(ctx context.Context, id int, enabled bool) error {
	db := g.dbManager.GetDB()
	_, err := db.ExecContext(ctx, "UPDATE ipsec_interfaces SET autostart = $2, updated_at = NOW() WHERE id = $1", id, enabled)
	return err
}

// ============================================================================
// Helper Functions
// ============================================================================

func convertIPSecInterfaceToResponse(iface IPSecInterface) IPSecInterfaceResponse {
	return IPSecInterfaceResponse{
		ID:                         iface.ID,
		AgentID:                    iface.AgentID,
		InterfaceName:              iface.InterfaceName,
		InterfaceType:              iface.InterfaceType,
		InterfaceRole:              iface.InterfaceRole,
		InterfaceMode:              iface.InterfaceMode,
		ListenPort:                 iface.ListenPort,
		LocalID:                    iface.LocalID,
		RemoteID:                   iface.RemoteID,
		VirtualIPPool:              iface.VirtualIPPool,
		PushDNS:                    iface.PushDNS,
		IKEVersion:                 iface.IKEVersion,
		IKEProposals:               iface.IKEProposals,
		ESPProposals:               iface.ESPProposals,
		AuthMethod:                 iface.AuthMethod,
		CAID:                       iface.CAID,
		CAName:                     iface.CAName,
		Status:                     iface.Status,
		Autostart:                  iface.Autostart,
		ConnectionCount:            iface.ConnectionCount,
		ConnectedCount:             iface.ConnectedCount,
		OverlayProviderInterfaceID: iface.OverlayProviderInterfaceID,
		OverlayRoutingPolicy:       iface.OverlayRoutingPolicy,
		CreatedAt:                  iface.CreatedAt,
		UpdatedAt:                  iface.UpdatedAt,
	}
}

func (g *Gateway) logIPSecControlEvent(agentID, interfaceName, action string, r *http.Request, success bool, details string) {
	db := g.dbManager.GetDB()
	query := `
		INSERT INTO ipsec_control_events (agent_id, interface_name, action, success, details, user_agent, client_ip)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := db.ExecContext(r.Context(), query,
		agentID, interfaceName, action, success, details,
		r.UserAgent(), r.RemoteAddr,
	)
	if err != nil {
		log.Printf("WARN: Failed to log IPSec control event: %v", err)
	}
}

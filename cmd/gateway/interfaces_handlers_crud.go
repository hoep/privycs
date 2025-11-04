package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

// HandleUpdateInterface updates interface configuration via agent command
func (g *Gateway) HandleUpdateInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID := vars["id"]

	var req InterfaceCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Get existing interface to retrieve agent_id
	var agentID, interfaceName string
	err := g.dbManager.GetDB().QueryRow(
		"SELECT agent_id, interface_name FROM wireguard_interfaces WHERE id = $1",
		interfaceID,
	).Scan(&agentID, &interfaceName)

	if err == sql.ErrNoRows {
		http.Error(w, "Interface not found", http.StatusNotFound)
		return
	}

	if err != nil {
		log.Printf("ERROR: Failed to query interface: %v", err)
		http.Error(w, "Failed to retrieve interface", http.StatusInternalServerError)
		return
	}

	// Use existing agent_id and interface_name if not provided
	if req.AgentID == "" {
		req.AgentID = agentID
	}
	if req.InterfaceName == "" {
		req.InterfaceName = interfaceName
	}

	// Validate Role+Mode combination (NEW: v0.7.1.2 compliance)
	if statusCode, errMsg := validateRoleModeCombination(req); statusCode != 0 {
		log.Printf("ERROR: Role+Mode validation failed: %s", errMsg)
		http.Error(w, errMsg, statusCode)
		return
	}

	// Build updated config with Role+Mode awareness
	configContent, err := g.buildWireGuardConfigWithRoleMode(req)
	if err != nil {
		log.Printf("ERROR: Failed to build WireGuard config: %v", err)
		http.Error(w, fmt.Sprintf("Failed to generate interface configuration: %v", err), http.StatusInternalServerError)
		return
	}

	// Send command to agent
	agent := g.GetAgentByID(req.AgentID)
	if agent == nil {
		http.Error(w, "Agent not found or not connected", http.StatusNotFound)
		return
	}

	commandMsg := GatewayMessage{
		Type:      "command",
		AgentID:   req.AgentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command": "update_wireguard_config",
			"arguments": map[string]interface{}{
				"interface": req.InterfaceName,
				"config":    configContent,
			},
		},
		RequestID: fmt.Sprintf("update-interface-%s-%d", req.InterfaceName, time.Now().Unix()),
	}

	response, err := g.sendCommandWithTimeout(agent, commandMsg, 30*time.Second)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to communicate with agent: %v", err), http.StatusInternalServerError)
		return
	}

	success, _ := response.Data["success"].(bool)
	if !success {
		errorMsg, _ := response.Data["error"].(string)
		http.Error(w, fmt.Sprintf("Agent failed to update interface: %s", errorMsg), http.StatusInternalServerError)
		return
	}

	log.Printf("SUCCESS: Agent %s updated interface %s", req.AgentID, req.InterfaceName)

	// Log system activity event for interface update
	userEmail := r.Context().Value("user_email")
	userID := r.Context().Value("user_id")
	if userEmail == nil {
		userEmail = "system"
	}
	if userID == nil {
		userID = "system"
	}
	g.LogInterfaceUpdated(userID.(string), userEmail.(string), interfaceID, req.InterfaceName, nil)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Interface %s updated successfully", req.InterfaceName),
	})
}

// HandleDeleteInterface deletes interface via agent command
func (g *Gateway) HandleDeleteInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID := vars["id"]

	// Get interface details
	var agentID, interfaceName string
	err := g.dbManager.GetDB().QueryRow(
		"SELECT agent_id, interface_name FROM wireguard_interfaces WHERE id = $1",
		interfaceID,
	).Scan(&agentID, &interfaceName)

	if err == sql.ErrNoRows {
		http.Error(w, "Interface not found", http.StatusNotFound)
		return
	}

	if err != nil {
		http.Error(w, "Failed to retrieve interface", http.StatusInternalServerError)
		return
	}

	// Send stop command to agent
	agent := g.GetAgentByID(agentID)
	if agent == nil {
		http.Error(w, "Agent not found or not connected", http.StatusNotFound)
		return
	}

	commandMsg := GatewayMessage{
		Type:      "command",
		AgentID:   agentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command": "stop_wireguard_interface",
			"arguments": map[string]interface{}{
				"interface": interfaceName,
			},
		},
		RequestID: fmt.Sprintf("delete-interface-%s-%d", interfaceName, time.Now().Unix()),
	}

	response, err := g.sendCommandWithTimeout(agent, commandMsg, 30*time.Second)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to communicate with agent: %v", err), http.StatusInternalServerError)
		return
	}

	success, _ := response.Data["success"].(bool)
	if !success {
		errorMsg, _ := response.Data["error"].(string)
		http.Error(w, fmt.Sprintf("Agent failed to stop interface: %s", errorMsg), http.StatusInternalServerError)
		return
	}

	// Delete from database
	_, err = g.dbManager.GetDB().Exec("DELETE FROM wireguard_interfaces WHERE id = $1", interfaceID)
	if err != nil {
		log.Printf("ERROR: Failed to delete interface from database: %v", err)
		http.Error(w, "Failed to delete interface from database", http.StatusInternalServerError)
		return
	}

	log.Printf("SUCCESS: Deleted interface %s from agent %s", interfaceName, agentID)

	// Log system activity event for interface deletion
	userEmail := r.Context().Value("user_email")
	userID := r.Context().Value("user_id")
	if userEmail == nil {
		userEmail = "system"
	}
	if userID == nil {
		userID = "system"
	}
	g.LogInterfaceDeleted(userID.(string), userEmail.(string), interfaceID, interfaceName, agentID)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Interface %s deleted successfully", interfaceName),
	})
}

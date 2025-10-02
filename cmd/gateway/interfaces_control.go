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

// SendInterfaceControlCommand sends an interface control command with request tracking
func (g *Gateway) SendInterfaceControlCommand(agentID string, interfaceID int, interfaceName, commandType, userEmail string, command map[string]interface{}) (string, error) {
	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !exists {
		return "", ErrAgentNotFound
	}

	requestID := fmt.Sprintf("cmd-%d", time.Now().UnixNano())

	// Create command context for tracking
	cmdContext := &InterfaceCommandContext{
		RequestID:     requestID,
		InterfaceID:   interfaceID,
		InterfaceName: interfaceName,
		AgentID:       agentID,
		CommandType:   commandType,
		UserEmail:     userEmail,
		SentAt:        time.Now(),
		ResponseChan:  nil, // We don't wait for response in HTTP handler
	}

	// Register command for response tracking
	g.interfaceCommandsMutex.Lock()
	g.interfaceCommands[requestID] = cmdContext
	g.interfaceCommandsMutex.Unlock()

	// Send command to agent
	msg := GatewayMessage{
		Type:      MessageTypeCommand,
		Timestamp: time.Now(),
		Data:      command,
		RequestID: requestID,
	}

	err := agent.SendCommand(msg)
	if err != nil {
		// Remove from tracking if send failed
		g.interfaceCommandsMutex.Lock()
		delete(g.interfaceCommands, requestID)
		g.interfaceCommandsMutex.Unlock()
		return "", err
	}

	return requestID, nil
}

// logInterfaceControlEvent logs interface control events to database
func (g *Gateway) logInterfaceControlEvent(interfaceID int, interfaceName, agentID, eventType, userEmail string, success bool, errorMsg string, commandSent map[string]interface{}) {
	eventID := fmt.Sprintf("ifc-%s-%d", eventType, time.Now().UnixNano())

	commandJSON, _ := json.Marshal(commandSent)

	_, err := g.dbManager.GetDB().Exec(`
		INSERT INTO interface_control_events (
			event_id, interface_id, interface_name, agent_id, event_type,
			user_email, success, error_message, command_sent
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, eventID, interfaceID, interfaceName, agentID, eventType, userEmail, success, errorMsg, commandJSON)

	if err != nil {
		log.Printf("[ERROR] Failed to log interface control event: %v", err)
	} else {
		log.Printf("[INFO] gateway: EVENT [INTERFACE_%s] Interface %s | agent=%s, user=%s, success=%v",
			eventType, interfaceName, agentID, userEmail, success)
	}
}

// HandleStartInterface starts a WireGuard interface via agent command
func (g *Gateway) HandleStartInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID := vars["id"]

	// Get user info from context
	userEmail := r.Context().Value("user_email")
	if userEmail == nil {
		userEmail = "unknown"
	}

	// Get interface details
	var agentID, interfaceName string
	var dbInterfaceID int
	err := g.dbManager.GetDB().QueryRow(`
		SELECT id, agent_id, interface_name
		FROM wireguard_interfaces
		WHERE id = $1
	`, interfaceID).Scan(&dbInterfaceID, &agentID, &interfaceName)

	if err == sql.ErrNoRows {
		http.Error(w, "Interface not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("Error fetching interface: %v", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Send start command to agent with tracking
	command := map[string]interface{}{
		"command": "start_wireguard_interface",
		"arguments": map[string]interface{}{
			"interface": interfaceName,
		},
	}

	requestID, err := g.SendInterfaceControlCommand(agentID, dbInterfaceID, interfaceName, "start", userEmail.(string), command)
	success := err == nil
	errMsg := ""
	if err != nil {
		errMsg = err.Error()
		log.Printf("Error sending start command to agent %s: %v", agentID, err)
	}

	// Log event to database
	g.logInterfaceControlEvent(dbInterfaceID, interfaceName, agentID, "start", userEmail.(string), success, errMsg, command)

	if !success {
		http.Error(w, fmt.Sprintf("Failed to send command to agent: %v", err), http.StatusServiceUnavailable)
		return
	}

	// Log system activity event for interface start
	userID := r.Context().Value("user_id")
	if userID == nil {
		userID = "system"
	}
	g.LogInterfaceControlAction(userID.(string), userEmail.(string), fmt.Sprintf("%d", dbInterfaceID), interfaceName, "start", agentID, true)

	// DB status will be updated by handleInterfaceCommandResponse when agent responds
	log.Printf("[INFO] gateway: Waiting for agent response for request %s", requestID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Interface start command sent successfully",
	})
}

// HandleStopInterface stops a WireGuard interface via agent command
func (g *Gateway) HandleStopInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID := vars["id"]

	// Get user info from context
	userEmail := r.Context().Value("user_email")
	if userEmail == nil {
		userEmail = "unknown"
	}

	// Get interface details
	var agentID, interfaceName string
	var dbInterfaceID int
	err := g.dbManager.GetDB().QueryRow(`
		SELECT id, agent_id, interface_name
		FROM wireguard_interfaces
		WHERE id = $1
	`, interfaceID).Scan(&dbInterfaceID, &agentID, &interfaceName)

	if err == sql.ErrNoRows {
		http.Error(w, "Interface not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("Error fetching interface: %v", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Send stop command to agent with tracking
	command := map[string]interface{}{
		"command": "stop_wireguard_interface",
		"arguments": map[string]interface{}{
			"interface": interfaceName,
		},
	}

	requestID, err := g.SendInterfaceControlCommand(agentID, dbInterfaceID, interfaceName, "stop", userEmail.(string), command)
	success := err == nil
	errMsg := ""
	if err != nil {
		errMsg = err.Error()
		log.Printf("Error sending stop command to agent %s: %v", agentID, err)
	}

	// Log event to database
	g.logInterfaceControlEvent(dbInterfaceID, interfaceName, agentID, "stop", userEmail.(string), success, errMsg, command)

	if !success {
		http.Error(w, fmt.Sprintf("Failed to send command to agent: %v", err), http.StatusServiceUnavailable)
		return
	}

	// Log system activity event for interface stop
	userID := r.Context().Value("user_id")
	if userID == nil {
		userID = "system"
	}
	g.LogInterfaceControlAction(userID.(string), userEmail.(string), fmt.Sprintf("%d", dbInterfaceID), interfaceName, "stop", agentID, true)

	// DB status will be updated by handleInterfaceCommandResponse when agent responds
	log.Printf("[INFO] gateway: Waiting for agent response for request %s", requestID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Interface stop command sent successfully",
	})
}

// HandleRestartInterface restarts a WireGuard interface via agent command
func (g *Gateway) HandleRestartInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID := vars["id"]

	// Get user info from context
	userEmail := r.Context().Value("user_email")
	if userEmail == nil {
		userEmail = "unknown"
	}

	// Get interface details
	var agentID, interfaceName string
	var dbInterfaceID int
	err := g.dbManager.GetDB().QueryRow(`
		SELECT id, agent_id, interface_name
		FROM wireguard_interfaces
		WHERE id = $1
	`, interfaceID).Scan(&dbInterfaceID, &agentID, &interfaceName)

	if err == sql.ErrNoRows {
		http.Error(w, "Interface not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("Error fetching interface: %v", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Send restart command to agent
	command := map[string]interface{}{
		"command": "restart_wireguard_interface",
		"arguments": map[string]interface{}{
			"interface": interfaceName,
		},
	}

	requestID, err := g.SendInterfaceControlCommand(agentID, dbInterfaceID, interfaceName, "restart", userEmail.(string), command)
	success := err == nil
	errMsg := ""
	if err != nil {
		errMsg = err.Error()
		log.Printf("Error sending restart command to agent %s: %v", agentID, err)
	}

	// Log event to database
	g.logInterfaceControlEvent(dbInterfaceID, interfaceName, agentID, "restart", userEmail.(string), success, errMsg, command)

	if !success {
		http.Error(w, fmt.Sprintf("Failed to send command to agent: %v", err), http.StatusServiceUnavailable)
		return
	}

	// Log system activity event for interface restart
	userID := r.Context().Value("user_id")
	if userID == nil {
		userID = "system"
	}
	g.LogInterfaceControlAction(userID.(string), userEmail.(string), fmt.Sprintf("%d", dbInterfaceID), interfaceName, "restart", agentID, true)

	// DB status will be updated by handleInterfaceCommandResponse when agent responds
	log.Printf("[INFO] gateway: Waiting for agent response for request %s", requestID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Interface restart command sent successfully",
	})
}

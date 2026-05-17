package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
	"net/http"
	"sync"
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
func (g *Gateway) logInterfaceControlEvent(ctx context.Context, interfaceID int, interfaceName, agentID, eventType, userEmail string, success bool, errorMsg string, commandSent map[string]interface{}) {
	eventID := fmt.Sprintf("ifc-%s-%d", eventType, time.Now().UnixNano())

	commandJSON, _ := json.Marshal(commandSent)

	_, err := g.dbManager.GetDB().ExecContext(ctx, `
		INSERT INTO interface_control_events (
			event_id, interface_id, interface_name, agent_id, event_type,
			user_email, success, error_message, command_sent
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, eventID, interfaceID, interfaceName, agentID, eventType, userEmail, success, errorMsg, commandJSON)

	if err != nil {
		logger.Error("Failed to log interface control event: %v", err)
	} else {
		logger.Info("gateway: EVENT [INTERFACE_%s] Interface %s | agent=%s, user=%s, success=%v",
			eventType, interfaceName, agentID, userEmail, success)
	}
}

// HandleStartInterface starts a WireGuard interface via agent command
// For overlay_providers interfaces, activates all peer namespaces instead
func (g *Gateway) HandleStartInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID := vars["id"]

	// Get user info from context
	userEmail := r.Context().Value("user_email")
	if userEmail == nil {
		userEmail = "unknown"
	}

	// Get interface details including interface_role
	var agentID, interfaceName string
	var interfaceRole sql.NullString
	var dbInterfaceID int
	err := g.dbManager.GetDB().QueryRowContext(r.Context(), `
		SELECT id, agent_id, interface_name, interface_role
		FROM wireguard_interfaces
		WHERE id = $1
	`, interfaceID).Scan(&dbInterfaceID, &agentID, &interfaceName, &interfaceRole)

	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}
	if err != nil {
		logger.Info("Error fetching interface: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Database error", nil)
		return
	}

	// Check if this is an overlay_providers interface - activate all peers
	if interfaceRole.Valid && interfaceRole.String == "overlay_providers" {
		g.handleStartOverlayProviders(w, r, dbInterfaceID, interfaceName, agentID, userEmail.(string))
		return
	}

	// Standard interface: Send start command to agent with tracking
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
		logger.Info("Error sending start command to agent %s: %v", agentID, err)
	}

	// Log event to database
	g.logInterfaceControlEvent(r.Context(), dbInterfaceID, interfaceName, agentID, "start", userEmail.(string), success, errMsg, command)

	if !success {
		respondWithError(w, http.StatusServiceUnavailable, "Failed to send command to agent", err)
		return
	}

	// Log system activity event for interface start
	userID := r.Context().Value("user_id")
	if userID == nil {
		userID = "system"
	}
	g.LogInterfaceControlAction(userID.(string), userEmail.(string), fmt.Sprintf("%d", dbInterfaceID), interfaceName, "start", agentID, true)

	// DB status will be updated by handleInterfaceCommandResponse when agent responds
	logger.Info("gateway: Waiting for agent response for request %s", requestID)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Interface start command sent successfully",
	})
}

// handleStartOverlayProviders activates all peers for an overlay_providers interface
func (g *Gateway) handleStartOverlayProviders(w http.ResponseWriter, r *http.Request, interfaceID int, interfaceName, agentID, userEmail string) {
	ctx := r.Context()
	db := g.dbManager.GetDB()

	// Get all peers for this interface
	rows, err := db.QueryContext(ctx, `
		SELECT id, peer_name FROM wireguard_peers
		WHERE interface_id = $1
		ORDER BY peer_name
	`, interfaceID)
	if err != nil {
		logger.Error("Failed to get peers for overlay interface %d: %v", interfaceID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get peers", nil)
		return
	}
	defer rows.Close()

	type peerInfo struct {
		ID   int
		Name string
	}
	var peers []peerInfo
	for rows.Next() {
		var p peerInfo
		if err := rows.Scan(&p.ID, &p.Name); err != nil {
			continue
		}
		peers = append(peers, p)
	}

	if len(peers) == 0 {
		logger.Info("No peers to activate for overlay interface %s", interfaceName)
		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, map[string]interface{}{
			"success": true,
			"message": "No peers to activate",
			"peers":   0,
		})
		return
	}

	logger.Info("Starting %d peers for overlay interface %s", len(peers), interfaceName)

	// Create namespace manager
	getDB := func() *sql.DB { return g.dbManager.GetDB() }
	namespaceManager := NewOverlayNamespaceManager(getDB, g)

	// Activate peers concurrently with a limit
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, 3) // Max 3 concurrent activations
	results := make(chan struct {
		peerName string
		success  bool
		err      error
	}, len(peers))

	for _, peer := range peers {
		wg.Add(1)
		go func(p peerInfo) {
			defer wg.Done()
			semaphore <- struct{}{}        // Acquire
			defer func() { <-semaphore }() // Release

			err := namespaceManager.ActivatePeerNamespace(ctx, p.ID, interfaceID)
			results <- struct {
				peerName string
				success  bool
				err      error
			}{p.Name, err == nil, err}
		}(peer)
	}

	// Wait for all goroutines to complete
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results
	var activated, failed int
	var errors []string
	for result := range results {
		if result.success {
			activated++
			logger.Info("Activated peer %s", result.peerName)
		} else {
			failed++
			errors = append(errors, fmt.Sprintf("%s: %v", result.peerName, result.err))
			logger.Error("Failed to activate peer %s: %v", result.peerName, result.err)
		}
	}

	// Update interface status based on results
	newStatus := "active"
	if activated == 0 {
		newStatus = "error"
	} else if failed > 0 {
		newStatus = "degraded"
	}
	_, _ = db.ExecContext(ctx, `UPDATE wireguard_interfaces SET status = $1 WHERE id = $2`, newStatus, interfaceID)

	// Log event
	g.logInterfaceControlEvent(ctx, interfaceID, interfaceName, agentID, "start_overlay", userEmail, failed == 0,
		fmt.Sprintf("activated: %d, failed: %d", activated, failed), nil)

	// Log system activity
	userID := r.Context().Value("user_id")
	if userID == nil {
		userID = "system"
	}
	g.LogInterfaceControlAction(userID.(string), userEmail, fmt.Sprintf("%d", interfaceID), interfaceName, "start_overlay", agentID, failed == 0)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":   failed == 0,
		"message":   fmt.Sprintf("Activated %d/%d peers", activated, len(peers)),
		"activated": activated,
		"failed":    failed,
		"errors":    errors,
		"status":    newStatus,
	})
}

// HandleStopInterface stops a WireGuard interface via agent command
// For overlay_providers interfaces, deactivates all peer namespaces instead
func (g *Gateway) HandleStopInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID := vars["id"]

	// Get user info from context
	userEmail := r.Context().Value("user_email")
	if userEmail == nil {
		userEmail = "unknown"
	}

	// Get interface details including interface_role
	var agentID, interfaceName string
	var interfaceRole sql.NullString
	var dbInterfaceID int
	err := g.dbManager.GetDB().QueryRowContext(r.Context(), `
		SELECT id, agent_id, interface_name, interface_role
		FROM wireguard_interfaces
		WHERE id = $1
	`, interfaceID).Scan(&dbInterfaceID, &agentID, &interfaceName, &interfaceRole)

	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}
	if err != nil {
		logger.Info("Error fetching interface: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Database error", nil)
		return
	}

	// Check if this is an overlay_providers interface - deactivate all peers
	if interfaceRole.Valid && interfaceRole.String == "overlay_providers" {
		g.handleStopOverlayProviders(w, r, dbInterfaceID, interfaceName, agentID, userEmail.(string))
		return
	}

	// Standard interface: Send stop command to agent with tracking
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
		logger.Info("Error sending stop command to agent %s: %v", agentID, err)
	}

	// Log event to database
	g.logInterfaceControlEvent(r.Context(), dbInterfaceID, interfaceName, agentID, "stop", userEmail.(string), success, errMsg, command)

	if !success {
		respondWithError(w, http.StatusServiceUnavailable, "Failed to send command to agent", err)
		return
	}

	// Log system activity event for interface stop
	userID := r.Context().Value("user_id")
	if userID == nil {
		userID = "system"
	}
	g.LogInterfaceControlAction(userID.(string), userEmail.(string), fmt.Sprintf("%d", dbInterfaceID), interfaceName, "stop", agentID, true)

	// DB status will be updated by handleInterfaceCommandResponse when agent responds
	logger.Info("gateway: Waiting for agent response for request %s", requestID)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Interface stop command sent successfully",
	})
}

// handleStopOverlayProviders deactivates all peers for an overlay_providers interface
func (g *Gateway) handleStopOverlayProviders(w http.ResponseWriter, r *http.Request, interfaceID int, interfaceName, agentID, userEmail string) {
	ctx := r.Context()
	db := g.dbManager.GetDB()

	// Get all peers with active namespaces for this interface
	rows, err := db.QueryContext(ctx, `
		SELECT id, peer_name FROM wireguard_peers
		WHERE interface_id = $1 AND network_namespace IS NOT NULL
		ORDER BY peer_name
	`, interfaceID)
	if err != nil {
		logger.Error("Failed to get peers for overlay interface %d: %v", interfaceID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get peers", nil)
		return
	}
	defer rows.Close()

	type peerInfo struct {
		ID   int
		Name string
	}
	var peers []peerInfo
	for rows.Next() {
		var p peerInfo
		if err := rows.Scan(&p.ID, &p.Name); err != nil {
			continue
		}
		peers = append(peers, p)
	}

	if len(peers) == 0 {
		logger.Info("No active peers to deactivate for overlay interface %s", interfaceName)
		// Update interface status to inactive
		_, _ = db.ExecContext(ctx, `UPDATE wireguard_interfaces SET status = 'inactive' WHERE id = $1`, interfaceID)
		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, map[string]interface{}{
			"success": true,
			"message": "No active peers to deactivate",
			"peers":   0,
		})
		return
	}

	logger.Info("Stopping %d peers for overlay interface %s", len(peers), interfaceName)

	// Create namespace manager
	getDB := func() *sql.DB { return g.dbManager.GetDB() }
	namespaceManager := NewOverlayNamespaceManager(getDB, g)

	// Deactivate peers concurrently with a limit
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, 3) // Max 3 concurrent deactivations
	results := make(chan struct {
		peerName string
		success  bool
		err      error
	}, len(peers))

	for _, peer := range peers {
		wg.Add(1)
		go func(p peerInfo) {
			defer wg.Done()
			semaphore <- struct{}{}        // Acquire
			defer func() { <-semaphore }() // Release

			err := namespaceManager.DeactivatePeerNamespace(ctx, p.ID, interfaceID)
			results <- struct {
				peerName string
				success  bool
				err      error
			}{p.Name, err == nil, err}
		}(peer)
	}

	// Wait for all goroutines to complete
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results
	var deactivated, failed int
	var errors []string
	for result := range results {
		if result.success {
			deactivated++
			logger.Info("Deactivated peer %s", result.peerName)
		} else {
			failed++
			errors = append(errors, fmt.Sprintf("%s: %v", result.peerName, result.err))
			logger.Error("Failed to deactivate peer %s: %v", result.peerName, result.err)
		}
	}

	// Update interface status
	_, _ = db.ExecContext(ctx, `UPDATE wireguard_interfaces SET status = 'inactive' WHERE id = $1`, interfaceID)

	// Log event
	g.logInterfaceControlEvent(ctx, interfaceID, interfaceName, agentID, "stop_overlay", userEmail, failed == 0,
		fmt.Sprintf("deactivated: %d, failed: %d", deactivated, failed), nil)

	// Log system activity
	userID := r.Context().Value("user_id")
	if userID == nil {
		userID = "system"
	}
	g.LogInterfaceControlAction(userID.(string), userEmail, fmt.Sprintf("%d", interfaceID), interfaceName, "stop_overlay", agentID, failed == 0)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":     failed == 0,
		"message":     fmt.Sprintf("Deactivated %d/%d peers", deactivated, len(peers)),
		"deactivated": deactivated,
		"failed":      failed,
		"errors":      errors,
	})
}

// HandleRestartInterface restarts a WireGuard interface via agent command
// For overlay_providers interfaces, restarts all peer namespaces
func (g *Gateway) HandleRestartInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID := vars["id"]

	// Get user info from context
	userEmail := r.Context().Value("user_email")
	if userEmail == nil {
		userEmail = "unknown"
	}

	// Get interface details including interface_role
	var agentID, interfaceName string
	var interfaceRole sql.NullString
	var dbInterfaceID int
	var obfuscationEnabled bool
	err := g.dbManager.GetDB().QueryRowContext(r.Context(), `
		SELECT id, agent_id, interface_name, interface_role,
		       COALESCE(obfuscation_enabled, false)
		FROM wireguard_interfaces
		WHERE id = $1
	`, interfaceID).Scan(&dbInterfaceID, &agentID, &interfaceName, &interfaceRole, &obfuscationEnabled)

	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}
	if err != nil {
		logger.Info("Error fetching interface: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Database error", nil)
		return
	}

	// Check if this is an overlay_providers interface - restart all peers
	if interfaceRole.Valid && interfaceRole.String == "overlay_providers" {
		g.handleRestartOverlayProviders(w, r, dbInterfaceID, interfaceName, agentID, userEmail.(string))
		return
	}

	// Standard interface: Send restart command to agent. obfuscation_enabled
	// lets the agent pick awg-quick vs wg-quick (AmneziaWG vs vanilla WG).
	command := map[string]interface{}{
		"command": "restart_wireguard_interface",
		"arguments": map[string]interface{}{
			"interface":           interfaceName,
			"obfuscation_enabled": obfuscationEnabled,
		},
	}

	requestID, err := g.SendInterfaceControlCommand(agentID, dbInterfaceID, interfaceName, "restart", userEmail.(string), command)
	success := err == nil
	errMsg := ""
	if err != nil {
		errMsg = err.Error()
		logger.Info("Error sending restart command to agent %s: %v", agentID, err)
	}

	// Log event to database
	g.logInterfaceControlEvent(r.Context(), dbInterfaceID, interfaceName, agentID, "restart", userEmail.(string), success, errMsg, command)

	if !success {
		respondWithError(w, http.StatusServiceUnavailable, "Failed to send command to agent", err)
		return
	}

	// Log system activity event for interface restart
	userID := r.Context().Value("user_id")
	if userID == nil {
		userID = "system"
	}
	g.LogInterfaceControlAction(userID.(string), userEmail.(string), fmt.Sprintf("%d", dbInterfaceID), interfaceName, "restart", agentID, true)

	// DB status will be updated by handleInterfaceCommandResponse when agent responds
	logger.Info("gateway: Waiting for agent response for request %s", requestID)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Interface restart command sent successfully",
	})
}

// handleRestartOverlayProviders restarts all peers for an overlay_providers interface
func (g *Gateway) handleRestartOverlayProviders(w http.ResponseWriter, r *http.Request, interfaceID int, interfaceName, agentID, userEmail string) {
	ctx := r.Context()
	db := g.dbManager.GetDB()

	// Get all peers for this interface (restart all, not just active ones)
	rows, err := db.QueryContext(ctx, `
		SELECT id, peer_name, network_namespace FROM wireguard_peers
		WHERE interface_id = $1
		ORDER BY peer_name
	`, interfaceID)
	if err != nil {
		logger.Error("Failed to get peers for overlay interface %d: %v", interfaceID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get peers", nil)
		return
	}
	defer rows.Close()

	type peerInfo struct {
		ID        int
		Name      string
		Namespace sql.NullString
	}
	var peers []peerInfo
	for rows.Next() {
		var p peerInfo
		if err := rows.Scan(&p.ID, &p.Name, &p.Namespace); err != nil {
			continue
		}
		peers = append(peers, p)
	}

	if len(peers) == 0 {
		logger.Info("No peers to restart for overlay interface %s", interfaceName)
		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, map[string]interface{}{
			"success": true,
			"message": "No peers to restart",
			"peers":   0,
		})
		return
	}

	logger.Info("Restarting %d peers for overlay interface %s", len(peers), interfaceName)

	// Create namespace manager
	getDB := func() *sql.DB { return g.dbManager.GetDB() }
	namespaceManager := NewOverlayNamespaceManager(getDB, g)

	// Restart peers sequentially (deactivate then activate) with concurrency limit
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, 2) // Max 2 concurrent restarts
	results := make(chan struct {
		peerName string
		success  bool
		err      error
	}, len(peers))

	for _, peer := range peers {
		wg.Add(1)
		go func(p peerInfo) {
			defer wg.Done()
			semaphore <- struct{}{}        // Acquire
			defer func() { <-semaphore }() // Release

			// If peer has active namespace, deactivate first
			if p.Namespace.Valid && p.Namespace.String != "" {
				if err := namespaceManager.DeactivatePeerNamespace(ctx, p.ID, interfaceID); err != nil {
					logger.Warning("Failed to deactivate peer %s during restart: %v", p.Name, err)
					// Continue anyway - namespace might already be gone
				}
			}

			// Activate peer
			err := namespaceManager.ActivatePeerNamespace(ctx, p.ID, interfaceID)
			results <- struct {
				peerName string
				success  bool
				err      error
			}{p.Name, err == nil, err}
		}(peer)
	}

	// Wait for all goroutines to complete
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results
	var restarted, failed int
	var errors []string
	for result := range results {
		if result.success {
			restarted++
			logger.Info("Restarted peer %s", result.peerName)
		} else {
			failed++
			errors = append(errors, fmt.Sprintf("%s: %v", result.peerName, result.err))
			logger.Error("Failed to restart peer %s: %v", result.peerName, result.err)
		}
	}

	// Update interface status based on results
	newStatus := "active"
	if restarted == 0 {
		newStatus = "error"
	} else if failed > 0 {
		newStatus = "degraded"
	}
	_, _ = db.ExecContext(ctx, `UPDATE wireguard_interfaces SET status = $1 WHERE id = $2`, newStatus, interfaceID)

	// Log event
	g.logInterfaceControlEvent(ctx, interfaceID, interfaceName, agentID, "restart_overlay", userEmail, failed == 0,
		fmt.Sprintf("restarted: %d, failed: %d", restarted, failed), nil)

	// Log system activity
	userID := r.Context().Value("user_id")
	if userID == nil {
		userID = "system"
	}
	g.LogInterfaceControlAction(userID.(string), userEmail, fmt.Sprintf("%d", interfaceID), interfaceName, "restart_overlay", agentID, failed == 0)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":   failed == 0,
		"message":   fmt.Sprintf("Restarted %d/%d peers", restarted, len(peers)),
		"restarted": restarted,
		"failed":    failed,
		"errors":    errors,
		"status":    newStatus,
	})
}

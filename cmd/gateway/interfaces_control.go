package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// interfaceControlResultStatus maps a tracked interface-control command to the wireguard_interfaces.status
// the interface has once the agent CONFIRMS the command succeeded. It mirrors
// handleInterfaceCommandResponse's switch verbatim -- a restart ends up active,
// exactly as the legacy path recorded it.
var interfaceControlResultStatus = map[CommandType]string{
	CommandTypeInterfaceStart:   "active",
	CommandTypeInterfaceStop:    "inactive",
	CommandTypeInterfaceRestart: "active",
}

// dispatchTrackedInterfaceControl dispatches a WireGuard interface start / stop /
// restart on the TRACKED path, replacing the fire-and-forget
// SendInterfaceControlCommand the three operator handlers used to call.
//
// WHY THIS IS NOT A DROP-IN OF THE OLD FUNCTION: the legacy path registered an
// InterfaceCommandContext keyed by requestID with ResponseChan explicitly set to
// nil ("we don't wait for response in HTTP handler"). That context existed only
// so handleInterfaceCommandResponse could later write the interface status. A
// tracked command reports its outcome keyed by command_id instead, so the
// requestID-keyed handler never fires for it -- the status write is re-homed onto
// finalizeTrackedInterfaceControl, exactly as peer.remove's row delete was.
//
// The payload carries the keys the agent handlers actually read:
// getInterfaceNameFromArgs accepts `interface`, and restartWireguardInterface
// additionally reads `obfuscation_enabled` to choose awg-quick over wg-quick.
// start/stop deliberately do NOT carry it -- their handlers hardcode wg-quick and
// sending it would imply a discriminant they do not honour.
//
// interface_id is stamped into Metadata so the completion hook can correlate the
// outcome back to the row whose status it must write.
func (g *Gateway) dispatchTrackedInterfaceControl(
	ctx context.Context,
	commandType CommandType,
	agentID string,
	interfaceID int,
	interfaceName string,
	payload CommandPayload,
	userID, userEmail string,
) (*Command, error) {
	cmd, err := g.DispatchTrackedCommand(ctx, TrackedDispatchRequest{
		CommandType: commandType,
		Payload:     payload,
		AgentID:     agentID,
		UserID:      userID,
		Username:    userEmail,
	})
	// cmd is non-nil whenever the command was persisted (including the
	// offline-agent error path); it is nil only on a persistence failure.
	if cmd != nil {
		cmd.Metadata["interface_id"] = interfaceID
		cmd.Metadata["interface_name"] = interfaceName
	}
	return cmd, err
}

// finalizeTrackedInterfaceControl is the CommandTracker completion hook for the
// tracked WireGuard interface-control commands. It re-homes the status write of
// handleInterfaceCommandResponse onto the command-completion path.
//
//   - success: write the resulting status, exactly as the legacy responder did.
//   - failure: write nothing and log the failure, exactly as the legacy responder
//     did (its else-branch only logged). The status therefore keeps describing
//     the last state the agent actually confirmed, instead of a state we merely
//     asked for. A timeout never reaches this hook at all (see CompleteCommand),
//     which yields the same "do not claim an unconfirmed state" behaviour.
//
// It is a no-op for every other command type.
func (g *Gateway) finalizeTrackedInterfaceControl(cmd *Command) {
	if cmd == nil {
		return
	}
	newStatus, isInterfaceControl := interfaceControlResultStatus[cmd.CommandType]
	if !isInterfaceControl {
		return
	}

	interfaceName, _ := cmd.Metadata["interface_name"].(string)

	if cmd.Success == nil || !*cmd.Success {
		logger.Error("gateway: Interface %s %s command failed: %s",
			interfaceName, cmd.CommandType, cmd.ErrorMessage)
		return
	}

	interfaceID, ok := metadataInterfaceID(cmd.Metadata)
	if !ok {
		logger.Error("finalizeTrackedInterfaceControl: tracked %s %s has no interface_id in metadata; cannot update status",
			cmd.CommandType, cmd.ID)
		return
	}

	if g.dbManager == nil || g.dbManager.GetDB() == nil {
		logger.Error("finalizeTrackedInterfaceControl: database unavailable, cannot update status of interface %d", interfaceID)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := repository.NewWireGuardSQL(g.dbManager.GetDB()).
		SetInterfaceStatusTouch(ctx, newStatus, interfaceID); err != nil {
		logger.Error("Failed to update interface status after %s: %v", cmd.CommandType, err)
		return
	}

	logger.Info("gateway: Interface %s status updated to %s after successful %s",
		interfaceName, newStatus, cmd.CommandType)
}

// metadataInterfaceID extracts the interface_id that
// dispatchTrackedInterfaceControl stamped into a command's metadata, tolerating
// both the in-memory int and the number types a JSON round-trip through the
// commands table produces.
func metadataInterfaceID(metadata map[string]interface{}) (int, bool) {
	if metadata == nil {
		return 0, false
	}
	switch v := metadata["interface_id"].(type) {
	case int:
		return v, true
	case int64:
		return int(v), true
	case float64:
		return int(v), true
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return int(n), true
		}
	}
	return 0, false
}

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

	err := repository.NewInterfaceControlSQL(g.dbManager.GetDB()).InsertInterfaceControlEvent(ctx,
		eventID, interfaceID, interfaceName, agentID, eventType, userEmail, success, errorMsg, commandJSON)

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
	userEmail := r.Context().Value(ctxKeyUserEmail)
	if userEmail == nil {
		userEmail = "unknown"
	}

	// Get interface details including interface_role
	var agentID, interfaceName string
	var interfaceRole sql.NullString
	var dbInterfaceID int
	err := repository.NewInterfaceControlSQL(g.dbManager.GetDB()).
		GetInterfaceControlDetailsRow(r.Context(), interfaceID).
		Scan(&dbInterfaceID, &agentID, &interfaceName, &interfaceRole)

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

	// Standard interface: send the start command on the TRACKED path. The payload
	// carries the `interface` spelling getInterfaceNameFromArgs reads; command is
	// retained verbatim for the interface-control event log, whose stored JSON
	// shape operators and existing rows depend on.
	command := map[string]interface{}{
		"command": "start_wireguard_interface",
		"arguments": map[string]interface{}{
			"interface": interfaceName,
		},
	}

	userID := r.Context().Value(ctxKeyUserID)
	if userID == nil {
		userID = "system"
	}

	_, err = g.dispatchTrackedInterfaceControl(
		r.Context(), CommandTypeInterfaceStart, agentID, dbInterfaceID, interfaceName,
		CommandPayload{"interface": interfaceName},
		userID.(string), userEmail.(string),
	)
	success := err == nil
	errMsg := ""
	if err != nil {
		errMsg = err.Error()
		logger.Info("Error sending start command to agent %s: %v", agentID, err)
	}

	// Log event to database
	g.logInterfaceControlEvent(r.Context(), dbInterfaceID, interfaceName, agentID, "start", userEmail.(string), success, errMsg, command)

	if !success {
		if isAgentOffline(err) {
			respondSiteOffline(w)
			return
		}
		respondWithError(w, http.StatusServiceUnavailable, "Failed to send command to agent", err)
		return
	}

	// Log system activity event for interface start
	g.LogInterfaceControlAction(userID.(string), userEmail.(string), fmt.Sprintf("%d", dbInterfaceID), interfaceName, "start", agentID, true)

	// DB status is written by finalizeTrackedInterfaceControl when the agent
	// reports the tracked outcome (the requestID-keyed responder never fires for
	// a tracked command).
	logger.Info("gateway: Waiting for agent response for interface %s start", interfaceName)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Interface start command sent successfully",
	})
}

// handleStartOverlayProviders activates all peers for an overlay_providers interface
func (g *Gateway) handleStartOverlayProviders(w http.ResponseWriter, r *http.Request, interfaceID int, interfaceName, agentID, userEmail string) {
	ctx := r.Context()

	// Get all peers for this interface
	rows, err := repository.NewInterfaceControlSQL(g.dbManager.GetDB()).ListInterfacePeersRows(ctx, interfaceID)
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
	if err := rows.Err(); err != nil {
		logger.Error("Failed to get peers for overlay interface %d: %v", interfaceID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get peers", nil)
		return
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
	_ = repository.NewWireGuardSQL(g.dbManager.GetDB()).SetInterfaceStatus(ctx, interfaceID, newStatus)

	// Log event
	g.logInterfaceControlEvent(ctx, interfaceID, interfaceName, agentID, "start_overlay", userEmail, failed == 0,
		fmt.Sprintf("activated: %d, failed: %d", activated, failed), nil)

	// Log system activity
	userID := r.Context().Value(ctxKeyUserID)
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
	userEmail := r.Context().Value(ctxKeyUserEmail)
	if userEmail == nil {
		userEmail = "unknown"
	}

	// Get interface details including interface_role
	var agentID, interfaceName string
	var interfaceRole sql.NullString
	var dbInterfaceID int
	err := repository.NewInterfaceControlSQL(g.dbManager.GetDB()).
		GetInterfaceControlDetailsRow(r.Context(), interfaceID).
		Scan(&dbInterfaceID, &agentID, &interfaceName, &interfaceRole)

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

	// Standard interface: send the stop command on the TRACKED path. command is
	// retained verbatim for the interface-control event log.
	command := map[string]interface{}{
		"command": "stop_wireguard_interface",
		"arguments": map[string]interface{}{
			"interface": interfaceName,
		},
	}

	userID := r.Context().Value(ctxKeyUserID)
	if userID == nil {
		userID = "system"
	}

	_, err = g.dispatchTrackedInterfaceControl(
		r.Context(), CommandTypeInterfaceStop, agentID, dbInterfaceID, interfaceName,
		CommandPayload{"interface": interfaceName},
		userID.(string), userEmail.(string),
	)
	success := err == nil
	errMsg := ""
	if err != nil {
		errMsg = err.Error()
		logger.Info("Error sending stop command to agent %s: %v", agentID, err)
	}

	// Log event to database
	g.logInterfaceControlEvent(r.Context(), dbInterfaceID, interfaceName, agentID, "stop", userEmail.(string), success, errMsg, command)

	if !success {
		if isAgentOffline(err) {
			respondSiteOffline(w)
			return
		}
		respondWithError(w, http.StatusServiceUnavailable, "Failed to send command to agent", err)
		return
	}

	// Log system activity event for interface stop
	g.LogInterfaceControlAction(userID.(string), userEmail.(string), fmt.Sprintf("%d", dbInterfaceID), interfaceName, "stop", agentID, true)

	// DB status is written by finalizeTrackedInterfaceControl on the tracked
	// completion.
	logger.Info("gateway: Waiting for agent response for interface %s stop", interfaceName)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Interface stop command sent successfully",
	})
}

// handleStopOverlayProviders deactivates all peers for an overlay_providers interface
func (g *Gateway) handleStopOverlayProviders(w http.ResponseWriter, r *http.Request, interfaceID int, interfaceName, agentID, userEmail string) {
	ctx := r.Context()

	// Get all peers with active namespaces for this interface
	rows, err := repository.NewInterfaceControlSQL(g.dbManager.GetDB()).ListInterfacePeersWithNamespaceRows(ctx, interfaceID)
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
	if err := rows.Err(); err != nil {
		logger.Error("Failed to get peers for overlay interface %d: %v", interfaceID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get peers", nil)
		return
	}

	if len(peers) == 0 {
		logger.Info("No active peers to deactivate for overlay interface %s", interfaceName)
		// Update interface status to inactive
		_ = repository.NewWireGuardSQL(g.dbManager.GetDB()).SetInterfaceStatus(ctx, interfaceID, "inactive")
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
	_ = repository.NewWireGuardSQL(g.dbManager.GetDB()).SetInterfaceStatus(ctx, interfaceID, "inactive")

	// Log event
	g.logInterfaceControlEvent(ctx, interfaceID, interfaceName, agentID, "stop_overlay", userEmail, failed == 0,
		fmt.Sprintf("deactivated: %d, failed: %d", deactivated, failed), nil)

	// Log system activity
	userID := r.Context().Value(ctxKeyUserID)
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
	userEmail := r.Context().Value(ctxKeyUserEmail)
	if userEmail == nil {
		userEmail = "unknown"
	}

	// Get interface details including interface_role
	var agentID, interfaceName string
	var interfaceRole sql.NullString
	var dbInterfaceID int
	var obfuscationEnabled bool
	err := repository.NewInterfaceControlSQL(g.dbManager.GetDB()).
		GetInterfaceControlDetailsWithObfuscationRow(r.Context(), interfaceID).
		Scan(&dbInterfaceID, &agentID, &interfaceName, &interfaceRole, &obfuscationEnabled)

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

	userID := r.Context().Value(ctxKeyUserID)
	if userID == nil {
		userID = "system"
	}

	// obfuscation_enabled is carried through verbatim: restartWireguardInterface
	// reads it to pick awg-quick over wg-quick.
	_, err = g.dispatchTrackedInterfaceControl(
		r.Context(), CommandTypeInterfaceRestart, agentID, dbInterfaceID, interfaceName,
		CommandPayload{
			"interface":           interfaceName,
			"obfuscation_enabled": obfuscationEnabled,
		},
		userID.(string), userEmail.(string),
	)
	success := err == nil
	errMsg := ""
	if err != nil {
		errMsg = err.Error()
		logger.Info("Error sending restart command to agent %s: %v", agentID, err)
	}

	// Log event to database
	g.logInterfaceControlEvent(r.Context(), dbInterfaceID, interfaceName, agentID, "restart", userEmail.(string), success, errMsg, command)

	if !success {
		if isAgentOffline(err) {
			respondSiteOffline(w)
			return
		}
		respondWithError(w, http.StatusServiceUnavailable, "Failed to send command to agent", err)
		return
	}

	// Log system activity event for interface restart
	g.LogInterfaceControlAction(userID.(string), userEmail.(string), fmt.Sprintf("%d", dbInterfaceID), interfaceName, "restart", agentID, true)

	// DB status is written by finalizeTrackedInterfaceControl on the tracked
	// completion.
	logger.Info("gateway: Waiting for agent response for interface %s restart", interfaceName)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Interface restart command sent successfully",
	})
}

// handleRestartOverlayProviders restarts all peers for an overlay_providers interface
func (g *Gateway) handleRestartOverlayProviders(w http.ResponseWriter, r *http.Request, interfaceID int, interfaceName, agentID, userEmail string) {
	ctx := r.Context()

	// Get all peers for this interface (restart all, not just active ones)
	rows, err := repository.NewInterfaceControlSQL(g.dbManager.GetDB()).ListInterfacePeersAndNamespaceRows(ctx, interfaceID)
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
	if err := rows.Err(); err != nil {
		logger.Error("Failed to get peers for overlay interface %d: %v", interfaceID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get peers", nil)
		return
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
	_ = repository.NewWireGuardSQL(g.dbManager.GetDB()).SetInterfaceStatus(ctx, interfaceID, newStatus)

	// Log event
	g.logInterfaceControlEvent(ctx, interfaceID, interfaceName, agentID, "restart_overlay", userEmail, failed == 0,
		fmt.Sprintf("restarted: %d, failed: %d", restarted, failed), nil)

	// Log system activity
	userID := r.Context().Value(ctxKeyUserID)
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

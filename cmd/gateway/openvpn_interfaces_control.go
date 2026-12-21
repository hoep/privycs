package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// ============================================================================
// OpenVPN Interface Control API Handlers
// ============================================================================

// openvpnControlContext holds common context for control operations
type openvpnControlContext struct {
	InterfaceID   int
	Interface     *OpenVPNInterface
	Agent         *AgentConnection
	Repository    *OpenVPNInterfacesRepository
	CommandType   string
	SuccessStatus string
	// UserEmail is the acting operator, captured at prepare time. The tracked
	// dispatch needs it: Command.Validate rejects an empty user id/username, and
	// an audit trail that says "system" for an operator action is worthless.
	UserEmail string
	// UserID is the operator's users.id (or "system"), recorded as the
	// tracked command's initiated_by_user_id.
	UserID string
}

// prepareOpenVPNControlContext extracts and validates common control operation parameters
func (g *Gateway) prepareOpenVPNControlContext(w http.ResponseWriter, r *http.Request, commandType string) (*openvpnControlContext, bool) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return nil, false
	}

	repo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := repo.GetByID(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return nil, false
	}
	if err != nil {
		logger.Error("Failed to get interface %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
		return nil, false
	}

	agent := g.GetAgentByID(iface.AgentID)
	if agent == nil {
		respondSiteOffline(w)
		return nil, false
	}

	// Resolve the operator the same way logOpenVPNControlEvent does, so the
	// tracked command's audit fields agree with the control-event row.
	userEmail := "system"
	if email, ok := r.Context().Value(ctxKeyUserEmail).(string); ok && email != "" {
		userEmail = email
	}

	return &openvpnControlContext{
		InterfaceID: id,
		Interface:   iface,
		Agent:       agent,
		Repository:  repo,
		CommandType: commandType,
		UserEmail:   userEmail,
		UserID:      commandInitiatorID(r),
	}, true
}

// openvpnControlCommandTypes maps the legacy openvpn_* command string the
// control handlers already carry in openvpnControlContext.CommandType to its
// tracked CommandType.
//
// openvpn_status and openvpn_set_autostart are deliberately absent: they do not
// reach this dispatch site at all -- they use the AWAITED sendCommandWithTimeout /
// sendAgentCommand paths, which already deliver an outcome to the caller and are
// therefore not fire-and-forget holes.
var openvpnControlCommandTypes = map[string]CommandType{
	"openvpn_start":   CommandTypeOpenVPNStart,
	"openvpn_stop":    CommandTypeOpenVPNStop,
	"openvpn_restart": CommandTypeOpenVPNRestart,
	"openvpn_reload":  CommandTypeOpenVPNReload,
}

// openvpnControlRollbackStatus maps a tracked OpenVPN control command to the
// openvpn_interfaces.status that is TRUE when the agent reports the command
// FAILED. Only the verbs that change the service's run state have one: a failed
// start means the service is not running, a failed stop means it still is. A
// failed restart or reload leaves the service in an indeterminate state that this
// gateway cannot infer, so neither appears here and neither rewrites the status.
var openvpnControlRollbackStatus = map[CommandType]string{
	CommandTypeOpenVPNStart: "inactive",
	CommandTypeOpenVPNStop:  "active",
}

// sendOpenVPNControlCommand dispatches an OpenVPN service-control command on the
// TRACKED path, replacing the detached-goroutine agent.SendMessage this function
// used to do.
//
// WHAT WAS BROKEN: the caller writes openvpn_interfaces.status to active/inactive
// REGARDLESS of whether the send lands (updateOpenVPNInterfaceStatus runs
// unconditionally), and the send itself happened in a fire-and-forget goroutine
// whose only failure handling was a log line. A lost dispatch therefore made the
// database LIE -- status 'active', service never started -- with no reconciler to
// re-issue start/stop and nothing to tell the operator. Tracking persists the
// attempt before dispatch and turns the loss into a real, dead-letter-eligible
// outcome.
//
// It keeps the ASYNC shape of the original: the HTTP handlers do not wait for the
// agent, so dispatch failures are logged here rather than returned. The
// difference is that the attempt now leaves a `commands` row behind either way.
//
// The payload is passed through verbatim -- the tracked bridge hands Payload
// straight to the legacy openvpn_* handler as its args, and those handlers read
// `interface_name`, which is exactly what the callers supply.
func (g *Gateway) sendOpenVPNControlCommand(ctx *openvpnControlContext, data map[string]interface{}) (*Command, error) {
	commandType, tracked := openvpnControlCommandTypes[ctx.CommandType]
	if !tracked {
		// Fail closed and LOUDLY rather than silently falling back to
		// fire-and-forget: an unmapped verb reaching here is a wiring bug, and
		// quietly sending it untracked is precisely the hole this path closes.
		logger.Error("sendOpenVPNControlCommand: %s has no tracked command type; refusing to dispatch untracked", ctx.CommandType)
		return nil, fmt.Errorf("%s has no tracked command type", ctx.CommandType)
	}

	cmd, err := g.DispatchTrackedCommand(context.Background(), TrackedDispatchRequest{
		CommandType: commandType,
		Payload:     CommandPayload(data),
		AgentID:     ctx.Interface.AgentID,
		// initiated_by_user_id has a foreign key to users.id: the e-mail
		// address made every tracked start/stop/restart fail to persist
		// ("fk_commands_user") for operators with an e-mail in the token.
		UserID:   ctx.UserID,
		Username: ctx.UserEmail,
	})
	if cmd != nil {
		cmd.Metadata["interface_id"] = ctx.InterfaceID
		cmd.Metadata["interface_name"] = ctx.Interface.InterfaceName
	}
	if err != nil {
		logger.Error("Failed to dispatch tracked %s command to agent %s: %v",
			ctx.CommandType, ctx.Interface.AgentID, err)
		return cmd, err
	}

	logger.Info("Sent tracked %s command to agent %s (command_id: %s, interface: %s)",
		ctx.CommandType, ctx.Interface.AgentID, cmd.ID, ctx.Interface.InterfaceName)
	return cmd, nil
}

// openvpnControlWait bounds how long a control request waits for the agent's
// outcome. Starting a server takes a few seconds (service start, routes).
var openvpnControlWait = 20 * time.Second

// respondOpenVPNControlOutcome answers a control request with what the agent
// actually reported. These handlers used to answer "... successfully" right
// after dispatching, so a server that crashed on start showed a success toast
// and "active" until the next refresh.
func (g *Gateway) respondOpenVPNControlOutcome(w http.ResponseWriter, cmd *Command, dispatchErr error, verb, okMessage string) {
	if isAgentOffline(dispatchErr) {
		respondSiteOffline(w)
		return
	}
	if dispatchErr != nil || cmd == nil {
		respondWithError(w, http.StatusServiceUnavailable, fmt.Sprintf("Could not send the %s command to the site", verb), dispatchErr)
		return
	}
	deadline := time.Now().Add(openvpnControlWait)
	for !cmd.IsTerminal() && time.Now().Before(deadline) {
		time.Sleep(200 * time.Millisecond)
	}
	w.Header().Set("Content-Type", "application/json")
	switch cmd.GetState() {
	case CommandStateSuccess:
		g.respondJSON(w, map[string]interface{}{"success": true, "message": okMessage})
	case CommandStateFailed, CommandStateTimedOut:
		cmd.mu.RLock()
		reason := cmd.ErrorMessage
		cmd.mu.RUnlock()
		if reason == "" {
			reason = string(cmd.GetState())
		}
		w.WriteHeader(http.StatusBadGateway)
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": fmt.Sprintf("The site could not %s the interface: %s", verb, reason),
		})
	default:
		g.respondJSON(w, map[string]interface{}{
			"success": true,
			"pending": true,
			"message": fmt.Sprintf("The %s command was sent; the site has not confirmed it yet", verb),
		})
	}
}

// finalizeTrackedOpenVPNControl is the CommandTracker completion hook for the
// tracked OpenVPN service-control commands.
//
// The dispatch site writes the REQUESTED status optimistically (that is what
// makes the DLQ fence possible -- see OpenVPNInterfaceStatusIntentHolds). This
// hook is what stops that optimism from becoming a lie: when the agent reports
// the start or stop FAILED, the status is corrected to the state the service is
// actually in.
//
//   - failed start  -> 'inactive' (it is not running)
//   - failed stop   -> 'active'   (it is still running)
//   - failed restart/reload -> nothing: the resulting state is indeterminate and
//     guessing at it would replace one lie with another.
//   - success -> nothing: the optimistic write was already correct.
//
// A timeout does not reach this hook (see CompleteCommand), which is what leaves
// the optimistic status in place for the fence to read -- exactly what a fenced
// retry of the still-wanted start/stop needs.
//
// It is a no-op for every other command type.
func (g *Gateway) finalizeTrackedOpenVPNControl(cmd *Command) {
	if cmd == nil {
		return
	}
	correctedStatus, hasRollback := openvpnControlRollbackStatus[cmd.CommandType]
	if !hasRollback {
		return
	}
	// Only an agent-reported FAILURE needs correcting.
	if cmd.Success == nil || *cmd.Success {
		return
	}

	interfaceID, ok := metadataInterfaceID(cmd.Metadata)
	if !ok {
		logger.Error("finalizeTrackedOpenVPNControl: tracked %s %s has no interface_id in metadata; cannot correct status",
			cmd.CommandType, cmd.ID)
		return
	}

	if g.dbManager == nil || g.dbManager.GetDB() == nil {
		logger.Error("finalizeTrackedOpenVPNControl: database unavailable, cannot correct status of interface %d", interfaceID)
		return
	}

	hookCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	repo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	if err := repo.UpdateStatus(hookCtx, interfaceID, correctedStatus, nil); err != nil {
		logger.Error("finalizeTrackedOpenVPNControl: failed to correct status of interface %d to %s after a failed %s: %v",
			interfaceID, correctedStatus, cmd.CommandType, err)
		return
	}

	logger.Info("finalizeTrackedOpenVPNControl: interface %d status corrected to %s after agent reported %s failed: %s",
		interfaceID, correctedStatus, cmd.CommandType, cmd.ErrorMessage)
}

// updateOpenVPNInterfaceStatus updates the interface status in database
func (g *Gateway) updateOpenVPNInterfaceStatus(ctx context.Context, repo *OpenVPNInterfacesRepository, id int, status string) {
	if err := repo.UpdateStatus(ctx, id, status, nil); err != nil {
		logger.Error("Failed to update interface status: %v", err)
	}
}

// HandleStartOpenVPNInterface starts an OpenVPN interface.
// POST /api/v1/openvpn/interfaces/{id}/start
func (g *Gateway) HandleStartOpenVPNInterface(w http.ResponseWriter, r *http.Request) {
	ctx, ok := g.prepareOpenVPNControlContext(w, r, "openvpn_start")
	if !ok {
		return
	}

	// Persist the REQUESTED state BEFORE dispatching. Two reasons, both load-bearing
	// now that the dispatch is tracked and synchronous:
	//   1. It is what makes OpenVPNInterfaceStatusIntentHolds a real fence -- the DLQ
	//      worker can only trust "is this state still wanted" if the intent was
	//      durable before the command left.
	//   2. It closes a clobber race: the tracked dispatch can complete inline, so a
	//      fast agent-side failure runs finalizeTrackedOpenVPNControl (writing the
	//      corrected status) BEFORE this optimistic write -- which would then
	//      overwrite the truth and make the DB lie about the service again.
	g.updateOpenVPNInterfaceStatus(r.Context(), ctx.Repository, ctx.InterfaceID, "active")

	cmd, err := g.sendOpenVPNControlCommand(ctx, map[string]interface{}{
		"interface_name": ctx.Interface.InterfaceName,
	})

	g.logOpenVPNControlEvent(ctx.Interface.AgentID, ctx.Interface.InterfaceName, "start", r, err == nil, "")
	g.respondOpenVPNControlOutcome(w, cmd, err, "start", "Interface started successfully")
}

// HandleStopOpenVPNInterface stops an OpenVPN interface.
// POST /api/v1/openvpn/interfaces/{id}/stop
func (g *Gateway) HandleStopOpenVPNInterface(w http.ResponseWriter, r *http.Request) {
	ctx, ok := g.prepareOpenVPNControlContext(w, r, "openvpn_stop")
	if !ok {
		return
	}

	// Persist the REQUESTED state BEFORE dispatching -- see HandleStartOpenVPNInterface
	// for why (durable intent for the fence + no clobber of finalizeTrackedOpenVPNControl).
	g.updateOpenVPNInterfaceStatus(r.Context(), ctx.Repository, ctx.InterfaceID, "inactive")

	cmd, err := g.sendOpenVPNControlCommand(ctx, map[string]interface{}{
		"interface_name": ctx.Interface.InterfaceName,
	})

	g.logOpenVPNControlEvent(ctx.Interface.AgentID, ctx.Interface.InterfaceName, "stop", r, err == nil, "")
	g.respondOpenVPNControlOutcome(w, cmd, err, "stop", "Interface stopped successfully")
}

// HandleRestartOpenVPNInterface restarts an OpenVPN interface.
// POST /api/v1/openvpn/interfaces/{id}/restart
func (g *Gateway) HandleRestartOpenVPNInterface(w http.ResponseWriter, r *http.Request) {
	ctx, ok := g.prepareOpenVPNControlContext(w, r, "openvpn_restart")
	if !ok {
		return
	}

	// Requested state first, as in HandleStartOpenVPNInterface: writing it after
	// the dispatch overwrote the status a fast failure had already corrected.
	g.updateOpenVPNInterfaceStatus(r.Context(), ctx.Repository, ctx.InterfaceID, "active")
	cmd, err := g.sendOpenVPNControlCommand(ctx, map[string]interface{}{
		"interface_name": ctx.Interface.InterfaceName,
	})

	g.logOpenVPNControlEvent(ctx.Interface.AgentID, ctx.Interface.InterfaceName, "restart", r, err == nil, "")
	g.respondOpenVPNControlOutcome(w, cmd, err, "restart", "Interface restarted successfully")
}

// HandleReloadOpenVPNInterface reloads an OpenVPN interface configuration.
// POST /api/v1/openvpn/interfaces/{id}/reload
func (g *Gateway) HandleReloadOpenVPNInterface(w http.ResponseWriter, r *http.Request) {
	ctx, ok := g.prepareOpenVPNControlContext(w, r, "openvpn_reload")
	if !ok {
		return
	}

	cmd, err := g.sendOpenVPNControlCommand(ctx, map[string]interface{}{
		"interface_name": ctx.Interface.InterfaceName,
	})

	g.logOpenVPNControlEvent(ctx.Interface.AgentID, ctx.Interface.InterfaceName, "reload", r, err == nil, "")
	g.respondOpenVPNControlOutcome(w, cmd, err, "reload", "Interface configuration reloaded successfully")
}

// HandleGetOpenVPNInterfaceStatus returns the current status of an OpenVPN interface.
// GET /api/v1/openvpn/interfaces/{id}/status
func (g *Gateway) HandleGetOpenVPNInterfaceStatus(w http.ResponseWriter, r *http.Request) {
	ctx, ok := g.prepareOpenVPNControlContext(w, r, "openvpn_status")
	if !ok {
		return
	}

	msg := GatewayMessage{
		Type:      ctx.CommandType,
		AgentID:   ctx.Interface.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data:      map[string]interface{}{"interface_name": ctx.Interface.InterfaceName},
	}

	response, err := g.sendCommandWithTimeout(ctx.Agent, msg, 10*time.Second)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get interface status", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, response.Data)
}

// HandleSetOpenVPNAutostart enables or disables autostart for an OpenVPN interface.
// PUT /api/v1/openvpn/interfaces/{id}/autostart
func (g *Gateway) HandleSetOpenVPNAutostart(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Autostart bool `json:"autostart"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	ctx, ok := g.prepareOpenVPNControlContext(w, r, "openvpn_set_autostart")
	if !ok {
		return
	}

	// Send command to agent and WAIT for response
	responseChan, requestID, err := g.sendAgentCommand(ctx.Agent, "openvpn_set_autostart", map[string]interface{}{
		"interface_name": ctx.Interface.InterfaceName,
		"autostart":      req.Autostart,
	})

	if err != nil {
		logger.Error("Failed to send autostart command to agent: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to communicate with agent", nil)
		return
	}

	// Wait for response with timeout
	select {
	case response := <-responseChan:
		g.cleanupPendingCommand(requestID, responseChan)

		if response == nil {
			logger.Error("No response received from agent for autostart command")
			respondWithError(w, http.StatusGatewayTimeout, "Agent did not respond", nil)
			return
		}

		// Check if command was successful
		success, _ := response.Data["success"].(bool)
		if !success {
			errorMsg, _ := response.Data["error"].(string)
			logger.Error("Agent failed to set autostart: %s", errorMsg)
			w.Header().Set("Content-Type", "application/json")
			g.respondJSON(w, map[string]interface{}{
				"success": false,
				"error":   errorMsg,
			})
			return
		}

		// SUCCESS: Update database with actual systemd status
		systemdEnabled, _ := response.Data["result"].(map[string]interface{})["systemd_enabled"].(bool)

		if err := ctx.Repository.SetAutostart(r.Context(), ctx.InterfaceID, systemdEnabled); err != nil {
			logger.Error("Failed to update autostart in database: %v", err)
		}

		g.logOpenVPNControlEvent(ctx.Interface.AgentID, ctx.Interface.InterfaceName, "set_autostart", r, true, "")

		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, map[string]interface{}{
			"success":        true,
			"message":        "Autostart setting updated successfully",
			"autostart":      systemdEnabled,
			"systemd_status": systemdEnabled,
		})

	case <-time.After(10 * time.Second):
		g.cleanupPendingCommand(requestID, responseChan)
		logger.Error("Timeout waiting for agent response on autostart command")
		respondWithError(w, http.StatusGatewayTimeout, "Timeout waiting for agent response", nil)
	}
}

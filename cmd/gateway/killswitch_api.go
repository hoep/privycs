package main

// Kill-switch HTTP API.
//
// WHAT WAS BROKEN
//
// The kill switch is a safety feature: it installs an iptables OUTPUT chain on
// the agent that DROPs everything which is not the VPN server, DNS, DHCP or the
// tunnel itself. Until now it had never worked once, and the API had always
// said it did.
//
// Two independent defects produced that:
//
//  1. WRONG WIRE SHAPE. The command was dispatched through SendCommandToAgent,
//     which wraps the payload as GatewayMessage{Type: "command", Data: {...}}.
//     The agent's dispatcher (dispatchInboundMessage) switches on the TOP-LEVEL
//     msg.Type: it has cases "killswitch.enable" / "killswitch.disable" /
//     "killswitch.update", and its "command" case forwards to handleCommand,
//     which looks for Data["command"] and hands that to executeCommand -- a
//     switch that has NO kill-switch entry at all. The payload here was keyed
//     "type", not "command", so the agent read an empty command name and
//     answered "Unknown command: ". The kill-switch handler was unreachable by
//     construction.
//
//  2. NO OUTCOME WAS EVER READ. Even a correctly shaped command was
//     fire-and-forget: a successful socket write was reported to the operator as
//     a successful kill switch, and user_settings.kill_switch was set to true on
//     the strength of that write alone. The DB then claimed a device was
//     protected while nothing existed in its kernel.
//
// WHAT THIS FILE NOW DOES
//
// Enabling a kill switch is an ADMIN-INITIATED action with an operator waiting
// on the response (case (3) of the directive: a synchronous wait is safe and
// correct here -- there is no hot path and no alert loop behind these handlers),
// so the handlers dispatch and then WAIT for the outcome before answering and
// before touching the database:
//
//   - The command is sent with the top-level Type the agent actually dispatches
//     on, so it reaches handleKillSwitchEnable/Disable.
//   - The agent answers killswitch_status{status,message} once the iptables work
//     has finished. That reply is handed to the waiting request by
//     DeliverKillSwitchStatus (see the killswitch_status case in the agent
//     message router).
//   - If no reply arrives in time, the gateway does not guess: it asks the agent
//     for its LIVE iptables rules (get_active_firewall_rules, a round-trip that
//     is already correlated by request_id) and decides from the kernel state
//     whether the chain is there.
//   - user_settings.kill_switch is written ONLY for a confirmed state, and the
//     write is read back, because SetKillSwitch is an UPDATE ... WHERE user_id
//     and a user with no settings row updates zero rows while returning no
//     error.
//
// Anything that is not confirmed is reported as NOT confirmed -- never as
// success. An unconfirmed kill switch is the one thing an operator must not be
// lied to about.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// killSwitchChainName is the iptables chain the agent installs. It MUST match
// privycsKillSwitchChain in cmd/agent/websocket_agent_killswitch.go -- it is a
// protocol constant shared over the wire, not a tunable.
const killSwitchChainName = "PRIVYCS-KILLSWITCH"

// killSwitchFirewallProbeType is the agent message type that returns the live
// iptables rules of the host, correlated by request_id.
const killSwitchFirewallProbeType = "get_active_firewall_rules"

// Confirmation budgets. Both are vars so a test can shorten them; neither is
// read from a request.
//
// killSwitchConfirmTimeout is how long the agent gets to answer with
// killswitch_status. Applying the chain is a single iptables-restore run, so
// this is generous.
//
// killSwitchProbeTimeout bounds the fallback read of the agent's live firewall
// rules.
var (
	killSwitchConfirmTimeout = 6 * time.Second
	killSwitchProbeTimeout   = 6 * time.Second
)

// errKillSwitchInFlight is returned when a kill-switch command for the same
// agent is already awaiting confirmation. The agent's killswitch_status reply
// carries no request_id, so two concurrent operations on one agent could not be
// told apart -- and mis-correlating them would mean confirming one operation
// with another operation's outcome. Refusing the second request is the honest
// answer.
var errKillSwitchInFlight = errors.New("a kill-switch operation is already awaiting confirmation for this agent")

// killSwitchReport is the agent's own answer to a kill-switch command
// (killswitch_status): status is one of "enabled", "disabled", "not_active" or
// "error".
type killSwitchReport struct {
	Status  string
	Message string
}

// killSwitchWaiterKey identifies the in-flight kill-switch operation of one
// agent ON ONE GATEWAY. The gateway is part of the key because the registry is
// gateway state: two Gateway instances (a test harness, a future second
// listener) must not be able to answer, or block, each other's confirmations.
type killSwitchWaiterKey struct {
	gateway *Gateway
	agentID string
}

// killSwitchWaiters maps an agent to the request waiting for that agent's
// killswitch_status reply.
var (
	killSwitchWaiters      = make(map[killSwitchWaiterKey]chan killSwitchReport)
	killSwitchWaitersMutex sync.Mutex
)

// registerKillSwitchWaiter claims the confirmation slot for an agent.
func registerKillSwitchWaiter(g *Gateway, agentID string) (chan killSwitchReport, error) {
	key := killSwitchWaiterKey{gateway: g, agentID: agentID}

	killSwitchWaitersMutex.Lock()
	defer killSwitchWaitersMutex.Unlock()

	if _, busy := killSwitchWaiters[key]; busy {
		return nil, errKillSwitchInFlight
	}
	ch := make(chan killSwitchReport, 1)
	killSwitchWaiters[key] = ch
	return ch, nil
}

// releaseKillSwitchWaiter frees the confirmation slot for an agent.
func releaseKillSwitchWaiter(g *Gateway, agentID string) {
	killSwitchWaitersMutex.Lock()
	delete(killSwitchWaiters, killSwitchWaiterKey{gateway: g, agentID: agentID})
	killSwitchWaitersMutex.Unlock()
}

// DeliverKillSwitchStatus hands an agent's killswitch_status reply to the HTTP
// request that is waiting for it, and reports whether anybody was waiting.
//
// This is the gateway-side consumer of the agent's confirmation. It MUST be
// called from the killswitch_status case of the agent message router
// (websocket_message_router.go); without that call the reply is only logged and
// escalated, and every kill-switch request falls back to the slower firewall
// probe below to establish the truth. It never blocks: the waiter channel is
// buffered, and a report nobody is waiting for (an unsolicited status, or one
// that arrives after the request gave up) is simply not delivered.
func (g *Gateway) DeliverKillSwitchStatus(agentID, status, message string) bool {
	killSwitchWaitersMutex.Lock()
	ch, waiting := killSwitchWaiters[killSwitchWaiterKey{gateway: g, agentID: agentID}]
	killSwitchWaitersMutex.Unlock()

	if !waiting {
		return false
	}

	select {
	case ch <- killSwitchReport{Status: status, Message: message}:
		return true
	default:
		return false
	}
}

// killSwitchOutcome is what the gateway KNOWS about the command it sent.
//
// Confirmed: the requested state is in place on the agent.
// Failed:    the agent (or its live firewall) says the requested state is NOT in place.
// Neither:   the gateway could not establish the truth. Not an error, not a
//
//	success -- an unknown, and it is reported as such.
type killSwitchOutcome struct {
	Confirmed bool
	Failed    bool
	Detail    string
}

// KillSwitchHandler handles kill switch API requests
type KillSwitchHandler struct {
	gateway *Gateway
}

// NewKillSwitchHandler creates a new kill switch handler
func NewKillSwitchHandler(gateway *Gateway) *KillSwitchHandler {
	return &KillSwitchHandler{gateway: gateway}
}

// RegisterKillSwitchRoutes registers kill switch API routes with authentication
func (h *KillSwitchHandler) RegisterKillSwitchRoutes(router *mux.Router, auth *AuthMiddleware) {
	router.HandleFunc("/api/v1/killswitch/enable", auth.RequireAdmin(h.HandleEnableKillSwitch)).Methods("POST")
	router.HandleFunc("/api/v1/killswitch/disable", auth.RequireAdmin(h.HandleDisableKillSwitch)).Methods("POST")
	router.HandleFunc("/api/v1/killswitch/status/{user_id}", auth.RequireAdmin(h.HandleGetKillSwitchStatus)).Methods("GET")
}

// KillSwitchRequest represents a request to enable/disable kill switch
type KillSwitchRequest struct {
	UserID     string   `json:"user_id"`
	AgentID    string   `json:"agent_id"`
	ServerIP   string   `json:"server_ip,omitempty"`
	AllowedIPs []string `json:"allowed_ips,omitempty"`
}

// HandleEnableKillSwitch enables kill switch for a user on an agent
func (h *KillSwitchHandler) HandleEnableKillSwitch(w http.ResponseWriter, r *http.Request) {
	var req KillSwitchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if req.AgentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id is required", nil)
		return
	}

	// The agent reads "server_ip" and "allowed_ips" out of the message Data.
	payload := map[string]interface{}{
		"server_ip":   req.ServerIP,
		"allowed_ips": req.AllowedIPs,
	}

	h.applyAndRespond(w, r, req.AgentID, req.UserID, true, payload)
}

// HandleDisableKillSwitch disables kill switch for a user on an agent
func (h *KillSwitchHandler) HandleDisableKillSwitch(w http.ResponseWriter, r *http.Request) {
	var req KillSwitchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if req.AgentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id is required", nil)
		return
	}

	h.applyAndRespond(w, r, req.AgentID, req.UserID, false, map[string]interface{}{})
}

// applyAndRespond dispatches the kill-switch command, waits for the outcome and
// answers the operator with what the gateway actually knows. The database is
// written only for a confirmed state.
func (h *KillSwitchHandler) applyAndRespond(w http.ResponseWriter, r *http.Request,
	agentID, userID string, enable bool, payload map[string]interface{}) {
	action, state := "disable", "disabled"
	if enable {
		action, state = "enable", "enabled"
	}

	outcome, err := h.applyKillSwitch(agentID, enable, payload)
	if err != nil {
		if errors.Is(err, errKillSwitchInFlight) {
			respondWithError(w, http.StatusConflict,
				fmt.Sprintf("A kill-switch operation for agent %s is still awaiting confirmation", agentID), err)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Failed to send kill switch command to agent", err)
		return
	}

	if outcome.Failed {
		logger.Error("[KillSwitch] Agent %s did NOT %s the kill switch: %s", agentID, action, outcome.Detail)
		respondWithError(w, http.StatusBadGateway,
			fmt.Sprintf("Agent %s did not %s the kill switch: %s. The kill switch is NOT %s on this device and the stored setting was left unchanged.",
				agentID, action, outcome.Detail, state), nil)
		return
	}

	if !outcome.Confirmed {
		logger.Error("[KillSwitch] UNCONFIRMED %s on agent %s: %s", action, agentID, outcome.Detail)
		respondWithError(w, http.StatusGatewayTimeout,
			fmt.Sprintf("Agent %s did not confirm the kill-switch %s: %s. The kill switch is NOT confirmed %s and the stored setting was left unchanged. Retry, or check the agent.",
				agentID, action, outcome.Detail, state), nil)
		return
	}

	if userID != "" {
		if err := h.persistKillSwitchSetting(r.Context(), userID, enable); err != nil {
			logger.Error("[KillSwitch] Agent %s confirmed %s but the user setting was not persisted: %v", agentID, state, err)
			respondWithError(w, http.StatusInternalServerError,
				fmt.Sprintf("Agent %s confirmed the kill switch is %s, but the setting for user %s could not be stored. The device and the database now disagree.",
					agentID, state, userID), err)
			return
		}
	}

	logger.Info("[KillSwitch] Confirmed %s on agent %s (user: %s): %s", state, agentID, userID, outcome.Detail)

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success":   true,
		"agent_id":  agentID,
		"state":     state,
		"confirmed": true,
		"message":   fmt.Sprintf("Kill switch %s and confirmed by agent %s", state, agentID),
		"detail":    outcome.Detail,
	})
}

// applyKillSwitch sends the command in the shape the agent's dispatcher accepts
// and returns what is actually known about the result.
func (h *KillSwitchHandler) applyKillSwitch(agentID string, enable bool,
	payload map[string]interface{}) (killSwitchOutcome, error) {
	if h.gateway == nil {
		return killSwitchOutcome{}, errors.New("gateway not available")
	}

	agent, err := h.connectedAgent(agentID)
	if err != nil {
		return killSwitchOutcome{}, err
	}

	// Claim the confirmation slot BEFORE the send, so a reply can never arrive
	// before anybody is listening for it.
	waiter, err := registerKillSwitchWaiter(h.gateway, agentID)
	if err != nil {
		return killSwitchOutcome{}, err
	}
	defer releaseKillSwitchWaiter(h.gateway, agentID)

	// The agent switches on the TOP-LEVEL message type. These are the exact
	// strings its dispatcher has cases for.
	msgType := string(CommandTypeKillSwitchDisable)
	if enable {
		msgType = string(CommandTypeKillSwitchEnable)
	}

	msg := GatewayMessage{
		Type:      msgType,
		AgentID:   agentID,
		Timestamp: time.Now(),
		RequestID: fmt.Sprintf("killswitch-%s-%d", agentID, time.Now().UnixNano()),
		Data:      payload,
	}

	if err := agent.SendCommand(msg); err != nil {
		return killSwitchOutcome{}, fmt.Errorf("failed to dispatch %s to agent %s: %w", msgType, agentID, err)
	}

	select {
	case report := <-waiter:
		return interpretKillSwitchReport(enable, report), nil
	case <-time.After(killSwitchConfirmTimeout):
		// No answer. Do not assume either way -- read the kernel.
		return h.outcomeFromFirewallProbe(agentID, enable), nil
	}
}

// interpretKillSwitchReport turns the agent's killswitch_status into an outcome.
//
// A disable of a chain that was never installed is a benign idempotent no-op:
// the agent ignores the "No chain" error and answers "disabled", which IS the
// requested state and is confirmed as such. Raising an alarm there would train
// the operator to ignore the alarm.
func interpretKillSwitchReport(enable bool, report killSwitchReport) killSwitchOutcome {
	want := "disabled"
	if enable {
		want = "enabled"
	}

	switch report.Status {
	case want:
		detail := report.Message
		if detail == "" {
			detail = "confirmed by the agent"
		}
		return killSwitchOutcome{Confirmed: true, Detail: detail}
	case "error":
		detail := report.Message
		if detail == "" {
			detail = "the agent reported the kill-switch operation as failed without a reason"
		}
		return killSwitchOutcome{Failed: true, Detail: detail}
	default:
		return killSwitchOutcome{Detail: fmt.Sprintf("the agent answered %q (%s), which does not confirm the requested state",
			report.Status, report.Message)}
	}
}

// outcomeFromFirewallProbe establishes the truth from the agent's LIVE iptables
// rules when no killswitch_status reply arrived.
//
// It exists because "no reply" has two very different causes -- the agent never
// ran the command, or the agent ran it and its answer never reached a waiting
// request -- and the operator must not be told "failed" for the second one, nor
// "done" for the first. The rule list is kernel state read out of the agent with
// iptables -S, so it answers the only question that matters: is the chain there?
func (h *KillSwitchHandler) outcomeFromFirewallProbe(agentID string, enable bool) killSwitchOutcome {
	active, err := h.probeKillSwitchChain(agentID)
	if err != nil {
		return killSwitchOutcome{
			Detail: fmt.Sprintf("the agent did not confirm within %s and its live firewall rules could not be read (%v)",
				killSwitchConfirmTimeout, err),
		}
	}

	if active == enable {
		return killSwitchOutcome{
			Confirmed: true,
			Detail: fmt.Sprintf("the agent sent no confirmation, but its live iptables rules show the %s chain as expected",
				killSwitchChainName),
		}
	}

	present := "absent"
	if active {
		present = "present"
	}
	return killSwitchOutcome{
		Failed: true,
		Detail: fmt.Sprintf("the agent sent no confirmation and its live iptables rules show the %s chain as %s",
			killSwitchChainName, present),
	}
}

// probeKillSwitchChain asks the agent for its live iptables rules and reports
// whether the kill-switch chain is installed.
func (h *KillSwitchHandler) probeKillSwitchChain(agentID string) (bool, error) {
	g := h.gateway
	if g == nil {
		return false, errors.New("gateway not available")
	}

	agent, err := h.connectedAgent(agentID)
	if err != nil {
		return false, err
	}

	requestID := fmt.Sprintf("killswitch-probe-%s-%d", agentID, time.Now().UnixNano())
	responseChan := make(chan *GatewayMessage, 1)

	// handleActiveFirewallRulesResponse delivers the agent's answer into this
	// channel, keyed by request_id.
	g.pendingCommandsMutex.Lock()
	if g.pendingCommands == nil {
		g.pendingCommands = make(map[string]chan *GatewayMessage)
	}
	g.pendingCommands[requestID] = responseChan
	g.pendingCommandsMutex.Unlock()

	defer func() {
		g.pendingCommandsMutex.Lock()
		delete(g.pendingCommands, requestID)
		g.pendingCommandsMutex.Unlock()
	}()

	probe := GatewayMessage{
		Type:      killSwitchFirewallProbeType,
		AgentID:   agentID,
		Timestamp: time.Now(),
		RequestID: requestID,
		Data:      map[string]interface{}{"request_id": requestID},
	}

	if err := agent.SendCommand(probe); err != nil {
		return false, fmt.Errorf("failed to dispatch %s: %w", killSwitchFirewallProbeType, err)
	}

	select {
	case resp := <-responseChan:
		return killSwitchChainPresent(resp), nil
	case <-time.After(killSwitchProbeTimeout):
		return false, fmt.Errorf("the agent did not return its firewall rules within %s", killSwitchProbeTimeout)
	}
}

// killSwitchChainPresent reports whether the agent's reported iptables rules
// mention the kill-switch chain -- either as the chain a rule belongs to
// (-A PRIVYCS-KILLSWITCH ...) or as a jump target (-A OUTPUT -j PRIVYCS-KILLSWITCH).
// The raw rule text is checked too, so the answer does not depend on which
// structured fields the agent managed to parse.
func killSwitchChainPresent(msg *GatewayMessage) bool {
	if msg == nil {
		return false
	}

	rules, ok := msg.Data["ipv4_rules"].([]interface{})
	if !ok {
		return false
	}

	for _, raw := range rules {
		rule, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		chain, _ := rule["chain"].(string)
		action, _ := rule["action"].(string)
		text, _ := rule["rule"].(string)

		if chain == killSwitchChainName || action == killSwitchChainName ||
			strings.Contains(text, killSwitchChainName) {
			return true
		}
	}
	return false
}

// connectedAgent looks up a currently connected agent.
func (h *KillSwitchHandler) connectedAgent(agentID string) (*AgentConnection, error) {
	g := h.gateway
	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !exists || agent == nil {
		return nil, ErrAgentNotFound
	}
	return agent, nil
}

// HandleGetKillSwitchStatus returns kill switch status for a user
func (h *KillSwitchHandler) HandleGetKillSwitchStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["user_id"]

	if userID == "" {
		respondWithError(w, http.StatusBadRequest, "user_id is required", nil)
		return
	}

	db := h.gateway.connectionPool.GetDB()
	if db == nil {
		respondWithError(w, http.StatusInternalServerError, "Database not available", nil)
		return
	}

	killSwitch, err := repository.NewUserSettingsSQL(db).GetKillSwitch(r.Context(), userID)
	if err != nil {
		// No settings row yet is a real answer: the user has no kill switch
		// configured, so false is TRUE. Any other error is not an answer at
		// all -- reporting "kill_switch: false" for an unreadable database
		// would tell the operator this device is unprotected when the gateway
		// does not know that.
		if !errors.Is(err, sql.ErrNoRows) {
			respondWithError(w, http.StatusInternalServerError,
				fmt.Sprintf("Could not read the kill-switch setting for user %s", userID), err)
			return
		}
		killSwitch = false
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"user_id":     userID,
			"kill_switch": killSwitch,
		},
	})
}

// persistKillSwitchSetting writes the kill_switch boolean for a user and
// verifies that the write actually landed.
//
// The read-back is not paranoia: SetKillSwitch is an
// "UPDATE user_settings SET kill_switch = $1 ... WHERE user_id = $2". A user who
// has no user_settings row updates ZERO rows, and database/sql reports no error
// for that -- so the setting would silently not exist while the API reported it
// stored.
func (h *KillSwitchHandler) persistKillSwitchSetting(ctx context.Context, userID string, enabled bool) error {
	if h.gateway == nil || h.gateway.connectionPool == nil {
		return errors.New("database not available")
	}

	db := h.gateway.connectionPool.GetDB()
	if db == nil {
		return errors.New("database not available")
	}

	repo := repository.NewUserSettingsSQL(db)
	if err := repo.SetKillSwitch(ctx, userID, enabled); err != nil {
		return fmt.Errorf("failed to write kill_switch for user %s: %w", userID, err)
	}

	stored, err := repo.GetKillSwitch(ctx, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("user %s has no user_settings row, so kill_switch=%v was not stored", userID, enabled)
		}
		return fmt.Errorf("could not read kill_switch back for user %s: %w", userID, err)
	}
	if stored != enabled {
		return fmt.Errorf("kill_switch for user %s reads back as %v after writing %v", userID, stored, enabled)
	}

	logger.Info("[KillSwitch] Stored kill_switch=%v for user %s", enabled, userID)
	return nil
}

// updateKillSwitchSetting persists the kill_switch boolean and logs a failure.
//
// Handlers MUST use persistKillSwitchSetting instead: a DB write whose failure
// is only logged is exactly the silent lie this API is being repaired for. This
// wrapper is retained for callers that have no channel to report an error on.
func (h *KillSwitchHandler) updateKillSwitchSetting(ctx context.Context, userID string, enabled bool) {
	if err := h.persistKillSwitchSetting(ctx, userID, enabled); err != nil {
		logger.Error("[KillSwitch] Failed to update user setting: %v", err)
	}
}

// GetFirstConnectedAgentID returns the first connected agent's ID, or empty string
func (g *Gateway) GetFirstConnectedAgentID() string {
	g.agentsMutex.RLock()
	defer g.agentsMutex.RUnlock()

	for id := range g.agents {
		return id
	}
	return ""
}

// KillSwitchToggleRequest is a simplified request for frontend toggle
type KillSwitchToggleRequest struct {
	UserID  string `json:"user_id"`
	Enabled bool   `json:"enabled"`
}

// HandleToggleKillSwitch is a simplified endpoint for frontend toggle
func (h *KillSwitchHandler) HandleToggleKillSwitch(w http.ResponseWriter, r *http.Request) {
	var req KillSwitchToggleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if req.UserID == "" {
		respondWithError(w, http.StatusBadRequest, "user_id is required", nil)
		return
	}

	// Find connected agent
	agentID := h.gateway.GetFirstConnectedAgentID()
	if agentID == "" {
		respondWithError(w, http.StatusServiceUnavailable, "No agent connected", nil)
		return
	}

	h.applyAndRespond(w, r, agentID, req.UserID, req.Enabled, map[string]interface{}{})
}

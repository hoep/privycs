package main

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// AGENT COMMAND ACKNOWLEDGMENT - ENTERPRISE COMMAND & CONTROL
// ============================================================================
//
// This file implements command acknowledgment protocol on the agent side:
// - Receive commands from gateway via WebSocket
// - Send acknowledgment within 500ms
// - Execute commands with state reporting
// - Send completion notifications
//
// COMPLIANCE: CLAUDE.md
// - All functions <50 lines
// - Thread-safe operations
// - Comprehensive error handling
// - Structured logging

// CommandHandler manages command execution on agent side
type CommandHandler struct {
	agent          *WebSocketAgent
	activeCommands map[uuid.UUID]*ActiveCommand
	mu             sync.RWMutex
}

// ActiveCommand represents a command being executed on agent
type ActiveCommand struct {
	ID          uuid.UUID              `json:"id"`
	CommandType string                 `json:"command_type"`
	Payload     map[string]interface{} `json:"payload"`
	ReceivedAt  time.Time              `json:"received_at"`
	StartedAt   *time.Time             `json:"started_at,omitempty"`
	CompletedAt *time.Time             `json:"completed_at,omitempty"`
}

// NewCommandHandler creates a new command handler
func NewCommandHandler(agent *WebSocketAgent) *CommandHandler {
	return &CommandHandler{
		agent:          agent,
		activeCommands: make(map[uuid.UUID]*ActiveCommand),
	}
}

// HandleCommandMessage processes incoming command from gateway
func (ch *CommandHandler) HandleCommandMessage(data map[string]interface{}) error {
	// Parse command ID
	commandIDStr, ok := data["command_id"].(string)
	if !ok {
		return fmt.Errorf("missing or invalid command_id")
	}

	commandID, err := uuid.Parse(commandIDStr)
	if err != nil {
		return fmt.Errorf("invalid command_id format: %w", err)
	}

	// Parse command type
	commandType, ok := data["command_type"].(string)
	if !ok {
		return fmt.Errorf("missing or invalid command_type")
	}

	// Parse payload
	payload, ok := data["payload"].(map[string]interface{})
	if !ok {
		payload = make(map[string]interface{})
	}

	// Create active command
	activeCmd := &ActiveCommand{
		ID:          commandID,
		CommandType: commandType,
		Payload:     payload,
		ReceivedAt:  time.Now(),
	}

	// Store in active commands
	ch.mu.Lock()
	ch.activeCommands[commandID] = activeCmd
	ch.mu.Unlock()

	logger.Debug("Received command: id=%s type=%s", commandID, commandType)

	// Send acknowledgment immediately (within 500ms deadline)
	if err := ch.SendAcknowledgment(commandID); err != nil {
		logger.Error("Failed to send acknowledgment: %v", err)
		return err
	}

	// Execute command asynchronously
	go ch.executeCommand(activeCmd)

	return nil
}

// SendAcknowledgment sends command acknowledgment to gateway
func (ch *CommandHandler) SendAcknowledgment(commandID uuid.UUID) error {
	ackMsg := GatewayMessage{
		Type:      "command_ack",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command_id":      commandID.String(),
			"acknowledged_at": time.Now().Format(time.RFC3339Nano),
		},
	}

	logger.Debug("Sending acknowledgment: command_id=%s", commandID)
	return ch.agent.sendMessage(ackMsg)
}

// SendExecutionStart notifies gateway that command execution started
func (ch *CommandHandler) SendExecutionStart(commandID uuid.UUID) error {
	startMsg := GatewayMessage{
		Type:      "command_start",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command_id":   commandID.String(),
			"executing_at": time.Now().Format(time.RFC3339Nano),
		},
	}

	logger.Debug("Sending execution start: command_id=%s", commandID)
	return ch.agent.sendMessage(startMsg)
}

// SendCompletion sends command completion notification to gateway
func (ch *CommandHandler) SendCompletion(
	commandID uuid.UUID,
	success bool,
	errorMsg string,
	resultData map[string]interface{},
) error {
	completionMsg := GatewayMessage{
		Type:      "command_complete",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command_id":   commandID.String(),
			"success":      success,
			"error":        errorMsg,
			"result":       resultData,
			"completed_at": time.Now().Format(time.RFC3339Nano),
		},
	}

	logger.Debug("Sending completion: command_id=%s success=%v", commandID, success)
	return ch.agent.sendMessage(completionMsg)
}

// executeCommand executes a command and reports status
func (ch *CommandHandler) executeCommand(cmd *ActiveCommand) {
	// Mark as started
	now := time.Now()
	cmd.StartedAt = &now

	// Send execution start notification
	if err := ch.SendExecutionStart(cmd.ID); err != nil {
		logger.Error("Failed to send execution start: %v", err)
	}

	// Execute command based on type
	success, errorMsg, resultData := ch.dispatchCommand(cmd)

	// Log execution result
	if !success && errorMsg != "" {
		logger.Error("Command execution failed: id=%s type=%s error=%s", cmd.ID, cmd.CommandType, errorMsg)
	}

	// Mark as completed
	completedAt := time.Now()
	cmd.CompletedAt = &completedAt

	// Send completion notification
	if err := ch.SendCompletion(cmd.ID, success, errorMsg, resultData); err != nil {
		logger.Error("Failed to send completion: %v", err)
	}

	// Remove from active commands
	ch.mu.Lock()
	delete(ch.activeCommands, cmd.ID)
	ch.mu.Unlock()

	duration := completedAt.Sub(*cmd.StartedAt)
	logger.Debug("Command completed: id=%s success=%v duration=%v",
		cmd.ID, success, duration)
}

// dispatchCommand routes command to appropriate handler
func (ch *CommandHandler) dispatchCommand(cmd *ActiveCommand) (bool, string, map[string]interface{}) {
	switch cmd.CommandType {
	case "interface.create":
		return ch.handleInterfaceCreate(cmd)
	case "interface.update":
		return ch.handleInterfaceUpdate(cmd)
	case "interface.delete":
		return ch.handleInterfaceDelete(cmd)
	case "interface.start":
		return ch.handleInterfaceStart(cmd)
	case "interface.stop":
		return ch.handleInterfaceStop(cmd)
	case "peer.add":
		return ch.handlePeerAdd(cmd)
	case "peer.update":
		return ch.handlePeerUpdate(cmd)
	case "peer.remove":
		return ch.handlePeerRemove(cmd)
	case "config.reload":
		return ch.handleConfigReload(cmd)
	case "system.status":
		return ch.handleSystemStatus(cmd)
	case "system_check_updates":
		return ch.handleSystemCheckUpdates(cmd)
	case "system_upgrade":
		return ch.handleSystemUpgrade(cmd)
	case "suricata.install":
		return ch.delegateToLegacy(cmd)
	case "interface.restart":
		return ch.delegateToLegacy(cmd)
	case "openvpn.start",
		"openvpn.stop",
		"openvpn.restart",
		"openvpn.reload",
		"openvpn.interface.update",
		"openvpn.interface.delete":
		return ch.delegateToLegacy(cmd)
	case "overlay.namespace.delete",
		"overlay.namespace.rename":
		return ch.delegateToLegacy(cmd)
	case "ipsec.ca.load",
		"ipsec.cert.load",
		"ipsec.key.load":
		return ch.delegateToLegacy(cmd)
	case "dns.blocklist.config",
		"tcp.tunnels.sync",
		"service.dns.sync":
		return ch.delegateToLegacy(cmd)
	default:
		return false, fmt.Sprintf("unknown command type: %s", cmd.CommandType), nil
	}
}

// handleSystemCheckUpdates checks for available system updates
func (ch *CommandHandler) handleSystemCheckUpdates(cmd *ActiveCommand) (bool, string, map[string]interface{}) {
	logger.Info("Executing system_check_updates command")
	result := ch.agent.systemCheckUpdates(cmd.Payload)
	if !result.Success {
		return false, result.Error, nil
	}
	if resultMap, ok := result.Result.(map[string]interface{}); ok {
		return true, "", resultMap
	}
	return true, "", nil
}

// handleSystemUpgrade performs a system upgrade
func (ch *CommandHandler) handleSystemUpgrade(cmd *ActiveCommand) (bool, string, map[string]interface{}) {
	logger.Info("Executing system_upgrade command")
	result := ch.agent.systemUpgrade(cmd.Payload)
	if !result.Success {
		return false, result.Error, nil
	}
	return true, "", map[string]interface{}{"status": "completed"}
}

// ============================================================================
// COMMAND HANDLERS (delegating to the real Path A handlers)
// ============================================================================
//
// These handlers used to be placeholders that logged a line and returned a
// hardcoded success for work that was never done. They now DELEGATE to the
// real handlers in websocket_agent_commands.go -- the exact code that runs
// production today -- and report the real outcome. There is deliberately no
// second implementation here: any logic in this file would drift from the
// legacy path the moment either side changed.
//
// The tracked command type is translated to its legacy counterpart through
// commandBridgeTable. The table is EXPLICIT and the dispatch fails closed:
// a type that is not listed is rejected, never passed through to
// executeCommand. Command.Validate on the gateway enforces no command-type
// allowlist, so a blanket fallthrough would silently expose every legacy
// command (firewall, overlay routing, IPSec) to POST /api/v1/commands with
// no per-type timeout and no idempotency review.

// commandBridgeTable maps a tracked command type to the legacy command type
// dispatched by (*WebSocketAgent).executeCommand. Only the types listed here
// may reach a real handler through the tracked path.
//
// Deliberately absent, because they have no real handler to delegate to:
//   - peer.update:    there is no atomic peer-update handler on the legacy
//     path. Emulating it as remove-then-add is not atomic; a failure between
//     the steps would leave the peer REMOVED, silently revoking working
//     access. It is rejected instead.
//   - config.reload:  its only candidate target, (*WebSocketAgent).updateConfig,
//     has no implementation. It used to report "Configuration updated" while
//     doing nothing and now rejects the command outright; either way there is
//     no real work to delegate to, so bridging to it would only launder a
//     failure (or, before, a lie) through one more call frame. Agent
//     configuration is applied from config/privycs.json at startup. It is
//     rejected instead.
var commandBridgeTable = map[string]string{
	"interface.create": "update_wireguard_config",
	"interface.update": "update_wireguard_config",
	"interface.delete": "delete_wireguard_interface",
	"interface.start":  "start_wireguard_interface",
	"interface.stop":   "stop_wireguard_interface",
	"peer.add":         "peer.add",
	// peer.remove maps to remove_wireguard_peer (NOT delete_peer): that
	// handler tolerates an already-absent peer, which is what makes a
	// retry-after-lost-ack converge instead of reporting a false failure.
	"peer.remove":   "remove_wireguard_peer",
	"system.status": "get_status",
	// suricata.install maps to the real suricataInstall handler. It rejects an
	// empty payload at its "interface is required" gate before any host I/O, which
	// is what keeps TestTrackedBridgeTargetsAreAllLive (it runs every target with
	// empty args) hermetic. The sibling Suricata operations (start/stop/restart,
	// update, update_rules) are deliberately NOT bridged: their handlers shell out
	// to systemctl / apt / suricata-update the moment they run, so bridging them
	// would make that same test mutate any host that has Suricata installed.
	"suricata.install": "suricata_install",

	// ------------------------------------------------------------------
	// WAVE 3 -- interfaces / peers
	// ------------------------------------------------------------------
	//
	// Every target below has a real case in executeCommand AND rejects an empty
	// payload at an ARGS-dependent gate before any host I/O, which is what keeps
	// TestTrackedBridgeTargetsAreAllLive (it runs every target with empty args
	// against the real execCommand) hermetic:
	//
	//   restart_wireguard_interface -> "interface name required"
	//   openvpn_*                   -> "interface_name is required"
	//   delete_overlay_namespace    -> "peer_name is required"
	//   rename_overlay_namespace    -> "old_peer_name is required"
	//
	// A gate on HOST STATE would not be enough (that is what blocked all of
	// Wave 2's CrowdSec candidates); each of these was read to confirm the bail is
	// driven by the args alone.
	"interface.restart": "restart_wireguard_interface",

	"openvpn.start":            "openvpn_start",
	"openvpn.stop":             "openvpn_stop",
	"openvpn.restart":          "openvpn_restart",
	"openvpn.reload":           "openvpn_reload",
	"openvpn.interface.update": "openvpn_update_interface",
	"openvpn.interface.delete": "openvpn_delete_interface",

	"overlay.namespace.delete": "delete_overlay_namespace",
	"overlay.namespace.rename": "rename_overlay_namespace",

	// ------------------------------------------------------------------
	// WAVE 4 -- IPSec PKI material
	// ------------------------------------------------------------------
	//
	// Both targets have a real case in executeCommand and bail at an ARGS-dependent
	// gate before any host I/O: with neither `file` nor `data` in the payload,
	// ipsecLoadCertCommand / ipsecLoadKeyCommand hit their switch default and return
	// "either 'file' or 'data' must be provided" -- reached BEFORE mkdirWithSudo,
	// writeFileWithSudo or swanctl. That is what keeps
	// TestTrackedBridgeTargetsAreAllLive (it runs every target with empty args
	// against the real execCommand) hermetic. The security.ValidateCommand("sudo")
	// call that precedes the gate is an in-memory allowlist lookup, not a host
	// probe -- a HOST-STATE gate would not be sufficient, which is what blocked all
	// of Wave 2.
	//
	// ipsec.ca.load and ipsec.cert.load intentionally share one legacy target: the
	// destination directory is selected by the payload's `type` (x509ca -> x509ca,
	// x509 -> x509), not by the command string.
	"ipsec.ca.load":   "ipsec_load_cert",
	"ipsec.cert.load": "ipsec_load_cert",
	"ipsec.key.load":  "ipsec_load_key",

	// ------------------------------------------------------------------
	// WAVE 5 -- router-only declarative full-state pushes
	// ------------------------------------------------------------------
	//
	// All three were previously UNREACHABLE from here: they were handled only on
	// the msg.Type connection router and had no case in
	// (*WebSocketAgent).executeCommand, so a bridge entry would have hit the
	// "Unknown command" default and turned every send into a tracked failure. That
	// is the RULE-A trap that blocked all of Wave 2 and most of Wave 4. Each now
	// has a real case in executeCommand whose body IS the old router body; the
	// router still calls it and discards the result, so older gateways are
	// unaffected.
	//
	// Each bails at an ARGS-dependent gate before ANY host I/O -- PROBED with an
	// empty payload against a recording execCommand, not assumed:
	//
	//   dns_blocklist_config -> "no blocklist fields in payload" (0 shell-outs).
	//     NOTE: this required a change. extractDNSBlocklistConfig's FIRST statement
	//     is loadDNSBlocklistState(), which shells out `cat` before reading a single
	//     argument -- the empty-payload probe recorded exactly that. The pure
	//     dnsBlocklistConfigHasFields gate was hoisted ahead of it. A HOST-STATE
	//     gate would not have been sufficient; that is what blocked Wave 2.
	//   tcp_tunnels_sync     -> "tunnels is required" (0 shell-outs, gate precedes
	//     the mutex and every tunnel start/stop).
	//   service_dns_sync     -> "dns_entries is required" (0 shell-outs, gate
	//     precedes coreDNSManager.IsInstalled()).
	//
	// Deliberately NOT bridged from this family:
	//   - tcp_tunnel_config_sync: it has NO args gate. An empty map passes its only
	//     `data == nil` check, `enabled` defaults to false, and the else-branch
	//     STOPS a running tunnel -- TestTrackedBridgeTargetsAreAllLive would tear
	//     down live tunnels on any dev box. Adding a gate is a real behaviour
	//     change, because an absent field legitimately MEANS "disabled" today.
	"dns.blocklist.config": "dns_blocklist_config",
	"tcp.tunnels.sync":     "tcp_tunnels_sync",
	"service.dns.sync":     "service_dns_sync",
}

// delegateToLegacy runs the real handler for a tracked command and translates
// its *CommandResult into the (success, error, result) contract the tracker
// expects. An unlisted type fails closed -- it is never passed through.
func (ch *CommandHandler) delegateToLegacy(cmd *ActiveCommand) (bool, string, map[string]interface{}) {
	legacyType, ok := commandBridgeTable[cmd.CommandType]
	if !ok {
		return false, fmt.Sprintf("unsupported command type: %s", cmd.CommandType), nil
	}

	logger.Debug("Delegating tracked command %s to legacy handler %s", cmd.CommandType, legacyType)

	res := ch.agent.executeCommand(legacyType, cmd.Payload)
	if res == nil {
		return false, fmt.Sprintf("legacy handler %s returned no result", legacyType), nil
	}
	if !res.Success {
		return false, res.Error, nil
	}

	return true, "", map[string]interface{}{"result": res.Result}
}

// handleInterfaceCreate creates a WireGuard interface via updateWireguardConfig
func (ch *CommandHandler) handleInterfaceCreate(cmd *ActiveCommand) (bool, string, map[string]interface{}) {
	return ch.delegateToLegacy(cmd)
}

// handleInterfaceUpdate updates an existing WireGuard interface
func (ch *CommandHandler) handleInterfaceUpdate(cmd *ActiveCommand) (bool, string, map[string]interface{}) {
	return ch.delegateToLegacy(cmd)
}

// handleInterfaceDelete deletes a WireGuard interface
func (ch *CommandHandler) handleInterfaceDelete(cmd *ActiveCommand) (bool, string, map[string]interface{}) {
	return ch.delegateToLegacy(cmd)
}

// handleInterfaceStart starts a WireGuard interface
func (ch *CommandHandler) handleInterfaceStart(cmd *ActiveCommand) (bool, string, map[string]interface{}) {
	return ch.delegateToLegacy(cmd)
}

// handleInterfaceStop stops a WireGuard interface
func (ch *CommandHandler) handleInterfaceStop(cmd *ActiveCommand) (bool, string, map[string]interface{}) {
	return ch.delegateToLegacy(cmd)
}

// handlePeerAdd adds a peer to an interface
func (ch *CommandHandler) handlePeerAdd(cmd *ActiveCommand) (bool, string, map[string]interface{}) {
	return ch.delegateToLegacy(cmd)
}

// handlePeerUpdate rejects peer.update: no real handler exists to delegate to.
// Reporting success here would be a lie, and emulating the update as
// remove-then-add is not atomic -- a failure between the two steps would leave
// the peer removed. An honest error lets the operator use the working path.
func (ch *CommandHandler) handlePeerUpdate(cmd *ActiveCommand) (bool, string, map[string]interface{}) {
	return false, fmt.Sprintf("unsupported command type: %s", cmd.CommandType), nil
}

// handlePeerRemove removes a peer from an interface
func (ch *CommandHandler) handlePeerRemove(cmd *ActiveCommand) (bool, string, map[string]interface{}) {
	return ch.delegateToLegacy(cmd)
}

// handleConfigReload rejects config.reload: the only candidate target
// (updateConfig) has no implementation and changes nothing, so delegating to it
// could never report success for work that actually happened.
func (ch *CommandHandler) handleConfigReload(cmd *ActiveCommand) (bool, string, map[string]interface{}) {
	return false, fmt.Sprintf("unsupported command type: %s", cmd.CommandType), nil
}

// handleSystemStatus returns agent system status from the real getStatus
// handler, enriched with the tracker's own active-command count.
func (ch *CommandHandler) handleSystemStatus(cmd *ActiveCommand) (bool, string, map[string]interface{}) {
	success, errMsg, result := ch.delegateToLegacy(cmd)
	if !success {
		return false, errMsg, nil
	}

	result["active_commands"] = ch.activeCommandCount()
	result["uptime_seconds"] = time.Since(ch.agent.startTime).Seconds()

	return true, "", result
}

// activeCommandCount returns the number of in-flight commands (thread-safe)
func (ch *CommandHandler) activeCommandCount() int {
	ch.mu.RLock()
	defer ch.mu.RUnlock()
	return len(ch.activeCommands)
}

// GetActiveCommands returns currently executing commands
func (ch *CommandHandler) GetActiveCommands() []*ActiveCommand {
	ch.mu.RLock()
	defer ch.mu.RUnlock()

	commands := make([]*ActiveCommand, 0, len(ch.activeCommands))
	for _, cmd := range ch.activeCommands {
		commands = append(commands, cmd)
	}

	return commands
}

// ToJSON converts active command to JSON
func (ac *ActiveCommand) ToJSON() ([]byte, error) {
	return json.Marshal(ac)
}

// ============================================================================
// HELPER FUNCTIONS FOR PAYLOAD EXTRACTION
// ============================================================================

// getBool extracts boolean value from payload
func getBool(payload map[string]interface{}, key string) bool {
	if val, ok := payload[key]; ok {
		if b, ok := val.(bool); ok {
			return b
		}
	}
	return false
}

// getStringSlice extracts string slice from payload
func getStringSlice(payload map[string]interface{}, key string) []string {
	if val, ok := payload[key]; ok {
		if arr, ok := val.([]interface{}); ok {
			result := make([]string, 0, len(arr))
			for _, item := range arr {
				if str, ok := item.(string); ok {
					result = append(result, str)
				}
			}
			return result
		}
	}
	return []string{}
}

// getIntSlice extracts int slice from payload
func getIntSlice(payload map[string]interface{}, key string) []int {
	if val, ok := payload[key]; ok {
		if arr, ok := val.([]interface{}); ok {
			result := make([]int, 0, len(arr))
			for _, item := range arr {
				switch v := item.(type) {
				case int:
					result = append(result, v)
				case float64:
					result = append(result, int(v))
				}
			}
			return result
		}
	}
	return []int{}
}

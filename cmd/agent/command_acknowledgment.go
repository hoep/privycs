package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/hoep/privycs/internal/vpn-service/infrastructure/advanced"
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
	agent         *WebSocketAgent
	activeCommands map[uuid.UUID]*ActiveCommand
	mu            sync.RWMutex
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

	log.Printf("[CommandHandler] Received command: id=%s type=%s", commandID, commandType)

	// Send acknowledgment immediately (within 500ms deadline)
	if err := ch.SendAcknowledgment(commandID); err != nil {
		log.Printf("[ERROR] Failed to send acknowledgment: %v", err)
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
			"command_id":     commandID.String(),
			"acknowledged_at": time.Now().Format(time.RFC3339Nano),
		},
	}

	log.Printf("[CommandHandler] Sending acknowledgment: command_id=%s", commandID)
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

	log.Printf("[CommandHandler] Sending execution start: command_id=%s", commandID)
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

	log.Printf("[CommandHandler] Sending completion: command_id=%s success=%v", commandID, success)
	return ch.agent.sendMessage(completionMsg)
}

// executeCommand executes a command and reports status
func (ch *CommandHandler) executeCommand(cmd *ActiveCommand) {
	// Mark as started
	now := time.Now()
	cmd.StartedAt = &now

	// Send execution start notification
	if err := ch.SendExecutionStart(cmd.ID); err != nil {
		log.Printf("[ERROR] Failed to send execution start: %v", err)
	}

	// Execute command based on type
	success, errorMsg, resultData := ch.dispatchCommand(cmd)

	// Log execution result
	if !success && errorMsg != "" {
		log.Printf("[ERROR] Command execution failed: id=%s type=%s error=%s", cmd.ID, cmd.CommandType, errorMsg)
	}

	// Mark as completed
	completedAt := time.Now()
	cmd.CompletedAt = &completedAt

	// Send completion notification
	if err := ch.SendCompletion(cmd.ID, success, errorMsg, resultData); err != nil {
		log.Printf("[ERROR] Failed to send completion: %v", err)
	}

	// Remove from active commands
	ch.mu.Lock()
	delete(ch.activeCommands, cmd.ID)
	ch.mu.Unlock()

	duration := completedAt.Sub(*cmd.StartedAt)
	log.Printf("[CommandHandler] Command completed: id=%s success=%v duration=%v",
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
	case "killswitch.enable":
		return ch.handleKillSwitchEnable(cmd)
	case "killswitch.disable":
		return ch.handleKillSwitchDisable(cmd)
	case "killswitch.update":
		return ch.handleKillSwitchUpdate(cmd)
	default:
		return false, fmt.Sprintf("unknown command type: %s", cmd.CommandType), nil
	}
}

// ============================================================================
// COMMAND HANDLERS (Placeholder implementations)
// ============================================================================

// handleInterfaceCreate creates a new WireGuard interface
func (ch *CommandHandler) handleInterfaceCreate(cmd *ActiveCommand) (bool, string, map[string]interface{}) {
	// TODO: Implement interface creation logic
	// For now, return success with placeholder data
	log.Printf("[CommandHandler] Executing interface.create: %+v", cmd.Payload)

	result := map[string]interface{}{
		"interface_name": "wg0",
		"status":         "created",
	}

	return true, "", result
}

// handleInterfaceUpdate updates an existing WireGuard interface
func (ch *CommandHandler) handleInterfaceUpdate(cmd *ActiveCommand) (bool, string, map[string]interface{}) {
	log.Printf("[CommandHandler] Executing interface.update: %+v", cmd.Payload)
	return true, "", map[string]interface{}{"status": "updated"}
}

// handleInterfaceDelete deletes a WireGuard interface
func (ch *CommandHandler) handleInterfaceDelete(cmd *ActiveCommand) (bool, string, map[string]interface{}) {
	log.Printf("[CommandHandler] Executing interface.delete: %+v", cmd.Payload)
	return true, "", map[string]interface{}{"status": "deleted"}
}

// handleInterfaceStart starts a WireGuard interface
func (ch *CommandHandler) handleInterfaceStart(cmd *ActiveCommand) (bool, string, map[string]interface{}) {
	log.Printf("[CommandHandler] Executing interface.start: %+v", cmd.Payload)
	return true, "", map[string]interface{}{"status": "started"}
}

// handleInterfaceStop stops a WireGuard interface
func (ch *CommandHandler) handleInterfaceStop(cmd *ActiveCommand) (bool, string, map[string]interface{}) {
	log.Printf("[CommandHandler] Executing interface.stop: %+v", cmd.Payload)
	return true, "", map[string]interface{}{"status": "stopped"}
}

// handlePeerAdd adds a new peer to interface
func (ch *CommandHandler) handlePeerAdd(cmd *ActiveCommand) (bool, string, map[string]interface{}) {
	log.Printf("[CommandHandler] Executing peer.add: %+v", cmd.Payload)
	return true, "", map[string]interface{}{"status": "peer_added"}
}

// handlePeerUpdate updates an existing peer
func (ch *CommandHandler) handlePeerUpdate(cmd *ActiveCommand) (bool, string, map[string]interface{}) {
	log.Printf("[CommandHandler] Executing peer.update: %+v", cmd.Payload)
	return true, "", map[string]interface{}{"status": "peer_updated"}
}

// handlePeerRemove removes a peer from interface
func (ch *CommandHandler) handlePeerRemove(cmd *ActiveCommand) (bool, string, map[string]interface{}) {
	log.Printf("[CommandHandler] Executing peer.remove: %+v", cmd.Payload)
	return true, "", map[string]interface{}{"status": "peer_removed"}
}

// handleConfigReload reloads agent configuration
func (ch *CommandHandler) handleConfigReload(cmd *ActiveCommand) (bool, string, map[string]interface{}) {
	log.Printf("[CommandHandler] Executing config.reload: %+v", cmd.Payload)
	return true, "", map[string]interface{}{"status": "config_reloaded"}
}

// handleSystemStatus returns agent system status
func (ch *CommandHandler) handleSystemStatus(cmd *ActiveCommand) (bool, string, map[string]interface{}) {
	log.Printf("[CommandHandler] Executing system.status")

	result := map[string]interface{}{
		"status":           "online",
		"active_commands":  len(ch.activeCommands),
		"uptime_seconds":   time.Since(ch.agent.startTime).Seconds(),
	}

	return true, "", result
}

// handleKillSwitchEnable enables kill switch for an interface
func (ch *CommandHandler) handleKillSwitchEnable(cmd *ActiveCommand) (bool, string, map[string]interface{}) {
	log.Printf("[CommandHandler] Executing killswitch.enable: %+v", cmd.Payload)

	interfaceName, ok := cmd.Payload["interface_id"].(string)
	if !ok {
		return false, "missing interface_id", nil
	}

	mode, _ := cmd.Payload["mode"].(string)
	if mode == "" {
		mode = "strict"
	}

	// Create Kill Switch configuration
	config := &advanced.KillSwitchConfig{
		VPNInterface:      interfaceName,
		Mode:              mode,
		AllowLAN:          getBool(cmd.Payload, "allow_lan"),
		AllowLoopback:     getBool(cmd.Payload, "allow_loopback"),
		AllowedSubnets:    getStringSlice(cmd.Payload, "allowed_subnets"),
		BlockedSubnets:    getStringSlice(cmd.Payload, "blocked_subnets"),
		AllowedPorts:      getIntSlice(cmd.Payload, "allowed_ports"),
		BlockedPorts:      getIntSlice(cmd.Payload, "blocked_ports"),
		DNSServers:        getStringSlice(cmd.Payload, "dns_servers"),
		DNSLeakProtection: getBool(cmd.Payload, "dns_leak_protection"),
		LeakProtection:    getBool(cmd.Payload, "leak_protection"),
		IPv6Protection:    getBool(cmd.Payload, "ipv6_protection"),
		WebRTCProtection:  getBool(cmd.Payload, "webrtc_protection"),
	}

	// Create and enable Kill Switch
	ks := advanced.NewKillSwitch()
	ctx := context.Background()
	if err := ks.Enable(ctx, config); err != nil {
		return false, fmt.Sprintf("failed to enable kill switch: %v", err), nil
	}

	log.Printf("[KillSwitch] Enabled for interface %s in %s mode", interfaceName, mode)
	return true, "", map[string]interface{}{"status": "kill_switch_enabled", "interface": interfaceName, "mode": mode}
}

// handleKillSwitchDisable disables kill switch for an interface
func (ch *CommandHandler) handleKillSwitchDisable(cmd *ActiveCommand) (bool, string, map[string]interface{}) {
	log.Printf("[CommandHandler] Executing killswitch.disable: %+v", cmd.Payload)

	interfaceName, ok := cmd.Payload["interface_id"].(string)
	if !ok {
		return false, "missing interface_id", nil
	}

	// Create and disable Kill Switch
	ks := advanced.NewKillSwitch()
	ctx := context.Background()
	if err := ks.Disable(ctx); err != nil {
		return false, fmt.Sprintf("failed to disable kill switch: %v", err), nil
	}

	log.Printf("[KillSwitch] Disabled for interface %s", interfaceName)
	return true, "", map[string]interface{}{"status": "kill_switch_disabled", "interface": interfaceName}
}

// handleKillSwitchUpdate updates kill switch configuration for an interface
func (ch *CommandHandler) handleKillSwitchUpdate(cmd *ActiveCommand) (bool, string, map[string]interface{}) {
	log.Printf("[CommandHandler] Executing killswitch.update: %+v", cmd.Payload)

	interfaceName, ok := cmd.Payload["interface_id"].(string)
	if !ok {
		return false, "missing interface_id", nil
	}

	mode, _ := cmd.Payload["mode"].(string)
	if mode == "" {
		mode = "strict"
	}

	// Create Kill Switch configuration (same as Enable)
	config := &advanced.KillSwitchConfig{
		VPNInterface:      interfaceName,
		Mode:              mode,
		AllowLAN:          getBool(cmd.Payload, "allow_lan"),
		AllowLoopback:     getBool(cmd.Payload, "allow_loopback"),
		AllowedSubnets:    getStringSlice(cmd.Payload, "allowed_subnets"),
		BlockedSubnets:    getStringSlice(cmd.Payload, "blocked_subnets"),
		AllowedPorts:      getIntSlice(cmd.Payload, "allowed_ports"),
		BlockedPorts:      getIntSlice(cmd.Payload, "blocked_ports"),
		DNSServers:        getStringSlice(cmd.Payload, "dns_servers"),
		DNSLeakProtection: getBool(cmd.Payload, "dns_leak_protection"),
		LeakProtection:    getBool(cmd.Payload, "leak_protection"),
		IPv6Protection:    getBool(cmd.Payload, "ipv6_protection"),
		WebRTCProtection:  getBool(cmd.Payload, "webrtc_protection"),
	}

	// Update = Disable + Enable with new config
	ks := advanced.NewKillSwitch()
	ctx := context.Background()

	// Disable first (idempotent - won't fail if not enabled)
	if err := ks.Disable(ctx); err != nil {
		log.Printf("[WARN] Failed to disable before update: %v", err)
	}

	// Enable with new config
	if err := ks.Enable(ctx, config); err != nil {
		return false, fmt.Sprintf("failed to update kill switch: %v", err), nil
	}

	log.Printf("[KillSwitch] Updated for interface %s in %s mode", interfaceName, mode)
	return true, "", map[string]interface{}{"status": "kill_switch_updated", "interface": interfaceName, "mode": mode}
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

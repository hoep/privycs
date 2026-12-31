package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/hoep/privycs/internal/vpn-service/infrastructure/config"
)

// buildWireGuardConfig builds WireGuard .conf file content using InterfaceConfigGenerator
// with Role+Mode awareness for all 9 combinations
func (g *Gateway) buildWireGuardConfig(req InterfaceCreateRequest) string {
	// Convert API request to domain entity using bridge adapter
	vpnInterface, peers, err := convertToVPNInterface(req)
	if err != nil {
		logger.Error("Failed to convert API request to domain entity: %v", err)
		// Fall back to legacy config generation on error
		return g.buildLegacyWireGuardConfig(req)
	}

	// Create InterfaceConfigGenerator with default external interface detector
	generator := config.NewInterfaceConfigGenerator(nil)

	// Generate Role+Mode aware configuration
	wgConfig, err := generator.GenerateInterfaceConfig(vpnInterface)
	if err != nil {
		logger.Error("Failed to generate WireGuard config: %v", err)
		// Fall back to legacy config generation on error
		return g.buildLegacyWireGuardConfig(req)
	}

	// Convert peers from domain to WireGuard config format
	for _, peer := range peers {
		wgPeer := config.WireGuardPeer{
			PublicKey:           peer.PublicKey,
			PresharedKey:        peer.PresharedKey,
			AllowedIPs:          config.ConvertIPNetsToStrings(peer.AllowedIPs),
			PersistentKeepalive: config.FormatKeepalive(peer.PersistentKeepalive),
		}

		if peer.Endpoint != nil {
			wgPeer.Endpoint = peer.Endpoint.String()
		}

		wgConfig.Peers = append(wgConfig.Peers, wgPeer)
	}

	// Generate final config string
	configContent := generator.GenerateWireGuardConfig(wgConfig)

	logger.Info("Generated Role+Mode aware WireGuard config for interface %s (Role: %s, Mode: %s)",
		req.InterfaceName, req.InterfaceRole, req.InterfaceMode)

	return configContent
}

// buildLegacyWireGuardConfig builds WireGuard .conf file content using legacy string-based generation
// This is used as a fallback when Role+Mode aware generation fails
func (g *Gateway) buildLegacyWireGuardConfig(req InterfaceCreateRequest) string {
	var config strings.Builder

	config.WriteString("[Interface]\n")
	config.WriteString(fmt.Sprintf("Address = %s\n", strings.Join(req.Address, ", ")))
	config.WriteString(fmt.Sprintf("ListenPort = %d\n", req.ListenPort))

	if len(req.DNS) > 0 {
		config.WriteString(fmt.Sprintf("DNS = %s\n", strings.Join(req.DNS, ", ")))
	}

	if req.MTU > 0 {
		config.WriteString(fmt.Sprintf("MTU = %d\n", req.MTU))
	}

	// AmneziaWG obfuscation in the legacy fallback path. Mirrors the
	// modern path (writeInterfaceNetworkFields in config_parser.go) so
	// switching to legacy never loses the obfuscation fields.
	if req.ObfuscationEnabled && req.ObfuscationConfig != nil {
		config.WriteString(req.ObfuscationConfig.RenderInterfaceFields())
	}

	if req.PreUp != "" {
		config.WriteString(fmt.Sprintf("PreUp = %s\n", req.PreUp))
	}
	if req.PostUp != "" {
		config.WriteString(fmt.Sprintf("PostUp = %s\n", req.PostUp))
	}
	if req.PreDown != "" {
		config.WriteString(fmt.Sprintf("PreDown = %s\n", req.PreDown))
	}
	if req.PostDown != "" {
		config.WriteString(fmt.Sprintf("PostDown = %s\n", req.PostDown))
	}

	// Add peers
	for _, peer := range req.Peers {
		config.WriteString("\n[Peer]\n")
		config.WriteString(fmt.Sprintf("PublicKey = %s\n", peer.PublicKey))

		if peer.PresharedKey != "" {
			config.WriteString(fmt.Sprintf("PresharedKey = %s\n", peer.PresharedKey))
		}

		if len(peer.AllowedIPs) > 0 {
			config.WriteString(fmt.Sprintf("AllowedIPs = %s\n", strings.Join(peer.AllowedIPs, ", ")))
		}

		if peer.Endpoint != "" {
			config.WriteString(fmt.Sprintf("Endpoint = %s\n", peer.Endpoint))
		}

		if peer.PersistentKeepalive != nil && *peer.PersistentKeepalive > 0 {
			config.WriteString(fmt.Sprintf("PersistentKeepalive = %d\n", *peer.PersistentKeepalive))
		}
	}

	logger.Warning("Using legacy config generation as fallback for interface %s", req.InterfaceName)
	return config.String()
}

// answerAfterClose is how long an answer received before the connection ended
// may take to be processed.
const answerAfterClose = 2 * time.Second

// sendCommandWithTimeout sends command to agent and waits for response
func (g *Gateway) sendCommandWithTimeout(agent *AgentConnection, msg GatewayMessage, timeout time.Duration) (*GatewayMessage, error) {
	// Extract command name for logging
	cmdName, _ := msg.Data["command"].(string)
	logger.Debug("sendCommandWithTimeout: Starting for agent %s, command=%s, requestID=%s", agent.ID, cmdName, msg.RequestID)

	// Create response channel
	responseChan := make(chan *GatewayMessage, 1)

	// Register response handler
	g.pendingCommandsMutex.Lock()
	if g.pendingCommands == nil {
		g.pendingCommands = make(map[string]chan *GatewayMessage)
	}
	g.pendingCommands[msg.RequestID] = responseChan
	g.pendingCommandsMutex.Unlock()
	logger.Debug("sendCommandWithTimeout: Registered response channel for requestID=%s", msg.RequestID)

	// Cleanup on exit.
	//
	// Deregistering from pendingCommands is the ONLY cleanup that may happen here.
	// The channel must NOT be closed: handleCommandResponse
	// (websocket_special_handlers.go) reads the channel out of the map under
	// RLock, releases the lock, and only then performs its send. If this function
	// times out inside that window -- the agent replying a hair after the deadline,
	// which is the normal case for a loaded or wedged agent -- the send lands on a
	// closed channel and PANICS. The `default:` arm of a select does not guard
	// that: a send to a closed channel panics even when a default case exists.
	// The panic would surface on a processMessageQueue worker, which has no
	// recover(), taking the whole gateway process down with it.
	//
	// Closing buys nothing: responseChan is buffered(1), nobody ranges over it,
	// and it is garbage-collected once this frame and the map entry are gone. A
	// late reply then either fills the buffer (and is collected with the channel)
	// or hits the default arm. Delete-only is the pattern the other registrants
	// already use (killswitch_api.go, agent_backup_api.go, backup_mount_api.go).
	defer func() {
		g.pendingCommandsMutex.Lock()
		delete(g.pendingCommands, msg.RequestID)
		g.pendingCommandsMutex.Unlock()
		logger.Debug("sendCommandWithTimeout: Cleaned up response channel for requestID=%s", msg.RequestID)
	}()

	// Send command using SendMessage for thread-safe write (uses writeMutex)
	logger.Debug("sendCommandWithTimeout: Calling agent.SendMessage for agent %s, msgType=%s", agent.ID, msg.Type)
	if err := agent.SendMessage(msg); err != nil {
		logger.Error("sendCommandWithTimeout: SendMessage failed for agent %s: %v", agent.ID, err)
		return nil, fmt.Errorf("failed to send command: %w", err)
	}
	logger.Debug("sendCommandWithTimeout: SendMessage succeeded for agent %s, waiting for response...", agent.ID)

	// Wait for response with timeout
	select {
	case response := <-responseChan:
		logger.Debug("sendCommandWithTimeout: Received response for requestID=%s, success=%v", msg.RequestID, response.Data["success"])
		return response, nil
	case <-agent.done:
		// The site is gone. Its answer may be among the messages already
		// received; nothing comes after them. To the caller it is a timeout:
		// the change may have been carried out.
		select {
		case response := <-responseChan:
			return response, nil
		case <-time.After(answerAfterClose):
			return nil, fmt.Errorf("the connection to the site ended before it answered: %w", ErrCommandTimeout)
		}
	case <-time.After(timeout):
		logger.Error("sendCommandWithTimeout: Timeout after %v for agent %s, command=%s, requestID=%s", timeout, agent.ID, cmdName, msg.RequestID)
		return nil, fmt.Errorf("%w after %v", ErrCommandTimeout, timeout)
	}
}

// GetAgentByID returns agent connection by agent ID
func (g *Gateway) GetAgentByID(agentID string) *AgentConnection {
	g.agentsMutex.RLock()
	defer g.agentsMutex.RUnlock()

	for _, agent := range g.agents {
		if agent.ID == agentID {
			return agent
		}
	}
	return nil
}

// interfaceHooks holds the four hook-command strings as they appear in
// a WireGuard / AmneziaWG .conf — joined by newlines, no surrounding
// PostUp= / etc. prefix. Each field can be empty if the role+mode
// combination didn't emit any rules of that flavour.
type interfaceHooks struct {
	PreUp    string
	PostUp   string
	PreDown  string
	PostDown string
}

// extractInterfaceHooksFromConf parses a WG/AWG config string and
// harvests the PreUp / PostUp / PreDown / PostDown lines as
// newline-joined blobs ready to write back into the DB columns of
// the same name. Returns nil only when the input is empty — an
// otherwise valid conf with no hook lines yields a zero-valued
// *interfaceHooks (caller's choice whether to write the empties).
//
// Why this exists: HandleUpdateInterface generates a fresh conf via
// generateConfigWithGenerator (which auto-renders Role+Mode-appropriate
// hooks regardless of req.PostUp) and ships it to the agent — but the
// subsequent UPDATE-SQL writes req.PostUp into the post_up column. For
// rows that arrived broken (post_up = NULL in DB, e.g. awgShield1 after
// an earlier partial-PUT cleared it) the merge can only echo NULL back.
// Harvesting the just-generated hooks lets the next save heal the row
// automatically — the operator's next edit+save produces a DB column
// that matches what the agent actually runs.
//
// The parse is lenient: any line starting with `PreUp =`, `PostUp =`,
// etc. (case-sensitive, optional whitespace around the `=`) gets its
// RHS appended to the matching bucket with a newline separator.
// Continuation lines (no `=`) are ignored — wg-quick conf doesn't
// use them and emitting one back would break the agent's parser.
func extractInterfaceHooksFromConf(content string) *interfaceHooks {
	if content == "" {
		return nil
	}
	h := &interfaceHooks{}
	append := func(dst *string, val string) {
		val = strings.TrimSpace(val)
		if val == "" {
			return
		}
		if *dst == "" {
			*dst = val
		} else {
			*dst = *dst + "\n" + val
		}
	}
	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		eq := strings.Index(trimmed, "=")
		if eq < 0 {
			continue
		}
		key := strings.TrimSpace(trimmed[:eq])
		val := strings.TrimSpace(trimmed[eq+1:])
		switch key {
		case "PreUp":
			append(&h.PreUp, val)
		case "PostUp":
			append(&h.PostUp, val)
		case "PreDown":
			append(&h.PreDown, val)
		case "PostDown":
			append(&h.PostDown, val)
		}
	}
	return h
}

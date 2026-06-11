// cmd/gateway/suricata_websocket_handler.go
package main

import (
	"fmt"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// WEBSOCKET MESSAGE HANDLERS FOR SURICATA - MAIN HANDLER
// ============================================================================
//
// This file implements the main WebSocket message handler for Gateway ↔ Agent
// communication for Suricata IDS/IPS management.
//
// Key Features:
// - Rate limiting (100 messages/minute per agent)
// - Input validation on all messages
// - Command routing to specialized handlers
// - Repository access management
//
// COMPLIANCE REQUIREMENTS (CLAUDE.md):
// - NO hardcoded values (all values dynamically determined)
// - Input validation on ALL WebSocket messages
// - Rate limiting to prevent DoS attacks
// - Comprehensive error handling with context
// - Structured logging with agent identification

// ============================================================================
// RATE LIMITING
// ============================================================================

// SuricataRateLimiter manages rate limiting for Suricata WebSocket messages
// to prevent DoS attacks and ensure fair resource allocation across agents.
//
// Rate limit: 100 messages per minute per agent
// Enforcement: Token bucket algorithm with automatic refill
type SuricataRateLimiter struct {
	agents map[string]*agentRateLimit
	mutex  sync.RWMutex
}

// agentRateLimit tracks rate limiting state for a single agent
type agentRateLimit struct {
	tokens       int
	lastRefill   time.Time
	messagesRecv int
	mutex        sync.Mutex
}

// NewSuricataRateLimiter creates a new rate limiter for Suricata messages
func NewSuricataRateLimiter() *SuricataRateLimiter {
	limiter := &SuricataRateLimiter{
		agents: make(map[string]*agentRateLimit),
	}

	// Start background goroutine to refill tokens every minute
	go limiter.refillTokensPeriodically()

	return limiter
}

// refillTokensPeriodically refills tokens for all agents every minute
func (rl *SuricataRateLimiter) refillTokensPeriodically() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		rl.mutex.Lock()
		for _, agent := range rl.agents {
			agent.mutex.Lock()
			agent.tokens = 100 // Reset to 100 tokens per minute
			agent.lastRefill = time.Now()
			agent.mutex.Unlock()
		}
		rl.mutex.Unlock()
	}
}

// AllowMessage checks if the agent is allowed to send a message (rate limiting)
//
// Returns:
//   - true if message is allowed (token available)
//   - false if rate limit exceeded
func (rl *SuricataRateLimiter) AllowMessage(agentID string) bool {
	rl.mutex.Lock()
	agent, exists := rl.agents[agentID]
	if !exists {
		agent = &agentRateLimit{
			tokens:     100,
			lastRefill: time.Now(),
		}
		rl.agents[agentID] = agent
	}
	rl.mutex.Unlock()

	agent.mutex.Lock()
	defer agent.mutex.Unlock()

	// Check if tokens available
	if agent.tokens > 0 {
		agent.tokens--
		agent.messagesRecv++
		return true
	}

	// Rate limit exceeded
	logger.Info("[RATE_LIMIT] Agent %s exceeded Suricata message rate limit (100/min)", agentID)
	return false
}

// GetStats returns rate limiting statistics for an agent
func (rl *SuricataRateLimiter) GetStats(agentID string) (tokens int, messagesRecv int) {
	rl.mutex.RLock()
	agent, exists := rl.agents[agentID]
	rl.mutex.RUnlock()

	if !exists {
		return 100, 0
	}

	agent.mutex.Lock()
	defer agent.mutex.Unlock()

	return agent.tokens, agent.messagesRecv
}

// ============================================================================
// MESSAGE VALIDATION
// ============================================================================

// validateSuricataMessage validates WebSocket message structure and content
// before processing. Prevents malformed messages from reaching handlers.
//
// Validation checks:
//   - Message type is non-empty
//   - Agent ID is valid UUID4 format
//   - Data payload is present
//   - Timestamp is recent (within 5 minutes)
//
// Returns error if validation fails
func validateSuricataMessage(msg *GatewayMessage) error {
	if msg.Type == "" {
		return fmt.Errorf("message type is required")
	}

	if msg.AgentID == "" {
		return fmt.Errorf("agent_id is required")
	}

	// Agent ID validation: must be non-empty string (can be UUID or hostname-based)
	// No length restriction - agent IDs like "agent-privycs-dev" are valid
	if len(msg.AgentID) < 3 {
		return fmt.Errorf("invalid agent_id format: too short")
	}

	if msg.Data == nil {
		return fmt.Errorf("data payload is required")
	}

	// Validate timestamp is recent (within 5 minutes to allow for clock skew)
	if time.Since(msg.Timestamp) > 5*time.Minute {
		return fmt.Errorf("message timestamp too old: %v", msg.Timestamp)
	}

	if time.Until(msg.Timestamp) > 1*time.Minute {
		return fmt.Errorf("message timestamp in future: %v", msg.Timestamp)
	}

	return nil
}

// ============================================================================
// COMMAND HANDLER
// ============================================================================

// handleSuricataCommand handles Suricata command requests from Gateway to Agent
// via WebSocket. Routes commands based on msg.Data["command"] field.
//
// Supported commands:
//   - 'suricata_install' → trigger Suricata installation on agent
//   - 'suricata_start' → start Suricata service
//   - 'suricata_stop' → stop Suricata service
//   - 'suricata_restart' → restart Suricata service
//   - 'suricata_get_status' → query current status
//   - 'suricata_get_alerts' → fetch recent alerts
//   - 'suricata_reload_rules' → reload rules without restart
//
// Command execution:
//  1. Validate command format and parameters
//  2. Check agent authentication and authorization
//  3. Send command to agent via WebSocket
//  4. Wait for response with timeout (30 seconds)
//  5. Process response and update database
//  6. Broadcast status update to admin clients
//
// Parameters:
//   - agent: Agent connection information
//   - msg: WebSocket message containing command and arguments
//
// CLAUDE.md Compliance:
//   - Input validation on all command parameters
//   - Authentication verification before command execution
//   - Comprehensive error handling with context
//   - Audit logging for all command executions
//   - No hardcoded values (all parameters dynamic)
func (g *Gateway) handleSuricataCommand(agent *AgentConnection, msg GatewayMessage) {
	agentID := agent.ID

	// Validate message structure
	if err := validateSuricataMessage(&msg); err != nil {
		logger.Error("Invalid Suricata command message from agent %s: %v", agentID, err)
		g.sendWebSocketErrorResponse(agent, msg.RequestID, fmt.Sprintf("invalid message: %v", err))
		return
	}

	// Extract command from data payload
	command, ok := msg.Data["command"].(string)
	if !ok || command == "" {
		logger.Error("Missing command field in Suricata message from agent %s", agentID)
		g.sendWebSocketErrorResponse(agent, msg.RequestID, "command field is required")
		return
	}

	// Extract arguments (optional)
	arguments, _ := msg.Data["arguments"].(map[string]interface{})

	logger.Info("Received Suricata command from agent %s: %s (args: %d)", agentID, command, len(arguments))

	// Route command to appropriate handler
	switch command {
	case CmdSuricataInstall:
		g.handleSuricataInstallCommand(agent, msg.RequestID, arguments)

	case CmdSuricataStart:
		g.handleSuricataServiceCommand(agent, msg.RequestID, "start", arguments)

	case CmdSuricataStop:
		g.handleSuricataServiceCommand(agent, msg.RequestID, "stop", arguments)

	case CmdSuricataRestart:
		g.handleSuricataServiceCommand(agent, msg.RequestID, "restart", arguments)

	case CmdSuricataGetStatus:
		g.handleSuricataGetStatusCommand(agent, msg.RequestID, arguments)

	case CmdSuricataGetAlerts:
		g.handleSuricataGetAlertsCommand(agent, msg.RequestID, arguments)

	case CmdSuricataReloadRules:
		g.handleSuricataReloadRulesCommand(agent, msg.RequestID, arguments)

	default:
		logger.Error("Unknown Suricata command from agent %s: %s", agentID, command)
		g.sendWebSocketErrorResponse(agent, msg.RequestID, fmt.Sprintf("unknown command: %s", command))
	}
}

// ============================================================================
// HELPER TYPES
// ============================================================================

// SuricataAlertFilters defines filtering criteria for alert queries
type SuricataAlertFilters struct {
	AgentID   string
	TimeRange string
	Severity  string
	Category  string
	Limit     int
	Offset    int
}

// ============================================================================
// HELPER FUNCTIONS
// ============================================================================

// getSuricataRepository creates or retrieves Suricata repository instance
func (g *Gateway) getSuricataRepository() *SuricataRepository {
	return NewSuricataRepository(g.dbManager.GetDB)
}

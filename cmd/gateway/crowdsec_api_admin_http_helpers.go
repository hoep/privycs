package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/hoep/privycs/pkg/security"
)

// ============================================================================
// ADMIN HTTP HELPERS
// ============================================================================
// Helper functions for admin CrowdSec HTTP handlers
//
// SYNCHRONOUS AGENT ROUND-TRIP (admin-initiated actions)
//
// Manual ban / unban are admin-initiated: a human clicked a button and is
// waiting for the answer. They are NOT a hot path (that is the Suricata
// autoban, which must stay asynchronous), so the correct shape here is a
// synchronous round-trip -- the operator learns at the moment they click
// whether the rule actually landed on the host.
//
// Previously the command was dispatched fire-and-forget: a successful socket
// write was recorded as an active ban. The database claimed the IP was blocked
// while the kernel had no rule at all -- and nothing ever corrected it.
//
// crowdsec_decisions has NO pending/failed state (only is_active + deleted_at),
// so "persist pending, promote on confirmation" is not representable without a
// schema change. Instead the order is inverted: the agent confirms FIRST, the
// row is written SECOND. Nothing is ever persisted that the agent has not
// acknowledged, so the row can no longer outrun the kernel.

// crowdsecCommandTimeout bounds the wait for an agent to acknowledge a manual
// ban/unban. The agent shells out to cscli, which needs seconds at worst.
const crowdsecCommandTimeout = 20 * time.Second

// crowdsecNotInstalledMarker is the exact failure the agent reports when the
// host has no CrowdSec (cmd/agent/crowdsec_commands.go). For the agent the
// operator explicitly picked, that is a real failure. For the ban fan-out to
// every OTHER connected agent it is a benign no-op: there is nothing to enforce
// on that host, so it is reported as skipped rather than failed. Alarming on it
// would train the operator to ignore the alarm.
const crowdsecNotInstalledMarker = "CrowdSec is not installed"

// isCrowdSecMissingOnAgent reports whether an agent rejected a CrowdSec command
// because CrowdSec is not installed on that host.
func isCrowdSecMissingOnAgent(err error) bool {
	return err != nil && strings.Contains(err.Error(), crowdsecNotInstalledMarker)
}

// sendCrowdSecCommandAndWait dispatches a CrowdSec command to a single agent and
// BLOCKS until that agent reports the outcome. It returns nil ONLY when the agent
// confirmed it applied the command. Any other case -- agent not connected, no
// reply within the timeout, unreadable reply, or an explicit failure -- returns
// an error, because a reply nobody can read is the same as no reply at all.
func sendCrowdSecCommandAndWait(g *Gateway, agentID string, command map[string]interface{}, timeout time.Duration) error {
	agent := g.GetAgentByID(agentID)
	if agent == nil {
		return fmt.Errorf("agent %s is not connected", agentID)
	}

	cmdName, _ := command["command"].(string)

	msg := GatewayMessage{
		Type:      MessageTypeCommand,
		AgentID:   agentID,
		Timestamp: time.Now(),
		Data:      command,
		RequestID: fmt.Sprintf("%s-%d", cmdName, time.Now().UnixNano()),
	}

	response, err := g.sendCommandWithTimeout(agent, msg, timeout)
	if err != nil {
		return fmt.Errorf("agent %s did not acknowledge %s: %w", agentID, cmdName, err)
	}
	if response == nil || response.Data == nil {
		return fmt.Errorf("agent %s returned an empty response for %s", agentID, cmdName)
	}

	success, ok := response.Data["success"].(bool)
	if !ok {
		return fmt.Errorf("agent %s returned a %s response without a success flag", agentID, cmdName)
	}
	if !success {
		if errMsg, _ := response.Data["error"].(string); errMsg != "" {
			return fmt.Errorf("agent %s rejected %s: %s", agentID, cmdName, errMsg)
		}
		return fmt.Errorf("agent %s reported %s as failed without an error message", agentID, cmdName)
	}

	return nil
}

// validateIPOrCIDRInput validates IP or CIDR input
func validateIPOrCIDRInput(input string) (isIP bool, isCIDR bool, err error) {
	// Import security package functions
	isIP, isCIDR, err = security.ValidateIPOrCIDR(input)
	if err != nil {
		logger.Error("Invalid IP/CIDR input: %s - %v", input, err)
	}
	return
}

// parseIPForStorage / normalizeDecisionType moved to
// internal/gateway/services (crowdsec_decision_service.go)

// extractUsername returns who is making the request, from the verified token.
// It used to read the client-supplied X-User-Email header, which the console
// never sent and anyone could set, so every ban was recorded as "admin".
func extractUsername(r *http.Request) string {
	if claims, ok := GetUserClaims(r); ok && claims != nil {
		if claims.Email != "" {
			return claims.Email
		}
		if claims.UserID != "" {
			return claims.UserID
		}
	}
	return "admin"
}

// auditManualBan writes a manual ban or unban to the audit log (auth_audit_log,
// the table the Audit Log page shows), with the admin and their address.
func (g *Gateway) auditManualBan(r *http.Request, action, details string) {
	if g.dbManager == nil {
		return
	}
	db := g.dbManager.GetDB()
	if db == nil {
		return
	}
	userID := ""
	if claims, ok := GetUserClaims(r); ok && claims != nil {
		userID = claims.UserID
	}
	var ip interface{}
	if parsed := net.ParseIP(trustedClientIP(r)); parsed != nil {
		ip = parsed.String()
	}
	_, err := db.ExecContext(r.Context(), `
		INSERT INTO auth_audit_log (user_id, action, event_type, metadata, ip_address, user_agent, success, created_at)
		VALUES (NULLIF($1, ''), $2, $2, jsonb_build_object('details', $3::text), $4::inet, $5, true, NOW())`,
		userID, action, details, ip, r.UserAgent())
	if err != nil {
		logger.Warning("Failed to write audit entry %s: %v", action, err)
	}
}

// calculateBanConfig calculates ban duration configuration
func calculateBanConfig(duration *string, ipAddress string) (*banDurationConfig, error) {
	if duration != nil && *duration != "" {
		banConfig, err := calculateBanDuration(*duration)
		if err != nil {
			logger.Error("Failed to calculate ban duration for %s: %v", ipAddress, err)
			return nil, err
		}
		logger.Info("Creating ban for %s", ipAddress)
		return banConfig, nil
	}
	return nil, nil
}

// createDecision creates a new CrowdSec decision object
func createDecision(agentID string, ipAddress net.IP, req CrowdSecDecisionRequest, username string, banConfig *banDurationConfig) *CrowdSecDecision {
	emptyMetadata := json.RawMessage([]byte("{}"))

	// Generate unique decision ID for manual bans
	decisionID := services.GenerateDecisionID(ipAddress, req.DecisionType)

	// Store original CIDR notation if provided
	var cidrRange *string
	if strings.Contains(req.IPAddress, "/") {
		cidrRange = &req.IPAddress
	}

	decision := &CrowdSecDecision{
		AgentID:      agentID,
		DecisionID:   &decisionID,
		IPAddress:    ipAddress,
		CIDRRange:    cidrRange,
		DecisionType: req.DecisionType,
		Origin:       "manual",
		Duration:     nil,
		ExpiresAt:    nil,
		IsActive:     true,
		Reason:       req.Reason,
		CreatedBy:    &username,
		Metadata:     emptyMetadata,
	}

	// Apply ban configuration if calculated
	if banConfig != nil {
		decision.Duration = banConfig.duration
		decision.ExpiresAt = banConfig.expiresAt
	}

	return decision
}

// generateDecisionID moved to internal/gateway/services.GenerateDecisionID

// storeDecision stores decision in database
func storeDecision(ctx context.Context, g *Gateway, agentID string, decision *CrowdSecDecision) error {
	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	if err := repo.CreateDecision(ctx, decision); err != nil {
		logger.Error("Failed to create manual block for agent %s: %v", agentID, err)
		return err
	}

	logger.Info("[SUCCESS] Manual block created for agent %s (IP: %s, Type: %s)", agentID, decision.IPAddress, decision.DecisionType)
	return nil
}

// broadcastDecisionUpdates broadcasts decision updates to frontend
func broadcastDecisionUpdates(g *Gateway, decision *CrowdSecDecision) {
	g.broadcastSecurityBanCreated(decision)
	g.broadcastActiveBansCount()
	g.broadcastSecurityAlertCount()
}

// otherConnectedAgents returns the AGENT IDs of every connected agent except the
// source agent.
//
// It reads agent.ID, not the map key. Both the WebSocket command and the
// crowdsec_decisions rows are keyed by agent ID, so a fan-out driven by the map
// key would ban an agent that does not exist and store the decision under a
// bogus agent_id the moment the two ever diverge.
//
// The virtual pseudo-agent (privycs-system) has no WebSocket connection: it can
// neither receive the command nor answer it, so it is excluded here exactly as
// GetConnectedAgents excludes it. A real hybrid gateway-host agent (Conn != nil)
// is kept.
func (g *Gateway) otherConnectedAgents(sourceAgentID string) []string {
	g.agentsMutex.RLock()
	defer g.agentsMutex.RUnlock()

	agentIDs := make([]string, 0, len(g.agents))
	for _, agent := range g.agents {
		if agent == nil || agent.ID == "" || agent.ID == sourceAgentID {
			continue
		}
		if agent.IsSystemAgent && agent.Conn == nil {
			continue
		}
		agentIDs = append(agentIDs, agent.ID)
	}
	return agentIDs
}

// banFanoutResult reports what actually happened on each agent of a ban/unban
// fan-out. Synced holds the agents that CONFIRMED the rule; Skipped holds agents
// that have no CrowdSec (nothing to enforce, no alarm); Failed holds the agents
// where the command genuinely did not land, with the reason.
type banFanoutResult struct {
	Synced  []string          `json:"synced"`
	Skipped map[string]string `json:"skipped,omitempty"`
	Failed  map[string]string `json:"failed,omitempty"`
}

// record folds a single agent outcome into the result. Safe for concurrent use.
func (r *banFanoutResult) record(mu *sync.Mutex, agentID string, err error) {
	mu.Lock()
	defer mu.Unlock()

	switch {
	case err == nil:
		r.Synced = append(r.Synced, agentID)
	case isCrowdSecMissingOnAgent(err):
		r.Skipped[agentID] = err.Error()
	default:
		r.Failed[agentID] = err.Error()
	}
}

// syncManualBanToAllAgents replicates a manual ban to all other connected agents.
// Each agent is asked FIRST and the decision row is written only for the agents
// that confirmed the rule, so a row never claims a ban the host does not have.
// The fan-out runs in parallel: total latency stays bounded by one timeout
// instead of growing with the number of agents.
// Returns nil when there is no other connected agent.
func (g *Gateway) syncManualBanToAllAgents(ctx context.Context, sourceAgentID string, ipAddress net.IP, req CrowdSecDecisionRequest, username string, banConfig *banDurationConfig) *banFanoutResult {
	agentIDs := g.otherConnectedAgents(sourceAgentID)
	if len(agentIDs) == 0 {
		return nil
	}

	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	result := &banFanoutResult{
		Skipped: make(map[string]string),
		Failed:  make(map[string]string),
	}

	var mu sync.Mutex
	var wg sync.WaitGroup

	for _, targetAgentID := range agentIDs {
		wg.Add(1)
		go func(targetAgentID string) {
			defer wg.Done()

			// Already banned on this agent: leave the existing row alone.
			existing, err := repo.GetDecisionByIP(ctx, targetAgentID, ipAddress)
			if err != nil {
				result.record(&mu, targetAgentID, fmt.Errorf("failed to check existing ban: %w", err))
				return
			}
			if existing != nil {
				logger.Info("[BAN-SYNC] IP %s already banned on %s, skipping", ipAddress, targetAgentID)
				result.record(&mu, targetAgentID, nil)
				return
			}

			// Ask the agent FIRST -- persist only what it confirms.
			if err := sendBlockCommandToAgent(g, targetAgentID, req); err != nil {
				if isCrowdSecMissingOnAgent(err) {
					logger.Info("[BAN-SYNC] Agent %s has no CrowdSec, nothing to enforce for %s", targetAgentID, ipAddress)
				} else {
					logger.Warning("[BAN-SYNC] Ban for %s NOT applied on agent %s: %v", ipAddress, targetAgentID, err)
				}
				result.record(&mu, targetAgentID, err)
				return
			}

			decision := createDecision(targetAgentID, ipAddress, req, username, banConfig)
			if err := storeDecision(ctx, g, targetAgentID, decision); err != nil {
				// The rule IS on the host but we could not record it. Roll the
				// agent back so the kernel and the database agree again.
				logger.Error("[BAN-SYNC] Ban for %s applied on agent %s but NOT stored: %v - rolling back on the agent", ipAddress, targetAgentID, err)
				if rollbackErr := sendUnblockCommandToAgent(g, targetAgentID, req.IPAddress); rollbackErr != nil {
					logger.Error("[BAN-SYNC] Rollback of the unrecorded ban for %s on agent %s FAILED: %v - the host still blocks this IP with no decision row", ipAddress, targetAgentID, rollbackErr)
				}
				result.record(&mu, targetAgentID, fmt.Errorf("ban applied on the agent but not stored: %w", err))
				return
			}

			logger.Info("[BAN-SYNC] Manual ban for %s confirmed by agent %s", ipAddress, targetAgentID)
			result.record(&mu, targetAgentID, nil)
		}(targetAgentID)
	}

	wg.Wait()

	logger.Info("[BAN-SYNC] Manual ban for %s: %d confirmed, %d skipped, %d failed",
		ipAddress, len(result.Synced), len(result.Skipped), len(result.Failed))

	return result
}

// syncManualUnbanToAllAgents removes a manual ban from all other agents. The row
// is deleted only for the agents that CONFIRMED the rule is gone -- an agent that
// never answered still blocks the IP, and the database must keep saying so.
// Returns nil when there is no other connected agent.
func (g *Gateway) syncManualUnbanToAllAgents(ctx context.Context, sourceAgentID string, ipAddress net.IP, ipStr string) *banFanoutResult {
	agentIDs := g.otherConnectedAgents(sourceAgentID)
	if len(agentIDs) == 0 {
		return nil
	}

	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	result := &banFanoutResult{
		Skipped: make(map[string]string),
		Failed:  make(map[string]string),
	}

	var mu sync.Mutex
	var wg sync.WaitGroup

	for _, targetAgentID := range agentIDs {
		wg.Add(1)
		go func(targetAgentID string) {
			defer wg.Done()

			// Ask the agent FIRST. cscli treats "no decision found" as success,
			// so an agent that never had the ban confirms without complaining.
			if err := sendUnblockCommandToAgent(g, targetAgentID, ipStr); err != nil {
				if isCrowdSecMissingOnAgent(err) {
					logger.Info("[BAN-SYNC] Agent %s has no CrowdSec, nothing to unblock for %s", targetAgentID, ipStr)
				} else {
					logger.Warning("[BAN-SYNC] Unblock of %s NOT applied on agent %s: %v", ipStr, targetAgentID, err)
				}
				result.record(&mu, targetAgentID, err)
				return
			}

			// DeleteDecision errors when there is no active row for this agent --
			// which is exactly the case for every agent that never had the ban.
			// That is not a failure of the unblock, so it is not reported as one.
			if err := repo.DeleteDecision(ctx, targetAgentID, ipAddress); err != nil {
				logger.Debug("[BAN-SYNC] No active decision row for %s on agent %s: %v", ipStr, targetAgentID, err)
			}

			logger.Info("[BAN-SYNC] Unblock of %s confirmed by agent %s", ipStr, targetAgentID)
			result.record(&mu, targetAgentID, nil)
		}(targetAgentID)
	}

	wg.Wait()

	logger.Info("[BAN-SYNC] Unblock of %s: %d confirmed, %d skipped, %d failed",
		ipStr, len(result.Synced), len(result.Skipped), len(result.Failed))

	return result
}

// sendBlockCommandToAgent sends the block command to an agent and WAITS for the
// agent to report the outcome. It returns nil only when the agent confirmed the
// rule exists on the host. The caller MUST NOT persist an active ban unless this
// returns nil.
func sendBlockCommandToAgent(g *Gateway, agentID string, req CrowdSecDecisionRequest) error {
	durationStr := ""
	if req.Duration != nil {
		durationStr = *req.Duration
	}

	return sendCrowdSecCommandAndWait(g, agentID, map[string]interface{}{
		"command":       "crowdsec_block_ip",
		"ip_address":    req.IPAddress,
		"decision_type": req.DecisionType,
		"duration":      durationStr,
		"reason":        req.Reason,
	}, crowdsecCommandTimeout)
}

// sendUnblockCommandToAgent sends the unblock command to an agent and WAITS for
// the agent to report the outcome. It returns nil only when the agent confirmed
// the rule is gone. The caller MUST NOT delete the decision row unless this
// returns nil -- otherwise the database stops reporting a ban the host still
// enforces.
func sendUnblockCommandToAgent(g *Gateway, agentID string, ipStr string) error {
	return sendCrowdSecCommandAndWait(g, agentID, map[string]interface{}{
		"command":    "crowdsec_unblock_ip",
		"ip_address": ipStr,
	}, crowdsecCommandTimeout)
}

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/security"
)

// ============================================================================
// ADMIN HTTP HELPERS
// ============================================================================
// Helper functions for admin CrowdSec HTTP handlers

// validateIPOrCIDRInput validates IP or CIDR input
func validateIPOrCIDRInput(input string) (isIP bool, isCIDR bool, err error) {
	// Import security package functions
	isIP, isCIDR, err = security.ValidateIPOrCIDR(input)
	if err != nil {
		logger.Error("Invalid IP/CIDR input: %s - %v", input, err)
	}
	return
}

// parseIPForStorage parses IP address for database storage
func parseIPForStorage(input string, isIP, isCIDR bool) net.IP {
	if isIP {
		return net.ParseIP(input)
	}
	if isCIDR {
		// For CIDR, parse the network address
		parts := strings.Split(input, "/")
		if len(parts) == 2 {
			return net.ParseIP(parts[0])
		}
	}
	return nil
}

// normalizeDecisionType validates and normalizes decision type
func normalizeDecisionType(decisionType string) string {
	if decisionType != "ban" && decisionType != "captcha" && decisionType != "throttle" {
		return "ban" // Default to ban
	}
	return decisionType
}

// extractUsername extracts username from request headers
func extractUsername(r *http.Request) string {
	username := r.Header.Get("X-User-Email")
	if username == "" {
		username = "admin"
	}
	return username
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
	decisionID := generateDecisionID(ipAddress, req.DecisionType)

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

// generateDecisionID generates a unique decision ID for manual bans
func generateDecisionID(ipAddress net.IP, decisionType string) string {
	return fmt.Sprintf("manual_%s_%s_%d",
		strings.ReplaceAll(ipAddress.String(), ":", "_"),
		decisionType,
		time.Now().Unix())
}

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

// syncManualBanToAllAgents replicates a manual ban to all other connected agents
// Returns the list of agent IDs where the ban was synced
func (g *Gateway) syncManualBanToAllAgents(ctx context.Context, sourceAgentID string, ipAddress net.IP, req CrowdSecDecisionRequest, username string, banConfig *banDurationConfig) []string {
	g.agentsMutex.RLock()
	agentIDs := make([]string, 0, len(g.agents))
	for id := range g.agents {
		if id != sourceAgentID {
			agentIDs = append(agentIDs, id)
		}
	}
	g.agentsMutex.RUnlock()

	if len(agentIDs) == 0 {
		return nil
	}

	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	var synced []string

	for _, targetAgentID := range agentIDs {
		// Check if already banned on this agent
		existing, err := repo.GetDecisionByIP(ctx, targetAgentID, ipAddress)
		if err != nil {
			logger.Info("[BAN-SYNC] Failed to check existing ban on %s: %v", targetAgentID, err)
			continue
		}
		if existing != nil {
			logger.Info("[BAN-SYNC] IP %s already banned on %s, skipping", ipAddress, targetAgentID)
			synced = append(synced, targetAgentID)
			continue
		}

		// Create decision for this agent
		decision := createDecision(targetAgentID, ipAddress, req, username, banConfig)
		if err := storeDecision(ctx, g, targetAgentID, decision); err != nil {
			logger.Info("[BAN-SYNC] Failed to store ban on %s: %v", targetAgentID, err)
			continue
		}

		// Send block command to agent via WebSocket
		sendBlockCommandToAgent(g, targetAgentID, req)
		synced = append(synced, targetAgentID)
		logger.Info("[BAN-SYNC] Manual ban for %s synced to agent %s", ipAddress, targetAgentID)
	}

	if len(synced) > 0 {
		logger.Info("[BAN-SYNC] Manual ban for %s synced to %d agents: %v", ipAddress, len(synced), synced)
	}

	return synced
}

// syncManualUnbanToAllAgents removes a manual ban from all other agents
func (g *Gateway) syncManualUnbanToAllAgents(ctx context.Context, sourceAgentID string, ipAddress net.IP, ipStr string) {
	g.agentsMutex.RLock()
	agentIDs := make([]string, 0, len(g.agents))
	for id := range g.agents {
		if id != sourceAgentID {
			agentIDs = append(agentIDs, id)
		}
	}
	g.agentsMutex.RUnlock()

	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	for _, targetAgentID := range agentIDs {
		if err := repo.DeleteDecision(ctx, targetAgentID, ipAddress); err != nil {
			logger.Info("[BAN-SYNC] Failed to delete ban on %s: %v", targetAgentID, err)
			continue
		}
		if err := g.SendCommandToAgent(targetAgentID, map[string]interface{}{
			"command":    "crowdsec_unblock_ip",
			"ip_address": ipStr,
		}); err != nil {
			logger.Info("[BAN-SYNC] Failed to send unblock to %s: %v", targetAgentID, err)
		}
		logger.Info("[BAN-SYNC] Unblock %s synced to agent %s", ipStr, targetAgentID)
	}
}

// sendBlockCommandToAgent sends block command to agent via WebSocket
func sendBlockCommandToAgent(g *Gateway, agentID string, req CrowdSecDecisionRequest) {
	durationStr := ""
	if req.Duration != nil {
		durationStr = *req.Duration
	}

	if err := g.SendCommandToAgent(agentID, map[string]interface{}{
		"command":       "crowdsec_block_ip",
		"ip_address":    req.IPAddress,
		"decision_type": req.DecisionType,
		"duration":      durationStr,
		"reason":        req.Reason,
	}); err != nil {
		logger.Warning("Failed to send block command to agent: %v", err)
	}
}

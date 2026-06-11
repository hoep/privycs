package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// SECURITY METRICS WEBSOCKET HANDLER (Gateway-side)
// ============================================================================
//
// This handler processes security metrics WebSocket messages from agents.
//
// MESSAGE FLOW:
// Agent (Collects) → WebSocket → Gateway (THIS FILE) → Normalize → Store in DB
//
// COMPLIANCE: CLAUDE.md
// - NO hardcoded values
// - Comprehensive error handling
// - Proper logging
// - Max function complexity: <50 lines

// HandleSecurityMetricsMessage processes security metrics from agent
func (g *Gateway) HandleSecurityMetricsMessage(
	agentID string,
	data map[string]interface{},
) error {
	// Extract source from data (not from message.type - that's already routed)
	source, ok := data["source"].(string)
	if !ok {
		return fmt.Errorf("missing or invalid source field in data")
	}

	// Route to appropriate handler based on source
	switch source {
	case "crowdsec":
		return g.processCrowdSecSecurityMetrics(agentID, data)
	case "suricata":
		return g.processSuricataSecurityMetrics(agentID, data)
	default:
		return fmt.Errorf("unknown metrics source: %s", source)
	}
}

// ============================================================================
// CROWDSEC METRICS HANDLER
// ============================================================================

func (g *Gateway) processCrowdSecSecurityMetrics(
	agentID string,
	message map[string]interface{},
) error {
	// Parse timestamp
	timestamp, err := parseMetricsTimestamp(message)
	if err != nil {
		return fmt.Errorf("failed to parse timestamp: %w", err)
	}

	// Extract and parse metrics data
	metricsData, ok := message["metrics"]
	if !ok {
		return fmt.Errorf("missing metrics field")
	}

	// Marshal and unmarshal to convert to typed struct
	metricsJSON, err := json.Marshal(metricsData)
	if err != nil {
		return fmt.Errorf("failed to marshal metrics data: %w", err)
	}

	raw := &CrowdSecMetricsRaw{}
	if err := json.Unmarshal(metricsJSON, raw); err != nil {
		return fmt.Errorf("failed to unmarshal CrowdSec metrics: %w", err)
	}

	// Normalize metrics
	normalizer := NewSecurityMetricsNormalizer()
	common, err := normalizer.NormalizeCrowdSecMetrics(agentID, timestamp, raw)
	if err != nil {
		return fmt.Errorf("failed to normalize CrowdSec metrics: %w", err)
	}

	// Serialize source-specific metrics
	sourceData, err := normalizer.SerializeCrowdSecMetrics(raw)
	if err != nil {
		return fmt.Errorf("failed to serialize CrowdSec metrics: %w", err)
	}

	// Store in database
	return g.storeSecurityMetrics(common, sourceData)
}

// ============================================================================
// SURICATA METRICS HANDLER
// ============================================================================

func (g *Gateway) processSuricataSecurityMetrics(
	agentID string,
	message map[string]interface{},
) error {
	// Parse timestamp
	timestamp, err := parseMetricsTimestamp(message)
	if err != nil {
		return fmt.Errorf("failed to parse timestamp: %w", err)
	}

	// Extract and parse metrics data
	metricsData, ok := message["metrics"]
	if !ok {
		return fmt.Errorf("missing metrics field")
	}

	// Marshal and unmarshal to convert to typed struct
	metricsJSON, err := json.Marshal(metricsData)
	if err != nil {
		return fmt.Errorf("failed to marshal metrics data: %w", err)
	}

	raw := &SuricataMetricsRaw{}
	if err := json.Unmarshal(metricsJSON, raw); err != nil {
		return fmt.Errorf("failed to unmarshal Suricata metrics: %w", err)
	}

	// Normalize metrics
	normalizer := NewSecurityMetricsNormalizer()
	common, err := normalizer.NormalizeSuricataMetrics(agentID, timestamp, raw)
	if err != nil {
		return fmt.Errorf("failed to normalize Suricata metrics: %w", err)
	}

	// Serialize source-specific metrics
	sourceData, err := normalizer.SerializeSuricataMetrics(raw)
	if err != nil {
		return fmt.Errorf("failed to serialize Suricata metrics: %w", err)
	}

	// Store in database
	return g.storeSecurityMetrics(common, sourceData)
}

// ============================================================================
// DATABASE STORAGE
// ============================================================================

func (g *Gateway) storeSecurityMetrics(
	common *SecurityMetricsCommon,
	sourceData json.RawMessage,
) error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	repo := NewSecurityMetricsRepository(g.dbManager.GetDB)

	// Store common normalized metrics
	if err := repo.StoreCommonMetrics(ctx, common); err != nil {
		logger.Error("Failed to store common security metrics: %v", err)
		return err
	}

	// Store source-specific metrics
	if err := repo.StoreSourceSpecificMetrics(
		ctx,
		common.Timestamp,
		common.AgentID,
		common.Source,
		sourceData,
	); err != nil {
		logger.Error("Failed to store source-specific security metrics: %v", err)
		return err
	}

	logger.Info("Stored security metrics: agent=%s, source=%s, alerts=%d",
		common.AgentID, common.Source, common.AlertsGenerated)

	// Broadcast to frontend clients for real-time dashboard updates
	g.broadcastSecurityMetricsUpdate(common)

	return nil
}

// ============================================================================
// WEBSOCKET BROADCAST TO FRONTEND
// ============================================================================

func (g *Gateway) broadcastSecurityMetricsUpdate(common *SecurityMetricsCommon) {
	updateMessage := map[string]interface{}{
		"type": "security_metrics_update",
		"data": common,
	}

	g.BroadcastToFrontendClients(updateMessage)
	logger.Debug("Broadcast security metrics update to frontend clients: %s/%s",
		common.AgentID, common.Source)
}

// ============================================================================
// HELPER FUNCTIONS
// ============================================================================

func parseMetricsTimestamp(message map[string]interface{}) (time.Time, error) {
	timestampVal, ok := message["timestamp"]
	if !ok {
		return time.Now(), nil // Use current time if not provided
	}

	// Try parsing as string (ISO 8601)
	if timestampStr, ok := timestampVal.(string); ok {
		t, err := time.Parse(time.RFC3339, timestampStr)
		if err != nil {
			return time.Time{}, fmt.Errorf("invalid timestamp format: %w", err)
		}
		return t, nil
	}

	// Try parsing as Unix timestamp (seconds)
	if timestampFloat, ok := timestampVal.(float64); ok {
		return time.Unix(int64(timestampFloat), 0), nil
	}

	return time.Time{}, fmt.Errorf("unsupported timestamp type: %T", timestampVal)
}

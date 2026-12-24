package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// SystemAlertsGenerator generates system alerts for Gateway and Agent status
type SystemAlertsGenerator struct {
	gateway        *Gateway
	lastAgentCheck time.Time
	knownAgents    map[string]time.Time // agent_id -> last_seen
	// store saves an alert. It writes to the alerts table directly: posting to
	// the gateway's own /api/v1/alerts/create without credentials was rejected
	// (403) since that route requires an admin, so no system alert was stored.
	store func(ctx context.Context, alert *SystemAlert) (bool, error)
	// expected is how many sites should be connected.
	expected func() int
}

// NewSystemAlertsGenerator creates a new system alerts generator
func NewSystemAlertsGenerator(gateway *Gateway) *SystemAlertsGenerator {
	sag := &SystemAlertsGenerator{
		gateway:     gateway,
		knownAgents: make(map[string]time.Time),
	}
	sag.expected = sag.enrolledAgents
	hostname, _ := os.Hostname()
	sag.store = func(ctx context.Context, alert *SystemAlert) (bool, error) {
		if sag.gateway == nil || sag.gateway.connectionPool == nil {
			return false, fmt.Errorf("no database")
		}
		repo := NewAlertsRepository(func() *sql.DB { return sag.gateway.connectionPool.GetDB() })
		return storeSystemAlert(ctx, repo, hostname, alert)
	}
	return sag
}

// StartMonitoring starts monitoring agents and gateway status
func (sag *SystemAlertsGenerator) StartMonitoring() {
	// Check agent connections every 30 seconds
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			sag.checkAgentConnections()
		}
	}()

	// Check Gateway health every 60 seconds
	go func() {
		ticker := time.NewTicker(60 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			sag.checkGatewayHealth()
		}
	}()

	logger.Info("System Alerts Generator started monitoring")
}

// checkAgentConnections monitors agent connectivity
func (sag *SystemAlertsGenerator) checkAgentConnections() {
	if sag.gateway == nil {
		return
	}

	now := time.Now()

	// Get current connected agents
	sag.gateway.agentsMutex.RLock()
	currentAgents := make(map[string]time.Time)
	for agentID, agent := range sag.gateway.agents {
		currentAgents[agentID] = agent.LastHeartbeat
	}
	sag.gateway.agentsMutex.RUnlock()

	// Check for disconnected agents
	for agentID, lastSeen := range sag.knownAgents {
		if _, exists := currentAgents[agentID]; !exists {
			// Agent disconnected
			sag.createAlert(AlertData{
				AlertType: "agent_disconnected",
				Severity:  "critical",
				Category:  "connectivity",
				Title:     "Agent Disconnected",
				Message:   fmt.Sprintf("Agent %s has disconnected from Gateway", agentID),
				ServerID:  agentID,
				Metadata: map[string]interface{}{
					"last_seen":    lastSeen.Unix(),
					"disconnected": now.Unix(),
					"duration":     int(now.Sub(lastSeen).Seconds()),
				},
			})
		}
	}

	// Check for new agents
	for agentID, lastSeen := range currentAgents {
		if _, wasKnown := sag.knownAgents[agentID]; !wasKnown {
			// New agent connected
			sag.resolveConnectionAlerts(agentID)
			sag.createAlert(AlertData{
				AlertType: "agent_connected",
				Severity:  "info",
				Category:  "connectivity",
				Title:     "Agent Connected",
				Message:   fmt.Sprintf("Agent %s has connected to Gateway", agentID),
				ServerID:  agentID,
				Metadata: map[string]interface{}{
					"connected_at": now.Unix(),
					"first_seen":   lastSeen.Unix(),
				},
			})
		}
	}

	// Check for agents with stale connections (no activity in 2 minutes)
	for agentID, lastSeen := range currentAgents {
		if now.Sub(lastSeen) > 2*time.Minute {
			sag.createAlert(AlertData{
				AlertType: "agent_stale_connection",
				Severity:  "warning",
				Category:  "connectivity",
				Title:     "Agent Connection Stale",
				Message:   fmt.Sprintf("Agent %s hasn't sent heartbeat in %v", agentID, now.Sub(lastSeen).Round(time.Second)),
				ServerID:  agentID,
				Metadata: map[string]interface{}{
					"last_heartbeat": lastSeen.Unix(),
					"stale_duration": int(now.Sub(lastSeen).Seconds()),
				},
			})
		}
	}

	// Update known agents
	sag.knownAgents = currentAgents
	sag.lastAgentCheck = now
}

// checkGatewayHealth monitors Gateway health
func (sag *SystemAlertsGenerator) checkGatewayHealth() {
	if sag.gateway == nil {
		return
	}

	now := time.Now()

	// Check database connectivity
	if sag.gateway.dbManager == nil || !sag.gateway.dbManager.HealthCheck() {
		sag.createAlert(AlertData{
			AlertType: "gateway_database_down",
			Severity:  "critical",
			Category:  "infrastructure",
			Title:     "Gateway Database Connection Lost",
			Message:   "Gateway cannot connect to PostgreSQL database",
			Metadata: map[string]interface{}{
				"checked_at": now.Unix(),
				"db_status":  "disconnected",
			},
		})
	}

	// Check agent count
	sag.gateway.agentsMutex.RLock()
	agentCount := len(sag.gateway.agents)
	sag.gateway.agentsMutex.RUnlock()

	if agentCount == 0 {
		sag.createAlert(AlertData{
			AlertType: "gateway_no_agents",
			Severity:  "critical",
			Category:  "connectivity",
			Title:     "No Agents Connected",
			Message:   "Gateway has no active agent connections",
			Metadata: map[string]interface{}{
				"checked_at":   now.Unix(),
				"agent_count":  agentCount,
				"expected_min": 1,
			},
		})
	} else if expected := sag.expected(); agentCount < expected {
		sag.createAlert(AlertData{
			AlertType: "gateway_low_agent_count",
			Severity:  "warning",
			Category:  "connectivity",
			Title:     "Low Agent Count",
			Message:   fmt.Sprintf("Only %d of %d agents connected to Gateway", agentCount, expected),
			Metadata: map[string]interface{}{
				"checked_at":   now.Unix(),
				"agent_count":  agentCount,
				"expected_min": expected,
			},
		})
	}
}

// enrolledAgents is how many sites are enrolled; 1 while that is not known.
func (sag *SystemAlertsGenerator) enrolledAgents() int {
	if sag.gateway == nil || sag.gateway.connectionPool == nil || sag.gateway.connectionPool.GetDB() == nil {
		return 1
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var n int
	if err := sag.gateway.connectionPool.GetDB().QueryRowContext(ctx, `
		SELECT COUNT(*) FROM agent_configurations
		WHERE status <> 'decommissioned' AND agent_id <> 'privycs-system'`).Scan(&n); err != nil {
		logger.Warning("Failed to count the enrolled sites: %v", err)
		return 1
	}
	return n
}

// resolveConnectionAlerts closes the outage alerts of a site that is back.
func (sag *SystemAlertsGenerator) resolveConnectionAlerts(agentID string) {
	if sag.gateway.connectionPool == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	repo := NewAlertsRepository(func() *sql.DB { return sag.gateway.connectionPool.GetDB() })
	if err := repo.ResolveServerAlerts(ctx, agentID, "agent_disconnected", "agent_stale_connection"); err != nil {
		logger.Warning("Failed to close the outage alerts of %s: %v", agentID, err)
	}
}

// AlertData represents alert data to be sent
type AlertData struct {
	AlertType string                 `json:"alert_type"`
	Severity  string                 `json:"severity"`
	Category  string                 `json:"category"`
	Title     string                 `json:"title"`
	Message   string                 `json:"message"`
	ServerID  string                 `json:"server_id,omitempty"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// createAlert sends an alert to the alert system
func (sag *SystemAlertsGenerator) createAlert(alertData AlertData) {
	// Generate unique alert ID
	alertID := fmt.Sprintf("%s_%d", alertData.AlertType, time.Now().UnixNano())

	// Serialize metadata to JSON string for PostgreSQL JSONB compatibility
	var metadataJSON []byte
	if alertData.Metadata != nil {
		var err error
		metadataJSON, err = json.Marshal(alertData.Metadata)
		if err != nil {
			logger.Info("Failed to marshal metadata: %v", err)
			metadataJSON = []byte("{}")
		}
	} else {
		metadataJSON = []byte("{}")
	}

	alert := &SystemAlert{
		AlertID:   alertID,
		AlertType: alertData.AlertType,
		Severity:  AlertSeverity(alertData.Severity),
		Category:  alertData.Category,
		Title:     alertData.Title,
		Message:   alertData.Message,
		Metadata:  json.RawMessage(metadataJSON),
	}
	if alertData.ServerID != "" {
		sid := alertData.ServerID
		alert.ServerID = &sid
		alert.AgentID = &sid
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	stored, err := sag.store(ctx, alert)
	switch {
	case err != nil:
		logger.Info("Failed to store system alert %q: %v", alertData.Title, err)
	case !stored:
		logger.Debug("System alert %q skipped: type in cooldown", alertData.Title)
	default:
		logger.Info("System alert created: [%s] %s", alertData.Severity, alertData.Title)
	}
}

// GetAgentConnectionStatus returns current agent connection status
func (sag *SystemAlertsGenerator) GetAgentConnectionStatus() map[string]interface{} {
	if sag.gateway == nil {
		return map[string]interface{}{
			"status":      "error",
			"message":     "Gateway not available",
			"agent_count": 0,
			"last_check":  sag.lastAgentCheck.Unix(),
		}
	}

	sag.gateway.agentsMutex.RLock()
	agentCount := len(sag.gateway.agents)
	agents := make([]map[string]interface{}, 0, agentCount)

	now := time.Now()
	for agentID, agent := range sag.gateway.agents {
		status := "connected"
		if now.Sub(agent.LastHeartbeat) > 2*time.Minute {
			status = "stale"
		}

		agents = append(agents, map[string]interface{}{
			"agent_id":  agentID,
			"last_seen": agent.LastHeartbeat.Unix(),
			"location":  agent.Location,
			"status":    status,
			"duration":  int(now.Sub(agent.LastHeartbeat).Seconds()),
		})
	}
	sag.gateway.agentsMutex.RUnlock()

	overallStatus := "healthy"
	if agentCount == 0 {
		overallStatus = "critical"
	} else if agentCount < sag.expected() {
		overallStatus = "warning"
	}

	return map[string]interface{}{
		"status":      overallStatus,
		"agent_count": agentCount,
		"agents":      agents,
		"last_check":  sag.lastAgentCheck.Unix(),
	}
}

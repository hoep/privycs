package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net"
	"time"

	_ "github.com/lib/pq"
)

// CrowdSecDecision represents a CrowdSec security decision
type CrowdSecDecision struct {
	ID           int64           `json:"id"`
	AgentID      string          `json:"agent_id"`
	DecisionID   *string         `json:"decision_id,omitempty"`
	IPAddress    net.IP          `json:"ip_address"`
	DecisionType string          `json:"decision_type"` // 'ban', 'captcha', 'throttle'
	Origin       string          `json:"origin"`        // 'crowdsec', 'manual', 'capi', 'list'
	Scenario     *string         `json:"scenario,omitempty"`
	Scope        *string         `json:"scope,omitempty"`
	Value        *string         `json:"value,omitempty"`
	Duration     *time.Duration  `json:"duration,omitempty"`
	CreatedAt    time.Time       `json:"created_at"`
	ExpiresAt    *time.Time      `json:"expires_at,omitempty"`
	DeletedAt    *time.Time      `json:"deleted_at,omitempty"`
	IsActive     bool            `json:"is_active"`
	Reason       *string         `json:"reason,omitempty"`
	Metadata     json.RawMessage `json:"metadata,omitempty"`
	CreatedBy    *string         `json:"created_by,omitempty"`
	UpdatedAt    *time.Time      `json:"updated_at,omitempty"`
}

// CrowdSecMetrics represents CrowdSec metrics at a point in time
type CrowdSecMetrics struct {
	Time              time.Time `json:"time"`
	AgentID           string    `json:"agent_id"`
	TotalDecisions    int       `json:"total_decisions"`
	ActiveBans        int       `json:"active_bans"`
	ActiveCaptchas    int       `json:"active_captchas"`
	ActiveThrottles   int       `json:"active_throttles"`
	CrowdSecDecisions int       `json:"crowdsec_decisions"`
	ManualDecisions   int       `json:"manual_decisions"`
	CapiDecisions     int       `json:"capi_decisions"`
	ListDecisions     int       `json:"list_decisions"`
	SSHBruteforce     int       `json:"ssh_bruteforce"`
	HTTPScan          int       `json:"http_scan"`
	HTTPExploit       int       `json:"http_exploit"`
	OtherScenarios    int       `json:"other_scenarios"`
	IPSetSizeV4       int       `json:"ipset_size_v4"`
	IPSetSizeV6       int       `json:"ipset_size_v6"`
	BouncerInstalled  bool      `json:"bouncer_installed"`
	BouncerMode       *string   `json:"bouncer_mode,omitempty"`
	ServiceRunning    bool      `json:"service_running"`
}

// CrowdSecAlert represents a CrowdSec security alert
type CrowdSecAlert struct {
	ID          int64           `json:"id"`
	AgentID     string          `json:"agent_id"`
	AlertID     *string         `json:"alert_id,omitempty"`
	Scenario    string          `json:"scenario"`
	Message     string          `json:"message"`
	IPAddress   *net.IP         `json:"ip_address,omitempty"`
	EventsCount int             `json:"events_count"`
	Capacity    *int            `json:"capacity,omitempty"`
	Leakspeed   *string         `json:"leakspeed,omitempty"`
	Simulated   bool            `json:"simulated"`
	CreatedAt   time.Time       `json:"created_at"`
	StartsAt    *time.Time      `json:"starts_at,omitempty"`
	StopsAt     *time.Time      `json:"stops_at,omitempty"`
	Metadata    json.RawMessage `json:"metadata,omitempty"`
	Decisions   json.RawMessage `json:"decisions,omitempty"`
}

// CrowdSecStatistics represents aggregated CrowdSec statistics
type CrowdSecStatistics struct {
	TotalDecisions   int       `json:"total_decisions"`
	ActiveDecisions  int       `json:"active_decisions"`
	ActiveBans       int       `json:"active_bans"`
	ExpiredDecisions int       `json:"expired_decisions"`
	ManualBlocks     int       `json:"manual_blocks"`
	CommunityBlocks  int       `json:"community_blocks"`
	Last24hBlocks    int       `json:"last_24h_blocks"`
	LastHourBlocks   int       `json:"last_hour_blocks"`
	MostBlockedIPs   []string  `json:"most_blocked_ips"`
	TopScenarios     []string  `json:"top_scenarios"`
	BouncerMode      string    `json:"bouncer_mode"`
	ServiceRunning   bool      `json:"service_running"`
	IPSetSizeV4      int       `json:"ipset_size_v4"`
	IPSetSizeV6      int       `json:"ipset_size_v6"`
	CollectionsCount int       `json:"collections_count"`
	ScenariosCount   int       `json:"scenarios_count"`
	LastUpdate       time.Time `json:"last_update"`
}

// CrowdSecRepository handles database operations for CrowdSec data
type CrowdSecRepository struct {
	getDB func() *sql.DB // Function to get database connection from pool
}

// NewCrowdSecRepository creates a new CrowdSec repository
func NewCrowdSecRepository(getDB func() *sql.DB) *CrowdSecRepository {
	return &CrowdSecRepository{getDB: getDB}
}

// CreateDecision inserts a new decision into the database
func (r *CrowdSecRepository) CreateDecision(decision *CrowdSecDecision) error {
	query := `
		INSERT INTO crowdsec_decisions (
			agent_id, decision_id, ip_address, decision_type, origin,
			scenario, scope, value, duration, expires_at,
			reason, metadata, created_by
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		ON CONFLICT (agent_id, ip_address, is_active)
		DO UPDATE SET
			updated_at = NOW(),
			expires_at = EXCLUDED.expires_at,
			duration = EXCLUDED.duration
		RETURNING id, created_at, updated_at`

	var durationInterval *string
	if decision.Duration != nil {
		interval := decision.Duration.String()
		durationInterval = &interval
	}

	err := r.getDB().QueryRow(
		query,
		decision.AgentID,
		decision.DecisionID,
		decision.IPAddress.String(),
		decision.DecisionType,
		decision.Origin,
		decision.Scenario,
		decision.Scope,
		decision.Value,
		durationInterval,
		decision.ExpiresAt,
		decision.Reason,
		decision.Metadata,
		decision.CreatedBy,
	).Scan(&decision.ID, &decision.CreatedAt, &decision.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create CrowdSec decision: %w", err)
	}

	return nil
}

// GetActiveDecisions retrieves all active decisions for an agent
func (r *CrowdSecRepository) GetActiveDecisions(agentID string) ([]CrowdSecDecision, error) {
	query := `
		SELECT
			id, agent_id, decision_id, ip_address, decision_type, origin,
			scenario, scope, value, duration, created_at, expires_at,
			deleted_at, is_active, reason, metadata, created_by, updated_at
		FROM crowdsec_decisions
		WHERE agent_id = $1 AND is_active = TRUE
		ORDER BY created_at DESC`

	rows, err := r.getDB().Query(query, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to query active decisions: %w", err)
	}
	defer rows.Close()

	var decisions []CrowdSecDecision
	for rows.Next() {
		var d CrowdSecDecision
		var ipStr string
		var durationStr *string

		err := rows.Scan(
			&d.ID, &d.AgentID, &d.DecisionID, &ipStr, &d.DecisionType, &d.Origin,
			&d.Scenario, &d.Scope, &d.Value, &durationStr, &d.CreatedAt, &d.ExpiresAt,
			&d.DeletedAt, &d.IsActive, &d.Reason, &d.Metadata, &d.CreatedBy, &d.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan decision: %w", err)
		}

		d.IPAddress = net.ParseIP(ipStr)
		if durationStr != nil {
			duration, _ := time.ParseDuration(*durationStr)
			d.Duration = &duration
		}

		decisions = append(decisions, d)
	}

	return decisions, nil
}

// GetDecisionByIP retrieves a decision for a specific IP
func (r *CrowdSecRepository) GetDecisionByIP(agentID string, ipAddress net.IP) (*CrowdSecDecision, error) {
	query := `
		SELECT
			id, agent_id, decision_id, ip_address, decision_type, origin,
			scenario, scope, value, duration, created_at, expires_at,
			deleted_at, is_active, reason, metadata, created_by, updated_at
		FROM crowdsec_decisions
		WHERE agent_id = $1 AND ip_address = $2 AND is_active = TRUE
		ORDER BY created_at DESC
		LIMIT 1`

	var d CrowdSecDecision
	var ipStr string
	var durationStr *string

	err := r.getDB().QueryRow(query, agentID, ipAddress.String()).Scan(
		&d.ID, &d.AgentID, &d.DecisionID, &ipStr, &d.DecisionType, &d.Origin,
		&d.Scenario, &d.Scope, &d.Value, &durationStr, &d.CreatedAt, &d.ExpiresAt,
		&d.DeletedAt, &d.IsActive, &d.Reason, &d.Metadata, &d.CreatedBy, &d.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil // No active decision found
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get decision by IP: %w", err)
	}

	d.IPAddress = net.ParseIP(ipStr)
	if durationStr != nil {
		duration, _ := time.ParseDuration(*durationStr)
		d.Duration = &duration
	}

	return &d, nil
}

// DeleteDecision soft-deletes a decision (marks as inactive)
func (r *CrowdSecRepository) DeleteDecision(agentID string, ipAddress net.IP) error {
	query := `
		UPDATE crowdsec_decisions
		SET is_active = FALSE, deleted_at = NOW(), updated_at = NOW()
		WHERE agent_id = $1 AND ip_address = $2 AND is_active = TRUE`

	result, err := r.getDB().Exec(query, agentID, ipAddress.String())
	if err != nil {
		return fmt.Errorf("failed to delete decision: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("no active decision found for IP %s", ipAddress.String())
	}

	return nil
}

// ExpireDecisions marks expired decisions as inactive
func (r *CrowdSecRepository) ExpireDecisions() error {
	query := `SELECT expire_crowdsec_decisions()`
	_, err := r.getDB().Exec(query)
	if err != nil {
		return fmt.Errorf("failed to expire decisions: %w", err)
	}
	return nil
}

// RecordMetrics inserts CrowdSec metrics into the time-series table
func (r *CrowdSecRepository) RecordMetrics(metrics *CrowdSecMetrics) error {
	query := `
		INSERT INTO crowdsec_metrics (
			time, agent_id, total_decisions, active_bans, active_captchas, active_throttles,
			crowdsec_decisions, manual_decisions, capi_decisions, list_decisions,
			ssh_bruteforce, http_scan, http_exploit, other_scenarios,
			ipset_size_v4, ipset_size_v6, bouncer_installed, bouncer_mode, service_running
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19)`

	_, err := r.getDB().Exec(
		query,
		metrics.Time,
		metrics.AgentID,
		metrics.TotalDecisions,
		metrics.ActiveBans,
		metrics.ActiveCaptchas,
		metrics.ActiveThrottles,
		metrics.CrowdSecDecisions,
		metrics.ManualDecisions,
		metrics.CapiDecisions,
		metrics.ListDecisions,
		metrics.SSHBruteforce,
		metrics.HTTPScan,
		metrics.HTTPExploit,
		metrics.OtherScenarios,
		metrics.IPSetSizeV4,
		metrics.IPSetSizeV6,
		metrics.BouncerInstalled,
		metrics.BouncerMode,
		metrics.ServiceRunning,
	)

	if err != nil {
		return fmt.Errorf("failed to record CrowdSec metrics: %w", err)
	}

	return nil
}

// GetMetricsHistory retrieves metrics for an agent within a time range
func (r *CrowdSecRepository) GetMetricsHistory(agentID string, from, to time.Time) ([]CrowdSecMetrics, error) {
	query := `
		SELECT
			time, agent_id, total_decisions, active_bans, active_captchas, active_throttles,
			crowdsec_decisions, manual_decisions, capi_decisions, list_decisions,
			ssh_bruteforce, http_scan, http_exploit, other_scenarios,
			ipset_size_v4, ipset_size_v6, bouncer_installed, bouncer_mode, service_running
		FROM crowdsec_metrics
		WHERE agent_id = $1 AND time >= $2 AND time <= $3
		ORDER BY time ASC`

	rows, err := r.getDB().Query(query, agentID, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to query metrics history: %w", err)
	}
	defer rows.Close()

	var metrics []CrowdSecMetrics
	for rows.Next() {
		var m CrowdSecMetrics
		err := rows.Scan(
			&m.Time, &m.AgentID, &m.TotalDecisions, &m.ActiveBans, &m.ActiveCaptchas, &m.ActiveThrottles,
			&m.CrowdSecDecisions, &m.ManualDecisions, &m.CapiDecisions, &m.ListDecisions,
			&m.SSHBruteforce, &m.HTTPScan, &m.HTTPExploit, &m.OtherScenarios,
			&m.IPSetSizeV4, &m.IPSetSizeV6, &m.BouncerInstalled, &m.BouncerMode, &m.ServiceRunning,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan metrics: %w", err)
		}
		metrics = append(metrics, m)
	}

	return metrics, nil
}

// CreateAlert inserts a new CrowdSec alert into the database
func (r *CrowdSecRepository) CreateAlert(alert *CrowdSecAlert) error {
	query := `
		INSERT INTO crowdsec_alerts (
			agent_id, alert_id, scenario, message, ip_address,
			events_count, capacity, leakspeed, simulated,
			starts_at, stops_at, metadata, decisions
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING id, created_at`

	var ipStr *string
	if alert.IPAddress != nil {
		ip := alert.IPAddress.String()
		ipStr = &ip
	}

	err := r.getDB().QueryRow(
		query,
		alert.AgentID,
		alert.AlertID,
		alert.Scenario,
		alert.Message,
		ipStr,
		alert.EventsCount,
		alert.Capacity,
		alert.Leakspeed,
		alert.Simulated,
		alert.StartsAt,
		alert.StopsAt,
		alert.Metadata,
		alert.Decisions,
	).Scan(&alert.ID, &alert.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create CrowdSec alert: %w", err)
	}

	return nil
}

// GetAlerts retrieves recent alerts for an agent
func (r *CrowdSecRepository) GetAlerts(agentID string, limit int) ([]CrowdSecAlert, error) {
	query := `
		SELECT
			id, agent_id, alert_id, scenario, message, ip_address,
			events_count, capacity, leakspeed, simulated, created_at,
			starts_at, stops_at, metadata, decisions
		FROM crowdsec_alerts
		WHERE agent_id = $1
		ORDER BY created_at DESC
		LIMIT $2`

	rows, err := r.getDB().Query(query, agentID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query alerts: %w", err)
	}
	defer rows.Close()

	var alerts []CrowdSecAlert
	for rows.Next() {
		var a CrowdSecAlert
		var ipStr *string

		err := rows.Scan(
			&a.ID, &a.AgentID, &a.AlertID, &a.Scenario, &a.Message, &ipStr,
			&a.EventsCount, &a.Capacity, &a.Leakspeed, &a.Simulated, &a.CreatedAt,
			&a.StartsAt, &a.StopsAt, &a.Metadata, &a.Decisions,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan alert: %w", err)
		}

		if ipStr != nil {
			ip := net.ParseIP(*ipStr)
			a.IPAddress = &ip
		}

		alerts = append(alerts, a)
	}

	return alerts, nil
}

// GetStatistics retrieves aggregated CrowdSec statistics for an agent
func (r *CrowdSecRepository) GetStatistics(agentID string) (*CrowdSecStatistics, error) {
	stats := &CrowdSecStatistics{}

	// Get decision counts
	query := `
		SELECT
			COUNT(*) as total,
			COUNT(*) FILTER (WHERE is_active = TRUE) as active,
			COUNT(*) FILTER (WHERE is_active = FALSE) as expired,
			COUNT(*) FILTER (WHERE origin = 'manual' AND is_active = TRUE) as manual,
			COUNT(*) FILTER (WHERE origin IN ('capi', 'list') AND is_active = TRUE) as community,
			COUNT(*) FILTER (WHERE created_at >= NOW() - INTERVAL '24 hours' AND is_active = TRUE) as last_24h,
			COUNT(*) FILTER (WHERE created_at >= NOW() - INTERVAL '1 hour' AND is_active = TRUE) as last_hour
		FROM crowdsec_decisions
		WHERE agent_id = $1`

	err := r.getDB().QueryRow(query, agentID).Scan(
		&stats.TotalDecisions,
		&stats.ActiveDecisions,
		&stats.ExpiredDecisions,
		&stats.ManualBlocks,
		&stats.CommunityBlocks,
		&stats.Last24hBlocks,
		&stats.LastHourBlocks,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get decision statistics: %w", err)
	}

	// Get most blocked IPs
	ipQuery := `
		SELECT ip_address::text
		FROM crowdsec_decisions
		WHERE agent_id = $1 AND is_active = TRUE
		GROUP BY ip_address
		ORDER BY COUNT(*) DESC
		LIMIT 10`

	rows, err := r.getDB().Query(ipQuery, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get most blocked IPs: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var ip string
		if err := rows.Scan(&ip); err != nil {
			continue
		}
		stats.MostBlockedIPs = append(stats.MostBlockedIPs, ip)
	}

	// Get top scenarios
	scenarioQuery := `
		SELECT scenario
		FROM crowdsec_decisions
		WHERE agent_id = $1 AND is_active = TRUE AND scenario IS NOT NULL
		GROUP BY scenario
		ORDER BY COUNT(*) DESC
		LIMIT 5`

	rows, err = r.getDB().Query(scenarioQuery, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get top scenarios: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var scenario string
		if err := rows.Scan(&scenario); err != nil {
			continue
		}
		stats.TopScenarios = append(stats.TopScenarios, scenario)
	}

	// Get latest metrics
	metricsQuery := `
		SELECT
			bouncer_mode,
			service_running,
			ipset_size_v4,
			ipset_size_v6,
			active_bans,
			time
		FROM crowdsec_metrics
		WHERE agent_id = $1
		ORDER BY time DESC
		LIMIT 1`

	var bouncerMode *string
	err = r.getDB().QueryRow(metricsQuery, agentID).Scan(
		&bouncerMode,
		&stats.ServiceRunning,
		&stats.IPSetSizeV4,
		&stats.IPSetSizeV6,
		&stats.ActiveBans,
		&stats.LastUpdate,
	)
	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("failed to get latest metrics: %w", err)
	}

	if bouncerMode != nil {
		stats.BouncerMode = *bouncerMode
	}

	// Set collections and scenarios count (these would need to come from agent reporting)
	// For now, use count of distinct scenarios from decisions as proxy
	stats.ScenariosCount = len(stats.TopScenarios)
	// Collections count would need to be reported by agent via cscli
	stats.CollectionsCount = 0

	return stats, nil
}

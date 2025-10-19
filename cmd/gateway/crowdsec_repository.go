package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"time"

	"github.com/lib/pq"
)

// CrowdSecDecision represents a CrowdSec security decision
type CrowdSecDecision struct {
	ID           int64           `json:"id"`
	AgentID      string          `json:"agent_id"`
	DecisionID   *string         `json:"decision_id,omitempty"`
	IPAddress    net.IP          `json:"ip_address"`
	CIDRRange    *string         `json:"cidr_range,omitempty"` // Original CIDR input (e.g., "192.168.1.0/24")
	DecisionType string          `json:"decision_type"`        // 'ban', 'captcha', 'throttle'
	Origin       string          `json:"origin"`               // 'crowdsec', 'manual', 'capi', 'list'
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
	Time              time.Time       `json:"time"`
	AgentID           string          `json:"agent_id"`
	TotalDecisions    int             `json:"total_decisions"`
	ActiveBans        int             `json:"active_bans"`
	ActiveCaptchas    int             `json:"active_captchas"`
	ActiveThrottles   int             `json:"active_throttles"`
	CrowdSecDecisions int             `json:"crowdsec_decisions"`
	ManualDecisions   int             `json:"manual_decisions"`
	CapiDecisions     int             `json:"capi_decisions"`
	ListDecisions     int             `json:"list_decisions"`
	SSHBruteforce     int             `json:"ssh_bruteforce"`
	HTTPScan          int             `json:"http_scan"`
	HTTPExploit       int             `json:"http_exploit"`
	OtherScenarios    int             `json:"other_scenarios"`
	IPSetSizeV4       int             `json:"ipset_size_v4"`
	IPSetSizeV6       int             `json:"ipset_size_v6"`
	BouncerInstalled  bool            `json:"bouncer_installed"`
	BouncerMode       *string         `json:"bouncer_mode,omitempty"`
	ServiceRunning    bool            `json:"service_running"`
	CollectionsCount  int             `json:"collections_count"`
	ScenariosCount    int             `json:"scenarios_count"`
	CollectionsList   json.RawMessage `json:"collections_list,omitempty"`
	ScenariosList     json.RawMessage `json:"scenarios_list,omitempty"`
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
	TotalDecisions   int             `json:"total_decisions"`
	ActiveDecisions  int             `json:"active_decisions"`
	ActiveBans       int             `json:"active_bans"`
	ExpiredDecisions int             `json:"expired_decisions"`
	ManualBlocks     int             `json:"manual_blocks"`
	CommunityBlocks  int             `json:"community_blocks"`
	Last24hBlocks    int             `json:"last_24h_blocks"`
	LastHourBlocks   int             `json:"last_hour_blocks"`
	MostBlockedIPs   []string        `json:"most_blocked_ips"`
	TopScenarios     []string        `json:"top_scenarios"`
	BouncerMode      string          `json:"bouncer_mode"`
	ServiceRunning   bool            `json:"service_running"`
	IPSetSizeV4      int             `json:"ipset_size_v4"`
	IPSetSizeV6      int             `json:"ipset_size_v6"`
	CollectionsCount int             `json:"collections_count"`
	ScenariosCount   int             `json:"scenarios_count"`
	CollectionsList  json.RawMessage `json:"collections_list,omitempty"`
	ScenariosList    json.RawMessage `json:"scenarios_list,omitempty"`
	LastUpdate       time.Time       `json:"last_update"`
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
			agent_id, decision_id, ip_address, cidr_range, decision_type, origin,
			scenario, scope, value, duration, expires_at,
			reason, metadata, created_by, is_active
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
		RETURNING id, created_at, updated_at`

	var durationInterval *string
	if decision.Duration != nil {
		interval := decision.Duration.String()
		durationInterval = &interval
	}

	// Handle empty json.RawMessage - PostgreSQL needs NULL, not empty byte slice
	var metadataValue interface{} = decision.Metadata
	if len(decision.Metadata) == 0 {
		metadataValue = nil // Send NULL instead of empty byte slice
	}

	// Debug: Log what we're about to insert
	fmt.Printf("[DEBUG] CreateDecision - IP: %s, CIDR: %v, Type: %s, Origin: %s\n",
		decision.IPAddress.String(), decision.CIDRRange, decision.DecisionType, decision.Origin)

	err := r.getDB().QueryRow(
		query,
		decision.AgentID,
		decision.DecisionID,
		decision.IPAddress.String(),
		decision.CIDRRange,
		decision.DecisionType,
		decision.Origin,
		decision.Scenario,
		decision.Scope,
		decision.Value,
		durationInterval,
		decision.ExpiresAt,
		decision.Reason,
		metadataValue,
		decision.CreatedBy,
		decision.IsActive,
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
			id, agent_id, decision_id, ip_address, cidr_range, decision_type, origin,
			scenario, scope, value, duration, created_at, expires_at,
			deleted_at, is_active, reason, metadata, created_by, updated_at
		FROM crowdsec_decisions
		WHERE agent_id = $1 AND is_active = TRUE
		ORDER BY created_at DESC`

	rows, err := r.getDB().Query(query, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to query active decisions: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	var decisions []CrowdSecDecision
	for rows.Next() {
		var d CrowdSecDecision
		var ipStr string
		var durationStr *string
		var metadataBytes []byte

		err := rows.Scan(
			&d.ID, &d.AgentID, &d.DecisionID, &ipStr, &d.CIDRRange, &d.DecisionType, &d.Origin,
			&d.Scenario, &d.Scope, &d.Value, &durationStr, &d.CreatedAt, &d.ExpiresAt,
			&d.DeletedAt, &d.IsActive, &d.Reason, &metadataBytes, &d.CreatedBy, &d.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan decision: %w", err)
		}

		d.IPAddress = net.ParseIP(ipStr)
		if durationStr != nil {
			duration, _ := time.ParseDuration(*durationStr)
			d.Duration = &duration
		}

		// Convert NULL-safe byte slice to json.RawMessage
		if len(metadataBytes) > 0 {
			d.Metadata = json.RawMessage(metadataBytes)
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
	var metadataBytes []byte

	err := r.getDB().QueryRow(query, agentID, ipAddress.String()).Scan(
		&d.ID, &d.AgentID, &d.DecisionID, &ipStr, &d.DecisionType, &d.Origin,
		&d.Scenario, &d.Scope, &d.Value, &durationStr, &d.CreatedAt, &d.ExpiresAt,
		&d.DeletedAt, &d.IsActive, &d.Reason, &metadataBytes, &d.CreatedBy, &d.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil // No active decision found
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get decision by IP: %w", err)
	}

	// Convert NULL-safe byte slice to json.RawMessage
	if len(metadataBytes) > 0 {
		d.Metadata = json.RawMessage(metadataBytes)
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
// GetExpiredDecisions returns decisions that are expired (for broadcasting before deletion)
func (r *CrowdSecRepository) GetExpiredDecisions() ([]CrowdSecDecision, error) {
	query := `
		SELECT id, agent_id, decision_id, ip_address, decision_type, origin, scenario, scope,
		       value, duration, created_at, expires_at, deleted_at, is_active, reason, metadata, created_by, updated_at
		FROM crowdsec_decisions
		WHERE is_active = true
		  AND expires_at IS NOT NULL
		  AND expires_at <= NOW()
		ORDER BY expires_at ASC`

	rows, err := r.getDB().Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query expired decisions: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	var decisions []CrowdSecDecision
	for rows.Next() {
		var d CrowdSecDecision
		var ipStr string
		var durationStr *string
		var metadataBytes []byte

		err := rows.Scan(
			&d.ID, &d.AgentID, &d.DecisionID, &ipStr, &d.DecisionType, &d.Origin,
			&d.Scenario, &d.Scope, &d.Value, &durationStr, &d.CreatedAt, &d.ExpiresAt,
			&d.DeletedAt, &d.IsActive, &d.Reason, &metadataBytes, &d.CreatedBy, &d.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan expired decision: %w", err)
		}

		// Parse IP address
		if ip := net.ParseIP(ipStr); ip != nil {
			d.IPAddress = ip
		}

		// Parse duration
		if durationStr != nil {
			if duration, err := time.ParseDuration(*durationStr); err == nil {
				d.Duration = &duration
			}
		}

		// Convert NULL-safe byte slice to json.RawMessage
		if len(metadataBytes) > 0 {
			d.Metadata = json.RawMessage(metadataBytes)
		}

		decisions = append(decisions, d)
	}

	return decisions, nil
}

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
			ipset_size_v4, ipset_size_v6, bouncer_installed, bouncer_mode, service_running,
			collections_count, scenarios_count, collections_list, scenarios_list
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23)`

	// Handle empty json.RawMessage - PostgreSQL needs NULL, not empty byte slice
	var collectionsListValue interface{} = metrics.CollectionsList
	if len(metrics.CollectionsList) == 0 {
		collectionsListValue = nil
	}

	var scenariosListValue interface{} = metrics.ScenariosList
	if len(metrics.ScenariosList) == 0 {
		scenariosListValue = nil
	}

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
		metrics.CollectionsCount,
		metrics.ScenariosCount,
		collectionsListValue,
		scenariosListValue,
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
			ipset_size_v4, ipset_size_v6, bouncer_installed, bouncer_mode, service_running,
			collections_count, scenarios_count, collections_list, scenarios_list
		FROM crowdsec_metrics
		WHERE agent_id = $1 AND time >= $2 AND time <= $3
		ORDER BY time ASC`

	rows, err := r.getDB().Query(query, agentID, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to query metrics history: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	var metrics []CrowdSecMetrics
	for rows.Next() {
		var m CrowdSecMetrics
		var collectionsListBytes []byte
		var scenariosListBytes []byte

		err := rows.Scan(
			&m.Time, &m.AgentID, &m.TotalDecisions, &m.ActiveBans, &m.ActiveCaptchas, &m.ActiveThrottles,
			&m.CrowdSecDecisions, &m.ManualDecisions, &m.CapiDecisions, &m.ListDecisions,
			&m.SSHBruteforce, &m.HTTPScan, &m.HTTPExploit, &m.OtherScenarios,
			&m.IPSetSizeV4, &m.IPSetSizeV6, &m.BouncerInstalled, &m.BouncerMode, &m.ServiceRunning,
			&m.CollectionsCount, &m.ScenariosCount, &collectionsListBytes, &scenariosListBytes,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan metrics: %w", err)
		}

		// Convert NULL-safe byte slices to json.RawMessage
		if len(collectionsListBytes) > 0 {
			m.CollectionsList = json.RawMessage(collectionsListBytes)
		}
		if len(scenariosListBytes) > 0 {
			m.ScenariosList = json.RawMessage(scenariosListBytes)
		}

		metrics = append(metrics, m)
	}

	return metrics, nil
}

// GetAggregatedMetricsHistory retrieves aggregated metrics for an agent with automatic downsampling
// Aggregation intervals: 1h = 1min buckets, 1d = 5min buckets, 1W = 1h buckets, 1M = 4h buckets, 1Y = 1d buckets
func (r *CrowdSecRepository) GetAggregatedMetricsHistory(agentID string, from, to time.Time, interval string) ([]CrowdSecMetrics, error) {
	// Determine bucket size based on time range using date_trunc
	var bucketTrunc string
	switch interval {
	case "1h":
		bucketTrunc = "minute" // 1-minute buckets
	case "1d":
		bucketTrunc = "minute" // 1-minute buckets, will aggregate every 5
	case "1W":
		bucketTrunc = "hour" // hourly buckets
	case "1M":
		bucketTrunc = "hour" // hourly buckets, will aggregate every 4
	case "1Y":
		bucketTrunc = "day" // daily buckets
	default:
		bucketTrunc = "minute"
	}

	// For finer granularity on certain intervals, we'll use EXTRACT(epoch) division
	var timeExpression string
	switch interval {
	case "1d":
		// 5-minute buckets: divide by 300 seconds (5 min), then multiply back
		timeExpression = "to_timestamp(floor(EXTRACT(epoch FROM time) / 300) * 300)"
	case "1M":
		// 4-hour buckets: divide by 14400 seconds (4 hours), then multiply back
		timeExpression = "to_timestamp(floor(EXTRACT(epoch FROM time) / 14400) * 14400)"
	default:
		// Use date_trunc for other intervals
		timeExpression = fmt.Sprintf("date_trunc('%s', time)", bucketTrunc)
	}

	query := fmt.Sprintf(`
		SELECT
			%s AS bucket,
			agent_id,
			AVG(total_decisions)::integer AS total_decisions,
			AVG(active_bans)::integer AS active_bans,
			AVG(active_captchas)::integer AS active_captchas,
			AVG(active_throttles)::integer AS active_throttles,
			AVG(crowdsec_decisions)::integer AS crowdsec_decisions,
			AVG(manual_decisions)::integer AS manual_decisions,
			AVG(capi_decisions)::integer AS capi_decisions,
			AVG(list_decisions)::integer AS list_decisions,
			AVG(ssh_bruteforce)::integer AS ssh_bruteforce,
			AVG(http_scan)::integer AS http_scan,
			AVG(http_exploit)::integer AS http_exploit,
			AVG(other_scenarios)::integer AS other_scenarios,
			AVG(ipset_size_v4)::integer AS ipset_size_v4,
			AVG(ipset_size_v6)::integer AS ipset_size_v6,
			bool_or(bouncer_installed) AS bouncer_installed,
			(array_agg(bouncer_mode ORDER BY time DESC) FILTER (WHERE bouncer_mode IS NOT NULL))[1] AS bouncer_mode,
			bool_or(service_running) AS service_running,
			AVG(collections_count)::integer AS collections_count,
			AVG(scenarios_count)::integer AS scenarios_count,
			(array_agg(collections_list ORDER BY time DESC) FILTER (WHERE collections_list IS NOT NULL))[1] AS collections_list,
			(array_agg(scenarios_list ORDER BY time DESC) FILTER (WHERE scenarios_list IS NOT NULL))[1] AS scenarios_list
		FROM crowdsec_metrics
		WHERE agent_id = $1 AND time >= $2 AND time <= $3
		GROUP BY bucket, agent_id
		ORDER BY bucket ASC`, timeExpression)

	rows, err := r.getDB().Query(query, agentID, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to query aggregated metrics history: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	var metrics []CrowdSecMetrics
	for rows.Next() {
		var m CrowdSecMetrics
		var collectionsListBytes []byte
		var scenariosListBytes []byte

		err := rows.Scan(
			&m.Time, &m.AgentID, &m.TotalDecisions, &m.ActiveBans, &m.ActiveCaptchas, &m.ActiveThrottles,
			&m.CrowdSecDecisions, &m.ManualDecisions, &m.CapiDecisions, &m.ListDecisions,
			&m.SSHBruteforce, &m.HTTPScan, &m.HTTPExploit, &m.OtherScenarios,
			&m.IPSetSizeV4, &m.IPSetSizeV6, &m.BouncerInstalled, &m.BouncerMode, &m.ServiceRunning,
			&m.CollectionsCount, &m.ScenariosCount, &collectionsListBytes, &scenariosListBytes,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan aggregated metrics: %w", err)
		}

		// Convert NULL-safe byte slices to json.RawMessage
		if len(collectionsListBytes) > 0 {
			m.CollectionsList = json.RawMessage(collectionsListBytes)
		}
		if len(scenariosListBytes) > 0 {
			m.ScenariosList = json.RawMessage(scenariosListBytes)
		}

		metrics = append(metrics, m)
	}

	return metrics, nil
}

// CreateAlert inserts a new CrowdSec alert into the database
// Uses ON CONFLICT to prevent duplicate alerts based on alert_id
func (r *CrowdSecRepository) CreateAlert(alert *CrowdSecAlert) error {
	query := `
		INSERT INTO crowdsec_alerts (
			agent_id, alert_id, scenario, message, ip_address,
			events_count, capacity, leakspeed, simulated,
			starts_at, stops_at, metadata, decisions
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		ON CONFLICT (agent_id, alert_id) DO NOTHING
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
		// If no rows returned, it means the alert already exists (ON CONFLICT DO NOTHING)
		// This is not an error, just a duplicate that we skip
		if err == sql.ErrNoRows {
			return nil
		}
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
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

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
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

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
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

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
			collections_count,
			scenarios_count,
			collections_list,
			scenarios_list,
			time
		FROM crowdsec_metrics
		WHERE agent_id = $1
		ORDER BY time DESC
		LIMIT 1`

	var bouncerMode *string
	var collectionsListBytes []byte
	var scenariosListBytes []byte

	err = r.getDB().QueryRow(metricsQuery, agentID).Scan(
		&bouncerMode,
		&stats.ServiceRunning,
		&stats.IPSetSizeV4,
		&stats.IPSetSizeV6,
		&stats.CollectionsCount,
		&stats.ScenariosCount,
		&collectionsListBytes,
		&scenariosListBytes,
		&stats.LastUpdate,
	)
	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("failed to get latest metrics: %w", err)
	}

	if bouncerMode != nil {
		stats.BouncerMode = *bouncerMode
	}

	// Convert NULL-safe byte slices to json.RawMessage
	if len(collectionsListBytes) > 0 {
		stats.CollectionsList = json.RawMessage(collectionsListBytes)
	}
	if len(scenariosListBytes) > 0 {
		stats.ScenariosList = json.RawMessage(scenariosListBytes)
	}

	// Use ActiveDecisions count for ActiveBans (includes manual + crowdsec + all origins)
	stats.ActiveBans = stats.ActiveDecisions

	return stats, nil
}

// UpsertDecision inserts or updates a decision (manual upsert for partial index compatibility)
func (r *CrowdSecRepository) UpsertDecision(decision *CrowdSecDecision) error {
	// First, try to find existing active decision for this IP
	var existingID int64
	var existingCreatedAt time.Time
	var existingOrigin string

	query := `SELECT id, created_at, origin FROM crowdsec_decisions
	          WHERE agent_id = $1 AND ip_address = $2 AND is_active = true LIMIT 1`

	err := r.getDB().QueryRow(query, decision.AgentID, decision.IPAddress.String()).Scan(&existingID, &existingCreatedAt, &existingOrigin)

	if err == nil {
		// Found existing active decision - update it
		// PRESERVE origin='manual' - don't overwrite manual bans with origin from CrowdSec CLI
		originToUse := decision.Origin
		if existingOrigin == "manual" {
			originToUse = "manual"
		}

		updateQuery := `
			UPDATE crowdsec_decisions SET
				decision_id = $1,
				decision_type = $2,
				origin = $3,
				scenario = $4,
				scope = $5,
				value = $6,
				duration = $7,
				expires_at = $8,
				updated_at = NOW()
			WHERE id = $9
			RETURNING updated_at`

		var durationInterval *string
		if decision.Duration != nil {
			interval := decision.Duration.String()
			durationInterval = &interval
		}

		err = r.getDB().QueryRow(
			updateQuery,
			decision.DecisionID,
			decision.DecisionType,
			originToUse,
			decision.Scenario,
			decision.Scope,
			decision.Value,
			durationInterval,
			decision.ExpiresAt,
			existingID,
		).Scan(&decision.UpdatedAt)

		if err != nil {
			return fmt.Errorf("failed to update existing decision: %w", err)
		}

		decision.ID = existingID
		decision.CreatedAt = existingCreatedAt
		return nil
	}

	// No existing active decision - insert new one
	return r.CreateDecision(decision)
}

// MarkExpiredDecisionsInactive marks decisions with expires_at < NOW() as inactive
// ONLY affects decisions from CrowdSec (not manual/suricata/test)
func (r *CrowdSecRepository) MarkExpiredDecisionsInactive(agentID string) (int, error) {
	query := `
		UPDATE crowdsec_decisions
		SET is_active = false, updated_at = NOW()
		WHERE agent_id = $1
		AND is_active = true
		AND origin NOT IN ('manual', 'suricata', 'test')
		AND expires_at IS NOT NULL
		AND expires_at < NOW()`

	result, err := r.getDB().Exec(query, agentID)
	if err != nil {
		return 0, fmt.Errorf("failed to mark expired decisions inactive: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get rows affected: %w", err)
	}

	return int(rowsAffected), nil
}

// MarkOrphanedDecisionsInactive marks decisions not in activeIPs list as inactive
// ONLY affects decisions from CrowdSec - manual/suricata/test bans are preserved
func (r *CrowdSecRepository) MarkOrphanedDecisionsInactive(agentID string, activeIPs map[string]bool) (int, error) {
	if len(activeIPs) == 0 {
		// If no active IPs from CrowdSec, mark all CrowdSec decisions as inactive
		// Manual/Suricata/Test bans are NOT affected
		query := `
			UPDATE crowdsec_decisions
			SET is_active = false, updated_at = NOW()
			WHERE agent_id = $1
			AND is_active = true
			AND origin NOT IN ('manual', 'suricata', 'test')`

		result, err := r.getDB().Exec(query, agentID)
		if err != nil {
			return 0, fmt.Errorf("failed to mark all crowdsec decisions inactive: %w", err)
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			return 0, fmt.Errorf("failed to get rows affected: %w", err)
		}

		return int(rowsAffected), nil
	}

	// Build list of active IPs for SQL IN clause
	ipList := make([]string, 0, len(activeIPs))
	for ip := range activeIPs {
		ipList = append(ipList, ip)
	}

	// Use ANY with ARRAY to handle large IP lists efficiently
	// ONLY affects CrowdSec decisions (not manual/suricata/test)
	query := `
		UPDATE crowdsec_decisions
		SET is_active = false, updated_at = NOW()
		WHERE agent_id = $1
		AND is_active = true
		AND origin NOT IN ('manual', 'suricata', 'test')
		AND host(ip_address) != ALL($2)`

	result, err := r.getDB().Exec(query, agentID, pq.Array(ipList))
	if err != nil {
		return 0, fmt.Errorf("failed to mark orphaned decisions inactive: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get rows affected: %w", err)
	}

	return int(rowsAffected), nil
}

// GetDecisionsHistoryByOrigin retrieves time-series COUNT of active decisions at each time point
// For each time point T, counts decisions where: created_at <= T AND (expires_at > T OR expires_at IS NULL)
// This correctly shows historical active bans based on timestamps only, ignoring is_active flag
// Aggregates across ALL agents with optional origin filter
// Parameters:
//   - from, to: Time range
//   - interval: Time bucket size (1h, 1d, 1W, etc.)
//   - origin: Filter by origin (crowdsec, suricata, or empty for all)
func (r *CrowdSecRepository) GetDecisionsHistoryByOrigin(from, to time.Time, interval, origin string) ([]map[string]interface{}, error) {
	// Build the time interval string for PostgreSQL generate_series
	pgInterval := convertIntervalToPostgreSQLInterval(interval)

	log.Printf("[DEBUG] GetDecisionsHistoryByOrigin: from=%v, to=%v, interval=%s, origin='%s', pgInterval=%s",
		from.Format(time.RFC3339), to.Format(time.RFC3339), interval, origin, pgInterval)

	// Build query that generates time series and counts active bans at each point
	// For each time point, count decisions that were active at that time
	query := `
		WITH time_series AS (
			SELECT generate_series($1::timestamp, $2::timestamp, $3::interval) AS time_point
		)
		SELECT
			ts.time_point AS time,
			COUNT(d.id) as active_bans
		FROM time_series ts
		LEFT JOIN crowdsec_decisions d ON
			d.created_at <= ts.time_point
			AND (d.expires_at > ts.time_point OR d.expires_at IS NULL)`

	args := []interface{}{from, to, pgInterval}

	// Add origin filter if specified
	if origin != "" {
		query += ` AND d.origin = $4`
		args = append(args, origin)
	}

	query += `
		GROUP BY ts.time_point
		ORDER BY ts.time_point ASC`

	log.Printf("[DEBUG] Executing query with args: %v", args)

	rows, err := r.getDB().Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query decisions history: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	var history []map[string]interface{}
	for rows.Next() {
		var timestamp time.Time
		var count int

		if err := rows.Scan(&timestamp, &count); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		history = append(history, map[string]interface{}{
			"time":            timestamp,
			"total_decisions": count,
			"active_bans":     count,
		})
	}

	log.Printf("[DEBUG] GetDecisionsHistoryByOrigin: Returning %d data points", len(history))
	if len(history) > 0 {
		log.Printf("[DEBUG] First data point: %v, Last data point: %v", history[0], history[len(history)-1])
	}

	return history, nil
}

// convertIntervalToPostgreSQL converts time range interval to PostgreSQL date_trunc interval
func convertIntervalToPostgreSQL(interval string) string {
	switch interval {
	case "1h":
		return "hour"
	case "1d", "24h":
		return "day"
	case "1W":
		return "week"
	case "1M":
		return "month"
	case "1Y":
		return "year"
	default:
		return "hour"
	}
}

// convertIntervalToPostgreSQLInterval converts time range interval to PostgreSQL INTERVAL format
// Returns fine-grained intervals for smooth charts
func convertIntervalToPostgreSQLInterval(interval string) string {
	switch interval {
	case "1h":
		return "1 minute" // 60 data points
	case "1d", "24h":
		return "15 minutes" // 96 data points
	case "1W":
		return "1 hour" // 168 data points
	case "1M":
		return "6 hours" // 120 data points
	case "1Y":
		return "1 day" // 365 data points
	default:
		return "1 minute"
	}
}

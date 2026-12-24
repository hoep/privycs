package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// RecordMetrics inserts CrowdSec metrics into the time-series table
func (r *CrowdSecRepository) RecordMetrics(ctx context.Context, metrics *CrowdSecMetrics) error {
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

	_, err := r.getDB().ExecContext(ctx,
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
func (r *CrowdSecRepository) GetMetricsHistory(ctx context.Context, agentID string, from, to time.Time) ([]CrowdSecMetrics, error) {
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

	rows, err := r.getDB().QueryContext(ctx, query, agentID, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to query metrics history: %w", err)
	}
	defer func() {
		_ = rows.Close()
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
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to query metrics history: %w", err)
	}

	return metrics, nil
}

// GetAggregatedMetricsHistory retrieves aggregated metrics for an agent with automatic downsampling
// Aggregation intervals: 1h = 1min buckets, 1d = 5min buckets, 1W = 1h buckets, 1M = 4h buckets, 1Y = 1d buckets
func (r *CrowdSecRepository) GetAggregatedMetricsHistory(ctx context.Context, agentID string, from, to time.Time, interval string) ([]CrowdSecMetrics, error) {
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

	rows, err := r.getDB().QueryContext(ctx, query, agentID, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to query aggregated metrics history: %w", err)
	}
	defer func() {
		_ = rows.Close()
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
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to query aggregated metrics history: %w", err)
	}

	return metrics, nil
}

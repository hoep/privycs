package main

import (
	"context"
	"fmt"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// GetDecisionsHistoryByOrigin retrieves time-series COUNT of active decisions at each time point
// For each time point T, counts decisions where: created_at <= T AND (expires_at > T OR expires_at IS NULL) AND is_active = true
// Only shows bans that are currently active (not deleted or deactivated) - excludes historical bans that were later removed
// Aggregates across ALL agents with optional origin filter
// Parameters:
//   - from, to: Time range
//   - interval: Time bucket size (1h, 1d, 1W, etc.)
//   - origin: Filter by origin (crowdsec, suricata, or empty for all)
func (r *CrowdSecRepository) GetDecisionsHistoryByOrigin(ctx context.Context, from, to time.Time, interval, origin, agentID string) ([]map[string]interface{}, error) {
	// Build the time interval string for PostgreSQL generate_series
	pgInterval := convertIntervalToPostgreSQLInterval(interval)

	logger.Debug("GetDecisionsHistoryByOrigin: from=%v, to=%v, interval=%s, origin='%s', agent='%s', pgInterval=%s",
		from.Format(time.RFC3339), to.Format(time.RFC3339), interval, origin, agentID, pgInterval)

	// Optimized query: instead of counting active decisions at EVERY time point
	// (which is O(time_points * decisions)), we:
	// 1. Count active at the FIRST time point only (one scan)
	// 2. Count new/expired per interval (small per-interval counts)
	// 3. Compute cumulative active_bans = initial + running_sum(new - expired)
	args := []interface{}{from, to, pgInterval}
	argIdx := 4

	var originFilter string
	if origin != "" {
		originFilter = fmt.Sprintf(" AND origin = $%d", argIdx)
		args = append(args, origin)
		argIdx++
	}
	var agentFilter string
	if agentID != "" {
		agentFilter = fmt.Sprintf(" AND agent_id = $%d", argIdx)
		args = append(args, agentID)
	}
	originFilter += agentFilter

	query := fmt.Sprintf(`
		WITH time_series AS (
			SELECT generate_series($1::timestamptz, $2::timestamptz, $3::interval) AS time_point
		),
		initial_active AS (
			SELECT
				COUNT(d.id) as active_bans,
				COUNT(CASE WHEN d.threat_domain = 'RECONNAISSANCE' THEN 1 END) as reconnaissance,
				COUNT(CASE WHEN d.threat_domain = 'UNAUTHORIZED ACCESS' THEN 1 END) as unauthorized_access,
				COUNT(CASE WHEN d.threat_domain = 'EXECUTION & EXPLOITATION' THEN 1 END) as execution_exploitation,
				COUNT(CASE WHEN d.threat_domain = 'COMMAND & CONTROL' THEN 1 END) as command_control,
				COUNT(CASE WHEN d.threat_domain = 'EXFILTRATION & IMPACT' THEN 1 END) as exfiltration_impact,
				COUNT(CASE WHEN d.threat_domain = 'POLICY & REPUTATION' THEN 1 END) as policy_reputation
			FROM crowdsec_decisions d
			WHERE d.created_at <= $1
				AND (d.expires_at > $1 OR d.expires_at IS NULL)
				AND d.is_active = true%s
		),
		new_counts AS (
			SELECT
				ts.time_point,
				COUNT(d.id) as new_bans,
				COUNT(CASE WHEN d.threat_domain = 'RECONNAISSANCE' THEN 1 END) as new_reconnaissance,
				COUNT(CASE WHEN d.threat_domain = 'UNAUTHORIZED ACCESS' THEN 1 END) as new_unauthorized_access,
				COUNT(CASE WHEN d.threat_domain = 'EXECUTION & EXPLOITATION' THEN 1 END) as new_execution_exploitation,
				COUNT(CASE WHEN d.threat_domain = 'COMMAND & CONTROL' THEN 1 END) as new_command_control,
				COUNT(CASE WHEN d.threat_domain = 'EXFILTRATION & IMPACT' THEN 1 END) as new_exfiltration_impact,
				COUNT(CASE WHEN d.threat_domain = 'POLICY & REPUTATION' THEN 1 END) as new_policy_reputation
			FROM time_series ts
			LEFT JOIN crowdsec_decisions d ON
				d.created_at >= ts.time_point
				AND d.created_at < (ts.time_point + $3::interval)%s
			GROUP BY ts.time_point
		),
		expired_counts AS (
			SELECT
				ts.time_point,
				COUNT(d.id) as expired_bans,
				COUNT(CASE WHEN d.threat_domain = 'RECONNAISSANCE' THEN 1 END) as expired_reconnaissance,
				COUNT(CASE WHEN d.threat_domain = 'UNAUTHORIZED ACCESS' THEN 1 END) as expired_unauthorized_access,
				COUNT(CASE WHEN d.threat_domain = 'EXECUTION & EXPLOITATION' THEN 1 END) as expired_execution_exploitation,
				COUNT(CASE WHEN d.threat_domain = 'COMMAND & CONTROL' THEN 1 END) as expired_command_control,
				COUNT(CASE WHEN d.threat_domain = 'EXFILTRATION & IMPACT' THEN 1 END) as expired_exfiltration_impact,
				COUNT(CASE WHEN d.threat_domain = 'POLICY & REPUTATION' THEN 1 END) as expired_policy_reputation
			FROM time_series ts
			LEFT JOIN crowdsec_decisions d ON
				d.expires_at >= ts.time_point
				AND d.expires_at < (ts.time_point + $3::interval)
				AND d.expires_at IS NOT NULL%s
			GROUP BY ts.time_point
		),
		active_counts AS (
			SELECT
				ts.time_point,
				(ia.active_bans + SUM(COALESCE(nc.new_bans, 0) - COALESCE(ec.expired_bans, 0)) OVER (ORDER BY ts.time_point))::int as active_bans,
				(ia.reconnaissance + SUM(COALESCE(nc.new_reconnaissance, 0) - COALESCE(ec.expired_reconnaissance, 0)) OVER (ORDER BY ts.time_point))::int as reconnaissance,
				(ia.unauthorized_access + SUM(COALESCE(nc.new_unauthorized_access, 0) - COALESCE(ec.expired_unauthorized_access, 0)) OVER (ORDER BY ts.time_point))::int as unauthorized_access,
				(ia.execution_exploitation + SUM(COALESCE(nc.new_execution_exploitation, 0) - COALESCE(ec.expired_execution_exploitation, 0)) OVER (ORDER BY ts.time_point))::int as execution_exploitation,
				(ia.command_control + SUM(COALESCE(nc.new_command_control, 0) - COALESCE(ec.expired_command_control, 0)) OVER (ORDER BY ts.time_point))::int as command_control,
				(ia.exfiltration_impact + SUM(COALESCE(nc.new_exfiltration_impact, 0) - COALESCE(ec.expired_exfiltration_impact, 0)) OVER (ORDER BY ts.time_point))::int as exfiltration_impact,
				(ia.policy_reputation + SUM(COALESCE(nc.new_policy_reputation, 0) - COALESCE(ec.expired_policy_reputation, 0)) OVER (ORDER BY ts.time_point))::int as policy_reputation
			FROM time_series ts
			CROSS JOIN initial_active ia
			LEFT JOIN new_counts nc ON ts.time_point = nc.time_point
			LEFT JOIN expired_counts ec ON ts.time_point = ec.time_point
		)
		SELECT
			ts.time_point AS time,
			COALESCE(ac.active_bans, 0) as active_bans,
			COALESCE(nc.new_bans, 0) as new_bans,
			COALESCE(ec.expired_bans, 0) as expired_bans,
			COALESCE(ac.reconnaissance, 0) as reconnaissance,
			COALESCE(ac.unauthorized_access, 0) as unauthorized_access,
			COALESCE(ac.execution_exploitation, 0) as execution_exploitation,
			COALESCE(ac.command_control, 0) as command_control,
			COALESCE(ac.exfiltration_impact, 0) as exfiltration_impact,
			COALESCE(ac.policy_reputation, 0) as policy_reputation,
			COALESCE(nc.new_reconnaissance, 0) as new_reconnaissance,
			COALESCE(nc.new_unauthorized_access, 0) as new_unauthorized_access,
			COALESCE(nc.new_execution_exploitation, 0) as new_execution_exploitation,
			COALESCE(nc.new_command_control, 0) as new_command_control,
			COALESCE(nc.new_exfiltration_impact, 0) as new_exfiltration_impact,
			COALESCE(nc.new_policy_reputation, 0) as new_policy_reputation,
			COALESCE(ec.expired_reconnaissance, 0) as expired_reconnaissance,
			COALESCE(ec.expired_unauthorized_access, 0) as expired_unauthorized_access,
			COALESCE(ec.expired_execution_exploitation, 0) as expired_execution_exploitation,
			COALESCE(ec.expired_command_control, 0) as expired_command_control,
			COALESCE(ec.expired_exfiltration_impact, 0) as expired_exfiltration_impact,
			COALESCE(ec.expired_policy_reputation, 0) as expired_policy_reputation
		FROM time_series ts
		LEFT JOIN active_counts ac ON ts.time_point = ac.time_point
		LEFT JOIN new_counts nc ON ts.time_point = nc.time_point
		LEFT JOIN expired_counts ec ON ts.time_point = ec.time_point
		ORDER BY ts.time_point ASC`, originFilter, originFilter, originFilter)

	logger.Debug("Executing query with args: %v", args)

	rows, err := r.getDB().QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query decisions history: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	var history []map[string]interface{}
	for rows.Next() {
		var timestamp time.Time
		var activeBans, newBans, expiredBans int
		var reconnaissance, unauthorizedAccess, executionExploitation int
		var commandControl, exfiltrationImpact, policyReputation int
		var newReconnaissance, newUnauthorizedAccess, newExecutionExploitation int
		var newCommandControl, newExfiltrationImpact, newPolicyReputation int
		var expiredReconnaissance, expiredUnauthorizedAccess, expiredExecutionExploitation int
		var expiredCommandControl, expiredExfiltrationImpact, expiredPolicyReputation int

		if err := rows.Scan(&timestamp, &activeBans, &newBans, &expiredBans,
			&reconnaissance, &unauthorizedAccess, &executionExploitation,
			&commandControl, &exfiltrationImpact, &policyReputation,
			&newReconnaissance, &newUnauthorizedAccess, &newExecutionExploitation,
			&newCommandControl, &newExfiltrationImpact, &newPolicyReputation,
			&expiredReconnaissance, &expiredUnauthorizedAccess, &expiredExecutionExploitation,
			&expiredCommandControl, &expiredExfiltrationImpact, &expiredPolicyReputation); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		history = append(history, map[string]interface{}{
			"time":                           timestamp,
			"total_decisions":                activeBans,
			"active_bans":                    activeBans,
			"new_bans":                       newBans,
			"expired_bans":                   expiredBans,
			"reconnaissance":                 reconnaissance,
			"unauthorized_access":            unauthorizedAccess,
			"execution_exploitation":         executionExploitation,
			"command_control":                commandControl,
			"exfiltration_impact":            exfiltrationImpact,
			"policy_reputation":              policyReputation,
			"new_reconnaissance":             newReconnaissance,
			"new_unauthorized_access":        newUnauthorizedAccess,
			"new_execution_exploitation":     newExecutionExploitation,
			"new_command_control":            newCommandControl,
			"new_exfiltration_impact":        newExfiltrationImpact,
			"new_policy_reputation":          newPolicyReputation,
			"expired_reconnaissance":         expiredReconnaissance,
			"expired_unauthorized_access":    expiredUnauthorizedAccess,
			"expired_execution_exploitation": expiredExecutionExploitation,
			"expired_command_control":        expiredCommandControl,
			"expired_exfiltration_impact":    expiredExfiltrationImpact,
			"expired_policy_reputation":      expiredPolicyReputation,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to query decisions history: %w", err)
	}

	logger.Debug("GetDecisionsHistoryByOrigin: Returning %d data points", len(history))
	if len(history) > 0 {
		logger.Debug("First data point: %v, Last data point: %v", history[0], history[len(history)-1])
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

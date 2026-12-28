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

	// Every ban has a start and an end. The curve is the number running at the
	// start of the range plus a running sum of starts minus ends, so both sides
	// have to look at the same rows: an ended ban is no longer is_active, and
	// one lifted early ended when it was lifted, not at its expiry.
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
		WITH points AS (
			SELECT time_point, ord - 1 AS n
			FROM generate_series($1::timestamptz, $2::timestamptz, $3::interval)
				WITH ORDINALITY AS s(time_point, ord)
		),
		bans AS MATERIALIZED (
			SELECT threat_domain, created_at,
				GREATEST(created_at, CASE
					WHEN is_active THEN COALESCE(expires_at, 'infinity')
					ELSE LEAST(expires_at, COALESCE(deleted_at, updated_at, created_at))
				END) AS ended_at
			FROM crowdsec_decisions
			WHERE created_at < $2%s
		),
		initial_active AS (
			SELECT
				COUNT(*) AS active_bans,
				COUNT(*) FILTER (WHERE threat_domain = 'RECONNAISSANCE') AS reconnaissance,
				COUNT(*) FILTER (WHERE threat_domain = 'UNAUTHORIZED ACCESS') AS unauthorized_access,
				COUNT(*) FILTER (WHERE threat_domain = 'EXECUTION & EXPLOITATION') AS execution_exploitation,
				COUNT(*) FILTER (WHERE threat_domain = 'COMMAND & CONTROL') AS command_control,
				COUNT(*) FILTER (WHERE threat_domain = 'EXFILTRATION & IMPACT') AS exfiltration_impact,
				COUNT(*) FILTER (WHERE threat_domain = 'POLICY & REPUTATION') AS policy_reputation
			FROM bans
			WHERE created_at < $1 AND ended_at >= $1
		),
		events AS (
			SELECT created_at AS at, true AS started, threat_domain FROM bans WHERE created_at >= $1
			UNION ALL
			SELECT ended_at, false, threat_domain FROM bans WHERE ended_at >= $1 AND ended_at < $2
		),
		counts AS (
			SELECT
				LEAST(FLOOR(EXTRACT(EPOCH FROM at - $1::timestamptz) / EXTRACT(EPOCH FROM $3::interval)),
					(SELECT MAX(n) FROM points))::bigint AS n,
				COUNT(*) FILTER (WHERE started) AS new_bans,
				COUNT(*) FILTER (WHERE started AND threat_domain = 'RECONNAISSANCE') AS new_reconnaissance,
				COUNT(*) FILTER (WHERE started AND threat_domain = 'UNAUTHORIZED ACCESS') AS new_unauthorized_access,
				COUNT(*) FILTER (WHERE started AND threat_domain = 'EXECUTION & EXPLOITATION') AS new_execution_exploitation,
				COUNT(*) FILTER (WHERE started AND threat_domain = 'COMMAND & CONTROL') AS new_command_control,
				COUNT(*) FILTER (WHERE started AND threat_domain = 'EXFILTRATION & IMPACT') AS new_exfiltration_impact,
				COUNT(*) FILTER (WHERE started AND threat_domain = 'POLICY & REPUTATION') AS new_policy_reputation,
				COUNT(*) FILTER (WHERE NOT started) AS expired_bans,
				COUNT(*) FILTER (WHERE NOT started AND threat_domain = 'RECONNAISSANCE') AS expired_reconnaissance,
				COUNT(*) FILTER (WHERE NOT started AND threat_domain = 'UNAUTHORIZED ACCESS') AS expired_unauthorized_access,
				COUNT(*) FILTER (WHERE NOT started AND threat_domain = 'EXECUTION & EXPLOITATION') AS expired_execution_exploitation,
				COUNT(*) FILTER (WHERE NOT started AND threat_domain = 'COMMAND & CONTROL') AS expired_command_control,
				COUNT(*) FILTER (WHERE NOT started AND threat_domain = 'EXFILTRATION & IMPACT') AS expired_exfiltration_impact,
				COUNT(*) FILTER (WHERE NOT started AND threat_domain = 'POLICY & REPUTATION') AS expired_policy_reputation
			FROM events
			GROUP BY 1
		)
		SELECT
			p.time_point AS time,
			(ia.active_bans + SUM(COALESCE(c.new_bans, 0) - COALESCE(c.expired_bans, 0)) OVER (ORDER BY p.n))::int AS active_bans,
			COALESCE(c.new_bans, 0) AS new_bans,
			COALESCE(c.expired_bans, 0) AS expired_bans,
			(ia.reconnaissance + SUM(COALESCE(c.new_reconnaissance, 0) - COALESCE(c.expired_reconnaissance, 0)) OVER (ORDER BY p.n))::int AS reconnaissance,
			(ia.unauthorized_access + SUM(COALESCE(c.new_unauthorized_access, 0) - COALESCE(c.expired_unauthorized_access, 0)) OVER (ORDER BY p.n))::int AS unauthorized_access,
			(ia.execution_exploitation + SUM(COALESCE(c.new_execution_exploitation, 0) - COALESCE(c.expired_execution_exploitation, 0)) OVER (ORDER BY p.n))::int AS execution_exploitation,
			(ia.command_control + SUM(COALESCE(c.new_command_control, 0) - COALESCE(c.expired_command_control, 0)) OVER (ORDER BY p.n))::int AS command_control,
			(ia.exfiltration_impact + SUM(COALESCE(c.new_exfiltration_impact, 0) - COALESCE(c.expired_exfiltration_impact, 0)) OVER (ORDER BY p.n))::int AS exfiltration_impact,
			(ia.policy_reputation + SUM(COALESCE(c.new_policy_reputation, 0) - COALESCE(c.expired_policy_reputation, 0)) OVER (ORDER BY p.n))::int AS policy_reputation,
			COALESCE(c.new_reconnaissance, 0) AS new_reconnaissance,
			COALESCE(c.new_unauthorized_access, 0) AS new_unauthorized_access,
			COALESCE(c.new_execution_exploitation, 0) AS new_execution_exploitation,
			COALESCE(c.new_command_control, 0) AS new_command_control,
			COALESCE(c.new_exfiltration_impact, 0) AS new_exfiltration_impact,
			COALESCE(c.new_policy_reputation, 0) AS new_policy_reputation,
			COALESCE(c.expired_reconnaissance, 0) AS expired_reconnaissance,
			COALESCE(c.expired_unauthorized_access, 0) AS expired_unauthorized_access,
			COALESCE(c.expired_execution_exploitation, 0) AS expired_execution_exploitation,
			COALESCE(c.expired_command_control, 0) AS expired_command_control,
			COALESCE(c.expired_exfiltration_impact, 0) AS expired_exfiltration_impact,
			COALESCE(c.expired_policy_reputation, 0) AS expired_policy_reputation
		FROM points p
		CROSS JOIN initial_active ia
		LEFT JOIN counts c ON c.n = p.n
		ORDER BY p.n ASC`, originFilter)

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

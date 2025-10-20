package main

import (
	"fmt"
	"log"
	"time"
)

// GetDecisionsHistoryByOrigin retrieves time-series COUNT of active decisions at each time point
// For each time point T, counts decisions where: created_at <= T AND (expires_at > T OR expires_at IS NULL) AND is_active = true
// Only shows bans that are currently active (not deleted or deactivated) - excludes historical bans that were later removed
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
	// For each time point, count decisions that were active at that time AND are currently active (not deleted)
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
			AND (d.expires_at > ts.time_point OR d.expires_at IS NULL)
			AND d.is_active = true`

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

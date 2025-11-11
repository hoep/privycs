package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strings"
	"time"
)

// checkTierStatus checks the health of a specific aggregation tier
func (g *Gateway) checkTierStatus(ctx context.Context, db *sql.DB, tierName, sourceTable, targetTable string, intervalMinutes int) TierStatus {
	tier := TierStatus{
		TierName:         tierName,
		SourceTable:      sourceTable,
		TargetTable:      targetTable,
		ExpectedInterval: fmt.Sprintf("%d minutes", intervalMinutes),
		Status:           "unknown",
	}

	// Get last aggregation time
	var lastAgg sql.NullTime
	err := db.QueryRowContext(ctx, fmt.Sprintf("SELECT MAX(time) FROM %s", targetTable)).Scan(&lastAgg)
	if err != nil || !lastAgg.Valid {
		tier.Status = "critical"
		tier.TimeSinceLastRun = "no data"
		return tier
	}

	tier.LastAggregation = lastAgg.Time
	timeSince := time.Since(lastAgg.Time)
	tier.TimeSinceLastRun = formatDuration(timeSince)

	// Calculate expected interval with buffer
	expectedDuration := time.Duration(intervalMinutes) * time.Minute
	warningThreshold := expectedDuration * 2
	criticalThreshold := expectedDuration * 4

	// Determine status based on time since last run
	if timeSince <= warningThreshold {
		tier.Status = "healthy"
	} else if timeSince <= criticalThreshold {
		tier.Status = "warning"
	} else {
		tier.Status = "critical"
	}

	// Calculate data completeness (last 24 hours)
	var expectedCount, actualCount int
	pointsPerDay := (24 * 60) / intervalMinutes

	db.QueryRowContext(ctx, fmt.Sprintf(`
		SELECT COUNT(DISTINCT time)
		FROM %s
		WHERE time >= NOW() - INTERVAL '24 hours'
	`, targetTable)).Scan(&actualCount)

	expectedCount = pointsPerDay
	if actualCount > 0 {
		tier.DataCompleteness = float64(actualCount) / float64(expectedCount) * 100
		tier.MissingDataPoints = expectedCount - actualCount
	}

	return tier
}

// calculateOverallHealth determines overall worker health status
func (g *Gateway) calculateOverallHealth(tiers []TierStatus, enabled bool) (string, string) {
	if !enabled {
		return "disabled", "Enable the worker in configuration to start aggregations"
	}

	criticalCount := 0
	warningCount := 0

	for _, tier := range tiers {
		switch tier.Status {
		case "critical":
			criticalCount++
		case "warning":
			warningCount++
		}
	}

	if criticalCount > 0 {
		return "critical", fmt.Sprintf("%d tier(s) critical - Check worker logs and trigger backfill if needed", criticalCount)
	}
	if warningCount > 0 {
		return "degraded", fmt.Sprintf("%d tier(s) showing warnings - Monitor closely", warningCount)
	}

	return "healthy", ""
}

// analyzeAllTables analyzes completeness for all aggregation tables
func (g *Gateway) analyzeAllTables(ctx context.Context, db *sql.DB) []TableCompletenessInfo {
	tables := []struct {
		name        string
		granularity string
		interval    time.Duration
	}{
		// Network metrics
		{"network_metrics_1min", "1 minute", 1 * time.Minute},
		{"network_metrics_5min", "5 minutes", 5 * time.Minute},
		{"network_metrics_hourly", "1 hour", 1 * time.Hour},
		{"network_metrics_daily", "1 day", 24 * time.Hour},

		// WireGuard metrics
		{"wireguard_metrics_1min", "1 minute", 1 * time.Minute},
		{"wireguard_metrics_5min", "5 minutes", 5 * time.Minute},
		{"wireguard_metrics_hourly", "1 hour", 1 * time.Hour},
		{"wireguard_metrics_daily", "1 day", 24 * time.Hour},

		// System metrics
		{"system_metrics_1min", "1 minute", 1 * time.Minute},
		{"system_metrics_5min", "5 minutes", 5 * time.Minute},
		{"system_metrics_hourly", "1 hour", 1 * time.Hour},
		{"system_metrics_daily", "1 day", 24 * time.Hour},

		// Peer traffic metrics
		{"peer_traffic_metrics_1min", "1 minute", 1 * time.Minute},
		{"peer_traffic_metrics_5min", "5 minutes", 5 * time.Minute},
		{"peer_traffic_metrics_hourly", "1 hour", 1 * time.Hour},
		{"peer_traffic_metrics_daily", "1 day", 24 * time.Hour},

		// CrowdSec metrics
		{"crowdsec_metrics_1min", "1 minute", 1 * time.Minute},
		{"crowdsec_metrics_5min", "5 minutes", 5 * time.Minute},
		{"crowdsec_metrics_hourly", "1 hour", 1 * time.Hour},
		{"crowdsec_metrics_daily", "1 day", 24 * time.Hour},

		// Server metrics
		{"server_metrics_1min", "1 minute", 1 * time.Minute},
		{"server_metrics_5min", "5 minutes", 5 * time.Minute},
		{"server_metrics_hourly", "1 hour", 1 * time.Hour},
		{"server_metrics_daily", "1 day", 24 * time.Hour},
	}

	var tableInfos []TableCompletenessInfo
	for _, table := range tables {
		info := g.analyzeTableCompleteness(ctx, db, table.name, table.granularity, table.interval)
		tableInfos = append(tableInfos, info)
	}
	return tableInfos
}

// calculateTableHealth determines overall health across all tables
func calculateTableHealth(tables []TableCompletenessInfo) string {
	health := "healthy"
	for _, info := range tables {
		if info.Status == "critical" {
			return "critical"
		}
		if info.Status == "warning" && health != "critical" {
			health = "warning"
		}
	}
	return health
}

// analyzeTableCompleteness performs gap analysis on a single table
func (g *Gateway) analyzeTableCompleteness(ctx context.Context, db *sql.DB, tableName, granularity string, interval time.Duration) TableCompletenessInfo {
	info := initTableInfo(tableName, granularity)

	firstTime, lastTime := getTableTimeRange(ctx, db, tableName)
	if firstTime.IsZero() {
		info.Status = "critical"
		return info
	}

	info.FirstDataPoint = firstTime
	info.LastDataPoint = lastTime

	analysisStart := calculateAnalysisStart(firstTime)
	info.ExpectedDataPoints = calculateExpectedPoints(analysisStart, interval)
	info.ActualDataPoints = getActualPoints(ctx, db, tableName, analysisStart)

	if info.ExpectedDataPoints > 0 {
		info.CompletenessPercent = float64(info.ActualDataPoints) / float64(info.ExpectedDataPoints) * 100
	}

	info.Gaps = g.detectGaps(ctx, db, tableName, analysisStart, interval)
	info.Status = determineTableStatus(info.CompletenessPercent, len(info.Gaps))

	return info
}

// initTableInfo creates initial table info structure
func initTableInfo(tableName, granularity string) TableCompletenessInfo {
	return TableCompletenessInfo{
		TableName:   tableName,
		Granularity: granularity,
		Status:      "unknown",
		Gaps:        []DataGap{},
	}
}

// getTableTimeRange gets first and last data points
func getTableTimeRange(ctx context.Context, db *sql.DB, tableName string) (time.Time, time.Time) {
	var firstTime, lastTime sql.NullTime
	timeColumn := getTimeColumnForTable(tableName)

	err := db.QueryRowContext(ctx, fmt.Sprintf("SELECT MIN(%s), MAX(%s) FROM %s", timeColumn, timeColumn, tableName)).Scan(&firstTime, &lastTime)
	if err != nil || !firstTime.Valid || !lastTime.Valid {
		return time.Time{}, time.Time{}
	}
	return firstTime.Time, lastTime.Time
}

// calculateAnalysisStart determines analysis start time
func calculateAnalysisStart(firstTime time.Time) time.Time {
	analysisWindow := 7 * 24 * time.Hour
	analysisStart := time.Now().Add(-analysisWindow)
	if analysisStart.Before(firstTime) {
		analysisStart = firstTime
	}
	return analysisStart
}

// calculateExpectedPoints calculates expected data points
func calculateExpectedPoints(startTime time.Time, interval time.Duration) int {
	expectedDuration := time.Since(startTime)
	return int(expectedDuration / interval)
}

// getTimeColumnForTable returns the correct time column name for a table
func getTimeColumnForTable(tableName string) string {
	if strings.HasPrefix(tableName, "server_metrics_") {
		return "timestamp"
	}
	return "time"
}

// getActualPoints gets actual data point count
func getActualPoints(ctx context.Context, db *sql.DB, tableName string, startTime time.Time) int {
	var count int
	timeColumn := getTimeColumnForTable(tableName)
	err := db.QueryRowContext(ctx, fmt.Sprintf(`
		SELECT COUNT(DISTINCT %s)
		FROM %s
		WHERE %s >= $1
	`, timeColumn, tableName, timeColumn), startTime).Scan(&count)
	if err != nil {
		log.Printf("[Maintenance] Error counting data points for %s: %v", tableName, err)
	}
	return count
}

// determineTableStatus determines table status based on completeness
func determineTableStatus(completeness float64, gapCount int) string {
	if completeness >= 95 && gapCount == 0 {
		return "healthy"
	}
	if completeness >= 80 || gapCount <= 3 {
		return "warning"
	}
	return "critical"
}

// detectGaps finds missing time slots in aggregation data and verifies if source data exists
func (g *Gateway) detectGaps(ctx context.Context, db *sql.DB, tableName string, startTime time.Time, interval time.Duration) []DataGap {
	// Convert Go duration to PostgreSQL interval string
	intervalMinutes := int(interval.Minutes())
	thresholdMinutes := intervalMinutes * 2

	// Determine time column for this table
	timeColumn := getTimeColumnForTable(tableName)

	// Query for time series with gaps larger than 2x interval (show up to 100 gaps instead of 10)
	rows, err := db.QueryContext(ctx, fmt.Sprintf(`
		WITH time_series AS (
			SELECT %s,
			       LAG(%s) OVER (ORDER BY %s) as prev_time
			FROM (SELECT DISTINCT %s FROM %s WHERE %s >= $1 ORDER BY %s) t
		)
		SELECT prev_time, %s
		FROM time_series
		WHERE %s - prev_time > INTERVAL '%d minutes'
		ORDER BY prev_time
		LIMIT 100
	`, timeColumn, timeColumn, timeColumn, timeColumn, tableName, timeColumn, timeColumn, timeColumn, timeColumn, thresholdMinutes), startTime)

	if err != nil {
		log.Printf("[Maintenance] Error detecting gaps in %s: %v", tableName, err)
		return []DataGap{}
	}
	defer rows.Close()

	// Determine source table for gap analysis
	sourceTable := getSourceTableForTarget(tableName)

	var gaps []DataGap
	for rows.Next() {
		var gap DataGap
		var start, end time.Time
		if err := rows.Scan(&start, &end); err != nil {
			continue
		}

		gap.StartTime = start
		gap.EndTime = end
		gap.Duration = formatDuration(end.Sub(start))
		gap.MissingPoints = int(end.Sub(start) / interval)

		// Check if source data exists for this gap
		if sourceTable != "" {
			sourceCount := g.countSourceDataInGap(ctx, db, sourceTable, start, end)
			gap.SourceDataPoints = sourceCount
			gap.HasSourceData = sourceCount > 0
			gap.IsBackfillable = sourceCount > 0

			if sourceCount > 0 {
				gap.GapReason = "aggregation_failed"
			} else {
				gap.GapReason = "no_source_data"
			}
		} else {
			gap.GapReason = "unknown"
		}

		gaps = append(gaps, gap)
	}

	return gaps
}

// getSourceTableForTarget returns the source table name for a given target aggregation table
func getSourceTableForTarget(targetTable string) string {
	sourceMapping := map[string]string{
		// Network metrics
		"network_metrics_1min":    "network_metrics_timeseries",
		"network_metrics_5min":    "network_metrics_1min",
		"network_metrics_hourly":  "network_metrics_5min",
		"network_metrics_daily":   "network_metrics_hourly",

		// WireGuard metrics
		"wireguard_metrics_1min":  "wireguard_metrics_timeseries",
		"wireguard_metrics_5min":  "wireguard_metrics_1min",
		"wireguard_metrics_hourly": "wireguard_metrics_5min",
		"wireguard_metrics_daily":  "wireguard_metrics_hourly",

		// System metrics
		"system_metrics_1min":     "system_metrics_timeseries",
		"system_metrics_5min":     "system_metrics_1min",
		"system_metrics_hourly":   "system_metrics_5min",
		"system_metrics_daily":    "system_metrics_hourly",

		// Peer traffic metrics
		"peer_traffic_metrics_1min":    "peer_traffic_metrics_timeseries",
		"peer_traffic_metrics_5min":    "peer_traffic_metrics_1min",
		"peer_traffic_metrics_hourly":  "peer_traffic_metrics_5min",
		"peer_traffic_metrics_daily":   "peer_traffic_metrics_hourly",

		// CrowdSec metrics (source is crowdsec_metrics, not crowdsec_metrics_timeseries)
		"crowdsec_metrics_1min":    "crowdsec_metrics",
		"crowdsec_metrics_5min":    "crowdsec_metrics_1min",
		"crowdsec_metrics_hourly":  "crowdsec_metrics_5min",
		"crowdsec_metrics_daily":   "crowdsec_metrics_hourly",

		// Server metrics (uses timestamp column instead of time!)
		"server_metrics_1min":      "server_metrics_timeseries",
		"server_metrics_5min":      "server_metrics_1min",
		"server_metrics_hourly":    "server_metrics_5min",
		"server_metrics_daily":     "server_metrics_hourly",
	}

	return sourceMapping[targetTable]
}

// countSourceDataInGap counts the number of data points in source table within gap time range
func (g *Gateway) countSourceDataInGap(ctx context.Context, db *sql.DB, sourceTable string, startTime, endTime time.Time) int {
	var count int

	// Try with 'time' column first (most tables)
	query := fmt.Sprintf(`
		SELECT COUNT(DISTINCT time)
		FROM %s
		WHERE time > $1 AND time < $2
	`, sourceTable)

	err := db.QueryRowContext(ctx, query, startTime, endTime).Scan(&count)
	if err != nil {
		// If 'time' column doesn't exist, try 'timestamp' column (server_metrics tables)
		query = fmt.Sprintf(`
			SELECT COUNT(DISTINCT timestamp)
			FROM %s
			WHERE timestamp > $1 AND timestamp < $2
		`, sourceTable)

		err = db.QueryRowContext(ctx, query, startTime, endTime).Scan(&count)
		if err != nil {
			log.Printf("[Maintenance] Error counting source data in %s: %v", sourceTable, err)
			return 0
		}
	}

	return count
}

// formatDuration formats a duration in human-readable format
func formatDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm", int(d.Minutes()))
	}
	if d < 24*time.Hour {
		return fmt.Sprintf("%dh %dm", int(d.Hours()), int(d.Minutes())%60)
	}
	days := int(d.Hours() / 24)
	hours := int(d.Hours()) % 24
	return fmt.Sprintf("%dd %dh", days, hours)
}

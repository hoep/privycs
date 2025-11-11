package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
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
		{"network_metrics_1min", "1 minute", 1 * time.Minute},
		{"network_metrics_5min", "5 minutes", 5 * time.Minute},
		{"network_metrics_hourly", "1 hour", 1 * time.Hour},
		{"network_metrics_daily", "1 day", 24 * time.Hour},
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
	err := db.QueryRowContext(ctx, fmt.Sprintf("SELECT MIN(time), MAX(time) FROM %s", tableName)).Scan(&firstTime, &lastTime)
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

// getActualPoints gets actual data point count
func getActualPoints(ctx context.Context, db *sql.DB, tableName string, startTime time.Time) int {
	var count int
	err := db.QueryRowContext(ctx, fmt.Sprintf(`
		SELECT COUNT(DISTINCT time)
		FROM %s
		WHERE time >= $1
	`, tableName), startTime).Scan(&count)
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

// detectGaps finds missing time slots in aggregation data
func (g *Gateway) detectGaps(ctx context.Context, db *sql.DB, tableName string, startTime time.Time, interval time.Duration) []DataGap {
	// Query for time series with gaps larger than 2x interval
	rows, err := db.QueryContext(ctx, fmt.Sprintf(`
		WITH time_series AS (
			SELECT time,
			       LAG(time) OVER (ORDER BY time) as prev_time
			FROM (SELECT DISTINCT time FROM %s WHERE time >= $1 ORDER BY time) t
		)
		SELECT prev_time, time
		FROM time_series
		WHERE time - prev_time > $2
		ORDER BY prev_time
		LIMIT 10
	`, tableName), startTime, interval*2)

	if err != nil {
		log.Printf("[Maintenance] Error detecting gaps in %s: %v", tableName, err)
		return []DataGap{}
	}
	defer rows.Close()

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
		gaps = append(gaps, gap)
	}

	return gaps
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

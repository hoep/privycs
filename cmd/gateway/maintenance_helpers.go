package main

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// validSQLIdentifier checks that a string is a safe SQL identifier (table/column name).
// Only allows alphanumeric, underscore, and dot (for schema-qualified names).
var validSQLIdentifier = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_.]*$`)

// checkValidIdentifier returns nil if the given name passes the SQL
// identifier pattern, or an error otherwise. Replaces the previous
// assertValidIdentifier which panicked on a mismatch — panicking
// inside an HTTP request path crashes the entire gateway process if
// a future caller ever passes a DB-derived or user-influenced value,
// which is an outsized consequence for an input-validation miss. The
// current callers (analyzeAllTables and checkTierStatus) pass only
// hardcoded string literals, so this migration is a pure
// defence-in-depth improvement: same behaviour for legitimate callers
// today, but a recoverable error instead of a process crash for any
// future miswire.
func checkValidIdentifier(name string) error {
	if !validSQLIdentifier.MatchString(name) {
		return fmt.Errorf("invalid SQL identifier: %q", name)
	}
	return nil
}

// checkTierStatus checks the health of a specific aggregation tier
func (g *Gateway) checkTierStatus(ctx context.Context, db *sql.DB, tierName, sourceTable, targetTable string, intervalMinutes int) TierStatus {
	tier := TierStatus{
		TierName:         tierName,
		SourceTable:      sourceTable,
		TargetTable:      targetTable,
		ExpectedInterval: fmt.Sprintf("%d minutes", intervalMinutes),
		Status:           "unknown",
	}

	// Get last aggregation time. Identifier check fails closed to
	// "critical" rather than panicking the process.
	if err := checkValidIdentifier(targetTable); err != nil {
		logger.Error("[Maintenance] checkTierStatus rejected invalid target table %q: %v", targetTable, err)
		tier.Status = "critical"
		tier.TimeSinceLastRun = "invalid configuration"
		return tier
	}
	var lastAgg sql.NullTime
	err := db.QueryRowContext(ctx, fmt.Sprintf("SELECT MAX(time) FROM %s", targetTable)).Scan(&lastAgg)
	if err != nil || !lastAgg.Valid {
		tier.Status = "critical"
		tier.TimeSinceLastRun = "no data"
		return tier
	}

	tier.LastAggregation = lastAgg.Time
	timeSince := time.Since(lastAgg.Time)
	tier.TimeSinceLastRun = services.FormatDuration(timeSince)

	// Calculate expected interval with buffer
	// Aggregation functions use a safety window (they don't aggregate the most recent data).
	// For example, 5min→hourly only aggregates data from NOW()-3h to NOW()-1h.
	// So MAX(time) in the target table is always at least 1-2 intervals behind NOW().
	// We account for this by using 4x and 8x multipliers instead of 2x and 4x.
	expectedDuration := time.Duration(intervalMinutes) * time.Minute
	warningThreshold := expectedDuration * 4
	criticalThreshold := expectedDuration * 8

	// Determine status based on time since last run
	if timeSince <= warningThreshold {
		tier.Status = "healthy"
	} else if timeSince <= criticalThreshold {
		tier.Status = "warning"
	} else {
		tier.Status = "critical"
	}

	// Calculate data completeness over a lag-adjusted, interval-sized window.
	//
	// The aggregation worker runs with a safety window: the most recent intervals
	// cannot have been aggregated yet, so they must NOT be counted as missing (the
	// same buffer detectGaps uses). And a fixed 24h window cannot measure a daily
	// (1440-minute) tier -- daily points are 24h apart, so a rolling 24h window holds
	// 0-1 of them. We therefore measure over max(24h, 24*interval), ending at
	// NOW()-2*interval, and compare expected slots vs the points that actually exist.
	intervalDur := time.Duration(intervalMinutes) * time.Minute
	lag := 2 * intervalDur
	if lag < 5*time.Minute {
		lag = 5 * time.Minute
	}
	window := 24 * intervalDur
	if window < 24*time.Hour {
		window = 24 * time.Hour
	}
	lagStr := fmt.Sprintf("%d minutes", int(lag.Minutes()))
	windowStr := fmt.Sprintf("%d minutes", int(window.Minutes()))

	// Number of interval slots in the (non-aligned) measurement window. No +1 here:
	// the window edges are not interval-aligned, so counting whole slots matches the
	// midnight/hour-anchored points that actually land inside it.
	expectedCount := int((window - lag) / intervalDur)
	var actualCount int
	// #nosec G201 -- targetTable validated via checkValidIdentifier above; interval strings are integer-derived
	_ = db.QueryRowContext(ctx, fmt.Sprintf(`
		SELECT COUNT(DISTINCT time)
		FROM %s
		WHERE time >= NOW() - INTERVAL '%s' AND time <= NOW() - INTERVAL '%s'
	`, targetTable, windowStr, lagStr)).Scan(&actualCount)

	if expectedCount > 0 {
		tier.DataCompleteness = float64(actualCount) / float64(expectedCount) * 100
		if tier.DataCompleteness > 100 {
			tier.DataCompleteness = 100
		}
		tier.MissingDataPoints = expectedCount - actualCount
		if tier.MissingDataPoints < 0 {
			tier.MissingDataPoints = 0
		}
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

		// Site Gateway Latency
		{"site_gateway_latency_1min", "1 minute", 1 * time.Minute},
		{"site_gateway_latency_5min", "5 minutes", 5 * time.Minute},
		{"site_gateway_latency_hourly", "1 hour", 1 * time.Hour},
		{"site_gateway_latency_daily", "1 day", 24 * time.Hour},

		// OpenVPN traffic metrics
		{"openvpn_traffic_metrics_1min", "1 minute", 1 * time.Minute},
		{"openvpn_traffic_metrics_5min", "5 minutes", 5 * time.Minute},
		{"openvpn_traffic_metrics_hourly", "1 hour", 1 * time.Hour},
		{"openvpn_traffic_metrics_daily", "1 day", 24 * time.Hour},

		// IPSec traffic metrics
		{"ipsec_traffic_metrics_1min", "1 minute", 1 * time.Minute},
		{"ipsec_traffic_metrics_5min", "5 minutes", 5 * time.Minute},
		{"ipsec_traffic_metrics_hourly", "1 hour", 1 * time.Hour},
		{"ipsec_traffic_metrics_daily", "1 day", 24 * time.Hour},
	}

	// Use parallel execution with goroutines for better performance
	// This reduces response time from ~6s to <1s by running all table analyses concurrently
	type tableResult struct {
		index int
		info  TableCompletenessInfo
	}

	resultChan := make(chan tableResult, len(tables))
	var wg sync.WaitGroup

	// Limit concurrent goroutines to avoid overwhelming the database connection pool
	// Use a semaphore pattern with buffered channel
	maxConcurrent := 10
	semaphore := make(chan struct{}, maxConcurrent)

	for i, table := range tables {
		wg.Add(1)
		go func(idx int, t struct {
			name        string
			granularity string
			interval    time.Duration
		}) {
			defer wg.Done()

			// Acquire semaphore
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			info := g.analyzeTableCompleteness(ctx, db, t.name, t.granularity, t.interval)
			resultChan <- tableResult{index: idx, info: info}
		}(i, table)
	}

	// Close result channel when all goroutines complete
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// Collect results and maintain original order
	tableInfos := make([]TableCompletenessInfo, len(tables))
	for result := range resultChan {
		tableInfos[result.index] = result.info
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

	analysisStart := calculateAnalysisStart(firstTime, interval)
	info.ExpectedDataPoints = calculateExpectedPoints(analysisStart, interval)
	info.ActualDataPoints = getActualPoints(ctx, db, tableName, analysisStart)

	if info.ExpectedDataPoints > 0 {
		info.CompletenessPercent = float64(info.ActualDataPoints) / float64(info.ExpectedDataPoints) * 100
		// Actual can briefly exceed expected when the worker runs ahead of the
		// safety-lag boundary; never report over 100%.
		if info.CompletenessPercent > 100 {
			info.CompletenessPercent = 100
		}
	}

	info.Gaps = g.detectGaps(ctx, db, tableName, analysisStart, interval)
	info.Status = services.DetermineTableStatus(info.CompletenessPercent, len(info.Gaps))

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
	timeColumn := services.GetTimeColumnForTable(tableName)

	if err := checkValidIdentifier(tableName); err != nil {
		logger.Error("[Maintenance] getTableTimeRange rejected invalid table %q: %v", tableName, err)
		return time.Time{}, time.Time{}
	}
	if err := checkValidIdentifier(timeColumn); err != nil {
		logger.Error("[Maintenance] getTableTimeRange rejected invalid time column %q: %v", timeColumn, err)
		return time.Time{}, time.Time{}
	}
	err := db.QueryRowContext(ctx, fmt.Sprintf("SELECT MIN(%s), MAX(%s) FROM %s", timeColumn, timeColumn, tableName)).Scan(&firstTime, &lastTime)
	if err != nil || !firstTime.Valid || !lastTime.Valid {
		return time.Time{}, time.Time{}
	}
	return firstTime.Time, lastTime.Time
}

// calculateAnalysisStart determines analysis start time with interval-aware truncation
// OPTIMIZED: Reduced from 7 days to 24 hours for better query performance
func calculateAnalysisStart(firstTime time.Time, interval time.Duration) time.Time {
	analysisWindow := 24 * time.Hour
	// A fixed 24h window is too short for hourly/daily intervals (a daily interval
	// needs many days to measure). Scale the window to span ~30 intervals.
	if w := 30 * interval; w > analysisWindow {
		analysisWindow = w
	}
	analysisStart := time.Now().Add(-analysisWindow)

	// Truncate analysis start based on interval to avoid edge cases
	// where aggregated data falls outside the analysis window
	intervalMinutes := int(interval.Minutes())

	if intervalMinutes == 1440 {
		// Daily aggregation: Truncate to start of day
		analysisStart = time.Date(analysisStart.Year(), analysisStart.Month(), analysisStart.Day(), 0, 0, 0, 0, analysisStart.Location())
	} else if intervalMinutes == 60 {
		// Hourly aggregation: Truncate to start of hour
		analysisStart = time.Date(analysisStart.Year(), analysisStart.Month(), analysisStart.Day(), analysisStart.Hour(), 0, 0, 0, analysisStart.Location())
	} else if intervalMinutes >= 5 {
		// 5-minute or larger sub-hourly: Truncate to start of minute
		analysisStart = time.Date(analysisStart.Year(), analysisStart.Month(), analysisStart.Day(), analysisStart.Hour(), analysisStart.Minute(), 0, 0, analysisStart.Location())
	} else {
		// 1-minute or smaller: Truncate to start of minute
		analysisStart = time.Date(analysisStart.Year(), analysisStart.Month(), analysisStart.Day(), analysisStart.Hour(), analysisStart.Minute(), 0, 0, analysisStart.Location())
	}

	if analysisStart.Before(firstTime) {
		analysisStart = firstTime
	}

	return analysisStart
}

// calculateExpectedPoints calculates expected data points
// Counts complete intervals from startTime until the most recent completed interval
func calculateExpectedPoints(startTime time.Time, interval time.Duration) int {
	// The aggregation worker runs with a safety window, so the most recent intervals
	// cannot have been aggregated yet and must NOT be counted as expected (otherwise
	// they show up as false "missing" points). Stop counting at NOW()-2*interval,
	// mirroring the buffer used by detectGaps.
	lag := 2 * interval
	if lag < 5*time.Minute {
		lag = 5 * time.Minute
	}
	end := time.Now().Add(-lag)
	if !end.After(startTime) {
		return 0
	}
	// Number of interval boundaries in [startTime, end], inclusive of the start.
	return int(end.Sub(startTime)/interval) + 1
}

// getTimeColumnForTable moved to internal/gateway/services.GetTimeColumnForTable

// getActualPoints gets actual data point count
func getActualPoints(ctx context.Context, db *sql.DB, tableName string, startTime time.Time) int {
	var count int
	timeColumn := services.GetTimeColumnForTable(tableName)
	// #nosec G202 -- tableName and timeColumn are from validated table list in analyzeAllTables(), not user input
	err := db.QueryRowContext(ctx, fmt.Sprintf(`
		SELECT COUNT(DISTINCT %s)
		FROM %s
		WHERE %s >= $1
	`, timeColumn, tableName, timeColumn), startTime).Scan(&count)
	if err != nil {
		logger.Info("[Maintenance] Error counting data points for %s: %v", tableName, err)
	}
	return count
}

// determineTableStatus moved to internal/gateway/services.DetermineTableStatus

// detectGaps finds missing time slots in aggregation data and verifies if source data exists
// OPTIMIZED: Excludes recent data that hasn't been aggregated yet (within 2x interval buffer)
func (g *Gateway) detectGaps(ctx context.Context, db *sql.DB, tableName string, startTime time.Time, interval time.Duration) []DataGap {
	// Convert Go duration to PostgreSQL interval string
	intervalMinutes := int(interval.Minutes())
	intervalString := fmt.Sprintf("%d minutes", intervalMinutes)

	// Buffer time: Don't flag gaps for data that's too recent to be aggregated
	// Use 2x interval as buffer to account for worker run timing
	bufferMinutes := intervalMinutes * 2
	if bufferMinutes < 5 {
		bufferMinutes = 5 // Minimum 5 minute buffer
	}
	bufferString := fmt.Sprintf("%d minutes", bufferMinutes)

	// Determine source table and time columns
	sourceTable := services.GetSourceTableForTarget(tableName)
	targetTimeColumn := services.GetTimeColumnForTable(tableName)
	sourceTimeColumn := services.GetTimeColumnForTable(sourceTable)

	// SOURCE-DATA-AWARE gap detection
	// Only find gaps where source data exists but aggregation is missing
	var query string

	if sourceTable == "" {
		// No source table mapping - fallback to old behavior
		query = fmt.Sprintf(`
			WITH expected_times AS (
				SELECT generate_series(
					date_trunc('minute', $1::timestamptz),
					date_trunc('minute', NOW() - INTERVAL '%s'),
					INTERVAL '%s'
				) AS expected_time
			),
			actual_times AS (
				SELECT DISTINCT date_trunc('minute', %s) AS actual_time
				FROM %s
				WHERE %s >= $1::timestamptz
			)
			SELECT et.expected_time
			FROM expected_times et
			LEFT JOIN actual_times at ON et.expected_time = at.actual_time
			WHERE at.actual_time IS NULL
			ORDER BY et.expected_time
			LIMIT 100
		`, bufferString, intervalString, targetTimeColumn, tableName, targetTimeColumn)
	} else {
		// Source-aware gap detection: Only gaps where source data exists
		// OPTIMIZED: Use buffer time and limit results for performance

		// Generate expected times from SOURCE data, rounded to target interval
		var roundingExpression string

		if intervalMinutes == 1 {
			// 1-minute aggregation: Round to minute
			roundingExpression = fmt.Sprintf("date_trunc('minute', %s)", sourceTimeColumn)
		} else if intervalMinutes < 60 {
			// Sub-hourly aggregation (5min, 15min, etc.): Round to interval within hour
			roundingExpression = fmt.Sprintf(`date_trunc('hour', %s) + (EXTRACT(minute FROM %s)::integer / %d) * INTERVAL '%d minutes'`,
				sourceTimeColumn, sourceTimeColumn, intervalMinutes, intervalMinutes)
		} else if intervalMinutes == 60 {
			// Hourly aggregation: Round to hour
			roundingExpression = fmt.Sprintf("date_trunc('hour', %s)", sourceTimeColumn)
		} else if intervalMinutes == 1440 {
			// Daily aggregation: Round to day
			roundingExpression = fmt.Sprintf("date_trunc('day', %s)", sourceTimeColumn)
		} else {
			// Default: Round to hour
			roundingExpression = fmt.Sprintf("date_trunc('hour', %s)", sourceTimeColumn)
		}

		// OPTIMIZED: Exclude recent data within buffer time (not yet aggregated)
		query = fmt.Sprintf(`
			WITH expected_from_source AS (
				SELECT DISTINCT %s AS expected_time
				FROM %s
				WHERE %s >= $1::timestamptz
				  AND %s < NOW() - INTERVAL '%s'
			),
			actual_times AS (
				SELECT DISTINCT %s AS actual_time
				FROM %s
				WHERE %s >= $1::timestamptz
			)
			SELECT efs.expected_time
			FROM expected_from_source efs
			LEFT JOIN actual_times at ON efs.expected_time = at.actual_time
			WHERE at.actual_time IS NULL
			ORDER BY efs.expected_time
			LIMIT 100
		`, roundingExpression, sourceTable, sourceTimeColumn,
			sourceTimeColumn, bufferString,
			targetTimeColumn, tableName, targetTimeColumn)
	}

	rows, err := db.QueryContext(ctx, query, startTime)

	if err != nil {
		logger.Info("[Maintenance] Error detecting gaps in %s: %v", tableName, err)
		return []DataGap{}
	}
	defer rows.Close()

	var gaps []DataGap
	for rows.Next() {
		var gap DataGap
		var missingTime time.Time
		if err := rows.Scan(&missingTime); err != nil {
			continue
		}

		// Each gap is a single missing time point
		gap.StartTime = missingTime
		gap.EndTime = missingTime.Add(interval)
		gap.Duration = services.FormatDuration(interval)
		gap.MissingPoints = 1

		// OPTIMIZED: Skip extra countSourceDataInGap queries
		// Source-aware detection already guarantees source data exists
		if sourceTable != "" {
			gap.HasSourceData = true
			gap.IsBackfillable = true
			gap.GapReason = "pending_aggregation"
		} else {
			// Time-based detection fallback (no source table mapping)
			gap.GapReason = "unknown"
			gap.HasSourceData = false
			gap.IsBackfillable = false
		}

		gaps = append(gaps, gap)
	}

	return gaps
}

// countSourceDataInGap counts the number of data points in source table within gap time range
func (g *Gateway) countSourceDataInGap(ctx context.Context, db *sql.DB, sourceTable string, startTime, endTime time.Time) int {
	var count int

	// Try with 'time' column first (most tables)
	// Use >= start and < end (standard interval pattern: [start, end))
	// #nosec G201 -- sourceTable comes from getSourceTableForTarget() validated mapping, not user input
	query := fmt.Sprintf(`
		SELECT COUNT(*)
		FROM %s
		WHERE time >= $1 AND time < $2
	`, sourceTable)

	err := db.QueryRowContext(ctx, query, startTime, endTime).Scan(&count)
	if err != nil {
		// If 'time' column doesn't exist, try 'timestamp' column (server_metrics tables)
		// #nosec G201 -- sourceTable comes from getSourceTableForTarget() validated mapping, not user input
		query = fmt.Sprintf(`
			SELECT COUNT(*)
			FROM %s
			WHERE timestamp >= $1 AND timestamp < $2
		`, sourceTable)

		err = db.QueryRowContext(ctx, query, startTime, endTime).Scan(&count)
		if err != nil {
			logger.Info("[Maintenance] Error counting source data in %s: %v", sourceTable, err)
			return 0
		}
	}

	return count
}

// getSourceTableForTarget / formatDuration moved to internal/gateway/services
// (maintenance_table_service.go).

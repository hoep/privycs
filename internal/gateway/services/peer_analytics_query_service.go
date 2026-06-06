package services

import (
	"fmt"
	"time"
)

// Peer-traffic analytics query helpers extracted from cmd/gateway's
// peer_analytics_api.go. Pure functions (stdlib only) that map a request
// "timeRange" onto the adaptive aggregation table / start time, and build the
// shared WHERE-clause fragment used by the several adaptive metric queries.
// No DB access happens here -- callers feed the returned table name / fragment
// / args into their own sql queries.

// CalculateStartTime returns the lower time bound for a timeRange bucket,
// relative to time.Now(). Unknown ranges fall back to the last hour.
func CalculateStartTime(timeRange string) time.Time {
	now := time.Now()
	switch timeRange {
	case "1h":
		return now.Add(-1 * time.Hour)
	case "1d":
		return now.Add(-24 * time.Hour)
	case "1w":
		return now.Add(-7 * 24 * time.Hour)
	case "1m":
		return now.Add(-30 * 24 * time.Hour)
	case "1y":
		return now.Add(-365 * 24 * time.Hour)
	default:
		return now.Add(-1 * time.Hour)
	}
}

// SelectAdaptiveTable picks the pre-aggregated peer_traffic_metrics table that
// best fits the timeRange: minute aggregates for an hour, hourly for day/week,
// daily for month/year. Unknown ranges fall back to the minute table.
func SelectAdaptiveTable(timeRange string) string {
	switch timeRange {
	case "1h":
		return "peer_traffic_metrics_1min" // 1-minute aggregates for 1 hour
	case "1d":
		return "peer_traffic_metrics_hourly" // Hourly aggregation for 1 day
	case "1w":
		return "peer_traffic_metrics_hourly" // Hourly aggregation for 1 week
	case "1m":
		return "peer_traffic_metrics_daily" // Daily aggregation for 1 month
	case "1y":
		return "peer_traffic_metrics_daily" // Daily aggregation for 1 year
	default:
		return "peer_traffic_metrics_1min"
	}
}

// BuildPtmFilter builds the optional " AND ptm.agent_id = $N AND
// ptm.interface_name = $M" fragment plus the matching args, starting placeholder
// numbering at baseArgIdx. An empty agentID / interfaceName is omitted (no
// fragment, no arg) so the placeholder sequence stays gap-free. The "ptm" alias
// matches the queries in peer_analytics_api.go.
func BuildPtmFilter(agentID, interfaceName string, baseArgIdx int) (string, []interface{}) {
	var fragment string
	var args []interface{}
	idx := baseArgIdx
	if agentID != "" {
		fragment += fmt.Sprintf(" AND ptm.agent_id = $%d", idx)
		args = append(args, agentID)
		idx++
	}
	if interfaceName != "" {
		fragment += fmt.Sprintf(" AND ptm.interface_name = $%d", idx)
		args = append(args, interfaceName)
		idx++
	}
	return fragment, args
}

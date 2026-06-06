package services

import "time"

// LatencyHistoryWindow is the resolved query window and the adaptive source
// table/time-column for a site-gateway latency history request.
type LatencyHistoryWindow struct {
	Start      time.Time
	End        time.Time
	Table      string
	TimeColumn string
}

// SiteGatewayLatencyService holds latency-query orchestration. The history
// window resolution is pure (no dependencies); the service type exists so the
// logic is reachable and unit-testable, and so the DB-backed query/aggregation
// can move here later.
type SiteGatewayLatencyService struct{}

// NewSiteGatewayLatencyService constructs the service.
func NewSiteGatewayLatencyService() *SiteGatewayLatencyService {
	return &SiteGatewayLatencyService{}
}

// ResolveHistoryWindow maps a time_range token to a [start,end] window and the
// adaptive source table + time column, then applies an optional explicit
// from/to RFC3339 override. An empty time_range defaults to "1d". Bad input
// yields a *ValidationError carrying the handler's exact message:
//   - unknown time_range          -> "Invalid time_range (use: 1h, 6h, 1d, 1w, 1m, 1y)"
//   - unparseable from            -> "Invalid 'from' timestamp format (use RFC3339)"
//   - unparseable to              -> "Invalid 'to' timestamp format (use RFC3339)"
//   - to before from              -> "'to' timestamp must be after 'from' timestamp"
//
// The from/to override is only applied when BOTH are non-empty (matching the
// prior handler behaviour).
func (s *SiteGatewayLatencyService) ResolveHistoryWindow(timeRange, fromStr, toStr string, now time.Time) (LatencyHistoryWindow, error) {
	if timeRange == "" {
		timeRange = "1d"
	}

	end := now
	var start time.Time
	var table, timeColumn string

	switch timeRange {
	case "1h":
		start = end.Add(-1 * time.Hour)
		table = "site_gateway_latency" // Raw data for 1 hour
		timeColumn = "timestamp"
	case "6h":
		start = end.Add(-6 * time.Hour)
		table = "site_gateway_latency_5min" // 5-minute aggregates for 6 hours
		timeColumn = "time"
	case "1d":
		start = end.Add(-24 * time.Hour)
		table = "site_gateway_latency_5min" // 5-minute aggregates for 1 day
		timeColumn = "time"
	case "1w":
		start = end.Add(-7 * 24 * time.Hour)
		table = "site_gateway_latency_hourly" // Hourly aggregates for 1 week
		timeColumn = "time"
	case "1m":
		start = end.Add(-30 * 24 * time.Hour)
		table = "site_gateway_latency_daily" // Daily aggregates for 1 month
		timeColumn = "time"
	case "1y":
		start = end.Add(-365 * 24 * time.Hour)
		table = "site_gateway_latency_daily" // Daily aggregates for 1 year
		timeColumn = "time"
	default:
		return LatencyHistoryWindow{}, &ValidationError{Msg: "Invalid time_range (use: 1h, 6h, 1d, 1w, 1m, 1y)"}
	}

	// Allow override with explicit from/to parameters (both required).
	if fromStr != "" && toStr != "" {
		var err error
		start, err = time.Parse(time.RFC3339, fromStr)
		if err != nil {
			return LatencyHistoryWindow{}, &ValidationError{Msg: "Invalid 'from' timestamp format (use RFC3339)"}
		}

		end, err = time.Parse(time.RFC3339, toStr)
		if err != nil {
			return LatencyHistoryWindow{}, &ValidationError{Msg: "Invalid 'to' timestamp format (use RFC3339)"}
		}

		if end.Before(start) {
			return LatencyHistoryWindow{}, &ValidationError{Msg: "'to' timestamp must be after 'from' timestamp"}
		}
	}

	return LatencyHistoryWindow{Start: start, End: end, Table: table, TimeColumn: timeColumn}, nil
}

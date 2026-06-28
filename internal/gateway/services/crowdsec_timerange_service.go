package services

import "time"

// CrowdSec time-range parsing, extracted from cmd/gateway's
// crowdsec_api_helpers.go. Pure time arithmetic (the reference "to" time is
// passed in, never time.Now()). The HTTP query parser that calls these stays
// in cmd/gateway.

// ParsePredefinedRange converts a predefined range label (1h/1d/1W/1M/1Y) to a
// (from, interval) pair relative to to. Unknown labels default to 24h / "1d".
func ParsePredefinedRange(rangeParam string, to time.Time) (time.Time, string) {
	switch rangeParam {
	case "1h":
		return to.Add(-1 * time.Hour), "1h"
	case "1d":
		return to.Add(-24 * time.Hour), "1d"
	case "1W":
		return to.Add(-7 * 24 * time.Hour), "1W"
	case "1M":
		return to.Add(-30 * 24 * time.Hour), "1M"
	case "1Y":
		return to.Add(-365 * 24 * time.Hour), "1Y"
	default:
		return to.Add(-24 * time.Hour), "1d"
	}
}

// ParseCustomRange parses a custom from timestamp (RFC3339), defaulting to
// to-24h, and always returns interval "1d".
//
// NOTE (behaviour preserved verbatim from the original): toStr is parsed into a
// local variable that is never returned, so it has no effect on the result; an
// unparseable fromStr falls back to to-24h. This is pinned, not "fixed".
func ParseCustomRange(fromStr, toStr string, to time.Time) (time.Time, string) {
	from := to.Add(-24 * time.Hour)
	interval := "1d"

	if fromStr != "" {
		if t, err := time.Parse(time.RFC3339, fromStr); err == nil {
			from = t
		}
	}
	if toStr != "" {
		// NOTE: toStr is parsed but the result is intentionally discarded
		// (see function doc) - this no-op behaviour is pinned, not "fixed".
		_, _ = time.Parse(time.RFC3339, toStr)
	}

	return from, interval
}

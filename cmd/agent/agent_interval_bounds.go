package main

import (
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// agentIntervalOrDefault parses an interval pushed by the gateway. Empty,
// malformed or out-of-range values (including zero and negative durations,
// which panic time.NewTicker / Ticker.Reset) fall back to def. The ranges match
// the gateway's validation (internal/gateway/services.AgentIntervalBounds);
// this is the agent's own guard for rows stored before that validation.
func agentIntervalOrDefault(field, raw string, def, minD, maxD time.Duration) time.Duration {
	if raw == "" {
		return def
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		logger.Warning("Invalid %s from Gateway: %q, using default %v", field, raw, def)
		return def
	}
	if d < minD || d > maxD {
		logger.Warning("%s from Gateway %v is outside %v-%v, using default %v", field, d, minD, maxD, def)
		return def
	}
	return d
}

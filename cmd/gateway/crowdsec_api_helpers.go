package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// HELPER FUNCTIONS FOR CROWDSEC API
// ============================================================================
// This file contains reusable helper functions for CrowdSec API handlers

// timeRangeConfig holds parsed time range configuration
type timeRangeConfig struct {
	from     time.Time
	to       time.Time
	interval string
}

// parseTimeRangeFromQuery extracts and parses time range parameters from HTTP request
func parseTimeRangeFromQuery(r *http.Request) timeRangeConfig {
	rangeParam := r.URL.Query().Get("range")
	fromStr := r.URL.Query().Get("from")
	toStr := r.URL.Query().Get("to")

	to := time.Now()
	var from time.Time
	var interval string

	if rangeParam != "" {
		from, interval = services.ParsePredefinedRange(rangeParam, to)
	} else {
		from, interval = services.ParseCustomRange(fromStr, toStr, to)
	}

	return timeRangeConfig{
		from:     from,
		to:       to,
		interval: interval,
	}
}

// parsePredefinedRange / parseCustomRange moved to internal/gateway/services
// (crowdsec_timerange_service.go).

// banDurationConfig holds calculated duration and expiration for a ban
type banDurationConfig struct {
	duration  *time.Duration
	expiresAt *time.Time
}

// calculateBanDuration parses duration string and calculates expiration time
func calculateBanDuration(durationStr string) (*banDurationConfig, error) {
	// Check if permanent ban (duration = "0")
	if durationStr == "0" {
		logger.Info("Permanent ban requested")
		return &banDurationConfig{
			duration:  nil,
			expiresAt: nil,
		}, nil
	}

	// Parse temporary ban duration
	d, err := time.ParseDuration(durationStr)
	if err != nil {
		return nil, fmt.Errorf("invalid duration format: %w", err)
	}

	exp := time.Now().Add(d)
	logger.Info("Temporary ban with duration %s (expires at %s)", d.String(), exp.Format(time.RFC3339))

	return &banDurationConfig{
		duration:  &d,
		expiresAt: &exp,
	}, nil
}

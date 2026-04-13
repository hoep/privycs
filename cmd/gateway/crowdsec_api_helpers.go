package main

import (
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
	"net/http"
	"time"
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
		from, interval = parsePredefinedRange(rangeParam, to)
	} else {
		from, interval = parseCustomRange(fromStr, toStr, to)
	}

	return timeRangeConfig{
		from:     from,
		to:       to,
		interval: interval,
	}
}

// parsePredefinedRange converts predefined range strings to time values
func parsePredefinedRange(rangeParam string, to time.Time) (time.Time, string) {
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

// parseCustomRange parses custom from/to timestamps or defaults to 24h
func parseCustomRange(fromStr, toStr string, to time.Time) (time.Time, string) {
	from := to.Add(-24 * time.Hour)
	interval := "1d"

	if fromStr != "" {
		if t, err := time.Parse(time.RFC3339, fromStr); err == nil {
			from = t
		}
	}
	if toStr != "" {
		if t, err := time.Parse(time.RFC3339, toStr); err == nil {
			to = t
		}
	}

	return from, interval
}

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

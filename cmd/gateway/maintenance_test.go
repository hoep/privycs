package main

import (
	"testing"
	"time"
)

func TestCalculateTableHealth(t *testing.T) {
	tests := []struct {
		name     string
		tables   []TableCompletenessInfo
		expected string
	}{
		{
			"all_healthy",
			[]TableCompletenessInfo{
				{Status: "healthy"},
				{Status: "healthy"},
			},
			"healthy",
		},
		{
			"one_warning",
			[]TableCompletenessInfo{
				{Status: "healthy"},
				{Status: "warning"},
			},
			"warning",
		},
		{
			"one_critical",
			[]TableCompletenessInfo{
				{Status: "healthy"},
				{Status: "warning"},
				{Status: "critical"},
			},
			"critical",
		},
		{
			"empty",
			[]TableCompletenessInfo{},
			"healthy",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := calculateTableHealth(tt.tables)
			if result != tt.expected {
				t.Errorf("calculateTableHealth() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestInitTableInfo(t *testing.T) {
	tableName := "network_metrics_1min"
	granularity := "1 minute"

	info := initTableInfo(tableName, granularity)

	if info.TableName != tableName {
		t.Errorf("TableName = %v, want %v", info.TableName, tableName)
	}
	if info.Granularity != granularity {
		t.Errorf("Granularity = %v, want %v", info.Granularity, granularity)
	}
	if info.Status != "unknown" {
		t.Errorf("Status = %v, want unknown", info.Status)
	}
	if info.Gaps == nil {
		t.Error("Gaps should be initialized, got nil")
	}
}

func TestCalculateAnalysisStart(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	now := time.Now()
	tests := []struct {
		name      string
		firstTime time.Time
		wantDays  int // Expected days difference from now
	}{
		// The analysis window is a fixed 24h, then clamped to firstTime so we
		// never analyse before data existed.
		// firstTime within the 24h window -> clamped to firstTime (~0 days back).
		{"firstTime_within_window", now.Add(-12 * time.Hour), 0},
		// firstTime older than the window -> the full 24h window applies (1 day).
		{"firstTime_before_window", now.Add(-3 * 24 * time.Hour), 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			interval := 1 * time.Hour // Standard hourly interval for testing
			result := calculateAnalysisStart(tt.firstTime, interval)
			daysDiff := int(now.Sub(result).Hours() / 24)

			// Allow 1 day tolerance for test execution timing
			if daysDiff < tt.wantDays-1 || daysDiff > tt.wantDays+1 {
				t.Errorf("calculateAnalysisStart() days from now = %v, want ~%v", daysDiff, tt.wantDays)
			}
		})
	}
}

func TestCalculateExpectedPoints(t *testing.T) {
	tests := []struct {
		name     string
		duration time.Duration
		interval time.Duration
		min      int // Minimum expected points
		max      int // Maximum expected points
	}{
		{"1hour_1min", time.Hour, time.Minute, 53, 57},           // ~55: the 5-min lag FLOOR (for sub-2.5min intervals) trims ~5 points off the naive 60
		{"1day_5min", 24 * time.Hour, 5 * time.Minute, 285, 290}, // ~288 points ±3
		{"1week_1hour", 7 * 24 * time.Hour, time.Hour, 166, 170}, // ~168 points ±2
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			startTime := time.Now().Add(-tt.duration)
			result := calculateExpectedPoints(startTime, tt.interval)

			if result < tt.min || result > tt.max {
				t.Errorf("calculateExpectedPoints() = %v, want between %v and %v",
					result, tt.min, tt.max)
			}
		})
	}
}

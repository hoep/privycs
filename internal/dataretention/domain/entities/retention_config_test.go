// Package entities contains domain entity tests.
//
// COMPLIANCE: CLAUDE.md - 80%+ Test Coverage Required
package entities

import (
	"testing"
	"time"
)

// TestNewRetentionConfig tests creation with validation.
func TestNewRetentionConfig(t *testing.T) {
	tests := []struct {
		name        string
		preset      Preset
		updatedBy   string
		expectError bool
	}{
		{"valid_balanced", PresetBalanced, "admin", false},
		{"valid_minimal", PresetMinimalStorage, "admin", false},
		{"valid_compliance", PresetCompliance365, "admin", false},
		{"invalid_empty_user", PresetBalanced, "", true},
		{"invalid_preset", Preset("invalid"), "admin", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config, err := NewRetentionConfig(tt.preset, tt.updatedBy)

			if tt.expectError {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if config.Preset != tt.preset {
				t.Errorf("preset mismatch: got %v, want %v", config.Preset, tt.preset)
			}

			if config.UpdatedBy != tt.updatedBy {
				t.Errorf("updatedBy mismatch: got %v, want %v", config.UpdatedBy, tt.updatedBy)
			}

			if !config.Enabled {
				t.Error("expected config to be enabled")
			}
		})
	}
}

// TestApplyPreset tests preset application.
func TestApplyPreset(t *testing.T) {
	config := &RetentionConfig{}

	tests := []struct {
		preset                 Preset
		expectedRawHours       int
		expectedOneMinDays     int
		expectedFiveMinDays    int
		expectedHourlyDays     int
		expectedDailyDays      int
		expectedAgentLogsDays  int
		expectedSizeMB         int
		expectedSavingsPercent float64
	}{
		{PresetMinimalStorage, 6, 3, 7, 30, 365, 7, 150, 99.0},
		{PresetBalanced, 6, 7, 30, 90, 730, 14, 280, 98.3},
		{PresetCompliance365, 24, 7, 30, 365, 730, 30, 350, 97.8},
		{PresetExtended730, 24, 14, 90, 730, 1825, 30, 450, 97.2},
	}

	for _, tt := range tests {
		t.Run(string(tt.preset), func(t *testing.T) {
			err := config.ApplyPreset(tt.preset)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if config.RawRetentionHours != tt.expectedRawHours {
				t.Errorf("raw hours: got %d, want %d", config.RawRetentionHours, tt.expectedRawHours)
			}

			if config.OneMinRetentionDays != tt.expectedOneMinDays {
				t.Errorf("1min days: got %d, want %d", config.OneMinRetentionDays, tt.expectedOneMinDays)
			}

			if config.FiveMinRetentionDays != tt.expectedFiveMinDays {
				t.Errorf("5min days: got %d, want %d", config.FiveMinRetentionDays, tt.expectedFiveMinDays)
			}

			if config.HourlyRetentionDays != tt.expectedHourlyDays {
				t.Errorf("hourly days: got %d, want %d", config.HourlyRetentionDays, tt.expectedHourlyDays)
			}

			if config.DailyRetentionDays != tt.expectedDailyDays {
				t.Errorf("daily days: got %d, want %d", config.DailyRetentionDays, tt.expectedDailyDays)
			}

			if got := PresetAgentLogsDays(tt.preset); got != tt.expectedAgentLogsDays {
				t.Errorf("agent logs days: got %d, want %d", got, tt.expectedAgentLogsDays)
			}

			if config.EstimatedSizeMB != tt.expectedSizeMB {
				t.Errorf("size: got %d, want %d", config.EstimatedSizeMB, tt.expectedSizeMB)
			}

			if config.EstimatedSavingsPercent != tt.expectedSavingsPercent {
				t.Errorf("savings: got %.1f, want %.1f", config.EstimatedSavingsPercent, tt.expectedSavingsPercent)
			}
		})
	}
}

// TestValidate tests validation rules.
func TestValidate(t *testing.T) {
	tests := []struct {
		name        string
		config      *RetentionConfig
		expectError bool
	}{
		{
			"valid_config",
			&RetentionConfig{
				RawRetentionHours:          6,
				OneMinRetentionDays:        7,
				FiveMinRetentionDays:       30,
				HourlyRetentionDays:        365,
				NonAggregatedRetentionDays: 90,
				UpdatedBy:                  "admin",
			},
			false,
		},
		{
			"invalid_raw_too_low",
			&RetentionConfig{
				RawRetentionHours:          5,
				OneMinRetentionDays:        7,
				FiveMinRetentionDays:       30,
				HourlyRetentionDays:        365,
				NonAggregatedRetentionDays: 90,
				UpdatedBy:                  "admin",
			},
			true,
		},
		{
			"invalid_raw_too_high",
			&RetentionConfig{
				RawRetentionHours:          49,
				OneMinRetentionDays:        7,
				FiveMinRetentionDays:       30,
				HourlyRetentionDays:        365,
				NonAggregatedRetentionDays: 90,
				UpdatedBy:                  "admin",
			},
			true,
		},
		{
			"invalid_empty_user",
			&RetentionConfig{
				RawRetentionHours:          6,
				OneMinRetentionDays:        7,
				FiveMinRetentionDays:       30,
				HourlyRetentionDays:        365,
				NonAggregatedRetentionDays: 90,
				UpdatedBy:                  "",
			},
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()

			if tt.expectError {
				if err == nil {
					t.Error("expected validation error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected validation error: %v", err)
				}
			}
		})
	}
}

// TestGetRetentionDuration tests duration calculation.
func TestGetRetentionDuration(t *testing.T) {
	config := &RetentionConfig{
		RawRetentionHours:    6,
		OneMinRetentionDays:  7,
		FiveMinRetentionDays: 30,
		HourlyRetentionDays:  365,
	}

	tests := []struct {
		tier     string
		expected time.Duration
	}{
		{"raw", 6 * time.Hour},
		{"1min", 7 * 24 * time.Hour},
		{"5min", 30 * 24 * time.Hour},
		{"hourly", 365 * 24 * time.Hour},
		{"invalid", 0},
	}

	for _, tt := range tests {
		t.Run(tt.tier, func(t *testing.T) {
			duration := config.GetRetentionDuration(tt.tier)
			if duration != tt.expected {
				t.Errorf("got %v, want %v", duration, tt.expected)
			}
		})
	}
}

// TestCalculateStorageReduction tests storage calculation.
func TestCalculateStorageReduction(t *testing.T) {
	config := &RetentionConfig{
		EstimatedSizeMB: 280,
	}

	currentSizeMB := 16000

	targetMB, savedMB, savingsPercent := config.CalculateStorageReduction(currentSizeMB)

	if targetMB != 280 {
		t.Errorf("targetMB: got %d, want 280", targetMB)
	}

	if savedMB != 15720 {
		t.Errorf("savedMB: got %d, want 15720", savedMB)
	}

	expectedPercent := 98.25
	if savingsPercent < expectedPercent-0.1 || savingsPercent > expectedPercent+0.1 {
		t.Errorf("savingsPercent: got %.2f, want %.2f", savingsPercent, expectedPercent)
	}
}

// TestUpdate tests audit trail update.
func TestUpdate(t *testing.T) {
	config := &RetentionConfig{
		RawRetentionHours:          6,
		OneMinRetentionDays:        7,
		FiveMinRetentionDays:       30,
		HourlyRetentionDays:        365,
		NonAggregatedRetentionDays: 90,
		UpdatedBy:                  "admin",
	}

	err := config.Update("user2", "Testing update")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if config.UpdatedBy != "user2" {
		t.Errorf("updatedBy: got %s, want user2", config.UpdatedBy)
	}

	if config.ChangeReason != "Testing update" {
		t.Errorf("changeReason: got %s, want 'Testing update'", config.ChangeReason)
	}
}

// TestEnableDisable tests enable/disable functionality.
func TestEnableDisable(t *testing.T) {
	config, _ := NewRetentionConfig(PresetBalanced, "admin")

	// Test disable
	err := config.Disable("admin", "Testing disable")
	if err != nil {
		t.Errorf("disable error: %v", err)
	}

	if config.Enabled {
		t.Error("expected config to be disabled")
	}

	// Test enable
	err = config.Enable("admin", "Testing enable")
	if err != nil {
		t.Errorf("enable error: %v", err)
	}

	if !config.Enabled {
		t.Error("expected config to be enabled")
	}
}

// TestPresetAgentLogsDays_CustomHasNone: custom defines no agent log period,
// so applying it must not touch the agent_logs policy.
func TestPresetAgentLogsDays_CustomHasNone(t *testing.T) {
	if got := PresetAgentLogsDays(PresetCustom); got != 0 {
		t.Fatalf("custom: got %d, want 0", got)
	}
}

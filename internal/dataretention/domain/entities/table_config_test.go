// Package entities contains domain entity tests.
package entities

import (
	"testing"
	"time"
)

// TestNewTableConfig tests table configuration creation.
func TestNewTableConfig(t *testing.T) {
	tests := []struct {
		name           string
		tableName      TableName
		collectionFreq int
		expectError    bool
	}{
		{"valid_high_freq", TablePeerTraffic, 258, false},
		{"valid_low_freq", TableSystemMetrics, 15, false},
		{"invalid_table", TableName("invalid"), 100, true},
		{"invalid_negative_freq", TablePeerTraffic, -1, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config, err := NewTableConfig(tt.tableName, tt.collectionFreq)

			if tt.expectError {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}

			if config.TableName != tt.tableName {
				t.Errorf("tableName: got %v, want %v", config.TableName, tt.tableName)
			}

			if config.CollectionFrequencyPerMin != tt.collectionFreq {
				t.Errorf("freq: got %d, want %d", config.CollectionFrequencyPerMin, tt.collectionFreq)
			}

			if !config.Enabled {
				t.Error("expected config to be enabled")
			}
		})
	}
}

// TestApplyIntelligentDefaults tests intelligent default setting.
func TestApplyIntelligentDefaults(t *testing.T) {
	tests := []struct {
		freq             int
		expectedRawHours int
	}{
		{258, 6}, // High-frequency
		{50, 12}, // Medium-frequency
		{15, 24}, // Low-frequency
	}

	for _, tt := range tests {
		config := &TableConfig{
			CollectionFrequencyPerMin: tt.freq,
		}

		config.ApplyIntelligentDefaults()

		if config.RawRetentionHours == nil {
			t.Error("expected raw retention hours to be set")
			continue
		}

		if *config.RawRetentionHours != tt.expectedRawHours {
			t.Errorf("freq %d: got %d hours, want %d", tt.freq, *config.RawRetentionHours, tt.expectedRawHours)
		}
	}
}

// TestGetEffectiveRetention tests effective retention calculation.
func TestGetEffectiveRetention(t *testing.T) {
	globalConfig := &RetentionConfig{
		RawRetentionHours:    6,
		OneMinRetentionDays:  7,
		FiveMinRetentionDays: 30,
		HourlyRetentionDays:  365,
	}

	// Table config with override
	rawOverride := 12
	tableConfig := &TableConfig{
		RawRetentionHours: &rawOverride,
	}

	// Test override
	duration := tableConfig.GetEffectiveRetention("raw", globalConfig)
	expectedDuration := time.Duration(12) * time.Hour
	if duration != expectedDuration {
		t.Errorf("override: got %v, want %v", duration, expectedDuration)
	}

	// Test fallback to global
	duration = tableConfig.GetEffectiveRetention("1min", globalConfig)
	expectedDuration = time.Duration(7) * 24 * time.Hour
	if duration != expectedDuration {
		t.Errorf("fallback: got %v, want %v", duration, expectedDuration)
	}
}

// TestSetOverride tests setting retention overrides.
func TestSetOverride(t *testing.T) {
	config := &TableConfig{}

	tests := []struct {
		tier        string
		value       int
		expectError bool
	}{
		{"raw", 12, false},
		{"raw", 5, true},  // Too low
		{"raw", 49, true}, // Too high
		{"1min", 7, false},
		{"5min", 30, false},
		{"hourly", 365, false},
		{"invalid", 10, true},
	}

	for _, tt := range tests {
		err := config.SetOverride(tt.tier, tt.value)

		if tt.expectError {
			if err == nil {
				t.Errorf("%s/%d: expected error, got nil", tt.tier, tt.value)
			}
		} else {
			if err != nil {
				t.Errorf("%s/%d: unexpected error: %v", tt.tier, tt.value, err)
			}
		}
	}
}

// TestClearOverride tests clearing overrides.
func TestClearOverride(t *testing.T) {
	rawOverride := 12
	config := &TableConfig{
		RawRetentionHours: &rawOverride,
	}

	if !config.HasOverride("raw") {
		t.Error("expected override to exist")
	}

	config.ClearOverride("raw")

	if config.HasOverride("raw") {
		t.Error("expected override to be cleared")
	}

	// Test clear all
	raw := 12
	oneMin := 10
	config.RawRetentionHours = &raw
	config.OneMinRetentionDays = &oneMin

	config.ClearOverride("all")

	if config.HasOverride("raw") || config.HasOverride("1min") {
		t.Error("expected all overrides to be cleared")
	}
}

// TestFrequencyCategories tests frequency classification.
func TestFrequencyCategories(t *testing.T) {
	tests := []struct {
		freq     int
		isHigh   bool
		isMedium bool
		isLow    bool
	}{
		{258, true, false, false},
		{50, false, true, false},
		{15, false, false, true},
		{100, false, true, false},
		{20, false, true, false},
	}

	for _, tt := range tests {
		config := &TableConfig{
			CollectionFrequencyPerMin: tt.freq,
		}

		if config.IsHighFrequency() != tt.isHigh {
			t.Errorf("freq %d: IsHighFrequency() = %v, want %v",
				tt.freq, config.IsHighFrequency(), tt.isHigh)
		}

		if config.IsMediumFrequency() != tt.isMedium {
			t.Errorf("freq %d: IsMediumFrequency() = %v, want %v",
				tt.freq, config.IsMediumFrequency(), tt.isMedium)
		}

		if config.IsLowFrequency() != tt.isLow {
			t.Errorf("freq %d: IsLowFrequency() = %v, want %v",
				tt.freq, config.IsLowFrequency(), tt.isLow)
		}
	}
}

// TestCalculateStorageReduction tests storage savings calculation.
func TestTableConfigCalculateStorageReduction(t *testing.T) {
	config := &TableConfig{
		CurrentSizeMB:   8400,
		EstimatedSizeMB: 119,
	}

	savedMB, savingsPercent := config.CalculateStorageReduction()

	expectedSaved := 8281
	if savedMB != expectedSaved {
		t.Errorf("savedMB: got %d, want %d", savedMB, expectedSaved)
	}

	expectedPercent := 98.58
	if savingsPercent < expectedPercent-0.1 || savingsPercent > expectedPercent+0.1 {
		t.Errorf("savingsPercent: got %.2f, want %.2f", savingsPercent, expectedPercent)
	}
}

// TestGetAllTableNames tests retrieving all table names.
func TestGetAllTableNames(t *testing.T) {
	names := GetAllTableNames()

	expectedCount := 5
	if len(names) != expectedCount {
		t.Errorf("got %d table names, want %d", len(names), expectedCount)
	}

	// Verify specific tables exist
	expectedTables := []TableName{
		TablePeerTraffic,
		TableWireguardMetrics,
		TableNetworkMetrics,
		TableSystemMetrics,
		TableSecurityMetrics,
	}

	for _, expected := range expectedTables {
		found := false
		for _, name := range names {
			if name == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected table %s not found", expected)
		}
	}
}

// TestValidate tests table config validation.
func TestTableConfigValidate(t *testing.T) {
	tests := []struct {
		name        string
		config      *TableConfig
		expectError bool
	}{
		{
			"valid_config",
			&TableConfig{
				TableName:                 TablePeerTraffic,
				CollectionFrequencyPerMin: 258,
			},
			false,
		},
		{
			"invalid_table_name",
			&TableConfig{
				TableName:                 TableName("invalid"),
				CollectionFrequencyPerMin: 100,
			},
			true,
		},
		{
			"invalid_negative_freq",
			&TableConfig{
				TableName:                 TablePeerTraffic,
				CollectionFrequencyPerMin: -1,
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

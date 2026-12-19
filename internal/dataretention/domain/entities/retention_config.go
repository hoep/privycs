// Package entities contains the domain entities for data retention management.
//
// COMPLIANCE: CLAUDE.md - Clean Architecture
// - Domain entities are framework-independent
// - Business rules encapsulated in entities
// - No external dependencies in domain layer
package entities

import (
	"errors"
	"time"
)

// Preset defines predefined retention policy templates
type Preset string

const (
	PresetMinimalStorage Preset = "minimal_storage" // 7 days history, 150 MB
	PresetBalanced       Preset = "balanced"        // 30 days history, 280 MB (recommended)
	PresetCompliance365  Preset = "compliance_365"  // 1 year history, 350 MB
	PresetExtended730    Preset = "extended_730"    // 2 years history, 450 MB
	PresetCustom         Preset = "custom"          // User-defined configuration
)

// RetentionConfig represents the global data retention policy configuration.
//
// This is the core domain entity for managing data retention across all timeseries tables.
// It encapsulates business rules for retention periods and validation constraints.
//
// BUSINESS RULES:
// - Raw retention: 6-48 hours (for real-time monitoring)
// - 1-min retention: 3-14 days (for recent analysis)
// - 5-min retention: 7-90 days (for weekly trends)
// - Hourly retention: 0-730 days (for long-term analysis)
// - Non-aggregated retention: 30-2555 days (for event logs and security alerts)
//
// COMPLIANCE: GDPR/SOC2/ISO27001
// - Configurable retention periods meet data minimization requirements
// - Audit trail maintained via UpdatedBy and UpdatedAt fields
type RetentionConfig struct {
	ID                         int64     `json:"id"`
	Preset                     Preset    `json:"preset"`
	RawRetentionHours          int       `json:"raw_retention_hours"`
	OneMinRetentionDays        int       `json:"one_min_retention_days"`
	FiveMinRetentionDays       int       `json:"five_min_retention_days"`
	HourlyRetentionDays        int       `json:"hourly_retention_days"`
	DailyRetentionDays         int       `json:"daily_retention_days"`
	NonAggregatedRetentionDays int       `json:"non_aggregated_retention_days"`
	CleanupEnabled             bool      `json:"cleanup_enabled"`
	CleanupIntervalHours       int       `json:"cleanup_interval_hours"`
	DryRun                     bool      `json:"dry_run"`
	Enabled                    bool      `json:"enabled"`
	CreatedAt                  time.Time `json:"created_at"`
	UpdatedAt                  time.Time `json:"updated_at"`
	UpdatedBy                  string    `json:"updated_by"`
	ChangeReason               string    `json:"change_reason,omitempty"`
	EstimatedSizeMB            int       `json:"estimated_size_mb,omitempty"`
	EstimatedSavingsPercent    float64   `json:"estimated_savings_percent,omitempty"`
}

// NewRetentionConfig creates a new retention configuration with validation.
//
// Parameters:
//   - preset: The preset template to use
//   - updatedBy: User making the configuration change
//
// Returns:
//   - *RetentionConfig: Valid retention configuration
//   - error: Validation error if preset is invalid
func NewRetentionConfig(preset Preset, updatedBy string) (*RetentionConfig, error) {
	if updatedBy == "" {
		return nil, errors.New("updated_by is required")
	}

	config := &RetentionConfig{
		Preset:    preset,
		Enabled:   true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UpdatedBy: updatedBy,
	}

	// Apply preset defaults
	if err := config.ApplyPreset(preset); err != nil {
		return nil, err
	}

	// Validate configuration
	if err := config.Validate(); err != nil {
		return nil, err
	}

	return config, nil
}

// ApplyPreset applies a predefined retention policy template.
//
// PRESET DEFINITIONS:
// - minimal_storage: Minimize storage (7 days, 150 MB)
// - balanced: Balance storage and history (30 days, 280 MB) - RECOMMENDED
// - compliance_365: 1-year retention for compliance (350 MB)
// - extended_730: 2-year retention for long-term analysis (450 MB)
// - custom: User-defined (requires manual configuration)
func (rc *RetentionConfig) ApplyPreset(preset Preset) error {
	rc.Preset = preset

	switch preset {
	case PresetMinimalStorage:
		rc.RawRetentionHours = 6
		rc.OneMinRetentionDays = 3
		rc.FiveMinRetentionDays = 7
		rc.HourlyRetentionDays = 30
		rc.DailyRetentionDays = 365
		rc.NonAggregatedRetentionDays = 30 // 30 days (1 month) for event logs
		rc.CleanupEnabled = true
		rc.CleanupIntervalHours = 6
		// DryRun is an execution setting, preserved from previous config
		rc.EstimatedSizeMB = 150
		rc.EstimatedSavingsPercent = 99.0

	case PresetBalanced:
		rc.RawRetentionHours = 6
		rc.OneMinRetentionDays = 7
		rc.FiveMinRetentionDays = 30
		rc.HourlyRetentionDays = 90
		rc.DailyRetentionDays = 730
		rc.NonAggregatedRetentionDays = 90 // 90 days (3 months) aligned with 5-min retention
		rc.CleanupEnabled = true
		rc.CleanupIntervalHours = 12
		// DryRun is an execution setting, preserved from previous config
		rc.EstimatedSizeMB = 280
		rc.EstimatedSavingsPercent = 98.3

	case PresetCompliance365:
		rc.RawRetentionHours = 24
		rc.OneMinRetentionDays = 7
		rc.FiveMinRetentionDays = 30
		rc.HourlyRetentionDays = 365
		rc.DailyRetentionDays = 730
		rc.NonAggregatedRetentionDays = 365 // 365 days (1 year) for compliance
		rc.CleanupEnabled = true
		rc.CleanupIntervalHours = 24
		// DryRun is an execution setting, preserved from previous config
		rc.EstimatedSizeMB = 350
		rc.EstimatedSavingsPercent = 97.8

	case PresetExtended730:
		rc.RawRetentionHours = 24
		rc.OneMinRetentionDays = 14
		rc.FiveMinRetentionDays = 90
		rc.HourlyRetentionDays = 730
		rc.DailyRetentionDays = 1825        // 5 years for long-term historical analysis
		rc.NonAggregatedRetentionDays = 730 // 730 days (2 years) aligned with hourly retention
		rc.CleanupEnabled = true
		rc.CleanupIntervalHours = 24
		// DryRun is an execution setting, preserved from previous config
		rc.EstimatedSizeMB = 450
		rc.EstimatedSavingsPercent = 97.2

	case PresetCustom:
		// Custom preset requires manual configuration
		// Validation will ensure values are set
		return nil

	default:
		return errors.New("invalid preset: must be minimal_storage, balanced, compliance_365, extended_730, or custom")
	}

	return nil
}

// PresetAgentLogsDays returns how many days of agent logs a preset keeps.
// Agent logs are governed by the per-table policy for agent_logs rather
// than by a column of the global configuration, so applying a preset sets
// that policy to this value. Zero means the preset does not define one.
func PresetAgentLogsDays(preset Preset) int {
	switch preset {
	case PresetMinimalStorage:
		return 7
	case PresetBalanced:
		return 14
	case PresetCompliance365, PresetExtended730:
		return 30
	default:
		return 0
	}
}

// Validate checks if the retention configuration meets business rules.
//
// VALIDATION RULES:
// - Raw retention: 6-48 hours
// - 1-min retention: 3-14 days (only for high-frequency tables)
// - 5-min retention: 7-90 days
// - Hourly retention: 0-730 days (0 = keep forever)
// - Daily retention: 0-1825 days (0 = keep forever, 5 years max)
// - Non-aggregated retention: 30-2555 days (event logs, compliance)
// - UpdatedBy must be provided
func (rc *RetentionConfig) Validate() error {
	// Validate raw retention
	if rc.RawRetentionHours < 6 || rc.RawRetentionHours > 48 {
		return errors.New("raw_retention_hours must be between 6 and 48")
	}

	// Validate 1-minute retention
	if rc.OneMinRetentionDays < 3 || rc.OneMinRetentionDays > 14 {
		return errors.New("one_min_retention_days must be between 3 and 14")
	}

	// Validate 5-minute retention
	if rc.FiveMinRetentionDays < 7 || rc.FiveMinRetentionDays > 90 {
		return errors.New("five_min_retention_days must be between 7 and 90")
	}

	// Validate hourly retention
	if rc.HourlyRetentionDays < 0 || rc.HourlyRetentionDays > 730 {
		return errors.New("hourly_retention_days must be between 0 and 730")
	}

	// Validate daily retention
	if rc.DailyRetentionDays < 0 || rc.DailyRetentionDays > 1825 {
		return errors.New("daily_retention_days must be between 0 and 1825")
	}

	// Validate non-aggregated retention
	if rc.NonAggregatedRetentionDays < 30 || rc.NonAggregatedRetentionDays > 2555 {
		return errors.New("non_aggregated_retention_days must be between 30 and 2555")
	}

	// Validate audit field
	if rc.UpdatedBy == "" {
		return errors.New("updated_by is required")
	}

	return nil
}

// IsPreset checks if the configuration matches a predefined preset.
func (rc *RetentionConfig) IsPreset(preset Preset) bool {
	return rc.Preset == preset
}

// GetRetentionDuration returns the retention duration for a specific tier.
//
// Parameters:
//   - tier: The aggregation tier ("raw", "1min", "5min", "hourly", "daily", "non_aggregated")
//
// Returns:
//   - time.Duration: The retention period for the specified tier
func (rc *RetentionConfig) GetRetentionDuration(tier string) time.Duration {
	switch tier {
	case "raw":
		return time.Duration(rc.RawRetentionHours) * time.Hour
	case "1min":
		return time.Duration(rc.OneMinRetentionDays) * 24 * time.Hour
	case "5min":
		return time.Duration(rc.FiveMinRetentionDays) * 24 * time.Hour
	case "hourly":
		return time.Duration(rc.HourlyRetentionDays) * 24 * time.Hour
	case "daily":
		return time.Duration(rc.DailyRetentionDays) * 24 * time.Hour
	case "non_aggregated":
		return time.Duration(rc.NonAggregatedRetentionDays) * 24 * time.Hour
	default:
		return 0
	}
}

// CalculateStorageReduction estimates the storage reduction with this configuration.
//
// Parameters:
//   - currentSizeMB: Current database size in megabytes
//
// Returns:
//   - targetSizeMB: Projected size with retention
//   - savedMB: Storage savings in megabytes
//   - savingsPercent: Savings as percentage
func (rc *RetentionConfig) CalculateStorageReduction(currentSizeMB int) (targetSizeMB int, savedMB int, savingsPercent float64) {
	targetSizeMB = rc.EstimatedSizeMB
	savedMB = currentSizeMB - targetSizeMB
	if currentSizeMB > 0 {
		savingsPercent = float64(savedMB) / float64(currentSizeMB) * 100
	}
	return
}

// Update modifies the retention configuration with audit tracking.
//
// Parameters:
//   - updatedBy: User making the change
//   - changeReason: Reason for the configuration change
func (rc *RetentionConfig) Update(updatedBy, changeReason string) error {
	if updatedBy == "" {
		return errors.New("updated_by is required")
	}

	rc.UpdatedBy = updatedBy
	rc.UpdatedAt = time.Now()
	rc.ChangeReason = changeReason

	// Revalidate after update
	return rc.Validate()
}

// Disable deactivates the retention policy.
//
// Parameters:
//   - updatedBy: User disabling the policy
//   - reason: Reason for disabling
func (rc *RetentionConfig) Disable(updatedBy, reason string) error {
	if updatedBy == "" {
		return errors.New("updated_by is required")
	}

	rc.Enabled = false
	rc.UpdatedBy = updatedBy
	rc.UpdatedAt = time.Now()
	rc.ChangeReason = reason

	return nil
}

// Enable activates the retention policy.
//
// Parameters:
//   - updatedBy: User enabling the policy
//   - reason: Reason for enabling
func (rc *RetentionConfig) Enable(updatedBy, reason string) error {
	if updatedBy == "" {
		return errors.New("updated_by is required")
	}

	// Validate before enabling
	if err := rc.Validate(); err != nil {
		return err
	}

	rc.Enabled = true
	rc.UpdatedBy = updatedBy
	rc.UpdatedAt = time.Now()
	rc.ChangeReason = reason

	return nil
}

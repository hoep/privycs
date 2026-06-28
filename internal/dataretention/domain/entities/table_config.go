// Package entities contains the domain entities for data retention management.
package entities

import (
	"errors"
	"time"
)

// TableName defines the supported timeseries tables for retention policies.
type TableName string

const (
	TablePeerTraffic      TableName = "peer_traffic_metrics"
	TableWireguardMetrics TableName = "wireguard_metrics_timeseries"
	TableNetworkMetrics   TableName = "network_metrics_timeseries"
	TableSystemMetrics    TableName = "system_metrics_timeseries"
	TableSecurityMetrics  TableName = "security_metrics_common"
)

// TableConfig represents per-table retention configuration overrides.
//
// This entity allows administrators to override global retention policies
// for specific tables based on their characteristics and requirements.
//
// BUSINESS RULES:
// - High-frequency tables (peer_traffic, wireguard) default to 6h raw retention
// - Low-frequency tables (network, system) default to 24h raw retention
// - NULL values inherit from global configuration
//
// USE CASES:
// - Extend retention for critical tables (e.g., security_metrics)
// - Reduce retention for non-critical tables to save storage
// - Disable retention for specific tables during troubleshooting
type TableConfig struct {
	ID                        int64     `json:"id"`
	TableName                 TableName `json:"table_name"`
	Enabled                   bool      `json:"enabled"`
	RawRetentionHours         *int      `json:"raw_retention_hours,omitempty"`     // NULL = use global
	OneMinRetentionDays       *int      `json:"one_min_retention_days,omitempty"`  // NULL = use global
	FiveMinRetentionDays      *int      `json:"five_min_retention_days,omitempty"` // NULL = use global
	HourlyRetentionDays       *int      `json:"hourly_retention_days,omitempty"`   // NULL = use global
	CollectionFrequencyPerMin int       `json:"collection_frequency_per_min"`      // Records/minute
	CurrentSizeMB             int       `json:"current_size_mb"`                   // Current table size
	EstimatedSizeMB           int       `json:"estimated_size_mb,omitempty"`       // Projected with retention
	CreatedAt                 time.Time `json:"created_at"`
	UpdatedAt                 time.Time `json:"updated_at"`
}

// NewTableConfig creates a new table configuration with defaults.
//
// Parameters:
//   - tableName: The table to configure
//   - collectionFreq: Records collected per minute
//
// Returns:
//   - *TableConfig: Valid table configuration
//   - error: Validation error if table name is invalid
func NewTableConfig(tableName TableName, collectionFreq int) (*TableConfig, error) {
	if err := validateTableName(tableName); err != nil {
		return nil, err
	}

	if collectionFreq < 0 {
		return nil, errors.New("collection_frequency_per_min must be >= 0")
	}

	tc := &TableConfig{
		TableName:                 tableName,
		Enabled:                   true,
		CollectionFrequencyPerMin: collectionFreq,
		CreatedAt:                 time.Now(),
		UpdatedAt:                 time.Now(),
	}

	// Apply intelligent defaults based on collection frequency
	tc.ApplyIntelligentDefaults()

	return tc, nil
}

// ApplyIntelligentDefaults sets retention defaults based on collection frequency.
//
// HEURISTICS:
// - High-frequency (>100/min): 6h raw retention
// - Medium-frequency (20-100/min): 12h raw retention
// - Low-frequency (<20/min): 24h raw retention
func (tc *TableConfig) ApplyIntelligentDefaults() {
	freq := tc.CollectionFrequencyPerMin

	switch {
	case freq > 100:
		// High-frequency table: aggressive retention
		rawRetention := 6
		tc.RawRetentionHours = &rawRetention
	case freq > 20:
		// Medium-frequency table: balanced retention
		rawRetention := 12
		tc.RawRetentionHours = &rawRetention
	default:
		// Low-frequency table: extended retention
		rawRetention := 24
		tc.RawRetentionHours = &rawRetention
	}
}

// Validate checks if the table configuration meets business rules.
//
// VALIDATION RULES:
// - Table name must be valid
// - If overrides are set, they must be within valid ranges
// - Collection frequency must be >= 0
func (tc *TableConfig) Validate() error {
	if err := validateTableName(tc.TableName); err != nil {
		return err
	}

	if tc.CollectionFrequencyPerMin < 0 {
		return errors.New("collection_frequency_per_min must be >= 0")
	}

	return tc.validateRetentionOverrides()
}

// validateRetentionOverrides validates all retention period overrides.
func (tc *TableConfig) validateRetentionOverrides() error {
	if err := validateIntRange(tc.RawRetentionHours, 6, 48, "raw_retention_hours override must be between 6 and 48"); err != nil {
		return err
	}
	if err := validateIntRange(tc.OneMinRetentionDays, 3, 14, "one_min_retention_days override must be between 3 and 14"); err != nil {
		return err
	}
	if err := validateIntRange(tc.FiveMinRetentionDays, 7, 90, "five_min_retention_days override must be between 7 and 90"); err != nil {
		return err
	}
	if err := validateIntRange(tc.HourlyRetentionDays, 0, 730, "hourly_retention_days override must be between 0 and 730"); err != nil {
		return err
	}
	return nil
}

// validateIntRange validates an optional int pointer is within range.
func validateIntRange(value *int, min, max int, errMsg string) error {
	if value != nil && (*value < min || *value > max) {
		return errors.New(errMsg)
	}
	return nil
}

// GetEffectiveRetention returns the effective retention period for a tier.
//
// If the table has an override, it is used. Otherwise, the global config is used.
//
// Parameters:
//   - tier: The aggregation tier ("raw", "1min", "5min", "hourly")
//   - globalConfig: The global retention configuration
//
// Returns:
//   - time.Duration: The effective retention period
func (tc *TableConfig) GetEffectiveRetention(tier string, globalConfig *RetentionConfig) time.Duration {
	switch tier {
	case "raw":
		if tc.RawRetentionHours != nil {
			return time.Duration(*tc.RawRetentionHours) * time.Hour
		}
		return globalConfig.GetRetentionDuration("raw")

	case "1min":
		if tc.OneMinRetentionDays != nil {
			return time.Duration(*tc.OneMinRetentionDays) * 24 * time.Hour
		}
		return globalConfig.GetRetentionDuration("1min")

	case "5min":
		if tc.FiveMinRetentionDays != nil {
			return time.Duration(*tc.FiveMinRetentionDays) * 24 * time.Hour
		}
		return globalConfig.GetRetentionDuration("5min")

	case "hourly":
		if tc.HourlyRetentionDays != nil {
			return time.Duration(*tc.HourlyRetentionDays) * 24 * time.Hour
		}
		return globalConfig.GetRetentionDuration("hourly")

	default:
		return 0
	}
}

// HasOverride checks if the table has a retention override for a specific tier.
func (tc *TableConfig) HasOverride(tier string) bool {
	switch tier {
	case "raw":
		return tc.RawRetentionHours != nil
	case "1min":
		return tc.OneMinRetentionDays != nil
	case "5min":
		return tc.FiveMinRetentionDays != nil
	case "hourly":
		return tc.HourlyRetentionDays != nil
	default:
		return false
	}
}

// ClearOverride removes a retention override for a specific tier.
//
// Parameters:
//   - tier: The tier to clear ("raw", "1min", "5min", "hourly", or "all")
func (tc *TableConfig) ClearOverride(tier string) {
	switch tier {
	case "raw":
		tc.RawRetentionHours = nil
	case "1min":
		tc.OneMinRetentionDays = nil
	case "5min":
		tc.FiveMinRetentionDays = nil
	case "hourly":
		tc.HourlyRetentionDays = nil
	case "all":
		tc.RawRetentionHours = nil
		tc.OneMinRetentionDays = nil
		tc.FiveMinRetentionDays = nil
		tc.HourlyRetentionDays = nil
	}
	tc.UpdatedAt = time.Now()
}

// SetOverride sets a retention override for a specific tier.
//
// Parameters:
//   - tier: The tier to override ("raw", "1min", "5min", "hourly")
//   - value: The retention value (hours for raw, days for others)
//
// Returns:
//   - error: Validation error if value is out of range
func (tc *TableConfig) SetOverride(tier string, value int) error {
	if err := tc.setTierOverride(tier, value); err != nil {
		return err
	}
	tc.UpdatedAt = time.Now()
	return nil
}

// setTierOverride validates and sets the override value for a specific tier.
func (tc *TableConfig) setTierOverride(tier string, value int) error {
	switch tier {
	case "raw":
		return tc.setRawOverride(value)
	case "1min":
		return tc.set1MinOverride(value)
	case "5min":
		return tc.set5MinOverride(value)
	case "hourly":
		return tc.setHourlyOverride(value)
	default:
		return errors.New("invalid tier: must be raw, 1min, 5min, or hourly")
	}
}

func (tc *TableConfig) setRawOverride(value int) error {
	if value < 6 || value > 48 {
		return errors.New("raw retention must be between 6 and 48 hours")
	}
	tc.RawRetentionHours = &value
	return nil
}

func (tc *TableConfig) set1MinOverride(value int) error {
	if value < 3 || value > 14 {
		return errors.New("1min retention must be between 3 and 14 days")
	}
	tc.OneMinRetentionDays = &value
	return nil
}

func (tc *TableConfig) set5MinOverride(value int) error {
	if value < 7 || value > 90 {
		return errors.New("5min retention must be between 7 and 90 days")
	}
	tc.FiveMinRetentionDays = &value
	return nil
}

func (tc *TableConfig) setHourlyOverride(value int) error {
	if value < 0 || value > 730 {
		return errors.New("hourly retention must be between 0 and 730 days")
	}
	tc.HourlyRetentionDays = &value
	return nil
}

// UpdateSize updates the current and estimated size of the table.
//
// Parameters:
//   - currentMB: Current table size in megabytes
//   - estimatedMB: Estimated size with retention applied
func (tc *TableConfig) UpdateSize(currentMB, estimatedMB int) {
	tc.CurrentSizeMB = currentMB
	tc.EstimatedSizeMB = estimatedMB
	tc.UpdatedAt = time.Now()
}

// CalculateStorageReduction estimates storage savings for this table.
//
// Returns:
//   - savedMB: Storage savings in megabytes
//   - savingsPercent: Savings as percentage
func (tc *TableConfig) CalculateStorageReduction() (savedMB int, savingsPercent float64) {
	if tc.EstimatedSizeMB > 0 && tc.CurrentSizeMB > 0 {
		savedMB = tc.CurrentSizeMB - tc.EstimatedSizeMB
		savingsPercent = float64(savedMB) / float64(tc.CurrentSizeMB) * 100
	}
	return
}

// IsHighFrequency determines if the table is high-frequency (>100 records/min).
func (tc *TableConfig) IsHighFrequency() bool {
	return tc.CollectionFrequencyPerMin > 100
}

// IsMediumFrequency determines if the table is medium-frequency (20-100 records/min).
func (tc *TableConfig) IsMediumFrequency() bool {
	return tc.CollectionFrequencyPerMin >= 20 && tc.CollectionFrequencyPerMin <= 100
}

// IsLowFrequency determines if the table is low-frequency (<20 records/min).
func (tc *TableConfig) IsLowFrequency() bool {
	return tc.CollectionFrequencyPerMin < 20
}

// validateTableName checks if the table name is valid.
func validateTableName(name TableName) error {
	switch name {
	case TablePeerTraffic, TableWireguardMetrics, TableNetworkMetrics, TableSystemMetrics, TableSecurityMetrics:
		return nil
	default:
		return errors.New("invalid table_name: must be peer_traffic_metrics, wireguard_metrics_timeseries, network_metrics_timeseries, system_metrics_timeseries, or security_metrics_common")
	}
}

// GetAllTableNames returns all supported table names.
func GetAllTableNames() []TableName {
	return []TableName{
		TablePeerTraffic,
		TableWireguardMetrics,
		TableNetworkMetrics,
		TableSystemMetrics,
		TableSecurityMetrics,
	}
}

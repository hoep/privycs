// Package entities defines domain entities for data retention.
//
// COMPLIANCE: CLAUDE.md - Clean Architecture
// - Entities encapsulate business rules and data
// - Independent of external concerns
// - No dependencies on infrastructure
package entities

import (
	"fmt"
	"time"
)

// SnapshotConfig represents configuration for automated storage snapshots.
//
// This entity encapsulates the business rules for snapshot interval configuration:
// - Interval must be between 5 minutes and 24 hours
// - Only one active configuration at a time
// - All changes are audited
//
// COMPLIANCE: CLAUDE.md
// - Value objects pattern
// - Immutable after creation
// - Self-validating
type SnapshotConfig struct {
	// ID is the unique identifier for this configuration
	ID int64 `json:"id" db:"id"`

	// IntervalMinutes defines how often snapshots are taken
	IntervalMinutes int `json:"interval_minutes" db:"interval_minutes"`

	// Enabled indicates if snapshot automation is active
	Enabled bool `json:"enabled" db:"enabled"`

	// Audit fields
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
	UpdatedBy string    `json:"updated_by" db:"updated_by"`

	// ChangeReason explains why configuration was modified
	ChangeReason string `json:"change_reason,omitempty" db:"change_reason"`
}

// Validate validates the snapshot configuration.
//
// Business rules:
// - Interval must be between 5 and 1440 minutes (24 hours)
// - UpdatedBy must not be empty
//
// Returns:
//   - error: Validation error if rules are violated
func (sc *SnapshotConfig) Validate() error {
	if sc.IntervalMinutes < 5 {
		return fmt.Errorf("interval must be at least 5 minutes, got: %d", sc.IntervalMinutes)
	}

	if sc.IntervalMinutes > 1440 {
		return fmt.Errorf("interval must not exceed 1440 minutes (24 hours), got: %d", sc.IntervalMinutes)
	}

	if sc.UpdatedBy == "" {
		return fmt.Errorf("updated_by is required")
	}

	return nil
}

// GetIntervalDuration returns the interval as a time.Duration.
func (sc *SnapshotConfig) GetIntervalDuration() time.Duration {
	return time.Duration(sc.IntervalMinutes) * time.Minute
}

// GetIntervalHours returns the interval as hours for display purposes.
func (sc *SnapshotConfig) GetIntervalHours() float64 {
	return float64(sc.IntervalMinutes) / 60.0
}

// IsLongInterval returns true if interval is 1 hour or more.
func (sc *SnapshotConfig) IsLongInterval() bool {
	return sc.IntervalMinutes >= 60
}

// NewSnapshotConfig creates a new snapshot configuration with validation.
//
// Parameters:
//   - intervalMinutes: How often to take snapshots (5-1440)
//   - updatedBy: User or system making the configuration
//   - changeReason: Why this configuration is being set
//
// Returns:
//   - *SnapshotConfig: Valid configuration
//   - error: Validation error
func NewSnapshotConfig(intervalMinutes int, updatedBy, changeReason string) (*SnapshotConfig, error) {
	config := &SnapshotConfig{
		IntervalMinutes: intervalMinutes,
		Enabled:         true,
		UpdatedBy:       updatedBy,
		ChangeReason:    changeReason,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	if err := config.Validate(); err != nil {
		return nil, err
	}

	return config, nil
}

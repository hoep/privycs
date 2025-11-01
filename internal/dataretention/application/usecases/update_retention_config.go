// Package usecases contains application business logic.
package usecases

import (
	"context"
	"fmt"
	"log"

	"github.com/hoep/privycs/internal/dataretention/domain/entities"
	"github.com/hoep/privycs/internal/dataretention/domain/repositories"
)

// UpdateRetentionConfigUseCase updates retention configuration with custom values.
//
// BUSINESS RULES:
// - Current active config must be disabled
// - New config must pass validation
// - UpdatedBy and ChangeReason required for audit
// - Preset is set to "custom" for manual configurations
//
// WORKFLOW:
// 1. Validate input values
// 2. Get current active config
// 3. Disable current config
// 4. Create new config with custom values
// 5. Save and activate new config
type UpdateRetentionConfigUseCase struct {
	repo repositories.RetentionConfigRepository
}

// NewUpdateRetentionConfigUseCase creates a new use case instance.
func NewUpdateRetentionConfigUseCase(repo repositories.RetentionConfigRepository) *UpdateRetentionConfigUseCase {
	return &UpdateRetentionConfigUseCase{
		repo: repo,
	}
}

// UpdateRetentionConfigInput represents custom retention configuration.
type UpdateRetentionConfigInput struct {
	RawRetentionHours          int    `json:"raw_retention_hours"`
	OneMinRetentionDays        int    `json:"one_min_retention_days"`
	FiveMinRetentionDays       int    `json:"five_min_retention_days"`
	HourlyRetentionDays        int    `json:"hourly_retention_days"`
	DailyRetentionDays         int    `json:"daily_retention_days"`
	NonAggregatedRetentionDays int    `json:"non_aggregated_retention_days"`
	CleanupEnabled             bool   `json:"cleanup_enabled"`
	CleanupIntervalHours       int    `json:"cleanup_interval_hours"`
	DryRun                     bool   `json:"dry_run"`
	UpdatedBy                  string `json:"updated_by"`
	ChangeReason               string `json:"change_reason"`
}

// UpdateRetentionConfigOutput represents the update result.
type UpdateRetentionConfigOutput struct {
	Config                  *entities.RetentionConfig `json:"config"`
	PreviousConfig          *entities.RetentionConfig `json:"previous_config,omitempty"`
	EstimatedSizeMB         int                       `json:"estimated_size_mb"`
	EstimatedSavingsPercent float64                   `json:"estimated_savings_percent"`
}

// Execute updates retention configuration with custom values.
func (uc *UpdateRetentionConfigUseCase) Execute(ctx context.Context, input *UpdateRetentionConfigInput) (*UpdateRetentionConfigOutput, error) {
	if err := uc.validateInput(input); err != nil {
		return nil, fmt.Errorf("invalid input: %w", err)
	}

	previousConfig, err := uc.disableCurrentConfig(ctx, input.UpdatedBy)
	if err != nil {
		return nil, err
	}

	newConfig, err := uc.createAndSaveCustomConfig(ctx, input, previousConfig)
	if err != nil {
		return nil, err
	}

	// Synchronize ALL table configs with the new global policy
	if err := uc.synchronizeTableConfigs(ctx, input); err != nil {
		log.Printf("[WARN] Failed to synchronize table configs: %v", err)
		// Don't fail the whole operation - table configs can be manually fixed
	}

	return &UpdateRetentionConfigOutput{
		Config:                  newConfig,
		PreviousConfig:          previousConfig,
		EstimatedSizeMB:         newConfig.EstimatedSizeMB,
		EstimatedSavingsPercent: newConfig.EstimatedSavingsPercent,
	}, nil
}

// disableCurrentConfig disables the currently active configuration.
func (uc *UpdateRetentionConfigUseCase) disableCurrentConfig(ctx context.Context, updatedBy string) (*entities.RetentionConfig, error) {
	currentConfig, err := uc.repo.GetActive(ctx)
	if err != nil {
		return nil, nil
	}

	if err := currentConfig.Disable(updatedBy, "Replaced by custom configuration"); err != nil {
		return nil, fmt.Errorf("failed to disable current config: %w", err)
	}

	if err := uc.repo.Update(ctx, currentConfig); err != nil {
		return nil, fmt.Errorf("failed to update current config: %w", err)
	}

	return currentConfig, nil
}

// createAndSaveCustomConfig creates and saves custom configuration with rollback.
func (uc *UpdateRetentionConfigUseCase) createAndSaveCustomConfig(ctx context.Context, input *UpdateRetentionConfigInput, previousConfig *entities.RetentionConfig) (*entities.RetentionConfig, error) {
	// Determine if retention periods changed (if not, keep original preset)
	preset := entities.PresetCustom
	if previousConfig != nil {
		retentionChanged := input.RawRetentionHours != previousConfig.RawRetentionHours ||
			input.OneMinRetentionDays != previousConfig.OneMinRetentionDays ||
			input.FiveMinRetentionDays != previousConfig.FiveMinRetentionDays ||
			input.HourlyRetentionDays != previousConfig.HourlyRetentionDays ||
			input.DailyRetentionDays != previousConfig.DailyRetentionDays ||
			input.NonAggregatedRetentionDays != previousConfig.NonAggregatedRetentionDays

		// If only dry_run/cleanup settings changed, keep original preset
		if !retentionChanged && previousConfig.Preset != entities.PresetCustom {
			preset = previousConfig.Preset
		}
	}

	newConfig := &entities.RetentionConfig{
		Preset:                     preset,
		RawRetentionHours:          input.RawRetentionHours,
		OneMinRetentionDays:        input.OneMinRetentionDays,
		FiveMinRetentionDays:       input.FiveMinRetentionDays,
		HourlyRetentionDays:        input.HourlyRetentionDays,
		DailyRetentionDays:         input.DailyRetentionDays,
		NonAggregatedRetentionDays: input.NonAggregatedRetentionDays,
		CleanupEnabled:             input.CleanupEnabled,
		CleanupIntervalHours:       input.CleanupIntervalHours,
		DryRun:                     input.DryRun,
		Enabled:                    true,
		UpdatedBy:                  input.UpdatedBy,
		ChangeReason:               input.ChangeReason,
	}

	if err := newConfig.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	newConfig.EstimatedSizeMB = uc.estimateStorageSize(input)
	newConfig.EstimatedSavingsPercent = 95.0

	if err := uc.repo.Create(ctx, newConfig); err != nil {
		uc.rollbackConfig(ctx, previousConfig, input.UpdatedBy)
		return nil, fmt.Errorf("failed to save new config: %w", err)
	}

	return newConfig, nil
}

// rollbackConfig attempts to re-enable the previous configuration.
func (uc *UpdateRetentionConfigUseCase) rollbackConfig(ctx context.Context, previousConfig *entities.RetentionConfig, updatedBy string) {
	if previousConfig != nil {
		_ = previousConfig.Enable(updatedBy, "Rollback due to update failure")
		_ = uc.repo.Update(ctx, previousConfig)
	}
}

// validateInput validates update input.
func (uc *UpdateRetentionConfigUseCase) validateInput(input *UpdateRetentionConfigInput) error {
	if err := uc.validateRequiredFields(input); err != nil {
		return err
	}
	return uc.validateRetentionRanges(input)
}

// validateRequiredFields checks required input fields.
func (uc *UpdateRetentionConfigUseCase) validateRequiredFields(input *UpdateRetentionConfigInput) error {
	if input == nil {
		return fmt.Errorf("input is required")
	}
	if input.UpdatedBy == "" {
		return fmt.Errorf("updated_by is required")
	}
	if input.ChangeReason == "" {
		return fmt.Errorf("change_reason is required")
	}
	return nil
}

// validateRetentionRanges checks all retention period ranges.
func (uc *UpdateRetentionConfigUseCase) validateRetentionRanges(input *UpdateRetentionConfigInput) error {
	if input.RawRetentionHours < 6 || input.RawRetentionHours > 48 {
		return fmt.Errorf("raw_retention_hours must be between 6 and 48")
	}
	if input.OneMinRetentionDays < 3 || input.OneMinRetentionDays > 14 {
		return fmt.Errorf("one_min_retention_days must be between 3 and 14")
	}
	if input.FiveMinRetentionDays < 7 || input.FiveMinRetentionDays > 90 {
		return fmt.Errorf("five_min_retention_days must be between 7 and 90")
	}
	if input.HourlyRetentionDays < 0 || input.HourlyRetentionDays > 730 {
		return fmt.Errorf("hourly_retention_days must be between 0 and 730")
	}
	if input.NonAggregatedRetentionDays < 30 || input.NonAggregatedRetentionDays > 2555 {
		return fmt.Errorf("non_aggregated_retention_days must be between 30 and 2555")
	}
	return nil
}

// estimateStorageSize provides rough storage estimate based on retention.
func (uc *UpdateRetentionConfigUseCase) estimateStorageSize(input *UpdateRetentionConfigInput) int {
	// Rough calculation based on retention periods
	// Raw: ~15 MB per hour
	// 1min: ~1.5 MB per day
	// 5min: ~0.3 MB per day
	// Hourly: ~0.02 MB per day

	rawMB := input.RawRetentionHours * 15
	oneMinMB := input.OneMinRetentionDays * 2
	fiveMinMB := input.FiveMinRetentionDays * 1
	hourlyMB := input.HourlyRetentionDays * 1

	return rawMB + oneMinMB + fiveMinMB + hourlyMB
}

// synchronizeTableConfigs synchronizes ALL table configs with the global policy.
//
// This ensures that when a user updates the global retention policy,
// ALL tables (peer_traffic_metrics, wireguard_metrics_timeseries, etc.)
// automatically get the same retention values.
//
// CRITICAL: Without this, table configs remain NULL and aggregated data
// accumulates indefinitely, causing storage bloat.
//
// DESIGN RATIONALE:
// The user wants a SINGLE global retention policy that applies to ALL tables.
// This method ensures that whenever the global policy is updated, all per-table
// configs are automatically synchronized to match the global values.
//
// This prevents the storage bloat issue where:
// - dry_run=true prevents raw data deletion
// - NULL table retention values prevent aggregated data cleanup
// - Result: continuous accumulation of both raw and aggregated data (6.3 GB overnight!)
func (uc *UpdateRetentionConfigUseCase) synchronizeTableConfigs(ctx context.Context, input *UpdateRetentionConfigInput) error {
	query := `
		UPDATE data_retention_table_config
		SET
			raw_retention_hours = $1,
			one_min_retention_days = $2,
			five_min_retention_days = $3,
			hourly_retention_days = $4,
			updated_at = NOW()
		WHERE enabled = true
	`

	db := uc.repo.GetDB()
	result, err := db.ExecContext(ctx, query,
		input.RawRetentionHours,
		input.OneMinRetentionDays,
		input.FiveMinRetentionDays,
		input.HourlyRetentionDays,
	)

	if err != nil {
		return fmt.Errorf("failed to synchronize table configs: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()

	log.Printf("[INFO] Synchronized retention config for %d tables: raw=%dh, 1min=%dd, 5min=%dd, hourly=%dd",
		rowsAffected, input.RawRetentionHours, input.OneMinRetentionDays, input.FiveMinRetentionDays, input.HourlyRetentionDays)

	return nil
}

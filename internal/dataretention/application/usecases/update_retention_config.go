// Package usecases contains application business logic.
package usecases

import (
	"context"
	"fmt"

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
	RawRetentionHours      int    `json:"raw_retention_hours"`
	OneMinRetentionDays    int    `json:"one_min_retention_days"`
	FiveMinRetentionDays   int    `json:"five_min_retention_days"`
	HourlyRetentionDays    int    `json:"hourly_retention_days"`
	CleanupEnabled         bool   `json:"cleanup_enabled"`
	CleanupIntervalHours   int    `json:"cleanup_interval_hours"`
	DryRun                 bool   `json:"dry_run"`
	UpdatedBy              string `json:"updated_by"`
	ChangeReason           string `json:"change_reason"`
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
	newConfig := &entities.RetentionConfig{
		Preset:               entities.PresetCustom,
		RawRetentionHours:    input.RawRetentionHours,
		OneMinRetentionDays:  input.OneMinRetentionDays,
		FiveMinRetentionDays: input.FiveMinRetentionDays,
		HourlyRetentionDays:  input.HourlyRetentionDays,
		CleanupEnabled:       input.CleanupEnabled,
		CleanupIntervalHours: input.CleanupIntervalHours,
		DryRun:               input.DryRun,
		Enabled:              true,
		UpdatedBy:            input.UpdatedBy,
		ChangeReason:         input.ChangeReason,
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

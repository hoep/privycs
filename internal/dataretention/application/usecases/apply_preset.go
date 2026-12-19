// Package usecases contains application business logic.
package usecases

import (
	"context"
	"fmt"

	"github.com/hoep/privycs/internal/dataretention/domain/entities"
	"github.com/hoep/privycs/internal/dataretention/domain/repositories"
)

// ApplyPresetUseCase applies a predefined retention policy preset.
//
// BUSINESS RULES:
// - Only one configuration can be active at a time
// - Old active configuration must be disabled before enabling new one
// - Preset must be valid
// - User and reason are required for audit trail
// - Aggregation is automatically enabled when retention policy is applied
//
// WORKFLOW:
// 1. Validate preset exists
// 2. Get current active config
// 3. Disable current active config
// 4. Create new config with preset
// 5. Activate new config
// 6. Enable aggregation automatically
// 7. Return new active config
type ApplyPresetUseCase struct {
	repo repositories.RetentionConfigRepository
}

// NewApplyPresetUseCase creates a new use case instance.
func NewApplyPresetUseCase(repo repositories.RetentionConfigRepository) *ApplyPresetUseCase {
	return &ApplyPresetUseCase{
		repo: repo,
	}
}

// ApplyPresetInput represents the input for applying a preset.
type ApplyPresetInput struct {
	Preset       entities.Preset `json:"preset"`
	UpdatedBy    string          `json:"updated_by"`
	ChangeReason string          `json:"change_reason"`
}

// ApplyPresetOutput represents the output of applying a preset.
type ApplyPresetOutput struct {
	Config                  *entities.RetentionConfig `json:"config"`
	PreviousConfig          *entities.RetentionConfig `json:"previous_config,omitempty"`
	EstimatedSizeMB         int                       `json:"estimated_size_mb"`
	EstimatedSavingsPercent float64                   `json:"estimated_savings_percent"`
	AgentLogsRetentionDays  int                       `json:"agent_logs_retention_days"`
}

// Execute applies a retention policy preset.
//
// Parameters:
//   - ctx: Context for cancellation and timeout
//   - input: Preset to apply with audit information
//
// Returns:
//   - *ApplyPresetOutput: New configuration and impact metrics
//   - error: Business error or repository error
func (uc *ApplyPresetUseCase) Execute(ctx context.Context, input *ApplyPresetInput) (*ApplyPresetOutput, error) {
	if err := uc.validateInput(input); err != nil {
		return nil, fmt.Errorf("invalid input: %w", err)
	}

	previousConfig, err := uc.disableCurrentConfig(ctx, input)
	if err != nil {
		return nil, err
	}

	newConfig, err := uc.createAndSaveNewConfig(ctx, input, previousConfig)
	if err != nil {
		return nil, err
	}

	// Auto-enable aggregation when retention policy is applied
	agentLogsDays := entities.PresetAgentLogsDays(input.Preset)
	if err := writeAgentLogsRetentionDays(ctx, uc.repo.GetDB(), agentLogsDays); err != nil {
		return nil, fmt.Errorf("preset applied but agent_logs retention not updated: %w", err)
	}

	if err := uc.enableAggregation(ctx, input.UpdatedBy); err != nil {
		// Log error but don't fail the preset application
		fmt.Printf("Warning: Failed to auto-enable aggregation: %v\n", err)
	}

	return &ApplyPresetOutput{
		Config:                  newConfig,
		PreviousConfig:          previousConfig,
		EstimatedSizeMB:         newConfig.EstimatedSizeMB,
		EstimatedSavingsPercent: newConfig.EstimatedSavingsPercent,
		AgentLogsRetentionDays:  agentLogsDays,
	}, nil
}

// disableCurrentConfig disables the currently active configuration.
func (uc *ApplyPresetUseCase) disableCurrentConfig(ctx context.Context, input *ApplyPresetInput) (*entities.RetentionConfig, error) {
	currentConfig, err := uc.repo.GetActive(ctx)
	if err != nil {
		return nil, nil
	}

	if disableErr := currentConfig.Disable(input.UpdatedBy, fmt.Sprintf("Replaced by preset: %s", input.Preset)); disableErr != nil {
		return nil, fmt.Errorf("failed to disable current config: %w", disableErr)
	}

	if updateErr := uc.repo.Update(ctx, currentConfig); updateErr != nil {
		return nil, fmt.Errorf("failed to update current config: %w", updateErr)
	}

	return currentConfig, nil
}

// createAndSaveNewConfig creates and saves the new configuration with rollback.
func (uc *ApplyPresetUseCase) createAndSaveNewConfig(ctx context.Context, input *ApplyPresetInput, previousConfig *entities.RetentionConfig) (*entities.RetentionConfig, error) {
	newConfig, err := entities.NewRetentionConfig(input.Preset, input.UpdatedBy)
	if err != nil {
		return nil, fmt.Errorf("failed to create config: %w", err)
	}

	newConfig.ChangeReason = input.ChangeReason

	// Preserve DryRun execution setting from previous config (not part of retention policy)
	// CleanupEnabled is part of the preset definition (varies by preset)
	if previousConfig != nil {
		// A preset sets retention periods. How and when the cleanup runs
		// (test mode, on/off, interval) stays as the operator configured it.
		newConfig.DryRun = previousConfig.DryRun
		newConfig.CleanupEnabled = previousConfig.CleanupEnabled
		newConfig.CleanupIntervalHours = previousConfig.CleanupIntervalHours
	}

	if err := uc.repo.Create(ctx, newConfig); err != nil {
		uc.rollbackConfig(ctx, previousConfig, input.UpdatedBy)
		return nil, fmt.Errorf("failed to save new config: %w", err)
	}

	return newConfig, nil
}

// rollbackConfig attempts to re-enable the previous configuration.
func (uc *ApplyPresetUseCase) rollbackConfig(ctx context.Context, previousConfig *entities.RetentionConfig, updatedBy string) {
	if previousConfig != nil {
		_ = previousConfig.Enable(updatedBy, "Rollback due to preset application failure")
		_ = uc.repo.Update(ctx, previousConfig)
	}
}

// enableAggregation automatically enables aggregation when a retention policy is applied.
func (uc *ApplyPresetUseCase) enableAggregation(ctx context.Context, updatedBy string) error {
	// Get database connection from repository
	db := uc.repo.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	// Enable aggregation with default intervals
	// Aggregation feeds the tiers a preset keeps, so it is switched on when it
	// is off -- with the intervals the operator last configured, falling back
	// to the column defaults only when there never was a row. An active row
	// is left alone: only one may exist, and its intervals are the
	// operator's. The previous fixed INSERT of 2/5/60 failed on that
	// constraint whenever aggregation ran and otherwise discarded the
	// operator's intervals.
	query := `
		INSERT INTO data_retention_aggregation_config
		(enabled, timeseries_1min_interval_minutes, one_min_5min_interval_minutes,
		 five_min_hourly_interval_minutes, created_at, updated_by, change_reason)
		SELECT true,
		       COALESCE(last.timeseries_1min_interval_minutes, 2),
		       COALESCE(last.one_min_5min_interval_minutes, 5),
		       COALESCE(last.five_min_hourly_interval_minutes, 60),
		       NOW(), $1, 'Enabled by retention preset'
		FROM (SELECT 1) AS one
		LEFT JOIN LATERAL (
			SELECT timeseries_1min_interval_minutes, one_min_5min_interval_minutes,
			       five_min_hourly_interval_minutes
			FROM data_retention_aggregation_config
			ORDER BY created_at DESC, id DESC
			LIMIT 1
		) AS last ON true
		WHERE NOT EXISTS (SELECT 1 FROM data_retention_aggregation_config WHERE enabled = true)
	`

	_, err := db.ExecContext(ctx, query, updatedBy)
	if err != nil {
		return fmt.Errorf("failed to enable aggregation: %w", err)
	}

	return nil
}

// validateInput validates the apply preset input.
func (uc *ApplyPresetUseCase) validateInput(input *ApplyPresetInput) error {
	if input == nil {
		return fmt.Errorf("input is required")
	}

	if input.UpdatedBy == "" {
		return fmt.Errorf("updated_by is required")
	}

	if input.ChangeReason == "" {
		return fmt.Errorf("change_reason is required")
	}

	// Validate preset is valid
	validPresets := []entities.Preset{
		entities.PresetMinimalStorage,
		entities.PresetBalanced,
		entities.PresetCompliance365,
		entities.PresetExtended730,
	}

	isValid := false
	for _, preset := range validPresets {
		if input.Preset == preset {
			isValid = true
			break
		}
	}

	if !isValid {
		return fmt.Errorf("invalid preset: %s", input.Preset)
	}

	return nil
}

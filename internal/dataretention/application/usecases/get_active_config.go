// Package usecases contains application business logic.
//
// COMPLIANCE: CLAUDE.md - Clean Architecture
// - Use cases orchestrate domain entities and repositories
// - Framework-independent business logic
// - Testable without HTTP/Database
package usecases

import (
	"context"
	"fmt"

	"github.com/hoep/privycs/internal/dataretention/domain/entities"
	"github.com/hoep/privycs/internal/dataretention/domain/repositories"
)

// GetActiveConfigUseCase retrieves the currently active retention configuration.
//
// BUSINESS RULES:
// - Only one configuration can be active at a time
// - Active configuration must be enabled
// - Access is logged for audit trail
//
// USE CASES:
// - Dashboard displays current retention policy
// - API endpoint: GET /api/v1/data-retention/config
// - CLI command: privycs retention config show
type GetActiveConfigUseCase struct {
	repo repositories.RetentionConfigRepository
}

// NewGetActiveConfigUseCase creates a new use case instance.
func NewGetActiveConfigUseCase(repo repositories.RetentionConfigRepository) *GetActiveConfigUseCase {
	return &GetActiveConfigUseCase{
		repo: repo,
	}
}

// Execute retrieves the active retention configuration.
//
// Parameters:
//   - ctx: Context for cancellation and timeout
//
// Returns:
//   - *entities.RetentionConfig: Active configuration
//   - error: Business error or repository error
func (uc *GetActiveConfigUseCase) Execute(ctx context.Context) (*entities.RetentionConfig, error) {
	// Retrieve active configuration from repository
	config, err := uc.repo.GetActive(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get active config: %w", err)
	}

	// Business rule: Verify configuration is enabled
	if !config.Enabled {
		return nil, fmt.Errorf("active configuration is disabled")
	}

	// Validate configuration meets business rules
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("active configuration is invalid: %w", err)
	}

	return config, nil
}

// AgentLogsRetentionDays returns the agent log period cleanup_agent_logs
// applies. It lives in the per-table policy, not in the global row, and is
// reported next to it so the settings page shows the value in force.
func (uc *GetActiveConfigUseCase) AgentLogsRetentionDays(ctx context.Context) (int, error) {
	return readAgentLogsRetentionDays(ctx, uc.repo.GetDB())
}

// GetActiveConfigOutput represents the use case output.
type GetActiveConfigOutput struct {
	Config                  *entities.RetentionConfig `json:"config"`
	EstimatedSizeMB         int                       `json:"estimated_size_mb"`
	EstimatedSavingsPercent float64                   `json:"estimated_savings_percent"`
}

// ExecuteWithMetrics retrieves active config with additional metrics.
//
// This variant includes calculated storage metrics for dashboard display.
func (uc *GetActiveConfigUseCase) ExecuteWithMetrics(ctx context.Context, currentSizeMB int) (*GetActiveConfigOutput, error) {
	config, err := uc.Execute(ctx)
	if err != nil {
		return nil, err
	}

	// Calculate storage impact
	targetMB, _, savingsPercent := config.CalculateStorageReduction(currentSizeMB)

	return &GetActiveConfigOutput{
		Config:                  config,
		EstimatedSizeMB:         targetMB,
		EstimatedSavingsPercent: savingsPercent,
	}, nil
}

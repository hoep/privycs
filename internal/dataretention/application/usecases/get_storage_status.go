// Package usecases contains application business logic.
package usecases

import (
	"context"
	"fmt"

	"github.com/hoep/privycs/internal/dataretention/domain/entities"
	"github.com/hoep/privycs/internal/dataretention/domain/repositories"
)

// GetStorageStatusUseCase retrieves comprehensive storage status.
//
// BUSINESS LOGIC:
// - Aggregates current database size
// - Calculates storage savings
// - Retrieves active retention policy
// - Provides per-table breakdown
//
// USE CASES:
// - Dashboard storage widget
// - API endpoint: GET /api/v1/data-retention/status
// - CLI command: privycs retention status
type GetStorageStatusUseCase struct {
	configRepo         repositories.RetentionConfigRepository
	tableConfigRepo    repositories.TableConfigRepository
	storageHistoryRepo repositories.StorageHistoryRepository
}

// NewGetStorageStatusUseCase creates a new use case instance.
func NewGetStorageStatusUseCase(
	configRepo repositories.RetentionConfigRepository,
	tableConfigRepo repositories.TableConfigRepository,
	storageHistoryRepo repositories.StorageHistoryRepository,
) *GetStorageStatusUseCase {
	return &GetStorageStatusUseCase{
		configRepo:         configRepo,
		tableConfigRepo:    tableConfigRepo,
		storageHistoryRepo: storageHistoryRepo,
	}
}

// TableStorageInfo represents per-table storage information.
type TableStorageInfo struct {
	TableName       entities.TableName `json:"table_name"`
	CurrentSizeMB   int                `json:"current_size_mb"`
	EstimatedSizeMB int                `json:"estimated_size_mb"`
	SavedMB         int                `json:"saved_mb"`
	SavingsPercent  float64            `json:"savings_percent"`
	RawSizeMB       int                `json:"raw_size_mb,omitempty"`
	OneMinSizeMB    int                `json:"one_min_size_mb,omitempty"`
	FiveMinSizeMB   int                `json:"five_min_size_mb,omitempty"`
	HourlySizeMB    int                `json:"hourly_size_mb,omitempty"`
}

// StorageStatusOutput represents comprehensive storage status.
type StorageStatusOutput struct {
	CurrentSizeBytes  int64                     `json:"current_size_bytes"`
	CurrentSizeMB     int                       `json:"current_size_mb"`
	TargetSizeBytes   int64                     `json:"target_size_bytes"`
	TargetSizeMB      int                       `json:"target_size_mb"`
	SavedBytes        int64                     `json:"saved_bytes"`
	SavedMB           int                       `json:"saved_mb"`
	SavingsPercent    float64                   `json:"savings_percent"`
	ActivePreset      entities.Preset           `json:"active_preset"`
	ActiveConfig      *entities.RetentionConfig `json:"active_config"`
	PerTableBreakdown []*TableStorageInfo       `json:"per_table_breakdown"`
}

// Execute retrieves comprehensive storage status.
func (uc *GetStorageStatusUseCase) Execute(ctx context.Context) (*StorageStatusOutput, error) {
	config, snapshot, tableConfigs, err := uc.fetchStorageData(ctx)
	if err != nil {
		return nil, err
	}

	perTableBreakdown, totalCurrentMB, totalEstimatedMB := uc.calculateTableBreakdown(tableConfigs)
	savedMB, savingsPercent := uc.calculateSavings(totalCurrentMB, totalEstimatedMB)

	return &StorageStatusOutput{
		CurrentSizeBytes:  snapshot.TotalSizeBytes,
		CurrentSizeMB:     snapshot.TotalSizeMB,
		TargetSizeBytes:   int64(totalEstimatedMB) * 1048576,
		TargetSizeMB:      totalEstimatedMB,
		SavedBytes:        int64(savedMB) * 1048576,
		SavedMB:           savedMB,
		SavingsPercent:    savingsPercent,
		ActivePreset:      config.Preset,
		ActiveConfig:      config,
		PerTableBreakdown: perTableBreakdown,
	}, nil
}

// fetchStorageData retrieves all required data for storage status.
func (uc *GetStorageStatusUseCase) fetchStorageData(ctx context.Context) (*entities.RetentionConfig, *repositories.StorageSnapshot, []*entities.TableConfig, error) {
	config, err := uc.configRepo.GetActive(ctx)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to get active config: %w", err)
	}

	snapshot, err := uc.storageHistoryRepo.GetLatest(ctx)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to get storage snapshot: %w", err)
	}

	tableConfigs, err := uc.tableConfigRepo.GetAll(ctx)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to get table configs: %w", err)
	}

	return config, snapshot, tableConfigs, nil
}

// calculateTableBreakdown computes per-table storage metrics.
func (uc *GetStorageStatusUseCase) calculateTableBreakdown(tableConfigs []*entities.TableConfig) ([]*TableStorageInfo, int, int) {
	var perTableBreakdown []*TableStorageInfo
	totalCurrentMB := 0
	totalEstimatedMB := 0

	for _, tc := range tableConfigs {
		savedMB, savingsPercent := tc.CalculateStorageReduction()

		perTableBreakdown = append(perTableBreakdown, &TableStorageInfo{
			TableName:       tc.TableName,
			CurrentSizeMB:   tc.CurrentSizeMB,
			EstimatedSizeMB: tc.EstimatedSizeMB,
			SavedMB:         savedMB,
			SavingsPercent:  savingsPercent,
		})

		totalCurrentMB += tc.CurrentSizeMB
		totalEstimatedMB += tc.EstimatedSizeMB
	}

	return perTableBreakdown, totalCurrentMB, totalEstimatedMB
}

// calculateSavings computes overall storage savings.
func (uc *GetStorageStatusUseCase) calculateSavings(totalCurrentMB, totalEstimatedMB int) (int, float64) {
	savedMB := totalCurrentMB - totalEstimatedMB
	var savingsPercent float64
	if totalCurrentMB > 0 {
		savingsPercent = float64(savedMB) / float64(totalCurrentMB) * 100
	}
	return savedMB, savingsPercent
}

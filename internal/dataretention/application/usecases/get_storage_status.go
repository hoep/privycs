// Package usecases contains application business logic.
package usecases

import (
	"context"
	"fmt"
	"log"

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
	CurrentSizeMB   float64            `json:"current_size_mb"`
	EstimatedSizeMB float64            `json:"estimated_size_mb"`
	SavedMB         float64            `json:"saved_mb"`
	SavingsPercent  float64            `json:"savings_percent"`
	SizeBytes       int64              `json:"size_bytes"` // For frontend compatibility
	RawSizeMB       float64            `json:"raw_size_mb,omitempty"`
	OneMinSizeMB    float64            `json:"one_min_size_mb,omitempty"`
	FiveMinSizeMB   float64            `json:"five_min_size_mb,omitempty"`
	HourlySizeMB    float64            `json:"hourly_size_mb,omitempty"`
}

// StorageStatusOutput represents comprehensive storage status.
type StorageStatusOutput struct {
	CurrentSizeBytes    int64                     `json:"current_size_bytes"`
	CurrentSizeMB       float64                   `json:"current_size_mb"`
	TargetSizeBytes     int64                     `json:"target_size_bytes"`
	TargetSizeMB        float64                   `json:"target_size_mb"`
	SavedBytes          int64                     `json:"saved_bytes"`
	SavedMB             float64                   `json:"saved_mb"`
	SavingsPercent      float64                   `json:"savings_percent"`
	ActivePreset        entities.Preset           `json:"active_preset"`
	ActiveConfig        *entities.RetentionConfig `json:"active_config"`
	PerTableBreakdown   []*TableStorageInfo       `json:"per_table_breakdown"`
	Tables              []*TableStorageInfo       `json:"tables"` // Alias for frontend compatibility
}

// Execute retrieves comprehensive storage status.
func (uc *GetStorageStatusUseCase) Execute(ctx context.Context) (*StorageStatusOutput, error) {
	config, snapshot, _, err := uc.fetchStorageData(ctx)
	if err != nil {
		return nil, err
	}

	log.Printf("[DEBUG] Using snapshot ID: %d, Total DB Size: %d MB, Snapshot has %d tables\n",
		snapshot.ID, snapshot.TotalSizeMB, len(snapshot.PerTableSizes))

	// Calculate savings from snapshot per-table data by summing individual table savings
	perTableBreakdown := uc.calculatePerTableSavings(snapshot)

	// Sum up all individual table current sizes and savings
	totalCurrentMB := 0.0
	totalSavedMB := 0.0
	totalTargetMB := 0.0
	for _, table := range perTableBreakdown {
		totalCurrentMB += table.CurrentSizeMB
		totalSavedMB += table.SavedMB
		totalTargetMB += table.EstimatedSizeMB
		log.Printf("[DEBUG] Table: %s, Current: %.2f MB, Target: %.2f MB, Saved: %.2f MB\n",
			table.TableName, table.CurrentSizeMB, table.EstimatedSizeMB, table.SavedMB)
	}
	log.Printf("[DEBUG] Total tables: %d, Current: %.2f MB, Target: %.2f MB, Saved: %.2f MB\n",
		len(perTableBreakdown), totalCurrentMB, totalTargetMB, totalSavedMB)

	// Use calculated values from per-table breakdown
	currentSizeMB := totalCurrentMB                    // Sum of all table current sizes
	savedMB := totalSavedMB                             // Sum of all table savings
	targetSizeMB := totalTargetMB                       // Sum of all table targets

	if targetSizeMB < 0 {
		targetSizeMB = 0
	}

	// Savings % = (Storage Saved / Current Size) × 100
	var savingsPercent float64
	if currentSizeMB > 0 {
		savingsPercent = savedMB / currentSizeMB * 100
	}

	return &StorageStatusOutput{
		CurrentSizeBytes:  snapshot.TotalSizeBytes,
		CurrentSizeMB:     currentSizeMB,
		TargetSizeBytes:   int64(targetSizeMB) * 1048576,
		TargetSizeMB:      targetSizeMB,
		SavedBytes:        int64(savedMB) * 1048576,
		SavedMB:           savedMB,
		SavingsPercent:    savingsPercent,
		ActivePreset:      config.Preset,
		ActiveConfig:      config,
		PerTableBreakdown: perTableBreakdown,
		Tables:            perTableBreakdown, // Populate both fields for compatibility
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

// calculatePerTableSavings calculates savings from snapshot per-table data.
// This mirrors the logic in storage_handlers.go calculatePerTableBreakdown.
func (uc *GetStorageStatusUseCase) calculatePerTableSavings(snapshot *repositories.StorageSnapshot) []*TableStorageInfo {
	var result []*TableStorageInfo

	if snapshot.PerTableSizes == nil {
		return result
	}
	perTableSizes := snapshot.PerTableSizes

	// Group tables by base name and calculate savings
	tableGroups := groupTablesByBaseName(perTableSizes)

	for baseName, tables := range tableGroups {
		currentSizeMB := 0.0
		rawSizeMB := 0.0
		oneMinSizeMB := 0.0
		fiveMinSizeMB := 0.0
		hourlySizeMB := 0.0
		dailySizeMB := 0.0

		// Sum up sizes from all table types
		if rawTable, ok := tables["raw"].(map[string]interface{}); ok {
			if sizeMB, ok := rawTable["size_mb"].(float64); ok {
				rawSizeMB = sizeMB
				currentSizeMB += sizeMB
			}
		}
		if oneMinTable, ok := tables["1min"].(map[string]interface{}); ok {
			if sizeMB, ok := oneMinTable["size_mb"].(float64); ok {
				oneMinSizeMB = sizeMB
				currentSizeMB += sizeMB
			}
		}
		if fiveMinTable, ok := tables["5min"].(map[string]interface{}); ok {
			if sizeMB, ok := fiveMinTable["size_mb"].(float64); ok {
				fiveMinSizeMB = sizeMB
				currentSizeMB += sizeMB
			}
		}
		if hourlyTable, ok := tables["hourly"].(map[string]interface{}); ok {
			if sizeMB, ok := hourlyTable["size_mb"].(float64); ok {
				hourlySizeMB = sizeMB
				currentSizeMB += sizeMB
			}
		}
		if dailyTable, ok := tables["daily"].(map[string]interface{}); ok {
			if sizeMB, ok := dailyTable["size_mb"].(float64); ok {
				dailySizeMB = sizeMB
				currentSizeMB += sizeMB
			}
		}

		log.Printf("[DEBUG] Table group %s: raw=%.2f, 1min=%.2f, 5min=%.2f, hourly=%.2f, daily=%.2f, total=%.2f\n",
			baseName, rawSizeMB, oneMinSizeMB, fiveMinSizeMB, hourlySizeMB, dailySizeMB, currentSizeMB)

		// Skip if total size is negligible (< 0.01 MB = 10 KB) - these are truly orphan aggregate tables
		if currentSizeMB < 0.01 {
			log.Printf("[DEBUG] Skipping negligible table: %s (current: %.2f MB)\n", baseName, currentSizeMB)
			continue
		}

		// Calculate Target: Raw data will be deleted, all aggregates remain
		targetSizeMB := oneMinSizeMB + fiveMinSizeMB + hourlySizeMB + dailySizeMB
		savingsMB := currentSizeMB - targetSizeMB
		savingsPercent := 0.0
		if currentSizeMB > 0 {
			savingsPercent = (savingsMB / currentSizeMB) * 100
		}

		result = append(result, &TableStorageInfo{
			TableName:       entities.TableName(baseName),
			CurrentSizeMB:   currentSizeMB,
			EstimatedSizeMB: targetSizeMB,
			SavedMB:         savingsMB,
			SavingsPercent:  savingsPercent,
			SizeBytes:       int64(currentSizeMB * 1048576),
			RawSizeMB:       rawSizeMB,
			OneMinSizeMB:    oneMinSizeMB,
			FiveMinSizeMB:   fiveMinSizeMB,
			HourlySizeMB:    hourlySizeMB,
		})
	}

	return result
}

// groupTablesByBaseName groups raw and aggregate tables by their base name.
func groupTablesByBaseName(perTableSizes map[string]interface{}) map[string]map[string]interface{} {
	groups := make(map[string]map[string]interface{})

	for tableName, tableData := range perTableSizes {
		baseName := tableName
		tableType := "raw"

		// Detect table type by suffix (check longest suffixes first)
		if len(tableName) > 11 && tableName[len(tableName)-11:] == "_timeseries" {
			baseName = tableName[:len(tableName)-11]
			tableType = "raw"
		} else if len(tableName) > 7 && tableName[len(tableName)-7:] == "_hourly" {
			baseName = tableName[:len(tableName)-7]
			tableType = "hourly"
		} else if len(tableName) > 6 && tableName[len(tableName)-6:] == "_daily" {
			baseName = tableName[:len(tableName)-6]
			tableType = "daily"
		} else if len(tableName) > 5 && tableName[len(tableName)-5:] == "_5min" {
			baseName = tableName[:len(tableName)-5]
			tableType = "5min"
		} else if len(tableName) > 5 && tableName[len(tableName)-5:] == "_1min" {
			baseName = tableName[:len(tableName)-5]
			tableType = "1min"
		}
		// else: remains as raw (tables without suffix like crowdsec_metrics, security_metrics_common, peer_traffic_metrics)

		if groups[baseName] == nil {
			groups[baseName] = make(map[string]interface{})
		}
		groups[baseName][tableType] = tableData
	}

	return groups
}


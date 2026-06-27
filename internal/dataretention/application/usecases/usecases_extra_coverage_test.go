package usecases

import (
	"context"
	"errors"
	"testing"

	"github.com/hoep/privycs/internal/dataretention/domain/entities"
)

// =========================================================================
// GetActiveConfigUseCase.ExecuteWithMetrics
// =========================================================================

func TestGetActiveConfigUseCase_ExecuteWithMetrics_Success(t *testing.T) {
	config, _ := entities.NewRetentionConfig(entities.PresetBalanced, "test-user")

	mock := &mockRetentionConfigRepoForGetActive{
		getActiveFunc: func(ctx context.Context) (*entities.RetentionConfig, error) {
			return config, nil
		},
	}

	uc := NewGetActiveConfigUseCase(mock)
	out, err := uc.ExecuteWithMetrics(context.Background(), 10000)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}
	if out == nil {
		t.Fatal("Expected output, got nil")
	}
	if out.Config == nil || out.Config.Preset != entities.PresetBalanced {
		t.Errorf("Expected balanced config in output, got %+v", out.Config)
	}
	// Storage reduction should produce a non-negative target and a savings percentage.
	if out.EstimatedSizeMB < 0 {
		t.Errorf("Expected non-negative estimated size, got %d", out.EstimatedSizeMB)
	}
	if out.EstimatedSavingsPercent < 0 || out.EstimatedSavingsPercent > 100 {
		t.Errorf("Expected savings percent in [0,100], got %f", out.EstimatedSavingsPercent)
	}
}

func TestGetActiveConfigUseCase_ExecuteWithMetrics_PropagatesExecuteError(t *testing.T) {
	mock := &mockRetentionConfigRepoForGetActive{
		getActiveFunc: func(ctx context.Context) (*entities.RetentionConfig, error) {
			return nil, errors.New("database connection failed")
		},
	}

	uc := NewGetActiveConfigUseCase(mock)
	out, err := uc.ExecuteWithMetrics(context.Background(), 10000)
	if err == nil {
		t.Fatal("Expected error, got nil")
	}
	if out != nil {
		t.Error("Expected nil output on error")
	}
	if !contains(err.Error(), "failed to get active config") {
		t.Errorf("Expected wrapped repo error, got: %s", err.Error())
	}
}

func TestGetActiveConfigUseCase_ExecuteWithMetrics_DisabledConfigError(t *testing.T) {
	config, _ := entities.NewRetentionConfig(entities.PresetBalanced, "test-user")
	config.Enabled = false

	mock := &mockRetentionConfigRepoForGetActive{
		getActiveFunc: func(ctx context.Context) (*entities.RetentionConfig, error) {
			return config, nil
		},
	}

	uc := NewGetActiveConfigUseCase(mock)
	out, err := uc.ExecuteWithMetrics(context.Background(), 5000)
	if err == nil {
		t.Fatal("Expected error for disabled config, got nil")
	}
	if out != nil {
		t.Error("Expected nil output for disabled config")
	}
}

// =========================================================================
// RecordStorageSnapshotUseCase.getActivePreset / formatActiveConfig
// (these accept interface{} - exercise both nil and non-nil branches)
// =========================================================================

func TestRecordStorageSnapshot_GetActivePreset_Branches(t *testing.T) {
	uc := NewRecordStorageSnapshotUseCase(nil, nil, nil)

	if got := uc.getActivePreset(nil); got != "" {
		t.Errorf("nil config: expected empty preset, got %q", got)
	}

	// Non-nil typed config exercises the second branch (currently still returns "").
	config, _ := entities.NewRetentionConfig(entities.PresetBalanced, "test-user")
	if got := uc.getActivePreset(config); got != "" {
		t.Errorf("non-nil config: expected empty preset (current impl), got %q", got)
	}
}

func TestRecordStorageSnapshot_FormatActiveConfig_Branches(t *testing.T) {
	uc := NewRecordStorageSnapshotUseCase(nil, nil, nil)

	if got := uc.formatActiveConfig(nil); got == nil || len(got) != 0 {
		t.Errorf("nil config: expected empty non-nil map, got %v", got)
	}

	config, _ := entities.NewRetentionConfig(entities.PresetBalanced, "test-user")
	got := uc.formatActiveConfig(config)
	if got == nil || len(got) != 0 {
		t.Errorf("non-nil config: expected empty non-nil map (current impl), got %v", got)
	}
}

func TestRecordStorageSnapshot_GetDB(t *testing.T) {
	uc := NewRecordStorageSnapshotUseCase(nil, nil, nil)
	if uc.GetDB() != nil {
		t.Error("expected nil DB when constructed with nil")
	}
}

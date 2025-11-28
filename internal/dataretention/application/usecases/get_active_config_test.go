package usecases

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/hoep/privycs/internal/dataretention/domain/entities"
)

// Mock Repository for GetActiveConfigUseCase
type mockRetentionConfigRepoForGetActive struct {
	getActiveFunc func(ctx context.Context) (*entities.RetentionConfig, error)
}

func (m *mockRetentionConfigRepoForGetActive) Create(ctx context.Context, config *entities.RetentionConfig) error {
	return nil
}

func (m *mockRetentionConfigRepoForGetActive) GetActive(ctx context.Context) (*entities.RetentionConfig, error) {
	if m.getActiveFunc != nil {
		return m.getActiveFunc(ctx)
	}
	return nil, nil
}

func (m *mockRetentionConfigRepoForGetActive) GetByID(ctx context.Context, id int64) (*entities.RetentionConfig, error) {
	return nil, nil
}

func (m *mockRetentionConfigRepoForGetActive) Update(ctx context.Context, config *entities.RetentionConfig) error {
	return nil
}

func (m *mockRetentionConfigRepoForGetActive) Delete(ctx context.Context, id int64) error {
	return nil
}

func (m *mockRetentionConfigRepoForGetActive) GetHistory(ctx context.Context, limit int) ([]*entities.RetentionConfig, error) {
	return nil, nil
}

func (m *mockRetentionConfigRepoForGetActive) GetByPreset(ctx context.Context, preset entities.Preset) ([]*entities.RetentionConfig, error) {
	return nil, nil
}

func (m *mockRetentionConfigRepoForGetActive) GetDB() *sql.DB {
	return nil
}

func TestGetActiveConfigUseCase_Execute_Success(t *testing.T) {
	config, _ := entities.NewRetentionConfig(entities.PresetBalanced, "test-user")

	mock := &mockRetentionConfigRepoForGetActive{
		getActiveFunc: func(ctx context.Context) (*entities.RetentionConfig, error) {
			return config, nil
		},
	}

	uc := NewGetActiveConfigUseCase(mock)
	result, err := uc.Execute(context.Background())

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if result.Preset != entities.PresetBalanced {
		t.Errorf("Expected preset %s, got %s", entities.PresetBalanced, result.Preset)
	}

	if !result.Enabled {
		t.Error("Expected config to be enabled")
	}
}

func TestGetActiveConfigUseCase_Execute_RepositoryError(t *testing.T) {
	mock := &mockRetentionConfigRepoForGetActive{
		getActiveFunc: func(ctx context.Context) (*entities.RetentionConfig, error) {
			return nil, errors.New("database connection failed")
		},
	}

	uc := NewGetActiveConfigUseCase(mock)
	result, err := uc.Execute(context.Background())

	if err == nil {
		t.Fatal("Expected error, got nil")
	}

	if result != nil {
		t.Error("Expected nil result on error")
	}

	expectedMsg := "failed to get active config"
	if !contains(err.Error(), expectedMsg) {
		t.Errorf("Expected error message to contain '%s', got: %s", expectedMsg, err.Error())
	}
}

func TestGetActiveConfigUseCase_Execute_ConfigDisabled(t *testing.T) {
	config, _ := entities.NewRetentionConfig(entities.PresetBalanced, "test-user")
	config.Enabled = false

	mock := &mockRetentionConfigRepoForGetActive{
		getActiveFunc: func(ctx context.Context) (*entities.RetentionConfig, error) {
			return config, nil
		},
	}

	uc := NewGetActiveConfigUseCase(mock)
	result, err := uc.Execute(context.Background())

	if err == nil {
		t.Fatal("Expected error for disabled config, got nil")
	}

	if result != nil {
		t.Error("Expected nil result for disabled config")
	}

	expectedMsg := "configuration is disabled"
	if !contains(err.Error(), expectedMsg) {
		t.Errorf("Expected error message to contain '%s', got: %s", expectedMsg, err.Error())
	}
}

func TestGetActiveConfigUseCase_Execute_InvalidConfig(t *testing.T) {
	config, _ := entities.NewRetentionConfig(entities.PresetBalanced, "test-user")
	config.RawRetentionHours = 999 // Invalid value (must be 6-48)

	mock := &mockRetentionConfigRepoForGetActive{
		getActiveFunc: func(ctx context.Context) (*entities.RetentionConfig, error) {
			return config, nil
		},
	}

	uc := NewGetActiveConfigUseCase(mock)
	result, err := uc.Execute(context.Background())

	if err == nil {
		t.Fatal("Expected validation error, got nil")
	}

	if result != nil {
		t.Error("Expected nil result for invalid config")
	}

	expectedMsg := "configuration is invalid"
	if !contains(err.Error(), expectedMsg) {
		t.Errorf("Expected error message to contain '%s', got: %s", expectedMsg, err.Error())
	}
}

func TestGetActiveConfigUseCase_Execute_ContextCancellation(t *testing.T) {
	mock := &mockRetentionConfigRepoForGetActive{
		getActiveFunc: func(ctx context.Context) (*entities.RetentionConfig, error) {
			return nil, context.Canceled
		},
	}

	uc := NewGetActiveConfigUseCase(mock)
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	result, err := uc.Execute(ctx)

	if err == nil {
		t.Fatal("Expected context cancellation error, got nil")
	}

	if result != nil {
		t.Error("Expected nil result on context cancellation")
	}
}

func TestGetActiveConfigUseCase_Execute_AllPresets(t *testing.T) {
	presets := []entities.Preset{
		entities.PresetMinimalStorage,
		entities.PresetBalanced,
		entities.PresetCompliance365,
		entities.PresetExtended730,
	}

	for _, preset := range presets {
		t.Run(string(preset), func(t *testing.T) {
			config, _ := entities.NewRetentionConfig(preset, "test-user")

			mock := &mockRetentionConfigRepoForGetActive{
				getActiveFunc: func(ctx context.Context) (*entities.RetentionConfig, error) {
					return config, nil
				},
			}

			uc := NewGetActiveConfigUseCase(mock)
			result, err := uc.Execute(context.Background())

			if err != nil {
				t.Fatalf("Expected no error for preset %s, got: %v", preset, err)
			}

			if result.Preset != preset {
				t.Errorf("Expected preset %s, got %s", preset, result.Preset)
			}
		})
	}
}

// Helper function for string contains check
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

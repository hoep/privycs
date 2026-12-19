package usecases

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/internal/dataretention/domain/entities"
)

// Mock Repository for ApplyPresetUseCase
type mockRetentionConfigRepoForApplyPreset struct {
	db            *sql.DB
	getActiveFunc func(ctx context.Context) (*entities.RetentionConfig, error)
	updateFunc    func(ctx context.Context, config *entities.RetentionConfig) error
	createFunc    func(ctx context.Context, config *entities.RetentionConfig) error
}

func (m *mockRetentionConfigRepoForApplyPreset) Create(ctx context.Context, config *entities.RetentionConfig) error {
	if m.createFunc != nil {
		return m.createFunc(ctx, config)
	}
	return nil
}

func (m *mockRetentionConfigRepoForApplyPreset) GetActive(ctx context.Context) (*entities.RetentionConfig, error) {
	if m.getActiveFunc != nil {
		return m.getActiveFunc(ctx)
	}
	return nil, nil
}

func (m *mockRetentionConfigRepoForApplyPreset) GetByID(ctx context.Context, id int64) (*entities.RetentionConfig, error) {
	return nil, nil
}

func (m *mockRetentionConfigRepoForApplyPreset) Update(ctx context.Context, config *entities.RetentionConfig) error {
	if m.updateFunc != nil {
		return m.updateFunc(ctx, config)
	}
	return nil
}

func (m *mockRetentionConfigRepoForApplyPreset) Delete(ctx context.Context, id int64) error {
	return nil
}

func (m *mockRetentionConfigRepoForApplyPreset) GetHistory(ctx context.Context, limit int) ([]*entities.RetentionConfig, error) {
	return nil, nil
}

func (m *mockRetentionConfigRepoForApplyPreset) GetByPreset(ctx context.Context, preset entities.Preset) ([]*entities.RetentionConfig, error) {
	return nil, nil
}

func (m *mockRetentionConfigRepoForApplyPreset) GetDB() *sql.DB {
	return m.db
}

// presetSideEffectsDB returns a sqlmock DB that accepts the two writes a
// successful preset makes after saving the config: the agent_logs policy
// upsert with the preset's own period, then the aggregation enable.
func presetSideEffectsDB(t *testing.T, preset entities.Preset) *sql.DB {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	mock.ExpectExec(`INSERT INTO data_retention_policies`).
		WithArgs("agent_logs", entities.PresetAgentLogsDays(preset), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(`INSERT INTO data_retention_aggregation_config`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	return db
}

func TestApplyPresetUseCase_Execute_Success(t *testing.T) {
	oldConfig, _ := entities.NewRetentionConfig(entities.PresetBalanced, "old-user")
	oldConfig.ID = 1

	updateCalled := false
	createCalled := false

	mock := &mockRetentionConfigRepoForApplyPreset{
		db: presetSideEffectsDB(t, entities.PresetMinimalStorage),
		getActiveFunc: func(ctx context.Context) (*entities.RetentionConfig, error) {
			return oldConfig, nil
		},
		updateFunc: func(ctx context.Context, config *entities.RetentionConfig) error {
			updateCalled = true
			if config.ID != 1 {
				t.Errorf("Expected update for config ID 1, got %d", config.ID)
			}
			if config.Enabled {
				t.Error("Expected old config to be disabled")
			}
			return nil
		},
		createFunc: func(ctx context.Context, config *entities.RetentionConfig) error {
			createCalled = true
			if config.Preset != entities.PresetMinimalStorage {
				t.Errorf("Expected new preset %s, got %s", entities.PresetMinimalStorage, config.Preset)
			}
			if !config.Enabled {
				t.Error("Expected new config to be enabled")
			}
			config.ID = 2
			return nil
		},
	}

	uc := NewApplyPresetUseCase(mock)
	input := &ApplyPresetInput{
		Preset:       entities.PresetMinimalStorage,
		UpdatedBy:    "test-user",
		ChangeReason: "Switching to minimal storage",
	}

	output, err := uc.Execute(context.Background(), input)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if !updateCalled {
		t.Error("Expected old config to be updated")
	}

	if !createCalled {
		t.Error("Expected new config to be created")
	}

	if output.Config.Preset != entities.PresetMinimalStorage {
		t.Errorf("Expected preset %s, got %s", entities.PresetMinimalStorage, output.Config.Preset)
	}

	if output.PreviousConfig.Preset != entities.PresetBalanced {
		t.Errorf("Expected old preset %s, got %s", entities.PresetBalanced, output.PreviousConfig.Preset)
	}
}

func TestApplyPresetUseCase_Execute_InvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		input *ApplyPresetInput
	}{
		{
			name: "Empty UpdatedBy",
			input: &ApplyPresetInput{
				Preset:       entities.PresetBalanced,
				UpdatedBy:    "",
				ChangeReason: "Test",
			},
		},
		{
			name: "Empty ChangeReason",
			input: &ApplyPresetInput{
				Preset:       entities.PresetBalanced,
				UpdatedBy:    "user",
				ChangeReason: "",
			},
		},
		{
			name: "Invalid Preset",
			input: &ApplyPresetInput{
				Preset:       entities.Preset("invalid_preset"),
				UpdatedBy:    "user",
				ChangeReason: "Test",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &mockRetentionConfigRepoForApplyPreset{}
			uc := NewApplyPresetUseCase(mock)

			output, err := uc.Execute(context.Background(), tt.input)

			if err == nil {
				t.Fatal("Expected validation error, got nil")
			}

			if output != nil {
				t.Error("Expected nil output on validation error")
			}
		})
	}
}

func TestApplyPresetUseCase_Execute_NoExistingConfig(t *testing.T) {
	createCalled := false

	mock := &mockRetentionConfigRepoForApplyPreset{
		db: presetSideEffectsDB(t, entities.PresetBalanced),
		getActiveFunc: func(ctx context.Context) (*entities.RetentionConfig, error) {
			return nil, sql.ErrNoRows
		},
		createFunc: func(ctx context.Context, config *entities.RetentionConfig) error {
			createCalled = true
			config.ID = 1
			return nil
		},
	}

	uc := NewApplyPresetUseCase(mock)
	input := &ApplyPresetInput{
		Preset:       entities.PresetBalanced,
		UpdatedBy:    "test-user",
		ChangeReason: "Initial config",
	}

	output, err := uc.Execute(context.Background(), input)

	if err != nil {
		t.Fatalf("Expected no error when no existing config, got: %v", err)
	}

	if !createCalled {
		t.Error("Expected new config to be created")
	}

	if output.PreviousConfig != nil {
		t.Error("Expected nil old config when no existing config")
	}

	if output.Config.Preset != entities.PresetBalanced {
		t.Errorf("Expected preset %s, got %s", entities.PresetBalanced, output.Config.Preset)
	}
}

func TestApplyPresetUseCase_Execute_GetActiveError(t *testing.T) {
	// When GetActive fails, the use case should still succeed by creating a new config
	// This is the expected behavior - errors getting the active config are tolerated
	// to allow applying a preset even when there's no current config
	mock := &mockRetentionConfigRepoForApplyPreset{
		db: presetSideEffectsDB(t, entities.PresetBalanced),
		getActiveFunc: func(ctx context.Context) (*entities.RetentionConfig, error) {
			return nil, errors.New("database connection failed")
		},
		createFunc: func(ctx context.Context, config *entities.RetentionConfig) error {
			config.ID = 1
			return nil
		},
	}

	uc := NewApplyPresetUseCase(mock)
	input := &ApplyPresetInput{
		Preset:       entities.PresetBalanced,
		UpdatedBy:    "test-user",
		ChangeReason: "Test",
	}

	output, err := uc.Execute(context.Background(), input)

	// Operation should succeed even when GetActive fails
	if err != nil {
		t.Fatalf("Expected success when GetActive fails, got error: %v", err)
	}

	if output == nil {
		t.Fatal("Expected non-nil output")
	}

	if output.Config == nil {
		t.Error("Expected config in output")
	}

	// Previous config should be nil when GetActive fails
	if output.PreviousConfig != nil {
		t.Error("Expected nil previous config when GetActive fails")
	}
}

func TestApplyPresetUseCase_Execute_UpdateError(t *testing.T) {
	oldConfig, _ := entities.NewRetentionConfig(entities.PresetBalanced, "old-user")
	oldConfig.ID = 1

	mock := &mockRetentionConfigRepoForApplyPreset{
		getActiveFunc: func(ctx context.Context) (*entities.RetentionConfig, error) {
			return oldConfig, nil
		},
		updateFunc: func(ctx context.Context, config *entities.RetentionConfig) error {
			return errors.New("update failed")
		},
	}

	uc := NewApplyPresetUseCase(mock)
	input := &ApplyPresetInput{
		Preset:       entities.PresetMinimalStorage,
		UpdatedBy:    "test-user",
		ChangeReason: "Test",
	}

	output, err := uc.Execute(context.Background(), input)

	if err == nil {
		t.Fatal("Expected error, got nil")
	}

	if output != nil {
		t.Error("Expected nil output on error")
	}

	expectedMsg := "failed to update current config"
	if !contains(err.Error(), expectedMsg) {
		t.Errorf("Expected error message to contain '%s', got: %s", expectedMsg, err.Error())
	}
}

func TestApplyPresetUseCase_Execute_CreateError(t *testing.T) {
	oldConfig, _ := entities.NewRetentionConfig(entities.PresetBalanced, "old-user")
	oldConfig.ID = 1

	mock := &mockRetentionConfigRepoForApplyPreset{
		getActiveFunc: func(ctx context.Context) (*entities.RetentionConfig, error) {
			return oldConfig, nil
		},
		updateFunc: func(ctx context.Context, config *entities.RetentionConfig) error {
			return nil
		},
		createFunc: func(ctx context.Context, config *entities.RetentionConfig) error {
			return errors.New("create failed")
		},
	}

	uc := NewApplyPresetUseCase(mock)
	input := &ApplyPresetInput{
		Preset:       entities.PresetMinimalStorage,
		UpdatedBy:    "test-user",
		ChangeReason: "Test",
	}

	output, err := uc.Execute(context.Background(), input)

	if err == nil {
		t.Fatal("Expected error, got nil")
	}

	if output != nil {
		t.Error("Expected nil output on error")
	}

	expectedMsg := "failed to save new config"
	if !contains(err.Error(), expectedMsg) {
		t.Errorf("Expected error message to contain '%s', got: %s", expectedMsg, err.Error())
	}
}

func TestApplyPresetUseCase_Execute_AllPresets(t *testing.T) {
	presets := []entities.Preset{
		entities.PresetMinimalStorage,
		entities.PresetBalanced,
		entities.PresetCompliance365,
		entities.PresetExtended730,
	}

	for _, preset := range presets {
		t.Run(string(preset), func(t *testing.T) {
			oldConfig, _ := entities.NewRetentionConfig(entities.PresetBalanced, "old-user")
			oldConfig.ID = 1

			mock := &mockRetentionConfigRepoForApplyPreset{
				db: presetSideEffectsDB(t, preset),
				getActiveFunc: func(ctx context.Context) (*entities.RetentionConfig, error) {
					return oldConfig, nil
				},
				updateFunc: func(ctx context.Context, config *entities.RetentionConfig) error {
					return nil
				},
				createFunc: func(ctx context.Context, config *entities.RetentionConfig) error {
					config.ID = 2
					return nil
				},
			}

			uc := NewApplyPresetUseCase(mock)
			input := &ApplyPresetInput{
				Preset:       preset,
				UpdatedBy:    "test-user",
				ChangeReason: "Testing preset",
			}

			output, err := uc.Execute(context.Background(), input)

			if err != nil {
				t.Fatalf("Expected no error for preset %s, got: %v", preset, err)
			}

			if output.Config.Preset != preset {
				t.Errorf("Expected preset %s, got %s", preset, output.Config.Preset)
			}
		})
	}
}

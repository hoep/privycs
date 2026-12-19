package usecases

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/internal/dataretention/domain/entities"
)

func newPolicyMock(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db, mock
}

func TestReadAgentLogsRetentionDays(t *testing.T) {
	ctx := context.Background()
	if _, err := readAgentLogsRetentionDays(ctx, nil); err == nil {
		t.Fatal("nil db: want error")
	}

	db, mock := newPolicyMock(t)
	mock.ExpectQuery(`FROM data_retention_policies`).WithArgs("agent_logs").
		WillReturnRows(sqlmock.NewRows([]string{"retention_days"}).AddRow(14))
	if got, err := readAgentLogsRetentionDays(ctx, db); err != nil || got != 14 {
		t.Fatalf("policy row: got %d, %v; want 14", got, err)
	}

	mock.ExpectQuery(`FROM data_retention_policies`).WillReturnError(sql.ErrNoRows)
	if got, err := readAgentLogsRetentionDays(ctx, db); err != nil || got != agentLogsFallbackDays {
		t.Fatalf("no row: got %d, %v; want the cleanup fallback %d", got, err, agentLogsFallbackDays)
	}

	mock.ExpectQuery(`FROM data_retention_policies`).WillReturnError(errors.New("db down"))
	if _, err := readAgentLogsRetentionDays(ctx, db); err == nil {
		t.Fatal("query error: want error")
	}
}

func TestWriteAgentLogsRetentionDays(t *testing.T) {
	ctx := context.Background()
	if err := writeAgentLogsRetentionDays(ctx, nil, 14); err == nil {
		t.Fatal("nil db: want error")
	}
	db, mock := newPolicyMock(t)
	if err := writeAgentLogsRetentionDays(ctx, db, 0); err == nil {
		t.Fatal("0 days: want error (the policy check needs at least 1)")
	}
	mock.ExpectExec(`ON CONFLICT \(table_name\) DO UPDATE`).
		WithArgs("agent_logs", 14, "Agent log entries (14 days)").
		WillReturnResult(sqlmock.NewResult(1, 1))
	if err := writeAgentLogsRetentionDays(ctx, db, 14); err != nil {
		t.Fatalf("write: %v", err)
	}
	mock.ExpectExec(`INSERT INTO data_retention_policies`).WillReturnError(errors.New("db down"))
	if err := writeAgentLogsRetentionDays(ctx, db, 14); err == nil {
		t.Fatal("exec error: want error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// TestApplyPresetUseCase_AgentLogsWriteFails: the config is saved but the
// agent_logs policy is not; the caller must learn that instead of a success.
func TestApplyPresetUseCase_AgentLogsWriteFails(t *testing.T) {
	db, mock := newPolicyMock(t)
	mock.ExpectExec(`INSERT INTO data_retention_policies`).WillReturnError(errors.New("db down"))
	uc := NewApplyPresetUseCase(&mockRetentionConfigRepoForApplyPreset{
		db: db,
		// The real repository reports a missing active row as an error.
		getActiveFunc: func(ctx context.Context) (*entities.RetentionConfig, error) {
			return nil, sql.ErrNoRows
		},
	})
	_, err := uc.Execute(context.Background(), &ApplyPresetInput{
		Preset: entities.PresetBalanced, UpdatedBy: "u", ChangeReason: "r",
	})
	if err == nil || !strings.Contains(err.Error(), "agent_logs") {
		t.Fatalf("got %v, want an agent_logs error", err)
	}
}

func TestGetActiveConfigUseCase_AgentLogsRetentionDays(t *testing.T) {
	db, mock := newPolicyMock(t)
	mock.ExpectQuery(`FROM data_retention_policies`).
		WillReturnRows(sqlmock.NewRows([]string{"retention_days"}).AddRow(7))
	uc := NewGetActiveConfigUseCase(&mockRetentionConfigRepoForApplyPreset{db: db})
	if got, err := uc.AgentLogsRetentionDays(context.Background()); err != nil || got != 7 {
		t.Fatalf("got %d, %v; want 7", got, err)
	}
}

// TestApplyPresetUseCase_KeepsCleanupSchedule: a preset sets retention
// periods only; test mode, on/off and the interval stay the operator's.
func TestApplyPresetUseCase_KeepsCleanupSchedule(t *testing.T) {
	prev, _ := entities.NewRetentionConfig(entities.PresetExtended730, "u")
	prev.ID = 1
	prev.CleanupEnabled = false
	prev.CleanupIntervalHours = 12
	prev.DryRun = true
	var created *entities.RetentionConfig
	uc := NewApplyPresetUseCase(&mockRetentionConfigRepoForApplyPreset{
		db:            presetSideEffectsDB(t, entities.PresetBalanced),
		getActiveFunc: func(ctx context.Context) (*entities.RetentionConfig, error) { return prev, nil },
		createFunc: func(ctx context.Context, c *entities.RetentionConfig) error {
			created = c
			return nil
		},
	})
	if _, err := uc.Execute(context.Background(), &ApplyPresetInput{
		Preset: entities.PresetBalanced, UpdatedBy: "u", ChangeReason: "r",
	}); err != nil {
		t.Fatalf("execute: %v", err)
	}
	if created.CleanupEnabled || created.CleanupIntervalHours != 12 || !created.DryRun {
		t.Fatalf("schedule changed: enabled=%v interval=%d dry_run=%v; want false/12/true",
			created.CleanupEnabled, created.CleanupIntervalHours, created.DryRun)
	}
	if created.HourlyRetentionDays != 90 || created.DailyRetentionDays != 730 {
		t.Fatalf("retention not from preset: hourly=%d daily=%d", created.HourlyRetentionDays, created.DailyRetentionDays)
	}
}

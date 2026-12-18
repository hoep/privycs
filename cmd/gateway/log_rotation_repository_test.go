package main

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

func validLogRotationJSON(t *testing.T) []byte {
	t.Helper()
	c := DefaultLogRotationConfig()
	payload, err := c.ToJSON()
	if err != nil {
		t.Fatal(err)
	}
	return payload
}

// ===== GetLogRotationConfig =====

func TestLogRotationRepo_Get_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewLogRotationRepository(db)
	mock.ExpectQuery(`SELECT desired_state, module_version\s+FROM agent_config_modules`).
		WithArgs("a", logRotationModuleName).
		WillReturnRows(sqlmock.NewRows([]string{"desired_state", "module_version"}).
			AddRow(validLogRotationJSON(t), 3))
	got, err := r.GetLogRotationConfig(context.Background(), "a")
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.Version != 3 {
		t.Errorf("got %+v", got)
	}
}

func TestLogRotationRepo_Get_NoRows(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewLogRotationRepository(db)
	mock.ExpectQuery(`SELECT desired_state`).WillReturnError(sql.ErrNoRows)
	got, err := r.GetLogRotationConfig(context.Background(), "a")
	if err != nil {
		t.Errorf("not-found swallowed: %v", err)
	}
	if got != nil {
		t.Error("expected nil")
	}
}

func TestLogRotationRepo_Get_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewLogRotationRepository(db)
	mock.ExpectQuery(`SELECT desired_state`).WillReturnError(errors.New("boom"))
	if _, err := r.GetLogRotationConfig(context.Background(), "a"); err == nil {
		t.Fatal("expected error")
	}
}

func TestLogRotationRepo_Get_BadJSON(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewLogRotationRepository(db)
	mock.ExpectQuery(`SELECT desired_state`).
		WillReturnRows(sqlmock.NewRows([]string{"desired_state", "module_version"}).
			AddRow([]byte(`!!not json!!`), 1))
	if _, err := r.GetLogRotationConfig(context.Background(), "a"); err == nil {
		t.Fatal("expected unmarshal error")
	}
}

// ===== GetAppliedLogRotationConfig =====

func TestLogRotationRepo_GetApplied_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewLogRotationRepository(db)
	mock.ExpectQuery(`SELECT applied_state, module_version`).
		WithArgs("a", logRotationModuleName).
		WillReturnRows(sqlmock.NewRows([]string{"applied_state", "module_version"}).
			AddRow(string(validLogRotationJSON(t)), 2))
	got, err := r.GetAppliedLogRotationConfig(context.Background(), "a")
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.Version != 2 {
		t.Errorf("got %+v", got)
	}
}

func TestLogRotationRepo_GetApplied_NoRows(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewLogRotationRepository(db)
	mock.ExpectQuery(`SELECT applied_state`).WillReturnError(sql.ErrNoRows)
	got, err := r.GetAppliedLogRotationConfig(context.Background(), "a")
	if err != nil || got != nil {
		t.Errorf("expected (nil, nil), got %+v / %v", got, err)
	}
}

func TestLogRotationRepo_GetApplied_NullState(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewLogRotationRepository(db)
	mock.ExpectQuery(`SELECT applied_state`).
		WillReturnRows(sqlmock.NewRows([]string{"applied_state", "module_version"}).
			AddRow(nil, 1))
	got, err := r.GetAppliedLogRotationConfig(context.Background(), "a")
	if err != nil {
		t.Errorf("null applied -> nil, got %v", err)
	}
	if got != nil {
		t.Errorf("expected nil, got %+v", got)
	}
}

func TestLogRotationRepo_GetApplied_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewLogRotationRepository(db)
	mock.ExpectQuery(`SELECT applied_state`).WillReturnError(errors.New("boom"))
	if _, err := r.GetAppliedLogRotationConfig(context.Background(), "a"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== CreateLogRotationConfig =====

func TestLogRotationRepo_Create_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewLogRotationRepository(db)
	mock.ExpectExec(`INSERT INTO agent_config_modules`).
		WithArgs("a", logRotationModuleName, 1, sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))
	cfg := DefaultLogRotationConfig()
	if err := r.CreateLogRotationConfig(context.Background(), "a", cfg, "alice"); err != nil {
		t.Fatal(err)
	}
	if cfg.Version != 1 || cfg.UpdatedBy != "alice" {
		t.Errorf("cfg not stamped: %+v", cfg)
	}
}

func TestLogRotationRepo_Create_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewLogRotationRepository(db)
	mock.ExpectExec(`INSERT INTO agent_config_modules`).
		WillReturnError(errors.New("boom"))
	if err := r.CreateLogRotationConfig(context.Background(), "a", DefaultLogRotationConfig(), "u"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== UpdateLogRotationConfig =====

func TestLogRotationRepo_Update_FromExisting(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewLogRotationRepository(db)
	mock.ExpectQuery(`SELECT module_version FROM agent_config_modules`).
		WithArgs("a", logRotationModuleName).
		WillReturnRows(sqlmock.NewRows([]string{"module_version"}).AddRow(5))
	mock.ExpectExec(`UPDATE agent_config_modules\s+SET desired_state`).
		WithArgs(sqlmock.AnyArg(), 6, "a", logRotationModuleName).
		WillReturnResult(sqlmock.NewResult(0, 1))
	v, err := r.UpdateLogRotationConfig(context.Background(), "a", DefaultLogRotationConfig(), "alice")
	if err != nil {
		t.Fatal(err)
	}
	if v != 6 {
		t.Errorf("got version %d, want 6", v)
	}
}

func TestLogRotationRepo_Update_CreatesIfMissing(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewLogRotationRepository(db)
	mock.ExpectQuery(`SELECT module_version`).WillReturnError(sql.ErrNoRows)
	mock.ExpectExec(`INSERT INTO agent_config_modules`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	v, err := r.UpdateLogRotationConfig(context.Background(), "a", DefaultLogRotationConfig(), "u")
	if err != nil {
		t.Fatal(err)
	}
	if v != 1 {
		t.Errorf("got %d, want 1", v)
	}
}

func TestLogRotationRepo_Update_SelectError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewLogRotationRepository(db)
	mock.ExpectQuery(`SELECT module_version`).WillReturnError(errors.New("boom"))
	if _, err := r.UpdateLogRotationConfig(context.Background(), "a", DefaultLogRotationConfig(), "u"); err == nil {
		t.Fatal("expected error")
	}
}

func TestLogRotationRepo_Update_NoRowsAffected(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewLogRotationRepository(db)
	mock.ExpectQuery(`SELECT module_version`).
		WillReturnRows(sqlmock.NewRows([]string{"module_version"}).AddRow(1))
	mock.ExpectExec(`UPDATE agent_config_modules`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if _, err := r.UpdateLogRotationConfig(context.Background(), "a", DefaultLogRotationConfig(), "u"); err == nil {
		t.Fatal("expected error")
	}
}

func TestLogRotationRepo_Update_ExecError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewLogRotationRepository(db)
	mock.ExpectQuery(`SELECT module_version`).
		WillReturnRows(sqlmock.NewRows([]string{"module_version"}).AddRow(1))
	mock.ExpectExec(`UPDATE agent_config_modules`).WillReturnError(errors.New("boom"))
	if _, err := r.UpdateLogRotationConfig(context.Background(), "a", DefaultLogRotationConfig(), "u"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== DeleteLogRotationConfig =====

func TestLogRotationRepo_Delete_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewLogRotationRepository(db)
	mock.ExpectExec(`DELETE FROM agent_config_modules WHERE agent_id`).
		WithArgs("a", logRotationModuleName).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.DeleteLogRotationConfig(context.Background(), "a"); err != nil {
		t.Fatal(err)
	}
}

func TestLogRotationRepo_Delete_NotFound(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewLogRotationRepository(db)
	mock.ExpectExec(`DELETE FROM agent_config_modules`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.DeleteLogRotationConfig(context.Background(), "a"); err == nil {
		t.Fatal("expected error")
	}
}

func TestLogRotationRepo_Delete_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewLogRotationRepository(db)
	mock.ExpectExec(`DELETE FROM agent_config_modules`).WillReturnError(errors.New("boom"))
	if err := r.DeleteLogRotationConfig(context.Background(), "a"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== MarkConfigApplied / MarkConfigFailed =====

func TestLogRotationRepo_MarkApplied(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewLogRotationRepository(db)
	mock.ExpectExec(`UPDATE agent_config_modules\s+SET applied_state`).
		WithArgs(sqlmock.AnyArg(), "a", logRotationModuleName, "").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.MarkConfigApplied(context.Background(), "a", DefaultLogRotationConfig()); err != nil {
		t.Fatal(err)
	}
}

// The agent's note (its own log goes to the journal) is kept with "applied".
func TestLogRotationRepo_MarkAppliedWithNote(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewLogRotationRepository(db)
	mock.ExpectExec(`apply_status_message = NULLIF\(\$4, ''\)`).
		WithArgs(sqlmock.AnyArg(), "a", logRotationModuleName, "agent logs to the systemd journal").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.MarkConfigAppliedWithNote(context.Background(), "a", DefaultLogRotationConfig(), "agent logs to the systemd journal"); err != nil {
		t.Fatal(err)
	}
}

func TestLogRotationRepo_MarkApplied_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewLogRotationRepository(db)
	mock.ExpectExec(`UPDATE agent_config_modules`).WillReturnError(errors.New("boom"))
	if err := r.MarkConfigApplied(context.Background(), "a", DefaultLogRotationConfig()); err == nil {
		t.Fatal("expected error")
	}
}

func TestLogRotationRepo_MarkFailed(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewLogRotationRepository(db)
	mock.ExpectExec(`UPDATE agent_config_modules\s+SET status = 'failed'`).
		WithArgs("oops", "a", logRotationModuleName).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.MarkConfigFailed(context.Background(), "a", "oops"); err != nil {
		t.Fatal(err)
	}
}

func TestLogRotationRepo_MarkFailed_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewLogRotationRepository(db)
	mock.ExpectExec(`UPDATE agent_config_modules`).WillReturnError(errors.New("boom"))
	if err := r.MarkConfigFailed(context.Background(), "a", "msg"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== ListAllLogRotationConfigs =====

func TestLogRotationRepo_ListAll_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewLogRotationRepository(db)
	now := time.Now().Truncate(time.Second)
	// agent_hostname, not hostname: the join is against agent_configurations,
	// which is the real agent table. The previous expectation pinned
	// "LEFT JOIN agents a" -- a statement PostgreSQL has never been able to run.
	cols := []string{"agent_id", "agent_hostname", "module_version", "desired_state",
		"applied_state", "status", "last_applied_at", "apply_status_message", "updated_at"}
	rows := sqlmock.NewRows(cols).
		AddRow("a-1", "host-1", 1, string(validLogRotationJSON(t)), nil, "applied", now, nil, now).
		AddRow("a-2", nil, 2, string(validLogRotationJSON(t)), nil, "pending", nil, "warn msg", now)
	mock.ExpectQuery(`FROM agent_config_modules acm\s+LEFT JOIN agent_configurations a`).
		WithArgs(logRotationModuleName).
		WillReturnRows(rows)
	got, err := r.ListAllLogRotationConfigs(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Errorf("got %d, want 2", len(got))
	}
	if got[0].Hostname != "host-1" {
		t.Errorf("hostname not unwrapped")
	}
	if got[1].LastError == nil || *got[1].LastError != "warn msg" {
		t.Errorf("LastError missing")
	}
}

func TestLogRotationRepo_ListAll_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewLogRotationRepository(db)
	mock.ExpectQuery(`FROM agent_config_modules`).WillReturnError(errors.New("boom"))
	if _, err := r.ListAllLogRotationConfigs(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetPendingLogRotationConfigs =====

func TestLogRotationRepo_GetPending_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewLogRotationRepository(db)
	mock.ExpectQuery(`SELECT agent_id FROM agent_config_modules\s+WHERE module_name`).
		WithArgs(logRotationModuleName).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id"}).AddRow("a-1").AddRow("a-2"))
	got, err := r.GetPendingLogRotationConfigs(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Errorf("got %d", len(got))
	}
}

func TestLogRotationRepo_GetPending_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewLogRotationRepository(db)
	mock.ExpectQuery(`SELECT agent_id`).WillReturnError(errors.New("boom"))
	if _, err := r.GetPendingLogRotationConfigs(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

// ===== EnsureDefaultConfig =====

func TestLogRotationRepo_EnsureDefault_Existing(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewLogRotationRepository(db)
	mock.ExpectQuery(`SELECT desired_state`).
		WillReturnRows(sqlmock.NewRows([]string{"desired_state", "module_version"}).
			AddRow(validLogRotationJSON(t), 2))
	got, err := r.EnsureDefaultConfig(context.Background(), "a", "u")
	if err != nil {
		t.Fatal(err)
	}
	if got.Version != 2 {
		t.Error("not existing config")
	}
}

func TestLogRotationRepo_EnsureDefault_New(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewLogRotationRepository(db)
	mock.ExpectQuery(`SELECT desired_state`).WillReturnError(sql.ErrNoRows)
	mock.ExpectExec(`INSERT INTO agent_config_modules`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	got, err := r.EnsureDefaultConfig(context.Background(), "a", "u")
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Fatal("nil after create")
	}
}

func TestLogRotationRepo_EnsureDefault_GetError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewLogRotationRepository(db)
	mock.ExpectQuery(`SELECT desired_state`).WillReturnError(errors.New("boom"))
	if _, err := r.EnsureDefaultConfig(context.Background(), "a", "u"); err == nil {
		t.Fatal("expected error")
	}
}

func TestLogRotationRepo_EnsureDefault_CreateError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewLogRotationRepository(db)
	mock.ExpectQuery(`SELECT desired_state`).WillReturnError(sql.ErrNoRows)
	mock.ExpectExec(`INSERT INTO agent_config_modules`).WillReturnError(errors.New("boom"))
	if _, err := r.EnsureDefaultConfig(context.Background(), "a", "u"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetSyncStatus =====

func TestLogRotationRepo_GetSyncStatus_Mappings(t *testing.T) {
	t.Parallel()
	tests := []struct {
		dbStatus string
		want     string
	}{
		{"applied", "synced"},
		{"pending", "pending"},
		{"failed", "failed"},
		{"unknown_state", "unknown_state"}, // default branch
	}
	for _, tc := range tests {
		t.Run(tc.dbStatus, func(t *testing.T) {
			db, mock := testutil.NewSQLMock(t)
			r := NewLogRotationRepository(db)
			mock.ExpectQuery(`SELECT status FROM agent_config_modules`).
				WithArgs("a", logRotationModuleName).
				WillReturnRows(sqlmock.NewRows([]string{"status"}).AddRow(tc.dbStatus))
			got, err := r.GetSyncStatus(context.Background(), "a")
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestLogRotationRepo_GetSyncStatus_NoRows(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewLogRotationRepository(db)
	mock.ExpectQuery(`SELECT status`).WillReturnError(sql.ErrNoRows)
	got, err := r.GetSyncStatus(context.Background(), "a")
	if err != nil {
		t.Errorf("not-found swallowed: %v", err)
	}
	if got != "" {
		t.Errorf("expected empty, got %q", got)
	}
}

func TestLogRotationRepo_GetSyncStatus_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewLogRotationRepository(db)
	mock.ExpectQuery(`SELECT status`).WillReturnError(errors.New("boom"))
	if _, err := r.GetSyncStatus(context.Background(), "a"); err == nil {
		t.Fatal("expected error")
	}
}

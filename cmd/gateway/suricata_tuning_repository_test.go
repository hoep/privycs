package main

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// validTuningJSON returns a JSON blob compatible with SuricataTuningConfig.
// We use DefaultSuricataTuningConfig+ToJSON to guarantee shape compatibility.
func validTuningJSON(t *testing.T) []byte {
	t.Helper()
	cfg := DefaultSuricataTuningConfig()
	payload, err := cfg.ToJSON()
	if err != nil {
		t.Fatal(err)
	}
	return payload
}

// ===== Get =====

func TestSuricataTuningRepo_Get_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewSuricataTuningRepository(db)

	mock.ExpectQuery(`SELECT desired_state, module_version\s+FROM agent_config_modules`).
		WithArgs("agent-1", suricataTuningModuleName).
		WillReturnRows(sqlmock.NewRows([]string{"desired_state", "module_version"}).
			AddRow(validTuningJSON(t), 3))

	got, err := r.Get(context.Background(), "agent-1")
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Fatal("nil result on happy path")
	}
	if got.Version != 3 {
		t.Errorf("version = %d, want 3", got.Version)
	}
}

func TestSuricataTuningRepo_Get_NotFound(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewSuricataTuningRepository(db)
	mock.ExpectQuery(`SELECT desired_state, module_version`).
		WithArgs("agent-1", suricataTuningModuleName).
		WillReturnError(sql.ErrNoRows)
	got, err := r.Get(context.Background(), "agent-1")
	if err != nil {
		t.Errorf("not-found should swallow error: %v", err)
	}
	if got != nil {
		t.Errorf("not-found should yield nil, got %+v", got)
	}
}

func TestSuricataTuningRepo_Get_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewSuricataTuningRepository(db)
	mock.ExpectQuery(`SELECT desired_state`).WillReturnError(errors.New("boom"))
	if _, err := r.Get(context.Background(), "a"); err == nil {
		t.Fatal("expected error")
	}
}

func TestSuricataTuningRepo_Get_BadJSON(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewSuricataTuningRepository(db)
	mock.ExpectQuery(`SELECT desired_state`).
		WillReturnRows(sqlmock.NewRows([]string{"desired_state", "module_version"}).
			AddRow([]byte(`!!not json!!`), 1))
	if _, err := r.Get(context.Background(), "a"); err == nil {
		t.Fatal("expected unmarshal error")
	}
}

// ===== Create =====

func TestSuricataTuningRepo_Create_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewSuricataTuningRepository(db)
	mock.ExpectExec(`INSERT INTO agent_config_modules`).
		WithArgs("agent-1", suricataTuningModuleName, sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))
	cfg := DefaultSuricataTuningConfig()
	if err := r.Create(context.Background(), "agent-1", cfg, "alice"); err != nil {
		t.Fatal(err)
	}
	if cfg.Version != 1 || cfg.UpdatedBy != "alice" {
		t.Errorf("cfg not stamped: %+v", cfg)
	}
}

func TestSuricataTuningRepo_Create_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewSuricataTuningRepository(db)
	mock.ExpectExec(`INSERT INTO agent_config_modules`).
		WillReturnError(errors.New("constraint violation"))
	if err := r.Create(context.Background(), "a", DefaultSuricataTuningConfig(), "u"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== Update =====

func TestSuricataTuningRepo_Update_FromExisting(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewSuricataTuningRepository(db)

	mock.ExpectQuery(`SELECT module_version FROM agent_config_modules`).
		WithArgs("agent-1", suricataTuningModuleName).
		WillReturnRows(sqlmock.NewRows([]string{"module_version"}).AddRow(5))
	mock.ExpectExec(`UPDATE agent_config_modules\s+SET desired_state`).
		WithArgs(sqlmock.AnyArg(), 6, "agent-1", suricataTuningModuleName).
		WillReturnResult(sqlmock.NewResult(0, 1))

	cfg := DefaultSuricataTuningConfig()
	newVersion, err := r.Update(context.Background(), "agent-1", cfg, "alice")
	if err != nil {
		t.Fatal(err)
	}
	if newVersion != 6 {
		t.Errorf("got version %d, want 6", newVersion)
	}
}

func TestSuricataTuningRepo_Update_CreatesIfMissing(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewSuricataTuningRepository(db)

	mock.ExpectQuery(`SELECT module_version`).
		WithArgs("agent-1", suricataTuningModuleName).
		WillReturnError(sql.ErrNoRows)
	mock.ExpectExec(`INSERT INTO agent_config_modules`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	newVersion, err := r.Update(context.Background(), "agent-1", DefaultSuricataTuningConfig(), "alice")
	if err != nil {
		t.Fatal(err)
	}
	if newVersion != 1 {
		t.Errorf("missing -> Create returns version 1, got %d", newVersion)
	}
}

func TestSuricataTuningRepo_Update_SelectError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewSuricataTuningRepository(db)
	mock.ExpectQuery(`SELECT module_version`).WillReturnError(errors.New("boom"))
	if _, err := r.Update(context.Background(), "a", DefaultSuricataTuningConfig(), "u"); err == nil {
		t.Fatal("expected error")
	}
}

func TestSuricataTuningRepo_Update_UpdateError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewSuricataTuningRepository(db)
	mock.ExpectQuery(`SELECT module_version`).
		WillReturnRows(sqlmock.NewRows([]string{"module_version"}).AddRow(5))
	mock.ExpectExec(`UPDATE agent_config_modules`).
		WillReturnError(errors.New("boom"))
	if _, err := r.Update(context.Background(), "a", DefaultSuricataTuningConfig(), "u"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== MarkApplied / MarkFailed =====

func TestSuricataTuningRepo_MarkApplied(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewSuricataTuningRepository(db)
	mock.ExpectExec(`UPDATE agent_config_modules\s+SET applied_state`).
		WithArgs(sqlmock.AnyArg(), "agent-1", suricataTuningModuleName).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.MarkApplied(context.Background(), "agent-1", DefaultSuricataTuningConfig()); err != nil {
		t.Fatal(err)
	}
}

func TestSuricataTuningRepo_MarkApplied_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewSuricataTuningRepository(db)
	mock.ExpectExec(`UPDATE agent_config_modules`).WillReturnError(errors.New("boom"))
	if err := r.MarkApplied(context.Background(), "a", DefaultSuricataTuningConfig()); err == nil {
		t.Fatal("expected error")
	}
}

func TestSuricataTuningRepo_MarkFailed(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewSuricataTuningRepository(db)
	mock.ExpectExec(`UPDATE agent_config_modules\s+SET status = 'failed'`).
		WithArgs("oops", "agent-1", suricataTuningModuleName).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.MarkFailed(context.Background(), "agent-1", "oops"); err != nil {
		t.Fatal(err)
	}
}

func TestSuricataTuningRepo_MarkFailed_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewSuricataTuningRepository(db)
	mock.ExpectExec(`UPDATE agent_config_modules`).WillReturnError(errors.New("boom"))
	if err := r.MarkFailed(context.Background(), "a", "msg"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== EnsureDefault =====

func TestSuricataTuningRepo_EnsureDefault_Existing(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewSuricataTuningRepository(db)
	mock.ExpectQuery(`SELECT desired_state`).
		WillReturnRows(sqlmock.NewRows([]string{"desired_state", "module_version"}).
			AddRow(validTuningJSON(t), 2))
	got, err := r.EnsureDefault(context.Background(), "a", "u")
	if err != nil {
		t.Fatal(err)
	}
	if got.Version != 2 {
		t.Errorf("expected existing, got %+v", got)
	}
}

func TestSuricataTuningRepo_EnsureDefault_NewRow(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewSuricataTuningRepository(db)
	mock.ExpectQuery(`SELECT desired_state`).WillReturnError(sql.ErrNoRows)
	mock.ExpectExec(`INSERT INTO agent_config_modules`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	got, err := r.EnsureDefault(context.Background(), "a", "u")
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Fatal("nil after create")
	}
}

func TestSuricataTuningRepo_EnsureDefault_GetError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewSuricataTuningRepository(db)
	mock.ExpectQuery(`SELECT desired_state`).WillReturnError(errors.New("boom"))
	if _, err := r.EnsureDefault(context.Background(), "a", "u"); err == nil {
		t.Fatal("expected error")
	}
}

func TestSuricataTuningRepo_EnsureDefault_CreateError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewSuricataTuningRepository(db)
	mock.ExpectQuery(`SELECT desired_state`).WillReturnError(sql.ErrNoRows)
	mock.ExpectExec(`INSERT INTO agent_config_modules`).
		WillReturnError(errors.New("boom"))
	if _, err := r.EnsureDefault(context.Background(), "a", "u"); err == nil {
		t.Fatal("expected error")
	}
}

package persistence

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/internal/dataretention/domain/entities"
	"github.com/hoep/privycs/pkg/testutil"
)

// sqlNoRows returns the canonical no-rows error for use with WillReturnError.
func sqlNoRows() error { return sql.ErrNoRows }

var snapshotColumns = []string{
	"id", "interval_minutes", "enabled", "created_at", "updated_at", "updated_by", "change_reason",
}

func snapshotRow() []driver.Value {
	return []driver.Value{int64(1), 30, true, time.Now(), time.Now(), "admin", ""}
}

func newSnapshotRepo(t *testing.T) (*PostgresSnapshotConfigRepository, sqlmock.Sqlmock) {
	db, mock := testutil.NewSQLMock(t)
	return NewPostgresSnapshotConfigRepository(db).(*PostgresSnapshotConfigRepository), mock
}

func TestPostgresSnapshotConfigRepo_GetActive_Success(t *testing.T) {
	repo, mock := newSnapshotRepo(t)
	mock.ExpectQuery(`FROM data_retention_snapshot_config\s+WHERE enabled = true`).
		WillReturnRows(sqlmock.NewRows(snapshotColumns).AddRow(snapshotRow()...))
	got, err := repo.GetActive(context.Background())
	if err != nil {
		t.Fatalf("GetActive: %v", err)
	}
	if got.IntervalMinutes != 30 {
		t.Fatalf("expected 30, got %d", got.IntervalMinutes)
	}
}

func TestPostgresSnapshotConfigRepo_GetActive_NoRows(t *testing.T) {
	repo, mock := newSnapshotRepo(t)
	mock.ExpectQuery(`FROM data_retention_snapshot_config`).WillReturnError(sqlNoRows())
	if _, err := repo.GetActive(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestPostgresSnapshotConfigRepo_GetActive_DBError(t *testing.T) {
	repo, mock := newSnapshotRepo(t)
	mock.ExpectQuery(`FROM data_retention_snapshot_config`).WillReturnError(errors.New("boom"))
	if _, err := repo.GetActive(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestPostgresSnapshotConfigRepo_Update_Success(t *testing.T) {
	repo, mock := newSnapshotRepo(t)
	cfg, _ := entities.NewSnapshotConfig(30, "admin", "tuning")
	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE data_retention_snapshot_config\s+SET enabled = false`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`INSERT INTO data_retention_snapshot_config`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).AddRow(int64(2), time.Now(), time.Now()))
	mock.ExpectCommit()
	if err := repo.Update(context.Background(), cfg); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if cfg.ID != 2 {
		t.Fatalf("expected ID 2, got %d", cfg.ID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPostgresSnapshotConfigRepo_Update_ValidationError(t *testing.T) {
	repo, _ := newSnapshotRepo(t)
	// IntervalMinutes < 5 fails validation before any DB call.
	cfg := &entities.SnapshotConfig{IntervalMinutes: 1, UpdatedBy: "admin"}
	if err := repo.Update(context.Background(), cfg); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestPostgresSnapshotConfigRepo_Update_DisableError(t *testing.T) {
	repo, mock := newSnapshotRepo(t)
	cfg, _ := entities.NewSnapshotConfig(30, "admin", "x")
	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE data_retention_snapshot_config`).WillReturnError(errors.New("disable failed"))
	mock.ExpectRollback()
	if err := repo.Update(context.Background(), cfg); err == nil {
		t.Fatal("expected error")
	}
}

func TestPostgresSnapshotConfigRepo_Update_InsertError(t *testing.T) {
	repo, mock := newSnapshotRepo(t)
	cfg, _ := entities.NewSnapshotConfig(30, "admin", "x")
	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE data_retention_snapshot_config`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`INSERT INTO data_retention_snapshot_config`).WillReturnError(errors.New("insert failed"))
	mock.ExpectRollback()
	if err := repo.Update(context.Background(), cfg); err == nil {
		t.Fatal("expected error")
	}
}

func TestPostgresSnapshotConfigRepo_GetHistory_Success(t *testing.T) {
	repo, mock := newSnapshotRepo(t)
	mock.ExpectQuery(`FROM data_retention_snapshot_config\s+ORDER BY created_at DESC\s+LIMIT \$1`).
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows(snapshotColumns).AddRow(snapshotRow()...))
	got, err := repo.GetHistory(context.Background(), 5)
	if err != nil {
		t.Fatalf("GetHistory: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("expected 1, got %d", len(got))
	}
}

func TestPostgresSnapshotConfigRepo_GetHistory_Error(t *testing.T) {
	repo, mock := newSnapshotRepo(t)
	mock.ExpectQuery(`FROM data_retention_snapshot_config`).WillReturnError(errors.New("x"))
	if _, err := repo.GetHistory(context.Background(), 5); err == nil {
		t.Fatal("expected error")
	}
}

package persistence

import (
	"context"
	"database/sql/driver"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/internal/dataretention/domain/entities"
	"github.com/hoep/privycs/pkg/testutil"
)

// retentionColumns is the column set returned by the full retention-config SELECT.
var retentionColumns = []string{
	"id", "preset", "raw_retention_hours", "one_min_retention_days",
	"five_min_retention_days", "hourly_retention_days", "daily_retention_days",
	"non_aggregated_retention_days",
	"cleanup_enabled", "cleanup_interval_hours", "dry_run", "enabled",
	"created_at", "updated_at", "updated_by", "change_reason",
	"estimated_size_mb", "estimated_savings_percent",
}

func retentionRow() []driver.Value {
	return []driver.Value{
		int64(1), "balanced", 6, 7,
		30, 90, 730, 90,
		true, 12, false, true,
		time.Now(), time.Now(), "admin", "",
		280, 98.3,
	}
}

// validRetentionConfig builds a config that passes entities.Validate().
func validRetentionConfig() *entities.RetentionConfig {
	c, _ := entities.NewRetentionConfig(entities.PresetBalanced, "admin")
	return c
}

func newRetentionRepo(t *testing.T) (*PostgresRetentionConfigRepository, sqlmock.Sqlmock) {
	db, mock := testutil.NewSQLMock(t)
	return NewPostgresRetentionConfigRepository(db).(*PostgresRetentionConfigRepository), mock
}

func TestPostgresRetentionConfigRepo_Create_Success(t *testing.T) {
	repo, mock := newRetentionRepo(t)
	cfg := validRetentionConfig()
	mock.ExpectQuery(`INSERT INTO data_retention_config`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).AddRow(int64(3), time.Now(), time.Now()))
	if err := repo.Create(context.Background(), cfg); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if cfg.ID != 3 {
		t.Fatalf("expected ID 3, got %d", cfg.ID)
	}
}

func TestPostgresRetentionConfigRepo_Create_ValidationError(t *testing.T) {
	repo, _ := newRetentionRepo(t)
	// Invalid config (zero raw retention hours) -> Validate fails before any DB call.
	cfg := &entities.RetentionConfig{Preset: entities.PresetCustom, UpdatedBy: "admin"}
	if err := repo.Create(context.Background(), cfg); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestPostgresRetentionConfigRepo_Create_DBError(t *testing.T) {
	repo, mock := newRetentionRepo(t)
	cfg := validRetentionConfig()
	mock.ExpectQuery(`INSERT INTO data_retention_config`).WillReturnError(errors.New("boom"))
	if err := repo.Create(context.Background(), cfg); err == nil {
		t.Fatal("expected error")
	}
}

func TestPostgresRetentionConfigRepo_GetActive_Success(t *testing.T) {
	repo, mock := newRetentionRepo(t)
	mock.ExpectQuery(`WHERE enabled = true`).
		WillReturnRows(sqlmock.NewRows(retentionColumns).AddRow(retentionRow()...))
	got, err := repo.GetActive(context.Background())
	if err != nil {
		t.Fatalf("GetActive: %v", err)
	}
	if got.Preset != entities.PresetBalanced {
		t.Fatalf("unexpected preset %s", got.Preset)
	}
}

func TestPostgresRetentionConfigRepo_GetActive_NotFound(t *testing.T) {
	repo, mock := newRetentionRepo(t)
	mock.ExpectQuery(`WHERE enabled = true`).WillReturnError(errs(t))
	if _, err := repo.GetActive(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestPostgresRetentionConfigRepo_GetByID_Success(t *testing.T) {
	repo, mock := newRetentionRepo(t)
	mock.ExpectQuery(`FROM data_retention_config\s+WHERE id = \$1`).
		WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows(retentionColumns).AddRow(retentionRow()...))
	if _, err := repo.GetByID(context.Background(), 1); err != nil {
		t.Fatalf("GetByID: %v", err)
	}
}

func TestPostgresRetentionConfigRepo_GetByID_NoRows(t *testing.T) {
	repo, mock := newRetentionRepo(t)
	mock.ExpectQuery(`FROM data_retention_config`).WillReturnError(sqlNoRows())
	if _, err := repo.GetByID(context.Background(), 1); err == nil {
		t.Fatal("expected error")
	}
}

func TestPostgresRetentionConfigRepo_GetByPreset_Success(t *testing.T) {
	repo, mock := newRetentionRepo(t)
	mock.ExpectQuery(`WHERE preset = \$1`).
		WithArgs("balanced").
		WillReturnRows(sqlmock.NewRows(retentionColumns).AddRow(retentionRow()...))
	got, err := repo.GetByPreset(context.Background(), entities.PresetBalanced)
	if err != nil {
		t.Fatalf("GetByPreset: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("expected 1, got %d", len(got))
	}
}

func TestPostgresRetentionConfigRepo_GetByPreset_Error(t *testing.T) {
	repo, mock := newRetentionRepo(t)
	mock.ExpectQuery(`WHERE preset = \$1`).WillReturnError(errors.New("x"))
	if _, err := repo.GetByPreset(context.Background(), entities.PresetBalanced); err == nil {
		t.Fatal("expected error")
	}
}

func TestPostgresRetentionConfigRepo_Update_Success(t *testing.T) {
	repo, mock := newRetentionRepo(t)
	cfg := validRetentionConfig()
	cfg.ID = 1
	mock.ExpectQuery(`UPDATE data_retention_config`).
		WillReturnRows(sqlmock.NewRows([]string{"updated_at"}).AddRow(time.Now()))
	if err := repo.Update(context.Background(), cfg); err != nil {
		t.Fatalf("Update: %v", err)
	}
}

func TestPostgresRetentionConfigRepo_Update_ValidationError(t *testing.T) {
	repo, _ := newRetentionRepo(t)
	cfg := &entities.RetentionConfig{Preset: entities.PresetCustom, UpdatedBy: "admin"}
	if err := repo.Update(context.Background(), cfg); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestPostgresRetentionConfigRepo_Update_DBError(t *testing.T) {
	repo, mock := newRetentionRepo(t)
	cfg := validRetentionConfig()
	cfg.ID = 1
	mock.ExpectQuery(`UPDATE data_retention_config`).WillReturnError(errors.New("x"))
	if err := repo.Update(context.Background(), cfg); err == nil {
		t.Fatal("expected error")
	}
}

func TestPostgresRetentionConfigRepo_Delete_Success(t *testing.T) {
	repo, mock := newRetentionRepo(t)
	mock.ExpectQuery(`SELECT enabled FROM data_retention_config WHERE id = \$1`).
		WithArgs(int64(5)).
		WillReturnRows(sqlmock.NewRows([]string{"enabled"}).AddRow(false))
	mock.ExpectExec(`DELETE FROM data_retention_config WHERE id = \$1`).
		WithArgs(int64(5)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.Delete(context.Background(), 5); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPostgresRetentionConfigRepo_Delete_ActiveBlocked(t *testing.T) {
	repo, mock := newRetentionRepo(t)
	mock.ExpectQuery(`SELECT enabled FROM data_retention_config WHERE id = \$1`).
		WithArgs(int64(5)).
		WillReturnRows(sqlmock.NewRows([]string{"enabled"}).AddRow(true))
	if err := repo.Delete(context.Background(), 5); err == nil {
		t.Fatal("expected error deleting active config")
	}
}

func TestPostgresRetentionConfigRepo_Delete_NotFound(t *testing.T) {
	repo, mock := newRetentionRepo(t)
	mock.ExpectQuery(`SELECT enabled FROM data_retention_config WHERE id = \$1`).
		WillReturnError(sqlNoRows())
	if err := repo.Delete(context.Background(), 5); err == nil {
		t.Fatal("expected error")
	}
}

func TestPostgresRetentionConfigRepo_GetHistory_Success(t *testing.T) {
	repo, mock := newRetentionRepo(t)
	mock.ExpectQuery(`FROM data_retention_config\s+ORDER BY created_at DESC\s+LIMIT \$1`).
		WithArgs(10).
		WillReturnRows(sqlmock.NewRows(retentionColumns).AddRow(retentionRow()...))
	got, err := repo.GetHistory(context.Background(), 10)
	if err != nil {
		t.Fatalf("GetHistory: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("expected 1, got %d", len(got))
	}
}

func TestPostgresRetentionConfigRepo_GetHistory_Error(t *testing.T) {
	repo, mock := newRetentionRepo(t)
	mock.ExpectQuery(`FROM data_retention_config`).WillReturnError(errors.New("x"))
	if _, err := repo.GetHistory(context.Background(), 10); err == nil {
		t.Fatal("expected error")
	}
}

func TestPostgresRetentionConfigRepo_GetDB(t *testing.T) {
	repo, _ := newRetentionRepo(t)
	if repo.GetDB() == nil {
		t.Fatal("expected non-nil DB")
	}
}

// helpers shared across retention tests.
func errs(t *testing.T) error { t.Helper(); return errors.New("query error") }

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

var tableConfigColumns = []string{
	"id", "table_name", "enabled", "raw_retention_hours", "one_min_retention_days",
	"five_min_retention_days", "hourly_retention_days",
	"collection_frequency_per_min", "current_size_mb", "estimated_size_mb",
	"created_at", "updated_at",
}

func tableConfigRow() []driver.Value {
	return []driver.Value{
		int64(1), "peer_traffic_metrics", true, 6, 7,
		30, 0,
		120, 50, 10,
		time.Now(), time.Now(),
	}
}

func newTableConfigRepo(t *testing.T) (*PostgresTableConfigRepository, sqlmock.Sqlmock) {
	db, mock := testutil.NewSQLMock(t)
	return NewPostgresTableConfigRepository(db).(*PostgresTableConfigRepository), mock
}

func validTableConfig() *entities.TableConfig {
	c, _ := entities.NewTableConfig(entities.TablePeerTraffic, 120)
	c.CurrentSizeMB = 50
	c.EstimatedSizeMB = 10
	return c
}

func TestPostgresTableConfigRepo_Create_Success(t *testing.T) {
	repo, mock := newTableConfigRepo(t)
	cfg := validTableConfig()
	mock.ExpectQuery(`INSERT INTO data_retention_table_config`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).AddRow(int64(2), time.Now(), time.Now()))
	if err := repo.Create(context.Background(), cfg); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if cfg.ID != 2 {
		t.Fatalf("expected ID 2, got %d", cfg.ID)
	}
}

func TestPostgresTableConfigRepo_Create_Error(t *testing.T) {
	repo, mock := newTableConfigRepo(t)
	mock.ExpectQuery(`INSERT INTO data_retention_table_config`).WillReturnError(errors.New("boom"))
	if err := repo.Create(context.Background(), validTableConfig()); err == nil {
		t.Fatal("expected error")
	}
}

func TestPostgresTableConfigRepo_GetByTableName_Success(t *testing.T) {
	repo, mock := newTableConfigRepo(t)
	mock.ExpectQuery(`WHERE table_name = \$1`).
		WithArgs("peer_traffic_metrics").
		WillReturnRows(sqlmock.NewRows(tableConfigColumns).AddRow(tableConfigRow()...))
	got, err := repo.GetByTableName(context.Background(), entities.TablePeerTraffic)
	if err != nil {
		t.Fatalf("GetByTableName: %v", err)
	}
	if got.TableName != entities.TablePeerTraffic {
		t.Fatalf("unexpected table %s", got.TableName)
	}
}

func TestPostgresTableConfigRepo_GetByTableName_NoRows(t *testing.T) {
	repo, mock := newTableConfigRepo(t)
	mock.ExpectQuery(`WHERE table_name = \$1`).WillReturnError(sqlNoRows())
	if _, err := repo.GetByTableName(context.Background(), entities.TablePeerTraffic); err == nil {
		t.Fatal("expected error")
	}
}

func TestPostgresTableConfigRepo_GetAll_Success(t *testing.T) {
	repo, mock := newTableConfigRepo(t)
	mock.ExpectQuery(`FROM data_retention_table_config\s+ORDER BY current_size_mb DESC`).
		WillReturnRows(sqlmock.NewRows(tableConfigColumns).AddRow(tableConfigRow()...))
	got, err := repo.GetAll(context.Background())
	if err != nil {
		t.Fatalf("GetAll: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("expected 1, got %d", len(got))
	}
}

func TestPostgresTableConfigRepo_GetAll_Error(t *testing.T) {
	repo, mock := newTableConfigRepo(t)
	mock.ExpectQuery(`FROM data_retention_table_config`).WillReturnError(errors.New("x"))
	if _, err := repo.GetAll(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestPostgresTableConfigRepo_GetEnabled_Success(t *testing.T) {
	repo, mock := newTableConfigRepo(t)
	mock.ExpectQuery(`WHERE enabled = true\s+ORDER BY current_size_mb DESC`).
		WillReturnRows(sqlmock.NewRows(tableConfigColumns).AddRow(tableConfigRow()...))
	if _, err := repo.GetEnabled(context.Background()); err != nil {
		t.Fatalf("GetEnabled: %v", err)
	}
}

func TestPostgresTableConfigRepo_Update_Success(t *testing.T) {
	repo, mock := newTableConfigRepo(t)
	cfg := validTableConfig()
	mock.ExpectQuery(`UPDATE data_retention_table_config`).
		WillReturnRows(sqlmock.NewRows([]string{"updated_at"}).AddRow(time.Now()))
	if err := repo.Update(context.Background(), cfg); err != nil {
		t.Fatalf("Update: %v", err)
	}
}

func TestPostgresTableConfigRepo_Update_Error(t *testing.T) {
	repo, mock := newTableConfigRepo(t)
	mock.ExpectQuery(`UPDATE data_retention_table_config`).WillReturnError(errors.New("x"))
	if err := repo.Update(context.Background(), validTableConfig()); err == nil {
		t.Fatal("expected error")
	}
}

func TestPostgresTableConfigRepo_UpdateSize_Success(t *testing.T) {
	repo, mock := newTableConfigRepo(t)
	mock.ExpectExec(`UPDATE data_retention_table_config\s+SET current_size_mb = \$1`).
		WithArgs(100, 20, "peer_traffic_metrics").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.UpdateSize(context.Background(), entities.TablePeerTraffic, 100, 20); err != nil {
		t.Fatalf("UpdateSize: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPostgresTableConfigRepo_UpdateSize_Error(t *testing.T) {
	repo, mock := newTableConfigRepo(t)
	mock.ExpectExec(`UPDATE data_retention_table_config`).WillReturnError(errors.New("x"))
	if err := repo.UpdateSize(context.Background(), entities.TablePeerTraffic, 1, 1); err == nil {
		t.Fatal("expected error")
	}
}

func TestPostgresTableConfigRepo_Delete_Success(t *testing.T) {
	repo, mock := newTableConfigRepo(t)
	mock.ExpectExec(`DELETE FROM data_retention_table_config WHERE table_name = \$1`).
		WithArgs("peer_traffic_metrics").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.Delete(context.Background(), entities.TablePeerTraffic); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPostgresTableConfigRepo_Delete_Error(t *testing.T) {
	repo, mock := newTableConfigRepo(t)
	mock.ExpectExec(`DELETE FROM data_retention_table_config`).WillReturnError(errors.New("x"))
	if err := repo.Delete(context.Background(), entities.TablePeerTraffic); err == nil {
		t.Fatal("expected error")
	}
}

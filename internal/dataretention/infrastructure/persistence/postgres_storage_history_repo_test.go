package persistence

import (
	"context"
	"database/sql/driver"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/internal/dataretention/domain/repositories"
	"github.com/hoep/privycs/pkg/testutil"
)

var storageColumns = []string{
	"id", "snapshot_date", "total_size_bytes", "total_size_mb",
	"raw_size_bytes", "one_min_size_bytes", "five_min_size_bytes",
	"hourly_size_bytes", "daily_size_bytes",
	"per_table_sizes", "active_preset", "active_config", "created_at",
}

func storageRow() []driver.Value {
	return []driver.Value{
		int64(1), time.Now(), int64(1000), 1,
		int64(500), int64(100), int64(80),
		int64(60), int64(40),
		[]byte(`{}`), "balanced", []byte(`{}`), time.Now(),
	}
}

func newStorageRepo(t *testing.T) (*PostgresStorageHistoryRepository, sqlmock.Sqlmock) {
	db, mock := testutil.NewSQLMock(t)
	return NewPostgresStorageHistoryRepository(db).(*PostgresStorageHistoryRepository), mock
}

func TestPostgresStorageHistoryRepo_Create_Success(t *testing.T) {
	repo, mock := newStorageRepo(t)
	snap := &repositories.StorageSnapshot{
		SnapshotDate:  time.Now(),
		PerTableSizes: map[string]interface{}{"t1": 5},
		ActiveConfig:  map[string]interface{}{"preset": "balanced"},
		ActivePreset:  "balanced",
	}
	mock.ExpectQuery(`INSERT INTO data_retention_storage_history`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "total_size_mb", "created_at"}).AddRow(int64(4), 1, time.Now()))
	if err := repo.Create(context.Background(), snap); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if snap.ID != 4 {
		t.Fatalf("expected ID 4, got %d", snap.ID)
	}
}

func TestPostgresStorageHistoryRepo_Create_Error(t *testing.T) {
	repo, mock := newStorageRepo(t)
	snap := &repositories.StorageSnapshot{SnapshotDate: time.Now()}
	mock.ExpectQuery(`INSERT INTO data_retention_storage_history`).WillReturnError(errors.New("boom"))
	if err := repo.Create(context.Background(), snap); err == nil {
		t.Fatal("expected error")
	}
}

func TestPostgresStorageHistoryRepo_GetLatest_Success(t *testing.T) {
	repo, mock := newStorageRepo(t)
	mock.ExpectQuery(`FROM data_retention_storage_history\s+ORDER BY id DESC`).
		WillReturnRows(sqlmock.NewRows(storageColumns).AddRow(storageRow()...))
	got, err := repo.GetLatest(context.Background())
	if err != nil {
		t.Fatalf("GetLatest: %v", err)
	}
	if got.ActivePreset != "balanced" {
		t.Fatalf("unexpected preset %s", got.ActivePreset)
	}
}

func TestPostgresStorageHistoryRepo_GetLatest_NotFound(t *testing.T) {
	repo, mock := newStorageRepo(t)
	mock.ExpectQuery(`FROM data_retention_storage_history`).WillReturnError(sqlNoRows())
	if _, err := repo.GetLatest(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestPostgresStorageHistoryRepo_GetByDate_Success(t *testing.T) {
	repo, mock := newStorageRepo(t)
	mock.ExpectQuery(`WHERE snapshot_date = \$1`).
		WithArgs(time.Now().Format("2006-01-02")).
		WillReturnRows(sqlmock.NewRows(storageColumns).AddRow(storageRow()...))
	if _, err := repo.GetByDate(context.Background(), time.Now()); err != nil {
		t.Fatalf("GetByDate: %v", err)
	}
}

func TestPostgresStorageHistoryRepo_GetByDate_Error(t *testing.T) {
	repo, mock := newStorageRepo(t)
	mock.ExpectQuery(`WHERE snapshot_date = \$1`).WillReturnError(errors.New("x"))
	if _, err := repo.GetByDate(context.Background(), time.Now()); err == nil {
		t.Fatal("expected error")
	}
}

func TestPostgresStorageHistoryRepo_GetTrend_Success(t *testing.T) {
	repo, mock := newStorageRepo(t)
	mock.ExpectQuery(`WHERE snapshot_date >= \$1 AND snapshot_date <= \$2`).
		WillReturnRows(sqlmock.NewRows(storageColumns).AddRow(storageRow()...))
	got, err := repo.GetTrend(context.Background(), time.Now().Add(-24*time.Hour), time.Now())
	if err != nil {
		t.Fatalf("GetTrend: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("expected 1, got %d", len(got))
	}
}

func TestPostgresStorageHistoryRepo_GetTrend_Error(t *testing.T) {
	repo, mock := newStorageRepo(t)
	mock.ExpectQuery(`FROM data_retention_storage_history`).WillReturnError(errors.New("x"))
	if _, err := repo.GetTrend(context.Background(), time.Now(), time.Now()); err == nil {
		t.Fatal("expected error")
	}
}

func TestPostgresStorageHistoryRepo_GetLast30Days_Success(t *testing.T) {
	repo, mock := newStorageRepo(t)
	mock.ExpectQuery(`WHERE snapshot_date >= \$1 AND snapshot_date <= \$2`).
		WillReturnRows(sqlmock.NewRows(storageColumns).AddRow(storageRow()...))
	if _, err := repo.GetLast30Days(context.Background()); err != nil {
		t.Fatalf("GetLast30Days: %v", err)
	}
}

package http

// Tests for the StorageHandler HTTP methods (RecordSnapshot, GetStorageHistory,
// GetSnapshotConfig, UpdateSnapshotConfig).
//
// NewStorageHandler builds concrete Postgres repositories around a *sql.DB, so
// we drive the handlers with a sqlmock-backed DB. No real database or network
// is touched; sqlmock matches the repository queries and returns canned rows
// or errors.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// newStorageHandlerMock returns a StorageHandler wired to a sqlmock DB plus the
// mock controller for setting expectations.
func newStorageHandlerMock(t *testing.T) (*StorageHandler, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return NewStorageHandler(db), mock
}

func storageRequest(t *testing.T, fn http.HandlerFunc, method, body string) *httptest.ResponseRecorder {
	t.Helper()
	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, "/x", nil)
	} else {
		r = httptest.NewRequest(method, "/x", bytes.NewBufferString(body))
	}
	w := httptest.NewRecorder()
	fn(w, r)
	return w
}

// snapshotConfigCols are the columns returned by SnapshotConfig GetActive.
var snapshotConfigCols = []string{
	"id", "interval_minutes", "enabled", "created_at", "updated_at", "updated_by", "change_reason",
}

// ===== OPTIONS preflight for all four StorageHandler endpoints =====

func TestStorageHandlers_OPTIONS(t *testing.T) {
	t.Parallel()
	h, _ := newStorageHandlerMock(t)
	handlers := map[string]http.HandlerFunc{
		"RecordSnapshot":       h.RecordSnapshot,
		"GetStorageHistory":    h.GetStorageHistory,
		"GetSnapshotConfig":    h.GetSnapshotConfig,
		"UpdateSnapshotConfig": h.UpdateSnapshotConfig,
	}
	for name, fn := range handlers {
		t.Run(name, func(t *testing.T) {
			w := storageRequest(t, fn, http.MethodOptions, "")
			if w.Code != http.StatusOK {
				t.Errorf("%s OPTIONS -> %d, want 200", name, w.Code)
			}
		})
	}
}

// ===== GetSnapshotConfig =====

func TestGetSnapshotConfig_Happy(t *testing.T) {
	t.Parallel()
	h, mock := newStorageHandlerMock(t)

	now := time.Now()
	mock.ExpectQuery("FROM data_retention_snapshot_config").
		WillReturnRows(sqlmock.NewRows(snapshotConfigCols).
			AddRow(int64(1), 60, true, now, now, "admin", "initial"))
	// Last-snapshot lookup.
	mock.ExpectQuery("FROM data_retention_storage_history").
		WillReturnRows(sqlmock.NewRows([]string{"created_at"}).AddRow(now))

	w := storageRequest(t, h.GetSnapshotConfig, http.MethodGet, "")
	if w.Code != http.StatusOK {
		t.Fatalf("GetSnapshotConfig -> %d, want 200; body=%q", w.Code, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	if !regexp.MustCompile(`"interval_minutes"\s*:\s*60`).MatchString(w.Body.String()) {
		t.Errorf("body missing interval_minutes=60: %q", w.Body.String())
	}
}

func TestGetSnapshotConfig_NoLastSnapshot(t *testing.T) {
	t.Parallel()
	h, mock := newStorageHandlerMock(t)

	now := time.Now()
	mock.ExpectQuery("FROM data_retention_snapshot_config").
		WillReturnRows(sqlmock.NewRows(snapshotConfigCols).
			AddRow(int64(1), 30, true, now, now, "admin", ""))
	// No history rows -> Scan returns ErrNoRows, lastSnapshotAt stays nil.
	mock.ExpectQuery("FROM data_retention_storage_history").
		WillReturnRows(sqlmock.NewRows([]string{"created_at"}))

	w := storageRequest(t, h.GetSnapshotConfig, http.MethodGet, "")
	if w.Code != http.StatusOK {
		t.Fatalf("GetSnapshotConfig -> %d, want 200; body=%q", w.Code, w.Body.String())
	}
}

func TestGetSnapshotConfig_ConfigError(t *testing.T) {
	t.Parallel()
	h, mock := newStorageHandlerMock(t)

	mock.ExpectQuery("FROM data_retention_snapshot_config").
		WillReturnError(sqlmock.ErrCancelled)

	w := storageRequest(t, h.GetSnapshotConfig, http.MethodGet, "")
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("GetSnapshotConfig config error -> %d, want 500; body=%q", w.Code, w.Body.String())
	}
}

// ===== UpdateSnapshotConfig =====

func TestUpdateSnapshotConfig_BadJSON(t *testing.T) {
	t.Parallel()
	h, _ := newStorageHandlerMock(t)

	w := storageRequest(t, h.UpdateSnapshotConfig, http.MethodPut, "not-json")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("UpdateSnapshotConfig bad JSON -> %d, want 400", w.Code)
	}
}

func TestUpdateSnapshotConfig_ValidationError(t *testing.T) {
	t.Parallel()
	h, mock := newStorageHandlerMock(t)

	// GetActive is called first for the old config; return no rows so oldConfig is nil.
	mock.ExpectQuery("FROM data_retention_snapshot_config").
		WillReturnRows(sqlmock.NewRows(snapshotConfigCols))

	// interval below the 5-minute minimum -> entities.NewSnapshotConfig fails -> 400.
	body := `{"interval_minutes":1,"updated_by":"admin","change_reason":"too low"}`
	w := storageRequest(t, h.UpdateSnapshotConfig, http.MethodPut, body)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("UpdateSnapshotConfig invalid interval -> %d, want 400; body=%q", w.Code, w.Body.String())
	}
}

func TestUpdateSnapshotConfig_Happy(t *testing.T) {
	t.Parallel()
	h, mock := newStorageHandlerMock(t)

	now := time.Now()
	// Old config lookup.
	mock.ExpectQuery("FROM data_retention_snapshot_config").
		WillReturnRows(sqlmock.NewRows(snapshotConfigCols).
			AddRow(int64(1), 60, true, now, now, "admin", "old"))
	// repo.Update runs in a transaction: disable old, insert new (RETURNING).
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE data_retention_snapshot_config").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("INSERT INTO data_retention_snapshot_config").
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
			AddRow(int64(2), now, now))
	mock.ExpectCommit()

	body := `{"interval_minutes":30,"updated_by":"admin","change_reason":"faster"}`
	w := storageRequest(t, h.UpdateSnapshotConfig, http.MethodPut, body)
	if w.Code != http.StatusOK {
		t.Fatalf("UpdateSnapshotConfig -> %d, want 200; body=%q", w.Code, w.Body.String())
	}
	if !regexp.MustCompile(`"new_interval"\s*:\s*30`).MatchString(w.Body.String()) {
		t.Errorf("body missing new_interval=30: %q", w.Body.String())
	}
}

func TestUpdateSnapshotConfig_UpdateError(t *testing.T) {
	t.Parallel()
	h, mock := newStorageHandlerMock(t)

	now := time.Now()
	mock.ExpectQuery("FROM data_retention_snapshot_config").
		WillReturnRows(sqlmock.NewRows(snapshotConfigCols).
			AddRow(int64(1), 60, true, now, now, "admin", "old"))
	// Transaction begins then the disable Exec fails -> repo.Update returns error -> 500.
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE data_retention_snapshot_config").
		WillReturnError(sqlmock.ErrCancelled)
	mock.ExpectRollback()

	body := `{"interval_minutes":30,"updated_by":"admin","change_reason":"faster"}`
	w := storageRequest(t, h.UpdateSnapshotConfig, http.MethodPut, body)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("UpdateSnapshotConfig update error -> %d, want 500; body=%q", w.Code, w.Body.String())
	}
}

func TestUpdateSnapshotConfig_WithEnabledFlag(t *testing.T) {
	t.Parallel()
	h, mock := newStorageHandlerMock(t)

	now := time.Now()
	mock.ExpectQuery("FROM data_retention_snapshot_config").
		WillReturnRows(sqlmock.NewRows(snapshotConfigCols).
			AddRow(int64(1), 60, true, now, now, "admin", "old"))
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE data_retention_snapshot_config").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("INSERT INTO data_retention_snapshot_config").
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
			AddRow(int64(2), now, now))
	mock.ExpectCommit()

	// enabled explicitly set false -> exercises the req.Enabled != nil branch.
	body := `{"interval_minutes":45,"enabled":false,"updated_by":"admin","change_reason":"disable"}`
	w := storageRequest(t, h.UpdateSnapshotConfig, http.MethodPut, body)
	if w.Code != http.StatusOK {
		t.Fatalf("UpdateSnapshotConfig enabled flag -> %d, want 200; body=%q", w.Code, w.Body.String())
	}
	if !regexp.MustCompile(`"new_enabled"\s*:\s*false`).MatchString(w.Body.String()) {
		t.Errorf("body should report new_enabled=false: %q", w.Body.String())
	}
}

// ===== GetStorageHistory =====

// storageHistoryCols mirrors the 13-column SELECT in GetTrend.
var storageHistoryCols = []string{
	"id", "snapshot_date", "total_size_bytes", "total_size_mb",
	"raw_size_bytes", "one_min_size_bytes", "five_min_size_bytes", "hourly_size_bytes",
	"daily_size_bytes", "per_table_sizes", "active_preset", "active_config", "created_at",
}

func TestGetStorageHistory_Empty(t *testing.T) {
	t.Parallel()
	h, mock := newStorageHandlerMock(t)

	// No snapshots -> no trend, empty snapshots array.
	mock.ExpectQuery("FROM data_retention_storage_history").
		WillReturnRows(sqlmock.NewRows(storageHistoryCols))

	w := storageRequest(t, h.GetStorageHistory, http.MethodGet, "")
	if w.Code != http.StatusOK {
		t.Fatalf("GetStorageHistory empty -> %d, want 200; body=%q", w.Code, w.Body.String())
	}
	if !regexp.MustCompile(`"snapshots"`).MatchString(w.Body.String()) {
		t.Errorf("body should contain snapshots key: %q", w.Body.String())
	}
}

func TestGetStorageHistory_WithTrend(t *testing.T) {
	t.Parallel()
	h, mock := newStorageHandlerMock(t)

	now := time.Now()
	perTable := []byte(`{"peer_traffic_metrics":{"size_mb":80.0},"peer_traffic_metrics_1min":{"size_mb":20.0}}`)
	activeCfg := []byte(`{}`)
	rows := sqlmock.NewRows(storageHistoryCols).
		AddRow(int64(1), now.AddDate(0, 0, -2), int64(100*1048576), 100,
			int64(80*1048576), int64(0), int64(0), int64(0), int64(0),
			perTable, "balanced", activeCfg, now.AddDate(0, 0, -2)).
		AddRow(int64(2), now, int64(150*1048576), 150,
			int64(120*1048576), int64(0), int64(0), int64(0), int64(0),
			perTable, "balanced", activeCfg, now)
	mock.ExpectQuery("FROM data_retention_storage_history").WillReturnRows(rows)

	w := storageRequest(t, h.GetStorageHistory, http.MethodGet, "")
	if w.Code != http.StatusOK {
		t.Fatalf("GetStorageHistory trend -> %d, want 200; body=%q", w.Code, w.Body.String())
	}
	// Two snapshots -> trend block present.
	if !regexp.MustCompile(`"trend"`).MatchString(w.Body.String()) {
		t.Errorf("body should contain trend block: %q", w.Body.String())
	}
	if !regexp.MustCompile(`"growth_rate_mb_per_day"`).MatchString(w.Body.String()) {
		t.Errorf("trend should report growth_rate_mb_per_day: %q", w.Body.String())
	}
}

func TestGetStorageHistory_QueryError(t *testing.T) {
	t.Parallel()
	h, mock := newStorageHandlerMock(t)

	mock.ExpectQuery("FROM data_retention_storage_history").
		WillReturnError(sqlmock.ErrCancelled)

	w := storageRequest(t, h.GetStorageHistory, http.MethodGet, "")
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("GetStorageHistory query error -> %d, want 500; body=%q", w.Code, w.Body.String())
	}
}

// ===== RecordSnapshot error path =====

func TestRecordSnapshot_Error(t *testing.T) {
	t.Parallel()
	h, mock := newStorageHandlerMock(t)

	// The record use case begins by querying the active retention config; make
	// that fail so RecordSnapshot reaches its 500 error branch without needing
	// to model the whole snapshot-recording pipeline.
	mock.ExpectQuery(".*").WillReturnError(sqlmock.ErrCancelled)

	w := storageRequest(t, h.RecordSnapshot, http.MethodPost, "")
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("RecordSnapshot error -> %d, want 500; body=%q", w.Code, w.Body.String())
	}
}

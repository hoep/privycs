package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// waitOperation polls the operations registry until opKey leaves "running".
func waitOperation(t *testing.T, opKey string) *RunningOperation {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if op, ok := getRunningOperations()[opKey]; ok && op.Status != "running" {
			return op
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("operation %s did not finish", opKey)
	return nil
}

// The background VACUUM must outlive the request. It used to run on
// r.Context(), which is cancelled once the handler returns, so lib/pq
// cancelled the VACUUM right after it began.
func TestHandleRunVacuum_SurvivesRequestEnd(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()
	mock.ExpectExec(`VACUUM`).WillDelayFor(100 * time.Millisecond).WillReturnResult(sqlmock.NewResult(0, 0))

	h := NewDBMaintenanceAPIHandler(func() *sql.DB { return db })
	ctx, cancel := context.WithCancel(context.Background())
	req := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(`{"full":false,"analyze":true}`)).WithContext(ctx)
	w := httptest.NewRecorder()
	h.HandleRunVacuum(w, req)
	cancel() // the request is over, as net/http does after ServeHTTP

	op := waitOperation(t, "vacuum")
	if op.Status != "completed" {
		t.Fatalf("VACUUM status %q (%s), want completed", op.Status, op.Error)
	}
}

// A partly rejected autovacuum update must not answer 2xx; 206 made the
// page show "saved".
func TestHandleUpdateAutovacuumConfig_PartialFailureIsError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()
	mock.MatchExpectationsInOrder(false)
	mock.ExpectExec(`ALTER SYSTEM SET autovacuum_vacuum_threshold`).WillReturnError(errors.New("permission denied"))
	for i := 0; i < 4; i++ {
		mock.ExpectExec(`ALTER SYSTEM SET`).WillReturnResult(sqlmock.NewResult(0, 0))
	}
	mock.ExpectExec(`SELECT pg_reload_conf\(\)`).WillReturnResult(sqlmock.NewResult(0, 0))

	h := NewDBMaintenanceAPIHandler(func() *sql.DB { return db })
	body := `{"autovacuum_vacuum_threshold":50,"autovacuum_analyze_threshold":50,` +
		`"autovacuum_vacuum_scale_factor":0.2,"autovacuum_analyze_scale_factor":0.1,"autovacuum_naptime":60}`
	w := httptest.NewRecorder()
	h.HandleUpdateAutovacuumConfig(w, httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(body)))
	if w.Code < 400 {
		t.Fatalf("status %d, want an error status", w.Code)
	}
}

func TestScheduledMaintenance_SingleRun(t *testing.T) {
	worker := &ScheduledMaintenanceWorker{}
	worker.runMu.Lock()
	if worker.startRunInBackground() {
		t.Fatal("second run started while one is running")
	}
	worker.runMu.Unlock()
}

func TestHandleRunScheduledNow_AlreadyRunning_409(t *testing.T) {
	worker := GetScheduledMaintenanceWorker(nil)
	worker.runMu.Lock()
	defer worker.runMu.Unlock()
	h := NewDBMaintenanceAPIHandler(func() *sql.DB { return nil })
	w := httptest.NewRecorder()
	h.HandleRunScheduledNow(w, httptest.NewRequest(http.MethodPost, "/x", nil))
	if w.Code != http.StatusConflict {
		t.Fatalf("status %d, want 409", w.Code)
	}
}

// A changed interval applies from the last run instead of waiting for the
// next run planned with the old interval.
func TestScheduledMaintenance_IntervalChangeReplans(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()
	mock.ExpectExec(`UPDATE scheduled_maintenance_config SET`).WillReturnResult(sqlmock.NewResult(0, 1))

	last := time.Now().Add(-2 * time.Hour)
	worker := &ScheduledMaintenanceWorker{db: db, config: ScheduledMaintenanceConfig{
		Enabled: true, IntervalHours: 24, LastRun: last, NextRun: last.Add(24 * time.Hour),
	}}
	if err := worker.UpdateConfig(ScheduledMaintenanceConfig{Enabled: true, IntervalHours: 6}); err != nil {
		t.Fatalf("update: %v", err)
	}
	if got, want := worker.GetConfig().NextRun, last.Add(6*time.Hour); !got.Equal(want) {
		t.Fatalf("next run %v, want %v", got, want)
	}
}

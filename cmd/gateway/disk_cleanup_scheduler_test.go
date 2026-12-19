package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func TestDiskCleanupDue(t *testing.T) {
	loc := time.Local
	day := func(h, m int) time.Time { return time.Date(2026, 12, 19, h, m, 0, 0, loc) }
	cases := []struct {
		name    string
		now     time.Time
		hour    int
		lastRun time.Time
		want    bool
	}{
		{"before slot", day(3, 59), 4, time.Time{}, false},
		{"at slot, never ran", day(4, 0), 4, time.Time{}, true},
		{"at slot, ran yesterday", day(4, 1), 4, day(4, 0).AddDate(0, 0, -1), true},
		{"after slot, already ran today", day(9, 0), 4, day(4, 2), false},
		{"catch-up after downtime", day(11, 0), 4, day(3, 11), true},
		{"manual run after slot counts", day(12, 0), 4, day(10, 0), false},
		{"hour out of range", day(12, 0), 24, time.Time{}, false},
	}
	for _, c := range cases {
		if got := diskCleanupDue(c.now, c.hour, c.lastRun); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

// The scheduler goroutine must never start under go test.
func TestStartDiskCleanupScheduler_OffUnderTest(t *testing.T) {
	if diskCleanupSchedulerEnabled {
		t.Fatal("scheduler enabled under go test")
	}
	(&Gateway{}).startDiskCleanupScheduler() // must return without starting anything
}

// Under go test only temp-dir paths may be deleted or truncated; the journal
// is never vacuumed.
func TestDiskCleanupMayTouch_FailsClosedUnderTest(t *testing.T) {
	if diskCleanupHostApplyEnabled {
		t.Fatal("host apply enabled under go test")
	}
	for _, p := range []string{"/var/log/suricata", "/var/log/postgresql/x.log", "/var/www/privycs.backup.1"} {
		if diskCleanupMayTouch(p) {
			t.Errorf("%s must be refused under go test", p)
		}
	}
	if !diskCleanupMayTouch(filepath.Join(os.TempDir(), "x", "a.log")) {
		t.Error("temp paths must stay usable for tests")
	}
	if _, err := vacuumJournal(100); !errors.Is(err, errDiskCleanupRefusedInTest) {
		t.Errorf("vacuumJournal: got %v, want refusal", err)
	}
	if _, err := cleanLogDirectory("/var/log/suricata/", "*.json", 3); err != nil && !errors.Is(err, errDiskCleanupRefusedInTest) {
		t.Errorf("cleanLogDirectory on a host path: got %v, want refusal or nothing to do", err)
	}
}

// A real configuration run from a test refuses every host step instead of
// deleting anything.
func TestRunDiskCleanup_RealConfigRefusedUnderTest(t *testing.T) {
	result := runDiskCleanup(DiskCleanupConfig{
		SuricataDays: 3, OpenVPNDays: 7, PostgreSQLDays: 7, WebBackupsKeep: 3,
		SuricataStatsMaxMB: 500, PostgreSQLMaxMB: 200, OpenVPNMaxMB: 100, JournalMaxMB: 200,
		DiskWarningPercent: 99,
	})
	if result.JournalVacuumed || result.StatsTruncated || result.OpenVPNTruncated || result.PostgreSQLTruncated {
		t.Fatalf("host step ran under go test: %+v", result)
	}
	if result.SuricataFiles+result.OpenVPNFiles+result.PostgreSQLFiles+result.WebBackups != 0 {
		t.Fatalf("files removed under go test: %+v", result)
	}
}

func diskCleanupConfigRow(mock sqlmock.Sqlmock) {
	mock.ExpectQuery(`FROM server_settings WHERE id = 1`).WillReturnRows(sqlmock.NewRows([]string{
		"s", "o", "p", "w", "st", "dw", "pm", "om", "jm", "ae", "ah", "lr", "lres",
	}).AddRow(3, 7, 7, 3, 500, 80, 200, 100, 200, true, 4, nil, nil))
}

// A second cleanup while one runs is refused, not started twice.
func TestHandleRunDiskCleanup_AlreadyRunning_409(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	diskCleanupConfigRow(mock)
	if !diskCleanupRunning.TryLock() {
		t.Fatal("lock unexpectedly held")
	}
	defer diskCleanupRunning.Unlock()
	w := httptest.NewRecorder()
	g.HandleRunDiskCleanup(w, httptest.NewRequest(http.MethodPost, "/x", nil))
	if w.Code != http.StatusConflict {
		t.Fatalf("want 409, got %d", w.Code)
	}
}

// Without a readable configuration nothing runs (it used to fall back to
// built-in values and clean with them).
func TestHandleRunDiskCleanup_ConfigUnreadable_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery(`FROM server_settings WHERE id = 1`).WillReturnError(errors.New("db down"))
	w := httptest.NewRecorder()
	g.HandleRunDiskCleanup(w, httptest.NewRequest(http.MethodPost, "/x", nil))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
}

// The result is recorded with its own context, after the request is gone.
func TestExecuteDiskCleanup_RecordsResult(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectExec(`UPDATE server_settings SET cleanup_last_run = \$1, cleanup_last_result = \$2`).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
	g.executeDiskCleanup(DiskCleanupConfig{DiskWarningPercent: 99}, "manual cleanup")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestDiskCleanupSchedulerDueNow(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery(`SELECT COALESCE\(cleanup_auto_enabled, true\), COALESCE\(cleanup_auto_hour, 4\), cleanup_last_run`).
		WillReturnRows(sqlmock.NewRows([]string{"e", "h", "l"}).AddRow(false, 4, nil))
	if g.diskCleanupDueNow() {
		t.Fatal("disabled schedule must never be due")
	}
	mock.ExpectQuery(`cleanup_last_run`).WillReturnError(errors.New("db down"))
	if g.diskCleanupDueNow() {
		t.Fatal("unreadable schedule must not be due")
	}
	if (&Gateway{}).diskCleanupDueNow() {
		t.Fatal("no connection pool must not be due")
	}
}

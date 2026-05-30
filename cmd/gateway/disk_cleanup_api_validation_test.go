package main

// Coverage tests for disk_cleanup_api.go input-validation
// branches (Phase F-249).
//
// Gateway needs a non-nil connectionPool because HandleUpdateDiskCleanup
// reads g.connectionPool.GetDB() before any of the range checks. The
// returned *sql.DB can be nil -- the range-check branches return
// before db.ExecContext is reached.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func gwForDiskCleanup() *Gateway {
	return &Gateway{
		connectionPool: &ConnectionPoolManager{},
	}
}

// ---------------------------------------------------------------------------
// HandleUpdateDiskCleanup
// ---------------------------------------------------------------------------

func TestHandleUpdateDiskCleanup_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := gwForDiskCleanup()
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandleUpdateDiskCleanup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: suricata_days bounded [1, 365]. Below 1 truncates
// real audit data; above 365 is a misconfiguration sanity guard.
func TestHandleUpdateDiskCleanup_SuricataDaysOutOfRange_400(t *testing.T) {
	t.Parallel()
	g := gwForDiskCleanup()
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(`{"suricata_days": 999}`))
	w := httptest.NewRecorder()
	g.HandleUpdateDiskCleanup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "1 and 365") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

func TestHandleUpdateDiskCleanup_OpenVPNDaysOutOfRange_400(t *testing.T) {
	t.Parallel()
	g := gwForDiskCleanup()
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(`{"openvpn_days": 0}`))
	w := httptest.NewRecorder()
	g.HandleUpdateDiskCleanup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleUpdateDiskCleanup_PostgreSQLDaysOutOfRange_400(t *testing.T) {
	t.Parallel()
	g := gwForDiskCleanup()
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(`{"postgresql_days": 999}`))
	w := httptest.NewRecorder()
	g.HandleUpdateDiskCleanup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: web_backups_keep bounded [1, 100]. 0 would delete
// all backups; 100+ would balloon disk usage.
func TestHandleUpdateDiskCleanup_WebBackupsKeepOutOfRange_400(t *testing.T) {
	t.Parallel()
	g := gwForDiskCleanup()
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(`{"web_backups_keep": 200}`))
	w := httptest.NewRecorder()
	g.HandleUpdateDiskCleanup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleUpdateDiskCleanup_SuricataStatsMaxMBOutOfRange_400(t *testing.T) {
	t.Parallel()
	g := gwForDiskCleanup()
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(`{"suricata_stats_max_mb": 5}`))
	w := httptest.NewRecorder()
	g.HandleUpdateDiskCleanup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: disk_warning_percent bounded [50, 99]. <50 would
// false-alarm constantly; >=100 would never alert.
func TestHandleUpdateDiskCleanup_DiskWarningPercentOutOfRange_400(t *testing.T) {
	t.Parallel()
	g := gwForDiskCleanup()
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(`{"disk_warning_percent": 100}`))
	w := httptest.NewRecorder()
	g.HandleUpdateDiskCleanup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: auto_hour is a clock hour, bounded [0, 23].
func TestHandleUpdateDiskCleanup_AutoHourOutOfRange_400(t *testing.T) {
	t.Parallel()
	g := gwForDiskCleanup()
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(`{"auto_hour": 24}`))
	w := httptest.NewRecorder()
	g.HandleUpdateDiskCleanup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

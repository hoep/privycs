package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// p1ServSettApimkHandler builds a ServerSettingsAPIHandler backed by a
// sqlmock *sql.DB (no expectations registered) so ensureServerSettingsTable
// fails deterministically, exercising the handler's DB-error branch before
// any potentially-nil settings sub-struct is dereferenced.
func p1ServSettApimkHandler(t *testing.T) *ServerSettingsAPIHandler {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &ServerSettingsAPIHandler{db: db}
}

func TestP1ServSettApiSaveSystemSettingsInvalidJSON(t *testing.T) {
	h := p1ServSettApimkHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/settings/system", strings.NewReader("{not-json"))
	rec := httptest.NewRecorder()

	h.SaveSystemSettings(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1ServSettApiSaveSystemSettingsDBError(t *testing.T) {
	h := p1ServSettApimkHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/settings/system", strings.NewReader(`{"system":{"hostname":"h1","timezone":"UTC","log_level":"info"}}`))
	rec := httptest.NewRecorder()

	h.SaveSystemSettings(rec, req)
	// ensureServerSettingsTable fails against the mock DB (no expectations) -> 500.
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", rec.Code)
	}
}

func TestP1ServSettApiSaveNetworkSettingsInvalidJSON(t *testing.T) {
	h := p1ServSettApimkHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/settings/network", strings.NewReader("not-json-at-all"))
	rec := httptest.NewRecorder()

	h.SaveNetworkSettings(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1ServSettApiSaveNetworkSettingsDBError(t *testing.T) {
	h := p1ServSettApimkHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/settings/network", strings.NewReader(`{"network":{"primary_dns":"1.1.1.1"}}`))
	rec := httptest.NewRecorder()

	h.SaveNetworkSettings(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", rec.Code)
	}
}

func TestP1ServSettApiSaveSecuritySettingsInvalidJSON(t *testing.T) {
	h := p1ServSettApimkHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/settings/security", strings.NewReader("[]"))
	rec := httptest.NewRecorder()

	// A JSON array where an object is expected -> decode error -> 400.
	h.SaveSecuritySettings(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1ServSettApiSaveSecuritySettingsDBError(t *testing.T) {
	h := p1ServSettApimkHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/settings/security", strings.NewReader(`{"security":{"firewall_enabled":true}}`))
	rec := httptest.NewRecorder()

	h.SaveSecuritySettings(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", rec.Code)
	}
}

func TestP1ServSettApiSaveBackupSettingsInvalidJSON(t *testing.T) {
	h := p1ServSettApimkHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/settings/backup", strings.NewReader("{bad"))
	rec := httptest.NewRecorder()

	h.SaveBackupSettings(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1ServSettApiSaveBackupSettingsDBError(t *testing.T) {
	h := p1ServSettApimkHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/settings/backup", strings.NewReader(`{"backup":{"automatic_backups":true}}`))
	rec := httptest.NewRecorder()

	h.SaveBackupSettings(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", rec.Code)
	}
}

func TestP1ServSettApiSaveAllSettingsInvalidJSON(t *testing.T) {
	h := p1ServSettApimkHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/settings", strings.NewReader("{invalid"))
	rec := httptest.NewRecorder()

	h.SaveAllSettings(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1ServSettApiSaveAllSettingsDBError(t *testing.T) {
	h := p1ServSettApimkHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/settings", strings.NewReader(`{}`))
	rec := httptest.NewRecorder()

	h.SaveAllSettings(rec, req)
	// ensureServerSettingsTable fails against the mock DB (no expectations) -> 500,
	// well before the (nil) sub-struct fields would be dereferenced.
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", rec.Code)
	}
}

package main

// Coverage tests for alerts_handler.go (P3 batch).
//
// Covers:
//   generateRandomString -- pure helper, length + charset checks
//   CreateAlert           -- method guard, DB-error branch
//   AutoResolveOldAlerts  -- method guard, DB-error branch

import (
	"bytes"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// p3alerhandMockDB returns a *sql.DB backed by sqlmock with no expectations
// registered, so any query issued against it fails -- used to drive
// AlertsHandler's DB-error response branches without a real database.
func p3alerhandMockDB(t *testing.T) *sql.DB {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

// CONTRACT PIN: generateRandomString must return exactly the requested
// length, built only from the documented lowercase-alnum charset.
func TestP3AlerHandGenerateRandomStringLength(t *testing.T) {
	for _, n := range []int{0, 1, 8, 32} {
		s := generateRandomString(n)
		if len(s) != n {
			t.Errorf("generateRandomString(%d): want len %d, got %d (%q)", n, n, len(s), s)
		}
	}
}

func TestP3AlerHandGenerateRandomStringCharset(t *testing.T) {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	s := generateRandomString(64)
	for _, c := range s {
		if !strings.ContainsRune(charset, c) {
			t.Errorf("generateRandomString produced out-of-charset rune %q in %q", c, s)
		}
	}
}

// CONTRACT PIN: CreateAlert only accepts POST.
func TestP3AlerHandCreateAlertWrongMethod(t *testing.T) {
	db := p3alerhandMockDB(t)
	h := NewAlertsHandler(func() *sql.DB { return db })

	req := httptest.NewRequest(http.MethodGet, "/api/v1/alerts/create", nil)
	w := httptest.NewRecorder()
	h.CreateAlert(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("want 405 for GET, got %d", w.Code)
	}
}

func TestP3AlerHandCreateAlertInvalidBody(t *testing.T) {
	db := p3alerhandMockDB(t)
	h := NewAlertsHandler(func() *sql.DB { return db })

	req := httptest.NewRequest(http.MethodPost, "/api/v1/alerts/create", bytes.NewBufferString(`{not-json`))
	w := httptest.NewRecorder()
	h.CreateAlert(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 on invalid JSON body, got %d", w.Code)
	}
}

// With a well-formed alert but every DB query failing (no sqlmock
// expectations registered), CheckAlertCooldown errors (silently skipped --
// err != nil so the cooldown branch is not taken) and the subsequent
// CreateAlert repository call fails, producing a 500.
func TestP3AlerHandCreateAlertDBError(t *testing.T) {
	db := p3alerhandMockDB(t)
	h := NewAlertsHandler(func() *sql.DB { return db })

	body := `{"alert_type":"test_alert","severity":"warning","category":"system","title":"t","message":"m"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/alerts/create", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	h.CreateAlert(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500 on DB error, got %d body=%s", w.Code, w.Body.String())
	}
}

// CONTRACT PIN: AutoResolveOldAlerts only accepts POST.
func TestP3AlerHandAutoResolveOldAlertsWrongMethod(t *testing.T) {
	db := p3alerhandMockDB(t)
	h := NewAlertsHandler(func() *sql.DB { return db })

	req := httptest.NewRequest(http.MethodGet, "/api/v1/alerts/auto-resolve", nil)
	w := httptest.NewRecorder()
	h.AutoResolveOldAlerts(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("want 405 for GET, got %d", w.Code)
	}
}

func TestP3AlerHandAutoResolveOldAlertsDBError(t *testing.T) {
	db := p3alerhandMockDB(t)
	h := NewAlertsHandler(func() *sql.DB { return db })

	req := httptest.NewRequest(http.MethodPost, "/api/v1/alerts/auto-resolve", nil)
	w := httptest.NewRecorder()
	h.AutoResolveOldAlerts(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500 on DB error, got %d body=%s", w.Code, w.Body.String())
	}
}

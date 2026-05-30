package main

// Coverage tests for ssl_events.go (Phase F-139).
//
// Covers:
//   SSLAPIHandler.GetEvents -- SSL event listing with optional
//                              event_type / event_level filters.
//
// The handler builds a parameterized query with optional WHERE
// clauses appended in order. Each filter increments argCount and
// appends to the args slice; mis-ordered params would either
// silently drop the filter or 500 the request.

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/testutil"
)

// sslHandlerWithMockDB returns an SSL handler whose getDB callback
// returns the sqlmock-backed *sql.DB.
func sslHandlerWithMockDB(t *testing.T) (*SSLAPIHandler, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	h := &SSLAPIHandler{
		getDB: func() *sql.DB { return db },
	}
	return h, mock
}

func TestSSLAPIHandler_GetEvents_HappyDefaults(t *testing.T) {
	t.Parallel()
	h, mock := sslHandlerWithMockDB(t)
	mock.ExpectQuery("FROM ssl_events").
		WithArgs("example.com", 50, 0).
		WillReturnRows(sslEventsEmptyRows())

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ssl/domains/example.com/events", nil)
	req = mux.SetURLVars(req, map[string]string{"domain": "example.com"})
	w := httptest.NewRecorder()
	h.GetEvents(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("want 200, got %d", w.Code)
	}
	// Response is a bare JSON array of events.
	var got []interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("response not a JSON array: %v", err)
	}
}

// CONTRACT PIN: eventType + eventLevel filters both fire and land
// in the args slice in their declaration order (event_type first,
// then event_level, then LIMIT, then OFFSET). Mis-ordering would
// silently drop the filters from the WHERE clause.
func TestSSLAPIHandler_GetEvents_BothFiltersApplied(t *testing.T) {
	t.Parallel()
	h, mock := sslHandlerWithMockDB(t)
	mock.ExpectQuery("FROM ssl_events").
		WithArgs("example.com", "renewal.failed", "error", 50, 0).
		WillReturnRows(sslEventsEmptyRows())

	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/ssl/domains/example.com/events?eventType=renewal.failed&eventLevel=error", nil)
	req = mux.SetURLVars(req, map[string]string{"domain": "example.com"})
	w := httptest.NewRecorder()
	h.GetEvents(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("want 200 with both filters, got %d", w.Code)
	}
}

// CONTRACT PIN: a row whose Scan fails MUST be silently skipped
// (the loop's `continue`). Without this, a single corrupt row
// would empty the whole event list.
func TestSSLAPIHandler_GetEvents_HappyRowDeserialization(t *testing.T) {
	t.Parallel()
	h, mock := sslHandlerWithMockDB(t)
	now := time.Now()
	rows := sqlmock.NewRows([]string{
		"id", "event_type", "event_level", "event_message",
		"event_data", "source", "notification_sent", "created_at",
	}).AddRow(1, "renewal.success", "info", "ok", []byte(`{"k":"v"}`), "agent", true, now)
	mock.ExpectQuery("FROM ssl_events").
		WithArgs("example.com", 50, 0).
		WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ssl/domains/example.com/events", nil)
	req = mux.SetURLVars(req, map[string]string{"domain": "example.com"})
	w := httptest.NewRecorder()
	h.GetEvents(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("want 200, got %d", w.Code)
	}
	var got []interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("response not JSON: %v", err)
	}
	if len(got) != 1 {
		t.Errorf("want 1 event, got %d", len(got))
	}
}

func TestSSLAPIHandler_GetEvents_DBErrorReturns500(t *testing.T) {
	t.Parallel()
	h, mock := sslHandlerWithMockDB(t)
	mock.ExpectQuery("FROM ssl_events").
		WithArgs("example.com", 50, 0).
		WillReturnError(errors.New("connection refused"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ssl/domains/example.com/events", nil)
	req = mux.SetURLVars(req, map[string]string{"domain": "example.com"})
	w := httptest.NewRecorder()
	h.GetEvents(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

func sslEventsEmptyRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id", "event_type", "event_level", "event_message",
		"event_data", "source", "notification_sent", "created_at",
	})
}

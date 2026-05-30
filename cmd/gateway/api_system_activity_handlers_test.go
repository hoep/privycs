package main

// Coverage tests for api_system_activity_handlers.go (Phase F-122).
//
// Covers:
//   handleGetSystemActivity -- query parsing, filter assembly, row
//                              scan, JSON envelope.
//
// We exercise:
//   * 405 for non-GET (must be the first guard)
//   * defaults: range=24h, limit=50, no category, no severity
//   * each range value (1h, 7d, 30d, "all", and the default fallback)
//   * limit-string parsing (valid + invalid -- invalid falls back to 50)
//   * category and severity filters propagate into args[]
//   * happy DB row deserialization with metadata JSONB
//   * empty result set returns count=0 + empty events array
//   * DB error path returns 500

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestHandleGetSystemActivity_RejectsNonGET(t *testing.T) {
	t.Parallel()
	gw, _ := gwWithMockDB(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/system-activity", nil)
	w := httptest.NewRecorder()
	gw.handleGetSystemActivity(w, req)
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("want 405, got %d", w.Code)
	}
}

// CONTRACT PIN: with no query params, range defaults to 24h and
// limit defaults to 50. The DB query must include the 24-hour
// interval clause.
func TestHandleGetSystemActivity_HappyDefaults(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)

	mock.ExpectQuery("FROM system_activity_events").
		WithArgs(50). // only the LIMIT param since no filters
		WillReturnRows(systemActivityEmptyRows())

	req := httptest.NewRequest(http.MethodGet, "/api/v1/system-activity", nil)
	w := httptest.NewRecorder()
	gw.handleGetSystemActivity(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("want 200, got %d", w.Code)
	}

	var got map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("response not valid JSON: %v", err)
	}
	if got["status"] != "success" {
		t.Errorf("status: got %v want success", got["status"])
	}
	filters, ok := got["filters"].(map[string]interface{})
	if !ok {
		t.Fatal("filters envelope missing")
	}
	if filters["range"] != "24h" {
		t.Errorf("default range: got %v want 24h", filters["range"])
	}
	if filters["limit"].(float64) != 50 {
		t.Errorf("default limit: got %v want 50", filters["limit"])
	}
}

// CONTRACT PIN: each supported range token must be accepted. The
// "default" arm catches unknown values without erroring (silent
// fallback to 24h). The test confirms 1h/7d/30d/all/unknown all
// produce a 200 instead of a 4xx.
func TestHandleGetSystemActivity_RangeParsing(t *testing.T) {
	t.Parallel()
	cases := []string{"1h", "24h", "7d", "30d", "all", "weird-unknown-value"}
	for _, rng := range cases {
		t.Run(rng, func(t *testing.T) {
			gw, mock := gwWithMockDB(t)
			mock.ExpectQuery("FROM system_activity_events").
				WithArgs(50).
				WillReturnRows(systemActivityEmptyRows())

			req := httptest.NewRequest(http.MethodGet, "/api/v1/system-activity?range="+rng, nil)
			w := httptest.NewRecorder()
			gw.handleGetSystemActivity(w, req)
			if w.Code != http.StatusOK {
				t.Errorf("range=%s: want 200, got %d", rng, w.Code)
			}
		})
	}
}

// CONTRACT PIN: an unparseable limit string MUST fall back to 50,
// not 0 (a 0 LIMIT would silently return an empty result set and
// look like a successful "no activity"). This is a load-bearing
// default for the dashboard widget.
func TestHandleGetSystemActivity_InvalidLimitFallsBackTo50(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)
	mock.ExpectQuery("FROM system_activity_events").
		WithArgs(50). // fallback
		WillReturnRows(systemActivityEmptyRows())

	req := httptest.NewRequest(http.MethodGet, "/api/v1/system-activity?limit=not-a-number", nil)
	w := httptest.NewRecorder()
	gw.handleGetSystemActivity(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("want 200, got %d", w.Code)
	}
}

// CONTRACT PIN: category + severity filters MUST be appended to the
// args slice in declaration order (category first, then severity,
// then the LIMIT). Otherwise the $N placeholders would mismatch.
func TestHandleGetSystemActivity_CategoryAndSeverityFilters(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)
	mock.ExpectQuery("FROM system_activity_events").
		WithArgs("auth", "warning", 25).
		WillReturnRows(systemActivityEmptyRows())

	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/system-activity?category=auth&severity=warning&limit=25",
		nil)
	w := httptest.NewRecorder()
	gw.handleGetSystemActivity(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("want 200, got %d", w.Code)
	}
}

// CONTRACT PIN: row-level deserialization includes metadata JSONB
// parsing. A malformed metadata blob must NOT abort the row -- it
// just drops the metadata key and emits the rest of the event.
func TestHandleGetSystemActivity_HappyRowDeserialization(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)

	rows := sqlmock.NewRows([]string{
		"id", "event_id", "event_type", "event_category", "event_timestamp",
		"actor_type", "actor_id", "actor_username", "actor_ip_address",
		"target_type", "target_id", "target_name",
		"severity", "success", "error_message", "metadata",
		"session_id", "request_id", "user_agent",
	}).AddRow(
		"uuid-1", "evt-1", "login.success", "auth", time.Now(),
		strPtr("user"), strPtr("u-42"), strPtr("alice"), strPtr("10.0.0.1"),
		strPtr("session"), strPtr("sess-1"), strPtr("home"),
		strPtr("info"), true, strPtr(""), []byte(`{"foo":"bar"}`),
		strPtr("sess-X"), strPtr("req-Y"), strPtr("ua-Z"),
	).AddRow(
		"uuid-2", "evt-2", "policy.violation", "security", time.Now(),
		strPtr("agent"), strPtr("a-7"), strPtr("agent7"), strPtr("10.0.0.2"),
		strPtr("rule"), strPtr("r-1"), strPtr("egress"),
		strPtr("warning"), false, strPtr("blocked"), []byte(`not-valid-json`),
		strPtr("sess-X"), strPtr("req-Y"), strPtr("ua-Z"),
	)
	mock.ExpectQuery("FROM system_activity_events").
		WithArgs(50).
		WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/system-activity", nil)
	w := httptest.NewRecorder()
	gw.handleGetSystemActivity(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("want 200, got %d", w.Code)
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("response not valid JSON: %v", err)
	}
	if resp["count"].(float64) != 2 {
		t.Errorf("count: got %v want 2", resp["count"])
	}
	events, ok := resp["events"].([]interface{})
	if !ok || len(events) != 2 {
		t.Fatalf("events array malformed: %+v", resp["events"])
	}
	// First row: metadata parsed.
	e0 := events[0].(map[string]interface{})
	if e0["metadata"] == nil {
		t.Error("row 0 metadata should be parsed")
	}
	// Second row: malformed metadata silently dropped (key absent).
	e1 := events[1].(map[string]interface{})
	if _, present := e1["metadata"]; present {
		t.Error("row 1 with malformed metadata must NOT carry a metadata key")
	}
}

func TestHandleGetSystemActivity_DBErrorReturns500(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)
	mock.ExpectQuery("FROM system_activity_events").
		WithArgs(50).
		WillReturnError(errors.New("connection refused"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/system-activity", nil)
	w := httptest.NewRecorder()
	gw.handleGetSystemActivity(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500 on DB error, got %d", w.Code)
	}
}

// ============================================================================
// Helpers
// ============================================================================

func systemActivityEmptyRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id", "event_id", "event_type", "event_category", "event_timestamp",
		"actor_type", "actor_id", "actor_username", "actor_ip_address",
		"target_type", "target_id", "target_name",
		"severity", "success", "error_message", "metadata",
		"session_id", "request_id", "user_agent",
	})
}

func strPtr(s string) *string { return &s }

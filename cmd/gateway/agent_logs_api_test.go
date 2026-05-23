package main

// Tests for agent_logs_api.go -- 5 of 6 funcs covered to varying
// degrees. The full HandleGetAgentLogs path needs sqlmock end-to-end;
// HandleGetAgentLogs's validation branches (bad time_range -> 400,
// nil DB -> 503) are pinned plus all 5 pure helpers.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

var errFakeDB = errors.New("fake db error")

func testCtx() context.Context { return context.Background() }

// ============================================================================
// parseTimeRange -- 4-branch dispatch + error case
// ============================================================================

// CONTRACT PIN: only 4 explicit values are accepted (1h, 24h, 7d, 30d).
// Anything else returns an error so the handler can 400 the client.
// A regression that fell through to a default duration would silently
// query the wrong window.
func TestParseTimeRange(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in      string
		want    time.Duration
		wantErr bool
	}{
		{"1h", time.Hour, false},
		{"24h", 24 * time.Hour, false},
		{"7d", 7 * 24 * time.Hour, false},
		{"30d", 30 * 24 * time.Hour, false},
		// Errors
		{"", 0, true},
		{"unknown", 0, true},
		{"5d", 0, true},
		{"60d", 0, true},
	}
	for _, c := range cases {
		got, err := parseTimeRange(c.in)
		if (err != nil) != c.wantErr {
			t.Errorf("parseTimeRange(%q): err=%v wantErr=%v", c.in, err, c.wantErr)
		}
		if !c.wantErr && got != c.want {
			t.Errorf("parseTimeRange(%q) = %v want %v", c.in, got, c.want)
		}
	}
}

// ============================================================================
// buildAgentLogsQuery -- conditional WHERE-clause builder
// ============================================================================

func TestBuildAgentLogsQuery_NoOptionalFilters(t *testing.T) {
	t.Parallel()
	threshold := time.Now().Add(-time.Hour)
	query, args := buildAgentLogsQuery(threshold, "", "")
	// Always includes the time-threshold filter.
	if !strings.Contains(query, "timestamp >= $1") {
		t.Error("missing timestamp filter")
	}
	// MUST NOT include agent_id or level filters when both unset.
	if strings.Contains(query, "agent_id = $") {
		t.Errorf("agent_id filter leaked when input empty: %s", query)
	}
	if strings.Contains(query, "level = $") {
		t.Errorf("level filter leaked when input empty: %s", query)
	}
	// Ends with ORDER BY + LIMIT.
	if !strings.HasSuffix(strings.TrimSpace(query), "ORDER BY timestamp DESC LIMIT 1000") {
		t.Errorf("missing ORDER+LIMIT tail: %s", query)
	}
	if len(args) != 1 {
		t.Errorf("len(args) = %d want 1 (just timestamp)", len(args))
	}
}

// CONTRACT PIN: when agent_id is supplied it becomes $2 (not $3); the
// $-index counter advances correctly so subsequent filters get $3 etc.
// A regression in argIndex tracking would crash the query at execution
// time with 'no such parameter'.
func TestBuildAgentLogsQuery_AgentIDOnly(t *testing.T) {
	t.Parallel()
	threshold := time.Now().Add(-time.Hour)
	query, args := buildAgentLogsQuery(threshold, "agent-7", "")
	if !strings.Contains(query, "agent_id = $2") {
		t.Errorf("agent_id should be $2: %s", query)
	}
	if strings.Contains(query, "level = $") {
		t.Error("level filter leaked")
	}
	if len(args) != 2 || args[1] != "agent-7" {
		t.Errorf("args = %+v", args)
	}
}

func TestBuildAgentLogsQuery_AllFilters(t *testing.T) {
	t.Parallel()
	threshold := time.Now().Add(-time.Hour)
	query, args := buildAgentLogsQuery(threshold, "agent-7", "ERROR")
	if !strings.Contains(query, "agent_id = $2") {
		t.Errorf("agent_id should be $2: %s", query)
	}
	if !strings.Contains(query, "level = $3") {
		t.Errorf("level should be $3: %s", query)
	}
	if len(args) != 3 || args[1] != "agent-7" || args[2] != "ERROR" {
		t.Errorf("args = %+v", args)
	}
}

// CONTRACT PIN: when agent_id is empty but level is set, level
// becomes $2 (not $3) -- the argIndex respects which filters
// actually got added. A regression that always used $3 for level
// would crash with 'no parameter $3'.
func TestBuildAgentLogsQuery_LevelOnly(t *testing.T) {
	t.Parallel()
	threshold := time.Now().Add(-time.Hour)
	query, args := buildAgentLogsQuery(threshold, "", "WARNING")
	if !strings.Contains(query, "level = $2") {
		t.Errorf("level should be $2 when agent_id empty: %s", query)
	}
	if len(args) != 2 || args[1] != "WARNING" {
		t.Errorf("args = %+v", args)
	}
}

// ============================================================================
// parseAgentLogRow + queryAndParseAgentLogs -- sqlmock-driven
// ============================================================================

func TestQueryAndParseAgentLogs_Happy(t *testing.T) {
	t.Parallel()
	db, mock := newSqlMockDB(t)

	now := time.Now()
	contextJSON := []byte(`{"key": "value"}`)
	rows := sqlmock.NewRows([]string{
		"id", "agent_id", "timestamp", "level", "component",
		"message", "context", "stack_trace", "source",
	}).
		AddRow(int64(1), "agent-1", now, "INFO", "wg", "started", contextJSON, nil, "syslog").
		AddRow(int64(2), "agent-1", now, "ERROR", "agent", "failed", nil, "stack...", "stderr")

	mock.ExpectQuery("SELECT.*FROM agent_logs").WillReturnRows(rows)

	got, err := queryAndParseAgentLogs(testCtx(), db, "SELECT * FROM agent_logs WHERE timestamp >= $1", []interface{}{now.Add(-time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d want 2", len(got))
	}
	// Pin context-json unmarshal.
	if got[0].Context["key"] != "value" {
		t.Errorf("context unmarshal: %+v", got[0].Context)
	}
	// Pin stack-trace nullable pointer.
	if got[0].StackTrace != nil {
		t.Errorf("[0] stack_trace should be nil (NULL in row), got %v", *got[0].StackTrace)
	}
	if got[1].StackTrace == nil || *got[1].StackTrace != "stack..." {
		t.Errorf("[1] stack_trace = %v", got[1].StackTrace)
	}
}

func TestQueryAndParseAgentLogs_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := newSqlMockDB(t)
	mock.ExpectQuery("SELECT.*FROM agent_logs").WillReturnError(errFakeDB)

	got, err := queryAndParseAgentLogs(testCtx(), db, "SELECT * FROM agent_logs", nil)
	if err == nil {
		t.Fatal("expected error on query failure")
	}
	if !strings.Contains(err.Error(), "query failed") {
		t.Errorf("error message lost wrapping: %v", err)
	}
	if got != nil {
		t.Errorf("got = %+v, want nil on error", got)
	}
}

// ============================================================================
// sendLogsResponse -- builds the wrapper struct and encodes
// ============================================================================

func TestSendLogsResponse_Happy(t *testing.T) {
	t.Parallel()
	w := httptest.NewRecorder()
	logs := []AgentLogEntry{
		{ID: 1, AgentID: "a1", Level: "INFO", Message: "hello"},
		{ID: 2, AgentID: "a2", Level: "ERROR", Message: "bye"},
	}
	if err := sendLogsResponse(w, logs, "24h", "all"); err != nil {
		t.Fatal(err)
	}
	if got := w.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q", got)
	}
	var got AgentLogsResponse
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.TotalCount != 2 {
		t.Errorf("TotalCount = %d want 2", got.TotalCount)
	}
	if got.TimeRange != "24h" || got.AgentID != "all" {
		t.Errorf("metadata: %+v", got)
	}
	if len(got.Logs) != 2 {
		t.Errorf("len(Logs) = %d", len(got.Logs))
	}
}

// ============================================================================
// HandleGetAgentLogs -- validation branches only
// (the happy DB path would require sqlmock on the Gateway's
// dbManager.connectionPool.currentDB plus a complete query setup)
// ============================================================================

func TestGateway_HandleGetAgentLogs_BadTimeRangeReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	r := httptest.NewRequest(http.MethodGet, "/api/v1/agents/logs?time_range=invalid", nil)
	w := httptest.NewRecorder()
	gw.HandleGetAgentLogs(w, r)
	if w.Code != http.StatusBadRequest {
		t.Errorf("invalid time_range should return 400, got %d", w.Code)
	}
}

func TestGateway_HandleGetAgentLogs_NilDBReturns503(t *testing.T) {
	t.Parallel()
	// Default time_range is '1h' (valid), so we reach the nil-DB branch.
	gw := &Gateway{dbManager: nil}
	r := httptest.NewRequest(http.MethodGet, "/api/v1/agents/logs", nil)
	w := httptest.NewRecorder()
	gw.HandleGetAgentLogs(w, r)
	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("nil DB should return 503, got %d", w.Code)
	}
}

// ============================================================================
// Small helpers shared with other API tests
// ============================================================================

// newSqlMockDB returns a *sql.DB backed by sqlmock with the regexp
// matcher (default for this package).
func newSqlMockDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db, mock
}

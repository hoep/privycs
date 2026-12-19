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
	"fmt"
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
// agentLogsFilter / page and count query builders
// ============================================================================

func TestAgentLogsFilter_PlaceholdersFollowFilters(t *testing.T) {
	t.Parallel()
	since := time.Now().Add(-time.Hour)
	cases := []struct {
		f        agentLogsFilter
		contains []string
		absent   []string
		nargs    int
	}{
		{agentLogsFilter{since: since}, []string{"timestamp >= $1"}, []string{"agent_id", "level =", "ILIKE"}, 1},
		{agentLogsFilter{since: since, agentID: "agent-7"}, []string{"agent_id = $2"}, []string{"level ="}, 2},
		{agentLogsFilter{since: since, level: "WARNING"}, []string{"level = $2"}, []string{"agent_id"}, 2},
		{agentLogsFilter{since: since, agentID: "a", level: "ERROR", search: "tim"},
			[]string{"agent_id = $2", "level = $3", "message ILIKE $4", "source ILIKE $4"}, nil, 4},
	}
	for _, c := range cases {
		where, args := c.f.where()
		for _, want := range c.contains {
			if !strings.Contains(where, want) {
				t.Errorf("%+v: %q missing in %s", c.f, want, where)
			}
		}
		for _, bad := range c.absent {
			if strings.Contains(where, bad) {
				t.Errorf("%+v: %q leaked into %s", c.f, bad, where)
			}
		}
		if len(args) != c.nargs {
			t.Errorf("%+v: %d args, want %d", c.f, len(args), c.nargs)
		}
	}
	if _, args := (agentLogsFilter{since: since, search: "x"}).where(); args[1] != "%x%" {
		t.Errorf("search arg %v, want %%x%%", args[1])
	}
}

// The page query pages in the database; it used to cap at the newest 1000.
func TestBuildAgentLogsPageQuery(t *testing.T) {
	t.Parallel()
	q, args := buildAgentLogsPageQuery(agentLogsFilter{since: time.Now(), agentID: "a"}, 50, 100)
	if !strings.Contains(q, "LIMIT $3 OFFSET $4") || strings.Contains(q, "LIMIT 1000") {
		t.Fatalf("query %s", q)
	}
	if args[2] != 50 || args[3] != 100 {
		t.Fatalf("args %v", args)
	}
}

func TestBuildAgentLogsCountQuery_Windowed(t *testing.T) {
	t.Parallel()
	q, args := buildAgentLogsCountQuery(agentLogsFilter{since: time.Now()})
	if !strings.Contains(q, "GROUP BY level") || !strings.Contains(q, "LIMIT $2") {
		t.Fatalf("query %s", q)
	}
	if args[1] != agentLogsWindow {
		t.Fatalf("window arg %v", args[1])
	}
}

func TestAgentLogsPaging(t *testing.T) {
	t.Parallel()
	get := func(qs string) (int, int) {
		return agentLogsPaging(httptest.NewRequest(http.MethodGet, "/x?"+qs, nil))
	}
	if l, o := get(""); l != 50 || o != 0 {
		t.Errorf("defaults %d %d", l, o)
	}
	if l, o := get("limit=500&offset=-3"); l != 50 || o != 0 {
		t.Errorf("out of range %d %d", l, o)
	}
	if _, o := get("offset=999999"); o != agentLogsWindow {
		t.Errorf("offset not capped: %d", o)
	}
}

func TestCountAgentLogs(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mock.ExpectQuery(`GROUP BY level`).WillReturnRows(sqlmock.NewRows([]string{"level", "count"}).
		AddRow("INFO", 9000).AddRow("ERROR", 1000))
	counts, total, err := countAgentLogs(testCtx(), db, agentLogsFilter{since: time.Now()})
	if err != nil || total != 10000 || counts["ERROR"] != 1000 {
		t.Fatalf("counts %v total %d err %v", counts, total, err)
	}
	mock.ExpectQuery(`GROUP BY level`).WillReturnError(fmt.Errorf("db down"))
	if _, _, err := countAgentLogs(testCtx(), db, agentLogsFilter{since: time.Now()}); err == nil {
		t.Fatal("want error")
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
	if err := sendLogsResponse(w, AgentLogsResponse{Logs: logs, TotalCount: len(logs), TimeRange: "24h", AgentID: "all"}); err != nil {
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

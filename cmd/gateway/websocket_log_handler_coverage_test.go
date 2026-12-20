package main

import (
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// wlhCovGateway builds a Gateway whose dbManager is backed by sqlmock.
func wlhCovGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &Gateway{
		dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
		agents:    map[string]*AgentConnection{},
	}, mock
}

// wlhCovNilDBGateway returns a Gateway with no usable database.
func wlhCovNilDBGateway() *Gateway {
	return &Gateway{
		dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: nil}},
		agents:    map[string]*AgentConnection{},
	}
}

func TestWlhCovIsPartitionError(t *testing.T) {
	if isPartitionError(nil) {
		t.Fatal("nil error must not be a partition error")
	}
	if isPartitionError(errors.New("some other failure")) {
		t.Fatal("unrelated error must not be a partition error")
	}
	if !isPartitionError(errors.New(`ERROR: no partition of relation "agent_logs" found`)) {
		t.Fatal("missing-partition error must be detected")
	}
}

func TestWlhCovStoreAgentLogNilDB(t *testing.T) {
	g := wlhCovNilDBGateway()
	if err := g.storeAgentLog("agent-1", map[string]interface{}{"message": "hi"}); err != nil {
		t.Fatalf("nil db must be a no-op, got %v", err)
	}
}

func TestWlhCovStoreAgentLogBatchNilDB(t *testing.T) {
	g := wlhCovNilDBGateway()
	if err := g.storeAgentLogBatch("agent-1", []interface{}{}); err != nil {
		t.Fatalf("nil db must be a no-op, got %v", err)
	}
}

func TestWlhCovStoreAgentLogHappy(t *testing.T) {
	g, mock := wlhCovGateway(t)
	// The partition-ensure path is best-effort: accept its CREATE TABLE if issued.
	mock.MatchExpectationsInOrder(false)
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("INSERT INTO agent_logs").WillReturnResult(sqlmock.NewResult(1, 1))

	logData := map[string]interface{}{
		"timestamp":   time.Now().UTC().Format(time.RFC3339),
		"level":       "info",
		"component":   "wireguard",
		"message":     "peer up",
		"source":      "agent",
		"context":     map[string]interface{}{"k": "v"},
		"stack_trace": "trace-line",
	}
	if err := g.storeAgentLog("agent-1", logData); err != nil {
		t.Fatalf("storeAgentLog: %v", err)
	}
}

func TestWlhCovStoreAgentLogDBError(t *testing.T) {
	g, mock := wlhCovGateway(t)
	mock.MatchExpectationsInOrder(false)
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("INSERT INTO agent_logs").WillReturnError(errors.New("insert boom"))

	logData := map[string]interface{}{
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"level":     "error",
		"message":   "broke",
	}
	if err := g.storeAgentLog("agent-1", logData); err == nil {
		t.Fatal("expected insert error to propagate")
	}
}

func TestWlhCovStoreAgentLogBatchHappy(t *testing.T) {
	g, mock := wlhCovGateway(t)
	mock.MatchExpectationsInOrder(false)
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectBegin()
	mock.ExpectPrepare("INSERT INTO agent_logs")
	// One valid log row.
	mock.ExpectExec("INSERT INTO agent_logs").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	logs := []interface{}{
		map[string]interface{}{
			"timestamp": time.Now().UTC().Format(time.RFC3339),
			"level":     "info",
			"component": "core",
			"message":   "ok",
			"context":   map[string]interface{}{"x": 1},
		},
		// Non-map entry: silently skipped.
		"not-a-map",
		// Bad timestamp: skipped before insert.
		map[string]interface{}{"timestamp": "not-a-time", "message": "skip"},
	}
	if err := g.storeAgentLogBatch("agent-1", logs); err != nil {
		t.Fatalf("storeAgentLogBatch: %v", err)
	}
}

func TestWlhCovStoreAgentLogBatchBeginError(t *testing.T) {
	g, mock := wlhCovGateway(t)
	mock.MatchExpectationsInOrder(false)
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectBegin().WillReturnError(errors.New("begin boom"))

	logs := []interface{}{
		map[string]interface{}{
			"timestamp": time.Now().UTC().Format(time.RFC3339),
			"message":   "x",
		},
	}
	if err := g.storeAgentLogBatch("agent-1", logs); err == nil {
		t.Fatal("expected begin error to propagate")
	}
}

func TestWlhCovStoreAgentLogBatchInsertErrorRollsBack(t *testing.T) {
	g, mock := wlhCovGateway(t)
	mock.MatchExpectationsInOrder(false)
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectBegin()
	mock.ExpectPrepare("INSERT INTO agent_logs")
	mock.ExpectExec("INSERT INTO agent_logs").WillReturnError(errors.New("row boom"))
	mock.ExpectRollback()

	logs := []interface{}{
		map[string]interface{}{
			"timestamp": time.Now().UTC().Format(time.RFC3339),
			"message":   "x",
		},
	}
	if err := g.storeAgentLogBatch("agent-1", logs); err == nil {
		t.Fatal("expected insert error to propagate from batch")
	}
}

func TestWlhCovHandleAgentLogBadPayload(t *testing.T) {
	g := wlhCovNilDBGateway()
	agent := &AgentConnection{ID: "agent-1"}
	// "log" missing/not a map: early return, no DB access.
	g.handleAgentLog(agent, GatewayMessage{Data: map[string]interface{}{"log": "oops"}})
}

func TestWlhCovHandleAgentLogHappy(t *testing.T) {
	g, mock := wlhCovGateway(t)
	mock.MatchExpectationsInOrder(false)
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("INSERT INTO agent_logs").WillReturnResult(sqlmock.NewResult(1, 1))

	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{Data: map[string]interface{}{
		"log": map[string]interface{}{
			"timestamp": time.Now().UTC().Format(time.RFC3339),
			"level":     "info",
			"message":   "hello",
		},
	}}
	// No browser clients registered -> broadcast is a safe no-op.
	g.handleAgentLog(agent, msg)
}

func TestWlhCovHandleAgentLogBatchBadPayload(t *testing.T) {
	g := wlhCovNilDBGateway()
	agent := &AgentConnection{ID: "agent-1"}
	// "logs" not a slice: early return.
	g.handleAgentLogBatch(agent, GatewayMessage{Data: map[string]interface{}{"logs": "nope"}})
}

func TestWlhCovHandleAgentLogBatchZeroCount(t *testing.T) {
	g := wlhCovNilDBGateway()
	agent := &AgentConnection{ID: "agent-1"}
	// count == 0 -> early return before any DB work.
	g.handleAgentLogBatch(agent, GatewayMessage{Data: map[string]interface{}{
		"logs":  []interface{}{map[string]interface{}{"message": "x"}},
		"count": float64(0),
	}})
}

func TestWlhCovHandleAgentLogBatchHappy(t *testing.T) {
	g, mock := wlhCovGateway(t)
	mock.MatchExpectationsInOrder(false)
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectBegin()
	mock.ExpectPrepare("INSERT INTO agent_logs")
	mock.ExpectExec("INSERT INTO agent_logs").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{Data: map[string]interface{}{
		"logs": []interface{}{
			map[string]interface{}{
				"timestamp": time.Now().UTC().Format(time.RFC3339),
				"message":   "x",
			},
		},
		"count": float64(1),
	}}
	g.handleAgentLogBatch(agent, msg)
}

func TestWlhCovBroadcastHelpers(t *testing.T) {
	g := wlhCovNilDBGateway()
	// No browser clients -> non-blocking no-ops that must not panic.
	g.broadcastAgentLog("agent-1", map[string]interface{}{"message": "x"})
	g.broadcastAgentLogBatch("agent-1", []interface{}{map[string]interface{}{"message": "x"}})
}

func TestWlhCovHandleLogConfigUpdateBadBody(t *testing.T) {
	g := wlhCovNilDBGateway()
	req := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader("{not-json"))
	w := httptest.NewRecorder()
	g.handleLogConfigUpdate(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestWlhCovHandleLogConfigUpdateAgentNotConnected(t *testing.T) {
	g := wlhCovNilDBGateway()
	req := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(`{"agent_id":"missing","global_level":"info"}`))
	w := httptest.NewRecorder()
	g.handleLogConfigUpdate(w, req)
	if w.Code != http.StatusConflict {
		t.Fatalf("want 409, got %d", w.Code)
	}
}

func TestWlhCovHandleLogConfigUpdateChannelFull(t *testing.T) {
	g, mock := wlhCovGateway(t)
	// The setting is saved first (the agent gets it again on connect).
	mock.ExpectExec("INSERT INTO agent_configurations \\(agent_id, log_level").
		WithArgs("debug", true, "agent-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	// Unbuffered command channel with no reader -> send fails -> default branch.
	agent := &AgentConnection{ID: "agent-1", commandChannel: make(chan GatewayMessage)}
	g.agents["agent-1"] = agent
	req := httptest.NewRequest(http.MethodPost, "/x",
		strings.NewReader(`{"agent_id":"agent-1","global_level":"debug","enable_remote_logging":true}`))
	w := httptest.NewRecorder()
	g.handleLogConfigUpdate(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 (channel full), got %d", w.Code)
	}
}

func TestWlhCovHandleLogConfigUpdateSuccess(t *testing.T) {
	g, mock := wlhCovGateway(t)
	// Buffered channel so the send succeeds without a reader.
	agent := &AgentConnection{ID: "agent-1", commandChannel: make(chan GatewayMessage, 1)}
	g.agents["agent-1"] = agent
	mock.ExpectExec("INSERT INTO agent_configurations \\(agent_id, log_level").
		WithArgs("debug", true, "agent-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodPost, "/x",
		strings.NewReader(`{"agent_id":"agent-1","global_level":"debug","enable_remote_logging":true}`))
	w := httptest.NewRecorder()
	g.handleLogConfigUpdate(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if agent.LogLevel != "debug" || !agent.RemoteLogging {
		t.Fatalf("agent connection state not updated: level=%q remote=%v", agent.LogLevel, agent.RemoteLogging)
	}
	// Drain the queued command so nothing leaks.
	<-agent.commandChannel
}

// An unknown level is rejected before anything is stored or sent.
func TestWlhCovHandleLogConfigUpdateInvalidLevel(t *testing.T) {
	g := wlhCovNilDBGateway()
	agent := &AgentConnection{ID: "agent-1", commandChannel: make(chan GatewayMessage, 1)}
	g.agents["agent-1"] = agent
	req := httptest.NewRequest(http.MethodPost, "/x",
		strings.NewReader(`{"agent_id":"agent-1","global_level":"verbose","enable_remote_logging":true}`))
	w := httptest.NewRecorder()
	g.handleLogConfigUpdate(w, req)
	if w.Code != http.StatusBadRequest || len(agent.commandChannel) != 0 {
		t.Fatalf("want 400 and nothing sent, got %d (queued %d)", w.Code, len(agent.commandChannel))
	}
}

// A failed save is reported, not swallowed, and nothing is sent.
func TestWlhCovHandleLogConfigUpdateSaveError(t *testing.T) {
	g, mock := wlhCovGateway(t)
	mock.ExpectExec("INSERT INTO agent_configurations \\(agent_id, log_level").WillReturnError(sql.ErrConnDone)
	agent := &AgentConnection{ID: "agent-1", commandChannel: make(chan GatewayMessage, 1)}
	g.agents["agent-1"] = agent
	req := httptest.NewRequest(http.MethodPost, "/x",
		strings.NewReader(`{"agent_id":"agent-1","global_level":"info","enable_remote_logging":true}`))
	w := httptest.NewRecorder()
	g.handleLogConfigUpdate(w, req)
	if w.Code != http.StatusInternalServerError || len(agent.commandChannel) != 0 {
		t.Fatalf("want 500 and nothing sent, got %d (queued %d)", w.Code, len(agent.commandChannel))
	}
}

func TestWlhCovHandleGetLogConfigMissingAgent(t *testing.T) {
	g := wlhCovNilDBGateway()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.handleGetLogConfig(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestWlhCovHandleGetLogConfigConnectedAgent(t *testing.T) {
	g := wlhCovNilDBGateway()
	g.agents["agent-1"] = &AgentConnection{ID: "agent-1", LogLevel: "warning", RemoteLogging: false}
	req := httptest.NewRequest(http.MethodGet, "/x?agent_id=agent-1", nil)
	w := httptest.NewRecorder()
	g.handleGetLogConfig(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"global_level":"warning"`) {
		t.Fatalf("expected in-memory level echoed, got %s", w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"agent_connected":true`) {
		t.Fatalf("expected agent_connected true, got %s", w.Body.String())
	}
}

func TestWlhCovHandleGetLogConfigFromDB(t *testing.T) {
	g, mock := wlhCovGateway(t)
	rows := sqlmock.NewRows([]string{"log_level", "remote_logging_enabled"}).AddRow("debug", false)
	mock.ExpectQuery("SELECT log_level, remote_logging_enabled FROM agent_configurations").
		WithArgs("agent-1").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/x?agent_id=agent-1", nil)
	w := httptest.NewRecorder()
	g.handleGetLogConfig(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"global_level":"debug"`) {
		t.Fatalf("expected DB level echoed, got %s", w.Body.String())
	}
}

func TestWlhCovPushLogConfigToAgentNilDB(t *testing.T) {
	// dbManager nil -> immediate return, no panic.
	g := &Gateway{}
	g.pushLogConfigToAgent(&AgentConnection{ID: "agent-1"})
}

func TestWlhCovPushLogConfigToAgentNoRow(t *testing.T) {
	g, mock := wlhCovGateway(t)
	mock.ExpectQuery("SELECT log_level, remote_logging_enabled FROM agent_configurations").
		WithArgs("agent-1").WillReturnError(errors.New("no rows"))
	// Query error -> early return, no push.
	g.pushLogConfigToAgent(&AgentConnection{ID: "agent-1"})
}

// "info + remote on" is pushed too: it is the agent's default only when its
// local config does not switch remote logging off.
func TestWlhCovPushLogConfigToAgentDefaultPushed(t *testing.T) {
	g, mock := wlhCovGateway(t)
	rows := sqlmock.NewRows([]string{"log_level", "remote_logging_enabled"}).AddRow("info", true)
	mock.ExpectQuery("SELECT log_level, remote_logging_enabled FROM agent_configurations").
		WithArgs("agent-1").WillReturnRows(rows)
	agent := &AgentConnection{ID: "agent-1", commandChannel: make(chan GatewayMessage, 1)}
	g.pushLogConfigToAgent(agent)
	if len(agent.commandChannel) != 1 {
		t.Fatal("the stored config must be pushed")
	}
}

func TestWlhCovPushLogConfigToAgentPushed(t *testing.T) {
	g, mock := wlhCovGateway(t)
	rows := sqlmock.NewRows([]string{"log_level", "remote_logging_enabled"}).AddRow("debug", false)
	mock.ExpectQuery("SELECT log_level, remote_logging_enabled FROM agent_configurations").
		WithArgs("agent-1").WillReturnRows(rows)
	agent := &AgentConnection{ID: "agent-1", commandChannel: make(chan GatewayMessage, 1)}
	g.pushLogConfigToAgent(agent)
	if agent.LogLevel != "debug" || agent.RemoteLogging {
		t.Fatalf("connection state not updated: level=%q remote=%v", agent.LogLevel, agent.RemoteLogging)
	}
	if len(agent.commandChannel) != 1 {
		t.Fatal("non-default config must be queued for push")
	}
	<-agent.commandChannel
}

func TestWlhCovGetLogStatsNilDB(t *testing.T) {
	g := wlhCovNilDBGateway()
	res, err := g.getLogStats("agent-1", 24)
	if err != nil || res != nil {
		t.Fatalf("nil db must return nil,nil; got %v,%v", res, err)
	}
}

func TestWlhCovGetLogStatsQueryError(t *testing.T) {
	g, mock := wlhCovGateway(t)
	mock.ExpectQuery("FROM agent_logs_stats").WillReturnError(errors.New("query boom"))
	if _, err := g.getLogStats("", 24); err == nil {
		t.Fatal("expected query error to propagate")
	}
}

func TestWlhCovGetLogStatsHappy(t *testing.T) {
	g, mock := wlhCovGateway(t)
	now := time.Now().UTC()
	rows := sqlmock.NewRows([]string{"agent_id", "level", "component", "count", "first_log", "last_log", "hour"}).
		AddRow("agent-1", "info", "core", 5, now, now, now)
	mock.ExpectQuery("FROM agent_logs_stats").WithArgs(24, "agent-1").WillReturnRows(rows)

	res, err := g.getLogStats("agent-1", 24)
	if err != nil {
		t.Fatalf("getLogStats: %v", err)
	}
	if len(res) != 1 || res[0].AgentID != "agent-1" || res[0].Count != 5 {
		t.Fatalf("unexpected stats result: %+v", res)
	}
}

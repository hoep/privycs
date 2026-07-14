package main

// Coverage tests for the command-tracking HTTP API handlers in
// command_tracking_api.go.
//
// All tests drive the handlers via httptest + sqlmock; no real database,
// network, exec or live agent WebSocket is touched. handleCreateCommand's
// notifyAgentCommand path runs against an empty agents map (broadcastToAgent
// no-ops when the agent is not connected), so no real Conn dispatch occurs.
//
// The CommandTracker is constructed as a bare struct (NOT via NewCommandTracker)
// to avoid spawning the monitorTimeouts goroutine/timer loop.
//
// Unique prefix for all helpers/tests in this file: cmdTrkCov*.

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// cmdTrkCovTracker builds a CommandTracker as a bare struct over the supplied
// mocked DB, avoiding the timeout-monitoring goroutine started by
// NewCommandTracker.
func cmdTrkCovTracker(db *sql.DB) *CommandTracker {
	return &CommandTracker{
		db:          db,
		commands:    make(map[uuid.UUID]*Command),
		agentIndex:  make(map[string][]uuid.UUID),
		stopMonitor: make(chan struct{}),
	}
}

// cmdTrkCovGateway builds a Gateway whose dbManager/connectionPool resolve to
// the same mocked *sql.DB and whose commandTracker shares that DB.
func cmdTrkCovGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	pool := &ConnectionPoolManager{currentDB: db}
	g := &Gateway{
		dbManager:      &DatabaseManager{connectionPool: pool},
		connectionPool: pool,
		agents:         map[string]*AgentConnection{},
		commandTracker: cmdTrkCovTracker(db),
	}
	return g, mock
}

// cmdTrkCovUserCtx attaches user_id/username so getUserFromContext succeeds.
func cmdTrkCovUserCtx(r *http.Request) *http.Request {
	ctx := context.WithValue(r.Context(), ctxKeyUserID, "u-1")
	ctx = context.WithValue(ctx, ctxKeyUsername, "admin")
	return r.WithContext(ctx)
}

// cmdTrkCovCommandColumns mirrors the 26-column SELECT in queryCommands.
var cmdTrkCovCommandColumns = []string{
	"id", "command_type", "command_payload", "agent_id", "interface_id", "peer_id",
	"state", "initiated_by_user_id", "initiated_by_username",
	"created_at", "acknowledged_at", "executing_at", "completed_at",
	"acknowledgment_timeout_ms", "execution_timeout_ms",
	"success", "error_message", "result_data", "pre_state", "post_state",
	"retry_count", "max_retries", "parent_command_id", "metadata",
	"deleted_at", "updated_at",
}

// ---------------------------------------------------------------------------
// handleListCommands
// ---------------------------------------------------------------------------

func TestCmdTrkCovHandleListCommands_OK(t *testing.T) {
	g, mock := cmdTrkCovGateway(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM commands`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`FROM commands`).
		WillReturnRows(sqlmock.NewRows(cmdTrkCovCommandColumns))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/commands?state=pending&agent_id=a1&limit=5&offset=0", nil)
	rec := httptest.NewRecorder()
	g.handleListCommands(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp["success"] != true {
		t.Fatalf("expected success true, got %v", resp["success"])
	}
}

func TestCmdTrkCovHandleListCommands_CountError(t *testing.T) {
	g, mock := cmdTrkCovGateway(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM commands`).WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/commands", nil)
	rec := httptest.NewRecorder()
	g.handleListCommands(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestCmdTrkCovHandleListCommands_QueryError(t *testing.T) {
	g, mock := cmdTrkCovGateway(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM commands`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(3))
	mock.ExpectQuery(`FROM commands`).WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/commands", nil)
	rec := httptest.NewRecorder()
	g.handleListCommands(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// ---------------------------------------------------------------------------
// handleGetCommand
// ---------------------------------------------------------------------------

func TestCmdTrkCovHandleGetCommand_OK(t *testing.T) {
	g, _ := cmdTrkCovGateway(t)
	cmd := NewCommand(CommandTypeConfigReload, CommandPayload{}, "a1", "u-1", "admin")
	g.commandTracker.commands[cmd.ID] = cmd

	req := httptest.NewRequest(http.MethodGet, "/api/v1/commands/"+cmd.ID.String(), nil)
	req = mux.SetURLVars(req, map[string]string{"id": cmd.ID.String()})
	rec := httptest.NewRecorder()
	g.handleGetCommand(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestCmdTrkCovHandleGetCommand_BadID(t *testing.T) {
	g, _ := cmdTrkCovGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/commands/nope", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "nope"})
	rec := httptest.NewRecorder()
	g.handleGetCommand(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestCmdTrkCovHandleGetCommand_NotFound(t *testing.T) {
	g, _ := cmdTrkCovGateway(t)
	id := uuid.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/commands/"+id.String(), nil)
	req = mux.SetURLVars(req, map[string]string{"id": id.String()})
	rec := httptest.NewRecorder()
	g.handleGetCommand(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// ---------------------------------------------------------------------------
// handleGetAgentCommands
// ---------------------------------------------------------------------------

func TestCmdTrkCovHandleGetAgentCommands_OK(t *testing.T) {
	g, _ := cmdTrkCovGateway(t)
	cmd := NewCommand(CommandTypeConfigReload, CommandPayload{}, "agent-x", "u-1", "admin")
	g.commandTracker.commands[cmd.ID] = cmd
	g.commandTracker.agentIndex["agent-x"] = []uuid.UUID{cmd.ID}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/commands/agent/agent-x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-x"})
	rec := httptest.NewRecorder()
	g.handleGetAgentCommands(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp["count"].(float64) != 1 {
		t.Fatalf("expected count 1, got %v", resp["count"])
	}
}

func TestCmdTrkCovHandleGetAgentCommands_MissingID(t *testing.T) {
	g, _ := cmdTrkCovGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/commands/agent/", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": ""})
	rec := httptest.NewRecorder()
	g.handleGetAgentCommands(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// ---------------------------------------------------------------------------
// handleCreateCommand
// ---------------------------------------------------------------------------

// cmdTrkCovConnectAgent registers a connected agent whose command channel is
// buffered, so the tracked dispatch seam can actually deliver to it.
func cmdTrkCovConnectAgent(g *Gateway, agentID string) chan GatewayMessage {
	ch := make(chan GatewayMessage, 1)
	g.agents[agentID] = &AgentConnection{ID: agentID, commandChannel: ch}
	return ch
}

func TestCmdTrkCovHandleCreateCommand_OK(t *testing.T) {
	g, mock := cmdTrkCovGateway(t)
	mock.ExpectExec(`INSERT INTO commands`).WillReturnResult(sqlmock.NewResult(1, 1))
	commandCh := cmdTrkCovConnectAgent(g, "agent-x")

	body := `{"command_type":"system.status","payload":{},"agent_id":"agent-x"}`
	req := cmdTrkCovUserCtx(httptest.NewRequest(http.MethodPost, "/api/v1/commands", strings.NewReader(body)))
	rec := httptest.NewRecorder()
	g.handleCreateCommand(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d body=%s", rec.Code, rec.Body.String())
	}

	// The command must actually have been dispatched to the agent, and it must
	// carry a command_id -- that is the ONLY thing that makes the agent route it
	// to its acknowledging handler instead of the fire-and-forget switch.
	select {
	case msg := <-commandCh:
		data := msg.Data
		if data["command_id"] == nil || data["command_id"] == "" {
			t.Fatalf("dispatched command carries no command_id: %+v", data)
		}
		if data["command_type"] != "system.status" {
			t.Fatalf("unexpected command_type: %+v", data["command_type"])
		}
	default:
		t.Fatal("command was never dispatched to the connected agent")
	}
}

// A command type with no working agent handler must be refused at the edge
// rather than dispatched and reported as a fake success.
func TestCmdTrkCovHandleCreateCommand_UntrackedType(t *testing.T) {
	g, _ := cmdTrkCovGateway(t)

	body := `{"command_type":"config.reload","payload":{},"agent_id":"agent-x"}`
	req := cmdTrkCovUserCtx(httptest.NewRequest(http.MethodPost, "/api/v1/commands", strings.NewReader(body)))
	rec := httptest.NewRecorder()
	g.handleCreateCommand(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// An arbitrary, never-reviewed command_type must not reach an agent.
func TestCmdTrkCovHandleCreateCommand_ArbitraryTypeRejected(t *testing.T) {
	g, _ := cmdTrkCovGateway(t)
	commandCh := cmdTrkCovConnectAgent(g, "agent-x")

	body := `{"command_type":"firewall.flush","payload":{},"agent_id":"agent-x"}`
	req := cmdTrkCovUserCtx(httptest.NewRequest(http.MethodPost, "/api/v1/commands", strings.NewReader(body)))
	rec := httptest.NewRecorder()
	g.handleCreateCommand(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d body=%s", rec.Code, rec.Body.String())
	}
	if len(commandCh) != 0 {
		t.Fatal("an unlisted command type was dispatched to the agent")
	}
}

// An offline agent must not produce a green 201 for a command it never received.
func TestCmdTrkCovHandleCreateCommand_AgentOffline(t *testing.T) {
	g, mock := cmdTrkCovGateway(t)
	mock.ExpectExec(`INSERT INTO commands`).WillReturnResult(sqlmock.NewResult(1, 1))

	body := `{"command_type":"system.status","payload":{},"agent_id":"agent-offline"}`
	req := cmdTrkCovUserCtx(httptest.NewRequest(http.MethodPost, "/api/v1/commands", strings.NewReader(body)))
	rec := httptest.NewRecorder()
	g.handleCreateCommand(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d body=%s", rec.Code, rec.Body.String())
	}
	// The command is still persisted and tracked, so its outcome is recorded.
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("command was not persisted: %v", err)
	}
}

func TestCmdTrkCovHandleCreateCommand_BadBody(t *testing.T) {
	g, _ := cmdTrkCovGateway(t)
	req := cmdTrkCovUserCtx(httptest.NewRequest(http.MethodPost, "/api/v1/commands", strings.NewReader("{not json")))
	rec := httptest.NewRecorder()
	g.handleCreateCommand(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestCmdTrkCovHandleCreateCommand_Unauthorized(t *testing.T) {
	g, _ := cmdTrkCovGateway(t)
	// No user_id in context -> getUserFromContext fails -> 401.
	body := `{"command_type":"config.reload","payload":{},"agent_id":"agent-x"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/commands", strings.NewReader(body))
	rec := httptest.NewRecorder()
	g.handleCreateCommand(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestCmdTrkCovHandleCreateCommand_PersistError(t *testing.T) {
	g, mock := cmdTrkCovGateway(t)
	mock.ExpectExec(`INSERT INTO commands`).WillReturnError(sql.ErrConnDone)

	body := `{"command_type":"system.status","payload":{},"agent_id":"agent-x"}`
	req := cmdTrkCovUserCtx(httptest.NewRequest(http.MethodPost, "/api/v1/commands", strings.NewReader(body)))
	rec := httptest.NewRecorder()
	g.handleCreateCommand(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// ---------------------------------------------------------------------------
// handleGetCommandStats
// ---------------------------------------------------------------------------

func TestCmdTrkCovHandleGetCommandStats_OK(t *testing.T) {
	g, mock := cmdTrkCovGateway(t)
	mock.ExpectQuery(`FROM commands`).
		WillReturnRows(sqlmock.NewRows([]string{
			"total", "active", "successful", "failed", "timed_out", "avg_latency", "avg_duration",
		}).AddRow(10, 2, 6, 1, 1, 12.5, 240.0))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/commands/stats", nil)
	rec := httptest.NewRecorder()
	g.handleGetCommandStats(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp["success"] != true {
		t.Fatalf("expected success true, got %v", resp["success"])
	}
}

func TestCmdTrkCovHandleGetCommandStats_Error(t *testing.T) {
	g, mock := cmdTrkCovGateway(t)
	mock.ExpectQuery(`FROM commands`).WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/commands/stats", nil)
	rec := httptest.NewRecorder()
	g.handleGetCommandStats(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// ---------------------------------------------------------------------------
// createCommandMessage + getUserFromContext (helpers)
// ---------------------------------------------------------------------------

func TestCmdTrkCovCreateCommandMessage(t *testing.T) {
	cmd := NewCommand(CommandTypeConfigReload, CommandPayload{"k": "v"}, "a1", "u-1", "admin")
	b, err := createCommandMessage(cmd)
	if err != nil {
		t.Fatalf("createCommandMessage: %v", err)
	}
	var m map[string]interface{}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if m["type"] != "command" {
		t.Fatalf("expected type command, got %v", m["type"])
	}
}

func TestCmdTrkCovGetUserFromContext(t *testing.T) {
	r := cmdTrkCovUserCtx(httptest.NewRequest(http.MethodGet, "/", nil))
	uid, uname, err := getUserFromContext(r)
	if err != nil || uid != "u-1" || uname != "admin" {
		t.Fatalf("expected u-1/admin, got %q/%q err=%v", uid, uname, err)
	}

	// Missing user_id -> error.
	if _, _, err := getUserFromContext(httptest.NewRequest(http.MethodGet, "/", nil)); err == nil {
		t.Fatalf("expected error for missing user context")
	}
}

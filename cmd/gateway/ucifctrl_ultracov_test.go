package main

// Coverage for cmd/gateway/interfaces_control.go.
//
// Strategy: drive the cleanly-reachable branches of the interface start/stop/
// restart HTTP handlers plus the two non-HTTP helpers (SendInterfaceControl
// Command, logInterfaceControlEvent) via httptest + go-sqlmock. Deep happy
// paths that require a live agent websocket or the OverlayNamespaceManager
// shelling out to `ip netns` are deliberately skipped; we cover the 404 / 500 /
// 503 error branches, the overlay dispatch, and the "no peers" fast paths.
//
// Every top-level identifier is prefixed UcIfCtrl to avoid collision with
// sibling test files in package main.

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

func ucIfCtrlGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &Gateway{
		dbManager:         &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
		agents:            map[string]*AgentConnection{},
		interfaceCommands: map[string]*InterfaceCommandContext{},
		// The start/stop/restart handlers dispatch on the TRACKED path, which
		// touches g.commandTracker. Without one they nil-panic. Mirrors ctdGateway
		// (command_tracked_dispatch_test.go).
		commandTracker: &CommandTracker{
			db:          db,
			commands:    make(map[uuid.UUID]*Command),
			agentIndex:  make(map[string][]uuid.UUID),
			stopMonitor: make(chan struct{}),
		},
	}, mock
}

func ucIfCtrlBodyHas(w *httptest.ResponseRecorder, substr string) bool {
	return bytes.Contains(w.Body.Bytes(), []byte(substr))
}

func ucIfCtrlReq(method, id string) *http.Request {
	req := httptest.NewRequest(method, "/api/v1/interfaces/"+id+"/control", nil)
	return mux.SetURLVars(req, map[string]string{"id": id})
}

// ---------------------------------------------------------------------------
// SendInterfaceControlCommand -- agent-not-found branch (no live websocket).
// ---------------------------------------------------------------------------

func TestUcIfCtrlSendCommand_AgentNotFound(t *testing.T) {
	g, _ := ucIfCtrlGateway(t)

	reqID, err := g.SendInterfaceControlCommand("ghost", 7, "wg0", "start", "u@x", map[string]interface{}{
		"command": "start_wireguard_interface",
	})
	if !errors.Is(err, ErrAgentNotFound) {
		t.Fatalf("expected ErrAgentNotFound, got %v", err)
	}
	if reqID != "" {
		t.Fatalf("expected empty request id on failure, got %q", reqID)
	}
}

// ---------------------------------------------------------------------------
// logInterfaceControlEvent -- both the insert-ok and insert-error branches.
// The function never returns; we assert only that sqlmock expectations are met
// (i.e. the correct INSERT was issued regardless of its result).
// ---------------------------------------------------------------------------

func TestUcIfCtrlLogEvent_InsertOK(t *testing.T) {
	g, mock := ucIfCtrlGateway(t)
	mock.ExpectExec("INSERT INTO interface_control_events").
		WillReturnResult(sqlmock.NewResult(1, 1))

	g.logInterfaceControlEvent(context.Background(), 5, "wg0", "a1", "start", "u@x", true, "",
		map[string]interface{}{"command": "start_wireguard_interface"})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expectations: %v", err)
	}
}

func TestUcIfCtrlLogEvent_InsertError(t *testing.T) {
	g, mock := ucIfCtrlGateway(t)
	mock.ExpectExec("INSERT INTO interface_control_events").
		WillReturnError(errors.New("boom"))

	// Must not panic even when the insert fails.
	g.logInterfaceControlEvent(context.Background(), 5, "wg0", "a1", "stop", "u@x", false, "some error", nil)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expectations: %v", err)
	}
}

// ---------------------------------------------------------------------------
// HandleStartInterface
// ---------------------------------------------------------------------------

func TestUcIfCtrlStart_NotFound_404(t *testing.T) {
	g, mock := ucIfCtrlGateway(t)
	// Empty result set -> Row.Scan returns sql.ErrNoRows -> handler 404s.
	mock.ExpectQuery("FROM wireguard_interfaces").WithArgs("42").
		WillReturnRows(sqlmock.NewRows([]string{"id", "agent_id", "interface_name", "interface_role"}))

	w := httptest.NewRecorder()
	g.HandleStartInterface(w, ucIfCtrlReq(http.MethodPost, "42"))

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !ucIfCtrlBodyHas(w, "not found") {
		t.Errorf("expected 'not found' body, got %s", w.Body.String())
	}
}

func TestUcIfCtrlStart_DBError_500(t *testing.T) {
	g, mock := ucIfCtrlGateway(t)
	mock.ExpectQuery("FROM wireguard_interfaces").WithArgs("9").
		WillReturnError(errors.New("connection reset"))

	w := httptest.NewRecorder()
	g.HandleStartInterface(w, ucIfCtrlReq(http.MethodPost, "9"))

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestUcIfCtrlStart_StandardAgentMissing_503(t *testing.T) {
	g, mock := ucIfCtrlGateway(t)
	mock.ExpectQuery("FROM wireguard_interfaces").WithArgs("3").
		WillReturnRows(sqlmock.NewRows([]string{"id", "agent_id", "interface_name", "interface_role"}).
			AddRow(3, "no-such-agent", "wg0", "server"))
	// The tracked dispatch PERSISTS the command before discovering the agent is
	// offline: the attempt is now recorded (and dead-letter-eligible) rather than
	// lost. The 503 and the control-event row are unchanged.
	mock.ExpectExec("INSERT INTO commands").
		WillReturnResult(sqlmock.NewResult(1, 1))
	// logInterfaceControlEvent fires before the 503 response.
	mock.ExpectExec("INSERT INTO interface_control_events").
		WillReturnResult(sqlmock.NewResult(1, 1))

	w := httptest.NewRecorder()
	g.HandleStartInterface(w, ucIfCtrlReq(http.MethodPost, "3"))

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestUcIfCtrlStart_OverlayNoPeers_200(t *testing.T) {
	g, mock := ucIfCtrlGateway(t)
	mock.ExpectQuery("FROM wireguard_interfaces").WithArgs("11").
		WillReturnRows(sqlmock.NewRows([]string{"id", "agent_id", "interface_name", "interface_role"}).
			AddRow(11, "a1", "ovl0", "overlay_providers"))
	// handleStartOverlayProviders -> ListInterfacePeersRows -> no rows.
	mock.ExpectQuery("FROM wireguard_peers").WithArgs(11).
		WillReturnRows(sqlmock.NewRows([]string{"id", "peer_name"}))

	w := httptest.NewRecorder()
	g.HandleStartInterface(w, ucIfCtrlReq(http.MethodPost, "11"))

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !ucIfCtrlBodyHas(w, "No peers to activate") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

func TestUcIfCtrlStart_OverlayPeersQueryError_500(t *testing.T) {
	g, mock := ucIfCtrlGateway(t)
	mock.ExpectQuery("FROM wireguard_interfaces").WithArgs("12").
		WillReturnRows(sqlmock.NewRows([]string{"id", "agent_id", "interface_name", "interface_role"}).
			AddRow(12, "a1", "ovl0", "overlay_providers"))
	mock.ExpectQuery("FROM wireguard_peers").WithArgs(12).
		WillReturnError(errors.New("query failed"))

	w := httptest.NewRecorder()
	g.HandleStartInterface(w, ucIfCtrlReq(http.MethodPost, "12"))

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleStopInterface
// ---------------------------------------------------------------------------

func TestUcIfCtrlStop_NotFound_404(t *testing.T) {
	g, mock := ucIfCtrlGateway(t)
	mock.ExpectQuery("FROM wireguard_interfaces").WithArgs("42").
		WillReturnRows(sqlmock.NewRows([]string{"id", "agent_id", "interface_name", "interface_role"}))

	w := httptest.NewRecorder()
	g.HandleStopInterface(w, ucIfCtrlReq(http.MethodPost, "42"))

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestUcIfCtrlStop_StandardAgentMissing_503(t *testing.T) {
	g, mock := ucIfCtrlGateway(t)
	mock.ExpectQuery("FROM wireguard_interfaces").WithArgs("4").
		WillReturnRows(sqlmock.NewRows([]string{"id", "agent_id", "interface_name", "interface_role"}).
			AddRow(4, "no-such-agent", "wg0", "server"))
	// Tracked dispatch persists before the offline-agent error (see the start case).
	mock.ExpectExec("INSERT INTO commands").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("INSERT INTO interface_control_events").
		WillReturnResult(sqlmock.NewResult(1, 1))

	w := httptest.NewRecorder()
	g.HandleStopInterface(w, ucIfCtrlReq(http.MethodPost, "4"))

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestUcIfCtrlStop_OverlayNoActivePeers_200(t *testing.T) {
	g, mock := ucIfCtrlGateway(t)
	mock.ExpectQuery("FROM wireguard_interfaces").WithArgs("13").
		WillReturnRows(sqlmock.NewRows([]string{"id", "agent_id", "interface_name", "interface_role"}).
			AddRow(13, "a1", "ovl0", "overlay_providers"))
	// handleStopOverlayProviders -> ListInterfacePeersWithNamespaceRows -> none.
	mock.ExpectQuery("FROM wireguard_peers").WithArgs(13).
		WillReturnRows(sqlmock.NewRows([]string{"id", "peer_name"}))
	// then SetInterfaceStatus(inactive) via WireGuardSQL.
	mock.ExpectExec("UPDATE wireguard_interfaces SET status").
		WillReturnResult(sqlmock.NewResult(0, 1))

	w := httptest.NewRecorder()
	g.HandleStopInterface(w, ucIfCtrlReq(http.MethodPost, "13"))

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !ucIfCtrlBodyHas(w, "No active peers to deactivate") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

func TestUcIfCtrlStop_OverlayPeersQueryError_500(t *testing.T) {
	g, mock := ucIfCtrlGateway(t)
	mock.ExpectQuery("FROM wireguard_interfaces").WithArgs("14").
		WillReturnRows(sqlmock.NewRows([]string{"id", "agent_id", "interface_name", "interface_role"}).
			AddRow(14, "a1", "ovl0", "overlay_providers"))
	mock.ExpectQuery("FROM wireguard_peers").WithArgs(14).
		WillReturnError(errors.New("query failed"))

	w := httptest.NewRecorder()
	g.HandleStopInterface(w, ucIfCtrlReq(http.MethodPost, "14"))

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleRestartInterface (uses the *WithObfuscation detail row = 5 columns).
// ---------------------------------------------------------------------------

func ucIfCtrlRestartCols() []string {
	return []string{"id", "agent_id", "interface_name", "interface_role", "obfuscation_enabled"}
}

func TestUcIfCtrlRestart_NotFound_404(t *testing.T) {
	g, mock := ucIfCtrlGateway(t)
	mock.ExpectQuery("FROM wireguard_interfaces").WithArgs("42").
		WillReturnRows(sqlmock.NewRows(ucIfCtrlRestartCols()))

	w := httptest.NewRecorder()
	g.HandleRestartInterface(w, ucIfCtrlReq(http.MethodPost, "42"))

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestUcIfCtrlRestart_DBError_500(t *testing.T) {
	g, mock := ucIfCtrlGateway(t)
	mock.ExpectQuery("FROM wireguard_interfaces").WithArgs("8").
		WillReturnError(errors.New("connection reset"))

	w := httptest.NewRecorder()
	g.HandleRestartInterface(w, ucIfCtrlReq(http.MethodPost, "8"))

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestUcIfCtrlRestart_StandardAgentMissing_503(t *testing.T) {
	g, mock := ucIfCtrlGateway(t)
	mock.ExpectQuery("FROM wireguard_interfaces").WithArgs("5").
		WillReturnRows(sqlmock.NewRows(ucIfCtrlRestartCols()).
			AddRow(5, "no-such-agent", "wg0", "server", true))
	// Tracked dispatch persists before the offline-agent error (see the start case).
	mock.ExpectExec("INSERT INTO commands").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("INSERT INTO interface_control_events").
		WillReturnResult(sqlmock.NewResult(1, 1))

	w := httptest.NewRecorder()
	g.HandleRestartInterface(w, ucIfCtrlReq(http.MethodPost, "5"))

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestUcIfCtrlRestart_OverlayNoPeers_200(t *testing.T) {
	g, mock := ucIfCtrlGateway(t)
	mock.ExpectQuery("FROM wireguard_interfaces").WithArgs("15").
		WillReturnRows(sqlmock.NewRows(ucIfCtrlRestartCols()).
			AddRow(15, "a1", "ovl0", "overlay_providers", false))
	// handleRestartOverlayProviders -> ListInterfacePeersAndNamespaceRows -> none.
	mock.ExpectQuery("FROM wireguard_peers").WithArgs(15).
		WillReturnRows(sqlmock.NewRows([]string{"id", "peer_name", "network_namespace"}))

	w := httptest.NewRecorder()
	g.HandleRestartInterface(w, ucIfCtrlReq(http.MethodPost, "15"))

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !ucIfCtrlBodyHas(w, "No peers to restart") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

func TestUcIfCtrlRestart_OverlayPeersQueryError_500(t *testing.T) {
	g, mock := ucIfCtrlGateway(t)
	mock.ExpectQuery("FROM wireguard_interfaces").WithArgs("16").
		WillReturnRows(sqlmock.NewRows(ucIfCtrlRestartCols()).
			AddRow(16, "a1", "ovl0", "overlay_providers", false))
	mock.ExpectQuery("FROM wireguard_peers").WithArgs(16).
		WillReturnError(errors.New("query failed"))

	w := httptest.NewRecorder()
	g.HandleRestartInterface(w, ucIfCtrlReq(http.MethodPost, "16"))

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

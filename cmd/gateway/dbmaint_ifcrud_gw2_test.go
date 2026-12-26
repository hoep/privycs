package main

// Coverage tests for db_maintenance_api.go + interfaces_handlers_crud.go
// (Phase Gw2). Targets:
//   - db_maintenance_api.go: the execCommand-backed pg_repack discovery/
//     install branches (HandleGetPgRepackStatus / HandleInstallPgRepack) and
//     the "operation already running" short-circuits for VACUUM/REPACK/
//     REINDEX/ANALYZE, none of which were covered previously.
//   - interfaces_handlers_crud.go: HandleUpdateInterface / HandleDeleteInterface
//     HTTP+DB branches (twin-clone guard, not-found, generic DB error,
//     Role×Mode validation, overlay_clients provider guard, DB-only vs
//     full-restart update paths, and the overlay-interface delete cleanup
//     which shells out via execCommand).
//
// All exec calls go through the package-level execCommand DI seam (see
// exec_helper.go) -- no real iptables/ip/wg-quick/which/pg_repack/apt-get
// process ever runs. All DB access goes through a per-test sqlmock-backed
// *sql.DB; unregistered calls deliberately error (Strategy 1) and are
// swallowed by the handlers' own error-tolerant paths (documented at each
// call site below) -- this includes the digital-twin autosync guard's own
// internal lookups (settings cache + listTwinsBySource), which always run
// once enforceNotManagedTwinClone decides "not a clone" and are harmless
// noise against our ordered expectations.
//
// NOT t.Parallel anywhere in this file: execCommand and the maintenance
// operations registry (runningOperations) are process-global.

import (
	"bytes"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// ===========================================================================
// shared helpers (unique prefix gw2 to avoid collisions)
// ===========================================================================

// gw2SwapExec swaps the package-level execCommand for the test's duration.
func gw2SwapExec(t *testing.T, fn func(name string, arg ...string) *exec.Cmd) {
	t.Helper()
	old := execCommand
	t.Cleanup(func() { execCommand = old })
	execCommand = fn
}

// gw2IfGateway builds a *Gateway wired to a sqlmock-backed DatabaseManager
// and returns the mock so callers can register expectations.
func gw2IfGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &Gateway{
		dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
	}, mock
}

// gw2DbmHandler builds a DBMaintenanceAPIHandler backed by a sqlmock *sql.DB.
func gw2DbmHandler(t *testing.T) (*DBMaintenanceAPIHandler, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return NewDBMaintenanceAPIHandler(func() *sql.DB { return db }), mock
}

// gw2ResetOps snapshots-then-clears the package-global maintenance operation
// registry for the duration of a test, restoring an empty map afterwards
// (mirrors the pattern already used in db_maintenance_api_test.go).
func gw2ResetOps(t *testing.T) {
	t.Helper()
	operationsMutex.Lock()
	runningOperations = map[string]*RunningOperation{}
	operationsMutex.Unlock()
	t.Cleanup(func() {
		operationsMutex.Lock()
		runningOperations = map[string]*RunningOperation{}
		operationsMutex.Unlock()
	})
}

// ===========================================================================
// HandleGetPgRepackStatus -- execCommand-driven branches (which/apt-get/
// dnf/yum discovery), not covered by any existing test.
// ===========================================================================

func TestGw2Dbm_PgRepackStatus_NoPkgManagerFound(t *testing.T) {
	h, mock := gw2DbmHandler(t)
	mock.ExpectQuery(`version\(\)`).
		WillReturnRows(sqlmock.NewRows([]string{"version"}).AddRow("PostgreSQL 15.4 on x86_64-pc-linux-gnu"))
	mock.ExpectQuery(`pg_extension`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	gw2SwapExec(t, func(name string, arg ...string) *exec.Cmd {
		// Every "which" lookup (pg_repack, apt-get, dnf, yum) fails.
		return exec.Command("false")
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/maintenance/db/repack/status", nil)
	w := httptest.NewRecorder()
	h.HandleGetPgRepackStatus(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	body := w.Body.String()
	if !strings.Contains(body, `"installed":false`) {
		t.Errorf("expected installed:false: %s", body)
	}
	if !strings.Contains(body, `"can_install":false`) {
		t.Errorf("expected can_install:false: %s", body)
	}
	if !strings.Contains(body, "Manual installation required") {
		t.Errorf("expected manual-install message: %s", body)
	}
}

func TestGw2Dbm_PgRepackStatus_InstalledWithAptGet(t *testing.T) {
	h, mock := gw2DbmHandler(t)
	mock.ExpectQuery(`version\(\)`).
		WillReturnRows(sqlmock.NewRows([]string{"version"}).AddRow("PostgreSQL 16.1 on x86_64-pc-linux-gnu"))
	mock.ExpectQuery(`pg_extension`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	gw2SwapExec(t, func(name string, arg ...string) *exec.Cmd {
		joined := name + " " + strings.Join(arg, " ")
		switch {
		case strings.Contains(joined, "which pg_repack"):
			return exec.Command("true")
		case strings.Contains(joined, "pg_repack --version"):
			return exec.Command("printf", "%s", "pg_repack 1.5.0")
		case strings.Contains(joined, "which apt-get"):
			return exec.Command("true")
		default:
			return exec.Command("false")
		}
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/maintenance/db/repack/status", nil)
	w := httptest.NewRecorder()
	h.HandleGetPgRepackStatus(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	body := w.Body.String()
	if !strings.Contains(body, `"installed":true`) {
		t.Errorf("expected installed:true: %s", body)
	}
	if !strings.Contains(body, "pg_repack 1.5.0") {
		t.Errorf("expected version string: %s", body)
	}
	if !strings.Contains(body, "postgresql-16-repack") {
		t.Errorf("expected apt-get install command with major version 16: %s", body)
	}
}

// ===========================================================================
// HandleInstallPgRepack -- binary-not-found + create-extension success/fail
// branches (the already-installed short-circuit is covered elsewhere).
// ===========================================================================

func TestGw2Dbm_InstallPgRepack_BinaryNotFound(t *testing.T) {
	h, mock := gw2DbmHandler(t)
	mock.ExpectQuery(`pg_extension`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	gw2SwapExec(t, func(name string, arg ...string) *exec.Cmd {
		return exec.Command("false") // "which pg_repack" fails
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/maintenance/db/repack/install", nil)
	w := httptest.NewRecorder()
	h.HandleInstallPgRepack(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200 (result envelope always 200), got %d (%s)", w.Code, w.Body.String())
	}
	body := w.Body.String()
	if !strings.Contains(body, `"success":false`) {
		t.Errorf("expected success:false: %s", body)
	}
	if !strings.Contains(body, "pg_repack binary not found") {
		t.Errorf("expected binary-not-found error: %s", body)
	}
}

func TestGw2Dbm_InstallPgRepack_CreateExtensionSuccess(t *testing.T) {
	h, mock := gw2DbmHandler(t)
	mock.ExpectQuery(`pg_extension`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectExec(`CREATE EXTENSION IF NOT EXISTS pg_repack`).
		WillReturnResult(sqlmock.NewResult(0, 0))

	gw2SwapExec(t, func(name string, arg ...string) *exec.Cmd {
		return exec.Command("true") // "which pg_repack" succeeds
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/maintenance/db/repack/install", nil)
	w := httptest.NewRecorder()
	h.HandleInstallPgRepack(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	body := w.Body.String()
	if !strings.Contains(body, `"success":true`) {
		t.Errorf("expected success:true: %s", body)
	}
	if !strings.Contains(body, "created successfully") {
		t.Errorf("expected created-successfully message: %s", body)
	}
}

func TestGw2Dbm_InstallPgRepack_CreateExtensionFails(t *testing.T) {
	h, mock := gw2DbmHandler(t)
	mock.ExpectQuery(`pg_extension`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectExec(`CREATE EXTENSION IF NOT EXISTS pg_repack`).
		WillReturnError(errors.New("permission denied"))

	gw2SwapExec(t, func(name string, arg ...string) *exec.Cmd {
		return exec.Command("true")
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/maintenance/db/repack/install", nil)
	w := httptest.NewRecorder()
	h.HandleInstallPgRepack(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	body := w.Body.String()
	if !strings.Contains(body, `"success":false`) {
		t.Errorf("expected success:false: %s", body)
	}
	if !strings.Contains(body, "Failed to create pg_repack extension") {
		t.Errorf("expected create-extension failure message: %s", body)
	}
}

// ===========================================================================
// "already running" short-circuits for VACUUM / REPACK / REINDEX / ANALYZE
// -- these all return BEFORE spawning the async goroutine, so no real DB
// write or exec ever happens off-thread.
// ===========================================================================

func TestGw2Dbm_RunVacuum_AlreadyRunning(t *testing.T) {
	gw2ResetOps(t)
	setOperationRunning("vacuum", "")

	h, _ := gw2DbmHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/maintenance/db/vacuum", bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	h.HandleRunVacuum(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200 (already-running envelope), got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "VACUUM is already running") {
		t.Errorf("expected already-running message: %s", w.Body.String())
	}
}

func TestGw2Dbm_RunVacuumFull_AlreadyRunning(t *testing.T) {
	gw2ResetOps(t)
	setOperationRunning("vacuum_full", "")

	h, _ := gw2DbmHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/maintenance/db/vacuum", bytes.NewBufferString(`{"full":true}`))
	w := httptest.NewRecorder()
	h.HandleRunVacuum(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "VACUUM is already running") {
		t.Errorf("expected already-running message: %s", w.Body.String())
	}
}

func TestGw2Dbm_RunRepack_AlreadyRunning(t *testing.T) {
	gw2ResetOps(t)
	setOperationRunning("repack", "")

	h, _ := gw2DbmHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/maintenance/db/repack", bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	h.HandleRunRepack(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "pg_repack is already running") {
		t.Errorf("expected already-running message: %s", w.Body.String())
	}
}

func TestGw2Dbm_RunReindex_AlreadyRunning(t *testing.T) {
	gw2ResetOps(t)
	setOperationRunning("reindex", "")

	h, _ := gw2DbmHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/maintenance/db/reindex", nil)
	w := httptest.NewRecorder()
	h.HandleRunReindex(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "REINDEX is already running") {
		t.Errorf("expected already-running message: %s", w.Body.String())
	}
}

func TestGw2Dbm_RunAnalyze_AlreadyRunning(t *testing.T) {
	gw2ResetOps(t)
	setOperationRunning("analyze", "")

	h, _ := gw2DbmHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/maintenance/db/analyze", nil)
	w := httptest.NewRecorder()
	h.HandleRunAnalyze(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "ANALYZE is already running") {
		t.Errorf("expected already-running message: %s", w.Body.String())
	}
}

func TestGw2Dbm_RunRepack_BadJSON_400(t *testing.T) {
	gw2ResetOps(t)

	h, mock := gw2DbmHandler(t)
	mock.ExpectQuery(`pg_extension`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1)) // installed

	req := httptest.NewRequest(http.MethodPost, "/api/v1/maintenance/db/repack", bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.HandleRunRepack(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
}

// ===========================================================================
// interfaces_handlers_crud.go -- HandleUpdateInterface
// ===========================================================================

func TestGw2IfUpdate_ManagedTwinClone_409(t *testing.T) {
	g, mock := gw2IfGateway(t)
	mock.ExpectQuery(`interface_twins WHERE protocol`).
		WillReturnRows(sqlmock.NewRows([]string{"1"}).AddRow(1))

	req := httptest.NewRequest(http.MethodPut, "/api/v1/interfaces/42", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "42"})
	w := httptest.NewRecorder()
	g.HandleUpdateInterface(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("want 409, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestGw2IfUpdate_InterfaceNotFound_404(t *testing.T) {
	g, mock := gw2IfGateway(t)
	mock.ExpectQuery(`interface_twins WHERE protocol`).
		WillReturnRows(sqlmock.NewRows([]string{"1"})) // empty -> ErrNoRows -> not a clone
	mock.ExpectQuery(`COALESCE\(listen_port`).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodPut, "/api/v1/interfaces/1", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleUpdateInterface(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestGw2IfUpdate_QueryError_500(t *testing.T) {
	g, mock := gw2IfGateway(t)
	mock.ExpectQuery(`interface_twins WHERE protocol`).
		WillReturnRows(sqlmock.NewRows([]string{"1"}))
	mock.ExpectQuery(`COALESCE\(listen_port`).
		WillReturnError(errors.New("connection reset"))

	req := httptest.NewRequest(http.MethodPut, "/api/v1/interfaces/1", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleUpdateInterface(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestGw2IfUpdate_RoleModeInvalidCombination_400(t *testing.T) {
	g, mock := gw2IfGateway(t)
	mock.ExpectQuery(`interface_twins WHERE protocol`).
		WillReturnRows(sqlmock.NewRows([]string{"1"}))
	mock.ExpectQuery(`COALESCE\(listen_port`).WillReturnRows(sqlmock.NewRows([]string{
		"agent_id", "interface_name", "private_key_encrypted",
		"listen_port", "mtu", "fw_mark",
		"address", "dns", "description",
		"autostart",
		"pre_up", "post_up", "pre_down", "post_down",
		"interface_role", "interface_mode",
		"overlay_provider_interface_id", "overlay_routing_policy", "routing_table",
	}).AddRow(
		"agent-1", "wg0", nil,
		0, 1420, 0,
		"", "", "",
		false,
		"", "", "", "",
		"client", "client",
		nil, "", "auto",
	))
	gw2ExpectNoObfuscation(mock)

	// Role/mode change to server×server with listen_port=0 -> invalid:
	// "server mode requires ListenPort to be set". The subsequent
	// CountPeersWithEndpointRow lookup is deliberately left unmocked
	// (Strategy 1): its error is ignored by the handler (peerEndpointCount
	// stays 0), which does not change the outcome here.
	body := `{"interface_role":"server","interface_mode":"server"}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/interfaces/1", bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleUpdateInterface(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "invalid Role") {
		t.Errorf("expected role/mode validation message: %s", w.Body.String())
	}
}

func TestGw2IfUpdate_OverlayClientsMissingProvider_400(t *testing.T) {
	g, mock := gw2IfGateway(t)
	mock.ExpectQuery(`interface_twins WHERE protocol`).
		WillReturnRows(sqlmock.NewRows([]string{"1"}))
	mock.ExpectQuery(`COALESCE\(listen_port`).WillReturnRows(sqlmock.NewRows([]string{
		"agent_id", "interface_name", "private_key_encrypted",
		"listen_port", "mtu", "fw_mark",
		"address", "dns", "description",
		"autostart",
		"pre_up", "post_up", "pre_down", "post_down",
		"interface_role", "interface_mode",
		"overlay_provider_interface_id", "overlay_routing_policy", "routing_table",
	}).AddRow(
		"agent-1", "wg-oc0", nil,
		51820, 1420, 0,
		"", "", "",
		false,
		"", "", "", "",
		"overlay_clients", "server",
		nil, "", "auto",
	))
	gw2ExpectNoObfuscation(mock)
	// GetOverlayProviderInterfaceIDRow is deliberately left unmocked
	// (Strategy 1): its Scan error leaves existingOverlayProviderID.Valid
	// false, which is exactly the "no provider link" outcome under test.

	req := httptest.NewRequest(http.MethodPut, "/api/v1/interfaces/1", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleUpdateInterface(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "overlay_provider_interface_id") {
		t.Errorf("expected overlay-provider-required message: %s", w.Body.String())
	}
}

func TestGw2IfUpdate_DBOnlyChange_Success200(t *testing.T) {
	g, mock := gw2IfGateway(t)
	mock.ExpectQuery(`interface_twins WHERE protocol`).
		WillReturnRows(sqlmock.NewRows([]string{"1"}))
	mock.ExpectQuery(`COALESCE\(listen_port`).WillReturnRows(sqlmock.NewRows([]string{
		"agent_id", "interface_name", "private_key_encrypted",
		"listen_port", "mtu", "fw_mark",
		"address", "dns", "description",
		"autostart",
		"pre_up", "post_up", "pre_down", "post_down",
		"interface_role", "interface_mode",
		"overlay_provider_interface_id", "overlay_routing_policy", "routing_table",
	}).AddRow(
		"agent-1", "wg0", nil,
		0, 1420, 0,
		"", "", "",
		false,
		"", "", "", "",
		"", "",
		nil, "", "auto",
	))
	gw2ExpectNoObfuscation(mock)
	// Empty request body -> every field merges back to the existing DB
	// value -> dbOnlyChange stays true. The subsequent UpdateInterfaceCrudPartial
	// exec + system-activity-log insert are left unmocked (Strategy 1);
	// both errors are only logged, never surfaced to the response.

	req := httptest.NewRequest(http.MethodPut, "/api/v1/interfaces/1", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleUpdateInterface(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	body := w.Body.String()
	if !strings.Contains(body, `"success":true`) {
		t.Errorf("expected success:true: %s", body)
	}
	if !strings.Contains(body, "no restart needed") {
		t.Errorf("expected DB-only no-restart message: %s", body)
	}
}

func TestGw2IfUpdate_AgentNotConnected_409(t *testing.T) {
	g, mock := gw2IfGateway(t)
	mock.ExpectQuery(`interface_twins WHERE protocol`).
		WillReturnRows(sqlmock.NewRows([]string{"1"}))
	mock.ExpectQuery(`COALESCE\(listen_port`).WillReturnRows(sqlmock.NewRows([]string{
		"agent_id", "interface_name", "private_key_encrypted",
		"listen_port", "mtu", "fw_mark",
		"address", "dns", "description",
		"autostart",
		"pre_up", "post_up", "pre_down", "post_down",
		"interface_role", "interface_mode",
		"overlay_provider_interface_id", "overlay_routing_policy", "routing_table",
	}).AddRow(
		"agent-missing", "wg0", nil,
		0, 1420, 0,
		"", "", "",
		false,
		"", "", "", "",
		"", "",
		nil, "", "auto",
	))
	gw2ExpectNoObfuscation(mock)
	// mtu differs from the stored value (1420) -> dbOnlyChange=false,
	// forcing the full agent-push path. buildWireGuardConfigWithRoleMode
	// falls back to the legacy (Role/Mode empty) generator -- pure
	// computation, no DB/exec. buildPeerConfigsForInterface's
	// ListPeerConfigsForInterfaceRows query returns no peers (a failing peer
	// query now aborts the update instead of deploying without peers). Gateway
	// has no connected agents -> GetAgentByID returns nil -> 404.
	mock.ExpectQuery(`FROM wireguard_peers p\s+WHERE interface_id`).
		WillReturnRows(sqlmock.NewRows([]string{"public_key", "allowed_ips", "endpoint", "preshared_key_encrypted", "persistent_keepalive"}))
	req := httptest.NewRequest(http.MethodPut, "/api/v1/interfaces/1", bytes.NewBufferString(`{"mtu":1500}`))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleUpdateInterface(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("want 409, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"code":"site_offline"`) {
		t.Errorf("expected agent-not-connected message: %s", w.Body.String())
	}
}

// ===========================================================================
// interfaces_handlers_crud.go -- HandleDeleteInterface
// ===========================================================================

func TestGw2IfDelete_ManagedTwinClone_409(t *testing.T) {
	g, mock := gw2IfGateway(t)
	mock.ExpectQuery(`interface_twins WHERE protocol`).
		WillReturnRows(sqlmock.NewRows([]string{"1"}).AddRow(1))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/interfaces/5", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "5"})
	w := httptest.NewRecorder()
	g.HandleDeleteInterface(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("want 409, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestGw2IfDelete_InterfaceNotFound_404(t *testing.T) {
	g, mock := gw2IfGateway(t)
	mock.ExpectQuery(`interface_twins WHERE protocol`).
		WillReturnRows(sqlmock.NewRows([]string{"1"}))
	mock.ExpectQuery(`COALESCE\(interface_role, interface_type\)`).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/interfaces/5", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "5"})
	w := httptest.NewRecorder()
	g.HandleDeleteInterface(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestGw2IfDelete_QueryError_500(t *testing.T) {
	g, mock := gw2IfGateway(t)
	mock.ExpectQuery(`interface_twins WHERE protocol`).
		WillReturnRows(sqlmock.NewRows([]string{"1"}))
	mock.ExpectQuery(`COALESCE\(interface_role, interface_type\)`).
		WillReturnError(errors.New("timeout"))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/interfaces/5", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "5"})
	w := httptest.NewRecorder()
	g.HandleDeleteInterface(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestGw2IfDelete_OverlayCleanup_Success200(t *testing.T) {
	g, mock := gw2IfGateway(t)
	mock.ExpectQuery(`interface_twins WHERE protocol`).
		WillReturnRows(sqlmock.NewRows([]string{"1"}))
	mock.ExpectQuery(`COALESCE\(interface_role, interface_type\)`).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id", "interface_name", "role"}).
			AddRow("agent-1", "ovpeer1-host", "overlay"))
	mock.ExpectQuery(`FROM domain_routing_groups`).WillReturnRows(sqlmock.NewRows([]string{"group_name"}))
	mock.ExpectQuery(`peer_type = 'overlay'`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "network_namespace"}).AddRow(1, "ns1"))
	mock.ExpectExec(`DELETE FROM wireguard_peers WHERE interface_id`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`DELETE FROM wireguard_interfaces WHERE id`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	// Every exec invocation (wg-quick down, ip netns del, ip link del,
	// rm -f) succeeds -- no real namespace/interface is touched.
	gw2SwapExec(t, func(name string, arg ...string) *exec.Cmd {
		return exec.Command("true")
	})

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/interfaces/7", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "7"})
	w := httptest.NewRecorder()
	g.HandleDeleteInterface(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "deleted successfully") {
		t.Errorf("expected deleted-successfully message: %s", w.Body.String())
	}
}

func TestGw2IfDelete_AgentNotConnectedNoForce_409(t *testing.T) {
	g, mock := gw2IfGateway(t)
	mock.ExpectQuery(`interface_twins WHERE protocol`).
		WillReturnRows(sqlmock.NewRows([]string{"1"}))
	mock.ExpectQuery(`COALESCE\(interface_role, interface_type\)`).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id", "interface_name", "role"}).
			AddRow("agent-missing", "wg0", "server"))
	mock.ExpectQuery(`FROM domain_routing_groups`).WillReturnRows(sqlmock.NewRows([]string{"group_name"}))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/interfaces/9", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "9"})
	w := httptest.NewRecorder()
	g.HandleDeleteInterface(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("want 409, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Use ?force=true") {
		t.Errorf("expected force-hint message: %s", w.Body.String())
	}
}

func TestGw2IfDelete_AgentNotConnectedForce_Success200(t *testing.T) {
	g, mock := gw2IfGateway(t)
	mock.ExpectQuery(`interface_twins WHERE protocol`).
		WillReturnRows(sqlmock.NewRows([]string{"1"}))
	mock.ExpectQuery(`COALESCE\(interface_role, interface_type\)`).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id", "interface_name", "role"}).
			AddRow("agent-missing", "wg0", "server"))
	mock.ExpectQuery(`FROM domain_routing_groups`).WillReturnRows(sqlmock.NewRows([]string{"group_name"}))
	mock.ExpectExec(`DELETE FROM wireguard_peers WHERE interface_id`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`DELETE FROM wireguard_interfaces WHERE id`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/interfaces/9?force=true", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "9"})
	w := httptest.NewRecorder()
	g.HandleDeleteInterface(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "deleted successfully") {
		t.Errorf("expected deleted-successfully message: %s", w.Body.String())
	}
}

func TestGw2IfDelete_DeleteInterfaceDBError_500(t *testing.T) {
	g, mock := gw2IfGateway(t)
	mock.ExpectQuery(`interface_twins WHERE protocol`).
		WillReturnRows(sqlmock.NewRows([]string{"1"}))
	mock.ExpectQuery(`COALESCE\(interface_role, interface_type\)`).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id", "interface_name", "role"}).
			AddRow("agent-missing", "wg0", "server"))
	mock.ExpectQuery(`FROM domain_routing_groups`).WillReturnRows(sqlmock.NewRows([]string{"group_name"}))
	mock.ExpectExec(`DELETE FROM wireguard_peers WHERE interface_id`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`DELETE FROM wireguard_interfaces WHERE id`).
		WillReturnError(errors.New("db down"))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/interfaces/9?force=true", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "9"})
	w := httptest.NewRecorder()
	g.HandleDeleteInterface(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Failed to delete interface from database") {
		t.Errorf("expected DB-delete-failure message: %s", w.Body.String())
	}
}

// gw2ExpectNoObfuscation mocks the stored AmneziaWG state read by
// HandleUpdateInterface when the request does not carry obfuscation_enabled.
func gw2ExpectNoObfuscation(mock sqlmock.Sqlmock) {
	mock.ExpectQuery(`COALESCE\(obfuscation_enabled, false\), obfuscation_config`).
		WillReturnRows(sqlmock.NewRows([]string{"obfuscation_enabled", "obfuscation_config"}).AddRow(false, nil))
	// The operator's custom hooks are read right after (none stored).
	mock.ExpectQuery(`custom_post_up`).
		WillReturnRows(sqlmock.NewRows([]string{"custom_post_up", "custom_pre_down", "custom_post_down"}).AddRow("", "", ""))
}

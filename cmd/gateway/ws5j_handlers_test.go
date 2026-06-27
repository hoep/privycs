package main

// WS5 (batch J) coverage for additional SIMPLE read-only HTTP handlers, same
// approach as the earlier WS5/WS5b..WS5i batches: httptest + a sqlmock-backed
// Gateway (newReadHandlerGateway from simple_read_handlers_coverage_test.go),
// asserting the documented status code and response-body shape on happy /
// empty / DB-error / param-validation branches.
//
// Query regexps are byte-faithful to the source SQL (anchored on a stable
// fragment) so a query-text change surfaces as a test failure rather than
// silently passing.
//
// Handlers covered here (all previously 0% in cmd/gateway):
//   Gateway.handleGetAgentConfig                       (agent_config_admin_query.go)
//   Gateway.handleGetAgentDrift                        (agent_config_admin_query.go)
//   DataRetentionAPIHandler.handleGetJobHistory        (data_retention_routes.go)
//   BackupRestoreHandler.HandleListBackups             (backup_restore_api.go)
//   GatewayBackupHandler.HandleListGatewayBackups      (gateway_backup_api.go)
//   Gateway.HandleListOpenVPNOverlayExits (bad id)     (openvpn_overlay_exits_api.go)
//   Gateway.HandleGetOpenVPNOverlayExit  (bad id)      (openvpn_overlay_exits_api.go)
//
// SKIPPED (and why), encountered while sweeping the remaining 0% GET handlers:
//   DBMaintenanceAPIHandler.HandleGetScheduledConfig -- reads through the
//       package-global maintenanceWorker singleton (workerMutex/maintenanceWorker);
//       a worker built by any other test satisfies the read from the cached
//       global without touching the DB, so it is not an isolated SELECT and
//       would couple global state across the package (same rationale as the
//       documented HandleGetTwinAutosyncSettings skip in ws5i).
//   Gateway.HandleGetMountStatus / HandleListRemoteBackups -- run external
//       `mountpoint`/`ls` commands via checkMountStatus, i.e. exec, out of scope
//       for a sqlmock-only sweep.
//   HandleListOpenVPNOverlayExits / HandleGetOpenVPNOverlayExit happy paths --
//       reach through persistence.NewPostgresOpenVPNOverlayExitRepository with a
//       multi-column projection; only the pre-repo numeric-id validation
//       branches are exercised here.

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// --- Gateway.handleGetAgentConfig -------------------------------------------
//
// QueryRow FROM agent_configurations (18 cols) then a follow-up QueryContext
// FROM agent_config_modules. ErrNoRows on the first -> 404; any other error ->
// 500. Happy path runs both queries and returns {success, agent, modules}.

func ws5jAgentConfigCols() []string {
	return []string{
		"id", "agent_id", "agent_hostname", "agent_public_ip",
		"public_ipv4", "public_ipv6", "public_fqdn", "endpoint_preference",
		"dns_ipv4_primary", "dns_ipv4_secondary", "dns_ipv6_primary", "dns_ipv6_secondary",
		"global_version", "drift_policy", "last_seen", "status", "created_at", "updated_at",
	}
}

func ws5jModuleCols() []string {
	return []string{
		"id", "agent_id", "module_name", "module_version", "desired_state",
		"applied_state", "pending_state", "status", "apply_status_message",
		"last_applied_at", "last_drift_check", "drift_policy", "auto_apply",
		"created_at", "updated_at",
	}
}

func TestWS5J_HandleGetAgentConfig_Happy(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	now := time.Now()
	mock.ExpectQuery("FROM agent_configurations").WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows(ws5jAgentConfigCols()).AddRow(
			1, "agent-1", "host-1", "1.2.3.4",
			"1.2.3.4", nil, "host.example", "ipv4",
			nil, nil, nil, nil,
			3, "auto", now, "online", now, now))
	mock.ExpectQuery("FROM agent_config_modules").WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows(ws5jModuleCols()).AddRow(
			10, "agent-1", "wireguard", 2, []byte(`{}`),
			nil, nil, "applied", nil,
			nil, nil, "auto", true,
			now, now))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/agents/agent-1/config", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.handleGetAgentConfig(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Success bool `json:"success"`
		Agent   struct {
			AgentID  string `json:"agent_id"`
			Hostname string `json:"agent_hostname"`
		} `json:"agent"`
		Modules []struct {
			ModuleName string `json:"module_name"`
		} `json:"modules"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success || resp.Agent.AgentID != "agent-1" || resp.Agent.Hostname != "host-1" ||
		len(resp.Modules) != 1 || resp.Modules[0].ModuleName != "wireguard" {
		t.Errorf("unexpected config body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5J_HandleGetAgentConfig_NotFound_404(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM agent_configurations").WithArgs("agent-x").
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-x"})
	w := httptest.NewRecorder()
	g.handleGetAgentConfig(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("want 404, got %d", w.Code)
	}
}

func TestWS5J_HandleGetAgentConfig_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM agent_configurations").WithArgs("agent-1").
		WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.handleGetAgentConfig(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- Gateway.handleGetAgentDrift --------------------------------------------
//
// One QueryContext FROM agent_config_drift (12 cols). Without include_resolved
// the query additionally filters resolved_at IS NULL. A query error -> 500; a
// well-formed row maps to a drift_items entry.

func ws5jDriftCols() []string {
	return []string{
		"id", "agent_id", "module_name", "drift_type", "resource_type",
		"resource_path", "expected_value", "actual_value", "detected_at",
		"resolved_at", "resolution", "status",
	}
}

func TestWS5J_HandleGetAgentDrift_Happy(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM agent_config_drift").WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows(ws5jDriftCols()).AddRow(
			1, "agent-1", "wireguard", "modified", "file",
			"/etc/wireguard/wg0.conf", []byte(`{"a":1}`), []byte(`{"a":2}`), time.Now(),
			nil, nil, nil))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/agents/agent-1/drift", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.handleGetAgentDrift(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Success    bool   `json:"success"`
		AgentID    string `json:"agent_id"`
		DriftItems []struct {
			ModuleName string `json:"module_name"`
			DriftType  string `json:"drift_type"`
		} `json:"drift_items"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success || resp.AgentID != "agent-1" || len(resp.DriftItems) != 1 ||
		resp.DriftItems[0].ModuleName != "wireguard" || resp.DriftItems[0].DriftType != "modified" {
		t.Errorf("unexpected drift body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5J_HandleGetAgentDrift_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM agent_config_drift").WithArgs("agent-1").
		WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.handleGetAgentDrift(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- DataRetentionAPIHandler.handleGetJobHistory ----------------------------
//
// One QueryContext FROM data_retention_job_log (13 cols), ordered + LIMITed.
// Optional job_type / status query params append AND clauses. Response is the
// JSON-encoded slice of JobLog directly (null when there are no rows). A query
// error -> 500.

func ws5jJobLogCols() []string {
	return []string{
		"id", "job_name", "job_type", "tier", "start_time", "end_time", "duration_ms",
		"status", "rows_deleted", "rows_processed", "triggered_by", "is_dry_run", "error_message",
	}
}

func TestWS5J_HandleGetJobHistory_Happy(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	h := &DataRetentionAPIHandler{gateway: g}
	mock.ExpectQuery("FROM data_retention_job_log").
		WillReturnRows(sqlmock.NewRows(ws5jJobLogCols()).AddRow(
			int64(1), "nightly", "purge", "tier1", "2026-06-25T00:00:00Z", nil, nil,
			"completed", nil, nil, "scheduler", false, nil))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/data-retention/jobs", nil)
	w := httptest.NewRecorder()
	h.handleGetJobHistory(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var jobs []struct {
		ID      int64  `json:"id"`
		JobName string `json:"job_name"`
		Status  string `json:"status"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &jobs); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(jobs) != 1 || jobs[0].ID != 1 || jobs[0].JobName != "nightly" || jobs[0].Status != "completed" {
		t.Errorf("unexpected jobs body: %+v", jobs)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5J_HandleGetJobHistory_Filtered_Happy(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	h := &DataRetentionAPIHandler{gateway: g}
	// With job_type + status query params, both values are bound before LIMIT.
	mock.ExpectQuery("FROM data_retention_job_log").
		WithArgs("purge", "completed", 50).
		WillReturnRows(sqlmock.NewRows(ws5jJobLogCols()))

	req := httptest.NewRequest(http.MethodGet, "/x?job_type=purge&status=completed", nil)
	w := httptest.NewRecorder()
	h.handleGetJobHistory(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5J_HandleGetJobHistory_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	h := &DataRetentionAPIHandler{gateway: g}
	mock.ExpectQuery("FROM data_retention_job_log").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.handleGetJobHistory(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- BackupRestoreHandler.HandleListBackups ---------------------------------
//
// getBackupLocation reads server_settings.backup_location; on any error it
// falls back to /var/backups/privycs. The handler then os.ReadDir's the
// directory (ignoring read errors per-dir), so with the DB lookup failing and
// the fallback directory absent in the test environment the consolidated list
// is empty -> 200 with count 0. This exercises the directory-scan loop and the
// DB-error fallback without touching the filesystem under test.

func TestWS5J_HandleListBackups_Empty(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	h := &BackupRestoreHandler{gateway: g, db: g.connectionPool.GetDB()}
	mock.ExpectQuery("FROM server_settings WHERE id = 1").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/backup/list", nil)
	w := httptest.NewRecorder()
	h.HandleListBackups(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Success bool          `json:"success"`
		Count   int           `json:"count"`
		Data    []interface{} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success || resp.Count != 0 || len(resp.Data) != 0 {
		t.Errorf("expected empty backup list, got %+v", resp)
	}
}

// --- GatewayBackupHandler.HandleListGatewayBackups --------------------------
//
// getActiveBackupDir reads server_settings via GetBackupLocationOrDefault; on
// error it falls back to the gateway backup dir. Same directory-scan-loop /
// DB-error-fallback path as HandleListBackups above.

func TestWS5J_HandleListGatewayBackups_Empty(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	h := &GatewayBackupHandler{gateway: g}
	mock.ExpectQuery("FROM server_settings WHERE id = 1").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/backup/gateway/list", nil)
	w := httptest.NewRecorder()
	h.HandleListGatewayBackups(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Success bool          `json:"success"`
		Count   int           `json:"count"`
		Data    []interface{} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success || resp.Count != 0 || len(resp.Data) != 0 {
		t.Errorf("expected empty gateway backup list, got %+v", resp)
	}
}

// --- Gateway.HandleListOpenVPNOverlayExits (bad provider id) -----------------
//
// No DB on this path. The handler parses provider_id with strconv.Atoi before
// constructing any repository, so a non-numeric id short-circuits with 400.

func TestWS5J_HandleListOpenVPNOverlayExits_InvalidProviderID_400(t *testing.T) {
	g, _ := newReadHandlerGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"provider_id": "not-a-number"})
	w := httptest.NewRecorder()
	g.HandleListOpenVPNOverlayExits(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// --- Gateway.HandleGetOpenVPNOverlayExit (bad exit id) ----------------------
//
// No DB on this path. strconv.Atoi(vars["id"]) is validated before the repo is
// built, so a non-numeric id maps to 400.

func TestWS5J_HandleGetOpenVPNOverlayExit_InvalidID_400(t *testing.T) {
	g, _ := newReadHandlerGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNOverlayExit(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

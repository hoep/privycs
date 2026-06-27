package main

// WS5 (batch E) coverage for additional SIMPLE read-only HTTP handlers in the
// connectivity / routing / agent-management area (routing_*, twin_*,
// migration_*, service_discovery_*, connect_*). Same approach as the earlier
// WS5/WS5b/WS5c batches: httptest + a sqlmock-backed database (or no DB at all
// for the pure connect handlers), asserting the documented status code and
// response-body shape on happy / empty / DB-error paths.
//
// Query regexps are byte-faithful to the source SQL (anchored on a stable
// fragment) so a query-text change surfaces as a test failure rather than
// silently passing.
//
// Handlers covered here (all previously 0% in cmd/gateway):
//   handleListNetworks                       (routing_api_routes.go)
//   handleGetRoutingStatistics               (routing_api_routes_groups.go)
//   Gateway.HandleListInterfaceTwins         (interface_twin_api.go)
//   Gateway.HandleMigrationJobs              (interface_migration_api.go)
//   Gateway.HandleMigrationJobStatus         (interface_migration_api.go)
//   Gateway.handleServiceDashboard           (service_discovery_handler.go)
//   Gateway.handleNetworkServices            (service_discovery_handler.go)
//   Gateway.HandleConnectInstallScript       (connect_install_api.go)
//   Gateway.HandleConnectVersionCheck        (connect_install_api.go)
//
// SKIPPED (and why), encountered while sweeping GET handlers in this area:
//   handleListRouteTemplates              -- after the list it hydrates a
//                                            many-to-many junction per row
//                                            (GetTemplateNetworkIDs), N extra
//                                            SELECTs; not a single simple read.
//   getConnectWireGuardConfig / ...OpenVPN / ...IPSec
//                                         -- not HTTP handlers; each decrypts
//                                            key material + resolves DNS +
//                                            computes exclusion sets (multi
//                                            query, agent-key envelope).
//   HandleGetTwinAutosyncSettings         -- reads a process-global cached
//                                            settings struct (twinSettings)
//                                            shared across tests; exercising it
//                                            mutates global state and races
//                                            with other tests in -race.
//   ListActivePolicyRules                 -- shells out to `ip rule list`
//                                            (exec.CommandContext), not a DB
//                                            read.
//   handleDomainRoutingLearnedIPs / Sync* -- WebSocket message handlers
//                                            (AgentConnection + GatewayMessage),
//                                            not HTTP request handlers.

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

// ws5eRoutingRepo builds a RoutingRepository directly (bypassing
// NewRoutingRepository, which pings the DB) so the sqlmock-backed pool is used
// verbatim.
func ws5eRoutingRepo(db *sql.DB) *RoutingRepository {
	return &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: db}}
}

// --- handleListNetworks -----------------------------------------------------
//
// Free function taking a *RoutingRepository. One SELECT FROM networks (15
// columns). tags is a pq.StringArray, metadata is JSONB bytes.

func ws5eNetworkCols() []string {
	return []string{
		"id", "network_name", "network_cidr", "network_type", "location", "description",
		"tags", "vlan_id", "is_active", "created_at", "updated_at",
		"created_by", "updated_by", "metadata", "discovered_by_agent",
	}
}

func TestWS5EConn_HandleListNetworks_Happy(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()
	now := time.Now()
	rows := sqlmock.NewRows(ws5eNetworkCols()).AddRow(
		"11111111-1111-1111-1111-111111111111", "office-lan", "10.0.0.0/24", "lan",
		nil, nil, "{prod,office}", nil, true, now, now,
		nil, nil, []byte(`{"region":"eu"}`), nil,
	)
	mock.ExpectQuery("FROM networks").WillReturnRows(rows)

	repo := ws5eRoutingRepo(db)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/routing/networks", nil)
	w := httptest.NewRecorder()
	handleListNetworks(w, req, repo)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Success bool `json:"success"`
		Count   int  `json:"count"`
		Data    []struct {
			NetworkName string `json:"network_name"`
			NetworkCIDR string `json:"network_cidr"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success || resp.Count != 1 || len(resp.Data) != 1 ||
		resp.Data[0].NetworkName != "office-lan" || resp.Data[0].NetworkCIDR != "10.0.0.0/24" {
		t.Errorf("unexpected networks body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5EConn_HandleListNetworks_Empty(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()
	mock.ExpectQuery("FROM networks").WillReturnRows(sqlmock.NewRows(ws5eNetworkCols()))

	repo := ws5eRoutingRepo(db)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	handleListNetworks(w, req, repo)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if body := w.Body.String(); !contains(body, `"count":0`) || !contains(body, `"success":true`) {
		t.Errorf("expected empty data with success:true, got %s", body)
	}
}

func TestWS5EConn_HandleListNetworks_DBError_500(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()
	mock.ExpectQuery("FROM networks").WillReturnError(sql.ErrConnDone)

	repo := ws5eRoutingRepo(db)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	handleListNetworks(w, req, repo)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- handleGetRoutingStatistics ---------------------------------------------
//
// Free function taking a *RoutingRepository. Six sequential COUNT(*) queries
// against networks / route_templates / agent_groups / route_assignments /
// agent_routes_expanded (x2), assembled into a stats map.

func TestWS5EConn_HandleGetRoutingStatistics_Happy(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()
	mock.ExpectQuery("FROM networks WHERE is_active = TRUE").
		WillReturnRows(sqlmock.NewRows([]string{"c"}).AddRow(5))
	mock.ExpectQuery("FROM route_templates WHERE is_active = TRUE").
		WillReturnRows(sqlmock.NewRows([]string{"c"}).AddRow(3))
	mock.ExpectQuery("FROM agent_groups WHERE is_active = TRUE").
		WillReturnRows(sqlmock.NewRows([]string{"c"}).AddRow(2))
	mock.ExpectQuery("FROM route_assignments WHERE enabled = TRUE").
		WillReturnRows(sqlmock.NewRows([]string{"c"}).AddRow(7))
	mock.ExpectQuery("FROM agent_routes_expanded").
		WillReturnRows(sqlmock.NewRows([]string{"c"}).AddRow(40))
	mock.ExpectQuery("SELECT COUNT\\(DISTINCT agent_id\\) FROM agent_routes_expanded").
		WillReturnRows(sqlmock.NewRows([]string{"c"}).AddRow(6))

	repo := ws5eRoutingRepo(db)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/routing/statistics", nil)
	w := httptest.NewRecorder()
	handleGetRoutingStatistics(w, req, repo)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Success bool `json:"success"`
		Data    struct {
			NetworksCount    int `json:"networks_count"`
			AssignmentsCount int `json:"assignments_count"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success || resp.Data.NetworksCount != 5 || resp.Data.AssignmentsCount != 7 {
		t.Errorf("unexpected statistics body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5EConn_HandleGetRoutingStatistics_DBError_500(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()
	// The very first COUNT fails -> handler returns 500 before later queries.
	mock.ExpectQuery("FROM networks WHERE is_active = TRUE").WillReturnError(sql.ErrConnDone)

	repo := ws5eRoutingRepo(db)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	handleGetRoutingStatistics(w, req, repo)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- Gateway.HandleListInterfaceTwins ---------------------------------------
//
// One SELECT FROM interface_twins, then two per-row name lookups
// (twinInterfaceName) against the protocol-specific *_interfaces table.

func ws5eTwinCols() []string {
	return []string{
		"id", "protocol", "source_interface_id", "clone_interface_id",
		"autosync", "last_sync_at", "last_sync_status",
	}
}

func TestWS5EConn_HandleListInterfaceTwins_Happy(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	now := time.Now()
	mock.ExpectQuery("FROM interface_twins").
		WillReturnRows(sqlmock.NewRows(ws5eTwinCols()).
			AddRow(1, "wireguard", 10, 20, true, now, "ok"))
	// Per-row source + clone name lookups against wireguard_interfaces.
	mock.ExpectQuery("FROM wireguard_interfaces WHERE id = \\$1").
		WithArgs(10).
		WillReturnRows(sqlmock.NewRows([]string{"interface_name"}).AddRow("wg0"))
	mock.ExpectQuery("FROM wireguard_interfaces WHERE id = \\$1").
		WithArgs(20).
		WillReturnRows(sqlmock.NewRows([]string{"interface_name"}).AddRow("wg0-twin"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/interfaces/twins", nil)
	w := httptest.NewRecorder()
	g.HandleListInterfaceTwins(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Success bool `json:"success"`
		Twins   []struct {
			TwinID              int    `json:"twin_id"`
			Protocol            string `json:"protocol"`
			SourceInterfaceName string `json:"source_interface_name"`
			CloneInterfaceName  string `json:"clone_interface_name"`
		} `json:"twins"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success || len(resp.Twins) != 1 || resp.Twins[0].TwinID != 1 ||
		resp.Twins[0].SourceInterfaceName != "wg0" || resp.Twins[0].CloneInterfaceName != "wg0-twin" {
		t.Errorf("unexpected twins body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5EConn_HandleListInterfaceTwins_Empty(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM interface_twins").WillReturnRows(sqlmock.NewRows(ws5eTwinCols()))

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleListInterfaceTwins(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if body := w.Body.String(); !contains(body, `"twins":[]`) || !contains(body, `"success":true`) {
		t.Errorf("expected empty twins array, got %s", body)
	}
}

func TestWS5EConn_HandleListInterfaceTwins_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM interface_twins").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleListInterfaceTwins(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- Gateway.HandleMigrationJobs --------------------------------------------
//
// Delegates to MigrationService.ListJobs: one SELECT FROM
// interface_migration_jobs (17 columns) via g.connectionPool.

func ws5eMigrationJobCols() []string {
	return []string{
		"id", "source_agent_id", "target_agent_id", "protocol", "source_interface_id",
		"target_interface_id", "migration_mode", "status", "progress",
		"progress_detail", "error_message",
		"items_total", "items_completed", "created_by",
		"created_at", "started_at", "completed_at",
	}
}

func TestWS5EConn_HandleMigrationJobs_Happy(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	g.migrationService = &MigrationService{gateway: g}
	now := time.Now()
	rows := sqlmock.NewRows(ws5eMigrationJobCols()).AddRow(
		"job-1", "agent-src", "agent-dst", "wireguard", 10,
		20, "clone", "completed", 100,
		"done", "",
		3, 3, "admin",
		now, now, now,
	)
	mock.ExpectQuery("FROM interface_migration_jobs ORDER BY created_at DESC").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/interfaces/migrate/jobs", nil)
	w := httptest.NewRecorder()
	g.HandleMigrationJobs(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Success bool `json:"success"`
		Jobs    []struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"jobs"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success || len(resp.Jobs) != 1 || resp.Jobs[0].ID != "job-1" ||
		resp.Jobs[0].Status != "completed" {
		t.Errorf("unexpected jobs body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5EConn_HandleMigrationJobs_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	g.migrationService = &MigrationService{gateway: g}
	mock.ExpectQuery("FROM interface_migration_jobs ORDER BY created_at DESC").
		WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleMigrationJobs(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- Gateway.HandleMigrationJobStatus ---------------------------------------
//
// Delegates to MigrationService.GetJob: one SELECT FROM
// interface_migration_jobs WHERE id = $1 (18 columns). Missing row -> 404.

func ws5eMigrationJobStatusCols() []string {
	return []string{
		"id", "source_agent_id", "target_agent_id", "protocol", "source_interface_id",
		"target_interface_id", "migration_mode", "status", "options", "progress",
		"progress_detail", "error_message",
		"items_total", "items_completed", "created_by",
		"created_at", "started_at", "completed_at",
	}
}

func TestWS5EConn_HandleMigrationJobStatus_Happy(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	g.migrationService = &MigrationService{gateway: g}
	now := time.Now()
	rows := sqlmock.NewRows(ws5eMigrationJobStatusCols()).AddRow(
		"job-7", "agent-src", "agent-dst", "openvpn", 11,
		21, "move", "in_progress", []byte(`{}`), 42,
		"working", "",
		5, 2, "admin",
		now, now, now,
	)
	mock.ExpectQuery("FROM interface_migration_jobs WHERE id = \\$1").
		WithArgs("job-7").
		WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/interfaces/migrate/jobs/job-7", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "job-7"})
	w := httptest.NewRecorder()
	g.HandleMigrationJobStatus(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Success bool `json:"success"`
		Job     struct {
			ID       string `json:"id"`
			Progress int    `json:"progress"`
		} `json:"job"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success || resp.Job.ID != "job-7" || resp.Job.Progress != 42 {
		t.Errorf("unexpected job body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5EConn_HandleMigrationJobStatus_NotFound_404(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	g.migrationService = &MigrationService{gateway: g}
	mock.ExpectQuery("FROM interface_migration_jobs WHERE id = \\$1").
		WithArgs("missing").
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "missing"})
	w := httptest.NewRecorder()
	g.HandleMigrationJobStatus(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("want 404, got %d", w.Code)
	}
}

// --- Gateway.handleServiceDashboard -----------------------------------------
//
// One aggregate SELECT FROM services (6 COUNT projections) via
// ServiceDiscoveryRepository.GetDashboardStats.

func TestWS5EConn_HandleServiceDashboard_Happy(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM services").
		WillReturnRows(sqlmock.NewRows([]string{
			"total", "healthy", "unhealthy", "degraded", "unknown", "networks",
		}).AddRow(10, 6, 2, 1, 1, 3))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/services/dashboard", nil)
	w := httptest.NewRecorder()
	g.handleServiceDashboard(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		TotalServices int `json:"total_services"`
		HealthyCount  int `json:"healthy_count"`
		NetworkCount  int `json:"network_count"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.TotalServices != 10 || resp.HealthyCount != 6 || resp.NetworkCount != 3 {
		t.Errorf("unexpected dashboard body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5EConn_HandleServiceDashboard_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM services").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.handleServiceDashboard(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- Gateway.handleNetworkServices ------------------------------------------
//
// ServiceDiscoveryRepository.GetServicesByNetwork -> ListServices: one SELECT
// FROM services LEFT JOIN networks (filtered by network_id). The empty and
// DB-error paths are exercised; the happy-path row scan is a 24-column
// inet/nullable hydration covered indirectly elsewhere.

func TestWS5EConn_HandleNetworkServices_Empty(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM services s").
		WithArgs("11111111-1111-1111-1111-111111111111").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "network_id", "service_name", "description", "protocol", "port",
			"internal_ip", "health_check_type", "health_check_path", "health_check_skip_tls",
			"health_check_interval_seconds", "health_check_timeout_seconds",
			"health_status", "health_last_checked_at", "health_last_error",
			"health_consecutive_failures", "dns_name", "is_active", "tags",
			"created_at", "updated_at", "created_by", "network_name", "network_cidr",
		}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/networks/x/services", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "11111111-1111-1111-1111-111111111111"})
	w := httptest.NewRecorder()
	g.handleNetworkServices(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if body := w.Body.String(); !contains(body, `"total":0`) {
		t.Errorf("expected total 0, got %s", body)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5EConn_HandleNetworkServices_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM services s").
		WithArgs("net-9").
		WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "net-9"})
	w := httptest.NewRecorder()
	g.handleNetworkServices(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- Gateway.HandleConnectInstallScript -------------------------------------
//
// Pure handler: derives the gateway URL from the request and writes a shell
// script. No DB. The X-Forwarded-Proto path is exercised (r.TLS is nil for an
// httptest request).

func TestWS5EConn_HandleConnectInstallScript_PlainText(t *testing.T) {
	g, _ := newReadHandlerGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/install.sh", nil)
	req.Host = "gw.example.test"
	req.Header.Set("X-Forwarded-Proto", "https")
	w := httptest.NewRecorder()
	g.HandleConnectInstallScript(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "text/plain; charset=utf-8" {
		t.Errorf("unexpected content-type: %q", ct)
	}
	body := w.Body.String()
	if !contains(body, "#!/bin/sh") || !contains(body, "https://gw.example.test") {
		t.Errorf("script missing shebang or gateway URL: %s", body)
	}
}

// --- Gateway.HandleConnectVersionCheck --------------------------------------
//
// Reads an optional binary file to compute a checksum (absent -> empty
// checksum, still 200) and reports update availability. No DB.

func TestWS5EConn_HandleConnectVersionCheck_JSON(t *testing.T) {
	g, _ := newReadHandlerGateway(t)
	// A bogus client_version guarantees update_available=true regardless of the
	// embedded gateway version, and a missing release binary yields an empty
	// checksum without failing the request.
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/connect/version-check?os=linux&arch=amd64&client_version=0.0.0-test", nil)
	w := httptest.NewRecorder()
	g.HandleConnectVersionCheck(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	var resp struct {
		UpdateAvailable bool   `json:"update_available"`
		ClientVersion   string `json:"client_version"`
		DownloadURL     string `json:"download_url"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.UpdateAvailable || resp.ClientVersion != "0.0.0-test" ||
		resp.DownloadURL != "/api/v1/connect/download/linux/amd64" {
		t.Errorf("unexpected version-check body: %+v", resp)
	}
}

func TestWS5EConn_HandleConnectVersionCheck_DefaultsOSArch(t *testing.T) {
	g, _ := newReadHandlerGateway(t)
	// No os/arch params -> defaults linux/amd64.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/connect/version-check", nil)
	w := httptest.NewRecorder()
	g.HandleConnectVersionCheck(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if body := w.Body.String(); !contains(body, "/api/v1/connect/download/linux/amd64") {
		t.Errorf("expected default linux/amd64 download url, got %s", body)
	}
}

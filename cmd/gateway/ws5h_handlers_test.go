package main

// WS5 (batch H) coverage for additional SIMPLE read-only HTTP handlers
// (GET/list endpoints whose body is essentially "run one or a few SELECTs and
// write JSON"). Same approach as the earlier WS5/WS5b..WS5g batches: httptest +
// a sqlmock-backed database, asserting the documented status code and the
// response-body shape on happy / empty / DB-error paths.
//
// Query regexps are byte-faithful to the source SQL (anchored on a stable
// fragment) so a query-text change surfaces as a test failure rather than
// silently passing.
//
// Handlers covered here (all previously 0% in cmd/gateway):
//   Gateway.handleGetLatencySummary          (site_gateway_latency_api.go)
//   Gateway.handleGetAllAgentsHealthRanking  (site_gateway_latency_api.go)
//   handleListRouteTemplates                 (routing_api_routes.go)
//   Gateway.HandleGetExitPointStats          (unified_vpn_exit_handlers.go)
//   Gateway.HandleGetUnifiedInterfaceStats   (unified_vpn_interface_handlers.go)
//   Gateway.HandleListUnifiedExitPoints      (unified_vpn_exit_handlers.go)
//   Gateway.HandleGetUnifiedExitPoint        (unified_vpn_exit_handlers.go)
//   Gateway.HandleGetActiveShields           (DB-error path) (shield_api.go)
//
// SKIPPED (and why), encountered while sweeping the remaining 0% GET handlers:
//   Gateway.HandleGetTwinAutosyncSettings -- reads through a package-global
//       TTL cache (twinSettings); a value populated by any other test (or a
//       prior run in the same process) changes the observed result, so it is
//       not an isolated single SELECT.
//   Gateway.HandleGetActiveShields (happy/empty) -- on a non-error result the
//       handler calls getUnifiedRoutingEngine() (lazy global init + GeoIP
//       enrichment), not a single read; only the early DB-error 500 branch is
//       isolated.

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
)

// --- Gateway.handleGetLatencySummary ----------------------------------------
//
// One SELECT against site_gateway_latency (no agent_id -> the unfiltered
// variant). Scans (timestamp, avg_latency) per row. Response: {timestamp,
// data_points, count}.

func TestWS5H_HandleGetLatencySummary_Happy(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	rows := sqlmock.NewRows([]string{"minute", "avg_latency"}).
		AddRow(time.Now(), 12.5)
	mock.ExpectQuery("FROM site_gateway_latency").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/sites/latency/summary", nil)
	w := httptest.NewRecorder()
	g.handleGetLatencySummary(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Count      int `json:"count"`
		DataPoints []struct {
			LatencyMS float64 `json:"latency_ms"`
		} `json:"data_points"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Count != 1 || len(resp.DataPoints) != 1 || resp.DataPoints[0].LatencyMS != 12.5 {
		t.Errorf("unexpected latency-summary body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5H_HandleGetLatencySummary_Empty(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM site_gateway_latency").
		WillReturnRows(sqlmock.NewRows([]string{"minute", "avg_latency"}))

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.handleGetLatencySummary(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if body := w.Body.String(); !contains(body, `"count":0`) {
		t.Errorf("expected count 0, got %s", body)
	}
}

func TestWS5H_HandleGetLatencySummary_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM site_gateway_latency").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.handleGetLatencySummary(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- Gateway.handleGetAllAgentsHealthRanking --------------------------------
//
// A nil latencyRepo (the default in newReadHandlerGateway) short-circuits to a
// 500 before any query. With the repo wired to the mock, the big CTE query
// (default "1h" range, FROM latest_latency) drives the empty / error paths.

func TestWS5H_HandleGetAllAgentsHealthRanking_NilRepo_500(t *testing.T) {
	g, _ := newReadHandlerGateway(t) // latencyRepo is nil

	req := httptest.NewRequest(http.MethodGet, "/api/v1/sites/health-ranking", nil)
	w := httptest.NewRecorder()
	g.handleGetAllAgentsHealthRanking(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
	if body := w.Body.String(); !contains(body, "not initialized") {
		t.Errorf("expected 'not initialized' message, got %s", body)
	}
}

func ws5hWireLatencyRepo(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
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
		latencyRepo:    repository.NewSiteGatewayLatencyRepository(func() *sql.DB { return db }),
	}
	return g, mock
}

func TestWS5H_HandleGetAllAgentsHealthRanking_Empty(t *testing.T) {
	g, mock := ws5hWireLatencyRepo(t)
	mock.ExpectQuery("FROM latest_latency l").
		WithArgs("1 hour").
		WillReturnRows(sqlmock.NewRows([]string{
			"agent_id", "gateway_id", "hostname", "latency_ms", "packet_loss_percent",
			"cpu_usage_percent", "memory_usage_percent", "disk_usage_percent", "disk_total_gb",
			"vpn_active_connections", "vpn_total_peers", "health_score",
		}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/sites/health-ranking", nil)
	w := httptest.NewRecorder()
	g.handleGetAllAgentsHealthRanking(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if body := w.Body.String(); !contains(body, `"count":0`) {
		t.Errorf("expected count 0, got %s", body)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5H_HandleGetAllAgentsHealthRanking_DBError_500(t *testing.T) {
	g, mock := ws5hWireLatencyRepo(t)
	mock.ExpectQuery("FROM latest_latency l").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.handleGetAllAgentsHealthRanking(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- handleListRouteTemplates -----------------------------------------------
//
// One SELECT FROM route_templates (bound with two args: activeOnly, tags). On
// an empty result the per-template GetTemplateNetworkIDs hydration loop does
// not run, so the empty path is a single isolated query. A query error yields
// a 500.

func ws5hNewRoutingRepo(t *testing.T) (*RoutingRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	repo, err := NewRoutingRepository(&ConnectionPoolManager{currentDB: db})
	if err != nil {
		t.Fatalf("NewRoutingRepository: %v", err)
	}
	return repo, mock
}

func TestWS5H_HandleListRouteTemplates_Empty(t *testing.T) {
	repo, mock := ws5hNewRoutingRepo(t)
	mock.ExpectQuery("FROM route_templates").
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/routing/templates", nil)
	w := httptest.NewRecorder()
	handleListRouteTemplates(w, req, repo)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if body := w.Body.String(); !contains(body, `"count":0`) || !contains(body, `"success":true`) {
		t.Errorf("expected success:true + count 0, got %s", body)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5H_HandleListRouteTemplates_DBError_500(t *testing.T) {
	repo, mock := ws5hNewRoutingRepo(t)
	mock.ExpectQuery("FROM route_templates").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	handleListRouteTemplates(w, req, repo)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- Gateway.HandleGetExitPointStats ----------------------------------------
//
// Single QueryRow against unified_provider_exits (six COUNT aggregates).
// Response is the UnifiedExitPointStats object.

func ws5hWireUnifiedVPNRepo(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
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
		unifiedVPNRepo: NewUnifiedVPNRepository(db),
	}
	return g, mock
}

func TestWS5H_HandleGetExitPointStats_Happy(t *testing.T) {
	g, mock := ws5hWireUnifiedVPNRepo(t)
	rows := sqlmock.NewRows([]string{
		"total_exits", "healthy_exits", "wireguard_count",
		"openvpn_count", "connected_exits", "countries_count",
	}).AddRow(5, 3, 4, 1, 3, 2)
	mock.ExpectQuery("FROM unified_provider_exits").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/exits/stats", nil)
	w := httptest.NewRecorder()
	g.HandleGetExitPointStats(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp UnifiedExitPointStats
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.TotalExits != 5 || resp.HealthyExits != 3 || resp.WireGuardCount != 4 ||
		resp.CountriesCount != 2 {
		t.Errorf("unexpected exit-point stats: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5H_HandleGetExitPointStats_DBError_500(t *testing.T) {
	g, mock := ws5hWireUnifiedVPNRepo(t)
	mock.ExpectQuery("FROM unified_provider_exits").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleGetExitPointStats(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- Gateway.HandleGetUnifiedInterfaceStats ---------------------------------
//
// Single QueryRow against the get_unified_vpn_interface_stats() function (seven
// scalar columns). Response is the UnifiedVPNStats object.

func TestWS5H_HandleGetUnifiedInterfaceStats_Happy(t *testing.T) {
	g, mock := ws5hWireUnifiedVPNRepo(t)
	rows := sqlmock.NewRows([]string{
		"total_interfaces", "active_interfaces", "wireguard_count",
		"openvpn_count", "ipsec_count", "total_connections", "connected_connections",
	}).AddRow(10, 7, 6, 2, 2, 25, 18)
	mock.ExpectQuery("get_unified_vpn_interface_stats").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/interfaces/stats", nil)
	w := httptest.NewRecorder()
	g.HandleGetUnifiedInterfaceStats(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp UnifiedVPNStats
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.TotalInterfaces != 10 || resp.ActiveInterfaces != 7 ||
		resp.TotalConnections != 25 || resp.ConnectedConnections != 18 {
		t.Errorf("unexpected interface stats: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5H_HandleGetUnifiedInterfaceStats_DBError_500(t *testing.T) {
	g, mock := ws5hWireUnifiedVPNRepo(t)
	mock.ExpectQuery("get_unified_vpn_interface_stats").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleGetUnifiedInterfaceStats(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- Gateway.HandleListUnifiedExitPoints ------------------------------------
//
// ListExitPoints runs a COUNT(*) wrapper query then a paginated list query,
// both against unified_provider_exits and ordered (count first, list second).
// On an empty result there is no per-row work, so the empty path is two stable
// queries; a failure of the count query short-circuits to a 500.

func TestWS5H_HandleListUnifiedExitPoints_Empty(t *testing.T) {
	g, mock := ws5hWireUnifiedVPNRepo(t)
	// count query (wraps the base SELECT) -> 0
	mock.ExpectQuery("FROM unified_provider_exits").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	// list query -> no rows
	mock.ExpectQuery("FROM unified_provider_exits").
		WillReturnRows(sqlmock.NewRows([]string{
			"exit_vpn_type", "exit_id", "exit_name", "country_code", "city",
			"endpoint", "health_status", "latency_ms",
			"direct_interface_id", "direct_interface_name", "direct_agent_id",
			"created_at", "updated_at", "dns_only",
		}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/exits", nil)
	w := httptest.NewRecorder()
	g.HandleListUnifiedExitPoints(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5H_HandleListUnifiedExitPoints_DBError_500(t *testing.T) {
	g, mock := ws5hWireUnifiedVPNRepo(t)
	mock.ExpectQuery("FROM unified_provider_exits").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleListUnifiedExitPoints(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- Gateway.HandleGetUnifiedExitPoint (param validation, no DB) ------------
//
// Missing path vars and an unsupported protocol are both rejected with a 400
// before any repository call, so these are pure routing/validation checks.

func TestWS5H_HandleGetUnifiedExitPoint_MissingVars_400(t *testing.T) {
	g, _ := newReadHandlerGateway(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/exits//", nil)
	w := httptest.NewRecorder()
	g.HandleGetUnifiedExitPoint(w, req) // no mux vars set -> protocol/id empty

	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestWS5H_HandleGetUnifiedExitPoint_BadProtocol_400(t *testing.T) {
	g, _ := newReadHandlerGateway(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/exits/ftp/3", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "ftp", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleGetUnifiedExitPoint(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
}

// --- Gateway.HandleGetActiveShields (DB-error path) -------------------------
//
// The UNION-ALL overlay-clients query failing returns a 500 before the
// (global) routing-engine geo enrichment runs, so only this branch is an
// isolated single read.

func TestWS5H_HandleGetActiveShields_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM overlay_shield_connections osc").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/overlay/active-shields", nil)
	w := httptest.NewRecorder()
	g.HandleGetActiveShields(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

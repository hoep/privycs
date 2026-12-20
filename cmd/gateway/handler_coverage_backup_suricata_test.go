package main

// Handler-level coverage tests for previously-untested HTTP handlers across the
// web-access, server-settings and suricata areas. They drive the handlers via
// httptest with either a sqlmock-backed *sql.DB or an in-memory fake store; no
// real database or network is touched.
//
// Areas covered (handlers that were 0%/low before and are NOT exercised by the
// existing handler_coverage_* files):
//   - web_access_api.go:   HandleListResources, HandleGetStats, HandleListDomains,
//                          HandleCreateDomain, HandleUpdateDomain, HandleDeleteResource
//   - server_settings_api_handlers.go: GetSettings (table-init error, ErrNoRows
//                          defaults, populated row, query error)
//   - suricata_api_query_handlers.go: HandleGetAlerts, HandleGetStatistics,
//                          HandleGetAlertStatistics
//   - suricata_api_handlers.go:        HandleGetStatus (missing-param branch)
//
// All helpers/tests are prefixed `bks` (Backup/web-access, settings, Suricata)
// so they never collide with the existing covWithClaims / newHandlerCovGateway /
// newSQLMockDBManager helpers.

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
)

// ===========================================================================
// Shared helpers
// ===========================================================================

// bksWithClaims attaches a minimal authenticated JWTClaims so suricata handlers
// gated on the user_claims context value proceed past the 401 branch.
func bksWithClaims(r *http.Request) *http.Request {
	claims := &JWTClaims{Role: "admin", Email: "test@test.com"}
	return r.WithContext(context.WithValue(r.Context(), ctxKeyUserClaims, claims))
}

// bksNewGateway builds a Gateway whose dbManager / connectionPool both resolve to
// the same sqlmock-backed *sql.DB.
func bksNewGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	pool := &ConnectionPoolManager{currentDB: db}
	return &Gateway{
		dbManager:      &DatabaseManager{connectionPool: pool},
		connectionPool: pool,
		agents:         map[string]*AgentConnection{},
	}, mock
}

// ===========================================================================
// web_access fake store (race-free; no goroutine, no DB)
// ===========================================================================

// bksFakeWebStore is a hand-written implementation of
// services.WebAccessResourceStore that returns canned values/errors, letting the
// service-backed web-access handlers be exercised without sqlmock and without
// the RefreshCache goroutine spawned by NewWebAccessRepository.
type bksFakeWebStore struct {
	resources    []repository.WebAccessResource
	resourcesErr error
	stats        *repository.WebAccessStats
	statsErr     error
	domains      []repository.WebAccessDomain
	domainsErr   error
	createDomID  int
	createDomErr error
	getDomain    *repository.WebAccessDomain
	getDomainErr error
	updateDomErr error
	deleteResErr error
}

func (f *bksFakeWebStore) ListResources(_ context.Context, _, _ string) ([]repository.WebAccessResource, error) {
	return f.resources, f.resourcesErr
}
func (f *bksFakeWebStore) GetResource(_ context.Context, _ int) (*repository.WebAccessResource, error) {
	return nil, errors.New("not implemented")
}
func (f *bksFakeWebStore) CreateResource(_ context.Context, _ *repository.WebAccessResource) (int, error) {
	return 0, errors.New("not implemented")
}
func (f *bksFakeWebStore) UpdateResource(_ context.Context, _ int, _ *repository.WebAccessResource) error {
	return errors.New("not implemented")
}
func (f *bksFakeWebStore) DeleteResource(_ context.Context, _ int) error {
	return f.deleteResErr
}
func (f *bksFakeWebStore) GetStats(_ context.Context) (*repository.WebAccessStats, error) {
	return f.stats, f.statsErr
}
func (f *bksFakeWebStore) ListDomains(_ context.Context) ([]repository.WebAccessDomain, error) {
	return f.domains, f.domainsErr
}
func (f *bksFakeWebStore) GetDomain(_ context.Context, _ int) (*repository.WebAccessDomain, error) {
	return f.getDomain, f.getDomainErr
}
func (f *bksFakeWebStore) CreateDomain(_ context.Context, _ *repository.WebAccessDomain) (int, error) {
	return f.createDomID, f.createDomErr
}
func (f *bksFakeWebStore) UpdateDomain(_ context.Context, _ int, _ *repository.WebAccessDomain) error {
	return f.updateDomErr
}

// bksNewWebHandler builds a WebAccessAPIHandler whose service is backed by the
// supplied fake store. repo/gateway are left nil; only service-backed handlers
// are exercised here.
func bksNewWebHandler(store services.WebAccessResourceStore) *WebAccessAPIHandler {
	return &WebAccessAPIHandler{service: services.NewWebAccessService(store)}
}

// --- HandleListResources -----------------------------------------------------

func TestBksHandleListResources_Happy_200(t *testing.T) {
	t.Parallel()
	store := &bksFakeWebStore{resources: []repository.WebAccessResource{{ID: 1, Name: "git", Subdomain: "git"}}}
	h := bksNewWebHandler(store)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/web-access/resources?search=git&status=active", nil)
	w := httptest.NewRecorder()
	h.HandleListResources(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"success":true`) {
		t.Errorf("missing success flag: %s", w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"name":"git"`) {
		t.Errorf("expected resource data: %s", w.Body.String())
	}
}

func TestBksHandleListResources_Error_500(t *testing.T) {
	t.Parallel()
	h := bksNewWebHandler(&bksFakeWebStore{resourcesErr: errors.New("boom")})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/web-access/resources", nil)
	w := httptest.NewRecorder()
	h.HandleListResources(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"success":false`) {
		t.Errorf("expected error envelope: %s", w.Body.String())
	}
}

// --- HandleGetStats ----------------------------------------------------------

func TestBksHandleGetStats_Happy_200(t *testing.T) {
	t.Parallel()
	h := bksNewWebHandler(&bksFakeWebStore{stats: &repository.WebAccessStats{Total: 3, Active: 2, Healthy: 2}})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/web-access/stats", nil)
	w := httptest.NewRecorder()
	h.HandleGetStats(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"total":3`) {
		t.Errorf("expected stats payload: %s", w.Body.String())
	}
}

func TestBksHandleGetStats_Error_500(t *testing.T) {
	t.Parallel()
	h := bksNewWebHandler(&bksFakeWebStore{statsErr: errors.New("boom")})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/web-access/stats", nil)
	w := httptest.NewRecorder()
	h.HandleGetStats(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
}

// --- HandleDeleteResource (service error branch -> 500) ----------------------

func TestBksHandleDeleteResource_ServiceError_500(t *testing.T) {
	t.Parallel()
	h := bksNewWebHandler(&bksFakeWebStore{deleteResErr: errors.New("boom")})

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/web-access/resources/7", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "7"})
	w := httptest.NewRecorder()
	h.HandleDeleteResource(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

// --- HandleListDomains -------------------------------------------------------

func TestBksHandleListDomains_Happy_200(t *testing.T) {
	t.Parallel()
	h := bksNewWebHandler(&bksFakeWebStore{domains: []repository.WebAccessDomain{{ID: 1, BaseDomain: "example.test"}}})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/web-access/domains", nil)
	w := httptest.NewRecorder()
	h.HandleListDomains(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"base_domain":"example.test"`) {
		t.Errorf("expected domain data: %s", w.Body.String())
	}
}

func TestBksHandleListDomains_Error_500(t *testing.T) {
	t.Parallel()
	h := bksNewWebHandler(&bksFakeWebStore{domainsErr: errors.New("boom")})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/web-access/domains", nil)
	w := httptest.NewRecorder()
	h.HandleListDomains(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
}

// --- HandleCreateDomain ------------------------------------------------------

func TestBksHandleCreateDomain_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := bksNewWebHandler(&bksFakeWebStore{})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/web-access/domains", bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.HandleCreateDomain(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestBksHandleCreateDomain_Validation_400(t *testing.T) {
	t.Parallel()
	h := bksNewWebHandler(&bksFakeWebStore{})

	// empty base_domain -> service ValidationError -> 400
	req := httptest.NewRequest(http.MethodPost, "/api/v1/web-access/domains", bytes.NewBufferString(`{"auto_renew":true}`))
	w := httptest.NewRecorder()
	h.HandleCreateDomain(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "base_domain is required") {
		t.Errorf("expected validation message: %s", w.Body.String())
	}
}

func TestBksHandleCreateDomain_Happy_201(t *testing.T) {
	t.Parallel()
	store := &bksFakeWebStore{
		createDomID: 9,
		getDomain:   &repository.WebAccessDomain{ID: 9, BaseDomain: "example.test"},
	}
	h := bksNewWebHandler(store)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/web-access/domains", bytes.NewBufferString(`{"base_domain":"example.test"}`))
	w := httptest.NewRecorder()
	h.HandleCreateDomain(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("want 201, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"base_domain":"example.test"`) {
		t.Errorf("expected created domain: %s", w.Body.String())
	}
}

func TestBksHandleCreateDomain_StoreError_500(t *testing.T) {
	t.Parallel()
	h := bksNewWebHandler(&bksFakeWebStore{createDomErr: errors.New("boom")})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/web-access/domains", bytes.NewBufferString(`{"base_domain":"example.test"}`))
	w := httptest.NewRecorder()
	h.HandleCreateDomain(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
}

// --- HandleUpdateDomain ------------------------------------------------------

func TestBksHandleUpdateDomain_BadID_400(t *testing.T) {
	t.Parallel()
	h := bksNewWebHandler(&bksFakeWebStore{})

	req := httptest.NewRequest(http.MethodPut, "/api/v1/web-access/domains/abc", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	h.HandleUpdateDomain(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestBksHandleUpdateDomain_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := bksNewWebHandler(&bksFakeWebStore{})

	req := httptest.NewRequest(http.MethodPut, "/api/v1/web-access/domains/1", bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	h.HandleUpdateDomain(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestBksHandleUpdateDomain_StoreError_500(t *testing.T) {
	t.Parallel()
	h := bksNewWebHandler(&bksFakeWebStore{getDomain: &repository.WebAccessDomain{ID: 1, BaseDomain: "example.test"}, updateDomErr: errors.New("boom")})

	req := httptest.NewRequest(http.MethodPut, "/api/v1/web-access/domains/1", bytes.NewBufferString(`{"base_domain":"example.test"}`))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	h.HandleUpdateDomain(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
}

// ===========================================================================
// server_settings_api_handlers.go : GetSettings
// ===========================================================================

// serverSettingsCols mirrors the 14-column SELECT in GetServerSettingsRow.
var bksServerSettingsCols = []string{
	"id", "system_hostname", "system_timezone", "system_log_level",
	"network_primary_dns", "network_secondary_dns", "network_default_gateway",
	"security_firewall_enabled", "security_auto_updates", "security_ssh_key_auth",
	"backup_automatic_backups", "backup_retention", "backup_location",
	"updated_at",
}

func bksNewSettingsHandler(t *testing.T) (*ServerSettingsAPIHandler, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &ServerSettingsAPIHandler{db: db}, mock
}

func TestBksGetSettings_TableInitError_500(t *testing.T) {
	t.Parallel()
	h, mock := bksNewSettingsHandler(t)
	mock.ExpectExec(`CREATE TABLE IF NOT EXISTS server_settings`).
		WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/server/settings", nil)
	w := httptest.NewRecorder()
	h.GetSettings(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestBksGetSettings_NoRowsDefaults_200(t *testing.T) {
	t.Parallel()
	h, mock := bksNewSettingsHandler(t)
	mock.ExpectExec(`CREATE TABLE IF NOT EXISTS server_settings`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery(`FROM server_settings`).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/server/settings", nil)
	w := httptest.NewRecorder()
	h.GetSettings(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	// Defaults include UTC timezone and /var/backups/privycs location.
	if !strings.Contains(w.Body.String(), `"timezone":"UTC"`) {
		t.Errorf("expected default settings: %s", w.Body.String())
	}
}

func TestBksGetSettings_PopulatedRow_200(t *testing.T) {
	t.Parallel()
	h, mock := bksNewSettingsHandler(t)
	mock.ExpectExec(`CREATE TABLE IF NOT EXISTS server_settings`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	rows := sqlmock.NewRows(bksServerSettingsCols).AddRow(
		1, "host-x", "Europe/Vienna", "debug",
		"10.0.0.1", "10.0.0.2", "10.0.0.254",
		true, true, false,
		true, "14", "/srv/backups",
		time.Now(),
	)
	mock.ExpectQuery(`FROM server_settings`).WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/server/settings", nil)
	w := httptest.NewRecorder()
	h.GetSettings(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"hostname":"host-x"`) {
		t.Errorf("expected populated settings: %s", w.Body.String())
	}
}

func TestBksGetSettings_QueryError_500(t *testing.T) {
	t.Parallel()
	h, mock := bksNewSettingsHandler(t)
	mock.ExpectExec(`CREATE TABLE IF NOT EXISTS server_settings`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery(`FROM server_settings`).
		WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/server/settings", nil)
	w := httptest.NewRecorder()
	h.GetSettings(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
}

// ===========================================================================
// suricata_api_query_handlers.go : HandleGetAlerts
// ===========================================================================

func TestBksHandleGetAlerts_Validation_400(t *testing.T) {
	t.Parallel()
	g, _ := bksNewGateway(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/suricata/alerts?time_range=bogus", nil)
	w := httptest.NewRecorder()
	g.HandleGetAlerts(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "VALIDATION_ERROR") {
		t.Errorf("expected validation error: %s", w.Body.String())
	}
}

func TestBksHandleGetAlerts_NoClaims_401(t *testing.T) {
	t.Parallel()
	g, _ := bksNewGateway(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/suricata/alerts", nil)
	w := httptest.NewRecorder()
	g.HandleGetAlerts(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestBksHandleGetAlerts_DBError_500(t *testing.T) {
	t.Parallel()
	g, mock := bksNewGateway(t)
	mock.ExpectQuery(`FROM suricata_alerts`).WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/suricata/alerts?agent_id=a1", nil)
	req = bksWithClaims(req)
	w := httptest.NewRecorder()
	g.HandleGetAlerts(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "INTERNAL_ERROR") {
		t.Errorf("expected internal error code: %s", w.Body.String())
	}
}

// ===========================================================================
// suricata_api_query_handlers.go : HandleGetStatistics (no DB; mock contract)
// ===========================================================================

func TestBksHandleGetStatistics_BadTimeRange_400(t *testing.T) {
	t.Parallel()
	g, _ := bksNewGateway(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/suricata/statistics?time_range=bogus", nil)
	w := httptest.NewRecorder()
	g.HandleGetStatistics(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestBksHandleGetStatistics_NoClaims_401(t *testing.T) {
	t.Parallel()
	g, _ := bksNewGateway(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/suricata/statistics", nil)
	w := httptest.NewRecorder()
	g.HandleGetStatistics(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", w.Code)
	}
}

func TestBksHandleGetStatistics_Happy_200(t *testing.T) {
	t.Parallel()
	g, _ := bksNewGateway(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/suricata/statistics?agent_id=a1&time_range=24h", nil)
	req = bksWithClaims(req)
	w := httptest.NewRecorder()
	g.HandleGetStatistics(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"status":"success"`) {
		t.Errorf("expected success status: %s", w.Body.String())
	}
}

// ===========================================================================
// suricata_api_query_handlers.go : HandleGetAlertStatistics
// ===========================================================================

func TestBksHandleGetAlertStatistics_MissingAgent_400(t *testing.T) {
	t.Parallel()
	g, _ := bksNewGateway(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/suricata/alert-statistics", nil)
	w := httptest.NewRecorder()
	g.HandleGetAlertStatistics(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "agent_id is required") {
		t.Errorf("expected agent_id required message: %s", w.Body.String())
	}
}

func TestBksHandleGetAlertStatistics_BadTimeRange_400(t *testing.T) {
	t.Parallel()
	g, _ := bksNewGateway(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/suricata/alert-statistics?agent_id=a1&time_range=bogus", nil)
	w := httptest.NewRecorder()
	g.HandleGetAlertStatistics(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestBksHandleGetAlertStatistics_DBError_500(t *testing.T) {
	t.Parallel()
	g, mock := bksNewGateway(t)
	mock.ExpectQuery(`suricata_alerts`).WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/suricata/alert-statistics?agent_id=a1", nil)
	req = bksWithClaims(req)
	w := httptest.NewRecorder()
	g.HandleGetAlertStatistics(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

// ===========================================================================
// suricata_api_handlers.go : HandleGetStatus (missing-param branch)
// ===========================================================================

func TestBksHandleGetStatus_MissingAgent_400(t *testing.T) {
	t.Parallel()
	g, _ := bksNewGateway(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/suricata/status", nil)
	w := httptest.NewRecorder()
	g.HandleGetStatus(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "agent_id") {
		t.Errorf("expected agent_id message: %s", w.Body.String())
	}
}

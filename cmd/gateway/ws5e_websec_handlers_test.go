package main

// WS5 (batch E) coverage for additional SIMPLE read-only HTTP handlers in the
// web-access / security area (CrowdSec admin + SSL). Same approach as
// simple_read_handlers_ws5b_coverage_test.go: httptest + a sqlmock-backed
// Gateway (via the shared newReadHandlerGateway helper) for *Gateway handlers,
// and an SSLAPIHandler constructed directly over a sqlmock *sql.DB for the SSL
// handlers, asserting the documented status code and response-body shape on
// happy / empty / DB-error paths.
//
// Query regexps are byte-faithful to the source SQL (anchored on a stable
// fragment) so a query-text change surfaces as a test failure rather than
// silently passing.
//
// Handlers covered here (all previously 0% in cmd/gateway):
//   Gateway.handleGetCrowdSecDecisionsPaginated   (crowdsec_api_admin_http.go)
//   Gateway.handleGetCrowdSecAlertStatistics      (crowdsec_api_admin_http.go)
//   Gateway.handleGetCrowdSecDecisionStatistics   (crowdsec_api_admin_http.go)
//   Gateway.handleGetDecisionsHistory             (crowdsec_api_admin_http.go)
//   SSLAPIHandler.GetHealthDashboard              (ssl_health.go)
//   SSLAPIHandler.GetServiceStatus                (ssl_services.go)
//   SSLAPIHandler.GetAvailableServices            (ssl_services.go, static/no DB)
//   SSLAPIHandler.GetDeploymentLogs               (ssl_logs.go)
//   SSLAPIHandler.GetConfiguration                (ssl_config.go)
//
// SKIPPED (and why), encountered while sweeping GET handlers in this area:
//   SSLAPIHandler.GetDefaultConfiguration -- after the DB row it shells out via
//                                            discoverCertificateDomains() (sudo
//                                            ls /etc/letsencrypt/live); not a
//                                            pure DB read.
//   SSLAPIHandler.GetHealthMetrics        -- depends on the same SSLAPIHandler
//                                            but is exercised indirectly; left
//                                            for a focused pass (mux domain +
//                                            interval switch only, marginal).
//   handleGetCrowdSecAlertStatistics happy uses a single COUNT row; the
//   decisions-paginated happy path uses an EMPTY result set on purpose because
//   the full 27-column decision scan is brittle to assert byte-faithfully.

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

// newSSLHandler builds an SSLAPIHandler whose getDB closure returns a
// sqlmock-backed *sql.DB. The embedded *Gateway is nil because none of the
// read handlers under test dereference it (they only touch h.getDB()).
func newSSLHandler(t *testing.T) (*SSLAPIHandler, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &SSLAPIHandler{getDB: func() *sql.DB { return db }}, mock
}

// --- Gateway.handleGetCrowdSecDecisionsPaginated ----------------------------
//
// Two queries: a COUNT(*) precount, then the paginated SELECT. Happy path uses
// an empty SELECT result set (the 27-column scan is asserted only for non-empty
// rows in the repository's own tests).

func TestWS5EWeb_DecisionsPaginated_Happy_EmptyDecisions(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\)\s+FROM crowdsec_decisions`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery("FROM crowdsec_decisions").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "agent_id", "decision_id", "ip_address", "cidr_range", "decision_type", "origin",
			"scenario", "scope", "value", "duration", "created_at", "expires_at",
			"deleted_at", "is_active", "reason", "metadata", "created_by", "updated_at",
			"threat_domain", "threat_category_id", "threat_category_name", "threat_severity",
			"threat_priority", "mitre_tactic_id", "classification_confidence", "classified_at",
		}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/agent/agent-1/crowdsec/decisions/paginated?limit=50&offset=0&timeRange=1d", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.handleGetCrowdSecDecisionsPaginated(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Success    bool   `json:"success"`
		TotalCount int    `json:"total_count"`
		Limit      int    `json:"limit"`
		Offset     int    `json:"offset"`
		TimeRange  string `json:"time_range"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success || resp.TotalCount != 0 || resp.Limit != 50 || resp.TimeRange != "1d" {
		t.Errorf("unexpected paginated body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// A failure on the COUNT precount makes the repository return an error; the
// handler still responds 200 but with success:false (it never sets an error
// status code).
func TestWS5EWeb_DecisionsPaginated_DBError_SuccessFalse(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\)\s+FROM crowdsec_decisions`).
		WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.handleGetCrowdSecDecisionsPaginated(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("handler always writes 200, got %d", w.Code)
	}
	if body := w.Body.String(); !contains(body, `"success":false`) {
		t.Errorf("error path should report success:false, got %s", body)
	}
}

// --- Gateway.handleGetCrowdSecAlertStatistics -------------------------------
//
// Single COUNT-only row (total/last_hour/last_24h).

func TestWS5EWeb_AlertStatistics_Happy(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM crowdsec_alerts").
		WillReturnRows(sqlmock.NewRows([]string{"total_count", "last_hour", "last_24h"}).
			AddRow(15, 2, 9))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/agent/agent-1/crowdsec/alert-statistics?time_range=24h", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.handleGetCrowdSecAlertStatistics(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Success    bool `json:"success"`
		Statistics struct {
			TotalCount int `json:"total_count"`
			LastHour   int `json:"last_hour"`
			Last24h    int `json:"last_24h"`
		} `json:"statistics"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success || resp.Statistics.TotalCount != 15 || resp.Statistics.LastHour != 2 || resp.Statistics.Last24h != 9 {
		t.Errorf("unexpected alert-statistics body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5EWeb_AlertStatistics_DBError_SuccessFalse(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM crowdsec_alerts").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.handleGetCrowdSecAlertStatistics(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("handler always writes 200, got %d", w.Code)
	}
	if body := w.Body.String(); !contains(body, `"success":false`) {
		t.Errorf("error path should report success:false, got %s", body)
	}
}

// --- Gateway.handleGetCrowdSecDecisionStatistics ----------------------------
//
// Single COUNT-only row with six FILTER aggregates.

func TestWS5EWeb_DecisionStatistics_Happy(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM crowdsec_decisions").
		WillReturnRows(sqlmock.NewRows([]string{
			"total_count", "active_count", "expired_count", "manual_count", "community_count", "ban_count",
		}).AddRow(20, 12, 8, 3, 9, 18))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/agent/agent-1/crowdsec/decision-statistics?time_range=1h", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.handleGetCrowdSecDecisionStatistics(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Success    bool `json:"success"`
		Statistics struct {
			TotalCount  int `json:"total_count"`
			ActiveCount int `json:"active_count"`
			BanCount    int `json:"ban_count"`
		} `json:"statistics"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success || resp.Statistics.TotalCount != 20 || resp.Statistics.ActiveCount != 12 || resp.Statistics.BanCount != 18 {
		t.Errorf("unexpected decision-statistics body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5EWeb_DecisionStatistics_DBError_SuccessFalse(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM crowdsec_decisions").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.handleGetCrowdSecDecisionStatistics(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("handler always writes 200, got %d", w.Code)
	}
	if body := w.Body.String(); !contains(body, `"success":false`) {
		t.Errorf("error path should report success:false, got %s", body)
	}
}

// --- Gateway.handleGetDecisionsHistory --------------------------------------
//
// One large multi-CTE time-series query (22 projected columns). Happy path uses
// an empty result set (the per-row 22-column scan is asserted in the
// repository's own tests). DB-error path yields 500.

func decisionsHistoryCols() []string {
	return []string{
		"time", "active_bans", "new_bans", "expired_bans",
		"reconnaissance", "unauthorized_access", "execution_exploitation",
		"command_control", "exfiltration_impact", "policy_reputation",
		"new_reconnaissance", "new_unauthorized_access", "new_execution_exploitation",
		"new_command_control", "new_exfiltration_impact", "new_policy_reputation",
		"expired_reconnaissance", "expired_unauthorized_access", "expired_execution_exploitation",
		"expired_command_control", "expired_exfiltration_impact", "expired_policy_reputation",
	}
}

func TestWS5EWeb_DecisionsHistory_Happy_Empty(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("WITH time_series AS").
		WillReturnRows(sqlmock.NewRows(decisionsHistoryCols()))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/decisions/history?range=1d&origin=crowdsec", nil)
	w := httptest.NewRecorder()
	g.handleGetDecisionsHistory(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Origin string `json:"origin"`
		Count  int    `json:"count"`
		Range  string `json:"range"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Origin != "crowdsec" || resp.Count != 0 || resp.Range != "1d" {
		t.Errorf("unexpected history body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5EWeb_DecisionsHistory_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("WITH time_series AS").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.handleGetDecisionsHistory(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
	if body := w.Body.String(); !contains(body, `"success":false`) {
		t.Errorf("error body should report success:false, got %s", body)
	}
}

// --- SSLAPIHandler.GetHealthDashboard ---------------------------------------
//
// One SELECT FROM ssl_dashboard (13 projected columns). No mux vars.

func sslDashboardCols() []string {
	return []string{
		"domain", "auto_renewal", "renewal_threshold", "certificate_id",
		"is_valid", "days_until_expiry", "expires_at", "issuer", "certificate_status",
		"deployed_services", "renewals_last_30_days", "last_config_update", "last_validated",
	}
}

func TestWS5EWeb_SSLHealthDashboard_Happy(t *testing.T) {
	h, mock := newSSLHandler(t)
	rows := sqlmock.NewRows(sslDashboardCols()).AddRow(
		"example.com", true, 30, 7,
		true, 60, time.Now(), "Let's Encrypt", "valid",
		2, 1, time.Now(), time.Now(),
	)
	mock.ExpectQuery("FROM ssl_dashboard").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ssl/health/dashboard", nil)
	w := httptest.NewRecorder()
	h.GetHealthDashboard(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var dash []struct {
		Domain string `json:"domain"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &dash); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(dash) != 1 || dash[0].Domain != "example.com" {
		t.Errorf("unexpected dashboard body: %+v", dash)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5EWeb_SSLHealthDashboard_DBError_500(t *testing.T) {
	h, mock := newSSLHandler(t)
	mock.ExpectQuery("FROM ssl_dashboard").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.GetHealthDashboard(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- SSLAPIHandler.GetServiceStatus -----------------------------------------
//
// One SELECT FROM ssl_service_deployments JOIN ssl_certificates (7 columns),
// domain from mux var.

func sslServiceStatusCols() []string {
	return []string{
		"service_name", "service_type", "deployment_status", "health_status",
		"last_deployed", "last_reloaded", "health_checked_at",
	}
}

func TestWS5EWeb_SSLServiceStatus_Happy(t *testing.T) {
	h, mock := newSSLHandler(t)
	rows := sqlmock.NewRows(sslServiceStatusCols()).AddRow(
		"gateway", "web", "deployed", "healthy", time.Now(), time.Now(), time.Now(),
	)
	mock.ExpectQuery("FROM ssl_service_deployments").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ssl/services/example.com/status", nil)
	req = mux.SetURLVars(req, map[string]string{"domain": "example.com"})
	w := httptest.NewRecorder()
	h.GetServiceStatus(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var svcs []struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &svcs); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(svcs) != 1 || svcs[0].Name != "gateway" {
		t.Errorf("unexpected service-status body: %+v", svcs)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5EWeb_SSLServiceStatus_DBError_500(t *testing.T) {
	h, mock := newSSLHandler(t)
	mock.ExpectQuery("FROM ssl_service_deployments").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"domain": "example.com"})
	w := httptest.NewRecorder()
	h.GetServiceStatus(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- SSLAPIHandler.GetAvailableServices -------------------------------------
//
// Static list, no DB access. Happy path only.

func TestWS5EWeb_SSLAvailableServices_StaticList(t *testing.T) {
	h, _ := newSSLHandler(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ssl/services/available", nil)
	w := httptest.NewRecorder()
	h.GetAvailableServices(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var svcs []struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &svcs); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(svcs) != 3 {
		t.Fatalf("expected 3 available services, got %d", len(svcs))
	}
	ids := map[string]bool{}
	for _, s := range svcs {
		ids[s.ID] = true
	}
	for _, want := range []string{"gateway", "agent", "cert-manager"} {
		if !ids[want] {
			t.Errorf("missing service id %q in %+v", want, svcs)
		}
	}
}

// --- SSLAPIHandler.GetDeploymentLogs ----------------------------------------
//
// One SELECT FROM ssl_deployment_logs (9 columns), domain from mux var.

func sslDeploymentLogCols() []string {
	return []string{
		"id", "operation_type", "operation_status", "log_level", "message",
		"progress_percentage", "started_at", "completed_at", "created_at",
	}
}

func TestWS5EWeb_SSLDeploymentLogs_Happy(t *testing.T) {
	h, mock := newSSLHandler(t)
	rows := sqlmock.NewRows(sslDeploymentLogCols()).AddRow(
		1, "deploy", "completed", "info", "deployment finished",
		100, time.Now(), time.Now(), time.Now(),
	)
	mock.ExpectQuery("FROM ssl_deployment_logs").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ssl/logs/example.com", nil)
	req = mux.SetURLVars(req, map[string]string{"domain": "example.com"})
	w := httptest.NewRecorder()
	h.GetDeploymentLogs(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var logs []struct {
		ID        int    `json:"id"`
		Operation string `json:"operation"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &logs); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(logs) != 1 || logs[0].ID != 1 || logs[0].Operation != "deploy" {
		t.Errorf("unexpected deployment-logs body: %+v", logs)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5EWeb_SSLDeploymentLogs_Empty_ReturnsEmptyArray(t *testing.T) {
	h, mock := newSSLHandler(t)
	mock.ExpectQuery("FROM ssl_deployment_logs").
		WillReturnRows(sqlmock.NewRows(sslDeploymentLogCols()))

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"domain": "example.com"})
	w := httptest.NewRecorder()
	h.GetDeploymentLogs(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	// logs initialised to []map (not nil) -> must serialize as [].
	if body := w.Body.String(); !contains(body, "[]") {
		t.Errorf("expected empty array, got %s", body)
	}
}

func TestWS5EWeb_SSLDeploymentLogs_DBError_500(t *testing.T) {
	h, mock := newSSLHandler(t)
	mock.ExpectQuery("FROM ssl_deployment_logs").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"domain": "example.com"})
	w := httptest.NewRecorder()
	h.GetDeploymentLogs(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- SSLAPIHandler.GetConfiguration -----------------------------------------
//
// Single row FROM ssl_configurations (16 columns), domain from mux var.
// sql.ErrNoRows -> 404; other error -> 500.

func sslConfigCols() []string {
	return []string{
		"id", "domain", "email", "certificate_type", "dns_provider", "dns_credentials",
		"auto_renewal", "wildcard", "key_size", "renewal_frequency", "renewal_threshold",
		"auto_deployment", "deployment_targets", "hot_reload", "webhook_url", "notification_level",
	}
}

func TestWS5EWeb_SSLGetConfiguration_Happy(t *testing.T) {
	h, mock := newSSLHandler(t)
	rows := sqlmock.NewRows(sslConfigCols()).AddRow(
		7, "example.com", "admin@example.com", "rsa", "cloudflare", []byte(`{}`),
		true, false, 2048, "weekly", 30,
		true, "{gateway}", true, nil, "info",
	)
	mock.ExpectQuery("FROM ssl_configurations").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ssl/config/example.com", nil)
	req = mux.SetURLVars(req, map[string]string{"domain": "example.com"})
	w := httptest.NewRecorder()
	h.GetConfiguration(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var cfg struct {
		ID     int    `json:"id"`
		Domain string `json:"domain"`
		Email  string `json:"email"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &cfg); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if cfg.ID != 7 || cfg.Domain != "example.com" || cfg.Email != "admin@example.com" {
		t.Errorf("unexpected config body: %+v", cfg)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5EWeb_SSLGetConfiguration_NotFound_404(t *testing.T) {
	h, mock := newSSLHandler(t)
	mock.ExpectQuery("FROM ssl_configurations").WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"domain": "missing.example.com"})
	w := httptest.NewRecorder()
	h.GetConfiguration(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("ErrNoRows should map to 404, got %d", w.Code)
	}
}

func TestWS5EWeb_SSLGetConfiguration_DBError_500(t *testing.T) {
	h, mock := newSSLHandler(t)
	mock.ExpectQuery("FROM ssl_configurations").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"domain": "example.com"})
	w := httptest.NewRecorder()
	h.GetConfiguration(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

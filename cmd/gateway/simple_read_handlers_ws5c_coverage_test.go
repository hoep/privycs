package main

// WS5 (batch C) coverage for additional SIMPLE read-only HTTP handlers
// (GET/list endpoints whose body is essentially "run one or a few SELECTs and
// write JSON"). Same approach as the earlier WS5/WS5b batches: httptest + a
// sqlmock-backed database, asserting the documented status code and
// response-body shape on happy / empty / DB-error paths.
//
// Query regexps are byte-faithful to the source SQL (anchored on a stable
// fragment) so a query-text change surfaces as a test failure rather than
// silently passing.
//
// Handlers covered here (all previously 0% in cmd/gateway):
//   Gateway.HandleListOpenVPNOverlayExitTemplates  (openvpn_overlay_template_api_handlers.go)
//   OverlayNamespaceAPIHandler.HandleListNamespaces (overlay_namespace_api.go)
//   OverlayProviderAPIHandler.HandleListProviders   (overlay_provider_api.go)
//   handleListAgentGroups                           (routing_api_routes_groups.go)
//   Gateway.HandleGetVPNSoftwareStatus              (vpn_software_api.go, param/agent-lookup paths only)
//
// SKIPPED (and why), encountered while sweeping GET handlers:
//   HandleGetVPNSoftwareStatus (happy path) -- dispatches a command over the
//                                              WebSocket hub to a live agent
//                                              (sendCommandWithTimeout); only
//                                              the 400 (missing id) and 404
//                                              (agent not connected) branches
//                                              are unit-testable without a hub.
//   handleListRouteTemplates              -- after the list it hydrates a
//                                              many-to-many junction per row
//                                              (GetTemplateNetworkIDs), i.e.
//                                              N extra SELECTs; not a single
//                                              simple read.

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

// --- Gateway.HandleListOpenVPNOverlayExitTemplates --------------------------
//
// No mux vars; with no provider_id query param it runs ListAll (one SELECT
// FROM openvpn_overlay_exit_templates, 25 projected columns).

func ws5cTemplateCols() []string {
	return []string{
		"id", "provider_id", "template_name", "description",
		"default_port", "default_protocol",
		"cipher", "auth",
		"preferred_countries", "excluded_countries", "preferred_region",
		"default_weight", "routing_mode",
		"failover_enabled", "failover_threshold", "health_check_interval",
		"namespace_prefix", "veth_subnet_base",
		"autostart", "max_autostarted", "autostart_regions",
		"max_connections",
		"created_at", "updated_at", "created_by",
	}
}

func TestWS5C_HandleListOpenVPNOverlayExitTemplates_Happy(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	now := time.Now()
	rows := sqlmock.NewRows(ws5cTemplateCols()).AddRow(
		1, 7, "EU Exit", "europe template",
		1194, "udp",
		"AES-256-GCM", "SHA256",
		"{de,fr}", "{ru}", "europe",
		100, "round_robin",
		true, 3, 60,
		"ovpnex", "10.200.0.0/16",
		true, 5, "{eu-west}",
		50,
		now, now, "admin",
	)
	mock.ExpectQuery("FROM openvpn_overlay_exit_templates").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/openvpn/overlay/templates", nil)
	w := httptest.NewRecorder()
	g.HandleListOpenVPNOverlayExitTemplates(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Total     int `json:"total"`
		Templates []struct {
			TemplateName string `json:"template_name"`
			DefaultPort  int    `json:"default_port"`
		} `json:"templates"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Total != 1 || len(resp.Templates) != 1 ||
		resp.Templates[0].TemplateName != "EU Exit" || resp.Templates[0].DefaultPort != 1194 {
		t.Errorf("unexpected templates body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5C_HandleListOpenVPNOverlayExitTemplates_Empty(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM openvpn_overlay_exit_templates").
		WillReturnRows(sqlmock.NewRows(ws5cTemplateCols()))

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleListOpenVPNOverlayExitTemplates(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	// templates must serialize as [] (not null) and total 0.
	if body := w.Body.String(); !contains(body, `"templates":[]`) || !contains(body, `"total":0`) {
		t.Errorf("expected empty templates array + total 0, got %s", body)
	}
}

func TestWS5C_HandleListOpenVPNOverlayExitTemplates_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM openvpn_overlay_exit_templates").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleListOpenVPNOverlayExitTemplates(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// A non-numeric provider_id is rejected before any DB access.
func TestWS5C_HandleListOpenVPNOverlayExitTemplates_BadProviderID_400(t *testing.T) {
	g, _ := newReadHandlerGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/x?provider_id=notanumber", nil)
	w := httptest.NewRecorder()
	g.HandleListOpenVPNOverlayExitTemplates(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("non-numeric provider_id should be 400, got %d", w.Code)
	}
}

// --- OverlayNamespaceAPIHandler.HandleListNamespaces ------------------------
//
// One SELECT FROM wireguard_peers (overlay peers with a namespace), scanned
// into NamespaceInfo. country_code is nullable; status is derived from whether
// the namespace string is non-empty.

func ws5cNewNamespaceHandler(db *sql.DB) *OverlayNamespaceAPIHandler {
	return &OverlayNamespaceAPIHandler{getDB: func() *sql.DB { return db }}
}

func ws5cNamespaceCols() []string {
	return []string{"id", "network_namespace", "country_code", "endpoint", "interface_id", "is_active"}
}

func TestWS5C_HandleListNamespaces_Happy(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()
	rows := sqlmock.NewRows(ws5cNamespaceCols()).
		AddRow(11, "ovpnex_11", "de", "1.2.3.4:51820", 3, true)
	mock.ExpectQuery("FROM wireguard_peers p").WillReturnRows(rows)

	h := ws5cNewNamespaceHandler(db)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/namespaces", nil)
	w := httptest.NewRecorder()
	h.HandleListNamespaces(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Total      int `json:"total"`
		Namespaces []struct {
			PeerID      int    `json:"peer_id"`
			Namespace   string `json:"namespace"`
			CountryCode string `json:"country_code"`
			Status      string `json:"status"`
		} `json:"namespaces"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Total != 1 || len(resp.Namespaces) != 1 ||
		resp.Namespaces[0].PeerID != 11 || resp.Namespaces[0].CountryCode != "de" ||
		resp.Namespaces[0].Status != "active" {
		t.Errorf("unexpected namespaces body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5C_HandleListNamespaces_Empty(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()
	mock.ExpectQuery("FROM wireguard_peers p").WillReturnRows(sqlmock.NewRows(ws5cNamespaceCols()))

	h := ws5cNewNamespaceHandler(db)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.HandleListNamespaces(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if body := w.Body.String(); !contains(body, `"total":0`) {
		t.Errorf("expected total 0, got %s", body)
	}
}

func TestWS5C_HandleListNamespaces_DBError_500(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()
	mock.ExpectQuery("FROM wireguard_peers p").WillReturnError(sql.ErrConnDone)

	h := ws5cNewNamespaceHandler(db)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.HandleListNamespaces(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- OverlayProviderAPIHandler.HandleListProviders --------------------------
//
// One SELECT FROM wireguard_peers JOIN wireguard_interfaces (overlay_providers
// role). Several columns are nullable (city, preshared key, allowed_ips, dns,
// latency, last health check).

func ws5cNewProviderHandler(db *sql.DB) *OverlayProviderAPIHandler {
	return &OverlayProviderAPIHandler{getDB: func() *sql.DB { return db }}
}

func ws5cProviderCols() []string {
	return []string{
		"id", "peer_name", "provider_country_code", "provider_city", "endpoint", "public_key",
		"preshared_key_encrypted", "allowed_ips", "dns", "mtu",
		"persistent_keepalive", "health_status", "latency_ms", "last_health_check",
		"created_at", "updated_at",
	}
}

func TestWS5C_HandleListProviders_Happy(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()
	now := time.Now()
	rows := sqlmock.NewRows(ws5cProviderCols()).AddRow(
		21, "us-east", "us", "New York", "5.6.7.8:51820", "PUBKEY==",
		nil, "0.0.0.0/0", nil, 1420,
		25, "healthy", 12.5, now,
		now, now,
	)
	mock.ExpectQuery("FROM wireguard_peers p").WillReturnRows(rows)

	h := ws5cNewProviderHandler(db)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/providers", nil)
	w := httptest.NewRecorder()
	h.HandleListProviders(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Total     int `json:"total"`
		Providers []struct {
			ID           int    `json:"id"`
			ProviderName string `json:"provider_name"`
			CountryCode  string `json:"country_code"`
			Status       string `json:"status"`
		} `json:"providers"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Total != 1 || len(resp.Providers) != 1 ||
		resp.Providers[0].ID != 21 || resp.Providers[0].ProviderName != "us-east" ||
		resp.Providers[0].Status != "healthy" {
		t.Errorf("unexpected providers body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5C_HandleListProviders_Empty(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()
	mock.ExpectQuery("FROM wireguard_peers p").WillReturnRows(sqlmock.NewRows(ws5cProviderCols()))

	h := ws5cNewProviderHandler(db)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.HandleListProviders(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if body := w.Body.String(); !contains(body, `"total":0`) {
		t.Errorf("expected total 0, got %s", body)
	}
}

func TestWS5C_HandleListProviders_DBError_500(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()
	mock.ExpectQuery("FROM wireguard_peers p").WillReturnError(sql.ErrConnDone)

	h := ws5cNewProviderHandler(db)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.HandleListProviders(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- handleListAgentGroups --------------------------------------------------
//
// Free function taking a *RoutingRepository. One SELECT FROM agent_groups with
// LEFT JOINs + GROUP BY producing member_count / assignment_count. tags is a
// pq.StringArray; metadata is JSONB bytes.

func ws5cNewRoutingRepo(db *sql.DB) *RoutingRepository {
	// Construct the repository directly (bypassing NewRoutingRepository, which
	// pings the DB) so the sqlmock-backed pool is used verbatim.
	return &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: db}}
}

func ws5cAgentGroupCols() []string {
	return []string{
		"id", "group_name", "description", "tags", "is_active",
		"created_at", "updated_at", "created_by", "updated_by", "metadata",
		"member_count", "assignment_count",
	}
}

func TestWS5C_HandleListAgentGroups_Happy(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()
	now := time.Now()
	rows := sqlmock.NewRows(ws5cAgentGroupCols()).AddRow(
		"11111111-1111-1111-1111-111111111111", "edge-sites", "all edge agents",
		"{prod,edge}", true,
		now, now, nil, nil, []byte(`{"region":"eu"}`),
		4, 2,
	)
	mock.ExpectQuery("FROM agent_groups ag").WillReturnRows(rows)

	repo := ws5cNewRoutingRepo(db)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/routing/agent-groups", nil)
	w := httptest.NewRecorder()
	handleListAgentGroups(w, req, repo)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Success bool `json:"success"`
		Count   int  `json:"count"`
		Data    []struct {
			GroupName   string `json:"group_name"`
			MemberCount int    `json:"member_count"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success || resp.Count != 1 || len(resp.Data) != 1 ||
		resp.Data[0].GroupName != "edge-sites" || resp.Data[0].MemberCount != 4 {
		t.Errorf("unexpected agent-groups body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5C_HandleListAgentGroups_Empty(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()
	mock.ExpectQuery("FROM agent_groups ag").WillReturnRows(sqlmock.NewRows(ws5cAgentGroupCols()))

	repo := ws5cNewRoutingRepo(db)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	handleListAgentGroups(w, req, repo)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if body := w.Body.String(); !contains(body, `"count":0`) || !contains(body, `"success":true`) {
		t.Errorf("expected empty data with success:true, got %s", body)
	}
}

func TestWS5C_HandleListAgentGroups_DBError_500(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()
	mock.ExpectQuery("FROM agent_groups ag").WillReturnError(sql.ErrConnDone)

	repo := ws5cNewRoutingRepo(db)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	handleListAgentGroups(w, req, repo)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- Gateway.HandleGetVPNSoftwareStatus (param / agent-lookup paths) --------
//
// The success path dispatches a command over the WebSocket hub to a live agent
// and is not unit-testable without one. Only the early guard branches are
// covered: missing agent-id -> 400, and an agent that is not connected -> 404.

func TestWS5C_HandleGetVPNSoftwareStatus_MissingAgentID_400(t *testing.T) {
	g, _ := newReadHandlerGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/agent//vpn-software/status", nil)
	req = mux.SetURLVars(req, map[string]string{"agent-id": ""})
	w := httptest.NewRecorder()
	g.HandleGetVPNSoftwareStatus(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("missing agent-id should be 400, got %d", w.Code)
	}
}

func TestWS5C_HandleGetVPNSoftwareStatus_AgentNotConnected_404(t *testing.T) {
	g, _ := newReadHandlerGateway(t) // agents map is empty
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/agent/agent-1/vpn-software/status", nil)
	req = mux.SetURLVars(req, map[string]string{"agent-id": "agent-1"})
	w := httptest.NewRecorder()
	g.HandleGetVPNSoftwareStatus(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("unconnected agent should be 404, got %d", w.Code)
	}
}

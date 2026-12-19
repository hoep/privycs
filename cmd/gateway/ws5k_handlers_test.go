package main

// WS5 (batch K) coverage for additional SIMPLE read-only HTTP handlers, in the
// same style as the earlier WS5/WS5b..WS5j batches: httptest + a sqlmock-backed
// Gateway (newReadHandlerGateway from simple_read_handlers_coverage_test.go) for
// the DB-driven handlers, plus a t.TempDir()-backed config file for the
// file-driven privycs config handlers. Each test asserts the documented status
// code and response-body shape on happy / empty / DB-error / guard branches.
//
// Query regexps are byte-faithful to the source SQL (anchored on a stable
// fragment) so a query-text change surfaces as a test failure rather than
// silently passing.
//
// Handlers covered here (all previously 0% in cmd/gateway):
//   Gateway.HandleGetInterface (not-found + DB-error)        (interfaces_api.go)
//   Gateway.HandleListUnifiedInterfaces                      (unified_vpn_interface_handlers.go)
//   Gateway.HandleGetOpenVPNOverlayExitHistory               (openvpn_overlay_exits_api.go)
//   SimplifiedOverlayProviderAPI.HandleListProviderPeers     (overlay_providers_simplified_api.go)
//   ConfigAPIHandler.handleConfigPrivycs        (GET)        (config_api.go)
//   ConfigAPIHandler.handleConfigPrivycsSystem  (POST)       (config_api.go)
//   ConfigAPIHandler.handleConfigPrivycsNetwork (POST)       (config_api.go)
//   ConfigAPIHandler.handleConfigPrivycsSecurity(POST)       (config_api.go)
//   ConfigAPIHandler.handleConfigPrivycsDatabase(POST)       (config_api.go)
//   ConfigAPIHandler.saveConfig (exercised via the happy POST paths)
//
// SKIPPED (and why), encountered while sweeping the remaining 0% GET handlers:
//   Gateway.HandleGetTwinAutosyncSettings -- reads through the package-global
//       twinSettings cache singleton; a value populated by any other test
//       satisfies the read without touching the DB, coupling global state across
//       the package (same rationale as the documented HandleGetScheduledConfig
//       skip in ws5j).
//   SystemUpdatesAPIHandler.HandleCheckUpdates -- shells out to the host package
//       manager (apt/pacman/dnf/...) via detectGatewayPackageManager /
//       getGatewayUpgradablePackages, i.e. exec, out of scope for this sweep.
//   handleGetAutostartOverlayPeers -- a WebSocket agent-message handler
//       (AgentConnection + GatewayMessage), not an HTTP handler.
//   HandleListUnifiedInterfaces happy-with-rows -- each scanned row triggers a
//       per-row twinInfoFor follow-up query; only the empty-result happy path
//       (count 0 -> no row loop -> no follow-ups) and the DB-error path are
//       exercised here.

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// --- Gateway.HandleGetInterface (guard / error branches) --------------------
//
// One QueryRowContext FROM wireguard_interfaces (LEFT JOIN wireguard_peers).
// ErrNoRows -> 404; any other error -> 500. The happy path additionally runs a
// per-interface peers query and is left to integration coverage.

func TestWS5K_HandleGetInterface_NotFound_404(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM wireguard_interfaces").WithArgs("7").
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/interfaces/7", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "7"})
	w := httptest.NewRecorder()
	g.HandleGetInterface(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("want 404, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestWS5K_HandleGetInterface_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM wireguard_interfaces").WithArgs("7").
		WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "7"})
	w := httptest.NewRecorder()
	g.HandleGetInterface(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

// --- Gateway.HandleListUnifiedInterfaces ------------------------------------
//
// g.unifiedVPNRepo.ListInterfaces runs a COUNT(*) over the filtered
// unified_vpn_interfaces query, then the paginated list query. With zero rows
// the list query returns no rows (so the per-row twinInfoFor follow-up never
// fires) and the handler encodes the paginated envelope directly. A count-query
// error surfaces as 500.

func TestWS5K_HandleListUnifiedInterfaces_Empty(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	g.unifiedVPNRepo = NewUnifiedVPNRepository(g.dbManager.GetDB())

	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM \\(").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery("FROM unified_vpn_interfaces").
		WillReturnRows(sqlmock.NewRows([]string{
			"protocol", "id", "agent_id", "interface_name", "interface_type",
			"interface_role", "interface_mode", "listen_port", "network_address",
			"server_network", "dns_servers", "mtu", "has_private_key", "public_key",
			"status", "overlay_provider_interface_id", "overlay_routing_policy",
			"autostart", "connection_count", "connected_count", "created_at", "updated_at",
			"obfuscation_enabled",
		}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/interfaces", nil)
	w := httptest.NewRecorder()
	g.HandleListUnifiedInterfaces(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Interfaces []interface{} `json:"interfaces"`
		Total      int           `json:"total"`
		Page       int           `json:"page"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Total != 0 || len(resp.Interfaces) != 0 || resp.Page != 1 {
		t.Errorf("expected empty interface list, got %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5K_HandleListUnifiedInterfaces_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	g.unifiedVPNRepo = NewUnifiedVPNRepository(g.dbManager.GetDB())
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM \\(").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleListUnifiedInterfaces(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

// --- Gateway.HandleGetOpenVPNOverlayExitHistory -----------------------------
//
// Loads all providers (ListAll: FROM openvpn_overlay_providers ORDER BY name)
// then iterates each provider's exits. With no providers the exit loop never
// runs and the handler returns the empty history envelope. A provider-query
// error surfaces as 500.

func TestWS5K_HandleGetOpenVPNOverlayExitHistory_Empty(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM openvpn_overlay_providers").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "agent_id", "name", "description",
			"provider_type", "auth_type",
			"ca_certificate", "client_certificate", "client_key_encrypted",
			"tls_auth_key", "tls_auth_direction", "tls_crypt_key",
			"auth_username", "auth_password_encrypted",
			"default_cipher", "default_auth", "use_dco",
			"extra_options", "enabled",
			"created_at", "updated_at", "created_by",
		}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/openvpn/overlay/exits/history", nil)
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNOverlayExitHistory(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		History    []interface{} `json:"history"`
		TotalCount int           `json:"total_count"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.TotalCount != 0 || len(resp.History) != 0 {
		t.Errorf("expected empty history, got %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5K_HandleGetOpenVPNOverlayExitHistory_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM openvpn_overlay_providers").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNOverlayExitHistory(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

// --- SimplifiedOverlayProviderAPI.HandleListProviderPeers -------------------
//
// ListProviderPeersRows runs FROM overlay_provider_peers (15 cols) with
// optional interface_id / country_code / healthy_only filters appended. A
// well-formed row maps into the providers array; no rows -> empty; a query
// error -> 500; passing interface_id + country_code binds both args.

func ws5kProviderPeerCols() []string {
	return []string{
		"id", "peer_name", "public_key", "endpoint", "allowed_ips",
		"network_namespace", "provider_country_code", "provider_city",
		"latency_ms", "health_status", "last_health_check",
		"is_connected", "last_handshake",
		"interface_name", "interface_id",
	}
}

func newProviderPeerAPI(g *Gateway) *SimplifiedOverlayProviderAPI {
	return &SimplifiedOverlayProviderAPI{
		getDB:   func() *sql.DB { return g.dbManager.GetDB() },
		gateway: g,
	}
}

func TestWS5K_HandleListProviderPeers_Happy(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	api := newProviderPeerAPI(g)
	mock.ExpectQuery("FROM overlay_provider_peers").
		WillReturnRows(sqlmock.NewRows(ws5kProviderPeerCols()).AddRow(
			3, "peer-a", "pubkey-a", "1.2.3.4:51820", "10.0.0.2/32",
			"ns-a", "DE", "Berlin",
			12.5, "healthy", time.Now(),
			true, time.Now(),
			"wg0", 9))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/provider-peers", nil)
	w := httptest.NewRecorder()
	api.HandleListProviderPeers(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Providers []struct {
			ID       int    `json:"id"`
			PeerName string `json:"peer_name"`
		} `json:"providers"`
		Total int `json:"total"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Total != 1 || len(resp.Providers) != 1 ||
		resp.Providers[0].ID != 3 || resp.Providers[0].PeerName != "peer-a" {
		t.Errorf("unexpected provider peers body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5K_HandleListProviderPeers_Filtered(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	api := newProviderPeerAPI(g)
	// interface_id + country_code both bind before ORDER BY.
	mock.ExpectQuery("FROM overlay_provider_peers").
		WithArgs("9", "DE").
		WillReturnRows(sqlmock.NewRows(ws5kProviderPeerCols()))

	req := httptest.NewRequest(http.MethodGet, "/x?interface_id=9&country_code=DE", nil)
	w := httptest.NewRecorder()
	api.HandleListProviderPeers(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Total int `json:"total"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Total != 0 {
		t.Errorf("expected empty filtered result, got total=%d", resp.Total)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5K_HandleListProviderPeers_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	api := newProviderPeerAPI(g)
	mock.ExpectQuery("FROM overlay_provider_peers").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	api.HandleListProviderPeers(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

// --- ConfigAPIHandler privycs config handlers -------------------------------
//
// These read/update a JSON config file at h.configPath. A t.TempDir()-backed
// path lets the happy paths run the full read -> unmarshal -> update ->
// saveConfig (backup + atomic temp-write + rename) sequence without touching
// the real /home/privycs config. The handlers always respond 200; the
// {success:false,error} envelope signals a read/parse/save problem. OPTIONS
// short-circuits with 200 and no body. An invalid request body yields
// success:false before any file access.

func newConfigHandlerWithFile(t *testing.T, contents string) *ConfigAPIHandler {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "privycs.json")
	if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return &ConfigAPIHandler{configPath: path}
}

func ws5kDecodeConfigEnvelope(t *testing.T, w *httptest.ResponseRecorder) bool {
	t.Helper()
	var resp struct {
		Success bool `json:"success"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v (%s)", err, w.Body.String())
	}
	return resp.Success
}

func TestWS5K_HandleConfigPrivycs_Get_Happy(t *testing.T) {
	h := newConfigHandlerWithFile(t, `{"environment":"dev"}`)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/config/privycs", nil)
	w := httptest.NewRecorder()
	h.handleConfigPrivycs(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if !ws5kDecodeConfigEnvelope(t, w) {
		t.Errorf("expected success=true, body=%s", w.Body.String())
	}
}

func TestWS5K_HandleConfigPrivycs_Get_ReadError(t *testing.T) {
	// Non-existent configPath -> os.ReadFile fails -> success:false (still 200).
	h := &ConfigAPIHandler{configPath: filepath.Join(t.TempDir(), "missing.json")}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.handleConfigPrivycs(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if ws5kDecodeConfigEnvelope(t, w) {
		t.Errorf("expected success=false on read error, body=%s", w.Body.String())
	}
}

func TestWS5K_HandleConfigPrivycs_Options(t *testing.T) {
	h := &ConfigAPIHandler{configPath: filepath.Join(t.TempDir(), "ignored.json")}
	req := httptest.NewRequest(http.MethodOptions, "/x", nil)
	w := httptest.NewRecorder()
	h.handleConfigPrivycs(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("want 200 for OPTIONS, got %d", w.Code)
	}
	if w.Body.Len() != 0 {
		t.Errorf("expected empty OPTIONS body, got %q", w.Body.String())
	}
}

func TestWS5K_HandleConfigPrivycsSystem_Happy(t *testing.T) {
	h := newConfigHandlerWithFile(t, `{"environment":"dev"}`)
	body := bytes.NewBufferString(`{"environment":"prod","logging":{"level":"info"}}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/config/privycs/system", body)
	w := httptest.NewRecorder()
	h.handleConfigPrivycsSystem(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if !ws5kDecodeConfigEnvelope(t, w) {
		t.Errorf("expected success=true, body=%s", w.Body.String())
	}
}

func TestWS5K_HandleConfigPrivycsSystem_InvalidBody(t *testing.T) {
	h := newConfigHandlerWithFile(t, `{"environment":"dev"}`)
	body := bytes.NewBufferString(`not-json`)
	req := httptest.NewRequest(http.MethodPost, "/x", body)
	w := httptest.NewRecorder()
	h.handleConfigPrivycsSystem(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if ws5kDecodeConfigEnvelope(t, w) {
		t.Errorf("expected success=false on invalid body, body=%s", w.Body.String())
	}
}

func TestWS5K_HandleConfigPrivycsSystem_Options(t *testing.T) {
	h := &ConfigAPIHandler{configPath: filepath.Join(t.TempDir(), "ignored.json")}
	req := httptest.NewRequest(http.MethodOptions, "/x", nil)
	w := httptest.NewRecorder()
	h.handleConfigPrivycsSystem(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("want 200 for OPTIONS, got %d", w.Code)
	}
}

func TestWS5K_HandleConfigPrivycsNetwork_Happy(t *testing.T) {
	h := newConfigHandlerWithFile(t, `{"gateway":{"port":8090}}`)
	body := bytes.NewBufferString(`{"gateway":{"port":9090},"frontend":{"port":3000},"agent":{"x":1}}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/config/privycs/network", body)
	w := httptest.NewRecorder()
	h.handleConfigPrivycsNetwork(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if !ws5kDecodeConfigEnvelope(t, w) {
		t.Errorf("expected success=true, body=%s", w.Body.String())
	}
}

func TestWS5K_HandleConfigPrivycsNetwork_ReadError(t *testing.T) {
	// Valid body but missing config file -> read error -> success:false.
	h := &ConfigAPIHandler{configPath: filepath.Join(t.TempDir(), "missing.json")}
	body := bytes.NewBufferString(`{"gateway":{"port":9090}}`)
	req := httptest.NewRequest(http.MethodPost, "/x", body)
	w := httptest.NewRecorder()
	h.handleConfigPrivycsNetwork(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if ws5kDecodeConfigEnvelope(t, w) {
		t.Errorf("expected success=false on read error, body=%s", w.Body.String())
	}
}

func TestWS5K_HandleConfigPrivycsSecurity_Happy(t *testing.T) {
	h := newConfigHandlerWithFile(t, `{"security":{"mfa":false}}`)
	body := bytes.NewBufferString(`{"security":{"mfa":true}}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/config/privycs/security", body)
	w := httptest.NewRecorder()
	h.handleConfigPrivycsSecurity(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if !ws5kDecodeConfigEnvelope(t, w) {
		t.Errorf("expected success=true, body=%s", w.Body.String())
	}
}

func TestWS5K_HandleConfigPrivycsDatabase_Happy(t *testing.T) {
	h := newConfigHandlerWithFile(t, `{"database":{"host":"localhost"}}`)
	// A changed host is saved only after it connects.
	tested := false
	h.dbControl = &configDBControl{
		current: func() DatabaseConfig { return DatabaseConfig{Host: "localhost"} },
		test:    func(c DatabaseConfig) error { tested = c.Host == "db.internal"; return nil },
	}
	defer func() {
		if !tested {
			t.Error("new host saved without a connection test")
		}
	}()
	body := bytes.NewBufferString(`{"database":{"host":"db.internal"}}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/config/privycs/database", body)
	w := httptest.NewRecorder()
	h.handleConfigPrivycsDatabase(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if !ws5kDecodeConfigEnvelope(t, w) {
		t.Errorf("expected success=true, body=%s", w.Body.String())
	}
}

// Without a live database the connection details cannot be changed: the
// gateway would lose its database on the next start.
func TestWS5K_HandleConfigPrivycsDatabase_NoControlRefusesHostChange(t *testing.T) {
	h := newConfigHandlerWithFile(t, `{"database":{"host":"localhost"}}`)
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{"database":{"host":"db.internal"}}`))
	w := httptest.NewRecorder()
	h.handleConfigPrivycsDatabase(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestWS5K_HandleConfigPrivycsDatabase_ParseError(t *testing.T) {
	// Valid request body but a malformed config file -> json.Unmarshal fails ->
	// success:false (exercises the parse-error branch + leaves saveConfig alone).
	h := newConfigHandlerWithFile(t, `{not valid json`)
	body := bytes.NewBufferString(`{"database":{"host":"db.internal"}}`)
	req := httptest.NewRequest(http.MethodPost, "/x", body)
	w := httptest.NewRecorder()
	h.handleConfigPrivycsDatabase(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if ws5kDecodeConfigEnvelope(t, w) {
		t.Errorf("expected success=false on parse error, body=%s", w.Body.String())
	}
}

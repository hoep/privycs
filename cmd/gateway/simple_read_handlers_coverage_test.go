package main

// Coverage tests for several SIMPLE read-only HTTP handlers (GET/list endpoints
// whose body is essentially "run one SELECT, write JSON"). They are exercised
// with httptest + a sqlmock-backed Gateway, asserting the documented status
// code and response-body shape on a happy path AND an error / empty path.
//
// Query regexps are byte-faithful to the source SQL (anchored on a stable
// fragment) so a query-text change surfaces as a test failure rather than
// silently passing.

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// newReadHandlerGateway builds a Gateway whose DB access (via either
// g.dbManager.GetDB() or g.connectionPool.GetDB()) is backed by the same
// sqlmock instance, so a single mock covers handlers that reach the DB through
// either field.
func newReadHandlerGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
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

// --- HandleListDohProviders -------------------------------------------------

func TestHandleListDohProviders_Happy_ReturnsRows(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	rows := sqlmock.NewRows([]string{
		"id", "provider_name", "ip_or_cidr", "protocol", "port",
		"description", "category", "enabled", "is_builtin",
		"created_at", "updated_at",
	}).AddRow(1, "Cloudflare", "1.1.1.1", "doh", 443,
		"desc", "public", true, true, time.Now(), time.Now())
	mock.ExpectQuery("FROM doh_providers").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/domain-routing/doh-providers", nil)
	w := httptest.NewRecorder()
	g.HandleListDohProviders(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Success   bool `json:"success"`
		Count     int  `json:"count"`
		Providers []struct {
			ProviderName string `json:"provider_name"`
		} `json:"providers"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success || resp.Count != 1 || len(resp.Providers) != 1 || resp.Providers[0].ProviderName != "Cloudflare" {
		t.Errorf("unexpected body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestHandleListDohProviders_Empty_ReturnsEmptyArray(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	rows := sqlmock.NewRows([]string{
		"id", "provider_name", "ip_or_cidr", "protocol", "port",
		"description", "category", "enabled", "is_builtin",
		"created_at", "updated_at",
	}) // no rows
	mock.ExpectQuery("FROM doh_providers").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleListDohProviders(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	// providers must serialize as [] (not null) and count 0.
	if body := w.Body.String(); !contains(body, `"providers":[]`) || !contains(body, `"count":0`) {
		t.Errorf("expected empty providers array + count 0, got %s", body)
	}
}

func TestHandleListDohProviders_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM doh_providers").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleListDohProviders(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- HandleGetGlobalDNSSettings ---------------------------------------------

func TestHandleGetGlobalDNSSettings_NoRows_ReturnsDefaults(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM global_dns_settings").WillReturnError(sql.ErrNoRows)

	h := NewGlobalDNSSettingsAPIHandler(g.dbManager.GetDB, g)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/settings/dns", nil)
	w := httptest.NewRecorder()
	h.HandleGetGlobalDNSSettings(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Success  bool `json:"success"`
		Settings struct {
			DomainSuffix string `json:"domain_suffix"`
			CoreDNSPort  int    `json:"coredns_port"`
			BindMode     string `json:"bind_mode"`
		} `json:"settings"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success || resp.Settings.DomainSuffix != "privycs.internal" ||
		resp.Settings.CoreDNSPort != 5353 || resp.Settings.BindMode != "internal" {
		t.Errorf("defaults not returned on no-rows: %+v", resp)
	}
}

func TestHandleGetGlobalDNSSettings_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM global_dns_settings").WillReturnError(sql.ErrConnDone)

	h := NewGlobalDNSSettingsAPIHandler(g.dbManager.GetDB, g)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.HandleGetGlobalDNSSettings(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
	if body := w.Body.String(); !contains(body, `"success":false`) {
		t.Errorf("error body should report success:false, got %s", body)
	}
}

// --- handleGetAutoUpdateConfig ----------------------------------------------

func TestHandleGetAutoUpdateConfig_NoRows_ReturnsDefaults(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM system_config WHERE key").WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/auto-update/config", nil)
	w := httptest.NewRecorder()
	g.handleGetAutoUpdateConfig(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	// Defaults must decode into a valid AutoUpdateConfig with a clamped,
	// non-zero canary timeout.
	var cfg AutoUpdateConfig
	if err := json.Unmarshal(w.Body.Bytes(), &cfg); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if cfg.CanaryTimeoutSeconds <= 0 {
		t.Errorf("default config should have positive canary timeout, got %+v", cfg)
	}
}

func TestHandleGetAutoUpdateConfig_StoredJSON_Echoed(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	stored := `{"enabled":true,"canary_timeout_seconds":120,"stagger_seconds":45,"interval_seconds":600}`
	rows := sqlmock.NewRows([]string{"value"}).AddRow(stored)
	mock.ExpectQuery("FROM system_config WHERE key").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.handleGetAutoUpdateConfig(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	var cfg AutoUpdateConfig
	if err := json.Unmarshal(w.Body.Bytes(), &cfg); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !cfg.Enabled || cfg.CanaryTimeoutSeconds != 120 || cfg.IntervalSeconds != 600 {
		t.Errorf("stored config not echoed: %+v", cfg)
	}
}

// A non-NULL but malformed stored value is the only error path that surfaces
// as a 500 here: loadAutoUpdateConfig treats a NULL/missing/empty value (incl.
// a scan error that leaves the NullString invalid) as "use defaults", but a
// present-yet-unparseable JSON blob is a real failure.
func TestHandleGetAutoUpdateConfig_MalformedJSON_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	rows := sqlmock.NewRows([]string{"value"}).AddRow("{not valid json")
	mock.ExpectQuery("FROM system_config WHERE key").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.handleGetAutoUpdateConfig(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500 on malformed stored config, got %d", w.Code)
	}
}

// --- HandleGetLDAPConfig ----------------------------------------------------

func TestHandleGetLDAPConfig_Happy_PasswordHidden(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	cols := []string{
		"enabled", "server_url", "bind_dn", "bind_password_encrypted",
		"base_dn", "search_filter", "username_attr", "email_attr",
		"firstname_attr", "lastname_attr", "group_filter", "group_dn",
		"default_role", "admin_group_dn", "sync_interval_hours",
		"use_tls", "skip_tls_verify", "sync_running",
		"last_sync_at", "last_sync_result", "last_sync_error",
	}
	rows := sqlmock.NewRows(cols).AddRow(
		true, "ldaps://dc.example", "cn=svc", "ENCRYPTED-SECRET",
		"dc=example", "(objectClass=user)", "sAMAccountName", "mail",
		"givenName", "sn", "", "",
		"user", "", 6,
		true, false, false,
		nil, "", "",
	)
	mock.ExpectQuery("FROM ldap_configurations WHERE id = 1").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/ldap/config", nil)
	w := httptest.NewRecorder()
	g.HandleGetLDAPConfig(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Success bool `json:"success"`
		Data    struct {
			Enabled     bool   `json:"enabled"`
			ServerURL   string `json:"server_url"`
			HasPassword bool   `json:"has_password"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success || !resp.Data.Enabled || resp.Data.ServerURL != "ldaps://dc.example" || !resp.Data.HasPassword {
		t.Errorf("unexpected ldap config body: %+v", resp)
	}
	// The raw encrypted password must never appear in the response.
	if contains(w.Body.String(), "ENCRYPTED-SECRET") {
		t.Errorf("encrypted bind password leaked into response body")
	}
}

func TestHandleGetLDAPConfig_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM ldap_configurations WHERE id = 1").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleGetLDAPConfig(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

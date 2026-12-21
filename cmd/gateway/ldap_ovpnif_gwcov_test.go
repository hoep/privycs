package main

// Hermetic coverage additions for ldap_sync_api.go and
// openvpn_interfaces_api.go. Follows the established package pattern:
// httptest + sqlmock, built via a local Gateway-factory helper, no real
// DB/network/exec. New identifiers are prefixed GwCov to avoid collisions
// with the many existing *_test.go files covering these two source files.

import (
	"bytes"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// gwCovLdapOvpnGateway builds a *Gateway backed by a sqlmock *sql.DB, wired
// into both dbManager and connectionPool (ldap handlers read
// g.connectionPool.GetDB() directly; openvpn handlers read
// g.dbManager.GetDB()), plus a working agentKeyManager for the LDAP bind
// password encryption branch.
func gwCovLdapOvpnGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	pool := &ConnectionPoolManager{currentDB: db}
	return &Gateway{
		dbManager:       &DatabaseManager{connectionPool: pool},
		connectionPool:  pool,
		agentKeyManager: NewAgentKeyManager(nil, "gwcov-ldap-ovpn-master-key"),
		agents:          map[string]*AgentConnection{},
	}, mock
}

// ===========================================================================
// ldap_sync_api.go -- HandleUpdateLDAPConfig
// ===========================================================================

// A full-body update touches every "if req.X != nil" branch, including the
// bind-password encryption path. Every UpdateConfigField call's error is
// discarded by the handler (`_ = repo.UpdateConfigField(...)`), so no query
// expectations need to be registered for this to reach 200 OK.
func TestGwCovHandleUpdateLDAPConfig_FullBody_Happy(t *testing.T) {
	g, mock := gwCovLdapOvpnGateway(t)
	// One UPDATE per field sent (17); a failed one is now reported.
	for i := 0; i < 17; i++ {
		mock.ExpectExec(`UPDATE ldap_configurations SET`).WillReturnResult(sqlmock.NewResult(0, 1))
	}
	body := `{
		"enabled": true,
		"server_url": "ldaps://dc.example.com",
		"bind_dn": "cn=svc,dc=example,dc=com",
		"bind_password": "s3cr3t",
		"base_dn": "dc=example,dc=com",
		"search_filter": "(objectClass=user)",
		"username_attr": "sAMAccountName",
		"email_attr": "mail",
		"firstname_attr": "givenName",
		"lastname_attr": "sn",
		"group_filter": "(objectClass=group)",
		"group_dn": "cn=vpn,dc=example,dc=com",
		"default_role": "user",
		"admin_group_dn": "cn=admins,dc=example,dc=com",
		"sync_interval_hours": 12,
		"use_tls": true,
		"skip_tls_verify": false
	}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/ldap/config",
		bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	g.HandleUpdateLDAPConfig(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "LDAP configuration updated") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

// A minimal body (all pointer fields nil) skips every UpdateConfigField call
// entirely, exercising the "nothing set" path with the same 200 response.
func TestGwCovHandleUpdateLDAPConfig_EmptyBody_Happy(t *testing.T) {
	g, _ := gwCovLdapOvpnGateway(t)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/ldap/config",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()

	g.HandleUpdateLDAPConfig(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// ldap_sync_api.go -- HandleTestLDAPConnection
// ===========================================================================

// With no query expectations registered, loadLDAPConfig's initial SELECT
// fails immediately -- testLDAPConnection never dials any real LDAP server.
// The handler always answers 200 with success=false and the error message.
func TestGwCovHandleTestLDAPConnection_ConfigLoadFails_ReportsFailure(t *testing.T) {
	g, _ := gwCovLdapOvpnGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/ldap/test", nil)
	w := httptest.NewRecorder()

	g.HandleTestLDAPConnection(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	body := w.Body.String()
	if !strings.Contains(body, `"success":false`) {
		t.Errorf("expected success:false, got %s", body)
	}
	if !strings.Contains(body, "LDAP connection test failed") {
		t.Errorf("expected failure message, got %s", body)
	}
}

// ===========================================================================
// ldap_sync_api.go -- HandleTriggerLDAPSync
// ===========================================================================

// When a sync is already flagged running, the handler answers 409 without
// spawning the background sync goroutine (avoids exercising syncUsers()).
// A sync running in this process answers 409 without touching the database;
// the sync_running column alone (possibly left over) no longer blocks.
func TestGwCovHandleTriggerLDAPSync_AlreadyRunning_Conflict(t *testing.T) {
	g, mock := gwCovLdapOvpnGateway(t)
	ldapSyncActive.Store(true)
	t.Cleanup(func() { ldapSyncActive.Store(false) })

	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/ldap/sync", nil)
	w := httptest.NewRecorder()

	g.HandleTriggerLDAPSync(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("want 409, got %d body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "already running") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// ===========================================================================
// openvpn_interfaces_api.go -- HandleUpdateOpenVPNInterface
//
// WithTwinEngineWriter(ctx) short-circuits enforceNotManagedTwinClone to
// "allowed" deterministically (no interface_twins / autosync-settings
// queries fired), so the mocked expectation list only has to cover the
// handler's own repo.GetByID call.
// ===========================================================================

func TestGwCovHandleUpdateOpenVPNInterface_NotFound_404(t *testing.T) {
	g, mock := gwCovLdapOvpnGateway(t)
	mock.ExpectQuery(`FROM openvpn_interfaces oi`).
		WithArgs(42).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodPut, "/api/v1/openvpn/interfaces/42",
		bytes.NewBufferString(`{}`))
	req = req.WithContext(WithTwinEngineWriter(req.Context()))
	req = mux.SetURLVars(req, map[string]string{"id": "42"})
	w := httptest.NewRecorder()

	g.HandleUpdateOpenVPNInterface(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Interface not found") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestGwCovHandleUpdateOpenVPNInterface_LookupDBError_500(t *testing.T) {
	g, mock := gwCovLdapOvpnGateway(t)
	mock.ExpectQuery(`FROM openvpn_interfaces oi`).
		WithArgs(42).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodPut, "/api/v1/openvpn/interfaces/42",
		bytes.NewBufferString(`{}`))
	req = req.WithContext(WithTwinEngineWriter(req.Context()))
	req = mux.SetURLVars(req, map[string]string{"id": "42"})
	w := httptest.NewRecorder()

	g.HandleUpdateOpenVPNInterface(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Failed to retrieve interface") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// ===========================================================================
// openvpn_interfaces_api.go -- HandleDeleteOpenVPNInterface
// ===========================================================================

func TestGwCovHandleDeleteOpenVPNInterface_NotFound_404(t *testing.T) {
	g, mock := gwCovLdapOvpnGateway(t)
	mock.ExpectQuery(`FROM openvpn_interfaces oi`).
		WithArgs(7).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/openvpn/interfaces/7", nil)
	req = req.WithContext(WithTwinEngineWriter(req.Context()))
	req = mux.SetURLVars(req, map[string]string{"id": "7"})
	w := httptest.NewRecorder()

	g.HandleDeleteOpenVPNInterface(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Interface not found") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestGwCovHandleDeleteOpenVPNInterface_LookupDBError_500(t *testing.T) {
	g, mock := gwCovLdapOvpnGateway(t)
	mock.ExpectQuery(`FROM openvpn_interfaces oi`).
		WithArgs(7).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/openvpn/interfaces/7", nil)
	req = req.WithContext(WithTwinEngineWriter(req.Context()))
	req = mux.SetURLVars(req, map[string]string{"id": "7"})
	w := httptest.NewRecorder()

	g.HandleDeleteOpenVPNInterface(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Failed to retrieve interface") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// ===========================================================================
// openvpn_interfaces_api.go -- HandleGetOpenVPNInterfaces limit/offset parsing
// ===========================================================================

// Out-of-range / non-numeric limit and offset query params are silently
// ignored in favour of the defaults (100 / 0); this only reaches the
// GetAll() call, which is left to fail against the un-mocked DB (Strategy 1).
func TestGwCovHandleGetOpenVPNInterfaces_InvalidLimitOffset_IgnoredThenDBError(t *testing.T) {
	g, _ := gwCovLdapOvpnGateway(t)
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/openvpn/interfaces?limit=abc&offset=xyz", nil)
	w := httptest.NewRecorder()

	g.HandleGetOpenVPNInterfaces(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestGwCovHandleGetOpenVPNInterfaces_LimitOutOfRange_IgnoredThenDBError(t *testing.T) {
	g, _ := gwCovLdapOvpnGateway(t)
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/openvpn/interfaces?limit=5000&offset=-3", nil)
	w := httptest.NewRecorder()

	g.HandleGetOpenVPNInterfaces(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// A failed write is reported; it used to be dropped and the save said success.
func TestGwCovHandleUpdateLDAPConfig_WriteErrorIs500(t *testing.T) {
	g, mock := gwCovLdapOvpnGateway(t)
	mock.ExpectExec(`UPDATE ldap_configurations SET`).WillReturnError(errors.New("db down"))
	req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/ldap/config", bytes.NewBufferString(`{"enabled":true}`))
	w := httptest.NewRecorder()
	g.HandleUpdateLDAPConfig(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestGwCovHandleUpdateLDAPConfig_RejectsBadRoleAndInterval(t *testing.T) {
	g, _ := gwCovLdapOvpnGateway(t)
	for _, body := range []string{`{"default_role":"root"}`, `{"sync_interval_hours":-1}`} {
		req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/ldap/config", bytes.NewBufferString(body))
		w := httptest.NewRecorder()
		g.HandleUpdateLDAPConfig(w, req)
		if w.Code != http.StatusBadRequest {
			t.Errorf("%s: want 400, got %d", body, w.Code)
		}
	}
}

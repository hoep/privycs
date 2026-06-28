package main

// Coverage tests for CRUD/config HTTP handlers in the DNS, notification,
// SMTP, and CrowdSec-settings areas. These exercise the self-contained
// auth-rejection, validation, and no-DB error branches with httptest +
// sqlmock; they never touch a real database or network.
//
// Distinct filename / func names from the IPSec/OpenVPN coverage file added
// concurrently by another worker, and from the existing
// notification_channel_api_validation_test.go.

import (
	"bytes"
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// newDNSSettingsConnPool returns a *ConnectionPoolManager backed by a fresh
// sqlmock database (no registered expectations) so handlers that read via
// g.connectionPool.GetDB() get a non-nil *sql.DB whose first query errors,
// driving the documented 500 path without a real database.
func newDNSSettingsConnPool(t *testing.T) *ConnectionPoolManager {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &ConnectionPoolManager{currentDB: db}
}

// dnsSettingsAuthedReq returns a request whose context carries *JWTClaims under
// the bare "user_claims" key, exactly how GetUserClaims (auth_middleware.go)
// reads the authenticated user. With no body, body may be nil.
func dnsSettingsAuthedReq(method, target string, body []byte, userID, role string) *http.Request {
	var r *http.Request
	if body != nil {
		r = httptest.NewRequest(method, target, bytes.NewReader(body))
	} else {
		r = httptest.NewRequest(method, target, nil)
	}
	claims := &JWTClaims{UserID: userID, Email: "u@example.com", Role: role}
	ctx := context.WithValue(r.Context(), ctxKeyUserClaims, claims) //nolint:staticcheck // mirrors production context key
	return r.WithContext(ctx)
}

// ----------------------------------------------------------------------------
// email_api.go -- SMTP configuration handlers (admin-auth rejection path).
// No Authorization header / cookie -> validateJWTFromRequest errors -> 401.
// This exercises the auth gate that fronts every SMTP CRUD handler without
// needing a signed JWT.
// ----------------------------------------------------------------------------

func TestSMTPHandlers_NoAuth_401(t *testing.T) {
	t.Parallel()
	g := &Gateway{}

	cases := []struct {
		name    string
		method  string
		handler func(http.ResponseWriter, *http.Request)
	}{
		{"list", http.MethodGet, g.GetSMTPConfigurationsHandler},
		{"get", http.MethodGet, g.GetSMTPConfigurationHandler},
		{"create", http.MethodPost, g.CreateSMTPConfigurationHandler},
		{"update", http.MethodPut, g.UpdateSMTPConfigurationHandler},
		{"delete", http.MethodDelete, g.DeleteSMTPConfigurationHandler},
		{"test", http.MethodPost, g.TestSMTPConfigurationHandler},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequest(tc.method, "/api/v1/smtp", nil)
			req = mux.SetURLVars(req, map[string]string{"id": "cfg-1"})
			w := httptest.NewRecorder()
			tc.handler(w, req)
			if w.Code != http.StatusUnauthorized {
				t.Errorf("%s: want 401, got %d (body=%s)", tc.name, w.Code, w.Body.String())
			}
		})
	}
}

// ----------------------------------------------------------------------------
// notification_channel_api.go -- per-user channel config handlers.
// (Save/Test 401 + bad-JSON branches live in
// notification_channel_api_validation_test.go; here we add the GET handlers,
// the DB-error 500 branches, and the service-unavailable 503 branches.)
// ----------------------------------------------------------------------------

func TestHandleGetTelegramConfig_NoClaims_401(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/notifications/telegram", nil)
	w := httptest.NewRecorder()
	g.HandleGetTelegramConfig(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", w.Code)
	}
}

func TestHandleGetTelegramConfig_DBError_500(t *testing.T) {
	t.Parallel()
	g := &Gateway{connectionPool: newDNSSettingsConnPool(t)}
	// No sqlmock expectation registered -> the GetTelegramConfigRow query
	// fails (not sql.ErrNoRows) -> handler returns 500.
	req := dnsSettingsAuthedReq(http.MethodGet, "/api/v1/notifications/telegram", nil, "user-1", "user")
	w := httptest.NewRecorder()
	g.HandleGetTelegramConfig(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestHandleGetWebhookConfig_NoClaims_401(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/notifications/webhook", nil)
	w := httptest.NewRecorder()
	g.HandleGetWebhookConfig(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", w.Code)
	}
}

func TestHandleGetWebhookConfig_DBError_500(t *testing.T) {
	t.Parallel()
	g := &Gateway{connectionPool: newDNSSettingsConnPool(t)}
	req := dnsSettingsAuthedReq(http.MethodGet, "/api/v1/notifications/webhook", nil, "user-1", "user")
	w := httptest.NewRecorder()
	g.HandleGetWebhookConfig(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestHandleSaveWebhookConfig_DBError_500(t *testing.T) {
	t.Parallel()
	g := &Gateway{connectionPool: newDNSSettingsConnPool(t)}
	req := dnsSettingsAuthedReq(http.MethodPost, "/api/v1/notifications/webhook",
		[]byte(`{"enabled":true,"url":"https://example.com/hook"}`), "user-1", "user")
	w := httptest.NewRecorder()
	g.HandleSaveWebhookConfig(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestHandleValidateTelegramBot_NoService_503(t *testing.T) {
	t.Parallel()
	// telegramService left nil -> 503 "Telegram service not available".
	g := &Gateway{notificationDispatcher: &NotificationDispatcher{}}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/notifications/telegram/validate",
		bytes.NewBufferString(`{"bot_token":"123:abc"}`))
	w := httptest.NewRecorder()
	g.HandleValidateTelegramBot(w, req)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("want 503, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestHandleTestWebhook_NoClaims_401(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/notifications/webhook/test", nil)
	w := httptest.NewRecorder()
	g.HandleTestWebhook(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", w.Code)
	}
}

func TestHandleTestWebhook_NoService_503(t *testing.T) {
	t.Parallel()
	// webhookService nil -> 503 "Webhook service not available".
	g := &Gateway{notificationDispatcher: &NotificationDispatcher{}}
	req := dnsSettingsAuthedReq(http.MethodPost, "/api/v1/notifications/webhook/test", nil, "user-1", "user")
	w := httptest.NewRecorder()
	g.HandleTestWebhook(w, req)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("want 503, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestHandleTestNotification_NoClaims_401(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/notifications/test", nil)
	w := httptest.NewRecorder()
	g.HandleTestNotification(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", w.Code)
	}
}

// When an email is supplied but the dispatcher has no DB, the handler reports
// 503 "Database unavailable" before any user lookup.
func TestHandleTestNotification_DBUnavailable_503(t *testing.T) {
	t.Parallel()
	g := &Gateway{notificationDispatcher: &NotificationDispatcher{
		getDB: func() *sql.DB { return nil },
	}}
	req := dnsSettingsAuthedReq(http.MethodPost, "/api/v1/notifications/test",
		[]byte(`{"email":"other@example.com"}`), "user-1", "user")
	w := httptest.NewRecorder()
	g.HandleTestNotification(w, req)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("want 503, got %d (body=%s)", w.Code, w.Body.String())
	}
}

// ----------------------------------------------------------------------------
// dns_sync_api.go -- per-agent custom-DNS sync source CRUD.
// ----------------------------------------------------------------------------

func TestHandleListDNSSyncSources_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agentId": ""})
	w := httptest.NewRecorder()
	g.HandleListDNSSyncSources(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestHandleListDNSSyncSources_DBError_500(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1"})
	w := httptest.NewRecorder()
	g.HandleListDNSSyncSources(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestHandleListSyncedDNSRecords_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agentId": ""})
	w := httptest.NewRecorder()
	g.HandleListSyncedDNSRecords(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestHandleListSyncedDNSRecords_DBError_500(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1"})
	w := httptest.NewRecorder()
	g.HandleListSyncedDNSRecords(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestHandleCreateDNSSyncSource_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"agentId": ""})
	w := httptest.NewRecorder()
	g.HandleCreateDNSSyncSource(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestHandleCreateDNSSyncSource_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1"})
	w := httptest.NewRecorder()
	g.HandleCreateDNSSyncSource(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: the source-type allow-list is the gate between admin input
// and the credentialed AdGuard/Pi-hole pull worker.
func TestHandleCreateDNSSyncSource_BadType_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{"type":"rogue","url":"http://x"}`))
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1"})
	w := httptest.NewRecorder()
	g.HandleCreateDNSSyncSource(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "adguard") || !strings.Contains(w.Body.String(), "pihole") {
		t.Errorf("error wording must list the allowed types: %s", w.Body.String())
	}
}

func TestHandleCreateDNSSyncSource_MissingURL_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{"type":"adguard","url":""}`))
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1"})
	w := httptest.NewRecorder()
	g.HandleCreateDNSSyncSource(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestHandleUpdateDNSSyncSource_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1", "id": "not-an-int"})
	w := httptest.NewRecorder()
	g.HandleUpdateDNSSyncSource(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestHandleUpdateDNSSyncSource_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1", "id": "5"})
	w := httptest.NewRecorder()
	g.HandleUpdateDNSSyncSource(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestHandleUpdateDNSSyncSource_BadType_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(`{"type":"rogue","url":"http://x"}`))
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1", "id": "5"})
	w := httptest.NewRecorder()
	g.HandleUpdateDNSSyncSource(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestHandleDeleteDNSSyncSource_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1", "id": "not-an-int"})
	w := httptest.NewRecorder()
	g.HandleDeleteDNSSyncSource(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestHandleDeleteDNSSyncSource_DBError_500(t *testing.T) {
	t.Parallel()
	// Valid ID + sqlmock with no expectation -> GetSource query fails (not the
	// sentinel "not found" string) -> 500.
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1", "id": "5"})
	w := httptest.NewRecorder()
	g.HandleDeleteDNSSyncSource(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestHandleSyncDNSSourceNow_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1", "id": "not-an-int"})
	w := httptest.NewRecorder()
	g.HandleSyncDNSSourceNow(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestHandleSyncDNSSourceNow_DBError_500(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1", "id": "5"})
	w := httptest.NewRecorder()
	g.HandleSyncDNSSourceNow(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

// ----------------------------------------------------------------------------
// crowdsec_settings_api.go -- WebSocket-relay update handlers.
// With an empty agents map the agent is "not connected" -> 503.
// ----------------------------------------------------------------------------

func TestHandleCrowdSecCheckUpdate_AgentNotConnected_503(t *testing.T) {
	t.Parallel()
	g := &Gateway{agents: map[string]*AgentConnection{}}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.handleCrowdSecCheckUpdate(w, req)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("want 503, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "not connected") {
		t.Errorf("body must explain the agent is not connected: %s", w.Body.String())
	}
}

func TestHandleCrowdSecPerformUpdate_AgentNotConnected_503(t *testing.T) {
	t.Parallel()
	g := &Gateway{agents: map[string]*AgentConnection{}}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.handleCrowdSecPerformUpdate(w, req)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("want 503, got %d (body=%s)", w.Code, w.Body.String())
	}
}

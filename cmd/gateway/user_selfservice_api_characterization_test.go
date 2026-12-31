package main

// Characterization (behavior-pinning) tests for user_selfservice_api.go.
//
// These tests are READ-ONLY: they pin the CURRENT observable behavior
// (HTTP status code + a few key body facts) of every self-service handler
// across every reachable branch. They intentionally do NOT assert that the
// behavior is "correct" -- any suspected bug is pinned as-is and flagged in
// the accompanying report so a future fix is detected as a deliberate change.

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"golang.org/x/crypto/bcrypt"
)

// newSelfServiceTestGateway builds a minimal *Gateway backed by go-sqlmock.
// Both g.connectionPool.GetDB() (used inline by the handlers) and the
// authManager's AuthService (used for GetUserByID / VerifyPassword /
// HashPassword) read from the SAME mocked *sql.DB, so a single sqlmock
// instance drives every query.
func newSelfServiceTestGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	g := &Gateway{
		connectionPool: &ConnectionPoolManager{currentDB: db},
		// The device config shares the admin client-config builder, which
		// reads through dbManager.
		dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
		agents:    map[string]*AgentConnection{},
	}
	// Wire the real AuthManager to the same mocked DB so GetUserByID etc. work.
	g.authManager = NewAuthManager(func() *sql.DB { return g.connectionPool.GetDB() })
	// agentKeyManager intentionally left nil -- HandleSelfDeviceConfig guards
	// on `g.agentKeyManager != nil`, so the reachable nil branch yields the
	// "no private key stored" 404 without needing real key material.
	return g, mock
}

// authedReq returns an *http.Request whose context carries *JWTClaims under
// the "user_claims" key -- exactly how GetUserClaims (auth_middleware.go)
// reads the authenticated user.
func authedReq(method, target string, body []byte, userID string) *http.Request {
	var r *http.Request
	if body != nil {
		r = httptest.NewRequest(method, target, bytes.NewReader(body))
	} else {
		r = httptest.NewRequest(method, target, nil)
	}
	claims := &JWTClaims{UserID: userID, Email: "u@example.com", Role: "user"}
	ctx := context.WithValue(r.Context(), ctxKeyUserClaims, claims) //nolint:staticcheck
	return r.WithContext(ctx)
}

// userByIDCols mirrors the 19 columns scanned by AuthService.GetUserByID
// (auth_database.go) in exact order.
var userByIDCols = []string{
	"id", "email", "password_hash", "role", "first_name", "last_name",
	"avatar", "is_active", "mfa_enabled", "totp_enabled", "passkey_enabled",
	"last_login_at", "failed_attempts", "locked_until", "password_changed_at",
	"created_at", "updated_at", "ldap_source", "ldap_dn",
}

func userByIDRow(id, email, passwordHash string) *sqlmock.Rows {
	now := time.Now()
	return sqlmock.NewRows(userByIDCols).AddRow(
		id, email, passwordHash, "user", "First", "Last",
		"", true, false, false, false,
		nil, 0, nil, nil,
		now, now, false, "",
	)
}

func decodeBody(t *testing.T, w *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var m map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
		t.Fatalf("response body not JSON: %v -- body=%q", err, w.Body.String())
	}
	return m
}

// ===========================================================================
// HandleSelfProfile
// ===========================================================================

func TestSelfService_Profile_NoAuth_401(t *testing.T) {
	g, _ := newSelfServiceTestGateway(t)
	w := httptest.NewRecorder()
	g.HandleSelfProfile(w, httptest.NewRequest(http.MethodGet, "/api/v1/self/profile", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", w.Code)
	}
	if decodeBody(t, w)["success"] != false {
		t.Fatalf("want success=false, got %v", w.Body.String())
	}
}

func TestSelfService_Profile_UserNotFound_404(t *testing.T) {
	g, mock := newSelfServiceTestGateway(t)
	mock.ExpectQuery("FROM users").WithArgs("u1").WillReturnError(sql.ErrNoRows)
	w := httptest.NewRecorder()
	g.HandleSelfProfile(w, authedReq(http.MethodGet, "/api/v1/self/profile", nil, "u1"))
	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d", w.Code)
	}
}

func TestSelfService_Profile_Happy_200(t *testing.T) {
	g, mock := newSelfServiceTestGateway(t)
	mock.ExpectQuery("FROM users").
		WithArgs("u1").
		WillReturnRows(userByIDRow("u1", "u@example.com", ""))
	w := httptest.NewRecorder()
	g.HandleSelfProfile(w, authedReq(http.MethodGet, "/api/v1/self/profile", nil, "u1"))
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d -- body=%s", w.Code, w.Body.String())
	}
	body := decodeBody(t, w)
	if body["success"] != true {
		t.Fatalf("want success=true, got %v", body["success"])
	}
	prof, ok := body["profile"].(map[string]interface{})
	if !ok || prof["email"] != "u@example.com" {
		t.Fatalf("unexpected profile: %v", body["profile"])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// ===========================================================================
// HandleSelfUpdateProfile
// ===========================================================================

func TestSelfService_UpdateProfile_NoAuth_401(t *testing.T) {
	g, _ := newSelfServiceTestGateway(t)
	w := httptest.NewRecorder()
	g.HandleSelfUpdateProfile(w, httptest.NewRequest(http.MethodPut, "/api/v1/self/profile", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", w.Code)
	}
}

func TestSelfService_UpdateProfile_BadJSON_400(t *testing.T) {
	g, _ := newSelfServiceTestGateway(t)
	w := httptest.NewRecorder()
	g.HandleSelfUpdateProfile(w, authedReq(http.MethodPut, "/api/v1/self/profile", []byte("{not-json"), "u1"))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestSelfService_UpdateProfile_DBError_500(t *testing.T) {
	g, mock := newSelfServiceTestGateway(t)
	mock.ExpectQuery("FROM users u").WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"email", "external", "password_hash"}).AddRow("u@example.com", false, ownerTestHash(t)))
	mock.ExpectExec("UPDATE users").WillReturnError(sql.ErrConnDone)
	w := httptest.NewRecorder()
	body, _ := json.Marshal(map[string]string{"first_name": "New"})
	g.HandleSelfUpdateProfile(w, authedReq(http.MethodPut, "/api/v1/self/profile", body, "u1"))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
}

func TestSelfService_UpdateProfile_Happy_200(t *testing.T) {
	g, mock := newSelfServiceTestGateway(t)
	mock.ExpectQuery("FROM users u").WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"email", "external", "password_hash"}).AddRow("u@example.com", false, ownerTestHash(t)))
	mock.ExpectExec("UPDATE users").
		WithArgs("New", "Name", "new@example.com", "u1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	w := httptest.NewRecorder()
	body, _ := json.Marshal(map[string]string{
		"first_name": "New", "last_name": "Name", "email": "new@example.com", "current_password": "right",
	})
	g.HandleSelfUpdateProfile(w, authedReq(http.MethodPut, "/api/v1/self/profile", body, "u1"))
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d -- body=%s", w.Code, w.Body.String())
	}
	if decodeBody(t, w)["success"] != true {
		t.Fatalf("want success=true")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// ===========================================================================
// HandleSelfChangePassword
// ===========================================================================

func TestSelfService_ChangePassword_NoAuth_401(t *testing.T) {
	g, _ := newSelfServiceTestGateway(t)
	w := httptest.NewRecorder()
	g.HandleSelfChangePassword(w, httptest.NewRequest(http.MethodPost, "/api/v1/self/password", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", w.Code)
	}
}

func TestSelfService_ChangePassword_BadJSON_400(t *testing.T) {
	g, _ := newSelfServiceTestGateway(t)
	w := httptest.NewRecorder()
	g.HandleSelfChangePassword(w, authedReq(http.MethodPost, "/api/v1/self/password", []byte("{bad"), "u1"))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestSelfService_ChangePassword_MissingFields_400(t *testing.T) {
	g, _ := newSelfServiceTestGateway(t)
	w := httptest.NewRecorder()
	body, _ := json.Marshal(map[string]string{"current_password": "", "new_password": ""})
	g.HandleSelfChangePassword(w, authedReq(http.MethodPost, "/api/v1/self/password", body, "u1"))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestSelfService_ChangePassword_TooShort_400(t *testing.T) {
	g, _ := newSelfServiceTestGateway(t)
	w := httptest.NewRecorder()
	body, _ := json.Marshal(map[string]string{"current_password": "oldpw", "new_password": "short"})
	g.HandleSelfChangePassword(w, authedReq(http.MethodPost, "/api/v1/self/password", body, "u1"))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestSelfService_ChangePassword_UserNotFound_404(t *testing.T) {
	g, mock := newSelfServiceTestGateway(t)
	mock.ExpectQuery("FROM users").WithArgs("u1").WillReturnError(sql.ErrNoRows)
	w := httptest.NewRecorder()
	body, _ := json.Marshal(map[string]string{"current_password": "oldpw", "new_password": "Correct-Horse-42x"})
	g.HandleSelfChangePassword(w, authedReq(http.MethodPost, "/api/v1/self/password", body, "u1"))
	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d", w.Code)
	}
}

func TestSelfService_ChangePassword_WrongCurrent_400(t *testing.T) {
	g, mock := newSelfServiceTestGateway(t)
	hash, _ := bcrypt.GenerateFromPassword([]byte("the-real-old-password"), bcrypt.MinCost)
	mock.ExpectQuery("FROM users").
		WithArgs("u1").
		WillReturnRows(userByIDRow("u1", "u@example.com", string(hash)))
	w := httptest.NewRecorder()
	body, _ := json.Marshal(map[string]string{"current_password": "wrong-old-pw", "new_password": "Correct-Horse-42x"})
	g.HandleSelfChangePassword(w, authedReq(http.MethodPost, "/api/v1/self/password", body, "u1"))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d -- body=%s", w.Code, w.Body.String())
	}
}

func TestSelfService_ChangePassword_Happy_200(t *testing.T) {
	g, mock := newSelfServiceTestGateway(t)
	current := "the-real-old-password"
	hash, _ := bcrypt.GenerateFromPassword([]byte(current), bcrypt.MinCost)
	mock.ExpectQuery("FROM users").
		WithArgs("u1").
		WillReturnRows(userByIDRow("u1", "u@example.com", string(hash)))
	// New password hash is non-deterministic (bcrypt) -- match only the
	// final argument (user id) via AnyArg for the generated hash.
	mock.ExpectExec("UPDATE users").
		WithArgs(sqlmock.AnyArg(), "u1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("UPDATE user_sessions").WithArgs("u1", "").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("INSERT INTO auth_audit_log").WillReturnResult(sqlmock.NewResult(0, 1))
	w := httptest.NewRecorder()
	body, _ := json.Marshal(map[string]string{"current_password": current, "new_password": "Correct-Horse-42x"})
	g.HandleSelfChangePassword(w, authedReq(http.MethodPost, "/api/v1/self/password", body, "u1"))
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d -- body=%s", w.Code, w.Body.String())
	}
	if decodeBody(t, w)["success"] != true {
		t.Fatalf("want success=true")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// ===========================================================================
// HandleSelfDevices
// ===========================================================================

func TestSelfService_Devices_NoAuth_401(t *testing.T) {
	g, _ := newSelfServiceTestGateway(t)
	w := httptest.NewRecorder()
	g.HandleSelfDevices(w, httptest.NewRequest(http.MethodGet, "/api/v1/self/devices", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", w.Code)
	}
}

func TestSelfService_Devices_Happy_200(t *testing.T) {
	g, mock := newSelfServiceTestGateway(t)
	cols := []string{"id", "name", "type", "obf", "public_key", "address", "is_connected", "last_seen", "interface_name", "agent_id", "has_config"}
	mock.ExpectQuery("FROM wireguard_peers").WithArgs("u1").
		WillReturnRows(sqlmock.NewRows(cols).
			AddRow(1, "laptop", "wireguard", true, "PUBKEY", "10.0.0.2/32", true, nil, "wg0", "agent-1", true).
			AddRow(4, "tablet", "openvpn", false, "", "10.8.0.4", false, time.Now(), "tun0", "agent-1", true).
			AddRow(7, "phone", "ipsec", false, "", "", false, nil, "ipsec0", "agent-1", true))
	w := httptest.NewRecorder()
	g.HandleSelfDevices(w, authedReq(http.MethodGet, "/api/v1/self/devices", nil, "u1"))
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d -- body=%s", w.Code, w.Body.String())
	}
	devs, ok := decodeBody(t, w)["devices"].([]interface{})
	if !ok || len(devs) != 3 {
		t.Fatalf("want 3 devices, got %v", devs)
	}
	if devs[0].(map[string]interface{})["obfuscation_enabled"] != true {
		t.Errorf("AmneziaWG device not marked: %v", devs[0])
	}
}

func TestSelfService_Devices_QueryError_500(t *testing.T) {
	g, mock := newSelfServiceTestGateway(t)
	mock.ExpectQuery("FROM wireguard_peers").WithArgs("u1").WillReturnError(sql.ErrConnDone)
	w := httptest.NewRecorder()
	g.HandleSelfDevices(w, authedReq(http.MethodGet, "/api/v1/self/devices", nil, "u1"))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("an unreadable list must not look like an empty one: got %d", w.Code)
	}
}

// ===========================================================================
// HandleSelfDeleteDevice
// ===========================================================================

// withVars attaches gorilla/mux route vars to a request (handlers read mux.Vars).
func withVars(r *http.Request, vars map[string]string) *http.Request {
	return mux.SetURLVars(r, vars)
}

func TestSelfService_DeleteDevice_NoAuth_401(t *testing.T) {
	g, _ := newSelfServiceTestGateway(t)
	w := httptest.NewRecorder()
	r := withVars(httptest.NewRequest(http.MethodDelete, "/api/v1/self/devices/1", nil), map[string]string{"id": "1"})
	g.HandleSelfDeleteDevice(w, r)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", w.Code)
	}
}

func TestSelfService_DeleteDevice_BadID_400(t *testing.T) {
	g, _ := newSelfServiceTestGateway(t)
	w := httptest.NewRecorder()
	r := withVars(authedReq(http.MethodDelete, "/api/v1/self/devices/abc", nil, "u1"), map[string]string{"id": "abc"})
	g.HandleSelfDeleteDevice(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestSelfService_DeleteDevice_MissingType_400(t *testing.T) {
	g, _ := newSelfServiceTestGateway(t)
	w := httptest.NewRecorder()
	r := withVars(authedReq(http.MethodDelete, "/api/v1/self/devices/1", nil, "u1"), map[string]string{"id": "1"})
	g.HandleSelfDeleteDevice(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 (type required), got %d", w.Code)
	}
}

func TestSelfService_DeleteDevice_NotOwned_404(t *testing.T) {
	for kind, table := range map[string]string{"wireguard": "wireguard_peers", "openvpn": "openvpn_clients", "ipsec": "ipsec_connections"} {
		g, mock := newSelfServiceTestGateway(t)
		mock.ExpectQuery("FROM " + table).WithArgs(1).WillReturnRows(sqlmock.NewRows([]string{"user_id"}).AddRow("someone-else"))
		w := httptest.NewRecorder()
		g.HandleSelfDeleteDevice(w, withVars(authedReq(http.MethodDelete, "/api/v1/self/devices/1?type="+kind, nil, "u1"), map[string]string{"id": "1"}))
		if w.Code != http.StatusNotFound {
			t.Errorf("%s: want 404, got %d", kind, w.Code)
		}
	}
}

func TestSelfService_DeleteDevice_WireGuard_DBError_500(t *testing.T) {
	g, mock := newSelfServiceTestGateway(t)
	mock.ExpectQuery("FROM wireguard_peers").WithArgs(1).WillReturnError(sql.ErrConnDone)
	w := httptest.NewRecorder()
	r := withVars(authedReq(http.MethodDelete, "/api/v1/self/devices/1?type=wireguard", nil, "u1"), map[string]string{"id": "1"})
	g.HandleSelfDeleteDevice(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
}

func TestSelfService_DeleteDevice_WireGuard_SiteOffline_NotDeleted(t *testing.T) {
	g, mock := newSelfServiceTestGateway(t)
	mock.MatchExpectationsInOrder(false)
	mock.ExpectQuery("SELECT COALESCE.user_id, ''. FROM wireguard_peers").WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"user_id"}).AddRow("u1"))
	w := httptest.NewRecorder()
	r := withVars(authedReq(http.MethodDelete, "/api/v1/self/devices/1?type=wireguard", nil, "u1"), map[string]string{"id": "1"})
	g.HandleSelfDeleteDevice(w, r)
	if w.Code != http.StatusBadGateway {
		t.Fatalf("a device still set up on its site must not be reported as removed: got %d -- %s", w.Code, w.Body.String())
	}
}

func TestSelfService_DeleteDevice_IPSec_Happy_200(t *testing.T) {
	g, mock := newSelfServiceTestGateway(t)
	mock.ExpectQuery("SELECT COALESCE.user_id, ''. FROM ipsec_connections").WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"user_id"}).AddRow("u1"))
	mock.ExpectQuery("interface_id.*FROM ipsec_connections").WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"interface_id"}).AddRow(3))
	mock.ExpectQuery("interface_twins").WillReturnRows(sqlmock.NewRows([]string{"one"}))
	mock.ExpectQuery("FROM ipsec_connections c").WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"interface_id", "interface_name", "agent_id", "role", "name", "remote_id",
			"connected", "vip", "vip6", "cert_id", "cn", "expired"}).
			AddRow(3, "ipsec0", "agent-offline", "", "phone", "phone@vpn", false, "", "", 0, "", false))
	mock.ExpectExec("DELETE FROM ipsec_eap_users").WithArgs(5).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("DELETE FROM ipsec_connections").WithArgs(5).
		WillReturnResult(sqlmock.NewResult(0, 1))
	w := httptest.NewRecorder()
	r := withVars(authedReq(http.MethodDelete, "/api/v1/self/devices/5?type=ipsec", nil, "u1"), map[string]string{"id": "5"})
	g.HandleSelfDeleteDevice(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d -- body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// ===========================================================================
// HandleSelfSessions
// ===========================================================================

func TestSelfService_Sessions_NoAuth_401(t *testing.T) {
	g, _ := newSelfServiceTestGateway(t)
	w := httptest.NewRecorder()
	g.HandleSelfSessions(w, httptest.NewRequest(http.MethodGet, "/api/v1/self/sessions", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", w.Code)
	}
}

func TestSelfService_Sessions_DBError_500(t *testing.T) {
	g, mock := newSelfServiceTestGateway(t)
	mock.ExpectQuery("FROM user_sessions").WithArgs("u1", "").WillReturnError(sql.ErrConnDone)
	w := httptest.NewRecorder()
	g.HandleSelfSessions(w, authedReq(http.MethodGet, "/api/v1/self/sessions", nil, "u1"))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
}

func TestSelfService_Sessions_Happy_200(t *testing.T) {
	g, mock := newSelfServiceTestGateway(t)
	cols := []string{"id", "ip_address", "user_agent", "created_at", "last_activity", "current"}
	mock.ExpectQuery("FROM user_sessions").
		WithArgs("u1", "").
		WillReturnRows(sqlmock.NewRows(cols).AddRow("sess-1", "1.2.3.4", "curl", nil, nil, true))
	w := httptest.NewRecorder()
	g.HandleSelfSessions(w, authedReq(http.MethodGet, "/api/v1/self/sessions", nil, "u1"))
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d -- body=%s", w.Code, w.Body.String())
	}
	body := decodeBody(t, w)
	sess, ok := body["sessions"].([]interface{})
	if !ok || len(sess) != 1 {
		t.Fatalf("want 1 session, got %v", body["sessions"])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// ===========================================================================
// HandleSelfRevokeSession
// ===========================================================================

func TestSelfService_RevokeSession_NoAuth_401(t *testing.T) {
	g, _ := newSelfServiceTestGateway(t)
	w := httptest.NewRecorder()
	r := withVars(httptest.NewRequest(http.MethodDelete, "/api/v1/self/sessions/sess-1", nil), map[string]string{"id": "sess-1"})
	g.HandleSelfRevokeSession(w, r)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", w.Code)
	}
}

func TestSelfService_RevokeSession_DBError_500(t *testing.T) {
	g, mock := newSelfServiceTestGateway(t)
	mock.ExpectExec("UPDATE user_sessions").
		WithArgs("sess-1", "u1").
		WillReturnError(sql.ErrConnDone)
	w := httptest.NewRecorder()
	r := withVars(authedReq(http.MethodDelete, "/api/v1/self/sessions/sess-1", nil, "u1"), map[string]string{"id": "sess-1"})
	g.HandleSelfRevokeSession(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
}

func TestSelfService_RevokeSession_NotFound_404(t *testing.T) {
	g, mock := newSelfServiceTestGateway(t)
	mock.ExpectExec("UPDATE user_sessions").
		WithArgs("sess-1", "u1").
		WillReturnResult(sqlmock.NewResult(0, 0))
	w := httptest.NewRecorder()
	r := withVars(authedReq(http.MethodDelete, "/api/v1/self/sessions/sess-1", nil, "u1"), map[string]string{"id": "sess-1"})
	g.HandleSelfRevokeSession(w, r)
	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d", w.Code)
	}
}

func TestSelfService_RevokeSession_Happy_200(t *testing.T) {
	g, mock := newSelfServiceTestGateway(t)
	mock.ExpectExec("UPDATE user_sessions").
		WithArgs("sess-1", "u1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	w := httptest.NewRecorder()
	r := withVars(authedReq(http.MethodDelete, "/api/v1/self/sessions/sess-1", nil, "u1"), map[string]string{"id": "sess-1"})
	g.HandleSelfRevokeSession(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d -- body=%s", w.Code, w.Body.String())
	}
	if decodeBody(t, w)["success"] != true {
		t.Fatalf("want success=true")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// ===========================================================================
// HandleSelfDeviceConfig
// ===========================================================================

// deviceConfigCols mirrors the 11 columns scanned by the main config query
// in HandleSelfDeviceConfig (note: allowed_ips is selected/scanned twice).
var deviceConfigCols = []string{
	"peer_name", "private_key_encrypted", "preshared_key_encrypted",
	"allowed_ips", "allowed_ips_2",
	"interface_name", "agent_id", "dns", "listen_port", "address",
	"agent_hostname",
}

func TestSelfService_DeviceConfig_NoAuth_401(t *testing.T) {
	g, _ := newSelfServiceTestGateway(t)
	w := httptest.NewRecorder()
	r := withVars(httptest.NewRequest(http.MethodGet, "/api/v1/self/devices/1/config", nil), map[string]string{"id": "1"})
	g.HandleSelfDeviceConfig(w, r)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", w.Code)
	}
}

func TestSelfService_DeviceConfig_BadID_400(t *testing.T) {
	g, _ := newSelfServiceTestGateway(t)
	w := httptest.NewRecorder()
	r := withVars(authedReq(http.MethodGet, "/api/v1/self/devices/x/config", nil, "u1"), map[string]string{"id": "x"})
	g.HandleSelfDeviceConfig(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestSelfService_DeviceConfig_NotFound_404(t *testing.T) {
	g, mock := newSelfServiceTestGateway(t)
	mock.ExpectQuery("FROM wireguard_peers").
		WithArgs(1, "u1").
		WillReturnError(sql.ErrNoRows)
	w := httptest.NewRecorder()
	r := withVars(authedReq(http.MethodGet, "/api/v1/self/devices/1/config", nil, "u1"), map[string]string{"id": "1"})
	g.HandleSelfDeviceConfig(w, r)
	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d", w.Code)
	}
}

func TestSelfService_DeviceConfig_DBError_500(t *testing.T) {
	g, mock := newSelfServiceTestGateway(t)
	mock.ExpectQuery("FROM wireguard_peers").
		WithArgs(1, "u1").
		WillReturnError(sql.ErrConnDone)
	w := httptest.NewRecorder()
	r := withVars(authedReq(http.MethodGet, "/api/v1/self/devices/1/config", nil, "u1"), map[string]string{"id": "1"})
	g.HandleSelfDeviceConfig(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
}

// PINNED BEHAVIOR: with a row found but NO stored private key (and a nil
// agentKeyManager), the handler returns 404 "Config not available (no private
// key stored)" -- i.e. an empty private_key_encrypted column is reported as
// "device not configured", not an error.
func TestSelfService_DeviceConfig_NoPrivateKey_404(t *testing.T) {
	g, mock := newSelfServiceTestGateway(t)
	row := sqlmock.NewRows(deviceConfigCols).AddRow(
		"laptop", nil, nil,
		"10.0.0.2/32", "10.0.0.2/32",
		"wg0", "agent-1", nil, nil, nil,
		nil,
	)
	mock.ExpectQuery("FROM wireguard_peers").
		WithArgs(1, "u1").
		WillReturnRows(row)
	w := httptest.NewRecorder()
	r := withVars(authedReq(http.MethodGet, "/api/v1/self/devices/1/config", nil, "u1"), map[string]string{"id": "1"})
	g.HandleSelfDeviceConfig(w, r)
	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404 (no private key stored), got %d -- body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

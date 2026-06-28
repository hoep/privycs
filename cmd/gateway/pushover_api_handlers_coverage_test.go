package main

// Coverage tests for the previously-untested Pushover notification HTTP
// handlers in pushover_api_handlers.go.
//
// All handlers are driven via httptest + sqlmock; no real database, network,
// external Pushover API, or live agent is touched. Only branches that return
// before any external HTTP call (Pushover validate/send) are exercised:
//   - 401 unauthenticated (missing user_claims) for every handler
//   - 400 invalid JSON body for the decode handlers
//   - 200 pure responses (sounds) and DB-default / DB-error responses
//   - 500 DB error via an unexpected query on the mock
//
// Helper/test names use the `pov` prefix to stay distinct from the shared
// covWithClaims / newSQLMockDBManager helpers used elsewhere.

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// povNewAPI builds a PushoverAPI whose Gateway resolves to the given mocked DB.
func povNewAPI(t *testing.T) (*PushoverAPI, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	pool := &ConnectionPoolManager{currentDB: db}
	gw := &Gateway{
		dbManager:       &DatabaseManager{connectionPool: pool},
		connectionPool:  pool,
		agentKeyManager: &AgentKeyManager{},
	}
	return NewPushoverAPI(gw), mock
}

// povWithUser attaches authenticated admin claims with the given user id.
func povWithUser(r *http.Request, userID string) *http.Request {
	claims := &JWTClaims{UserID: userID, Role: "admin"}
	return r.WithContext(context.WithValue(r.Context(), ctxKeyUserClaims, claims))
}

// povDecodeSuccess returns the "success" bool of a JSON body.
func povDecodeSuccess(t *testing.T, body []byte) bool {
	t.Helper()
	var m map[string]interface{}
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatalf("response not JSON: %v -- body=%s", err, body)
	}
	v, _ := m["success"].(bool)
	return v
}

// ---------------------------------------------------------------------------
// 401 unauthenticated -- every handler must reject a request without claims.
// ---------------------------------------------------------------------------

func TestPov_AllHandlers_Unauthenticated(t *testing.T) {
	api, _ := povNewAPI(t)

	cases := []struct {
		name   string
		method string
		fn     http.HandlerFunc
	}{
		{"GetConfig", http.MethodGet, api.GetPushoverConfig},
		{"SaveConfig", http.MethodPut, api.SavePushoverConfig},
		{"Validate", http.MethodPost, api.ValidatePushoverCredentials},
		{"SendTest", http.MethodPost, api.SendTestNotification},
		{"DecryptedKeys", http.MethodGet, api.GetDecryptedKeys},
		{"History", http.MethodGet, api.GetNotificationHistory},
		{"SaveEmail", http.MethodPut, api.SaveEmailNotificationSettings},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/api/v1/user/notifications/pushover", nil)
			rec := httptest.NewRecorder()
			tc.fn(rec, req)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("%s: got %d, want 401", tc.name, rec.Code)
			}
			if povDecodeSuccess(t, rec.Body.Bytes()) {
				t.Fatalf("%s: expected success=false on 401", tc.name)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// 400 invalid JSON body -- decode handlers reject malformed bodies after auth.
// ---------------------------------------------------------------------------

func TestPov_BadJSONBody(t *testing.T) {
	api, _ := povNewAPI(t)

	cases := []struct {
		name string
		fn   http.HandlerFunc
	}{
		{"SaveConfig", api.SavePushoverConfig},
		{"Validate", api.ValidatePushoverCredentials},
		{"SaveEmail", api.SaveEmailNotificationSettings},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPut, "/", strings.NewReader("{not-json"))
			req = povWithUser(req, "u-pov")
			rec := httptest.NewRecorder()
			tc.fn(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("%s: got %d, want 400", tc.name, rec.Code)
			}
			if povDecodeSuccess(t, rec.Body.Bytes()) {
				t.Fatalf("%s: expected success=false on 400", tc.name)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// GetPushoverSounds -- pure handler, no DB, always 200 with a non-empty list.
// ---------------------------------------------------------------------------

func TestPov_GetPushoverSounds_OK(t *testing.T) {
	api, _ := povNewAPI(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/user/notifications/pushover/sounds", nil)
	rec := httptest.NewRecorder()
	api.GetPushoverSounds(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got %d, want 200", rec.Code)
	}
	var resp struct {
		Success bool                `json:"success"`
		Sounds  []map[string]string `json:"sounds"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success || len(resp.Sounds) == 0 {
		t.Fatalf("expected success with sounds, got %+v", resp)
	}
}

// ---------------------------------------------------------------------------
// GetPushoverConfig -- no row -> service returns a default config -> 200.
// ---------------------------------------------------------------------------

func TestPov_GetPushoverConfig_DefaultOnNoRows(t *testing.T) {
	api, mock := povNewAPI(t)
	mock.ExpectQuery("SELECT").WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/user/notifications/pushover", nil)
	req = povWithUser(req, "u-pov")
	rec := httptest.NewRecorder()
	api.GetPushoverConfig(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got %d, want 200", rec.Code)
	}
	if !povDecodeSuccess(t, rec.Body.Bytes()) {
		t.Fatalf("expected success=true with default config")
	}
}

// ---------------------------------------------------------------------------
// GetPushoverConfig -- generic DB error -> 500.
// ---------------------------------------------------------------------------

func TestPov_GetPushoverConfig_DBError(t *testing.T) {
	api, mock := povNewAPI(t)
	mock.ExpectQuery("SELECT").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/user/notifications/pushover", nil)
	req = povWithUser(req, "u-pov")
	rec := httptest.NewRecorder()
	api.GetPushoverConfig(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("got %d, want 500", rec.Code)
	}
}

// ---------------------------------------------------------------------------
// GetDecryptedKeys -- DB error path -> 500.
// ---------------------------------------------------------------------------

func TestPov_GetDecryptedKeys_DBError(t *testing.T) {
	api, mock := povNewAPI(t)
	mock.ExpectQuery("SELECT").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/user/notifications/pushover/keys", nil)
	req = povWithUser(req, "u-pov")
	rec := httptest.NewRecorder()
	api.GetDecryptedKeys(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("got %d, want 500", rec.Code)
	}
}

// ---------------------------------------------------------------------------
// GetNotificationHistory -- DB error on the history query -> 500.
// ---------------------------------------------------------------------------

func TestPov_GetNotificationHistory_DBError(t *testing.T) {
	api, mock := povNewAPI(t)
	mock.ExpectQuery("FROM notification_logs").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/user/notifications/history", nil)
	req = povWithUser(req, "u-pov")
	rec := httptest.NewRecorder()
	api.GetNotificationHistory(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("got %d, want 500", rec.Code)
	}
}

// ---------------------------------------------------------------------------
// GetNotificationHistory -- empty result set -> 200 success.
// ---------------------------------------------------------------------------

func TestPov_GetNotificationHistory_OK(t *testing.T) {
	api, mock := povNewAPI(t)
	cols := []string{"id", "notification_type", "channel", "title", "message", "priority", "status", "error_message", "sent_at", "created_at"}
	mock.ExpectQuery("FROM notification_logs").WillReturnRows(sqlmock.NewRows(cols))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/user/notifications/history", nil)
	req = povWithUser(req, "u-pov")
	rec := httptest.NewRecorder()
	api.GetNotificationHistory(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got %d, want 200", rec.Code)
	}
	if !povDecodeSuccess(t, rec.Body.Bytes()) {
		t.Fatalf("expected success=true")
	}
}

// ---------------------------------------------------------------------------
// SaveEmailNotificationSettings -- EnsureUserSettings DB error -> 500.
// ---------------------------------------------------------------------------

func TestPov_SaveEmailNotificationSettings_DBError(t *testing.T) {
	api, mock := povNewAPI(t)
	mock.ExpectExec("INSERT INTO user_settings").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodPut, "/api/v1/user/notifications/email", strings.NewReader(`{"server_status":true}`))
	req = povWithUser(req, "u-pov")
	rec := httptest.NewRecorder()
	api.SaveEmailNotificationSettings(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("got %d, want 500", rec.Code)
	}
}

// ---------------------------------------------------------------------------
// SaveEmailNotificationSettings -- full happy path -> 200.
// ---------------------------------------------------------------------------

func TestPov_SaveEmailNotificationSettings_OK(t *testing.T) {
	api, mock := povNewAPI(t)
	mock.ExpectExec("INSERT INTO user_settings").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("UPDATE user_settings").WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodPut, "/api/v1/user/notifications/email", strings.NewReader(`{"server_status":true}`))
	req = povWithUser(req, "u-pov")
	rec := httptest.NewRecorder()
	api.SaveEmailNotificationSettings(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got %d, want 200 -- body=%s", rec.Code, rec.Body.String())
	}
	if !povDecodeSuccess(t, rec.Body.Bytes()) {
		t.Fatalf("expected success=true")
	}
}

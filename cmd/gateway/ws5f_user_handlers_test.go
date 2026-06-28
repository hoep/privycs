package main

// WS5 (batch F) coverage for SIMPLE read-only HTTP handlers in the
// user / notification / alert / profile / self-service area. Same approach as
// simple_read_handlers_coverage_test.go and the other WS5 batches: httptest +
// a sqlmock-backed DB, asserting the documented status code and response-body
// shape on happy / empty / DB-error paths.
//
// Query regexps are byte-faithful to the source SQL (anchored on a stable
// fragment) so a query-text change surfaces as a test failure rather than
// silently passing.
//
// Handlers covered here (all previously 0% in cmd/gateway):
//   AlertsHandler.GetActiveAlerts     (alerts_handler.go)
//   AlertsHandler.GetAlertHistory     (alerts_handler.go)
//   AlertsHandler.GetAlertStatistics  (alerts_handler.go)
//   UserSettingsAPI.GetUserProfile    (user_settings_api_profile.go)
//   UserSettingsAPI.GetUserSettings   (user_settings_api_settings.go)
//   Gateway.HandleSelfActivity        (user_selfservice_api.go)
//   Gateway.HandleGetTelegramConfig   (notification_channel_api.go)
//   Gateway.HandleGetWebhookConfig    (notification_channel_api.go)
//
// SKIPPED (and why), encountered while sweeping the area:
//   Gateway.GetEmailConfigHandler          -- routes through validateEmailAdminAuth
//                                             (admin auth) + g.emailService (nil here);
//                                             already exercised by email_api_coverage_test.go.
//   Gateway.HandleSelfTestNotification     -- dispatches a live notification (send path),
//                                             not a read handler.
//   Gateway.HandleValidateTelegramBot      -- performs an outbound HTTP call to the
//                                             Telegram Bot API.

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// newWS5FAlertsHandler builds an AlertsHandler whose repository is backed by a
// sqlmock *sql.DB. The constructor takes a getDB closure, so we hand it one that
// returns the mock DB.
func newWS5FAlertsHandler(t *testing.T) (*AlertsHandler, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return NewAlertsHandler(func() *sql.DB { return db }), mock
}

// newWS5FUserSettingsAPI builds a UserSettingsAPI whose getDB closure returns a
// sqlmock *sql.DB.
func newWS5FUserSettingsAPI(t *testing.T) (*UserSettingsAPI, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &UserSettingsAPI{getDB: func() *sql.DB { return db }}, mock
}

func ws5fWithClaims(req *http.Request, claims *JWTClaims) *http.Request {
	return req.WithContext(context.WithValue(req.Context(), ctxKeyUserClaims, claims))
}

// --- AlertsHandler.GetActiveAlerts ------------------------------------------
//
// One SELECT FROM system_alerts_history WHERE resolved = FALSE, scanning a
// 16-column projection.

func ws5fActiveAlertCols() []string {
	return []string{
		"id", "alert_id", "alert_type", "severity", "category", "title", "message",
		"metric_value", "threshold_value", "created_at", "acknowledged_at",
		"server_id", "agent_id", "hostname", "actions_available", "metadata",
	}
}

func TestWS5FUser_GetActiveAlerts_Happy(t *testing.T) {
	h, mock := newWS5FAlertsHandler(t)
	rows := sqlmock.NewRows(ws5fActiveAlertCols()).AddRow(
		int64(1), "alert_1", "cpu_high", "critical", "system", "CPU high", "cpu at 99%",
		nil, nil, time.Now(), nil,
		nil, nil, nil, []byte("{}"), []byte("{}"),
	)
	mock.ExpectQuery("FROM system_alerts_history").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/alerts/active", nil)
	w := httptest.NewRecorder()
	h.GetActiveAlerts(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Status string `json:"status"`
		Count  int    `json:"count"`
		Alerts []struct {
			AlertID string `json:"alert_id"`
		} `json:"alerts"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Status != "success" || resp.Count != 1 || len(resp.Alerts) != 1 || resp.Alerts[0].AlertID != "alert_1" {
		t.Errorf("unexpected active alerts body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5FUser_GetActiveAlerts_Empty(t *testing.T) {
	h, mock := newWS5FAlertsHandler(t)
	mock.ExpectQuery("FROM system_alerts_history").WillReturnRows(sqlmock.NewRows(ws5fActiveAlertCols()))

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.GetActiveAlerts(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if body := w.Body.String(); !contains(body, `"count":0`) || !contains(body, `"status":"success"`) {
		t.Errorf("expected empty success body, got %s", body)
	}
}

func TestWS5FUser_GetActiveAlerts_DBError_500(t *testing.T) {
	h, mock := newWS5FAlertsHandler(t)
	mock.ExpectQuery("FROM system_alerts_history").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.GetActiveAlerts(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// Wrong method short-circuits to 405 before any DB access.
func TestWS5FUser_GetActiveAlerts_WrongMethod_405(t *testing.T) {
	h, _ := newWS5FAlertsHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	w := httptest.NewRecorder()
	h.GetActiveAlerts(w, req)
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("want 405, got %d", w.Code)
	}
}

// --- AlertsHandler.GetAlertHistory ------------------------------------------
//
// One SELECT FROM system_alerts_history with an INTERVAL filter built from the
// ?hours= param, scanning a 21-column projection.

func ws5fAlertHistoryCols() []string {
	return []string{
		"id", "alert_id", "alert_type", "severity", "category", "title", "message",
		"metric_value", "threshold_value", "created_at", "acknowledged_at",
		"resolved_at", "resolved", "resolution_method", "resolved_by",
		"server_id", "agent_id", "hostname", "actions_available", "actions_taken", "metadata",
	}
}

func TestWS5FUser_GetAlertHistory_Happy(t *testing.T) {
	h, mock := newWS5FAlertsHandler(t)
	rows := sqlmock.NewRows(ws5fAlertHistoryCols()).AddRow(
		int64(2), "alert_2", "disk_low", "warning", "system", "Disk low", "disk at 90%",
		nil, nil, time.Now(), nil,
		nil, false, nil, nil,
		nil, nil, nil, []byte("{}"), []byte("{}"), []byte("{}"),
	)
	mock.ExpectQuery("FROM system_alerts_history").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/alerts/history?hours=12&category=system&severity=warning", nil)
	w := httptest.NewRecorder()
	h.GetAlertHistory(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Status   string `json:"status"`
		Hours    int    `json:"hours"`
		Category string `json:"category"`
		Severity string `json:"severity"`
		Count    int    `json:"count"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Status != "success" || resp.Hours != 12 || resp.Category != "system" ||
		resp.Severity != "warning" || resp.Count != 1 {
		t.Errorf("unexpected alert history body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5FUser_GetAlertHistory_DBError_500(t *testing.T) {
	h, mock := newWS5FAlertsHandler(t)
	mock.ExpectQuery("FROM system_alerts_history").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.GetAlertHistory(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- AlertsHandler.GetAlertStatistics ---------------------------------------
//
// One QueryRow FROM alert_statistics, scanning a 7-column aggregate row.

func TestWS5FUser_GetAlertStatistics_Happy(t *testing.T) {
	h, mock := newWS5FAlertsHandler(t)
	rows := sqlmock.NewRows([]string{
		"last_24h", "last_hour", "active_critical", "active_warning",
		"resolved_24h", "total_alerts", "active_alerts",
	}).AddRow(10, 2, 1, 3, 4, 20, 5)
	mock.ExpectQuery("FROM alert_statistics").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/alerts/statistics", nil)
	w := httptest.NewRecorder()
	h.GetAlertStatistics(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Status     string `json:"status"`
		Statistics struct {
			TotalAlerts  int `json:"total_alerts"`
			ActiveAlerts int `json:"active_alerts"`
		} `json:"statistics"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Status != "success" || resp.Statistics.TotalAlerts != 20 || resp.Statistics.ActiveAlerts != 5 {
		t.Errorf("unexpected statistics body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5FUser_GetAlertStatistics_DBError_500(t *testing.T) {
	h, mock := newWS5FAlertsHandler(t)
	mock.ExpectQuery("FROM alert_statistics").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.GetAlertStatistics(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- UserSettingsAPI.GetUserProfile -----------------------------------------
//
// Reads *JWTClaims from context, then one SELECT FROM users u scanning a
// 13-column projection. Missing claims -> 401.

func ws5fUserProfileCols() []string {
	return []string{
		"id", "email", "first_name", "last_name", "avatar", "role", "is_active",
		"mfa_enabled", "totp_enabled", "passkey_enabled", "oauth_enabled",
		"created_at", "updated_at",
	}
}

func TestWS5FUser_GetUserProfile_Unauthenticated_401(t *testing.T) {
	api, _ := newWS5FUserSettingsAPI(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/settings/profile", nil)
	w := httptest.NewRecorder()
	api.GetUserProfile(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("missing claims should be 401, got %d", w.Code)
	}
}

func TestWS5FUser_GetUserProfile_Happy(t *testing.T) {
	api, mock := newWS5FUserSettingsAPI(t)
	rows := sqlmock.NewRows(ws5fUserProfileCols()).AddRow(
		"user-1", "u@example.com", "Jane", "Doe", "avatar-url", "admin", true,
		true, false, false, false,
		time.Now(), time.Now(),
	)
	mock.ExpectQuery("FROM users u").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/settings/profile", nil)
	req = ws5fWithClaims(req, &JWTClaims{UserID: "user-1", Email: "u@example.com"})
	w := httptest.NewRecorder()
	api.GetUserProfile(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Success bool `json:"success"`
		Profile struct {
			ID    string `json:"id"`
			Email string `json:"email"`
			Role  string `json:"role"`
		} `json:"profile"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success || resp.Profile.ID != "user-1" || resp.Profile.Email != "u@example.com" || resp.Profile.Role != "admin" {
		t.Errorf("unexpected profile body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5FUser_GetUserProfile_DBError_500(t *testing.T) {
	api, mock := newWS5FUserSettingsAPI(t)
	mock.ExpectQuery("FROM users u").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = ws5fWithClaims(req, &JWTClaims{UserID: "user-1"})
	w := httptest.NewRecorder()
	api.GetUserProfile(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- UserSettingsAPI.GetUserSettings ----------------------------------------
//
// Reads *JWTClaims from context, then one SELECT FROM user_settings scanning a
// 33-column projection. Missing claims -> 401. On sql.ErrNoRows it inserts
// defaults (INSERT ... RETURNING). A non-ErrNoRows query error -> 500.

func ws5fUserSettingsCols() []string {
	return []string{
		"id", "user_id", "theme", "language", "date_format", "time_format",
		"timezone", "week_start", "session_timeout", "session_timeout_is_custom",
		"two_factor_enabled", "login_notifications", "email_notifications",
		"desktop_notifications", "sound_enabled", "sidebar_collapsed",
		"dashboard_layout", "table_density", "items_per_page", "default_vpn_protocol",
		"auto_connect", "kill_switch", "telemetry_enabled", "analytics_enabled",
		"color_theme", "user_color_themes", "ui_theme_dark", "ui_theme_light",
		"ui_mode", "ui_custom_colors", "user_ui_themes", "created_at", "updated_at",
	}
}

func TestWS5FUser_GetUserSettings_Unauthenticated_401(t *testing.T) {
	api, _ := newWS5FUserSettingsAPI(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/settings", nil)
	w := httptest.NewRecorder()
	api.GetUserSettings(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("missing claims should be 401, got %d", w.Code)
	}
}

func TestWS5FUser_GetUserSettings_Happy(t *testing.T) {
	api, mock := newWS5FUserSettingsAPI(t)
	rows := sqlmock.NewRows(ws5fUserSettingsCols()).AddRow(
		"s-1", "user-1", "system", "en", "YYYY-MM-DD", "24h",
		"UTC", "monday", int32(5), false,
		true, true, []byte(`{"security_alerts":true}`),
		true, true, false,
		"default", "normal", 20, "wireguard",
		false, false, true, true,
		"privycs", []byte("{}"), "dark-default", "light-default",
		"dark", []byte("{}"), []byte("{}"), time.Now(), time.Now(),
	)
	mock.ExpectQuery("FROM user_settings").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/settings", nil)
	req = ws5fWithClaims(req, &JWTClaims{UserID: "user-1"})
	w := httptest.NewRecorder()
	api.GetUserSettings(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Success  bool `json:"success"`
		Settings struct {
			UserID string `json:"user_id"`
			Theme  string `json:"theme"`
		} `json:"settings"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success || resp.Settings.UserID != "user-1" || resp.Settings.Theme != "system" {
		t.Errorf("unexpected settings body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// On sql.ErrNoRows the handler creates default settings (INSERT ... RETURNING)
// and returns 200 with the defaulted theme.
func TestWS5FUser_GetUserSettings_NoRows_InsertsDefaults(t *testing.T) {
	api, mock := newWS5FUserSettingsAPI(t)
	mock.ExpectQuery("FROM user_settings").WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery("INSERT INTO user_settings").
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
			AddRow("s-new", time.Now(), time.Now()))

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = ws5fWithClaims(req, &JWTClaims{UserID: "user-1"})
	w := httptest.NewRecorder()
	api.GetUserSettings(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if body := w.Body.String(); !contains(body, `"success":true`) || !contains(body, `"theme":"system"`) {
		t.Errorf("expected defaulted settings, got %s", body)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5FUser_GetUserSettings_DBError_500(t *testing.T) {
	api, mock := newWS5FUserSettingsAPI(t)
	mock.ExpectQuery("FROM user_settings").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = ws5fWithClaims(req, &JWTClaims{UserID: "user-1"})
	w := httptest.NewRecorder()
	api.GetUserSettings(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- Gateway.HandleSelfActivity ---------------------------------------------
//
// Reads *JWTClaims from context, then one SELECT FROM auth_audit_log (5-column
// projection, LIMIT 15). Missing claims -> 401; DB error -> 500.

func TestWS5FUser_HandleSelfActivity_Unauthenticated_401(t *testing.T) {
	g, _ := newReadHandlerGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/self/activity", nil)
	w := httptest.NewRecorder()
	g.HandleSelfActivity(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("missing claims should be 401, got %d", w.Code)
	}
}

func TestWS5FUser_HandleSelfActivity_Happy(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	rows := sqlmock.NewRows([]string{"action", "event_type", "ip_address", "success", "created_at"}).
		AddRow("login", "auth_login", "10.0.0.1", true, time.Now())
	mock.ExpectQuery("FROM auth_audit_log").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/self/activity", nil)
	req = ws5fWithClaims(req, &JWTClaims{UserID: "user-1"})
	w := httptest.NewRecorder()
	g.HandleSelfActivity(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Success  bool `json:"success"`
		Activity []struct {
			Action string `json:"action"`
		} `json:"activity"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success || len(resp.Activity) != 1 || resp.Activity[0].Action != "login" {
		t.Errorf("unexpected activity body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// Empty result set must serialize activity as [] (not null).
func TestWS5FUser_HandleSelfActivity_Empty(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM auth_audit_log").
		WillReturnRows(sqlmock.NewRows([]string{"action", "event_type", "ip_address", "success", "created_at"}))

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = ws5fWithClaims(req, &JWTClaims{UserID: "user-1"})
	w := httptest.NewRecorder()
	g.HandleSelfActivity(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if body := w.Body.String(); !contains(body, `"activity":[]`) || !contains(body, `"success":true`) {
		t.Errorf("expected empty activity array, got %s", body)
	}
}

func TestWS5FUser_HandleSelfActivity_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM auth_audit_log").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = ws5fWithClaims(req, &JWTClaims{UserID: "user-1"})
	w := httptest.NewRecorder()
	g.HandleSelfActivity(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- Gateway.HandleGetTelegramConfig ----------------------------------------
//
// Reads *JWTClaims from context, then one SELECT FROM user_settings (3-column
// projection). Missing claims -> 401. sql.ErrNoRows is tolerated (returns a
// default config with 200).

func TestWS5FUser_HandleGetTelegramConfig_Unauthenticated_401(t *testing.T) {
	g, _ := newReadHandlerGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/notifications/telegram", nil)
	w := httptest.NewRecorder()
	g.HandleGetTelegramConfig(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("missing claims should be 401, got %d", w.Code)
	}
}

func TestWS5FUser_HandleGetTelegramConfig_Happy(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	rows := sqlmock.NewRows([]string{"telegram_enabled", "telegram_chat_id", "telegram_notifications"}).
		AddRow(true, "123456", []byte(`{"security_alerts":true}`))
	mock.ExpectQuery("FROM user_settings").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/notifications/telegram", nil)
	req = ws5fWithClaims(req, &JWTClaims{UserID: "user-1"})
	w := httptest.NewRecorder()
	g.HandleGetTelegramConfig(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Success bool `json:"success"`
		Config  struct {
			Enabled bool   `json:"enabled"`
			ChatID  string `json:"chat_id"`
		} `json:"config"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success || !resp.Config.Enabled || resp.Config.ChatID != "123456" {
		t.Errorf("unexpected telegram config body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// No rows is tolerated: handler returns 200 with the default (disabled) config.
func TestWS5FUser_HandleGetTelegramConfig_NoRows_OKDefault(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM user_settings").WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = ws5fWithClaims(req, &JWTClaims{UserID: "user-1"})
	w := httptest.NewRecorder()
	g.HandleGetTelegramConfig(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200 on no rows, got %d", w.Code)
	}
	if body := w.Body.String(); !contains(body, `"success":true`) {
		t.Errorf("expected default config success, got %s", body)
	}
}

func TestWS5FUser_HandleGetTelegramConfig_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM user_settings").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = ws5fWithClaims(req, &JWTClaims{UserID: "user-1"})
	w := httptest.NewRecorder()
	g.HandleGetTelegramConfig(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- Gateway.HandleGetWebhookConfig -----------------------------------------
//
// Reads *JWTClaims from context, then one SELECT FROM user_settings (4-column
// projection). Missing claims -> 401. sql.ErrNoRows tolerated (200 default).

func TestWS5FUser_HandleGetWebhookConfig_Unauthenticated_401(t *testing.T) {
	g, _ := newReadHandlerGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/notifications/webhook", nil)
	w := httptest.NewRecorder()
	g.HandleGetWebhookConfig(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("missing claims should be 401, got %d", w.Code)
	}
}

func TestWS5FUser_HandleGetWebhookConfig_Happy_RedactsSecret(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	rows := sqlmock.NewRows([]string{"webhook_enabled", "webhook_url", "webhook_secret", "webhook_notifications"}).
		AddRow(true, "https://hook.example.com", "s3cr3t", []byte(`{"server_status":true}`))
	mock.ExpectQuery("FROM user_settings").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/notifications/webhook", nil)
	req = ws5fWithClaims(req, &JWTClaims{UserID: "user-1"})
	w := httptest.NewRecorder()
	g.HandleGetWebhookConfig(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Success bool `json:"success"`
		Config  struct {
			Enabled   bool   `json:"enabled"`
			URL       string `json:"url"`
			HasSecret bool   `json:"has_secret"`
		} `json:"config"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	// The raw secret must never be serialized; only a has_secret flag.
	if !resp.Success || !resp.Config.Enabled || resp.Config.URL != "https://hook.example.com" || !resp.Config.HasSecret {
		t.Errorf("unexpected webhook config body: %+v", resp)
	}
	if body := w.Body.String(); contains(body, "s3cr3t") {
		t.Errorf("raw webhook secret must not be serialized, got %s", body)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5FUser_HandleGetWebhookConfig_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM user_settings").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = ws5fWithClaims(req, &JWTClaims{UserID: "user-1"})
	w := httptest.NewRecorder()
	g.HandleGetWebhookConfig(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

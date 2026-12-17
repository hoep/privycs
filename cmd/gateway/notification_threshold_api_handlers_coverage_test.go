package main

// Coverage tests for previously-untested notification-threshold HTTP handlers
// in notification_threshold_api_handlers.go.
//
// Handlers are driven directly via httptest. The threshold service is backed by
// sqlmock (no real database/network/exec). Each handler is exercised on its
// happy path plus reachable error branches: 401 (no claims), 405 (bad method),
// 400 (bad body / invalid preset / failed validation), 500 (DB error) and 200.

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// testutilNowNT returns a fixed timestamp for sqlmock rows.
func testutilNowNT() time.Time { return time.Now() }

// ntCovValidThresholds returns a fully-valid NotificationThresholds value
// (mirrors the balanced preset) so validateThresholds and UpdateThresholds
// pass their validation gate.
func ntCovValidThresholds() NotificationThresholds {
	return NotificationThresholds{
		PresetName:                      "balanced",
		AgentDisconnectThresholdSeconds: 180,
		AgentReconnectCooldownSeconds:   300,
		AgentFlapProtectionEnabled:      true,
		AgentFlapWindowSeconds:          300,
		AgentFlapThresholdCount:         3,
		VPNMetricsStaleThresholdSeconds: 180,
		VPNMetricsFailureCount:          3,
		VPNHighLatencyThresholdMs:       200,
		VPNPacketLossThresholdPercent:   10,
		CertWarningDays:                 30,
		CertCriticalDays:                7,
		CertCheckIntervalHours:          24,
		CPUWarningThresholdPercent:      90,
		CPUCriticalThresholdPercent:     95,
		MemoryWarningThresholdPercent:   90,
		MemoryCriticalThresholdPercent:  95,
		DiskWarningThresholdPercent:     85,
		DiskCriticalThresholdPercent:    95,
		BruteForceAttemptThreshold:      5,
		BruteForceWindowMinutes:         15,
		NotificationCooldownMinutes:     15,
		MinSeverity:                     "warning",
		EscalationEnabled:               true,
		EscalationTier2Count:            5,
		EscalationTier3Count:            10,
		EscalationWindowMinutes:         30,
	}
}

// ntCovAPI builds a NotificationThresholdAPI wired to a sqlmock-backed
// threshold service. The returned mock controls the threshold DB queries.
func ntCovAPI(t *testing.T) (*NotificationThresholdAPI, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	svc := NewNotificationThresholdService(func() *sql.DB { return db })
	return NewNotificationThresholdAPI(svc, nil), mock
}

// ntCovClaims attaches authenticated admin claims to a request.
func ntCovClaims(r *http.Request) *http.Request {
	claims := &JWTClaims{UserID: "u-nt", Role: "admin"}
	return r.WithContext(context.WithValue(r.Context(), ctxKeyUserClaims, claims))
}

// ntCovThresholdColumns mirrors the 32-column SELECT in GetThresholdsRow.
var ntCovThresholdColumns = []string{
	"id", "user_id", "preset_name",
	"agent_disconnect_threshold_seconds", "agent_reconnect_cooldown_seconds",
	"agent_flap_protection_enabled", "agent_flap_window_seconds", "agent_flap_threshold_count",
	"vpn_metrics_stale_threshold_seconds", "vpn_metrics_failure_count",
	"vpn_high_latency_threshold_ms", "vpn_packet_loss_threshold_percent",
	"cert_warning_days", "cert_critical_days", "cert_check_interval_hours",
	"cpu_warning_threshold_percent", "cpu_critical_threshold_percent",
	"memory_warning_threshold_percent", "memory_critical_threshold_percent",
	"disk_warning_threshold_percent", "disk_critical_threshold_percent",
	"brute_force_attempt_threshold", "brute_force_window_minutes",
	"notification_cooldown_minutes", "min_severity",
	"escalation_enabled", "escalation_tier2_count", "escalation_tier3_count", "escalation_window_minutes",
	"event_type_overrides", "created_at", "updated_at",
}

// ntCovThresholdRow returns a sqlmock row carrying a complete, valid set of
// balanced threshold values for the SELECT in GetThresholdsRow.
func ntCovThresholdRow() *sqlmock.Rows {
	return sqlmock.NewRows(ntCovThresholdColumns).AddRow(
		1, "u-nt", "balanced",
		180, 300,
		true, 300, 3,
		180, 3,
		200, 10,
		30, 7, 24,
		90, 95,
		90, 95,
		85, 95,
		5, 15,
		15, "warning",
		true, 5, 10, 30,
		[]byte("{}"), testutilNowNT(), testutilNowNT(),
	)
}

// ===========================================================================
// GetThresholds
// ===========================================================================

func TestNtCov_GetThresholds_Unauthorized(t *testing.T) {
	api, _ := ntCovAPI(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/user/notifications/thresholds", nil)
	rr := httptest.NewRecorder()
	api.GetThresholds(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without claims, got %d", rr.Code)
	}
}

func TestNtCov_GetThresholds_DBError(t *testing.T) {
	api, mock := ntCovAPI(t)
	mock.ExpectQuery("FROM notification_thresholds").
		WithArgs(SystemThresholdsKey).
		WillReturnError(sql.ErrConnDone)

	req := ntCovClaims(httptest.NewRequest(http.MethodGet, "/api/v1/user/notifications/thresholds", nil))
	rr := httptest.NewRecorder()
	api.GetThresholds(rr, req)
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 on DB error, got %d (%s)", rr.Code, rr.Body.String())
	}
}

func TestNtCov_GetThresholds_OK(t *testing.T) {
	api, mock := ntCovAPI(t)
	mock.ExpectQuery("FROM notification_thresholds").
		WithArgs(SystemThresholdsKey).
		WillReturnRows(ntCovThresholdRow())

	req := ntCovClaims(httptest.NewRequest(http.MethodGet, "/api/v1/user/notifications/thresholds", nil))
	rr := httptest.NewRecorder()
	api.GetThresholds(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", rr.Code, rr.Body.String())
	}
	var resp NotificationThresholds
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.PresetName != "balanced" {
		t.Errorf("expected preset balanced, got %q", resp.PresetName)
	}
}

// ===========================================================================
// handleThresholds method router
// ===========================================================================

func TestNtCov_HandleThresholds_OptionsAndMethodNotAllowed(t *testing.T) {
	api, _ := ntCovAPI(t)

	optReq := httptest.NewRequest(http.MethodOptions, "/api/v1/user/notifications/thresholds", nil)
	optRR := httptest.NewRecorder()
	api.handleThresholds(optRR, optReq)
	if optRR.Code != http.StatusOK {
		t.Fatalf("expected 200 for OPTIONS, got %d", optRR.Code)
	}

	delReq := httptest.NewRequest(http.MethodDelete, "/api/v1/user/notifications/thresholds", nil)
	delRR := httptest.NewRecorder()
	api.handleThresholds(delRR, delReq)
	if delRR.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for DELETE, got %d", delRR.Code)
	}
}

// ===========================================================================
// UpdateThresholds
// ===========================================================================

func TestNtCov_UpdateThresholds_Unauthorized(t *testing.T) {
	api, _ := ntCovAPI(t)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/user/notifications/thresholds", bytes.NewBufferString("{}"))
	rr := httptest.NewRecorder()
	api.UpdateThresholds(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without claims, got %d", rr.Code)
	}
}

func TestNtCov_UpdateThresholds_BadBody(t *testing.T) {
	api, _ := ntCovAPI(t)
	req := ntCovClaims(httptest.NewRequest(http.MethodPut, "/api/v1/user/notifications/thresholds", bytes.NewBufferString("not-json")))
	rr := httptest.NewRecorder()
	api.UpdateThresholds(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for bad body, got %d", rr.Code)
	}
}

func TestNtCov_UpdateThresholds_ValidationFailure(t *testing.T) {
	api, _ := ntCovAPI(t)
	// All-zero thresholds fail the first validation rule (>=10) -> 400, no DB call.
	body, _ := json.Marshal(NotificationThresholds{})
	req := ntCovClaims(httptest.NewRequest(http.MethodPut, "/api/v1/user/notifications/thresholds", bytes.NewBuffer(body)))
	rr := httptest.NewRecorder()
	api.UpdateThresholds(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for validation failure, got %d (%s)", rr.Code, rr.Body.String())
	}
}

func TestNtCov_UpdateThresholds_OK(t *testing.T) {
	api, mock := ntCovAPI(t)
	valid := ntCovValidThresholds()
	body, _ := json.Marshal(valid)

	// The service loads the system row first (it must exist), updates it and
	// reads it back.
	mock.ExpectQuery("FROM notification_thresholds").
		WithArgs(SystemThresholdsKey).
		WillReturnRows(ntCovThresholdRow())
	mock.ExpectExec("UPDATE notification_thresholds").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("FROM notification_thresholds").
		WithArgs(SystemThresholdsKey).
		WillReturnRows(ntCovThresholdRow())

	req := ntCovClaims(httptest.NewRequest(http.MethodPut, "/api/v1/user/notifications/thresholds", bytes.NewBuffer(body)))
	rr := httptest.NewRecorder()
	api.UpdateThresholds(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", rr.Code, rr.Body.String())
	}
}

// ===========================================================================
// GetPresets
// ===========================================================================

func TestNtCov_GetPresets_OK(t *testing.T) {
	api, _ := ntCovAPI(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/user/notifications/thresholds/presets", nil)
	rr := httptest.NewRecorder()
	api.GetPresets(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
	var resp struct {
		Presets []map[string]interface{} `json:"presets"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(resp.Presets) != 3 {
		t.Errorf("expected 3 presets, got %d", len(resp.Presets))
	}
}

func TestNtCov_GetPresets_MethodNotAllowed(t *testing.T) {
	api, _ := ntCovAPI(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/user/notifications/thresholds/presets", nil)
	rr := httptest.NewRecorder()
	api.GetPresets(rr, req)
	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for POST, got %d", rr.Code)
	}
}

// ===========================================================================
// ApplyPreset
// ===========================================================================

func TestNtCov_ApplyPreset_MethodNotAllowed(t *testing.T) {
	api, _ := ntCovAPI(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/user/notifications/thresholds/apply-preset", nil)
	rr := httptest.NewRecorder()
	api.ApplyPreset(rr, req)
	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for GET, got %d", rr.Code)
	}
}

func TestNtCov_ApplyPreset_Unauthorized(t *testing.T) {
	api, _ := ntCovAPI(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/user/notifications/thresholds/apply-preset", bytes.NewBufferString(`{"preset":"relaxed"}`))
	rr := httptest.NewRecorder()
	api.ApplyPreset(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without claims, got %d", rr.Code)
	}
}

func TestNtCov_ApplyPreset_BadBody(t *testing.T) {
	api, _ := ntCovAPI(t)
	req := ntCovClaims(httptest.NewRequest(http.MethodPost, "/api/v1/user/notifications/thresholds/apply-preset", bytes.NewBufferString("not-json")))
	rr := httptest.NewRecorder()
	api.ApplyPreset(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for bad body, got %d", rr.Code)
	}
}

func TestNtCov_ApplyPreset_InvalidPreset(t *testing.T) {
	api, _ := ntCovAPI(t)
	req := ntCovClaims(httptest.NewRequest(http.MethodPost, "/api/v1/user/notifications/thresholds/apply-preset", bytes.NewBufferString(`{"preset":"nope"}`)))
	rr := httptest.NewRecorder()
	api.ApplyPreset(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid preset, got %d (%s)", rr.Code, rr.Body.String())
	}
}

func TestNtCov_ApplyPreset_OK(t *testing.T) {
	api, mock := ntCovAPI(t)
	// ApplyPreset -> UpdateThresholds (Exec) then GetThresholds (Query).
	// The system row is loaded first (it must exist).
	mock.ExpectQuery("FROM notification_thresholds").
		WithArgs(SystemThresholdsKey).
		WillReturnRows(ntCovThresholdRow())
	mock.ExpectExec("UPDATE notification_thresholds").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("FROM notification_thresholds").
		WithArgs(SystemThresholdsKey).
		WillReturnRows(ntCovThresholdRow())

	req := ntCovClaims(httptest.NewRequest(http.MethodPost, "/api/v1/user/notifications/thresholds/apply-preset", bytes.NewBufferString(`{"preset":"aggressive"}`)))
	rr := httptest.NewRecorder()
	api.ApplyPreset(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", rr.Code, rr.Body.String())
	}
}

// ===========================================================================
// ResetToDefaults
// ===========================================================================

func TestNtCov_ResetToDefaults_MethodNotAllowed(t *testing.T) {
	api, _ := ntCovAPI(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/user/notifications/thresholds/reset", nil)
	rr := httptest.NewRecorder()
	api.ResetToDefaults(rr, req)
	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for GET, got %d", rr.Code)
	}
}

func TestNtCov_ResetToDefaults_Unauthorized(t *testing.T) {
	api, _ := ntCovAPI(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/user/notifications/thresholds/reset", nil)
	rr := httptest.NewRecorder()
	api.ResetToDefaults(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without claims, got %d", rr.Code)
	}
}

func TestNtCov_ResetToDefaults_DBError(t *testing.T) {
	api, mock := ntCovAPI(t)
	mock.ExpectExec("UPDATE notification_thresholds").
		WillReturnError(sql.ErrConnDone)

	req := ntCovClaims(httptest.NewRequest(http.MethodPost, "/api/v1/user/notifications/thresholds/reset", nil))
	rr := httptest.NewRecorder()
	api.ResetToDefaults(rr, req)
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 on DB error, got %d (%s)", rr.Code, rr.Body.String())
	}
}

func TestNtCov_ResetToDefaults_OK(t *testing.T) {
	api, mock := ntCovAPI(t)
	// The system row is loaded first (it must exist).
	mock.ExpectQuery("FROM notification_thresholds").
		WithArgs(SystemThresholdsKey).
		WillReturnRows(ntCovThresholdRow())
	mock.ExpectExec("UPDATE notification_thresholds").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("FROM notification_thresholds").
		WithArgs(SystemThresholdsKey).
		WillReturnRows(ntCovThresholdRow())

	req := ntCovClaims(httptest.NewRequest(http.MethodPost, "/api/v1/user/notifications/thresholds/reset", nil))
	rr := httptest.NewRecorder()
	api.ResetToDefaults(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", rr.Code, rr.Body.String())
	}
}

// ===========================================================================
// validateThresholds -- pure validation, exercised directly
// ===========================================================================

func TestNtCov_ValidateThresholds_ValidAndInvalid(t *testing.T) {
	api, _ := ntCovAPI(t)

	valid := ntCovValidThresholds()
	if err := api.validateThresholds(&valid); err != nil {
		t.Fatalf("expected valid thresholds to pass, got %v", err)
	}

	// cert_critical_days must be < cert_warning_days; flip it to force an error.
	bad := valid
	bad.CertCriticalDays = bad.CertWarningDays + 1
	if err := api.validateThresholds(&bad); err == nil {
		t.Error("expected validation error when cert_critical_days >= cert_warning_days")
	}
}

package main

// Coverage tests for the gateway log-rotation HTTP handlers in
// gateway_log_rotation_api.go.
//
// All tests drive the handlers via httptest + sqlmock; no real database,
// network, or logrotate filesystem mutation is touched. We exercise the
// reachable branches only -- the happy paths that would shell out via
// `sudo tee`/`sudo rm` (generateLogrotateFile with Enabled=true/false) are
// deliberately avoided. Validation and DB-error branches return before any
// command execution.
//
// Distinct prefix: gwLogRot* / TestGwLogRot* to avoid colliding with the
// unrelated TestLogRotationRepo_* tests (agent log-rotation repository).

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// gwLogRotGateway builds a Gateway whose dbManager + connectionPool resolve to
// the same mocked *sql.DB.
func gwLogRotGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	pool := &ConnectionPoolManager{currentDB: db}
	return &Gateway{
		dbManager:      &DatabaseManager{connectionPool: pool},
		connectionPool: pool,
	}, mock
}

// gwLogRotDecode decodes a handler JSON body into a generic map.
func gwLogRotDecode(t *testing.T, body []byte) map[string]interface{} {
	t.Helper()
	var m map[string]interface{}
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatalf("invalid JSON body %q: %v", string(body), err)
	}
	return m
}

const gwLogRotSelectRe = `SELECT value FROM system_config WHERE key = \$1`

// ---------------------------------------------------------------------------
// HandleGetGatewayLogRotation
// ---------------------------------------------------------------------------

// No stored config row -> handler returns defaults with HTTP 200.
func TestGwLogRot_Get_NoRow_ReturnsDefaults(t *testing.T) {
	g, mock := gwLogRotGateway(t)
	mock.ExpectQuery(gwLogRotSelectRe).
		WithArgs(logRotationConfigKey).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/settings/log-rotation", nil)
	rr := httptest.NewRecorder()
	g.HandleGetGatewayLogRotation(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", rr.Code, rr.Body.String())
	}
	m := gwLogRotDecode(t, rr.Body.Bytes())
	if m["success"] != true {
		t.Errorf("expected success=true, got %v", m["success"])
	}
	cfg, ok := m["config"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected config object, got %v", m["config"])
	}
	if cfg["frequency"] != "daily" {
		t.Errorf("expected default frequency daily, got %v", cfg["frequency"])
	}
}

// Stored config row -> handler unmarshals + returns it with HTTP 200.
func TestGwLogRot_Get_StoredRow_ReturnsConfig(t *testing.T) {
	g, mock := gwLogRotGateway(t)
	stored := GatewayLogRotationConfig{
		Enabled:       true,
		Frequency:     "weekly",
		RetentionDays: 30,
		MaxSizeMB:     100,
		Compress:      false,
	}
	payload, err := json.Marshal(stored)
	if err != nil {
		t.Fatal(err)
	}
	mock.ExpectQuery(gwLogRotSelectRe).
		WithArgs(logRotationConfigKey).
		WillReturnRows(sqlmock.NewRows([]string{"value"}).AddRow(string(payload)))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/settings/log-rotation", nil)
	rr := httptest.NewRecorder()
	g.HandleGetGatewayLogRotation(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", rr.Code, rr.Body.String())
	}
	cfg := gwLogRotDecode(t, rr.Body.Bytes())["config"].(map[string]interface{})
	if cfg["frequency"] != "weekly" {
		t.Errorf("expected weekly, got %v", cfg["frequency"])
	}
	if cfg["retention_days"].(float64) != 30 {
		t.Errorf("expected retention_days 30, got %v", cfg["retention_days"])
	}
}

// Stored row containing invalid JSON -> unmarshal failure -> HTTP 500.
func TestGwLogRot_Get_BadStoredJSON_Returns500(t *testing.T) {
	g, mock := gwLogRotGateway(t)
	mock.ExpectQuery(gwLogRotSelectRe).
		WithArgs(logRotationConfigKey).
		WillReturnRows(sqlmock.NewRows([]string{"value"}).AddRow("{not-valid-json"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/settings/log-rotation", nil)
	rr := httptest.NewRecorder()
	g.HandleGetGatewayLogRotation(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (%s)", rr.Code, rr.Body.String())
	}
	if gwLogRotDecode(t, rr.Body.Bytes())["success"] != false {
		t.Errorf("expected success=false on unmarshal error")
	}
}

// ---------------------------------------------------------------------------
// HandleUpdateGatewayLogRotation
// ---------------------------------------------------------------------------

// Malformed JSON body -> HTTP 400 (returns before any DB / exec work).
func TestGwLogRot_Update_BadJSON_Returns400(t *testing.T) {
	g, _ := gwLogRotGateway(t)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/settings/log-rotation",
		bytes.NewReader([]byte("{not-json")))
	rr := httptest.NewRecorder()
	g.HandleUpdateGatewayLogRotation(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", rr.Code, rr.Body.String())
	}
	if gwLogRotDecode(t, rr.Body.Bytes())["message"] != "Invalid JSON" {
		t.Errorf("expected 'Invalid JSON' message")
	}
}

// Invalid frequency -> validation failure -> HTTP 400.
func TestGwLogRot_Update_InvalidFrequency_Returns400(t *testing.T) {
	g, _ := gwLogRotGateway(t)
	body, _ := json.Marshal(GatewayLogRotationConfig{
		Enabled:       true,
		Frequency:     "hourly", // invalid
		RetentionDays: 14,
		MaxSizeMB:     50,
	})
	req := httptest.NewRequest(http.MethodPut, "/api/v1/settings/log-rotation", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	g.HandleUpdateGatewayLogRotation(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", rr.Code, rr.Body.String())
	}
	if gwLogRotDecode(t, rr.Body.Bytes())["message"] != "frequency must be daily, weekly, or monthly" {
		t.Errorf("unexpected message: %v", gwLogRotDecode(t, rr.Body.Bytes())["message"])
	}
}

// Retention out of range -> validation failure -> HTTP 400.
func TestGwLogRot_Update_RetentionOutOfRange_Returns400(t *testing.T) {
	g, _ := gwLogRotGateway(t)
	body, _ := json.Marshal(GatewayLogRotationConfig{
		Enabled:       true,
		Frequency:     "daily",
		RetentionDays: 9999, // > 365
		MaxSizeMB:     50,
	})
	req := httptest.NewRequest(http.MethodPut, "/api/v1/settings/log-rotation", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	g.HandleUpdateGatewayLogRotation(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", rr.Code, rr.Body.String())
	}
}

// Max size out of range -> validation failure -> HTTP 400.
func TestGwLogRot_Update_MaxSizeOutOfRange_Returns400(t *testing.T) {
	g, _ := gwLogRotGateway(t)
	body, _ := json.Marshal(GatewayLogRotationConfig{
		Enabled:       true,
		Frequency:     "monthly",
		RetentionDays: 7,
		MaxSizeMB:     0, // < 1
	})
	req := httptest.NewRequest(http.MethodPut, "/api/v1/settings/log-rotation", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	g.HandleUpdateGatewayLogRotation(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", rr.Code, rr.Body.String())
	}
}

// Valid config but DB save fails -> HTTP 500 (returns before generateLogrotateFile,
// so no shell-out occurs).
func TestGwLogRot_Update_SaveDBError_Returns500(t *testing.T) {
	g, mock := gwLogRotGateway(t)
	body, _ := json.Marshal(GatewayLogRotationConfig{
		Enabled:       true,
		Frequency:     "daily",
		RetentionDays: 14,
		MaxSizeMB:     50,
		Compress:      true,
	})
	mock.ExpectExec(`INSERT INTO system_config`).
		WillReturnError(errors.New("write failed"))

	req := httptest.NewRequest(http.MethodPut, "/api/v1/settings/log-rotation", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	g.HandleUpdateGatewayLogRotation(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (%s)", rr.Code, rr.Body.String())
	}
	if gwLogRotDecode(t, rr.Body.Bytes())["message"] != "Failed to save configuration" {
		t.Errorf("unexpected message: %v", gwLogRotDecode(t, rr.Body.Bytes())["message"])
	}
}

// ---------------------------------------------------------------------------
// Pure helpers
// ---------------------------------------------------------------------------

func TestGwLogRot_DefaultConfig(t *testing.T) {
	c := DefaultGatewayLogRotationConfig()
	if !c.Enabled || c.Frequency != "daily" || c.RetentionDays != 14 || c.MaxSizeMB != 50 || !c.Compress {
		t.Errorf("unexpected defaults: %+v", c)
	}
}

func TestGwLogRot_Validate(t *testing.T) {
	// Disabled config short-circuits to nil regardless of other fields.
	if err := validateGatewayLogRotationConfig(&GatewayLogRotationConfig{Enabled: false, Frequency: "bogus"}); err != nil {
		t.Errorf("disabled config should validate, got %v", err)
	}
	// Fully valid enabled config.
	ok := &GatewayLogRotationConfig{Enabled: true, Frequency: "weekly", RetentionDays: 14, MaxSizeMB: 50}
	if err := validateGatewayLogRotationConfig(ok); err != nil {
		t.Errorf("expected valid, got %v", err)
	}
	// Invalid frequency.
	if err := validateGatewayLogRotationConfig(&GatewayLogRotationConfig{Enabled: true, Frequency: "x", RetentionDays: 14, MaxSizeMB: 50}); err == nil {
		t.Error("expected frequency error")
	}
}

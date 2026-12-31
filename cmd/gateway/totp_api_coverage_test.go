package main

// Coverage tests for the TOTP HTTP handlers in totp_api.go.
//
// Every handler is driven through httptest with a sqlmock-backed TOTPApi (its
// getDB closure returns the mocked *sql.DB). No real database, network, exec or
// agent dispatch is touched. Each handler is exercised on its 401 (no claims)
// branch, its 400 (bad body) branch where applicable, plus a happy/DB-error
// path that reads/writes through the mocked queries.
//
// Unique prefix for this file: taCov.

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// taCovAPI builds a TOTPApi whose getDB resolves to the mocked *sql.DB.
func taCovAPI(t *testing.T) (*TOTPApi, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return NewTOTPApi(func() *sql.DB { return db }, nil), mock
}

// taCovReq builds a request optionally carrying authenticated JWTClaims.
func taCovReq(t *testing.T, method, body string, claims *JWTClaims) *http.Request {
	t.Helper()
	r := httptest.NewRequest(method, "/api/v1/user/mfa/totp", bytes.NewBufferString(body))
	if claims != nil {
		r = r.WithContext(context.WithValue(r.Context(), ctxKeyUserClaims, claims))
	}
	return r
}

func taCovClaims() *JWTClaims {
	return &JWTClaims{UserID: "user-123", Email: "u@example.com", Role: "user"}
}

// taCovDecode pulls the JSON body of a recorded response into a generic map.
func taCovDecode(t *testing.T, rec *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var out map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode response: %v -- body=%q", err, rec.Body.String())
	}
	return out
}

// ===========================================================================
// SetupTOTP
// ===========================================================================

func TestTaCovSetupTOTP_Unauthorized(t *testing.T) {
	api, _ := taCovAPI(t)
	rec := httptest.NewRecorder()
	api.SetupTOTP(rec, taCovReq(t, http.MethodPost, `{}`, nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", rec.Code)
	}
}

func TestTaCovSetupTOTP_BadBody(t *testing.T) {
	api, _ := taCovAPI(t)
	rec := httptest.NewRecorder()
	api.SetupTOTP(rec, taCovReq(t, http.MethodPost, `not-json`, taCovClaims()))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", rec.Code)
	}
}

func TestTaCovSetupTOTP_AlreadyEnabled(t *testing.T) {
	api, mock := taCovAPI(t)
	mock.ExpectQuery(`totp_enabled`).WillReturnRows(sqlmock.NewRows([]string{"totp_enabled", "verified"}).AddRow(true, true))
	rec := httptest.NewRecorder()
	api.SetupTOTP(rec, taCovReq(t, http.MethodPost, `{"email":"x@example.com"}`, taCovClaims()))
	if rec.Code != http.StatusConflict {
		t.Fatalf("the secret in use must not be replaced: want 409, got %d", rec.Code)
	}
}

func TestTaCovSetupTOTP_Success(t *testing.T) {
	api, mock := taCovAPI(t)
	mock.ExpectQuery(`totp_enabled`).WillReturnRows(sqlmock.NewRows([]string{"totp_enabled", "verified"}).AddRow(false, false))
	// GenerateTOTPSecret ends in StoreTOTPSecret -> INSERT ... user_totp_secrets.
	mock.ExpectExec(`INSERT INTO user_totp_secrets`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	rec := httptest.NewRecorder()
	api.SetupTOTP(rec, taCovReq(t, http.MethodPost, `{"email":"x@example.com"}`, taCovClaims()))
	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d -- body=%s", rec.Code, rec.Body.String())
	}
	body := taCovDecode(t, rec)
	if body["success"] != true {
		t.Fatalf("want success true, got %v", body["success"])
	}
	if body["qr_code_url"] == "" || body["qr_code_url"] == nil {
		t.Fatalf("expected qr_code_url in body: %v", body)
	}
}

func TestTaCovSetupTOTP_DBError(t *testing.T) {
	api, mock := taCovAPI(t)
	mock.ExpectExec(`INSERT INTO user_totp_secrets`).
		WillReturnError(errors.New("boom"))

	rec := httptest.NewRecorder()
	api.SetupTOTP(rec, taCovReq(t, http.MethodPost, `{}`, taCovClaims()))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", rec.Code)
	}
}

// ===========================================================================
// VerifyTOTP
// ===========================================================================

func TestTaCovVerifyTOTP_Unauthorized(t *testing.T) {
	api, _ := taCovAPI(t)
	rec := httptest.NewRecorder()
	api.VerifyTOTP(rec, taCovReq(t, http.MethodPost, `{"code":"123456"}`, nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", rec.Code)
	}
}

func TestTaCovVerifyTOTP_BadBody(t *testing.T) {
	api, _ := taCovAPI(t)
	rec := httptest.NewRecorder()
	api.VerifyTOTP(rec, taCovReq(t, http.MethodPost, `}{`, taCovClaims()))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", rec.Code)
	}
}

func TestTaCovVerifyTOTP_MissingCode(t *testing.T) {
	api, _ := taCovAPI(t)
	rec := httptest.NewRecorder()
	api.VerifyTOTP(rec, taCovReq(t, http.MethodPost, `{"code":""}`, taCovClaims()))
	// sendTOTPResponse writes 200 with success=false (no status override).
	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", rec.Code)
	}
	body := taCovDecode(t, rec)
	if body["success"] != false {
		t.Fatalf("want success false for missing code, got %v", body["success"])
	}
}

func TestTaCovVerifyTOTP_DBError(t *testing.T) {
	api, mock := taCovAPI(t)
	// VerifyTOTPSetup reads the unverified secret first.
	mock.ExpectQuery(`SELECT secret_key FROM user_totp_secrets`).
		WillReturnError(errors.New("db down"))

	rec := httptest.NewRecorder()
	api.VerifyTOTP(rec, taCovReq(t, http.MethodPost, `{"code":"123456"}`, taCovClaims()))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", rec.Code)
	}
}

// ===========================================================================
// DisableTOTP
// ===========================================================================

func TestTaCovDisableTOTP_Unauthorized(t *testing.T) {
	api, _ := taCovAPI(t)
	rec := httptest.NewRecorder()
	api.DisableTOTP(rec, taCovReq(t, http.MethodPost, ``, nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", rec.Code)
	}
}

func TestTaCovDisableTOTP_Success(t *testing.T) {
	api, mock := taCovAPI(t)
	mock.ExpectQuery(`FROM users u`).WillReturnRows(ownerRow(t, false, true))
	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM user_totp_secrets`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE users SET totp_enabled = false`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`SELECT passkey_enabled FROM users`).
		WillReturnRows(sqlmock.NewRows([]string{"passkey_enabled"}).AddRow(false))
	mock.ExpectExec(`UPDATE users SET mfa_enabled = false`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	rec := httptest.NewRecorder()
	api.DisableTOTP(rec, taCovReq(t, http.MethodPost, `{"current_password":"right"}`, taCovClaims()))
	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d -- body=%s", rec.Code, rec.Body.String())
	}
	if body := taCovDecode(t, rec); body["success"] != true {
		t.Fatalf("want success true, got %v", body["success"])
	}
}

func TestTaCovDisableTOTP_DBError(t *testing.T) {
	api, mock := taCovAPI(t)
	mock.ExpectQuery(`FROM users u`).WillReturnRows(ownerRow(t, false, true))
	mock.ExpectBegin().WillReturnError(errors.New("no tx"))

	rec := httptest.NewRecorder()
	api.DisableTOTP(rec, taCovReq(t, http.MethodPost, `{"current_password":"right"}`, taCovClaims()))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", rec.Code)
	}
}

// ===========================================================================
// GetTOTPStatus
// ===========================================================================

func TestTaCovGetTOTPStatus_Unauthorized(t *testing.T) {
	api, _ := taCovAPI(t)
	rec := httptest.NewRecorder()
	api.GetTOTPStatus(rec, taCovReq(t, http.MethodGet, ``, nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", rec.Code)
	}
}

func TestTaCovGetTOTPStatus_Success(t *testing.T) {
	api, mock := taCovAPI(t)
	mock.ExpectQuery(`SELECT totp_enabled, mfa_enabled FROM users`).
		WillReturnRows(sqlmock.NewRows([]string{"totp_enabled", "mfa_enabled"}).AddRow(true, true))
	mock.ExpectQuery(`SELECT unnest\(backup_codes\) FROM user_totp_secrets`).
		WillReturnRows(sqlmock.NewRows([]string{"unnest"}).AddRow("11111111").AddRow("22222222"))

	rec := httptest.NewRecorder()
	api.GetTOTPStatus(rec, taCovReq(t, http.MethodGet, ``, taCovClaims()))
	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d -- body=%s", rec.Code, rec.Body.String())
	}
	body := taCovDecode(t, rec)
	if body["totp_enabled"] != true || body["has_backup_codes"] != true {
		t.Fatalf("unexpected status body: %v", body)
	}
}

func TestTaCovGetTOTPStatus_DBError(t *testing.T) {
	api, mock := taCovAPI(t)
	mock.ExpectQuery(`SELECT totp_enabled, mfa_enabled FROM users`).
		WillReturnError(errors.New("db down"))

	rec := httptest.NewRecorder()
	api.GetTOTPStatus(rec, taCovReq(t, http.MethodGet, ``, taCovClaims()))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", rec.Code)
	}
}

// ===========================================================================
// GetBackupCodes
// ===========================================================================

func TestTaCovGetBackupCodes_Unauthorized(t *testing.T) {
	api, _ := taCovAPI(t)
	rec := httptest.NewRecorder()
	api.GetBackupCodes(rec, taCovReq(t, http.MethodGet, ``, nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", rec.Code)
	}
}

func TestTaCovGetBackupCodes_Success(t *testing.T) {
	api, mock := taCovAPI(t)
	mock.ExpectQuery(`FROM users u`).WillReturnRows(ownerRow(t, false, true))
	mock.ExpectQuery(`SELECT unnest\(backup_codes\) FROM user_totp_secrets`).
		WillReturnRows(sqlmock.NewRows([]string{"unnest"}).AddRow("33333333"))

	rec := httptest.NewRecorder()
	api.GetBackupCodes(rec, taCovReq(t, http.MethodPost, `{"current_password":"right"}`, taCovClaims()))
	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d -- body=%s", rec.Code, rec.Body.String())
	}
	body := taCovDecode(t, rec)
	codes, ok := body["backup_codes"].([]interface{})
	if !ok || len(codes) != 1 {
		t.Fatalf("expected one backup code, got %v", body["backup_codes"])
	}
}

func TestTaCovGetBackupCodes_DBError(t *testing.T) {
	api, mock := taCovAPI(t)
	mock.ExpectQuery(`FROM users u`).WillReturnRows(ownerRow(t, false, true))
	mock.ExpectQuery(`SELECT unnest\(backup_codes\) FROM user_totp_secrets`).
		WillReturnError(errors.New("db down"))

	rec := httptest.NewRecorder()
	api.GetBackupCodes(rec, taCovReq(t, http.MethodPost, `{"current_password":"right"}`, taCovClaims()))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", rec.Code)
	}
}

// ===========================================================================
// respondJSON / sendTOTPResponse helpers
// ===========================================================================

func TestTaCovRespondJSON_EncodeError(t *testing.T) {
	api, _ := taCovAPI(t)
	rec := httptest.NewRecorder()
	// A channel cannot be JSON-encoded; exercises the error-logging branch
	// without panicking.
	api.respondJSON(rec, make(chan int))
}

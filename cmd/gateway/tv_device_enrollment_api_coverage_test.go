package main

// Coverage tests for tv_device_enrollment_api.go. The TV device-code handlers
// touch only the database (via sqlmock); none of them shell out to an OS
// command, so they are safe to drive through httptest. All helper/test names are
// prefixed tvCov to avoid collisions with existing test helpers.

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// tvCovGateway builds a Gateway whose dbManager resolves to the supplied
// sqlmock-backed *sql.DB.
func tvCovGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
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
	}, mock
}

// tvCovWithClaims attaches authenticated JWTClaims to a request.
func tvCovWithClaims(r *http.Request, userID string) *http.Request {
	claims := &JWTClaims{UserID: userID, Email: "tv@test.com", Role: "user"}
	return r.WithContext(context.WithValue(r.Context(), ctxKeyUserClaims, claims))
}

// ===========================================================================
// Pure helpers
// ===========================================================================

func TestTvCovHumanizeTVClient(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"appletv":   "Apple TV",
		"androidtv": "Android TV",
		"":          "TV",
		"other":     "TV",
	}
	for in, want := range cases {
		if got := humanizeTVClient(in); got != want {
			t.Errorf("humanizeTVClient(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestTvCovRequestBaseURL(t *testing.T) {
	t.Parallel()

	// X-Forwarded-Proto wins.
	r := httptest.NewRequest(http.MethodGet, "http://example.test/x", nil)
	r.Header.Set("X-Forwarded-Proto", "https")
	if got := requestBaseURL(r); got != "https://example.test" {
		t.Errorf("forwarded proto: got %q", got)
	}

	// No forwarded header, no TLS -> http.
	r2 := httptest.NewRequest(http.MethodGet, "http://plain.test/x", nil)
	if got := requestBaseURL(r2); got != "http://plain.test" {
		t.Errorf("plain: got %q", got)
	}
}

func TestTvCovVerificationBaseURL(t *testing.T) {
	t.Parallel()
	// Without a config file present it returns the documented default. (We do
	// not write config/privycs.json so as not to perturb a real environment.)
	if got := tvVerificationBaseURL(); !strings.HasPrefix(got, "http") {
		t.Errorf("tvVerificationBaseURL returned non-URL: %q", got)
	}
}

// ===========================================================================
// handleTVDeviceStart
// ===========================================================================

func TestTvCovStart_BadJSON_400(t *testing.T) {
	t.Parallel()
	g, _ := tvCovGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/tv/device/start", strings.NewReader("not-json"))
	w := httptest.NewRecorder()
	g.handleTVDeviceStart(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestTvCovStart_BadClient_400(t *testing.T) {
	t.Parallel()
	g, _ := tvCovGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/tv/device/start", strings.NewReader(`{"client":"roku"}`))
	w := httptest.NewRecorder()
	g.handleTVDeviceStart(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "appletv") {
		t.Errorf("expected client validation message: %s", w.Body.String())
	}
}

func TestTvCovStart_Happy_200(t *testing.T) {
	t.Parallel()
	g, mock := tvCovGateway(t)
	mock.ExpectExec(`INSERT INTO tv_device_codes`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tv/device/start", strings.NewReader(`{"client":"appletv","app_version":"1.0"}`))
	w := httptest.NewRecorder()
	g.handleTVDeviceStart(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"device_code"`) ||
		!strings.Contains(w.Body.String(), `"user_code"`) ||
		!strings.Contains(w.Body.String(), `"verification_uri"`) {
		t.Errorf("expected enrollment payload: %s", w.Body.String())
	}
}

func TestTvCovStart_InsertError_500(t *testing.T) {
	t.Parallel()
	g, mock := tvCovGateway(t)
	// Non-duplicate error -> immediate 500 (not retried).
	mock.ExpectExec(`INSERT INTO tv_device_codes`).
		WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tv/device/start", strings.NewReader(`{"client":"androidtv"}`))
	w := httptest.NewRecorder()
	g.handleTVDeviceStart(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

// ===========================================================================
// handleTVDevicePoll
// ===========================================================================

func TestTvCovPoll_MissingDeviceCode_400(t *testing.T) {
	t.Parallel()
	g, _ := tvCovGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/tv/device/poll", strings.NewReader(`{}`))
	w := httptest.NewRecorder()
	g.handleTVDevicePoll(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestTvCovPoll_UnknownCode_400(t *testing.T) {
	t.Parallel()
	g, mock := tvCovGateway(t)
	mock.ExpectQuery(`FROM tv_device_codes WHERE device_code`).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tv/device/poll", strings.NewReader(`{"device_code":"deadbeef"}`))
	w := httptest.NewRecorder()
	g.handleTVDevicePoll(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "expired_token") {
		t.Errorf("expected expired_token error: %s", w.Body.String())
	}
}

func TestTvCovPoll_QueryError_500(t *testing.T) {
	t.Parallel()
	g, mock := tvCovGateway(t)
	mock.ExpectQuery(`FROM tv_device_codes WHERE device_code`).
		WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tv/device/poll", strings.NewReader(`{"device_code":"deadbeef"}`))
	w := httptest.NewRecorder()
	g.handleTVDevicePoll(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestTvCovPoll_Pending_428(t *testing.T) {
	t.Parallel()
	g, mock := tvCovGateway(t)
	future := time.Now().Add(5 * time.Minute)
	rows := sqlmock.NewRows([]string{"status", "issued_token", "label", "expires_at", "last_poll_at"}).
		AddRow("pending", "", "", future, nil)
	mock.ExpectQuery(`FROM tv_device_codes WHERE device_code`).WillReturnRows(rows)
	// last_poll_at update (interval enforcement)
	mock.ExpectExec(`UPDATE tv_device_codes SET last_poll_at`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tv/device/poll", strings.NewReader(`{"device_code":"abc"}`))
	w := httptest.NewRecorder()
	g.handleTVDevicePoll(w, req)

	if w.Code != http.StatusPreconditionRequired {
		t.Fatalf("want 428, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "authorization_pending") {
		t.Errorf("expected authorization_pending: %s", w.Body.String())
	}
}

func TestTvCovPoll_Approved_200(t *testing.T) {
	t.Parallel()
	g, mock := tvCovGateway(t)
	future := time.Now().Add(5 * time.Minute)
	rows := sqlmock.NewRows([]string{"status", "issued_token", "label", "expires_at", "last_poll_at"}).
		AddRow("approved", "tok-123", "Apple TV - 2026-01-01", future, nil)
	mock.ExpectQuery(`FROM tv_device_codes WHERE device_code`).WillReturnRows(rows)
	mock.ExpectExec(`UPDATE tv_device_codes SET last_poll_at`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	// consume token
	mock.ExpectExec(`UPDATE tv_device_codes SET status = 'consumed'`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tv/device/poll", strings.NewReader(`{"device_code":"abc"}`))
	w := httptest.NewRecorder()
	g.handleTVDevicePoll(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"token":"tok-123"`) {
		t.Errorf("expected token in payload: %s", w.Body.String())
	}
}

func TestTvCovPoll_Expired_400(t *testing.T) {
	t.Parallel()
	g, mock := tvCovGateway(t)
	past := time.Now().Add(-5 * time.Minute)
	rows := sqlmock.NewRows([]string{"status", "issued_token", "label", "expires_at", "last_poll_at"}).
		AddRow("pending", "", "", past, nil)
	mock.ExpectQuery(`FROM tv_device_codes WHERE device_code`).WillReturnRows(rows)
	mock.ExpectExec(`UPDATE tv_device_codes SET last_poll_at`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE tv_device_codes SET status = 'expired'`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tv/device/poll", strings.NewReader(`{"device_code":"abc"}`))
	w := httptest.NewRecorder()
	g.handleTVDevicePoll(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "expired_token") {
		t.Errorf("expected expired_token: %s", w.Body.String())
	}
}

// ===========================================================================
// handleTVDeviceApprove
// ===========================================================================

func TestTvCovApprove_NoClaims_401(t *testing.T) {
	t.Parallel()
	g, _ := tvCovGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/tv/device/approve", strings.NewReader(`{"user_code":"ABCD"}`))
	w := httptest.NewRecorder()
	g.handleTVDeviceApprove(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestTvCovApprove_MissingUserCode_400(t *testing.T) {
	t.Parallel()
	g, _ := tvCovGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/tv/device/approve", strings.NewReader(`{}`))
	req = tvCovWithClaims(req, "user-1")
	w := httptest.NewRecorder()
	g.handleTVDeviceApprove(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestTvCovApprove_CodeNotFound_404(t *testing.T) {
	t.Parallel()
	g, mock := tvCovGateway(t)
	mock.ExpectQuery(`FROM tv_device_codes`).WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tv/device/approve", strings.NewReader(`{"user_code":"ABCD-1234"}`))
	req = tvCovWithClaims(req, "user-1")
	w := httptest.NewRecorder()
	g.handleTVDeviceApprove(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Code not found") {
		t.Errorf("expected not-found message: %s", w.Body.String())
	}
}

func TestTvCovApprove_LookupError_500(t *testing.T) {
	t.Parallel()
	g, mock := tvCovGateway(t)
	mock.ExpectQuery(`FROM tv_device_codes`).WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tv/device/approve", strings.NewReader(`{"user_code":"ABCD-1234"}`))
	req = tvCovWithClaims(req, "user-1")
	w := httptest.NewRecorder()
	g.handleTVDeviceApprove(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestTvCovApprove_Expired_410(t *testing.T) {
	t.Parallel()
	g, mock := tvCovGateway(t)
	past := time.Now().Add(-5 * time.Minute)
	rows := sqlmock.NewRows([]string{"device_code", "status", "client", "expires_at"}).
		AddRow("dev-1", "pending", "appletv", past)
	mock.ExpectQuery(`FROM tv_device_codes`).WillReturnRows(rows)
	mock.ExpectExec(`UPDATE tv_device_codes SET status = 'expired'`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tv/device/approve", strings.NewReader(`{"user_code":"ABCD-1234"}`))
	req = tvCovWithClaims(req, "user-1")
	w := httptest.NewRecorder()
	g.handleTVDeviceApprove(w, req)

	if w.Code != http.StatusGone {
		t.Fatalf("want 410, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestTvCovApprove_AlreadyUsed_409(t *testing.T) {
	t.Parallel()
	g, mock := tvCovGateway(t)
	future := time.Now().Add(5 * time.Minute)
	rows := sqlmock.NewRows([]string{"device_code", "status", "client", "expires_at"}).
		AddRow("dev-1", "approved", "appletv", future)
	mock.ExpectQuery(`FROM tv_device_codes`).WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tv/device/approve", strings.NewReader(`{"user_code":"ABCD-1234"}`))
	req = tvCovWithClaims(req, "user-1")
	w := httptest.NewRecorder()
	g.handleTVDeviceApprove(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("want 409, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "already used") {
		t.Errorf("expected already-used message: %s", w.Body.String())
	}
}

// respondWithJSONError is exercised throughout the poll tests; assert its shape
// directly too.
func TestTvCovRespondWithJSONError(t *testing.T) {
	t.Parallel()
	w := httptest.NewRecorder()
	respondWithJSONError(w, http.StatusTeapot, "slow_down")
	if w.Code != http.StatusTeapot {
		t.Fatalf("want 418, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"error":"slow_down"`) {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

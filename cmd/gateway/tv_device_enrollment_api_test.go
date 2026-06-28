package main

// Security-focused characterization tests for cmd/gateway/tv_device_enrollment_api.go
// (TV / device-code pairing enrollment, RFC 8628 trimmed).
//
// These assert REAL security properties of the pairing flow rather than just
// status codes:
//   - the user_code / device_code are generated with sufficient entropy and a
//     constrained charset (TestTVUserCode_*, TestTVDeviceCode_*).
//   - an approved code hands its token over exactly once, then is consumed and
//     wiped -- a second poll must NOT re-deliver it (TestTVPoll_Approved*,
//     TestTVPoll_Consumed*).
//   - an expired pairing code is rejected by both poll and approve, and never
//     yields a credential (TestTVPoll_Expired*, TestTVApprove_Expired).
//   - polling for an unknown/garbage device_code returns an error, never a
//     usable token (TestTVPoll_UnknownCode_NoLeak).
//   - approve binds the minted token to the authenticated user_id and only
//     transitions a still-pending code (TestTVApprove_BindsAuthenticatedUser,
//     TestTVApprove_AlreadyUsed_Conflict).
//
// Default sqlmock matcher here is regexp (testutil.NewSQLMock); patterns are
// SQL substrings.

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// newTVTestGateway builds a Gateway whose dbManager is backed by sqlmock.
func newTVTestGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return &Gateway{
		dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
	}, mock
}

// tvDecodeBody decodes the JSON response body into a generic map.
func tvDecodeBody(t *testing.T, w *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var m map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
		t.Fatalf("response body is not JSON (%v): %s", err, w.Body.String())
	}
	return m
}

// withClaims injects authenticated JWT claims the way the auth middleware would.
func withClaims(r *http.Request, claims *JWTClaims) *http.Request {
	ctx := context.WithValue(r.Context(), ctxKeyUserClaims, claims)
	return r.WithContext(ctx)
}

func tvPostBody(t *testing.T, v interface{}) *bytes.Buffer {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal request body: %v", err)
	}
	return bytes.NewBuffer(b)
}

var tvUserCodeRe = regexp.MustCompile(`^[` + tvUserCodeCharset + `]{4}-[` + tvUserCodeCharset + `]{4}$`)

// ---------------------------------------------------------------------------
// Code generation entropy / charset (pure helpers, no DB)
// ---------------------------------------------------------------------------

// TestTVUserCode_EntropyAndCharset asserts the human-typed code is non-trivial:
// 8 significant chars drawn only from the unambiguous charset, grouped XXXX-XXXX.
// With a 31-char charset and 8 chars that is ~31^8 ~= 2^39.6 (~40 bits) of
// search space -- combined with the 10-minute expiry and the auth rate limiter
// on /approve, brute force is impractical. If this ever shrinks (shorter code,
// smaller charset) it weakens pairing security and this test should fail.
func TestTVUserCode_EntropyAndCharset(t *testing.T) {
	const minDistinct = 90 // generated codes must vary, not be a constant
	seen := map[string]int{}
	charsetSet := map[rune]bool{}
	for _, c := range tvUserCodeCharset {
		charsetSet[c] = true
	}
	if len(tvUserCodeCharset) < 30 {
		t.Fatalf("user-code charset too small (%d); weakens entropy", len(tvUserCodeCharset))
	}
	for _, bad := range []rune{'0', 'O', '1', 'I', 'L'} {
		if charsetSet[bad] {
			t.Errorf("charset contains visually ambiguous char %q", string(bad))
		}
	}
	if tvUserCodeLen < 8 {
		t.Fatalf("user-code length %d is too short for pairing entropy", tvUserCodeLen)
	}

	for i := 0; i < 200; i++ {
		code, err := generateTVUserCode()
		if err != nil {
			t.Fatalf("generateTVUserCode: %v", err)
		}
		if !tvUserCodeRe.MatchString(code) {
			t.Fatalf("user code %q does not match XXXX-XXXX of unambiguous charset", code)
		}
		seen[code]++
	}
	if len(seen) < minDistinct {
		t.Errorf("only %d distinct codes in 200 draws -- generator not random enough", len(seen))
	}
}

// TestTVDeviceCode_Opaque256Bit asserts the polling handle is a 256-bit (64 hex
// char) opaque token, never the short human code -- it must be unguessable.
func TestTVDeviceCode_Opaque256Bit(t *testing.T) {
	hexRe := regexp.MustCompile(`^[0-9a-f]{64}$`)
	seen := map[string]bool{}
	for i := 0; i < 100; i++ {
		dc, err := generateTVDeviceCode()
		if err != nil {
			t.Fatalf("generateTVDeviceCode: %v", err)
		}
		if !hexRe.MatchString(dc) {
			t.Fatalf("device code %q is not 64 hex chars (256-bit)", dc)
		}
		if seen[dc] {
			t.Fatalf("device code collision %q -- not random", dc)
		}
		seen[dc] = true
	}
}

func TestTVNormalizeUserCode(t *testing.T) {
	cases := map[string]string{
		"wdjb-mjht ":  "WDJBMJHT",
		" ABCD-EFGH":  "ABCDEFGH",
		"ab cd ef gh": "ABCDEFGH",
	}
	for in, want := range cases {
		if got := normalizeTVUserCode(in); got != want {
			t.Errorf("normalizeTVUserCode(%q) = %q, want %q", in, got, want)
		}
	}
}

// ---------------------------------------------------------------------------
// handleTVDeviceStart
// ---------------------------------------------------------------------------

func TestTVStart_RejectsUnknownClient(t *testing.T) {
	g, _ := newTVTestGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/tv/device/start",
		tvPostBody(t, map[string]string{"client": "smarttv"}))
	w := httptest.NewRecorder()

	g.handleTVDeviceStart(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for bad client, got %d (%s)", w.Code, w.Body.String())
	}
}

// TestTVStart_HappyPath verifies a pending row is inserted and the response
// carries a fresh device_code + user_code (never a token), with the expected
// interval/expiry surfaced for the client.
func TestTVStart_HappyPath(t *testing.T) {
	g, mock := newTVTestGateway(t)
	mock.ExpectExec(`INSERT INTO tv_device_codes`).
		WithArgs(
			sqlmock.AnyArg(), // device_code
			sqlmock.AnyArg(), // user_code (normalized)
			"appletv",
			"1.2.3",
			sqlmock.AnyArg(), // client_ip
			sqlmock.AnyArg(), // created_at
			sqlmock.AnyArg(), // expires_at
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tv/device/start",
		tvPostBody(t, map[string]string{"client": "appletv", "app_version": "1.2.3"}))
	w := httptest.NewRecorder()

	g.handleTVDeviceStart(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", w.Code, w.Body.String())
	}
	body := tvDecodeBody(t, w)
	dc, _ := body["device_code"].(string)
	uc, _ := body["user_code"].(string)
	if len(dc) != 64 {
		t.Errorf("device_code should be 64 hex chars, got %q", dc)
	}
	if !tvUserCodeRe.MatchString(uc) {
		t.Errorf("user_code %q not in expected grouped format", uc)
	}
	if _, leaked := body["token"]; leaked {
		t.Error("SECURITY: /start must never return a token")
	}
	if got := body["expires_in"]; got != float64(tvExpiresInSeconds) {
		t.Errorf("expires_in = %v, want %d", got, tvExpiresInSeconds)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet sqlmock expectations: %v", err)
	}
}

// ---------------------------------------------------------------------------
// handleTVDevicePoll
// ---------------------------------------------------------------------------

func TestTVPoll_MissingDeviceCode_400(t *testing.T) {
	g, _ := newTVTestGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/tv/device/poll",
		tvPostBody(t, map[string]string{}))
	w := httptest.NewRecorder()

	g.handleTVDevicePoll(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing device_code, got %d", w.Code)
	}
}

// TestTVPoll_UnknownCode_NoLeak: an unknown device_code must yield an error
// ("expired_token"), never a token. Prevents enumeration / blind credential
// fishing against the poll endpoint.
func TestTVPoll_UnknownCode_NoLeak(t *testing.T) {
	g, mock := newTVTestGateway(t)
	mock.ExpectQuery(`SELECT status.*FROM tv_device_codes WHERE device_code`).
		WithArgs("deadbeef").
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tv/device/poll",
		tvPostBody(t, map[string]string{"device_code": "deadbeef"}))
	w := httptest.NewRecorder()

	g.handleTVDevicePoll(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for unknown code, got %d (%s)", w.Code, w.Body.String())
	}
	body := tvDecodeBody(t, w)
	if body["error"] != "expired_token" {
		t.Errorf("expected error=expired_token, got %v", body["error"])
	}
	if _, leaked := body["token"]; leaked {
		t.Error("SECURITY: poll of unknown code leaked a token")
	}
}

// TestTVPoll_Pending_NoToken: a still-pending code returns authorization_pending
// (HTTP 428) and never a token before the user approves.
func TestTVPoll_Pending_NoToken(t *testing.T) {
	g, mock := newTVTestGateway(t)
	now := time.Now()
	rows := sqlmock.NewRows([]string{"status", "issued_token", "label", "expires_at", "last_poll_at"}).
		AddRow("pending", "", "", now.Add(5*time.Minute), nil)
	mock.ExpectQuery(`SELECT status.*FROM tv_device_codes WHERE device_code`).
		WithArgs("dc-pending").WillReturnRows(rows)
	mock.ExpectExec(`UPDATE tv_device_codes SET last_poll_at`).
		WithArgs(sqlmock.AnyArg(), "dc-pending").WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tv/device/poll",
		tvPostBody(t, map[string]string{"device_code": "dc-pending"}))
	w := httptest.NewRecorder()

	g.handleTVDevicePoll(w, req)

	if w.Code != http.StatusPreconditionRequired { // 428
		t.Fatalf("expected 428 authorization_pending, got %d (%s)", w.Code, w.Body.String())
	}
	body := tvDecodeBody(t, w)
	if body["error"] != "authorization_pending" {
		t.Errorf("expected authorization_pending, got %v", body["error"])
	}
	if _, leaked := body["token"]; leaked {
		t.Error("SECURITY: pending poll leaked a token before approval")
	}
}

// TestTVPoll_Expired_Rejected: a code whose expires_at is in the past must be
// rejected (expired_token) and marked expired -- no token regardless of status.
func TestTVPoll_Expired_Rejected(t *testing.T) {
	g, mock := newTVTestGateway(t)
	now := time.Now()
	rows := sqlmock.NewRows([]string{"status", "issued_token", "label", "expires_at", "last_poll_at"}).
		// Even an 'approved' code that has expired must not deliver its token.
		AddRow("approved", "pvcs_secrettoken", "Apple TV", now.Add(-1*time.Minute), nil)
	mock.ExpectQuery(`SELECT status.*FROM tv_device_codes WHERE device_code`).
		WithArgs("dc-expired").WillReturnRows(rows)
	mock.ExpectExec(`UPDATE tv_device_codes SET last_poll_at`).
		WithArgs(sqlmock.AnyArg(), "dc-expired").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE tv_device_codes SET status = 'expired'`).
		WithArgs("dc-expired").WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tv/device/poll",
		tvPostBody(t, map[string]string{"device_code": "dc-expired"}))
	w := httptest.NewRecorder()

	g.handleTVDevicePoll(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for expired code, got %d (%s)", w.Code, w.Body.String())
	}
	body := tvDecodeBody(t, w)
	if body["error"] != "expired_token" {
		t.Errorf("expected expired_token, got %v", body["error"])
	}
	if strings.Contains(w.Body.String(), "pvcs_secrettoken") {
		t.Error("SECURITY: expired approved code leaked its token")
	}
}

// TestTVPoll_Approved_DeliversTokenOnce: an approved code delivers its token
// once (200 + token + gateway_url), and the handler must mark it consumed and
// NULL out issued_token in the same request so it cannot be replayed.
func TestTVPoll_Approved_DeliversTokenOnce(t *testing.T) {
	g, mock := newTVTestGateway(t)
	now := time.Now()
	rows := sqlmock.NewRows([]string{"status", "issued_token", "label", "expires_at", "last_poll_at"}).
		AddRow("approved", "pvcs_thetoken", "Apple TV - 2026-06-19", now.Add(5*time.Minute), nil)
	mock.ExpectQuery(`SELECT status.*FROM tv_device_codes WHERE device_code`).
		WithArgs("dc-approved").WillReturnRows(rows)
	mock.ExpectExec(`UPDATE tv_device_codes SET last_poll_at`).
		WithArgs(sqlmock.AnyArg(), "dc-approved").WillReturnResult(sqlmock.NewResult(0, 1))
	// Single-use enforcement: status -> consumed AND issued_token -> NULL.
	mock.ExpectExec(`UPDATE tv_device_codes SET status = 'consumed', issued_token = NULL`).
		WithArgs("dc-approved").WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tv/device/poll",
		tvPostBody(t, map[string]string{"device_code": "dc-approved"}))
	w := httptest.NewRecorder()

	g.handleTVDevicePoll(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 token delivery, got %d (%s)", w.Code, w.Body.String())
	}
	body := tvDecodeBody(t, w)
	if body["token"] != "pvcs_thetoken" {
		t.Errorf("expected token delivered, got %v", body["token"])
	}
	if body["gateway_url"] == "" {
		t.Error("expected gateway_url in token delivery")
	}
	// The consume UPDATE being a queued expectation is the single-use proof.
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("SECURITY: consume UPDATE not issued (token not single-use?): %v", err)
	}
}

// TestTVPoll_Consumed_Rejected: once consumed, re-polling must NOT re-deliver a
// token -- it returns expired_token. This is the second leg of single-use.
func TestTVPoll_Consumed_Rejected(t *testing.T) {
	g, mock := newTVTestGateway(t)
	now := time.Now()
	rows := sqlmock.NewRows([]string{"status", "issued_token", "label", "expires_at", "last_poll_at"}).
		AddRow("consumed", "", "Apple TV", now.Add(5*time.Minute), nil)
	mock.ExpectQuery(`SELECT status.*FROM tv_device_codes WHERE device_code`).
		WithArgs("dc-consumed").WillReturnRows(rows)
	mock.ExpectExec(`UPDATE tv_device_codes SET last_poll_at`).
		WithArgs(sqlmock.AnyArg(), "dc-consumed").WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tv/device/poll",
		tvPostBody(t, map[string]string{"device_code": "dc-consumed"}))
	w := httptest.NewRecorder()

	g.handleTVDevicePoll(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for consumed code, got %d (%s)", w.Code, w.Body.String())
	}
	body := tvDecodeBody(t, w)
	if body["error"] != "expired_token" {
		t.Errorf("expected expired_token for consumed code, got %v", body["error"])
	}
	if _, leaked := body["token"]; leaked {
		t.Error("SECURITY: consumed code re-delivered a token (replay)")
	}
}

// TestTVPoll_SlowDown: polling faster than the minimum interval must be told to
// slow_down (429) and must NOT hand over a token even if approved.
func TestTVPoll_SlowDown(t *testing.T) {
	g, mock := newTVTestGateway(t)
	now := time.Now()
	rows := sqlmock.NewRows([]string{"status", "issued_token", "label", "expires_at", "last_poll_at"}).
		AddRow("approved", "pvcs_thetoken", "Apple TV", now.Add(5*time.Minute), now) // last_poll = now -> too fast
	mock.ExpectQuery(`SELECT status.*FROM tv_device_codes WHERE device_code`).
		WithArgs("dc-fast").WillReturnRows(rows)
	mock.ExpectExec(`UPDATE tv_device_codes SET last_poll_at`).
		WithArgs(sqlmock.AnyArg(), "dc-fast").WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tv/device/poll",
		tvPostBody(t, map[string]string{"device_code": "dc-fast"}))
	w := httptest.NewRecorder()

	g.handleTVDevicePoll(w, req)

	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 slow_down, got %d (%s)", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), "pvcs_thetoken") {
		t.Error("SECURITY: slow_down response leaked the token")
	}
}

// ---------------------------------------------------------------------------
// handleTVDeviceApprove (authenticated)
// ---------------------------------------------------------------------------

func TestTVApprove_RequiresAuth_401(t *testing.T) {
	g, _ := newTVTestGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/tv/device/approve",
		tvPostBody(t, map[string]string{"user_code": "ABCD-EFGH"}))
	// no claims injected
	w := httptest.NewRecorder()

	g.handleTVDeviceApprove(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without claims, got %d", w.Code)
	}
}

func TestTVApprove_MissingUserCode_400(t *testing.T) {
	g, _ := newTVTestGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/tv/device/approve",
		tvPostBody(t, map[string]string{}))
	req = withClaims(req, &JWTClaims{UserID: "u1", Email: "u@x.com"})
	w := httptest.NewRecorder()

	g.handleTVDeviceApprove(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing user_code, got %d", w.Code)
	}
}

func TestTVApprove_UnknownCode_404(t *testing.T) {
	g, mock := newTVTestGateway(t)
	mock.ExpectQuery(`SELECT device_code, status, client, expires_at\s+FROM tv_device_codes`).
		WithArgs("ABCDEFGH").WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tv/device/approve",
		tvPostBody(t, map[string]string{"user_code": "ABCD-EFGH"}))
	req = withClaims(req, &JWTClaims{UserID: "u1", Email: "u@x.com"})
	w := httptest.NewRecorder()

	g.handleTVDeviceApprove(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown user_code, got %d (%s)", w.Code, w.Body.String())
	}
}

// TestTVApprove_Expired: approving an expired code returns 410 Gone and must not
// mint a token.
func TestTVApprove_Expired(t *testing.T) {
	g, mock := newTVTestGateway(t)
	now := time.Now()
	mock.ExpectQuery(`SELECT device_code, status, client, expires_at\s+FROM tv_device_codes`).
		WithArgs("ABCDEFGH").
		WillReturnRows(sqlmock.NewRows([]string{"device_code", "status", "client", "expires_at"}).
			AddRow("dc1", "pending", "appletv", now.Add(-1*time.Minute)))
	mock.ExpectExec(`UPDATE tv_device_codes SET status = 'expired'`).
		WithArgs("dc1").WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tv/device/approve",
		tvPostBody(t, map[string]string{"user_code": "ABCD-EFGH"}))
	req = withClaims(req, &JWTClaims{UserID: "u1", Email: "u@x.com"})
	w := httptest.NewRecorder()

	g.handleTVDeviceApprove(w, req)

	if w.Code != http.StatusGone {
		t.Fatalf("expected 410 for expired code, got %d (%s)", w.Code, w.Body.String())
	}
}

// TestTVApprove_AlreadyUsed_Conflict: approving a code not in 'pending' state
// (e.g. already approved/consumed) returns 409 and must not re-mint a token.
func TestTVApprove_AlreadyUsed_Conflict(t *testing.T) {
	g, mock := newTVTestGateway(t)
	now := time.Now()
	mock.ExpectQuery(`SELECT device_code, status, client, expires_at\s+FROM tv_device_codes`).
		WithArgs("ABCDEFGH").
		WillReturnRows(sqlmock.NewRows([]string{"device_code", "status", "client", "expires_at"}).
			AddRow("dc1", "approved", "appletv", now.Add(5*time.Minute)))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tv/device/approve",
		tvPostBody(t, map[string]string{"user_code": "ABCD-EFGH"}))
	req = withClaims(req, &JWTClaims{UserID: "u1", Email: "u@x.com"})
	w := httptest.NewRecorder()

	g.handleTVDeviceApprove(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409 for already-used code, got %d (%s)", w.Code, w.Body.String())
	}
}

// TestTVApprove_BindsAuthenticatedUser: the happy path mints a scoped 'tv'
// api_keys row and binds the device code to the AUTHENTICATED user's id --
// asserting the bind UPDATE carries claims.UserID and only matches a still
// 'pending' row (status guard prevents racing a second approver / cross-device
// token binding).
func TestTVApprove_BindsAuthenticatedUser(t *testing.T) {
	g, mock := newTVTestGateway(t)
	now := time.Now()
	const userID = "user-42"

	mock.ExpectQuery(`SELECT device_code, status, client, expires_at\s+FROM tv_device_codes`).
		WithArgs("ABCDEFGH").
		WillReturnRows(sqlmock.NewRows([]string{"device_code", "status", "client", "expires_at"}).
			AddRow("dc1", "pending", "appletv", now.Add(5*time.Minute)))

	// createAPIKey INSERT ... RETURNING -- token scoped to the authenticated user.
	mock.ExpectQuery(`INSERT INTO api_keys`).
		WithArgs(
			userID,           // user_id -- MUST be the authenticated caller
			sqlmock.AnyArg(), // name/label
			sqlmock.AnyArg(), // key_prefix
			sqlmock.AnyArg(), // key_hash
			sqlmock.AnyArg(), // scopes
			sqlmock.AnyArg(), // expires_at
		).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "user_id", "name", "key_prefix", "scopes", "expires_at", "created_at", "updated_at",
		}).AddRow("key-1", userID, "Apple TV", "pvcs_abc", "{tv}", nil, now, now))

	// Bind UPDATE: user_id bound to the authenticated user, only when pending.
	mock.ExpectExec(`UPDATE tv_device_codes\s+SET status = 'approved', user_id = \$1, issued_token = \$2, label = \$3\s+WHERE device_code = \$4 AND status = 'pending'`).
		WithArgs(userID, sqlmock.AnyArg(), sqlmock.AnyArg(), "dc1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tv/device/approve",
		tvPostBody(t, map[string]string{"user_code": "ABCD-EFGH"}))
	req = withClaims(req, &JWTClaims{UserID: userID, Email: "u@x.com"})
	w := httptest.NewRecorder()

	g.handleTVDeviceApprove(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 approve, got %d (%s)", w.Code, w.Body.String())
	}
	body := tvDecodeBody(t, w)
	if body["ok"] != true {
		t.Errorf("expected ok=true, got %v", body["ok"])
	}
	// The approve response must NOT leak the minted token to the (web) approver;
	// only the polling TV gets it.
	if _, leaked := body["token"]; leaked {
		t.Error("SECURITY: approve response leaked the minted device token")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("SECURITY: expected token mint + user-bound UPDATE not issued: %v", err)
	}
}

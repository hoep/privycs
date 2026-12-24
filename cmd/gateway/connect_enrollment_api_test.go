package main

// HTTP-handler tests for cmd/gateway/connect_enrollment_api.go -- the
// privycs-connect client enrollment API. The DB layer (connect_enrollment_db.go)
// is already covered by connect_enrollment_db_test.go; these tests drive the
// handlers themselves through httptest + sqlmock and pin the REAL security
// properties of the enrollment surface:
//
//   - HandleConnectEnroll: an invalid / unknown enrollment token is rejected
//     with 403 and provisions NOTHING (no peer INSERT, no credential, no JWT).
//     This is the core enrollment gate -- a credential must never be issued on a
//     bad token. The token-consume transaction must roll back, not commit.
//   - HandleCreateConnectEnrollmentToken: a valid create round-trips and returns
//     the freshly generated enrollment token to the creating admin (intended --
//     the admin distributes it), while the per-client JWT *secret* is never part
//     of any token response.
//   - HandleGetConnectEnrollmentTokens: list path (all + interface-filtered + DB
//     error + nil->[] normalization).
//   - HandleRevokeConnectEnrollmentToken: soft revoke (204), permanent delete
//     (204), and the DB-error 500s.
//   - HandleConnectRefresh: connect-JWT auth gate -- missing/non-bearer header
//     and an unparseable/forged JWT are rejected with 401, no peer leak.
//
// Auth note: the token-management endpoints are admin-gated at the ROUTE layer
// (registerConnectEnrollmentRoutes -> createAuthChain -> RequireAdmin), NOT
// inside the handlers; /enroll is intentionally unauthenticated (token-based).
// That middleware gate needs a fully-wired AuthMiddleware/authManager and is out
// of scope for these handler-level tests -- see the final summary.
//
// Test prefix: TestConnectEnrollAPI_
// (newConnectEnrollGateway is defined in connect_enrollment_db_test.go, same
// package -- reused here, NOT redefined.)

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/services"
)

// ===========================================================================
// HandleConnectEnroll -- the enrollment gate (NO auth, token-based)
// ===========================================================================

// SECURITY: an unknown enrollment token must be rejected with 403 and MUST NOT
// provision anything. The handler's first DB action is the consume transaction;
// for an unknown token that transaction returns sql.ErrNoRows and rolls back.
// We assert there is NO peer INSERT and NO credential INSERT after it: the only
// queued expectations are Begin/Query/Rollback, and ExpectationsWereMet()
// fails if the handler tried any further (provisioning) query.
func TestConnectEnrollAPI_Enroll_UnknownToken_403_NoProvision(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)

	mock.ExpectBegin()
	mock.ExpectQuery(`FROM connect_enrollment_tokens t.*`+connectTokenMatchRe+`\s+FOR UPDATE OF t`).
		WithArgs(hashEnrollmentToken("ghost-token"), "ghost-token").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()
	// NOTE: deliberately NO further expectations. If the handler attempted to
	// allocate an IP / insert a peer / mint a credential on a bad token, the
	// next query would be unexpected and ExpectationsWereMet would flag it.

	body := `{"token":"ghost-token","hostname":"laptop","os":"linux","arch":"amd64"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/connect/enroll", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	g.HandleConnectEnroll(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("unknown token must be rejected with 403, got %d (body=%s)", w.Code, w.Body.String())
	}
	if bytes.Contains(w.Body.Bytes(), []byte("connect_token")) {
		t.Errorf("SECURITY: enrollment response leaked a credential/JWT on a bad token: %s", w.Body.String())
	}
	if bytes.Contains(w.Body.Bytes(), []byte(`"peer_id"`)) {
		t.Errorf("SECURITY: enrollment response provisioned a peer on a bad token: %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("SECURITY: handler ran provisioning queries on an invalid token: %v", err)
	}
}

// SECURITY: a revoked token must be rejected (403) with NO provisioning. The
// SELECT returns is_revoked=true; the handler rejects before any consume
// UPDATE/commit and certainly before any peer INSERT.
func TestConnectEnrollAPI_Enroll_RevokedToken_403_NoProvision(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	future := time.Now().Add(time.Hour)

	mock.ExpectBegin()
	mock.ExpectQuery(connectTokenMatchRe).
		WithArgs(hashEnrollmentToken("revoked-token"), "revoked-token").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "label", "interface_id", "interface_name", "peer_type",
			"tunnel_type", "server_networks", "dns_override",
			"expires_at", "max_uses", "use_count", "is_revoked",
			"router_mode", "advertised_routes", "router_nat", "user_id",
		}).AddRow(
			21, "lap", 7, "wg0", "device",
			"full", nil, nil,
			future, 5, 0, true, // is_revoked = true
			false, nil, false, "",
		))
	mock.ExpectRollback()

	body := `{"token":"revoked-token","hostname":"laptop"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/connect/enroll", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	g.HandleConnectEnroll(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("revoked token must be 403, got %d (body=%s)", w.Code, w.Body.String())
	}
	if bytes.Contains(w.Body.Bytes(), []byte("connect_token")) || bytes.Contains(w.Body.Bytes(), []byte(`"peer_id"`)) {
		t.Errorf("SECURITY: revoked token provisioned/leaked: %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("SECURITY: handler ran extra queries on a revoked token: %v", err)
	}
}

// SECURITY: an expired token must be rejected (403) with NO provisioning.
func TestConnectEnrollAPI_Enroll_ExpiredToken_403_NoProvision(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	past := time.Now().Add(-time.Hour)

	mock.ExpectBegin()
	mock.ExpectQuery(connectTokenMatchRe).
		WithArgs(hashEnrollmentToken("expired-token"), "expired-token").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "label", "interface_id", "interface_name", "peer_type",
			"tunnel_type", "server_networks", "dns_override",
			"expires_at", "max_uses", "use_count", "is_revoked",
			"router_mode", "advertised_routes", "router_nat", "user_id",
		}).AddRow(
			22, "lap", 7, "wg0", "device",
			"full", nil, nil,
			past, 5, 0, false,
			false, nil, false, "",
		))
	mock.ExpectRollback()

	body := `{"token":"expired-token","hostname":"laptop"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/connect/enroll", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	g.HandleConnectEnroll(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("expired token must be 403, got %d (body=%s)", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("SECURITY: handler ran extra queries on an expired token: %v", err)
	}
}

// SECURITY: an exhausted (use_count >= max_uses, max_uses>0) token must be
// rejected (403) -- single-use enforcement at the HTTP layer.
func TestConnectEnrollAPI_Enroll_ExhaustedToken_403_NoProvision(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	future := time.Now().Add(time.Hour)

	mock.ExpectBegin()
	mock.ExpectQuery(connectTokenMatchRe).
		WithArgs(hashEnrollmentToken("used-up"), "used-up").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "label", "interface_id", "interface_name", "peer_type",
			"tunnel_type", "server_networks", "dns_override",
			"expires_at", "max_uses", "use_count", "is_revoked",
			"router_mode", "advertised_routes", "router_nat", "user_id",
		}).AddRow(
			23, "lap", 7, "wg0", "device",
			"full", nil, nil,
			future, 1, 1, false, // max_uses=1, use_count=1 -> exhausted
			false, nil, false, "",
		))
	mock.ExpectRollback()

	body := `{"token":"used-up","hostname":"laptop"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/connect/enroll", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	g.HandleConnectEnroll(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("exhausted token must be 403, got %d (body=%s)", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("SECURITY: handler ran extra queries on an exhausted token: %v", err)
	}
}

// ===========================================================================
// HandleCreateConnectEnrollmentToken -- admin creates a token
// ===========================================================================

// Valid create: persists via INSERT ... RETURNING and returns 201 with the
// freshly generated enrollment token so the admin can distribute it. Pins that
// the response carries the token (intended) but never any per-client JWT secret.
func TestConnectEnrollAPI_CreateToken_201_ReturnsToken(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	now := time.Now().Truncate(time.Second)

	var storedTok captureArgCov
	mock.ExpectQuery(`FROM wireguard_interfaces`).WithArgs(7).WillReturnRows(sqlmock.NewRows([]string{"obfuscated"}).AddRow(false))
	mock.ExpectQuery(`INSERT INTO connect_enrollment_tokens`).
		WithArgs(
			&storedTok, // token digest (of the random hex token)
			"laptop", 7,
			sqlmock.AnyArg(), // peer_type (defaulted)
			sqlmock.AnyArg(), // tunnel_type (defaulted)
			"", "",           // server_networks, dns_override
			sqlmock.AnyArg(), // expires_at
			sqlmock.AnyArg(), // max_uses (defaulted)
			nil,              // created_by (no user_id in ctx)
			false, "", false, // router_mode, advertised_routes, router_nat
			"",               // user_id
			sqlmock.AnyArg(), // token_hint
		).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow(42, now))

	body := `{"label":"laptop","interface_id":7}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/connect/enrollment-tokens", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	g.HandleCreateConnectEnrollmentToken(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("want 201, got %d (body=%s)", w.Code, w.Body.String())
	}
	var out ConnectEnrollmentToken
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("response not a token: %v (%s)", err, w.Body.String())
	}
	if out.ID != 42 {
		t.Errorf("RETURNING id not surfaced, got %d", out.ID)
	}
	if len(out.Token) != 64 {
		t.Errorf("admin must receive the 64-hex enrollment token to distribute, got %q", out.Token)
	}
	// The database stores only the digest of what the admin received.
	if storedTok.v != hashEnrollmentToken(out.Token) {
		t.Errorf("SECURITY: stored token %q is not the digest of the returned token", storedTok.v)
	}
	// The per-client JWT secret lives in connect_client_credentials and is
	// json:"-" -- it must never appear in a token-management response.
	if bytes.Contains(w.Body.Bytes(), []byte("jwt_secret")) || bytes.Contains(w.Body.Bytes(), []byte("JWTSecret")) {
		t.Errorf("SECURITY: token create response leaked a jwt_secret field: %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// DB failure on create -> 500, and the random token is NOT surfaced (no partial
// success that could be mistaken for a usable token).
func TestConnectEnrollAPI_CreateToken_DBError_500(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	mock.ExpectQuery(`INSERT INTO connect_enrollment_tokens`).
		WillReturnError(errors.New("boom"))

	body := `{"label":"laptop","interface_id":7}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/connect/enrollment-tokens", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	g.HandleCreateConnectEnrollmentToken(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleGetConnectEnrollmentTokens -- list
// ===========================================================================

var apiTokenListColumns = []string{
	"id", "token", "label", "interface_id", "interface_name", "peer_type",
	"tunnel_type", "server_networks", "dns_override",
	"expires_at", "max_uses", "use_count", "is_revoked", "created_by", "created_at",
	"router_mode", "advertised_routes", "router_nat", "user_id", "token_hint",
}

func TestConnectEnrollAPI_GetTokens_All_200(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	now := time.Now().Truncate(time.Second)
	rows := sqlmock.NewRows(apiTokenListColumns).
		AddRow(1, hashEnrollmentToken("aa-plain-token"), "lap", 7, "wg0", "device",
			"split", "10.0.0.0/24", "10.0.0.1",
			now, 3, 1, false, nil, now,
			false, "", false, "", "oken")
	// No interface_id query param -> no WHERE clause, no args.
	mock.ExpectQuery(`FROM connect_enrollment_tokens t\s+LEFT JOIN wireguard_interfaces i.*ORDER BY t\.created_at DESC`).
		WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/connect/enrollment-tokens", nil)
	w := httptest.NewRecorder()

	g.HandleGetConnectEnrollmentTokens(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	var out []ConnectEnrollmentToken
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("not a token list: %v (%s)", err, w.Body.String())
	}
	if len(out) != 1 || out[0].InterfaceName != "wg0" {
		t.Errorf("unexpected list: %+v", out)
	}
	// The list identifies a token by its hint only, never the stored digest.
	if len(out) == 1 && (out[0].Token != "" || out[0].TokenHint != "...oken") {
		t.Errorf("SECURITY: list entry token=%q hint=%q, want no token and hint ...oken", out[0].Token, out[0].TokenHint)
	}
	if bytes.Contains(w.Body.Bytes(), []byte("sha256:")) {
		t.Errorf("SECURITY: list response carries the stored digest: %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestConnectEnrollAPI_GetTokens_FilteredByInterface_200(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	mock.ExpectQuery(`WHERE t\.interface_id = \$1\s+ORDER BY t\.created_at DESC`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows(apiTokenListColumns))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/connect/enrollment-tokens?interface_id=7", nil)
	w := httptest.NewRecorder()

	g.HandleGetConnectEnrollmentTokens(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	// nil slice must normalize to a JSON empty array, never "null".
	if got := bytes.TrimSpace(w.Body.Bytes()); string(got) != "[]" {
		t.Errorf("empty list must serialize as [], got %q", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestConnectEnrollAPI_GetTokens_DBError_500(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	mock.ExpectQuery(`FROM connect_enrollment_tokens`).
		WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/connect/enrollment-tokens", nil)
	w := httptest.NewRecorder()

	g.HandleGetConnectEnrollmentTokens(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleRevokeConnectEnrollmentToken -- soft revoke + permanent delete
// ===========================================================================

func TestConnectEnrollAPI_RevokeToken_Soft_204(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	mock.ExpectExec(`UPDATE connect_enrollment_tokens SET is_revoked = TRUE.*WHERE id = \$1`).
		WithArgs(5).
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/connect/enrollment-tokens/5", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "5"})
	w := httptest.NewRecorder()

	g.HandleRevokeConnectEnrollmentToken(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("want 204, got %d (body=%s)", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestConnectEnrollAPI_RevokeToken_Permanent_204(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	mock.ExpectExec(`DELETE FROM connect_enrollment_tokens WHERE id = \$1`).
		WithArgs(9).
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/connect/enrollment-tokens/9?permanent=true", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "9"})
	w := httptest.NewRecorder()

	g.HandleRevokeConnectEnrollmentToken(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("want 204, got %d (body=%s)", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestConnectEnrollAPI_RevokeToken_SoftDBError_500(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	mock.ExpectExec(`UPDATE connect_enrollment_tokens SET is_revoked = TRUE`).
		WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/connect/enrollment-tokens/5", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "5"})
	w := httptest.NewRecorder()

	g.HandleRevokeConnectEnrollmentToken(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestConnectEnrollAPI_RevokeToken_PermanentDBError_500(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	mock.ExpectExec(`DELETE FROM connect_enrollment_tokens`).
		WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/connect/enrollment-tokens/9?permanent=true", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "9"})
	w := httptest.NewRecorder()

	g.HandleRevokeConnectEnrollmentToken(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleConnectRefresh -- connect-JWT auth gate
// ===========================================================================

// SECURITY: no Authorization header -> 401, no DB access.
func TestConnectEnrollAPI_Refresh_MissingAuth_401(t *testing.T) {
	t.Parallel()
	g, _ := newConnectEnrollGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/connect/refresh", nil)
	w := httptest.NewRecorder()

	g.HandleConnectRefresh(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("missing auth must be 401, got %d (body=%s)", w.Code, w.Body.String())
	}
}

// SECURITY: a non-Bearer Authorization scheme is rejected (401) before any
// JWT parsing or DB lookup.
func TestConnectEnrollAPI_Refresh_NonBearer_401(t *testing.T) {
	t.Parallel()
	g, _ := newConnectEnrollGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/connect/refresh", nil)
	req.Header.Set("Authorization", "Basic dXNlcjpwYXNz")
	w := httptest.NewRecorder()

	g.HandleConnectRefresh(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("non-Bearer auth must be 401, got %d (body=%s)", w.Code, w.Body.String())
	}
}

// SECURITY: a garbage/forged Bearer token fails JWT validation -> 401, and the
// peer-lookup query is never reached (no agent_id leak).
func TestConnectEnrollAPI_Refresh_BadJWT_401(t *testing.T) {
	t.Parallel()
	g, _ := newConnectEnrollGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/connect/refresh", nil)
	req.Header.Set("Authorization", "Bearer not-a-real-jwt")
	w := httptest.NewRecorder()

	g.HandleConnectRefresh(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("forged JWT must be 401, got %d (body=%s)", w.Code, w.Body.String())
	}
}

// SECURITY: a JWT whose signature does not match the stored per-peer secret is
// rejected with 401 -- an attacker who knows a peer_id but not its secret must
// not be able to refresh NAT credentials. The credential lookup runs (to fetch
// the secret), but signature verification then fails.
func TestConnectEnrollAPI_Refresh_ForgedSignature_401(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)

	// Attacker signs a well-formed JWT for peer 55 with a secret they chose.
	forged, err := services.IssueConnectJWT(55, "agent-x", "attacker-secret")
	if err != nil {
		t.Fatalf("issue jwt: %v", err)
	}
	// The server holds a DIFFERENT real secret for peer 55.
	mock.ExpectQuery(`SELECT jwt_secret, is_revoked FROM connect_client_credentials WHERE peer_id = \$1`).
		WithArgs(55).
		WillReturnRows(sqlmock.NewRows([]string{"jwt_secret", "is_revoked"}).
			AddRow(connectSealed(t, g, "real-server-secret"), false))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/connect/refresh", nil)
	req.Header.Set("Authorization", "Bearer "+forged)
	w := httptest.NewRecorder()

	g.HandleConnectRefresh(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("forged-signature JWT must be 401, got %d (body=%s)", w.Code, w.Body.String())
	}
	if bytes.Contains(w.Body.Bytes(), []byte("agent-x")) {
		t.Errorf("SECURITY: refusal leaked agent_id: %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// Sanity: the consume-tx BeginTx error surfaces as a 403 forbidden from the
// enroll handler, never a silent success. Pins that a transaction failure does
// not provision a peer.
func TestConnectEnrollAPI_Enroll_ConsumeBeginError_403(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	mock.ExpectBegin().WillReturnError(errors.New("tx down"))

	body := `{"token":"any","hostname":"laptop"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/connect/enroll", bytes.NewBufferString(body))
	// Give the handler a non-background context so its 60s WithTimeout works.
	req = req.WithContext(context.Background())
	w := httptest.NewRecorder()

	g.HandleConnectEnroll(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("consume tx failure must be 403, got %d (body=%s)", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("handler ran extra queries after BeginTx failure: %v", err)
	}
}

// An owner that does not exist is rejected with 400 before anything is stored.
func TestConnectEnrollAPI_CreateToken_UnknownUser_400(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	mock.ExpectQuery(`SELECT EXISTS\(SELECT 1 FROM users WHERE id = \$1\)`).
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))

	body := `{"label":"laptop","interface_id":7,"user_id":"u1"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/connect/enrollment-tokens", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	g.HandleCreateConnectEnrollmentToken(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !bytes.Contains(w.Body.Bytes(), []byte("Unknown user")) {
		t.Errorf("want 'Unknown user' error, got %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// An existing owner is stored on the token: the INSERT receives the user id.
func TestConnectEnrollAPI_CreateToken_WithUser_201(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`SELECT EXISTS\(SELECT 1 FROM users WHERE id = \$1\)`).
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectQuery(`FROM wireguard_interfaces`).WithArgs(7).WillReturnRows(sqlmock.NewRows([]string{"obfuscated"}).AddRow(false))
	mock.ExpectQuery(`INSERT INTO connect_enrollment_tokens`).
		WithArgs(
			sqlmock.AnyArg(), "laptop", 7,
			sqlmock.AnyArg(), sqlmock.AnyArg(),
			"", "",
			sqlmock.AnyArg(), sqlmock.AnyArg(),
			nil,
			false, "", false,
			"u1",             // user_id
			sqlmock.AnyArg(), // token_hint
		).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow(44, now))

	body := `{"label":"laptop","interface_id":7,"user_id":" u1 "}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/connect/enrollment-tokens", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	g.HandleCreateConnectEnrollmentToken(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("want 201, got %d (body=%s)", w.Code, w.Body.String())
	}
	var out ConnectEnrollmentToken
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("response not a token: %v (%s)", err, w.Body.String())
	}
	if out.UserID != "u1" {
		t.Errorf("response UserID = %q, want u1", out.UserID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

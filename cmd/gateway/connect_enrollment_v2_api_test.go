package main

// HTTP-handler tests for cmd/gateway/connect_enrollment_v2_api.go -- the
// privycs-connect MULTI-PROTOCOL (v2) enrollment API. v2 differs from v1
// (connect_enrollment_api.go) by returning WireGuard + OpenVPN + IPSec configs
// in a single response so a client can switch protocols without re-enrolling.
// The token/credential flow is otherwise identical: the SAME
// ValidateAndConsumeConnectToken single-use gate runs first, and ONLY a valid,
// unexpired, not-revoked, not-exhausted token is consumed and may provision a
// peer + mint a per-client JWT credential.
//
// These tests pin the REAL security properties of the v2 surface:
//
//   - HandleConnectEnrollV2: an invalid / unknown / revoked / expired /
//     exhausted enrollment token is rejected with 403 and provisions NOTHING.
//     The handler's first DB action is the consume transaction; for a bad token
//     it rolls back and NO further (provisioning) query runs. We assert that via
//     sqlmock ExpectationsWereMet -- if the handler allocated an IP / inserted a
//     peer / minted a credential on a bad token, an unexpected query would flag
//     it. We also assert the response body never carries a peer_id / connect
//     token (no credential leak on a bad token).
//     The full enroll SUCCESS path is SKIPPED: it needs WG agent keygen, an agent
//     WebSocket (SendCommandAndWait), GeoIP, NAT-traversal and many more queries
//     wired through a live agent -- out of scope for a sqlmock handler test. We
//     DO cover the post-consume "interface not found" branch, which proves the
//     token is consumed (committed) BEFORE the WireGuard interface load, then the
//     load failing aborts with 500 -- i.e. a valid token reaches provisioning,
//     an invalid one never does.
//
//   - HandleConnectGetConfig: connect-JWT auth gate. missing / non-Bearer /
//     forged-signature Authorization is rejected with 401 and the peer-config
//     queries never run (no agent_id / key leak). With a VALID JWT: a missing
//     protocol path-var is 400, an unknown peer is 404, and an unsupported
//     protocol is 400 -- all without leaking another client's config.
//
//   - HandleConnectEnrollQR: input validation (bad body, missing
//     label/interface_id -> 400) and the happy path (token INSERT ... RETURNING
//     -> 201 with a QR PNG + the enrollment URL). Pins that the QR response
//     carries the enrollment token (intended -- the admin distributes it) but
//     NEVER a per-client jwt_secret.
//
//   - HandleConnectGetGateways: the multi-gateway list. SECURITY FLAG: a request
//     with NO Authorization header still receives the full gateway list (the
//     P0-1 "WOULD-REJECT" Phase-A observation in the handler logs-only and
//     FALLS THROUGH). The test documents this as the CURRENT behaviour and flags
//     it; it does NOT bake in a buggy "must succeed" as a security guarantee.
//
// Auth note: like v1, the management endpoints (enroll/qr, config) are wired at
// the ROUTE layer; /enroll/v2 is intentionally unauthenticated (token-based).
// HandleConnectGetConfig enforces the connect-JWT itself (tested here).
//
// Test prefix: TestConnectEnrollV2API_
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

// connectConsumeSelectColumns is the 12-column projection of the
// ValidateAndConsumeConnectToken SELECT ... FOR UPDATE OF t (mirrors
// connect_enrollment_db_test.go's list; redeclared locally with a v2-prefixed
// name to avoid colliding with that file's package-level var).
var v2ConsumeSelectColumns = []string{
	"id", "label", "interface_id", "interface_name", "peer_type",
	"tunnel_type", "server_networks", "dns_override",
	"expires_at", "max_uses", "use_count", "is_revoked",
	"router_mode", "advertised_routes", "router_nat", "user_id",
}

// ===========================================================================
// HandleConnectEnrollV2 -- the multi-protocol enrollment gate (NO auth)
// ===========================================================================

// A malformed JSON body is rejected with 400 and never touches the DB: the
// token gate is bypassed for a body that cannot even be decoded.
func TestConnectEnrollV2API_Enroll_BadBody_400_NoDB(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	// No DB expectations queued: any query would be unexpected.

	req := httptest.NewRequest(http.MethodPost, "/api/v1/connect/enroll/v2", bytes.NewBufferString("{not json"))
	w := httptest.NewRecorder()

	g.HandleConnectEnrollV2(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("malformed body must be 400, got %d (body=%s)", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("malformed body must not run any query: %v", err)
	}
}

// An empty token is rejected with 400 before the consume transaction: no token
// means no DB access at all.
func TestConnectEnrollV2API_Enroll_MissingToken_400_NoDB(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)

	body := `{"token":"","hostname":"laptop","os":"linux","arch":"amd64"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/connect/enroll/v2", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	g.HandleConnectEnrollV2(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("missing token must be 400, got %d (body=%s)", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("missing token must not run any query: %v", err)
	}
}

// SECURITY: an unknown enrollment token is rejected with 403 and MUST NOT
// provision anything. The consume SELECT returns sql.ErrNoRows and the tx rolls
// back; deliberately NO further expectations are queued, so any IP allocation /
// peer INSERT / credential mint would be an unexpected query and fail
// ExpectationsWereMet. The response must not leak a peer_id or connect token.
func TestConnectEnrollV2API_Enroll_UnknownToken_403_NoProvision(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)

	mock.ExpectBegin()
	mock.ExpectQuery(`FROM connect_enrollment_tokens t.*`+connectTokenMatchRe+`\s+FOR UPDATE OF t`).
		WithArgs(hashEnrollmentToken("ghost-token"), "ghost-token").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()

	body := `{"token":"ghost-token","hostname":"laptop","os":"linux","arch":"amd64"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/connect/enroll/v2", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	g.HandleConnectEnrollV2(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("unknown token must be 403, got %d (body=%s)", w.Code, w.Body.String())
	}
	if bytes.Contains(w.Body.Bytes(), []byte("connect_token")) {
		t.Errorf("SECURITY: v2 enroll leaked a credential/JWT on a bad token: %s", w.Body.String())
	}
	if bytes.Contains(w.Body.Bytes(), []byte(`"peer_id"`)) {
		t.Errorf("SECURITY: v2 enroll provisioned a peer on a bad token: %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("SECURITY: handler ran provisioning queries on an invalid token: %v", err)
	}
}

// SECURITY: a revoked token (is_revoked=true) is rejected (403) with NO
// provisioning -- the handler rejects after the locking SELECT and before any
// consume UPDATE / peer INSERT.
func TestConnectEnrollV2API_Enroll_RevokedToken_403_NoProvision(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	future := time.Now().Add(time.Hour)

	mock.ExpectBegin()
	mock.ExpectQuery(connectTokenMatchRe).
		WithArgs(hashEnrollmentToken("revoked-token"), "revoked-token").
		WillReturnRows(sqlmock.NewRows(v2ConsumeSelectColumns).AddRow(
			31, "lap", 7, "wg0", "device",
			"full", nil, nil,
			future, 5, 0, true, // is_revoked = true
			false, nil, false, "",
		))
	mock.ExpectRollback()

	body := `{"token":"revoked-token","hostname":"laptop"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/connect/enroll/v2", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	g.HandleConnectEnrollV2(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("revoked token must be 403, got %d (body=%s)", w.Code, w.Body.String())
	}
	if bytes.Contains(w.Body.Bytes(), []byte("connect_token")) || bytes.Contains(w.Body.Bytes(), []byte(`"peer_id"`)) {
		t.Errorf("SECURITY: revoked token provisioned/leaked in v2: %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("SECURITY: handler ran extra queries on a revoked token: %v", err)
	}
}

// SECURITY: an expired token (expires_at in the past) is rejected (403) with NO
// provisioning.
func TestConnectEnrollV2API_Enroll_ExpiredToken_403_NoProvision(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	past := time.Now().Add(-time.Hour)

	mock.ExpectBegin()
	mock.ExpectQuery(connectTokenMatchRe).
		WithArgs(hashEnrollmentToken("expired-token"), "expired-token").
		WillReturnRows(sqlmock.NewRows(v2ConsumeSelectColumns).AddRow(
			32, "lap", 7, "wg0", "device",
			"full", nil, nil,
			past, 5, 0, false,
			false, nil, false, "",
		))
	mock.ExpectRollback()

	body := `{"token":"expired-token","hostname":"laptop"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/connect/enroll/v2", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	g.HandleConnectEnrollV2(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("expired token must be 403, got %d (body=%s)", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("SECURITY: handler ran extra queries on an expired token: %v", err)
	}
}

// SECURITY: an exhausted token (use_count >= max_uses, max_uses>0) is rejected
// (403) -- single-use enforcement at the v2 enrollment layer.
func TestConnectEnrollV2API_Enroll_ExhaustedToken_403_NoProvision(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	future := time.Now().Add(time.Hour)

	mock.ExpectBegin()
	mock.ExpectQuery(connectTokenMatchRe).
		WithArgs(hashEnrollmentToken("used-up"), "used-up").
		WillReturnRows(sqlmock.NewRows(v2ConsumeSelectColumns).AddRow(
			33, "lap", 7, "wg0", "device",
			"full", nil, nil,
			future, 1, 1, false, // max_uses=1, use_count=1 -> exhausted
			false, nil, false, "",
		))
	mock.ExpectRollback()

	body := `{"token":"used-up","hostname":"laptop"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/connect/enroll/v2", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	g.HandleConnectEnrollV2(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("exhausted token must be 403, got %d (body=%s)", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("SECURITY: handler ran extra queries on an exhausted token: %v", err)
	}
}

// SECURITY / single-use: a VALID token IS consumed (use_count incremented inside
// the SAME locked transaction and committed) BEFORE the WireGuard interface is
// loaded. We let the interface load fail (no row) so the handler aborts with 500
// right after consumption -- proving the order: a valid token reaches the
// provisioning stage (the consume commits), while every invalid-token test above
// rolls back and never gets here. This pins single-use: the consume UPDATE +
// COMMIT runs exactly once for a good token, then provisioning begins.
func TestConnectEnrollV2API_Enroll_ValidTokenConsumed_ThenInterfaceMissing_500(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	future := time.Now().Add(time.Hour)

	mock.ExpectBegin()
	mock.ExpectQuery(connectTokenMatchRe).
		WithArgs(hashEnrollmentToken("good-token"), "good-token").
		WillReturnRows(sqlmock.NewRows(v2ConsumeSelectColumns).AddRow(
			34, "lap", 7, "wg0", "device",
			"full", nil, nil,
			future, 5, 0, false,
			false, nil, false, "",
		))
	// Single-use consumption MUST happen in the same tx as the locking SELECT.
	mock.ExpectExec(`UPDATE connect_enrollment_tokens SET use_count = use_count \+ 1.*WHERE id = \$1`).
		WithArgs(34).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	// AFTER the token is consumed, the handler loads the WG interface. We make
	// that fail so it aborts with 500 before any peer is provisioned.
	mock.ExpectQuery(`SELECT agent_id, interface_name, COALESCE\(address.*FROM wireguard_interfaces\s+WHERE id = \$1`).
		WithArgs(7).
		WillReturnError(sql.ErrNoRows)

	body := `{"token":"good-token","hostname":"laptop","os":"linux","arch":"amd64"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/connect/enroll/v2", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	g.HandleConnectEnrollV2(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("valid token + missing interface must be 500, got %d (body=%s)", w.Code, w.Body.String())
	}
	// No peer was created -> no peer_id / connect token surfaced.
	if bytes.Contains(w.Body.Bytes(), []byte(`"peer_id"`)) || bytes.Contains(w.Body.Bytes(), []byte("connect_token")) {
		t.Errorf("SECURITY: aborted enroll still surfaced peer/credential: %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expected consume(commit)+interface-load order: %v", err)
	}
}

// Sanity: a BeginTx failure on the consume transaction surfaces as 403 (never a
// silent success), and no provisioning runs.
func TestConnectEnrollV2API_Enroll_ConsumeBeginError_403(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	mock.ExpectBegin().WillReturnError(errors.New("tx down"))

	body := `{"token":"any","hostname":"laptop"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/connect/enroll/v2", bytes.NewBufferString(body))
	req = req.WithContext(context.Background())
	w := httptest.NewRecorder()

	g.HandleConnectEnrollV2(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("consume tx failure must be 403, got %d (body=%s)", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("handler ran extra queries after BeginTx failure: %v", err)
	}
}

// ===========================================================================
// HandleConnectGetConfig -- connect-JWT auth gate + protocol routing
// ===========================================================================

// SECURITY: no Authorization header -> 401, no DB access.
func TestConnectEnrollV2API_GetConfig_MissingAuth_401(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/connect/config/wireguard", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard"})
	w := httptest.NewRecorder()

	g.HandleConnectGetConfig(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("missing auth must be 401, got %d (body=%s)", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unauth request must not run any query: %v", err)
	}
}

// SECURITY: a non-Bearer scheme is rejected (401) before any JWT/DB work.
func TestConnectEnrollV2API_GetConfig_NonBearer_401(t *testing.T) {
	t.Parallel()
	g, _ := newConnectEnrollGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/connect/config/wireguard", nil)
	req.Header.Set("Authorization", "Basic dXNlcjpwYXNz")
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard"})
	w := httptest.NewRecorder()

	g.HandleConnectGetConfig(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("non-Bearer auth must be 401, got %d (body=%s)", w.Code, w.Body.String())
	}
}

// SECURITY: a garbage/unparseable Bearer token fails JWT validation -> 401, and
// the peer-config lookup never runs (no config leak).
func TestConnectEnrollV2API_GetConfig_GarbageJWT_401(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/connect/config/wireguard", nil)
	req.Header.Set("Authorization", "Bearer not-a-real-jwt")
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard"})
	w := httptest.NewRecorder()

	g.HandleConnectGetConfig(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("garbage JWT must be 401, got %d (body=%s)", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("forged-JWT request must not run a config query: %v", err)
	}
}

// SECURITY: a JWT whose signature does not match the stored per-peer secret is
// rejected with 401. An attacker who knows a peer_id but not its secret must not
// retrieve that peer's config. The credential lookup runs (to fetch the secret),
// signature verification then fails, and NO peer/agent config is read or leaked.
func TestConnectEnrollV2API_GetConfig_ForgedSignature_401_NoConfigLeak(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)

	forged, err := services.IssueConnectJWT(55, "agent-secret-x", "attacker-secret")
	if err != nil {
		t.Fatalf("issue jwt: %v", err)
	}
	mock.ExpectQuery(`SELECT jwt_secret, is_revoked FROM connect_client_credentials WHERE peer_id = \$1`).
		WithArgs(55).
		WillReturnRows(sqlmock.NewRows([]string{"jwt_secret", "is_revoked"}).
			AddRow(connectSealed(t, g, "real-server-secret"), false))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/connect/config/wireguard", nil)
	req.Header.Set("Authorization", "Bearer "+forged)
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard"})
	w := httptest.NewRecorder()

	g.HandleConnectGetConfig(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("forged-signature JWT must be 401, got %d (body=%s)", w.Code, w.Body.String())
	}
	if bytes.Contains(w.Body.Bytes(), []byte("agent-secret-x")) {
		t.Errorf("SECURITY: refusal leaked agent_id: %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// With a VALID JWT but an empty protocol path-var, the handler returns 400 after
// the peer->interface lookup (the peer is valid; the protocol selector is not).
func TestConnectEnrollV2API_GetConfig_ValidJWT_MissingProtocol_400(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	secret := "0123456789abcdef0123456789abcdef"
	tok, err := services.IssueConnectJWT(60, "agent-1", secret)
	if err != nil {
		t.Fatalf("issue jwt: %v", err)
	}
	expectValidConnectJWT(mock, 60, secret)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/connect/config/", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	req = mux.SetURLVars(req, map[string]string{"protocol": ""}) // empty path var
	w := httptest.NewRecorder()

	g.HandleConnectGetConfig(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("empty protocol must be 400, got %d (body=%s)", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// With a VALID JWT but the peer->interface lookup returning no row, the handler
// returns 404 "peer not found" -- a valid credential for a deleted peer cannot
// retrieve a config.
func TestConnectEnrollV2API_GetConfig_ValidJWT_PeerNotFound_404(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	secret := "0123456789abcdef0123456789abcdef"
	tok, err := services.IssueConnectJWT(61, "agent-1", secret)
	if err != nil {
		t.Fatalf("issue jwt: %v", err)
	}
	expectValidConnectJWT(mock, 61, secret)
	// peer->agent/interface lookup misses.
	mock.ExpectQuery(`SELECT i\.agent_id, p\.interface_id FROM wireguard_peers p\s+JOIN wireguard_interfaces i.*WHERE p\.id = \$1`).
		WithArgs(61).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/connect/config/wireguard", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard"})
	w := httptest.NewRecorder()

	g.HandleConnectGetConfig(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("missing peer must be 404, got %d (body=%s)", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// With a VALID JWT and a found peer, an unsupported protocol selector is 400 --
// the protocol switch surface rejects unknown protocols, not silently falls back.
func TestConnectEnrollV2API_GetConfig_ValidJWT_UnsupportedProtocol_400(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	secret := "0123456789abcdef0123456789abcdef"
	tok, err := services.IssueConnectJWT(62, "agent-1", secret)
	if err != nil {
		t.Fatalf("issue jwt: %v", err)
	}
	expectValidConnectJWT(mock, 62, secret)
	mock.ExpectQuery(`SELECT i\.agent_id, p\.interface_id FROM wireguard_peers p\s+JOIN wireguard_interfaces i.*WHERE p\.id = \$1`).
		WithArgs(62).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id", "interface_id"}).AddRow("agent-1", 7))
	// resolveServerEndpoint may read agent config; it is best-effort and falls
	// back to the request host on a miss, so we allow (but don't require) it.
	mock.MatchExpectationsInOrder(false)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/connect/config/telepathy", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	req = mux.SetURLVars(req, map[string]string{"protocol": "telepathy"})
	w := httptest.NewRecorder()

	g.HandleConnectGetConfig(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("unsupported protocol must be 400, got %d (body=%s)", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleConnectEnrollQR -- admin QR-token creation
// ===========================================================================

// Malformed body -> 400, no DB.
func TestConnectEnrollV2API_EnrollQR_BadBody_400(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/connect/enroll/qr", bytes.NewBufferString("{nope"))
	w := httptest.NewRecorder()

	g.HandleConnectEnrollQR(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("bad body must be 400, got %d (body=%s)", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("bad body must not run any query: %v", err)
	}
}

// Missing label / interface_id -> 400 before any token is created.
func TestConnectEnrollV2API_EnrollQR_MissingFields_400(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	// label present but interface_id <= 0
	body := `{"label":"laptop","interface_id":0}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/connect/enroll/qr", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	g.HandleConnectEnrollQR(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("missing interface_id must be 400, got %d (body=%s)", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("invalid request must not create a token: %v", err)
	}
}

// Happy path: a token is INSERTed (with defaults applied) and a QR PNG + the
// enrollment URL are returned (201). Pins that the QR response carries the
// enrollment token (intended -- admin distributes it) but NEVER a jwt_secret.
func TestConnectEnrollV2API_EnrollQR_Happy_201_NoSecretLeak(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	now := time.Now().Truncate(time.Second)

	mock.ExpectQuery(`INSERT INTO connect_enrollment_tokens`).
		WithArgs(
			sqlmock.AnyArg(), // token (random hex)
			"laptop", 7,
			sqlmock.AnyArg(), // peer_type (defaulted -> connect_client)
			sqlmock.AnyArg(), // tunnel_type (defaulted -> full)
			"", "",           // server_networks, dns_override
			sqlmock.AnyArg(), // expires_at (defaulted -> +24h)
			sqlmock.AnyArg(), // max_uses (defaulted -> 1)
			nil,              // created_by (no user_id in ctx)
			false, "", false, // router_mode, advertised_routes, router_nat (QR = no router mode)
			"",               // user_id
			sqlmock.AnyArg(), // token_hint
		).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow(101, now))

	body := `{"label":"laptop","interface_id":7}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/connect/enroll/qr", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	g.HandleConnectEnrollQR(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("want 201, got %d (body=%s)", w.Code, w.Body.String())
	}
	var out ConnectQREnrollmentResponse
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("response not a QR enrollment: %v (%s)", err, w.Body.String())
	}
	if len(out.Token) != 64 {
		t.Errorf("admin must receive the 64-hex enrollment token, got %q", out.Token)
	}
	if !bytes.HasPrefix([]byte(out.QRCodeBase64), []byte("data:image/png;base64,")) {
		t.Errorf("QR code must be a base64 PNG data URI, got %.40q", out.QRCodeBase64)
	}
	if !bytes.Contains([]byte(out.QRCodeURL), []byte("privycs://enroll")) || !bytes.Contains([]byte(out.QRCodeURL), []byte(out.Token)) {
		t.Errorf("enroll URL must embed the token: %q", out.QRCodeURL)
	}
	if bytes.Contains(w.Body.Bytes(), []byte("jwt_secret")) || bytes.Contains(w.Body.Bytes(), []byte("JWTSecret")) {
		t.Errorf("SECURITY: QR response leaked a jwt_secret field: %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// DB failure on token create -> 500, and no token/QR is surfaced (no partial
// success that could be mistaken for a usable token).
func TestConnectEnrollV2API_EnrollQR_DBError_500(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	mock.ExpectQuery(`INSERT INTO connect_enrollment_tokens`).
		WillReturnError(errors.New("boom"))

	body := `{"label":"laptop","interface_id":7}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/connect/enroll/qr", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	g.HandleConnectEnrollQR(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
	if bytes.Contains(w.Body.Bytes(), []byte("privycs://enroll")) {
		t.Errorf("SECURITY: failed create still surfaced an enroll URL: %s", w.Body.String())
	}
}

// ===========================================================================
// HandleConnectGetGateways -- multi-gateway list
// ===========================================================================

// SECURITY FLAG (P0-1, severity HIGH -- documented, NOT masked): a request with
// NO Authorization header still receives the full gateway list. The handler logs
// a "WOULD-REJECT[P0-1]" Phase-A marker and FALLS THROUGH unauthenticated. This
// test pins the CURRENT (intentionally-unenforced) behaviour so that when Phase
// B flips to enforcement (must become 401), this test FAILS and forces a review.
// It does NOT assert that unauthenticated access is correct -- the doc comment
// and the explicit flag are the record.
func TestConnectEnrollV2API_GetGateways_NoAuth_StillReturnsList_P0Flag(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	// ListActive returns an empty set -> no per-agent protocol queries fire.
	//
	// This expectation used to pin `FROM agents a LEFT JOIN agent_configurations
	// ac ... WHERE a.is_active = true`. There is no `agents` table, so ListActive
	// failed on every call and this endpoint could never have returned a gateway.
	// Re-pointed at the corrected query (agent_configurations, status = 'active').
	// The P0-1 security assertion below is unchanged -- it is what this test is for.
	mock.ExpectQuery(`FROM agent_configurations\s+WHERE status = 'active'`).
		WillReturnRows(sqlmock.NewRows([]string{
			"agent_id", "display_name", "public_fqdn", "public_ipv4", "country_code",
		}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/connect/gateways", nil)
	// Deliberately NO Authorization header.
	w := httptest.NewRecorder()

	g.HandleConnectGetGateways(w, req)

	// CURRENT behaviour: 200 with an (empty) JSON array. Phase B should make
	// this 401 -- when it does, update this expectation.
	if w.Code != http.StatusOK {
		// If this becomes 401, the P0-1 gap was closed (good) -- flip the test.
		t.Fatalf("P0-1: current behaviour is 200 for unauth; got %d (body=%s) -- if now 401, enforcement landed, update test", w.Code, w.Body.String())
	}
	if got := bytes.TrimSpace(w.Body.Bytes()); string(got) != "[]" {
		t.Errorf("empty gateway list must serialize as [], got %q", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
	t.Logf("SECURITY[P0-1, HIGH]: GET /connect/gateways serves the full list with NO Authorization header (Phase-A log-only WOULD-REJECT). Unauthenticated enumeration of every active gateway (agent_id/FQDN/IPv4/country/protocols). Enforcement deferred to Phase B.")
}

// A garbage Bearer token (no valid connect JWT AND no user_id in ctx) is rejected
// with 401 -- the one path the handler DOES enforce today.
func TestConnectEnrollV2API_GetGateways_BadBearer_NoUserCtx_401(t *testing.T) {
	t.Parallel()
	g, _ := newConnectEnrollGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/connect/gateways", nil)
	req.Header.Set("Authorization", "Bearer not-a-real-jwt")
	w := httptest.NewRecorder()

	g.HandleConnectGetGateways(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("bad Bearer with no user ctx must be 401, got %d (body=%s)", w.Code, w.Body.String())
	}
}

// DB failure (nil slice + error) on the gateway query -> 500.
//
// The expectation used to pin the dead `agents` table. That made this test pass
// for the wrong reason: the mock never matched the real statement, and sqlmock's
// "no matching expectation" error was itself the error that produced the 500. It
// now pins the corrected query, so the 500 is driven by the injected failure.
func TestConnectEnrollV2API_GetGateways_DBError_500(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	mock.ExpectQuery(`FROM agent_configurations`).
		WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/connect/gateways", nil)
	w := httptest.NewRecorder()

	g.HandleConnectGetGateways(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("query failure must be 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

// ===========================================================================
// helpers
// ===========================================================================

// expectValidConnectJWT queues the two queries ValidateConnectClientJWT runs for
// a VALID token: the credential lookup (returns the real secret, not revoked)
// and the best-effort last_used_at touch.
func expectValidConnectJWT(mock sqlmock.Sqlmock, peerID int, secret string) {
	mock.ExpectQuery(`SELECT jwt_secret, is_revoked FROM connect_client_credentials WHERE peer_id = \$1`).
		WithArgs(peerID).
		WillReturnRows(sqlmock.NewRows([]string{"jwt_secret", "is_revoked"}).AddRow(secret, false))
	mock.ExpectExec(`UPDATE connect_client_credentials SET last_used_at = NOW\(\) WHERE peer_id = \$1`).
		WithArgs(peerID).
		WillReturnResult(sqlmock.NewResult(0, 1))
}

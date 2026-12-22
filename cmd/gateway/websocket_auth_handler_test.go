package main

// Security-focused unit tests for cmd/gateway/websocket_auth_handler.go.
//
// SCOPE: the file's authentication DECISION function is
// Gateway.validateJWTToken(token) bool. That is the gate handleAgentAuth()
// consults (line 67) before flipping agent.Authenticated = true. The full
// handleAgentAuth() / handleAgentEnrollment() flows require a live
// *websocket.Conn upgrade plus an avalanche of post-auth goroutines
// (sendOverlayPeersToAgent, DNS/routing/suricata sync, RegisterAgent...) that
// cannot be isolated in a unit test, so those are intentionally NOT exercised
// here -- they carry no auth decision of their own. validateJWTToken is THE
// security boundary and is tested directly.
//
// These tests assert REAL security properties and FAIL CLOSED expectations:
//   - a valid per-agent JWT authenticates (true).
//   - empty / garbage / expired / wrong-secret tokens are REJECTED (false).
//   - the legacy "agent-token-" prefix is REJECTED (P0-2 bypass stays closed).
//   - a token minted with agent A's secret but claiming to be agent B does NOT
//     authenticate (no cross-agent impersonation): the gateway looks up B's
//     credential and the signature fails to verify.
//   - dbManager == nil fails CLOSED (no legacy fallback).
//
// Tokens are minted with the SAME issueAgentJWT helper the production code
// uses, and the agent_credentials lookup is driven with go-sqlmock so genuine
// HMAC signature verification runs. No production .go file is modified.

import (
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/golang-jwt/jwt/v4"
	"github.com/hoep/privycs/pkg/testutil"
)

// waCredColumns mirrors the SELECT in ValidateAgentJWT:
//
//	SELECT jwt_secret, is_revoked FROM agent_credentials WHERE agent_id = $1
var waCredColumns = []string{"jwt_secret", "is_revoked"}

// newWAGatewayWithMockDB builds a Gateway whose dbManager.GetDB() returns the
// sqlmock-backed *sql.DB, so validateJWTToken's Strategy-1 per-agent JWT path
// runs against controllable agent_credentials rows. All fields are unexported
// but reachable because the test lives in package main.
func newWAGatewayWithMockDB(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	g := &Gateway{
		dbManager: &DatabaseManager{
			connectionPool: &ConnectionPoolManager{currentDB: db},
		},
		agentKeyManager: NewAgentKeyManager(nil, "test-master-key"),
	}
	return g, mock
}

// waSealed returns secret as agent_credentials.jwt_secret holds it: sealed
// with the gateway's master key.
func waSealed(t *testing.T, g *Gateway, secret string) string {
	t.Helper()
	sealed, err := g.agentKeyManager.EncryptKey(secret)
	if err != nil {
		t.Fatalf("EncryptKey: %v", err)
	}
	return sealed
}

// mintAgentJWT produces a real HS256 agent JWT exactly as the gateway would,
// using a throwaway EnrollmentService (issueAgentJWT is pure / no DB).
func mintAgentJWT(t *testing.T, agentID, location, secret string) string {
	t.Helper()
	tok, err := (&EnrollmentService{}).issueAgentJWT(agentID, location, secret)
	if err != nil {
		t.Fatalf("issueAgentJWT: %v", err)
	}
	return tok
}

// ---------------------------------------------------------------------------
// Positive: a valid per-agent JWT authenticates and binds the right agent_id.
// ---------------------------------------------------------------------------

func TestWAValidateJWT_ValidAgentToken_Authenticates(t *testing.T) {
	g, mock := newWAGatewayWithMockDB(t)
	const agentID = "agent-alpha"
	const secret = "per-agent-secret-alpha"

	tok := mintAgentJWT(t, agentID, "berlin", secret)

	// Credential lookup returns the matching secret (not revoked) ...
	mock.ExpectQuery(`SELECT jwt_secret, is_revoked FROM agent_credentials WHERE agent_id = \$1`).
		WithArgs(agentID).
		WillReturnRows(sqlmock.NewRows(waCredColumns).AddRow(waSealed(t, g, secret), false))
	// ... then TouchCredentialLastUsed runs an UPDATE on success.
	mock.ExpectExec(`UPDATE agent_credentials SET last_used_at = NOW\(\) WHERE agent_id = \$1`).
		WithArgs(agentID).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if !g.validateJWTToken(tok) {
		t.Fatalf("SECURITY: a valid per-agent JWT was REJECTED (fail-closed on a good token breaks all agents)")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet sqlmock expectations (binding to wrong agent_id?): %v", err)
	}
}

// ---------------------------------------------------------------------------
// Negative / fail-closed: empty, garbage, expired, wrong-secret.
// ---------------------------------------------------------------------------

func TestWAValidateJWT_EmptyToken_Rejected(t *testing.T) {
	// No DB expectations: empty token short-circuits before any query.
	g, _ := newWAGatewayWithMockDB(t)
	if g.validateJWTToken("") {
		t.Fatal("SECURITY: empty token authenticated (auth bypass / fail-OPEN)")
	}
}

func TestWAValidateJWT_GarbageToken_Rejected(t *testing.T) {
	// A non-JWT string: ParseUnverified inside ValidateAgentJWT fails before any
	// agent_credentials query, so no DB expectations are registered.
	g, _ := newWAGatewayWithMockDB(t)
	if g.validateJWTToken("this.is.not-a-real-jwt") {
		t.Fatal("SECURITY: garbage token authenticated (fail-OPEN)")
	}
}

func TestWAValidateJWT_ExpiredToken_Rejected(t *testing.T) {
	g, mock := newWAGatewayWithMockDB(t)
	const agentID = "agent-expired"
	const secret = "exp-secret"

	// Craft an already-expired token signed with the agent's REAL secret: the
	// credential lookup will succeed (correct secret) but ParseWithClaims must
	// still reject it on expiry.
	now := time.Now()
	claims := AgentJWTClaims{
		AgentID: agentID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   agentID,
			IssuedAt:  jwt.NewNumericDate(now.Add(-2 * time.Hour)),
			ExpiresAt: jwt.NewNumericDate(now.Add(-1 * time.Hour)),
			Issuer:    "privycs-gateway",
		},
	}
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}

	mock.ExpectQuery(`SELECT jwt_secret, is_revoked FROM agent_credentials WHERE agent_id = \$1`).
		WithArgs(agentID).
		WillReturnRows(sqlmock.NewRows(waCredColumns).AddRow(waSealed(t, g, secret), false))

	if g.validateJWTToken(tok) {
		t.Fatal("SECURITY: expired token authenticated (fail-OPEN on expiry)")
	}
}

func TestWAValidateJWT_WrongSecret_Rejected(t *testing.T) {
	g, mock := newWAGatewayWithMockDB(t)
	const agentID = "agent-wrongkey"

	// Token signed with one secret, but the stored credential is a DIFFERENT
	// secret => HMAC signature verification must fail.
	tok := mintAgentJWT(t, agentID, "", "attacker-chosen-secret")
	mock.ExpectQuery(`SELECT jwt_secret, is_revoked FROM agent_credentials WHERE agent_id = \$1`).
		WithArgs(agentID).
		WillReturnRows(sqlmock.NewRows(waCredColumns).AddRow(waSealed(t, g, "the-real-server-secret"), false))

	if g.validateJWTToken(tok) {
		t.Fatal("SECURITY: token signed with the wrong secret authenticated (signature NOT verified -- fail-OPEN)")
	}
}

func TestWAValidateJWT_RevokedCredential_Rejected(t *testing.T) {
	g, mock := newWAGatewayWithMockDB(t)
	const agentID = "agent-revoked"
	const secret = "rev-secret"

	tok := mintAgentJWT(t, agentID, "", secret)
	// Correct secret, but is_revoked = true => must be rejected.
	mock.ExpectQuery(`SELECT jwt_secret, is_revoked FROM agent_credentials WHERE agent_id = \$1`).
		WithArgs(agentID).
		WillReturnRows(sqlmock.NewRows(waCredColumns).AddRow(waSealed(t, g, secret), true))

	if g.validateJWTToken(tok) {
		t.Fatal("SECURITY: a revoked agent credential still authenticated (fail-OPEN on revocation)")
	}
}

// ---------------------------------------------------------------------------
// P0-2 regression guard: the legacy "agent-token-" prefix must NOT be accepted.
// ---------------------------------------------------------------------------

func TestWAValidateJWT_LegacyAgentTokenPrefix_Rejected(t *testing.T) {
	g, _ := newWAGatewayWithMockDB(t)

	// The pre-P0-2 bypass accepted ANY token starting with "agent-token-" with no
	// cryptographic check. It must now fall through to "false". These strings are
	// not parseable JWTs, so ValidateAgentJWT fails before any DB query -> no
	// sqlmock expectations needed.
	for _, tok := range []string{
		"agent-token-anything",
		"agent-token-",
		"agent-token-privycs-dev-impersonation",
	} {
		if g.validateJWTToken(tok) {
			t.Fatalf("SECURITY (P0-2): legacy agent-token- bypass is OPEN again -- %q authenticated", tok)
		}
	}
}

// ---------------------------------------------------------------------------
// No cross-agent impersonation: a token minted with agent A's secret but
// claiming agent_id = B is checked against B's stored credential (B's secret),
// so the signature fails and authentication is denied.
// ---------------------------------------------------------------------------

func TestWAValidateJWT_CrossAgentImpersonation_Rejected(t *testing.T) {
	g, mock := newWAGatewayWithMockDB(t)
	const victimID = "agent-victim-B"
	const attackerSecret = "agent-A-known-secret"
	const victimSecret = "agent-B-secret-attacker-does-not-have"

	// Attacker holds agent A's secret and forges a token CLAIMING to be agent B.
	tok := mintAgentJWT(t, victimID, "", attackerSecret)

	// ValidateAgentJWT extracts agent_id=B from the (unverified) claim, then
	// looks up B's real credential and verifies the signature against B's
	// secret -> mismatch -> rejected. No TouchCredentialLastUsed UPDATE expected.
	mock.ExpectQuery(`SELECT jwt_secret, is_revoked FROM agent_credentials WHERE agent_id = \$1`).
		WithArgs(victimID).
		WillReturnRows(sqlmock.NewRows(waCredColumns).AddRow(waSealed(t, g, victimSecret), false))

	if g.validateJWTToken(tok) {
		t.Fatal("SECURITY: cross-agent impersonation succeeded -- a token signed with agent A's secret authenticated as agent B")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet sqlmock expectations: %v", err)
	}
}

// ---------------------------------------------------------------------------
// dbManager == nil must fail CLOSED (no legacy fallback path remains).
// ---------------------------------------------------------------------------

func TestWAValidateJWT_NoDBManager_FailsClosed(t *testing.T) {
	g := &Gateway{} // dbManager nil: Strategy 1 is skipped entirely.

	// A well-formed JWT must NOT be accepted without a credential check.
	tok := mintAgentJWT(t, "agent-nodb", "", "whatever-secret")
	if g.validateJWTToken(tok) {
		t.Fatal("SECURITY: token accepted with no DB available (fail-OPEN when credentials cannot be checked)")
	}
	// And the legacy prefix is still rejected with no DB.
	if g.validateJWTToken("agent-token-nodb") {
		t.Fatal("SECURITY (P0-2): legacy agent-token- accepted when dbManager is nil")
	}
}

// ---------------------------------------------------------------------------
// No-credentials-row (unknown agent) must fail CLOSED.
// ---------------------------------------------------------------------------

func TestWAValidateJWT_UnknownAgent_Rejected(t *testing.T) {
	g, mock := newWAGatewayWithMockDB(t)
	const agentID = "agent-ghost"

	tok := mintAgentJWT(t, agentID, "", "ghost-secret")
	mock.ExpectQuery(`SELECT jwt_secret, is_revoked FROM agent_credentials WHERE agent_id = \$1`).
		WithArgs(agentID).
		WillReturnError(sqlmock.ErrCancelled) // any DB error -> reject

	if g.validateJWTToken(tok) {
		t.Fatal("SECURITY: token for an unknown agent (no credential row) authenticated (fail-OPEN)")
	}
}

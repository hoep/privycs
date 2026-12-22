package main

// Unit tests for enrollment_service.go focusing on the JWT mint/validate path
// (issueAgentJWT / IssueAgentJWT / ValidateAgentJWT) and the
// ValidateAndConsume token-consumption branches. DB interactions are driven
// with go-sqlmock (testutil.NewSQLMock) so the real SQL branches are exercised
// without a live PostgreSQL.

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/golang-jwt/jwt/v4"
	"github.com/hoep/privycs/pkg/testutil"
)

func newEnrollmentServiceForTest(t *testing.T) (*EnrollmentService, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	svc := NewEnrollmentService(db)
	svc.km = NewAgentKeyManager(nil, "test-master-key")
	return svc, mock
}

// sealedForTest returns secret as agent_credentials.jwt_secret holds it:
// sealed with the service's master key.
func sealedForTest(t *testing.T, s *EnrollmentService, secret string) string {
	t.Helper()
	sealed, err := s.km.EncryptKey(secret)
	if err != nil {
		t.Fatalf("EncryptKey: %v", err)
	}
	return sealed
}

// sealedSecretArg matches an agent_credentials.jwt_secret write only when the
// value is a master-key envelope that opens to a hex secret, never the plain
// secret itself.
type sealedSecretArg struct{ km *AgentKeyManager }

func (a sealedSecretArg) Match(v driver.Value) bool {
	str, ok := v.(string)
	if !ok || isHexText(str) {
		return false
	}
	plain, err := a.km.decryptKey(str)
	return err == nil && isHexText(plain)
}

// credColumns mirrors the SELECT in IssueAgentJWT/ValidateAgentJWT:
//
//	SELECT jwt_secret, is_revoked FROM agent_credentials WHERE agent_id = $1
var credColumns = []string{"jwt_secret", "is_revoked"}

// ===== issueAgentJWT (pure, no DB) =====

func TestEnrollment_issueAgentJWT_ClaimsAndSignature(t *testing.T) {
	t.Parallel()
	s := &EnrollmentService{}
	secret := "deadbeefsecret"
	tok, err := s.issueAgentJWT("agent-alpha", "berlin", secret)
	if err != nil {
		t.Fatalf("issueAgentJWT: %v", err)
	}
	if tok == "" {
		t.Fatal("expected non-empty token")
	}

	// Verify the produced token parses + validates with the same secret and
	// carries exactly the claims the code set.
	claims := &AgentJWTClaims{}
	parsed, err := jwt.ParseWithClaims(tok, claims, func(*jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})
	if err != nil {
		t.Fatalf("ParseWithClaims: %v", err)
	}
	if !parsed.Valid {
		t.Fatal("token should be valid")
	}
	if claims.AgentID != "agent-alpha" {
		t.Errorf("AgentID = %q, want agent-alpha", claims.AgentID)
	}
	if claims.Location != "berlin" {
		t.Errorf("Location = %q, want berlin", claims.Location)
	}
	if claims.Subject != "agent-alpha" {
		t.Errorf("Subject = %q, want agent-alpha", claims.Subject)
	}
	if claims.Issuer != "privycs-gateway" {
		t.Errorf("Issuer = %q, want privycs-gateway", claims.Issuer)
	}
	if claims.ExpiresAt == nil || claims.IssuedAt == nil {
		t.Fatal("expected IssuedAt and ExpiresAt to be set")
	}
	// 1-year expiry per the code.
	wantExp := claims.IssuedAt.Add(365 * 24 * time.Hour)
	if diff := claims.ExpiresAt.Time.Sub(wantExp); diff > time.Minute || diff < -time.Minute {
		t.Errorf("expiry not ~1 year after issue: %v", diff)
	}

	// Signing method must be HS256.
	if parsed.Method.Alg() != jwt.SigningMethodHS256.Alg() {
		t.Errorf("alg = %s, want HS256", parsed.Method.Alg())
	}
}

func TestEnrollment_issueAgentJWT_WrongSecretRejected(t *testing.T) {
	t.Parallel()
	s := &EnrollmentService{}
	tok, err := s.issueAgentJWT("agent-x", "", "correct-secret")
	if err != nil {
		t.Fatalf("issueAgentJWT: %v", err)
	}
	_, err = jwt.ParseWithClaims(tok, &AgentJWTClaims{}, func(*jwt.Token) (interface{}, error) {
		return []byte("WRONG-secret"), nil
	})
	if err == nil {
		t.Fatal("token verified under the wrong secret -- signature not enforced")
	}
}

// ===== ValidateAgentJWT round-trip + rejection paths =====

func TestEnrollment_ValidateAgentJWT_RoundTrip(t *testing.T) {
	t.Parallel()
	s, mock := newEnrollmentServiceForTest(t)
	secret := "per-agent-secret-1"

	// Mint a real token the same way the service would.
	tok, err := (&EnrollmentService{}).issueAgentJWT("agent-roundtrip", "vienna", secret)
	if err != nil {
		t.Fatal(err)
	}

	// ValidateAgentJWT: credential lookup returns the matching secret...
	mock.ExpectQuery(`SELECT jwt_secret, is_revoked FROM agent_credentials WHERE agent_id = \$1`).
		WithArgs("agent-roundtrip").
		WillReturnRows(sqlmock.NewRows(credColumns).AddRow(sealedForTest(t, s, secret), false))
	// ...then TouchCredentialLastUsed runs an UPDATE.
	mock.ExpectExec(`UPDATE agent_credentials SET last_used_at = NOW\(\) WHERE agent_id = \$1`).
		WithArgs("agent-roundtrip").
		WillReturnResult(sqlmock.NewResult(0, 1))

	got, err := s.ValidateAgentJWT(context.Background(), tok)
	if err != nil {
		t.Fatalf("ValidateAgentJWT: %v", err)
	}
	if got != "agent-roundtrip" {
		t.Errorf("agentID = %q, want agent-roundtrip", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestEnrollment_ValidateAgentJWT_DifferentSecretRejected(t *testing.T) {
	t.Parallel()
	s, mock := newEnrollmentServiceForTest(t)

	// Token signed with one secret...
	tok, err := (&EnrollmentService{}).issueAgentJWT("agent-mismatch", "", "secret-A")
	if err != nil {
		t.Fatal(err)
	}
	// ...but the stored credential is a DIFFERENT secret => signature must fail.
	mock.ExpectQuery(`SELECT jwt_secret, is_revoked FROM agent_credentials WHERE agent_id = \$1`).
		WithArgs("agent-mismatch").
		WillReturnRows(sqlmock.NewRows(credColumns).AddRow(sealedForTest(t, s, "secret-B"), false))

	got, err := s.ValidateAgentJWT(context.Background(), tok)
	if err == nil {
		t.Fatalf("expected signature-mismatch error, got agentID=%q", got)
	}
	if got != "" {
		t.Errorf("agentID should be empty on failure, got %q", got)
	}
}

func TestEnrollment_ValidateAgentJWT_GarbageToken(t *testing.T) {
	t.Parallel()
	s, _ := newEnrollmentServiceForTest(t)
	// No DB expectations: parse-unverified fails before any query.
	if _, err := s.ValidateAgentJWT(context.Background(), "not-a-jwt"); err == nil {
		t.Fatal("expected parse error for garbage token")
	}
}

func TestEnrollment_ValidateAgentJWT_RevokedCredential(t *testing.T) {
	t.Parallel()
	s, mock := newEnrollmentServiceForTest(t)
	secret := "rev-secret"
	tok, err := (&EnrollmentService{}).issueAgentJWT("agent-revoked", "", secret)
	if err != nil {
		t.Fatal(err)
	}
	mock.ExpectQuery(`SELECT jwt_secret, is_revoked FROM agent_credentials WHERE agent_id = \$1`).
		WithArgs("agent-revoked").
		WillReturnRows(sqlmock.NewRows(credColumns).AddRow(sealedForTest(t, s, secret), true))

	if _, err := s.ValidateAgentJWT(context.Background(), tok); err == nil {
		t.Fatal("expected error for revoked credential")
	}
}

func TestEnrollment_ValidateAgentJWT_NoCredentials(t *testing.T) {
	t.Parallel()
	s, mock := newEnrollmentServiceForTest(t)
	tok, err := (&EnrollmentService{}).issueAgentJWT("agent-missing", "", "any")
	if err != nil {
		t.Fatal(err)
	}
	mock.ExpectQuery(`SELECT jwt_secret, is_revoked FROM agent_credentials WHERE agent_id = \$1`).
		WithArgs("agent-missing").
		WillReturnError(sql.ErrNoRows)

	if _, err := s.ValidateAgentJWT(context.Background(), tok); err == nil {
		t.Fatal("expected error when no credentials found")
	}
}

func TestEnrollment_ValidateAgentJWT_ExpiredTokenRejected(t *testing.T) {
	t.Parallel()
	s, mock := newEnrollmentServiceForTest(t)
	secret := "exp-secret"

	// Craft an already-expired token signed with the agent's real secret.
	now := time.Now()
	claims := AgentJWTClaims{
		AgentID: "agent-expired",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "agent-expired",
			IssuedAt:  jwt.NewNumericDate(now.Add(-2 * time.Hour)),
			ExpiresAt: jwt.NewNumericDate(now.Add(-1 * time.Hour)),
			Issuer:    "privycs-gateway",
		},
	}
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}

	// Credential lookup succeeds (secret matches); signature is fine but the
	// token is expired -> ParseWithClaims must reject it.
	mock.ExpectQuery(`SELECT jwt_secret, is_revoked FROM agent_credentials WHERE agent_id = \$1`).
		WithArgs("agent-expired").
		WillReturnRows(sqlmock.NewRows(credColumns).AddRow(sealedForTest(t, s, secret), false))

	got, err := s.ValidateAgentJWT(context.Background(), tok)
	if err == nil {
		t.Fatalf("expired token must be rejected, got agentID=%q", got)
	}
}

// ===== IssueAgentJWT (DB-backed mint) =====

func TestEnrollment_IssueAgentJWT_Happy(t *testing.T) {
	t.Parallel()
	s, mock := newEnrollmentServiceForTest(t)
	secret := "issue-secret"

	mock.ExpectQuery(`SELECT jwt_secret, is_revoked FROM agent_credentials WHERE agent_id = \$1`).
		WithArgs("agent-issue").
		WillReturnRows(sqlmock.NewRows(credColumns).AddRow(sealedForTest(t, s, secret), false))
	// TouchCredentialLastUsed
	mock.ExpectExec(`UPDATE agent_credentials SET last_used_at = NOW\(\) WHERE agent_id = \$1`).
		WithArgs("agent-issue").
		WillReturnResult(sqlmock.NewResult(0, 1))
	// location lookup
	mock.ExpectQuery(`SELECT COALESCE\(location, ''\) FROM agent_configurations WHERE agent_id = \$1`).
		WithArgs("agent-issue").
		WillReturnRows(sqlmock.NewRows([]string{"location"}).AddRow("paris"))

	tok, err := s.IssueAgentJWT(context.Background(), "agent-issue")
	if err != nil {
		t.Fatalf("IssueAgentJWT: %v", err)
	}

	// The minted token must validate under the secret and carry the looked-up
	// location.
	claims := &AgentJWTClaims{}
	if _, err := jwt.ParseWithClaims(tok, claims, func(*jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	}); err != nil {
		t.Fatalf("issued token did not validate: %v", err)
	}
	if claims.AgentID != "agent-issue" {
		t.Errorf("AgentID = %q", claims.AgentID)
	}
	if claims.Location != "paris" {
		t.Errorf("Location = %q, want paris", claims.Location)
	}
}

func TestEnrollment_IssueAgentJWT_NoCredentials(t *testing.T) {
	t.Parallel()
	s, mock := newEnrollmentServiceForTest(t)
	mock.ExpectQuery(`SELECT jwt_secret, is_revoked FROM agent_credentials WHERE agent_id = \$1`).
		WithArgs("ghost").
		WillReturnError(sql.ErrNoRows)
	if _, err := s.IssueAgentJWT(context.Background(), "ghost"); err == nil {
		t.Fatal("expected error when no credentials found")
	}
}

func TestEnrollment_IssueAgentJWT_Revoked(t *testing.T) {
	t.Parallel()
	s, mock := newEnrollmentServiceForTest(t)
	mock.ExpectQuery(`SELECT jwt_secret, is_revoked FROM agent_credentials WHERE agent_id = \$1`).
		WithArgs("banned").
		WillReturnRows(sqlmock.NewRows(credColumns).AddRow(sealedForTest(t, s, "x"), true))
	if _, err := s.IssueAgentJWT(context.Background(), "banned"); err == nil {
		t.Fatal("expected error for revoked credentials")
	}
}

// ===== ValidateAndConsume =====

// consumeSelectColumns mirrors the FOR UPDATE select in ValidateAndConsume:
//
//	SELECT id, location, max_uses, use_count, expires_at, is_revoked, used_at
var consumeSelectColumns = []string{
	"id", "location", "max_uses", "use_count", "expires_at", "is_revoked", "used_at",
}

func TestEnrollment_ValidateAndConsume_Happy_FirstUse(t *testing.T) {
	t.Parallel()
	s, mock := newEnrollmentServiceForTest(t)
	future := time.Now().Add(1 * time.Hour)

	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT id, location, max_uses, use_count, expires_at, is_revoked, used_at\s+FROM agent_enrollment_tokens\s+WHERE \(token = \$1 OR \(token = \$2 AND token NOT LIKE 'sha256:%'\)\)\s+FOR UPDATE`).
		WithArgs(hashEnrollmentToken("tok-123"), "tok-123").
		WillReturnRows(sqlmock.NewRows(consumeSelectColumns).AddRow(
			7, "munich", 3, 0, future, false, nil,
		))
	// No active site carries this agent id.
	mock.ExpectQuery(`SELECT EXISTS`).WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	// First use (use_count == 0): UPDATE with id, agentID, remoteIP.
	mock.ExpectExec(`UPDATE agent_enrollment_tokens\s+SET use_count = use_count \+ 1, used_at = NOW\(\), used_by_agent_id = \$2, used_from_ip = \$3\s+WHERE id = \$1`).
		WithArgs(7, "agent-host01", "203.0.113.9").
		WillReturnResult(sqlmock.NewResult(0, 1))
	// agent_configurations upsert: agentID, hostname, location, version.
	mock.ExpectExec(`INSERT INTO agent_configurations`).
		WithArgs("agent-host01", "host01", "munich", "1.2.3").
		WillReturnResult(sqlmock.NewResult(0, 1))
	// agent_credentials upsert: agentID, generated secret -- sealed, never plain.
	mock.ExpectExec(`INSERT INTO agent_credentials`).
		WithArgs("agent-host01", sealedSecretArg{s.km}).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	res, err := s.ValidateAndConsume(context.Background(),
		"tok-123", "agent-host01", "host01", "203.0.113.9",
		"linux", "amd64", "1.2.3", "wgpubkey")
	if err != nil {
		t.Fatalf("ValidateAndConsume: %v", err)
	}
	if res.AgentID != "agent-host01" {
		t.Errorf("AgentID = %q", res.AgentID)
	}
	if res.ServerID != "agent-host01" {
		t.Errorf("ServerID = %q, want same as AgentID", res.ServerID)
	}
	if res.Location != "munich" {
		t.Errorf("Location = %q, want munich", res.Location)
	}
	// Returned JWT must be a real token that validates against *some* HS256
	// secret -- since we can't see the generated secret, just assert structure
	// by parsing claims unverified.
	claims := &AgentJWTClaims{}
	if _, _, err := jwt.NewParser().ParseUnverified(res.JWTToken, claims); err != nil {
		t.Fatalf("returned JWT not parseable: %v", err)
	}
	if claims.AgentID != "agent-host01" || claims.Location != "munich" {
		t.Errorf("JWT claims = %+v", claims)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestEnrollment_ValidateAndConsume_Happy_DeriveAgentID(t *testing.T) {
	t.Parallel()
	s, mock := newEnrollmentServiceForTest(t)
	future := time.Now().Add(1 * time.Hour)

	// agentID == "" -> derived as "agent-" + SanitizeAgentID(hostname).
	// hostname "My_Host.01" -> sanitized "my-host-01" -> "agent-my-host-01".
	mock.ExpectBegin()
	mock.ExpectQuery(`FOR UPDATE`).
		WithArgs(hashEnrollmentToken("tok-derive"), "tok-derive").
		WillReturnRows(sqlmock.NewRows(consumeSelectColumns).AddRow(
			1, nil, 1, 0, future, false, nil,
		))
	// The derived id is checked against active sites.
	mock.ExpectQuery(`SELECT EXISTS`).WithArgs("agent-my-host-01").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	mock.ExpectExec(`UPDATE agent_enrollment_tokens`).
		WithArgs(1, "agent-my-host-01", "10.0.0.1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	// location was NULL -> empty string passed through.
	mock.ExpectExec(`INSERT INTO agent_configurations`).
		WithArgs("agent-my-host-01", "My_Host.01", "", "9.9.9").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO agent_credentials`).
		WithArgs("agent-my-host-01", sealedSecretArg{s.km}).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	res, err := s.ValidateAndConsume(context.Background(),
		"tok-derive", "", "My_Host.01", "10.0.0.1",
		"linux", "arm64", "9.9.9", "")
	if err != nil {
		t.Fatalf("ValidateAndConsume: %v", err)
	}
	if res.AgentID != "agent-my-host-01" {
		t.Errorf("derived AgentID = %q, want agent-my-host-01", res.AgentID)
	}
	if res.Location != "" {
		t.Errorf("Location = %q, want empty (NULL location)", res.Location)
	}
}

func TestEnrollment_ValidateAndConsume_SubsequentUse(t *testing.T) {
	t.Parallel()
	s, mock := newEnrollmentServiceForTest(t)
	future := time.Now().Add(1 * time.Hour)

	// use_count > 0 -> the SECOND UPDATE branch (single arg, no used_by/from).
	mock.ExpectBegin()
	mock.ExpectQuery(`FOR UPDATE`).
		WithArgs(hashEnrollmentToken("tok-multi"), "tok-multi").
		WillReturnRows(sqlmock.NewRows(consumeSelectColumns).AddRow(
			42, "rome", 5, 2, future, false, time.Now(),
		))
	// No active site carries this agent id.
	mock.ExpectQuery(`SELECT EXISTS`).WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	mock.ExpectExec(`UPDATE agent_enrollment_tokens\s+SET use_count = use_count \+ 1\s+WHERE id = \$1`).
		WithArgs(42).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO agent_configurations`).
		WithArgs("agent-multi", "multi", "rome", "1.0").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO agent_credentials`).
		WithArgs("agent-multi", sealedSecretArg{s.km}).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	res, err := s.ValidateAndConsume(context.Background(),
		"tok-multi", "agent-multi", "multi", "1.1.1.1",
		"linux", "amd64", "1.0", "")
	if err != nil {
		t.Fatalf("ValidateAndConsume: %v", err)
	}
	if res.AgentID != "agent-multi" {
		t.Errorf("AgentID = %q", res.AgentID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestEnrollment_ValidateAndConsume_TokenNotFound(t *testing.T) {
	t.Parallel()
	s, mock := newEnrollmentServiceForTest(t)
	mock.ExpectBegin()
	mock.ExpectQuery(`FOR UPDATE`).
		WithArgs(hashEnrollmentToken("nope"), "nope").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()

	_, err := s.ValidateAndConsume(context.Background(),
		"nope", "a", "h", "ip", "os", "arch", "v", "")
	if err == nil {
		t.Fatal("expected invalid-token error")
	}
}

func TestEnrollment_ValidateAndConsume_Revoked(t *testing.T) {
	t.Parallel()
	s, mock := newEnrollmentServiceForTest(t)
	future := time.Now().Add(1 * time.Hour)
	mock.ExpectBegin()
	mock.ExpectQuery(`FOR UPDATE`).
		WithArgs(hashEnrollmentToken("revoked-tok"), "revoked-tok").
		WillReturnRows(sqlmock.NewRows(consumeSelectColumns).AddRow(
			1, "x", 1, 0, future, true, nil,
		))
	mock.ExpectRollback()

	_, err := s.ValidateAndConsume(context.Background(),
		"revoked-tok", "a", "h", "ip", "os", "arch", "v", "")
	if err == nil {
		t.Fatal("expected revoked-token error")
	}
}

func TestEnrollment_ValidateAndConsume_Expired(t *testing.T) {
	t.Parallel()
	s, mock := newEnrollmentServiceForTest(t)
	past := time.Now().Add(-1 * time.Hour)
	mock.ExpectBegin()
	mock.ExpectQuery(`FOR UPDATE`).
		WithArgs(hashEnrollmentToken("expired-tok"), "expired-tok").
		WillReturnRows(sqlmock.NewRows(consumeSelectColumns).AddRow(
			1, "x", 1, 0, past, false, nil,
		))
	mock.ExpectRollback()

	_, err := s.ValidateAndConsume(context.Background(),
		"expired-tok", "a", "h", "ip", "os", "arch", "v", "")
	if err == nil {
		t.Fatal("expected expired-token error")
	}
}

func TestEnrollment_ValidateAndConsume_MaxUsesReached(t *testing.T) {
	t.Parallel()
	s, mock := newEnrollmentServiceForTest(t)
	future := time.Now().Add(1 * time.Hour)
	mock.ExpectBegin()
	mock.ExpectQuery(`FOR UPDATE`).
		WithArgs(hashEnrollmentToken("used-up"), "used-up").
		WillReturnRows(sqlmock.NewRows(consumeSelectColumns).AddRow(
			1, "x", 2, 2, future, false, time.Now(),
		))
	mock.ExpectRollback()

	_, err := s.ValidateAndConsume(context.Background(),
		"used-up", "a", "h", "ip", "os", "arch", "v", "")
	if err == nil {
		t.Fatal("expected max-uses error")
	}
}

func TestEnrollment_ValidateAndConsume_ConsumeUpdateError(t *testing.T) {
	t.Parallel()
	s, mock := newEnrollmentServiceForTest(t)
	future := time.Now().Add(1 * time.Hour)
	mock.ExpectBegin()
	mock.ExpectQuery(`FOR UPDATE`).
		WithArgs(hashEnrollmentToken("tok-err"), "tok-err").
		WillReturnRows(sqlmock.NewRows(consumeSelectColumns).AddRow(
			3, "x", 1, 0, future, false, nil,
		))
	mock.ExpectExec(`UPDATE agent_enrollment_tokens`).
		WithArgs(3, "agent-z", "ip").
		WillReturnError(errors.New("update boom"))
	mock.ExpectRollback()

	_, err := s.ValidateAndConsume(context.Background(),
		"tok-err", "agent-z", "h", "ip", "os", "arch", "v", "")
	if err == nil {
		t.Fatal("expected consume-update error")
	}
}

// An enrollment that would take over a recently active site is refused: the
// agent id comes from the enrolling host's hostname, and the upserts would
// replace that site's credentials.
func TestEnrollment_ValidateAndConsume_ActiveSiteRefused(t *testing.T) {
	t.Parallel()
	s, mock := newEnrollmentServiceForTest(t)
	future := time.Now().Add(1 * time.Hour)

	mock.ExpectBegin()
	mock.ExpectQuery(`FROM agent_enrollment_tokens`).
		WillReturnRows(sqlmock.NewRows(consumeSelectColumns).AddRow(7, "munich", 3, 0, future, false, nil))
	mock.ExpectQuery(`SELECT EXISTS`).WithArgs("agent-host01").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectRollback()

	_, err := s.ValidateAndConsume(context.Background(),
		"tok-123", "", "host01", "203.0.113.9", "linux", "amd64", "1.2.3", "wgpubkey")
	if err == nil || !strings.Contains(err.Error(), "is active") {
		t.Fatalf("want refusal, got %v", err)
	}
}

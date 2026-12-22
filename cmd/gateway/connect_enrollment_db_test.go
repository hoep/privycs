package main

// Sqlmock unit tests for connect_enrollment_db.go -- the security-critical
// persistence layer for privycs-connect client/device enrollment.
//
// Every mocked column list and WithArgs() below mirrors the EXACT SQL in
// connect_enrollment_db.go (projection order, bind args, scan destinations)
// and, for the two delegated methods, internal/gateway/repository/
// connect_sqlimpl.go. The intent is to pin enrollment security semantics:
//   - a freshly created token round-trips its RETURNING id/created_at
//   - ValidateAndConsumeConnectToken is the single-use / expiry / revocation
//     gate: it MUST reject expired, revoked, and exhausted tokens, MUST map an
//     unknown token to a not-found sentinel (never a false success), and MUST
//     increment use_count inside the SAME locked transaction (atomic single-use)
//   - unlimited tokens (max_uses == 0) are intentionally reusable -- pinned so a
//     future change to that guard is caught
//   - credential issuance upserts a per-client JWT secret (ON CONFLICT reset)
//   - ValidateConnectClientJWT rejects revoked credentials and unknown peers
//
// Test prefix: TestConnectEnrollDB_

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/testutil"
)

// newConnectEnrollGateway builds a Gateway whose dbManager.GetDB() returns the
// regexp-matching sqlmock DB, mirroring the dbManager wiring used across the
// other cmd/gateway sqlmock tests.
func newConnectEnrollGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	g := &Gateway{
		dbManager:       &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
		agentKeyManager: NewAgentKeyManager(nil, "test-master-key"),
	}
	return g, mock
}

// ===== CreateConnectEnrollmentToken =====

// Happy path: a random token is generated and the RETURNING id/created_at is
// scanned back into the struct. We also pin that a 64-hex-char token is set.
func TestConnectEnrollDB_CreateToken_Happy(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	now := time.Now().Truncate(time.Second)
	exp := now.Add(time.Hour)
	tok := &ConnectEnrollmentToken{
		Label:          "laptop",
		InterfaceID:    7,
		PeerType:       "device",
		TunnelType:     "split",
		ServerNetworks: "10.0.0.0/24",
		DNSOverride:    "10.0.0.1",
		ExpiresAt:      exp,
		MaxUses:        3,
		CreatedBy:      nil,
	}
	var storedTok, storedHint captureArgCov
	mock.ExpectQuery(`INSERT INTO connect_enrollment_tokens`).
		WithArgs(
			&storedTok, // token digest (of the random hex token)
			"laptop", 7, "device", "split",
			"10.0.0.0/24", "10.0.0.1", exp, 3, nil,
			false, "", false, // router_mode, advertised_routes, router_nat
			"",          // user_id
			&storedHint, // token_hint
		).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow(42, now))

	if err := g.CreateConnectEnrollmentToken(context.Background(), tok); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if tok.ID != 42 {
		t.Errorf("RETURNING id not scanned, got %d", tok.ID)
	}
	if !tok.CreatedAt.Equal(now) {
		t.Errorf("RETURNING created_at not scanned, got %v", tok.CreatedAt)
	}
	if len(tok.Token) != 64 {
		t.Errorf("expected 64 hex char token, got %q (len %d)", tok.Token, len(tok.Token))
	}
	// The database receives only the digest and the hint, never the token.
	if storedTok.v != hashEnrollmentToken(tok.Token) {
		t.Errorf("SECURITY: stored token %q is not the digest of the issued token", storedTok.v)
	}
	if len(tok.Token) == 64 && storedHint.v != tok.Token[60:] {
		t.Errorf("stored hint %q, want last 4 chars of the token", storedHint.v)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestConnectEnrollDB_CreateToken_DBError(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	mock.ExpectQuery(`INSERT INTO connect_enrollment_tokens`).
		WillReturnError(errors.New("boom"))
	err := g.CreateConnectEnrollmentToken(context.Background(), &ConnectEnrollmentToken{})
	if err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetConnectEnrollmentTokens =====

var enrollTokenListColumns = []string{
	"id", "token", "label", "interface_id", "interface_name", "peer_type",
	"tunnel_type", "server_networks", "dns_override",
	"expires_at", "max_uses", "use_count", "is_revoked", "created_by", "created_at",
	"router_mode", "advertised_routes", "router_nat", "user_id", "token_hint",
}

func TestConnectEnrollDB_GetTokens_AllInterfaces(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	now := time.Now().Truncate(time.Second)
	created := "admin@example.com"
	rows := sqlmock.NewRows(enrollTokenListColumns).
		AddRow(1, hashEnrollmentToken("aa-plain-token"), "lap", 7, "wg0", "device",
			"split", "10.0.0.0/24", "10.0.0.1",
			now, 3, 1, false, &created, now,
			false, "", false, "", "oken").
		AddRow(2, hashEnrollmentToken("bb-plain-token"), "phone", 0, "", "device",
			"full", "", "",
			now, 0, 0, true, nil, now,
			true, "192.168.1.0/24", false, "", "")
	// interfaceID = 0 -> no WHERE clause, no args.
	mock.ExpectQuery(`FROM connect_enrollment_tokens t\s+LEFT JOIN wireguard_interfaces i.*ORDER BY t\.created_at DESC`).
		WillReturnRows(rows)

	got, err := g.GetConnectEnrollmentTokens(context.Background(), 0)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d tokens", len(got))
	}
	if got[0].InterfaceName != "wg0" || got[0].CreatedBy == nil || *got[0].CreatedBy != created {
		t.Errorf("row0 joined/created_by not unwrapped: %+v", got[0])
	}
	if !got[1].IsRevoked {
		t.Error("row1 is_revoked should be true")
	}
	// The list carries only the hint, never the stored digest.
	if got[0].Token != "" || got[1].Token != "" {
		t.Errorf("SECURITY: listed tokens carry the stored token: %q %q", got[0].Token, got[1].Token)
	}
	if got[0].TokenHint != "...oken" {
		t.Errorf("row0 hint = %q, want ...oken", got[0].TokenHint)
	}
	if got[1].TokenHint != "" {
		t.Errorf("row1 without a stored hint must show none (never part of a digest), got %q", got[1].TokenHint)
	}
}

func TestConnectEnrollDB_GetTokens_FilteredByInterface(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	// interfaceID > 0 -> WHERE t.interface_id = $1 with the arg.
	mock.ExpectQuery(`WHERE t\.interface_id = \$1\s+ORDER BY t\.created_at DESC`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows(enrollTokenListColumns))
	got, err := g.GetConnectEnrollmentTokens(context.Background(), 7)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("got %d", len(got))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestConnectEnrollDB_GetTokens_QueryError(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	mock.ExpectQuery(`FROM connect_enrollment_tokens`).WillReturnError(errors.New("boom"))
	if _, err := g.GetConnectEnrollmentTokens(context.Background(), 0); err == nil {
		t.Fatal("expected error")
	}
}

// ===== RevokeConnectEnrollmentToken =====

func TestConnectEnrollDB_RevokeToken_Happy(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	mock.ExpectExec(`UPDATE connect_enrollment_tokens SET is_revoked = TRUE.*WHERE id = \$1`).
		WithArgs(5).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := g.RevokeConnectEnrollmentToken(context.Background(), 5); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestConnectEnrollDB_RevokeToken_DBError(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	mock.ExpectExec(`UPDATE connect_enrollment_tokens SET is_revoked = TRUE`).
		WillReturnError(errors.New("boom"))
	if err := g.RevokeConnectEnrollmentToken(context.Background(), 5); err == nil {
		t.Fatal("expected error")
	}
}

// ===== DeleteConnectEnrollmentToken (delegates to repository.ConnectSQL) =====

func TestConnectEnrollDB_DeleteToken_Happy(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	mock.ExpectExec(`DELETE FROM connect_enrollment_tokens WHERE id = \$1`).
		WithArgs(9).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := g.DeleteConnectEnrollmentToken(context.Background(), 9); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestConnectEnrollDB_DeleteToken_DBError(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	mock.ExpectExec(`DELETE FROM connect_enrollment_tokens`).
		WillReturnError(errors.New("boom"))
	if err := g.DeleteConnectEnrollmentToken(context.Background(), 9); err == nil {
		t.Fatal("expected error")
	}
}

// ===== ValidateAndConsumeConnectToken =====
//
// This is the single-use enrollment gate. The SELECT ... FOR UPDATE OF t
// scans 12 columns in this exact order:
//   id, label, interface_id, interface_name(COALESCE), peer_type,
//   tunnel_type, server_networks, dns_override,
//   expires_at, max_uses, use_count, is_revoked

var connectConsumeSelectColumns = []string{
	"id", "label", "interface_id", "interface_name", "peer_type",
	"tunnel_type", "server_networks", "dns_override",
	"expires_at", "max_uses", "use_count", "is_revoked",
	"router_mode", "advertised_routes", "router_nat", "user_id",
}

// Happy path: valid, unexpired, not-revoked, under max_uses -> use_count is
// incremented inside the SAME transaction (atomic single-use) and committed.
func TestConnectEnrollDB_ConsumeToken_Happy_IncrementsInTx(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	future := time.Now().Add(time.Hour)
	mock.ExpectBegin()
	mock.ExpectQuery(`FROM connect_enrollment_tokens t.*`+connectTokenMatchRe+`\s+FOR UPDATE OF t`).
		WithArgs(hashEnrollmentToken("good-token"), "good-token").
		WillReturnRows(sqlmock.NewRows(connectConsumeSelectColumns).AddRow(
			11, "lap", 7, "wg0", "device",
			"split", "10.0.0.0/24", "10.0.0.1",
			future, 3, 1, false,
			true, "192.168.1.0/24", false, "", // router_mode, advertised_routes, router_nat, user_id
		))
	// Consumption MUST be the same tx as the locking SELECT.
	mock.ExpectExec(`UPDATE connect_enrollment_tokens SET use_count = use_count \+ 1.*WHERE id = \$1`).
		WithArgs(11).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	got, err := g.ValidateAndConsumeConnectToken(context.Background(), "good-token")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if got.ID != 11 || got.ServerNetworks != "10.0.0.0/24" || got.DNSOverride != "10.0.0.1" {
		t.Errorf("token fields not unwrapped: %+v", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// max_uses == 0 means UNLIMITED: the guard is `MaxUses > 0 && UseCount >= MaxUses`,
// so a very high use_count still passes and the token is consumed again. Pinned
// so any change to the unlimited semantics is caught.
func TestConnectEnrollDB_ConsumeToken_UnlimitedMaxUses_StillConsumes(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	future := time.Now().Add(time.Hour)
	mock.ExpectBegin()
	mock.ExpectQuery(connectTokenMatchRe).
		WithArgs(hashEnrollmentToken("unlimited"), "unlimited").
		WillReturnRows(sqlmock.NewRows(connectConsumeSelectColumns).AddRow(
			12, "", 1, "", "device",
			"full", nil, nil,
			future, 0, 9999, false,
			false, nil, false, "",
		))
	mock.ExpectExec(`UPDATE connect_enrollment_tokens SET use_count`).
		WithArgs(12).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	if _, err := g.ValidateAndConsumeConnectToken(context.Background(), "unlimited"); err != nil {
		t.Fatalf("unlimited token should be accepted, got: %v", err)
	}
}

// Unknown token -> sql.ErrNoRows -> "invalid enrollment token" sentinel, NOT a
// false success and NO consumption UPDATE.
func TestConnectEnrollDB_ConsumeToken_Unknown_NotFound(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	mock.ExpectBegin()
	mock.ExpectQuery(connectTokenMatchRe).
		WithArgs(hashEnrollmentToken("nope"), "nope").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()

	got, err := g.ValidateAndConsumeConnectToken(context.Background(), "nope")
	if err == nil {
		t.Fatal("expected not-found error, got nil (false success)")
	}
	if got != nil {
		t.Errorf("expected nil token on not-found, got %+v", got)
	}
}

// Revoked token: SELECT returns is_revoked=true -> rejected, NO consumption,
// rollback.
func TestConnectEnrollDB_ConsumeToken_Revoked_Rejected(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	future := time.Now().Add(time.Hour)
	mock.ExpectBegin()
	mock.ExpectQuery(connectTokenMatchRe).
		WithArgs(hashEnrollmentToken("revoked"), "revoked").
		WillReturnRows(sqlmock.NewRows(connectConsumeSelectColumns).AddRow(
			13, "", 1, "", "device",
			"full", nil, nil,
			future, 5, 0, true, // is_revoked = true
			false, nil, false, "",
		))
	mock.ExpectRollback()

	if _, err := g.ValidateAndConsumeConnectToken(context.Background(), "revoked"); err == nil {
		t.Fatal("expected revoked token to be rejected")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// Expired token: expires_at in the past -> rejected (expiry IS enforced in code
// after the SELECT), NO consumption, rollback.
func TestConnectEnrollDB_ConsumeToken_Expired_Rejected(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	past := time.Now().Add(-time.Hour)
	mock.ExpectBegin()
	mock.ExpectQuery(connectTokenMatchRe).
		WithArgs(hashEnrollmentToken("expired"), "expired").
		WillReturnRows(sqlmock.NewRows(connectConsumeSelectColumns).AddRow(
			14, "", 1, "", "device",
			"full", nil, nil,
			past, 5, 0, false,
			false, nil, false, "",
		))
	mock.ExpectRollback()

	if _, err := g.ValidateAndConsumeConnectToken(context.Background(), "expired"); err == nil {
		t.Fatal("expected expired token to be rejected")
	}
}

// Exhausted token: use_count >= max_uses (and max_uses > 0) -> rejected, NO
// consumption, rollback. This is the single-use enforcement for capped tokens.
func TestConnectEnrollDB_ConsumeToken_MaxUsesReached_Rejected(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	future := time.Now().Add(time.Hour)
	mock.ExpectBegin()
	mock.ExpectQuery(connectTokenMatchRe).
		WithArgs(hashEnrollmentToken("used-up"), "used-up").
		WillReturnRows(sqlmock.NewRows(connectConsumeSelectColumns).AddRow(
			15, "", 1, "", "device",
			"full", nil, nil,
			future, 1, 1, false, // max_uses=1, use_count=1 -> exhausted
			false, nil, false, "",
		))
	mock.ExpectRollback()

	if _, err := g.ValidateAndConsumeConnectToken(context.Background(), "used-up"); err == nil {
		t.Fatal("expected exhausted token to be rejected (single-use enforcement)")
	}
}

// The consumption UPDATE failing -> error and rollback (no commit), so the
// token is NOT silently treated as consumed/valid.
func TestConnectEnrollDB_ConsumeToken_UpdateError_NoCommit(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	future := time.Now().Add(time.Hour)
	mock.ExpectBegin()
	mock.ExpectQuery(connectTokenMatchRe).
		WithArgs(hashEnrollmentToken("good"), "good").
		WillReturnRows(sqlmock.NewRows(connectConsumeSelectColumns).AddRow(
			16, "", 1, "", "device",
			"full", nil, nil,
			future, 3, 0, false,
			false, nil, false, "",
		))
	mock.ExpectExec(`UPDATE connect_enrollment_tokens SET use_count`).
		WithArgs(16).
		WillReturnError(errors.New("update boom"))
	mock.ExpectRollback()

	if _, err := g.ValidateAndConsumeConnectToken(context.Background(), "good"); err == nil {
		t.Fatal("expected error when consumption UPDATE fails")
	}
}

func TestConnectEnrollDB_ConsumeToken_BeginError(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	mock.ExpectBegin().WillReturnError(errors.New("tx failed"))
	if _, err := g.ValidateAndConsumeConnectToken(context.Background(), "x"); err == nil {
		t.Fatal("expected error on BeginTx failure")
	}
}

// ===== CreateConnectClientCredential =====

// Happy path: upsert returns a fresh 128-hex-char (64-byte) JWT secret and binds
// it to the peer with the enrolling token id; the row holds it sealed.
func TestConnectEnrollDB_CreateCredential_Happy(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	tokenID := 7
	mock.ExpectExec(`INSERT INTO connect_client_credentials.*ON CONFLICT \(peer_id\) DO UPDATE`).
		WithArgs(99, sealedSecretArg{g.agentKeyManager}, "host-a", "linux", "amd64", &tokenID).
		WillReturnResult(sqlmock.NewResult(1, 1))

	secret, err := g.CreateConnectClientCredential(context.Background(), 99, "host-a", "linux", "amd64", &tokenID)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if len(secret) != 128 {
		t.Errorf("expected 128 hex char (64-byte) secret, got len %d", len(secret))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestConnectEnrollDB_CreateCredential_DBError(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	mock.ExpectExec(`INSERT INTO connect_client_credentials`).
		WillReturnError(errors.New("boom"))
	if _, err := g.CreateConnectClientCredential(context.Background(), 1, "h", "linux", "amd64", nil); err == nil {
		t.Fatal("expected error")
	}
}

// ===== ValidateConnectClientJWT =====

// Legacy read: a row written before sealing holds the plain hex secret; a JWT
// signed with it still validates and the last_used_at touch fires.
func TestConnectEnrollDB_ValidateJWT_Happy(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	secret := "0123456789abcdef0123456789abcdef"
	tokenStr, err := services.IssueConnectJWT(55, "agent-1", secret)
	if err != nil {
		t.Fatalf("issue jwt: %v", err)
	}
	mock.ExpectQuery(`SELECT jwt_secret, is_revoked FROM connect_client_credentials WHERE peer_id = \$1`).
		WithArgs(55).
		WillReturnRows(sqlmock.NewRows([]string{"jwt_secret", "is_revoked"}).AddRow(secret, false))
	// TouchClientCredentialLastUsed (best-effort, error ignored but still issued).
	mock.ExpectExec(`UPDATE connect_client_credentials SET last_used_at = NOW\(\) WHERE peer_id = \$1`).
		WithArgs(55).
		WillReturnResult(sqlmock.NewResult(0, 1))

	peerID, err := g.ValidateConnectClientJWT(context.Background(), tokenStr)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if peerID != 55 {
		t.Errorf("expected peer 55, got %d", peerID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// Happy path: a JWT signed with the per-peer secret validates against the
// sealed row.
func TestConnectEnrollDB_ValidateJWT_SealedSecret_Happy(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	secret := "fedcba9876543210fedcba9876543210"
	tokenStr, err := services.IssueConnectJWT(56, "agent-1", secret)
	if err != nil {
		t.Fatalf("issue jwt: %v", err)
	}
	mock.ExpectQuery(`SELECT jwt_secret, is_revoked FROM connect_client_credentials WHERE peer_id = \$1`).
		WithArgs(56).
		WillReturnRows(sqlmock.NewRows([]string{"jwt_secret", "is_revoked"}).AddRow(connectSealed(t, g, secret), false))
	mock.ExpectExec(`UPDATE connect_client_credentials SET last_used_at = NOW\(\) WHERE peer_id = \$1`).
		WithArgs(56).
		WillReturnResult(sqlmock.NewResult(0, 1))

	peerID, err := g.ValidateConnectClientJWT(context.Background(), tokenStr)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if peerID != 56 {
		t.Errorf("expected peer 56, got %d", peerID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// connectSealed returns secret as connect_client_credentials.jwt_secret holds
// it: sealed with the gateway's master key.
func connectSealed(t *testing.T, g *Gateway, secret string) string {
	t.Helper()
	sealed, err := g.agentKeyManager.EncryptKey(secret)
	if err != nil {
		t.Fatalf("EncryptKey: %v", err)
	}
	return sealed
}

// Revoked credential: lookup returns is_revoked=true -> rejected BEFORE
// signature verification, no last_used_at touch.
func TestConnectEnrollDB_ValidateJWT_Revoked_Rejected(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	secret := "0123456789abcdef0123456789abcdef"
	tokenStr, err := services.IssueConnectJWT(55, "agent-1", secret)
	if err != nil {
		t.Fatalf("issue jwt: %v", err)
	}
	mock.ExpectQuery(`SELECT jwt_secret, is_revoked FROM connect_client_credentials WHERE peer_id = \$1`).
		WithArgs(55).
		WillReturnRows(sqlmock.NewRows([]string{"jwt_secret", "is_revoked"}).AddRow(secret, true))

	if _, err := g.ValidateConnectClientJWT(context.Background(), tokenStr); err == nil {
		t.Fatal("expected revoked credential to be rejected")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// Unknown peer: no credential row -> "no credentials for peer N", never a false
// success.
func TestConnectEnrollDB_ValidateJWT_UnknownPeer_NotFound(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	tokenStr, err := services.IssueConnectJWT(77, "agent-1", "whatever-secret")
	if err != nil {
		t.Fatalf("issue jwt: %v", err)
	}
	mock.ExpectQuery(`SELECT jwt_secret, is_revoked FROM connect_client_credentials WHERE peer_id = \$1`).
		WithArgs(77).
		WillReturnError(sql.ErrNoRows)

	if _, err := g.ValidateConnectClientJWT(context.Background(), tokenStr); err == nil {
		t.Fatal("expected not-found for unknown peer")
	}
}

// Wrong signature: credential exists but the JWT was signed with a different
// secret -> verification fails, peer rejected.
func TestConnectEnrollDB_ValidateJWT_BadSignature_Rejected(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	tokenStr, err := services.IssueConnectJWT(88, "agent-1", "attacker-secret")
	if err != nil {
		t.Fatalf("issue jwt: %v", err)
	}
	mock.ExpectQuery(`SELECT jwt_secret, is_revoked FROM connect_client_credentials WHERE peer_id = \$1`).
		WithArgs(88).
		WillReturnRows(sqlmock.NewRows([]string{"jwt_secret", "is_revoked"}).AddRow(connectSealed(t, g, "real-server-secret"), false))

	if _, err := g.ValidateConnectClientJWT(context.Background(), tokenStr); err == nil {
		t.Fatal("expected JWT signed with wrong secret to be rejected")
	}
}

// Unparseable token -> ExtractPeerIDFromJWT fails before any DB access.
func TestConnectEnrollDB_ValidateJWT_Garbage_Rejected(t *testing.T) {
	t.Parallel()
	g, _ := newConnectEnrollGateway(t)
	if _, err := g.ValidateConnectClientJWT(context.Background(), "not-a-jwt"); err == nil {
		t.Fatal("expected garbage token to be rejected")
	}
}

// A token with an owner passes the user id as the 14th INSERT argument (the
// SQL stores it via NULLIF($14, ”), so "" means no owner); the hint is $15.
func TestConnectEnrollDB_CreateToken_PassesUserID(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	now := time.Now().Truncate(time.Second)
	exp := now.Add(time.Hour)
	tok := &ConnectEnrollmentToken{
		Label: "laptop", InterfaceID: 7, PeerType: "device", TunnelType: "split",
		ExpiresAt: exp, MaxUses: 1, UserID: "u1",
	}
	mock.ExpectQuery(`INSERT INTO connect_enrollment_tokens .*user_id, token_hint.*NULLIF\(\$14, ''\), \$15`).
		WithArgs(
			sqlmock.AnyArg(),
			"laptop", 7, "device", "split",
			"", "", exp, 1, nil,
			false, "", false,
			"u1",             // user_id
			sqlmock.AnyArg(), // token_hint
		).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow(43, now))

	if err := g.CreateConnectEnrollmentToken(context.Background(), tok); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// The token list scans user_id into UserID ("" for tokens without an owner).
func TestConnectEnrollDB_GetTokens_ScansUserID(t *testing.T) {
	t.Parallel()
	g, mock := newConnectEnrollGateway(t)
	now := time.Now().Truncate(time.Second)
	rows := sqlmock.NewRows(enrollTokenListColumns).
		AddRow(1, hashEnrollmentToken("aa-plain-token"), "lap", 7, "wg0", "device",
			"split", "", "",
			now, 1, 0, false, nil, now,
			false, "", false, "u1", "oken").
		AddRow(2, hashEnrollmentToken("bb-plain-token"), "phone", 7, "wg0", "device",
			"split", "", "",
			now, 1, 0, false, nil, now,
			false, "", false, "", "oken")
	mock.ExpectQuery(`COALESCE\(t\.user_id, ''\), COALESCE\(t\.token_hint, ''\)\s+FROM connect_enrollment_tokens t`).
		WillReturnRows(rows)

	got, err := g.GetConnectEnrollmentTokens(context.Background(), 0)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d tokens", len(got))
	}
	if got[0].UserID != "u1" {
		t.Errorf("row0 UserID = %q, want u1", got[0].UserID)
	}
	if got[1].UserID != "" {
		t.Errorf("row1 UserID = %q, want empty", got[1].UserID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/lib/pq"
)

// enrollCovMockDB returns a sqlmock-backed *sql.DB plus the EnrollmentService
// under test, using regexp query matching against the inline SQL.
func enrollCovMockDB(t *testing.T) (*EnrollmentService, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return NewEnrollmentService(db), mock
}

// captureArgCov is a sqlmock argument that records the string it was given.
type captureArgCov struct{ v string }

func (c *captureArgCov) Match(v driver.Value) bool {
	s, ok := v.(string)
	c.v = s
	return ok
}

// enrollTokenCols are the columns returned by the list/get token selects.
func enrollTokenCols() []string {
	return []string{
		"id", "token", "token_hint", "label", "created_by", "location", "agent_tags",
		"expires_at", "used_at", "used_by_agent_id", "used_from_ip",
		"max_uses", "use_count", "is_revoked", "created_at",
	}
}

// TestGenerateEnrollmentTokenHappyCov covers the INSERT happy path and the
// returned token shape: hex token, applied defaults, and computed expiry.
func TestGenerateEnrollmentTokenHappyCov(t *testing.T) {
	svc, mock := enrollCovMockDB(t)

	created := time.Now()
	var storedTok, storedHint captureArgCov
	mock.ExpectQuery(`INSERT INTO agent_enrollment_tokens \(token, token_hint,`).
		WithArgs(&storedTok, &storedHint, sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow(42, created))

	before := time.Now()
	tok, err := svc.GenerateEnrollmentToken(context.Background(), "lab-1", "vienna", 12, 3, intPtrCov(7), []string{"prod"})
	if err != nil {
		t.Fatalf("GenerateEnrollmentToken: %v", err)
	}
	// The database receives only the digest and the hint, never the token.
	if storedTok.v != hashEnrollmentToken(tok.Token) {
		t.Fatalf("SECURITY: stored token %q is not the digest of the issued token", storedTok.v)
	}
	if storedHint.v != tok.Token[len(tok.Token)-4:] {
		t.Fatalf("stored hint %q, want last 4 chars of the token", storedHint.v)
	}
	if tok.ID != 42 {
		t.Fatalf("id = %d, want 42", tok.ID)
	}
	// 32 random bytes -> 64 hex chars.
	if len(tok.Token) != 64 {
		t.Fatalf("token len = %d, want 64", len(tok.Token))
	}
	if tok.Label != "lab-1" || tok.Location != "vienna" || tok.MaxUses != 3 {
		t.Fatalf("unexpected token meta: %+v", tok)
	}
	if tok.CreatedBy == nil || *tok.CreatedBy != 7 {
		t.Fatalf("unexpected created_by: %v", tok.CreatedBy)
	}
	if len(tok.AgentTags) != 1 || tok.AgentTags[0] != "prod" {
		t.Fatalf("unexpected tags: %v", tok.AgentTags)
	}
	if tok.UseCount != 0 || tok.IsRevoked {
		t.Fatalf("expected fresh unused token, got %+v", tok)
	}
	// 12h expiry: must be ~12h ahead of "before".
	wantMin := before.Add(11 * time.Hour)
	wantMax := before.Add(13 * time.Hour)
	if tok.ExpiresAt.Before(wantMin) || tok.ExpiresAt.After(wantMax) {
		t.Fatalf("expires_at %v not ~12h ahead of %v", tok.ExpiresAt, before)
	}
}

// TestGenerateEnrollmentTokenDefaultsCov covers the default-application
// branches: non-positive expiryHours/maxUses and nil tags.
func TestGenerateEnrollmentTokenDefaultsCov(t *testing.T) {
	svc, mock := enrollCovMockDB(t)

	created := time.Now()
	mock.ExpectQuery(`INSERT INTO agent_enrollment_tokens`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow(1, created))

	before := time.Now()
	tok, err := svc.GenerateEnrollmentToken(context.Background(), "l", "", 0, 0, nil, nil)
	if err != nil {
		t.Fatalf("GenerateEnrollmentToken: %v", err)
	}
	if tok.MaxUses != 1 {
		t.Fatalf("default maxUses = %d, want 1", tok.MaxUses)
	}
	if tok.AgentTags == nil || len(tok.AgentTags) != 0 {
		t.Fatalf("default tags = %v, want empty slice", tok.AgentTags)
	}
	if tok.CreatedBy != nil {
		t.Fatalf("created_by = %v, want nil", tok.CreatedBy)
	}
	// default 24h expiry.
	if tok.ExpiresAt.Before(before.Add(23*time.Hour)) || tok.ExpiresAt.After(before.Add(25*time.Hour)) {
		t.Fatalf("expires_at %v not ~24h ahead of %v", tok.ExpiresAt, before)
	}
}

// TestGenerateEnrollmentTokenErrorCov covers the INSERT failure path.
func TestGenerateEnrollmentTokenErrorCov(t *testing.T) {
	svc, mock := enrollCovMockDB(t)

	mock.ExpectQuery(`INSERT INTO agent_enrollment_tokens`).WillReturnError(sql.ErrConnDone)

	_, err := svc.GenerateEnrollmentToken(context.Background(), "l", "loc", 1, 1, nil, nil)
	if err == nil || !strings.Contains(err.Error(), "failed to create enrollment token") {
		t.Fatalf("expected create failure, got %v", err)
	}
}

// TestListEnrollmentTokensCov covers the list happy path including NULL-column
// handling (created_by, used_at, location) and the tags default.
func TestListEnrollmentTokensCov(t *testing.T) {
	svc, mock := enrollCovMockDB(t)

	exp := time.Now().Add(time.Hour)
	created := time.Now()
	rows := sqlmock.NewRows(enrollTokenCols()).
		// Row 1: fully populated, stored as a digest with its hint.
		AddRow(1, hashEnrollmentToken("tok1-plain-secret"), "cret", "label1", int64(5), "graz", pq.Array([]string{"a", "b"}),
			exp, time.Now(), "agent-x", "10.0.0.1", 2, 1, false, created).
		// Row 2: legacy plaintext row (no hint), NULL created_by/used_at/
		// location, NULL tags -> defaults.
		AddRow(2, "legacy-plain-tok2", "", "label2", nil, nil, nil,
			exp, nil, nil, nil, 1, 0, true, created)

	mock.ExpectQuery(`FROM agent_enrollment_tokens\s+ORDER BY created_at DESC`).
		WillReturnRows(rows)

	tokens, err := svc.ListEnrollmentTokens(context.Background())
	if err != nil {
		t.Fatalf("ListEnrollmentTokens: %v", err)
	}
	if len(tokens) != 2 {
		t.Fatalf("expected 2 tokens, got %d", len(tokens))
	}

	t0 := tokens[0]
	if t0.CreatedBy == nil || *t0.CreatedBy != 5 || t0.Location != "graz" {
		t.Fatalf("row0 unexpected: %+v", t0)
	}
	if t0.UsedAt == nil || t0.UsedByAgent != "agent-x" || t0.UsedFromIP != "10.0.0.1" {
		t.Fatalf("row0 usage fields unexpected: %+v", t0)
	}
	if len(t0.AgentTags) != 2 {
		t.Fatalf("row0 tags unexpected: %v", t0.AgentTags)
	}

	t1 := tokens[1]
	if t1.CreatedBy != nil || t1.Location != "" || t1.UsedAt != nil {
		t.Fatalf("row1 NULL handling unexpected: %+v", t1)
	}
	if t1.AgentTags == nil || len(t1.AgentTags) != 0 {
		t.Fatalf("row1 tags default unexpected: %v", t1.AgentTags)
	}
	if !t1.IsRevoked {
		t.Fatalf("row1 expected revoked")
	}

	// The list never carries the stored token; it shows only the hint.
	if t0.Token != "" || t1.Token != "" {
		t.Fatalf("SECURITY: listed tokens carry the stored token: %q %q", t0.Token, t1.Token)
	}
	if t0.TokenHint != "...cret" {
		t.Fatalf("row0 hint = %q, want ...cret", t0.TokenHint)
	}
	if t1.TokenHint != "...tok2" {
		t.Fatalf("row1 legacy hint = %q, want ...tok2", t1.TokenHint)
	}
}

// TestListEnrollmentTokensEmptyCov covers the empty-result path returning a
// non-nil empty slice.
func TestListEnrollmentTokensEmptyCov(t *testing.T) {
	svc, mock := enrollCovMockDB(t)

	mock.ExpectQuery(`FROM agent_enrollment_tokens\s+ORDER BY created_at DESC`).
		WillReturnRows(sqlmock.NewRows(enrollTokenCols()))

	tokens, err := svc.ListEnrollmentTokens(context.Background())
	if err != nil {
		t.Fatalf("ListEnrollmentTokens: %v", err)
	}
	if tokens == nil || len(tokens) != 0 {
		t.Fatalf("expected non-nil empty slice, got %v", tokens)
	}
}

// TestListEnrollmentTokensErrorCov covers the query error path.
func TestListEnrollmentTokensErrorCov(t *testing.T) {
	svc, mock := enrollCovMockDB(t)

	mock.ExpectQuery(`FROM agent_enrollment_tokens`).WillReturnError(sql.ErrConnDone)

	_, err := svc.ListEnrollmentTokens(context.Background())
	if err == nil || !strings.Contains(err.Error(), "failed to list enrollment tokens") {
		t.Fatalf("expected list failure, got %v", err)
	}
}

// TestGetEnrollmentTokenCov covers the single-token happy path with populated
// nullable columns.
func TestGetEnrollmentTokenCov(t *testing.T) {
	svc, mock := enrollCovMockDB(t)

	exp := time.Now().Add(time.Hour)
	created := time.Now()
	mock.ExpectQuery(`FROM agent_enrollment_tokens\s+WHERE id = \$1`).
		WithArgs(11).
		WillReturnRows(sqlmock.NewRows(enrollTokenCols()).
			AddRow(11, hashEnrollmentToken("tokX-plain"), "lain", "labelX", int64(3), "linz", pq.Array([]string{"edge"}),
				exp, time.Now(), "agent-y", "10.0.0.2", 5, 2, false, created))

	tok, err := svc.GetEnrollmentToken(context.Background(), 11)
	if err != nil {
		t.Fatalf("GetEnrollmentToken: %v", err)
	}
	if tok.ID != 11 || tok.Location != "linz" {
		t.Fatalf("unexpected token: %+v", tok)
	}
	// The stored digest is kept only for the comparison, never exposed.
	if tok.Token != "" || tok.TokenHint != "...lain" {
		t.Fatalf("token/hint unexpected: token=%q hint=%q", tok.Token, tok.TokenHint)
	}
	if tok.storedToken != hashEnrollmentToken("tokX-plain") {
		t.Fatalf("storedToken = %q, want the stored digest", tok.storedToken)
	}
	if !tok.matchesPresented("tokX-plain") || tok.matchesPresented("tokX-wrong") {
		t.Fatal("matchesPresented does not check the presented token against the digest")
	}
	if tok.CreatedBy == nil || *tok.CreatedBy != 3 {
		t.Fatalf("unexpected created_by: %v", tok.CreatedBy)
	}
	if tok.UsedAt == nil || tok.UsedByAgent != "agent-y" || tok.UsedFromIP != "10.0.0.2" {
		t.Fatalf("unexpected usage fields: %+v", tok)
	}
	if len(tok.AgentTags) != 1 || tok.AgentTags[0] != "edge" {
		t.Fatalf("unexpected tags: %v", tok.AgentTags)
	}
}

// TestGetEnrollmentTokenNotFoundCov covers the sql.ErrNoRows branch.
func TestGetEnrollmentTokenNotFoundCov(t *testing.T) {
	svc, mock := enrollCovMockDB(t)

	mock.ExpectQuery(`FROM agent_enrollment_tokens\s+WHERE id = \$1`).
		WithArgs(99).WillReturnError(sql.ErrNoRows)

	_, err := svc.GetEnrollmentToken(context.Background(), 99)
	if err == nil || !strings.Contains(err.Error(), "enrollment token not found") {
		t.Fatalf("expected not-found error, got %v", err)
	}
}

// TestGetEnrollmentTokenErrorCov covers a non-ErrNoRows scan failure.
func TestGetEnrollmentTokenErrorCov(t *testing.T) {
	svc, mock := enrollCovMockDB(t)

	mock.ExpectQuery(`FROM agent_enrollment_tokens\s+WHERE id = \$1`).
		WithArgs(5).WillReturnError(sql.ErrConnDone)

	_, err := svc.GetEnrollmentToken(context.Background(), 5)
	if err == nil || !strings.Contains(err.Error(), "failed to get enrollment token") {
		t.Fatalf("expected get failure, got %v", err)
	}
}

// TestRevokeEnrollmentTokenCov covers the happy revoke path.
func TestRevokeEnrollmentTokenCov(t *testing.T) {
	svc, mock := enrollCovMockDB(t)

	mock.ExpectExec(`UPDATE agent_enrollment_tokens SET is_revoked = true WHERE id = \$1 AND is_revoked = false`).
		WithArgs(8).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := svc.RevokeEnrollmentToken(context.Background(), 8); err != nil {
		t.Fatalf("RevokeEnrollmentToken: %v", err)
	}
}

// TestRevokeEnrollmentTokenNotFoundCov covers the zero-rows branch.
func TestRevokeEnrollmentTokenNotFoundCov(t *testing.T) {
	svc, mock := enrollCovMockDB(t)

	mock.ExpectExec(`UPDATE agent_enrollment_tokens SET is_revoked = true`).
		WithArgs(8).
		WillReturnResult(sqlmock.NewResult(0, 0))

	err := svc.RevokeEnrollmentToken(context.Background(), 8)
	if err == nil || !strings.Contains(err.Error(), "not found or already revoked") {
		t.Fatalf("expected not-found error, got %v", err)
	}
}

// TestRevokeEnrollmentTokenErrorCov covers the exec error branch.
func TestRevokeEnrollmentTokenErrorCov(t *testing.T) {
	svc, mock := enrollCovMockDB(t)

	mock.ExpectExec(`UPDATE agent_enrollment_tokens SET is_revoked = true`).
		WithArgs(8).WillReturnError(sql.ErrConnDone)

	err := svc.RevokeEnrollmentToken(context.Background(), 8)
	if err == nil || !strings.Contains(err.Error(), "failed to revoke enrollment token") {
		t.Fatalf("expected revoke failure, got %v", err)
	}
}

// TestDeleteEnrollmentTokenCov covers the happy delete path (revoked/expired/used).
func TestDeleteEnrollmentTokenCov(t *testing.T) {
	svc, mock := enrollCovMockDB(t)

	mock.ExpectExec(`DELETE FROM agent_enrollment_tokens\s+WHERE id = \$1`).
		WithArgs(3).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := svc.DeleteEnrollmentToken(context.Background(), 3); err != nil {
		t.Fatalf("DeleteEnrollmentToken: %v", err)
	}
}

// TestDeleteEnrollmentTokenActiveCov covers the zero-rows branch (still active).
func TestDeleteEnrollmentTokenActiveCov(t *testing.T) {
	svc, mock := enrollCovMockDB(t)

	mock.ExpectExec(`DELETE FROM agent_enrollment_tokens`).
		WithArgs(3).
		WillReturnResult(sqlmock.NewResult(0, 0))

	err := svc.DeleteEnrollmentToken(context.Background(), 3)
	if err == nil || !strings.Contains(err.Error(), "still active") {
		t.Fatalf("expected still-active error, got %v", err)
	}
}

// TestDeleteEnrollmentTokenErrorCov covers the exec error branch.
func TestDeleteEnrollmentTokenErrorCov(t *testing.T) {
	svc, mock := enrollCovMockDB(t)

	mock.ExpectExec(`DELETE FROM agent_enrollment_tokens`).
		WithArgs(3).WillReturnError(sql.ErrConnDone)

	err := svc.DeleteEnrollmentToken(context.Background(), 3)
	if err == nil || !strings.Contains(err.Error(), "failed to delete enrollment token") {
		t.Fatalf("expected delete failure, got %v", err)
	}
}

func intPtrCov(v int) *int { return &v }

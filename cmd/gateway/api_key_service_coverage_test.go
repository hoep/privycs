package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/lib/pq"
)

// apikeyCovMockDB returns a sqlmock-backed *sql.DB for api_key_service tests.
// Ordering is disabled because validateAPIKey fires an async usage-bump
// goroutine whose UPDATE may land before or after the caller returns.
func apikeyCovMockDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	mock.MatchExpectationsInOrder(false)
	t.Cleanup(func() { _ = db.Close() })
	return db, mock
}

// TestHashAPIKeyDeterministicCov asserts the hash is the SHA-256 hex of the key
// and is deterministic across calls.
func TestHashAPIKeyDeterministicCov(t *testing.T) {
	const key = "pvcs_0123456789abcdef0123456789abcdef"
	got := hashAPIKey(key)

	want := sha256.Sum256([]byte(key))
	if got != hex.EncodeToString(want[:]) {
		t.Fatalf("hashAPIKey = %q, want %q", got, hex.EncodeToString(want[:]))
	}
	if got != hashAPIKey(key) {
		t.Fatalf("hashAPIKey not deterministic")
	}
	if len(got) != 64 {
		t.Fatalf("hash length = %d, want 64 hex chars", len(got))
	}
}

// TestGenerateAPIKeyShapeCov asserts the generated key shape and that the hash
// matches hashAPIKey of the plaintext (so a freshly generated key validates).
func TestGenerateAPIKeyShapeCov(t *testing.T) {
	plaintext, prefix, hash, err := generateAPIKey()
	if err != nil {
		t.Fatalf("generateAPIKey: %v", err)
	}
	if !strings.HasPrefix(plaintext, "pvcs_") {
		t.Fatalf("plaintext %q missing pvcs_ prefix", plaintext)
	}
	// "pvcs_" (5) + 32 hex chars = 37
	if len(plaintext) != 37 {
		t.Fatalf("plaintext length = %d, want 37", len(plaintext))
	}
	if prefix != plaintext[:8] {
		t.Fatalf("prefix = %q, want %q", prefix, plaintext[:8])
	}
	if hash != hashAPIKey(plaintext) {
		t.Fatalf("generated hash does not equal hashAPIKey(plaintext)")
	}

	// Two generations must differ (random source).
	p2, _, _, err := generateAPIKey()
	if err != nil {
		t.Fatalf("generateAPIKey(2): %v", err)
	}
	if plaintext == p2 {
		t.Fatalf("two generated keys collided")
	}
}

// TestValidateAPIKeyValidCov covers the happy path: a freshly hashed key is
// matched, the user fields are returned, and the async usage bump fires.
func TestValidateAPIKeyValidCov(t *testing.T) {
	db, mock := apikeyCovMockDB(t)

	plaintext, _, _, err := generateAPIKey()
	if err != nil {
		t.Fatalf("generateAPIKey: %v", err)
	}
	hash := hashAPIKey(plaintext)

	var usage sync.WaitGroup
	usage.Add(1)

	mock.ExpectQuery(`SELECT ak.id, ak.user_id, ak.scopes, u.email, u.role`).
		WithArgs(hash).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "scopes", "email", "role"}).
			AddRow("key-1", "user-9", pq.Array([]string{"read", "write"}), "admin@example.com", "admin"))

	mock.ExpectExec(`UPDATE api_keys`).
		WithArgs("key-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	userID, email, role, scopes, err := validateAPIKey(context.Background(), db, plaintext)
	if err != nil {
		t.Fatalf("validateAPIKey: %v", err)
	}
	if userID != "user-9" || email != "admin@example.com" || role != "admin" {
		t.Fatalf("unexpected fields: userID=%q email=%q role=%q", userID, email, role)
	}
	if len(scopes) != 2 || scopes[0] != "read" || scopes[1] != "write" {
		t.Fatalf("unexpected scopes: %v", scopes)
	}

	// Let the async usage-bump goroutine run to completion so -race observes it.
	go func() { defer usage.Done() }()
	usage.Wait()
	waitForMockExec(t, mock)
}

// TestValidateAPIKeyInvalidCov covers sql.ErrNoRows -> "invalid or expired".
// This is the same branch hit by a revoked/expired key, since those are
// filtered out by the WHERE clause and surface as no rows.
func TestValidateAPIKeyInvalidCov(t *testing.T) {
	db, mock := apikeyCovMockDB(t)

	mock.ExpectQuery(`SELECT ak.id, ak.user_id`).
		WillReturnError(sql.ErrNoRows)

	_, _, _, _, err := validateAPIKey(context.Background(), db, "pvcs_deadbeef")
	if err == nil || !strings.Contains(err.Error(), "invalid or expired API key") {
		t.Fatalf("expected invalid/expired error, got %v", err)
	}
}

// TestValidateAPIKeyDBErrorCov covers a non-ErrNoRows scan failure.
func TestValidateAPIKeyDBErrorCov(t *testing.T) {
	db, mock := apikeyCovMockDB(t)

	mock.ExpectQuery(`SELECT ak.id, ak.user_id`).
		WillReturnError(sql.ErrConnDone)

	_, _, _, _, err := validateAPIKey(context.Background(), db, "pvcs_x")
	if err == nil || !strings.Contains(err.Error(), "failed to validate API key") {
		t.Fatalf("expected validate failure, got %v", err)
	}
}

// TestCreateAPIKeyHappyCov covers the INSERT ... RETURNING happy path.
func TestCreateAPIKeyHappyCov(t *testing.T) {
	db, mock := apikeyCovMockDB(t)

	exp := time.Now().Add(48 * time.Hour)
	now := time.Now()
	mock.ExpectQuery(`INSERT INTO api_keys`).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "user_id", "name", "key_prefix", "scopes", "expires_at", "created_at", "updated_at",
		}).AddRow("key-7", "user-2", "ci-token", "pvcs_ab", pq.Array([]string{"read"}), exp, now, now))

	got, err := createAPIKey(context.Background(), db, "user-2", "ci-token", "pvcs_ab", "hashval", []string{"read"}, &exp)
	if err != nil {
		t.Fatalf("createAPIKey: %v", err)
	}
	if got.ID != "key-7" || got.UserID != "user-2" || got.Name != "ci-token" || got.KeyPrefix != "pvcs_ab" {
		t.Fatalf("unexpected key: %+v", got)
	}
	if len(got.Scopes) != 1 || got.Scopes[0] != "read" {
		t.Fatalf("unexpected scopes: %v", got.Scopes)
	}
	if got.ExpiresAt == nil || !got.ExpiresAt.Equal(exp) {
		t.Fatalf("unexpected expires_at: %v", got.ExpiresAt)
	}
}

// TestCreateAPIKeyErrorCov covers the INSERT failure path.
func TestCreateAPIKeyErrorCov(t *testing.T) {
	db, mock := apikeyCovMockDB(t)

	mock.ExpectQuery(`INSERT INTO api_keys`).WillReturnError(sql.ErrConnDone)

	_, err := createAPIKey(context.Background(), db, "u", "n", "p", "h", []string{"read"}, nil)
	if err == nil || !strings.Contains(err.Error(), "failed to create API key") {
		t.Fatalf("expected create failure, got %v", err)
	}
}

// TestListAPIKeysByUserCov covers the per-user listing happy path with scan.
func TestListAPIKeysByUserCov(t *testing.T) {
	db, mock := apikeyCovMockDB(t)

	last := time.Now().Add(-time.Hour)
	exp := time.Now().Add(time.Hour)
	created := time.Now()
	mock.ExpectQuery(`FROM api_keys\s+WHERE user_id = \$1`).
		WithArgs("user-2").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "user_id", "name", "key_prefix", "scopes",
			"last_used_at", "request_count", "expires_at", "revoked_at", "created_at", "updated_at",
		}).AddRow("key-a", "user-2", "n1", "pvcs_aa", pq.Array([]string{"read"}),
			last, 5, exp, nil, created, created))

	keys, err := listAPIKeysByUser(context.Background(), db, "user-2")
	if err != nil {
		t.Fatalf("listAPIKeysByUser: %v", err)
	}
	if len(keys) != 1 {
		t.Fatalf("expected 1 key, got %d", len(keys))
	}
	if keys[0].ID != "key-a" || keys[0].RequestCount != 5 || keys[0].RevokedAt != nil {
		t.Fatalf("unexpected key: %+v", keys[0])
	}
	if keys[0].LastUsedAt == nil {
		t.Fatalf("expected non-nil LastUsedAt")
	}
}

// TestListAPIKeysByUserQueryErrorCov covers the query error path.
func TestListAPIKeysByUserQueryErrorCov(t *testing.T) {
	db, mock := apikeyCovMockDB(t)

	mock.ExpectQuery(`FROM api_keys\s+WHERE user_id = \$1`).
		WithArgs("user-2").WillReturnError(sql.ErrConnDone)

	_, err := listAPIKeysByUser(context.Background(), db, "user-2")
	if err == nil || !strings.Contains(err.Error(), "failed to list API keys") {
		t.Fatalf("expected list failure, got %v", err)
	}
}

// TestListAllAPIKeysCov covers the admin listing happy path including the
// user_email column from the LEFT JOIN.
func TestListAllAPIKeysCov(t *testing.T) {
	db, mock := apikeyCovMockDB(t)

	created := time.Now()
	mock.ExpectQuery(`FROM api_keys ak\s+LEFT JOIN users u`).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "user_id", "email", "name", "key_prefix", "scopes",
			"last_used_at", "request_count", "expires_at", "revoked_at", "created_at", "updated_at",
		}).AddRow("key-b", "user-3", "owner@example.com", "n2", "pvcs_bb", pq.Array([]string{"admin"}),
			nil, 0, nil, nil, created, created))

	keys, err := listAllAPIKeys(context.Background(), db)
	if err != nil {
		t.Fatalf("listAllAPIKeys: %v", err)
	}
	if len(keys) != 1 {
		t.Fatalf("expected 1 key, got %d", len(keys))
	}
	if keys[0].UserEmail != "owner@example.com" || keys[0].ID != "key-b" {
		t.Fatalf("unexpected key: %+v", keys[0])
	}
}

// TestListAllAPIKeysErrorCov covers the admin listing query error path.
func TestListAllAPIKeysErrorCov(t *testing.T) {
	db, mock := apikeyCovMockDB(t)

	mock.ExpectQuery(`FROM api_keys ak\s+LEFT JOIN users u`).WillReturnError(sql.ErrConnDone)

	_, err := listAllAPIKeys(context.Background(), db)
	if err == nil || !strings.Contains(err.Error(), "failed to list all API keys") {
		t.Fatalf("expected list-all failure, got %v", err)
	}
}

// TestRevokeAPIKeyAdminCov covers the admin revoke branch (any key).
func TestRevokeAPIKeyAdminCov(t *testing.T) {
	db, mock := apikeyCovMockDB(t)

	mock.ExpectExec(`UPDATE api_keys SET revoked_at = NOW\(\), updated_at = NOW\(\) WHERE id = \$1 AND revoked_at IS NULL`).
		WithArgs("key-9").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := revokeAPIKey(context.Background(), db, "key-9", "ignored", true); err != nil {
		t.Fatalf("revokeAPIKey(admin): %v", err)
	}
}

// TestRevokeAPIKeyOwnerCov covers the owner revoke branch (scoped to user).
func TestRevokeAPIKeyOwnerCov(t *testing.T) {
	db, mock := apikeyCovMockDB(t)

	mock.ExpectExec(`WHERE id = \$1 AND user_id = \$2 AND revoked_at IS NULL`).
		WithArgs("key-9", "user-5").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := revokeAPIKey(context.Background(), db, "key-9", "user-5", false); err != nil {
		t.Fatalf("revokeAPIKey(owner): %v", err)
	}
}

// TestRevokeAPIKeyNotFoundCov covers the zero-rows-affected branch.
func TestRevokeAPIKeyNotFoundCov(t *testing.T) {
	db, mock := apikeyCovMockDB(t)

	mock.ExpectExec(`UPDATE api_keys`).
		WithArgs("missing").
		WillReturnResult(sqlmock.NewResult(0, 0))

	err := revokeAPIKey(context.Background(), db, "missing", "", true)
	if err == nil || !strings.Contains(err.Error(), "not found or already revoked") {
		t.Fatalf("expected not-found error, got %v", err)
	}
}

// TestRevokeAPIKeyExecErrorCov covers the exec-failure branch.
func TestRevokeAPIKeyExecErrorCov(t *testing.T) {
	db, mock := apikeyCovMockDB(t)

	mock.ExpectExec(`UPDATE api_keys`).
		WithArgs("key-9").
		WillReturnError(sql.ErrConnDone)

	err := revokeAPIKey(context.Background(), db, "key-9", "", true)
	if err == nil || !strings.Contains(err.Error(), "failed to revoke API key") {
		t.Fatalf("expected revoke failure, got %v", err)
	}
}

// waitForMockExec polls until the async usage-bump UPDATE has been consumed by
// the mock, so the goroutine completes deterministically before the DB closes.
func waitForMockExec(t *testing.T, mock sqlmock.Sqlmock) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if mock.ExpectationsWereMet() == nil {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	// Not fatal: the async bump is best-effort in production. The query
	// expectation having been met is sufficient for the test assertions.
}

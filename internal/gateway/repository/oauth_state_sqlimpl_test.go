package repository

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestOAuthStateSQL_GetOAuthStateByTokenRow verifies the token lookup.
func TestOAuthStateSQL_GetOAuthStateByTokenRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM oauth_states\s+WHERE state_token = \$1`).
		WithArgs("tok").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("s1"))

	var id string
	if err := NewOAuthStateSQL(db).GetOAuthStateByTokenRow(context.Background(), "tok").Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != "s1" {
		t.Errorf("got %q", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOAuthStateSQL_MarkOAuthStateUsed verifies the single-use consume.
func TestOAuthStateSQL_MarkOAuthStateUsed(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE oauth_states SET used_at = \$1 WHERE id = \$2`).
		WithArgs("2026-06-02", "s1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewOAuthStateSQL(db).MarkOAuthStateUsed(context.Background(), "2026-06-02", "s1"); err != nil {
		t.Fatalf("MarkOAuthStateUsed: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOAuthStateSQL_DeleteExpiredOAuthStates verifies the cleanup returns a
// result for the count.
func TestOAuthStateSQL_DeleteExpiredOAuthStates(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`DELETE FROM oauth_states WHERE expires_at < NOW\(\)$`).
		WillReturnResult(sqlmock.NewResult(0, 4))

	res, err := NewOAuthStateSQL(db).DeleteExpiredOAuthStates(context.Background())
	if err != nil {
		t.Fatalf("DeleteExpiredOAuthStates: %v", err)
	}
	if n, _ := res.RowsAffected(); n != 4 {
		t.Errorf("rows affected = %d, want 4", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// REGRESSION: the cleanup must not filter on used_at.
//
// It used to read "... AND used_at IS NULL", so a state that had been redeemed
// was never collected -- and a successful login redeems its state, so that was
// nearly every row. Production held 188 rows, all with used_at set, the oldest
// almost a year old, while /api/v1/oauth/start remained unauthenticated. The
// two together are an unbounded-growth vector: anyone can mint rows, nothing
// removes them.
//
// Re-adding the condition would restore that, so assert on the query text --
// sqlmock cannot observe which rows a predicate would have spared.
func TestOAuthStateSQL_DeleteExpired_DoesNotSpareUsedRows(t *testing.T) {
	src, err := os.ReadFile("oauth_state_sqlimpl.go")
	if err != nil {
		t.Fatalf("read source: %v", err)
	}
	s := string(src)
	start := strings.Index(s, "func (r *OAuthStateSQL) DeleteExpiredOAuthStates(")
	if start < 0 {
		t.Fatal("DeleteExpiredOAuthStates not found")
	}
	body := s[start:]
	if end := strings.Index(body, "\n}\n"); end > 0 {
		body = body[:end]
	}

	if strings.Contains(body, "used_at") {
		t.Error("cleanup filters on used_at again -- redeemed states would accumulate forever")
	}
	if !strings.Contains(body, "expires_at < NOW()") {
		t.Error("cleanup no longer bounds by expires_at -- it would delete live states")
	}
}

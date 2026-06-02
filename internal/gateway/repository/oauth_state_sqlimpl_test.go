package repository

import (
	"context"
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

	mock.ExpectExec(`DELETE FROM oauth_states WHERE expires_at < NOW\(\) AND used_at IS NULL`).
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

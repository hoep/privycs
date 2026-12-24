package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestSelfServiceSQL_UpdateOwnProfile verifies the keep-on-empty profile
// update binds (first, last, email, id) in order.
func TestSelfServiceSQL_UpdateOwnProfile(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE users SET first_name = COALESCE\(NULLIF\(\$1, ''\), first_name\)`).
		WithArgs("First", "Last", "a@b.c", "u1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewSelfServiceSQL(db).UpdateOwnProfile(context.Background(), "First", "Last", "a@b.c", "u1"); err != nil {
		t.Fatalf("UpdateOwnProfile: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestSelfServiceSQL_RevokeOwnSession verifies the id-or-token revoke
// returns rows affected for the not-found check.
func TestSelfServiceSQL_RevokeOwnSession(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE user_sessions SET revoked = true`).
		WithArgs("sess1", "u1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	n, err := NewSelfServiceSQL(db).RevokeOwnSession(context.Background(), "sess1", "u1")
	if err != nil {
		t.Fatalf("RevokeOwnSession: %v", err)
	}
	if n != 1 {
		t.Errorf("got rowsAffected %d, want 1", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestSelfServiceSQL_GetServerPublicKeyRow verifies the server-key lookup
// binds (interface, agent) and returns the scanned key.
func TestSelfServiceSQL_GetServerPublicKeyRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT public_key FROM wireguard_interfaces WHERE interface_name = \$1 AND agent_id = \$2`).
		WithArgs("wg0", "agentA").
		WillReturnRows(sqlmock.NewRows([]string{"public_key"}).AddRow("PUBKEY="))

	var k string
	if err := NewSelfServiceSQL(db).GetServerPublicKeyRow(context.Background(), "wg0", "agentA").Scan(&k); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if k != "PUBKEY=" {
		t.Errorf("got %q, want PUBKEY=", k)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestSelfServiceSQL_ListOwnSessionsRows verifies the active-sessions
// read filters revoked=false and hands rows back.
func TestSelfServiceSQL_ListOwnSessionsRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM user_sessions\s+WHERE user_id = \$1 AND revoked = false AND expires_at > CURRENT_TIMESTAMP`).
		WithArgs("u1", "tok").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("s1"))

	rows, err := NewSelfServiceSQL(db).ListOwnSessionsRows(context.Background(), "u1", "tok")
	if err != nil {
		t.Fatalf("ListOwnSessionsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one session row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

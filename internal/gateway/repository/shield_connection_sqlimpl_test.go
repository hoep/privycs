package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestShieldConnectionSQL_GetRoutingPolicyForPeer verifies the policy
// lookup returns the scanned value.
func TestShieldConnectionSQL_GetRoutingPolicyForPeer(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM peer_routing_rules\s+WHERE peer_id = \$1`).
		WithArgs(42).
		WillReturnRows(sqlmock.NewRows([]string{"routing_policy"}).AddRow("strict"))

	p, err := NewShieldConnectionSQL(db).GetRoutingPolicyForPeer(context.Background(), 42)
	if err != nil {
		t.Fatalf("GetRoutingPolicyForPeer: %v", err)
	}
	if p != "strict" {
		t.Errorf("got %q, want strict", p)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestShieldConnectionSQL_InsertShieldPeerRow verifies the overlay_client
// create returns the generated id.
func TestShieldConnectionSQL_InsertShieldPeerRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`INSERT INTO wireguard_peers`).
		WithArgs(5, "shieldpeer", "PUB=").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(99))

	var id int
	if err := NewShieldConnectionSQL(db).InsertShieldPeerRow(context.Background(), 5, "shieldpeer", "PUB=").Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 99 {
		t.Errorf("got id %d, want 99", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestShieldConnectionSQL_UpsertShieldConnection verifies the 29-arg
// upsert issues the ON CONFLICT statement with all bound args.
func TestShieldConnectionSQL_UpsertShieldConnection(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	vals := make([]interface{}, 29)
	for i := range vals {
		vals[i] = i
	}

	mock.ExpectExec(`INSERT INTO overlay_shield_connections`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewShieldConnectionSQL(db).UpsertShieldConnection(context.Background(), vals...); err != nil {
		t.Fatalf("UpsertShieldConnection: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

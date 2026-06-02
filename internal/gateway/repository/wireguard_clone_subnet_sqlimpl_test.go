package repository

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestWireGuardSQL_InsertClonedPeerRow verifies the 20-col clone insert returns
// the new id.
func TestWireGuardSQL_InsertClonedPeerRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)INSERT INTO wireguard_peers\s+\(interface_id, public_key, peer_name, private_key_encrypted.*RETURNING id`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(123))

	vals := make([]interface{}, 18)
	for i := range vals {
		vals[i] = i
	}
	var newID int
	if err := NewWireGuardSQL(db).InsertClonedPeerRow(context.Background(), vals...).Scan(&newID); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if newID != 123 {
		t.Errorf("got %d, want 123", newID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWireGuardSQL_ClearPeerOverlayVethSubnet verifies the release UPDATE binds
// the peer id.
func TestWireGuardSQL_ClearPeerOverlayVethSubnet(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`(?s)UPDATE wireguard_peers\s+SET overlay_veth_subnet = NULL\s+WHERE id = \$1`).
		WithArgs(7).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewWireGuardSQL(db).ClearPeerOverlayVethSubnet(context.Background(), 7); err != nil {
		t.Fatalf("ClearPeerOverlayVethSubnet: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWireGuardSQL_GetPeerOverlayVethSubnetRow verifies the allocated-subnet
// read binds the peer id.
func TestWireGuardSQL_GetPeerOverlayVethSubnetRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)SELECT overlay_veth_subnet::text\s+FROM wireguard_peers\s+WHERE id = \$1`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"subnet"}).AddRow("10.200.130.0/28"))

	var subnet sql.NullString
	if err := NewWireGuardSQL(db).GetPeerOverlayVethSubnetRow(context.Background(), 7).Scan(&subnet); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if !subnet.Valid || subnet.String != "10.200.130.0/28" {
		t.Errorf("got %q (valid=%v)", subnet.String, subnet.Valid)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

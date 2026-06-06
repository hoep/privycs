package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestWireGuardSQL_GetInterfaceAgentNameObfuscationRow verifies the 3-col
// parent-interface read binds the interface id.
func TestWireGuardSQL_GetInterfaceAgentNameObfuscationRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)SELECT agent_id, interface_name, COALESCE\(obfuscation_enabled, false\)\s+FROM wireguard_interfaces\s+WHERE id = \$1`).
		WithArgs(3).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id", "interface_name", "obf"}).
			AddRow("agent-1", "awgShield1", true))

	var agentID, ifaceName string
	var obf bool
	err = NewWireGuardSQL(db).GetInterfaceAgentNameObfuscationRow(context.Background(), 3).
		Scan(&agentID, &ifaceName, &obf)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if ifaceName != "awgShield1" || !obf {
		t.Errorf("got iface=%q obf=%v", ifaceName, obf)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWireGuardSQL_InsertPeerWithObfuscationRow verifies the 10-col peer
// insert (incl. obfuscation_overrides) returns the id; encrypted blobs opaque.
func TestWireGuardSQL_InsertPeerWithObfuscationRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)INSERT INTO wireguard_peers \(.*obfuscation_overrides,.*\) VALUES \(\$1, \$2, \$3, \$4, \$5, \$6, \$7, \$8, \$9, \$10::jsonb, NOW\(\), NOW\(\)\)\s+RETURNING id`).
		WithArgs(3, "PUB", "peer1", "ENC_PSK", "10.0.0.2/32", 25, "shield", "ENC_PRIV", "aes-256-gcm", nil).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(99))

	var peerID int
	err = NewWireGuardSQL(db).InsertPeerWithObfuscationRow(context.Background(),
		3, "PUB", "peer1", "ENC_PSK", "10.0.0.2/32", 25, "shield", "ENC_PRIV", "aes-256-gcm", nil).Scan(&peerID)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if peerID != 99 {
		t.Errorf("got %d, want 99", peerID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

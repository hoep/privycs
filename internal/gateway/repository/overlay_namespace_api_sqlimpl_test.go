package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestOverlayNamespaceAPISQL_GetPeerNamespaceRow verifies the peer-namespace
// lookup binds both keys.
func TestOverlayNamespaceAPISQL_GetPeerNamespaceRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM wireguard_peers`).
		WithArgs(7, 3).
		WillReturnRows(sqlmock.NewRows([]string{"network_namespace"}).AddRow("ns-overlay-peer7"))

	var ns string
	if err := NewOverlayNamespaceAPISQL(db).GetPeerNamespaceRow(context.Background(), 7, 3).Scan(&ns); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if ns != "ns-overlay-peer7" {
		t.Errorf("got %q", ns)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOverlayNamespaceAPISQL_UpdatePeerNamespaceSync verifies the 4-param sync
// write-back.
func TestOverlayNamespaceAPISQL_UpdatePeerNamespaceSync(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE wireguard_peers`).
		WithArgs(true, "hash", "active", 7).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err = NewOverlayNamespaceAPISQL(db).UpdatePeerNamespaceSync(context.Background(), true, "hash", "active", 7)
	if err != nil {
		t.Fatalf("UpdatePeerNamespaceSync: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOverlayNamespaceAPISQL_ListAgentAutostartPeerConfigsRows verifies the
// autostart-config reader executes (private_key blob opaque).
func TestOverlayNamespaceAPISQL_ListAgentAutostartPeerConfigsRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM wireguard_peers p`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "peer_name"}).AddRow(1, "peer"))

	rows, err := NewOverlayNamespaceAPISQL(db).ListAgentAutostartPeerConfigsRows(context.Background(), "agent-1")
	if err != nil {
		t.Fatalf("ListAgentAutostartPeerConfigsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

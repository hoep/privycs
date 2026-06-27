package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// TestOverlayNamespaceAPISQL_GetPeerInterfaceIDRow verifies the deactivate
// lookup scans interface_id.
func TestOverlayNamespaceAPISQL_GetPeerInterfaceIDRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT interface_id\s+FROM wireguard_peers\s+WHERE id = \$1`).
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"interface_id"}).AddRow(42))

	var ifaceID int
	if err := NewOverlayNamespaceAPISQL(db).GetPeerInterfaceIDRow(context.Background(), 5).Scan(&ifaceID); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if ifaceID != 42 {
		t.Fatalf("interface_id = %d, want 42", ifaceID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOverlayNamespaceAPISQL_ListOverlayNamespacesRows verifies the multi-column
// namespace listing scans in source order.
func TestOverlayNamespaceAPISQL_ListOverlayNamespacesRows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`FROM wireguard_peers p\s+WHERE p.peer_type = 'overlay'`).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "network_namespace", "country_code", "endpoint", "interface_id", "is_active",
		}).AddRow(7, "ns-overlay", "DE", "1.2.3.4:51820", 3, true))

	rows, err := NewOverlayNamespaceAPISQL(db).ListOverlayNamespacesRows(context.Background())
	if err != nil {
		t.Fatalf("ListOverlayNamespacesRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	var (
		id, interfaceID int
		ns, cc, ep      string
		active          bool
	)
	if err := rows.Scan(&id, &ns, &cc, &ep, &interfaceID, &active); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOverlayNamespaceAPISQL_GetNamespaceStatusRow verifies the status lookup
// scans its four columns.
func TestOverlayNamespaceAPISQL_GetNamespaceStatusRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`WHERE p.network_namespace = \$1`).
		WithArgs("ns-overlay").
		WillReturnRows(sqlmock.NewRows([]string{"id", "interface_id", "peer_name", "health_status"}).
			AddRow(7, 3, "peer-a", "online"))

	var (
		id, ifaceID  int
		name, health string
	)
	err := NewOverlayNamespaceAPISQL(db).
		GetNamespaceStatusRow(context.Background(), "ns-overlay").
		Scan(&id, &ifaceID, &name, &health)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOverlayNamespaceAPISQL_ListAgentOverlayPeerNamesRows_Error verifies the
// query error path propagates.
func TestOverlayNamespaceAPISQL_ListAgentOverlayPeerNamesRows_Error(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT p.peer_name\s+FROM wireguard_peers p`).
		WithArgs("agent-1").
		WillReturnError(errors.New("boom"))

	if _, err := NewOverlayNamespaceAPISQL(db).ListAgentOverlayPeerNamesRows(context.Background(), "agent-1"); err == nil {
		t.Fatal("expected error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOverlayNamespaceAPISQL_ListAgentOverlayPeerNamesRows_Happy verifies the
// happy path yields a peer name.
func TestOverlayNamespaceAPISQL_ListAgentOverlayPeerNamesRows_Happy(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT p.peer_name\s+FROM wireguard_peers p`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"peer_name"}).AddRow("peer-a"))

	rows, err := NewOverlayNamespaceAPISQL(db).ListAgentOverlayPeerNamesRows(context.Background(), "agent-1")
	if err != nil {
		t.Fatalf("ListAgentOverlayPeerNamesRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

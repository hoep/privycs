package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// TestOverlayCleanupSQL_ListAgentOpenVPNClientBypassIPsRows verifies the ovpn
// bypass-IP reader scans its six host()-rendered columns in source order.
func TestOverlayCleanupSQL_ListAgentOpenVPNClientBypassIPsRows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`FROM openvpn_clients c\s+JOIN openvpn_interfaces i`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{
			"assigned_ip", "assigned_ip_ipv6", "assigned_ipv6",
			"virtual_address", "virtual_address_ipv6", "static_ip",
		}).AddRow("10.8.0.2", "", "fd00::2", "10.8.0.3", "", "10.8.0.99"))

	rows, err := NewOverlayCleanupSQL(db).ListAgentOpenVPNClientBypassIPsRows(context.Background(), "agent-1")
	if err != nil {
		t.Fatalf("ListAgentOpenVPNClientBypassIPsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	var a, b, c, d, e, f string
	if err := rows.Scan(&a, &b, &c, &d, &e, &f); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOverlayCleanupSQL_ListAgentIPSecConnVIPsRows verifies the ipsec VIP reader
// scans both columns.
func TestOverlayCleanupSQL_ListAgentIPSecConnVIPsRows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`FROM ipsec_connections c\s+JOIN ipsec_interfaces i`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"virtual_ip", "virtual_ip_ipv6"}).
			AddRow("10.100.126.2", "fd00::2"))

	rows, err := NewOverlayCleanupSQL(db).ListAgentIPSecConnVIPsRows(context.Background(), "agent-1")
	if err != nil {
		t.Fatalf("ListAgentIPSecConnVIPsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOverlayCleanupSQL_ListAgentLiveOpenVPNClientIDsRows_Error verifies the
// live-clients reader propagates a query error.
func TestOverlayCleanupSQL_ListAgentLiveOpenVPNClientIDsRows_Error(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT c.id\s+FROM openvpn_clients c`).
		WithArgs("agent-1", sqlmock.AnyArg()).
		WillReturnError(errors.New("boom"))

	_, err := NewOverlayCleanupSQL(db).ListAgentLiveOpenVPNClientIDsRows(context.Background(), "agent-1", time.Now())
	if err == nil {
		t.Fatal("expected error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

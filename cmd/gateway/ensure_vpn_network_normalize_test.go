package main

import (
	"context"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// OpenVPN passes the interface address ("10.11.0.254/24"); the networks table
// needs the network ("10.11.0.0/24"). The callers also run this in a goroutine
// with a request context that is already cancelled by the time it runs.
func TestEnsureVPNNetworkStoresNetworkAddressDespiteCancelledContext(t *testing.T) {
	g, mock := ctdGateway(t)
	mock.ExpectQuery(`FROM networks`).WithArgs("10.11.0.0/24", "ovpn-office VPN Net").
		WillReturnRows(sqlmock.NewRows([]string{"listed", "deleted"}).AddRow(false, false))
	mock.ExpectExec(`UPDATE networks SET network_cidr`).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`INSERT INTO networks`).
		WithArgs(sqlmock.AnyArg(), "10.11.0.0/24", sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	g.ensureVPNNetwork(ctx, "OpenVPN", "ovpn-office", "10.11.0.254/24", "agent-1")

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("network not stored as 10.11.0.0/24: %v", err)
	}
}

package main

import (
	"context"
	"database/sql/driver"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// The wizard sends the client network as address only. A road-warrior server
// without a pool lets clients connect but gives them no virtual IP, so the
// pool is derived from that network (argument 11 of the insert).
func TestCreateIPSecInterfaceDerivesPoolFromAddress(t *testing.T) {
	g, mock := ctdGateway(t)
	args := make([]driver.Value, 36)
	for i := range args {
		args[i] = sqlmock.AnyArg()
	}
	args[10] = "10.13.0.0/24"
	mock.ExpectQuery(`INSERT INTO ipsec_interfaces`).WithArgs(args...).
		WillReturnError(sqlmock.ErrCancelled) // stop after the insert: only its arguments matter

	addr := "10.13.0.254/24"
	_, _ = g.createIPSecInterface(context.Background(), &CreateIPSecInterfaceRequest{
		AgentID: "agent-1", InterfaceName: "ips0", InterfaceType: "roadwarrior",
		AuthMethod: "pubkey", Address: &addr, IKEVersion: 2,
	})
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("insert did not carry the derived pool: %v", err)
	}
}

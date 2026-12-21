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
	args := make([]driver.Value, 40)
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

// The IPv6 pool and the Shield provider link sent on create are stored
// (arguments 37-40); before they were dropped.
func TestCreateIPSecInterfaceStoresIPv6PoolAndProviderLink(t *testing.T) {
	g, mock := ctdGateway(t)
	args := make([]driver.Value, 40)
	for i := range args {
		args[i] = sqlmock.AnyArg()
	}
	args[36] = "fd10:1::/64"
	args[37] = int64(42)
	args[38] = "wireguard"
	mock.ExpectQuery(`INSERT INTO ipsec_interfaces`).WithArgs(args...).
		WillReturnError(sqlmock.ErrCancelled)

	v6 := "fd10:1::/64"
	provider := 42
	_, _ = g.createIPSecInterface(context.Background(), &CreateIPSecInterfaceRequest{
		AgentID: "agent-1", InterfaceName: "ips1", InterfaceType: "overlay_clients",
		AuthMethod: "pubkey", IKEVersion: 2, VirtualIPPoolIPv6: &v6,
		OverlayProviderInterfaceID: &provider, OverlayProviderVPNType: "wireguard",
	})
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("insert did not carry the IPv6 pool / provider link: %v", err)
	}
}

package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestOpenVPNSQL_GetInterfaceRoleAndRoutingPolicyRow verifies the IP-change
// gate read binds interface name + agent.
func TestOpenVPNSQL_GetInterfaceRoleAndRoutingPolicyRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)SELECT i.interface_role, COALESCE\(r.routing_policy, i.overlay_routing_policy, 'lowest_latency'\)\s+FROM openvpn_interfaces i.*WHERE i.interface_name = \$1 AND i.agent_id = \$2`).
		WithArgs("ovpn0", "agent-x", "client-cn").
		WillReturnRows(sqlmock.NewRows([]string{"role", "policy"}).AddRow("overlay_clients", "geo_nearest"))

	var role, policy string
	err = NewOpenVPNSQL(db).GetInterfaceRoleAndRoutingPolicyRow(context.Background(), "ovpn0", "agent-x", "client-cn").
		Scan(&role, &policy)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if role != "overlay_clients" || policy != "geo_nearest" {
		t.Errorf("got role=%q policy=%q", role, policy)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_UpdateClientRealAddress verifies the real_address update binds
// its four values.
func TestOpenVPNSQL_UpdateClientRealAddress(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`(?s)UPDATE openvpn_clients\s+SET real_address = \$1, updated_at = NOW\(\)\s+WHERE certificate_cn = \$2 AND interface_id IN`).
		WithArgs("203.0.113.9", "client-cn", "ovpn0", "agent-x").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewOpenVPNSQL(db).UpdateClientRealAddress(context.Background(), "203.0.113.9", "client-cn", "ovpn0", "agent-x"); err != nil {
		t.Fatalf("UpdateClientRealAddress: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// TestOpenVPNSQL_SetInterfaceStatus covers the status UPDATE happy path.
func TestOpenVPNSQL_SetInterfaceStatus(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`UPDATE openvpn_interfaces SET status = \$1 WHERE id = \$2`).
		WithArgs("active", 7).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewOpenVPNSQL(db).SetInterfaceStatus(context.Background(), 7, "active"); err != nil {
		t.Fatalf("SetInterfaceStatus: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_DeleteInterface covers the interface DELETE plus an error path.
func TestOpenVPNSQL_DeleteInterface(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`DELETE FROM openvpn_interfaces WHERE id = \$1`).
		WithArgs(3).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewOpenVPNSQL(db).DeleteInterface(context.Background(), 3); err != nil {
		t.Fatalf("DeleteInterface: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOpenVPNSQL_DeleteInterface_Error(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`DELETE FROM openvpn_interfaces WHERE id = \$1`).
		WithArgs(3).
		WillReturnError(errors.New("boom"))

	if err := NewOpenVPNSQL(db).DeleteInterface(context.Background(), 3); err == nil {
		t.Fatal("expected error, got nil")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_BackfillServerNetwork covers the conditional UPDATE returning
// the affected-row count.
func TestOpenVPNSQL_BackfillServerNetwork(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`(?s)UPDATE openvpn_interfaces\s+SET server_network = \$1, updated_at = NOW\(\)\s+WHERE agent_id = \$2 AND interface_name = \$3`).
		WithArgs("10.8.0.0/24", "agentA", "tun0").
		WillReturnResult(sqlmock.NewResult(0, 2))

	n, err := NewOpenVPNSQL(db).BackfillServerNetwork(context.Background(), "10.8.0.0/24", "agentA", "tun0")
	if err != nil {
		t.Fatalf("BackfillServerNetwork: %v", err)
	}
	if n != 2 {
		t.Errorf("got %d, want 2", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOpenVPNSQL_BackfillServerNetwork_Error(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`UPDATE openvpn_interfaces`).
		WithArgs("10.8.0.0/24", "agentA", "tun0").
		WillReturnError(errors.New("boom"))

	if _, err := NewOpenVPNSQL(db).BackfillServerNetwork(context.Background(), "10.8.0.0/24", "agentA", "tun0"); err == nil {
		t.Fatal("expected error, got nil")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_BackfillServerNetworkIPv6 covers the IPv6 backfill variant.
func TestOpenVPNSQL_BackfillServerNetworkIPv6(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`(?s)UPDATE openvpn_interfaces\s+SET server_network_ipv6 = \$1, updated_at = NOW\(\)\s+WHERE agent_id = \$2 AND interface_name = \$3`).
		WithArgs("fd00::/64", "agentA", "tun0").
		WillReturnResult(sqlmock.NewResult(0, 1))

	n, err := NewOpenVPNSQL(db).BackfillServerNetworkIPv6(context.Background(), "fd00::/64", "agentA", "tun0")
	if err != nil {
		t.Fatalf("BackfillServerNetworkIPv6: %v", err)
	}
	if n != 1 {
		t.Errorf("got %d, want 1", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_GetClientUserID covers the COALESCE owner-id read.
func TestOpenVPNSQL_GetClientUserID(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT COALESCE\(user_id, ''\) FROM openvpn_clients WHERE id = \$1`).
		WithArgs(11).
		WillReturnRows(sqlmock.NewRows([]string{"user_id"}).AddRow("user-9"))

	got, err := NewOpenVPNSQL(db).GetClientUserID(context.Background(), 11)
	if err != nil {
		t.Fatalf("GetClientUserID: %v", err)
	}
	if got != "user-9" {
		t.Errorf("got %q, want user-9", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOpenVPNSQL_GetClientUserID_Error(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT COALESCE\(user_id, ''\) FROM openvpn_clients WHERE id = \$1`).
		WithArgs(11).
		WillReturnError(sql.ErrNoRows)

	if _, err := NewOpenVPNSQL(db).GetClientUserID(context.Background(), 11); err == nil {
		t.Fatal("expected error, got nil")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_GetInterfaceName covers the interface-name lookup.
func TestOpenVPNSQL_GetInterfaceName(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT interface_name FROM openvpn_interfaces WHERE id = \$1`).
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"interface_name"}).AddRow("tun5"))

	got, err := NewOpenVPNSQL(db).GetInterfaceName(context.Background(), 5)
	if err != nil {
		t.Fatalf("GetInterfaceName: %v", err)
	}
	if got != "tun5" {
		t.Errorf("got %q, want tun5", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_GetClientInterfaceID covers the client->interface id lookup.
func TestOpenVPNSQL_GetClientInterfaceID(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT interface_id FROM openvpn_clients WHERE id = \$1`).
		WithArgs(22).
		WillReturnRows(sqlmock.NewRows([]string{"interface_id"}).AddRow(8))

	got, err := NewOpenVPNSQL(db).GetClientInterfaceID(context.Background(), 22)
	if err != nil {
		t.Fatalf("GetClientInterfaceID: %v", err)
	}
	if got != 8 {
		t.Errorf("got %d, want 8", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_GetInterfaceAgentID covers the interface->agent id lookup.
func TestOpenVPNSQL_GetInterfaceAgentID(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT agent_id FROM openvpn_interfaces WHERE id = \$1`).
		WithArgs(8).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id"}).AddRow("agentX"))

	got, err := NewOpenVPNSQL(db).GetInterfaceAgentID(context.Background(), 8)
	if err != nil {
		t.Fatalf("GetInterfaceAgentID: %v", err)
	}
	if got != "agentX" {
		t.Errorf("got %q, want agentX", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_DeleteClient covers the client DELETE.
func TestOpenVPNSQL_DeleteClient(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`DELETE FROM openvpn_clients WHERE id = \$1`).
		WithArgs(33).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewOpenVPNSQL(db).DeleteClient(context.Background(), 33); err != nil {
		t.Fatalf("DeleteClient: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_DeleteClientRoutingRules covers the peer_routing_rules purge.
func TestOpenVPNSQL_DeleteClientRoutingRules(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`DELETE FROM peer_routing_rules WHERE openvpn_client_id = \$1`).
		WithArgs(33).
		WillReturnResult(sqlmock.NewResult(0, 2))

	if err := NewOpenVPNSQL(db).DeleteClientRoutingRules(context.Background(), 33); err != nil {
		t.Fatalf("DeleteClientRoutingRules: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_DeleteClientsByInterfaceID covers the by-interface purge.
func TestOpenVPNSQL_DeleteClientsByInterfaceID(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`DELETE FROM openvpn_clients WHERE interface_id = \$1`).
		WithArgs(8).
		WillReturnResult(sqlmock.NewResult(0, 4))

	if err := NewOpenVPNSQL(db).DeleteClientsByInterfaceID(context.Background(), 8); err != nil {
		t.Fatalf("DeleteClientsByInterfaceID: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_CountClientsByNameOnInterface covers the per-interface
// name-count guard.
func TestOpenVPNSQL_CountClientsByNameOnInterface(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM openvpn_clients WHERE interface_id = \$1 AND client_name = \$2`).
		WithArgs(8, "laptop").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	got, err := NewOpenVPNSQL(db).CountClientsByNameOnInterface(context.Background(), 8, "laptop")
	if err != nil {
		t.Fatalf("CountClientsByNameOnInterface: %v", err)
	}
	if got != 1 {
		t.Errorf("got %d, want 1", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_CountOverlayClientsByID covers the overlay-role join count.
func TestOpenVPNSQL_CountOverlayClientsByID(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`(?s)SELECT COUNT\(\*\) FROM openvpn_clients c\s+JOIN openvpn_interfaces i ON c.interface_id = i.id\s+WHERE c.id = \$1 AND i.interface_role = 'overlay_clients'`).
		WithArgs(33).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	got, err := NewOpenVPNSQL(db).CountOverlayClientsByID(context.Background(), 33)
	if err != nil {
		t.Fatalf("CountOverlayClientsByID: %v", err)
	}
	if got != 1 {
		t.Errorf("got %d, want 1", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_CountClientsByID covers the simple by-id count.
func TestOpenVPNSQL_CountClientsByID(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM openvpn_clients WHERE id = \$1`).
		WithArgs(33).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	got, err := NewOpenVPNSQL(db).CountClientsByID(context.Background(), 33)
	if err != nil {
		t.Fatalf("CountClientsByID: %v", err)
	}
	if got != 0 {
		t.Errorf("got %d, want 0", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_ClientExists covers both true and false results.
func TestOpenVPNSQL_ClientExists(t *testing.T) {
	for _, tc := range []struct {
		count int
		want  bool
	}{{1, true}, {0, false}} {
		db, mock := testutil.NewSQLMock(t)
		mock.ExpectQuery(`SELECT COUNT\(\*\) FROM openvpn_clients WHERE id = \$1`).
			WithArgs(42).
			WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(tc.count))

		got, err := NewOpenVPNSQL(db).ClientExists(context.Background(), 42)
		if err != nil {
			t.Fatalf("ClientExists: %v", err)
		}
		if got != tc.want {
			t.Errorf("count=%d got %v, want %v", tc.count, got, tc.want)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	}
}

// TestOpenVPNSQL_GetClientLastSeenAndCountry covers the split_part real_address
// read with its empty-string pad column.
func TestOpenVPNSQL_GetClientLastSeenAndCountry(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`(?s)SELECT split_part\(real_address, '/', 1\), ''\s+FROM openvpn_clients\s+WHERE id = \$1`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"ip", "country"}).AddRow("1.2.3.4", ""))

	ip, country, err := NewOpenVPNSQL(db).GetClientLastSeenAndCountry(context.Background(), 7)
	if err != nil {
		t.Fatalf("GetClientLastSeenAndCountry: %v", err)
	}
	if ip.String != "1.2.3.4" || country.String != "" {
		t.Errorf("unexpected ip=%q country=%q", ip.String, country.String)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_InsertClientBypassNetwork covers the upsert insert.
//
// The ON CONFLICT arbiter is pinned in full, predicate included. The backing
// index peer_bypass_networks_openvpn_network_type_key is PARTIAL
// (... WHERE openvpn_client_id IS NOT NULL), and Postgres only infers a partial
// unique index when the statement repeats its predicate -- omit it and the
// statement dies with "there is no unique or exclusion constraint matching the
// ON CONFLICT specification" on every single call. The previous expectation
// stopped at the bare word "ON CONFLICT", so it matched the broken form just as
// happily as the correct one and could never have caught that regression.
func TestOpenVPNSQL_InsertClientBypassNetwork(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`(?s)INSERT INTO peer_bypass_networks \(openvpn_client_id, network, enabled, priority, network_type\)\s+VALUES \(\$1, \$2, true, 100, \$3\)\s+ON CONFLICT \(openvpn_client_id, network, network_type\) WHERE openvpn_client_id IS NOT NULL DO NOTHING`).
		WithArgs(7, "10.0.0.0/8", "bypass").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewOpenVPNSQL(db).InsertClientBypassNetwork(context.Background(), 7, "10.0.0.0/8", "bypass"); err != nil {
		t.Fatalf("InsertClientBypassNetwork: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_DeleteClientBypassNetwork covers the bypass-network delete.
func TestOpenVPNSQL_DeleteClientBypassNetwork(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`DELETE FROM peer_bypass_networks WHERE openvpn_client_id = \$1 AND network = \$2 AND COALESCE\(network_type, 'bypass'\) = \$3`).
		WithArgs(7, "10.0.0.0/8", "bypass").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if _, err := NewOpenVPNSQL(db).DeleteClientBypassNetwork(context.Background(), 7, "10.0.0.0/8", "bypass"); err != nil {
		t.Fatalf("DeleteClientBypassNetwork: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_ClientBypassNetworksByTypeRows covers the bypass-network row
// iteration.
func TestOpenVPNSQL_ClientBypassNetworksByTypeRows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`(?s)SELECT network, enabled, COALESCE\(network_type, 'bypass'\)\s+FROM peer_bypass_networks\s+WHERE openvpn_client_id = \$1 AND COALESCE\(network_type, 'bypass'\) = \$2`).
		WithArgs(7, "bypass").
		WillReturnRows(sqlmock.NewRows([]string{"network", "enabled", "network_type"}).
			AddRow("10.0.0.0/8", true, "bypass"))

	rows, err := NewOpenVPNSQL(db).ClientBypassNetworksByTypeRows(context.Background(), 7, "bypass")
	if err != nil {
		t.Fatalf("ClientBypassNetworksByTypeRows: %v", err)
	}
	defer func() { _ = rows.Close() }()

	var count int
	for rows.Next() {
		var network, networkType string
		var enabled bool
		if err := rows.Scan(&network, &enabled, &networkType); err != nil {
			t.Fatalf("scan: %v", err)
		}
		count++
	}
	if count != 1 {
		t.Errorf("got %d rows, want 1", count)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_GetClientProviderInterfaceID covers the provider-override join.
func TestOpenVPNSQL_GetClientProviderInterfaceID(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`(?s)SELECT oi.overlay_provider_interface_id\s+FROM openvpn_clients oc\s+JOIN openvpn_interfaces oi ON oc.interface_id = oi.id\s+WHERE oc.id = \$1 AND oi.overlay_provider_interface_id IS NOT NULL`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(99))

	got, err := NewOpenVPNSQL(db).GetClientProviderInterfaceID(context.Background(), 7)
	if err != nil {
		t.Fatalf("GetClientProviderInterfaceID: %v", err)
	}
	if got != 99 {
		t.Errorf("got %d, want 99", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_UpsertClientRoutingRuleWGExit covers the WG-exit upsert.
//
// The arbiter is pinned with its predicate: idx_peer_routing_rules_unique_openvpn
// is PARTIAL (WHERE openvpn_client_id IS NOT NULL AND enabled = true). A bare
// ON CONFLICT (openvpn_client_id) does not infer it and Postgres rejects the
// statement outright, so the predicate is the whole guarantee -- and the old
// expectation ended right before it.
func TestOpenVPNSQL_UpsertClientRoutingRuleWGExit(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`(?s)INSERT INTO peer_routing_rules .*VALUES .*'openvpn', 'wireguard', true.*ON CONFLICT \(openvpn_client_id\) WHERE openvpn_client_id IS NOT NULL AND enabled = true\s+DO UPDATE SET`).
		WithArgs(1, 2, 3, "smart").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewOpenVPNSQL(db).UpsertClientRoutingRuleWGExit(context.Background(), 1, 2, 3, "smart"); err != nil {
		t.Fatalf("UpsertClientRoutingRuleWGExit: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_UpsertClientRoutingRuleOVExit covers the OpenVPN-exit upsert.
//
// Same partial-index arbiter as the WG-exit variant above; the predicate is
// pinned for the same reason.
func TestOpenVPNSQL_UpsertClientRoutingRuleOVExit(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`(?s)INSERT INTO peer_routing_rules .*VALUES .*'openvpn', 'openvpn', true.*ON CONFLICT \(openvpn_client_id\) WHERE openvpn_client_id IS NOT NULL AND enabled = true\s+DO UPDATE SET`).
		WithArgs(1, 2, 3, "smart").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewOpenVPNSQL(db).UpsertClientRoutingRuleOVExit(context.Background(), 1, 2, 3, "smart"); err != nil {
		t.Fatalf("UpsertClientRoutingRuleOVExit: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_GetClientPushRoutesAndIroute covers the array_to_string read.
func TestOpenVPNSQL_GetClientPushRoutesAndIroute(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`(?s)SELECT\s+array_to_string\(push_routes, ','\),\s+array_to_string\(iroute, ','\)\s+FROM openvpn_clients WHERE id = \$1`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"push_routes", "iroute"}).AddRow("10.0.0.0/8", "192.168.1.0/24"))

	pr, ir, err := NewOpenVPNSQL(db).GetClientPushRoutesAndIroute(context.Background(), 7)
	if err != nil {
		t.Fatalf("GetClientPushRoutesAndIroute: %v", err)
	}
	if pr.String != "10.0.0.0/8" || ir.String != "192.168.1.0/24" {
		t.Errorf("unexpected pr=%q ir=%q", pr.String, ir.String)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_GetInterfacePushDNS covers the push_dns array read.
func TestOpenVPNSQL_GetInterfacePushDNS(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`(?s)SELECT array_to_string\(push_dns, ','\)\s+FROM openvpn_interfaces WHERE id = \$1`).
		WithArgs(8).
		WillReturnRows(sqlmock.NewRows([]string{"push_dns"}).AddRow("1.1.1.1"))

	dns, err := NewOpenVPNSQL(db).GetInterfacePushDNS(context.Background(), 8)
	if err != nil {
		t.Fatalf("GetInterfacePushDNS: %v", err)
	}
	if dns.String != "1.1.1.1" {
		t.Errorf("got %q, want 1.1.1.1", dns.String)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_GetInterfacePushRoutes covers the push_routes interface read.
func TestOpenVPNSQL_GetInterfacePushRoutes(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`(?s)SELECT array_to_string\(push_routes, ','\)\s+FROM openvpn_interfaces WHERE id = \$1`).
		WithArgs(8).
		WillReturnRows(sqlmock.NewRows([]string{"push_routes"}).AddRow("10.0.0.0/8"))

	routes, err := NewOpenVPNSQL(db).GetInterfacePushRoutes(context.Background(), 8)
	if err != nil {
		t.Fatalf("GetInterfacePushRoutes: %v", err)
	}
	if routes.String != "10.0.0.0/8" {
		t.Errorf("got %q, want 10.0.0.0/8", routes.String)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_ListTwinEntitiesByInterfaceRows covers the twin-entity row
// enumeration.
func TestOpenVPNSQL_ListTwinEntitiesByInterfaceRows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`(?s)SELECT id, COALESCE\(client_name, ''\), COALESCE\(certificate_serial, ''\) FROM openvpn_clients\s+WHERE interface_id = \$1 AND COALESCE\(pending_deletion, false\) = false`).
		WithArgs(8).
		WillReturnRows(sqlmock.NewRows([]string{"id", "client_name", "certificate_serial"}).
			AddRow(1, "laptop", "AB12").
			AddRow(2, "phone", "CD34"))

	rows, err := NewOpenVPNSQL(db).ListTwinEntitiesByInterfaceRows(context.Background(), 8)
	if err != nil {
		t.Fatalf("ListTwinEntitiesByInterfaceRows: %v", err)
	}
	defer func() { _ = rows.Close() }()

	var count int
	for rows.Next() {
		var id int
		var name, serial string
		if err := rows.Scan(&id, &name, &serial); err != nil {
			t.Fatalf("scan: %v", err)
		}
		count++
	}
	if count != 2 {
		t.Errorf("got %d rows, want 2", count)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_SyncClientFieldsToClone covers the IS DISTINCT FROM guarded
// clone sync returning whether a row changed.
func TestOpenVPNSQL_SyncClientFieldsToClone(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`(?s)UPDATE openvpn_clients AS c SET.*FROM openvpn_clients AS s\s+WHERE c.id = \$1 AND s.id = \$2`).
		WithArgs(20, 10).
		WillReturnResult(sqlmock.NewResult(0, 1))

	changed, err := NewOpenVPNSQL(db).SyncClientFieldsToClone(context.Background(), 10, 20)
	if err != nil {
		t.Fatalf("SyncClientFieldsToClone: %v", err)
	}
	if !changed {
		t.Error("expected changed=true")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_GetClientInterfaceIDAndName covers the id+name twin lookup.
func TestOpenVPNSQL_GetClientInterfaceIDAndName(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT interface_id, client_name FROM openvpn_clients WHERE id = \$1`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"interface_id", "client_name"}).AddRow(8, "laptop"))

	id, name, err := NewOpenVPNSQL(db).GetClientInterfaceIDAndName(context.Background(), 7)
	if err != nil {
		t.Fatalf("GetClientInterfaceIDAndName: %v", err)
	}
	if id != 8 || name != "laptop" {
		t.Errorf("got id=%d name=%q, want 8/laptop", id, name)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_GetInterfaceNameAndAgentByID covers the interface name+agent
// twin lookup.
func TestOpenVPNSQL_GetInterfaceNameAndAgentByID(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT interface_name, agent_id FROM openvpn_interfaces WHERE id = \$1`).
		WithArgs(8).
		WillReturnRows(sqlmock.NewRows([]string{"interface_name", "agent_id"}).AddRow("tun8", "agentY"))

	name, agent, err := NewOpenVPNSQL(db).GetInterfaceNameAndAgentByID(context.Background(), 8)
	if err != nil {
		t.Fatalf("GetInterfaceNameAndAgentByID: %v", err)
	}
	if name != "tun8" || agent != "agentY" {
		t.Errorf("got name=%q agent=%q, want tun8/agentY", name, agent)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_CopyClientCertColumns covers the cert-column copy update.
func TestOpenVPNSQL_CopyClientCertColumns(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	serial := sql.NullString{String: "SER1", Valid: true}
	fp := sql.NullString{String: "FP1", Valid: true}

	mock.ExpectExec(`(?s)UPDATE openvpn_clients SET\s+certificate_pem\s+= \$1,.*WHERE id = \$7`).
		WithArgs("PEM", "ENC", serial, fp, sqlmock.AnyArg(), sqlmock.AnyArg(), 20).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err := NewOpenVPNSQL(db).CopyClientCertColumns(context.Background(), "PEM", "ENC", serial, fp, sql.NullTime{}, sql.NullTime{}, 20)
	if err != nil {
		t.Fatalf("CopyClientCertColumns: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

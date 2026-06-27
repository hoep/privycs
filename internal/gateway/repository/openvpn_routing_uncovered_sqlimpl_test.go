package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// TestOpenVPNSQL_GetManualExitFromClientRoutingRuleRow verifies the manual-exit
// lookup scans exit_id + exit_type.
func TestOpenVPNSQL_GetManualExitFromClientRoutingRuleRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`FROM peer_routing_rules\s+WHERE openvpn_client_id = \$1 AND client_protocol = 'openvpn'`).
		WithArgs(11).
		WillReturnRows(sqlmock.NewRows([]string{"exit_id", "exit_type"}).AddRow(4, "openvpn"))

	var (
		exitID   int
		exitType string
	)
	err := NewOpenVPNSQL(db).GetManualExitFromClientRoutingRuleRow(context.Background(), 11).Scan(&exitID, &exitType)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_GetClientGeoNearestExitIDRow verifies the geo_nearest exit
// lookup.
func TestOpenVPNSQL_GetClientGeoNearestExitIDRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT routing_provider_peer_id FROM peer_routing_rules\s+WHERE openvpn_client_id = \$1 AND routing_policy = 'geo_nearest'`).
		WithArgs(11).
		WillReturnRows(sqlmock.NewRows([]string{"routing_provider_peer_id"}).AddRow(4))

	var exitID int
	if err := NewOpenVPNSQL(db).GetClientGeoNearestExitIDRow(context.Background(), 11).Scan(&exitID); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_GetClientRoundRobinConfigRow verifies the round-robin config
// lookup scans both columns.
func TestOpenVPNSQL_GetClientRoundRobinConfigRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT round_robin_region, round_robin_interval_seconds\s+FROM peer_routing_rules`).
		WithArgs(11).
		WillReturnRows(sqlmock.NewRows([]string{"round_robin_region", "round_robin_interval_seconds"}).
			AddRow("eu", 300))

	var (
		region   string
		interval int
	)
	err := NewOpenVPNSQL(db).GetClientRoundRobinConfigRow(context.Background(), 11).Scan(&region, &interval)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_GetClientRoutingAssignmentRow verifies the 7-column
// cross-protocol assignment projection scans in source order.
func TestOpenVPNSQL_GetClientRoutingAssignmentRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`FROM peer_routing_rules r\s+JOIN openvpn_clients c.*WHERE r.openvpn_client_id = \$1`).
		WithArgs(11).
		WillReturnRows(sqlmock.NewRows([]string{
			"client_name", "agent_id", "routing_policy", "exit_protocol",
			"exit_id", "exit_name", "namespace",
		}).AddRow("client", "agent-1", "lowest_latency", "openvpn", 4, "exit-a", "ns-1"))

	var (
		name, agent, policy, proto, exitName, ns string
		exitID                                   int
	)
	err := NewOpenVPNSQL(db).GetClientRoutingAssignmentRow(context.Background(), 11).
		Scan(&name, &agent, &policy, &proto, &exitID, &exitName, &ns)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_OverlayClientsNeedingRotationRows verifies the rotation worker
// reader scans its 10-column projection.
func TestOpenVPNSQL_OverlayClientsNeedingRotationRows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`FROM openvpn_clients c\s+JOIN openvpn_interfaces i.*LEFT JOIN peer_routing_rules prr`).
		WillReturnRows(sqlmock.NewRows([]string{
			"client_id", "common_name", "agent_id", "interface_id", "interface_name",
			"virtual_address", "routing_policy", "protocol_preference",
			"current_exit_id", "current_exit_protocol",
		}).AddRow(1, "cn", "agent-1", 4, "tun0", "10.8.0.2",
			"round_robin", "any", 5, "wireguard"))

	rows, err := NewOpenVPNSQL(db).OverlayClientsNeedingRotationRows(context.Background())
	if err != nil {
		t.Fatalf("OverlayClientsNeedingRotationRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_SetClientCountryCode verifies the country-code write.
func TestOpenVPNSQL_SetClientCountryCode(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`UPDATE openvpn_clients SET client_country_code = \$2 WHERE id = \$1`).
		WithArgs(11, "DE").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewOpenVPNSQL(db).SetClientCountryCode(context.Background(), 11, "DE"); err != nil {
		t.Fatalf("SetClientCountryCode: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_GetClientLastSeenAndCountryWithStored verifies the direct-table
// geo read scans both nullable columns.
func TestOpenVPNSQL_GetClientLastSeenAndCountryWithStored(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT split_part\(c.real_address::text, '/', 1\),\s+c.client_country_code\s+FROM openvpn_clients c`).
		WithArgs(11).
		WillReturnRows(sqlmock.NewRows([]string{"last_seen_ip", "country"}).AddRow("1.2.3.4", "DE"))

	ip, country, err := NewOpenVPNSQL(db).GetClientLastSeenAndCountryWithStored(context.Background(), 11)
	if err != nil {
		t.Fatalf("GetClientLastSeenAndCountryWithStored: %v", err)
	}
	if !ip.Valid || !country.Valid {
		t.Fatalf("expected valid nullstrings, got ip=%v country=%v", ip, country)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_GetClientLastSeenAndCountryFromOverlay verifies the overlay
// JOIN geo read scans both nullable columns.
func TestOpenVPNSQL_GetClientLastSeenAndCountryFromOverlay(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`LEFT JOIN openvpn_overlay_client_peers ocp ON c.id = ocp.openvpn_client_id`).
		WithArgs(11).
		WillReturnRows(sqlmock.NewRows([]string{"last_seen_ip", "country"}).AddRow("1.2.3.4", "DE"))

	ip, country, err := NewOpenVPNSQL(db).GetClientLastSeenAndCountryFromOverlay(context.Background(), 11)
	if err != nil {
		t.Fatalf("GetClientLastSeenAndCountryFromOverlay: %v", err)
	}
	if !ip.Valid || !country.Valid {
		t.Fatalf("expected valid nullstrings")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

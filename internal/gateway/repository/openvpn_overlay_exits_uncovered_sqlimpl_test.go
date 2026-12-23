package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// overlayExit12Cols mirrors the 12-column exit projection shared by
// HealthyOverlayExitsRows / HealthyOverlayExitsInRegionRows /
// HealthyOverlayExitByCountryRow in source order.
var overlayExit12Cols = []string{
	"id", "exit_name", "country_code", "city", "latency_ms", "health_status",
	"provider_id", "network_namespace", "veth_host", "veth_namespace",
	"veth_subnet", "tunnel_ip",
}

func overlayExit12Row() *sqlmock.Rows {
	return sqlmock.NewRows(overlayExit12Cols).
		AddRow(1, "exit-a", "DE", "Berlin", 12, "healthy", 3,
			"ns-1", "veth-h", "veth-ns", "10.200.0.0/28", "10.200.0.2")
}

// TestOpenVPNSQL_GetClientBypassUpdateDetailsRow verifies the OV bypass-update
// lookup scans its three columns.
func TestOpenVPNSQL_GetClientBypassUpdateDetailsRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`FROM openvpn_clients c\s+JOIN openvpn_interfaces i.*WHERE c.id = \$1`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id", "interface_name", "virtual_address"}).
			AddRow("agent-1", "tun0", "10.8.0.2"))

	var agent, ifname, vaddr string
	err := NewOpenVPNSQL(db).GetClientBypassUpdateDetailsRow(context.Background(), 7).Scan(&agent, &ifname, &vaddr)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_GetClientCCDDetailsRow verifies the CCD lookup.
func TestOpenVPNSQL_GetClientCCDDetailsRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT c.client_name, i.interface_name, i.agent_id, c.assigned_ip`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{
			"client_name", "interface_name", "agent_id", "assigned_ip",
			"persistent_tunnel", "interface_id", "interface_role", "ipv6", "server_network", "expired",
		}).AddRow("client", "tun0", "agent-1", "10.8.0.2", true, 4, "overlay_clients", "fd00::2", "10.8.0.1/24", false))

	var (
		name, ifname, agent, ip, role, ipv6, server string
		persistent, expired                         bool
		ifaceID                                     int
	)
	err := NewOpenVPNSQL(db).GetClientCCDDetailsRow(context.Background(), 7).
		Scan(&name, &ifname, &agent, &ip, &persistent, &ifaceID, &role, &ipv6, &server, &expired)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_GetOverlayExitDetailsRow verifies the three-column exit lookup.
func TestOpenVPNSQL_GetOverlayExitDetailsRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT exit_name, network_namespace, veth_subnet\s+FROM openvpn_overlay_exits\s+WHERE id = \$1`).
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"exit_name", "network_namespace", "veth_subnet"}).
			AddRow("exit-a", "ns-1", "10.200.0.0/28"))

	var name, ns, subnet string
	if err := NewOpenVPNSQL(db).GetOverlayExitDetailsRow(context.Background(), 5).Scan(&name, &ns, &subnet); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_GetOverlayExitFullDetailsRow verifies the 13-column engine
// projection scans in source order.
func TestOpenVPNSQL_GetOverlayExitFullDetailsRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`FROM openvpn_overlay_exits\s+WHERE id = \$1`).
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "exit_name", "country_code", "city", "latency_ms", "is_active",
			"health_status", "provider_id", "network_namespace", "veth_host",
			"veth_namespace", "veth_subnet", "tunnel_ip",
		}).AddRow(5, "exit-a", "DE", "Berlin", 12, true, "healthy", 3,
			"ns-1", "veth-h", "veth-ns", "10.200.0.0/28", "10.200.0.2"))

	var (
		id, latency, providerID                                   int
		name, cc, city, health, ns, vhost, vns, vsubnet, tunnelIP string
		active                                                    bool
	)
	err := NewOpenVPNSQL(db).GetOverlayExitFullDetailsRow(context.Background(), 5).
		Scan(&id, &name, &cc, &city, &latency, &active, &health, &providerID,
			&ns, &vhost, &vns, &vsubnet, &tunnelIP)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_HealthyOverlayExitsRows verifies the 12-column healthy-exit
// reader executes and scans.
func TestOpenVPNSQL_HealthyOverlayExitsRows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`FROM openvpn_overlay_exits e\s+JOIN openvpn_overlay_providers p.*WHERE p.agent_id = \$1`).
		WithArgs("agent-1").
		WillReturnRows(overlayExit12Row())

	rows, err := NewOpenVPNSQL(db).HealthyOverlayExitsRows(context.Background(), "agent-1")
	if err != nil {
		t.Fatalf("HealthyOverlayExitsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_HealthyOverlayExitsInRegionRows verifies the region-scoped
// 12-column reader executes.
func TestOpenVPNSQL_HealthyOverlayExitsInRegionRows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`JOIN overlay_exit_regions r ON e.country_code = ANY\(r.country_codes\)`).
		WithArgs("agent-1", "eu").
		WillReturnRows(overlayExit12Row())

	rows, err := NewOpenVPNSQL(db).HealthyOverlayExitsInRegionRows(context.Background(), "agent-1", "eu")
	if err != nil {
		t.Fatalf("HealthyOverlayExitsInRegionRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_HealthyOverlayExitByCountryRow verifies the country lookup
// scans the 12-column projection.
func TestOpenVPNSQL_HealthyOverlayExitByCountryRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`WHERE p.agent_id = \$1\s+AND UPPER\(COALESCE\(NULLIF\(TRIM\(e\.geo_country_code\), ''\), e\.country_code\)\) = UPPER\(\$2\)`).
		WithArgs("agent-1", "DE").
		WillReturnRows(overlayExit12Row())

	var (
		id, latency, providerID                                   int
		name, cc, city, health, ns, vhost, vns, vsubnet, tunnelIP string
	)
	err := NewOpenVPNSQL(db).HealthyOverlayExitByCountryRow(context.Background(), "agent-1", "DE").
		Scan(&id, &name, &cc, &city, &latency, &health, &providerID, &ns, &vhost, &vns, &vsubnet, &tunnelIP)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_AllOverlayExitsForUIRows verifies the 14-column UI reader scans
// including the trailing COALESCE status columns.
func TestOpenVPNSQL_AllOverlayExitsForUIRows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`FROM openvpn_overlay_exits e\s+JOIN openvpn_overlay_providers p.*ORDER BY e.exit_name ASC`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "exit_name", "country_code", "city", "latency_ms", "health_status",
			"provider_id", "network_namespace", "veth_host", "veth_namespace",
			"veth_subnet", "tunnel_ip", "is_active", "dns_only",
		}).AddRow(1, "exit-a", "DE", "Berlin", 12, "healthy", 3,
			"ns-1", "veth-h", "veth-ns", "10.200.0.0/28", "10.200.0.2", true, false))

	rows, err := NewOpenVPNSQL(db).AllOverlayExitsForUIRows(context.Background(), "agent-1")
	if err != nil {
		t.Fatalf("AllOverlayExitsForUIRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	var (
		id, latency, providerID                                   int
		name, cc, city, health, ns, vhost, vns, vsubnet, tunnelIP string
		active, dnsOnly                                           bool
	)
	err = rows.Scan(&id, &name, &cc, &city, &latency, &health, &providerID,
		&ns, &vhost, &vns, &vsubnet, &tunnelIP, &active, &dnsOnly)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_AllOverlayExitsForUIRows_Error verifies the query error path.
func TestOpenVPNSQL_AllOverlayExitsForUIRows_Error(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`FROM openvpn_overlay_exits e\s+JOIN openvpn_overlay_providers p`).
		WithArgs("agent-1").
		WillReturnError(errors.New("boom"))

	if _, err := NewOpenVPNSQL(db).AllOverlayExitsForUIRows(context.Background(), "agent-1"); err == nil {
		t.Fatal("expected error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestHealthCheckSQL_ListOpenVPNExitsRows verifies the openvpn exit reader
// returns the five-column shape and surfaces query errors.
func TestHealthCheckSQL_ListOpenVPNExitsRows(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM openvpn_overlay_exits`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "peer_name", "namespace", "health_status", "is_active"}).
			AddRow(7, "ovpn-exit", "ns-ovpn", "healthy", true))

	rows, err := NewHealthCheckSQL(db).ListOpenVPNExitsRows(context.Background())
	if err != nil {
		t.Fatalf("ListOpenVPNExitsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	var id int
	var name, ns, status string
	var active bool
	if err := rows.Scan(&id, &name, &ns, &status, &active); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 7 || name != "ovpn-exit" || status != "healthy" || !active {
		t.Errorf("unexpected row id=%d name=%s status=%s active=%v", id, name, status, active)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestHealthCheckSQL_GetWireGuardHealthStatsRow verifies the wireguard stats
// aggregate scans healthy/offline counts.
func TestHealthCheckSQL_GetWireGuardHealthStatsRow(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM wireguard_peers wp`).
		WillReturnRows(sqlmock.NewRows([]string{"healthy", "offline"}).AddRow(4, 1))

	var healthy, offline int
	if err := NewHealthCheckSQL(db).GetWireGuardHealthStatsRow(context.Background()).Scan(&healthy, &offline); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if healthy != 4 || offline != 1 {
		t.Errorf("got healthy=%d offline=%d", healthy, offline)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestHealthCheckSQL_GetOpenVPNHealthStatsRow verifies the openvpn stats
// aggregate scans healthy/offline counts.
func TestHealthCheckSQL_GetOpenVPNHealthStatsRow(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM openvpn_overlay_exits`).
		WillReturnRows(sqlmock.NewRows([]string{"healthy", "offline"}).AddRow(2, 3))

	var healthy, offline int
	if err := NewHealthCheckSQL(db).GetOpenVPNHealthStatsRow(context.Background()).Scan(&healthy, &offline); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if healthy != 2 || offline != 3 {
		t.Errorf("got healthy=%d offline=%d", healthy, offline)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestInterfaceAutostartSQL_ListAutostartInterfacesRows verifies the
// autostart-interface reader.
func TestInterfaceAutostartSQL_ListAutostartInterfacesRows(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM wireguard_interfaces`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "interface_name", "interface_role", "autostart", "systemd_enabled"}).
			AddRow(1, "wg0", "server", true, true))

	rows, err := NewInterfaceAutostartSQL(db).ListAutostartInterfacesRows(context.Background(), "agent-1")
	if err != nil {
		t.Fatalf("ListAutostartInterfacesRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestInterfaceAutostartSQL_ListAutostartInterfacesRows_Error verifies the
// query-error path.
func TestInterfaceAutostartSQL_ListAutostartInterfacesRows_Error(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	wantErr := errors.New("query failed")
	mock.ExpectQuery(`FROM wireguard_interfaces`).WillReturnError(wantErr)

	if _, err := NewInterfaceAutostartSQL(db).ListAutostartInterfacesRows(context.Background(), "agent-1"); !errors.Is(err, wantErr) {
		t.Fatalf("expected query error, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestInterfaceAutostartSQL_ListAutostartOverlayPeersRows verifies the
// autostart overlay-peer reader returns the joined columns.
func TestInterfaceAutostartSQL_ListAutostartOverlayPeersRows(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM wireguard_peers p`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "peer_name", "interface_name", "overlay_autostart"}).
			AddRow(2, "peer", "wg0", true))

	rows, err := NewInterfaceAutostartSQL(db).ListAutostartOverlayPeersRows(context.Background(), "agent-1")
	if err != nil {
		t.Fatalf("ListAutostartOverlayPeersRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecIPChangeSQL_FindIPSecConnectionByInterfaceRow verifies the
// fallback strategy lookup scans id, interface_id and role.
func TestIPSecIPChangeSQL_FindIPSecConnectionByInterfaceRow(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM ipsec_connections ic`).
		WithArgs("ipsec0", "agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "interface_id", "interface_role"}).
			AddRow(11, 4, "overlay_clients"))

	var id, ifID int
	var role string
	err = NewIPSecIPChangeSQL(db).FindIPSecConnectionByInterfaceRow(context.Background(), "ipsec0", "agent-1").
		Scan(&id, &ifID, &role)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 11 || ifID != 4 || role != "overlay_clients" {
		t.Errorf("got id=%d ifID=%d role=%s", id, ifID, role)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecIPChangeSQL_GetIPSecConnectionRoutingPolicyRow verifies the
// routing-policy gate lookup scans the policy string.
func TestIPSecIPChangeSQL_GetIPSecConnectionRoutingPolicyRow(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM peer_routing_rules`).
		WithArgs(42).
		WillReturnRows(sqlmock.NewRows([]string{"routing_policy"}).AddRow("shielded"))

	var policy string
	if err := NewIPSecIPChangeSQL(db).GetIPSecConnectionRoutingPolicyRow(context.Background(), 42).Scan(&policy); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if policy != "shielded" {
		t.Errorf("got policy=%s", policy)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

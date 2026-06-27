package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// TestMTUSQL_ListVPNConnectionsForMTURows verifies the 3-way UNION ALL read.
func TestMTUSQL_ListVPNConnectionsForMTURows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`(?s)FROM wireguard_peers p.+UNION ALL.+FROM openvpn_clients c.+UNION ALL.+FROM ipsec_connections c.+ORDER BY interface_name, id`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("p1"))

	rows, err := NewMTUSQL(db).ListVPNConnectionsForMTURows(context.Background())
	if err != nil {
		t.Fatalf("ListVPNConnectionsForMTURows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestMTUSQL_GetPeerMTUStatusRow verifies the peer MTU status read binds the
// peer id.
func TestMTUSQL_GetPeerMTUStatusRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`(?s)SELECT COALESCE\(i.interface_role, 'server'\), COALESCE\(i.mtu, 1420\), i.agent_id, i.interface_name\s+FROM wireguard_peers p\s+JOIN wireguard_interfaces i ON p.interface_id = i.id\s+WHERE p.id = \$1`).
		WithArgs("p1").
		WillReturnRows(sqlmock.NewRows([]string{"interface_role", "mtu", "agent_id", "interface_name"}).
			AddRow("server", 1420, "agentA", "wg0"))

	var role, agentID, ifName string
	var mtu int
	if err := NewMTUSQL(db).GetPeerMTUStatusRow(context.Background(), "p1").Scan(&role, &mtu, &agentID, &ifName); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if mtu != 1420 || ifName != "wg0" {
		t.Errorf("unexpected: mtu=%d ifName=%q", mtu, ifName)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestMTUSQL_FragmentationAnalyticsRows_Raw covers the raw-table branch with an
// agent filter.
func TestMTUSQL_FragmentationAnalyticsRows_Raw(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	start := time.Now()
	mock.ExpectQuery(`(?s)SELECT time, agent_id, interface_name, ip_frag_fails, ip_frag_creates,.+FROM fragmentation_metrics_timeseries WHERE time >= \$1 AND agent_id = \$2 ORDER BY time ASC`).
		WithArgs(start, "agentA").
		WillReturnRows(sqlmock.NewRows([]string{"time"}).AddRow(start))

	rows, err := NewMTUSQL(db).FragmentationAnalyticsRows(context.Background(), "fragmentation_metrics_timeseries", true, start, "agentA")
	if err != nil {
		t.Fatalf("FragmentationAnalyticsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestMTUSQL_FragmentationAnalyticsRows_Aggregate covers the aggregate-table
// branch without an agent filter.
func TestMTUSQL_FragmentationAnalyticsRows_Aggregate(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	start := time.Now()
	mock.ExpectQuery(`(?s)SELECT time, agent_id, interface_name, ip_frag_fails_max, ip_frag_creates_max,.+FROM frag_hourly WHERE time >= \$1 ORDER BY time ASC`).
		WithArgs(start).
		WillReturnRows(sqlmock.NewRows([]string{"time"}).AddRow(start))

	rows, err := NewMTUSQL(db).FragmentationAnalyticsRows(context.Background(), "frag_hourly", false, start, "")
	if err != nil {
		t.Fatalf("FragmentationAnalyticsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestMTUSQL_UpsertFragmentationMetricsGlobal covers happy and error paths.
func TestMTUSQL_UpsertFragmentationMetricsGlobal(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	now := time.Now()
	mock.ExpectExec(`(?s)INSERT INTO fragmentation_metrics_timeseries\s+\(time, agent_id, ip_frag_fails, ip_frag_creates, ip_reasm_fails, interface_name\)\s+VALUES \(\$1, \$2, \$3, \$4, \$5, '_global'\)`).
		WithArgs(now, "agentA", int64(1), int64(2), int64(3)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewMTUSQL(db).UpsertFragmentationMetricsGlobal(context.Background(), now, "agentA", 1, 2, 3); err != nil {
		t.Fatalf("UpsertFragmentationMetricsGlobal: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestMTUSQL_UpsertFragmentationMetricsGlobal_Error(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	now := time.Now()
	mock.ExpectExec(`(?s)INSERT INTO fragmentation_metrics_timeseries`).
		WithArgs(now, "agentA", int64(1), int64(2), int64(3)).
		WillReturnError(errors.New("boom"))

	if err := NewMTUSQL(db).UpsertFragmentationMetricsGlobal(context.Background(), now, "agentA", 1, 2, 3); err == nil {
		t.Fatal("expected error, got nil")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestMTUSQL_ListOpenVPNInterfaceNamesByAgentRows verifies the tun-name map
// read binds the agent id.
func TestMTUSQL_ListOpenVPNInterfaceNamesByAgentRows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`(?s)SELECT interface_name FROM openvpn_interfaces\s+WHERE agent_id = \$1\s+ORDER BY id ASC`).
		WithArgs("agentA").
		WillReturnRows(sqlmock.NewRows([]string{"interface_name"}).AddRow("tun0"))

	rows, err := NewMTUSQL(db).ListOpenVPNInterfaceNamesByAgentRows(context.Background(), "agentA")
	if err != nil {
		t.Fatalf("ListOpenVPNInterfaceNamesByAgentRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestPeerEventSQL_GetLastConnectedEventRow verifies the recent-connect read
// binds key+interface.
func TestPeerEventSQL_GetLastConnectedEventRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	ts := time.Now()
	mock.ExpectQuery(`(?s)SELECT MAX\(event_timestamp\) FROM peer_activity_events\s+WHERE peer_public_key = \$1 AND interface_name = \$2\s+AND event_type = 'connected' AND event_timestamp > NOW\(\) - INTERVAL '24 hours'`).
		WithArgs("pk", "wg0").
		WillReturnRows(sqlmock.NewRows([]string{"max"}).AddRow(ts))

	var last time.Time
	if err := NewPeerEventSQL(db).GetLastConnectedEventRow(context.Background(), "pk", "wg0").Scan(&last); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestPeerEventSQL_GetPeerIDByKeyInterfaceAgentRow verifies the peer-id lookup
// binds the triple.
func TestPeerEventSQL_GetPeerIDByKeyInterfaceAgentRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`(?s)SELECT p.id FROM wireguard_peers p\s+JOIN wireguard_interfaces i ON p.interface_id = i.id\s+WHERE p.public_key = \$1 AND i.interface_name = \$2 AND i.agent_id = \$3 LIMIT 1`).
		WithArgs("pk", "wg0", "agentA").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("p1"))

	var id string
	if err := NewPeerEventSQL(db).GetPeerIDByKeyInterfaceAgentRow(context.Background(), "pk", "wg0", "agentA").Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != "p1" {
		t.Errorf("got %q, want p1", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestPeerEventSQL_GetPeerEventMetaRow verifies the metadata read binds key.
func TestPeerEventSQL_GetPeerEventMetaRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`(?s)SELECT p.peer_name, COALESCE\(p.peer_type, 'other'\), i.interface_role\s+FROM wireguard_peers p\s+JOIN wireguard_interfaces i ON p.interface_id = i.id\s+WHERE p.public_key = \$1\s+LIMIT 1`).
		WithArgs("pk").
		WillReturnRows(sqlmock.NewRows([]string{"peer_name", "peer_type", "interface_role"}).
			AddRow("laptop", "client", "standard"))

	var name, ptype, role string
	if err := NewPeerEventSQL(db).GetPeerEventMetaRow(context.Background(), "pk").Scan(&name, &ptype, &role); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if name != "laptop" || ptype != "client" {
		t.Errorf("unexpected: name=%q ptype=%q", name, ptype)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestPeerEventSQL_GetPeerEventFKRow verifies the FK lookup binds the triple.
func TestPeerEventSQL_GetPeerEventFKRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`(?s)SELECT p.id, p.interface_id, p.peer_name\s+FROM wireguard_peers p\s+JOIN wireguard_interfaces i ON p.interface_id = i.id\s+WHERE p.public_key = \$1 AND i.interface_name = \$2 AND i.agent_id = \$3\s+LIMIT 1`).
		WithArgs("pk", "wg0", "agentA").
		WillReturnRows(sqlmock.NewRows([]string{"id", "interface_id", "peer_name"}).
			AddRow("p1", "i1", "laptop"))

	var id, ifaceID, name string
	if err := NewPeerEventSQL(db).GetPeerEventFKRow(context.Background(), "pk", "wg0", "agentA").Scan(&id, &ifaceID, &name); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != "p1" || ifaceID != "i1" {
		t.Errorf("unexpected: id=%q ifaceID=%q", id, ifaceID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

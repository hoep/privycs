package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// newShieldLinkMock builds a regexp-matching sqlmock pair for
// ShieldProviderLinkSQL tests.
func newShieldLinkMock(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	return db, mock
}

var errShieldLinkBoom = errors.New("shield link boom")

// --- Exec wrappers --------------------------------------------------------

func TestShieldProviderLinkSQL_DeleteLink(t *testing.T) {
	db, mock := newShieldLinkMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`DELETE FROM overlay_shield_provider_links WHERE id = \$1`).
		WithArgs(7).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewShieldProviderLinkSQL(db).DeleteLink(context.Background(), 7); err != nil {
		t.Fatalf("DeleteLink: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestShieldProviderLinkSQL_DeleteLink_Error(t *testing.T) {
	db, mock := newShieldLinkMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`DELETE FROM overlay_shield_provider_links WHERE id = \$1`).
		WithArgs(7).WillReturnError(errShieldLinkBoom)
	if err := NewShieldProviderLinkSQL(db).DeleteLink(context.Background(), 7); !errors.Is(err, errShieldLinkBoom) {
		t.Fatalf("expected errShieldLinkBoom, got %v", err)
	}
}

func TestShieldProviderLinkSQL_MarkLinkActive(t *testing.T) {
	db, mock := newShieldLinkMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE overlay_shield_provider_links SET\s+link_status = 'active'`).
		WithArgs(3, 4, 9).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewShieldProviderLinkSQL(db).MarkLinkActive(context.Background(), 9, 3, 4); err != nil {
		t.Fatalf("MarkLinkActive: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestShieldProviderLinkSQL_MarkLinkInactive(t *testing.T) {
	db, mock := newShieldLinkMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE overlay_shield_provider_links SET\s+link_status = 'inactive'`).
		WithArgs(9).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewShieldProviderLinkSQL(db).MarkLinkInactive(context.Background(), 9); err != nil {
		t.Fatalf("MarkLinkInactive: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestShieldProviderLinkSQL_UpdateLinkStatusAndError(t *testing.T) {
	db, mock := newShieldLinkMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE overlay_shield_provider_links SET\s+link_status = \$1, last_error = NULLIF\(\$2, ''\)`).
		WithArgs("error", "boom", 9).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewShieldProviderLinkSQL(db).UpdateLinkStatusAndError(context.Background(), "error", "boom", 9); err != nil {
		t.Fatalf("UpdateLinkStatusAndError: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- scalar scan ----------------------------------------------------------

func TestShieldProviderLinkSQL_NextRoutingTableNumber(t *testing.T) {
	db, mock := newShieldLinkMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT get_next_routing_table_number\(\)`).
		WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(1200))
	n, err := NewShieldProviderLinkSQL(db).NextRoutingTableNumber(context.Background())
	if err != nil {
		t.Fatalf("NextRoutingTableNumber: %v", err)
	}
	if n != 1200 {
		t.Errorf("got %d, want 1200", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- *Row handoffs --------------------------------------------------------

func TestShieldProviderLinkSQL_GetShieldInterfaceInfoWGRow(t *testing.T) {
	db, mock := newShieldLinkMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM wireguard_interfaces\s+WHERE id = \$1 AND interface_role = 'overlay_clients'`).
		WithArgs(2).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "agent_id", "address"}).
			AddRow(2, "wg0", "agent-1", "10.0.0.1/24"))
	var id int
	var name, agentID, address string
	if err := NewShieldProviderLinkSQL(db).GetShieldInterfaceInfoWGRow(context.Background(), 2).Scan(&id, &name, &agentID, &address); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 2 || name != "wg0" {
		t.Errorf("unexpected scan: %d %s", id, name)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestShieldProviderLinkSQL_GetShieldInterfaceInfoOVPNRow(t *testing.T) {
	db, mock := newShieldLinkMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM openvpn_overlay_clients\s+WHERE id = \$1 AND enabled = true`).
		WithArgs(2).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "agent_id", "net"}).
			AddRow(2, "ovpn0", "agent-1", "10.1.0.0/24"))
	var id int
	var name, agentID, net string
	if err := NewShieldProviderLinkSQL(db).GetShieldInterfaceInfoOVPNRow(context.Background(), 2).Scan(&id, &name, &agentID, &net); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if name != "ovpn0" {
		t.Errorf("unexpected scan: %s", name)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestShieldProviderLinkSQL_GetShieldInterfaceInfoOVPNLegacyRow(t *testing.T) {
	db, mock := newShieldLinkMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM openvpn_interfaces\s+WHERE id = \$1 AND interface_role = 'overlay_clients'`).
		WithArgs(2).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "agent_id", "net"}).
			AddRow(2, "ovpn0", "agent-1", "10.2.0.0/24"))
	var id int
	var name, agentID, net string
	if err := NewShieldProviderLinkSQL(db).GetShieldInterfaceInfoOVPNLegacyRow(context.Background(), 2).Scan(&id, &name, &agentID, &net); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 2 {
		t.Errorf("unexpected scan: %d", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestShieldProviderLinkSQL_GetProviderInfoWGRow(t *testing.T) {
	db, mock := newShieldLinkMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM v_overlay_providers p\s+LEFT JOIN wireguard_peers wp`).
		WithArgs("wireguard", 5).
		WillReturnRows(sqlmock.NewRows([]string{
			"provider_type", "provider_id", "provider_name", "namespace",
			"veth_host", "veth_ns", "veth_host_ip", "veth_ns_ip",
			"tunnel_device", "agent_id", "is_active", "interface_id",
		}).AddRow("wireguard", 5, "p", "ns", "vh", "vn", "vhi", "vni", "td", "agent-1", true, 7))
	var pType, pName, ns, vh, vn, vhi, vni, td, agentID string
	var pid, ifaceID int
	var active bool
	if err := NewShieldProviderLinkSQL(db).GetProviderInfoWGRow(context.Background(), "wireguard", 5).
		Scan(&pType, &pid, &pName, &ns, &vh, &vn, &vhi, &vni, &td, &agentID, &active, &ifaceID); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if ifaceID != 7 || !active {
		t.Errorf("unexpected scan: %d %v", ifaceID, active)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestShieldProviderLinkSQL_GetProviderInfoNonWGRow(t *testing.T) {
	db, mock := newShieldLinkMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM v_overlay_providers\s+WHERE provider_type = \$1 AND provider_id = \$2`).
		WithArgs("openvpn", 5).
		WillReturnRows(sqlmock.NewRows([]string{
			"provider_type", "provider_id", "provider_name", "namespace",
			"veth_host", "veth_ns", "veth_host_ip", "veth_ns_ip",
			"tunnel_device", "agent_id", "is_active",
		}).AddRow("openvpn", 5, "p", "ns", "vh", "vn", "vhi", "vni", "td", "agent-1", true))
	var pType, pName, ns, vh, vn, vhi, vni, td, agentID string
	var pid int
	var active bool
	if err := NewShieldProviderLinkSQL(db).GetProviderInfoNonWGRow(context.Background(), "openvpn", 5).
		Scan(&pType, &pid, &pName, &ns, &vh, &vn, &vhi, &vni, &td, &agentID, &active); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if pType != "openvpn" {
		t.Errorf("unexpected scan: %s", pType)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestShieldProviderLinkSQL_InsertLinkRow(t *testing.T) {
	db, mock := newShieldLinkMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`INSERT INTO overlay_shield_provider_links`).
		WithArgs(1, "wireguard", "wg0", "agent-1", "10.0.0.0/24",
			"wireguard", "agent-2",
			sql.NullInt64{Int64: 3, Valid: true}, sql.NullInt64{Int64: 4, Valid: true}, sql.NullInt64{},
			"ns", "vh", "vn", "vhi", "vni", "td", 1200).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(55))
	var id int
	if err := NewShieldProviderLinkSQL(db).InsertLinkRow(context.Background(),
		1, "wireguard", "wg0", "agent-1", "10.0.0.0/24",
		"wireguard", "agent-2",
		sql.NullInt64{Int64: 3, Valid: true}, sql.NullInt64{Int64: 4, Valid: true}, sql.NullInt64{},
		"ns", "vh", "vn", "vhi", "vni", "td", 1200).Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 55 {
		t.Errorf("got %d, want 55", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestShieldProviderLinkSQL_GetLinkByIDRow(t *testing.T) {
	db, mock := newShieldLinkMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM overlay_shield_provider_links WHERE id = \$1`).
		WithArgs(9).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(9))
	var id int
	if err := NewShieldProviderLinkSQL(db).GetLinkByIDRow(context.Background(), 9).Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 9 {
		t.Errorf("got %d, want 9", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- *Rows handoffs -------------------------------------------------------

func TestShieldProviderLinkSQL_ListOpenVPNClientPushRoutesRows(t *testing.T) {
	db, mock := newShieldLinkMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT push_routes FROM openvpn_clients`).
		WithArgs(2).WillReturnRows(sqlmock.NewRows([]string{"push_routes"}).AddRow("{10.0.0.0/24}"))
	rows, err := NewShieldProviderLinkSQL(db).ListOpenVPNClientPushRoutesRows(context.Background(), 2)
	if err != nil {
		t.Fatalf("ListOpenVPNClientPushRoutesRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected a row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestShieldProviderLinkSQL_ListWireGuardPeerServerNetworksRows(t *testing.T) {
	db, mock := newShieldLinkMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT server_networks FROM wireguard_peers`).
		WithArgs(2).WillReturnRows(sqlmock.NewRows([]string{"server_networks"}).AddRow("{10.0.0.0/24}"))
	rows, err := NewShieldProviderLinkSQL(db).ListWireGuardPeerServerNetworksRows(context.Background(), 2)
	if err != nil {
		t.Fatalf("ListWireGuardPeerServerNetworksRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestShieldProviderLinkSQL_ListActiveLinksByInterfaceRows(t *testing.T) {
	db, mock := newShieldLinkMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM overlay_shield_provider_links\s+WHERE shield_interface_id = \$1`).
		WithArgs(2, "wireguard").
		WillReturnRows(sqlmock.NewRows([]string{"id", "agent", "subnet"}).AddRow(1, "agent-1", "10.0.0.0/24"))
	rows, err := NewShieldProviderLinkSQL(db).ListActiveLinksByInterfaceRows(context.Background(), 2, "wireguard")
	if err != nil {
		t.Fatalf("ListActiveLinksByInterfaceRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestShieldProviderLinkSQL_ListShieldProviderLinksRows_NoFilter(t *testing.T) {
	db, mock := newShieldLinkMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM overlay_shield_provider_links WHERE 1=1 ORDER BY created_at DESC`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	rows, err := NewShieldProviderLinkSQL(db).ListShieldProviderLinksRows(context.Background(), ShieldLinkListFilter{})
	if err != nil {
		t.Fatalf("ListShieldProviderLinksRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestShieldProviderLinkSQL_ListShieldProviderLinksRows_AllFilters(t *testing.T) {
	db, mock := newShieldLinkMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`AND shield_interface_id = \$1.*AND shield_interface_type = \$2.*AND provider_type = \$3.*AND link_status = \$4.*AND shield_agent_id = \$5`).
		WithArgs(2, "wireguard", "openvpn", "active", "agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	rows, err := NewShieldProviderLinkSQL(db).ListShieldProviderLinksRows(context.Background(), ShieldLinkListFilter{
		ShieldInterfaceID: 2, ShieldInterfaceType: "wireguard", ProviderType: "openvpn",
		Status: "active", AgentID: "agent-1",
	})
	if err != nil {
		t.Fatalf("ListShieldProviderLinksRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestShieldProviderLinkSQL_ListAvailableProvidersRows_NoFilter(t *testing.T) {
	db, mock := newShieldLinkMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM v_overlay_providers WHERE 1=1 ORDER BY is_active DESC`).
		WillReturnRows(sqlmock.NewRows([]string{"provider_type"}).AddRow("wireguard"))
	rows, err := NewShieldProviderLinkSQL(db).ListAvailableProvidersRows(context.Background(), AvailableProvidersFilter{ProviderType: "all"})
	if err != nil {
		t.Fatalf("ListAvailableProvidersRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestShieldProviderLinkSQL_ListAvailableProvidersRows_AllFilters(t *testing.T) {
	db, mock := newShieldLinkMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`AND provider_type = \$1.*AND agent_id = \$2`).
		WithArgs("wireguard", "agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"provider_type"}).AddRow("wireguard"))
	rows, err := NewShieldProviderLinkSQL(db).ListAvailableProvidersRows(context.Background(), AvailableProvidersFilter{
		ProviderType: "wireguard", AgentID: "agent-1",
	})
	if err != nil {
		t.Fatalf("ListAvailableProvidersRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

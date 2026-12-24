package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
	"github.com/lib/pq"
)

var errWS5Boom = errors.New("ws5 boom")

// --- site_to_site_sqlimpl.go uncovered methods ---

func TestSiteToSiteSQL_UpdateLinkInterfaceIDs(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	// An external side passes 0, which is stored as NULL (FK to wireguard_interfaces).
	mock.ExpectExec(`UPDATE site_to_site_links SET site_a_interface_id = NULLIF\(\$1, 0\), site_b_interface_id = NULLIF\(\$2, 0\) WHERE id = \$3`).
		WithArgs(7, 9, "42").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewSiteToSiteSQL(db).UpdateLinkInterfaceIDs(context.Background(), 7, 9, "42"); err != nil {
		t.Fatalf("UpdateLinkInterfaceIDs: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestSiteToSiteSQL_UpdateLinkTransit(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`UPDATE site_to_site_links SET transit_subnet = \$1, updated_at = NOW\(\) WHERE id = \$2`).
		WithArgs("10.255.0.0/30", "42").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewSiteToSiteSQL(db).UpdateLinkTransit(context.Background(), "10.255.0.0/30", "42"); err != nil {
		t.Fatalf("UpdateLinkTransit: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestSiteToSiteSQL_UpdateLinkFields(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`UPDATE site_to_site_links\s+SET link_name = \$1`).
		WithArgs("link1", "10.0.1.0/24", "", "10.0.2.0/24", "", "a", "42").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewSiteToSiteSQL(db).UpdateLinkFields(context.Background(), "42", "link1", "10.0.1.0/24", "", "10.0.2.0/24", "", "a"); err != nil {
		t.Fatalf("UpdateLinkFields: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestSiteToSiteSQL_UpdateLinkExternalSide(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`UPDATE site_to_site_links\s+SET site_a_endpoint_type = \$1`).
		WithArgs("standard", "PUBKEY", "1.2.3.4:51820", "10.0.0.2/30", "ENC", "42").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewSiteToSiteSQL(db).UpdateLinkExternalSide(context.Background(), "42", "a", "standard", "PUBKEY", "1.2.3.4:51820", "10.0.0.2/30", "ENC"); err != nil {
		t.Fatalf("UpdateLinkExternalSide: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestSiteToSiteSQL_UpdateLinkExternalSide_InvalidSide(t *testing.T) {
	db, _ := testutil.NewSQLMock(t)
	if err := NewSiteToSiteSQL(db).UpdateLinkExternalSide(context.Background(), "42", "x", "standard", "", "", "", ""); err == nil {
		t.Fatal("expected error for invalid side")
	}
}

func TestSiteToSiteSQL_GetLinkExternalConfig(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT site_b_endpoint_type, site_b_private_key_encrypted FROM site_to_site_links WHERE id = \$1`).
		WithArgs("42").
		WillReturnRows(sqlmock.NewRows([]string{"endpoint_type", "enc"}).AddRow("fritzbox", "ENCDATA"))
	et, cfg, err := NewSiteToSiteSQL(db).GetLinkExternalConfig(context.Background(), "42", "b")
	if err != nil {
		t.Fatalf("GetLinkExternalConfig: %v", err)
	}
	if et != "fritzbox" || cfg != "ENCDATA" {
		t.Errorf("got %q/%q, want fritzbox/ENCDATA", et, cfg)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestSiteToSiteSQL_GetLinkExternalConfig_InvalidSide(t *testing.T) {
	db, _ := testutil.NewSQLMock(t)
	if _, _, err := NewSiteToSiteSQL(db).GetLinkExternalConfig(context.Background(), "42", "z"); err == nil {
		t.Fatal("expected error for invalid side")
	}
}

func TestSiteToSiteSQL_GetLinkExternalConfig_Error(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT site_a_endpoint_type, site_a_private_key_encrypted`).
		WithArgs("42").
		WillReturnError(errWS5Boom)
	if _, _, err := NewSiteToSiteSQL(db).GetLinkExternalConfig(context.Background(), "42", "a"); !errors.Is(err, errWS5Boom) {
		t.Fatalf("expected errWS5Boom, got %v", err)
	}
}

func TestSiteToSiteSQL_CountActiveLinks(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM site_to_site_links WHERE status <> 'deleted'`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(3))
	n, err := NewSiteToSiteSQL(db).CountActiveLinks(context.Background())
	if err != nil {
		t.Fatalf("CountActiveLinks: %v", err)
	}
	if n != 3 {
		t.Errorf("got %d, want 3", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestSiteToSiteSQL_GetLinkEditContextRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT site_a_agent_id, site_a_interface_id, site_b_agent_id, site_b_interface_id`).
		WithArgs("42").
		WillReturnRows(sqlmock.NewRows([]string{"a_agent", "a_iface", "b_agent", "b_iface", "name", "transit"}).
			AddRow("agentA", 7, "agentB", 9, "link1", "10.255.0.0/30"))
	var aAgent, bAgent, name, transit string
	var aIface, bIface int
	if err := NewSiteToSiteSQL(db).GetLinkEditContextRow(context.Background(), "42").
		Scan(&aAgent, &aIface, &bAgent, &bIface, &name, &transit); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if aAgent != "agentA" || bIface != 9 || transit != "10.255.0.0/30" {
		t.Errorf("unexpected scan: %s %d %s", aAgent, bIface, transit)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestSiteToSiteSQL_GetPeerHandshakeRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT COALESCE\(is_connected, false\), last_handshake\s+FROM wireguard_peers WHERE interface_id = \$1 AND public_key = \$2`).
		WithArgs(7, "PUBKEY").
		WillReturnRows(sqlmock.NewRows([]string{"is_connected", "last_handshake"}).AddRow(true, nil))
	var connected bool
	var hs sql.NullTime
	if err := NewSiteToSiteSQL(db).GetPeerHandshakeRow(context.Background(), 7, "PUBKEY").Scan(&connected, &hs); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if !connected {
		t.Error("expected connected true")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestSiteToSiteSQL_GetInterfacePeerInfoRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT COALESCE\(private_key_encrypted, ''\), COALESCE\(public_key, ''\), COALESCE\(listen_port, 0\)`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"priv", "pub", "port"}).AddRow("ENCPRIV", "PUB", 51820))
	var priv, pub string
	var port int
	if err := NewSiteToSiteSQL(db).GetInterfacePeerInfoRow(context.Background(), 7).Scan(&priv, &pub, &port); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if priv != "ENCPRIV" || port != 51820 {
		t.Errorf("unexpected scan: %s %d", priv, port)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestSiteToSiteSQL_ListUsedTransitSubnetsRows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT transit_subnet FROM site_to_site_links WHERE transit_subnet IS NOT NULL`).
		WillReturnRows(sqlmock.NewRows([]string{"transit_subnet"}).AddRow("10.255.0.0/30").AddRow("10.255.0.4/30"))
	rows, err := NewSiteToSiteSQL(db).ListUsedTransitSubnetsRows(context.Background())
	if err != nil {
		t.Fatalf("ListUsedTransitSubnetsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	var n int
	for rows.Next() {
		n++
	}
	if n != 2 {
		t.Errorf("got %d rows, want 2", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestSiteToSiteSQL_ListLinksRows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`FROM site_to_site_links l\s+LEFT JOIN agent_configurations a1`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("42"))
	rows, err := NewSiteToSiteSQL(db).ListLinksRows(context.Background())
	if err != nil {
		t.Fatalf("ListLinksRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestSiteToSiteSQL_GetLinkRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT link_name, site_a_agent_id, site_a_subnet, site_a_interface_id`).
		WithArgs("42").
		WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow("link1"))
	var name string
	if err := NewSiteToSiteSQL(db).GetLinkRow(context.Background(), "42").Scan(&name); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if name != "link1" {
		t.Errorf("got %q, want link1", name)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestSiteToSiteSQL_GetLinkForDeleteRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT site_a_agent_id, site_b_agent_id, site_a_interface_id, site_b_interface_id, link_name`).
		WithArgs("42").
		WillReturnRows(sqlmock.NewRows([]string{"a_agent", "b_agent", "a_iface", "b_iface", "name"}).
			AddRow("agentA", "agentB", 7, 9, "link1"))
	var aAgent, bAgent, name string
	var aIface, bIface int
	if err := NewSiteToSiteSQL(db).GetLinkForDeleteRow(context.Background(), "42").
		Scan(&aAgent, &bAgent, &aIface, &bIface, &name); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if aAgent != "agentA" || name != "link1" {
		t.Errorf("unexpected scan: %s %s", aAgent, name)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestSiteToSiteSQL_GetAgentHostnameAndIP(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT COALESCE\(agent_hostname, ''\), COALESCE\(NULLIF\(public_ipv4, ''\), agent_public_ip, ''\) FROM agent_configurations WHERE agent_id = \$1`).
		WithArgs("agentA").
		WillReturnRows(sqlmock.NewRows([]string{"hostname", "ip"}).AddRow("host-a", "203.0.113.5"))
	hostname, ip, err := NewSiteToSiteSQL(db).GetAgentHostnameAndIP(context.Background(), "agentA")
	if err != nil {
		t.Fatalf("GetAgentHostnameAndIP: %v", err)
	}
	if hostname != "host-a" || ip != "203.0.113.5" {
		t.Errorf("got %q/%q", hostname, ip)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestSiteToSiteSQL_ListUsedPortsRows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT listen_port FROM wireguard_interfaces WHERE agent_id = \$1 AND listen_port > 0`).
		WithArgs("agentA").
		WillReturnRows(sqlmock.NewRows([]string{"listen_port"}).AddRow(51820).AddRow(51821))
	rows, err := NewSiteToSiteSQL(db).ListUsedPortsRows(context.Background(), "agentA")
	if err != nil {
		t.Fatalf("ListUsedPortsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestSiteToSiteSQL_ListInterfaceAddressesRows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT address FROM wireguard_interfaces WHERE address IS NOT NULL AND address != ''`).
		WillReturnRows(sqlmock.NewRows([]string{"address"}).AddRow("10.0.1.1/24"))
	rows, err := NewSiteToSiteSQL(db).ListInterfaceAddressesRows(context.Background())
	if err != nil {
		t.Fatalf("ListInterfaceAddressesRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestSiteToSiteSQL_UpsertS2SPeer(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`INSERT INTO wireguard_peers .*ON CONFLICT \(interface_id, public_key\) DO UPDATE`).
		WithArgs(7, "PUBKEY", "peer-a", "1.2.3.4:51820", "10.0.0.0/24", 25).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewSiteToSiteSQL(db).UpsertS2SPeer(context.Background(), 7, "PUBKEY", "peer-a", "1.2.3.4:51820", "10.0.0.0/24", 25); err != nil {
		t.Fatalf("UpsertS2SPeer: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestSiteToSiteSQL_GetInterfaceNameByID(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT COALESCE\(interface_name, ''\) FROM wireguard_interfaces WHERE id = \$1`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"interface_name"}).AddRow("wgS2S1"))
	name, err := NewSiteToSiteSQL(db).GetInterfaceNameByID(context.Background(), 7)
	if err != nil {
		t.Fatalf("GetInterfaceNameByID: %v", err)
	}
	if name != "wgS2S1" {
		t.Errorf("got %q, want wgS2S1", name)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestSiteToSiteSQL_PruneStaleS2SPeers(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`DELETE FROM wireguard_peers\s+WHERE interface_id = \$1 AND peer_type = 'routing' AND public_key <> \$2`).
		WithArgs(7, "KEEPKEY").
		WillReturnResult(sqlmock.NewResult(0, 2))
	n, err := NewSiteToSiteSQL(db).PruneStaleS2SPeers(context.Background(), 7, "KEEPKEY")
	if err != nil {
		t.Fatalf("PruneStaleS2SPeers: %v", err)
	}
	if n != 2 {
		t.Errorf("got %d, want 2", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestSiteToSiteSQL_PruneStaleS2SPeers_Error(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`DELETE FROM wireguard_peers`).
		WithArgs(7, "KEEPKEY").
		WillReturnError(errWS5Boom)
	if _, err := NewSiteToSiteSQL(db).PruneStaleS2SPeers(context.Background(), 7, "KEEPKEY"); !errors.Is(err, errWS5Boom) {
		t.Fatalf("expected errWS5Boom, got %v", err)
	}
}

// --- shield_connection_sqlimpl.go uncovered row-methods ---

func TestShieldConnectionSQL_GetPeerEndpointByNameOrKeyRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT endpoint FROM wireguard_peers WHERE peer_name = \$1 OR public_key = \$1 LIMIT 1`).
		WithArgs("peer-a").
		WillReturnRows(sqlmock.NewRows([]string{"endpoint"}).AddRow("1.2.3.4:51820"))
	var endpoint string
	if err := NewShieldConnectionSQL(db).GetPeerEndpointByNameOrKeyRow(context.Background(), "peer-a").Scan(&endpoint); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if endpoint != "1.2.3.4:51820" {
		t.Errorf("got %q", endpoint)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestShieldConnectionSQL_GetPeerIDByNameRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT p.id, p.interface_id\s+FROM wireguard_peers p\s+WHERE p.peer_name = \$1`).
		WithArgs("peer-a").
		WillReturnRows(sqlmock.NewRows([]string{"id", "interface_id"}).AddRow(11, 7))
	var id, ifaceID int
	if err := NewShieldConnectionSQL(db).GetPeerIDByNameRow(context.Background(), "peer-a").Scan(&id, &ifaceID); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 11 || ifaceID != 7 {
		t.Errorf("unexpected scan: %d %d", id, ifaceID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestShieldConnectionSQL_GetPeerIDByPublicKeyRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT p.id, p.interface_id\s+FROM wireguard_peers p\s+JOIN wireguard_interfaces i .*WHERE p.public_key = \$1`).
		WithArgs("PUBKEY", "agent-1", "wgShield1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "interface_id"}).AddRow(11, 7))
	var id, ifaceID int
	if err := NewShieldConnectionSQL(db).GetPeerIDByPublicKeyRow(context.Background(), "PUBKEY", "agent-1", "wgShield1").Scan(&id, &ifaceID); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 11 {
		t.Errorf("got id %d, want 11", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestShieldConnectionSQL_GetShieldInterfaceIDRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT id FROM wireguard_interfaces\s+WHERE interface_name LIKE 'wgShield%'\s+AND agent_id = \$1`).
		WithArgs("agentA").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(7))
	var id int
	if err := NewShieldConnectionSQL(db).GetShieldInterfaceIDRow(context.Background(), "agentA").Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 7 {
		t.Errorf("got %d, want 7", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestShieldConnectionSQL_InsertShieldInterfaceRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`INSERT INTO wireguard_interfaces .*RETURNING id`).
		WithArgs("agentA").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(7))
	var id int
	if err := NewShieldConnectionSQL(db).InsertShieldInterfaceRow(context.Background(), "agentA").Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 7 {
		t.Errorf("got %d, want 7", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- sliceutil.go pure functions ---

func TestInt64ArrayToIntArray(t *testing.T) {
	got := Int64ArrayToIntArray(pq.Int64Array{1, 2, 3})
	if len(got) != 3 || got[0] != 1 || got[2] != 3 {
		t.Errorf("unexpected: %v", got)
	}
	if len(Int64ArrayToIntArray(pq.Int64Array{})) != 0 {
		t.Error("expected empty result for empty input")
	}
}

func TestStringArrayToIntArray(t *testing.T) {
	got := StringArrayToIntArray(pq.StringArray{"5", "10", "notanumber"})
	if len(got) != 2 || got[0] != 5 || got[1] != 10 {
		t.Errorf("unexpected: %v", got)
	}
}

func TestContains(t *testing.T) {
	if !Contains([]string{"a", "b"}, "b") {
		t.Error("expected true")
	}
	if Contains([]string{"a", "b"}, "z") {
		t.Error("expected false")
	}
}

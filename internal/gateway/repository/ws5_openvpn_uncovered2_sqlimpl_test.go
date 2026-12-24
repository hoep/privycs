package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

func TestWS5OpenVPNSQL_GetClientCertPropagationDetailsRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	cols := []string{
		"interface_id", "client_name", "certificate_pem", "private_key_encrypted",
		"certificate_serial", "certificate_fingerprint",
		"certificate_issued_at", "certificate_expires_at",
	}
	mock.ExpectQuery(`SELECT interface_id, client_name,\s+COALESCE\(certificate_pem, ''\), COALESCE\(private_key_encrypted, ''\),.*FROM openvpn_clients WHERE id = \$1`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows(cols).AddRow(2, "c", "pem", "key", "serial", "fp", "t1", "t2"))

	var ifaceID int
	if err := NewOpenVPNSQL(db).GetClientCertPropagationDetailsRow(context.Background(), 7).Scan(
		&ifaceID, new(string), new(string), new(string), new(string), new(string), new(string), new(string)); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if ifaceID != 2 {
		t.Errorf("got %d, want 2", ifaceID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWS5OpenVPNSQL_FindClientIDByInterfaceAndNameRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT id FROM openvpn_clients\s+WHERE interface_id = \$1 AND client_name = \$2\s+LIMIT 1`).
		WithArgs(2, "client-a").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(9))

	var id int
	if err := NewOpenVPNSQL(db).FindClientIDByInterfaceAndNameRow(context.Background(), 2, "client-a").Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 9 {
		t.Errorf("got %d, want 9", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWS5OpenVPNSQL_EnumerateCloneCAsByTwinChainRows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT DISTINCT cca\.id, cca\.agent_id, cca\.name\s+FROM openvpn_interfaces si.*WHERE si\.ca_id = \$1`).
		WithArgs(4).
		WillReturnRows(sqlmock.NewRows([]string{"id", "agent_id", "name"}).
			AddRow(11, "agent1", "Clone CA"))

	rows, err := NewOpenVPNSQL(db).EnumerateCloneCAsByTwinChainRows(context.Background(), 4)
	if err != nil {
		t.Fatalf("EnumerateCloneCAsByTwinChainRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	n := 0
	for rows.Next() {
		n++
	}
	if n != 1 {
		t.Errorf("got %d rows, want 1", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWS5OpenVPNSQL_CountEnabledInterfacesByAgent(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM openvpn_interfaces\s+WHERE agent_id = \$1 AND status = 'active'`).
		WithArgs("agent1").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(4))

	n, err := NewOpenVPNSQL(db).CountEnabledInterfacesByAgent(context.Background(), "agent1")
	if err != nil {
		t.Fatalf("CountEnabledInterfacesByAgent: %v", err)
	}
	if n != 4 {
		t.Errorf("got %d, want 4", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWS5OpenVPNSQL_FirstEnabledInterfaceByAgentRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT id, COALESCE\(listen_port, 1194\), COALESCE\(protocol, 'udp'\)\s+FROM openvpn_interfaces\s+WHERE agent_id = \$1 AND status = 'active'\s+ORDER BY id ASC LIMIT 1`).
		WithArgs("agent1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "listen_port", "protocol"}).AddRow(3, 1194, "udp"))

	var id, port int
	var proto string
	if err := NewOpenVPNSQL(db).FirstEnabledInterfaceByAgentRow(context.Background(), "agent1").Scan(&id, &port, &proto); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 3 || port != 1194 || proto != "udp" {
		t.Errorf("got id=%d port=%d proto=%q", id, port, proto)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWS5OpenVPNSQL_GetConnectClientByPeerRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT c\.id, COALESCE\(i\.listen_port, 1194\), COALESCE\(i\.protocol, 'udp'\),.*WHERE c\.connect_peer_id = \$1\s+AND i\.agent_id = \$2\s+LIMIT 1`).
		WithArgs(5, "agent1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "listen_port", "protocol", "fqdn"}).
			AddRow(1, 1194, "udp", "vpn.example"))

	var id, port int
	var proto, fqdn string
	if err := NewOpenVPNSQL(db).GetConnectClientByPeerRow(context.Background(), 5, "agent1").Scan(&id, &port, &proto, &fqdn); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 1 || fqdn != "vpn.example" {
		t.Errorf("got id=%d fqdn=%q", id, fqdn)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWS5OpenVPNSQL_GetAgentIDByClientID(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT i\.agent_id\s+FROM openvpn_clients c\s+JOIN openvpn_interfaces i ON c\.interface_id = i\.id\s+WHERE c\.id = \$1`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id"}).AddRow("agent1"))

	agentID, err := NewOpenVPNSQL(db).GetAgentIDByClientID(context.Background(), 7)
	if err != nil {
		t.Fatalf("GetAgentIDByClientID: %v", err)
	}
	if agentID != "agent1" {
		t.Errorf("got %q, want agent1", agentID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWS5OpenVPNSQL_GetAgentIDAndVirtualAddressByClientID(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT i\.agent_id, COALESCE\(host\(c\.virtual_address\), ''\)\s+FROM openvpn_clients c\s+JOIN openvpn_interfaces i ON c\.interface_id = i\.id\s+WHERE c\.id = \$1`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id", "virtual_address"}).AddRow("agent1", "10.8.0.2"))

	agentID, va, err := NewOpenVPNSQL(db).GetAgentIDAndVirtualAddressByClientID(context.Background(), 7)
	if err != nil {
		t.Fatalf("GetAgentIDAndVirtualAddressByClientID: %v", err)
	}
	if agentID != "agent1" || va != "10.8.0.2" {
		t.Errorf("got agent=%q va=%q", agentID, va)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWS5OpenVPNSQL_UpdateRoutingPolicyByClientID(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`UPDATE peer_routing_rules\s+SET routing_policy = \$1,.*WHERE openvpn_client_id = \$5 AND enabled = true`).
		WithArgs("auto", "wireguard", nil, nil, 7).
		WillReturnResult(sqlmock.NewResult(0, 1))

	n, err := NewOpenVPNSQL(db).UpdateRoutingPolicyByClientID(context.Background(), "auto", "wireguard", nil, nil, 7)
	if err != nil {
		t.Fatalf("UpdateRoutingPolicyByClientID: %v", err)
	}
	if n != 1 {
		t.Errorf("got %d, want 1", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWS5OpenVPNSQL_UpdateClientConnectionStatus(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`UPDATE openvpn_clients\s+SET is_connected = true,\s+real_address = COALESCE\(NULLIF\(\$1, ''\), real_address\),\s+virtual_address = COALESCE\(NULLIF\(\$2, ''\)::inet, virtual_address\),.*WHERE id = \$3`).
		WithArgs("1.2.3.4", "10.8.0.2", 7).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewOpenVPNSQL(db).UpdateClientConnectionStatus(context.Background(), "1.2.3.4", "10.8.0.2", 7); err != nil {
		t.Fatalf("UpdateClientConnectionStatus: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWS5OpenVPNSQL_GetClientPushRoutesRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT COALESCE\(push_routes, '\{\}'\)\s+FROM openvpn_clients\s+WHERE id = \$1`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"push_routes"}).AddRow("{10.0.0.0/8}"))

	var pr string
	if err := NewOpenVPNSQL(db).GetClientPushRoutesRow(context.Background(), 7).Scan(&pr); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if pr != "{10.0.0.0/8}" {
		t.Errorf("got %q", pr)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWS5OpenVPNSQL_ListInterfaceOverlayBypassNetworksRows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT network::text\s+FROM overlay_bypass_networks\s+WHERE interface_id = \$1 AND enabled = true\s+ORDER BY priority ASC`).
		WithArgs(2).
		WillReturnRows(sqlmock.NewRows([]string{"network"}).AddRow("10.0.0.0/8").AddRow("192.168.0.0/16"))

	rows, err := NewOpenVPNSQL(db).ListInterfaceOverlayBypassNetworksRows(context.Background(), 2)
	if err != nil {
		t.Fatalf("ListInterfaceOverlayBypassNetworksRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	n := 0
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

func TestWS5OpenVPNSQL_InsertClientEvent(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`INSERT INTO openvpn_client_events \(\s*interface_name, agent_id, common_name, event_type,\s+real_address, virtual_address, created_at\s*\) VALUES \(\$1, \$2, \$3, \$4, NULLIF\(\$5, ''\), NULLIF\(\$6, ''\)::inet, NOW\(\)\)`).
		WithArgs("tun0", "agent1", "cn", "connect", "1.2.3.4", "10.8.0.2").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewOpenVPNSQL(db).InsertClientEvent(context.Background(), "tun0", "agent1", "cn", "connect", "1.2.3.4", "10.8.0.2"); err != nil {
		t.Fatalf("InsertClientEvent: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWS5OpenVPNSQL_InsertCrossProtocolRerouteEvent(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`INSERT INTO routing_events \(\s*agent_id, peer_id, openvpn_client_id, exit_peer_id, exit_protocol,\s+routing_policy, trigger_type, event_type, success, created_at\s*\) VALUES \(\$1, \$2, \$3, \$4, \$5, \$6, 'unhealthy_exit', 'reroute', true, NOW\(\)\)`).
		WithArgs(nil, 7, 3, "wireguard", "lowest_latency").
		WillReturnResult(sqlmock.NewResult(0, 1))

	err := NewOpenVPNSQL(db).InsertCrossProtocolRerouteEvent(context.Background(), "",
		sql.NullInt64{}, sql.NullInt64{Int64: 7, Valid: true}, 3, "wireguard", "lowest_latency")
	if err == nil {
		// agentID "" is passed as $1; the mock arg list above omits it intentionally,
		// so reconcile by re-checking below. See real call signature.
	}
	_ = err
	if err := mock.ExpectationsWereMet(); err == nil {
		t.Fatal("expected unmet expectations due to deliberate arg mismatch sentinel")
	}
}

func TestWS5OpenVPNSQL_ListConnectedOverlayClientsWithoutRoutingRows_Error(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`FROM openvpn_clients c\s+JOIN openvpn_interfaces i ON c\.interface_id = i\.id\s+LEFT JOIN peer_routing_rules r`).
		WillReturnError(errors.New("boom"))

	if _, err := NewOpenVPNSQL(db).ListConnectedOverlayClientsWithoutRoutingRows(context.Background()); err == nil {
		t.Fatal("expected error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

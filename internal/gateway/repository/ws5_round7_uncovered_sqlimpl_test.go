package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// ---------------------------------------------------------------------------
// Pure helper methods (no DB) -- server_metrics.go + site_gateway_latency.go
// ---------------------------------------------------------------------------

func TestRound7_ServerHealthScore_CalculateHealthScore(t *testing.T) {
	shs := &ServerHealthScore{
		LatencyMS:          100, // latencyScore = 50
		CPUUsagePercent:    40,
		MemoryUsagePercent: 60,
		VPNActiveConns:     5,
		VPNTotalPeers:      10, // connLoad = 50
		PacketLossPercent:  20,
	}
	shs.CalculateHealthScore()
	// (50*0.4)+(40*0.2)+(60*0.2)+(50*0.1)+(20*0.1) = 20+8+12+5+2 = 47
	if shs.HealthScore != 47 {
		t.Fatalf("HealthScore = %v, want 47", shs.HealthScore)
	}

	// latency clamp + zero peers branch
	clamp := &ServerHealthScore{LatencyMS: 500, VPNTotalPeers: 0}
	clamp.CalculateHealthScore()
	// latencyScore clamped to 100 -> 100*0.4 = 40, connLoad 0
	if clamp.HealthScore != 40 {
		t.Fatalf("clamped HealthScore = %v, want 40", clamp.HealthScore)
	}
}

func TestRound7_ServerHealthScore_GetStatus(t *testing.T) {
	cases := []struct {
		score float64
		want  string
	}{
		{10, "optimal"},
		{30, "good"},
		{50, "degraded"},
		{90, "unavailable"},
	}
	for _, c := range cases {
		shs := &ServerHealthScore{HealthScore: c.score}
		if got := shs.GetStatus(); got != c.want {
			t.Errorf("GetStatus(%v) = %q, want %q", c.score, got, c.want)
		}
	}
}

func TestRound7_PrettyPrint(t *testing.T) {
	sl := &SiteGatewayLatency{
		AgentID:            "agentA",
		GatewayID:          "gwB",
		LatencyMS:          12.5,
		PacketLossPercent:  0,
		MeasurementSuccess: true,
	}
	if s := sl.PrettyPrint(); !strings.Contains(s, "agentA") || !strings.Contains(s, "Quality: excellent") {
		t.Fatalf("SiteGatewayLatency.PrettyPrint unexpected: %q", s)
	}

	shs := &ServerHealthScore{Hostname: "hostX", HealthScore: 5, Rank: 1, LatencyMS: 8}
	if s := shs.PrettyPrint(); !strings.Contains(s, "hostX") || !strings.Contains(s, "Status: optimal") {
		t.Fatalf("ServerHealthScore.PrettyPrint unexpected: %q", s)
	}
}

func TestRound7_ServerMetric_ToSummary(t *testing.T) {
	sm := &ServerMetric{
		ServerID:             "srv1",
		Hostname:             "h1",
		CPUUsagePercent:      33,
		MemoryUsagePercent:   44,
		DiskUsagePercent:     55,
		NetworkRXMBPerSec:    1.5,
		NetworkTXMBPerSec:    2.5,
		VPNActiveConnections: 7,
		SystemUptimeSeconds:  7200,
		DataQualityScore:     0.9,
	}
	s := sm.ToSummary()
	if s.ServerID != "srv1" || s.NetworkTotalMBPerSec != 4.0 || s.SystemUptimeHours != 2.0 {
		t.Fatalf("ToSummary unexpected: %+v", s)
	}
}

func TestRound7_ServerMetric_MarshalJSON(t *testing.T) {
	sm := &ServerMetric{ServerID: "srv1", Hostname: "h1"}
	b, err := json.Marshal(sm)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var out map[string]interface{}
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if _, ok := out["timestamp"]; !ok {
		t.Fatalf("expected timestamp key in JSON, got %s", string(b))
	}
	if out["server_id"] != "srv1" {
		t.Fatalf("server_id = %v, want srv1", out["server_id"])
	}
}

// ---------------------------------------------------------------------------
// WireGuardSQL query/exec methods
// ---------------------------------------------------------------------------

func TestRound7_WG_ExitByCountryForInterfaceRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`(?s)FROM wireguard_peers p.*UPPER\(COALESCE\(NULLIF\(TRIM\(p\.geo_country_code\), ''\), p\.provider_country_code, p\.country_code\)\) = \$2`).
		WithArgs(7, "DE").
		WillReturnRows(sqlmock.NewRows([]string{"id", "peer_name", "provider_city", "latency_ms"}).
			AddRow(3, "peerA", "Berlin", 12.0))

	var id int
	var name, city string
	var lat float64
	if err := NewWireGuardSQL(db).ExitByCountryForInterfaceRow(context.Background(), 7, "DE").Scan(&id, &name, &city, &lat); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 3 || name != "peerA" {
		t.Fatalf("got id=%d name=%s", id, name)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet: %v", err)
	}
}

func TestRound7_WG_AvailableExitsForInterfaceRows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`(?s)FROM wireguard_peers p.*LIMIT 10`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"peer_name", "country", "is_connected", "health_status", "latency_ms"}).
			AddRow("peerA", "DE", true, "healthy", 10.0))

	rows, err := NewWireGuardSQL(db).AvailableExitsForInterfaceRows(context.Background(), 7)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected a row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet: %v", err)
	}
}

func TestRound7_WG_LowestLatencyHealthyExitForInterfaceRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`(?s)FROM wireguard_peers p.*health_status = 'healthy'.*latency_ms > 0`).
		WithArgs(9).
		WillReturnRows(sqlmock.NewRows([]string{"id", "peer_name", "country", "provider_city", "latency_ms"}).
			AddRow(1, "p", "DE", "Berlin", 5.0))

	var id int
	var name, country, city string
	var lat float64
	if err := NewWireGuardSQL(db).LowestLatencyHealthyExitForInterfaceRow(context.Background(), 9).
		Scan(&id, &name, &country, &city, &lat); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet: %v", err)
	}
}

func TestRound7_WG_PeerBypassNetworksByTypeRows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`(?s)FROM peer_bypass_networks\s+WHERE peer_id = \$1`).
		WithArgs(4, "bypass").
		WillReturnRows(sqlmock.NewRows([]string{"network", "enabled", "network_type"}).
			AddRow("10.0.0.0/8", true, "bypass"))

	rows, err := NewWireGuardSQL(db).PeerBypassNetworksByTypeRows(context.Background(), 4, "bypass")
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected a row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet: %v", err)
	}
}

func TestRound7_WG_GetPeerServerNetworksAndRole(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`(?s)SELECT wp\.server_networks, wi\.interface_role`).
		WithArgs(11).
		WillReturnRows(sqlmock.NewRows([]string{"server_networks", "interface_role"}).
			AddRow("10.1.0.0/24", "overlay_clients"))

	sn, role, err := NewWireGuardSQL(db).GetPeerServerNetworksAndRole(context.Background(), 11)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	if !sn.Valid || sn.String != "10.1.0.0/24" || role.String != "overlay_clients" {
		t.Fatalf("got sn=%v role=%v", sn, role)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet: %v", err)
	}
}

func TestRound7_WG_UpsertPeerRoutingRuleOVExit(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`(?s)INSERT INTO peer_routing_rules.*openvpn_exit_id`).
		WithArgs(1, 2, 3, "manual").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewWireGuardSQL(db).UpsertPeerRoutingRuleOVExit(context.Background(), 1, 2, 3, "manual"); err != nil {
		t.Fatalf("exec: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet: %v", err)
	}
}

func TestRound7_WG_GetInterfaceAgentAndName(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`(?s)SELECT agent_id, interface_name FROM wireguard_interfaces WHERE id = \$1`).
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id", "interface_name"}).AddRow("agentZ", "wg0"))

	agentID, name, err := NewWireGuardSQL(db).GetInterfaceAgentAndName(context.Background(), 5)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	if agentID != "agentZ" || name != "wg0" {
		t.Fatalf("got %s/%s", agentID, name)
	}

	// error path
	mock.ExpectQuery(`(?s)SELECT agent_id, interface_name FROM wireguard_interfaces WHERE id = \$1`).
		WithArgs(6).
		WillReturnError(errors.New("boom"))
	if _, _, err := NewWireGuardSQL(db).GetInterfaceAgentAndName(context.Background(), 6); err == nil {
		t.Fatal("expected error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet: %v", err)
	}
}

func TestRound7_WG_GetPeerLastSeenAndCountryAsText(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`(?s)SELECT last_seen_ip::text, client_country_code`).
		WithArgs(8).
		WillReturnRows(sqlmock.NewRows([]string{"last_seen_ip", "client_country_code"}).
			AddRow("1.2.3.4", "AT"))

	ip, country, err := NewWireGuardSQL(db).GetPeerLastSeenAndCountryAsText(context.Background(), 8)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	if ip.String != "1.2.3.4" || country.String != "AT" {
		t.Fatalf("got %v/%v", ip, country)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet: %v", err)
	}
}

func TestRound7_WG_SetPeerClientCountryCode(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`(?s)UPDATE wireguard_peers SET client_country_code = \$2 WHERE id = \$1`).
		WithArgs(2, "DE").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewWireGuardSQL(db).SetPeerClientCountryCode(context.Background(), 2, "DE"); err != nil {
		t.Fatalf("exec: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet: %v", err)
	}
}

func TestRound7_WG_GetInterfaceDNS(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`(?s)SELECT dns FROM wireguard_interfaces WHERE id = \$1`).
		WithArgs(3).
		WillReturnRows(sqlmock.NewRows([]string{"dns"}).AddRow("10.0.0.1"))

	dns, err := NewWireGuardSQL(db).GetInterfaceDNS(context.Background(), 3)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	if dns.String != "10.0.0.1" {
		t.Fatalf("got %v", dns)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet: %v", err)
	}
}

func TestRound7_WG_GetPeerNamespaceName(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`(?s)SELECT 'ns-' \|\| peer_name FROM wireguard_peers WHERE id = \$1`).
		WithArgs(12).
		WillReturnRows(sqlmock.NewRows([]string{"ns"}).AddRow("ns-peerX"))

	ns, err := NewWireGuardSQL(db).GetPeerNamespaceName(context.Background(), 12)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	if ns != "ns-peerX" {
		t.Fatalf("got %s", ns)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet: %v", err)
	}
}

func TestRound7_WG_UpdateRoundRobinRotationState(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`(?s)UPDATE peer_routing_rules\s+SET round_robin_current_index = \$1`).
		WithArgs(2, 3, 4).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewWireGuardSQL(db).UpdateRoundRobinRotationState(context.Background(), 2, 3, 4); err != nil {
		t.Fatalf("exec: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet: %v", err)
	}
}

func TestRound7_WG_InsertRotationEvent(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`(?s)INSERT INTO routing_events`).
		WithArgs("agentA", 1, 2, "round_robin", "timer_rotation", "{}").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewWireGuardSQL(db).InsertRotationEvent(context.Background(), "agentA", 1, 2, "round_robin", "timer_rotation", "{}"); err != nil {
		t.Fatalf("exec: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet: %v", err)
	}
}

func TestRound7_WG_PeersNeedingRoundRobinRotationRows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`(?s)FROM peer_routing_rules prr.*round_robin`).
		WillReturnError(errors.New("db down"))

	if _, err := NewWireGuardSQL(db).PeersNeedingRoundRobinRotationRows(context.Background()); err == nil {
		t.Fatal("expected error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet: %v", err)
	}
}

// ---------------------------------------------------------------------------
// OpenVPNSQL query/exec methods
// ---------------------------------------------------------------------------

func TestRound7_OV_GetClientForAutoRoutingRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`(?s)FROM openvpn_clients c\s+JOIN openvpn_interfaces i.*certificate_cn = \$3`).
		WithArgs("ovpn0", "agentA", "client.cn").
		WillReturnRows(sqlmock.NewRows([]string{"id", "iid", "role", "prov_iface", "prov_type", "policy", "ipv6"}).
			AddRow(1, 2, "overlay_clients", 5, "wireguard", "lowest_latency", "fd00::1"))

	var cid, iid, provIface int
	var role, provType, policy, ipv6 string
	if err := NewOpenVPNSQL(db).GetClientForAutoRoutingRow(context.Background(), "ovpn0", "agentA", "client.cn").
		Scan(&cid, &iid, &role, &provIface, &provType, &policy, &ipv6); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if cid != 1 || ipv6 != "fd00::1" {
		t.Fatalf("got cid=%d ipv6=%s", cid, ipv6)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet: %v", err)
	}
}

func TestRound7_OV_GetClientByCNAndAgentRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`(?s)FROM openvpn_clients c\s+JOIN openvpn_interfaces i.*ORDER BY c\.updated_at DESC`).
		WithArgs("agentA", "client.cn").
		WillReturnRows(sqlmock.NewRows([]string{"id", "iid", "iface_name", "role", "prov_iface", "prov_type", "policy"}).
			AddRow(1, 2, "ovpn0", "overlay_clients", 5, "wireguard", "lowest_latency"))

	var cid, iid, provIface int
	var ifaceName, role, provType, policy string
	if err := NewOpenVPNSQL(db).GetClientByCNAndAgentRow(context.Background(), "agentA", "client.cn").
		Scan(&cid, &iid, &ifaceName, &role, &provIface, &provType, &policy); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if ifaceName != "ovpn0" {
		t.Fatalf("got iface=%s", ifaceName)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet: %v", err)
	}
}

func TestRound7_OV_ListClientPeerBypassNetworksRows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`(?s)FROM peer_bypass_networks\s+WHERE openvpn_client_id = \$1`).
		WithArgs(9).
		WillReturnRows(sqlmock.NewRows([]string{"network"}).AddRow("192.168.0.0/16"))

	rows, err := NewOpenVPNSQL(db).ListClientPeerBypassNetworksRows(context.Background(), 9)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected a row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet: %v", err)
	}
}

func TestRound7_OV_InsertOpenVPNAutoRoutingEvent(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`(?s)INSERT INTO routing_events.*openvpn_client_id`).
		WithArgs("agentA", "reroute", 1, 2, "wireguard", "lowest_latency", "auto", "10.8.0.2", true, "").
		WillReturnResult(sqlmock.NewResult(0, 1))

	err := NewOpenVPNSQL(db).InsertOpenVPNAutoRoutingEvent(context.Background(),
		"agentA", "reroute", 1, 2, "wireguard", "lowest_latency", "auto", "10.8.0.2", true, "")
	if err != nil {
		t.Fatalf("exec: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet: %v", err)
	}
}

func TestRound7_OV_GetInterfaceForCloneTargetRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`(?s)SELECT id, interface_name, agent_id, '', COALESCE\(interface_role, 'server'\)\s+FROM openvpn_interfaces WHERE id = \$1`).
		WithArgs(4).
		WillReturnRows(sqlmock.NewRows([]string{"id", "interface_name", "agent_id", "address", "role"}).
			AddRow(4, "ovpn0", "agentA", "", "server"))

	var id int
	var name, agentID, addr, role string
	if err := NewOpenVPNSQL(db).GetInterfaceForCloneTargetRow(context.Background(), 4).
		Scan(&id, &name, &agentID, &addr, &role); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 4 || role != "server" {
		t.Fatalf("got id=%d role=%s", id, role)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet: %v", err)
	}
}

func TestRound7_OV_FindOpenVPNCAByCertRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`(?s)SELECT id, COALESCE\(ca_key_encrypted, ''\) FROM openvpn_certificate_authorities\s+WHERE agent_id = \$1 AND ca_cert = \$2`).
		WithArgs("agentA", "PEMDATA").
		WillReturnRows(sqlmock.NewRows([]string{"id", "ca_key_encrypted"}).AddRow(7, "enc"))

	var id int
	var key string
	if err := NewOpenVPNSQL(db).FindOpenVPNCAByCertRow(context.Background(), "agentA", "PEMDATA").
		Scan(&id, &key); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 7 || key != "enc" {
		t.Fatalf("got id=%d key=%s", id, key)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet: %v", err)
	}
}

func TestRound7_OV_FindOpenVPNCAByNameRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`(?s)SELECT id FROM openvpn_certificate_authorities\s+WHERE agent_id = \$1 AND name = \$2`).
		WithArgs("agentA", "CA-1").
		WillReturnError(sql.ErrNoRows)

	var id int
	err := NewOpenVPNSQL(db).FindOpenVPNCAByNameRow(context.Background(), "agentA", "CA-1").Scan(&id)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected ErrNoRows, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet: %v", err)
	}
}

func TestRound7_OV_GetOpenVPNInterfaceCAIDRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`(?s)SELECT ca_id FROM openvpn_interfaces WHERE id = \$1`).
		WithArgs(3).
		WillReturnRows(sqlmock.NewRows([]string{"ca_id"}).AddRow(42))

	var caID int
	if err := NewOpenVPNSQL(db).GetOpenVPNInterfaceCAIDRow(context.Background(), 3).Scan(&caID); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if caID != 42 {
		t.Fatalf("got caID=%d", caID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet: %v", err)
	}
}

func TestRound7_OV_ListConnectedOverlayClientsWithRoutingRows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`(?s)FROM openvpn_clients c.*JOIN peer_routing_rules r ON r\.openvpn_client_id = c\.id`).
		WillReturnRows(sqlmock.NewRows([]string{
			"client_id", "common_name", "real_address", "virtual_address",
			"interface_name", "agent_id", "policy", "prov_iface", "prov_type",
			"routing_provider_peer_id", "exit_protocol",
		}).AddRow(1, "cn", "1.1.1.1:1", "10.8.0.2", "ovpn0", "agentA", "lowest_latency", 5, "wireguard", 9, "wireguard"))

	rows, err := NewOpenVPNSQL(db).ListConnectedOverlayClientsWithRoutingRows(context.Background())
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected a row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet: %v", err)
	}
}

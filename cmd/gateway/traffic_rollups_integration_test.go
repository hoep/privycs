//go:build integration

package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

// Raw counters go through the rollups into the answers of the analytics pages.
func TestTrafficRollups(t *testing.T) {
	g, db := newIntegrationGateway(t)
	exec := func(query string, args ...interface{}) {
		t.Helper()
		if _, err := db.Exec(query, args...); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
	}
	num := func(query string, args ...interface{}) (n int64) {
		t.Helper()
		if err := db.QueryRow(query, args...).Scan(&n); err != nil && err != sql.ErrNoRows {
			t.Fatalf("%s: %v", query, err)
		}
		return n
	}

	// 1000 bytes every 5 seconds, a counter that starts below 10 MB, one that
	// never moves and one that restarts.
	raw := `INSERT INTO network_metrics_timeseries (time, agent_id, interface_name, rx_bytes, tx_bytes, rx_packets, tx_packets, interface_status)
		SELECT date_trunc('minute', NOW()) - INTERVAL '15 minutes' + n * INTERVAL '5 seconds', 'tr-a', $1, %s, 0, 0, 0, 'up' FROM generate_series(0, 180) n`
	exec(fmt.Sprintf(raw, "50000000 + n * 1000"), "eth0")
	exec(fmt.Sprintf(raw, "n * 1000"), "eth1")
	exec(fmt.Sprintf(raw, "5000000"), "eth2")
	exec(fmt.Sprintf(raw, "CASE WHEN n < 160 THEN 50000000 + n * 1000 ELSE (n - 160) * 1000 END"), "wg9")
	for i := 0; i < 2; i++ {
		exec(`SELECT aggregate_network_to_1min()`)
	}
	perMinute := func(iface string) string {
		var s string
		if err := db.QueryRow(`SELECT string_agg(rx_bytes::text, ' ' ORDER BY time) FROM network_metrics_1min WHERE interface_name = $1`, iface).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	for iface, want := range map[string]string{
		"eth0": "12000 12000 12000 12000 12000",
		"eth1": "12000 12000 12000 12000 12000",
		"eth2": "0 0 0 0 0",
		"wg9":  "12000 12000 12000 12000 11000",
	} {
		if got := perMinute(iface); got != want {
			t.Errorf("%s: %q, want %q", iface, got, want)
		}
	}

	exec(`DELETE FROM network_metrics_1min`)
	exec(`INSERT INTO network_metrics_1min (time, agent_id, interface_name, rx_bytes, tx_bytes, rx_packets, tx_packets, interface_status)
		SELECT date_trunc('hour', NOW()) - n * INTERVAL '1 minute', 'tr-a', 'eth0', 100, 10, 1, 1, 'up' FROM generate_series(0, 120) n`)
	for i := 0; i < 2; i++ {
		exec(`SELECT aggregate_network_1min_to_5min()`)
	}
	if n := num(`SELECT COUNT(*) FROM network_metrics_5min WHERE rx_bytes <> 500 AND time < date_trunc('hour', NOW())`); n != 0 {
		t.Errorf("%d five minute rows do not hold the traffic of their five minutes", n)
	}

	// VPN clients: one sample a minute, 600 bytes more each time.
	exec(`INSERT INTO agent_configurations (agent_id, agent_hostname, status) VALUES ('tr-a','tr-a','online'), ('tr-b','tr-b','online')`)
	exec(`INSERT INTO openvpn_interfaces (agent_id, interface_name) VALUES ('tr-a', 'tun9')`)
	exec(`INSERT INTO openvpn_clients (interface_id, client_name, certificate_cn, certificate_revoked)
		SELECT id, 'Laptop', 'laptop-cn', FALSE FROM openvpn_interfaces WHERE interface_name = 'tun9'`)
	exec(`INSERT INTO ipsec_interfaces (agent_id, interface_name) VALUES ('tr-a', 'ips9')`)
	exec(`INSERT INTO ipsec_connections (interface_id, connection_name, remote_id)
		SELECT id, 'Phone', 'Phone@vpn.example' FROM ipsec_interfaces WHERE interface_name = 'ips9'`)
	exec(`INSERT INTO openvpn_traffic_timeseries (time, agent_id, interface_name, common_name, bytes_received, bytes_sent, is_connected)
		SELECT date_trunc('minute', NOW()) - n * INTERVAL '1 minute', 'tr-a', 'tun9', 'laptop-cn', 100000 - n * 600, 0, TRUE FROM generate_series(0, 12) n`)
	exec(`INSERT INTO ipsec_traffic_timeseries (time, agent_id, interface_name, connection_name, remote_id, virtual_ip, bytes_in, bytes_out, is_connected)
		SELECT date_trunc('minute', NOW()) - n * INTERVAL '1 minute', 'tr-a', 'ips9-bypass-O-x', 'x', 'O=x, CN=phone', '10.0.0.2', 100000 - n * 600, 0, n > 2
		FROM generate_series(0, 12) n`)
	for i := 0; i < 2; i++ {
		for _, protocol := range []string{"openvpn", "ipsec"} {
			exec(`SELECT aggregate_` + protocol + `_traffic_to_1min()`)
			exec(`SELECT aggregate_` + protocol + `_traffic_1min_to_5min()`)
		}
	}
	for _, protocol := range []string{"openvpn", "ipsec"} {
		if n := num(`SELECT SUM(rx_bytes)::bigint FROM ` + protocol + `_traffic_metrics_1min`); n != 5*600 {
			t.Errorf("%s: %d bytes in five minutes, want 3000", protocol, n)
		}
		if n := num(`SELECT COALESCE(MAX(rx_bytes), 0) FROM ` + protocol + `_traffic_metrics_5min`); n > 5*600 {
			t.Errorf("%s: a repeated run counts twice: %d", protocol, n)
		}
	}

	// The current rate comes from the raw samples: 600 bytes a minute each.
	g.dbManager.metricsReader = &DatabaseMetricsReader{connectionPool: g.dbManager.connectionPool}
	live, err := g.dbManager.metricsReader.GetVPNAggregatedMetrics(context.Background())
	if err != nil || live.BandwidthMbps < 0.000159 || live.BandwidthMbps > 0.000161 {
		t.Errorf("live rate %+v %v, want 20 bytes per second", live, err)
	}

	// The same key on two sites is two peers.
	for _, site := range []string{"tr-a", "tr-b"} {
		exec(`INSERT INTO wireguard_interfaces (agent_id, interface_name, interface_type, listen_port, public_key) VALUES ($1, 'wg9', 'server', 51999, 'pub')`, site)
		exec(`INSERT INTO wireguard_peers (interface_id, peer_name, public_key, allowed_ips)
			SELECT id, 'Tablet ' || agent_id, 'KEY', '10.0.0.9/32' FROM wireguard_interfaces WHERE agent_id = $1 AND interface_name = 'wg9'`, site)
		exec(`INSERT INTO peer_traffic_metrics_1min (time, agent_id, interface_name, peer_public_key, rx_bytes, tx_bytes, is_connected, last_handshake)
			SELECT date_trunc('minute', NOW()) - n * INTERVAL '1 minute', $1, 'wg9', 'KEY', 1000, 0, n < 2, NOW() FROM generate_series(1, 4) n`, site)
	}
	get := func(handler http.HandlerFunc, query string, out interface{}) {
		t.Helper()
		rec := httptest.NewRecorder()
		handler(rec, httptest.NewRequest(http.MethodGet, "/?"+query, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", query, rec.Code, rec.Body)
		}
		if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
			t.Fatal(err)
		}
	}
	var all PeerMetricsResponse
	get(g.HandleGetPeerAnalytics, "agent_id=tr-a", &all)
	ids := map[string]int{}
	for _, p := range all.Peers {
		ids[p.PeerName] = p.ID
	}
	if len(ids) != 3 || ids["Laptop"] >= 0 || ids["Phone"] >= 0 || all.Metrics.TotalRxBytes != 4000+3000+3000 {
		t.Errorf("peers %+v, metrics %+v", all.Peers, all.Metrics)
	}
	for name, want := range map[string]struct {
		bytes     int64
		stability float64
	}{"Laptop": {3000, 100}, "Phone": {3000, 80}, "Tablet tr-a": {4000, 25}} {
		var one PeerMetricsResponse
		get(g.HandleGetPeerAnalytics, fmt.Sprintf("peer_id=%d", ids[name]), &one)
		if one.Metrics.TotalRxBytes != want.bytes || one.Metrics.ConnectionStability != want.stability {
			t.Errorf("%s: %+v", name, one.Metrics)
		}
		if len(one.Peers) != 1 || len(one.ConnectionHistory) == 0 || one.ConnectionHistory[0].PeerName != name {
			t.Errorf("%s: peers %+v history %+v", name, one.Peers, one.ConnectionHistory)
		}
	}

	period := "agent_id=tr-a&from=" + time.Now().UTC().Add(-time.Hour).Format(time.RFC3339) + "&to=" + time.Now().UTC().Format(time.RFC3339)
	var peers []struct {
		Protocol string `json:"protocol"`
		Name     string `json:"peer_name"`
		Bytes    int64  `json:"total_traffic_bytes"`
	}
	get(g.handleGetVPNPeers, period, &peers)
	if got := fmt.Sprint(peers); len(peers) != 3 || peers[0].Name != "Tablet tr-a" || peers[0].Bytes != 4000 {
		t.Errorf("VPN peers %s", got)
	}
	var vpn struct {
		Total int64 `json:"total_vpn_traffic_bytes"`
	}
	get(g.handleGetVPNMetrics, period, &vpn)
	if vpn.Total != 10000 {
		t.Errorf("VPN total %d", vpn.Total)
	}
	exec(`INSERT INTO network_metrics_1min (time, agent_id, interface_name, rx_bytes, tx_bytes, rx_packets, tx_packets, interface_status)
		VALUES (date_trunc('minute', NOW()) - INTERVAL '30 seconds', 'tr-b', 'eth0', 700, 70, 7, 7, 'up'),
			(date_trunc('minute', NOW()) - INTERVAL '30 seconds', 'tr-b', 'wg9', 900, 90, 9, 9, 'up')`)
	var network struct {
		Total      int64 `json:"total_traffic_bytes"`
		Interfaces int   `json:"active_interfaces"`
	}
	get(g.handleGetNetworkMetrics, "agent_id=tr-b"+period[len("agent_id=tr-a"):], &network)
	if network.Total != 770 || network.Interfaces != 2 {
		t.Errorf("network %+v, want the traffic of the physical interface only", network)
	}

	// History: the sum of all sites, whose samples are not at the same moment.
	exec(`INSERT INTO wireguard_metrics_timeseries (time, agent_id, interface_name, rx_bytes, tx_bytes, rx_rate_bytes_per_sec, tx_rate_bytes_per_sec)
		SELECT date_bin('15 seconds', NOW(), 'epoch'::timestamptz) - INTERVAL '30 seconds' + n * INTERVAL '5 seconds', a, 'wg9', 0, 0, 1048576, 0
		FROM generate_series(0, 2) n, (VALUES ('tr-a'), ('tr-b')) sites(a)`)
	history := NewAgentMetricsAPIHandler(g)
	for query, want := range map[string]float64{"": 2, "agent_id=tr-a": 1} {
		var got VPNMetricsHistoryResponse
		get(history.handleVPNMetricsHistory, query, &got)
		if len(got.Data) != 1 || got.Data[0].VPNThroughputMBPerSec != want {
			t.Errorf("history %q: %+v", query, got.Data)
		}
	}
	var summary AgentSummaryResponse
	exec(`UPDATE openvpn_interfaces SET status = 'inactive'`)
	exec(`UPDATE wireguard_interfaces SET status = 'active'`)
	exec(`UPDATE ipsec_interfaces SET status = 'active'`)
	get(history.HandleAgentSummary, "", &summary)
	if summary.VPNEndpoints != 4 || summary.RunningEndpoints != 3 {
		t.Errorf("%d of %d interfaces running, want 3 of 4", summary.RunningEndpoints, summary.VPNEndpoints)
	}

	for _, dir := range []string{"down", "up"} {
		text, err := os.ReadFile("../../migrations/20261224180000_traffic_rollups." + dir + ".sql")
		if err != nil {
			t.Fatal(err)
		}
		exec(string(text))
	}
}

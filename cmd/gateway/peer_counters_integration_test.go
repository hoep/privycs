//go:build integration

package main

import (
	"testing"
	"time"
)

// The measured counters have to reach the peer itself: the client lists read
// them there, and the site sends its config only when a file changes.
func TestPeerCountersReachThePeer_Integration(t *testing.T) {
	g, db := newIntegrationGateway(t)
	for _, q := range []string{
		`INSERT INTO wireguard_interfaces (id, agent_id, interface_name, interface_type, listen_port, public_key, address)
		 VALUES (810,'site-c','wg-a','server',51810,'srv-a','10.81.0.1/24'), (811,'site-c','wg-b','server',51811,'srv-b','10.82.0.1/24')`,
		`INSERT INTO wireguard_peers (id, interface_id, public_key, peer_name, allowed_ips) VALUES
		 (820,810,'shared','one','10.81.0.2/32'), (821,811,'shared','two','10.82.0.2/32')`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	dmw := NewDatabaseMetricsWriter(g.dbManager.connectionPool)
	at := func(id int) (rx, tx int64, moved bool) {
		t.Helper()
		if err := db.QueryRow(`SELECT COALESCE(rx_bytes,0), COALESCE(tx_bytes,0), last_byte_delta_at IS NOT NULL FROM wireguard_peers WHERE id=$1`, id).Scan(&rx, &tx, &moved); err != nil {
			t.Fatal(err)
		}
		return
	}
	store := func(agent string, items ...PeerTrafficData) {
		t.Helper()
		for i := range items {
			items[i].Timestamp = time.Now()
		}
		if err := dmw.storePeerCounters(agent, items); err != nil {
			t.Fatal(err)
		}
	}

	// two measurements of one peer in a flush: the later one counts
	store("site-c",
		PeerTrafficData{InterfaceName: "wg-a", PeerPublicKey: "shared", RxBytes: 100, TxBytes: 200},
		PeerTrafficData{InterfaceName: "wg-a", PeerPublicKey: "shared", RxBytes: 150, TxBytes: 250},
		PeerTrafficData{InterfaceName: "gone", PeerPublicKey: "shared", RxBytes: 9, TxBytes: 9})
	if rx, tx, moved := at(820); rx != 150 || tx != 250 || !moved {
		t.Errorf("wg-a: %d/%d moved=%v", rx, tx, moved)
	}
	// the same key on another interface, or another site, is another peer
	store("site-x", PeerTrafficData{InterfaceName: "wg-b", PeerPublicKey: "shared", RxBytes: 7, TxBytes: 7})
	if rx, tx, _ := at(821); rx != 0 || tx != 0 {
		t.Errorf("wg-b got foreign counters: %d/%d", rx, tx)
	}
	// counters restart with the interface
	store("site-c", PeerTrafficData{InterfaceName: "wg-a", PeerPublicKey: "shared", RxBytes: 5, TxBytes: 6})
	if rx, tx, _ := at(820); rx != 5 || tx != 6 {
		t.Errorf("after restart: %d/%d", rx, tx)
	}
}

// A provider exit is measured on its own interface, which is named like the exit,
// and stored as a peer of the provider interface.
func TestExitCountersReachTheExit_Integration(t *testing.T) {
	g, db := newIntegrationGateway(t)
	for _, q := range []string{
		`INSERT INTO wireguard_interfaces (id, agent_id, interface_name, interface_type, interface_role, listen_port, public_key, address) VALUES
		 (910,'site-e','wgProv','overlay_providers','overlay_providers',0,'prov-e','10.91.0.1/24'),
		 (911,'site-f','wgProv2','overlay_providers','overlay_providers',0,'prov-f','10.92.0.1/24'),
		 (912,'site-e','wgSrv','server','server',51912,'srv-e','10.93.0.1/24')`,
		`INSERT INTO wireguard_peers (id, interface_id, public_key, peer_name, allowed_ips) VALUES
		 (920,910,'same-server','EXIT-1','0.0.0.0/0'), (921,911,'same-server','EXIT-1','0.0.0.0/0'),
		 (922,910,'other-server','EXIT-2','0.0.0.0/0'), (923,912,'same-server','EXIT-1','10.93.0.2/32')`,
		`INSERT INTO openvpn_interfaces (id, agent_id, interface_name, interface_role) VALUES (930,'site-e','ovnProv','overlay_providers')`,
		`INSERT INTO openvpn_overlay_providers (id, agent_id, name, ca_certificate) VALUES (940,'site-e','prov','ca')`,
		`INSERT INTO openvpn_overlay_exits (provider_id, interface_id, exit_name, server_hostname, port, health_status, bytes_received, bytes_sent)
		 VALUES (940,930,'OVN-1','vpn.example.net',1194,'healthy',11,12)`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	dmw := NewDatabaseMetricsWriter(g.dbManager.connectionPool)
	if err := dmw.storePeerCounters("site-e", []PeerTrafficData{
		{InterfaceName: "EXIT-1", PeerPublicKey: "same-server", RxBytes: 100, TxBytes: 200, Timestamp: time.Now()},
	}); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[int]int64{920: 100, 921: 0, 922: 0, 923: 0} {
		var rx int64
		if err := db.QueryRow(`SELECT COALESCE(rx_bytes,0) FROM wireguard_peers WHERE id=$1`, id).Scan(&rx); err != nil {
			t.Fatal(err)
		}
		if rx != want {
			t.Errorf("peer %d: rx %d, want %d", id, rx, want)
		}
	}

	exits, err := NewUnifiedVPNRepository(db).GetOpenVPNInterfaceExits(t.Context(), 930)
	if err != nil {
		t.Fatal(err)
	}
	if len(exits) != 1 || exits[0].ConnectionName != "OVN-1" || !exits[0].IsConnected || exits[0].TransferRX != 11 || exits[0].TransferTX != 12 {
		t.Errorf("OpenVPN exits: %+v", exits)
	}
}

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

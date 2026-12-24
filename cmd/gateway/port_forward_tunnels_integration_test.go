//go:build integration

package main

import (
	"context"
	"encoding/json"
	"testing"
)

func TestPortForwardTunnels_Integration(t *testing.T) {
	g, db := newIntegrationGateway(t)
	g.connectionPool = g.dbManager.connectionPool
	exec := func(q string, args ...interface{}) {
		t.Helper()
		if _, err := db.Exec(q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	for _, site := range []string{"pub", "tgt", "third"} {
		exec(`INSERT INTO agent_configurations (agent_id, agent_hostname) VALUES ($1, $1)`, site)
	}
	iface := func(id int, agent, name, address string) {
		exec(`INSERT INTO wireguard_interfaces (id, agent_id, interface_name, interface_type, public_key, address)
			VALUES ($1, $2, $3, 'server', $3, $4)`, id, agent, name, address)
	}
	iface(8101, "pub", "wg_pub", "10.99.0.1/31, fd99::1/127")
	iface(8102, "tgt", "wg_tgt", "fd99::2/127, 10.99.0.0/31")
	iface(8103, "pub", "wg_old", "10.98.0.1/31")
	iface(8104, "tgt", "wg_old2", "10.98.0.0/31")
	iface(8105, "third", "wg_third", "10.97.0.0/31")
	iface(8106, "tgt", "wg_tgt3", "10.97.0.1/31")
	link := func(a string, aID int, aLAN, b string, bID int, bLAN, status string) {
		exec(`INSERT INTO site_to_site_links (link_name, site_a_agent_id, site_a_interface_id, site_a_subnet, site_a_lan_networks,
			site_b_agent_id, site_b_interface_id, site_b_subnet, site_b_lan_networks, status)
			VALUES ('l', $1, $2, '', $3, $4, $5, '', $6, $7)`, a, aID, aLAN, b, bID, bLAN, status)
	}
	// The publishing site is side B of the link in use; the other one is gone.
	link("tgt", 8102, "192.168.50.0/24, 2001:db8:50::/64", "pub", 8101, "192.168.40.0/24", "connected")
	link("pub", 8103, "", "tgt", 8104, "192.168.50.0/24", "deleted")
	link("third", 8105, "192.168.0.0/16", "tgt", 8106, "", "connected")

	forward := func(id int, agent, ip string, ip6 interface{}, preserve, enabled bool) {
		exec(`INSERT INTO agent_port_forwards (id, agent_id, protocol, listen_port, dest_ip, dest_ipv6, dest_port, wg_interface, preserve_source, enabled)
			VALUES ($1, $2, 'tcp', $1, $3, $4, 443, 'wg_pub', $5, $6)`, id, agent, ip, ip6, preserve, enabled)
	}
	forward(9001, "pub", "192.168.50.10", "2001:db8:50::10", true, true)
	forward(9002, "pub", "192.168.50.10", nil, false, true) // hides the visitor
	forward(9003, "pub", "192.168.50.10", nil, true, false) // off
	forward(9004, "pub", "10.99.0.0", nil, true, true)      // the site itself
	forward(9005, "pub", "172.16.0.1", nil, true, true)     // somewhere else

	repo, err := NewAgentPortForwardsRepository(g.connectionPool)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	links, err := portForwardLinks(ctx, db, "pub")
	if err != nil || len(links) != 1 {
		t.Fatalf("%d links, %v", len(links), err)
	}
	want := portForwardTunnel{ID: 8101, Interface: "wg_pub", Local: "10.99.0.1", Remote: "10.99.0.0"}
	if links[0].near != want || links[0].Remote != "tgt" {
		t.Errorf("own end: %+v", links[0])
	}
	targetLinks, err := portForwardLinks(ctx, db, "tgt")
	if err != nil || len(targetLinks) != 2 {
		t.Fatalf("%d links of the target site, %v", len(targetLinks), err)
	}
	returns, err := portForwardReturns(ctx, db, repo, "tgt", targetLinks)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := json.Marshal(returns)
	tunnel := `"tunnel":{"id":8102,"interface":"wg_tgt","local":"10.99.0.0","remote":"10.99.0.1"}`
	if string(got) != `[{"id":9001,"protocol":"tcp","dest_ip":"192.168.50.10","dest_port":443,`+tunnel+`},`+
		`{"id":9001,"protocol":"tcp","dest_ip":"2001:db8:50::10","dest_port":443,`+tunnel+`},`+
		`{"id":9004,"protocol":"tcp","dest_ip":"10.99.0.0","dest_port":443,`+tunnel+`}]` {
		t.Errorf("got %s", got)
	}
	if returns, err := portForwardReturns(ctx, db, repo, "pub", links); err != nil || len(returns) != 0 {
		t.Errorf("the publishing site has nothing to return: %v %v", returns, err)
	}
}

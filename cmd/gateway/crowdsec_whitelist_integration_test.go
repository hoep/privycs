//go:build integration

package main

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

// The whitelist follows the endpoints of the site-to-site peers, IPv6 and
// names included, and an import stores entries without touching the site.
func TestCrowdSecWhitelist(t *testing.T) {
	g, db := newIntegrationGateway(t)
	ctx := context.Background()
	exec := func(query string, args ...interface{}) {
		t.Helper()
		if _, err := db.Exec(query, args...); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
	}
	list := func(agentID string) string {
		t.Helper()
		var out string
		if err := db.QueryRow(`SELECT COALESCE(string_agg(host(ip_address), ' ' ORDER BY host(ip_address)), '')
			FROM crowdsec_whitelist WHERE agent_id = $1`, agentID).Scan(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}

	exec(`INSERT INTO agent_configurations (agent_id, agent_hostname, status) VALUES ('wl-a','wl-a','offline'), ('wl-b','wl-b','offline')`)
	var ifA, ifB int
	for agentID, id := range map[string]*int{"wl-a": &ifA, "wl-b": &ifB} {
		if err := db.QueryRow(`INSERT INTO wireguard_interfaces (public_key, agent_id, interface_name, interface_type)
			VALUES ($1, $2, $3, 'site-to-site') RETURNING id`, "pub-"+agentID, agentID, "wg_"+strings.ReplaceAll(agentID, "-", "_")).Scan(id); err != nil {
			t.Fatalf("interface: %v", err)
		}
	}
	exec(`INSERT INTO site_to_site_links (link_name, site_a_agent_id, site_b_agent_id, site_a_subnet, site_b_subnet, site_a_interface_id, site_b_interface_id)
		VALUES ('wl-link', 'wl-a', 'wl-b', '10.61.0.0/24', '10.62.0.0/24', $1, $2)`, ifA, ifB)
	exec(`INSERT INTO wireguard_peers (interface_id, public_key, allowed_ips, endpoint) VALUES
		($1, 'k1', '10.62.0.0/24', '[2001:db8::7]:51820'), ($1, 'k2', '10.63.0.0/24', '192.0.2.7:51820'),
		($2, 'k3', '10.61.0.0/24', 'no-such-host.invalid:51820')`, ifA, ifB)
	// Left over from a deleted link; wl-b has a peer whose name does not resolve,
	// so nothing may be removed there.
	exec(`INSERT INTO crowdsec_whitelist (agent_id, ip_address, cidr_notation, whitelist_type, reason, created_by)
		SELECT a, '192.0.2.99/32', '192.0.2.99/32', 'cidr', 'site-to-site peer endpoint (auto-reconcile)', 'system'
		FROM unnest(ARRAY['wl-a','wl-b']) a`)

	for i := 0; i < 2; i++ {
		g.reconcileS2SWhitelists(ctx)
		if got := list("wl-a"); got != "192.0.2.7 2001:db8::7" {
			t.Errorf("round %d: wl-a whitelists %q", i, got)
		}
		if got := list("wl-b"); got != "192.0.2.99" {
			t.Errorf("round %d: wl-b whitelists %q", i, got)
		}
	}

	add := func(entry map[string]interface{}) (int, map[string]interface{}) {
		return banRequest(t, g.handleAddWhitelistEntry, "wl-a", entry)
	}
	if code, body := add(map[string]interface{}{"cidr_notation": "198.51.100.0/24", "reason": "office", "defer_sync": true}); code != http.StatusOK || body["applied"] != false {
		t.Errorf("deferred entry: %d %v", code, body)
	}
	// The site is offline: without defer_sync the caller must learn it.
	if code, body := add(map[string]interface{}{"cidr_notation": "198.51.101.0/24"}); code != http.StatusBadGateway || body["stored"] != true {
		t.Errorf("entry for an offline site: %d %v", code, body)
	}

	// Saving an entry again without a reason keeps the one that is there.
	add(map[string]interface{}{"cidr_notation": "198.51.100.0/24", "defer_sync": true})
	var count int
	var reason string
	if err := db.QueryRow(`SELECT count(*), max(reason) FROM crowdsec_whitelist WHERE agent_id = 'wl-a' AND cidr_notation = '198.51.100.0/24'`).Scan(&count, &reason); err != nil || count != 1 || reason != "office" {
		t.Errorf("entry saved twice: %d %q %v", count, reason, err)
	}
}

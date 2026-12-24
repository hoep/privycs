//go:build integration

package main

// Domain routing rules against the real schema: what is accepted, what the site
// gets, and that a removed domain takes its addresses with it.

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/mux"
)

func TestDomainRouting_Integration(t *testing.T) {
	g, db := newIntegrationGateway(t)
	g.connectionPool = g.dbManager.connectionPool
	g.agents = map[string]*AgentConnection{}
	ca, caKey := testOpenVPNCA(t)
	site := connectOVPNTestSite(t, g, "site-1", ca, caKey)
	for _, q := range []string{
		`INSERT INTO agent_configurations (agent_id, agent_hostname) VALUES ('site-1','site-1'),('site-2','site-2')`,
		`INSERT INTO wireguard_interfaces (id, agent_id, interface_name, interface_type, interface_role, address, public_key) VALUES
			(701,'site-1','wgExits1','client','overlay_providers','10.71.0.1/24','K-S2'),
			(702,'site-2','wgExits2','client','overlay_providers','10.72.0.1/24','K-S3')`,
		`INSERT INTO wireguard_peers (id, interface_id, peer_name, public_key, peer_type, is_connected, health_status, wg_interface_ip, allowed_ips) VALUES
			(7101,701,'EXIT-1','K-E1','vpn_exit',true,'healthy','10.71.0.2/32','10.71.0.2/32'),
			(7201,702,'EXIT-2','K-E2','vpn_exit',true,'healthy','10.72.0.2/32','10.72.0.2/32')`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}

	call := func(h http.HandlerFunc, vars map[string]string, body string, want int) map[string]interface{} {
		t.Helper()
		w := httptest.NewRecorder()
		h(w, mux.SetURLVars(httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(body)), vars))
		if w.Code != want {
			t.Fatalf("%s: %d, want %d: %s", body, w.Code, want, w.Body)
		}
		out := map[string]interface{}{}
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return out
	}
	onSite1 := map[string]string{"agentId": "site-1"}
	id := func(n int) map[string]string { return map[string]string{"id": strconv.Itoa(n)} }
	groupID := func(answer map[string]interface{}) int {
		t.Helper()
		group, _ := answer["group"].(map[string]interface{})
		n, _ := group["id"].(float64)
		if n == 0 {
			t.Fatalf("no group in %v", answer)
		}
		return int(n)
	}
	// sent waits for the next sync and returns its groups.
	seen := 0
	sent := func() []interface{} {
		t.Helper()
		for i := 0; i < 100; i++ {
			site.mu.Lock()
			var syncs []map[string]interface{}
			for _, c := range site.commands {
				if c.name == "domain_routing_sync" {
					syncs = append(syncs, c.args)
				}
			}
			site.mu.Unlock()
			if len(syncs) > seen {
				seen = len(syncs)
				if r, _ := syncs[seen-1]["revision"].(float64); r == 0 {
					t.Error("sync without a revision")
				}
				groups, _ := syncs[seen-1]["groups"].([]interface{})
				return groups
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatal("the site got nothing")
		return nil
	}
	learned := func(group int) string {
		t.Helper()
		var ips string
		if err := db.QueryRow(`SELECT COALESCE(jsonb_agg(ip ORDER BY ip),'[]')::text FROM domain_routing_learned_ips WHERE group_id=$1`, group).Scan(&ips); err != nil {
			t.Fatal(err)
		}
		return ips
	}

	// Only an exit of the site itself.
	call(g.HandleCreateDomainRoutingGroup, onSite1, `{"group_name":"Films","exit_protocol":"wireguard","exit_id":7201}`, 400)
	call(g.HandleCreateDomainRoutingGroup, onSite1, `{"group_name":"Films","exit_protocol":"openvpn","exit_id":7101}`, 400)
	films := groupID(call(g.HandleCreateDomainRoutingGroup, onSite1, `{"group_name":"Films","description":"d","exit_protocol":"wireguard","exit_id":7101}`, 200))
	sent()
	call(g.HandleCreateDomainRoutingGroup, onSite1, `{"group_name":"Films","exit_protocol":"default"}`, 409)
	other := groupID(call(g.HandleCreateDomainRoutingGroup, onSite1, `{"group_name":"Other","exit_protocol":"default"}`, 200))
	sent()
	call(g.HandleUpdateDomainRoutingGroup, id(other), `{"group_name":"Films"}`, 409)
	call(g.HandleUpdateDomainRoutingGroup, id(other), `{"exit_protocol":"wireguard","exit_id":7201}`, 400)

	// Domains and networks tell themselves apart.
	call(g.HandleAddDomainRoutingRule, id(films), `{"domain_pattern":"https://a.example/x"}`, 400)
	call(g.HandleAddDomainRoutingRule, id(films), `{"domain_pattern":"A.example"}`, 200)
	sent()
	call(g.HandleAddDomainRoutingRule, id(films), `{"domain_pattern":"a.example"}`, 409)
	call(g.HandleAddDomainRoutingRule, id(films), `{"domain_pattern":"b.example"}`, 200)
	sent()
	call(g.HandleAddDomainRoutingRule, id(films), `{"domain_pattern":"192.0.2.9","rule_type":"domain"}`, 200)
	groups := sent()
	if len(groups) != 1 {
		t.Fatalf("rules without domains must not be sent: %v", groups)
	}
	first := groups[0].(map[string]interface{})
	if d, _ := json.Marshal(first["domains"]); string(d) != `["a.example","b.example"]` {
		t.Errorf("domains %s", d)
	}
	if c, _ := json.Marshal(first["cidrs"]); string(c) != `["192.0.2.9/32"]` {
		t.Errorf("networks %s", c)
	}
	key, _ := first["rules_key"].(string)

	// Learned addresses count for the domains they were learned with only.
	report := func(rulesKey string, ips ...interface{}) {
		n := strconv.Itoa(films)
		g.handleDomainRoutingLearnedIPs(g.agents["site-1"], GatewayMessage{Data: map[string]interface{}{
			"groups": map[string]interface{}{n: ips}, "rules_keys": map[string]interface{}{n: rulesKey}}})
	}
	report(key, "198.51.100.1", "198.51.100.2")
	if !strings.Contains(learned(films), "198.51.100.1") {
		t.Fatalf("not stored: %s", learned(films))
	}

	// A copy takes them over, as long as it has all the domains.
	copied := groupID(call(g.HandleCopyDomainRoutingGroupToAgent, id(films), `{"target_agent_id":"site-2","exit_protocol":"wireguard","exit_id":7201,"keep_synced":true}`, 200))
	call(g.HandleCopyDomainRoutingGroupToAgent, id(films), `{"target_agent_id":"site-2","exit_protocol":"wireguard","exit_id":7101}`, 400)
	call(g.HandleSyncLearnedDomainRouting, id(copied), ``, 200)
	if !strings.Contains(learned(copied), "198.51.100.2") {
		t.Fatalf("copy has %s", learned(copied))
	}
	// Both forget an address together, a month after it was last in use.
	age := func(ip, age string) {
		t.Helper()
		if _, err := db.Exec(`UPDATE domain_routing_learned_ips SET last_seen = NOW() - $2::interval WHERE ip = $1`, ip, age); err != nil {
			t.Fatal(err)
		}
	}
	age("198.51.100.1", "29 days")
	age("198.51.100.2", "32 days")
	NewLearnedRulesSyncWorker(g).runOnce()
	if a, b := learned(films), learned(copied); a != `["198.51.100.1"]` || b != a {
		t.Errorf("expired addresses: %s, copy %s", a, b)
	}
	report(key, "198.51.100.1", "198.51.100.2") // in use again
	NewLearnedRulesSyncWorker(g).runOnce()
	var recent int
	if err := db.QueryRow(`SELECT count(*) FROM domain_routing_learned_ips WHERE last_seen > NOW() - INTERVAL '1 minute'`).Scan(&recent); err != nil || recent != 4 {
		t.Errorf("%d addresses count as seen just now, want 2 in each group (%v)", recent, err)
	}
	ruleID := func(group int, pattern string) int {
		t.Helper()
		var n int
		if err := db.QueryRow(`SELECT min(id) FROM domain_routing_rules WHERE group_id=$1 AND domain_pattern=$2`, group, pattern).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if answer := call(g.HandleRemoveDomainRoutingRule, id(ruleID(copied, "b.example")), ``, 200); answer["site_offline"] != true {
		t.Errorf("the site is offline, the answer does not say so: %v", answer)
	}
	if learned(copied) != "[]" {
		t.Errorf("addresses of the removed domain stay: %s", learned(copied))
	}
	call(g.HandleSyncLearnedDomainRouting, id(copied), ``, 409)
	NewLearnedRulesSyncWorker(g).runOnce()
	if learned(copied) != "[]" {
		t.Errorf("addresses of the removed domain came back: %s", learned(copied))
	}

	// Removing a network keeps the addresses, removing a domain does not, even
	// if the site reports them once more. A double of it goes too.
	call(g.HandleRemoveDomainRoutingRule, id(ruleID(films, "192.0.2.9/32")), ``, 200)
	sent()
	if learned(films) == "[]" {
		t.Error("addresses lost with a network")
	}
	if _, err := db.Exec(`INSERT INTO domain_routing_rules (group_id, domain_pattern, rule_type) VALUES ($1,'a.example','domain')`, films); err != nil {
		t.Fatal(err)
	}
	call(g.HandleRemoveDomainRoutingRule, id(ruleID(films, "a.example")), ``, 200)
	groups = sent()
	report(key, "198.51.100.1")
	if learned(films) != "[]" {
		t.Errorf("late report stored: %s", learned(films))
	}
	if d, _ := json.Marshal(groups[0].(map[string]interface{})["domains"]); string(d) != `["b.example"]` {
		t.Errorf("domains %s", d)
	}
	report("", "198.51.100.3") // a site with an older version
	if learned(films) != `["198.51.100.3"]` {
		t.Errorf("got %s", learned(films))
	}

	// What the site made of it.
	list := func() map[string]interface{} {
		t.Helper()
		for _, raw := range call(g.HandleListAllDomainRoutingGroups, nil, ``, 200)["groups"].([]interface{}) {
			if group := raw.(map[string]interface{}); int(group["id"].(float64)) == films {
				return group
			}
		}
		t.Fatal("rule not listed")
		return nil
	}
	if list()["apply_state"] != nil {
		t.Error("state before the site answered")
	}
	g.handleDomainRoutingAck(g.agents["site-1"], GatewayMessage{Data: map[string]interface{}{"success": false, "error": "x",
		"results": []interface{}{map[string]interface{}{"group_id": float64(films), "success": false, "error": "no device"}}}})
	if state, _ := list()["apply_state"].(map[string]interface{}); state["success"] != false || state["error"] != "no device" {
		t.Errorf("state %v", state)
	}

	// The same template twice under different names, with its own switches.
	var template int
	if err := db.QueryRow(`INSERT INTO domain_service_templates (name, display_name, description, icon, category) VALUES ('t','T','td','globe','custom') RETURNING id`).Scan(&template); err != nil {
		t.Fatal(err)
	}
	call(g.HandleAddDomainServiceTemplateDomain, id(template), `{"domain_pattern":"192.0.2.0/24"}`, 200)
	call(g.HandleAddDomainServiceTemplateDomain, id(template), `{"domain_pattern":"c.example"}`, 200)
	call(g.HandleAddDomainServiceTemplateDomain, id(template), `{"domain_pattern":"nonsense"}`, 400)
	tpl := `"template_id":` + strconv.Itoa(template)
	call(g.HandleCreateDomainRoutingFromPreset, onSite1, `{`+tpl+`,"exit_protocol":"wireguard","exit_id":7201}`, 400)
	call(g.HandleCreateDomainRoutingFromPreset, onSite1, `{`+tpl+`,"exit_protocol":"wireguard","exit_id":7101}`, 200)
	call(g.HandleCreateDomainRoutingFromPreset, onSite1, `{`+tpl+`,"exit_protocol":"default"}`, 409)
	call(g.HandleCreateDomainRoutingFromPreset, onSite1, `{"template_id":999999,"exit_protocol":"default"}`, 404)
	second, _ := call(g.HandleCreateDomainRoutingFromPreset, onSite1,
		`{`+tpl+`,"exit_protocol":"default","group_name":"T2","description":"mine","dns_intercept_enabled":false,"conntrack_discovery_enabled":true}`, 200)["group"].(map[string]interface{})
	if second["group_name"] != "T2" || second["description"] != "mine" || second["dns_intercept_enabled"] != false ||
		second["auto_resolve_enabled"] != true || second["conntrack_discovery_enabled"] != true {
		t.Errorf("got %v", second)
	}
	if rules, _ := second["rules"].([]interface{}); len(rules) != 2 || rules[0].(map[string]interface{})["rule_type"] != "ip_range" {
		t.Errorf("rules %v", second["rules"])
	}

	call(g.HandleForceSyncDomainRouting, id(films), ``, 200)
	call(g.HandleForceSyncDomainRouting, id(copied), ``, 409)
}

//go:build integration

package main

// Networks, templates, groups and assignments against the real schema: what a
// site gets, what it reports, and that nothing in use can disappear.

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/mux"
)

func TestAssignedRoutes_Integration(t *testing.T) {
	g, db := newIntegrationGateway(t)
	g.connectionPool = g.dbManager.connectionPool
	g.commandTracker = NewCommandTracker(db)
	g.agents = map[string]*AgentConnection{}
	ca, caKey := testOpenVPNCA(t)
	site := connectOVPNTestSite(t, g, "site-r", ca, caKey)
	repo := &RoutingRepository{connectionPool: g.connectionPool}
	ctx := context.Background()

	exec := func(q string, args ...interface{}) {
		t.Helper()
		if _, err := db.Exec(q, args...); err != nil {
			t.Fatal(err)
		}
	}
	router := mux.NewRouter()
	RegisterRoutingAPIRoutes(router, repo, g, func(h http.HandlerFunc) http.HandlerFunc { return h })
	call := func(method, path, body string, want int) map[string]interface{} {
		t.Helper()
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(method, "/api/v1/routing"+path, bytes.NewBufferString(body)))
		if w.Code != want {
			t.Fatalf("%s %s: %d, want %d: %s", method, path, w.Code, want, w.Body)
		}
		out := map[string]interface{}{}
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return out
	}
	created := func(path, body string) string {
		t.Helper()
		data, _ := call("POST", path, body, http.StatusCreated)["data"].(map[string]interface{})
		id, _ := data["id"].(string)
		if id == "" {
			t.Fatalf("POST %s: no id", path)
		}
		return id
	}
	routesOf := func(agentID string) string {
		t.Helper()
		routes, err := repo.GetAssignedRoutesForAgent(ctx, agentID)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, r := range routes {
			out = append(out, r.AgentID+">"+r.DestinationCIDR)
		}
		return strings.Join(out, " ")
	}
	message := func(m map[string]interface{}) string { s, _ := m["message"].(string); return s }

	exec(`INSERT INTO agent_configurations (agent_id, agent_hostname) VALUES ('site-r','site-r'),('site-q','site-q')`)

	netA := created("/networks", `{"network_name":"Net A","network_cidr":"10.71.0.0/24","network_type":"office","is_active":true}`)
	netB := created("/networks", `{"network_name":"Net B","network_cidr":"10.72.0.0/24","network_type":"office","is_active":true}`)
	call("POST", "/networks", `{"network_name":"Net A","network_cidr":"10.79.0.0/24","network_type":"office","is_active":true}`, http.StatusConflict)
	call("POST", "/networks", `{"network_name":"Net X","network_cidr":"10.79.0.9/24","network_type":"office"}`, http.StatusBadRequest)
	call("POST", "/networks", `{"network_name":"Net X","network_cidr":"10.79.0.0/33","network_type":"office"}`, http.StatusBadRequest)

	tpl := created("/templates", `{"template_name":"Branch","gateway":"10.80.0.2","metric":100,"is_active":true,"network_ids":["`+netA+`","`+netB+`"]}`)
	group := created("/groups", `{"group_name":"Sites","is_active":true}`)
	call("POST", "/groups/"+group+"/members", `{"agent_id":"site-r"}`, http.StatusOK)
	call("POST", "/groups/"+group+"/members", `{"agent_id":"site-q"}`, http.StatusOK)
	assignment := created("/assignments", `{"route_template_id":"`+tpl+`","target_type":"agent_group","agent_group_id":"`+group+`","enabled":true}`)

	if got := routesOf("site-r"); got != "site-r>10.71.0.0/24 site-r>10.72.0.0/24" {
		t.Errorf("site-r gets %q", got)
	}
	if got := strings.Fields(routesOf("")); len(got) != 4 {
		t.Errorf("all sites: %v", got)
	}

	// In use: nothing of it can be deleted, and the answer says by what.
	if got := message(call("DELETE", "/networks/"+netA, "", http.StatusConflict)); !strings.Contains(got, "Branch") {
		t.Errorf("network in use: %q", got)
	}
	call("PUT", "/networks/"+netA, `{"is_active":false}`, http.StatusConflict)
	call("DELETE", "/templates/"+tpl, "", http.StatusConflict)

	// A change of one field leaves the others alone.
	call("PUT", "/templates/"+tpl, `{"metric":150}`, http.StatusOK)
	if routes, _ := repo.GetAssignedRoutesForAgent(ctx, "site-r"); len(routes) != 2 || routes[0].Metric != 150 || derefString(routes[0].Gateway) == "" {
		t.Errorf("after a change of the metric: %+v", routes)
	}

	t.Run("site reports, peer accepts the destination", func(t *testing.T) {
		exec(`INSERT INTO wireguard_interfaces (id, agent_id, interface_name, interface_type, interface_role, address, listen_port, public_key) VALUES (700,'site-r','wg0','server','server','10.80.0.1/24',51820,'S')`)
		exec(`INSERT INTO wireguard_peers (id, interface_id, peer_name, public_key, allowed_ips, wg_interface_ip, in_config_file) VALUES (800,700,'router','P1','10.80.0.2/32','10.80.0.2/32',true),(801,700,'other','P2','10.80.0.3/32,10.72.0.0/24','10.80.0.3/32',true)`)
		allowed := func(id int) (s string) {
			t.Helper()
			if err := db.QueryRow(`SELECT allowed_ips FROM wireguard_peers WHERE id=$1`, id).Scan(&s); err != nil {
				t.Fatal(err)
			}
			return s
		}
		states := func() map[string]string {
			t.Helper()
			out := map[string]string{}
			list, _ := call("GET", "/assignments?enabled=false", "", http.StatusOK)["routes"].([]interface{})
			for _, e := range list {
				m := e.(map[string]interface{})
				out[m["agent_id"].(string)+" "+m["destination_cidr"].(string)] = m["state"].(string)
			}
			return out
		}

		// Without a report from the site nothing is changed there.
		g.syncAssignedPeerNetworks(ctx, "site-r")
		if len(site.take("update_wireguard_peer")) != 0 || states()["site-r 10.71.0.0/24"] != "pending" {
			t.Error("changed before the site answered")
		}

		report := func(first, second string) {
			t.Helper()
			g.storeAssignedRouteResults("site-r", map[string]interface{}{"assigned_routes": []interface{}{
				map[string]interface{}{"assignment_id": assignment, "destination_cidr": "10.71.0.0/24", "state": first},
				map[string]interface{}{"assignment_id": assignment, "destination_cidr": "10.72.0.0/24", "state": second},
			}})
			time.Sleep(50 * time.Millisecond) // the report starts a sync of its own
			g.syncAssignedPeerNetworks(ctx, "site-r")
		}
		report("active", "active")
		if got := allowed(800); !strings.Contains(got, "10.71.0.0/24") || strings.Contains(got, "10.72.0.0/24") {
			t.Errorf("next hop accepts %q", got)
		}
		if n := len(site.take("update_wireguard_peer")); n != 1 {
			t.Errorf("%d changes on the site", n)
		}
		if s := states(); s["site-r 10.71.0.0/24"] != "active" || s["site-r 10.72.0.0/24"] != "failed" || s["site-q 10.71.0.0/24"] != "pending" {
			t.Errorf("states %v", s)
		}

		// The site has its own route after all: the tunnel gives the destination back.
		report("kept", "kept")
		if got := allowed(800); got != "10.80.0.2/32" {
			t.Errorf("kept route still on the peer: %q", got)
		}
		if got := allowed(801); !strings.Contains(got, "10.72.0.0/24") {
			t.Errorf("a network entered by hand was taken away: %q", got)
		}
		report("active", "active")

		call("POST", "/assignments/"+assignment+"/disable", "", http.StatusOK)
		if got := routesOf(""); got != "" {
			t.Errorf("disabled assignment still gives %q", got)
		}
		g.syncAssignedPeerNetworks(ctx, "site-r")
		if got := allowed(800); got != "10.80.0.2/32" {
			t.Errorf("after disabling: %q", got)
		}
		call("POST", "/assignments/"+assignment+"/enable", "", http.StatusOK)
	})

	t.Run("gateway host", func(t *testing.T) {
		table := map[string]bool{}
		orig := gatewayIP
		t.Cleanup(func() { gatewayIP = orig })
		gatewayIP = func(args ...string) (string, error) {
			line := strings.Join(args, " ")
			if i := strings.Index(line, "route replace "); i >= 0 {
				table[line[i+len("route replace "):]] = true
				return "", nil
			}
			if i := strings.Index(line, "route del "); i >= 0 {
				delete(table, line[i+len("route del "):])
				return "", nil
			}
			if strings.HasPrefix(line, "-6") {
				return "", nil
			}
			var out []string
			for r := range table {
				if i := strings.Index(line, "exact "); i < 0 || strings.HasPrefix(r, line[i+6:]+" ") {
					out = append(out, r)
				}
			}
			return strings.Join(out, "\n"), nil
		}
		own := created("/assignments", `{"route_template_id":"`+tpl+`","target_type":"agent","agent_id":"gateway","enabled":true}`)
		g.resyncAssignedRoutes(ctx)
		if len(table) != 2 {
			t.Errorf("routes of the gateway host: %v", table)
		}
		if state, _ := g.assignedRoutes.get("gateway", own, "10.71.0.0/24"); state != "active" {
			t.Errorf("state %q", state)
		}
		call("DELETE", "/assignments/"+own, "", http.StatusOK)
		g.resyncAssignedRoutes(ctx)
		if len(table) != 0 {
			t.Errorf("left behind: %v", table)
		}
	})

	t.Run("network groups", func(t *testing.T) {
		groups := &AccessControlRepository{db: db}
		a, err := groups.CreateNetworkGroup(ctx, "Office", "", "", "", nil)
		if err != nil {
			t.Fatal(err)
		}
		b, err := groups.CreateNetworkGroup(ctx, "Lab", "", "", "", nil)
		if err != nil {
			t.Fatal(err)
		}
		exec(`INSERT INTO network_group_members (network_group_id, network_id) VALUES ($1,$2)`, a.ID, netB)
		exec(`INSERT INTO networks (network_name, network_cidr, network_type, is_active, deleted_at) VALUES ('gone','10.99.0.0/24','office',false,now())`)
		exec(`INSERT INTO network_group_members (network_group_id, network_id) SELECT $1, id FROM networks WHERE network_name='gone'`, a.ID)
		if m, err := groups.GetNetworkGroupMembers(ctx, a.ID); err != nil || len(m) != 1 {
			t.Errorf("members %v, %v: a deleted network is still in the group", m, err)
		}
		_, err = groups.UpdateNetworkGroup(ctx, b.ID, "Office", "", "", "", nil)
		w := httptest.NewRecorder()
		respondRoutingFailure(w, "save the network group", err)
		if w.Code != http.StatusConflict {
			t.Errorf("taken name: %d %s", w.Code, w.Body)
		}
		if got := message(call("DELETE", "/networks/"+netB, "", http.StatusConflict)); !strings.Contains(got, "Office") {
			t.Errorf("network of a group: %q", got)
		}
		if err := groups.DeleteNetworkGroup(ctx, a.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := groups.CreateNetworkGroup(ctx, "Office", "", "", "", nil); err != nil {
			t.Errorf("name of a deleted group: %v", err)
		}
	})

	// A deleted group takes its assignments along, and its name is free again.
	call("DELETE", "/groups/"+group, "", http.StatusOK)
	if got := routesOf(""); got != "" {
		t.Errorf("deleted group still gives %q", got)
	}
	created("/groups", `{"group_name":"Sites","is_active":true}`)
	call("DELETE", "/templates/"+tpl, "", http.StatusOK)
	call("PUT", "/networks/"+netB, `{"is_active":false}`, http.StatusOK)
	call("DELETE", "/networks/"+netA, "", http.StatusOK)
	call("DELETE", "/networks/"+netA, "", http.StatusNotFound)
	created("/networks", `{"network_name":"Net A","network_cidr":"10.71.0.0/24","network_type":"office","is_active":true}`)
	all, _ := call("GET", "/networks?active=false", "", http.StatusOK)["data"].([]interface{})
	names := 0
	for _, e := range all {
		if n := e.(map[string]interface{})["network_name"]; n == "Net A" || n == "Net B" {
			names++
		}
	}
	if names != 2 { // the inactive one, and the new one but not the deleted one
		t.Errorf("%d of the two networks listed", names)
	}
}

// The migration can be taken back and applied again.
func TestAssignedRoutesMigrationDownUp_Integration(t *testing.T) {
	_, db := newIntegrationGateway(t)
	for _, dir := range []string{"down", "up"} {
		sqlText, err := os.ReadFile("../../migrations/20261224120000_assigned_routes." + dir + ".sql")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(string(sqlText)); err != nil {
			t.Fatalf("%s: %v", dir, err)
		}
	}
}

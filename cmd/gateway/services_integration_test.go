//go:build integration

package main

// Service catalog and published services against the real schema.

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

func TestServices_Integration(t *testing.T) {
	g, db := newIntegrationGateway(t)
	g.connectionPool = g.dbManager.connectionPool
	g.agents = map[string]*AgentConnection{}
	ctx := context.Background()
	exec := func(q string, args ...interface{}) {
		t.Helper()
		if _, err := db.Exec(q, args...); err != nil {
			t.Fatalf("%v\n%s", err, q)
		}
	}
	exec(`INSERT INTO agent_configurations (agent_id, agent_hostname) VALUES ('site-1','site-1'),('site-2','site-2')`)
	var network string
	if err := db.QueryRow(`INSERT INTO networks (network_name, network_cidr, network_type) VALUES ('Office','10.9.0.0/24','office') RETURNING id`).Scan(&network); err != nil {
		t.Fatal(err)
	}
	do := func(h http.HandlerFunc, method string, vars map[string]string, body map[string]interface{}) (int, map[string]interface{}) {
		t.Helper()
		raw, _ := json.Marshal(body)
		rec := httptest.NewRecorder()
		h(rec, mux.SetURLVars(httptest.NewRequest(method, "/", bytes.NewReader(raw)), vars))
		var answer map[string]interface{}
		_ = json.Unmarshal(rec.Body.Bytes(), &answer)
		return rec.Code, answer
	}
	service := func(change map[string]interface{}) map[string]interface{} {
		body := map[string]interface{}{"network_id": network, "service_name": "Wiki", "protocol": "https", "port": 443,
			"internal_ip": "10.9.0.5", "health_check_type": "https_get", "health_check_path": "/", "health_check_interval_seconds": 30}
		for k, v := range change {
			body[k] = v
		}
		return body
	}

	// Create: the reasons reach the admin, a deleted name is free again.
	code, answer := do(g.handleCreateService, "POST", nil, service(nil))
	if code != http.StatusCreated {
		t.Fatalf("create: %d %v", code, answer)
	}
	id := int(answer["id"].(float64))
	vars := map[string]string{"id": strconv.Itoa(id)}
	repo := NewServiceDiscoveryRepository(db)
	svc, err := repo.GetService(ctx, id)
	if err != nil || !strings.HasPrefix(svc.DNSName, "wiki.office.") {
		t.Fatalf("created: %+v %v", svc, err)
	}
	for name, c := range map[string]struct {
		change map[string]interface{}
		want   int
	}{
		"same name":         {map[string]interface{}{"dns_name": "other" + svc.DNSName}, http.StatusConflict},
		"same DNS name":     {map[string]interface{}{"service_name": "Wiki 2", "dns_name": strings.ToUpper(svc.DNSName)}, http.StatusConflict},
		"foreign domain":    {map[string]interface{}{"service_name": "Wiki 3", "dns_name": "wiki.example.org"}, http.StatusBadRequest},
		"directive":         {map[string]interface{}{"service_name": "Wiki 4", "dns_name": "a; return 200;" + svc.DNSName}, http.StatusBadRequest},
		"no such network":   {map[string]interface{}{"service_name": "Wiki 5", "network_id": "00000000-0000-0000-0000-000000000001"}, http.StatusBadRequest},
		"network not an id": {map[string]interface{}{"service_name": "Wiki 6", "network_id": "x"}, http.StatusBadRequest},
	} {
		if code, answer := do(g.handleCreateService, "POST", nil, service(c.change)); code != c.want {
			t.Errorf("%s: %d %v, want %d", name, code, answer, c.want)
		}
	}

	// Health: one site that reaches the service is enough, one round is one failure.
	result := func(site, status string) *ServiceHealth {
		t.Helper()
		health, err := repo.RecordHealthResult(ctx, id, site, status, nil, map[bool]string{true: "", false: "refused"}[status == "healthy"])
		if err != nil {
			t.Fatal(err)
		}
		return health
	}
	nextRound := func() {
		exec(`UPDATE services SET health_last_checked_at = health_last_checked_at - interval '30 seconds'`)
		exec(`UPDATE service_health_history SET checked_at = checked_at - interval '30 seconds'`)
	}
	result("site-1", "healthy")
	if h := result("site-2", "unhealthy"); h.Status != "healthy" || h.Error != "" {
		t.Errorf("a site without a way to the service made it %+v", h)
	}
	nextRound()
	if h := result("site-2", "unhealthy"); h.Status != "healthy" {
		t.Errorf("the site that cannot reach it answered first: %+v", h)
	}
	nextRound()
	for round, want := range []string{"degraded", "degraded", "unhealthy"} {
		h1, h2 := result("site-1", "unhealthy"), result("site-2", "unhealthy")
		if h1.Status != want || h2.Status != want || h2.ConsecutiveFailures != round+1 || h2.Error != "refused" {
			t.Errorf("round %d: %+v %+v, want %s", round+1, h1, h2, want)
		}
		nextRound()
	}

	// Update: a description keeps the health, another target does not.
	status := func() (s string) {
		if err := db.QueryRow(`SELECT health_status||'/'||health_consecutive_failures||'/'||COALESCE(health_last_error,'-') FROM services WHERE id=$1`, id).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	keep := map[string]interface{}{"dns_name": svc.DNSName, "description": "x"}
	if code, answer := do(g.handleUpdateService, "PUT", vars, service(keep)); code != http.StatusOK || status() != "unhealthy/3/refused" {
		t.Errorf("description: %d %v %s", code, answer, status())
	}
	keep["internal_ip"] = "10.9.0.6"
	if code, answer := do(g.handleUpdateService, "PUT", vars, service(keep)); code != http.StatusOK || status() != "unknown/0/-" {
		t.Errorf("other target: %d %v %s", code, answer, status())
	}
	result("site-1", "unhealthy")
	keep["health_check_type"] = "none"
	if code, _ := do(g.handleUpdateService, "PUT", vars, service(keep)); code != http.StatusOK || status() != "unknown/0/-" {
		t.Errorf("no check: %d %s", code, status())
	}
	if h := result("site-1", "unhealthy"); h != nil {
		t.Errorf("a late answer for a service without a check counted: %+v", h)
	}
	if code, answer := do(g.handleUpdateService, "PUT", vars, service(map[string]interface{}{"dns_name": ""})); code != http.StatusOK {
		t.Errorf("empty DNS name: %d %v", code, answer)
	} else if again, _ := repo.GetService(ctx, id); again.DNSName != svc.DNSName {
		t.Errorf("an empty DNS name left %q", again.DNSName)
	}
	exec(`UPDATE services SET dns_name = 'wiki.gone.example' WHERE id = $1`, id)
	if code, answer := do(g.handleUpdateService, "PUT", vars, service(map[string]interface{}{"dns_name": "wiki.gone.example"})); code != http.StatusOK {
		t.Errorf("a stored name of a former domain blocks editing: %d %v", code, answer)
	}

	if code, _ := do(g.handleDeleteService, "DELETE", vars, nil); code != http.StatusOK {
		t.Errorf("delete: %d", code)
	}
	if code, _ := do(g.handleDeleteService, "DELETE", vars, nil); code != http.StatusNotFound {
		t.Errorf("delete twice: %d", code)
	}
	if code, answer := do(g.handleCreateService, "POST", nil, service(nil)); code != http.StatusCreated {
		t.Errorf("the name of a deleted service: %d %v", code, answer)
	}

	// Published services: the target is not given to a new client, its port not to
	// a new interface.
	pf, err := NewAgentPortForwardsRepository(g.connectionPool)
	if err != nil {
		t.Fatal(err)
	}
	router := mux.NewRouter()
	RegisterAgentPortForwardsAPIRoutes(router, pf, g, func(h http.HandlerFunc) http.HandlerFunc { return h })
	send := func(method, path string, body map[string]interface{}) (int, map[string]interface{}) {
		t.Helper()
		raw, _ := json.Marshal(body)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(method, "/agents/site-1/port-forwards"+path, bytes.NewReader(raw)))
		var answer map[string]interface{}
		_ = json.Unmarshal(rec.Body.Bytes(), &answer)
		return rec.Code, answer
	}
	forward := map[string]interface{}{"protocol": "udp", "listen_port": 51900, "dest_ip": "10.50.0.2", "dest_port": 53,
		"wg_interface": "wg0", "enabled": true, "source_cidr": "192.0.2.0/24,198.51.100.7"}
	if code, answer := send("POST", "", forward); code != http.StatusCreated || answer["site_offline"] != true {
		t.Fatalf("publish: %d %v", code, answer)
	}
	code, answer = send("GET", "", nil)
	if list, _ := answer["data"].([]interface{}); code != http.StatusOK || len(list) != 1 {
		t.Fatalf("list: %d %v", code, answer)
	} else if row := list[0].(map[string]interface{}); row["source_cidr"] != "192.0.2.0/24, 198.51.100.7" || row["listen_family"] != "v4" || row["apply_state"] != nil {
		t.Errorf("stored: %v", row)
	}
	exec(`INSERT INTO wireguard_interfaces (id, agent_id, interface_name, interface_type, address, public_key) VALUES (901,'site-1','wg0','server','10.50.0.1/24','K-1')`)
	if ip, err := g.allocateNextPeerIP(ctx, 901, "10.50.0.1/24"); err != nil || ip != "10.50.0.3/32" {
		t.Errorf("a new client got %q (%v), the target of the service is .2", ip, err)
	}
	for protocol, want := range map[string]bool{"wireguard": false, "openvpn": false} {
		if err := g.validatePortAvailable(ctx, "site-1", protocol, 0, 51900); (err == nil) != want {
			t.Errorf("%s on the published port: %v", protocol, err)
		}
	}
	if err := g.validatePortAvailable(ctx, "site-2", "wireguard", 0, 51900); err != nil {
		t.Errorf("the port of another site: %v", err)
	}
}

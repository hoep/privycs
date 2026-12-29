//go:build integration

package main

import (
	"bytes"
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/mux"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// A new network of an OpenVPN server reaches its clients: address, file on the
// site, and only then the restart that hands the addresses out.
func TestOpenVPNNetworkChange_Integration(t *testing.T) {
	g, db := renewalTestGateway(t)
	site := connectOVPNTestSite(t, g, "site-n", nil, nil)
	mustExec(t, db, `INSERT INTO openvpn_interfaces (id, agent_id, interface_name, interface_role, listen_port, server_network, server_network_ipv6)
		VALUES (300,'site-n','ovN','server',1194,'10.200.0.254/24','fd00:200::1/64')`)
	mustExec(t, db, `INSERT INTO openvpn_clients (id, interface_id, client_name, certificate_cn, assigned_ip, assigned_ip_ipv6, certificate_revoked) VALUES
		(301,300,'anna','anna','10.200.0.2','fd00:200::2',FALSE), (302,300,'pool','pool',NULL,NULL,FALSE), (303,300,'blocked','blocked','10.200.0.3',NULL,TRUE)`)
	mustExec(t, db, `INSERT INTO dns_configurations (agent_id, is_active) VALUES ('site-n', TRUE)`)
	put := func(body string) *httptest.ResponseRecorder {
		r := mux.SetURLVars(httptest.NewRequest(http.MethodPut, "/", bytes.NewBufferString(body)), map[string]string{"id": "300"})
		w := httptest.NewRecorder()
		g.HandleUpdateOpenVPNInterface(w, r)
		return w
	}
	address := func(id int) (v4, v6 string) {
		t.Helper()
		if err := db.QueryRow(`SELECT COALESCE(host(assigned_ip),''), COALESCE(host(assigned_ip_ipv6),'') FROM openvpn_clients WHERE id=$1`, id).Scan(&v4, &v6); err != nil {
			t.Fatal(err)
		}
		return v4, v6
	}

	if w := put(`{"server_network":"10.201.0.2/24"}`); w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "anna") {
		t.Fatalf("server on a client's address: %d %s", w.Code, w.Body.String())
	}
	if n := len(site.take("openvpn_update_interface")); n != 0 {
		t.Fatalf("a refused change reached the site %d times", n)
	}

	if w := put(`{"server_network":"10.201.0.254/24","server_network_ipv6":"fd00:201::1/64"}`); w.Code != http.StatusOK {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	if v4, v6 := address(301); v4 != "10.201.0.2" || v6 != "fd00:201::2" {
		t.Errorf("anna has %s and %s", v4, v6)
	}
	if v4, _ := address(302); v4 != "" {
		t.Errorf("the client of the pool got the fixed address %s", v4)
	}
	if v4, _ := address(303); v4 != "10.201.0.3" {
		t.Errorf("the blocked client has %s", v4)
	}
	files := site.take("openvpn_update_client_ccd")
	if len(files) != 3 {
		t.Fatalf("%d client files written, want 3", len(files))
	}
	if files[0]["assigned_ip"] != "10.201.0.2" || files[0]["server_ipv4"] != "10.201.0.254" || files[0]["assigned_ipv6"] != "fd00:201::2/64" {
		t.Errorf("file of anna: %v", files[0])
	}
	var last string
	deadline := time.Now().Add(5 * time.Second)
	for (last != "openvpn_restart" || len(site.take(MessageTypeDNSConfigSync)) == 0) && time.Now().Before(deadline) {
		site.mu.Lock()
		for _, c := range site.commands {
			if strings.HasPrefix(c.name, "openvpn_") {
				last = c.name
			}
		}
		site.mu.Unlock()
	}
	if last != "openvpn_restart" {
		t.Errorf("last command %q, want the restart", last)
	}

	if len(site.take(MessageTypeDNSConfigSync)) == 0 {
		t.Error("the site's DNS did not get its configuration again")
	}

	// Another change leaves the clients alone.
	site.reset("")
	if w := put(`{"keepalive_interval":15}`); w.Code != http.StatusOK {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	if len(site.take("openvpn_update_client_ccd")) != 0 || len(site.take("openvpn_restart")) != 0 {
		t.Error("a change of the keepalive touched the clients")
	}

	// A site that refuses the files is reported.
	site.reset("openvpn_update_client_ccd")
	if w := put(`{"server_network":"10.202.0.254/24"}`); w.Code != http.StatusBadGateway || !strings.Contains(w.Body.String(), "anna") {
		t.Errorf("refused client file: %d %s", w.Code, w.Body.String())
	}
}

// An exit that was deleted keeps its traffic and goes by its interface.
func TestPeerStatsNameOfDeletedExit_Integration(t *testing.T) {
	_, db := renewalTestGateway(t)
	mustExec(t, db, `INSERT INTO peer_traffic_metrics_hourly (time, agent_id, interface_name, peer_public_key, rx_bytes, tx_bytes, is_connected)
		VALUES (date_trunc('hour', NOW()) - INTERVAL '1 hour', 'site-x', 'JP-TYO-001', 'gone', 5, 6, TRUE)`)
	stats, err := repository.NewVPNAnalyticsRepository(func() *sql.DB { return db }).GetPeerStats(context.Background(), "site-x", time.Now().Add(-24*time.Hour), time.Now())
	if err != nil || len(stats) != 1 || stats[0].PeerName != "JP-TYO-001" {
		t.Fatalf("%+v %v", stats, err)
	}
}

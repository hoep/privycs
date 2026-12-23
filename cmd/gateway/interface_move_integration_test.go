//go:build integration

package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// The copy steps run against the real schema. The target site is not
// connected, so the migration stops at the deployment: reaching it proves that
// every copy statement works. Then the source is removed as after a confirmed
// teardown.
func moveTestRun(t *testing.T, protocol string, sourceID int, ms *MigrationService, db *sql.DB) int {
	t.Helper()
	ctx := context.Background()
	req := MigrationRequest{SourceAgentID: "site-a", TargetAgentID: "site-b", Protocol: protocol, InterfaceID: sourceID,
		Mode: "move", IncludeOverlayProviders: true, IncludeConnectClients: true, IncludeEnrollmentTokens: true}
	job := &MigrationJob{}
	if err := db.QueryRow(`INSERT INTO interface_migration_jobs (source_agent_id,target_agent_id,protocol,source_interface_id,migration_mode,status)
		VALUES ('site-a','site-b',$1,$2,'move','in_progress') RETURNING id`, protocol, sourceID).Scan(&job.ID); err != nil {
		t.Fatal(err)
	}
	var err error
	switch protocol {
	case "wireguard":
		err = ms.migrateWireguard(ctx, job, db, req)
	case "openvpn":
		err = ms.migrateOpenVPN(ctx, job, db, req)
	case "ipsec":
		err = ms.migrateIPSec(ctx, job, db, req)
	}
	if err == nil || !strings.Contains(err.Error(), "failed to deploy") {
		t.Fatalf("%s: expected to get as far as the deployment, got: %v", protocol, err)
	}
	var target int
	if err := db.QueryRow(`SELECT target_interface_id FROM interface_migration_jobs WHERE id=$1`, job.ID).Scan(&target); err != nil {
		t.Fatalf("%s: no target interface: %v", protocol, err)
	}
	// The source stays as long as its site has not confirmed.
	if err := ms.finishMove(ctx, db, job.ID, req); err == nil || !strings.Contains(err.Error(), "did not confirm") {
		t.Fatalf("%s: move finished without the source site: %v", protocol, err)
	}
	if exists, err := migrationInterfaceExists(ctx, db, protocol, sourceID); err != nil || !exists {
		t.Fatalf("%s: source deleted without confirmation (%v)", protocol, err)
	}
	if err := carryOverAndDeleteSource(ctx, db, moveProtocols[protocol], req, target); err != nil {
		t.Fatalf("%s: %v", protocol, err)
	}
	if exists, err := migrationInterfaceExists(ctx, db, protocol, sourceID); err != nil || exists {
		t.Fatalf("%s: source still there (%v)", protocol, err)
	}
	return target
}

func TestInterfaceMove_Integration_KeepsEverything(t *testing.T) {
	g, db := newIntegrationGateway(t)
	g.connectionPool = g.dbManager.connectionPool
	g.agentKeyManager = NewAgentKeyManager(func() *sql.DB { return db }, "move-test")
	g.agents = map[string]*AgentConnection{}
	ms := NewMigrationService(g)
	exec := func(q string, args ...interface{}) {
		t.Helper()
		if _, err := db.Exec(q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	want := func(what, q string, n int, args ...interface{}) {
		t.Helper()
		var got int
		if err := db.QueryRow(q, args...).Scan(&got); err != nil || got != n {
			t.Errorf("%s: got %d, want %d (%v)", what, got, n, err)
		}
	}
	key, err := g.agentKeyManager.EncryptKey("wg-private")
	if err != nil {
		t.Fatal(err)
	}
	wgIface := func(id int, agent, name, role string) {
		exec(`INSERT INTO wireguard_interfaces (id, agent_id, interface_name, interface_type, interface_role, interface_mode, listen_port, public_key, private_key_encrypted, address, status)
			VALUES ($1,$2,$3,'wireguard',$4,'server',$5,$6,$7,$8,'active')`, id, agent, name, role, 51000+id, "pk"+name, key, fmt.Sprintf("10.%d.0.1/24", id))
	}
	wgIface(100, "site-a", "wgProvA", "overlay_providers")
	wgIface(101, "site-b", "wgProvB", "overlay_providers")
	wgIface(110, "site-a", "wgMob", "overlay_clients")
	exec(`UPDATE wireguard_interfaces SET overlay_provider_interface_id = 100 WHERE id = 110`)
	exec(`INSERT INTO wireguard_peers (id, interface_id, public_key, peer_name, allowed_ips) VALUES
		(500,100,'exit1','exit','0.0.0.0/0'), (510,110,'phone','phone','10.110.0.2/32'), (511,110,'laptop','laptop','10.110.0.3/32')`)
	exec(`INSERT INTO peer_routing_rules (server_interface_id, peer_id, routing_provider_peer_id, routing_policy, enabled) VALUES (110,510,500,'geo_nearest',true),(110,511,500,'latency',true)`)
	exec(`INSERT INTO peer_bypass_networks (peer_id, network, network_type) VALUES (510,'10.1.0.0/24','bypass'),(511,'10.2.0.0/24','excluded')`)
	exec(`INSERT INTO connect_client_credentials (peer_id, jwt_secret) VALUES (511,'secret-on-the-device')`)
	exec(`INSERT INTO connect_enrollment_tokens (token, label, interface_id, expires_at) VALUES ('sha256:handed-out','t',110,now()+interval '1 day')`)
	exec(`INSERT INTO peer_templates (interface_id, template_name, tunnel_type) VALUES (110,'tpl','full')`)
	exec(`INSERT INTO interface_twins (source_interface_id, clone_interface_id, protocol) VALUES (110,999,'wireguard')`)

	target := moveTestRun(t, "wireguard", 110, ms, db)
	want("peers", `SELECT COUNT(*) FROM wireguard_peers WHERE interface_id=$1`, 2, target)
	want("enrolled client keeps its peer and secret", `SELECT COUNT(*) FROM connect_client_credentials c JOIN wireguard_peers p ON p.id=c.peer_id
		WHERE c.peer_id=511 AND c.jwt_secret='secret-on-the-device' AND p.interface_id=$1`, 1, target)
	want("routing rules", `SELECT COUNT(*) FROM peer_routing_rules r JOIN wireguard_peers p ON p.id=r.peer_id WHERE p.interface_id=$1 AND r.server_interface_id=$1
		AND (p.public_key, r.routing_policy) IN (('phone','geo_nearest'),('laptop','latency'))`, 2, target)
	want("all rules", `SELECT COUNT(*) FROM peer_routing_rules`, 2)
	want("bypass networks", `SELECT COUNT(*) FROM peer_bypass_networks b JOIN wireguard_peers p ON p.id=b.peer_id WHERE p.interface_id=$1
		AND (p.public_key, b.network_type) IN (('phone','bypass'),('laptop','excluded'))`, 2, target)
	want("token", `SELECT COUNT(*) FROM connect_enrollment_tokens WHERE token='sha256:handed-out' AND interface_id=$1`, 1, target)
	want("template", `SELECT COUNT(*) FROM peer_templates WHERE interface_id=$1`, 1, target)
	want("twin link", `SELECT COUNT(*) FROM interface_twins WHERE source_interface_id=$1 AND clone_interface_id=999`, 1, target)
	want("provider of the target site", `SELECT overlay_provider_interface_id FROM wireguard_interfaces WHERE id=$1`, 101, target)

	// OpenVPN
	exec(`INSERT INTO openvpn_interfaces (id, agent_id, interface_name, interface_role, listen_port, server_network, overlay_provider_interface_id) VALUES (200,'site-a','ovMob','overlay_clients',1194,'10.200.0.0/24',100)`)
	exec(`INSERT INTO openvpn_clients (id, interface_id, client_name, certificate_cn) VALUES (600,200,'tab','cn-tab')`)
	exec(`INSERT INTO peer_bypass_networks (openvpn_client_id, network) VALUES (600,'10.3.0.0/24')`)
	exec(`INSERT INTO peer_routing_rules (server_interface_id, openvpn_client_id, routing_policy, client_protocol, enabled) VALUES (100,600,'latency','openvpn',true)`)
	target = moveTestRun(t, "openvpn", 200, ms, db)
	want("openvpn bypass", `SELECT COUNT(*) FROM peer_bypass_networks b JOIN openvpn_clients c ON c.id=b.openvpn_client_id WHERE c.interface_id=$1`, 1, target)
	want("openvpn rule", `SELECT COUNT(*) FROM peer_routing_rules r JOIN openvpn_clients c ON c.id=r.openvpn_client_id WHERE c.interface_id=$1 AND r.server_interface_id=101`, 1, target)

	// IPSec
	exec(`INSERT INTO ipsec_interfaces (id, agent_id, interface_name, interface_role, overlay_provider_interface_id) VALUES (300,'site-a','ipMob','overlay_clients',100)`)
	exec(`INSERT INTO ipsec_connections (id, interface_id, connection_name) VALUES (700,300,'mac')`)
	exec(`INSERT INTO ipsec_bypass_networks (connection_id, network) VALUES (700,'10.4.0.0/24')`)
	exec(`INSERT INTO ipsec_eap_users (interface_id, username, password_encrypted) VALUES (300,'u','x')`)
	exec(`INSERT INTO ipsec_connection_templates (interface_id, template_name) VALUES (300,'ip-tpl')`)
	exec(`INSERT INTO peer_routing_rules (server_interface_id, ipsec_connection_id, routing_policy, client_protocol, enabled) VALUES (100,700,'latency','ipsec',true)`)
	target = moveTestRun(t, "ipsec", 300, ms, db)
	want("ipsec bypass", `SELECT COUNT(*) FROM ipsec_bypass_networks b JOIN ipsec_connections c ON c.id=b.connection_id WHERE c.interface_id=$1`, 1, target)
	want("ipsec eap", `SELECT COUNT(*) FROM ipsec_eap_users WHERE interface_id=$1`, 1, target)
	want("ipsec template", `SELECT COUNT(*) FROM ipsec_connection_templates WHERE interface_id=$1`, 1, target)
	want("ipsec rule", `SELECT COUNT(*) FROM peer_routing_rules r JOIN ipsec_connections c ON c.id=r.ipsec_connection_id WHERE c.interface_id=$1 AND r.server_interface_id=101`, 1, target)

	// Provider interface: rules, pools and interfaces follow to the new exits.
	exec(`INSERT INTO wireguard_peers (id, interface_id, public_key, peer_name, allowed_ips) VALUES (520,101,'exit9','exit9','0.0.0.0/0')`)
	exec(`INSERT INTO exit_pools (id, pool_name) VALUES ('00000000-0000-0000-0000-000000000001','pool')`)
	exec(`INSERT INTO exit_pool_members (pool_id, exit_id, exit_vpn_type, provider_interface_id, provider_interface_type) VALUES ('00000000-0000-0000-0000-000000000001',500,'wireguard',100,'wireguard')`)
	wgIface(120, "site-a", "wgRef", "overlay_clients")
	exec(`UPDATE wireguard_interfaces SET overlay_provider_interface_id = 100 WHERE id = 120`)
	exec(`INSERT INTO wireguard_peers (id, interface_id, public_key, peer_name, allowed_ips) VALUES (530,120,'tv','tv','10.120.0.2/32')`)
	exec(`INSERT INTO peer_routing_rules (server_interface_id, peer_id, routing_provider_peer_id, routing_policy, enabled) VALUES (120,530,500,'fixed',true)`)
	target = moveTestRun(t, "wireguard", 100, ms, db)
	want("provider reference", `SELECT overlay_provider_interface_id FROM wireguard_interfaces WHERE id=120`, target)
	want("rule points to the moved exit", `SELECT COUNT(*) FROM peer_routing_rules r JOIN wireguard_peers p ON p.id=r.routing_provider_peer_id WHERE r.peer_id=530 AND p.interface_id=$1 AND p.public_key='exit1'`, 1, target)
	want("one rule per client", `SELECT COUNT(*) FROM peer_routing_rules WHERE peer_id=530`, 1)
	want("pool member", `SELECT COUNT(*) FROM exit_pool_members m JOIN wireguard_peers p ON p.id=m.exit_id WHERE m.provider_interface_id=$1 AND p.interface_id=$1`, 1, target)

	// A site-to-site interface is refused.
	wgIface(130, "site-a", "wgS2S", "routing")
	exec(`INSERT INTO site_to_site_links (link_name, site_a_agent_id, site_a_interface_id, site_a_subnet, site_b_agent_id, site_b_subnet) VALUES ('l','site-a',130,'10.0.0.0/30','site-b','10.0.0.0/30')`)
	req := MigrationRequest{Protocol: "wireguard", Mode: "move", InterfaceID: 130}
	if err := checkMovable(context.Background(), db, req); err == nil {
		t.Error("a site-to-site interface must not be movable")
	}
	req.InterfaceID = 120
	if err := checkMovable(context.Background(), db, req); err != nil {
		t.Errorf("plain interface refused: %v", err)
	}
}

// A copy that fails before the deployment leaves no half-built interface.
func TestInterfaceMove_Integration_FailedCopyLeavesNothing(t *testing.T) {
	g, db := newIntegrationGateway(t)
	g.connectionPool = g.dbManager.connectionPool
	g.agents = map[string]*AgentConnection{}
	ms := NewMigrationService(g)
	for _, q := range []string{
		`INSERT INTO openvpn_interfaces (id, agent_id, interface_name, interface_role) VALUES (200,'site-a','ovMob','server')`,
		`INSERT INTO openvpn_clients (id, interface_id, client_name, certificate_cn) VALUES (600,200,'tab','cn-tab')`,
		`ALTER TABLE peer_bypass_networks RENAME TO peer_bypass_networks_gone`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	err := ms.migrateOpenVPN(context.Background(), &MigrationJob{ID: "00000000-0000-0000-0000-000000000001"}, db,
		MigrationRequest{SourceAgentID: "site-a", TargetAgentID: "site-b", Protocol: "openvpn", Mode: "move", InterfaceID: 200})
	if err == nil || !strings.Contains(err.Error(), "bypass networks") {
		t.Fatalf("got %v, want the failed copy", err)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM openvpn_interfaces`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("%d interfaces left, want only the source (%v)", n, err)
	}
}

// moveTestSite connects a simulated site that confirms every command except
// the one named in refuse, and records what it was asked.
type moveTestSite struct {
	mu       sync.Mutex
	commands []map[string]interface{}
	refuse   string
}

func (s *moveTestSite) asked(command string) []map[string]interface{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []map[string]interface{}
	for _, c := range s.commands {
		if c["command"] == command {
			args, ok := c["args"].(map[string]interface{})
			if !ok {
				args, _ = c["arguments"].(map[string]interface{})
			}
			out = append(out, args)
		}
	}
	return out
}

func connectMoveTestSite(t *testing.T, g *Gateway, id string) *moveTestSite {
	t.Helper()
	site := &moveTestSite{}
	upgrader := websocket.Upgrader{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		for {
			var msg struct {
				RequestID string                 `json:"request_id"`
				Data      map[string]interface{} `json:"data"`
			}
			if err := conn.ReadJSON(&msg); err != nil {
				return
			}
			site.mu.Lock()
			site.commands = append(site.commands, msg.Data)
			ok := site.refuse == "" || msg.Data["command"] != site.refuse
			site.mu.Unlock()
			g.pendingCommandsMutex.RLock()
			ch := g.pendingCommands[msg.RequestID]
			g.pendingCommandsMutex.RUnlock()
			if ch != nil {
				ch <- &GatewayMessage{Type: "command_response", RequestID: msg.RequestID,
					Data: map[string]interface{}{"success": ok, "error": "refused", "result": map[string]interface{}{}}}
			}
		}
	}))
	t.Cleanup(srv.Close)
	conn, resp, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	t.Cleanup(func() { _ = conn.Close() })
	g.agentsMutex.Lock()
	g.agents[id] = &AgentConnection{ID: id, Conn: conn, Authenticated: true}
	g.agentsMutex.Unlock()
	return site
}

// A whole move, as the job runs it, against two simulated sites.
func TestInterfaceMove_Integration_WholeJob(t *testing.T) {
	g, db := newIntegrationGateway(t)
	g.connectionPool = g.dbManager.connectionPool
	g.agentKeyManager = NewAgentKeyManager(func() *sql.DB { return db }, "move-test")
	g.agents = map[string]*AgentConnection{}
	source, target := connectMoveTestSite(t, g, "site-a"), connectMoveTestSite(t, g, "site-b")
	ms := NewMigrationService(g)
	key, err := g.agentKeyManager.EncryptKey("wg-private")
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`INSERT INTO wireguard_interfaces (id, agent_id, interface_name, interface_type, interface_role, interface_mode, listen_port, public_key, private_key_encrypted, address, status) VALUES
			(110,'site-a','wgMob','wireguard','server','server',51110,'pk1','` + key + `','10.110.0.1/24','active'),
			(100,'site-a','wgProv','wireguard','overlay_providers','server',51100,'pk2','` + key + `','10.111.0.1/24','active')`,
		`INSERT INTO wireguard_peers (id, interface_id, public_key, peer_name, peer_type, allowed_ips) VALUES
			(510,110,'phone','phone','client','10.110.0.2/32'), (500,100,'exit1','DE-1','vpn_exit','0.0.0.0/0'), (501,100,'exit2','DE-2','vpn_exit','0.0.0.0/0')`,
		`INSERT INTO openvpn_certificate_authorities (id, name, agent_id, ca_cert, ca_key_encrypted, common_name) VALUES (50,'ca','site-a','cert','key','ca')`,
		`INSERT INTO openvpn_interfaces (id, agent_id, interface_name, interface_role, listen_port, server_network, ca_id) VALUES (200,'site-a','ovMob','server',1194,'10.200.0.0/24',50)`,
		`INSERT INTO ipsec_interfaces (id, agent_id, interface_name, interface_role, ike_proposals, esp_proposals) VALUES (300,'site-a','ipMob','server',NULL,NULL)`,
		`INSERT INTO ipsec_connections (id, interface_id, connection_name) VALUES (700,300,'mac')`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	run := func(protocol string, id int) (status, message, jobID string) {
		t.Helper()
		req := MigrationRequest{SourceAgentID: "site-a", TargetAgentID: "site-b", Protocol: protocol, InterfaceID: id, Mode: "move",
			IncludeOverlayProviders: true, IncludeConnectClients: true, IncludeEnrollmentTokens: true}
		if err := db.QueryRow(`INSERT INTO interface_migration_jobs (source_agent_id,target_agent_id,protocol,source_interface_id,migration_mode,status)
			VALUES ('site-a','site-b',$1,$2,'move','in_progress') RETURNING id`, protocol, id).Scan(&jobID); err != nil {
			t.Fatal(err)
		}
		ms.executeMigration(&MigrationJob{ID: jobID}, req)
		if err := db.QueryRow(`SELECT status, COALESCE(error_message,'') FROM interface_migration_jobs WHERE id=$1`, jobID).Scan(&status, &message); err != nil {
			t.Fatal(err)
		}
		return status, message, jobID
	}

	// The site refuses to remove an exit: the source stays, and a rollback
	// removes the copy including its exits.
	source.refuse = "delete_overlay_namespace"
	status, message, jobID := run("wireguard", 100)
	if exists, err := migrationInterfaceExists(context.Background(), db, "wireguard", 100); status != "failed" || !exists || err != nil {
		t.Fatalf("status %s (%s), source exists %v (%v)", status, message, exists, err)
	}
	if err := ms.Rollback(context.Background(), jobID); err != nil {
		t.Fatalf("rollback: %v", err)
	}
	if n := len(target.asked("delete_overlay_namespace")); n != 2 {
		t.Errorf("rollback removed %d exits from the target site, want 2", n)
	}

	source.mu.Lock()
	source.refuse, source.commands = "", nil
	source.mu.Unlock()
	for _, c := range []struct {
		protocol, command, name string
		id                      int
	}{
		{"wireguard", "delete_wireguard_interface", "wgProv", 100},
		{"wireguard", "delete_wireguard_interface", "wgMob", 110},
		{"openvpn", "openvpn_delete_interface", "ovMob", 200},
		{"ipsec", "ipsec_delete_interface", "ipMob", 300},
	} {
		if status, message, _ := run(c.protocol, c.id); status != "completed" {
			t.Fatalf("%s %s: %s: %s", c.protocol, c.name, status, message)
		}
		if exists, err := migrationInterfaceExists(context.Background(), db, c.protocol, c.id); err != nil || exists {
			t.Errorf("%s: source still there (%v)", c.name, err)
		}
		asked := source.asked(c.command)
		if len(asked) == 0 || asked[len(asked)-1]["interface_name"] != c.name {
			t.Errorf("%s: the source site was asked %v", c.name, asked)
		}
	}
	exits := source.asked("delete_overlay_namespace")
	if len(exits) != 2 || exits[0]["peer_name"] != "DE-1" || exits[1]["namespace"] != "ns-DE-2" {
		t.Errorf("exits removed from the source site: %v", exits)
	}

	// Exit rules of IPSec clients need a provider interface at the target.
	if _, err := db.Exec(`INSERT INTO ipsec_interfaces (id, agent_id, interface_name, interface_role, ike_proposals, esp_proposals, overlay_provider_interface_id)
			SELECT 301,'site-b','ipBack','overlay_clients',NULL,NULL,id FROM wireguard_interfaces WHERE interface_role='overlay_providers';
		INSERT INTO ipsec_connections (id, interface_id, connection_name) VALUES (701,301,'pad');
		INSERT INTO peer_routing_rules (server_interface_id, ipsec_connection_id, routing_policy, client_protocol, enabled)
			SELECT id, 701, 'latency', 'ipsec', true FROM wireguard_interfaces WHERE interface_role='overlay_providers'`); err != nil {
		t.Fatal(err)
	}
	req := MigrationRequest{SourceAgentID: "site-b", TargetAgentID: "site-a", Protocol: "ipsec", Mode: "move", InterfaceID: 301}
	if err := checkMovable(context.Background(), db, req); err == nil {
		t.Error("a move that drops exit rules must be refused")
	}
	req.TargetAgentID = "site-b"
	if err := checkMovable(context.Background(), db, req); err != nil {
		t.Errorf("target with a provider refused: %v", err)
	}

	// A clone loses nothing, but the operator is told what it lacks: in the
	// preview, when it starts and on the finished job.
	req.TargetAgentID, req.Mode = "site-a", "clone"
	preview, err := ms.Preview(context.Background(), req)
	if err != nil || len(preview.Warnings) == 0 || !strings.Contains(preview.Warnings[0], "exit rules of 1 client(s) are not copied") {
		t.Fatalf("preview: %+v, %v", preview, err)
	}
	job, err := ms.Execute(context.Background(), req, "")
	if err != nil || len(job.Warnings) != 1 {
		t.Fatalf("execute: %+v, %v", job, err)
	}
	var detail string
	status = ""
	for i := 0; i < 100 && status != "completed" && status != "failed"; i++ {
		time.Sleep(100 * time.Millisecond)
		if err := db.QueryRow(`SELECT status, COALESCE(progress_detail,'') || COALESCE(error_message,'') FROM interface_migration_jobs WHERE id=$1`, job.ID).Scan(&status, &detail); err != nil {
			t.Fatal(err)
		}
	}
	if status != "completed" || !strings.Contains(detail, preview.Warnings[0]) {
		t.Errorf("job %s: %s", status, detail)
	}

	// OpenVPN behaves the same: the clone is created, without the exit rules.
	if _, err := db.Exec(`INSERT INTO openvpn_certificate_authorities (id, name, agent_id, ca_cert, ca_key_encrypted, common_name) VALUES (51,'ca2','site-b','cert2','key','ca2');
		INSERT INTO openvpn_interfaces (id, agent_id, interface_name, interface_role, listen_port, server_network, ca_id) VALUES (201,'site-b','ovBack','overlay_clients',1195,'10.201.0.0/24',51);
		INSERT INTO openvpn_clients (id, interface_id, client_name, certificate_cn) VALUES (601,201,'tab','tab');
		INSERT INTO peer_routing_rules (server_interface_id, openvpn_client_id, routing_policy, client_protocol, enabled)
			SELECT id, 601, 'latency', 'openvpn', true FROM wireguard_interfaces WHERE interface_role='overlay_providers'`); err != nil {
		t.Fatal(err)
	}
	ovpn := MigrationRequest{SourceAgentID: "site-b", TargetAgentID: "site-a", Protocol: "openvpn", Mode: "clone", InterfaceID: 201, AddressOverride: "10.202.0.0/24"}
	job, err = ms.Execute(context.Background(), ovpn, "")
	if err != nil || len(job.Warnings) != 1 {
		t.Fatalf("execute openvpn: %+v, %v", job, err)
	}
	status = ""
	for i := 0; i < 100 && status != "completed" && status != "failed"; i++ {
		time.Sleep(100 * time.Millisecond)
		if err := db.QueryRow(`SELECT status, COALESCE(progress_detail,'') || COALESCE(error_message,'') FROM interface_migration_jobs WHERE id=$1`, job.ID).Scan(&status, &detail); err != nil {
			t.Fatal(err)
		}
	}
	if status != "completed" || !strings.Contains(detail, job.Warnings[0]) {
		t.Errorf("openvpn job %s: %s", status, detail)
	}

	// With one provider at the target there is nothing to report, with two the
	// operator has to choose.
	for i, want := range []int{0, 1} {
		if _, err := db.Exec(`INSERT INTO wireguard_interfaces (agent_id, interface_name, interface_type, interface_role, interface_mode, listen_port, public_key, private_key_encrypted, address, status)
			VALUES ('site-a',$1,'wireguard','overlay_providers','server',$2,$1,'x','10.120.0.1/24','active')`, fmt.Sprintf("wgP%d", i), 51300+i); err != nil {
			t.Fatal(err)
		}
		if got, err := ms.exitWarnings(context.Background(), db, req); err != nil || len(got) != want {
			t.Errorf("%d provider(s): %v, %v", i+1, got, err)
		}
	}
}

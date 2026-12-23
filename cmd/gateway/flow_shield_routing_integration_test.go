//go:build integration

package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/gorilla/mux"
)

// TestFlowShieldRouting drives the OVERLAY / SHIELD CLIENT ROUTING-ASSIGNMENT
// persistence flow end-to-end against a REAL PostgreSQL container (no sqlmock).
//
// "Shielding" is the core overlay feature: a shield/overlay client (a WireGuard
// peer living on an `overlay_clients` interface) is assigned an overlay EXIT
// (a provider peer on an `overlay_providers` interface), and that assignment is
// persisted as a row in peer_routing_rules (peer_id -> routing_provider_peer_id,
// routing_policy='manual', enabled=true, server_interface_id set = "in config").
//
// What this exercises against the real handler/manager/repository/SQL path:
//
//  1. ASSIGN (HTTP)     -- the real handler Gateway.HandleSetPeerExit:
//     mux peerId var -> JSON decode (exit_peer_id, server_interface_id) ->
//     OverlayClientRoutingManager.SetManualExit, which first tries the UPDATE
//     (SetPeerRoutingProviderManual) and, finding no existing rule, falls
//     through to the INSERT (InsertManualPeerRoutingRule) -> 200.
//  2. ASSERT (DB)       -- read peer_routing_rules directly and confirm exactly
//     one enabled rule landed binding the shield client peer to the exit peer,
//     policy 'manual', with the server (overlay-providers) interface id.
//  3. READBACK (HTTP)   -- the real Gateway.HandleGetPeerExit / HandleGetPeerRouting
//     report the persisted manual assignment (assigned/configured=true, the
//     exit peer id + name, routing_policy='manual'); the readback drives the
//     real repository row-scans (ManualExitForPeerRow JOIN + the
//     OverlayClientRouting per-peer rule read, and ResolveClientType's
//     overlay_clients-role detection).
//  4. RE-ASSIGN (HTTP)  -- assign a SECOND exit to the same client; SetManualExit
//     now takes the UPDATE branch (existing enabled rule) and rewrites
//     routing_provider_peer_id in place. Assert still exactly ONE enabled rule,
//     now pointing at the second exit -- no duplicate, the unique partial index
//     idx_peer_routing_rules_unique_peer holds.
//
// WHAT REQUIRED A LIVE AGENT AND WAS SKIPPED: after persisting, HandleSetPeerExit
// calls g.triggerRoutingUpdate, which resolves the agent and dispatches a
// `setup_overlay_client_routing` WebSocket command (the leg that installs the
// per-client ip rules / namespace plumbing on the box). That needs a real
// socket. No AgentConnection is registered, so SendCommandToAgent returns
// ErrAgentNotFound (logged, non-fatal) -- the synchronous persistence the test
// asserts completes regardless of the dispatch outcome. The handler still
// returns 200 and the DB row is written; this test asserts ONLY that persisted
// routing-rule state, never the agent dispatch.
//
// The container DB wired by newIntegrationGateway is the only mock-free
// dependency.
func TestFlowShieldRouting(t *testing.T) {
	g, db := newIntegrationGateway(t)
	ctx := context.Background()

	const (
		agentID  = "shield-flow-agent"
		hostName = "shield-flow-host"
	)

	// Seed the agent the interfaces belong to.
	if _, err := db.ExecContext(ctx,
		`INSERT INTO agent_configurations (agent_id, agent_hostname) VALUES ($1, $2)`,
		agentID, hostName,
	); err != nil {
		t.Fatalf("seed agent_configurations: %v", err)
	}

	// Seed the two interfaces: the overlay-providers interface that hosts the
	// exit peers (server_interface_id / FK target), and the overlay-clients
	// interface that hosts the shield client peer (so ResolveClientType resolves
	// it as a WireGuard overlay client via the interface_role join).
	providerIfaceID := shieldFlowSeedInterface(t, db, agentID, "shield-prov0", "overlay_providers", 51840, "pub-prov-shield")
	clientIfaceID := shieldFlowSeedInterface(t, db, agentID, "shield-cli0", "overlay_clients", 51841, "pub-cli-shield")

	// Seed the shield/overlay CLIENT peer (the device being shielded) and TWO
	// overlay EXIT peers (provider peers it can be routed through).
	clientPeerID := shieldFlowSeedPeer(t, db, clientIfaceID, "pub-shield-client", "shield-client", "10.200.0.2/32", "")
	exitPeerA := shieldFlowSeedPeer(t, db, providerIfaceID, "pub-exit-a", "exit-frankfurt", "10.201.0.10/32", "DE")
	exitPeerB := shieldFlowSeedPeer(t, db, providerIfaceID, "pub-exit-b", "exit-zurich", "10.201.0.11/32", "CH")

	// ---- Step 1: assign exit A to the shield client via the real HTTP handler --
	shieldFlowSetExit(t, g, clientPeerID, exitPeerA, providerIfaceID)

	// ---- Step 2: assert the persisted routing rule (INSERT branch) -------------
	var (
		ruleCount  int
		ruleExit   int
		rulePolicy string
		ruleSrvIf  int
		ruleProto  string
		ruleExitPr string
	)
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*), COALESCE(MAX(routing_provider_peer_id), 0),
		        COALESCE(MAX(routing_policy), ''), COALESCE(MAX(server_interface_id), 0),
		        COALESCE(MAX(client_protocol), ''), COALESCE(MAX(exit_protocol), '')
		   FROM peer_routing_rules
		  WHERE peer_id = $1 AND enabled = true`,
		clientPeerID,
	).Scan(&ruleCount, &ruleExit, &rulePolicy, &ruleSrvIf, &ruleProto, &ruleExitPr); err != nil {
		t.Fatalf("read persisted routing rule: %v", err)
	}
	if ruleCount != 1 {
		t.Fatalf("expected exactly 1 enabled routing rule for shield client, got %d", ruleCount)
	}
	if ruleExit != exitPeerA {
		t.Fatalf("routing_provider_peer_id: expected exit A %d, got %d", exitPeerA, ruleExit)
	}
	if rulePolicy != "manual" {
		t.Fatalf("routing_policy: expected %q, got %q", "manual", rulePolicy)
	}
	if ruleSrvIf != providerIfaceID {
		t.Fatalf("server_interface_id (in-config provider iface): expected %d, got %d", providerIfaceID, ruleSrvIf)
	}
	// InsertManualPeerRoutingRule leaves the schema defaults: client_protocol
	// 'wireguard', exit_protocol 'wireguard'.
	if ruleProto != "wireguard" {
		t.Fatalf("client_protocol default: expected %q, got %q", "wireguard", ruleProto)
	}
	if ruleExitPr != "wireguard" {
		t.Fatalf("exit_protocol default: expected %q, got %q", "wireguard", ruleExitPr)
	}

	// ---- Step 3a: HandleGetPeerExit reports the manual assignment --------------
	getExitResp := shieldFlowGetPeerExit(t, g, clientPeerID)
	if assigned, _ := getExitResp["assigned"].(bool); !assigned {
		t.Fatalf("HandleGetPeerExit: expected assigned=true, got %+v", getExitResp)
	}
	exitObj, ok := getExitResp["exit"].(map[string]interface{})
	if !ok {
		t.Fatalf("HandleGetPeerExit: missing exit object: %+v", getExitResp)
	}
	if int(exitObj["exit_peer_id"].(float64)) != exitPeerA {
		t.Fatalf("HandleGetPeerExit exit_peer_id: expected %d, got %v", exitPeerA, exitObj["exit_peer_id"])
	}
	if name, _ := exitObj["exit_peer_name"].(string); name != "exit-frankfurt" {
		t.Fatalf("HandleGetPeerExit exit_peer_name: expected %q, got %q", "exit-frankfurt", name)
	}

	// ---- Step 3b: HandleGetPeerRouting reports the full configured routing -----
	routingResp := shieldFlowGetPeerRouting(t, g, clientPeerID)
	if configured, _ := routingResp["configured"].(bool); !configured {
		t.Fatalf("HandleGetPeerRouting: expected configured=true, got %+v", routingResp)
	}
	if policy, _ := routingResp["routing_policy"].(string); policy != "manual" {
		t.Fatalf("HandleGetPeerRouting routing_policy: expected %q, got %q", "manual", policy)
	}
	if int(routingResp["exit_peer_id"].(float64)) != exitPeerA {
		t.Fatalf("HandleGetPeerRouting exit_peer_id: expected %d, got %v", exitPeerA, routingResp["exit_peer_id"])
	}

	// ---- Step 4: re-assign to exit B -> UPDATE branch, still ONE rule ----------
	shieldFlowSetExit(t, g, clientPeerID, exitPeerB, providerIfaceID)

	var afterCount, afterExit int
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*), COALESCE(MAX(routing_provider_peer_id), 0)
		   FROM peer_routing_rules WHERE peer_id = $1 AND enabled = true`,
		clientPeerID,
	).Scan(&afterCount, &afterExit); err != nil {
		t.Fatalf("read routing rule after re-assign: %v", err)
	}
	if afterCount != 1 {
		t.Fatalf("after re-assign expected exactly 1 enabled rule (UPDATE in place), got %d", afterCount)
	}
	if afterExit != exitPeerB {
		t.Fatalf("after re-assign routing_provider_peer_id: expected exit B %d, got %d", exitPeerB, afterExit)
	}
}

// shieldFlowSeedInterface inserts a wireguard_interfaces row with the given
// interface_role (overlay_providers / overlay_clients) and returns its primary
// key. Helper name is unique to this file (shieldFlow* prefix).
func shieldFlowSeedInterface(t *testing.T, db *sql.DB, agentID, name, role string, listenPort int, pubKey string) int {
	t.Helper()
	var id int
	if err := db.QueryRow(
		`INSERT INTO wireguard_interfaces
		   (agent_id, interface_name, interface_type, interface_role, interface_mode,
		    listen_port, public_key, address, status)
		 VALUES ($1, $2, 'wireguard', $3, 'server', $4, $5, $6, 'active')
		 RETURNING id`,
		agentID, name, role, listenPort, pubKey, "10.200.0.1/24",
	).Scan(&id); err != nil {
		t.Fatalf("seed wireguard_interfaces (%s/%s): %v", agentID, name, err)
	}
	return id
}

// shieldFlowSeedPeer inserts a wireguard_peers row (shield client or overlay
// exit) on the given interface and returns its primary key.
func shieldFlowSeedPeer(t *testing.T, db *sql.DB, ifaceID int, pubKey, name, allowedIPs, providerCountry string) int {
	t.Helper()
	var country interface{}
	if providerCountry != "" {
		country = providerCountry
	}
	var id int
	if err := db.QueryRow(
		`INSERT INTO wireguard_peers
		   (interface_id, public_key, peer_name, allowed_ips, peer_type, provider_country_code)
		 VALUES ($1, $2, $3, $4, 'client', $5)
		 RETURNING id`,
		ifaceID, pubKey, name, allowedIPs, country,
	).Scan(&id); err != nil {
		t.Fatalf("seed wireguard_peers (%s): %v", name, err)
	}
	return id
}

// shieldFlowSetExit drives the real HandleSetPeerExit HTTP handler to assign an
// exit to a shield client peer and asserts a 200. The mux peerId var is injected
// via mux.SetURLVars because the handler is invoked directly (no router).
func shieldFlowSetExit(t *testing.T, g *Gateway, peerID, exitPeerID, serverInterfaceID int) {
	t.Helper()
	body, err := json.Marshal(SetPeerExitRequest{
		ExitPeerID:        exitPeerID,
		ServerInterfaceID: serverInterfaceID,
	})
	if err != nil {
		t.Fatalf("marshal set-exit request: %v", err)
	}
	req := httptest.NewRequest(http.MethodPut,
		"/api/v1/overlay/routing/peer/"+strconv.Itoa(peerID)+"/exit", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req = mux.SetURLVars(req, map[string]string{"peerId": strconv.Itoa(peerID)})
	rr := httptest.NewRecorder()

	g.HandleSetPeerExit(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("HandleSetPeerExit(exit=%d): expected status %d, got %d (body: %s)",
			exitPeerID, http.StatusOK, rr.Code, rr.Body.String())
	}
}

// shieldFlowGetPeerExit drives the real HandleGetPeerExit handler and returns
// the decoded JSON body.
func shieldFlowGetPeerExit(t *testing.T, g *Gateway, peerID int) map[string]interface{} {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/overlay/routing/peer/"+strconv.Itoa(peerID)+"/exit", nil)
	req = mux.SetURLVars(req, map[string]string{"peerId": strconv.Itoa(peerID)})
	rr := httptest.NewRecorder()

	g.HandleGetPeerExit(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("HandleGetPeerExit: expected status %d, got %d (body: %s)",
			http.StatusOK, rr.Code, rr.Body.String())
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode HandleGetPeerExit response: %v (body: %s)", err, rr.Body.String())
	}
	return resp
}

// shieldFlowGetPeerRouting drives the real HandleGetPeerRouting handler and
// returns the decoded JSON body.
func shieldFlowGetPeerRouting(t *testing.T, g *Gateway, peerID int) map[string]interface{} {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/overlay/routing/peer/"+strconv.Itoa(peerID)+"/routing", nil)
	req = mux.SetURLVars(req, map[string]string{"peerId": strconv.Itoa(peerID)})
	rr := httptest.NewRecorder()

	g.HandleGetPeerRouting(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("HandleGetPeerRouting: expected status %d, got %d (body: %s)",
			http.StatusOK, rr.Code, rr.Body.String())
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode HandleGetPeerRouting response: %v (body: %s)", err, rr.Body.String())
	}
	return resp
}

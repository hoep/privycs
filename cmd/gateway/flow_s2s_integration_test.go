//go:build integration

package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// TestFlowSiteToSite drives the site-to-site LINK CREATION persistence flow
// end-to-end against a REAL PostgreSQL container (no sqlmock).
//
// What this exercises against the real handler/service/repository/SQL path:
//
//  1. CREATE LINK (HTTP)   -- the real handler SiteToSiteWizardHandler.
//     handleCreateQuickLink: JSON decode -> defaults (server_side/link_name/
//     keepalive/mtu) -> per-side validation (validateQuickLinkSide, which gates on
//     a connected in-memory agent + tunnel address) -> the self-link guard ->
//     repository.NewSiteToSiteSQL().InsertLink (the synchronous gateway-side DB
//     write that persists the link row with both sides + server_side, status
//     'deploying') -> 202 Accepted with the returned link_id.
//  2. ASSERT (DB)          -- read site_to_site_links directly and confirm the
//     row landed with both agent IDs, both tunnel addresses, both LAN-network CSV
//     lists, server_side and link_name exactly as submitted.
//  3. SELF-LINK GUARD      -- POST a link whose two sides are the same agent and
//     confirm the real guard returns 400 and persists no row.
//  4. TRANSIT ALLOCATION   -- drive the real allocateTransitSubnet helper (reads
//     ListUsedTransitSubnetsRows from non-deleted links, carves the first unused
//     /30 from s2sTransitPool); mark it used via the real UpdateLinkTransit and
//     confirm the next allocation skips it. This is the gateway-side transit /30
//     allocation the async deploy performs.
//  5. INTERFACE-ID + PEER  -- seed two real wireguard_interfaces rows (the two
//     per-side routing interfaces the live agents would have created) and drive
//     the real repository writes the async deploy makes gateway-side after the
//     agent applies the config: UpdateLinkInterfaceIDs (link <-> interface FK
//     wiring), UpsertS2SPeer (the single remote routing peer, in_config_file
//     true) and PruneStaleS2SPeers. Assert the link's interface IDs, the persisted
//     peer (interface_id, public_key, peer_type='routing', endpoint, allowed_ips),
//     and that a superseded peer is pruned.
//
// WHAT REQUIRED A LIVE AGENT AND WAS SKIPPED: the async deployQuickLink goroutine
// spawned by handleCreateQuickLink talks to BOTH agents over the WebSocket --
// generate_wireguard_keypair, update_wireguard_config (the routing interface +
// embedded [Peer] block) and add_wireguard_peer. Those need a real socket; the
// minimal harness registers in-memory AgentConnection{ID,Authenticated:true}
// values only to satisfy the handler's "is the agent connected?" presence gate
// (validateQuickLinkSide). With no Conn the deploy goroutine fails fast at the
// first command (SendMessage -> ErrAgentNotFound) and flips the link to 'error'
// in the background -- so this test asserts ONLY the IMMUTABLE link fields the
// deploy never rewrites (it does NOT assert status, to avoid racing that
// goroutine) and reproduces the deploy's gateway-side DB writes (steps 4 & 5)
// directly through the same real repository methods the live path calls.
//
// The container DB wired by newIntegrationGateway is the only mock-free
// dependency.
func TestFlowSiteToSite(t *testing.T) {
	g, db := newIntegrationGateway(t)
	ctx := context.Background()

	// The wizard handler resolves its *sql.DB via h.gateway.connectionPool.GetDB()
	// (the top-level Gateway.connectionPool), whereas newIntegrationGateway wires
	// only dbManager.connectionPool. Point the top-level field at the same pool so
	// the real handler hits the container DB. Same handle, no second connection.
	g.connectionPool = g.dbManager.connectionPool

	const (
		agentA = "s2s-flow-agent-a"
		agentB = "s2s-flow-agent-b"
		hostA  = "s2s-flow-host-a"
		hostB  = "s2s-flow-host-b"

		tunnelA  = "10.123.45.1/24"
		tunnelB  = "10.123.45.2/24"
		linkName = "s2s-flow-link"
	)

	// Seed both agent_configurations rows (the two sides). detectEndpoint reads
	// public_ipv4 from here; both are referenced by the link's agent IDs.
	for _, a := range []struct{ id, host string }{{agentA, hostA}, {agentB, hostB}} {
		if _, err := db.ExecContext(ctx,
			`INSERT INTO agent_configurations (agent_id, agent_hostname) VALUES ($1, $2)`,
			a.id, a.host,
		); err != nil {
			t.Fatalf("seed agent_configurations %s: %v", a.id, err)
		}
	}

	// Register both agents in memory so validateQuickLinkSide's connected-agent
	// gate passes. No live WebSocket is attached; the synchronous create path only
	// checks for non-nil presence. The async deploy goroutine that DOES dispatch
	// commands fails fast against the nil Conn (see the doc comment above). The
	// fresh Gateway's agentsMutex is a usable zero-value RWMutex.
	g.agents = map[string]*AgentConnection{
		agentA: {ID: agentA, Authenticated: true},
		agentB: {ID: agentB, Authenticated: true},
	}

	wizard := NewSiteToSiteWizardHandler(g)

	// ---- Step 1: create an agent<->agent link via the real HTTP handler --------
	createBody, err := json.Marshal(quickLinkRequest{
		SiteA: quickLinkSide{
			AgentID:     agentA,
			Subnet:      tunnelA,
			LANNetworks: []string{"192.168.10.0/24"},
		},
		SiteB: quickLinkSide{
			AgentID:     agentB,
			Subnet:      tunnelB,
			LANNetworks: []string{"192.168.20.0/24", "192.168.21.0/24"},
		},
		ServerSide:          "b",
		LinkName:            linkName,
		PersistentKeepalive: 30,
		MTU:                 1400,
	})
	if err != nil {
		t.Fatalf("marshal create request: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/site-to-site/quick-link", bytes.NewReader(createBody))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	wizard.handleCreateQuickLink(rr, req)

	if rr.Code != http.StatusAccepted {
		t.Fatalf("create link: expected status %d, got %d (body: %s)", http.StatusAccepted, rr.Code, rr.Body.String())
	}

	var createResp struct {
		Success bool   `json:"success"`
		LinkID  string `json:"link_id"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &createResp); err != nil {
		t.Fatalf("decode create response: %v (body: %s)", err, rr.Body.String())
	}
	if !createResp.Success || createResp.LinkID == "" {
		t.Fatalf("create response missing success/link_id: %+v", createResp)
	}
	linkID := createResp.LinkID

	// ---- Step 2: assert the persisted link row (synchronous InsertLink slice) --
	var (
		dbName, dbAAgent, dbASubnet, dbALAN string
		dbBAgent, dbBSubnet, dbBLAN         string
		dbServerSide                        string
	)
	if err := db.QueryRowContext(ctx,
		`SELECT link_name, site_a_agent_id, site_a_subnet, site_a_lan_networks,
		        site_b_agent_id, site_b_subnet, site_b_lan_networks, server_side
		   FROM site_to_site_links WHERE id = $1`,
		linkID,
	).Scan(&dbName, &dbAAgent, &dbASubnet, &dbALAN, &dbBAgent, &dbBSubnet, &dbBLAN, &dbServerSide); err != nil {
		t.Fatalf("read created site_to_site_links row: %v", err)
	}
	if dbName != linkName {
		t.Fatalf("DB link_name: expected %q, got %q", linkName, dbName)
	}
	if dbAAgent != agentA || dbBAgent != agentB {
		t.Fatalf("DB agent IDs: expected a=%q b=%q, got a=%q b=%q", agentA, agentB, dbAAgent, dbBAgent)
	}
	if dbASubnet != tunnelA || dbBSubnet != tunnelB {
		t.Fatalf("DB tunnel subnets: expected a=%q b=%q, got a=%q b=%q", tunnelA, tunnelB, dbASubnet, dbBSubnet)
	}
	// LAN networks are persisted as the CSV join of the submitted slices.
	if dbALAN != "192.168.10.0/24" {
		t.Fatalf("DB site_a_lan_networks: expected %q, got %q", "192.168.10.0/24", dbALAN)
	}
	if dbBLAN != "192.168.20.0/24,192.168.21.0/24" {
		t.Fatalf("DB site_b_lan_networks: expected %q, got %q", "192.168.20.0/24,192.168.21.0/24", dbBLAN)
	}
	if dbServerSide != "b" {
		t.Fatalf("DB server_side: expected %q, got %q", "b", dbServerSide)
	}

	// ---- Step 3: self-link is rejected by the real guard -----------------------
	selfBody, err := json.Marshal(quickLinkRequest{
		SiteA:    quickLinkSide{AgentID: agentA, Subnet: tunnelA},
		SiteB:    quickLinkSide{AgentID: agentA, Subnet: tunnelB},
		LinkName: "s2s-flow-self",
	})
	if err != nil {
		t.Fatalf("marshal self-link request: %v", err)
	}
	selfReq := httptest.NewRequest(http.MethodPost, "/api/v1/site-to-site/quick-link", bytes.NewReader(selfBody))
	selfReq.Header.Set("Content-Type", "application/json")
	selfRR := httptest.NewRecorder()

	wizard.handleCreateQuickLink(selfRR, selfReq)

	if selfRR.Code != http.StatusBadRequest {
		t.Fatalf("self-link: expected status %d, got %d (body: %s)", http.StatusBadRequest, selfRR.Code, selfRR.Body.String())
	}
	var selfCount int
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM site_to_site_links WHERE link_name = $1`, "s2s-flow-self",
	).Scan(&selfCount); err != nil {
		t.Fatalf("count self-link rows: %v", err)
	}
	if selfCount != 0 {
		t.Fatalf("self-link guard should persist no row, found %d", selfCount)
	}

	// ---- Step 4: real transit /30 allocation -----------------------------------
	// The link created in step 1 has no transit_subnet yet (the async deploy never
	// completed), so the pool is pristine: the first allocation is the pool base.
	first, err := wizard.allocateTransitSubnet(ctx)
	if err != nil {
		t.Fatalf("allocateTransitSubnet (first): %v", err)
	}
	if first != "10.255.0.0/30" {
		t.Fatalf("first transit /30: expected %q, got %q", "10.255.0.0/30", first)
	}

	s2s := repository.NewSiteToSiteSQL(db)
	// Mark the first /30 as used by the real link (the deploy's UpdateLinkTransit),
	// then confirm the allocator skips it and returns the next /30.
	if err := s2s.UpdateLinkTransit(ctx, first, linkID); err != nil {
		t.Fatalf("UpdateLinkTransit: %v", err)
	}
	var dbTransit string
	if err := db.QueryRowContext(ctx,
		`SELECT COALESCE(transit_subnet, '') FROM site_to_site_links WHERE id = $1`, linkID,
	).Scan(&dbTransit); err != nil {
		t.Fatalf("read transit_subnet: %v", err)
	}
	if dbTransit != first {
		t.Fatalf("DB transit_subnet: expected %q, got %q", first, dbTransit)
	}
	second, err := wizard.allocateTransitSubnet(ctx)
	if err != nil {
		t.Fatalf("allocateTransitSubnet (second): %v", err)
	}
	if second != "10.255.0.4/30" {
		t.Fatalf("second transit /30: expected %q (first must be skipped), got %q", "10.255.0.4/30", second)
	}

	// ---- Step 5: interface-ID wiring + peer persistence ------------------------
	// Seed the two per-side routing interfaces the live agents would have created,
	// to obtain real wireguard_interfaces.id values (FK targets for the link and
	// the peer). Names mirror sanitizeInterfaceName(linkName) applied on deploy.
	ifaceName := sanitizeInterfaceName(linkName)
	ifaceIDA := s2sFlowSeedInterface(t, db, agentA, ifaceName, 51830, "pubkey-a-"+linkName)
	ifaceIDB := s2sFlowSeedInterface(t, db, agentB, ifaceName, 51831, "pubkey-b-"+linkName)

	if err := s2s.UpdateLinkInterfaceIDs(ctx, ifaceIDA, ifaceIDB, linkID); err != nil {
		t.Fatalf("UpdateLinkInterfaceIDs: %v", err)
	}
	var dbIfaceA, dbIfaceB int
	if err := db.QueryRowContext(ctx,
		`SELECT site_a_interface_id, site_b_interface_id FROM site_to_site_links WHERE id = $1`, linkID,
	).Scan(&dbIfaceA, &dbIfaceB); err != nil {
		t.Fatalf("read link interface IDs: %v", err)
	}
	if dbIfaceA != ifaceIDA || dbIfaceB != ifaceIDB {
		t.Fatalf("DB interface IDs: expected a=%d b=%d, got a=%d b=%d", ifaceIDA, ifaceIDB, dbIfaceA, dbIfaceB)
	}

	// Upsert the single remote routing peer on Site A's interface (Site B is the
	// peer) -- the exact call addPeerOnAgent makes after the agent applies the
	// config. allowed_ips is B's tunnel /32 plus its LAN networks.
	const (
		peerPubKey   = "pubkey-b-" + linkName
		peerEndpoint = "203.0.113.20:51831"
		peerAllowed  = "10.123.45.2/32,192.168.20.0/24,192.168.21.0/24"
	)
	if err := s2s.UpsertS2SPeer(ctx, ifaceIDA, peerPubKey, "s2s-flow peer", peerEndpoint, peerAllowed, 30); err != nil {
		t.Fatalf("UpsertS2SPeer: %v", err)
	}
	var (
		pPeerType, pEndpoint, pAllowed string
		pInConfig                      bool
		pKeepalive                     int
	)
	if err := db.QueryRowContext(ctx,
		`SELECT peer_type, COALESCE(endpoint, ''), allowed_ips, in_config_file, COALESCE(persistent_keepalive, 0)
		   FROM wireguard_peers WHERE interface_id = $1 AND public_key = $2`,
		ifaceIDA, peerPubKey,
	).Scan(&pPeerType, &pEndpoint, &pAllowed, &pInConfig, &pKeepalive); err != nil {
		t.Fatalf("read upserted peer: %v", err)
	}
	if pPeerType != "routing" {
		t.Fatalf("peer_type: expected %q, got %q", "routing", pPeerType)
	}
	if pEndpoint != peerEndpoint {
		t.Fatalf("peer endpoint: expected %q, got %q", peerEndpoint, pEndpoint)
	}
	if pAllowed != peerAllowed {
		t.Fatalf("peer allowed_ips: expected %q, got %q", peerAllowed, pAllowed)
	}
	if !pInConfig {
		t.Fatalf("peer in_config_file: expected true (persisted in the .conf), got false")
	}
	if pKeepalive != 30 {
		t.Fatalf("peer persistent_keepalive: expected 30, got %d", pKeepalive)
	}

	// ON CONFLICT refresh: re-upsert with a new endpoint/allowed_ips must update in
	// place (no duplicate row), exactly as a re-deploy/edit re-applies the peer.
	const refreshedEndpoint = "203.0.113.21:51831"
	if err := s2s.UpsertS2SPeer(ctx, ifaceIDA, peerPubKey, "s2s-flow peer", refreshedEndpoint, peerAllowed, 30); err != nil {
		t.Fatalf("UpsertS2SPeer (refresh): %v", err)
	}
	var peerRows int
	var refreshedEP string
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*), COALESCE(MAX(endpoint), '') FROM wireguard_peers WHERE interface_id = $1 AND public_key = $2`,
		ifaceIDA, peerPubKey,
	).Scan(&peerRows, &refreshedEP); err != nil {
		t.Fatalf("count peer rows after refresh: %v", err)
	}
	if peerRows != 1 {
		t.Fatalf("expected exactly 1 peer row after ON CONFLICT refresh, got %d", peerRows)
	}
	if refreshedEP != refreshedEndpoint {
		t.Fatalf("peer endpoint after refresh: expected %q, got %q", refreshedEndpoint, refreshedEP)
	}

	// PruneStaleS2SPeers: a superseded routing peer (different public key on the
	// same interface, from a key-regenerating re-deploy) is pruned, the kept one
	// survives. Insert a stale peer, then prune keeping peerPubKey.
	if err := s2s.UpsertS2SPeer(ctx, ifaceIDA, "stale-pubkey-"+linkName, "stale peer", "198.51.100.9:51831", "10.123.45.9/32", 30); err != nil {
		t.Fatalf("UpsertS2SPeer (stale): %v", err)
	}
	pruned, err := s2s.PruneStaleS2SPeers(ctx, ifaceIDA, peerPubKey)
	if err != nil {
		t.Fatalf("PruneStaleS2SPeers: %v", err)
	}
	if pruned != 1 {
		t.Fatalf("PruneStaleS2SPeers: expected 1 pruned row, got %d", pruned)
	}
	var survivors int
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM wireguard_peers WHERE interface_id = $1 AND peer_type = 'routing'`, ifaceIDA,
	).Scan(&survivors); err != nil {
		t.Fatalf("count surviving routing peers: %v", err)
	}
	if survivors != 1 {
		t.Fatalf("expected exactly 1 surviving routing peer after prune, got %d", survivors)
	}
}

// s2sFlowSeedInterface inserts a routing wireguard_interfaces row mirroring what
// the live-agent deploy would persist, and returns its primary key so the link
// FK wiring and the peer FK have a real interface to reference. Helper name is
// unique to this file (s2sFlow* prefix).
func s2sFlowSeedInterface(t *testing.T, db *sql.DB, agentID, name string, listenPort int, pubKey string) int {
	t.Helper()
	var id int
	if err := db.QueryRow(
		`INSERT INTO wireguard_interfaces
		   (agent_id, interface_name, interface_type, interface_role, interface_mode,
		    listen_port, public_key, address, status)
		 VALUES ($1, $2, 'wireguard', 'routing', 'server', $3, $4, $5, 'active')
		 RETURNING id`,
		agentID, name, listenPort, pubKey, "10.255.0.1/30",
	).Scan(&id); err != nil {
		t.Fatalf("seed wireguard_interfaces (%s/%s): %v", agentID, name, err)
	}
	return id
}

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

// TestFlowWireGuard drives the WireGuard interface + peer lifecycle critical
// flow end-to-end against a REAL PostgreSQL container (no sqlmock):
//
//  1. CREATE INTERFACE -- via the real HTTP handler HandleCreateInterface
//     (JSON decode -> services.ValidateWGInterfaceCreate ->
//     validateRoleModeCombination (entities.ValidateRoleModeCombination) ->
//     validateSubnetAvailable / validateSubnetNotLocalForAgent ->
//     validatePortAvailable -> DefaultWGInterfaceMTU -> auto keypair
//     (generateWireGuardPrivateKey + deriveWireGuardPublicKey, pure
//     curve25519) -> buildWireGuardConfigWithRoleMode (entity config
//     generator) -> dbManager.UpsertWireGuardInterface, the real 13-column
//     INSERT ... ON CONFLICT ... RETURNING into wireguard_interfaces, then
//     SetInterfaceAutostartByName).
//  2. ASSERT (DB)      -- query wireguard_interfaces directly and confirm the
//     row landed with the expected agent_id, name, role, mode, listen_port,
//     address, status, a non-empty public_key, and autostart=true.
//  3. ADD PEER         -- via the real repository method
//     repository.NewWireGuardSQL(db).InsertPeerWithObfuscationRow -- the exact
//     DB-persistence call the HTTP peer handler (handleCreateWireGuardPeer
//     step 3) makes -- bound to the interface id from step 1. The peer's
//     public key is a real curve25519 key (generateWGKeyPair).
//  4. ASSERT (DB)      -- query wireguard_peers directly and confirm the row
//     landed with the right interface_id (FK), public_key, peer_name,
//     allowed_ips, persistent_keepalive and peer_type.
//
// SKIPPED AGENT-SIDE LEG -- the WireGuard interface CREATE handler dispatches
// "update_wireguard_config" to a live agent over the WebSocket via
// sendCommandWithTimeout for every role EXCEPT overlay_providers (line ~498 of
// interfaces_api.go: overlay_providers is DB-only because its tunnels are set
// up later via overlay_config_sync namespaces, never wg-quick). We deliberately
// drive the overlay_providers role: it is a real, fully-valid WireGuard
// interface that exercises the identical handler -> validation -> repository ->
// SQL persistence path, while the handler's own design skips the agent leg --
// so no live socket is needed and no command is ever dispatched. We still
// register an in-memory AgentConnection{Authenticated:true} (as the IPSec flow
// does) for parity / the agent-presence shape; the overlay_providers branch
// never reads it.
//
// For the peer, the HTTP handler's first two steps -- generate the keypair on
// the agent (GenerateWireGuardKeypair, a WebSocket round-trip) and encrypt the
// keys with g.agentKeyManager -- both require live-agent / key-manager
// dependencies the minimal harness does not wire, and step 4 (add_wireguard_peer
// to the running interface) is the agent leg. We therefore drive the real
// repository persistence call directly (mirroring how the enrollment flow drives
// EnrollmentService.ValidateAndConsume directly): the encrypted-key columns are
// stored as opaque strings, exactly as the handler stores them. The container DB
// wired by newIntegrationGateway is the only mock-free dependency.
func TestFlowWireGuard(t *testing.T) {
	g, db := newIntegrationGateway(t)
	ctx := context.Background()

	const (
		agentID    = "wg-flow-agent-01"
		ifaceName  = "wgflow0"
		ifaceRole  = "overlay_providers"
		ifaceMode  = "client" // overlay_providers is outgoing-only (client mode, no listen_port)
		ifaceAddr  = "10.99.240.1/24"
		listenPort = 0 // client mode MUST NOT set a listen_port
	)

	// Seed an agent_configurations row so validateSubnetNotLocalForAgent reads a
	// real (empty local_subnets) row rather than its missing-row best-effort
	// fast path. wireguard_interfaces has no FK to agent_configurations, so this
	// is for validator realism / parity with the IPSec flow.
	if _, err := db.ExecContext(ctx,
		`INSERT INTO agent_configurations (agent_id, agent_hostname) VALUES ($1, $2)`,
		agentID, "wg-flow-host",
	); err != nil {
		t.Fatalf("seed agent_configurations: %v", err)
	}

	// Register an in-memory agent for parity with the IPSec flow. The
	// overlay_providers create branch is DB-only and never dispatches to it
	// (no live socket is attached). The zero-value agentsMutex is usable.
	g.agents = map[string]*AgentConnection{
		agentID: {ID: agentID, Authenticated: true},
	}

	// ---- Step 1: create a WireGuard interface via the real HTTP handler ------
	createBody, err := json.Marshal(InterfaceCreateRequest{
		AgentID:       agentID,
		InterfaceName: ifaceName,
		InterfaceRole: ifaceRole,
		InterfaceMode: ifaceMode,
		ListenPort:    listenPort,
		Address:       []string{ifaceAddr},
		// PrivateKey omitted on purpose -> handler auto-generates the keypair
		// (pure curve25519, no agent), so public_key (NOT NULL) is populated.
	})
	if err != nil {
		t.Fatalf("marshal create request: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/interfaces", bytes.NewReader(createBody))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	g.HandleCreateInterface(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("create interface: expected status %d, got %d (body: %s)", http.StatusCreated, rr.Code, rr.Body.String())
	}

	// ---- Step 2: assert the real wireguard_interfaces row --------------------
	var (
		ifaceID                                     int
		dbAgentID, dbName, dbRole, dbMode, dbStatus string
		dbAddress, dbPublicKey                      string
		dbListenPort                                sql.NullInt64
		dbAutostart                                 bool
	)
	if err := db.QueryRowContext(ctx,
		`SELECT id, agent_id, interface_name,
		        COALESCE(interface_role, ''), COALESCE(interface_mode, ''),
		        status, COALESCE(address, ''), public_key, listen_port, autostart
		   FROM wireguard_interfaces
		  WHERE agent_id = $1 AND interface_name = $2`,
		agentID, ifaceName,
	).Scan(&ifaceID, &dbAgentID, &dbName, &dbRole, &dbMode, &dbStatus, &dbAddress, &dbPublicKey, &dbListenPort, &dbAutostart); err != nil {
		t.Fatalf("read created wireguard_interface from DB: %v", err)
	}
	if ifaceID == 0 {
		t.Fatalf("created interface missing id")
	}
	if dbAgentID != agentID || dbName != ifaceName {
		t.Fatalf("DB identity mismatch: agent_id=%q name=%q", dbAgentID, dbName)
	}
	if dbRole != ifaceRole {
		t.Fatalf("DB interface_role: expected %q, got %q", ifaceRole, dbRole)
	}
	if dbMode != ifaceMode {
		t.Fatalf("DB interface_mode: expected %q, got %q", ifaceMode, dbMode)
	}
	// HandleCreateInterface persists status='active'.
	if dbStatus != "active" {
		t.Fatalf("DB status: expected %q, got %q", "active", dbStatus)
	}
	if dbAddress != ifaceAddr {
		t.Fatalf("DB address: expected %q, got %q", ifaceAddr, dbAddress)
	}
	// client mode -> listen_port left at 0 by the request; the column is nullable
	// but the upsert binds the int 0.
	if dbListenPort.Valid && dbListenPort.Int64 != 0 {
		t.Fatalf("DB listen_port: expected 0/NULL, got %d", dbListenPort.Int64)
	}
	// Auto-generated keypair must have populated the NOT NULL public_key column.
	if dbPublicKey == "" {
		t.Fatalf("DB public_key is empty -- keypair auto-generation did not persist")
	}
	// All new interfaces get autostart=true (SetInterfaceAutostartByName).
	if !dbAutostart {
		t.Fatalf("DB autostart: expected true for a freshly created interface")
	}

	// ---- Step 3: add a peer via the real repository persistence call ---------
	// generateWGKeyPair is the same pure-curve25519 generator the gateway uses;
	// the peer public key is real. The encrypted-key columns are opaque blobs
	// here (the agent keypair-gen + agentKeyManager encryption legs are skipped,
	// see the function doc) -- we store deterministic placeholders the way the
	// handler stores its ciphertext.
	_, peerPubKey, err := generateWGKeyPair()
	if err != nil {
		t.Fatalf("generate peer keypair: %v", err)
	}

	const (
		peerName       = "wg-flow-peer-01"
		peerAllowedIPs = "10.99.240.5/32"
		peerKeepalive  = 25
		peerType       = "client"
	)

	var peerID int
	if err := repository.NewWireGuardSQL(db).InsertPeerWithObfuscationRow(ctx,
		ifaceID,                  // interfaceID (FK -> wireguard_interfaces.id)
		peerPubKey,               // publicKey
		peerName,                 // peerName
		"wgflow-psk-ciphertext",  // presharedKeyEncrypted (opaque -- agent encrypt skipped)
		peerAllowedIPs,           // allowedIPs
		peerKeepalive,            // persistentKeepalive
		peerType,                 // peerType
		"wgflow-priv-ciphertext", // privateKeyEncrypted (opaque -- agent encrypt skipped)
		"aes-256-gcm",            // encryptionMethod
		nil,                      // obfuscationOverrides -> SQL NULL (vanilla WG)
	).Scan(&peerID); err != nil {
		t.Fatalf("insert wireguard peer: %v", err)
	}
	if peerID == 0 {
		t.Fatalf("inserted peer missing id")
	}

	// ---- Step 4: assert the real wireguard_peers row -------------------------
	var (
		dbPeerIfaceID, dbPeerKeepalive int
		dbPeerPubKey, dbPeerName       string
		dbPeerAllowedIPs, dbPeerType   string
	)
	if err := db.QueryRowContext(ctx,
		`SELECT interface_id, public_key, COALESCE(peer_name, ''), allowed_ips,
		        COALESCE(persistent_keepalive, 0), COALESCE(peer_type, '')
		   FROM wireguard_peers WHERE id = $1`,
		peerID,
	).Scan(&dbPeerIfaceID, &dbPeerPubKey, &dbPeerName, &dbPeerAllowedIPs, &dbPeerKeepalive, &dbPeerType); err != nil {
		t.Fatalf("read created wireguard_peer from DB: %v", err)
	}
	if dbPeerIfaceID != ifaceID {
		t.Fatalf("DB peer interface_id: expected %d, got %d", ifaceID, dbPeerIfaceID)
	}
	if dbPeerPubKey != peerPubKey {
		t.Fatalf("DB peer public_key: expected %q, got %q", peerPubKey, dbPeerPubKey)
	}
	if dbPeerName != peerName {
		t.Fatalf("DB peer peer_name: expected %q, got %q", peerName, dbPeerName)
	}
	if dbPeerAllowedIPs != peerAllowedIPs {
		t.Fatalf("DB peer allowed_ips: expected %q, got %q", peerAllowedIPs, dbPeerAllowedIPs)
	}
	if dbPeerKeepalive != peerKeepalive {
		t.Fatalf("DB peer persistent_keepalive: expected %d, got %d", peerKeepalive, dbPeerKeepalive)
	}
	if dbPeerType != peerType {
		t.Fatalf("DB peer peer_type: expected %q, got %q", peerType, dbPeerType)
	}

	// Sanity: exactly one peer is attached to the interface.
	var peerCount int
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM wireguard_peers WHERE interface_id = $1`,
		ifaceID,
	).Scan(&peerCount); err != nil {
		t.Fatalf("count wireguard_peers for interface: %v", err)
	}
	if peerCount != 1 {
		t.Fatalf("expected exactly 1 peer for interface %d, got %d", ifaceID, peerCount)
	}
}

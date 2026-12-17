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
)

// TestFlowIPSec drives the IPSec interface create -> persist critical flow
// end-to-end against a REAL PostgreSQL container (no sqlmock):
//
//  1. CREATE INTERFACE -- via the real HTTP handler HandleCreateIPSecInterface
//     (JSON decode -> services.ValidateIPSecInterfaceCreate ->
//     DefaultIPSecInterfaceFields -> GetAgentByID gate -> duplicate-name check
//     -> validateIPSecSanity -> validateSubnetAvailable /
//     validateSubnetNotLocalForAgent -> validateIPSecPortAvailable ->
//     createIPSecInterface, which runs the real
//     repository.NewIPSecSQL().InsertInterfaceRow 36-column INSERT ...
//     RETURNING and re-loads the row via the heavy GetInterfaceRowByID join).
//  2. ASSERT (HTTP)   -- the 201 response body carries the persisted interface
//     with the role/mode derived from interface_type/ike_version and the
//     defaulted listen_port.
//  3. ASSERT (DB)     -- query ipsec_interfaces directly and confirm the row
//     landed with the expected agent_id, name, type, derived role/mode,
//     listen_port, auth_method, virtual_ip_pool, status='inactive', and the
//     control-event audit row in ipsec_control_events.
//  4. CONFLICT        -- re-POST the same name and confirm the real
//     duplicate-name check returns 409.
//
// This exercises the real handler -> service -> repository -> SQL path. The
// agent-side leg (the ipsec_start_interface / swanctl deploy over the agent
// WebSocket) is deliberately NOT exercised: interface CREATE is DB-only by
// design (the swanctl config deploys on a separate start command), and the
// handler's only agent dependency is the GetAgentByID "is it connected?" gate.
// We satisfy that gate by registering an in-memory AgentConnection (no live
// socket); no command is ever dispatched to it on the create path. The
// container DB wired by newIntegrationGateway is the only mock-free dependency.
//
// auth_method is "psk" with no PSK supplied on purpose: that keeps the flow on
// the pure DB-persistence path and avoids both the pubkey auto-PKI branch
// (crypto + cert deploy over WS) and the PSK-encryption branch (agentKeyManager,
// which the minimal harness does not wire).
func TestFlowIPSec(t *testing.T) {
	g, db := newIntegrationGateway(t)
	ctx := context.Background()

	const (
		agentID  = "ipsec-flow-agent-01"
		ifaceNam = "ipsec-flow-0"
		vipPool  = "10.99.250.0/24"
	)

	// Seed an agent_configurations row so validateSubnetNotLocalForAgent reads a
	// real (empty local_subnets) row rather than its missing-row fast path, and
	// so the auto-created VPN-network side effect has a real agent to reference.
	if _, err := db.ExecContext(ctx,
		`INSERT INTO agent_configurations (agent_id, agent_hostname) VALUES ($1, $2)`,
		agentID, "ipsec-flow-host",
	); err != nil {
		t.Fatalf("seed agent_configurations: %v", err)
	}

	// Register an in-memory agent so the handler's GetAgentByID "connected?" gate
	// passes. No live WebSocket is attached: the start the create attempts
	// for an autostart interface fails, which the create reports as a warning. The fresh Gateway's
	// agentsMutex is already a usable zero-value RWMutex.
	g.agents = map[string]*AgentConnection{
		agentID: {ID: agentID, Authenticated: true},
	}

	// ---- Step 1: create an IPSec interface via the real HTTP handler ---------
	createBody, err := json.Marshal(CreateIPSecInterfaceRequest{
		AgentID:       agentID,
		InterfaceName: ifaceNam,
		InterfaceType: "roadwarrior",
		AuthMethod:    "psk",
		// With autostart the create stores the interface and then tries to
		// start it on the site; with this connection-less site the start
		// fails and the interface is still created (201 with a warning).
		// Without autostart the create first records "autostart off" on the
		// site and refuses (409 site_offline) when it cannot (0.9.5.210).
		Autostart:     true,
		VirtualIPPool: strPtr(vipPool),
		// dynamic remote_ts keeps validateIPSecSanity happy: a roadwarrior with
		// start_action=trap (the agent default) must not install a catch-all
		// 0.0.0.0/0 xfrm policy. This is the canonical roadwarrior server shape.
		RemoteTS: []string{"dynamic"},
	})
	if err != nil {
		t.Fatalf("marshal create request: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/interfaces", bytes.NewReader(createBody))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	g.HandleCreateIPSecInterface(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("create interface: expected status %d, got %d (body: %s)", http.StatusCreated, rr.Code, rr.Body.String())
	}

	var created IPSecInterfaceResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created interface: %v (body: %s)", err, rr.Body.String())
	}
	if created.ID == 0 {
		t.Fatalf("created interface missing id: %+v", created)
	}

	// ---- Step 2: assert the HTTP response reflects derived/defaulted fields --
	if created.AgentID != agentID {
		t.Fatalf("response agent_id: expected %q, got %q", agentID, created.AgentID)
	}
	if created.InterfaceName != ifaceNam {
		t.Fatalf("response interface_name: expected %q, got %q", ifaceNam, created.InterfaceName)
	}
	// roadwarrior -> server role (derived in createIPSecInterface).
	if created.InterfaceRole != "server" {
		t.Fatalf("response interface_role: expected derived %q, got %q", "server", created.InterfaceRole)
	}
	// ike_version defaulted to 2 -> ikev2 mode.
	if created.InterfaceMode != "ikev2" {
		t.Fatalf("response interface_mode: expected derived %q, got %q", "ikev2", created.InterfaceMode)
	}
	// listen_port defaulted to 500.
	if created.ListenPort != 500 {
		t.Fatalf("response listen_port: expected defaulted 500, got %d", created.ListenPort)
	}

	// ---- Step 3: assert the real DB row ------------------------------------
	var (
		dbAgentID, dbName, dbType, dbRole, dbMode, dbAuth, dbStatus string
		dbListenPort                                                int
		dbVIPPool                                                   sql.NullString
	)
	if err := db.QueryRowContext(ctx,
		`SELECT agent_id, interface_name, interface_type, interface_role, interface_mode,
		        auth_method, status, listen_port, virtual_ip_pool::text
		   FROM ipsec_interfaces WHERE id = $1`,
		created.ID,
	).Scan(&dbAgentID, &dbName, &dbType, &dbRole, &dbMode, &dbAuth, &dbStatus, &dbListenPort, &dbVIPPool); err != nil {
		t.Fatalf("read created ipsec_interface from DB: %v", err)
	}
	if dbAgentID != agentID || dbName != ifaceNam {
		t.Fatalf("DB identity mismatch: agent_id=%q name=%q", dbAgentID, dbName)
	}
	if dbType != "roadwarrior" {
		t.Fatalf("DB interface_type: expected %q, got %q", "roadwarrior", dbType)
	}
	if dbRole != "server" {
		t.Fatalf("DB interface_role: expected %q, got %q", "server", dbRole)
	}
	if dbMode != "ikev2" {
		t.Fatalf("DB interface_mode: expected %q, got %q", "ikev2", dbMode)
	}
	if dbAuth != "psk" {
		t.Fatalf("DB auth_method: expected %q, got %q", "psk", dbAuth)
	}
	// createIPSecInterface persists status='inactive' (swanctl deploy is a
	// separate start command -- see the skipped agent-side leg).
	if dbStatus != "inactive" {
		t.Fatalf("DB status: expected %q, got %q", "inactive", dbStatus)
	}
	if dbListenPort != 500 {
		t.Fatalf("DB listen_port: expected 500, got %d", dbListenPort)
	}
	// PostgreSQL normalises the cidr value (host bits already zeroed here).
	if !dbVIPPool.Valid || dbVIPPool.String != vipPool {
		t.Fatalf("DB virtual_ip_pool: expected %q, got %q (valid=%v)", vipPool, dbVIPPool.String, dbVIPPool.Valid)
	}

	// ---- Step 3b: the create handler's audit leg now lands a control-event row.
	// Regression guard for the fix: logIPSecControlEvent -> InsertControlEvent used
	// to INSERT non-existent columns (interface_name/action/success/details/...),
	// so every insert silently failed (swallowed as a warning) and no IPSec control
	// action was ever audited. It now writes the real ipsec_control_events schema
	// (agent_id, event_type, event_details jsonb, error_message, ip_address); the
	// "create" action maps to event_type 'interface_created'.
	var ctrlEvents int
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM ipsec_control_events WHERE agent_id = $1 AND event_type = 'interface_created'`,
		agentID,
	).Scan(&ctrlEvents); err != nil {
		t.Fatalf("query ipsec_control_events: %v", err)
	}
	if ctrlEvents < 1 {
		t.Fatalf("expected >=1 'interface_created' control-event row for agent %q, got %d", agentID, ctrlEvents)
	}

	// ---- Step 4: duplicate name is rejected by the real duplicate check -----
	dupReq := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/interfaces", bytes.NewReader(createBody))
	dupReq.Header.Set("Content-Type", "application/json")
	dupRR := httptest.NewRecorder()

	g.HandleCreateIPSecInterface(dupRR, dupReq)

	if dupRR.Code != http.StatusConflict {
		t.Fatalf("duplicate create: expected status %d, got %d (body: %s)", http.StatusConflict, dupRR.Code, dupRR.Body.String())
	}

	// Sanity: still exactly one row with that name -- the conflict path did not
	// insert a second.
	var rowCount int
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM ipsec_interfaces WHERE agent_id = $1 AND interface_name = $2`,
		agentID, ifaceNam,
	).Scan(&rowCount); err != nil {
		t.Fatalf("count ipsec_interfaces by name: %v", err)
	}
	if rowCount != 1 {
		t.Fatalf("expected exactly 1 ipsec_interfaces row for %q, got %d", ifaceNam, rowCount)
	}
}

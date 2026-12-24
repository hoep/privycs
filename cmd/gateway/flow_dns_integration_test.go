//go:build integration

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestFlowDNS drives the global-DNS-settings update -> persist -> per-agent
// propagation critical flow end-to-end against a REAL PostgreSQL container
// (no sqlmock):
//
//  1. UPDATE SETTINGS -- via the real HTTP handler
//     GlobalDNSSettingsAPIHandler.HandleUpdateGlobalDNSSettings (JSON decode ->
//     UpdateGlobalDNSSettings, which validates domain suffixes / coredns_port /
//     bind_mode / internal_dns_records, marshals the JSONB columns, and runs the
//     real repository.NewGlobalDNSSettingsSQL().UpsertSettings singleton upsert)
//     followed by the real PropagatePortAndBindMode UPDATE that pushes the new
//     coredns_port + bind_mode down onto every per-agent dns_configurations row.
//  2. ASSERT (DB)     -- read the global_dns_settings singleton (id=1) directly
//     and confirm the upserted domain_suffix, domain_suffixes JSONB,
//     internal_dns_records JSONB, coredns_port and bind_mode landed; then read
//     the seeded dns_configurations row back and confirm the propagation UPDATE
//     overwrote its coredns_port + bind_mode with the global values.
//  3. ROUND-TRIP      -- read the settings back through the real
//     GetGlobalDNSSettings reader and confirm the JSONB columns deserialize to
//     the values we wrote (records + suffixes survive the marshal/unmarshal
//     round-trip).
//  4. VALIDATION      -- re-PUT with an invalid bind_mode and confirm the real
//     UpdateGlobalDNSSettings validation rejects it with 400 and the persisted
//     singleton is unchanged.
//
// This exercises the real handler -> db-layer -> repository -> SQL path. The
// agent-side leg is deliberately NOT exercised: on a successful update the
// handler fans out three async goroutines (triggerDNSResyncToAllAgents,
// syncServiceDNSToAllAgents, rebuildWebPKINginx) to push the new CoreDNS config
// to connected agents over the WebSocket. We leave g.agents empty (nil map), so
// every fan-out loop iterates zero agents and dispatches nothing -- the
// dns_config_sync command never leaves the gateway. Settings persistence +
// per-agent DB propagation is synchronous inside the handler and committed
// before it returns, so all assertions read the already-persisted rows. The
// container DB wired by newIntegrationGateway is the only mock-free dependency.
func TestFlowDNS(t *testing.T) {
	g, db := newIntegrationGateway(t)
	ctx := context.Background()

	// The handler's async fan-out (triggerDNSResyncToAllAgents /
	// syncServiceDNSToAllAgents) ranges over g.agents. Pin it empty so the
	// skipped agent leg dispatches nothing; the fresh Gateway's agentsMutex is a
	// usable zero-value RWMutex.
	g.agents = map[string]*AgentConnection{}

	const (
		dnsFlowAgentID  = "dns-flow-agent-01"
		dnsFlowSuffix   = "dnsflow.internal"
		dnsFlowSuffix2  = "dnsflow.lan"
		dnsFlowPort     = 5300
		dnsFlowBindMode = "veth"
	)

	// Seed an agent + a per-agent dns_configurations row so the propagation
	// UPDATE (UPDATE dns_configurations SET coredns_port=.., bind_mode=..) has a
	// real row to overwrite. The seed values differ from the global ones we PUT
	// so the assertion proves propagation actually ran. (There is no FK on
	// dns_configurations.agent_id, only a UNIQUE; the agent_configurations row is
	// seeded for realism, matching the sibling flow tests.)
	if _, err := db.ExecContext(ctx,
		`INSERT INTO agent_configurations (agent_id, agent_hostname) VALUES ($1, $2)`,
		dnsFlowAgentID, "dns-flow-host",
	); err != nil {
		t.Fatalf("seed agent_configurations: %v", err)
	}
	if _, err := db.ExecContext(ctx,
		`INSERT INTO dns_configurations (agent_id, coredns_port, bind_mode) VALUES ($1, $2, $3)`,
		dnsFlowAgentID, 53, "all",
	); err != nil {
		t.Fatalf("seed dns_configurations: %v", err)
	}

	// ---- Step 1: update global DNS settings via the real HTTP handler --------
	handler := NewGlobalDNSSettingsAPIHandler(g.dbManager.GetDB, g)

	updateBody, err := json.Marshal(GlobalDNSSettings{
		DomainSuffixes: []string{dnsFlowSuffix, dnsFlowSuffix2},
		InternalDNSRecords: []InternalDNSRecord{
			{Hostname: "gateway", IP: "10.100.10.150", Type: "A", Domain: dnsFlowSuffix},
			{Hostname: "vault", IP: "10.100.10.200", Type: "A", Domain: dnsFlowSuffix2},
		},
		CoreDNSPort:            dnsFlowPort,
		BindMode:               dnsFlowBindMode,
		UpstreamForwardEnabled: true,
		UpstreamForwardServers: []string{"10.100.10.8", "10.100.11.8"},
	})
	if err != nil {
		t.Fatalf("marshal update request: %v", err)
	}

	req := httptest.NewRequest(http.MethodPut, "/api/v1/settings/dns", bytes.NewReader(updateBody))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	handler.HandleUpdateGlobalDNSSettings(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("update settings: expected status %d, got %d (body: %s)", http.StatusOK, rr.Code, rr.Body.String())
	}
	var updateResp struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &updateResp); err != nil {
		t.Fatalf("decode update response: %v (body: %s)", err, rr.Body.String())
	}
	if !updateResp.Success {
		t.Fatalf("update response success=false (body: %s)", rr.Body.String())
	}

	// ---- Step 2a: assert the singleton row landed in the real DB -------------
	var (
		dbSuffix       string
		dbSuffixesJSON []byte
		dbRecordsJSON  []byte
		dbPort         int
		dbBindMode     string
		dbUpstreamOn   bool
	)
	if err := db.QueryRowContext(ctx,
		`SELECT domain_suffix, domain_suffixes, internal_dns_records,
		        coredns_port, bind_mode, upstream_forward_enabled
		   FROM global_dns_settings WHERE id = 1`,
	).Scan(&dbSuffix, &dbSuffixesJSON, &dbRecordsJSON, &dbPort, &dbBindMode, &dbUpstreamOn); err != nil {
		t.Fatalf("read global_dns_settings singleton: %v", err)
	}
	// domain_suffix is kept in sync with the first suffix for backward compat.
	if dbSuffix != dnsFlowSuffix {
		t.Fatalf("DB domain_suffix: expected %q, got %q", dnsFlowSuffix, dbSuffix)
	}
	if dbPort != dnsFlowPort {
		t.Fatalf("DB coredns_port: expected %d, got %d", dnsFlowPort, dbPort)
	}
	if dbBindMode != dnsFlowBindMode {
		t.Fatalf("DB bind_mode: expected %q, got %q", dnsFlowBindMode, dbBindMode)
	}
	if !dbUpstreamOn {
		t.Fatalf("DB upstream_forward_enabled: expected true, got false")
	}

	var dbSuffixes []string
	if err := json.Unmarshal(dbSuffixesJSON, &dbSuffixes); err != nil {
		t.Fatalf("unmarshal domain_suffixes JSONB: %v (raw: %s)", err, string(dbSuffixesJSON))
	}
	if len(dbSuffixes) != 2 || dbSuffixes[0] != dnsFlowSuffix || dbSuffixes[1] != dnsFlowSuffix2 {
		t.Fatalf("DB domain_suffixes: expected [%q %q], got %v", dnsFlowSuffix, dnsFlowSuffix2, dbSuffixes)
	}

	var dbRecords []InternalDNSRecord
	if err := json.Unmarshal(dbRecordsJSON, &dbRecords); err != nil {
		t.Fatalf("unmarshal internal_dns_records JSONB: %v (raw: %s)", err, string(dbRecordsJSON))
	}
	if len(dbRecords) != 2 {
		t.Fatalf("DB internal_dns_records: expected 2 rows, got %d (%v)", len(dbRecords), dbRecords)
	}
	if dbRecords[0].Hostname != "gateway" || dbRecords[0].IP != "10.100.10.150" || dbRecords[0].Domain != dnsFlowSuffix {
		t.Fatalf("DB internal_dns_records[0] mismatch: %+v", dbRecords[0])
	}
	if dbRecords[1].Hostname != "vault" || dbRecords[1].Domain != dnsFlowSuffix2 {
		t.Fatalf("DB internal_dns_records[1] mismatch: %+v", dbRecords[1])
	}

	// ---- Step 2b: assert the per-agent propagation UPDATE overwrote the row ---
	// HandleUpdateGlobalDNSSettings runs PropagatePortAndBindMode synchronously
	// after the upsert; the seeded row started at port=53 bind_mode='all'.
	var cfgPort int
	var cfgBindMode string
	if err := db.QueryRowContext(ctx,
		`SELECT coredns_port, bind_mode FROM dns_configurations WHERE agent_id = $1`,
		dnsFlowAgentID,
	).Scan(&cfgPort, &cfgBindMode); err != nil {
		t.Fatalf("read dns_configurations for %q: %v", dnsFlowAgentID, err)
	}
	if cfgPort != dnsFlowPort {
		t.Fatalf("propagated dns_configurations.coredns_port: expected %d, got %d", dnsFlowPort, cfgPort)
	}
	if cfgBindMode != dnsFlowBindMode {
		t.Fatalf("propagated dns_configurations.bind_mode: expected %q, got %q", dnsFlowBindMode, cfgBindMode)
	}

	// ---- Step 3: round-trip through the real GetGlobalDNSSettings reader ------
	loaded, err := GetGlobalDNSSettings(ctx, g.dbManager.GetDB())
	if err != nil {
		t.Fatalf("GetGlobalDNSSettings round-trip: %v", err)
	}
	if loaded.DomainSuffix != dnsFlowSuffix {
		t.Fatalf("round-trip domain_suffix: expected %q, got %q", dnsFlowSuffix, loaded.DomainSuffix)
	}
	if loaded.CoreDNSPort != dnsFlowPort || loaded.BindMode != dnsFlowBindMode {
		t.Fatalf("round-trip port/bind: expected %d/%q, got %d/%q",
			dnsFlowPort, dnsFlowBindMode, loaded.CoreDNSPort, loaded.BindMode)
	}
	if len(loaded.InternalDNSRecords) != 2 {
		t.Fatalf("round-trip internal_dns_records: expected 2, got %d", len(loaded.InternalDNSRecords))
	}
	if len(loaded.DomainSuffixes) != 2 {
		t.Fatalf("round-trip domain_suffixes: expected 2, got %d", len(loaded.DomainSuffixes))
	}

	// ---- Step 4: an invalid bind_mode is rejected by the real validation -----
	badBody, err := json.Marshal(GlobalDNSSettings{
		DomainSuffixes: []string{dnsFlowSuffix},
		CoreDNSPort:    dnsFlowPort,
		BindMode:       "not-a-valid-mode",
	})
	if err != nil {
		t.Fatalf("marshal invalid request: %v", err)
	}
	badReq := httptest.NewRequest(http.MethodPut, "/api/v1/settings/dns", bytes.NewReader(badBody))
	badReq.Header.Set("Content-Type", "application/json")
	badRR := httptest.NewRecorder()

	handler.HandleUpdateGlobalDNSSettings(badRR, badReq)

	if badRR.Code != http.StatusBadRequest {
		t.Fatalf("invalid update: expected status %d, got %d (body: %s)", http.StatusBadRequest, badRR.Code, badRR.Body.String())
	}

	// The rejected update must not have mutated the persisted singleton.
	var afterBadBind string
	if err := db.QueryRowContext(ctx,
		`SELECT bind_mode FROM global_dns_settings WHERE id = 1`,
	).Scan(&afterBadBind); err != nil {
		t.Fatalf("re-read singleton after rejected update: %v", err)
	}
	if afterBadBind != dnsFlowBindMode {
		t.Fatalf("singleton bind_mode changed by a rejected update: expected %q, got %q", dnsFlowBindMode, afterBadBind)
	}
}

// The DNS settings of a fresh installation can be saved as they are read.
func TestFreshGlobalDNSSettingsCanBeSaved(t *testing.T) {
	_, db := newIntegrationGateway(t)
	ctx := context.Background()
	settings, err := GetGlobalDNSSettings(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if err := UpdateGlobalDNSSettings(ctx, db, settings); err != nil {
		t.Errorf("fresh settings are refused: %v", err)
	}
	if _, err := db.Exec(`UPDATE global_dns_settings SET coredns_port = DEFAULT`); err != nil {
		t.Fatal(err)
	}
	if settings, err = GetGlobalDNSSettings(ctx, db); err != nil {
		t.Fatal(err)
	}
	if err := UpdateGlobalDNSSettings(ctx, db, settings); err != nil {
		t.Errorf("the column default is refused: %v", err)
	}
}

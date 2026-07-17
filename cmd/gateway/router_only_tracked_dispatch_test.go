package main

// Proof tests for WAVE 5: the three router-only declarative pushes
// (dns.blocklist.config, tcp.tunnels.sync, service.dns.sync) migrated onto the
// tracked/DLQ path.
//
// What this file must prove, per the contract:
//   - the tracked row is persisted BEFORE the command leaves the gateway;
//   - a blacklisted type is NOT enqueued to the DLQ on timeout, while a retryable
//     one IS;
//   - each retryable mutating type's fence HOLDS on fresh intent and REFUSES on
//     stale intent;
//   - the wiring is complete on all six points, so nothing is half-wired.
//
// Unique prefix for all helpers/tests in this file: rot*.

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// ---------------------------------------------------------------------------
// Wiring completeness
// ---------------------------------------------------------------------------

func rotWave5TrackedTypes() []CommandType {
	return []CommandType{
		CommandTypeDNSBlocklistConfig,
		CommandTypeTCPTunnelsSync,
		CommandTypeServiceDNSSync,
	}
}

// The half-wiring guard. A dispatch site that sends a type the allowlist does not
// contain is REJECTED at runtime -- the push simply stops working, and only in
// production. This is the gateway half of the six-point contract; the agent half
// is pinned by TestWave5BridgeEntriesResolveToRealHandlers.
func TestRotWave5TypesAreFullyRegistered(t *testing.T) {
	ordered := make(map[CommandType]bool, len(TrackedCommandTypes()))
	for _, commandType := range TrackedCommandTypes() {
		ordered[commandType] = true
	}

	for _, commandType := range rotWave5TrackedTypes() {
		t.Run(string(commandType), func(t *testing.T) {
			if !IsTrackedCommandType(commandType) {
				t.Fatalf("%s is not on the tracked allowlist: DispatchTrackedCommand "+
					"would reject every dispatch of it at runtime", commandType)
			}
			if !ordered[commandType] {
				t.Fatalf("%s is in trackedCommandTypes but missing from the ordered "+
					"TrackedCommandTypes() slice, so it is invisible to API discovery", commandType)
			}
			// Each reconciles real host state (a dnsmasq restart, a listener rebind per
			// tunnel, a zone-file rewrite plus a systemctl reload), so none may sit on
			// the bare 30s default and manufacture a false timed_out for a push that is
			// still landing.
			if got := ExecutionTimeoutMsFor(commandType); got <= DefaultExecutionTimeoutMs {
				t.Fatalf("%s has execution budget %dms (<= the %dms default): a healthy, "+
					"still-running push would be reported timed_out",
					commandType, got, DefaultExecutionTimeoutMs)
			}
			// Fails closed on the classification: exactly one of retryable / refused.
			retryable := dlqRetryableCommandTypes[commandType]
			refused := dlqNeverRetryCommandTypes[commandType] || dlqRollbackOwnedCommandTypes[commandType]
			if retryable == refused {
				t.Fatalf("%s is classified neither exactly retryable nor exactly refused "+
					"(retryable=%v refused=%v): its replay safety was never decided",
					commandType, retryable, refused)
			}
		})
	}
}

// RULE C, as an executable invariant: never register what you do not dispatch.
//
// tcp_tunnel_config_sync was evaluated for this wave and REJECTED -- its handler
// has no args gate, so an empty payload reads `enabled` as false and STOPS a
// running tunnel. Because trackedCommandTypes is what gates the routed admin
// endpoint POST /api/v1/commands, registering the type ALONE would have made that
// handler admin-reachable. A previous wave shipped exactly this bug, so the
// skipped candidate is pinned as absent EVERYWHERE, not merely unbridged.
func TestRotSkippedCandidatesAreRegisteredNowhere(t *testing.T) {
	skipped := map[CommandType]string{
		"tcp.tunnel.config.sync": "its agent handler has no args gate: an empty payload " +
			"reads enabled=false and stops a running tunnel",
		"posture.config":      "a broadcast fan-out with no per-agent persisted desired state",
		"traffic.flow.config": "a broadcast fan-out with no per-agent persisted desired state",
		"config.updated":      "already has its own two-phase-commit outcome protocol (reportActualState)",
	}

	for commandType, why := range skipped {
		if trackedCommandTypes[commandType] {
			t.Errorf("%s is on the tracked allowlist but was SKIPPED (%s). Registration alone "+
				"makes it admin-reachable through POST /api/v1/commands", commandType, why)
		}
		if dlqRetryableCommandTypes[commandType] || dlqNeverRetryCommandTypes[commandType] {
			t.Errorf("%s was skipped but carries a DLQ classification (%s): add NOTHING for a "+
				"type you do not dispatch", commandType, why)
		}
		if _, ok := commandExecutionTimeoutsMs[commandType]; ok {
			t.Errorf("%s was skipped but carries an execution timeout (%s)", commandType, why)
		}
	}
}

// ---------------------------------------------------------------------------
// Persist BEFORE dispatch
// ---------------------------------------------------------------------------

// The headline of the wave for the blocklist: the push was fire-and-forget, so a
// lost one left ad/malware filtering OFF while the API had already answered 200.
// The row must exist BEFORE the command leaves the gateway -- that ordering is
// the FK precondition for any dead-lettering.
func TestRotDNSBlocklistDispatchPersistsTrackedRow(t *testing.T) {
	g, mock := ctdGateway(t)
	mock.ExpectExec(`INSERT INTO commands`).WillReturnResult(sqlmock.NewResult(1, 1))
	commandCh := make(chan GatewayMessage, 1)
	// dispatchCommandToAgent resolves through GetAgentByID, which matches on the ID
	// FIELD -- not the map key. They must agree or nothing is dispatched.
	g.agents["agent-1"] = &AgentConnection{ID: "agent-1", commandChannel: commandCh}

	g.PushDNSBlocklistConfigToAgent(context.Background(), "agent-1", &DNSBlocklistConfig{
		AgentID:          "agent-1",
		Enabled:          true,
		Sources:          "stevenblack",
		UpdateFrequency:  "1d",
		CustomSources:    "https://example.test/list.txt",
		AllowlistDomains: "example.com",
	})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("the blocklist push was not persisted before dispatch: %v", err)
	}

	select {
	case msg := <-commandCh:
		if msg.Data["command_type"] != string(CommandTypeDNSBlocklistConfig) {
			t.Fatalf("dispatched command_type = %v, want %s",
				msg.Data["command_type"], CommandTypeDNSBlocklistConfig)
		}
		// command_id is what routes this to the agent's acknowledging handler (and on
		// to dns_blocklist_config) instead of the legacy fire-and-forget router.
		if msg.Data["command_id"] == nil || msg.Data["command_id"] == "" {
			t.Fatal("dispatched message carries no command_id: the agent would not track it")
		}
		payload, ok := msg.Data["payload"].(map[string]interface{})
		if !ok {
			t.Fatalf("payload has unexpected shape: %T", msg.Data["payload"])
		}
		// The agent reads the fields under "config" with the blocklist_* spelling. A
		// wrong key here makes the agent see "no recognized fields" and reject the push.
		cfg, ok := payload["config"].(map[string]interface{})
		if !ok {
			t.Fatalf("payload carries no config object: %v", payload)
		}
		if cfg["blocklist_enabled"] != true {
			t.Fatalf("blocklist_enabled = %v, want true", cfg["blocklist_enabled"])
		}
		if cfg["blocklist_sources"] != "stevenblack" {
			t.Fatalf("blocklist_sources = %v, want stevenblack", cfg["blocklist_sources"])
		}
	default:
		t.Fatal("nothing was dispatched to the agent")
	}
}

// The tunnels push is a full-state RECONCILE: the agent stops every tunnel absent
// from the list. So the row must exist before it leaves, and the payload must
// carry the enabled-only projection the agent (and the fence) expect.
func TestRotTCPTunnelsDispatchPersistsTrackedRow(t *testing.T) {
	g, mock := ctdGateway(t)
	// GetTCPTunnels reads first, then the tracked dispatch persists.
	mock.ExpectQuery(`FROM tcp_tunnels`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "agent_id", "interface_id", "interface_name",
			"tcp_port", "wg_port", "enabled", "created_at", "updated_at",
		}).AddRow(1, "agent-1", 7, "wg0", 8443, 51820, true, time.Now(), time.Now()))
	mock.ExpectExec(`INSERT INTO commands`).WillReturnResult(sqlmock.NewResult(1, 1))

	commandCh := make(chan GatewayMessage, 1)
	g.agents["agent-1"] = &AgentConnection{ID: "agent-1", commandChannel: commandCh}

	g.pushTCPTunnelsToAgent("agent-1")

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("the tunnels push was not persisted before dispatch: %v", err)
	}

	select {
	case msg := <-commandCh:
		if msg.Data["command_type"] != string(CommandTypeTCPTunnelsSync) {
			t.Fatalf("dispatched command_type = %v, want %s",
				msg.Data["command_type"], CommandTypeTCPTunnelsSync)
		}
		if msg.Data["command_id"] == nil || msg.Data["command_id"] == "" {
			t.Fatal("dispatched message carries no command_id: the agent would not track it")
		}
		payload, ok := msg.Data["payload"].(map[string]interface{})
		if !ok {
			t.Fatalf("payload has unexpected shape: %T", msg.Data["payload"])
		}
		tunnels, ok := payload["tunnels"].([]interface{})
		if !ok {
			t.Fatalf("payload carries no tunnels array (the agent's gate rejects anything "+
				"that is not one): %v", payload)
		}
		if len(tunnels) != 1 {
			t.Fatalf("tunnels = %v, want exactly the one enabled tunnel", tunnels)
		}
	default:
		t.Fatal("nothing was dispatched to the agent")
	}
}

// A disabled tunnel is one the operator asked to tear down. It must NOT appear in
// the payload -- the agent stops every tunnel absent from the list, so the absence
// is what performs the teardown. An empty list is a legitimate desired state and
// must still marshal as [] (never null), or the agent's array gate rejects the very
// push that removes the last tunnel.
func TestRotTCPTunnelsPayloadOmitsDisabledAndKeepsEmptyArray(t *testing.T) {
	payload := tcpTunnelsCommandPayload([]TCPTunnel{
		{InterfaceName: "wg0", TCPPort: 8443, WGPort: 51820, Enabled: true},
		{InterfaceName: "wg1", TCPPort: 8444, WGPort: 51821, Enabled: false},
	})
	tunnels, ok := payload["tunnels"].([]map[string]interface{})
	if !ok {
		t.Fatalf("tunnels has unexpected shape: %T", payload["tunnels"])
	}
	if len(tunnels) != 1 || tunnels[0]["interface_name"] != "wg0" {
		t.Fatalf("payload must carry only the ENABLED tunnel, got %v", tunnels)
	}

	empty := tcpTunnelsCommandPayload(nil)
	emptyList, ok := empty["tunnels"].([]map[string]interface{})
	if !ok || emptyList == nil {
		t.Fatalf("an empty tunnel set must marshal as [] not null, got %#v", empty["tunnels"])
	}
	if len(emptyList) != 0 {
		t.Fatalf("empty tunnel set = %v, want []", emptyList)
	}
}

// ---------------------------------------------------------------------------
// DLQ classification: blacklisted vs retryable, proven against each other
// ---------------------------------------------------------------------------

// service.dns.sync is TRACKED but must never be auto-replayed: its payload is a
// derived aggregate over shared rows with no per-agent desired state and no
// version stamp, so replaying a stale one would silently revert split-DNS to an
// older view. It must NOT be enqueued on timeout.
func TestRotServiceDNSSyncIsBlacklistedNotEnqueued(t *testing.T) {
	if !dlqNeverRetryCommandTypes[CommandTypeServiceDNSSync] {
		t.Fatal("service.dns.sync must be on the DLQ blacklist")
	}
	if isDLQRetryableCommandType(CommandTypeServiceDNSSync) {
		t.Fatal("service.dns.sync must NOT be DLQ-retryable: a derived full-state snapshot " +
			"has no version stamp, so a replay cannot be told apart from a newer push")
	}

	g, mock := ctdGateway(t)
	ct := g.commandTracker
	ct.dlq = NewDeadLetterQueueManager(ct.db)

	cmd := NewCommand(CommandTypeServiceDNSSync,
		CommandPayload{"dns_entries": []interface{}{}, "domain_suffix": "privycs.internal"},
		"agent-1", "u-1", "admin")
	cmd.CreatedAt = time.Now().Add(-2 * time.Second) // past the 500ms ack deadline
	ct.addToCache(cmd)

	// Only the timed_out transition writes `commands`. There must be NO
	// dead_letter_queue INSERT; sqlmock fails ExpectationsWereMet on any unexpected
	// Exec, so an accidental enqueue fails this test.
	mock.ExpectExec(`UPDATE commands`).WillReturnResult(sqlmock.NewResult(0, 1))

	if err := ct.handleTimeout(context.Background(), cmd.ID); err != nil {
		t.Fatalf("handleTimeout: %v", err)
	}
	if cmd.GetState() != CommandStateTimedOut {
		t.Fatalf("state = %s, want timed_out", cmd.GetState())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("a blacklisted service DNS sync was enqueued to the DLQ (it must not be): %v", err)
	}
}

// The other half of the contrast: a RETRYABLE Wave-5 type IS enqueued on timeout.
// Without this, TestRotServiceDNSSyncIsBlacklistedNotEnqueued would also pass if
// the DLQ were broken for every type.
func TestRotDNSBlocklistIsRetryableAndIsEnqueued(t *testing.T) {
	if !isDLQRetryableCommandType(CommandTypeDNSBlocklistConfig) {
		t.Fatal("dns.blocklist.config must be DLQ-retryable")
	}

	g, mock := ctdGateway(t)
	ct := g.commandTracker
	ct.dlq = NewDeadLetterQueueManager(ct.db)

	cmd := NewCommand(CommandTypeDNSBlocklistConfig,
		dnsBlocklistCommandPayload(&DNSBlocklistConfig{
			AgentID: "agent-1", Enabled: true, Sources: "stevenblack", UpdateFrequency: "1d",
		}),
		"agent-1", "u-1", "admin")
	cmd.CreatedAt = time.Now().Add(-2 * time.Second)
	ct.addToCache(cmd)

	mock.ExpectExec(`UPDATE commands`).WillReturnResult(sqlmock.NewResult(0, 1))
	// The enqueue that must happen: a lost blocklist push is recoverable, and
	// nothing else recovers it (the blocklist is push-only, no reconciler).
	mock.ExpectExec(`INSERT INTO dead_letter_queue`).WillReturnResult(sqlmock.NewResult(1, 1))

	if err := ct.handleTimeout(context.Background(), cmd.ID); err != nil {
		t.Fatalf("handleTimeout: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("a retryable blocklist push was NOT enqueued to the DLQ: %v", err)
	}
}

// Every retryable Wave-5 type mutates, so every one of them must be fenced. This
// is the wave-local form of TestDLQMutatingRetryTypesAreFenced, pinned against the
// concrete list so adding a fourth retryable type without a fence fails here too.
func TestRotWave5RetryableTypesAreAllFenced(t *testing.T) {
	for _, commandType := range []CommandType{CommandTypeDNSBlocklistConfig, CommandTypeTCPTunnelsSync} {
		if !dlqRetryableCommandTypes[commandType] {
			t.Fatalf("%s is expected to be retryable in this wave", commandType)
		}
		if !dlqFencedCommandTypes[commandType] {
			t.Fatalf("%s is retryable and MUTATES but is not fenced: a replay would apply "+
				"intent that is minutes stale", commandType)
		}
		if dlqReadOnlyRetryCommandTypes[commandType] {
			t.Fatalf("%s is marked read-only, but it reconfigures the agent", commandType)
		}
	}
}

// ---------------------------------------------------------------------------
// The fences
// ---------------------------------------------------------------------------

func rotBlocklistRows(cfg *DNSBlocklistConfig) *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"enabled", "sources", "update_frequency", "custom_sources", "allowlist_domains",
	}).AddRow(cfg.Enabled, cfg.Sources, cfg.UpdateFrequency, cfg.CustomSources, cfg.AllowlistDomains)
}

// The blocklist fence: replay only while the queued payload still equals the row.
//
// This is the check openvpn.interface.update could not have. The payload is an
// exact projection of a row keyed on agent_id (the PRIMARY KEY), and the dispatch
// site upserts that row BEFORE dispatching -- so equality IS a freshness test, and
// a newer PUT cancels the stale entry instead of reverting the operator's choice.
func TestRotDNSBlocklistFence(t *testing.T) {
	live := &DNSBlocklistConfig{
		AgentID: "agent-1", Enabled: true, Sources: "stevenblack",
		UpdateFrequency: "1d", CustomSources: "", AllowlistDomains: "",
	}
	queued := dnsBlocklistCommandPayload(live)

	t.Run("holds while the row still matches the queued push", func(t *testing.T) {
		w, mock := ctdFenceWorker(t)
		mock.ExpectQuery(`FROM dns_blocklist_config`).
			WithArgs("agent-1").
			WillReturnRows(rotBlocklistRows(live))

		holds, _, err := w.evaluateFence(context.Background(), CommandTypeDNSBlocklistConfig,
			ctdEntry(CommandTypeDNSBlocklistConfig, queued))
		if err != nil {
			t.Fatalf("evaluateFence: %v", err)
		}
		if !holds {
			t.Fatal("fence refused a push whose config is still exactly what the database " +
				"wants: the retry that would fix a silently-unfiltered agent never happens")
		}
	})

	t.Run("refuses once a newer push has changed the row", func(t *testing.T) {
		w, mock := ctdFenceWorker(t)
		// The operator has since turned the blocklist OFF.
		mock.ExpectQuery(`FROM dns_blocklist_config`).
			WithArgs("agent-1").
			WillReturnRows(rotBlocklistRows(&DNSBlocklistConfig{
				AgentID: "agent-1", Enabled: false, Sources: "stevenblack", UpdateFrequency: "1d",
			}))

		holds, reason, err := w.evaluateFence(context.Background(), CommandTypeDNSBlocklistConfig,
			ctdEntry(CommandTypeDNSBlocklistConfig, queued))
		if err != nil {
			t.Fatalf("evaluateFence: %v", err)
		}
		if holds {
			t.Fatal("fence admitted a STALE blocklist push: replaying it would RE-ENABLE a " +
				"blocklist the operator has since deliberately turned off")
		}
		if !strings.Contains(reason, "agent-1") {
			t.Fatalf("cancellation reason does not name the object: %q", reason)
		}
	})

	t.Run("a single changed field is enough to refuse", func(t *testing.T) {
		w, mock := ctdFenceWorker(t)
		// Same enabled/sources, but the allowlist gained a domain since.
		mock.ExpectQuery(`FROM dns_blocklist_config`).
			WithArgs("agent-1").
			WillReturnRows(rotBlocklistRows(&DNSBlocklistConfig{
				AgentID: "agent-1", Enabled: true, Sources: "stevenblack",
				UpdateFrequency: "1d", AllowlistDomains: "example.com",
			}))

		holds, _, err := w.evaluateFence(context.Background(), CommandTypeDNSBlocklistConfig,
			ctdEntry(CommandTypeDNSBlocklistConfig, queued))
		if err != nil {
			t.Fatalf("evaluateFence: %v", err)
		}
		if holds {
			t.Fatal("fence admitted a push whose allowlist is stale: replaying it would " +
				"un-allowlist a domain the operator just allowlisted")
		}
	})

	t.Run("a missing row refuses rather than replaying against defaults", func(t *testing.T) {
		w, mock := ctdFenceWorker(t)
		mock.ExpectQuery(`FROM dns_blocklist_config`).
			WithArgs("agent-1").
			WillReturnRows(sqlmock.NewRows([]string{
				"enabled", "sources", "update_frequency", "custom_sources", "allowlist_domains",
			})) // no rows

		holds, _, err := w.evaluateFence(context.Background(), CommandTypeDNSBlocklistConfig,
			ctdEntry(CommandTypeDNSBlocklistConfig, queued))
		if err != nil {
			t.Fatalf("evaluateFence: %v", err)
		}
		if holds {
			t.Fatal("fence admitted a push with no persisted intent behind it: an absent row " +
				"is not evidence that anybody still wants this config")
		}
	})

	t.Run("a database error refuses rather than dispatching unverified", func(t *testing.T) {
		w, mock := ctdFenceWorker(t)
		mock.ExpectQuery(`FROM dns_blocklist_config`).WillReturnError(errors.New("db down"))

		_, _, err := w.evaluateFence(context.Background(), CommandTypeDNSBlocklistConfig,
			ctdEntry(CommandTypeDNSBlocklistConfig, queued))
		if err == nil {
			t.Fatal("an unverifiable fence returned no error: fenceEntry would treat it as " +
				"a pass and dispatch an unverified mutation")
		}
	})

	t.Run("a payload with no config object cannot be verified", func(t *testing.T) {
		// Refuses BEFORE reading the database: sqlmock with no expectations fails on
		// any query, so this also proves the precondition precedes the read.
		w, _ := ctdFenceWorker(t)

		_, _, err := w.evaluateFence(context.Background(), CommandTypeDNSBlocklistConfig,
			ctdEntry(CommandTypeDNSBlocklistConfig, map[string]interface{}{}))
		if err == nil {
			t.Fatal("a payload-less entry was verified anyway: it would be CANCELLED with " +
				"the reason 'the config has changed', a confident but wrong explanation " +
				"for a payload that was never read")
		}
	})
}

func rotTunnelRows(tunnels ...[3]interface{}) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{"interface_name", "tcp_port", "wg_port"})
	for _, t := range tunnels {
		rows.AddRow(t[0], t[1], t[2])
	}
	return rows
}

// The tunnels fence. This one is MANDATORY rather than merely prudent: the agent
// handler is a full-state reconcile that STOPS every tunnel absent from the list,
// so a stale replay actively tears down live tunnels.
func TestRotTCPTunnelsFence(t *testing.T) {
	queued := tcpTunnelsCommandPayload([]TCPTunnel{
		{InterfaceName: "wg0", TCPPort: 8443, WGPort: 51820, Enabled: true},
	})

	t.Run("holds while the tunnel set is unchanged", func(t *testing.T) {
		w, mock := ctdFenceWorker(t)
		mock.ExpectQuery(`FROM tcp_tunnels`).
			WithArgs("agent-1").
			WillReturnRows(rotTunnelRows([3]interface{}{"wg0", 8443, 51820}))

		holds, _, err := w.evaluateFence(context.Background(), CommandTypeTCPTunnelsSync,
			ctdEntry(CommandTypeTCPTunnelsSync, queued))
		if err != nil {
			t.Fatalf("evaluateFence: %v", err)
		}
		if !holds {
			t.Fatal("fence refused a push whose tunnel set is still exactly what the " +
				"database wants -- note the queued payload's numbers are float64 after the " +
				"DB round-trip while the derived ones are int; if the comparison is not " +
				"canonical the fence silently refuses EVERY replay")
		}
	})

	t.Run("refuses once a tunnel has been added since", func(t *testing.T) {
		w, mock := ctdFenceWorker(t)
		// A second tunnel was created while the entry sat in the queue.
		mock.ExpectQuery(`FROM tcp_tunnels`).
			WithArgs("agent-1").
			WillReturnRows(rotTunnelRows(
				[3]interface{}{"wg0", 8443, 51820},
				[3]interface{}{"wg1", 8444, 51821},
			))

		holds, reason, err := w.evaluateFence(context.Background(), CommandTypeTCPTunnelsSync,
			ctdEntry(CommandTypeTCPTunnelsSync, queued))
		if err != nil {
			t.Fatalf("evaluateFence: %v", err)
		}
		if holds {
			t.Fatal("fence admitted a STALE tunnel set: the agent reconcile stops every " +
				"tunnel absent from the list, so replaying it would TEAR DOWN the tunnel " +
				"created since")
		}
		if !strings.Contains(reason, "agent-1") {
			t.Fatalf("cancellation reason does not name the object: %q", reason)
		}
	})

	t.Run("an empty desired set is verifiable, not refused", func(t *testing.T) {
		// The entry that removes the LAST tunnel is exactly the one whose loss leaves a
		// deleted tunnel running, so it must be fenceable rather than rejected as junk.
		w, mock := ctdFenceWorker(t)
		mock.ExpectQuery(`FROM tcp_tunnels`).
			WithArgs("agent-1").
			WillReturnRows(rotTunnelRows()) // the database also says: no tunnels

		holds, _, err := w.evaluateFence(context.Background(), CommandTypeTCPTunnelsSync,
			ctdEntry(CommandTypeTCPTunnelsSync, tcpTunnelsCommandPayload(nil)))
		if err != nil {
			t.Fatalf("evaluateFence: %v", err)
		}
		if !holds {
			t.Fatal("fence refused an empty-set push that still matches the database: the " +
				"teardown of the last tunnel would never be retried")
		}
	})

	t.Run("a database error refuses rather than dispatching unverified", func(t *testing.T) {
		w, mock := ctdFenceWorker(t)
		mock.ExpectQuery(`FROM tcp_tunnels`).WillReturnError(errors.New("db down"))

		_, _, err := w.evaluateFence(context.Background(), CommandTypeTCPTunnelsSync,
			ctdEntry(CommandTypeTCPTunnelsSync, queued))
		if err == nil {
			t.Fatal("an unverifiable fence returned no error: fenceEntry would treat it as " +
				"a pass and dispatch an unverified mutation")
		}
	})

	t.Run("a payload with no tunnels key cannot be verified", func(t *testing.T) {
		w, _ := ctdFenceWorker(t)

		_, _, err := w.evaluateFence(context.Background(), CommandTypeTCPTunnelsSync,
			ctdEntry(CommandTypeTCPTunnelsSync, map[string]interface{}{}))
		if err == nil {
			t.Fatal("a payload-less entry was verified anyway; it would be cancelled with a " +
				"reason that was never checked against a payload")
		}
	})
}

// service.dns.sync must never be asked to produce a fence. It is mutating, so an
// accidental promotion to the retry allowlist without a fence would be refused by
// evaluateFence's fail-closed default -- but the honest invariant is that it is not
// on the allowlist at all. This pins the reason, so admitting it later requires
// deleting a line that says why not.
func TestRotServiceDNSSyncHasNoFenceBecauseItIsNotRetryable(t *testing.T) {
	if dlqFencedCommandTypes[CommandTypeServiceDNSSync] {
		t.Fatal("service.dns.sync is listed as fenced, but no honest fence exists for it: " +
			"its payload is a derived aggregate over SHARED rows (services + global DNS " +
			"settings + detectGatewayIP) with no per-agent desired state and no version " +
			"stamp. Re-deriving it inside a fence would also make the fence depend on " +
			"detectGatewayIP, whose best-effort empty return would cancel good entries.")
	}
	if dlqReadOnlyRetryCommandTypes[CommandTypeServiceDNSSync] {
		t.Fatal("service.dns.sync is marked read-only, but it rewrites zone files, the " +
			"dnsmasq drop-in and strongSwan's attr.conf, then reloads dnsmasq")
	}
	if dlqRetryableCommandTypes[CommandTypeServiceDNSSync] {
		t.Fatal("service.dns.sync is on the retry allowlist without a fence: evaluateFence " +
			"would refuse it, but it must not be enqueued in the first place")
	}
}

// ---------------------------------------------------------------------------
// The payload comparison the fences depend on
// ---------------------------------------------------------------------------

// trackedPayloadsEquivalent is the load-bearing part of both Wave-5 fences, and
// the subtle way it can fail is by being CORRECT-LOOKING but always-false: the
// queued payload has been through the database, so its numbers are float64 and its
// entries are map[string]interface{}, while the freshly derived side still holds
// int. A reflect.DeepEqual here would refuse every replay -- a fence that never
// holds is not safe, it is silently disabled.
func TestRotTrackedPayloadsEquivalentSurvivesTheJSONRoundTrip(t *testing.T) {
	derived := tcpTunnelsCommandPayload([]TCPTunnel{
		{InterfaceName: "wg0", TCPPort: 8443, WGPort: 51820, Enabled: true},
	})

	// Exactly what dlqEntryPayload hands back: generic maps, float64 numbers.
	queued := map[string]interface{}{
		"tunnels": []interface{}{
			map[string]interface{}{
				"interface_name": "wg0",
				"tcp_port":       float64(8443),
				"wg_port":        float64(51820),
			},
		},
	}

	same, err := trackedPayloadsEquivalent(derived, queued)
	if err != nil {
		t.Fatalf("trackedPayloadsEquivalent: %v", err)
	}
	if !same {
		t.Fatal("an int-vs-float64 difference alone made the payloads compare UNEQUAL: " +
			"every fenced replay would be cancelled as 'stale' and the retry path would " +
			"be dead while looking healthy")
	}

	// And it must still detect a real difference.
	queued["tunnels"].([]interface{})[0].(map[string]interface{})["wg_port"] = float64(51999)
	same, err = trackedPayloadsEquivalent(derived, queued)
	if err != nil {
		t.Fatalf("trackedPayloadsEquivalent: %v", err)
	}
	if same {
		t.Fatal("a changed wg_port compared EQUAL: the fence cannot tell a stale push apart " +
			"from a current one")
	}
}

// Key ORDER must not matter (Go map iteration is random, and the two sides are
// built at different times), but VALUES must.
func TestRotTrackedPayloadsEquivalentIgnoresKeyOrderNotValues(t *testing.T) {
	cfg := &DNSBlocklistConfig{
		AgentID: "agent-1", Enabled: true, Sources: "stevenblack", UpdateFrequency: "1d",
	}
	derived := dnsBlocklistCommandPayload(cfg)

	queued := map[string]interface{}{
		"config": map[string]interface{}{
			"blocklist_allowlist":      "",
			"blocklist_custom_sources": "",
			"blocklist_frequency":      "1d",
			"blocklist_sources":        "stevenblack",
			"blocklist_enabled":        true,
		},
	}
	same, err := trackedPayloadsEquivalent(derived, queued)
	if err != nil {
		t.Fatalf("trackedPayloadsEquivalent: %v", err)
	}
	if !same {
		t.Fatal("key order alone made two identical configs compare unequal")
	}

	queued["config"].(map[string]interface{})["blocklist_enabled"] = false
	same, err = trackedPayloadsEquivalent(derived, queued)
	if err != nil {
		t.Fatalf("trackedPayloadsEquivalent: %v", err)
	}
	if same {
		t.Fatal("enabled=true and enabled=false compared EQUAL: the fence would replay a " +
			"push that re-enables a blocklist the operator turned off")
	}
}

package repository

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// errSyncProbe is the injected failure used to prove a twin-sync reconciler
// propagates its error instead of swallowing it. A swallowed error is what lets a
// broken statement report last_sync_status='ok' for months.
var errSyncProbe = errors.New("sync probe failure")

// newCapturingSQLMock is NewSQLMock plus a record of every statement the code
// under test actually issued. The twin-sync reconcilers are guarded by SQL the
// test cannot otherwise observe (IS DISTINCT FROM predicates, excluded columns,
// ON CONFLICT arbiters), and those guards are exactly what broke: a column list
// naming a column the table does not have errored on every call, and a missing
// guard turns the 40s reconcile loop into a redeploy storm. Capturing the SQL
// lets a test assert both what MUST be there and what MUST NOT.
func newCapturingSQLMock(t *testing.T) (*sql.DB, sqlmock.Sqlmock, *[]string) {
	t.Helper()
	seen := &[]string{}
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(
		sqlmock.QueryMatcherFunc(func(expectedSQL, actualSQL string) error {
			*seen = append(*seen, actualSQL)
			return sqlmock.QueryMatcherRegexp.Match(expectedSQL, actualSQL)
		})))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db, mock, seen
}

// sqlMustMatch fails when no captured statement matches pattern.
func sqlMustMatch(t *testing.T, seen *[]string, pattern, why string) {
	t.Helper()
	re := regexp.MustCompile(pattern)
	for _, s := range *seen {
		if re.MatchString(s) {
			return
		}
	}
	t.Errorf("no statement matched %q\n%s\nstatements: %v", pattern, why, *seen)
}

// sqlMustNotMatch fails when ANY captured statement matches pattern.
func sqlMustNotMatch(t *testing.T, seen *[]string, pattern, why string) {
	t.Helper()
	re := regexp.MustCompile(pattern)
	for _, s := range *seen {
		if re.MatchString(s) {
			t.Errorf("statement must not match %q\n%s\nstatement: %s", pattern, why, s)
		}
	}
}

// TestWireGuardSQL_CopyPeerBypassNetworksToClone_ColumnList pins the exact
// column list of the clone-time bypass copy. The previous SQL named description
// and updated_at (peer_bypass_networks has neither) and targeted the dropped
// ON CONFLICT (peer_id, network) constraint, so it errored on EVERY call and a
// cloned peer landed with zero bypass rows. network_type must be carried or an
// "excluded" network silently degrades to a "bypass" one.
func TestWireGuardSQL_CopyPeerBypassNetworksToClone_ColumnList(t *testing.T) {
	db, mock, seen := newCapturingSQLMock(t)

	mock.ExpectExec(`INSERT INTO peer_bypass_networks`).
		WithArgs(99, 7).
		WillReturnResult(sqlmock.NewResult(0, 3))

	n, err := NewWireGuardSQL(db).CopyPeerBypassNetworksToClone(context.Background(), 99, 7)
	if err != nil {
		t.Fatalf("CopyPeerBypassNetworksToClone: %v", err)
	}
	if n != 3 {
		t.Errorf("rows affected = %d, want 3", n)
	}

	sqlMustMatch(t, seen,
		`INSERT INTO peer_bypass_networks \(peer_id, network, enabled, priority, network_type, created_at\)`,
		"the insert must name exactly the columns peer_bypass_networks has, and must carry network_type")
	sqlMustMatch(t, seen, `SELECT \$1, network, enabled, priority, network_type,`,
		"network_type must be selected from the source row, not defaulted")
	sqlMustNotMatch(t, seen, `\bdescription\b`,
		"peer_bypass_networks has no description column -- naming it errors on every call")
	sqlMustNotMatch(t, seen, `\bupdated_at\b`,
		"peer_bypass_networks has no updated_at column -- naming it errors on every call")
	sqlMustNotMatch(t, seen, `ON CONFLICT\s*\(`,
		"the (peer_id, network) constraint was dropped; only a bare ON CONFLICT DO NOTHING is valid")

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWireGuardSQL_SyncInterfaceFieldsToClone_NoOp pins the steady-state
// contract: zero rows affected must report changed=false. A true here would
// redeploy the clone on every backstop tick.
func TestWireGuardSQL_SyncInterfaceFieldsToClone_NoOp(t *testing.T) {
	db, mock, seen := newCapturingSQLMock(t)

	// Arg order is (cloneID, srcID) -- the clone is the UPDATE target.
	mock.ExpectExec(`UPDATE wireguard_interfaces AS c SET`).
		WithArgs(9, 5).
		WillReturnResult(sqlmock.NewResult(0, 0))

	changed, err := NewWireGuardSQL(db).SyncInterfaceFieldsToClone(context.Background(), 5, 9)
	if err != nil {
		t.Fatalf("SyncInterfaceFieldsToClone: %v", err)
	}
	if changed {
		t.Error("changed=true on a converged twin -- this is a redeploy storm")
	}
	sqlMustMatch(t, seen, `IS DISTINCT FROM`,
		"without the guard the UPDATE always affects a row and the twin redeploys forever")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWireGuardSQL_SyncInterfaceFieldsToClone_Columns pins which columns the
// plain-column interface sync may and may not touch.
//
// A column may only be synced if the DB OWNS it. The agent's config-sync upsert
// (storeWireGuardInterface, cmd/gateway/websocket_wireguard_sync.go) rewrites a
// fixed set of columns from the agent's live view every ~40s. For any column the
// agent re-derives from its own runtime state, a DB-side write is overwritten on
// the next sync, the twin diffs again, the reconciler rewrites it, and the clone
// is redeployed forever. That is the redeploy storm this whole effort exists to
// prevent, so the must-NOT list below is a behavioural guarantee, not an
// omission.
//
// interface_type / interface_mode / mtu were previously asserted here as
// must-SYNC. They are now pinned as must-NOT-SYNC, because all three are
// assigned unconditionally by the agent's upsert (interface_type =
// EXCLUDED.interface_type, interface_mode = EXCLUDED.interface_mode, mtu =
// EXCLUDED.mtu, lines 182/186/196 of that file) -- no gateway write can make a
// value stick. Live proof for the mode: source wgShield1 is 'hybrid' while its
// three clones wgShield2/wgShield3/wgShieldUS all derive 'server'. Syncing it
// would rewrite three production shields every tick and lose the race each time.
// mtu is additionally a per-host property (each agent's path has its own PMTU),
// so the correct clone value legitimately differs from the source's.
func TestWireGuardSQL_SyncInterfaceFieldsToClone_Columns(t *testing.T) {
	db, mock, seen := newCapturingSQLMock(t)

	mock.ExpectExec(`UPDATE wireguard_interfaces AS c SET`).
		WithArgs(9, 5).
		WillReturnResult(sqlmock.NewResult(0, 1))

	changed, err := NewWireGuardSQL(db).SyncInterfaceFieldsToClone(context.Background(), 5, 9)
	if err != nil {
		t.Fatalf("SyncInterfaceFieldsToClone: %v", err)
	}
	if !changed {
		t.Error("changed=false although the UPDATE affected a row")
	}

	// DB-owned: the agent either never writes these, or only echoes back what the
	// gateway rendered into the .conf, so they converge after one deploy.
	for _, col := range []string{
		"interface_role", "dns", "fw_mark",
		"routing_table", "enable_rotation", "description", "overlay_routing_policy",
		"obfuscation_enabled", "obfuscation_config",
	} {
		sqlMustMatch(t, seen, `\b`+col+`\s+=\s+s\.`+col,
			"user-authored WireGuard interface column must be reconciled onto the clone")
		sqlMustMatch(t, seen, `c\.`+col+`\s+IS DISTINCT FROM s\.`+col,
			"every SET column needs a matching guard predicate or the guard drifts out of lockstep")
	}
	for _, col := range []string{
		// AGENT-DERIVED: re-derived by heuristic from live state and overwritten
		// unconditionally by the agent's upsert -- a copy diffs forever.
		"interface_type", "interface_mode",
		// PER-HOST: each agent has its own PMTU; wgShield-style hand tuning must
		// survive the reconciler.
		"mtu",
		// Hooks carry the SOURCE interface name and subnet (iptables/ip rules);
		// they are remapped through SetInterfaceHooksIfChanged instead.
		"pre_up", "post_up", "pre_down", "post_down",
		// Reclaimed from the agent's systemd truth on every snapshot.
		"autostart", "systemd_enabled",
		"address", "listen_port", "agent_id", "interface_name", "country_code",
		"public_key", "private_key_encrypted", "overlay_provider_interface_id",
	} {
		sqlMustNotMatch(t, seen, `\b`+col+`\b`,
			"this column is agent-derived, per-host, remapped, identity or secret -- a verbatim copy makes the clone diff forever and redeploy on every tick")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWireGuardSQL_GetInterfaceHookSourceRow verifies the hook-remap input read.
func TestWireGuardSQL_GetInterfaceHookSourceRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT interface_name, COALESCE\(address, ''\)`).
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{
			"interface_name", "address", "pre_up", "post_up", "pre_down", "post_down",
		}).AddRow("wgShield1", "10.100.114.1/24", "", "iptables -A FORWARD -i wgShield1 -j ACCEPT", "", ""))

	var name, addr, preUp, postUp, preDown, postDown string
	if err := NewWireGuardSQL(db).GetInterfaceHookSourceRow(context.Background(), 5).
		Scan(&name, &addr, &preUp, &postUp, &preDown, &postDown); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if name != "wgShield1" || addr != "10.100.114.1/24" {
		t.Errorf("got name=%q addr=%q", name, addr)
	}
	if postUp == "" {
		t.Error("post_up must be projected -- it is the text the remap rewrites")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWireGuardSQL_SetInterfaceHooksIfChanged_NoOp pins the guard: the clone's
// stored hooks already carry the clone's name and subnet, so a re-run of the
// idempotent remap must write nothing.
func TestWireGuardSQL_SetInterfaceHooksIfChanged_NoOp(t *testing.T) {
	db, mock, seen := newCapturingSQLMock(t)

	mock.ExpectExec(`UPDATE wireguard_interfaces SET\s+pre_up = \$2, post_up = \$3, pre_down = \$4, post_down = \$5`).
		WithArgs(9, "up", "post", "down", "predown").
		WillReturnResult(sqlmock.NewResult(0, 0))

	changed, err := NewWireGuardSQL(db).SetInterfaceHooksIfChanged(
		context.Background(), 9, "up", "post", "down", "predown")
	if err != nil {
		t.Fatalf("SetInterfaceHooksIfChanged: %v", err)
	}
	if changed {
		t.Error("changed=true although the guard matched nothing")
	}
	sqlMustMatch(t, seen, `COALESCE\(pre_up, ''\)\s+IS DISTINCT FROM \$2`,
		"the clone side must be COALESCE'd or a NULL column vs an empty remap reads as a change forever")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWireGuardSQL_GetInterfaceAutostartSyncRow verifies the projection the
// command-based autostart sync needs: the CLONE's own interface_name and
// obfuscation_enabled decide the systemd unit template (wg-quick@ vs awg-quick@).
func TestWireGuardSQL_GetInterfaceAutostartSyncRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT agent_id, interface_name, COALESCE\(interface_role, 'server'\)`).
		WithArgs(9).
		WillReturnRows(sqlmock.NewRows([]string{
			"agent_id", "interface_name", "interface_role", "autostart", "systemd_enabled", "obfuscation_enabled",
		}).AddRow("agent-nbg", "wgShield2", "overlay_clients", true, false, true))

	var agentID, name, role string
	var autostart, systemdEnabled, obf bool
	if err := NewWireGuardSQL(db).GetInterfaceAutostartSyncRow(context.Background(), 9).
		Scan(&agentID, &name, &role, &autostart, &systemdEnabled, &obf); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if agentID != "agent-nbg" || name != "wgShield2" || !obf {
		t.Errorf("got agent=%q name=%q obfuscation=%v", agentID, name, obf)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWireGuardSQL_SetInterfaceAutostartState verifies both columns are written
// together: the snapshot reconciler re-asserts systemd_enabled from the agent,
// so recording only the intent would flip back within one heartbeat.
func TestWireGuardSQL_SetInterfaceAutostartState(t *testing.T) {
	db, mock, seen := newCapturingSQLMock(t)

	mock.ExpectExec(`UPDATE wireguard_interfaces\s+SET autostart = \$2, systemd_enabled = \$3`).
		WithArgs(9, true, true).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewWireGuardSQL(db).SetInterfaceAutostartState(context.Background(), 9, true, true); err != nil {
		t.Fatalf("SetInterfaceAutostartState: %v", err)
	}
	sqlMustMatch(t, seen, `systemd_enabled = \$3`,
		"systemd_enabled must be written alongside autostart or the next snapshot reverts the sync")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// expectRemapExitBindings mocks the pre-flight query SyncPeerRoutingRuleToClone
// runs before its upsert. That query translates the SOURCE rule's exit bindings
// into the equivalent rows on the CLONE's agent by natural key (public_key for a
// provider peer, (exit_name, provider_id) for an exit). The IDs are
// interface-scoped, so a verbatim copy would point the clone at ANOTHER agent's
// exit -- and openvpn_exit_id has no foreign key, so nothing in the DB would
// catch it. Returning all-NULL here models the "clone's agent has no
// counterpart" case, which is not an error: the binding is left NULL.
func expectRemapExitBindings(mock sqlmock.Sqlmock, srcPeerID, cloneInterfaceID int) {
	mock.ExpectQuery(`WITH clone_agent AS`).
		WithArgs(srcPeerID, cloneInterfaceID).
		WillReturnRows(sqlmock.NewRows([]string{
			"src_has_provider", "provider_peer_id",
			"src_has_openvpn_exit", "openvpn_exit_id",
			"src_has_ipsec_exit", "ipsec_exit_id",
		}).AddRow(false, nil, false, nil, false, nil))
}

// TestWireGuardSQL_SyncPeerRoutingRuleToClone_GuardsAgainstProviderBoundRule
// pins the fix for a defect this test previously only DOCUMENTED (it was written
// as a deliberately failing test). It must keep failing if the guard regresses.
//
// The WireGuard routing engine does NOT always write the peer's own interface id
// into server_interface_id: for an overlay/shielded peer bound to an exit it
// writes the overlay PROVIDER interface id. Verified on the live DB -- every
// enabled rule for a shielded peer is bound to a wgVPNProviders* interface, not
// to the peer's own client interface.
//
// Inserting with server_interface_id = cloneInterfaceID and relying solely on
// ON CONFLICT (server_interface_id, peer_id) meant that for a provider-bound
// clone rule the arbiter did not match, so:
//
//  1. the INSERT did not conflict and a SECOND enabled rule was created for the
//     same peer (the partial index only enforces uniqueness per
//     (server_interface_id, peer_id), so the duplicate is legal at the DB level),
//     and readers do "WHERE peer_id = $1 AND enabled = true LIMIT 1" with no
//     ORDER BY -- so which exit policy won became nondeterministic; and
//  2. the DO UPDATE never fired, so a routing_policy change on the source never
//     reached that clone rule at all.
//
// The implementation now resolves the clone's EXISTING rule first (target CTE)
// and feeds THAT rule's server_interface_id into the arbiter via
// COALESCE(t.server_interface_id, $1), so the conflict fires on exactly that row.
func TestWireGuardSQL_SyncPeerRoutingRuleToClone_GuardsAgainstProviderBoundRule(t *testing.T) {
	db, mock, seen := newCapturingSQLMock(t)

	expectRemapExitBindings(mock, 77, 9)
	// (cloneInterfaceID, clonePeerID, srcPeerID, provider, ovpnExit, ipsecExit)
	mock.ExpectExec(`INSERT INTO peer_routing_rules`).
		WithArgs(9, 88, 77, nil, nil, nil).
		WillReturnResult(sqlmock.NewResult(0, 0))

	if _, err := NewWireGuardSQL(db).SyncPeerRoutingRuleToClone(context.Background(), 77, 88, 9); err != nil {
		t.Fatalf("SyncPeerRoutingRuleToClone: %v", err)
	}

	// The insert must not fire when the clone peer ALREADY has an enabled rule,
	// whatever server_interface_id that rule is bound to.
	sqlMustMatch(t, seen,
		`NOT EXISTS \(\s*SELECT 1 FROM peer_routing_rules c\s+WHERE c\.peer_id = \$2 AND c\.enabled = true`,
		"without this guard a provider-bound clone rule does not conflict and a duplicate enabled rule is inserted")
	// The arbiter must key on the EXISTING clone rule's interface, not blindly on
	// the clone's own interface id, or a provider-bound rule never conflicts.
	sqlMustMatch(t, seen, `COALESCE\(t\.server_interface_id, \$1\)`,
		"the upsert must carry the existing clone rule's server_interface_id so the conflict fires on that row")
	// The policy update must reach the clone's rule by peer_id, not only the
	// (server_interface_id, peer_id) pair the reconciler happens to insert with.
	sqlMustMatch(t, seen, `c\.peer_id = \$\d+ AND c\.enabled = true`,
		"a provider-bound clone rule must still receive routing_policy changes from the source")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// sqlPick returns the single captured statement matching pattern.
func sqlPick(t *testing.T, seen *[]string, pattern string) string {
	t.Helper()
	re := regexp.MustCompile(pattern)
	for _, s := range *seen {
		if re.MatchString(s) {
			return s
		}
	}
	t.Fatalf("no statement matched %q\nstatements: %v", pattern, *seen)
	return ""
}

// TestWireGuardSQL_SyncPeerRoutingRuleToClone_NoOp pins the steady state and the
// upsert-only contract: no DELETE anywhere (auto-deleting routing state by
// "absent from desired" broke production in v0.9.0.12), and the interface-scoped
// exit bindings are never copied VERBATIM from the source.
//
// The three exit bindings (routing_provider_peer_id, openvpn_exit_id,
// ipsec_overlay_exit_id) were previously asserted as never-written at all. They
// are now written, but only as REMAPPED bind parameters ($4/$5/$6) resolved
// against the clone's own agent by natural key. The invariant that actually
// matters is unchanged and is what this test now pins: the source's raw id must
// never reach the clone's row. openvpn_exit_id has no foreign key, so a
// source-scoped id written there is silent, unreferenced corruption that nothing
// in the DB would catch.
//
// The CASE guards restrict those writes to routing_policy='manual': only 'manual'
// is a USER's choice and thus the source's to dictate. geo_nearest /
// lowest_latency / round_robin bindings are the CLONE optimizer's own selection
// results, computed from the clone agent's latencies -- rewriting them from the
// source would fight the optimizer and redeploy the twin forever.
//
// The guard is a SEED test, not a difference test: on top of 'manual' it also
// requires the clone rule to be currently UNBOUND (all three binding columns
// NULL), and every CASE falls back to peer_routing_rules.<col>. That is the
// conjunct that makes the reconciler storm-safe: the write that satisfies the
// predicate also falsifies it, so it fires at most once per rule and is a no-op
// forever after, and it can never overwrite a binding that the clone's optimizer
// or the health rerouter chose. This test pins all three parts -- the 'manual'
// gate, the seed-only conjunct, and the preserving ELSE.
func TestWireGuardSQL_SyncPeerRoutingRuleToClone_NoOp(t *testing.T) {
	db, mock, seen := newCapturingSQLMock(t)

	expectRemapExitBindings(mock, 77, 9)
	// (cloneInterfaceID, clonePeerID, srcPeerID, provider, ovpnExit, ipsecExit)
	mock.ExpectExec(`INSERT INTO peer_routing_rules`).
		WithArgs(9, 88, 77, nil, nil, nil).
		WillReturnResult(sqlmock.NewResult(0, 0))

	changed, err := NewWireGuardSQL(db).SyncPeerRoutingRuleToClone(context.Background(), 77, 88, 9)
	if err != nil {
		t.Fatalf("SyncPeerRoutingRuleToClone: %v", err)
	}
	if changed {
		t.Error("changed=true although nothing diverged")
	}

	sqlMustMatch(t, seen, `ON CONFLICT \(server_interface_id, peer_id\) WHERE peer_id IS NOT NULL AND enabled = true`,
		"the arbiter must be the partial unique index that actually exists, predicate included")
	sqlMustMatch(t, seen, `routing_policy\s+= EXCLUDED\.routing_policy`,
		"routing_policy is the whole point of the rule sync")
	sqlMustMatch(t, seen, `peer_routing_rules\.routing_policy\s+IS DISTINCT FROM EXCLUDED\.routing_policy`,
		"the DO UPDATE needs its own guard or RowsAffected lies and the twin redeploys forever")
	sqlMustNotMatch(t, seen, `(?i)\bDELETE\b`,
		"routing state must never be deleted by absence -- that broke production in v0.9.0.12")

	upsert := sqlPick(t, seen, `INSERT INTO peer_routing_rules`)
	for _, col := range []string{
		"routing_provider_peer_id", "openvpn_exit_id", "ipsec_overlay_exit_id",
	} {
		// The binding must arrive as a remapped bind parameter, never as a
		// verbatim SELECT of the source rule's interface-scoped id. The \b anchors
		// the source alias "s." -- without it the pattern also matches the trailing
		// "s" of "peer_routing_rules.<col>", which is the ELSE branch that
		// deliberately PRESERVES the clone's existing binding.
		if regexp.MustCompile(`\bs\.` + col).MatchString(upsert) {
			t.Errorf("the upsert copies %s verbatim from the source rule; it names a row on the SOURCE agent and must be remapped to the clone's agent first\nstatement: %s", col, upsert)
		}
		// ...and it may only be dictated by the source when the user chose
		// 'manual', through a CASE whose ELSE preserves the clone's own value.
		// (?s) so the guard may span lines.
		sqlMustMatch(t, seen,
			`(?s)`+col+`\s*=\s*CASE WHEN \(\s*EXCLUDED\.routing_policy = 'manual'.*?THEN EXCLUDED\.`+col+`\s*ELSE peer_routing_rules\.`+col+` END`,
			"an optimizer-chosen binding must not be overwritten from the source, or the reconciler fights the clone's optimizer forever")
		// The seed-only conjunct: the source may FILL an unbound rule, never
		// overwrite a bound one. Drop this and the reconciler re-pins the clone's
		// exit on every pass and redeploys the interface every ~40s.
		sqlMustMatch(t, seen,
			`AND peer_routing_rules\.`+col+` IS NULL`,
			"the guard must be a SEED test: writing a binding must falsify the predicate, or the sync never reaches steady state")
	}
	for _, col := range []string{
		// The rule's CLIENT side and the round-robin runtime state stay untouched:
		// they are owned by the routing engine and name rows that do not exist on
		// the clone's agent.
		"ipsec_connection_id", "openvpn_client_id",
		"round_robin_last_rotation", "round_robin_current_index",
	} {
		sqlMustNotMatch(t, seen, `\b`+col+`\b`,
			"engine-owned client binding / runtime state -- it names rows that do not exist on the clone agent")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWireGuardSQL_SyncInterfacePoolAssignmentsToClone_NoOpSkipsTx: when the
// EXCEPT pre-check says the two sides are identical, the reconciler must not
// even open a transaction. sqlmock fails on an unexpected Begin, so this test
// proves the zero-write steady state.
func TestWireGuardSQL_SyncInterfacePoolAssignmentsToClone_NoOpSkipsTx(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT EXISTS\(`).
		WithArgs(5, 9).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))

	changed, err := NewWireGuardSQL(db).SyncInterfacePoolAssignmentsToClone(context.Background(), 5, 9)
	if err != nil {
		t.Fatalf("SyncInterfacePoolAssignmentsToClone: %v", err)
	}
	if changed {
		t.Error("changed=true on identical pool assignments")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWireGuardSQL_SyncInterfacePoolAssignmentsToClone_Diff verifies the
// DELETE+re-INSERT runs in ONE transaction and does not copy the per-side
// telemetry counters.
func TestWireGuardSQL_SyncInterfacePoolAssignmentsToClone_Diff(t *testing.T) {
	db, mock, seen := newCapturingSQLMock(t)

	mock.ExpectQuery(`SELECT EXISTS\(`).
		WithArgs(5, 9).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM interface_pool_assignments`).
		WithArgs(9).
		WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectExec(`INSERT INTO interface_pool_assignments`).
		WithArgs(9, 5).
		WillReturnResult(sqlmock.NewResult(0, 3))
	mock.ExpectCommit()

	changed, err := NewWireGuardSQL(db).SyncInterfacePoolAssignmentsToClone(context.Background(), 5, 9)
	if err != nil {
		t.Fatalf("SyncInterfacePoolAssignmentsToClone: %v", err)
	}
	if !changed {
		t.Error("changed=false although the assignments diverged")
	}
	sqlMustMatch(t, seen, `interface_vpn_type = 'wireguard'`,
		"the reconciler must only touch this interface's WireGuard pool rows")
	for _, col := range []string{"total_traffic_bytes", "selection_count", "last_used_at"} {
		sqlMustNotMatch(t, seen, `\b`+col+`\b`,
			"per-side telemetry counter -- copying it would overwrite the clone's own traffic history")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

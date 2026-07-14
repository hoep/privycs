package main

// Wiring tests for the cross-protocol digital-twin reconciler.
//
// These cover the four contracts the "reconcile every protocol, every field"
// work has to hold, at the seams where they were previously broken:
//
//  1. WireGuard: a routing_policy-only drift must NOT short-circuit to
//     "already_twin" (the live wgShield1 -> wgShield2 loss: BuildPeerSyncPlan
//     did not know the column, so the reconciler reported "already in sync"
//     forever and the clone never got the policy).
//  2. WireGuard: a converged twin must stay "already_twin" with zero writes —
//     the steady-state contract that keeps the 40s backstop from turning into
//     a redeploy storm.
//  3. OpenVPN: the per-client reconcile must run the bypass/excluded sync and
//     must report changed=true when only the bypass sets diverged, because
//     that flag is what puts the client into openvpnSyncedCloneClientIDs and
//     therefore what fires the CCD push to the agent.
//  4. A failing sync must surface as syncFailed -> last_sync_status
//     'error'/'partial', never a lying 'ok'.
//  5. The manual-sync API must dispatch all three protocols instead of
//     rejecting two of them with a "WireGuard only" error.
//
// Names are prefixed tsapAll / TestTsapAll to avoid collisions with the
// existing psyncCov* and D1TwinAuto* tests in this package.

import (
	"context"
	"database/sql"
	"os"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func tsapAllGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	pool := &ConnectionPoolManager{currentDB: db}
	return &Gateway{connectionPool: pool, dbManager: &DatabaseManager{connectionPool: pool}}, mock
}

// tsapAllPeerCols mirrors loadSourcePeer's Scan order (24 columns after
// routing_policy / dns_only / expires_at were appended).
var tsapAllPeerCols = []string{
	"id", "peer_name", "public_key", "private_key_encrypted", "preshared_key_encrypted",
	"encryption_method", "endpoint", "allowed_ips", "persistent_keepalive",
	"peer_type", "user_id", "country_code", "wg_interface_ip", "peer_networks",
	"server_networks", "network_namespace", "overlay_autostart",
	"interface_id", "interface_name", "agent_id", "obfuscation_overrides",
	"routing_policy", "dns_only", "expires_at",
}

// tsapAllPeerRow builds a WireGuard peer row. Everything except routingPolicy
// is identical between the two peers used below, so the ONLY thing that can
// produce a plan row is the routing policy.
func tsapAllPeerRow(id int, interfaceID int, ifaceName, endpoint, routingPolicy string) *sqlmock.Rows {
	return sqlmock.NewRows(tsapAllPeerCols).AddRow(
		id, "Alice Android Shielded", "PUBKEY", "encpriv", "encpsk",
		"aes-256-gcm", endpoint, "10.101.113.5/32", 25,
		"client", nil, "AT", "10.101.113.5/32", "",
		"", "", false,
		interfaceID, ifaceName, "agent-b", nil,
		routingPolicy, false, nil,
	)
}

// tsapAllExpectPeerSyncReads registers the read side of executePeerSync: base
// peer, target peer, target interface, and both bypass/excluded sets (empty).
//
// endpoint is deliberately DIFFERENT between the two peers: a twin's two sides
// legitimately carry two different live NAT mappings of the same client, and
// endpoint must therefore never produce a plan row. If it ever does, the
// "settings only" assertions below fail loudly.
func tsapAllExpectPeerSyncReads(mock sqlmock.Sqlmock, baseRP, targetRP string) {
	mock.ExpectQuery(`SELECT p.id`).WithArgs(1).
		WillReturnRows(tsapAllPeerRow(1, 10, "wgShield1", "192.0.2.46:36311", baseRP))
	mock.ExpectQuery(`SELECT p.id`).WithArgs(2).
		WillReturnRows(tsapAllPeerRow(2, 20, "wgShield2", "192.0.2.190:56992", targetRP))
	mock.ExpectQuery(`FROM wireguard_interfaces WHERE id`).WithArgs(20).
		WillReturnRows(sqlmock.NewRows([]string{"id", "interface_name", "agent_id", "address", "interface_role"}).
			AddRow(20, "wgShield2", "agent-b", "10.101.113.1/24", "server"))
	bypassCols := []string{"network", "network_type"}
	mock.ExpectQuery(`FROM peer_bypass_networks WHERE peer_id`).WithArgs(1).
		WillReturnRows(sqlmock.NewRows(bypassCols))
	mock.ExpectQuery(`FROM peer_bypass_networks WHERE peer_id`).WithArgs(2).
		WillReturnRows(sqlmock.NewRows(bypassCols))
}

// ----------------------------------------------------------------------------
// 1. WireGuard: routing_policy-only drift must not report "already_twin"
// ----------------------------------------------------------------------------

// tsapAllExpectRemapExitBindings mocks the pre-flight query that
// SyncPeerRoutingRuleToClone runs before its upsert. It translates the SOURCE
// rule's exit bindings (routing_provider_peer_id / openvpn_exit_id /
// ipsec_overlay_exit_id) into the equivalent rows on the CLONE's agent by
// natural key. Those ids are interface-scoped, so copying them verbatim would
// point the clone at the SOURCE agent's exit -- and openvpn_exit_id has no
// foreign key, so nothing in the DB would catch it.
//
// All-NULL models "the clone's agent has no counterpart", which is not an error:
// the binding is left NULL rather than pointed at a foreign agent's row.
func tsapAllExpectRemapExitBindings(mock sqlmock.Sqlmock, srcPeerID, cloneInterfaceID int) {
	mock.ExpectQuery(`WITH clone_agent AS`).
		WithArgs(srcPeerID, cloneInterfaceID).
		WillReturnRows(sqlmock.NewRows([]string{
			"src_has_provider", "provider_peer_id",
			"src_has_openvpn_exit", "openvpn_exit_id",
			"src_has_ipsec_exit", "ipsec_exit_id",
		}).AddRow(false, nil, false, nil, false, nil))
}

func TestTsapAllWireGuard_RoutingPolicyOnlyDriftIsSynced(t *testing.T) {
	g, mock := tsapAllGateway(t)

	// Source has a policy, clone has none — the exact live wgShield2 drift.
	tsapAllExpectPeerSyncReads(mock, "geo_nearest", "")

	// ORDER IS LOAD-BEARING, and it is the reverse of what this test used to
	// expect. The apply transaction commits FIRST; the peer_routing_rules upsert
	// is deliberately the LAST write.
	//
	// The old order ran the routing-rule upsert before the re-home conflict check,
	// so a sync that then bailed out with ip_conflict reported "nothing happened"
	// while having ALREADY rewritten the clone's routing rule -- a partial apply
	// the caller could not see. With the upsert last, every check that can abort
	// has already run, and if the upsert alone fails the peer row is still correct
	// and the twin reconciler's identical (idempotent) upsert converges the rule on
	// its next tick. sqlmock is order-sensitive, which is exactly why this test
	// caught the reordering.
	//
	// The apply: a single settings UPDATE, no re-home, no bypass rewrite.
	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE wireguard_peers SET`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	// peer_routing_rules reconcile: no rule row diverged (0 rows affected).
	tsapAllExpectRemapExitBindings(mock, 1, 20)
	mock.ExpectExec(`INSERT INTO peer_routing_rules`).WithArgs(20, 2, 1, nil, nil, nil).
		WillReturnResult(sqlmock.NewResult(0, 0))

	resp := g.executePeerSync(context.Background(), PeerSyncRequest{BasePeerID: 1, TargetPeerID: 2})

	if resp.Status == "already_twin" {
		t.Fatal("routing_policy drift reported as already_twin: the clone would NEVER receive the policy " +
			"(this is the wgShield2 production loss)")
	}
	if resp.Status != "synced" {
		t.Fatalf("status = %q (err=%q), want synced", resp.Status, resp.Error)
	}
	if !resp.Applied {
		t.Error("Applied = false, want true")
	}
	if len(resp.Plan) != 1 {
		t.Fatalf("plan has %d row(s) %+v, want exactly 1 (routing_policy)", len(resp.Plan), resp.Plan)
	}
	if resp.Plan[0].Field != "routing_policy" {
		t.Errorf("plan[0].Field = %q, want routing_policy", resp.Plan[0].Field)
	}
	if resp.Plan[0].NewValue != "geo_nearest" {
		t.Errorf("plan[0].NewValue = %q, want geo_nearest", resp.Plan[0].NewValue)
	}
	// No DeployWireguardToAgent expectation is registered: routing_policy is a
	// DB-only column, so a policy drift must cost zero agent traffic. If the
	// classifier ever calls the deploy path, the unexpected DB traffic it does
	// surfaces here.
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet/unexpected DB expectations: %v", err)
	}
}

// ----------------------------------------------------------------------------
// 2. WireGuard: a converged twin must produce zero writes
// ----------------------------------------------------------------------------

func TestTsapAllWireGuard_ConvergedTwinWritesNothing(t *testing.T) {
	g, mock := tsapAllGateway(t)

	// Both sides carry the same policy; only the (excluded) live endpoint differs.
	tsapAllExpectPeerSyncReads(mock, "geo_nearest", "geo_nearest")
	tsapAllExpectRemapExitBindings(mock, 1, 20)
	mock.ExpectExec(`INSERT INTO peer_routing_rules`).WithArgs(20, 2, 1, nil, nil, nil).
		WillReturnResult(sqlmock.NewResult(0, 0))
	// Deliberately NO ExpectBegin/ExpectExec/ExpectCommit: a converged twin must
	// not open a transaction at all. sqlmock fails any unexpected call.

	resp := g.executePeerSync(context.Background(), PeerSyncRequest{BasePeerID: 1, TargetPeerID: 2})

	if resp.Status != "already_twin" {
		t.Fatalf("status = %q (err=%q), want already_twin — a converged twin that reports drift "+
			"re-deploys on every backstop tick (redeploy storm)", resp.Status, resp.Error)
	}
	if resp.Applied {
		t.Error("Applied = true on a converged twin, want false")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet/unexpected DB expectations: %v", err)
	}
}

// ----------------------------------------------------------------------------
// 3. OpenVPN: bypass drift alone must mark the client changed (fires the CCD)
// ----------------------------------------------------------------------------

// tsapAllExpectOpenVPNClientSync registers syncOpenVPNClientFields' call chain
// with every step converged EXCEPT the bypass sets, which diverge.
func tsapAllExpectOpenVPNClientSync(mock sqlmock.Sqlmock, bypassDiffers bool) {
	// SyncClientFieldsToClone: no column drift.
	mock.ExpectExec(`UPDATE openvpn_clients AS c SET`).WithArgs(200, 100).
		WillReturnResult(sqlmock.NewResult(0, 0))
	// GetClientInterfaceIDAndName(clone)
	mock.ExpectQuery(`SELECT interface_id, client_name FROM openvpn_clients`).WithArgs(200).
		WillReturnRows(sqlmock.NewRows([]string{"interface_id", "client_name"}).AddRow(20, "Desktop1-Shielded"))
	// syncOpenVPNClientRehomedFields: source row + both interface networks.
	mock.ExpectQuery(`SELECT interface_id, static_ip, ccd_config FROM openvpn_clients`).WithArgs(100).
		WillReturnRows(sqlmock.NewRows([]string{"interface_id", "static_ip", "ccd_config"}).
			AddRow(10, nil, nil))
	netCols := []string{"server_network", "server_network_ipv6"}
	mock.ExpectQuery(`FROM openvpn_interfaces WHERE id`).WithArgs(10).
		WillReturnRows(sqlmock.NewRows(netCols).AddRow("10.8.0.0/24", ""))
	mock.ExpectQuery(`FROM openvpn_interfaces WHERE id`).WithArgs(20).
		WillReturnRows(sqlmock.NewRows(netCols).AddRow("10.9.0.0/24", ""))
	// SetClientRehomedFields: nothing to re-home (no static_ip / ccd_config).
	mock.ExpectExec(`UPDATE openvpn_clients SET`).WillReturnResult(sqlmock.NewResult(0, 0))

	// SyncBypassNetworksToClone: the EXCEPT-diff probe.
	mock.ExpectQuery(`SELECT EXISTS`).WithArgs(100, 200).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(bypassDiffers))
	if bypassDiffers {
		mock.ExpectBegin()
		mock.ExpectExec(`DELETE FROM peer_bypass_networks`).WithArgs(200).
			WillReturnResult(sqlmock.NewResult(0, 5))
		mock.ExpectExec(`INSERT INTO peer_bypass_networks`).WithArgs(200, 100).
			WillReturnResult(sqlmock.NewResult(0, 3))
		mock.ExpectCommit()
	}
	// SyncRoutingRuleToClone: load the source rule, resolve the clone agent's
	// overlay_providers WG interface (server_interface_id is FK-checked against
	// wireguard_interfaces -- the clone's openvpn_interfaces.id would violate it),
	// then one guarded upsert. The upsert writes nothing: the rule already matches.
	mock.ExpectQuery(`FROM peer_routing_rules\s+WHERE openvpn_client_id = \$1 AND enabled = true`).
		WithArgs(100).
		WillReturnRows(sqlmock.NewRows([]string{
			"routing_policy", "round_robin_region", "round_robin_interval_seconds",
			"client_protocol", "exit_protocol", "protocol_preference", "priority",
			"routing_provider_peer_id", "openvpn_exit_id", "ipsec_overlay_exit_id",
		}).AddRow("geo_nearest", nil, nil, "openvpn", "wireguard", "wireguard", 0, nil, nil, nil))
	// One round-trip: the clone interface's agent_id plus the COALESCE of its
	// explicitly configured overlay_provider_interface_id (validated to be an
	// overlay_providers interface on that same agent) and the by-agent fallback.
	// It must prefer the explicit column because the connect-time writer reads that
	// column too -- two rules for one column would make the reconciler rewrite
	// server_interface_id every tick to a value the live writer never uses.
	mock.ExpectQuery(`SELECT o\.agent_id,\s+COALESCE\(`).WithArgs(20).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id", "id"}).AddRow("agent-clone", 91))
	mock.ExpectExec(`INSERT INTO peer_routing_rules`).
		WithArgs(91, 200, sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 0))
}

func TestTsapAllOpenVPN_BypassDriftMarksClientChanged(t *testing.T) {
	g, mock := tsapAllGateway(t)
	db := g.dbManager.GetDB()

	tsapAllExpectOpenVPNClientSync(mock, true)

	changed, err := g.syncOpenVPNClientFields(context.Background(), db, 100, 200)
	if err != nil {
		t.Fatalf("syncOpenVPNClientFields: %v", err)
	}
	// changed=true is what appends the clone client to openvpnSyncedCloneClientIDs
	// in reconcileTwinAddUpdate, which is what triggers triggerExcludedNetworkCCDUpdate.
	// Reporting false here would land the corrected bypass rows in the DB and never
	// push the CCD to the agent — the stale routes would survive on the clone.
	if !changed {
		t.Fatal("bypass/excluded drift reported changed=false: the clone's CCD would never be pushed")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet/unexpected DB expectations (the bypass sync must actually run): %v", err)
	}
}

func TestTsapAllOpenVPN_ConvergedClientReportsUnchanged(t *testing.T) {
	g, mock := tsapAllGateway(t)
	db := g.dbManager.GetDB()

	tsapAllExpectOpenVPNClientSync(mock, false)

	changed, err := g.syncOpenVPNClientFields(context.Background(), db, 100, 200)
	if err != nil {
		t.Fatalf("syncOpenVPNClientFields: %v", err)
	}
	if changed {
		t.Fatal("converged OpenVPN client reported changed=true — every backstop tick would rewrite its CCD")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet/unexpected DB expectations: %v", err)
	}
}

// ----------------------------------------------------------------------------
// 4. A failing sync must never be masked as 'ok'
// ----------------------------------------------------------------------------

func TestTsapAllOpenVPN_BypassSyncErrorIsReturnedNotSwallowed(t *testing.T) {
	g, mock := tsapAllGateway(t)
	db := g.dbManager.GetDB()

	mock.ExpectExec(`UPDATE openvpn_clients AS c SET`).WithArgs(200, 100).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery(`SELECT interface_id, client_name FROM openvpn_clients`).WithArgs(200).
		WillReturnRows(sqlmock.NewRows([]string{"interface_id", "client_name"}).AddRow(20, "cli"))
	mock.ExpectQuery(`SELECT interface_id, static_ip, ccd_config FROM openvpn_clients`).WithArgs(100).
		WillReturnRows(sqlmock.NewRows([]string{"interface_id", "static_ip", "ccd_config"}).AddRow(20, nil, nil))
	mock.ExpectExec(`UPDATE openvpn_clients SET`).WillReturnResult(sqlmock.NewResult(0, 0))
	// The bypass EXCEPT-probe blows up.
	mock.ExpectQuery(`SELECT EXISTS`).WithArgs(100, 200).
		WillReturnError(sql.ErrConnDone)

	_, err := g.syncOpenVPNClientFields(context.Background(), db, 100, 200)
	if err == nil {
		t.Fatal("a failing bypass sync returned err=nil: reconcileTwinAddUpdate would not count syncFailed " +
			"and last_sync_status would stay 'ok' while the clone diverges")
	}
}

// TestTsapAllReconcile_FailingSyncSurfacesAsError drives reconcileTwinAddUpdate
// end-to-end and asserts the row it stamps on interface_twins. Nothing
// succeeded, so the status must be 'error' (not 'partial', and above all not
// 'ok').
func TestTsapAllReconcile_FailingSyncSurfacesAsError(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()
	mock.MatchExpectationsInOrder(false)
	pool := &ConnectionPoolManager{currentDB: db}
	g := &Gateway{connectionPool: pool, dbManager: &DatabaseManager{connectionPool: pool}}

	entCols := []string{"id", "client_name", "certificate_serial"}
	// Source interface 10 and clone interface 20 each hold the same client, so
	// matchTwinEntity pairs them and the per-client sync runs.
	mock.ExpectQuery(`FROM openvpn_clients`).WithArgs(10).
		WillReturnRows(sqlmock.NewRows(entCols).AddRow(100, "Laptop1-Shielded", "AA11"))
	mock.ExpectQuery(`FROM openvpn_clients`).WithArgs(20).
		WillReturnRows(sqlmock.NewRows(entCols).AddRow(200, "Laptop1-Shielded", "AA11"))
	// The per-client field sync fails.
	mock.ExpectExec(`UPDATE openvpn_clients AS c SET`).WillReturnError(sql.ErrConnDone)
	// Everything else (interface-level sync, clone apply) is left unexpected and
	// therefore also fails — which is the point: nothing landed.
	mock.ExpectExec(`UPDATE interface_twins`).
		WithArgs("error", sqlmock.AnyArg(), 7).
		WillReturnResult(sqlmock.NewResult(0, 1))

	g.reconcileTwinAddUpdate(context.Background(), TwinLink{
		ID: 7, Protocol: "openvpn", SourceInterfaceID: 10, CloneInterfaceID: 20, Autosync: true,
	}, false)

	// ExpectationsWereMet proves the interface_twins UPDATE ran with 'error'.
	// If the reconciler had swallowed the failure it would have stamped 'ok'
	// and this expectation would be unmet.
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("reconcile did not stamp last_sync_status='error' on a wholly-failed sync: %v", err)
	}
}

// ----------------------------------------------------------------------------
// 5. Manual sync must accept all three protocols
// ----------------------------------------------------------------------------

func TestTsapAllEntitySync_NormalizesAllThreeProtocols(t *testing.T) {
	cases := map[string]string{
		"":          "wireguard", // legacy clients omit the field
		"wireguard": "wireguard",
		"WireGuard": "wireguard",
		"awg":       "wireguard",
		"amneziawg": "wireguard",
		"openvpn":   "openvpn",
		"OpenVPN":   "openvpn",
		"ovpn":      "openvpn",
		"ipsec":     "ipsec",
		"IPSec":     "ipsec",
		"ikev2":     "ipsec",
	}
	for in, want := range cases {
		if got := normalizeEntitySyncProtocol(in); got != want {
			t.Errorf("normalizeEntitySyncProtocol(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestTsapAllEntitySync_NoProtocolIsRejectedAsUnsupported is the behavioural
// half: the dispatcher must route all three protocols to a real apply path.
// Each call runs against an empty sqlmock, so every one fails on DB access —
// what matters is the FAILURE MODE: "error" (it tried) and never
// "unsupported_protocol" ("WireGuard only").
func TestTsapAllEntitySync_NoProtocolIsRejectedAsUnsupported(t *testing.T) {
	for _, proto := range []string{"wireguard", "openvpn", "ipsec"} {
		t.Run(proto, func(t *testing.T) {
			g, _ := tsapAllGateway(t)
			resp := g.executeEntitySync(context.Background(), proto, 1, 2)
			if resp.Status == "unsupported_protocol" {
				t.Fatalf("protocol %q rejected as unsupported_protocol (%q) — manual sync must dispatch it",
					proto, resp.Error)
			}
		})
	}
}

// TestTsapAllPeersSyncRouteIsMultiProtocol guards the wiring itself. The
// dispatcher (HandleEntitySync) is only reachable if POST /api/v1/peers/sync is
// actually bound to it; bound to the WireGuard-only HandlePeerSync instead, an
// OpenVPN/IPSec pair still comes back "unsupported_protocol" no matter how
// correct the dispatcher is. RequireAdmin makes the route unreachable from a
// unit test, so the binding is asserted at its declaration site.
func TestTsapAllPeersSyncRouteIsMultiProtocol(t *testing.T) {
	src, err := os.ReadFile("peer_sync_routes.go")
	if err != nil {
		t.Fatalf("read peer_sync_routes.go: %v", err)
	}
	if !strings.Contains(string(src), "HandleEntitySync") {
		t.Fatal("POST /api/v1/peers/sync is not bound to HandleEntitySync: the multi-protocol " +
			"dispatcher is unreachable and OpenVPN/IPSec manual sync still fails with " +
			"'peer sync supports WireGuard/AmneziaWG only'")
	}
}

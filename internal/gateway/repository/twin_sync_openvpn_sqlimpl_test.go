package repository

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// TestOpenVPNSQL_SyncBypassNetworksToClone_KeysOnOpenVPNClientID is the headline
// OpenVPN gap. peer_bypass_networks is SHARED with WireGuard peers: WG rows key
// on peer_id, OpenVPN rows on openvpn_client_id. A copy of the WireGuard SQL
// would silently reconcile the wrong protocol's rows (and the IPSec sibling's
// column list would name description/updated_at, which this table does not have
// -- exactly the bug that made the clone-time copy error on every call).
func TestOpenVPNSQL_SyncBypassNetworksToClone_KeysOnOpenVPNClientID(t *testing.T) {
	db, mock, seen := newCapturingSQLMock(t)

	mock.ExpectQuery(`SELECT EXISTS\(`).
		WithArgs(11, 22).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM peer_bypass_networks WHERE openvpn_client_id = \$1`).
		WithArgs(22).
		WillReturnResult(sqlmock.NewResult(0, 5))
	mock.ExpectExec(`INSERT INTO peer_bypass_networks`).
		WithArgs(22, 11).
		WillReturnResult(sqlmock.NewResult(0, 4))
	mock.ExpectCommit()

	changed, err := NewOpenVPNSQL(db).SyncBypassNetworksToClone(context.Background(), 11, 22)
	if err != nil {
		t.Fatalf("SyncBypassNetworksToClone: %v", err)
	}
	if !changed {
		t.Error("changed=false although the two bypass sets diverged")
	}

	sqlMustMatch(t, seen,
		`INSERT INTO peer_bypass_networks \(openvpn_client_id, network, enabled, priority, network_type, created_at\)`,
		"OpenVPN bypass rows key on openvpn_client_id and the table has exactly these columns")
	sqlMustMatch(t, seen, `COALESCE\(network_type, 'bypass'\)`,
		"network_type is nullable on legacy rows; without the COALESCE the diff never converges")
	sqlMustNotMatch(t, seen, `\bpeer_id\b`,
		"keying on peer_id would reconcile WireGuard peers' bypass rows, not the OpenVPN client's")
	sqlMustNotMatch(t, seen, `\bdescription\b`,
		"peer_bypass_networks has no description column (unlike ipsec_bypass_networks)")
	sqlMustNotMatch(t, seen, `\bupdated_at\b`,
		"peer_bypass_networks has no updated_at column (unlike ipsec_bypass_networks)")

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_SyncBypassNetworksToClone_NoOpSkipsTx: identical sets must not
// open a transaction. A rewrite here re-issues every clone client's CCD, so an
// unguarded reconcile is a CCD storm on the 40s backstop tick.
func TestOpenVPNSQL_SyncBypassNetworksToClone_NoOpSkipsTx(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT EXISTS\(`).
		WithArgs(11, 22).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))

	changed, err := NewOpenVPNSQL(db).SyncBypassNetworksToClone(context.Background(), 11, 22)
	if err != nil {
		t.Fatalf("SyncBypassNetworksToClone: %v", err)
	}
	if changed {
		t.Error("changed=true on identical bypass sets")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_SyncInterfaceFieldsToClone_Columns pins the server settings the
// clone must inherit and the ones it must not. push_dns/push_routes are
// agent-polluted (the gateway prepends the owning agent's resolver and the agent
// writes the resolved list back on config-sync), so a verbatim compare differs
// forever and redeploys on every tick -- they are reconciled through the
// normalized Get/SetInterfacePushSets pair instead.
func TestOpenVPNSQL_SyncInterfaceFieldsToClone_Columns(t *testing.T) {
	db, mock, seen := newCapturingSQLMock(t)

	// Arg order is (cloneID, srcID).
	mock.ExpectExec(`UPDATE openvpn_interfaces AS c SET`).
		WithArgs(2548, 20).
		WillReturnResult(sqlmock.NewResult(0, 1))

	changed, err := NewOpenVPNSQL(db).SyncInterfaceFieldsToClone(context.Background(), 20, 2548)
	if err != nil {
		t.Fatalf("SyncInterfaceFieldsToClone: %v", err)
	}
	if !changed {
		t.Error("changed=false although the UPDATE affected a row")
	}

	// The columns with confirmed live drift plus the ones the gap list named.
	for _, col := range []string{
		"tls_mode", "protocol", "device_type", "topology", "cipher",
		"auth_digest", "tls_version_min", "keepalive_interval", "keepalive_timeout",
		"max_clients", "autostart", "overlay_routing_policy", "push_options",
	} {
		sqlMustMatch(t, seen, `\b`+col+`\s+=\s+s\.`+col,
			"user-authored OpenVPN server setting must be reconciled onto the clone")
		sqlMustMatch(t, seen, `c\.`+col+`\s+IS DISTINCT FROM s\.`+col,
			"every SET column needs a matching guard predicate")
	}
	for _, col := range []string{
		"push_dns", "push_routes",
		"server_network", "listen_port", "listen_address", "agent_id", "interface_name",
		"server_key_encrypted", "tls_auth_key", "tls_crypt_key", "ca_id",
		"management_port", "systemd_enabled", "config_file_path",
	} {
		sqlMustNotMatch(t, seen, `\b`+col+`\b`,
			"agent-polluted, re-homed, secret or runtime column -- a verbatim copy fights the agent's config-sync")
	}

	// tun_mtu is PER-PATH HOST TUNING, not portable user intent, so it is excluded
	// on purpose. An earlier revision of this test asserted the opposite; it was
	// wrong. The clone terminates a different path than the source (different agent,
	// different upstream, different encapsulation overhead), and lowering an
	// interface's MTU is exactly the remedy an operator reaches for when that path
	// blackholes on PMTU -- a failure mode this deployment has already hit. Copying
	// the source's value would revert that hand-tuned fix on the very next 40s
	// backstop tick and redeploy the interface, forever: the operator can never win
	// against the reconciler. (Today's live rows happen to agree -- every OpenVPN
	// tun_mtu is 1320 bar the two non-shield interfaces at 1420 -- so this is not
	// storming at this instant; it is the guard that stops it from ever starting.)
	sqlMustNotMatch(t, seen, `\btun_mtu\b`,
		"tun_mtu is host/path-tuned: copying it clobbers a deliberate per-clone PMTU fix "+
			"and then rewrites it on every reconcile tick")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_SyncInterfaceFieldsToClone_NoOp pins the steady state.
func TestOpenVPNSQL_SyncInterfaceFieldsToClone_NoOp(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`UPDATE openvpn_interfaces AS c SET`).
		WithArgs(2548, 20).
		WillReturnResult(sqlmock.NewResult(0, 0))

	changed, err := NewOpenVPNSQL(db).SyncInterfaceFieldsToClone(context.Background(), 20, 2548)
	if err != nil {
		t.Fatalf("SyncInterfaceFieldsToClone: %v", err)
	}
	if changed {
		t.Error("changed=true on a converged twin -- this is a redeploy storm")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_SyncClientFieldsToClone_ExcludesRehomedAddresses: static_ip and
// ccd_config both carry addresses out of the SOURCE interface's subnet. The
// clone lives on its own subnet, so a verbatim copy re-injects the source's
// ifconfig-push address into the clone's CCD -- and, because the clone's rebased
// value can never equal the source's, the guard fires on every reconcile.
func TestOpenVPNSQL_SyncClientFieldsToClone_ExcludesRehomedAddresses(t *testing.T) {
	db, mock, seen := newCapturingSQLMock(t)

	mock.ExpectExec(`UPDATE openvpn_clients AS c SET`).
		WithArgs(22, 11).
		WillReturnResult(sqlmock.NewResult(0, 0))

	changed, err := NewOpenVPNSQL(db).SyncClientFieldsToClone(context.Background(), 11, 22)
	if err != nil {
		t.Fatalf("SyncClientFieldsToClone: %v", err)
	}
	if changed {
		t.Error("changed=true on a converged clone client")
	}

	sqlMustNotMatch(t, seen, `\bstatic_ip\b`,
		"static_ip is an address in the source's pool -- it must be rebased, not copied")
	sqlMustNotMatch(t, seen, `\bccd_config\b`,
		"ccd_config embeds the source subnet's ifconfig-push address -- it must be rebased, not copied")
	sqlMustNotMatch(t, seen, `\bassigned_ip\b`,
		"assigned_ip is re-homed onto the clone's pool")
	sqlMustNotMatch(t, seen, `\bcertificate_serial\b`,
		"certificate_serial is the twin match key -- mutating it breaks pairing")
	for _, col := range []string{"client_name", "push_routes", "iroute", "user_id", "expires_at", "certificate_revoked"} {
		sqlMustMatch(t, seen, `\b`+col+`\s+= s\.`+col,
			"this per-client setting is synced today and must stay synced")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_SetClientRehomedFields verifies the two rebased text fields are
// written under an IS DISTINCT FROM guard, so a converged clone triggers no CCD
// rewrite.
func TestOpenVPNSQL_SetClientRehomedFields(t *testing.T) {
	db, mock, seen := newCapturingSQLMock(t)

	mock.ExpectExec(`UPDATE openvpn_clients SET`).
		WithArgs(22, "10.101.126.7", "ifconfig-push 10.101.126.7 255.255.255.0").
		WillReturnResult(sqlmock.NewResult(0, 0))

	changed, err := NewOpenVPNSQL(db).SetClientRehomedFields(context.Background(), 22,
		sql.NullString{String: "10.101.126.7", Valid: true},
		sql.NullString{String: "ifconfig-push 10.101.126.7 255.255.255.0", Valid: true})
	if err != nil {
		t.Fatalf("SetClientRehomedFields: %v", err)
	}
	if changed {
		t.Error("changed=true although the guard matched nothing")
	}
	sqlMustMatch(t, seen, `static_ip\s+IS DISTINCT FROM \$2`,
		"the write must be guarded or every reconcile rewrites the clone's CCD")
	sqlMustMatch(t, seen, `ccd_config IS DISTINCT FROM \$3`,
		"the write must be guarded or every reconcile rewrites the clone's CCD")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_GetInterfacePushSets verifies the push-set + owning-agent read
// that feeds the agent-DNS normalization.
func TestOpenVPNSQL_GetInterfacePushSets(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT COALESCE\(push_dns, '\{\}'\), COALESCE\(push_routes, '\{\}'\), agent_id`).
		WithArgs(2548).
		WillReturnRows(sqlmock.NewRows([]string{"push_dns", "push_routes", "agent_id"}).
			AddRow([]byte(`{10.100.255.5,10.100.10.150}`),
				[]byte(`{10.100.255.5 255.255.255.255 vpn_gateway}`),
				"agent-privycs-edge-arm"))

	dns, routes, agentID, err := NewOpenVPNSQL(db).GetInterfacePushSets(context.Background(), 2548)
	if err != nil {
		t.Fatalf("GetInterfacePushSets: %v", err)
	}
	if len(dns) != 2 || dns[0] != "10.100.255.5" {
		t.Errorf("push_dns = %v, want the agent resolver first", dns)
	}
	if len(routes) != 1 {
		t.Errorf("push_routes = %v, want 1 entry", routes)
	}
	if agentID != "agent-privycs-edge-arm" {
		t.Errorf("agent_id = %q", agentID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_SetInterfacePushSets_NoOp: the normalized push sets already
// match, so nothing is written. Without the guard this write would fight the
// agent's config-sync write-back and redeploy the twin forever.
func TestOpenVPNSQL_SetInterfacePushSets_NoOp(t *testing.T) {
	db, mock, seen := newCapturingSQLMock(t)

	mock.ExpectExec(`UPDATE openvpn_interfaces SET`).
		WithArgs(2548, sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 0))

	changed, err := NewOpenVPNSQL(db).SetInterfacePushSets(context.Background(), 2548,
		[]string{"10.100.255.5"}, []string{"10.100.255.5 255.255.255.255 vpn_gateway"})
	if err != nil {
		t.Fatalf("SetInterfacePushSets: %v", err)
	}
	if changed {
		t.Error("changed=true although the push sets already matched")
	}
	sqlMustMatch(t, seen, `COALESCE\(push_dns, '\{\}'\)\s+IS DISTINCT FROM \$2::text\[\]`,
		"a NULL column and an empty set must not read as a change")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// srcRoutingRuleRows builds the loadSourceRoutingRule projection.
func srcRoutingRuleRows(policy string, providerPeerID any) *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"routing_policy", "round_robin_region", "round_robin_interval_seconds",
		"client_protocol", "exit_protocol", "protocol_preference", "priority",
		"routing_provider_peer_id", "openvpn_exit_id", "ipsec_overlay_exit_id",
	}).AddRow(policy, nil, nil, "openvpn", "wireguard", "wireguard", 0, providerPeerID, nil, nil)
}

// expectCloneProviderInterface stubs resolveCloneProviderInterface: the clone's
// openvpn interface -> its agent -> that agent's overlay_providers WG interface.
//
// This indirection is the whole point. peer_routing_rules.server_interface_id is
// FK-checked against wireguard_interfaces(id), and every live OpenVPN rule holds
// the owning agent's wgVPNProviders* interface. Writing the openvpn_interfaces.id
// there -- which an earlier revision did -- raises a foreign-key violation on
// every single insert, so the clone never gets a routing rule at all.
// The resolution is ONE round-trip: a single row carrying the clone interface's
// agent_id alongside the COALESCE of (a) the explicitly configured
// overlay_provider_interface_id -- validated to really be an overlay_providers
// interface on that same agent -- and (b) the by-agent fallback lookup. It must
// stay one statement and prefer the explicit column, because the connect-time
// writer (GetClientProviderInterfaceID) reads that column too: two different rules
// for one column is how drift is born, and the reconciler would then rewrite
// server_interface_id every tick to a value the live writer never uses.
func expectCloneProviderInterface(mock sqlmock.Sqlmock, cloneInterfaceID int, agentID string, providerInterfaceID int) {
	mock.ExpectQuery(`SELECT o\.agent_id,\s+COALESCE\(`).
		WithArgs(cloneInterfaceID).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id", "id"}).
			AddRow(agentID, providerInterfaceID))
}

// TestOpenVPNSQL_SyncRoutingRuleToClone_NoOp: the guarded upsert touches no row, so
// the reconciler reports no change. It must also never DELETE.
func TestOpenVPNSQL_SyncRoutingRuleToClone_NoOp(t *testing.T) {
	db, mock, seen := newCapturingSQLMock(t)

	mock.ExpectQuery(`FROM peer_routing_rules\s+WHERE openvpn_client_id = \$1 AND enabled = true`).
		WithArgs(11).
		WillReturnRows(srcRoutingRuleRows("geo_nearest", nil))
	expectCloneProviderInterface(mock, 2548, "agent-clone", 91)
	mock.ExpectExec(`INSERT INTO peer_routing_rules`).
		WithArgs(91, 22, sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 0))

	changed, err := NewOpenVPNSQL(db).SyncRoutingRuleToClone(context.Background(), 11, 22, 2548)
	if err != nil {
		t.Fatalf("SyncRoutingRuleToClone: %v", err)
	}
	if changed {
		t.Error("changed=true although the routing policy already matched -- a reconcile that " +
			"always reports changed re-deploys the production overlay forever")
	}

	sqlMustMatch(t, seen,
		`ON CONFLICT \(openvpn_client_id\) WHERE openvpn_client_id IS NOT NULL AND enabled = true`,
		"the arbiter must be the partial unique index that actually exists, predicate repeated "+
			"verbatim -- Postgres will not match a partial index otherwise")
	sqlMustMatch(t, seen, `protocol_preference\s+= EXCLUDED\.protocol_preference`,
		"protocol_preference drift ('any' on the clone vs 'wireguard' on the source) is a confirmed live gap")
	sqlMustMatch(t, seen, `routing_policy\s+IS DISTINCT FROM EXCLUDED\.routing_policy`,
		"the DO UPDATE needs an IS DISTINCT FROM guard or a converged twin reports changed=true forever")
	sqlMustNotMatch(t, seen, `(?i)\bDELETE\b`,
		"routing state must never be deleted by absence -- that broke production in v0.9.0.12")
	for _, col := range []string{
		"ipsec_connection_id", "round_robin_last_rotation", "round_robin_current_index",
		"peer_country_code",
	} {
		sqlMustNotMatch(t, seen, `\b`+col+`\b`,
			"runtime cursor / other rule variant -- copying it points the clone at a foreign row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_SyncRoutingRuleToClone_WritesProviderInterfaceNotOpenVPNInterface
// is the regression test for the foreign-key violation: server_interface_id must
// be the clone AGENT's overlay_providers WireGuard interface, never the
// openvpn_interfaces.id it was handed.
func TestOpenVPNSQL_SyncRoutingRuleToClone_WritesProviderInterfaceNotOpenVPNInterface(t *testing.T) {
	db, mock, _ := newCapturingSQLMock(t)

	mock.ExpectQuery(`FROM peer_routing_rules\s+WHERE openvpn_client_id = \$1 AND enabled = true`).
		WithArgs(11).
		WillReturnRows(srcRoutingRuleRows("geo_nearest", nil))
	expectCloneProviderInterface(mock, 2548, "agent-clone", 91)
	// Ordinal 0 is server_interface_id: 91 (wireguard_interfaces), NOT 2548.
	mock.ExpectExec(`INSERT INTO peer_routing_rules`).
		WithArgs(91, 22, sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))

	changed, err := NewOpenVPNSQL(db).SyncRoutingRuleToClone(context.Background(), 11, 22, 2548)
	if err != nil {
		t.Fatalf("SyncRoutingRuleToClone: %v", err)
	}
	if !changed {
		t.Error("changed=false although a rule was created on the clone")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v -- server_interface_id must be the clone agent's "+
			"overlay_providers WG interface (FK -> wireguard_interfaces)", err)
	}
}

// TestOpenVPNSQL_SyncRoutingRuleToClone_InsertsWhenCloneHasNone covers the live
// gap: source clients carry a routing rule and their clones have none. Under
// 'manual' the pinned exit binding is seeded, RE-MAPPED onto the clone's agent --
// exit IDs are agent-scoped, so copying the source's ID verbatim points the clone
// at a row on a foreign agent.
func TestOpenVPNSQL_SyncRoutingRuleToClone_InsertsWhenCloneHasNone(t *testing.T) {
	db, mock, seen := newCapturingSQLMock(t)

	mock.ExpectQuery(`FROM peer_routing_rules\s+WHERE openvpn_client_id = \$1 AND enabled = true`).
		WithArgs(11).
		WillReturnRows(srcRoutingRuleRows("manual", 501))
	expectCloneProviderInterface(mock, 2548, "agent-clone", 91)
	// The source's provider peer 501 is re-resolved to the clone agent's peer 777.
	mock.ExpectQuery(`FROM wireguard_peers p1`).
		WithArgs(int64(501), "agent-clone").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(777))
	mock.ExpectExec(`INSERT INTO peer_routing_rules`).
		WithArgs(91, 22, int64(777), sqlmock.AnyArg(), sqlmock.AnyArg(),
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), true).
		WillReturnResult(sqlmock.NewResult(0, 1))

	changed, err := NewOpenVPNSQL(db).SyncRoutingRuleToClone(context.Background(), 11, 22, 2548)
	if err != nil {
		t.Fatalf("SyncRoutingRuleToClone: %v", err)
	}
	if !changed {
		t.Error("changed=false although a rule was created on the clone")
	}
	sqlMustMatch(t, seen, `WHERE openvpn_client_id = \$1 AND enabled = true`,
		"the rule is sourced from the source client's ENABLED rule only")
	sqlMustMatch(t, seen, `w2\.interface_role = 'overlay_providers'`,
		"the exit binding must be re-resolved on the CLONE's agent, not copied verbatim")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_SyncRoutingRuleToClone_SourceHasNoRule: absence on the source is
// not a delete instruction. The clone keeps whatever routing state it has and
// nothing is written.
func TestOpenVPNSQL_SyncRoutingRuleToClone_SourceHasNoRule(t *testing.T) {
	db, mock, seen := newCapturingSQLMock(t)

	mock.ExpectQuery(`FROM peer_routing_rules\s+WHERE openvpn_client_id = \$1 AND enabled = true`).
		WithArgs(11).
		WillReturnError(sql.ErrNoRows)

	changed, err := NewOpenVPNSQL(db).SyncRoutingRuleToClone(context.Background(), 11, 22, 2548)
	if err != nil {
		t.Fatalf("SyncRoutingRuleToClone: %v", err)
	}
	if changed {
		t.Error("changed=true although the source has no rule to propagate")
	}
	sqlMustNotMatch(t, seen, `(?i)\b(INSERT|UPDATE|DELETE)\b`,
		"a source without a rule must leave the clone's routing state alone")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_SyncRoutingRuleToClone_NoProviderInterfaceErrors: server_interface_id
// is NOT NULL and FK-checked. If the clone's agent has no overlay_providers
// interface no rule can legally be written, and that must reach the caller's
// failure counter -- silently writing nothing is how this class of bug hides.
func TestOpenVPNSQL_SyncRoutingRuleToClone_NoProviderInterfaceErrors(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`FROM peer_routing_rules\s+WHERE openvpn_client_id = \$1 AND enabled = true`).
		WithArgs(11).
		WillReturnRows(srcRoutingRuleRows("geo_nearest", nil))
	mock.ExpectQuery(`SELECT agent_id FROM openvpn_interfaces WHERE id = \$1`).
		WithArgs(2548).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id"}).AddRow("agent-clone"))
	mock.ExpectQuery(`FROM wireguard_interfaces`).
		WithArgs("agent-clone").
		WillReturnError(sql.ErrNoRows)

	changed, err := NewOpenVPNSQL(db).SyncRoutingRuleToClone(context.Background(), 11, 22, 2548)
	if err == nil {
		t.Fatal("no overlay_providers interface on the clone agent must be an ERROR: the insert " +
			"cannot satisfy the NOT NULL + FK on server_interface_id, and a swallowed failure " +
			"reports last_sync_status='ok' on a twin that has no routing rule at all")
	}
	if changed {
		t.Error("changed=true although nothing was written")
	}
}

// TestOpenVPNSQL_SyncPoolAssignmentsToClone_NoOpSkipsTx: identical assignments
// must not open a transaction.
func TestOpenVPNSQL_SyncPoolAssignmentsToClone_NoOpSkipsTx(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT EXISTS\(`).
		WithArgs(20, 2548).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))

	changed, err := NewOpenVPNSQL(db).SyncPoolAssignmentsToClone(context.Background(), 20, 2548)
	if err != nil {
		t.Fatalf("SyncPoolAssignmentsToClone: %v", err)
	}
	if changed {
		t.Error("changed=true on identical pool assignments")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_SyncPoolAssignmentsToClone_Diff verifies the scoped
// DELETE+re-INSERT and that the per-side counters are left alone.
func TestOpenVPNSQL_SyncPoolAssignmentsToClone_Diff(t *testing.T) {
	db, mock, seen := newCapturingSQLMock(t)

	mock.ExpectQuery(`SELECT EXISTS\(`).
		WithArgs(20, 2548).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM interface_pool_assignments`).
		WithArgs(2548).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO interface_pool_assignments`).
		WithArgs(2548, 20).
		WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectCommit()

	changed, err := NewOpenVPNSQL(db).SyncPoolAssignmentsToClone(context.Background(), 20, 2548)
	if err != nil {
		t.Fatalf("SyncPoolAssignmentsToClone: %v", err)
	}
	if !changed {
		t.Error("changed=false although the assignments diverged")
	}
	sqlMustMatch(t, seen, `interface_vpn_type = 'openvpn'`,
		"the reconciler must only touch this interface's OpenVPN pool rows, never the WireGuard ones")
	for _, col := range []string{"total_traffic_bytes", "selection_count", "last_used_at"} {
		sqlMustNotMatch(t, seen, `\b`+col+`\b`,
			"per-side telemetry counter -- copying it would overwrite the clone's own traffic history")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

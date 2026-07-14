package repository

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// TestIPSecSQL_CopyConnectionBypassNetworks_ColumnList pins the clone-time copy
// that used to name updated_at -- a column ipsec_bypass_networks does not have --
// so the statement errored on every call and the caller discarded the error.
// network_type must be carried or an "excluded" network degrades to a "bypass".
func TestIPSecSQL_CopyConnectionBypassNetworks_ColumnList(t *testing.T) {
	db, mock, seen := newCapturingSQLMock(t)

	mock.ExpectExec(`INSERT INTO ipsec_bypass_networks`).
		WithArgs(99, 7).
		WillReturnResult(sqlmock.NewResult(0, 2))

	if err := NewIPSecSQL(db).CopyConnectionBypassNetworks(context.Background(), 99, 7); err != nil {
		t.Fatalf("CopyConnectionBypassNetworks: %v", err)
	}
	sqlMustMatch(t, seen,
		`INSERT INTO ipsec_bypass_networks \(connection_id, network, description, enabled, priority, network_type, created_at\)`,
		"ipsec_bypass_networks HAS description but has NO updated_at -- the column list must match the table exactly")
	sqlMustNotMatch(t, seen, `\bupdated_at\b`,
		"ipsec_bypass_networks has no updated_at column -- naming it errors on every call")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSQL_SyncConnectionFieldsToClone_Columns pins the biggest IPSec
// finding: virtual_ip / virtual_ip_ipv6 must NOT be synced. They are
// pool-assigned addresses, the clone owns its own pool, and SetConnectionConnected
// writes the real VIP back at connect time -- so syncing them un-homes every clone
// AND makes the guard fire on every backstop tick, re-deploying swanctl forever
// without ever converging. device_type has confirmed live drift and must be synced.
func TestIPSecSQL_SyncConnectionFieldsToClone_Columns(t *testing.T) {
	db, mock, seen := newCapturingSQLMock(t)

	// Arg order is (cloneConnID, srcConnID).
	mock.ExpectExec(`UPDATE ipsec_connections AS c SET`).
		WithArgs(88, 77).
		WillReturnResult(sqlmock.NewResult(0, 1))

	changed, err := NewIPSecSQL(db).SyncConnectionFieldsToClone(context.Background(), 77, 88)
	if err != nil {
		t.Fatalf("SyncConnectionFieldsToClone: %v", err)
	}
	if !changed {
		t.Error("changed=false although the UPDATE affected a row")
	}

	for _, col := range []string{"device_type", "description", "rekey_time", "expires_at"} {
		sqlMustMatch(t, seen, `\b`+col+`\s+= s\.`+col,
			"newly reconciled connection column (device_type drift is confirmed live on all three clones)")
		sqlMustMatch(t, seen, `c\.`+col+`\s+IS DISTINCT FROM s\.`+col,
			"every SET column needs a matching guard predicate")
	}
	sqlMustMatch(t, seen, `request_virtual_ip\s+= s\.request_virtual_ip`,
		"request_virtual_ip is a boolean SETTING (ask the pool for a VIP), not an address -- it stays synced")
	sqlMustNotMatch(t, seen, `[\s,.]virtual_ip`,
		"virtual_ip / virtual_ip_ipv6 are pool-assigned addresses -- syncing them drags the clone onto the source subnet and never converges")
	sqlMustNotMatch(t, seen, `\bpsk_encrypted\b`,
		"the per-connection PSK is a secret re-sealed for the clone agent by the migration hooks")
	sqlMustNotMatch(t, seen, `\beap_password_encrypted\b`,
		"per-connection EAP password is a secret, re-sealed by the migration hooks")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSQL_SyncConnectionFieldsToClone_NoOp pins the steady state: a
// converged connection must not report a change, because the caller turns
// changed=true into a full swanctl re-deploy of the clone.
func TestIPSecSQL_SyncConnectionFieldsToClone_NoOp(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`UPDATE ipsec_connections AS c SET`).
		WithArgs(88, 77).
		WillReturnResult(sqlmock.NewResult(0, 0))

	changed, err := NewIPSecSQL(db).SyncConnectionFieldsToClone(context.Background(), 77, 88)
	if err != nil {
		t.Fatalf("SyncConnectionFieldsToClone: %v", err)
	}
	if changed {
		t.Error("changed=true on a converged connection -- this is a swanctl re-deploy storm")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSQL_SyncInterfaceFieldsToClone_Columns covers the confirmed live
// drift (eap_enabled true on the source, false on all three clones -- EAP is dead
// on every twin today; encap likewise) and pins the identity / re-homed / PKI
// columns out of the SET list.
func TestIPSecSQL_SyncInterfaceFieldsToClone_Columns(t *testing.T) {
	db, mock, seen := newCapturingSQLMock(t)

	mock.ExpectExec(`UPDATE ipsec_interfaces AS c SET`).
		WithArgs(27, 10).
		WillReturnResult(sqlmock.NewResult(0, 1))

	changed, err := NewIPSecSQL(db).SyncInterfaceFieldsToClone(context.Background(), 10, 27)
	if err != nil {
		t.Fatalf("SyncInterfaceFieldsToClone: %v", err)
	}
	if !changed {
		t.Error("changed=false although the UPDATE affected a row")
	}

	for _, col := range []string{
		"eap_enabled", "eap_identity", "eap_method", "encap", "mobike", "esp_lifetime",
		"local_ts", "remote_ts", "start_action", "mode", "pq_safe", "ppk_id",
		"ppk_secret_encrypted", "autostart", "overlay_routing_policy",
		"remote_id", "remote_addrs", "replay_window", "send_cert", "send_cert_request",
	} {
		sqlMustMatch(t, seen, `\b`+col+`\s+= s\.`+col,
			"interface setting the clone needs or the client cannot authenticate against it")
		sqlMustMatch(t, seen, `c\.`+col+`\s+IS DISTINCT FROM s\.`+col,
			"SET list and guard must stay in lockstep")
	}
	// ppk_secret_encrypted and psk_encrypted are SHARED secrets (the client
	// profile carries the identical value); the clone's own PKI is not.
	sqlMustMatch(t, seen, `psk_encrypted\s+= s\.psk_encrypted`,
		"the PSK is shared with the client profile -- the clone must present the same one")
	for _, col := range []string{
		"agent_id", "interface_name", "listen_address", "listen_port", "nat_port",
		"local_addrs", "local_id", "public_cert_domain",
		"ca_id", "local_cert_id", "remote_cert_id", "local_key_encrypted",
		"virtual_ip_pool", "overlay_provider_interface_id", "is_running", "last_error",
	} {
		sqlMustNotMatch(t, seen, `\b`+col+`\b`,
			"identity, re-homed address state, the clone's own PKI or runtime state -- never a verbatim copy")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSQL_SyncInterfaceFieldsToClone_NoOp pins the steady state.
func TestIPSecSQL_SyncInterfaceFieldsToClone_NoOp(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`UPDATE ipsec_interfaces AS c SET`).
		WithArgs(27, 10).
		WillReturnResult(sqlmock.NewResult(0, 0))

	changed, err := NewIPSecSQL(db).SyncInterfaceFieldsToClone(context.Background(), 10, 27)
	if err != nil {
		t.Fatalf("SyncInterfaceFieldsToClone: %v", err)
	}
	if changed {
		t.Error("changed=true on a converged interface -- this is a swanctl re-deploy storm")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// EAP credential timestamps. updated_at is the CONTENT MARKER the password
// reconcile runs on: a clone row is up to date exactly when it is not OLDER than
// its source row. eapSrcStamp/eapCloneStamp model a converged twin (the clone was
// written after the source, by the reconcile itself); eapNewerSrcStamp models a
// source credential rewritten afterwards — the only trace a password change
// leaves, since the ciphertexts are incomparable.
var (
	eapSrcStamp      = time.Date(2026, 2, 13, 18, 18, 38, 0, time.UTC)
	eapCloneStamp    = time.Date(2026, 7, 12, 17, 42, 44, 0, time.UTC)
	eapNewerSrcStamp = time.Date(2026, 7, 13, 9, 0, 0, 0, time.UTC)
)

// eapUserRows builds the listEAPUsers projection:
// username, password_encrypted, enabled, updated_at.
func eapUserRows(users ...[4]any) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{"username", "password_encrypted", "enabled", "updated_at"})
	for _, u := range users {
		rows.AddRow(u[0], u[1], u[2], u[3])
	}
	return rows
}

// TestIPSecSQL_SyncEAPUsersToClone_NoOpSkipsTx: equal credential sets must not
// open a transaction -- EAP users only reach the agent through the interface
// re-deploy that changed=true triggers.
//
// The ciphertexts deliberately DIFFER between source and clone: password_encrypted
// is an AES-GCM envelope sealed with the OWNING AGENT's key, and a cross-agent twin
// re-seals it (peer_clone_move_ipsec.go). A converged twin therefore has unequal
// blobs for the same password, and comparing them is what must NOT happen.
func TestIPSecSQL_SyncEAPUsersToClone_NoOpSkipsTx(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT username, COALESCE\(password_encrypted, ''\), enabled`).
		WithArgs(10).
		WillReturnRows(eapUserRows([4]any{"alice", "v2:sealed-for-source-agent", true, eapSrcStamp}))
	mock.ExpectQuery(`SELECT username, COALESCE\(password_encrypted, ''\), enabled`).
		WithArgs(27).
		WillReturnRows(eapUserRows([4]any{"alice", "v2:resealed-for-clone-agent", true, eapCloneStamp}))

	changed, err := NewIPSecSQL(db).SyncEAPUsersToClone(context.Background(), 10, 27)
	if err != nil {
		t.Fatalf("SyncEAPUsersToClone: %v", err)
	}
	if changed {
		t.Error("changed=true on identical EAP user sets -- a re-sealed (byte-different) " +
			"ciphertext for the same password must not read as drift: AES-GCM picks a fresh " +
			"nonce per seal, so a blob-level diff can NEVER converge and every backstop tick " +
			"would re-deploy the twin forever")
	}
	// No ExpectBegin: a converged set must not open a transaction.
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSQL_SyncEAPUsersToClone_Diff: clone-only usernames ARE deleted here
// (unlike routing state) -- a credential removed on the source must stop
// authenticating on the clone -- a new username is inserted with its password, and
// a diverging enabled flag is corrected.
//
// The clone's existing password_encrypted must NEVER be overwritten from the
// source: it is sealed for the SOURCE agent, so the clone's agent cannot decrypt
// it and every EAP-MSCHAPv2 login against the twin would fail with "credentials
// invalid".
func TestIPSecSQL_SyncEAPUsersToClone_Diff(t *testing.T) {
	db, mock, seen := newCapturingSQLMock(t)

	mock.ExpectQuery(`SELECT username, COALESCE\(password_encrypted, ''\), enabled`).
		WithArgs(10).
		WillReturnRows(eapUserRows(
			[4]any{"alice", "v2:src-alice", true, eapSrcStamp}, // exists on clone, enabled flag diverges
			[4]any{"carol", "v2:src-carol", true, eapSrcStamp}, // new -> insert
		))
	mock.ExpectQuery(`SELECT username, COALESCE\(password_encrypted, ''\), enabled`).
		WithArgs(27).
		WillReturnRows(eapUserRows(
			[4]any{"alice", "v2:clone-alice", false, eapCloneStamp},
			[4]any{"bob", "v2:clone-bob", true, eapCloneStamp}, // removed on source -> delete
		))
	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM ipsec_eap_users`).
		WithArgs(27, "bob").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO ipsec_eap_users`).
		WithArgs(27, "carol", "v2:src-carol", true).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE ipsec_eap_users SET enabled`).
		WithArgs(27, "alice", true).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	// allowDelete=true: this is the BACKSTOP pass. Removal is confined to it (see
	// SyncEAPUsersToCloneWithReseal) so that a single transient empty source read on
	// the event path cannot wipe every credential the clone has. Revocation still
	// propagates -- it just does so here.
	changed, err := NewIPSecSQL(db).SyncEAPUsersToCloneWithReseal(context.Background(), 10, 27, nil, true)
	if err != nil {
		t.Fatalf("SyncEAPUsersToCloneWithReseal: %v", err)
	}
	if !changed {
		t.Error("changed=false although the EAP user sets diverged")
	}

	sqlMustMatch(t, seen, `DELETE FROM ipsec_eap_users WHERE interface_id = \$1 AND username = \$2`,
		"a credential removed on the source must stop authenticating on the clone")
	sqlMustMatch(t, seen, `ON CONFLICT \(interface_id, username\) DO UPDATE SET`,
		"the arbiter must be the (interface_id, username) unique index")
	sqlMustMatch(t, seen, `WHERE ipsec_eap_users\.enabled IS DISTINCT FROM EXCLUDED\.enabled`,
		"the DO UPDATE needs a guard or an unchanged username counts as a change")
	sqlMustMatch(t, seen, `enabled IS DISTINCT FROM \$3`,
		"the enabled-toggle UPDATE needs the same guard")

	// The two statements that would break EAP on every cross-agent twin.
	sqlMustNotMatch(t, seen, `password_encrypted\s*=\s*EXCLUDED\.password_encrypted`,
		"overwriting the clone's re-sealed credential with a SOURCE-agent-sealed blob makes "+
			"every EAP login against the twin fail -- the password is agent-key sealed")
	sqlMustNotMatch(t, seen, `password_encrypted IS DISTINCT FROM`,
		"diffing an AES-GCM ciphertext can never converge (fresh nonce per seal) -- it reports "+
			"changed=true on every tick and re-deploys the twin forever")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSQL_SyncEAPUsersToCloneWithReseal_SealsNewPasswordForCloneAgent: a NEW
// username has no clone-side blob yet, so one must be created that the CLONE's
// agent can open. The reseal hook is what produces it; a verbatim copy would hand
// the clone a source-sealed blob it cannot decrypt.
func TestIPSecSQL_SyncEAPUsersToCloneWithReseal_SealsNewPasswordForCloneAgent(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT username, COALESCE\(password_encrypted, ''\), enabled`).
		WithArgs(10).
		WillReturnRows(eapUserRows([4]any{"carol", "v2:sealed-for-source", true, eapSrcStamp}))
	mock.ExpectQuery(`SELECT username, COALESCE\(password_encrypted, ''\), enabled`).
		WithArgs(27).
		WillReturnRows(eapUserRows())
	mock.ExpectBegin()
	mock.ExpectExec(`INSERT INTO ipsec_eap_users`).
		WithArgs(27, "carol", "v2:sealed-for-clone", true).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	reseal := func(stored string) string {
		if stored != "v2:sealed-for-source" {
			t.Errorf("reseal got %q, want the SOURCE blob", stored)
		}
		return "v2:sealed-for-clone"
	}

	changed, err := NewIPSecSQL(db).SyncEAPUsersToCloneWithReseal(context.Background(), 10, 27, reseal, true)
	if err != nil {
		t.Fatalf("SyncEAPUsersToCloneWithReseal: %v", err)
	}
	if !changed {
		t.Error("changed=false although a credential was created on the clone")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSQL_SyncEAPUsersToClone_ErrorReachesCaller: a failing write must not be
// swallowed -- the caller's failure counter is what turns last_sync_status into
// 'error' instead of a lying 'ok'.
func TestIPSecSQL_SyncEAPUsersToClone_ErrorReachesCaller(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT username, COALESCE\(password_encrypted, ''\), enabled`).
		WithArgs(10).
		WillReturnRows(eapUserRows([4]any{"carol", "v2:src", true, eapSrcStamp}))
	mock.ExpectQuery(`SELECT username, COALESCE\(password_encrypted, ''\), enabled`).
		WithArgs(27).
		WillReturnRows(eapUserRows())
	mock.ExpectBegin()
	mock.ExpectExec(`INSERT INTO ipsec_eap_users`).
		WillReturnError(errSyncProbe)
	mock.ExpectRollback()

	changed, err := NewIPSecSQL(db).SyncEAPUsersToClone(context.Background(), 10, 27)
	if err == nil {
		t.Fatal("a failing INSERT must reach the caller -- a swallowed error reports a healthy sync")
	}
	if changed {
		t.Error("changed=true although the transaction was rolled back")
	}
}

// TestIPSecSQL_SyncConnectionFieldsToClone_RemoteAddressNotSynced pins the
// agent-written column OUT of the connection sync.
//
// cmd/agent's ipsec_sa_monitor reports the live SA's peer address; the gateway
// writes it onto ipsec_connections.remote_address in SetConnectionConnected and in
// IPSecIPChangeSQL.UpdateIPSecConnectionRemoteAddress (mobile roaming). Source and
// clone are served by DIFFERENT agents, each seeing whichever public IP the client
// presents to IT, so the two rows legitimately differ. Copying the source's value
// therefore loses the race against the clone's own agent forever: agent writes the
// observed IP -> next backstop tick sees a divergence -> changed=true -> and
// because IPSec has no incremental agent command, the clone's entire swanctl
// config is re-deployed, tearing down the tunnel that reported the address. Every
// 40 seconds. This is the failure mode that already took the overlay down once.
func TestIPSecSQL_SyncConnectionFieldsToClone_RemoteAddressNotSynced(t *testing.T) {
	db, mock, seen := newCapturingSQLMock(t)

	mock.ExpectExec(`UPDATE ipsec_connections AS c SET`).
		WithArgs(88, 77).
		WillReturnResult(sqlmock.NewResult(0, 0))

	if _, err := NewIPSecSQL(db).SyncConnectionFieldsToClone(context.Background(), 77, 88); err != nil {
		t.Fatalf("SyncConnectionFieldsToClone: %v", err)
	}
	sqlMustNotMatch(t, seen, `\bremote_address\b`,
		"remote_address is written back by the AGENT (SA monitor / IP-change handler) -- syncing it "+
			"from the DB side can never converge and re-deploys the clone's swanctl config forever")
	// The admin-authored peer address the agent DOES consume lives on the
	// interface row (remote_addrs) and stays synced -- nothing is lost.
	sqlMustMatch(t, seen, `remote_id\s+= s\.remote_id`,
		"the connection's IKE identity is admin-authored and must still propagate")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSQL_SyncEAPUsersToCloneWithReseal_PropagatesPasswordChange is the
// proven gap: the diff used to look only at the username SET and the enabled flag,
// so a password change on an EXISTING username never reached the twin. The EAP API
// has create and delete but no update, so a password change is a DELETE + POST --
// both land inside one 40s backstop window, the username set is unchanged across
// it, and the clone kept authenticating the OLD password indefinitely.
//
// The recreated source row carries a fresh updated_at. That marker -- never the
// ciphertext, which is a fresh-nonce AES-GCM envelope and cannot be compared --
// is what the reconcile runs on, and the re-propagated value goes through the
// reseal seam so the CLONE's agent can open it.
func TestIPSecSQL_SyncEAPUsersToCloneWithReseal_PropagatesPasswordChange(t *testing.T) {
	db, mock, seen := newCapturingSQLMock(t)

	// Same username, same enabled flag on both sides -- the old set-diff saw
	// nothing at all. The source row is NEWER: it was re-created with a new
	// password after the clone last received one.
	mock.ExpectQuery(`SELECT username, COALESCE\(password_encrypted, ''\), enabled, updated_at`).
		WithArgs(10).
		WillReturnRows(eapUserRows([4]any{"alice", "v2:src-NEW-password", true, eapNewerSrcStamp}))
	mock.ExpectQuery(`SELECT username, COALESCE\(password_encrypted, ''\), enabled, updated_at`).
		WithArgs(27).
		WillReturnRows(eapUserRows([4]any{"alice", "v2:clone-OLD-password", true, eapCloneStamp}))
	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE ipsec_eap_users SET`).
		WithArgs(27, "alice", "v2:resealed-NEW-for-clone", true).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	reseal := func(stored string) string {
		if stored != "v2:src-NEW-password" {
			t.Errorf("reseal got %q, want the SOURCE blob", stored)
		}
		return "v2:resealed-NEW-for-clone"
	}

	changed, err := NewIPSecSQL(db).SyncEAPUsersToCloneWithReseal(context.Background(), 10, 27, reseal, true)
	if err != nil {
		t.Fatalf("SyncEAPUsersToCloneWithReseal: %v", err)
	}
	if !changed {
		t.Fatal("changed=false although the source password was changed -- the clone keeps " +
			"authenticating the OLD password, which is exactly the reported gap")
	}
	sqlMustMatch(t, seen, `password_encrypted = \$3`,
		"the new password must be written from the reseal seam, not from the clone's own blob")
	sqlMustMatch(t, seen, `updated_at\s+= now\(\)`,
		"the clone must end up strictly NEWER than the source or the marker fires again next tick")
	sqlMustNotMatch(t, seen, `password_encrypted IS DISTINCT FROM`,
		"a ciphertext diff can never converge (fresh nonce per seal) -- the marker is updated_at")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSQL_SyncEAPUsersToClone_NewerCloneIsNoOp is the convergence half of the
// same property: once the reconcile has stamped the clone, the clone is NEWER than
// the source, so the very next tick must do nothing. Without this the password fix
// would itself be the re-deploy storm it exists to prevent -- and this is the exact
// live shape today (source user 'alice' updated_at 2026-02-13, clone rows
// 2026-07-12).
func TestIPSecSQL_SyncEAPUsersToClone_NewerCloneIsNoOp(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT username, COALESCE\(password_encrypted, ''\), enabled, updated_at`).
		WithArgs(10).
		WillReturnRows(eapUserRows([4]any{"alice", "v2:src", true, eapSrcStamp}))
	mock.ExpectQuery(`SELECT username, COALESCE\(password_encrypted, ''\), enabled, updated_at`).
		WithArgs(27).
		WillReturnRows(eapUserRows([4]any{"alice", "v2:clone-resealed", true, eapCloneStamp}))

	changed, err := NewIPSecSQL(db).SyncEAPUsersToClone(context.Background(), 10, 27)
	if err != nil {
		t.Fatalf("SyncEAPUsersToClone: %v", err)
	}
	if changed {
		t.Error("changed=true although the clone is already newer than the source -- " +
			"a marker that keeps firing is a swanctl re-deploy storm")
	}
	// No ExpectBegin: a converged set must not open a transaction.
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSQL_SyncConnectionRoutingRuleToClone_NoOp pins the update-only
// contract: no INSERT (rule creation belongs to autoCreateIPSecRoutingRule,
// which owns server_interface_id -- the overlay PROVIDER interface, not the
// IPSec one) and no DELETE (auto-deleting routing state broke production in
// v0.9.0.12).
func TestIPSecSQL_SyncConnectionRoutingRuleToClone_NoOp(t *testing.T) {
	db, mock, seen := newCapturingSQLMock(t)

	// Arg order is (cloneConnID, srcConnID).
	mock.ExpectExec(`UPDATE peer_routing_rules AS c SET`).
		WithArgs(88, 77).
		WillReturnResult(sqlmock.NewResult(0, 0))

	changed, err := NewIPSecSQL(db).SyncConnectionRoutingRuleToClone(context.Background(), 77, 88)
	if err != nil {
		t.Fatalf("SyncConnectionRoutingRuleToClone: %v", err)
	}
	if changed {
		t.Error("changed=true although the routing policy already matched")
	}

	sqlMustMatch(t, seen, `routing_policy\s+= s\.routing_policy`,
		"a policy change on the source must reach an already-created clone rule")
	sqlMustMatch(t, seen, `c\.ipsec_connection_id = \$1 AND c\.enabled = true`,
		"only the clone connection's ENABLED rule may be updated")
	sqlMustNotMatch(t, seen, `(?i)\bINSERT\b`,
		"rule creation belongs to autoCreateIPSecRoutingRule, which owns server_interface_id")
	sqlMustNotMatch(t, seen, `(?i)\bDELETE\b`,
		"routing state must never be deleted by absence -- that broke production in v0.9.0.12")
	for _, col := range []string{
		"server_interface_id", "routing_provider_peer_id", "openvpn_exit_id",
		"ipsec_overlay_exit_id", "round_robin_last_rotation", "round_robin_current_index",
	} {
		sqlMustNotMatch(t, seen, `\b`+col+`\b`,
			"live per-agent exit binding / rotation cursor -- the clone's engine owns it")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSQL_SyncBypassNetworksToClone_CarriesNetworkType pins the column list
// of the reconcile copy (the flow itself is covered by the existing _NoDiff /
// _Diff tests): without network_type an "excluded" network silently becomes a
// "bypass" one on the clone.
func TestIPSecSQL_SyncBypassNetworksToClone_CarriesNetworkType(t *testing.T) {
	db, mock, seen := newCapturingSQLMock(t)

	mock.ExpectQuery(`SELECT EXISTS\(`).
		WithArgs(77, 88).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM ipsec_bypass_networks WHERE connection_id = \$1`).
		WithArgs(88).
		WillReturnResult(sqlmock.NewResult(0, 3))
	mock.ExpectExec(`INSERT INTO ipsec_bypass_networks`).
		WithArgs(88, 77).
		WillReturnResult(sqlmock.NewResult(0, 4))
	mock.ExpectCommit()

	changed, err := NewIPSecSQL(db).SyncBypassNetworksToClone(context.Background(), 77, 88)
	if err != nil {
		t.Fatalf("SyncBypassNetworksToClone: %v", err)
	}
	if !changed {
		t.Error("changed=false although the bypass sets diverged")
	}
	sqlMustMatch(t, seen, `SELECT \$1, network, description, enabled, priority, network_type,`,
		"network_type must be carried or an excluded network silently becomes a bypass one")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// A reconciler must never delete state merely because it is "absent from the
// desired set" -- that pattern took the production overlay down in v0.9.0.12. The
// twin engine confines every delete to the BACKSTOP pass (allowDelete), after the
// absence has survived the confirm passes.
//
// The EAP sync used to delete clone-only credentials unconditionally, on every
// event-path tick. One transient source read that came back empty would have wiped
// every credential the clone had. These two tests pin the gate: revocation still
// propagates (allowDelete=true), but the event path leaves clone-only rows alone --
// and reports no change, so it cannot re-deploy the clone on every tick either.
func TestIPSecSQL_SyncEAPUsersToClone_EventPathNeverDeletes(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	// Source has nobody; the clone has a credential. Absent-from-desired.
	mock.ExpectQuery(`SELECT username, COALESCE\(password_encrypted, ''\), enabled`).
		WithArgs(10).
		WillReturnRows(eapUserRows())
	mock.ExpectQuery(`SELECT username, COALESCE\(password_encrypted, ''\), enabled`).
		WithArgs(27).
		WillReturnRows(eapUserRows([4]any{"carol", "v2:on-clone-only", true, eapSrcStamp}))
	// No Begin, no Exec, no Commit expected: nothing may be written.

	changed, err := NewIPSecSQL(db).SyncEAPUsersToCloneWithReseal(
		context.Background(), 10, 27, nil, false)
	if err != nil {
		t.Fatalf("SyncEAPUsersToCloneWithReseal: %v", err)
	}
	if changed {
		t.Error("changed=true on the event path: a clone-only credential was reported as drift, " +
			"which re-deploys the clone on every reconcile tick")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("the event path wrote to the database -- it must never delete: %v", err)
	}
}

func TestIPSecSQL_SyncEAPUsersToClone_BackstopStillRevokes(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT username, COALESCE\(password_encrypted, ''\), enabled`).
		WithArgs(10).
		WillReturnRows(eapUserRows())
	mock.ExpectQuery(`SELECT username, COALESCE\(password_encrypted, ''\), enabled`).
		WithArgs(27).
		WillReturnRows(eapUserRows([4]any{"carol", "v2:on-clone-only", true, eapSrcStamp}))
	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM ipsec_eap_users`).
		WithArgs(27, "carol").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	changed, err := NewIPSecSQL(db).SyncEAPUsersToCloneWithReseal(
		context.Background(), 10, 27, nil, true)
	if err != nil {
		t.Fatalf("SyncEAPUsersToCloneWithReseal: %v", err)
	}
	if !changed {
		t.Error("changed=false although a revoked credential was removed from the clone")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("the backstop must still revoke -- a credential deleted on the source "+
			"has to stop authenticating on the twin: %v", err)
	}
}

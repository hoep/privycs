package main

// Coverage for cmd/gateway/interface_migration_helpers.go.
//
// All helpers here are *MigrationService methods (plus the free function
// prefixReplace) that take a *sql.DB directly, so they can be exercised
// with a bare go-sqlmock DB and an empty &MigrationService{} -- no Gateway
// wiring, no goroutines. We cover:
//   - resolveTwinOverlayProvider: every decision branch (explicit,
//     query-error, none-needed, auto-matched, no-match, ambiguous) plus a
//     non-WG source table path.
//   - prefixReplace: the three no-op guards and the real UPDATE path.
//   - applyTwinOverlayProvider: the explicit UPDATE and the query-error NULL
//     paths.
//   - copyConnectCredentials / remapPeerRoutingRules: success + error return
//     values.
//   - copyEnrollmentTokens / copyPeerBypassNetworks /
//     copyOpenVPNClientBypassNetworks / copyInterfacePoolAssignmentsForType:
//     Exec-only helpers driven to their success branch.
//   - rehomeOpenVPNClone: the no-override short path (SELECT only).
//
// Skipped: reEncryptKeysForTargetAgent / copyOverlayProviders /
// remapClientRoutingRules / remapOpenVPNClientRoutingRules -- they reach into
// ms.gateway.agentKeyManager or repository helpers whose query shapes make a
// stable mock fragile; not worth fighting sqlmock for.

import (
	"context"
	"regexp"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// ---------------------------------------------------------------------------
// resolveTwinOverlayProvider
// ---------------------------------------------------------------------------

func TestGw1IfMigrateResolveExplicit(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	ms := &MigrationService{}
	// userOverride > 0 short-circuits before any DB access.
	id, decision := ms.resolveTwinOverlayProvider(
		context.Background(), db, "wireguard_interfaces", 5, "agent-x", 42)
	if id != 42 || decision != "explicit" {
		t.Fatalf("got (%d,%q), want (42,\"explicit\")", id, decision)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unexpected queries: %v", err)
	}
}

func TestGw1IfMigrateResolveQueryError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	// No expectations -> the source SELECT errors -> query-error.
	ms := &MigrationService{}
	id, decision := ms.resolveTwinOverlayProvider(
		context.Background(), db, "wireguard_interfaces", 5, "agent-x", 0)
	if id != 0 || decision != "query-error" {
		t.Fatalf("got (%d,%q), want (0,\"query-error\")", id, decision)
	}
	_ = mock
}

func TestGw1IfMigrateResolveNoneNeeded(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	mock.ExpectQuery("SELECT overlay_provider_interface_id FROM wireguard_interfaces").
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"overlay_provider_interface_id"}).AddRow(nil))

	ms := &MigrationService{}
	id, decision := ms.resolveTwinOverlayProvider(
		context.Background(), db, "wireguard_interfaces", 5, "agent-x", 0)
	if id != 0 || decision != "none-needed" {
		t.Fatalf("got (%d,%q), want (0,\"none-needed\")", id, decision)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestGw1IfMigrateResolveAutoMatched(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	mock.ExpectQuery("SELECT overlay_provider_interface_id FROM wireguard_interfaces").
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"overlay_provider_interface_id"}).AddRow(int64(7)))
	mock.ExpectQuery("SELECT id FROM wireguard_interfaces WHERE agent_id").
		WithArgs("agent-target").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(99))

	ms := &MigrationService{}
	id, decision := ms.resolveTwinOverlayProvider(
		context.Background(), db, "wireguard_interfaces", 5, "agent-target", 0)
	if id != 99 || decision != "auto-matched" {
		t.Fatalf("got (%d,%q), want (99,\"auto-matched\")", id, decision)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestGw1IfMigrateResolveNoMatch(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	mock.ExpectQuery("SELECT overlay_provider_interface_id FROM wireguard_interfaces").
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"overlay_provider_interface_id"}).AddRow(int64(7)))
	mock.ExpectQuery("SELECT id FROM wireguard_interfaces WHERE agent_id").
		WithArgs("agent-target").
		WillReturnRows(sqlmock.NewRows([]string{"id"})) // zero candidate rows

	ms := &MigrationService{}
	id, decision := ms.resolveTwinOverlayProvider(
		context.Background(), db, "wireguard_interfaces", 5, "agent-target", 0)
	if id != 0 || decision != "no-match" {
		t.Fatalf("got (%d,%q), want (0,\"no-match\")", id, decision)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestGw1IfMigrateResolveAmbiguous(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	mock.ExpectQuery("SELECT overlay_provider_interface_id FROM wireguard_interfaces").
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"overlay_provider_interface_id"}).AddRow(int64(7)))
	mock.ExpectQuery("SELECT id FROM wireguard_interfaces WHERE agent_id").
		WithArgs("agent-target").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1).AddRow(2))

	ms := &MigrationService{}
	id, decision := ms.resolveTwinOverlayProvider(
		context.Background(), db, "wireguard_interfaces", 5, "agent-target", 0)
	if id != 0 || decision != "ambiguous" {
		t.Fatalf("got (%d,%q), want (0,\"ambiguous\")", id, decision)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// Non-WG source table selects two columns and maps the vpn_type to the
// provider-side table (openvpn -> openvpn_interfaces).
func TestGw1IfMigrateResolveOpenVPNSource(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	mock.ExpectQuery("SELECT overlay_provider_interface_id, overlay_provider_vpn_type FROM openvpn_interfaces").
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"overlay_provider_interface_id", "overlay_provider_vpn_type"}).
			AddRow(int64(7), "openvpn"))
	mock.ExpectQuery("SELECT id FROM openvpn_interfaces WHERE agent_id").
		WithArgs("agent-target").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(55))

	ms := &MigrationService{}
	id, decision := ms.resolveTwinOverlayProvider(
		context.Background(), db, "openvpn_interfaces", 5, "agent-target", 0)
	if id != 55 || decision != "auto-matched" {
		t.Fatalf("got (%d,%q), want (55,\"auto-matched\")", id, decision)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// ---------------------------------------------------------------------------
// prefixReplace
// ---------------------------------------------------------------------------

func TestGw1IfMigratePrefixReplaceNoop(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	ctx := context.Background()
	// Empty oldP, empty newP, and equal prefixes all short-circuit with no query.
	prefixReplace(ctx, db, "openvpn_interfaces", "server_network", "id", 1, "", "10.0.0.", "")
	prefixReplace(ctx, db, "openvpn_interfaces", "server_network", "id", 1, "10.0.0.", "", "")
	prefixReplace(ctx, db, "openvpn_interfaces", "server_network", "id", 1, "10.0.0.", "10.0.0.", "")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expected no queries, got: %v", err)
	}
}

func TestGw1IfMigratePrefixReplaceUpdates(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	mock.ExpectExec(regexp.QuoteMeta("UPDATE openvpn_clients SET assigned_ip")).
		WithArgs("10.8.0.", "10.101.114.", 22).
		WillReturnResult(sqlmock.NewResult(0, 3))

	prefixReplace(context.Background(), db, "openvpn_clients", "assigned_ip", "interface_id", 22,
		"10.8.0.", "10.101.114.", "inet")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// ---------------------------------------------------------------------------
// applyTwinOverlayProvider
// ---------------------------------------------------------------------------

func TestGw1IfMigrateApplyExplicit(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	// userOverride>0 => "explicit" => UPDATE targetTable set provider = id.
	mock.ExpectExec(regexp.QuoteMeta("UPDATE wireguard_interfaces SET overlay_provider_interface_id = $1 WHERE id = $2")).
		WithArgs(42, 22).
		WillReturnResult(sqlmock.NewResult(0, 1))

	ms := &MigrationService{}
	ms.applyTwinOverlayProvider(context.Background(), db,
		"wireguard_interfaces", 5, "wireguard_interfaces", 22, "agent-target", 42)
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestGw1IfMigrateApplyQueryErrorNullsColumn(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	// No expectation for the source SELECT -> resolve returns "query-error"
	// -> apply NULLs the column on the target row.
	mock.ExpectExec(regexp.QuoteMeta("UPDATE wireguard_interfaces SET overlay_provider_interface_id = NULL WHERE id = $1")).
		WithArgs(22).
		WillReturnResult(sqlmock.NewResult(0, 1))

	ms := &MigrationService{}
	ms.applyTwinOverlayProvider(context.Background(), db,
		"wireguard_interfaces", 5, "wireguard_interfaces", 22, "agent-target", 0)
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// ---------------------------------------------------------------------------
// copyConnectCredentials (returns error) + remapPeerRoutingRules (int,error)
// ---------------------------------------------------------------------------

func TestGw1IfMigrateCopyConnectCredentialsSuccess(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	mock.ExpectExec("INSERT INTO connect_client_credentials").
		WithArgs(22, 11).
		WillReturnResult(sqlmock.NewResult(0, 2))

	ms := &MigrationService{}
	if err := ms.copyConnectCredentials(context.Background(), db, 11, 22); err != nil {
		t.Fatalf("copyConnectCredentials: unexpected err %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestGw1IfMigrateCopyConnectCredentialsError(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	// No expectation -> Exec errors -> non-nil returned error.
	ms := &MigrationService{}
	if err := ms.copyConnectCredentials(context.Background(), db, 11, 22); err == nil {
		t.Fatalf("expected error from unexpected exec, got nil")
	}
}

func TestGw1IfMigrateRemapPeerRoutingRulesSuccess(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	mock.ExpectExec("INSERT INTO peer_routing_rules").
		WithArgs(22, 11).
		WillReturnResult(sqlmock.NewResult(0, 3))

	ms := &MigrationService{}
	n, err := ms.remapPeerRoutingRules(context.Background(), db, 11, 22)
	if err != nil {
		t.Fatalf("remapPeerRoutingRules: unexpected err %v", err)
	}
	if n != 3 {
		t.Fatalf("remapPeerRoutingRules: got %d rows, want 3", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestGw1IfMigrateRemapPeerRoutingRulesError(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	ms := &MigrationService{}
	n, err := ms.remapPeerRoutingRules(context.Background(), db, 11, 22)
	if err == nil {
		t.Fatalf("expected error from unexpected exec, got nil (n=%d)", n)
	}
	if n != 0 {
		t.Fatalf("error path should return 0, got %d", n)
	}
}

// ---------------------------------------------------------------------------
// Exec-only helpers (no return): drive the success branch.
// ---------------------------------------------------------------------------

func TestGw1IfMigrateCopyEnrollmentTokens(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	mock.ExpectExec("INSERT INTO connect_enrollment_tokens").
		WithArgs(22, 11).
		WillReturnResult(sqlmock.NewResult(0, 1))

	ms := &MigrationService{}
	ms.copyEnrollmentTokens(context.Background(), db, 11, 22)
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestGw1IfMigrateCopyPeerBypassNetworks(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	mock.ExpectExec("INSERT INTO peer_bypass_networks").
		WithArgs(22, 11).
		WillReturnResult(sqlmock.NewResult(0, 4))

	ms := &MigrationService{}
	ms.copyPeerBypassNetworks(context.Background(), db, 11, 22)
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestGw1IfMigrateCopyOpenVPNClientBypassNetworks(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	mock.ExpectExec("INSERT INTO peer_bypass_networks").
		WithArgs(22, 11).
		WillReturnResult(sqlmock.NewResult(0, 2))

	ms := &MigrationService{}
	ms.copyOpenVPNClientBypassNetworks(context.Background(), db, 11, 22)
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestGw1IfMigrateCopyInterfacePoolAssignments(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	mock.ExpectExec("INSERT INTO interface_pool_assignments").
		WithArgs(22, 11, "wireguard").
		WillReturnResult(sqlmock.NewResult(0, 1))

	ms := &MigrationService{}
	ms.copyInterfacePoolAssignmentsForType(context.Background(), db, 11, 22, "wireguard")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// ---------------------------------------------------------------------------
// rehomeOpenVPNClone: no override => only the source SELECT runs.
// ---------------------------------------------------------------------------

func TestGw1IfMigrateRehomeOpenVPNCloneNoOverride(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	ms := &MigrationService{}
	req := MigrationRequest{InterfaceID: 11} // no AddressOverride / IPv6AddressOverride
	// Without an override there is nothing to re-home: no advisory lock, no
	// source read, no UPDATE.
	if err := ms.rehomeOpenVPNClone(context.Background(), db, req, 22); err != nil {
		t.Fatalf("no-override re-home must be a no-op, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

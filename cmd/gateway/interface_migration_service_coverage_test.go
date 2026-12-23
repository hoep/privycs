package main

// Coverage tests for interface_migration_service.go (WS5 monolith grind).
//
// Scope: sqlmock-driven DB helper methods (bulk-copy INSERT..SELECT
// helpers, target-name/port resolvers, overlay-provider heuristic, the
// generic prefixReplace re-home primitive, and the in-place job
// progress/status updaters). None of these reach exec/systemctl/ip/wg
// -- the migrateXxx() orchestrators (which DO shell out via the agent
// WebSocket path) are deliberately NOT exercised here.
//
// All names are prefixed imsCov / TestImsCov to avoid collisions with
// the existing migration tests (interface_migration_service_test.go,
// interface_migration_remap_test.go).

import (
	"context"
	"database/sql"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// imsCovDB returns a sqlmock DB + the Sqlmock controller.
func imsCovDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock, func()) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	return db, mock, func() { _ = db.Close() }
}

// imsCovGateway wires a Gateway whose connectionPool returns the sqlmock DB
// (needed by updateJobProgress / updateJobStatus which fetch the DB from
// the pool rather than receiving it as a parameter).
func imsCovGateway(db *sql.DB) *Gateway {
	return &Gateway{connectionPool: &ConnectionPoolManager{currentDB: db}}
}

// ----------------------------------------------------------------------------
// prefixReplace -- generic in-place subnet re-home primitive
// ----------------------------------------------------------------------------

func TestImsCovPrefixReplace_NoopOnEmptyOrEqual(t *testing.T) {
	db, mock, done := imsCovDB(t)
	defer done()

	// All three of these must short-circuit with ZERO SQL issued.
	prefixReplace(context.Background(), db, "openvpn_interfaces", "server_network", "id", 1, "", "10.1.1.", "")
	prefixReplace(context.Background(), db, "openvpn_interfaces", "server_network", "id", 1, "10.1.1.", "", "")
	prefixReplace(context.Background(), db, "openvpn_interfaces", "server_network", "id", 1, "10.1.1.", "10.1.1.", "")

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expected no SQL for noop cases: %v", err)
	}
}

func TestImsCovPrefixReplace_EmitsUpdateWithCast(t *testing.T) {
	db, mock, done := imsCovDB(t)
	defer done()

	// castType set -> the SET expression appends ::inet.
	mock.ExpectExec("UPDATE openvpn_clients SET assigned_ip").
		WithArgs("10.8.0.", "10.9.0.", 42).
		WillReturnResult(sqlmock.NewResult(0, 3))

	prefixReplace(context.Background(), db, "openvpn_clients", "assigned_ip", "interface_id", 42, "10.8.0.", "10.9.0.", "inet")

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// ----------------------------------------------------------------------------
// migrationTargetName -- override wins, base lookup, collision suffixing
// ----------------------------------------------------------------------------

func TestImsCovMigrationTargetName_OverrideWins(t *testing.T) {
	db, mock, done := imsCovDB(t)
	defer done()
	ms := &MigrationService{}
	req := MigrationRequest{NameOverride: "  customName  "}
	got := ms.migrationTargetName(context.Background(), db, req, "ipsec_interfaces")
	if got != "customName" {
		t.Errorf("override should win trimmed, got %q", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("override path must not touch DB: %v", err)
	}
}

func TestImsCovMigrationTargetName_FreeName(t *testing.T) {
	db, mock, done := imsCovDB(t)
	defer done()

	// Source name lookup.
	mock.ExpectQuery("SELECT interface_name FROM ipsec_interfaces").
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"interface_name"}).AddRow("ipsec0"))
	// A move keeps the source's name: no probe.
	ms := &MigrationService{}
	req := MigrationRequest{InterfaceID: 7, TargetAgentID: "tgt", Mode: "move"}
	got := ms.migrationTargetName(context.Background(), db, req, "ipsec_interfaces")
	if got != "ipsec0" {
		t.Errorf("expected the source name ipsec0 for a move, got %q", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestImsCovMigrationTargetName_Collision(t *testing.T) {
	db, mock, done := imsCovDB(t)
	defer done()

	mock.ExpectQuery("SELECT interface_name FROM ipsec_interfaces").
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"interface_name"}).AddRow("ipsec0"))
	// A clone needs a name no interface of any protocol uses. "ipsec0-2" is
	// taken (by any protocol, on any site), "ipsec0-3" is free.
	nameRows := []string{"protocol", "id", "agent_id", "interface_name"}
	mock.ExpectQuery("UNION ALL").WithArgs("ipsec0-2").
		WillReturnRows(sqlmock.NewRows(nameRows).AddRow("wireguard", 3, "other", "ipsec0-2"))
	mock.ExpectQuery("UNION ALL").WithArgs("ipsec0-3").
		WillReturnRows(sqlmock.NewRows(nameRows))

	ms := &MigrationService{}
	req := MigrationRequest{InterfaceID: 7, TargetAgentID: "tgt", Mode: "clone"}
	got := ms.migrationTargetName(context.Background(), db, req, "ipsec_interfaces")
	if got != "ipsec0-3" {
		t.Errorf("expected the first free variant ipsec0-3, got %q", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// ----------------------------------------------------------------------------
// findNextFreePort / findNextFreePortOpenVPN
// ----------------------------------------------------------------------------

func TestImsCovFindNextFreePort_WireGuard(t *testing.T) {
	db, mock, done := imsCovDB(t)
	defer done()

	// startPort=51820 -> probes 51821 (taken), 51822 (free).
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM wireguard_interfaces").
		WithArgs("agent-1", 51821).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM wireguard_interfaces").
		WithArgs("agent-1", 51822).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	ms := &MigrationService{}
	got := ms.findNextFreePort(db, "agent-1", 51820)
	if got != 51822 {
		t.Errorf("expected first free port 51822, got %d", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestImsCovFindNextFreePortOpenVPN(t *testing.T) {
	db, mock, done := imsCovDB(t)
	defer done()

	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM openvpn_interfaces").
		WithArgs("agent-2", 1195).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	ms := &MigrationService{}
	got := ms.findNextFreePortOpenVPN(db, "agent-2", 1194)
	if got != 1195 {
		t.Errorf("expected first free port 1195, got %d", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// ----------------------------------------------------------------------------
// resolveTargetPort -- override path, no-conflict path, conflict->findNext
// ----------------------------------------------------------------------------

func TestImsCovResolveTargetPort_OverrideWins(t *testing.T) {
	db, mock, done := imsCovDB(t)
	defer done()
	ms := &MigrationService{}
	got := ms.resolveTargetPort(context.Background(), db, MigrationRequest{PortOverride: 12345}, "wireguard_interfaces")
	if got != 12345 {
		t.Errorf("override should win, got %d", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("override path must not touch DB: %v", err)
	}
}

func TestImsCovResolveTargetPort_InvalidTableFallsBack(t *testing.T) {
	db, mock, done := imsCovDB(t)
	defer done()
	ms := &MigrationService{}
	// Invalid identifier, no override -> 51820 default, no SQL.
	got := ms.resolveTargetPort(context.Background(), db, MigrationRequest{}, "bad;table")
	if got != 51820 {
		t.Errorf("invalid table should fall back to 51820, got %d", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("fallback path must not touch DB: %v", err)
	}
}

func TestImsCovResolveTargetPort_NoConflict(t *testing.T) {
	db, mock, done := imsCovDB(t)
	defer done()

	mock.ExpectQuery("SELECT COALESCE\\(listen_port, 51820\\) FROM wireguard_interfaces").
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"port"}).AddRow(51830))
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM wireguard_interfaces").
		WithArgs("tgt", 51830).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	ms := &MigrationService{}
	got := ms.resolveTargetPort(context.Background(), db,
		MigrationRequest{InterfaceID: 7, TargetAgentID: "tgt"}, "wireguard_interfaces")
	if got != 51830 {
		t.Errorf("no conflict -> keep source port 51830, got %d", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// ----------------------------------------------------------------------------
// Bulk-copy helpers -- INSERT..SELECT with RowsAffected logging branch
// ----------------------------------------------------------------------------

func TestImsCovCopyPeerBypassNetworks(t *testing.T) {
	db, mock, done := imsCovDB(t)
	defer done()

	mock.ExpectExec("INSERT INTO peer_bypass_networks").
		WithArgs(2, 1).
		WillReturnResult(sqlmock.NewResult(0, 4))

	ms := &MigrationService{}
	if err := ms.copyPeerBypassNetworks(context.Background(), db, 1, 2); err != nil {
		t.Fatal(err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestImsCovCopyOpenVPNClientBypassNetworks(t *testing.T) {
	db, mock, done := imsCovDB(t)
	defer done()

	mock.ExpectExec("INSERT INTO peer_bypass_networks").
		WithArgs(2, 1).
		WillReturnResult(sqlmock.NewResult(0, 0)) // affected==0 -> no "copied" log

	ms := &MigrationService{}
	if err := ms.copyOpenVPNClientBypassNetworks(context.Background(), db, 1, 2); err != nil {
		t.Fatal(err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestImsCovCopyIPSecEAPUsers(t *testing.T) {
	db, mock, done := imsCovDB(t)
	defer done()

	mock.ExpectExec("INSERT INTO ipsec_eap_users").
		WithArgs(2, 1).
		WillReturnResult(sqlmock.NewResult(0, 2))

	ms := &MigrationService{}
	if err := ms.copyIPSecEAPUsers(context.Background(), db, 1, 2); err != nil {
		t.Fatal(err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestImsCovCopyIPSecConnectionBypassNetworks(t *testing.T) {
	db, mock, done := imsCovDB(t)
	defer done()

	mock.ExpectExec("INSERT INTO ipsec_bypass_networks").
		WithArgs(2, 1).
		WillReturnResult(sqlmock.NewResult(0, 1))

	ms := &MigrationService{}
	if err := ms.copyIPSecConnectionBypassNetworks(context.Background(), db, 1, 2); err != nil {
		t.Fatal(err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestImsCovCopyInterfacePoolAssignmentsForType(t *testing.T) {
	db, mock, done := imsCovDB(t)
	defer done()

	mock.ExpectExec("INSERT INTO interface_pool_assignments").
		WithArgs(2, 1, "wireguard").
		WillReturnResult(sqlmock.NewResult(0, 3))

	ms := &MigrationService{}
	if err := ms.copyInterfacePoolAssignmentsForType(context.Background(), db, 1, 2, "wireguard"); err != nil {
		t.Fatal(err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// ----------------------------------------------------------------------------
// resolveTwinOverlayProvider -- decision matrix
// ----------------------------------------------------------------------------

func TestImsCovResolveTwinOverlayProvider_ExplicitOverride(t *testing.T) {
	db, mock, done := imsCovDB(t)
	defer done()
	ms := &MigrationService{}
	id, decision := ms.resolveTwinOverlayProvider(context.Background(), db,
		"wireguard_interfaces", 1, "tgt", 99)
	if id != 99 || decision != "explicit" {
		t.Errorf("explicit override expected (99, explicit), got (%d, %s)", id, decision)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("explicit path must not touch DB: %v", err)
	}
}

func TestImsCovResolveTwinOverlayProvider_NoneNeeded(t *testing.T) {
	db, mock, done := imsCovDB(t)
	defer done()

	// WG source has NULL overlay_provider_interface_id -> none-needed.
	mock.ExpectQuery("SELECT overlay_provider_interface_id FROM wireguard_interfaces").
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"overlay_provider_interface_id"}).AddRow(nil))

	ms := &MigrationService{}
	id, decision := ms.resolveTwinOverlayProvider(context.Background(), db,
		"wireguard_interfaces", 1, "tgt", 0)
	if id != 0 || decision != "none-needed" {
		t.Errorf("expected (0, none-needed), got (%d, %s)", id, decision)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestImsCovResolveTwinOverlayProvider_AutoMatched(t *testing.T) {
	db, mock, done := imsCovDB(t)
	defer done()

	// WG source HAS a provider id -> look for candidates on target agent.
	mock.ExpectQuery("SELECT overlay_provider_interface_id FROM wireguard_interfaces").
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"overlay_provider_interface_id"}).AddRow(5))
	// Exactly one overlay_providers interface on the target -> auto-matched.
	mock.ExpectQuery("SELECT id FROM wireguard_interfaces").
		WithArgs("tgt").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(88))

	ms := &MigrationService{}
	id, decision := ms.resolveTwinOverlayProvider(context.Background(), db,
		"wireguard_interfaces", 1, "tgt", 0)
	if id != 88 || decision != "auto-matched" {
		t.Errorf("expected (88, auto-matched), got (%d, %s)", id, decision)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestImsCovResolveTwinOverlayProvider_Ambiguous(t *testing.T) {
	db, mock, done := imsCovDB(t)
	defer done()

	mock.ExpectQuery("SELECT overlay_provider_interface_id FROM wireguard_interfaces").
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"overlay_provider_interface_id"}).AddRow(5))
	// Multiple candidates -> ambiguous (refuse to guess).
	mock.ExpectQuery("SELECT id FROM wireguard_interfaces").
		WithArgs("tgt").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(88).AddRow(89))

	ms := &MigrationService{}
	id, decision := ms.resolveTwinOverlayProvider(context.Background(), db,
		"wireguard_interfaces", 1, "tgt", 0)
	if id != 0 || decision != "ambiguous" {
		t.Errorf("expected (0, ambiguous), got (%d, %s)", id, decision)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// ----------------------------------------------------------------------------
// applyTwinOverlayProvider -- writes resolved id, NULLs on ambiguity
// ----------------------------------------------------------------------------

func TestImsCovApplyTwinOverlayProvider_WritesAutoMatched(t *testing.T) {
	db, mock, done := imsCovDB(t)
	defer done()

	mock.ExpectQuery("SELECT overlay_provider_interface_id FROM wireguard_interfaces").
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"overlay_provider_interface_id"}).AddRow(5))
	mock.ExpectQuery("SELECT id FROM wireguard_interfaces").
		WithArgs("tgt").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(88))
	// Decision auto-matched -> UPDATE target SET overlay_provider_interface_id = 88.
	mock.ExpectExec("UPDATE wireguard_interfaces SET overlay_provider_interface_id").
		WithArgs(88, 200).
		WillReturnResult(sqlmock.NewResult(0, 1))

	ms := &MigrationService{}
	if err := ms.applyTwinOverlayProvider(context.Background(), db,
		"wireguard_interfaces", 1, "wireguard_interfaces", 200, "tgt", 0); err != nil {
		t.Fatal(err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestImsCovApplyTwinOverlayProvider_NullsOnAmbiguous(t *testing.T) {
	db, mock, done := imsCovDB(t)
	defer done()

	mock.ExpectQuery("SELECT overlay_provider_interface_id FROM wireguard_interfaces").
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"overlay_provider_interface_id"}).AddRow(5))
	mock.ExpectQuery("SELECT id FROM wireguard_interfaces").
		WithArgs("tgt").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(88).AddRow(89))
	// Ambiguous -> NULL out the cross-agent ref.
	mock.ExpectExec("UPDATE wireguard_interfaces SET overlay_provider_interface_id = NULL").
		WithArgs(200).
		WillReturnResult(sqlmock.NewResult(0, 1))

	ms := &MigrationService{}
	if err := ms.applyTwinOverlayProvider(context.Background(), db,
		"wireguard_interfaces", 1, "wireguard_interfaces", 200, "tgt", 0); err != nil {
		t.Fatal(err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// ----------------------------------------------------------------------------
// updateJobProgress / updateJobStatus -- via gateway.connectionPool
// ----------------------------------------------------------------------------

func TestImsCovUpdateJobProgress(t *testing.T) {
	db, mock, done := imsCovDB(t)
	defer done()

	mock.ExpectExec("UPDATE interface_migration_jobs SET progress").
		WithArgs(50, "halfway", "job-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	ms := NewMigrationService(imsCovGateway(db))
	ms.updateJobProgress("job-1", 50, "halfway")

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestImsCovUpdateJobStatus_TerminalSetsCompletedAt(t *testing.T) {
	db, mock, done := imsCovDB(t)
	defer done()

	// Terminal status -> the completed_at branch.
	mock.ExpectExec("UPDATE interface_migration_jobs SET status = .* completed_at = CURRENT_TIMESTAMP").
		WithArgs("completed", "", "job-2").
		WillReturnResult(sqlmock.NewResult(0, 1))

	ms := NewMigrationService(imsCovGateway(db))
	ms.updateJobStatus("job-2", "completed", "")

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestImsCovUpdateJobStatus_NonTerminal(t *testing.T) {
	db, mock, done := imsCovDB(t)
	defer done()

	// Non-terminal status -> the branch WITHOUT completed_at.
	mock.ExpectExec("UPDATE interface_migration_jobs SET status").
		WithArgs("deploying", "", "job-3").
		WillReturnResult(sqlmock.NewResult(0, 1))

	ms := NewMigrationService(imsCovGateway(db))
	ms.updateJobStatus("job-3", "deploying", "")

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

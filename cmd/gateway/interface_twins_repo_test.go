package main

// Tests for interface_twins_repo.go. 17 of 18 funcs were 0%% (twinInfoFor
// was at 56.5%% from indirect tests via unified_vpn_repository).
//
// Skips enforceNotManagedTwinClone's non-clone happy path which transits
// through propagateToTwins -> twinAutosyncSettings (global cache + load
// chain). Other paths in enforceNotManagedTwinClone ARE tested.

import (
	"context"
	"database/sql"
	"errors"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// ============================================================================
// WithTwinEngineWriter + isTwinEngineWriter -- pure context helpers
// ============================================================================

func TestTwinEngineWriter_ContextRoundTrip(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	if isTwinEngineWriter(ctx) {
		t.Error("fresh context should NOT be an engine writer")
	}
	marked := WithTwinEngineWriter(ctx)
	if !isTwinEngineWriter(marked) {
		t.Error("marked context should be an engine writer")
	}
	// Original context is unaffected.
	if isTwinEngineWriter(ctx) {
		t.Error("original context should not be mutated by WithTwinEngineWriter")
	}
}

// ============================================================================
// isManagedTwinClone -- 3 branches
// ============================================================================

func TestIsManagedTwinClone_NilDB(t *testing.T) {
	t.Parallel()
	if isManagedTwinClone(context.Background(), nil, "wireguard", 1) {
		t.Error("nil DB should return false")
	}
}

func TestIsManagedTwinClone_ZeroInterfaceID(t *testing.T) {
	t.Parallel()
	db, _ := testutil.NewSQLMock(t)
	if isManagedTwinClone(context.Background(), db, "wireguard", 0) {
		t.Error("zero interfaceID should return false")
	}
}

func TestIsManagedTwinClone_IsClone(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT 1 FROM interface_twins WHERE protocol = \$1 AND clone_interface_id = \$2`).
		WithArgs("wireguard", 5).
		WillReturnRows(sqlmock.NewRows([]string{"one"}).AddRow(1))
	if !isManagedTwinClone(context.Background(), db, "wireguard", 5) {
		t.Error("found row should return true")
	}
}

func TestIsManagedTwinClone_NotAClone(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT 1 FROM interface_twins`).WillReturnError(sql.ErrNoRows)
	if isManagedTwinClone(context.Background(), db, "wireguard", 5) {
		t.Error("ErrNoRows should return false")
	}
}

// ============================================================================
// enforceNotManagedTwinClone -- engine bypass + nil dbManager + nil db + reject
// ============================================================================

func TestEnforceNotManagedTwinClone_EngineWriterBypass(t *testing.T) {
	t.Parallel()
	g, _ := newGatewayForActivityTest(t)
	w := httptest.NewRecorder()
	ctx := WithTwinEngineWriter(context.Background())
	if !g.enforceNotManagedTwinClone(ctx, w, "wireguard", 5) {
		t.Error("engine writer must bypass the guard")
	}
}

func TestEnforceNotManagedTwinClone_NilDBManager(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	w := httptest.NewRecorder()
	if !g.enforceNotManagedTwinClone(context.Background(), w, "wireguard", 5) {
		t.Error("nil dbManager must return true (skip guard)")
	}
}

func TestEnforceNotManagedTwinClone_RejectsClone(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	mock.ExpectQuery(`FROM interface_twins WHERE protocol = \$1 AND clone_interface_id = \$2`).
		WillReturnRows(sqlmock.NewRows([]string{"one"}).AddRow(1))
	w := httptest.NewRecorder()
	if g.enforceNotManagedTwinClone(context.Background(), w, "wireguard", 5) {
		t.Error("managed clone must be rejected")
	}
	if w.Code != 409 {
		t.Errorf("status = %d want 409", w.Code)
	}
}

// ============================================================================
// twinRoleFor -- 3 branches
// ============================================================================

func TestTwinRoleFor_NilDBOrZeroID(t *testing.T) {
	t.Parallel()
	if twinRoleFor(context.Background(), nil, "wireguard", 5) != "" {
		t.Error("nil DB should return empty")
	}
	db, _ := testutil.NewSQLMock(t)
	if twinRoleFor(context.Background(), db, "wireguard", 0) != "" {
		t.Error("zero ID should return empty")
	}
}

func TestTwinRoleFor_IsClone(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`FROM interface_twins WHERE protocol=\$1 AND clone_interface_id=\$2`).
		WillReturnRows(sqlmock.NewRows([]string{"one"}).AddRow(1))
	if got := twinRoleFor(context.Background(), db, "wireguard", 5); got != "clone" {
		t.Errorf("got %q want 'clone'", got)
	}
}

func TestTwinRoleFor_IsSource(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	// Clone lookup miss
	mock.ExpectQuery(`clone_interface_id=\$2`).WillReturnError(sql.ErrNoRows)
	// Source lookup hit
	mock.ExpectQuery(`source_interface_id=\$2`).
		WillReturnRows(sqlmock.NewRows([]string{"one"}).AddRow(1))
	if got := twinRoleFor(context.Background(), db, "wireguard", 5); got != "source" {
		t.Errorf("got %q want 'source'", got)
	}
}

func TestTwinRoleFor_None(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`clone_interface_id=\$2`).WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery(`source_interface_id=\$2`).WillReturnError(sql.ErrNoRows)
	if got := twinRoleFor(context.Background(), db, "wireguard", 5); got != "" {
		t.Errorf("got %q want empty", got)
	}
}

// ============================================================================
// twinInfoFor -- additional branches not exercised by previous tests
// (covers the multi-clone path which returned 'source' with counterpart 0)
// ============================================================================

func TestTwinInfoFor_MultipleClonesReturnsSourceWithZeroCounterpart(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	// Clone lookup miss
	mock.ExpectQuery(`clone_interface_id=\$2`).WillReturnError(sql.ErrNoRows)
	// Source lookup hits 2 rows -> n > 1 -> return ("source", 0, false, 0)
	mock.ExpectQuery(`source_interface_id=\$2`).
		WillReturnRows(sqlmock.NewRows([]string{"clone_interface_id", "id", "autosync"}).
			AddRow(10, 1, true).
			AddRow(11, 2, false))
	role, counterpart, autosync, tid := twinInfoFor(context.Background(), db, "wireguard", 5)
	if role != "source" || counterpart != 0 || autosync || tid != 0 {
		t.Errorf("multi-clone: role=%q counterpart=%d autosync=%v tid=%d want source/0/false/0",
			role, counterpart, autosync, tid)
	}
}

func TestTwinInfoFor_SourceQueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`clone_interface_id=\$2`).WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery(`source_interface_id=\$2`).WillReturnError(errors.New("boom"))
	role, _, _, _ := twinInfoFor(context.Background(), db, "wireguard", 5)
	if role != "" {
		t.Errorf("source query error should return empty role, got %q", role)
	}
}

// ============================================================================
// resolveWGPeerInterface + resolveOVPNClientInterface + resolveIPSecConnInterface
// ============================================================================

func TestResolveWGPeerInterface_NilDB(t *testing.T) {
	t.Parallel()
	if resolveWGPeerInterface(context.Background(), nil, 5) != 0 {
		t.Error("nil DB should return 0")
	}
}

func TestResolveWGPeerInterface_ZeroPeer(t *testing.T) {
	t.Parallel()
	db, _ := testutil.NewSQLMock(t)
	if resolveWGPeerInterface(context.Background(), db, 0) != 0 {
		t.Error("zero peerID should return 0")
	}
}

func TestResolveWGPeerInterface_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT interface_id FROM wireguard_peers WHERE id = \$1`).
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"interface_id"}).AddRow(42))
	if got := resolveWGPeerInterface(context.Background(), db, 5); got != 42 {
		t.Errorf("got %d", got)
	}
}

func TestResolveOVPNClientInterface_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT interface_id FROM openvpn_clients`).
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"interface_id"}).AddRow(42))
	if got := resolveOVPNClientInterface(context.Background(), db, 5); got != 42 {
		t.Errorf("got %d", got)
	}
}

func TestResolveOVPNClientInterface_NilDB(t *testing.T) {
	t.Parallel()
	if resolveOVPNClientInterface(context.Background(), nil, 5) != 0 {
		t.Error("nil DB returns 0")
	}
}

func TestResolveIPSecConnInterface_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT interface_id FROM ipsec_connections`).
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"interface_id"}).AddRow(42))
	if got := resolveIPSecConnInterface(context.Background(), db, 5); got != 42 {
		t.Errorf("got %d", got)
	}
}

func TestResolveIPSecConnInterface_NilDB(t *testing.T) {
	t.Parallel()
	if resolveIPSecConnInterface(context.Background(), nil, 5) != 0 {
		t.Error("nil DB returns 0")
	}
}

// ============================================================================
// CRUD: createTwinLink, listTwinsBySource, listAllAutosyncTwins, getTwinByClone,
//       setTwinAutosync, deleteTwinLink, touchTwinSyncStatus
// ============================================================================

func TestCreateTwinLink_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`INSERT INTO interface_twins.*ON CONFLICT.*RETURNING id`).
		WithArgs(1, 2, "wireguard", true).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(42))
	id, err := createTwinLink(context.Background(), db, 1, 2, "wireguard", true)
	if err != nil {
		t.Fatal(err)
	}
	if id != 42 {
		t.Errorf("got %d", id)
	}
}

func TestCreateTwinLink_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`INSERT INTO interface_twins`).WillReturnError(errors.New("boom"))
	if _, err := createTwinLink(context.Background(), db, 1, 2, "wg", true); err == nil {
		t.Fatal("expected error")
	}
}

var twinLinkCols = []string{
	"id", "source_interface_id", "clone_interface_id", "protocol", "autosync",
	"last_sync_at", "last_sync_status", "last_sync_detail",
}

func TestListTwinsBySource_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	now := time.Now()
	mock.ExpectQuery(`FROM interface_twins WHERE protocol = \$1 AND source_interface_id = \$2`).
		WithArgs("wireguard", 1).
		WillReturnRows(sqlmock.NewRows(twinLinkCols).
			AddRow(1, 1, 10, "wireguard", true, now, "success", "ok").
			AddRow(2, 1, 11, "wireguard", false, nil, nil, nil))
	got, err := listTwinsBySource(context.Background(), db, "wireguard", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d", len(got))
	}
}

func TestListTwinsBySource_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`FROM interface_twins`).WillReturnError(errors.New("boom"))
	if _, err := listTwinsBySource(context.Background(), db, "wg", 1); err == nil {
		t.Fatal("expected error")
	}
}

func TestListAllAutosyncTwins_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	now := time.Now()
	mock.ExpectQuery(`FROM interface_twins\s+WHERE autosync = true\s+ORDER BY last_sync_at ASC NULLS FIRST`).
		WillReturnRows(sqlmock.NewRows(twinLinkCols).
			AddRow(1, 1, 10, "wireguard", true, now, "success", "ok"))
	got, err := listAllAutosyncTwins(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("len = %d", len(got))
	}
}

func TestListAllAutosyncTwins_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`FROM interface_twins`).WillReturnError(errors.New("boom"))
	if _, err := listAllAutosyncTwins(context.Background(), db); err == nil {
		t.Fatal("expected error")
	}
}

func TestGetTwinByClone_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	now := time.Now()
	mock.ExpectQuery(`FROM interface_twins WHERE protocol = \$1 AND clone_interface_id = \$2`).
		WithArgs("wireguard", 10).
		WillReturnRows(sqlmock.NewRows(twinLinkCols).
			AddRow(1, 1, 10, "wireguard", true, now, "success", "ok"))
	got, err := getTwinByClone(context.Background(), db, "wireguard", 10)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.ID != 1 {
		t.Errorf("got = %+v", got)
	}
}

func TestGetTwinByClone_NotFoundReturnsNilNil(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`FROM interface_twins`).WillReturnError(sql.ErrNoRows)
	got, err := getTwinByClone(context.Background(), db, "wg", 99)
	if got != nil || err != nil {
		t.Errorf("ErrNoRows -> (nil, nil): got=%v err=%v", got, err)
	}
}

func TestGetTwinByClone_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`FROM interface_twins`).WillReturnError(errors.New("boom"))
	if _, err := getTwinByClone(context.Background(), db, "wg", 10); err == nil {
		t.Fatal("expected error")
	}
}

func TestSetTwinAutosync_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`UPDATE interface_twins SET autosync = \$1 WHERE id = \$2`).
		WithArgs(true, 7).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := setTwinAutosync(context.Background(), db, 7, true); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteTwinLink_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`DELETE FROM interface_twins WHERE id = \$1`).
		WithArgs(7).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := deleteTwinLink(context.Background(), db, 7); err != nil {
		t.Fatal(err)
	}
}

func TestTouchTwinSyncStatus_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`UPDATE interface_twins\s+SET last_sync_at = now\(\)`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	// Returns no value -- just verify no panic.
	touchTwinSyncStatus(context.Background(), db, 7, "success", "synced 5 peers")
}

func TestTouchTwinSyncStatus_DBErrorSilent(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	// Errors are silently discarded (_, _ = ...). Just verify no panic.
	mock.ExpectExec(`UPDATE interface_twins`).WillReturnError(errors.New("boom"))
	touchTwinSyncStatus(context.Background(), db, 7, "failed", "boom")
}

// ============================================================================
// twinInterfaceName + listAllTwinsWithNames
// ============================================================================

func TestTwinInterfaceName_WireGuard(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT interface_name FROM wireguard_interfaces WHERE id`).
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"interface_name"}).AddRow("wg0"))
	if got := twinInterfaceName(context.Background(), db, "wireguard", 5); got != "wg0" {
		t.Errorf("got %q", got)
	}
}

func TestTwinInterfaceName_OpenVPN(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT interface_name FROM openvpn_interfaces`).
		WillReturnRows(sqlmock.NewRows([]string{"interface_name"}).AddRow("tun0"))
	if got := twinInterfaceName(context.Background(), db, "openvpn", 5); got != "tun0" {
		t.Errorf("got %q", got)
	}
}

func TestTwinInterfaceName_IPSec(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT interface_name FROM ipsec_interfaces`).
		WillReturnRows(sqlmock.NewRows([]string{"interface_name"}).AddRow("ipsec0"))
	if got := twinInterfaceName(context.Background(), db, "ipsec", 5); got != "ipsec0" {
		t.Errorf("got %q", got)
	}
}

func TestTwinInterfaceName_UnknownProtocol(t *testing.T) {
	t.Parallel()
	db, _ := testutil.NewSQLMock(t)
	if got := twinInterfaceName(context.Background(), db, "unknown", 5); got != "" {
		t.Errorf("unknown protocol should return empty, got %q", got)
	}
}

func TestTwinInterfaceName_NilDBOrZeroID(t *testing.T) {
	t.Parallel()
	if twinInterfaceName(context.Background(), nil, "wireguard", 5) != "" {
		t.Error("nil DB should return empty")
	}
	db, _ := testutil.NewSQLMock(t)
	if twinInterfaceName(context.Background(), db, "wireguard", 0) != "" {
		t.Error("zero ID should return empty")
	}
}

func TestListAllTwinsWithNames_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	now := time.Now()
	mock.ExpectQuery(`FROM interface_twins\s+ORDER BY protocol, source_interface_id, id`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "protocol", "source_interface_id", "clone_interface_id", "autosync", "last_sync_at", "last_sync_status"}).
			AddRow(1, "wireguard", 1, 10, true, now, "success"))
	// Per-row interface name lookups (2 per row)
	mock.ExpectQuery(`FROM wireguard_interfaces`).WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"interface_name"}).AddRow("wg-source"))
	mock.ExpectQuery(`FROM wireguard_interfaces`).WithArgs(10).
		WillReturnRows(sqlmock.NewRows([]string{"interface_name"}).AddRow("wg-clone"))
	got, err := listAllTwinsWithNames(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("len = %d", len(got))
	}
	if got[0].SourceInterfaceName != "wg-source" || got[0].CloneInterfaceName != "wg-clone" {
		t.Errorf("names not resolved: %+v", got[0])
	}
	if got[0].LastSyncAt == nil {
		t.Error("LastSyncAt should be unwrapped")
	}
}

func TestListAllTwinsWithNames_NilDB(t *testing.T) {
	t.Parallel()
	got, err := listAllTwinsWithNames(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Error("nil DB should return empty slice, not nil")
	}
}

func TestListAllTwinsWithNames_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`FROM interface_twins`).WillReturnError(errors.New("boom"))
	if _, err := listAllTwinsWithNames(context.Background(), db); err == nil {
		t.Fatal("expected error")
	}
}

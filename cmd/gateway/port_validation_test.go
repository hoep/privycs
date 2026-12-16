package main

// Tests for port_validation.go -- both funcs 0%% -> covered.
//
// validatePortAvailable touches 3 sequential SQL queries (wireguard,
// openvpn, ipsec interfaces). The OpenVPN one matches the candidate
// port against BOTH listen_port and management_port -- the test
// covers each conflict-branch + the no-conflict happy path + the
// query-error branch (returns nil per the function's "err == nil &&
// count > 0" check, which silently allows the port when DB blips).
//
// findNextFreeListenPort scans up to 100 ports and falls back to
// startPort+100 if all are taken. We pin both behaviours.

import (
	"context"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// ============================================================================
// validatePortAvailable -- per-protocol conflict + happy path
// ============================================================================

func TestGateway_validatePortAvailable_WireGuardConflict(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM wireguard_interfaces`).
		WithArgs("agent-A", 51820, 0).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	err := gw.validatePortAvailable(context.Background(), "agent-A", "wireguard", 0, 51820)
	if err == nil {
		t.Fatal("expected conflict error from WireGuard branch")
	}
	if !strings.Contains(err.Error(), "WireGuard") {
		t.Fatalf("expected WireGuard in error, got: %v", err)
	}
}

func TestGateway_validatePortAvailable_OpenVPNConflict(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)

	// WG check: no conflict.
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM wireguard_interfaces`).
		WithArgs("agent-B", 1194, 0).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	// OpenVPN check: conflict on listen_port OR management_port.
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM openvpn_interfaces`).
		WithArgs("agent-B", 1194, 0).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	err := gw.validatePortAvailable(context.Background(), "agent-B", "openvpn", 0, 1194)
	if err == nil {
		t.Fatal("expected conflict error from OpenVPN branch")
	}
	if !strings.Contains(err.Error(), "OpenVPN") {
		t.Fatalf("expected OpenVPN in error, got: %v", err)
	}
}

// A WireGuard or OpenVPN interface must not take a port an IPsec interface
// listens on.
func TestGateway_validatePortAvailable_IPSecConflict(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM wireguard_interfaces`).
		WithArgs("agent-C", 500, 0).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM openvpn_interfaces`).
		WithArgs("agent-C", 500, 0).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM ipsec_interfaces`).
		WithArgs("agent-C", 500, 0).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))

	err := gw.validatePortAvailable(context.Background(), "agent-C", "wireguard", 0, 500)
	if err == nil {
		t.Fatal("expected conflict error from IPSec branch")
	}
	if !strings.Contains(err.Error(), "IPSec") {
		t.Fatalf("expected IPSec in error, got: %v", err)
	}
}

// IPsec interfaces share strongSwan's IKE and NAT-T sockets, so a second
// IPsec interface on port 500 is not a conflict: the IPsec table is not even
// asked. (sqlmock fails the test on an unexpected query.)
func TestGateway_validatePortAvailable_IPSecSharesPortWithIPSec(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM wireguard_interfaces`).
		WithArgs("agent-C", 500, 0).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM openvpn_interfaces`).
		WithArgs("agent-C", 500, 0).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	if err := gw.validatePortAvailable(context.Background(), "agent-C", "ipsec", 0, 500); err != nil {
		t.Fatalf("a second IPsec interface on port 500 must be allowed, got: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unexpected query / unmet expectation: %v", err)
	}
}

func TestGateway_validatePortAvailable_HappyPath(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM wireguard_interfaces`).
		WithArgs("agent-D", 51900, 0).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM openvpn_interfaces`).
		WithArgs("agent-D", 51900, 0).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM ipsec_interfaces`).
		WithArgs("agent-D", 51900, 0).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	if err := gw.validatePortAvailable(context.Background(), "agent-D", "wireguard", 0, 51900); err != nil {
		t.Fatalf("expected nil for free port, got: %v", err)
	}
}

// REGRESSION GUARD -- excludeID (the interface's own ID on an update)
// reaches only the interface's own table, so a port-keeping UPDATE doesn't
// reject itself. The other tables number their rows independently: excluding
// the same ID there hid a conflict with another protocol's interface that
// happened to have the same ID.
func TestGateway_validatePortAvailable_excludeID_onlyOwnTable(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)

	const excludeID = 42
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM wireguard_interfaces`).
		WithArgs("agent-E", 51820, excludeID).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM openvpn_interfaces`).
		WithArgs("agent-E", 51820, 0).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM ipsec_interfaces`).
		WithArgs("agent-E", 51820, 0).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	if err := gw.validatePortAvailable(context.Background(), "agent-E", "wireguard", excludeID, 51820); err != nil {
		t.Fatalf("expected nil with excludeID, got: %v", err)
	}
	// mock.ExpectationsWereMet via t.Cleanup in testutil.NewSQLMock
}

// REGRESSION GUARD -- when a QueryRow returns an error, the
// `err == nil && conflict > 0` check evaluates false, so the function
// silently advances to the next protocol's check rather than
// short-circuiting. This non-obvious "DB-blip-permissive" behaviour
// is intentional (admin tooling should not reject port creation just
// because COUNT returned an error). Pin it.
func TestGateway_validatePortAvailable_DBError_TreatsAsNonConflict(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM wireguard_interfaces`).
		WithArgs("agent-F", 8080, 0).
		WillReturnError(errStub("connection reset"))
	// Next protocol still queried -- proves the WG error did not
	// short-circuit nor was raised.
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM openvpn_interfaces`).
		WithArgs("agent-F", 8080, 0).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM ipsec_interfaces`).
		WithArgs("agent-F", 8080, 0).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	if err := gw.validatePortAvailable(context.Background(), "agent-F", "wireguard", 0, 8080); err != nil {
		t.Fatalf("expected nil despite WG DB error, got: %v", err)
	}
}

// ============================================================================
// findNextFreeListenPort -- scan + fallback
// ============================================================================

// REGRESSION GUARD -- first port that returns no-conflict is returned
// (no further scanning).
func TestGateway_findNextFreeListenPort_FirstFree(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)

	// startPort = 51820 returns no-conflict for ALL three protocols.
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM wireguard_interfaces`).
		WithArgs("agent-G", 51820, 0).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM openvpn_interfaces`).
		WithArgs("agent-G", 51820, 0).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM ipsec_interfaces`).
		WithArgs("agent-G", 51820, 0).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	got := gw.findNextFreeListenPort(context.Background(), "agent-G", 51820)
	if got != 51820 {
		t.Fatalf("expected first port 51820, got %d", got)
	}
}

// REGRESSION GUARD -- when all 100 candidate ports are conflicted,
// the fallback returns startPort+100 (silently). This is a quiet
// "fail-with-a-plausible-port" choice; if anyone ever changes that
// to return an error, this test breaks intentionally.
func TestGateway_findNextFreeListenPort_FallbackWhenAllTaken(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)

	const startPort = 51820
	// Each candidate port: WG returns COUNT=1 -> conflict short-circuits
	// and the loop moves to next port. 100 iterations.
	for p := startPort; p < startPort+100; p++ {
		mock.ExpectQuery(`SELECT COUNT\(\*\) FROM wireguard_interfaces`).
			WithArgs("agent-H", p, 0).
			WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	}

	got := gw.findNextFreeListenPort(context.Background(), "agent-H", startPort)
	if got != startPort+100 {
		t.Fatalf("expected fallback startPort+100=%d, got %d", startPort+100, got)
	}
}

// ============================================================================
// Helpers local to this file
// ============================================================================

type stubErr string

func (e stubErr) Error() string { return string(e) }

func errStub(s string) error { return stubErr(s) }

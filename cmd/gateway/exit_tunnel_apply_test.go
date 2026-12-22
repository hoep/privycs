package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// Tests for exit_tunnel_apply.go. exitTunnelOps is swapped per test (no
// t.Parallel), so no agent is ever contacted.

var exitTunnelCols = []string{"interface_role", "interface_id", "agent_id", "peer_name", "endpoint", "persistent_keepalive"}

func exitTunnelSwapOps(t *testing.T, running func(*Gateway, context.Context, exitTunnelValues) (bool, error), reapply func(*Gateway, context.Context, int, exitTunnelValues) error) *int {
	t.Helper()
	orig := exitTunnelOps
	t.Cleanup(func() { exitTunnelOps = orig })
	reapplyCalls := 0
	exitTunnelOps.running = running
	exitTunnelOps.reapply = func(g *Gateway, ctx context.Context, peerID int, v exitTunnelValues) error {
		reapplyCalls++
		return reapply(g, ctx, peerID, v)
	}
	return &reapplyCalls
}

func exitTunnelExpectRow(mock sqlmock.Sqlmock, role, endpoint string, keepalive int) {
	mock.ExpectQuery(`FROM wireguard_peers p\s+JOIN wireguard_interfaces i`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows(exitTunnelCols).AddRow(role, 3, "agent-1", "exit-de", endpoint, keepalive))
}

var exitTunnelBefore = exitTunnelValues{isExit: true, interfaceID: 3, agentID: "agent-1", peerName: "exit-de", endpoint: "1.2.3.4:51820", keepalive: 25}

func TestExitTunnelApply_readValues(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	exitTunnelExpectRow(mock, "overlay_providers", "5.6.7.8:51820", 15)
	v, err := readExitTunnelValues(context.Background(), db, 7)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := exitTunnelValues{isExit: true, interfaceID: 3, agentID: "agent-1", peerName: "exit-de", endpoint: "5.6.7.8:51820", keepalive: 15}
	if v != want {
		t.Fatalf("got %+v, want %+v", v, want)
	}

	exitTunnelExpectRow(mock, "client_access", "", 0)
	v, err = readExitTunnelValues(context.Background(), db, 7)
	if err != nil || v.isExit {
		t.Fatalf("non-exit role: got %+v, err %v", v, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestExitTunnelApply_notAnExit(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	exitTunnelSwapOps(t,
		func(*Gateway, context.Context, exitTunnelValues) (bool, error) {
			t.Fatal("running must not be called")
			return false, nil
		},
		func(*Gateway, context.Context, int, exitTunnelValues) error { return nil })
	mock.ExpectQuery(`FROM wireguard_peers`) // sentinel, must stay unmet
	res := (&Gateway{}).applyExitTunnelChange(context.Background(), db, 7, exitTunnelValues{})
	if res != (exitTunnelApplyResult{}) {
		t.Fatalf("expected zero result, got %+v", res)
	}
	if err := mock.ExpectationsWereMet(); err == nil {
		t.Fatal("a non-exit must not be read back")
	}
}

func TestExitTunnelApply_unchanged(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	exitTunnelExpectRow(mock, "overlay_providers", exitTunnelBefore.endpoint, exitTunnelBefore.keepalive)
	exitTunnelSwapOps(t,
		func(*Gateway, context.Context, exitTunnelValues) (bool, error) {
			t.Fatal("running must not be called")
			return false, nil
		},
		func(*Gateway, context.Context, int, exitTunnelValues) error { return nil })
	res := (&Gateway{}).applyExitTunnelChange(context.Background(), db, 7, exitTunnelBefore)
	if res.changed || res.applied || res.err != nil {
		t.Fatalf("expected unchanged, got %+v", res)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestExitTunnelApply_readErrorIsZero(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`FROM wireguard_peers p`).WillReturnError(errors.New("db down"))
	exitTunnelSwapOps(t,
		func(*Gateway, context.Context, exitTunnelValues) (bool, error) {
			t.Fatal("running must not be called")
			return false, nil
		},
		func(*Gateway, context.Context, int, exitTunnelValues) error { return nil })
	res := (&Gateway{}).applyExitTunnelChange(context.Background(), db, 7, exitTunnelBefore)
	if res != (exitTunnelApplyResult{}) {
		t.Fatalf("expected zero result on read error, got %+v", res)
	}
}

func TestExitTunnelApply_changedNotRunning(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	exitTunnelExpectRow(mock, "overlay_providers", "5.6.7.8:51820", 25)
	var gotAfter exitTunnelValues
	calls := exitTunnelSwapOps(t,
		func(_ *Gateway, _ context.Context, v exitTunnelValues) (bool, error) {
			gotAfter = v
			return false, nil
		},
		func(*Gateway, context.Context, int, exitTunnelValues) error { return nil })
	res := (&Gateway{}).applyExitTunnelChange(context.Background(), db, 7, exitTunnelBefore)
	if !res.changed || res.applied || res.err != nil {
		t.Fatalf("expected changed, not applied, no error; got %+v", res)
	}
	if !strings.Contains(res.message, "not running") {
		t.Fatalf("message should mention not running: %q", res.message)
	}
	if *calls != 0 {
		t.Fatalf("reapply must not run for a stopped exit, ran %d times", *calls)
	}
	if gotAfter.endpoint != "5.6.7.8:51820" || gotAfter.agentID != "agent-1" {
		t.Fatalf("running got the wrong values: %+v", gotAfter)
	}
}

func TestExitTunnelApply_changedRunningApplied(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	exitTunnelExpectRow(mock, "overlay_providers", exitTunnelBefore.endpoint, 10) // keepalive only
	var gotPeer, gotIface int
	calls := exitTunnelSwapOps(t,
		func(*Gateway, context.Context, exitTunnelValues) (bool, error) { return true, nil },
		func(_ *Gateway, _ context.Context, peerID int, v exitTunnelValues) error {
			gotPeer, gotIface = peerID, v.interfaceID
			return nil
		})
	res := (&Gateway{}).applyExitTunnelChange(context.Background(), db, 7, exitTunnelBefore)
	if !res.changed || !res.applied || res.err != nil {
		t.Fatalf("expected applied, got %+v", res)
	}
	if *calls != 1 || gotPeer != 7 || gotIface != 3 {
		t.Fatalf("reapply calls=%d peer=%d iface=%d", *calls, gotPeer, gotIface)
	}
	if res.message == "" {
		t.Fatal("expected a message")
	}
}

func TestExitTunnelApply_reapplyError(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	exitTunnelExpectRow(mock, "overlay_providers", "5.6.7.8:51820", 25)
	boom := errors.New("reapply boom")
	exitTunnelSwapOps(t,
		func(*Gateway, context.Context, exitTunnelValues) (bool, error) { return true, nil },
		func(*Gateway, context.Context, int, exitTunnelValues) error { return boom })
	res := (&Gateway{}).applyExitTunnelChange(context.Background(), db, 7, exitTunnelBefore)
	if !res.changed || res.applied || !errors.Is(res.err, boom) {
		t.Fatalf("expected reapply error, got %+v", res)
	}
}

func TestExitTunnelApply_runningError(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	exitTunnelExpectRow(mock, "overlay_providers", "5.6.7.8:51820", 25)
	boom := errors.New("no answer")
	calls := exitTunnelSwapOps(t,
		func(*Gateway, context.Context, exitTunnelValues) (bool, error) { return false, boom },
		func(*Gateway, context.Context, int, exitTunnelValues) error { return nil })
	res := (&Gateway{}).applyExitTunnelChange(context.Background(), db, 7, exitTunnelBefore)
	if !res.changed || res.applied || !errors.Is(res.err, boom) {
		t.Fatalf("expected running error, got %+v", res)
	}
	if !strings.Contains(res.err.Error(), "agent-1") {
		t.Fatalf("error should name the site: %v", res.err)
	}
	if *calls != 0 {
		t.Fatal("reapply must not run when running() failed")
	}
}

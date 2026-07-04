package main

// Coverage for the remaining 0%% functions in gateway_local_routing.go:
// applyGatewayRouting, getKernelRoutes, addKernelRoute, deleteKernelRoute,
// triggerGatewayRoutingSync.
//
// applyGatewayRouting/getKernelRoutes/addKernelRoute/deleteKernelRoute call
// exec.Command("sudo", ...) directly (not through the execCommand DI var),
// so they cannot be mocked without touching source. To stay safe we only
// exercise branches that either never reach exec (validation/nil-pool/DB
// error paths) or that reach exec with inputs which are read-only ("ip
// route show") or fail fast without mutating kernel state (an invalid
// destination for "add", and a non-existent RFC 5737 documentation-range
// destination for "del", which the kernel refuses with "No such process"
// -- a no-op).

import (
	"errors"
	"testing"

	"github.com/hoep/privycs/pkg/testutil"
)

// ============================================================================
// applyGatewayRouting
// ============================================================================

func TestGw3ApplyGatewayRouting_InvalidTarget(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	err := g.applyGatewayRouting("not-gateway")
	if err == nil {
		t.Fatal("expected error for non-'gateway' agentID")
	}
}

func TestGw3ApplyGatewayRouting_NilConnectionPool(t *testing.T) {
	t.Parallel()
	g := &Gateway{connectionPool: nil}
	err := g.applyGatewayRouting("gateway")
	if err == nil {
		t.Fatal("expected error for nil connectionPool")
	}
}

func TestGw3ApplyGatewayRouting_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	pool := &ConnectionPoolManager{currentDB: db}
	g := &Gateway{connectionPool: pool}

	mock.ExpectQuery(`FROM agent_routes_expanded\s+WHERE agent_id = \$1\s+AND assignment_enabled = TRUE`).
		WithArgs("gateway").
		WillReturnError(errors.New("db down"))

	err := g.applyGatewayRouting("gateway")
	if err == nil {
		t.Fatal("expected error when route query fails")
	}
}

// ============================================================================
// getKernelRoutes (read-only "ip route show" -- safe to run for real)
// ============================================================================

func TestGw3GetKernelRoutes(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	routes, err := g.getKernelRoutes()
	if err != nil {
		// Environment without a usable "sudo"/"ip" binary: still exercises
		// the error-wrapping branch, which is fine.
		if routes != nil {
			t.Fatalf("expected nil routes map on error, got %#v", routes)
		}
		return
	}
	if routes == nil {
		t.Fatal("expected non-nil routes map on success")
	}
}

// ============================================================================
// addKernelRoute (error branch only -- invalid destination fails fast
// without ever mutating the kernel routing table)
// ============================================================================

func TestGw3AddKernelRoute_InvalidDestination(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	err := g.addKernelRoute(RouteSpec{
		Destination: "not-a-valid-route-xyz",
		Metric:      100,
	})
	if err == nil {
		t.Fatal("expected error for invalid route destination")
	}
}

func TestGw3AddKernelRoute_WithGatewayAndInterface(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	// Still an invalid destination (never mutates state) but exercises the
	// via/dev/metric/table argument-building branches.
	err := g.addKernelRoute(RouteSpec{
		Destination: "also-not-valid",
		Gateway:     "192.0.2.1",
		Interface:   "eth0",
		Metric:      50,
		Table:       100,
	})
	if err == nil {
		t.Fatal("expected error for invalid route destination")
	}
}

// ============================================================================
// deleteKernelRoute
// ============================================================================

func TestGw3DeleteKernelRoute_InvalidCIDR(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	err := g.deleteKernelRoute("")
	if err == nil {
		t.Fatal("expected error for empty destination")
	}
}

func TestGw3DeleteKernelRoute_NonExistentRoute(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	// RFC 5737 TEST-NET-3 documentation range: never a real route on this
	// host. The kernel refuses the delete with "No such process", which
	// deleteKernelRoute treats as a benign already-removed no-op (nil
	// error) -- and nothing is mutated since the route never existed.
	err := g.deleteKernelRoute("203.0.113.0/24")
	if err != nil {
		t.Fatalf("expected nil error for already-removed route, got: %v", err)
	}
}

// ============================================================================
// triggerGatewayRoutingSync (fire-and-forget goroutine trigger; only the
// synchronous "return nil" contract is asserted here, not the goroutine body)
// ============================================================================

func TestGw3TriggerGatewayRoutingSync(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	if err := g.triggerGatewayRoutingSync(); err != nil {
		t.Fatalf("expected nil error, got: %v", err)
	}
}

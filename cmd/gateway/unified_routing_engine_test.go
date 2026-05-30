package main

// Coverage tests for unified_routing_engine.go (Phase F-157).
//
// Covers:
//   NewUnifiedRoutingEngine -- constructor wires the getDB callback,
//                              builds the round-robin index/timer maps,
//                              and initialises a GeoIP lookup.
//
// The SelectExit / SelectExitWithPool dispatcher and the per-policy
// selectXxxExit helpers all do substantial DB work and are exercised
// by integration tests.

import (
	"database/sql"
	"testing"
)

func TestNewUnifiedRoutingEngine_InitializesAllInternalFields(t *testing.T) {
	t.Parallel()
	called := false
	getDB := func() *sql.DB {
		called = true
		return nil
	}
	e := NewUnifiedRoutingEngine(getDB)
	if e == nil {
		t.Fatal("engine must not be nil")
	}
	if e.getDB == nil {
		t.Error("getDB callback must be wired")
	}
	if e.geoIP == nil {
		t.Error("geoIP must be initialised")
	}
	if e.roundRobinIndex == nil {
		t.Error("roundRobinIndex map must be initialised")
	}
	if e.roundRobinTimers == nil {
		t.Error("roundRobinTimers map must be initialised")
	}

	// CONTRACT PIN: the constructor MUST NOT invoke getDB at
	// construction time. The first invocation happens lazily on
	// the first SelectExit call, so the engine can be wired up
	// before the connection pool is fully initialised.
	if called {
		t.Error("getDB callback must NOT be invoked at construction time")
	}
}

// CONTRACT PIN: roundRobinIndex key is "region:protocol"; we don't
// pin the format here (it lives in the selectRoundRobinExit logic)
// but we do pin that fresh map writes don't panic. Writing to a nil
// map would (the constructor's job is to prevent that).
func TestNewUnifiedRoutingEngine_RoundRobinMapsAreWritable(t *testing.T) {
	t.Parallel()
	e := NewUnifiedRoutingEngine(func() *sql.DB { return nil })
	// Must not panic.
	e.roundRobinIndex["us-east:wireguard"] = 0
	if e.roundRobinIndex["us-east:wireguard"] != 0 {
		t.Error("map write did not take effect")
	}
}

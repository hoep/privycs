package main

// Coverage tests for trivial constructors (Phase F-140).
//
// Bundles small constructors whose only contract is "store the
// dependencies, don't dial anything". Splitting them into separate
// files would dwarf the tests with file scaffolding.
//
// Covered:
//   NewUserSettingsAPI       -- user_settings_api.go
//   repository.NewWebAccessRepository   -- web_access_repository.go
//                               (spawns a background RefreshCache
//                                goroutine; we satisfy ANY query
//                                via sqlmock so the goroutine
//                                logs-and-exits without panic)

import (
	"database/sql"
	"testing"
)

// ============================================================================
// NewUserSettingsAPI
// ============================================================================

func TestNewUserSettingsAPI_WiresDependencies(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	getDB := func() *sql.DB { return nil }
	api := NewUserSettingsAPI(getDB, gw)
	if api == nil {
		t.Fatal("api must not be nil")
	}
	if api.gateway != gw {
		t.Error("gateway dependency lost")
	}
	// getDB stored as a function value -- we just verify it's
	// non-nil, since comparing func values is not allowed in Go.
	if api.getDB == nil {
		t.Error("getDB callback lost")
	}
}

// NewWebAccessRepository's constructor contract test
// (TestNewWebAccessRepository_KicksOffBackgroundRefresh) moved to the
// repository package in phase 3.8 -- it white-box-inspects the unexported
// `cache` field, which is only reachable from within that package now.

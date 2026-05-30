package main

// Coverage tests for user_management_service_constructor.go (Phase F-137).
//
// Covers:
//   NewUserManagementService -- trivial constructor wires three deps.
//
// All three dependencies are stored by reference (db, authManager,
// jwtManager). The contract here is that none of them is invoked at
// construction time -- the service is safe to wire up before any of
// the subsystems are fully initialised.

import (
	"database/sql"
	"testing"
)

func TestNewUserManagementService_WiresAllDependencies(t *testing.T) {
	t.Parallel()
	var db *sql.DB // nil reference is fine: constructor must NOT call .Query
	am := &AuthManager{}
	jm := &JWTManager{}

	svc := NewUserManagementService(db, am, jm)
	if svc == nil {
		t.Fatal("service must not be nil")
	}
	if svc.db != db {
		t.Error("db dependency lost")
	}
	if svc.authManager != am {
		t.Error("authManager dependency lost")
	}
	if svc.jwtManager != jm {
		t.Error("jwtManager dependency lost")
	}
}

// CONTRACT PIN: the constructor MUST NOT touch any of its
// dependencies at construction time. Without this, wire-up at
// gateway boot would fail because authManager.GetAuthService()
// returns nil before Initialize() runs.
func TestNewUserManagementService_NoDepCallsAtConstruction(t *testing.T) {
	t.Parallel()
	// Passing nil for every dep -- if the constructor dereferenced
	// any of them, this test would panic. The fact that it doesn't
	// is the contract.
	svc := NewUserManagementService(nil, nil, nil)
	if svc == nil {
		t.Fatal("service must be constructable from nil deps")
	}
}

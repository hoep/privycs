package main

// Coverage tests for firewall_service.go (batch P2).
//
// SyncUserRules / CreateUserChain / HandleUserConnect / HandleUserDisconnect /
// atomicSwapChains all invoke real `exec.Command("iptables", ...)` on the
// host. Mutating the host's live firewall chains as a test side effect is
// unacceptable on this machine (it is the production privycs gateway host),
// so per the task's hard rule ("if a listed function needs real exec ...
// SKIP it"), only the error-path branches that return BEFORE any exec.Command
// call are exercised here:
//
//   - SyncUserRules: rule generation fails before any chain/iptables work.
//   - cacheRules: pure DB helper, no exec.Command at all.
//
// CreateUserChain, HandleUserConnect, HandleUserDisconnect and
// atomicSwapChains are intentionally SKIPPED (all directly shell out to
// iptables with no injectable seam).

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/internal/gateway/repository"
)

// p2fireservNewService builds a FirewallService whose ruleGenerator wraps a
// sqlmock *sql.DB with zero expectations registered, so the very first
// repository call inside GenerateRulesForUser fails and returns an error
// before any exec.Command / iptables interaction can happen.
func p2fireservNewService(t *testing.T) *FirewallService {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	peersRepo := repository.NewVPNPeersRepository(db)
	ruleGen := NewFirewallRuleGenerator(nil, nil, peersRepo, nil)
	cacheRepo := NewFirewallRulesCacheRepository(db)

	return NewFirewallService(db, ruleGen, cacheRepo)
}

func TestP2FireServSyncUserRules_GenerateRulesError(t *testing.T) {
	svc := p2fireservNewService(t)

	err := svc.SyncUserRules(context.Background(), "user-1", 1)
	if err == nil {
		t.Fatal("expected error when rule generation fails (no sqlmock expectations registered)")
	}
}

func TestP2FireServCacheRules_ClearErrorPropagates(t *testing.T) {
	svc := p2fireservNewService(t)

	// No expectations registered on the mock DB, so ClearUserRules (the
	// DELETE) fails immediately and cacheRules must return that error
	// without attempting to insert anything.
	err := svc.cacheRules(context.Background(), "user-1", nil)
	if err == nil {
		t.Fatal("expected error from cacheRules when ClearUserRules fails")
	}
}

func TestP2FireServCacheRules_EmptyRulesSuccess(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	mock.ExpectExec("DELETE FROM firewall_rules_cache").
		WithArgs("user-1").
		WillReturnResult(sqlmock.NewResult(0, 0))

	cacheRepo := NewFirewallRulesCacheRepository(db)
	svc := NewFirewallService(db, nil, cacheRepo)

	if err := svc.cacheRules(context.Background(), "user-1", nil); err != nil {
		t.Fatalf("expected nil error for empty rules with successful clear, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet sqlmock expectations: %v", err)
	}
}

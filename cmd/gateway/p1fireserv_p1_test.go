package main

import (
	"context"
	"testing"

	"github.com/hoep/privycs/internal/gateway/services"
)

// NOTE: SyncUserRules, CreateUserChain, HandleUserConnect, HandleUserDisconnect,
// and atomicSwapChains all shell out to the real `iptables` binary and mutate
// live system firewall state. Per the test-writing contract, functions that
// require real exec/system side effects are skipped here to avoid touching
// the shared host's firewall rules. Only cacheRules (pure DB interaction, no
// exec) is exercised.

// TestP1FireServCacheRulesDBError verifies cacheRules propagates a DB error
// from ClearUserRules when the underlying connection has no expectations.
func TestP1FireServCacheRulesDBError(t *testing.T) {
	dbm := newSQLMockDBManager(t)
	repo := NewFirewallRulesCacheRepository(dbm.GetDB())
	fs := &FirewallService{firewallCacheRepo: repo}

	err := fs.cacheRules(context.Background(), "user-1", []services.FirewallRule{})
	if err == nil {
		t.Fatal("expected error from cacheRules when DB has no expectations")
	}
}

// TestP1FireServCacheRulesWithRulesDBError verifies cacheRules still fails at
// the initial ClearUserRules call even when rules are provided (that call
// happens before any per-rule insert attempts).
func TestP1FireServCacheRulesWithRulesDBError(t *testing.T) {
	dbm := newSQLMockDBManager(t)
	repo := NewFirewallRulesCacheRepository(dbm.GetDB())
	fs := &FirewallService{firewallCacheRepo: repo}

	rules := []services.FirewallRule{
		{
			Chain:           "PRIVYCS_USER_TEST",
			SourceIP:        "10.0.0.1",
			DestinationCIDR: "0.0.0.0/0",
			Protocol:        "all",
			Action:          "ACCEPT",
		},
	}

	err := fs.cacheRules(context.Background(), "user-1", rules)
	if err == nil {
		t.Fatal("expected error from cacheRules when DB has no expectations")
	}
}

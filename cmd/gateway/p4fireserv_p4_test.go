package main

// Coverage for cmd/gateway/firewall_service.go
// Prefix: P4FireServ
//
// SyncUserRules and HandleUserConnect both call
// s.ruleGenerator.GenerateRulesForUser(...) as their very first step, which
// in turn calls VPNPeersRepository.GetUserVPNIP -- a plain db.QueryRowContext
// call. With a sqlmock *sql.DB that has no expectations registered, that
// query fails immediately and both methods return an error WITHOUT ever
// reaching os/exec (no real iptables invocation, no host mutation).
//
// CreateUserChain, HandleUserDisconnect and atomicSwapChains are NOT
// exercised here: they call exec.Command("iptables", ...) unconditionally
// (no DB-gated short-circuit), so driving them in this sandbox would either
// error on a missing binary or -- worse, on a host that has iptables and
// sufficient privileges -- actually mutate firewall state. Per the task's
// hard rule ("needs real exec ... SKIP it"), they are skipped.

import (
	"context"
	"testing"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// p4FireServNewService builds a *FirewallService whose ruleGenerator and
// cache repo are all backed by the same sqlmock *sql.DB (no expectations
// registered), so any query fails deterministically.
func p4FireServNewService(t *testing.T) *FirewallService {
	t.Helper()
	dbm := newSQLMockDBManager(t)
	db := dbm.GetDB()

	networkAccessRepo := NewNetworkAccessRepository(db)
	groupsRepo := NewUserGroupsRepository(db)
	peersRepo := repository.NewVPNPeersRepository(db)
	accessControlRepo := NewAccessControlRepository(db)
	ruleGen := NewFirewallRuleGenerator(networkAccessRepo, groupsRepo, peersRepo, accessControlRepo)
	cacheRepo := NewFirewallRulesCacheRepository(db)

	return NewFirewallService(db, ruleGen, cacheRepo)
}

func TestP4FireServSyncUserRulesRuleGenerationError(t *testing.T) {
	svc := p4FireServNewService(t)

	err := svc.SyncUserRules(context.Background(), "user-1", 1)
	if err == nil {
		t.Fatal("expected error when rule generation fails, got nil")
	}
}

func TestP4FireServHandleUserConnectRuleGenerationError(t *testing.T) {
	svc := p4FireServNewService(t)

	err := svc.HandleUserConnect(context.Background(), "user-1", "10.8.0.5", 1)
	if err == nil {
		t.Fatal("expected error when underlying SyncUserRules fails, got nil")
	}
}

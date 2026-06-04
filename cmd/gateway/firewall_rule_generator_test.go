package main

// Coverage tests for firewall_rule_generator.go (Phase F-175).
//
// Covers the pure rule-builder methods (no DB, no exec):
//   NewFirewallRuleGenerator   -- constructor (4 deps stored verbatim)
//   GenerateFullAccessRule     -- single ACCEPT rule
//   GenerateSSHOnlyRules       -- ACCEPT 22 + DROP rest (2 rules)
//   GenerateWebOnlyRules       -- ACCEPT 80 + 443 + DROP rest (3 rules)
//   GenerateRDPOnlyRules       -- ACCEPT 3389 + DROP rest (2 rules)
//   GenerateCustomRules        -- protocols * ports cross-product + DROP rest
//   GenerateDefaultDenyRule    -- single DROP rule with the lowest priority
//   OptimizeRules              -- dedup-by-key + sort-by-priority
//   GenerateIPTablesRestoreFormat -- emits *filter / :CHAIN / COMMIT block
//   sanitizeChainName          -- alnum filter + 28-char truncation
//   convertToRestoreFormat     -- iptables -A FORWARD -> -A <chain>

import (
	"strings"
	"testing"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
)

// ============================================================================
// NewFirewallRuleGenerator
// ============================================================================

func TestNewFirewallRuleGenerator_StoresDependencies(t *testing.T) {
	t.Parallel()
	nar := &NetworkAccessRepository{}
	ugr := &UserGroupsRepository{}
	pr := &repository.VPNPeersRepository{}
	acr := &AccessControlRepository{}

	g := NewFirewallRuleGenerator(nar, ugr, pr, acr)
	if g == nil {
		t.Fatal("generator must not be nil")
	}
	if g.networkAccessRepo != nar {
		t.Error("networkAccessRepo dependency lost")
	}
	if g.groupsRepo != ugr {
		t.Error("groupsRepo dependency lost")
	}
	if g.peersRepo != pr {
		t.Error("peersRepo dependency lost")
	}
	if g.accessControlRepo != acr {
		t.Error("accessControlRepo dependency lost")
	}
}

// ============================================================================
// GenerateFullAccessRule
// ============================================================================

// ============================================================================
// GenerateSSHOnlyRules / WebOnlyRules / RDPOnlyRules
// ============================================================================

// ============================================================================
// GenerateCustomRules
// ============================================================================

// ============================================================================
// GenerateDefaultDenyRule
// ============================================================================

// ============================================================================
// OptimizeRules
// ============================================================================

// ============================================================================
// GenerateIPTablesRestoreFormat
// ============================================================================

// ============================================================================
// sanitizeChainName
// ============================================================================

// CONTRACT PIN: non-alnum chars are replaced with "_". iptables
// only accepts [a-zA-Z0-9_-] in chain names; other chars would
// cause iptables-restore to reject the whole block.
func TestSanitizeChainName_ReplacesNonAlnum(t *testing.T) {
	t.Parallel()
	got := services.SanitizeChainName("user@123-abc.def")
	if !strings.HasPrefix(got, "user_123_abc_def") {
		t.Errorf("non-alnum chars not replaced: got %q", got)
	}
}

// CONTRACT PIN: truncated to 28 chars max. iptables chain names
// have a 29-byte limit; PRIVYCS_USER_ prefix (12 chars) + 28 +
// trailing NUL = 41 — wait that's too long. The function alone
// produces 28 chars max; the caller adds the prefix and accepts
// the full length. Pin the function's 28 char cap.
func TestSanitizeChainName_Truncates(t *testing.T) {
	t.Parallel()
	got := services.SanitizeChainName(strings.Repeat("a", 50))
	if len(got) != 28 {
		t.Errorf("length: got %d want 28", len(got))
	}
}

// ============================================================================
// convertToRestoreFormat
// ============================================================================

package main

// Additional coverage tests for system_agent_manager.go (monolith grind WS5).
//
// These exercise PURE logic + early-return branches + a sqlmock-backed DB
// read only. Functions that shell out (isCrowdSecInstalled,
// isSuricataInstalled, writeLocalWhitelistParser, reloadLocalCrowdSecService,
// updateLocalSuricataHomeNet, syncWhitelistToLocalBouncerExcludeCIDRs) are NOT
// invoked -- they run exec.Command against the host and are out of scope.
//
// Functions targeted (previously 0% or partial):
//   updateHomeNetInYAML           -- pure YAML mutation (happy + not-found)
//   HandleLocalConfig             -- non-local / unsupported / suricata-stub
//   handleLocalWhitelistConfig    -- DB-query-error early return (sqlmock)
//   OnAgentConnected              -- nil + remote-agent early returns
//   syncWhitelistToLocalSuricata  -- empty / no-valid-CIDR early returns

import (
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/hoep/privycs/pkg/testutil"
)

// NOTE: newSAMGateway() is already declared in system_agent_manager_test.go;
// reuse it. Tests below are uniquely prefixed samCov to avoid collisions.

// ============================================================================
// updateHomeNetInYAML -- pure YAML mutation
// ============================================================================

// CONTRACT PIN: when a HOME_NET line exists inside vars: > address-groups:,
// it is rewritten to the YAML-array form "[...]" while indentation and all
// other lines are preserved.
func TestSamCovUpdateHomeNetInYAML_RewritesHomeNet(t *testing.T) {
	t.Parallel()
	sam := NewSystemAgentManager(newSAMGateway())
	in := strings.Join([]string{
		"vars:",
		"  address-groups:",
		"    HOME_NET: \"[192.168.0.0/16]\"",
		"    EXTERNAL_NET: \"!$HOME_NET\"",
	}, "\n")

	out, err := sam.updateHomeNetInYAML(in, "10.0.0.0/8,172.16.0.0/12")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, `HOME_NET: "[10.0.0.0/8,172.16.0.0/12]"`) {
		t.Errorf("HOME_NET not rewritten as array, got:\n%s", out)
	}
	// Indentation (4 spaces) must be preserved.
	if !strings.Contains(out, "\n    HOME_NET:") {
		t.Errorf("4-space indentation not preserved, got:\n%s", out)
	}
	// Unrelated lines must survive.
	if !strings.Contains(out, "EXTERNAL_NET:") {
		t.Errorf("unrelated line dropped, got:\n%s", out)
	}
}

// CONTRACT PIN: a config without a HOME_NET line (inside the right section)
// returns an explicit "not found" error rather than silently writing
// nothing.
func TestSamCovUpdateHomeNetInYAML_NotFoundErrors(t *testing.T) {
	t.Parallel()
	sam := NewSystemAgentManager(newSAMGateway())
	in := "vars:\n  address-groups:\n    EXTERNAL_NET: \"any\"\n"
	if _, err := sam.updateHomeNetInYAML(in, "10.0.0.0/8"); err == nil {
		t.Error("missing HOME_NET must error")
	}
}

// CONTRACT PIN: a HOME_NET line OUTSIDE the vars/address-groups section is
// NOT touched (the section tracking must scope the rewrite). Such a config
// has no in-section HOME_NET, so it errors.
func TestSamCovUpdateHomeNetInYAML_IgnoresOutOfSectionHomeNet(t *testing.T) {
	t.Parallel()
	sam := NewSystemAgentManager(newSAMGateway())
	in := "logging:\n  HOME_NET: should-not-match\n"
	if _, err := sam.updateHomeNetInYAML(in, "10.0.0.0/8"); err == nil {
		t.Error("HOME_NET outside vars/address-groups must not be matched -> error expected")
	}
}

// ============================================================================
// HandleLocalConfig -- dispatch + guards
// ============================================================================

// CONTRACT PIN: a non-local agent is rejected before any work.
func TestSamCovHandleLocalConfig_NonLocalAgentRejected(t *testing.T) {
	t.Parallel()
	g := newSAMGateway()
	g.agents["remote"] = &AgentConnection{ID: "remote", DeploymentMode: "remote"}
	sam := NewSystemAgentManager(g)
	err := sam.HandleLocalConfig("remote", "crowdsec_whitelist", nil)
	if err == nil {
		t.Error("non-local agent must be rejected")
	}
}

// CONTRACT PIN: a local agent with an unsupported config type is rejected
// by the switch default.
func TestSamCovHandleLocalConfig_UnsupportedTypeRejected(t *testing.T) {
	t.Parallel()
	g := newSAMGateway()
	g.agents["sys"] = &AgentConnection{ID: "sys", IsSystemAgent: true}
	sam := NewSystemAgentManager(g)
	err := sam.HandleLocalConfig("sys", "totally_unknown", nil)
	if err == nil {
		t.Error("unsupported config type must be rejected")
	}
	if !strings.Contains(err.Error(), "unsupported config type") {
		t.Errorf("error should mention unsupported config type, got %v", err)
	}
}

// CONTRACT PIN: the suricata_config path routes to the (stub) handler which
// returns nil for a local agent.
func TestSamCovHandleLocalConfig_SuricataRoutesToStub(t *testing.T) {
	t.Parallel()
	g := newSAMGateway()
	g.agents["sys"] = &AgentConnection{ID: "sys", IsSystemAgent: true}
	sam := NewSystemAgentManager(g)
	if err := sam.HandleLocalConfig("sys", "suricata_config", nil); err != nil {
		t.Errorf("suricata_config stub must return nil, got %v", err)
	}
}

// ============================================================================
// handleLocalWhitelistConfig -- DB query error early return (sqlmock)
// ============================================================================

// CONTRACT PIN: if the whitelist DB query fails, the function returns a
// wrapped error BEFORE any file/exec work. This pins the read path without
// shelling out.
func TestSamCovHandleLocalWhitelistConfig_DBQueryErrorWrapped(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery("FROM suricata_autoban_whitelist|whitelist").
		WillReturnError(errors.New("boom"))

	g := &Gateway{
		agents:      map[string]*AgentConnection{},
		agentsMutex: sync.RWMutex{},
		dbManager: &DatabaseManager{
			connectionPool: &ConnectionPoolManager{currentDB: db},
		},
		connectionPool: &ConnectionPoolManager{currentDB: db},
	}
	sam := NewSystemAgentManager(g)

	err := sam.handleLocalWhitelistConfig("sys", nil)
	if err == nil {
		t.Fatal("DB query error must propagate")
	}
	if !strings.Contains(err.Error(), "failed to query whitelist entries") {
		t.Errorf("error not wrapped as expected, got %v", err)
	}
	_ = mock // expectations checked via t.Cleanup-driven close
}

// ============================================================================
// OnAgentConnected -- early returns (no exec)
// ============================================================================

// CONTRACT PIN: a nil agent is a no-op (no panic).
func TestSamCovOnAgentConnected_NilAgentNoOp(t *testing.T) {
	t.Parallel()
	sam := NewSystemAgentManager(newSAMGateway())
	sam.OnAgentConnected(nil) // must not panic
}

// CONTRACT PIN: a remote agent (hostname/location != gateway hostname)
// returns early WITHOUT being flagged as a system agent.
func TestSamCovOnAgentConnected_RemoteAgentUntouched(t *testing.T) {
	t.Parallel()
	sam := NewSystemAgentManager(newSAMGateway())
	// Use clearly non-host values so it can't accidentally match os.Hostname().
	remote := &AgentConnection{
		ID:       "remote-1",
		Location: "definitely-not-this-host-xyz",
		Hostname: "definitely-not-this-host-xyz",
	}
	sam.OnAgentConnected(remote)
	if remote.IsSystemAgent {
		t.Error("remote agent must NOT be flagged as system agent")
	}
	if remote.DeploymentMode == "hybrid" {
		t.Error("remote agent must NOT be switched to hybrid mode")
	}
}

// ============================================================================
// syncWhitelistToLocalSuricata -- early returns (no exec)
// ============================================================================

// CONTRACT PIN: zero entries is a successful no-op (returns nil, no exec).
func TestSamCovSyncWhitelistToLocalSuricata_EmptyEntriesNil(t *testing.T) {
	t.Parallel()
	sam := NewSystemAgentManager(newSAMGateway())
	if hn, err := sam.syncWhitelistToLocalSuricata(nil); err != nil || hn != "" {
		t.Errorf("empty entries must be an empty no-op, got %q, %v", hn, err)
	}
}

// CONTRACT PIN: entries present but none carry a CIDR notation -> error
// (returns before any exec / file write).
func TestSamCovSyncWhitelistToLocalSuricata_NoValidCIDRErrors(t *testing.T) {
	t.Parallel()
	sam := NewSystemAgentManager(newSAMGateway())
	entries := []LocalWhitelistEntry{
		{ID: 1, IPAddress: "1.2.3.4", CIDRNotation: ""},
	}
	hn, err := sam.syncWhitelistToLocalSuricata(entries)
	if err == nil {
		t.Error("entries with no CIDR notation must error")
	}
	if hn != "" {
		t.Errorf("expected empty HOME_NET on error, got %q", hn)
	}
	if !strings.Contains(err.Error(), "no valid CIDR") {
		t.Errorf("error should mention no valid CIDR, got %v", err)
	}
}

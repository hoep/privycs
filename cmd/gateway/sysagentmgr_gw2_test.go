package main

// Coverage tests for system_agent_manager.go: system-agent detection
// (CrowdSec/Suricata presence checks), local-agent bookkeeping, and the
// local-whitelist sync pipeline (parser file write, CrowdSec reload,
// Suricata HOME_NET sync, bouncer exclude_cidrs sync) that shells out via
// the package-level execCommand DI seam (13 call sites). All exec calls are
// mocked with exec.Command("true")/("false") (or a "printf" stdout stub for
// `systemctl list-unit-files` output parsing) -- no real mv, chmod,
// systemctl, or package-manager command ever runs.
//
// A few branches (updateLocalSuricataHomeNet, the Suricata leg of
// syncWhitelistToLocalSuricata, and syncWhitelistToLocalBouncerExcludeCIDRs)
// read fixed, real host paths (/etc/suricata/suricata.yaml,
// /etc/crowdsec/bouncers/crowdsec-firewall-bouncer.yaml) that the code does
// not allow overriding. Those reads are real and read-only (mirroring the
// project convention already used for /etc/fstab in
// backupmount_gwcov_test.go); every *write* on those paths goes through the
// mocked execCommand ("sudo cp"/"sudo mv"), so the real files are never
// touched. Tests that depend on those paths existing guard themselves with
// os.Stat and t.Skip when the host doesn't have Suricata/CrowdSec installed.
//
// t.Parallel() is deliberately never used: execCommand and sqlmock state are
// process-global per existing project convention for this test group.

import (
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// ---------------------------------------------------------------------------
// shared helpers
// ---------------------------------------------------------------------------

// samgw2Gateway builds a *Gateway wired to a sqlmock-backed
// ConnectionPoolManager (no expectations registered -- any query errors,
// matching the project's "Strategy 1" pattern) with an initialized agents
// map so SystemAgentManager methods that write to it don't panic on a nil
// map.
func samgw2Gateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &Gateway{
		agents:         make(map[string]*AgentConnection),
		connectionPool: &ConnectionPoolManager{currentDB: db},
	}, mock
}

// samgw2Rule is one matching rule for samgw2Dispatch: when the joined
// "name arg1 arg2 ..." string contains needle, the command fails (if fail)
// or writes stdout (via a "printf" stub) instead of succeeding silently.
type samgw2Rule struct {
	needle string
	fail   bool
	stdout string
}

// samgw2Dispatch installs an execCommand stub that matches invocations
// against rules (first match wins) and falls back to always-succeed when no
// rule matches. Restored via t.Cleanup.
func samgw2Dispatch(t *testing.T, rules ...samgw2Rule) {
	t.Helper()
	old := execCommand
	t.Cleanup(func() { execCommand = old })
	execCommand = func(name string, arg ...string) *exec.Cmd {
		joined := name + " " + strings.Join(arg, " ")
		for _, r := range rules {
			if strings.Contains(joined, r.needle) {
				if r.fail {
					return exec.Command("false")
				}
				if r.stdout != "" {
					return exec.Command("printf", "%s", r.stdout)
				}
				return exec.Command("true")
			}
		}
		return exec.Command("true")
	}
}

// samgw2AlwaysOK swaps execCommand for a stub whose every invocation
// succeeds silently.
func samgw2AlwaysOK(t *testing.T) {
	t.Helper()
	samgw2Dispatch(t)
}

// samgw2AlwaysFail swaps execCommand for a stub whose every invocation
// fails.
func samgw2AlwaysFail(t *testing.T) {
	t.Helper()
	old := execCommand
	t.Cleanup(func() { execCommand = old })
	execCommand = func(name string, arg ...string) *exec.Cmd { return exec.Command("false") }
}

// ---------------------------------------------------------------------------
// isCrowdSecInstalled
// ---------------------------------------------------------------------------

func TestGw2SysAgentMgrIsCrowdSecInstalled_WhichSucceeds(t *testing.T) {
	gw, _ := samgw2Gateway(t)
	sam := NewSystemAgentManager(gw)
	samgw2AlwaysOK(t) // "which cscli" succeeds -> detected immediately

	if !sam.isCrowdSecInstalled() {
		t.Fatal("expected CrowdSec to be detected via cscli binary")
	}
}

func TestGw2SysAgentMgrIsCrowdSecInstalled_SystemctlActiveFallback(t *testing.T) {
	gw, _ := samgw2Gateway(t)
	sam := NewSystemAgentManager(gw)
	samgw2Dispatch(t,
		samgw2Rule{needle: "which cscli", fail: true},
		samgw2Rule{needle: "systemctl is-active crowdsec", stdout: "active"},
	)

	if !sam.isCrowdSecInstalled() {
		t.Fatal("expected CrowdSec to be detected via active systemd service")
	}
}

// ---------------------------------------------------------------------------
// agent map bookkeeping (no exec involved)
// ---------------------------------------------------------------------------

func TestGw2SysAgentMgrFindLocalAgent(t *testing.T) {
	gw, _ := samgw2Gateway(t)
	sam := NewSystemAgentManager(gw)
	gw.agents["a1"] = &AgentConnection{ID: "a1", Location: "host-a"}

	if got := sam.findLocalAgent("host-a"); got == nil || got.ID != "a1" {
		t.Fatalf("expected to find agent a1, got %+v", got)
	}
	if got := sam.findLocalAgent("no-such-host"); got != nil {
		t.Fatalf("expected nil for unmatched hostname, got %+v", got)
	}
}

func TestGw2SysAgentMgrMarkAsSystemAgent(t *testing.T) {
	gw, _ := samgw2Gateway(t)
	sam := NewSystemAgentManager(gw)
	agent := &AgentConnection{ID: "a1", Location: "host-a"}
	gw.agents["a1"] = agent

	sam.markAsSystemAgent(agent)

	if !agent.IsSystemAgent || agent.DeploymentMode != "hybrid" || agent.Hostname != "host-a" {
		t.Fatalf("agent not marked as system agent correctly: %+v", agent)
	}
}

func TestGw2SysAgentMgrCreateVirtualSystemAgent(t *testing.T) {
	gw, _ := samgw2Gateway(t)
	sam := NewSystemAgentManager(gw)

	if err := sam.createVirtualSystemAgent("host-x"); err != nil {
		t.Fatalf("createVirtualSystemAgent: %v", err)
	}

	agent, ok := gw.agents["privycs-system"]
	if !ok {
		t.Fatal("expected privycs-system agent to be registered")
	}
	if !agent.IsSystemAgent || agent.DeploymentMode != "local" || agent.Hostname != "host-x" || agent.Conn != nil {
		t.Fatalf("virtual system agent fields wrong: %+v", agent)
	}
}

func TestGw2SysAgentMgrIsSystemAgentAndIsLocalAgent(t *testing.T) {
	gw, _ := samgw2Gateway(t)
	sam := NewSystemAgentManager(gw)
	gw.agents["sys1"] = &AgentConnection{ID: "sys1", IsSystemAgent: true, DeploymentMode: "local"}
	gw.agents["hyb1"] = &AgentConnection{ID: "hyb1", DeploymentMode: "hybrid"}
	gw.agents["remote1"] = &AgentConnection{ID: "remote1", DeploymentMode: "remote"}

	if !sam.IsSystemAgent("sys1") {
		t.Error("sys1 expected to be a system agent")
	}
	if sam.IsSystemAgent("remote1") {
		t.Error("remote1 must not be a system agent")
	}
	if sam.IsSystemAgent("missing") {
		t.Error("missing agent must not be a system agent")
	}

	if !sam.IsLocalAgent("sys1") || !sam.IsLocalAgent("hyb1") {
		t.Error("sys1 and hyb1 expected to be local agents")
	}
	if sam.IsLocalAgent("remote1") {
		t.Error("remote1 must not be a local agent")
	}
	if sam.IsLocalAgent("missing") {
		t.Error("missing agent must not be a local agent")
	}
}

func TestGw2SysAgentMgrGetSystemAgentIDAndDeploymentMode(t *testing.T) {
	gw, _ := samgw2Gateway(t)
	sam := NewSystemAgentManager(gw)

	if id := sam.GetSystemAgentID(); id != "" {
		t.Fatalf("expected empty system agent id, got %q", id)
	}
	if mode := sam.GetDeploymentMode(); mode != "unknown" {
		t.Fatalf("expected unknown deployment mode, got %q", mode)
	}

	gw.agents["sys1"] = &AgentConnection{ID: "sys1", IsSystemAgent: true, DeploymentMode: "hybrid"}

	if id := sam.GetSystemAgentID(); id != "sys1" {
		t.Fatalf("expected sys1, got %q", id)
	}
	if mode := sam.GetDeploymentMode(); mode != "hybrid" {
		t.Fatalf("expected hybrid, got %q", mode)
	}
}

func TestGw2SysAgentMgrOnAgentConnected_NilAgent(t *testing.T) {
	gw, _ := samgw2Gateway(t)
	sam := NewSystemAgentManager(gw)

	sam.OnAgentConnected(nil) // must not panic
}

func TestGw2SysAgentMgrOnAgentConnected_RemoteAgentNoOp(t *testing.T) {
	gw, _ := samgw2Gateway(t)
	sam := NewSystemAgentManager(gw)
	agent := &AgentConnection{ID: "remote1", Location: "some-other-host-that-is-not-us"}

	sam.OnAgentConnected(agent)

	if agent.IsSystemAgent {
		t.Fatal("remote agent must not be marked as system agent")
	}
}

func TestGw2SysAgentMgrOnAgentConnected_PromotesVirtualToHybrid(t *testing.T) {
	gw, _ := samgw2Gateway(t)
	sam := NewSystemAgentManager(gw)

	hostname, err := os.Hostname()
	if err != nil {
		t.Skipf("os.Hostname unavailable: %v", err)
	}

	// Pre-existing virtual system agent (no WebSocket connection).
	gw.agents["privycs-system"] = &AgentConnection{ID: "privycs-system", IsSystemAgent: true, DeploymentMode: "local"}

	realAgent := &AgentConnection{ID: "real1", Location: hostname}
	sam.OnAgentConnected(realAgent)

	if _, exists := gw.agents["privycs-system"]; exists {
		t.Fatal("expected virtual system agent to be removed")
	}
	if !realAgent.IsSystemAgent || realAgent.DeploymentMode != "hybrid" {
		t.Fatalf("expected real agent promoted to hybrid system agent, got %+v", realAgent)
	}
}

// ---------------------------------------------------------------------------
// InitializeSystemAgent
// ---------------------------------------------------------------------------

func TestGw2SysAgentMgrInitializeSystemAgent_HybridMode(t *testing.T) {
	gw, _ := samgw2Gateway(t)
	sam := NewSystemAgentManager(gw)
	samgw2AlwaysOK(t)

	hostname, err := os.Hostname()
	if err != nil {
		t.Skipf("os.Hostname unavailable: %v", err)
	}
	gw.agents["local1"] = &AgentConnection{ID: "local1", Location: hostname}

	if err := sam.InitializeSystemAgent(); err != nil {
		t.Fatalf("InitializeSystemAgent: %v", err)
	}
	if !gw.agents["local1"].IsSystemAgent {
		t.Fatal("expected local1 to be marked as system agent")
	}
}

// ---------------------------------------------------------------------------
// HandleLocalConfig dispatch
// ---------------------------------------------------------------------------

func TestGw2SysAgentMgrHandleLocalConfig_NotLocalAgent(t *testing.T) {
	gw, _ := samgw2Gateway(t)
	sam := NewSystemAgentManager(gw)

	err := sam.HandleLocalConfig("no-such-agent", "crowdsec_whitelist", nil)
	if err == nil || !strings.Contains(err.Error(), "is not a local agent") {
		t.Fatalf("expected not-local-agent error, got %v", err)
	}
}

func TestGw2SysAgentMgrHandleLocalConfig_UnsupportedType(t *testing.T) {
	gw, _ := samgw2Gateway(t)
	sam := NewSystemAgentManager(gw)
	gw.agents["a1"] = &AgentConnection{ID: "a1", DeploymentMode: "local"}

	err := sam.HandleLocalConfig("a1", "some_unknown_type", nil)
	if err == nil || !strings.Contains(err.Error(), "unsupported config type") {
		t.Fatalf("expected unsupported-config-type error, got %v", err)
	}
}

func TestGw2SysAgentMgrHandleLocalConfig_SuricataConfigPlaceholder(t *testing.T) {
	gw, _ := samgw2Gateway(t)
	sam := NewSystemAgentManager(gw)
	gw.agents["a1"] = &AgentConnection{ID: "a1", DeploymentMode: "local"}

	if err := sam.HandleLocalConfig("a1", "suricata_config", nil); err != nil {
		t.Fatalf("expected nil (placeholder), got %v", err)
	}
}

func TestGw2SysAgentMgrHandleLocalConfig_CrowdsecWhitelistDBError(t *testing.T) {
	gw, _ := samgw2Gateway(t) // no sqlmock expectations registered -> query errors
	sam := NewSystemAgentManager(gw)
	gw.agents["a1"] = &AgentConnection{ID: "a1", DeploymentMode: "local"}

	err := sam.HandleLocalConfig("a1", "crowdsec_whitelist", nil)
	if err == nil || !strings.Contains(err.Error(), "failed to query whitelist entries") {
		t.Fatalf("expected DB query error, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// handleLocalWhitelistConfig happy path (exercises the full pipeline:
// writeLocalWhitelistParser, reloadLocalCrowdSecService, isSuricataInstalled,
// syncWhitelistToLocalBouncerExcludeCIDRs)
// ---------------------------------------------------------------------------

func TestGw2SysAgentMgrHandleLocalWhitelistConfig_HappyPath(t *testing.T) {
	if _, err := os.Stat("/etc/crowdsec/bouncers/crowdsec-firewall-bouncer.yaml"); err != nil {
		t.Skip("no local crowdsec-firewall-bouncer.yaml on this host; skipping real-file-backed branch")
	}

	gw, mock := samgw2Gateway(t)
	sam := NewSystemAgentManager(gw)

	mock.ExpectQuery(`SELECT id, ip_address, cidr_notation, whitelist_type, reason, created_by, created_at\s+FROM crowdsec_whitelist\s+WHERE agent_id = \$1 AND is_active = true\s+ORDER BY created_at ASC`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "ip_address", "cidr_notation", "whitelist_type", "reason", "created_by", "created_at"}).
			AddRow(1, "10.0.0.1", "10.0.0.1/32", "manual", nil, nil, "2026-01-01").
			AddRow(2, "10.0.0.2", "10.0.0.2/32", "auto", "test reason", "admin", "2026-01-02"))

	// isSuricataInstalled() reports false here (stdout deliberately omits the
	// "suricata.service" substring) so the Suricata HOME_NET leg -- which
	// reads the fixed /etc/suricata/suricata.yaml path -- is skipped
	// entirely; everything else (parser write, CrowdSec reload, bouncer
	// exclude_cidrs sync) still runs against mocked execCommand.
	samgw2Dispatch(t,
		samgw2Rule{needle: "list-unit-files", stdout: "network.service\n"},
	)

	if err := sam.handleLocalWhitelistConfig("agent-1", nil); err != nil {
		t.Fatalf("handleLocalWhitelistConfig: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("sqlmock expectations: %v", err)
	}
}

func TestGw2SysAgentMgrHandleLocalWhitelistConfig_DBError(t *testing.T) {
	gw, _ := samgw2Gateway(t) // no expectations -> query fails
	sam := NewSystemAgentManager(gw)

	err := sam.handleLocalWhitelistConfig("agent-1", nil)
	if err == nil || !strings.Contains(err.Error(), "failed to query whitelist entries") {
		t.Fatalf("expected query error, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// writeLocalWhitelistParser
// ---------------------------------------------------------------------------

func TestGw2SysAgentMgrWriteLocalWhitelistParser_Success(t *testing.T) {
	if _, err := os.Stat("/etc/crowdsec/parsers/s02-enrich"); err != nil {
		t.Skip("no /etc/crowdsec/parsers/s02-enrich on this host; writeLocalWhitelistParser writes there (mv is mocked)")
	}
	gw, _ := samgw2Gateway(t)
	sam := NewSystemAgentManager(gw)
	samgw2AlwaysOK(t)

	reason := "flagged manually"
	entries := []LocalWhitelistEntry{
		{ID: 1, IPAddress: "10.0.0.1", CIDRNotation: "10.0.0.1/32", WhitelistType: "manual", Reason: &reason},
		{ID: 2, IPAddress: "10.0.0.2", CIDRNotation: "10.0.0.2/32", WhitelistType: "auto"},
	}

	name, count, err := sam.writeLocalWhitelistParser(entries)
	if err != nil {
		t.Fatalf("writeLocalWhitelistParser: %v", err)
	}
	if name != "privycs-whitelist.yaml" {
		t.Fatalf("unexpected parser file name: %q", name)
	}
	if count != len(entries) {
		t.Fatalf("expected count %d, got %d", len(entries), count)
	}
}

func TestGw2SysAgentMgrWriteLocalWhitelistParser_MvFails(t *testing.T) {
	if _, err := os.Stat("/etc/crowdsec/parsers/s02-enrich"); err != nil {
		t.Skip("no /etc/crowdsec/parsers/s02-enrich on this host; writeLocalWhitelistParser writes there (mv is mocked)")
	}
	gw, _ := samgw2Gateway(t)
	sam := NewSystemAgentManager(gw)
	samgw2AlwaysFail(t)

	_, _, err := sam.writeLocalWhitelistParser(nil)
	if err == nil || !strings.Contains(err.Error(), "sudo mv failed") {
		t.Fatalf("expected sudo mv failure, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// reloadLocalCrowdSecService
// ---------------------------------------------------------------------------

func TestGw2SysAgentMgrReloadLocalCrowdSecService_Success(t *testing.T) {
	gw, _ := samgw2Gateway(t)
	sam := NewSystemAgentManager(gw)
	samgw2AlwaysOK(t)

	if err := sam.reloadLocalCrowdSecService(); err != nil {
		t.Fatalf("reloadLocalCrowdSecService: %v", err)
	}
}

func TestGw2SysAgentMgrReloadLocalCrowdSecService_Fails(t *testing.T) {
	gw, _ := samgw2Gateway(t)
	sam := NewSystemAgentManager(gw)
	samgw2AlwaysFail(t)

	err := sam.reloadLocalCrowdSecService()
	if err == nil || !strings.Contains(err.Error(), "systemctl reload failed") {
		t.Fatalf("expected reload failure, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// handleLocalSuricataConfig (TODO placeholder)
// ---------------------------------------------------------------------------

func TestGw2SysAgentMgrHandleLocalSuricataConfig_Placeholder(t *testing.T) {
	gw, _ := samgw2Gateway(t)
	sam := NewSystemAgentManager(gw)

	if err := sam.handleLocalSuricataConfig("agent-1", nil); err != nil {
		t.Fatalf("expected nil placeholder result, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// isSuricataInstalled
// ---------------------------------------------------------------------------

func TestGw2SysAgentMgrIsSuricataInstalled_WhichFails(t *testing.T) {
	gw, _ := samgw2Gateway(t)
	sam := NewSystemAgentManager(gw)
	samgw2AlwaysFail(t)

	if sam.isSuricataInstalled() {
		t.Fatal("expected false when 'which suricata' fails")
	}
}

func TestGw2SysAgentMgrIsSuricataInstalled_ServiceNotListed(t *testing.T) {
	gw, _ := samgw2Gateway(t)
	sam := NewSystemAgentManager(gw)
	samgw2Dispatch(t,
		samgw2Rule{needle: "list-unit-files", stdout: "other.service\n"},
	)

	if sam.isSuricataInstalled() {
		t.Fatal("expected false when suricata.service is not in list-unit-files output")
	}
}

func TestGw2SysAgentMgrIsSuricataInstalled_Detected(t *testing.T) {
	gw, _ := samgw2Gateway(t)
	sam := NewSystemAgentManager(gw)
	samgw2Dispatch(t,
		samgw2Rule{needle: "list-unit-files", stdout: "suricata.service enabled\n"},
	)

	if !sam.isSuricataInstalled() {
		t.Fatal("expected true when suricata.service is listed")
	}
}

// ---------------------------------------------------------------------------
// syncWhitelistToLocalSuricata (deterministic, non-fs-dependent branches)
// ---------------------------------------------------------------------------

func TestGw2SysAgentMgrSyncWhitelistToLocalSuricata_EmptyEntries(t *testing.T) {
	gw, _ := samgw2Gateway(t)
	sam := NewSystemAgentManager(gw)

	if hn, err := sam.syncWhitelistToLocalSuricata(nil); err != nil || hn != "" {
		t.Fatalf("expected empty HOME_NET, nil error for empty entries, got %q, %v", hn, err)
	}
}

func TestGw2SysAgentMgrSyncWhitelistToLocalSuricata_NoValidCIDRs(t *testing.T) {
	gw, _ := samgw2Gateway(t)
	sam := NewSystemAgentManager(gw)

	entries := []LocalWhitelistEntry{{ID: 1, IPAddress: "10.0.0.1", CIDRNotation: ""}}
	hn, err := sam.syncWhitelistToLocalSuricata(entries)
	if err == nil || !strings.Contains(err.Error(), "no valid CIDR notations found") {
		t.Fatalf("expected no-valid-CIDR error, got %v", err)
	}
	if hn != "" {
		t.Fatalf("expected empty HOME_NET on error, got %q", hn)
	}
}

// ---------------------------------------------------------------------------
// updateHomeNetInYAML (pure string transform, no exec/fs dependency)
// ---------------------------------------------------------------------------

func TestGw2SysAgentMgrUpdateHomeNetInYAML_Success(t *testing.T) {
	gw, _ := samgw2Gateway(t)
	sam := NewSystemAgentManager(gw)

	yamlIn := "vars:\n  address-groups:\n    HOME_NET: \"[10.0.0.0/8]\"\n    EXTERNAL_NET: \"!$HOME_NET\"\n"
	out, err := sam.updateHomeNetInYAML(yamlIn, "1.2.3.0/24,4.5.6.7/32")
	if err != nil {
		t.Fatalf("updateHomeNetInYAML: %v", err)
	}
	if !strings.Contains(out, `HOME_NET: "[1.2.3.0/24,4.5.6.7/32]"`) {
		t.Fatalf("expected updated HOME_NET line, got:\n%s", out)
	}
}

func TestGw2SysAgentMgrUpdateHomeNetInYAML_NotFound(t *testing.T) {
	gw, _ := samgw2Gateway(t)
	sam := NewSystemAgentManager(gw)

	_, err := sam.updateHomeNetInYAML("no-vars-section-here: true\n", "1.2.3.0/24")
	if err == nil || !strings.Contains(err.Error(), "HOME_NET setting not found") {
		t.Fatalf("expected not-found error, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// updateLocalSuricataHomeNet (reads the real, fixed /etc/suricata/suricata.yaml
// path read-only; every write is mocked via execCommand)
// ---------------------------------------------------------------------------

func gw2SkipIfNoSuricataConfig(t *testing.T) {
	t.Helper()
	if _, err := os.Stat("/etc/suricata/suricata.yaml"); err != nil {
		t.Skip("no local suricata.yaml on this host; skipping real-file-backed branch")
	}
}

func TestGw2SysAgentMgrUpdateLocalSuricataHomeNet_ReloadSucceeds(t *testing.T) {
	gw2SkipIfNoSuricataConfig(t)
	gw, _ := samgw2Gateway(t)
	sam := NewSystemAgentManager(gw)
	samgw2AlwaysOK(t)

	if err := sam.updateLocalSuricataHomeNet("1.2.3.0/24"); err != nil {
		t.Fatalf("updateLocalSuricataHomeNet: %v", err)
	}
}

func TestGw2SysAgentMgrUpdateLocalSuricataHomeNet_CurrentIsNotReloaded(t *testing.T) {
	gw2SkipIfNoSuricataConfig(t)
	content, err := os.ReadFile("/etc/suricata/suricata.yaml")
	if err != nil {
		t.Skip("suricata.yaml is not readable")
	}
	m := regexp.MustCompile(`(?m)^\s+HOME_NET: "\[(.*)\]"$`).FindSubmatch(content)
	if m == nil {
		t.Skip("no HOME_NET to compare with")
	}
	gw, _ := samgw2Gateway(t)
	samgw2Dispatch(t, samgw2Rule{needle: "suricata", fail: true}) // any command would be an error
	if err := NewSystemAgentManager(gw).updateLocalSuricataHomeNet(string(m[1])); err != nil {
		t.Errorf("the same HOME_NET was applied again: %v", err)
	}
}

func TestGw2SysAgentMgrUpdateLocalSuricataHomeNet_ReloadFailsRestartSucceeds(t *testing.T) {
	gw2SkipIfNoSuricataConfig(t)
	gw, _ := samgw2Gateway(t)
	sam := NewSystemAgentManager(gw)
	samgw2Dispatch(t,
		samgw2Rule{needle: "reload suricata", fail: true},
	)

	if err := sam.updateLocalSuricataHomeNet("1.2.3.0/24"); err != nil {
		t.Fatalf("expected restart fallback to succeed, got %v", err)
	}
}

func TestGw2SysAgentMgrUpdateLocalSuricataHomeNet_ReloadAndRestartFail(t *testing.T) {
	gw2SkipIfNoSuricataConfig(t)
	gw, _ := samgw2Gateway(t)
	sam := NewSystemAgentManager(gw)
	samgw2Dispatch(t,
		samgw2Rule{needle: "reload suricata", fail: true},
		samgw2Rule{needle: "restart suricata", fail: true},
	)

	err := sam.updateLocalSuricataHomeNet("1.2.3.0/24")
	if err == nil || !strings.Contains(err.Error(), "failed to reload/restart Suricata") {
		t.Fatalf("expected reload/restart failure, got %v", err)
	}
}

func TestGw2SysAgentMgrUpdateLocalSuricataHomeNet_CopyFails(t *testing.T) {
	gw2SkipIfNoSuricataConfig(t)
	gw, _ := samgw2Gateway(t)
	sam := NewSystemAgentManager(gw)
	samgw2Dispatch(t,
		samgw2Rule{needle: "cp", fail: true},
	)

	err := sam.updateLocalSuricataHomeNet("1.2.3.0/24")
	if err == nil || !strings.Contains(err.Error(), "failed to copy config with sudo") {
		t.Fatalf("expected copy failure, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// syncWhitelistToLocalBouncerExcludeCIDRs
// ---------------------------------------------------------------------------

func TestGw2SysAgentMgrSyncWhitelistToLocalBouncerExcludeCIDRs_NoValidCIDRs(t *testing.T) {
	gw, _ := samgw2Gateway(t)
	sam := NewSystemAgentManager(gw)

	entries := []LocalWhitelistEntry{{ID: 1, IPAddress: "", CIDRNotation: ""}}
	if err := sam.syncWhitelistToLocalBouncerExcludeCIDRs(entries); err != nil {
		t.Fatalf("expected nil when no CIDRs to sync, got %v", err)
	}
}

func TestGw2SysAgentMgrSyncWhitelistToLocalBouncerExcludeCIDRs_Success(t *testing.T) {
	if _, err := os.Stat("/etc/crowdsec/bouncers/crowdsec-firewall-bouncer.yaml"); err != nil {
		t.Skip("no local crowdsec-firewall-bouncer.yaml on this host; skipping real-file-backed branch")
	}
	gw, _ := samgw2Gateway(t)
	sam := NewSystemAgentManager(gw)
	samgw2AlwaysOK(t)

	entries := []LocalWhitelistEntry{{ID: 1, CIDRNotation: "10.0.0.0/24"}}
	if err := sam.syncWhitelistToLocalBouncerExcludeCIDRs(entries); err != nil {
		t.Fatalf("syncWhitelistToLocalBouncerExcludeCIDRs: %v", err)
	}
}

func TestGw2SysAgentMgrSyncWhitelistToLocalBouncerExcludeCIDRs_MvFails(t *testing.T) {
	if _, err := os.Stat("/etc/crowdsec/bouncers/crowdsec-firewall-bouncer.yaml"); err != nil {
		t.Skip("no local crowdsec-firewall-bouncer.yaml on this host; skipping real-file-backed branch")
	}
	gw, _ := samgw2Gateway(t)
	sam := NewSystemAgentManager(gw)
	samgw2Dispatch(t,
		samgw2Rule{needle: "mv", fail: true},
	)

	entries := []LocalWhitelistEntry{{ID: 1, CIDRNotation: "10.0.0.0/24"}}
	err := sam.syncWhitelistToLocalBouncerExcludeCIDRs(entries)
	if err == nil || !strings.Contains(err.Error(), "failed to move bouncer config") {
		t.Fatalf("expected mv failure, got %v", err)
	}
}

func TestGw2SysAgentMgrSyncWhitelistToLocalBouncerExcludeCIDRs_RestartFailsIsNonFatal(t *testing.T) {
	if _, err := os.Stat("/etc/crowdsec/bouncers/crowdsec-firewall-bouncer.yaml"); err != nil {
		t.Skip("no local crowdsec-firewall-bouncer.yaml on this host; skipping real-file-backed branch")
	}
	gw, _ := samgw2Gateway(t)
	sam := NewSystemAgentManager(gw)
	samgw2Dispatch(t,
		samgw2Rule{needle: "restart crowdsec-firewall-bouncer", fail: true},
	)

	entries := []LocalWhitelistEntry{{ID: 1, CIDRNotation: "10.0.0.0/24"}}
	if err := sam.syncWhitelistToLocalBouncerExcludeCIDRs(entries); err != nil {
		t.Fatalf("expected restart failure to be non-fatal, got %v", err)
	}
}

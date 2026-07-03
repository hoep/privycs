package main

import (
	"os/exec"
	"strings"
	"testing"
	"time"
)

// ============================================================================
// Coverage tests for cmd/agent/ipsec_namespace_manager.go
//
// The IPSecNamespaceManager shells out almost exclusively through the
// package-level `execCommand` var, so swapping it lets us drive both the
// success and error branches without any real kernel/netns state.
//
// HARD RULE: these swaps are process-global -> NEVER t.Parallel(); ALWAYS
// restore via t.Cleanup.
// ============================================================================

// uc5IpsecNsSwapExec swaps execCommand for the duration of the test.
func uc5IpsecNsSwapExec(t *testing.T, fn func(string, ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// uc5IpsecNsOut returns a command that prints out to stdout and exits 0.
func uc5IpsecNsOut(out string) *exec.Cmd {
	return exec.Command("printf", "%s", out)
}

// uc5IpsecNsOK returns a command that exits 0 with empty output.
func uc5IpsecNsOK() *exec.Cmd {
	return exec.Command("true")
}

// uc5IpsecNsFailOut returns a command that prints out to stdout and exits 1.
func uc5IpsecNsFailOut(out string) *exec.Cmd {
	// out is test-controlled and contains no quotes/backslashes.
	return exec.Command("sh", "-c", "printf '%s' \""+out+"\"; exit 1")
}

// uc5IpsecNsArgsContain reports whether s appears among args.
func uc5IpsecNsArgsContain(args []string, s string) bool {
	for _, a := range args {
		if a == s {
			return true
		}
	}
	return false
}

// uc5IpsecNsNewMgr returns a fresh manager with an isolated allocation map.
func uc5IpsecNsNewMgr() *IPSecNamespaceManager {
	return &IPSecNamespaceManager{allocatedIDs: make(map[int]string)}
}

// ----------------------------------------------------------------------------
// Pure logic
// ----------------------------------------------------------------------------

func TestUc5IpsecNsCalculateVethIPs(t *testing.T) {
	m := uc5IpsecNsNewMgr()
	cases := []struct {
		exitID           int
		host, ns, subnet string
	}{
		{0, "10.202.0.1", "10.202.0.2", "10.202.0.0/30"},
		{1, "10.202.0.5", "10.202.0.6", "10.202.0.4/30"},
		{64, "10.202.1.1", "10.202.1.2", "10.202.1.0/30"},
	}
	for _, c := range cases {
		host, ns, subnet := m.calculateVethIPs(c.exitID)
		if host != c.host || ns != c.ns || subnet != c.subnet {
			t.Fatalf("exitID %d: got (%s,%s,%s) want (%s,%s,%s)",
				c.exitID, host, ns, subnet, c.host, c.ns, c.subnet)
		}
	}
}

func TestUc5IpsecNsNewManagerReturnsGlobal(t *testing.T) {
	if NewIPSecNamespaceManager() != ipsecNSManager {
		t.Fatal("NewIPSecNamespaceManager should return the global instance")
	}
}

// ----------------------------------------------------------------------------
// Namespace existence / listing
// ----------------------------------------------------------------------------

func TestUc5IpsecNsNamespaceExists(t *testing.T) {
	m := uc5IpsecNsNewMgr()

	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5IpsecNsOut("ns-ipsec-alpha (id: 1)\n")
	})
	if !m.NamespaceExists("alpha") {
		t.Fatal("expected alpha namespace to be reported present")
	}
	if m.NamespaceExists("beta") {
		t.Fatal("expected beta namespace to be reported absent")
	}

	// Error branch: ip netns list fails -> not exists.
	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	})
	if m.NamespaceExists("alpha") {
		t.Fatal("failed listing must report namespace absent")
	}
}

func TestUc5IpsecNsListNamespaces(t *testing.T) {
	m := uc5IpsecNsNewMgr()

	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5IpsecNsOut("ns-ipsec-one (id: 1)\nother-ns\nns-ipsec-two (id: 2)\n")
	})
	list, err := m.ListNamespaces()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(list) != 2 || list[0] != "ns-ipsec-one" || list[1] != "ns-ipsec-two" {
		t.Fatalf("unexpected list: %#v", list)
	}

	// Error branch.
	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	})
	if _, err := m.ListNamespaces(); err == nil {
		t.Fatal("expected error from failing ip netns list")
	}
}

// ----------------------------------------------------------------------------
// CreateNamespace
// ----------------------------------------------------------------------------

func TestUc5IpsecNsCreateNamespaceInvalidName(t *testing.T) {
	m := uc5IpsecNsNewMgr()
	if _, err := m.CreateNamespace("bad name!", 1); err == nil {
		t.Fatal("expected invalid-name error")
	}
}

func TestUc5IpsecNsCreateNamespaceAlreadyExists(t *testing.T) {
	m := uc5IpsecNsNewMgr()
	// Every command succeeds; the netns-list output contains the namespace so
	// namespaceExists returns true and we take the "already exists" branch.
	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc5IpsecNsArgsContain(args, "list") {
			return uc5IpsecNsOut("ns-ipsec-existing (id: 3)\n")
		}
		return uc5IpsecNsOK()
	})
	info, err := m.CreateNamespace("existing", 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Name != "ns-ipsec-existing" || info.ExitID != 3 {
		t.Fatalf("unexpected info: %#v", info)
	}
	// isCharonRunningInNamespace ran via `ipsec status` which succeeded -> active.
	if !info.TunnelActive {
		t.Fatal("expected tunnel active when charon status succeeds")
	}
}

func TestUc5IpsecNsCreateNamespaceFullPath(t *testing.T) {
	m := uc5IpsecNsNewMgr()
	// netns list returns empty (namespace absent); everything else succeeds.
	// The veth "link show" check succeeds -> createVethPair short-circuits as
	// "already exists" and returns nil, which keeps the happy path fast.
	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5IpsecNsOK()
	})
	info, err := m.CreateNamespace("fresh", 7)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.VethHost != IPSecVethHostPrefix+"7" || info.VethNS != IPSecVethNSPrefix+"7" {
		t.Fatalf("unexpected veth names: %#v", info)
	}
	if info.Created == 0 {
		t.Fatal("expected Created timestamp to be set")
	}
	if ns := m.allocatedIDs[7]; ns != "ns-ipsec-fresh" {
		t.Fatalf("expected allocation tracked, got %q", ns)
	}
}

func TestUc5IpsecNsCreateNamespaceCreateFails(t *testing.T) {
	m := uc5IpsecNsNewMgr()
	// namespace absent, but `ip netns add` fails.
	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc5IpsecNsArgsContain(args, "add") {
			return uc5IpsecNsFailOut("permission denied")
		}
		return uc5IpsecNsOK()
	})
	if _, err := m.CreateNamespace("failadd", 9); err == nil {
		t.Fatal("expected create-namespace error")
	}
}

// ----------------------------------------------------------------------------
// DeleteNamespace / GetNamespaceInfo
// ----------------------------------------------------------------------------

func TestUc5IpsecNsDeleteNamespaceSuccess(t *testing.T) {
	m := uc5IpsecNsNewMgr()
	m.allocatedIDs[5] = "ns-ipsec-gone"
	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5IpsecNsOK()
	})
	if err := m.DeleteNamespace("gone", 5); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := m.allocatedIDs[5]; ok {
		t.Fatal("expected allocation to be removed")
	}
}

func TestUc5IpsecNsDeleteNamespaceDeleteFails(t *testing.T) {
	m := uc5IpsecNsNewMgr()
	// Only the `ip netns delete` command fails.
	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc5IpsecNsArgsContain(args, "netns") && uc5IpsecNsArgsContain(args, "delete") {
			return uc5IpsecNsFailOut("busy")
		}
		return uc5IpsecNsOK()
	})
	if err := m.DeleteNamespace("busy", 6); err == nil {
		t.Fatal("expected delete-namespace error")
	}
}

func TestUc5IpsecNsGetNamespaceInfo(t *testing.T) {
	m := uc5IpsecNsNewMgr()

	// Present.
	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc5IpsecNsArgsContain(args, "list") {
			return uc5IpsecNsOut("ns-ipsec-info (id: 2)\n")
		}
		return exec.Command("false") // charon status fails -> tunnel inactive
	})
	info, err := m.GetNamespaceInfo("info", 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.TunnelActive {
		t.Fatal("expected tunnel inactive when charon status fails")
	}

	// Absent -> error.
	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5IpsecNsOut("")
	})
	if _, err := m.GetNamespaceInfo("missing", 2); err == nil {
		t.Fatal("expected error for missing namespace")
	}
}

// ----------------------------------------------------------------------------
// ExecInNamespace / timeout
// ----------------------------------------------------------------------------

func TestUc5IpsecNsExecInNamespace(t *testing.T) {
	m := uc5IpsecNsNewMgr()

	if _, err := m.ExecInNamespace("x", nil); err == nil {
		t.Fatal("expected error for empty command")
	}

	// Any command trips security.ValidateArguments: the fixed "netns exec"
	// prefix contains the standalone word "exec", which is a dangerous pattern.
	// This means ExecInNamespace always fails validation before shelling out.
	if _, err := m.ExecInNamespace("x", []string{"ip", "link", "show"}); err == nil {
		t.Fatal("expected argument validation failure from the 'exec' token")
	}
}

func TestUc5IpsecNsExecInNamespaceWithTimeout(t *testing.T) {
	m := uc5IpsecNsNewMgr()

	if _, err := m.ExecInNamespaceWithTimeout("x", nil, time.Second); err == nil {
		t.Fatal("expected error for empty command")
	}

	// A 1ns budget forces the timeout branch (real `ip netns exec` cannot
	// finish that fast). This exercises the select/timeout path directly and
	// does not depend on the swappable exec var.
	if _, err := m.ExecInNamespaceWithTimeout("x", []string{"true"}, time.Nanosecond); err == nil {
		t.Fatal("expected timeout error")
	}
}

// ----------------------------------------------------------------------------
// Internal namespace ops
// ----------------------------------------------------------------------------

func TestUc5IpsecNsCreateNetworkNamespace(t *testing.T) {
	m := uc5IpsecNsNewMgr()

	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5IpsecNsOK()
	})
	if err := m.createNetworkNamespace("ns-ipsec-cnn"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc5IpsecNsArgsContain(args, "add") {
			return uc5IpsecNsFailOut("exists")
		}
		return uc5IpsecNsOK()
	})
	if err := m.createNetworkNamespace("ns-ipsec-cnn"); err == nil {
		t.Fatal("expected add error")
	}
}

func TestUc5IpsecNsDeleteNetworkNamespace(t *testing.T) {
	m := uc5IpsecNsNewMgr()

	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5IpsecNsOK()
	})
	if err := m.deleteNetworkNamespace("ns-ipsec-dnn"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5IpsecNsFailOut("no such")
	})
	if err := m.deleteNetworkNamespace("ns-ipsec-dnn"); err == nil {
		t.Fatal("expected delete error")
	}
}

// ----------------------------------------------------------------------------
// Veth pair
// ----------------------------------------------------------------------------

func TestUc5IpsecNsCreateVethPairAlreadyExists(t *testing.T) {
	m := uc5IpsecNsNewMgr()
	// `ip link show <veth>` succeeds -> function short-circuits.
	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5IpsecNsOK()
	})
	if err := m.createVethPair("ns-ipsec-v", "vi0-1", "vi1-1", "10.202.0.1", "10.202.0.2"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUc5IpsecNsCreateVethPairFull(t *testing.T) {
	m := uc5IpsecNsNewMgr()
	// `ip link show` fails -> proceed to build; all subsequent commands succeed.
	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc5IpsecNsArgsContain(args, "show") {
			return exec.Command("false")
		}
		return uc5IpsecNsOK()
	})
	if err := m.createVethPair("ns-ipsec-v", "vi0-2", "vi1-2", "10.202.0.5", "10.202.0.6"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUc5IpsecNsCreateVethPairAddFails(t *testing.T) {
	m := uc5IpsecNsNewMgr()
	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc5IpsecNsArgsContain(args, "show") {
			return exec.Command("false")
		}
		if uc5IpsecNsArgsContain(args, "add") {
			return uc5IpsecNsFailOut("cannot create")
		}
		return uc5IpsecNsOK()
	})
	if err := m.createVethPair("ns-ipsec-v", "vi0-3", "vi1-3", "10.202.0.9", "10.202.0.10"); err == nil {
		t.Fatal("expected veth add error")
	}
}

func TestUc5IpsecNsDeleteVethPair(t *testing.T) {
	m := uc5IpsecNsNewMgr()

	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5IpsecNsOK()
	})
	if err := m.deleteVethPair("vi0-1"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// "Cannot find device" is treated as already-deleted -> nil.
	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5IpsecNsFailOut("Cannot find device")
	})
	if err := m.deleteVethPair("vi0-1"); err != nil {
		t.Fatalf("expected nil for missing device, got %v", err)
	}

	// Other error surfaces.
	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5IpsecNsFailOut("operation not permitted")
	})
	if err := m.deleteVethPair("vi0-1"); err == nil {
		t.Fatal("expected delete error")
	}
}

func TestUc5IpsecNsSetupNamespaceRouting(t *testing.T) {
	m := uc5IpsecNsNewMgr()

	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5IpsecNsOK()
	})
	if err := m.setupNamespaceRouting("ns-ipsec-r", "vi1-1", "10.202.0.1"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// "File exists" is tolerated.
	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5IpsecNsFailOut("RTNETLINK answers: File exists")
	})
	if err := m.setupNamespaceRouting("ns-ipsec-r", "vi1-1", "10.202.0.1"); err != nil {
		t.Fatalf("expected nil for existing route, got %v", err)
	}

	// Other error surfaces.
	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5IpsecNsFailOut("network unreachable")
	})
	if err := m.setupNamespaceRouting("ns-ipsec-r", "vi1-1", "10.202.0.1"); err == nil {
		t.Fatal("expected routing error")
	}
}

// ----------------------------------------------------------------------------
// Charon management
// ----------------------------------------------------------------------------

func TestUc5IpsecNsIsCharonRunning(t *testing.T) {
	m := uc5IpsecNsNewMgr()

	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5IpsecNsOK()
	})
	if !m.isCharonRunningInNamespace("ns-ipsec-c") {
		t.Fatal("expected running when status succeeds")
	}

	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	})
	if m.isCharonRunningInNamespace("ns-ipsec-c") {
		t.Fatal("expected not-running when status fails")
	}
}

func TestUc5IpsecNsStartCharonAlreadyRunning(t *testing.T) {
	m := uc5IpsecNsNewMgr()
	// `ipsec status` succeeds -> already running -> early return (no sleep).
	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5IpsecNsOK()
	})
	if err := m.StartCharonInNamespace("running", ""); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUc5IpsecNsStopCharon(t *testing.T) {
	m := uc5IpsecNsNewMgr()

	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5IpsecNsOK()
	})
	if err := m.stopCharonInNamespace("ns-ipsec-s"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// "not running" tolerated.
	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5IpsecNsFailOut("Starter is not running")
	})
	if err := m.stopCharonInNamespace("ns-ipsec-s"); err != nil {
		t.Fatalf("expected nil when not running, got %v", err)
	}

	// Other error surfaces.
	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5IpsecNsFailOut("fatal")
	})
	if err := m.stopCharonInNamespace("ns-ipsec-s"); err == nil {
		t.Fatal("expected stop error")
	}
}

func TestUc5IpsecNsInitiateConnection(t *testing.T) {
	m := uc5IpsecNsNewMgr()

	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5IpsecNsOK()
	})
	if err := m.InitiateConnectionInNamespace("e", "conn", 30); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5IpsecNsFailOut("no such connection")
	})
	if err := m.InitiateConnectionInNamespace("e", "conn", 0); err == nil {
		t.Fatal("expected initiate error")
	}
}

func TestUc5IpsecNsTerminateConnection(t *testing.T) {
	m := uc5IpsecNsNewMgr()

	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5IpsecNsOK()
	})
	if err := m.TerminateConnectionInNamespace("e", "conn"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5IpsecNsFailOut("no such connection")
	})
	if err := m.TerminateConnectionInNamespace("e", "conn"); err == nil {
		t.Fatal("expected terminate error")
	}
}

func TestUc5IpsecNsGetSAStatus(t *testing.T) {
	m := uc5IpsecNsNewMgr()
	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5IpsecNsOut("ike-conn: ESTABLISHED")
	})
	out, err := m.GetSAStatusInNamespace("e")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(string(out), "ESTABLISHED") {
		t.Fatalf("unexpected SA output: %s", out)
	}
}

// ----------------------------------------------------------------------------
// Firewall / routing (Run() errors are all swallowed -> just drive coverage)
// ----------------------------------------------------------------------------

func TestUc5IpsecNsFirewallRules(t *testing.T) {
	m := uc5IpsecNsNewMgr()
	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5IpsecNsOK()
	})
	if err := m.SetupFirewallRules("fw", 4); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := m.cleanupFirewallRules("ns-ipsec-fw", 4); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUc5IpsecNsSetupClientRouting(t *testing.T) {
	m := uc5IpsecNsNewMgr()

	// Success.
	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5IpsecNsOK()
	})
	if err := m.SetupClientRouting("e", 1, "10.0.0.5", 200); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// "File exists" on both route and rule -> tolerated.
	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5IpsecNsFailOut("RTNETLINK answers: File exists")
	})
	if err := m.SetupClientRouting("e", 1, "10.0.0.5", 200); err != nil {
		t.Fatalf("expected nil for existing route/rule, got %v", err)
	}

	// Route add hard error.
	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5IpsecNsFailOut("permission denied")
	})
	if err := m.SetupClientRouting("e", 1, "10.0.0.5", 200); err == nil {
		t.Fatal("expected route error")
	}
}

func TestUc5IpsecNsRemoveClientRouting(t *testing.T) {
	m := uc5IpsecNsNewMgr()
	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5IpsecNsOK()
	})
	if err := m.RemoveClientRouting("10.0.0.5", 200); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

// ----------------------------------------------------------------------------
// Health check / external IP
// ----------------------------------------------------------------------------

func TestUc5IpsecNsCheckHealthMissing(t *testing.T) {
	m := uc5IpsecNsNewMgr()
	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5IpsecNsOut("") // netns list empty -> namespace missing
	})
	ok, msg := m.CheckNamespaceHealth("nope")
	if ok || msg != "namespace does not exist" {
		t.Fatalf("unexpected: ok=%v msg=%q", ok, msg)
	}
}

func TestUc5IpsecNsCheckHealthHealthy(t *testing.T) {
	m := uc5IpsecNsNewMgr()
	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case uc5IpsecNsArgsContain(args, "list"):
			return uc5IpsecNsOut("ns-ipsec-hc (id: 1)\n")
		case uc5IpsecNsArgsContain(args, "--list-sas"):
			return uc5IpsecNsOut("conn: ESTABLISHED")
		default:
			// ping and ipsec status both succeed.
			return uc5IpsecNsOK()
		}
	})
	ok, msg := m.CheckNamespaceHealth("hc")
	if !ok || msg != "healthy" {
		t.Fatalf("expected healthy, got ok=%v msg=%q", ok, msg)
	}
}

func TestUc5IpsecNsCheckHealthNoSA(t *testing.T) {
	m := uc5IpsecNsNewMgr()
	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case uc5IpsecNsArgsContain(args, "list"):
			return uc5IpsecNsOut("ns-ipsec-hc (id: 1)\n")
		case uc5IpsecNsArgsContain(args, "--list-sas"):
			return uc5IpsecNsOut("no matching SAs")
		default:
			return uc5IpsecNsOK()
		}
	})
	ok, msg := m.CheckNamespaceHealth("hc")
	if ok || msg != "no established SA" {
		t.Fatalf("expected no-SA result, got ok=%v msg=%q", ok, msg)
	}
}

func TestUc5IpsecNsCheckHealthNoNetwork(t *testing.T) {
	m := uc5IpsecNsNewMgr()
	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc5IpsecNsArgsContain(args, "list") {
			return uc5IpsecNsOut("ns-ipsec-hc (id: 1)\n")
		}
		// ping fails.
		return exec.Command("false")
	})
	ok, msg := m.CheckNamespaceHealth("hc")
	if ok || msg != "cannot reach external network" {
		t.Fatalf("expected network failure, got ok=%v msg=%q", ok, msg)
	}
}

func TestUc5IpsecNsGetExternalIP(t *testing.T) {
	m := uc5IpsecNsNewMgr()

	// Primary curl succeeds with a valid IP.
	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5IpsecNsOut("203.0.113.7\n")
	})
	ip, err := m.GetExternalIP("e")
	if err != nil || ip != "203.0.113.7" {
		t.Fatalf("unexpected: ip=%q err=%v", ip, err)
	}

	// Primary fails, fallback (ifconfig.me) succeeds.
	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc5IpsecNsArgsContain(args, "https://api.ipify.org") {
			return exec.Command("false")
		}
		return uc5IpsecNsOut("198.51.100.9")
	})
	ip, err = m.GetExternalIP("e")
	if err != nil || ip != "198.51.100.9" {
		t.Fatalf("unexpected fallback: ip=%q err=%v", ip, err)
	}

	// Invalid IP response -> error.
	uc5IpsecNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5IpsecNsOut("not-an-ip")
	})
	if _, err := m.GetExternalIP("e"); err == nil {
		t.Fatal("expected invalid-IP error")
	}
}

// ----------------------------------------------------------------------------
// Config file management
// ----------------------------------------------------------------------------

func TestUc5IpsecNsWriteConfigNilConfig(t *testing.T) {
	m := uc5IpsecNsNewMgr()
	if _, err := m.WriteConfigInNamespace("e", "cfg", nil); err == nil {
		t.Fatal("expected error for nil config")
	}
}

func TestUc5IpsecNsDeleteConfigMissing(t *testing.T) {
	m := uc5IpsecNsNewMgr()
	// A config that does not exist -> os.IsNotExist -> nil.
	if err := m.DeleteConfigInNamespace("uc5-nonexistent-config-xyz"); err != nil {
		t.Fatalf("expected nil for missing config, got %v", err)
	}
}

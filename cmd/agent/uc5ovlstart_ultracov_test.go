package main

import (
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// ---------------------------------------------------------------------------
// Helpers (all prefixed Uc5OvlStart to avoid collisions with sibling tests)
// ---------------------------------------------------------------------------

// Uc5OvlStartOk returns a *exec.Cmd whose Run/Output/CombinedOutput succeed and
// emit the given string on stdout.
func Uc5OvlStartOk(out string) *exec.Cmd {
	return exec.Command("printf", "%s", out)
}

// Uc5OvlStartFail returns a *exec.Cmd that always exits non-zero.
func Uc5OvlStartFail() *exec.Cmd {
	return exec.Command("false")
}

// Uc5OvlStartSetExec swaps the package-global execCommand and restores it on
// cleanup. NEVER use with t.Parallel() — the swap is process-global.
func Uc5OvlStartSetExec(t *testing.T, fn func(name string, args ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// Uc5OvlStartDispatch installs a dispatching execCommand mock keyed on the
// joined command line.
func Uc5OvlStartDispatch(t *testing.T, route func(joined string) *exec.Cmd) {
	t.Helper()
	Uc5OvlStartSetExec(t, func(name string, args ...string) *exec.Cmd {
		joined := name + " " + strings.Join(args, " ")
		return route(joined)
	})
}

func Uc5OvlStartNewManager(t *testing.T) *OverlayStartupManager {
	t.Helper()
	state := NewOverlayState("uc5-agent")
	m := NewOverlayStartupManager(state, nil)
	// Make retries fast for error-path exercises.
	m.maxRetries = 1
	m.retryDelay = 0
	return m
}

// ---------------------------------------------------------------------------
// Pure helpers
// ---------------------------------------------------------------------------

func TestUc5OvlStartIpToNetwork(t *testing.T) {
	if got := ipToNetwork("10.200.108.17/28"); got != "10.200.108.16/28" {
		t.Fatalf("ipToNetwork: got %q", got)
	}
	if got := ipToNetwork("not-a-cidr"); got != "" {
		t.Fatalf("ipToNetwork invalid: expected empty, got %q", got)
	}
	if got := ipToNetwork("192.168.5.9/24"); got != "192.168.5.0/24" {
		t.Fatalf("ipToNetwork /24: got %q", got)
	}
}

func TestUc5OvlStartGenerateConfigFromState(t *testing.T) {
	m := Uc5OvlStartNewManager(t)

	// Full entry with subnet, endpoint, PSK and keepalive.
	full := &OverlayNamespaceEntry{
		PeerName:      "PEERA",
		PeerID:        777,
		PrivateKey:    "priv",
		PublicKey:     "pub",
		Endpoint:      "1.2.3.4:51820",
		AllowedIPs:    "0.0.0.0/0",
		PresharedKey:  "psk",
		Keepalive:     25,
		WGInterfaceIP: "192.168.9.140/24",
	}
	cfg := m.generateConfigFromState(full, "10.200.108.0/28")
	for _, want := range []string{
		"PrivateKey = priv",
		"Address = 192.168.9.140/24",
		"PublicKey = pub",
		"PresharedKey = psk",
		"Endpoint = 1.2.3.4:51820",
		"AllowedIPs = 0.0.0.0/0",
		"PersistentKeepalive = 25",
		"PostUp = ip route add 1.2.3.4 via 10.200.108.1 dev v1-777",
		"PreDown = ip route del 1.2.3.4",
	} {
		if !strings.Contains(cfg, want) {
			t.Fatalf("generateConfigFromState missing %q in:\n%s", want, cfg)
		}
	}

	// Minimal entry: no subnet, no PSK, no keepalive, no wg interface IP.
	min := &OverlayNamespaceEntry{
		PeerName:   "PEERB",
		PeerID:     1,
		PrivateKey: "p2",
		PublicKey:  "pub2",
		Endpoint:   "",
		AllowedIPs: "10.0.0.0/8",
	}
	cfg2 := m.generateConfigFromState(min, "")
	if strings.Contains(cfg2, "PostUp") {
		t.Fatalf("minimal config should not contain PostUp:\n%s", cfg2)
	}
	if strings.Contains(cfg2, "PresharedKey") {
		t.Fatalf("minimal config should not contain PresharedKey:\n%s", cfg2)
	}
	if !strings.Contains(cfg2, "AllowedIPs = 10.0.0.0/8") {
		t.Fatalf("minimal config missing AllowedIPs:\n%s", cfg2)
	}
}

// ---------------------------------------------------------------------------
// exec-driven parsers
// ---------------------------------------------------------------------------

func TestUc5OvlStartGetRunningVethSubnet(t *testing.T) {
	m := Uc5OvlStartNewManager(t)

	// Success: parse inet line -> network address.
	Uc5OvlStartSetExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc5OvlStartOk("2: v0-83239: <BROADCAST> mtu 1500\n    inet 10.200.108.17/28 scope global v0-83239\n")
	})
	if got := m.getRunningVethSubnet("PEER", 83239); got != "10.200.108.16/28" {
		t.Fatalf("getRunningVethSubnet: got %q", got)
	}

	// Error: command fails -> empty.
	Uc5OvlStartSetExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc5OvlStartFail()
	})
	if got := m.getRunningVethSubnet("PEER", 83239); got != "" {
		t.Fatalf("getRunningVethSubnet error: expected empty, got %q", got)
	}

	// No inet line -> empty.
	Uc5OvlStartSetExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc5OvlStartOk("2: v0-1: <BROADCAST> mtu 1500\n")
	})
	if got := m.getRunningVethSubnet("PEER", 1); got != "" {
		t.Fatalf("getRunningVethSubnet no-inet: expected empty, got %q", got)
	}
}

func TestUc5OvlStartGetPeerIDFromNamespace(t *testing.T) {
	m := Uc5OvlStartNewManager(t)

	// v1-<id>@ifX form.
	Uc5OvlStartSetExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc5OvlStartOk("1: lo: <LOOPBACK> mtu 65536\n5: v1-777@if4: <BROADCAST> mtu 1500\n")
	})
	if got := m.getPeerIDFromNamespace("PEER"); got != 777 {
		t.Fatalf("getPeerIDFromNamespace @-form: got %d", got)
	}

	// v1-<id>: form without @.
	Uc5OvlStartSetExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc5OvlStartOk("5: v1-888: <BROADCAST> mtu 1500\n")
	})
	if got := m.getPeerIDFromNamespace("PEER"); got != 888 {
		t.Fatalf("getPeerIDFromNamespace plain-form: got %d", got)
	}

	// Command error -> 0.
	Uc5OvlStartSetExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc5OvlStartFail()
	})
	if got := m.getPeerIDFromNamespace("PEER"); got != 0 {
		t.Fatalf("getPeerIDFromNamespace error: got %d", got)
	}

	// No v1- interface -> 0.
	Uc5OvlStartSetExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc5OvlStartOk("1: lo: <LOOPBACK> mtu 65536\n")
	})
	if got := m.getPeerIDFromNamespace("PEER"); got != 0 {
		t.Fatalf("getPeerIDFromNamespace no-veth: got %d", got)
	}
}

func TestUc5OvlStartDestroyNamespace(t *testing.T) {
	m := Uc5OvlStartNewManager(t)
	m.state.SetNamespace(&OverlayNamespaceEntry{PeerName: "PEER", PeerID: 42, Status: "active"})

	Uc5OvlStartSetExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc5OvlStartOk("")
	})
	m.destroyNamespace("PEER")

	entry, ok := m.state.GetNamespace("PEER")
	if !ok || entry.Status != "inactive" {
		t.Fatalf("destroyNamespace should set status inactive, got %+v", entry)
	}

	// Also exercise the branch where the namespace is not in state.
	m.destroyNamespace("GHOST")
}

// ---------------------------------------------------------------------------
// startNamespace error branches (no writes to /etc/wireguard)
// ---------------------------------------------------------------------------

func TestUc5OvlStartStartNamespaceEmptySubnet(t *testing.T) {
	m := Uc5OvlStartNewManager(t)
	entry := &OverlayNamespaceEntry{PeerName: "NOSUBNET", PeerID: 5, VethSubnet: ""}
	m.state.SetNamespace(entry)

	Uc5OvlStartSetExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc5OvlStartFail() // must not be reached
	})
	err := m.startNamespace(entry)
	if err == nil || !strings.Contains(err.Error(), "no Gateway subnet") {
		t.Fatalf("expected no-subnet error, got %v", err)
	}
}

func TestUc5OvlStartStartNamespaceMissingConfigNoKeys(t *testing.T) {
	m := Uc5OvlStartNewManager(t)
	// VethSubnet set, but no WG key data and config file (almost certainly)
	// absent under /etc/wireguard -> "state lacks WG config data" error before
	// any file write.
	entry := &OverlayNamespaceEntry{
		PeerName:   "uc5-no-such-peer-xyz",
		PeerID:     999123,
		VethSubnet: "10.200.200.0/28",
	}
	m.state.SetNamespace(entry)

	Uc5OvlStartSetExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc5OvlStartFail() // must not be reached before the key check
	})
	err := m.startNamespace(entry)
	if err == nil || !strings.Contains(err.Error(), "state lacks WG config data") {
		t.Fatalf("expected missing-config error, got %v", err)
	}
}

func TestUc5OvlStartStartNamespaceWithRetryError(t *testing.T) {
	m := Uc5OvlStartNewManager(t)
	m.maxRetries = 2
	m.retryDelay = time.Millisecond
	entry := &OverlayNamespaceEntry{PeerName: "RETRY", PeerID: 7, VethSubnet: ""}
	m.state.SetNamespace(entry)

	Uc5OvlStartSetExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc5OvlStartFail()
	})
	err := m.startNamespaceWithRetry(context.Background(), entry)
	if err == nil || !strings.Contains(err.Error(), "failed after") {
		t.Fatalf("expected retry failure, got %v", err)
	}
}

func TestUc5OvlStartStartNamespaceWithRetryCanceled(t *testing.T) {
	m := Uc5OvlStartNewManager(t)
	entry := &OverlayNamespaceEntry{PeerName: "CANCEL", PeerID: 8, VethSubnet: ""}
	m.state.SetNamespace(entry)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := m.startNamespaceWithRetry(ctx, entry); err == nil {
		t.Fatalf("expected context cancellation error")
	}
}

// ---------------------------------------------------------------------------
// Deactivate / Activate / Sync / Status
// ---------------------------------------------------------------------------

func TestUc5OvlStartDeactivateNamespace(t *testing.T) {
	// Case 1: not in state, not running -> nil, no cleanup.
	m := Uc5OvlStartNewManager(t)
	Uc5OvlStartSetExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc5OvlStartOk("") // netns list empty -> not running
	})
	if err := m.DeactivateNamespace("absent", true); err != nil {
		t.Fatalf("deactivate absent: %v", err)
	}

	// Case 2: in state, removeAutostart=true -> cleanup + remove.
	m2 := Uc5OvlStartNewManager(t)
	m2.state.SetNamespace(&OverlayNamespaceEntry{PeerName: "P2", PeerID: 2, Status: "active"})
	Uc5OvlStartSetExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc5OvlStartOk("")
	})
	if err := m2.DeactivateNamespace("P2", true); err != nil {
		t.Fatalf("deactivate P2: %v", err)
	}
	if _, ok := m2.state.GetNamespace("P2"); ok {
		t.Fatalf("P2 should be removed from state")
	}

	// Case 3: in state, removeAutostart=false -> status inactive, autostart off.
	m3 := Uc5OvlStartNewManager(t)
	m3.state.SetNamespace(&OverlayNamespaceEntry{PeerName: "P3", PeerID: 3, Status: "active", Autostart: true})
	Uc5OvlStartSetExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc5OvlStartOk("")
	})
	if err := m3.DeactivateNamespace("P3", false); err != nil {
		t.Fatalf("deactivate P3: %v", err)
	}
	e, ok := m3.state.GetNamespace("P3")
	if !ok || e.Status != "inactive" || e.Autostart {
		t.Fatalf("P3 expected inactive/no-autostart, got %+v", e)
	}
}

func TestUc5OvlStartActivateNamespaceAlreadyRunning(t *testing.T) {
	m := Uc5OvlStartNewManager(t)
	m.state.SetNamespace(&OverlayNamespaceEntry{PeerName: "AR", PeerID: 11, Status: "active"})

	// Every command returns output containing the namespace so IsNamespaceRunning
	// is true and wgShowInterface succeeds -> "already running" early return, no
	// config file writes.
	Uc5OvlStartSetExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc5OvlStartOk("ns-AR interface: AR")
	})
	err := m.ActivateNamespace(context.Background(), "AR", 11, 3, "[Interface]\nPrivateKey=x\n", true)
	if err != nil {
		t.Fatalf("ActivateNamespace already-running: %v", err)
	}
	e, _ := m.state.GetNamespace("AR")
	if !e.Autostart {
		t.Fatalf("expected autostart updated to true")
	}
}

func TestUc5OvlStartSyncWithGatewayAndCleanup(t *testing.T) {
	// Orphan present: running returns ns-ORPHAN which is not in validPeerNames.
	m := Uc5OvlStartNewManager(t)
	m.state.SetNamespace(&OverlayNamespaceEntry{PeerName: "VALID", PeerID: 1, Status: "inactive"})

	Uc5OvlStartDispatch(t, func(joined string) *exec.Cmd {
		switch {
		case strings.Contains(joined, "netns list"):
			return Uc5OvlStartOk("ns-ORPHAN (id: 0)\nns-VALID (id: 1)\n")
		case strings.Contains(joined, "wg show") || strings.Contains(joined, "awg show"):
			return Uc5OvlStartOk("interface: x")
		default:
			return Uc5OvlStartOk("")
		}
	})

	err := m.SyncWithGatewayAndCleanup(context.Background(), []string{"VALID"})
	if err != nil {
		t.Fatalf("SyncWithGatewayAndCleanup: %v", err)
	}
	// ORPHAN must be gone; VALID must have an updated status.
	if _, ok := m.state.GetNamespace("ORPHAN"); ok {
		t.Fatalf("ORPHAN should have been removed")
	}
	if e, ok := m.state.GetNamespace("VALID"); !ok || e.Status == "" {
		t.Fatalf("VALID status not updated: %+v", e)
	}
}

func TestUc5OvlStartSyncWithGatewayListError(t *testing.T) {
	m := Uc5OvlStartNewManager(t)
	Uc5OvlStartSetExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc5OvlStartFail()
	})
	if err := m.SyncWithGatewayAndCleanup(context.Background(), nil); err == nil {
		t.Fatalf("expected error when listing namespaces fails")
	}
}

func TestUc5OvlStartGetStatus(t *testing.T) {
	m := Uc5OvlStartNewManager(t)
	m.state.SetNamespace(&OverlayNamespaceEntry{
		PeerName:   "S1",
		PeerID:     1,
		Autostart:  true,
		ConfigHash: "abc",
		LastError:  "",
		RetryCount: 0,
	})
	Uc5OvlStartSetExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc5OvlStartOk("") // not running
	})
	statuses := m.GetStatus()
	if len(statuses) != 1 {
		t.Fatalf("expected 1 status, got %d", len(statuses))
	}
	if statuses[0]["autostart"] != true {
		t.Fatalf("expected autostart in status: %+v", statuses[0])
	}
	if statuses[0]["config_hash"] != "abc" {
		t.Fatalf("expected config_hash in status: %+v", statuses[0])
	}
}

// ---------------------------------------------------------------------------
// Full startup sequence (dispatch mocks)
// ---------------------------------------------------------------------------

func TestUc5OvlStartRunStartupSequenceEmpty(t *testing.T) {
	m := Uc5OvlStartNewManager(t)
	m.state.MarkConfigSyncDone() // don't block on WaitForConfigSync

	Uc5OvlStartSetExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc5OvlStartOk("") // no running namespaces, empty state
	})
	if err := m.RunStartupSequence(context.Background()); err != nil {
		t.Fatalf("RunStartupSequence empty: %v", err)
	}
	if !m.state.WaitForStartup(time.Second) {
		t.Fatalf("startup should be marked done")
	}
	// Second run: startedOnce true, re-run branch.
	if err := m.RunStartupSequence(context.Background()); err != nil {
		t.Fatalf("RunStartupSequence re-run: %v", err)
	}
}

func TestUc5OvlStartRunStartupSequenceSubnetMismatch(t *testing.T) {
	m := Uc5OvlStartNewManager(t)
	m.state.MarkConfigSyncDone()
	// Autostart entry, running, with a VethSubnet that mismatches the "actual"
	// subnet reported by the system -> triggers destroy + NeedStart requeue.
	m.state.SetNamespace(&OverlayNamespaceEntry{
		PeerName:   "PEER",
		PeerID:     777,
		Autostart:  true,
		VethSubnet: "10.200.108.0/28",
	})

	Uc5OvlStartDispatch(t, func(joined string) *exec.Cmd {
		switch {
		case strings.Contains(joined, "netns list"):
			return Uc5OvlStartOk("ns-PEER (id: 0)\n")
		case strings.Contains(joined, "-4 addr show"):
			// actual network 10.200.99.16/28 != expected 10.200.108.0/28
			return Uc5OvlStartOk("    inet 10.200.99.17/28 scope global v0-777\n")
		case strings.Contains(joined, "wg show") || strings.Contains(joined, "awg show"):
			return Uc5OvlStartOk("interface: PEER")
		default:
			return Uc5OvlStartOk("")
		}
	})

	if err := m.RunStartupSequence(context.Background()); err != nil {
		t.Fatalf("RunStartupSequence mismatch: %v", err)
	}
	// startNamespace fails (no key data / config), so status ends up "error".
	e, _ := m.state.GetNamespace("PEER")
	if e.Status != "error" {
		t.Fatalf("expected status error after failed restart, got %q", e.Status)
	}
}

func TestUc5OvlStartRunStartupSequenceActiveAndGhost(t *testing.T) {
	m := Uc5OvlStartNewManager(t)
	m.state.MarkConfigSyncDone()
	// In-state namespace whose actual subnet matches -> active branch +
	// ensureEndpointRouteForRunningNamespace.
	m.state.SetNamespace(&OverlayNamespaceEntry{
		PeerName:   "MATCH",
		PeerID:     555,
		Autostart:  true,
		VethSubnet: "10.200.50.16/28",
	})

	Uc5OvlStartDispatch(t, func(joined string) *exec.Cmd {
		switch {
		case strings.Contains(joined, "netns list"):
			return Uc5OvlStartOk("ns-MATCH (id: 0)\n")
		case strings.Contains(joined, "-4 addr show"):
			return Uc5OvlStartOk("    inet 10.200.50.17/28 scope global v0-555\n")
		case strings.Contains(joined, "wg show") || strings.Contains(joined, "awg show"):
			return Uc5OvlStartOk("interface: MATCH")
		default:
			return Uc5OvlStartOk("")
		}
	})

	if err := m.RunStartupSequence(context.Background()); err != nil {
		t.Fatalf("RunStartupSequence active: %v", err)
	}
	e, _ := m.state.GetNamespace("MATCH")
	if e.Status != "active" {
		t.Fatalf("expected active status, got %q", e.Status)
	}
}

func TestUc5OvlStartRunStartupSequenceOrphanGhost(t *testing.T) {
	m := Uc5OvlStartNewManager(t)
	m.state.MarkConfigSyncDone()
	// No state entry, but a namespace is running -> getPeerIDFromNamespace path
	// + endpoint route setup for an unknown (orphan) namespace.
	Uc5OvlStartDispatch(t, func(joined string) *exec.Cmd {
		switch {
		case strings.Contains(joined, "netns list"):
			return Uc5OvlStartOk("ns-GHOST (id: 0)\n")
		case strings.Contains(joined, "-o link show"):
			return Uc5OvlStartOk("5: v1-321@if4: <BROADCAST> mtu 1500\n")
		case strings.Contains(joined, "wg show") || strings.Contains(joined, "awg show"):
			return Uc5OvlStartOk("interface: GHOST")
		default:
			return Uc5OvlStartOk("")
		}
	})

	if err := m.RunStartupSequence(context.Background()); err != nil {
		t.Fatalf("RunStartupSequence orphan-ghost: %v", err)
	}
}

func TestUc5OvlStartNewOverlayStartupManager(t *testing.T) {
	state := NewOverlayState("uc5")
	m := NewOverlayStartupManager(state, nil)
	if m.state != state {
		t.Fatalf("state not wired")
	}
	if m.maxRetries != maxRetryCount {
		t.Fatalf("maxRetries default wrong: %d", m.maxRetries)
	}
	if m.retryDelay != retryDelaySeconds*time.Second {
		t.Fatalf("retryDelay default wrong: %v", m.retryDelay)
	}
}

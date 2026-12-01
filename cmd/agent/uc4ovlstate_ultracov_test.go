package main

// Coverage for cmd/agent/overlay_state.go.
//
// The exec/file primitives (execCommand, etc.) are swappable package-level
// vars. These tests swap them to drive the shell-out and parsing paths of the
// overlay-state functions without needing real netns / kernel state.
//
// CRITICAL: swaps mutate process-global vars, so NO t.Parallel() anywhere, and
// every swap is restored via t.Cleanup.

import (
	"os/exec"
	"testing"
	"time"
)

// Uc4OvlStateOKCmd returns an exec.Cmd that exits 0 and prints out on stdout.
func Uc4OvlStateOKCmd(out string) *exec.Cmd {
	return exec.Command("printf", "%s", out)
}

// Uc4OvlStateFailCmd returns an exec.Cmd that exits non-zero.
func Uc4OvlStateFailCmd() *exec.Cmd {
	return exec.Command("false")
}

// Uc4OvlStateSwapExec swaps execCommand to a constant factory and restores it.
func Uc4OvlStateSwapExec(t *testing.T, factory func(name string, args ...string) *exec.Cmd) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = factory
}

// ---------------------------------------------------------------------------
// Pure state-manager logic
// ---------------------------------------------------------------------------

func Uc4OvlStateTestNewAndLoadSave(t *testing.T) {
	s := NewOverlayState("agent-123")
	if s.AgentID != "agent-123" {
		t.Fatalf("agent id not set: %q", s.AgentID)
	}
	if s.Namespaces == nil {
		t.Fatal("namespaces map nil")
	}
	if err := s.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := s.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if s.UpdatedAt.IsZero() {
		t.Fatal("Save should set UpdatedAt")
	}
}

func Uc4OvlStateTestConfigSyncSignals(t *testing.T) {
	s := NewOverlayState("a")
	if s.WaitForConfigSync(10 * time.Millisecond) {
		t.Fatal("config sync should not be done yet")
	}
	s.MarkConfigSyncDone()
	s.MarkConfigSyncDone() // idempotent
	if !s.WaitForConfigSync(time.Second) {
		t.Fatal("config sync should be done")
	}
}

func Uc4OvlStateTestStartupSignals(t *testing.T) {
	s := NewOverlayState("a")
	if s.WaitForStartup(10 * time.Millisecond) {
		t.Fatal("startup should not be done yet")
	}
	s.MarkStartupDone()
	s.MarkStartupDone() // idempotent
	if !s.WaitForStartup(time.Second) {
		t.Fatal("startup should be done")
	}
}

func Uc4OvlStateTestSetNamespaceMerge(t *testing.T) {
	s := NewOverlayState("a")

	// Insert new.
	s.SetNamespace(&OverlayNamespaceEntry{
		PeerName:   "peerA",
		PeerID:     7,
		VethSubnet: "10.1.2.0/28",
		PublicKey:  "PUB",
		Endpoint:   "1.2.3.4:51820",
		Status:     "active",
		Autostart:  true,
	})
	e, ok := s.GetNamespace("peerA")
	if !ok || e.PeerID != 7 || e.VethSubnet != "10.1.2.0/28" {
		t.Fatalf("insert failed: %+v", e)
	}

	// Update with EMPTY gateway fields must NOT clobber existing values.
	s.SetNamespace(&OverlayNamespaceEntry{
		PeerName:  "peerA",
		Status:    "error",
		LastError: "boom",
		// VethSubnet/PublicKey/Endpoint empty on purpose
	})
	e, _ = s.GetNamespace("peerA")
	if e.VethSubnet != "10.1.2.0/28" || e.PublicKey != "PUB" || e.Endpoint != "1.2.3.4:51820" {
		t.Fatalf("empty update clobbered gateway fields: %+v", e)
	}
	if e.Status != "error" || e.LastError != "boom" {
		t.Fatalf("lifecycle fields not merged: %+v", e)
	}

	// Update with all meaningful fields to hit every non-empty branch.
	s.SetNamespace(&OverlayNamespaceEntry{
		PeerName:      "peerA",
		PeerID:        9,
		InterfaceID:   3,
		ConfigHash:    "hash",
		Status:        "active",
		LastStart:     time.Now(),
		LastError:     "e2",
		RetryCount:    2,
		VethSubnet:    "10.9.9.0/28",
		PublicKey:     "PUB2",
		Endpoint:      "5.6.7.8:51820",
		AllowedIPs:    "0.0.0.0/0",
		PresharedKey:  "PSK",
		PrivateKey:    "PRIV",
		Keepalive:     25,
		WGInterfaceIP: "192.168.9.1/24",
		Autostart:     false,
	})
	e, _ = s.GetNamespace("peerA")
	if e.PeerID != 9 || e.InterfaceID != 3 || e.Keepalive != 25 || e.WGInterfaceIP != "192.168.9.1/24" {
		t.Fatalf("full merge failed: %+v", e)
	}
	if e.RetryCount != 2 || e.PresharedKey != "PSK" || e.PrivateKey != "PRIV" || e.AllowedIPs != "0.0.0.0/0" {
		t.Fatalf("full merge missed fields: %+v", e)
	}
}

func Uc4OvlStateTestLookupsAndRemove(t *testing.T) {
	s := NewOverlayState("a")
	s.SetNamespace(&OverlayNamespaceEntry{PeerName: "p1", PeerID: 1, Autostart: true})
	s.SetNamespace(&OverlayNamespaceEntry{PeerName: "p2", PeerID: 2, Autostart: false})

	if _, ok := s.GetNamespaceByPeerID(2); !ok {
		t.Fatal("expected to find peer id 2")
	}
	if _, ok := s.GetNamespaceByPeerID(999); ok {
		t.Fatal("did not expect peer id 999")
	}

	auto := s.GetAutostartNamespaces()
	if len(auto) != 1 || auto[0].PeerName != "p1" {
		t.Fatalf("autostart list wrong: %+v", auto)
	}
	if len(s.GetAllNamespaces()) != 2 {
		t.Fatal("expected 2 namespaces")
	}

	s.RemoveNamespace("p1")
	if _, ok := s.GetNamespace("p1"); ok {
		t.Fatal("p1 should be removed")
	}
}

func Uc4OvlStateTestCalculateConfigHash(t *testing.T) {
	h1 := CalculateConfigHash("content")
	h2 := CalculateConfigHash("content")
	h3 := CalculateConfigHash("other")
	if h1 != h2 {
		t.Fatal("hash not deterministic")
	}
	if h1 == h3 {
		t.Fatal("different content should hash differently")
	}
	if len(h1) != 64 {
		t.Fatalf("expected 64 hex chars, got %d", len(h1))
	}
}

// ---------------------------------------------------------------------------
// Shell-out driven functions
// ---------------------------------------------------------------------------

func Uc4OvlStateTestGetRunningNamespaces(t *testing.T) {
	Uc4OvlStateSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc4OvlStateOKCmd("ns-AT-VIE-001 (id: 0)\nns-DE-FRA-002\nother-line\n")
	})
	ns, err := GetRunningNamespaces()
	if err != nil {
		t.Fatalf("GetRunningNamespaces: %v", err)
	}
	if len(ns) != 2 || ns[0] != "AT-VIE-001" || ns[1] != "DE-FRA-002" {
		t.Fatalf("parse wrong: %+v", ns)
	}

	// Error branch.
	Uc4OvlStateSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc4OvlStateFailCmd()
	})
	if _, err := GetRunningNamespaces(); err == nil {
		t.Fatal("expected error on failed list")
	}
}

func Uc4OvlStateTestIsNamespaceRunning(t *testing.T) {
	Uc4OvlStateSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc4OvlStateOKCmd("ns-peerX (id: 0)\n")
	})
	if !IsNamespaceRunning("peerX") {
		t.Fatal("expected running")
	}
	if IsNamespaceRunning("nope") {
		t.Fatal("did not expect nope running")
	}

	Uc4OvlStateSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc4OvlStateFailCmd()
	})
	if IsNamespaceRunning("peerX") {
		t.Fatal("failed command should report not running")
	}
}

func Uc4OvlStateTestIsWireGuardRunningInNamespace(t *testing.T) {
	// Success: wg show returns some peer output (exit 0).
	Uc4OvlStateSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc4OvlStateOKCmd("interface: peerX\n  latest handshake: 1 minute ago\n")
	})
	if !IsWireGuardRunningInNamespace("peerX") {
		t.Fatal("expected wg running")
	}

	// Failure: both wg and awg fail.
	Uc4OvlStateSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc4OvlStateFailCmd()
	})
	if IsWireGuardRunningInNamespace("peerX") {
		t.Fatal("expected wg not running")
	}
}

func Uc4OvlStateTestGetNamespaceStatus(t *testing.T) {
	// All commands succeed and output contains the namespace + handshake marker.
	Uc4OvlStateSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc4OvlStateOKCmd("ns-peerX (id: 0)\ninterface peerX latest handshake: now\n")
	})
	st := GetNamespaceStatus("peerX", 3)
	if st["namespace_exists"] != true {
		t.Fatalf("expected namespace_exists true: %+v", st)
	}
	if st["wireguard_up"] != true {
		t.Fatalf("expected wireguard_up true: %+v", st)
	}
	if st["has_handshake"] != true {
		t.Fatalf("expected has_handshake true: %+v", st)
	}
	if st["veth_host_up"] != true || st["veth_ns_up"] != true {
		t.Fatalf("expected veth up: %+v", st)
	}

	// Namespace absent -> early return with all false.
	Uc4OvlStateSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc4OvlStateOKCmd("something-else\n")
	})
	st2 := GetNamespaceStatus("peerX", 3)
	if st2["namespace_exists"] != false {
		t.Fatalf("expected namespace_exists false: %+v", st2)
	}
}

func Uc4OvlStateTestCleanupNamespaceVariants(t *testing.T) {
	Uc4OvlStateSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc4OvlStateOKCmd("")
	})
	if err := CleanupNamespace("cleanupPeer"); err != nil {
		t.Fatalf("CleanupNamespace: %v", err)
	}
	if err := CleanupNamespaceWithID("cleanupPeer", 42); err != nil {
		t.Fatalf("CleanupNamespaceWithID: %v", err)
	}

	// With explicit gateway subnet -> parseSubnetToVethIPs path.
	if err := CleanupNamespaceWithIPTables("cleanupPeer", 42, "10.156.248.0/28"); err != nil {
		t.Fatalf("CleanupNamespaceWithIPTables (subnet): %v", err)
	}
	// Empty subnet -> CalculateVethSubnet fallback path.
	if err := CleanupNamespaceWithIPTables("cleanupPeer", 42, ""); err != nil {
		t.Fatalf("CleanupNamespaceWithIPTables (fallback): %v", err)
	}

	// Same paths but with failing commands (all errors are swallowed/logged).
	Uc4OvlStateSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc4OvlStateFailCmd()
	})
	if err := CleanupNamespace("cleanupPeer"); err != nil {
		t.Fatalf("CleanupNamespace (fail cmds): %v", err)
	}
	if err := CleanupNamespaceWithIPTables("cleanupPeer", 42, "10.156.248.0/28"); err != nil {
		t.Fatalf("CleanupNamespaceWithIPTables (fail cmds): %v", err)
	}
}

func Uc4OvlStateTestSyncWithSystem(t *testing.T) {
	s := NewOverlayState("a")
	s.SetNamespace(&OverlayNamespaceEntry{PeerName: "expected1", Autostart: true})
	s.SetNamespace(&OverlayNamespaceEntry{PeerName: "running1", Autostart: true})

	// running1 is running, expected1 is not; orphan1 is running but not in state.
	Uc4OvlStateSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc4OvlStateOKCmd("ns-running1 (id: 0)\nns-orphan1 (id: 1)\n")
	})
	res, err := s.SyncWithSystem()
	if err != nil {
		t.Fatalf("SyncWithSystem: %v", err)
	}
	if len(res.Running) != 2 {
		t.Fatalf("expected 2 running: %+v", res.Running)
	}
	foundNeedStart := false
	for _, p := range res.NeedStart {
		if p == "expected1" {
			foundNeedStart = true
		}
	}
	if !foundNeedStart {
		t.Fatalf("expected1 should need start: %+v", res.NeedStart)
	}
	foundOrphan := false
	for _, p := range res.Orphaned {
		if p == "orphan1" {
			foundOrphan = true
		}
	}
	if !foundOrphan {
		t.Fatalf("orphan1 should be orphaned: %+v", res.Orphaned)
	}

	// Error branch: listing fails.
	Uc4OvlStateSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc4OvlStateFailCmd()
	})
	if _, err := s.SyncWithSystem(); err == nil {
		t.Fatal("expected SyncWithSystem error")
	}
}

func Uc4OvlStateTestToSyncMessage(t *testing.T) {
	s := NewOverlayState("agent-xyz")
	// One entry with explicit Status (health-recovery path).
	s.SetNamespace(&OverlayNamespaceEntry{PeerName: "withStatus", Status: "active", PeerID: 1})
	// One entry with empty Status -> fallback determination.
	s.SetNamespace(&OverlayNamespaceEntry{PeerName: "noStatus", PeerID: 2})

	Uc4OvlStateSwapExec(t, func(name string, args ...string) *exec.Cmd {
		// Not matching either ns name -> IsNamespaceRunning false -> "inactive".
		return Uc4OvlStateOKCmd("unrelated\n")
	})
	msg := s.ToSyncMessage()
	if msg["agent_id"] != "agent-xyz" {
		t.Fatalf("agent id wrong: %+v", msg["agent_id"])
	}
	nsList, ok := msg["namespaces"].([]map[string]interface{})
	if !ok || len(nsList) != 2 {
		t.Fatalf("expected 2 namespaces in message: %+v", msg["namespaces"])
	}
	for _, n := range nsList {
		if n["peer_name"] == "withStatus" && n["status"] != "active" {
			t.Fatalf("explicit status not preserved: %+v", n)
		}
		if n["peer_name"] == "noStatus" && n["status"] != "inactive" {
			t.Fatalf("fallback status wrong: %+v", n)
		}
	}
}

// Uc4OvlStateTestAll runs all subtests sequentially (no parallelism, global var swaps).
func Uc4OvlStateTestAll(t *testing.T) {
	t.Run("NewLoadSave", Uc4OvlStateTestNewAndLoadSave)
	t.Run("ConfigSync", Uc4OvlStateTestConfigSyncSignals)
	t.Run("Startup", Uc4OvlStateTestStartupSignals)
	t.Run("SetNamespaceMerge", Uc4OvlStateTestSetNamespaceMerge)
	t.Run("LookupsRemove", Uc4OvlStateTestLookupsAndRemove)
	t.Run("ConfigHash", Uc4OvlStateTestCalculateConfigHash)
	t.Run("GetRunningNamespaces", Uc4OvlStateTestGetRunningNamespaces)
	t.Run("IsNamespaceRunning", Uc4OvlStateTestIsNamespaceRunning)
	t.Run("IsWireGuardRunning", Uc4OvlStateTestIsWireGuardRunningInNamespace)
	t.Run("GetNamespaceStatus", Uc4OvlStateTestGetNamespaceStatus)
	t.Run("CleanupVariants", Uc4OvlStateTestCleanupNamespaceVariants)
	t.Run("SyncWithSystem", Uc4OvlStateTestSyncWithSystem)
	t.Run("ToSyncMessage", Uc4OvlStateTestToSyncMessage)
}

// TestUc4OvlStateEntry is the single go-test entry point.
func TestUc4OvlStateEntry(t *testing.T) {
	Uc4OvlStateTestAll(t)
}

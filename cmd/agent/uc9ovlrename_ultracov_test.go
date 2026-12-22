package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// Test helpers (all prefixed Uc9OvlRename to avoid collisions with the many
// other *_ultracov_test.go files in package main).
// ---------------------------------------------------------------------------

// uc9OvlRenameSwapExec swaps the package-level execCommand var and restores it
// via t.Cleanup. NEVER use t.Parallel with this (process-global mutation).
func uc9OvlRenameSwapExec(t *testing.T, fn func(name string, args ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// uc9OvlRenameTrue returns an exit-0 command.
func uc9OvlRenameTrue() *exec.Cmd { return exec.Command("true") }

// uc9OvlRenameFalse returns an exit-1 command.
func uc9OvlRenameFalse() *exec.Cmd { return exec.Command("false") }

// uc9OvlRenamePrintf returns a command that emits s on stdout (exit 0).
func uc9OvlRenamePrintf(s string) *exec.Cmd { return exec.Command("printf", "%s", s) }

// ---------------------------------------------------------------------------
// calculateSubnetIndexFromPeerID (pure)
// ---------------------------------------------------------------------------

func TestUc9OvlRenameCalculateSubnetIndex(t *testing.T) {
	// Determinism: same input => same output.
	for _, id := range []int{1, 2, 3, 42, 100, 9999, 1000000} {
		a := calculateSubnetIndexFromPeerID(id)
		b := calculateSubnetIndexFromPeerID(id)
		if a != b {
			t.Fatalf("non-deterministic for peerID=%d: %d != %d", id, a, b)
		}
		// Reconstruct octets and validate ranges implied by the formula:
		// uniqueIndex in [0,9983] => thirdOctet in [100,255], fourthOctet in [0,252] step 4.
		thirdOctet := a / 256
		fourthOctet := a % 256
		if thirdOctet < 100 || thirdOctet > 255 {
			t.Errorf("peerID=%d thirdOctet out of range: %d", id, thirdOctet)
		}
		if fourthOctet < 0 || fourthOctet > 252 || fourthOctet%4 != 0 {
			t.Errorf("peerID=%d fourthOctet invalid: %d", id, fourthOctet)
		}
	}
}

func TestUc9OvlRenameCalculateSubnetIndexBounds(t *testing.T) {
	const lo = 100*256 + 0
	const hi = 255*256 + 252
	for _, id := range []int{1, 7, 555, 65535, 2000000000} {
		got := calculateSubnetIndexFromPeerID(id)
		if got < lo || got > hi {
			t.Errorf("peerID=%d subnet index %d outside [%d,%d]", id, got, lo, hi)
		}
	}
}

// ---------------------------------------------------------------------------
// extractEndpointFromConfig (real temp files)
// ---------------------------------------------------------------------------

func TestUc9OvlRenameExtractEndpointWithPort(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "peer.conf")
	content := "[Interface]\nPrivateKey = abc\n\n[Peer]\nEndpoint = 203.0.113.7:51820\nAllowedIPs = 0.0.0.0/0\n"
	if err := os.WriteFile(p, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	if got := extractEndpointFromConfig(p); got != "203.0.113.7" {
		t.Fatalf("expected 203.0.113.7, got %q", got)
	}
}

func TestUc9OvlRenameExtractEndpointNoPort(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "peer.conf")
	if err := os.WriteFile(p, []byte("Endpoint = vpn.example.com\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := extractEndpointFromConfig(p); got != "vpn.example.com" {
		t.Fatalf("expected vpn.example.com, got %q", got)
	}
}

func TestUc9OvlRenameExtractEndpointMissing(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "peer.conf")
	if err := os.WriteFile(p, []byte("[Interface]\nPrivateKey = xyz\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := extractEndpointFromConfig(p); got != "" {
		t.Fatalf("expected empty, got %q", got)
	}
}

func TestUc9OvlRenameExtractEndpointUnreadable(t *testing.T) {
	if got := extractEndpointFromConfig("/nonexistent/uc9ovlrename/missing.conf"); got != "" {
		t.Fatalf("expected empty for missing file, got %q", got)
	}
}

// ---------------------------------------------------------------------------
// updateConfigInterfaceRefs (real temp files + execCommand swap that runs mv)
// ---------------------------------------------------------------------------

func TestUc9OvlRenameUpdateConfigRefsReplaces(t *testing.T) {
	// Let the fake execCommand actually run the mv (temp dir is writable).
	uc9OvlRenameSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return exec.Command(name, args...)
	})

	dir := t.TempDir()
	p := filepath.Join(dir, "peerOld.conf")
	content := "[Interface]\nPostUp = wg-quick save peerOld\nPreDown = down peerOld\n"
	if err := os.WriteFile(p, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	if err := updateConfigInterfaceRefs(p, "peerOld", "peerNew"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "peerOld") {
		t.Errorf("old name still present: %s", data)
	}
	if !strings.Contains(string(data), "peerNew") {
		t.Errorf("new name missing: %s", data)
	}
}

func TestUc9OvlRenameUpdateConfigRefsNoChange(t *testing.T) {
	// The config is read through sudo (cat); nothing may be written on the
	// no-change branch, so any other command fails loudly.
	uc9OvlRenameSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "cat" {
			return exec.Command(name, args...)
		}
		t.Errorf("execCommand %s should not be called when nothing changes", name)
		return uc9OvlRenameFalse()
	})
	dir := t.TempDir()
	p := filepath.Join(dir, "peer.conf")
	content := "[Interface]\nPrivateKey = keep\n"
	if err := os.WriteFile(p, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	if err := updateConfigInterfaceRefs(p, "absent-token", "whatever"); err != nil {
		t.Fatalf("expected nil error on no-op, got %v", err)
	}
}

func TestUc9OvlRenameUpdateConfigRefsReadError(t *testing.T) {
	if err := updateConfigInterfaceRefs("/nonexistent/uc9ovlrename/x.conf", "a", "b"); err == nil {
		t.Fatal("expected error for unreadable config")
	}
}

func TestUc9OvlRenameUpdateConfigRefsMvFails(t *testing.T) {
	uc9OvlRenameSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc9OvlRenameFalse()
	})
	dir := t.TempDir()
	p := filepath.Join(dir, "peer.conf")
	if err := os.WriteFile(p, []byte("iface old\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := updateConfigInterfaceRefs(p, "old", "new"); err == nil {
		t.Fatal("expected error when mv fails")
	}
}

// ---------------------------------------------------------------------------
// renameConfigFile (execCommand swap)
// ---------------------------------------------------------------------------

func TestUc9OvlRenameRenameConfigFileSuccess(t *testing.T) {
	uc9OvlRenameSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc9OvlRenameTrue()
	})
	if err := renameConfigFile("/etc/wireguard/a.conf", "/etc/wireguard/b.conf"); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
}

func TestUc9OvlRenameRenameConfigFileFailure(t *testing.T) {
	uc9OvlRenameSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc9OvlRenameFalse()
	})
	if err := renameConfigFile("/etc/wireguard/a.conf", "/etc/wireguard/b.conf"); err == nil {
		t.Fatal("expected error on mv failure")
	}
}

// ---------------------------------------------------------------------------
// renameNamespace (execCommand swap; success + both error branches)
// ---------------------------------------------------------------------------

func TestUc9OvlRenameRenameNamespaceSuccess(t *testing.T) {
	uc9OvlRenameSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc9OvlRenameTrue()
	})
	if err := renameNamespace("ns-old", "ns-new"); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
}

func TestUc9OvlRenameRenameNamespaceAddFails(t *testing.T) {
	uc9OvlRenameSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if len(args) >= 2 && args[1] == "add" {
			return uc9OvlRenameFalse()
		}
		return uc9OvlRenameTrue()
	})
	err := renameNamespace("ns-old", "ns-new")
	if err == nil || !strings.Contains(err.Error(), "create new namespace") {
		t.Fatalf("expected create error, got %v", err)
	}
}

func TestUc9OvlRenameRenameNamespaceDeleteOldFails(t *testing.T) {
	uc9OvlRenameSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if len(args) >= 3 && args[1] == "delete" && args[2] == "ns-old" {
			return uc9OvlRenameFalse()
		}
		return uc9OvlRenameTrue()
	})
	err := renameNamespace("ns-old", "ns-new")
	if err == nil || !strings.Contains(err.Error(), "delete old namespace") {
		t.Fatalf("expected delete error, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// startWgInNamespace (execCommand swap)
// ---------------------------------------------------------------------------

func TestUc9OvlRenameStartWgSuccess(t *testing.T) {
	uc9OvlRenameSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc9OvlRenameTrue()
	})
	if err := startWgInNamespace("ns-x", "wgx"); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
}

func TestUc9OvlRenameStartWgFailure(t *testing.T) {
	uc9OvlRenameSwapExec(t, func(name string, args ...string) *exec.Cmd {
		// lo-up uses Run() (ignored); wg-quick up must fail.
		if len(args) >= 4 && args[3] == "wg-quick" {
			return uc9OvlRenameFalse()
		}
		return uc9OvlRenameTrue()
	})
	if err := startWgInNamespace("ns-x", "wgx"); err == nil {
		t.Fatal("expected error on wg-quick failure")
	}
}

// ---------------------------------------------------------------------------
// verifyOverlayRenamed (method; namespaceExists + overlayFileExists via exec)
// ---------------------------------------------------------------------------

func TestUc9OvlRenameVerifySuccess(t *testing.T) {
	uc9OvlRenameSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "ip" && len(args) >= 2 && args[0] == "netns" && args[1] == "list" {
			return uc9OvlRenamePrintf("ns-new-peer\n")
		}
		if name == "test" { // test -f <path>
			return uc9OvlRenameTrue()
		}
		return uc9OvlRenameTrue()
	})
	w := &WebSocketAgent{}
	res := w.verifyOverlayRenamed("ns-new-peer", "/etc/wireguard/new-peer.conf", 5)
	if res == nil || !res.Success {
		t.Fatalf("expected success, got %+v", res)
	}
}

func TestUc9OvlRenameVerifyBothMissing(t *testing.T) {
	uc9OvlRenameSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "ip" {
			return uc9OvlRenamePrintf("") // netns list empty -> namespace missing
		}
		if name == "test" {
			return uc9OvlRenameFalse() // file missing
		}
		return uc9OvlRenameFalse()
	})
	w := &WebSocketAgent{}
	res := w.verifyOverlayRenamed("ns-gone", "/etc/wireguard/gone.conf", 5)
	if res == nil || res.Success {
		t.Fatalf("expected failure, got %+v", res)
	}
	if !strings.Contains(res.Error, "namespace") || !strings.Contains(res.Error, "config") {
		t.Fatalf("expected both errors, got %q", res.Error)
	}
}

// ---------------------------------------------------------------------------
// renameOverlayNamespace (payload validation + entry into executeOverlayRename)
// ---------------------------------------------------------------------------

func TestUc9OvlRenameHandlerMarshalError(t *testing.T) {
	w := &WebSocketAgent{}
	// A channel value is unsupported by json.Marshal.
	res := w.renameOverlayNamespace(map[string]interface{}{"peer_id": make(chan int)})
	if res.Success || !strings.Contains(res.Error, "marshal") {
		t.Fatalf("expected marshal error, got %+v", res)
	}
}

func TestUc9OvlRenameHandlerUnmarshalError(t *testing.T) {
	w := &WebSocketAgent{}
	res := w.renameOverlayNamespace(map[string]interface{}{
		"peer_id":       "not-an-int",
		"old_peer_name": "a",
		"new_peer_name": "b",
	})
	if res.Success || !strings.Contains(res.Error, "invalid payload") {
		t.Fatalf("expected unmarshal error, got %+v", res)
	}
}

func TestUc9OvlRenameHandlerValidation(t *testing.T) {
	w := &WebSocketAgent{}
	cases := []struct {
		name    string
		args    map[string]interface{}
		wantSub string
	}{
		{"missing old", map[string]interface{}{"peer_id": 1, "new_peer_name": "b"}, "old_peer_name is required"},
		{"missing new", map[string]interface{}{"peer_id": 1, "old_peer_name": "a"}, "new_peer_name is required"},
		{"bad id", map[string]interface{}{"peer_id": 0, "old_peer_name": "a", "new_peer_name": "b"}, "peer_id must be positive"},
		{"same names", map[string]interface{}{"peer_id": 1, "old_peer_name": "a", "new_peer_name": "a"}, "must be different"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res := w.renameOverlayNamespace(c.args)
			if res.Success || !strings.Contains(res.Error, c.wantSub) {
				t.Fatalf("case %q: expected %q, got %+v", c.name, c.wantSub, res)
			}
		})
	}
}

func TestUc9OvlRenameHandlerSourceNamespaceMissing(t *testing.T) {
	// Valid payload -> executeOverlayRename -> source namespace does not exist.
	uc9OvlRenameSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "ip" { // netns list returns nothing -> namespace missing
			return uc9OvlRenamePrintf("")
		}
		return uc9OvlRenameFalse()
	})
	w := &WebSocketAgent{}
	res := w.renameOverlayNamespace(map[string]interface{}{
		"peer_id":       7,
		"old_peer_name": "US-NYC-001",
		"new_peer_name": "US-NYC-002",
	})
	if res.Success || !strings.Contains(res.Error, "source namespace") {
		t.Fatalf("expected source namespace error, got %+v", res)
	}
}

// ---------------------------------------------------------------------------
// executeOverlayRename guard-clause branches (execCommand-routed)
// ---------------------------------------------------------------------------

func TestUc9OvlRenameExecuteGuards(t *testing.T) {
	oldNS, newNS := "ns-old", "ns-new"
	oldCfg, newCfg := "/etc/wireguard/old.conf", "/etc/wireguard/new.conf"

	t.Run("source namespace missing", func(t *testing.T) {
		uc9OvlRenameSwapExec(t, func(name string, args ...string) *exec.Cmd {
			if name == "ip" {
				return uc9OvlRenamePrintf("") // no namespaces
			}
			return uc9OvlRenameFalse()
		})
		w := &WebSocketAgent{}
		res := w.executeOverlayRename("o", "n", oldNS, newNS, oldCfg, newCfg, "o", "n", 3)
		if res.Success || !strings.Contains(res.Error, "source namespace") {
			t.Fatalf("got %+v", res)
		}
	})

	t.Run("target namespace exists", func(t *testing.T) {
		uc9OvlRenameSwapExec(t, func(name string, args ...string) *exec.Cmd {
			if name == "ip" { // list contains BOTH ns-old and ns-new
				return uc9OvlRenamePrintf("ns-old\nns-new\n")
			}
			return uc9OvlRenameFalse()
		})
		w := &WebSocketAgent{}
		res := w.executeOverlayRename("o", "n", oldNS, newNS, oldCfg, newCfg, "o", "n", 3)
		if res.Success || !strings.Contains(res.Error, "target namespace") {
			t.Fatalf("got %+v", res)
		}
	})

	t.Run("source config missing", func(t *testing.T) {
		uc9OvlRenameSwapExec(t, func(name string, args ...string) *exec.Cmd {
			if name == "ip" { // only ns-old present
				return uc9OvlRenamePrintf("ns-old\n")
			}
			if name == "test" { // no config files exist
				return uc9OvlRenameFalse()
			}
			return uc9OvlRenameFalse()
		})
		w := &WebSocketAgent{}
		res := w.executeOverlayRename("o", "n", oldNS, newNS, oldCfg, newCfg, "o", "n", 3)
		if res.Success || !strings.Contains(res.Error, "source config") {
			t.Fatalf("got %+v", res)
		}
	})

	t.Run("target config exists", func(t *testing.T) {
		uc9OvlRenameSwapExec(t, func(name string, args ...string) *exec.Cmd {
			if name == "ip" {
				return uc9OvlRenamePrintf("ns-old\n")
			}
			if name == "test" { // every config path reports existing
				return uc9OvlRenameTrue()
			}
			return uc9OvlRenameTrue()
		})
		w := &WebSocketAgent{}
		res := w.executeOverlayRename("o", "n", oldNS, newNS, oldCfg, newCfg, "o", "n", 3)
		if res.Success || !strings.Contains(res.Error, "target config") {
			t.Fatalf("got %+v", res)
		}
	})
}

// The rewritten config holds the private key: it must end up 0600, and the
// write goes through sudo (tee) because /etc/wireguard is root-only.
func TestUc9OvlRenameUpdateConfigRefsKeepsMode0600(t *testing.T) {
	var cmds []string
	uc9OvlRenameSwapExec(t, func(name string, args ...string) *exec.Cmd {
		cmds = append(cmds, name)
		return exec.Command(name, args...)
	})
	dir := t.TempDir()
	p := filepath.Join(dir, "peerOld.conf")
	if err := os.WriteFile(p, []byte("[Interface]\nPrivateKey = k\nPostUp = x peerOld\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := updateConfigInterfaceRefs(p, "peerOld", "peerNew"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	st, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0600 {
		t.Fatalf("mode = %o, want 600", st.Mode().Perm())
	}
	if got := strings.Join(cmds, ","); got != "cat,tee,chmod,mv" {
		t.Fatalf("commands = %s, want cat,tee,chmod,mv", got)
	}
}

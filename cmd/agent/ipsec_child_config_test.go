package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// Proof tests for ipsec_add_connection / ipsec_remove_connection.
//
// Both handlers used to report Success:true while writing nothing: the add built
// a SwanctlChild struct and dropped it, the remove terminated the SA but left the
// child in swanctl.conf (so it came back on the next reload). These tests assert
// the two things that were missing: the config file CONTENT actually changes, and
// `swanctl --load-all` actually runs -- plus that every failure is reported as a
// failure.
//
// NONE of these tests may call t.Parallel(): they swap process-global vars.
// All top-level identifiers are prefixed IpsecChildCfg for collision-free merge.

// IpsecChildCfgBase is a swanctl config exactly as IPSecConfigGenerator writes it.
const IpsecChildCfgBase = `# Auto-generated swanctl configuration
# Do not edit manually - managed by Privycs

connections {
    ipsec0 {
        version = 2
        local_addrs = %any
        local {
            auth = pubkey
            id = vpn.example.test
        }
        children {
            ipsec0-child {
                local_ts = 0.0.0.0/0, ::/0
                remote_ts = dynamic
                esp_proposals = aes256gcm16-sha384
                mode = tunnel
                set_mark_in = 0x1/0xffffffff
            }
        }
    }
}
`

// IpsecChildCfgHarness captures every privileged side effect of the handlers.
type IpsecChildCfgHarness struct {
	Cmds        []string // every command line passed to execCommand
	Writes      [][]byte // every payload passed to writeFileWithSudo
	Read        string   // content readFileWithSudo hands back
	Exists      bool     // what swanctlConfigExists reports
	FailReload  bool     // make `swanctl --load-all` exit non-zero
	FailTermin  bool     // make `swanctl --terminate` exit non-zero
	LastWritten string
}

// IpsecChildCfgInstall swaps the package-level primitives for the test.
func IpsecChildCfgInstall(t *testing.T, h *IpsecChildCfgHarness) {
	t.Helper()

	origExec, origWrite, origRead, origExists := execCommand, writeFileWithSudo, readFileWithSudo, swanctlConfigExists
	t.Cleanup(func() {
		execCommand, writeFileWithSudo, readFileWithSudo, swanctlConfigExists = origExec, origWrite, origRead, origExists
	})

	execCommand = func(name string, args ...string) *exec.Cmd {
		line := name + " " + strings.Join(args, " ")
		h.Cmds = append(h.Cmds, line)
		failing := (h.FailReload && strings.Contains(line, "--load-all")) ||
			(h.FailTermin && strings.Contains(line, "--terminate"))
		if failing {
			// #nosec G204 -- constant, no external input
			return exec.Command("false")
		}
		// #nosec G204 -- constant, no external input
		return exec.Command("true")
	}
	writeFileWithSudo = func(_ string, data []byte, _ os.FileMode) error {
		h.Writes = append(h.Writes, append([]byte(nil), data...))
		h.LastWritten = string(data)
		return nil
	}
	readFileWithSudo = func(string) ([]byte, error) { return []byte(h.Read), nil }
	swanctlConfigExists = func(string) bool { return h.Exists }
}

// IpsecChildCfgRan reports whether a command containing sub was executed.
func IpsecChildCfgRan(h *IpsecChildCfgHarness, sub string) bool {
	for _, c := range h.Cmds {
		if strings.Contains(c, sub) {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// add: the config must actually change and the reload must actually run
// ---------------------------------------------------------------------------

func TestIpsecChildCfgAddWritesConfigAndReloads(t *testing.T) {
	h := &IpsecChildCfgHarness{Read: IpsecChildCfgBase, Exists: true}
	IpsecChildCfgInstall(t, h)

	res := (&WebSocketAgent{}).ipsecAddConnectionCommand(map[string]interface{}{
		"interface_name":  "ipsec0",
		"connection_name": "client-a", // child_name fallback (Connect v2 sends only this)
		"local_ts":        []interface{}{"10.0.0.0/24"},
		"remote_ts":       []interface{}{"10.9.0.5/32"},
	})
	if !res.Success {
		t.Fatalf("expected success, got error %q", res.Error)
	}

	// 1. The config file changed.
	if len(h.Writes) != 1 {
		t.Fatalf("expected exactly one config write, got %d", len(h.Writes))
	}
	got := h.LastWritten
	for _, want := range []string{
		"client-a {",
		"local_ts = 10.0.0.0/24",
		"remote_ts = 10.9.0.5/32",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("written config is missing %q:\n%s", want, got)
		}
	}
	// The interface's own child must survive the splice.
	if !strings.Contains(got, "ipsec0-child {") {
		t.Errorf("splice dropped the interface's own child SA:\n%s", got)
	}
	// set_mark_in is interface-wide and must be inherited by the new child.
	if strings.Count(got, "set_mark_in = 0x1/0xffffffff") != 2 {
		t.Errorf("new child did not inherit set_mark_in:\n%s", got)
	}

	// 2. The reload actually ran.
	if !IpsecChildCfgRan(h, "swanctl --load-all") {
		t.Errorf("swanctl --load-all was never executed, commands: %v", h.Cmds)
	}
}

func TestIpsecChildCfgAddIsIdempotent(t *testing.T) {
	h := &IpsecChildCfgHarness{Read: IpsecChildCfgBase, Exists: true}
	IpsecChildCfgInstall(t, h)
	w := &WebSocketAgent{}
	args := map[string]interface{}{
		"interface_name": "ipsec0",
		"child_name":     "client-a",
		"local_ts":       []interface{}{"10.0.0.0/24"},
	}

	if res := w.ipsecAddConnectionCommand(args); !res.Success {
		t.Fatalf("first add failed: %s", res.Error)
	}
	// Feed the written config back in, as a second add on a live host would see it.
	h.Read = h.LastWritten
	if res := w.ipsecAddConnectionCommand(args); !res.Success {
		t.Fatalf("second add failed: %s", res.Error)
	}

	if n := strings.Count(h.LastWritten, "client-a {"); n != 1 {
		t.Errorf("re-adding duplicated the child block (%d occurrences):\n%s", n, h.LastWritten)
	}
}

func TestIpsecChildCfgAddFailsWhenReloadFails(t *testing.T) {
	h := &IpsecChildCfgHarness{Read: IpsecChildCfgBase, Exists: true, FailReload: true}
	IpsecChildCfgInstall(t, h)

	res := (&WebSocketAgent{}).ipsecAddConnectionCommand(map[string]interface{}{
		"interface_name": "ipsec0",
		"child_name":     "client-a",
	})
	if res.Success {
		t.Fatal("a failed swanctl reload must be reported as a failure")
	}
	// The previous config must be restored, not left half-applied.
	if h.LastWritten != IpsecChildCfgBase {
		t.Errorf("config was not restored after the failed reload:\n%s", h.LastWritten)
	}
}

func TestIpsecChildCfgAddFailsWhenConnectionBlockMissing(t *testing.T) {
	h := &IpsecChildCfgHarness{Read: "# existing config\n", Exists: true}
	IpsecChildCfgInstall(t, h)

	res := (&WebSocketAgent{}).ipsecAddConnectionCommand(map[string]interface{}{
		"interface_name": "ipsec0",
		"child_name":     "client-a",
	})
	if res.Success {
		t.Fatal("adding a child to a config without the connection block must fail")
	}
	if len(h.Writes) != 0 {
		t.Errorf("nothing may be written when the splice fails, got %d writes", len(h.Writes))
	}
}

func TestIpsecChildCfgAddRequiresNames(t *testing.T) {
	h := &IpsecChildCfgHarness{Read: IpsecChildCfgBase, Exists: true}
	IpsecChildCfgInstall(t, h)

	if (&WebSocketAgent{}).ipsecAddConnectionCommand(map[string]interface{}{"interface_name": "ipsec0"}).Success {
		t.Error("missing child_name must fail")
	}
	if (&WebSocketAgent{}).ipsecAddConnectionCommand(map[string]interface{}{"child_name": "client-a"}).Success {
		t.Error("missing interface_name must fail")
	}
}

// ---------------------------------------------------------------------------
// remove: the child must leave the config, not just the kernel
// ---------------------------------------------------------------------------

func TestIpsecChildCfgRemoveRewritesConfigAndReloads(t *testing.T) {
	withChild := strings.Replace(IpsecChildCfgBase,
		"        children {\n",
		"        children {\n            client-a {\n                local_ts = 10.0.0.0/24\n            }\n", 1)
	h := &IpsecChildCfgHarness{Read: withChild, Exists: true}
	IpsecChildCfgInstall(t, h)

	res := (&WebSocketAgent{}).ipsecRemoveConnectionCommand(map[string]interface{}{
		"interface_name": "ipsec0",
		"child_name":     "client-a",
	})
	if !res.Success {
		t.Fatalf("expected success, got error %q", res.Error)
	}

	fields, _ := res.Result.(map[string]interface{})
	if changed, _ := fields["config_changed"].(bool); !changed {
		t.Error("config_changed must be true when the child was removed from the config")
	}

	// 1. The child is gone from the config, the interface's own child stays.
	if len(h.Writes) != 1 {
		t.Fatalf("expected exactly one config write, got %d", len(h.Writes))
	}
	if strings.Contains(h.LastWritten, "client-a") {
		t.Errorf("child SA still present in the rewritten config:\n%s", h.LastWritten)
	}
	if !strings.Contains(h.LastWritten, "ipsec0-child {") {
		t.Errorf("removal dropped the interface's own child SA:\n%s", h.LastWritten)
	}

	// 2. The SA was terminated AND the config was reloaded.
	if !IpsecChildCfgRan(h, "--terminate --ike ipsec0 --child client-a") {
		t.Errorf("child SA was never terminated, commands: %v", h.Cmds)
	}
	if !IpsecChildCfgRan(h, "swanctl --load-all") {
		t.Errorf("swanctl --load-all was never executed, commands: %v", h.Cmds)
	}
}

func TestIpsecChildCfgRemoveFailsWhenTerminateFails(t *testing.T) {
	h := &IpsecChildCfgHarness{Read: IpsecChildCfgBase, Exists: true, FailTermin: true}
	IpsecChildCfgInstall(t, h)

	res := (&WebSocketAgent{}).ipsecRemoveConnectionCommand(map[string]interface{}{
		"interface_name": "ipsec0",
		"child_name":     "client-a",
	})
	if res.Success {
		t.Fatal("a failed termination leaves the SA up and must be reported as a failure")
	}
	if len(h.Writes) != 0 {
		t.Errorf("config must not be touched when the termination failed, got %d writes", len(h.Writes))
	}
}

func TestIpsecChildCfgRemoveFailsWhenReloadFails(t *testing.T) {
	withChild := strings.Replace(IpsecChildCfgBase,
		"        children {\n",
		"        children {\n            client-a {\n                local_ts = 10.0.0.0/24\n            }\n", 1)
	h := &IpsecChildCfgHarness{Read: withChild, Exists: true, FailReload: true}
	IpsecChildCfgInstall(t, h)

	res := (&WebSocketAgent{}).ipsecRemoveConnectionCommand(map[string]interface{}{
		"interface_name": "ipsec0",
		"child_name":     "client-a",
	})
	if res.Success {
		t.Fatal("a failed swanctl reload must be reported as a failure")
	}
	if h.LastWritten != withChild {
		t.Errorf("config was not restored after the failed reload:\n%s", h.LastWritten)
	}
}

// A child that is not in the config is not a removal: success, but explicitly
// flagged config_changed=false so the gateway cannot mistake it for one.
func TestIpsecChildCfgRemoveAbsentChildReportsNoConfigChange(t *testing.T) {
	h := &IpsecChildCfgHarness{Read: IpsecChildCfgBase, Exists: true}
	IpsecChildCfgInstall(t, h)

	res := (&WebSocketAgent{}).ipsecRemoveConnectionCommand(map[string]interface{}{
		"interface_name": "ipsec0",
		"child_name":     "not-there",
	})
	if !res.Success {
		t.Fatalf("removing an absent child is not an error, got %q", res.Error)
	}
	fields, _ := res.Result.(map[string]interface{})
	if changed, _ := fields["config_changed"].(bool); changed {
		t.Error("config_changed must be false when no config was rewritten")
	}
	if len(h.Writes) != 0 {
		t.Errorf("no config write may happen for an absent child, got %d", len(h.Writes))
	}
}

func TestIpsecChildCfgRemoveWithoutConfigFile(t *testing.T) {
	h := &IpsecChildCfgHarness{Read: IpsecChildCfgBase, Exists: false}
	IpsecChildCfgInstall(t, h)

	res := (&WebSocketAgent{}).ipsecRemoveConnectionCommand(map[string]interface{}{
		"interface_name": "ipsec0",
		"child_name":     "client-a",
	})
	if !res.Success {
		t.Fatalf("no config file means the child is not configured, got %q", res.Error)
	}
	fields, _ := res.Result.(map[string]interface{})
	if changed, _ := fields["config_changed"].(bool); changed {
		t.Error("config_changed must be false when there is no config file")
	}
	if len(h.Writes) != 0 {
		t.Errorf("no config write may happen without a config file, got %d", len(h.Writes))
	}
}

// ---------------------------------------------------------------------------
// splicing helpers
// ---------------------------------------------------------------------------

func TestIpsecChildCfgUpsertAndRemoveRoundTrip(t *testing.T) {
	child := &SwanctlChild{Name: "client-b", LocalTS: []string{"10.1.0.0/24"}, Mode: "tunnel"}

	added, err := upsertSwanctlChild(IpsecChildCfgBase, "ipsec0", child)
	if err != nil {
		t.Fatalf("upsert: %v", err)
	}
	if !strings.Contains(added, "client-b {") {
		t.Fatalf("child not spliced in:\n%s", added)
	}

	removed, ok := removeSwanctlChild(added, "ipsec0", "client-b")
	if !ok {
		t.Fatal("removeSwanctlChild reported no removal")
	}
	if removed != IpsecChildCfgBase {
		t.Errorf("round trip did not restore the original config:\n%s", removed)
	}

	if _, ok := removeSwanctlChild(IpsecChildCfgBase, "ipsec0", "client-b"); ok {
		t.Error("removing an absent child must report no change")
	}
	if _, ok := removeSwanctlChild(IpsecChildCfgBase, "nosuchiface", "ipsec0-child"); ok {
		t.Error("removing from an unknown connection must report no change")
	}
}

func TestIpsecChildCfgInheritedSetMarkIn(t *testing.T) {
	if got := inheritedSetMarkIn(IpsecChildCfgBase, "ipsec0"); got != "0x1/0xffffffff" {
		t.Errorf("inheritedSetMarkIn = %q", got)
	}
	if got := inheritedSetMarkIn(IpsecChildCfgBase, "nosuchiface"); got != "" {
		t.Errorf("unknown connection must yield no mark, got %q", got)
	}
}

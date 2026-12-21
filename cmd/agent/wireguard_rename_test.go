package main

import (
	"os/exec"
	"strings"
	"testing"
)

// fakeRenameHost simulates a host where wg0 exists as plain WireGuard,
// enabled and up. failOn makes the command whose joined form contains it fail.
func fakeRenameHost(t *testing.T, failOn string) *[]string {
	t.Helper()
	var calls []string
	uc3WgHandlersSwapExec(t, func(name string, args ...string) *exec.Cmd {
		c := name + " " + strings.Join(args, " ")
		calls = append(calls, c)
		switch {
		case failOn != "" && strings.Contains(c, failOn):
			return uc3WgHandlersFalse()
		case c == "test -f /etc/wireguard/wg0.conf":
			return uc3WgHandlersTrue()
		case strings.HasPrefix(c, "test -f"):
			return uc3WgHandlersFalse() // no awg conf, new name free
		case c == "systemctl is-enabled wg-quick@wg0":
			return exec.Command("echo", "enabled")
		case c == "ip link show wg0":
			return uc3WgHandlersTrue()
		}
		return uc3WgHandlersTrue()
	})
	return &calls
}

func hasCall(calls []string, want string) bool {
	for _, c := range calls {
		if c == want {
			return true
		}
	}
	return false
}

func TestRenameWireguardInterface_MovesUnitAndConf(t *testing.T) {
	calls := fakeRenameHost(t, "")
	r := (&WebSocketAgent{}).renameWireguardInterfaceCommand(map[string]interface{}{"old_name": "wg0", "new_name": "wgNew"})
	if !r.Success {
		t.Fatalf("rename failed: %s", r.Error)
	}
	for _, want := range []string{
		"wg-quick down wg0",
		"systemctl disable wg-quick@wg0",
		"mv -f /etc/wireguard/wg0.conf /etc/wireguard/wgNew.conf",
		"wg-quick up wgNew",
		"systemctl enable wg-quick@wgNew",
	} {
		if !hasCall(*calls, want) {
			t.Errorf("missing %q; calls: %v", want, *calls)
		}
	}
}

func TestRenameWireguardInterface_RollsBackWhenUpFails(t *testing.T) {
	calls := fakeRenameHost(t, "wg-quick up wgNew")
	r := (&WebSocketAgent{}).renameWireguardInterfaceCommand(map[string]interface{}{"old_name": "wg0", "new_name": "wgNew"})
	if r.Success {
		t.Fatal("rename must fail when the new interface does not come up")
	}
	for _, want := range []string{
		"wg-quick up wg0",               // old interface back up
		"systemctl enable wg-quick@wg0", // and enabled again
	} {
		if !hasCall(*calls, want) {
			t.Errorf("rollback missing %q; calls: %v", want, *calls)
		}
	}
}

func TestRenameWireguardInterface_RejectsBadInput(t *testing.T) {
	w := &WebSocketAgent{}
	for _, args := range []map[string]interface{}{
		{"old_name": "wg0", "new_name": "wg0"},
		{"old_name": "wg0", "new_name": "bad name;rm"},
		{"old_name": "", "new_name": "wg1"},
	} {
		if r := w.renameWireguardInterfaceCommand(args); r.Success {
			t.Errorf("args %v: expected rejection", args)
		}
	}
}

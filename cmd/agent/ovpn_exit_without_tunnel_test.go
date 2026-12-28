package main

import (
	"os/exec"
	"strings"
	"testing"
	"time"
)

// Without tun0 traffic of the namespace leaves through the host, so a working
// internet connection says nothing about the exit.
func TestOvpnTunnelUp(t *testing.T) {
	for _, up := range []bool{true, false} {
		uc5OvlHealthSwapExecCtx(t, func(joined string) *exec.Cmd {
			if joined != "ip netns exec ns-EXIT-5 ip link show tun0" {
				t.Errorf("ran %q", joined)
			}
			if up {
				return uc5OvlHealthOK()
			}
			return uc5OvlHealthFail()
		})
		if got := ovpnTunnelUp("ns-EXIT-5", time.Second); got != up {
			t.Errorf("ovpnTunnelUp = %v, want %v", got, up)
		}
	}
}

// Every check of an exit goes through the checking process, which refuses a
// namespace without the tunnel device.
func TestNamespaceHasTunnel(t *testing.T) {
	for _, c := range []struct {
		namespace, devices string
		want               bool
	}{
		{"ns-VIENNA", "lo VIENNA v1-12", true},
		{"ns-VIENNA", "lo v1-12", false},
		{"ns-EXIT-5", "lo tun0 v1-ovpn-5", true},
		{"ns-EXIT-5", "lo v1-ovpn-5", false},
		{"other", "lo", true},
	} {
		exists := func(device string) bool {
			return strings.Contains(" "+c.devices+" ", " "+device+" ")
		}
		if got := namespaceHasTunnel(c.namespace, exists); got != c.want {
			t.Errorf("%s with %q = %v", c.namespace, c.devices, got)
		}
	}
	if !deviceExists("lo") || deviceExists("no-such-device") {
		t.Error("deviceExists is wrong")
	}
}

// The files of a deleted exit go even when the agent no longer knows the exit.
func TestDeactivateExit_RemovesFilesOfUnknownExit(t *testing.T) {
	for _, remove := range []bool{true, false} {
		var ran []string
		uc5OvlHealthSwapExec(t, func(joined, _ string, _ []string) *exec.Cmd {
			ran = append(ran, joined)
			return uc5OvlHealthOK()
		})
		m := NewOvpnOverlayStartupManager(NewOvpnOverlayState("site-r"), nil)
		if err := m.DeactivateExit("OLD-EXIT", 9, remove); err != nil {
			t.Fatal(err)
		}
		removed := strings.Contains(strings.Join(ran, "\n"), GetOvpnAuthPath("OLD-EXIT"))
		if removed != remove {
			t.Errorf("remove=%v: %v", remove, ran)
		}
	}
}

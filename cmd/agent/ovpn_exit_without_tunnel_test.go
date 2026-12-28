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

func TestOpenVPNExitWithoutTunnelIsNotHealthy(t *testing.T) {
	probe, running := namespaceProbe, ovpnNamespaceRunning
	t.Cleanup(func() { namespaceProbe, ovpnNamespaceRunning = probe, running })
	namespaceProbe = func(string) (bool, float64) { return true, 5 } // the host's connection
	ovpnNamespaceRunning = func(string) bool { return true }

	for _, up := range []bool{true, false} {
		uc5OvlHealthSwapExecCtx(t, func(string) *exec.Cmd {
			if up {
				return uc5OvlHealthOK()
			}
			return uc5OvlHealthFail()
		})
		e := checkOpenVPNNamespace("EXIT-5", 5)
		if e.IsConnected != up || (e.HealthStatus == "healthy") != up {
			t.Errorf("tunnel=%v: %+v", up, e)
		}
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

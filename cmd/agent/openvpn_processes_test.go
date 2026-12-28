package main

import (
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

func TestOpenVPNProcessPattern(t *testing.T) {
	re := regexp.MustCompile(openvpnProcessPattern("/etc/openvpn/overlays/US-1.conf"))
	for cmdline, want := range map[string]bool{
		"openvpn --config /etc/openvpn/overlays/US-1.conf --daemon ovpn-US-1":          true,
		"/usr/sbin/openvpn --config /etc/openvpn/overlays/US-1.conf":                   true,
		"sudo pgrep -f /etc/openvpn/overlays/US-1.conf":                                false,
		"sudo ip netns exec ns-US-1 openvpn --config /etc/openvpn/overlays/US-1.conf":  false,
		"openvpn --config /etc/openvpn/overlays/US-12.conf --daemon ovpn-US-12":        false,
		"openvpn --config /etc/openvpn/overlays/US-1xconf --daemon ovpn-US-1":          false,
		"sudo pgrep -f " + openvpnProcessPattern("/etc/openvpn/overlays/US-1.conf"):    false,
		"sudo -n pkill -f " + openvpnProcessPattern("/etc/openvpn/overlays/US-1.conf"): false,
	} {
		if re.MatchString(cmdline) != want {
			t.Errorf("%q: want %v", cmdline, want)
		}
	}
}

// This runs after every config sync, so on every reconnect to the gateway. An
// exit that works must keep its connection.
func TestStopDuplicateOpenVPN(t *testing.T) {
	for pids, want := range map[string]bool{"": false, "4711\n": false, "4711\n4712\n": true} {
		var killed []string
		uc5OvlHealthSwapExec(t, func(joined, name string, args []string) *exec.Cmd {
			switch name {
			case "pgrep":
				return uc5OvlHealthPrintf(pids)
			case "kill":
				killed = append(killed, args...)
			}
			return uc5OvlHealthOK()
		})
		got := stopDuplicateOpenVPN("US-1")
		if got != want || strings.Join(killed, " ") != map[bool]string{true: "4711 4712"}[want] {
			t.Errorf("processes %q: %v, killed %v", pids, got, killed)
		}
	}
}

// Recovery must not touch exits while they are being started.
func TestOvpnRecoveryWaitsForTheStart(t *testing.T) {
	w, ran := newRecoverAgent(t)
	r := w.ovpnOverlayHealthRecovery
	r.startup = NewOvpnOverlayStartupManager(r.state, nil)
	r.startup.startMu.Lock()
	r.checkAndRecoverExits()
	if err := r.RecoverOne("OV-1"); err != errRecoveryRunning {
		t.Errorf("RecoverOne: %v", err)
	}
	if len(*ran) != 0 {
		t.Errorf("commands were run: %v", *ran)
	}
	r.startup.startMu.Unlock()
	if !r.cycle.TryLock() {
		t.Error("cycle is still locked")
	}
}

// systemd ends every process of a service that stops, so an exit must not
// belong to the service of the agent.
func TestStartOpenVPNDaemonInItsOwnScope(t *testing.T) {
	before := systemdRunning
	t.Cleanup(func() { systemdRunning = before })
	const direct = "ip netns exec ns-US-1 openvpn --config US-1.conf"
	const scoped = "systemd-run --scope --quiet --collect " + direct
	for _, tc := range []struct {
		name           string
		systemd, fails bool
		want           []string
	}{
		{"systemd", true, false, []string{scoped}},
		{"scope fails", true, true, []string{scoped, direct}},
		{"no systemd", false, false, []string{direct}},
	} {
		var ran []string
		systemdRunning = func() bool { return tc.systemd }
		uc5OvlHealthSwapExec(t, func(joined, name string, args []string) *exec.Cmd {
			ran = append(ran, strings.Join(append([]string{name}, args...), " "))
			if tc.fails && name == "systemd-run" {
				return exec.Command("false")
			}
			return uc5OvlHealthOK()
		})
		if _, err := startOpenVPNDaemon(strings.Fields(direct)); err != nil {
			t.Errorf("%s: %v", tc.name, err)
		}
		if strings.Join(ran, "\n") != strings.Join(tc.want, "\n") {
			t.Errorf("%s: ran %q, want %q", tc.name, ran, tc.want)
		}
	}
}

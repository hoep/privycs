package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fakeIPv6Conf points procIPv6ConfDir at a temp dir with the given
// accept_ra values per interface.
func fakeIPv6Conf(t *testing.T, values map[string]string) {
	t.Helper()
	dir := t.TempDir()
	for dev, v := range values {
		if err := os.MkdirAll(filepath.Join(dir, dev), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, dev, "accept_ra"), []byte(v+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	orig := procIPv6ConfDir
	t.Cleanup(func() { procIPv6ConfDir = orig })
	procIPv6ConfDir = dir
}

// Only the uplinks with accept_ra=1 are raised; 0 (user-space RA handling)
// and 2 (already right) stay untouched, and a v4+v6 uplink is set once.
func TestEnsureUplinkAcceptsRouterAdverts(t *testing.T) {
	fakeIPv6Conf(t, map[string]string{"eth0": "1", "eth0.100": "1", "ens19": "0", "ens20": "2"})
	var sysctls []string
	uc3WgHandlersSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case name == "ip" && args[0] == "-4":
			return exec.Command("printf", "default via 192.0.2.1 dev eth0 proto dhcp\ndefault via 192.0.2.9 dev ens19 metric 200\n")
		case name == "ip" && args[0] == "-6":
			return exec.Command("printf", "default via fe80::1 dev eth0 proto ra\ndefault via fe80::2 dev eth0.100\ndefault dev ens20\n")
		case name == "sysctl":
			sysctls = append(sysctls, strings.Join(args, " "))
		}
		return uc3WgHandlersTrue()
	})
	raiseUplinksAcceptRA()
	want := []string{"-w net/ipv6/conf/eth0/accept_ra=2", "-w net/ipv6/conf/eth0.100/accept_ra=2"}
	if strings.Join(sysctls, "|") != strings.Join(want, "|") {
		t.Fatalf("sysctl calls = %v, want %v", sysctls, want)
	}
}

func TestRaiseAcceptRA_ReportsSysctlFailure(t *testing.T) {
	fakeIPv6Conf(t, map[string]string{"eth0": "1"})
	uc3WgHandlersSwapExec(t, func(string, ...string) *exec.Cmd {
		return uc3WgHandlersStderr("permission denied")
	})
	if err := raiseAcceptRA("eth0"); err == nil || !strings.Contains(err.Error(), "permission denied") {
		t.Fatalf("err = %v, want sysctl failure", err)
	}
}

func TestRaiseAcceptRA_NoIPv6IsNotAnError(t *testing.T) {
	fakeIPv6Conf(t, map[string]string{})
	uc3WgHandlersSwapExec(t, func(string, ...string) *exec.Cmd {
		t.Fatal("no command expected")
		return nil
	})
	if err := raiseAcceptRA("eth0"); err != nil {
		t.Fatalf("err = %v", err)
	}
}

func TestIsValidUplinkName(t *testing.T) {
	for _, ok := range []string{"eth0", "eth0.100", "enp1s0f1", "br-lan", "wan_1"} {
		if !isValidUplinkName(ok) {
			t.Errorf("%q rejected", ok)
		}
	}
	for _, bad := range []string{"", ".", "..", "../x", "a/b", "eth0 x", "abcdefghijklmnop"} {
		if isValidUplinkName(bad) {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestEnsureUplinkAcceptsRouterAdverts_InertInTests(t *testing.T) {
	uc3WgHandlersSwapExec(t, func(string, ...string) *exec.Cmd {
		t.Fatal("no command expected in a test binary")
		return nil
	})
	ensureUplinkAcceptsRouterAdverts()
}

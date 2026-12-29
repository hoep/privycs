package main

import (
	"os/exec"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func TestPoolWithoutServer(t *testing.T) {
	for _, tc := range []struct{ pool, server, addrs, own string }{
		{"10.77.1.0/24", "10.77.1.1", "10.77.1.2-10.77.1.254", "10.77.1.1"},
		{"10.77.1.0/24", "10.77.1.254", "10.77.1.1-10.77.1.253", "10.77.1.254"},
		{"10.77.1.0/24", "10.77.1.100", "10.77.1.101-10.77.1.254", "10.77.1.100"},
		{"10.77.0.0/16", "10.77.255.254", "10.77.0.1-10.77.255.253", "10.77.255.254"},
		{"10.77.1.0/29", "10.77.1.1", "10.77.1.2-10.77.1.6", "10.77.1.1"},
		// Not an address devices could get: nothing changes.
		{"10.77.1.0/24", "", "10.77.1.0/24", ""},
		{"10.77.1.0/24", "10.77.1.0", "10.77.1.0/24", ""},
		{"10.77.1.0/24", "10.77.1.255", "10.77.1.0/24", ""},
		{"10.100.125.0/24", "10.100.130.254", "10.100.125.0/24", ""},
		{"10.77.1.0/30", "10.77.1.1", "10.77.1.0/30", ""},
		{"fd00::/112", "10.77.1.1", "fd00::/112", ""},
	} {
		if addrs, own := poolWithoutServer(tc.pool, tc.server); addrs != tc.addrs || own != tc.own {
			t.Errorf("%s with %q: %q %q, want %q %q", tc.pool, tc.server, addrs, own, tc.addrs, tc.own)
		}
	}
}

func TestIPSecServerAddressInConfig(t *testing.T) {
	config, err := NewIPSecConfigGenerator().GenerateConfig(&SwanctlConfig{Pools: map[string]*SwanctlPool{
		"p": {Name: "p", Addrs: "10.77.1.2-10.77.1.254", ServerAddr: "10.77.1.1"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if m := ipsecServerAddrLine.FindStringSubmatch(config); m == nil || m[1] != "10.77.1.1" {
		t.Errorf("server address not found in\n%s", config)
	}
}

func TestSyncIPSecServerAddresses(t *testing.T) {
	origExec, origRead := execCommand, readFileWithSudo
	t.Cleanup(func() { execCommand, readFileWithSudo = origExec, origRead })
	readFileWithSudo = func(path string) ([]byte, error) {
		return map[string][]byte{
			"/x/new.conf":  []byte("pools {\n    p {\n        # server address: 10.77.1.1\n"),
			"/x/kept.conf": []byte("        # server address: 10.77.2.1\n"),
			"/x/wg.conf":   []byte("        # server address: 10.77.3.1\n"),
		}[path], nil
	}
	var changes []string
	execCommand = func(name string, args ...string) *exec.Cmd {
		switch {
		case name == "find":
			return exec.Command("printf", "/x/new.conf\n/x/kept.conf\n/x/wg.conf\n")
		case args[0] == "-4":
			return exec.Command("printf", "%s", "1: lo    inet 127.0.0.1/8 scope host lo\n"+
				"1: lo    inet 10.77.2.1/32 scope global lo:privycs\n"+
				"1: lo    inet 10.77.9.1/32 scope global lo:privycs\n"+
				"1: lo    inet 10.88.0.1/32 scope global lo\n"+
				"5: wg0    inet 10.77.3.1/24 scope global wg0\n")
		}
		changes = append(changes, strings.Join(args, " "))
		return exec.Command("true")
	}
	syncIPSecServerAddressesOnHost()
	sort.Strings(changes)
	want := []string{"addr add 10.77.1.1/32 dev lo label lo:privycs", "addr del 10.77.9.1/32 dev lo"}
	if !reflect.DeepEqual(changes, want) {
		t.Errorf("changes %q, want %q", changes, want)
	}
}

func TestCoreDNSDoesNotBindIPSecServerAddresses(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(_ string, args ...string) *exec.Cmd {
		if args[0] == "-o" {
			return exec.Command("printf", "%s", "1: lo    inet 10.77.1.1/32 scope global lo:privycs\\       valid_lft forever\n2: eth0    inet 10.0.0.5/24 scope global eth0\n")
		}
		return exec.Command("printf", "%s", "1: lo:\n    inet 10.77.1.1/32 scope global lo:privycs\n2: eth0:\n    inet 10.0.0.5/24 scope global eth0\n")
	}
	m := &CoreDNSManager{}
	for name, got := range map[string]string{"addresses": m.getInternalIPs(), "targets": m.getInternalBindTargets()} {
		if strings.Contains(got, "10.77.1.1") || !strings.Contains(got, "10.0.0.5") {
			t.Errorf("%s: %q", name, got)
		}
	}
}

func TestOpenVPNStartFailure(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	log := "OpenVPN 2.6.14\nERROR: Cannot open TUN/TAP dev /dev/net/tun: No such file or directory (errno=2)\nExiting due to fatal error\n"
	var from string
	execCommand = func(name string, args ...string) *exec.Cmd {
		if name == "stat" {
			return exec.Command("printf", "1200\n")
		}
		from = args[1]
		return exec.Command("printf", "%s", log)
	}
	got := openVPNStartFailure(openVPNLogSize())
	if from != "+1201" || got != "ERROR: Cannot open TUN/TAP dev /dev/net/tun: No such file or directory (errno=2)" {
		t.Errorf("read from %q: %q", from, got)
	}
	log = "OpenVPN 2.6.14\n"
	if got := openVPNStartFailure(0); got != "" {
		t.Errorf("no error logged, got %q", got)
	}
}

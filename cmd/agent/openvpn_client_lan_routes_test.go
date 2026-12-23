package main

import (
	"errors"
	"net"
	"os/exec"
	"reflect"
	"strings"
	"testing"
)

func TestOpenVPNIrouteLine(t *testing.T) {
	for in, want := range map[string]string{
		"192.168.10.0/24":            "iroute 192.168.10.0 255.255.255.0",
		"192.168.10.0 255.255.255.0": "iroute 192.168.10.0 255.255.255.0",
		"fd12:3::/48":                "iroute-ipv6 fd12:3::/48",
	} {
		if got := openVPNIrouteLine(in); got != want {
			t.Errorf("%q -> %q, want %q", in, got, want)
		}
	}
}

func TestIrouteNetworks_ReadsBackWhatIsWritten(t *testing.T) {
	ccd := "ifconfig-push 10.8.0.2 255.255.255.0\n" + openVPNIrouteLine("192.168.10.0/24") + "\n" +
		openVPNIrouteLine("fd12:3::/48") + "\niroute 10.1.1.1\niroute bad\niroute 10.0.0.0 bad\n"
	var got []string
	for _, n := range irouteNetworks(ccd) {
		got = append(got, n.String())
	}
	if want := []string{"192.168.10.0/24", "fd12:3::/48", "10.1.1.1/32"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestClientLANRouteAllowed(t *testing.T) {
	_, own, _ := net.ParseCIDR("10.50.0.0/24")
	local := []net.Addr{&net.IPNet{IP: net.ParseIP("10.50.0.7"), Mask: own.Mask}}
	for cidr, want := range map[string]bool{
		"192.168.10.0/24": true,
		"10.50.0.0/24":    false, // the server's own network
		"10.50.0.128/25":  false, // part of it
		"10.0.0.0/8":      false, // contains it
		"0.0.0.0/0":       false,
	} {
		_, n, _ := net.ParseCIDR(cidr)
		if got := clientLANRouteAllowed(n, local); got != want {
			t.Errorf("%s allowed = %v, want %v", cidr, got, want)
		}
	}
}

// stubOpenVPNHost serves one CCD file and records the ip route commands.
func stubOpenVPNHost(t *testing.T, ccd string) *[]string {
	t.Helper()
	origRead, origExec := readFileWithSudo, execCommand
	t.Cleanup(func() { readFileWithSudo, execCommand = origRead, origExec })
	readFileWithSudo = func(path string) ([]byte, error) {
		switch {
		case strings.HasSuffix(path, "/ccd/branch"):
			return []byte(ccd), nil
		case strings.HasSuffix(path, "/ovnT.conf"):
			return []byte("dev tun\nifconfig 203.0.113.254 255.255.255.0\n"), nil
		}
		return nil, errors.New("not found")
	}
	var cmds []string
	execCommand = func(name string, args ...string) *exec.Cmd {
		line := name + " " + strings.Join(args, " ")
		if strings.Contains(line, "addr show") {
			return exec.Command("echo", "4: tun7    inet 203.0.113.254/24 scope global tun7")
		}
		if strings.HasPrefix(line, "ip route") {
			cmds = append(cmds, line)
		}
		if name == "cat" {
			return exec.Command("echo", "ifconfig 203.0.113.254 255.255.255.0")
		}
		return exec.Command("true")
	}
	return &cmds
}

func TestApplyAndRemoveOpenVPNClientLANRoutes(t *testing.T) {
	cmds := stubOpenVPNHost(t, "iroute 198.51.100.0 255.255.255.0\n")
	applyOpenVPNClientLANRoutes("ovnT", "branch")
	applyOpenVPNClientLANRoutes("ovnT", "unknown")
	applyOpenVPNClientLANRoutes("ovnT", "../etc")
	if want := []string{"ip route replace 198.51.100.0/24 dev tun7"}; !reflect.DeepEqual(*cmds, want) {
		t.Fatalf("apply: %v, want %v", *cmds, want)
	}
	*cmds = nil
	removeOpenVPNClientLANRoutes("ovnT", "iroute 198.51.100.0 255.255.255.0\niroute 192.0.2.0 255.255.255.0\n", "iroute 192.0.2.0 255.255.255.0\n")
	if want := []string{"ip route del 198.51.100.0/24 dev tun7"}; !reflect.DeepEqual(*cmds, want) {
		t.Fatalf("remove: %v, want %v", *cmds, want)
	}
}

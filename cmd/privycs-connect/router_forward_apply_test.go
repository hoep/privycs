package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestRouterForwarding_ApplyRemove_FakeExec drives the full apply/remove paths
// with a fake execCommand so no real sysctl/iptables/ip runs: `ip route show`
// returns a canned default route (so detectLANInterface resolves a LAN device),
// and every other command is a no-op success. This exercises the sysctl toggles,
// the FORWARD chain loops, the return-route installation, and the MASQUERADE
// path without mutating the test host.
func TestRouterForwarding_ApplyRemove_FakeExec(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		if name == "ip" && len(args) >= 2 && args[0] == "route" && args[1] == "show" {
			return exec.Command("printf", "%s", "default via 192.168.0.1 dev eth0\n")
		}
		return exec.Command("true")
	}

	log := NewLogger(false)
	cfg := &RouterConfig{
		Enabled:          true,
		AdvertisedRoutes: "192.168.1.0/24, fd00:cafe::/64",
		ReturnRoutes:     "10.100.110.0/24, fd00:110::/64",
		NAT:              true,
	}

	// Full apply then full remove -- must not panic and must run to completion.
	ApplyRouterForwarding(cfg, "privycs0", log)
	RemoveRouterForwarding(cfg, "privycs0", log)

	// Pure route-only variant (no NAT) exercises the non-masquerade branch.
	ApplyRouterForwarding(&RouterConfig{
		Enabled:          true,
		AdvertisedRoutes: "10.0.0.0/24",
		ReturnRoutes:     "10.100.110.0/24",
		NAT:              false,
	}, "privycs0", log)
}

// TestRouterForwarding_GuardBranches pins the no-op guards: a nil or disabled
// config must return before any command is issued.
func TestRouterForwarding_GuardBranches(t *testing.T) {
	log := NewLogger(false)
	ApplyRouterForwarding(nil, "privycs0", log)
	ApplyRouterForwarding(&RouterConfig{Enabled: false}, "privycs0", log)
	RemoveRouterForwarding(nil, "privycs0", log)
	RemoveRouterForwarding(&RouterConfig{Enabled: false}, "privycs0", log)
}

// TestWriteWireGuardConf_RouterMode verifies router mode writes "Table = off"
// and skips the full-tunnel route-preservation block.
func TestWriteWireGuardConf_RouterMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "router.conf")
	cfg := &EnrolledConfig{}
	cfg.Interface.PrivateKey = "PRIV"
	cfg.Interface.Address = "10.100.110.5/32"
	cfg.Interface.DNS = "1.1.1.1"
	cfg.Peer.PublicKey = "PUB"
	cfg.Peer.Endpoint = "1.2.3.4:51820"
	cfg.Peer.AllowedIPs = "10.100.110.0/24"
	cfg.Peer.PersistentKeepalive = 25
	cfg.Router = &RouterConfig{Enabled: true, AdvertisedRoutes: "192.168.1.0/24", ReturnRoutes: "10.100.110.0/24"}

	if err := WriteWireGuardConf(cfg, path); err != nil {
		t.Fatalf("WriteWireGuardConf: %v", err)
	}
	b, _ := os.ReadFile(path)
	s := string(b)
	if !strings.Contains(s, "Table = off") {
		t.Error("router mode must write Table = off")
	}
	if strings.Contains(s, "PostUp") {
		t.Error("router mode must not add full-tunnel route-preservation PostUp")
	}
	if !strings.Contains(s, "AllowedIPs = 10.100.110.0/24") {
		t.Error("peer AllowedIPs missing")
	}
}

// TestWriteWireGuardConf_NonRouterSplit verifies a non-router, non-full-tunnel
// config gets neither Table=off nor route-preservation.
func TestWriteWireGuardConf_NonRouterSplit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "split.conf")
	cfg := &EnrolledConfig{}
	cfg.Interface.PrivateKey = "PRIV"
	cfg.Interface.Address = "10.100.20.5/32"
	cfg.Peer.PublicKey = "PUB"
	cfg.Peer.Endpoint = "1.2.3.4:51820"
	cfg.Peer.AllowedIPs = "10.0.0.0/8" // split, not full tunnel
	cfg.Peer.PersistentKeepalive = 25

	if err := WriteWireGuardConf(cfg, path); err != nil {
		t.Fatalf("WriteWireGuardConf: %v", err)
	}
	s := string(mustRead(t, path))
	if strings.Contains(s, "Table = off") {
		t.Error("non-router config must not write Table = off")
	}
}

func mustRead(t *testing.T, p string) []byte {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("read %s: %v", p, err)
	}
	return b
}

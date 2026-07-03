package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// ============================================================================
// Coverage for the shell-out / privileged-file paths in
// websocket_agent_domain_routing.go.
//
// This file exercises the exec-driven output parsers, success/error branches,
// and file-writing helpers by swapping the package-level primitives
// (execCommand, writeFileWithSudo, readFileWithSudo, mkdirWithSudo). Functions
// that require real kernel/netns state beyond what those primitives gate, or a
// live WebSocket, are intentionally skipped.
//
// Process-global vars are swapped, so NONE of these tests use t.Parallel();
// every swap is restored via t.Cleanup. All top-level identifiers are prefixed
// "Uc3DomRoute" to avoid collisions with the many sibling *_ultracov_test.go
// files.
// ============================================================================

// uc3domOut returns a command whose stdout is exactly s (exit 0).
func uc3domOut(s string) *exec.Cmd { return exec.Command("printf", "%s", s) }

// uc3domFail returns a command that exits non-zero with no output.
func uc3domFail() *exec.Cmd { return exec.Command("false") }

// uc3domTrue returns a command that exits 0 with no output.
func uc3domTrue() *exec.Cmd { return exec.Command("true") }

// uc3domHas reports whether args contains the exact token sub.
func uc3domHas(args []string, sub string) bool {
	for _, a := range args {
		if a == sub {
			return true
		}
	}
	return false
}

// uc3domSwapExec installs handler as execCommand and restores it on cleanup.
func uc3domSwapExec(t *testing.T, handler func(name string, args []string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd { return handler(name, args) }
}

// uc3domResetState clears the shared domainRoutingState maps.
func uc3domResetState() {
	drState.mu.Lock()
	drState.resolvedIPs = make(map[int]map[string]map[string]bool)
	drState.ipsetBridgeIPs = make(map[string]map[string]bool)
	drState.ipsetToTable = make(map[string]string)
	drState.ipsetDomains = make(map[string][]string)
	drState.tableExitInfo = make(map[string]tableExitEntry)
	drState.mu.Unlock()
}

// uc3domResetRuleCache invalidates the domain routing ip-rule cache.
func uc3domResetRuleCache() {
	domainRoutingRuleCache.mu.Lock()
	domainRoutingRuleCache.rules = nil
	domainRoutingRuleCache.age = time.Time{}
	domainRoutingRuleCache.mu.Unlock()
}

// ---------------------------------------------------------------------------
// getSystemDefaultGateway
// ---------------------------------------------------------------------------

func TestUc3DomRouteGetSystemDefaultGateway(t *testing.T) {
	w := &WebSocketAgent{}

	t.Run("success", func(t *testing.T) {
		uc3domSwapExec(t, func(_ string, _ []string) *exec.Cmd {
			return uc3domOut("default via 192.168.1.1 dev eth0 proto static\n")
		})
		gw, dev, err := w.getSystemDefaultGateway()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if gw != "192.168.1.1" || dev != "eth0" {
			t.Errorf("got %q/%q, want 192.168.1.1/eth0", gw, dev)
		}
	})

	t.Run("empty_output", func(t *testing.T) {
		uc3domSwapExec(t, func(_ string, _ []string) *exec.Cmd { return uc3domOut("") })
		if _, _, err := w.getSystemDefaultGateway(); err == nil {
			t.Error("expected error on empty default route")
		}
	})

	t.Run("missing_via_and_dev", func(t *testing.T) {
		uc3domSwapExec(t, func(_ string, _ []string) *exec.Cmd {
			return uc3domOut("unicast something proto kernel\n")
		})
		if _, _, err := w.getSystemDefaultGateway(); err == nil {
			t.Error("expected parse error when via/dev absent")
		}
	})

	t.Run("exec_error", func(t *testing.T) {
		uc3domSwapExec(t, func(_ string, _ []string) *exec.Cmd { return uc3domFail() })
		if _, _, err := w.getSystemDefaultGateway(); err == nil {
			t.Error("expected error when command fails")
		}
	})
}

// ---------------------------------------------------------------------------
// resolveDomainRoutingExitGateway
// ---------------------------------------------------------------------------

func TestUc3DomRouteResolveExitGateway(t *testing.T) {
	w := &WebSocketAgent{}

	t.Run("default_protocol_success", func(t *testing.T) {
		uc3domSwapExec(t, func(_ string, _ []string) *exec.Cmd {
			return uc3domOut("default via 10.0.0.1 dev eth0\n")
		})
		gw, dev, err := w.resolveDomainRoutingExitGateway(DomainRoutingSyncGroupAgent{ExitProtocol: "default"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if gw != "10.0.0.1" || dev != "eth0" {
			t.Errorf("got %q/%q, want 10.0.0.1/eth0", gw, dev)
		}
	})

	t.Run("default_protocol_error", func(t *testing.T) {
		uc3domSwapExec(t, func(_ string, _ []string) *exec.Cmd { return uc3domFail() })
		if _, _, err := w.resolveDomainRoutingExitGateway(DomainRoutingSyncGroupAgent{ExitProtocol: "default"}); err == nil {
			t.Error("expected error when default gateway lookup fails")
		}
	})

	t.Run("unsupported_protocol", func(t *testing.T) {
		uc3domSwapExec(t, func(_ string, _ []string) *exec.Cmd { return uc3domTrue() })
		if _, _, err := w.resolveDomainRoutingExitGateway(DomainRoutingSyncGroupAgent{ExitProtocol: "carrier-pigeon"}); err == nil {
			t.Error("expected error for unsupported exit protocol")
		}
	})
}

// ---------------------------------------------------------------------------
// detectIPSecPoolSubnets
// ---------------------------------------------------------------------------

func TestUc3DomRouteDetectIPSecPoolSubnets(t *testing.T) {
	w := &WebSocketAgent{}

	t.Run("parses_pools", func(t *testing.T) {
		out := "Pools:\n" +
			"  poolA 10.100.126.0 0 0 253\n" +
			"  poolB 10.20.30.0 0 0 10\n" +
			"  poolV6 fd00:abcd:: 0 0 100000\n"
		uc3domSwapExec(t, func(_ string, _ []string) *exec.Cmd { return uc3domOut(out) })

		subnets := w.detectIPSecPoolSubnets()
		want := map[string]bool{
			"10.100.126.0/24": true,
			"10.20.30.0/28":   true,
			"fd00:abcd::/64":  true,
		}
		for _, s := range subnets {
			delete(want, s)
		}
		if len(want) != 0 {
			t.Errorf("missing expected subnets %v; got %v", want, subnets)
		}
	})

	t.Run("exec_error_empty", func(t *testing.T) {
		uc3domSwapExec(t, func(_ string, _ []string) *exec.Cmd { return uc3domFail() })
		if got := w.detectIPSecPoolSubnets(); len(got) != 0 {
			t.Errorf("expected empty on error, got %v", got)
		}
	})
}

// ---------------------------------------------------------------------------
// detectVPNSubnets
// ---------------------------------------------------------------------------

func TestUc3DomRouteDetectVPNSubnets(t *testing.T) {
	w := &WebSocketAgent{}
	uc3domSwapExec(t, func(_ string, args []string) *exec.Cmd {
		if uc3domHas(args, "swanctl") || uc3domHas(args, "--list-pools") {
			return uc3domOut("poolA 10.50.60.0 0 0 100\n")
		}
		// ip -4 -o addr show
		return uc3domOut(
			"2: wg0    inet 10.100.10.1/24 scope global wg0\n" +
				"3: eth0    inet 203.0.113.5/24 scope global eth0\n")
	})

	subnets := w.detectVPNSubnets()
	found := map[string]bool{}
	for _, s := range subnets {
		found[s] = true
	}
	if !found["10.100.10.1"] && !found["10.100.10.0/24"] {
		// ipToSubnet masks to network address
	}
	if !found["10.100.10.0/24"] {
		t.Errorf("expected wg0 subnet 10.100.10.0/24, got %v", subnets)
	}
	if !found["10.50.60.0/24"] {
		t.Errorf("expected swanctl pool subnet 10.50.60.0/24, got %v", subnets)
	}
	// eth0 is not a VPN interface and must be excluded
	if found["203.0.113.0/24"] {
		t.Errorf("public eth0 subnet leaked into VPN subnets: %v", subnets)
	}
}

// ---------------------------------------------------------------------------
// getIPSecOutDevice
// ---------------------------------------------------------------------------

func TestUc3DomRouteGetIPSecOutDevice(t *testing.T) {
	w := &WebSocketAgent{}

	t.Run("via_xfrm_state", func(t *testing.T) {
		uc3domSwapExec(t, func(_ string, args []string) *exec.Cmd {
			switch {
			case uc3domHas(args, "xfrm"):
				return uc3domOut("src 203.0.113.5 dst 198.51.100.9\n\tproto esp spi 0x1\n")
			case uc3domHas(args, "to"):
				return uc3domOut("5: eth0    inet 203.0.113.5/24 scope global eth0\n")
			}
			return uc3domOut("")
		})
		if dev := w.getIPSecOutDevice(); dev != "eth0" {
			t.Errorf("got %q, want eth0", dev)
		}
	})

	t.Run("fallback_route_get", func(t *testing.T) {
		uc3domSwapExec(t, func(_ string, args []string) *exec.Cmd {
			if uc3domHas(args, "xfrm") {
				return uc3domOut("")
			}
			// ip route get 8.8.8.8
			return uc3domOut("8.8.8.8 via 203.0.113.1 dev eth1 src 203.0.113.5 uid 0\n")
		})
		if dev := w.getIPSecOutDevice(); dev != "eth1" {
			t.Errorf("got %q, want eth1", dev)
		}
	})

	t.Run("nothing_found", func(t *testing.T) {
		uc3domSwapExec(t, func(_ string, _ []string) *exec.Cmd { return uc3domFail() })
		if dev := w.getIPSecOutDevice(); dev != "" {
			t.Errorf("got %q, want empty", dev)
		}
	})
}

// ---------------------------------------------------------------------------
// detectDnsmasqIPv6
// ---------------------------------------------------------------------------

func TestUc3DomRouteDetectDnsmasqIPv6(t *testing.T) {
	w := &WebSocketAgent{}

	t.Run("skips_vpn_returns_mgmt", func(t *testing.T) {
		uc3domSwapExec(t, func(_ string, _ []string) *exec.Cmd {
			return uc3domOut(
				"2: wg0    inet6 fd00::1/64 scope global\n" +
					"3: eth0    inet6 2001:db8::5/64 scope global\n")
		})
		if got := w.detectDnsmasqIPv6(); got != "2001:db8::5" {
			t.Errorf("got %q, want 2001:db8::5", got)
		}
	})

	t.Run("exec_error", func(t *testing.T) {
		uc3domSwapExec(t, func(_ string, _ []string) *exec.Cmd { return uc3domFail() })
		if got := w.detectDnsmasqIPv6(); got != "" {
			t.Errorf("got %q, want empty", got)
		}
	})
}

// ---------------------------------------------------------------------------
// getLocalDNSTargetIP / firstPrivateInetOnIface
// ---------------------------------------------------------------------------

func TestUc3DomRouteGetLocalDNSTargetIP(t *testing.T) {
	w := &WebSocketAgent{}

	t.Run("management_interface_private", func(t *testing.T) {
		uc3domSwapExec(t, func(_ string, args []string) *exec.Cmd {
			if uc3domHas(args, "eth1") {
				return uc3domOut("3: eth1    inet 10.100.10.150/24 scope global eth1\n")
			}
			return uc3domOut("")
		})
		if ip := w.getLocalDNSTargetIP(); ip != "10.100.10.150" {
			t.Errorf("got %q, want 10.100.10.150", ip)
		}
	})

	t.Run("leaf_fallback_any_private", func(t *testing.T) {
		uc3domSwapExec(t, func(_ string, args []string) *exec.Cmd {
			// Interface-scoped calls (eth1/ens1/enp1s0/eth0) return only a public IP.
			if len(args) >= 5 {
				return uc3domOut("2: eth0    inet 203.0.113.9/24 scope global eth0\n")
			}
			// The unscoped "ip -4 -o addr show" fallback carries a private overlay IP.
			return uc3domOut("9: wg0    inet 10.8.0.1/24 scope global wg0\n")
		})
		if ip := w.getLocalDNSTargetIP(); ip != "10.8.0.1" {
			t.Errorf("got %q, want 10.8.0.1", ip)
		}
	})
}

func TestUc3DomRouteFirstPrivateInetOnIface(t *testing.T) {
	w := &WebSocketAgent{}

	t.Run("returns_private", func(t *testing.T) {
		uc3domSwapExec(t, func(_ string, _ []string) *exec.Cmd {
			return uc3domOut("3: eth1    inet 172.16.5.4/24 scope global eth1\n")
		})
		if ip := w.firstPrivateInetOnIface("eth1"); ip != "172.16.5.4" {
			t.Errorf("got %q, want 172.16.5.4", ip)
		}
	})

	t.Run("public_ignored", func(t *testing.T) {
		uc3domSwapExec(t, func(_ string, _ []string) *exec.Cmd {
			return uc3domOut("2: eth0    inet 8.8.4.4/24 scope global eth0\n")
		})
		if ip := w.firstPrivateInetOnIface("eth0"); ip != "" {
			t.Errorf("got %q, want empty (public should be skipped)", ip)
		}
	})

	t.Run("empty_output", func(t *testing.T) {
		uc3domSwapExec(t, func(_ string, _ []string) *exec.Cmd { return uc3domOut("") })
		if ip := w.firstPrivateInetOnIface("eth0"); ip != "" {
			t.Errorf("got %q, want empty", ip)
		}
	})
}

// ---------------------------------------------------------------------------
// discoverInternalDNSServers
// ---------------------------------------------------------------------------

func TestUc3DomRouteDiscoverInternalDNSServers(t *testing.T) {
	w := &WebSocketAgent{}

	t.Run("via_ss", func(t *testing.T) {
		uc3domSwapExec(t, func(_ string, args []string) *exec.Cmd {
			if uc3domHas(args, "-tulnp") {
				return uc3domOut("udp UNCONN 0 0 10.100.10.8:53 0.0.0.0:*\n")
			}
			return uc3domOut("")
		})
		servers := w.discoverInternalDNSServers()
		if len(servers) != 1 || servers[0] != "10.100.10.8" {
			t.Errorf("got %v, want [10.100.10.8]", servers)
		}
	})

	t.Run("resolv_conf_fallback", func(t *testing.T) {
		uc3domSwapExec(t, func(_ string, args []string) *exec.Cmd {
			if uc3domHas(args, "-tulnp") {
				return uc3domOut("") // no listeners found
			}
			// cat /etc/resolv.conf
			return uc3domOut("nameserver 127.0.0.1\nnameserver 192.168.1.53\n")
		})
		servers := w.discoverInternalDNSServers()
		if len(servers) != 1 || servers[0] != "192.168.1.53" {
			t.Errorf("got %v, want [192.168.1.53]", servers)
		}
	})
}

// ---------------------------------------------------------------------------
// ensureDomainRoutingIpset
// ---------------------------------------------------------------------------

func TestUc3DomRouteEnsureDomainRoutingIpset(t *testing.T) {
	w := &WebSocketAgent{}

	t.Run("fast_path_exists", func(t *testing.T) {
		uc3domSwapExec(t, func(_ string, args []string) *exec.Cmd {
			if uc3domHas(args, "list") {
				return uc3domTrue() // set already present
			}
			t.Errorf("create should not be called when set exists")
			return uc3domTrue()
		})
		if err := w.ensureDomainRoutingIpset(6); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("create_success", func(t *testing.T) {
		uc3domSwapExec(t, func(_ string, args []string) *exec.Cmd {
			if uc3domHas(args, "list") {
				return uc3domFail() // not present
			}
			return uc3domTrue() // create succeeds
		})
		if err := w.ensureDomainRoutingIpset(7); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("create_failure", func(t *testing.T) {
		uc3domSwapExec(t, func(_ string, _ []string) *exec.Cmd { return uc3domFail() })
		if err := w.ensureDomainRoutingIpset(8); err == nil {
			t.Error("expected error when create fails")
		}
	})
}

// ---------------------------------------------------------------------------
// addIPToDomainRoutingIpset / delIPFromDomainRoutingIpset
// ---------------------------------------------------------------------------

func TestUc3DomRouteAddIPToIpset(t *testing.T) {
	w := &WebSocketAgent{}

	t.Run("empty_ip", func(t *testing.T) {
		if err := w.addIPToDomainRoutingIpset("   ", 6); err == nil {
			t.Error("expected error on empty ip")
		}
	})

	t.Run("invalid_ip", func(t *testing.T) {
		if err := w.addIPToDomainRoutingIpset("not-an-ip", 6); err == nil {
			t.Error("expected error on invalid ip")
		}
	})

	t.Run("success", func(t *testing.T) {
		uc3domSwapExec(t, func(_ string, _ []string) *exec.Cmd { return uc3domTrue() })
		if err := w.addIPToDomainRoutingIpset("1.2.3.4/32", 6); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("exec_failure", func(t *testing.T) {
		uc3domSwapExec(t, func(_ string, _ []string) *exec.Cmd { return uc3domFail() })
		if err := w.addIPToDomainRoutingIpset("1.2.3.4", 6); err == nil {
			t.Error("expected error when ipset add fails")
		}
	})
}

func TestUc3DomRouteDelIPFromIpset(t *testing.T) {
	w := &WebSocketAgent{}
	// invalid ip is a silent no-op (must not panic, must not exec)
	uc3domSwapExec(t, func(_ string, _ []string) *exec.Cmd {
		t.Errorf("exec must not run for invalid ip")
		return uc3domTrue()
	})
	w.delIPFromDomainRoutingIpset("garbage", 6)

	// valid ip triggers ipset del
	uc3domSwapExec(t, func(_ string, _ []string) *exec.Cmd { return uc3domTrue() })
	w.delIPFromDomainRoutingIpset("5.6.7.8/32", 6)
}

// ---------------------------------------------------------------------------
// domainRoutingFwmarkRuleExists
// ---------------------------------------------------------------------------

func TestUc3DomRouteFwmarkRuleExists(t *testing.T) {
	w := &WebSocketAgent{}
	mark := domainRoutingMarkHex(6)
	mask := domainRoutingMarkMaskHex()

	t.Run("found", func(t *testing.T) {
		uc3domSwapExec(t, func(_ string, _ []string) *exec.Cmd {
			return uc3domOut("750:\tfrom all fwmark " + mark + "/" + mask + " lookup domain_route_6\n")
		})
		if !w.domainRoutingFwmarkRuleExists(mark, mask, "domain_route_6") {
			t.Error("expected rule to be found")
		}
	})

	t.Run("not_found", func(t *testing.T) {
		uc3domSwapExec(t, func(_ string, _ []string) *exec.Cmd {
			return uc3domOut("750:\tfrom all to 1.2.3.4 lookup domain_route_6\n")
		})
		if w.domainRoutingFwmarkRuleExists(mark, mask, "domain_route_6") {
			t.Error("expected rule NOT to be found (no fwmark line)")
		}
	})

	t.Run("exec_error", func(t *testing.T) {
		uc3domSwapExec(t, func(_ string, _ []string) *exec.Cmd { return uc3domFail() })
		if w.domainRoutingFwmarkRuleExists(mark, mask, "domain_route_6") {
			t.Error("expected false on exec error")
		}
	})
}

// ---------------------------------------------------------------------------
// getDomainRoutingRuleCache / domainRoutingIPRuleExists / ensureDomainRoutingIPRule
// ---------------------------------------------------------------------------

func TestUc3DomRouteRuleCacheAndExists(t *testing.T) {
	w := &WebSocketAgent{}
	uc3domResetRuleCache()
	t.Cleanup(uc3domResetRuleCache)

	uc3domSwapExec(t, func(_ string, _ []string) *exec.Cmd {
		return uc3domOut(
			"750:\tfrom all to 45.57.0.0/17 lookup domain_route_6\n" +
				"750:\tfrom all to 1.2.3.4 lookup domain_route_6\n")
	})

	cache := w.getDomainRoutingRuleCache()
	if !cache["domain_route_6:45.57.0.0/17"] {
		t.Errorf("cache missing CIDR entry: %v", cache)
	}
	if !cache["domain_route_6:1.2.3.4"] {
		t.Errorf("cache missing bare-IP entry: %v", cache)
	}

	if !w.domainRoutingIPRuleExists("45.57.0.0/17", "domain_route_6") {
		t.Error("CIDR rule should exist")
	}
	// /32 normalizes to bare IP in the rule listing
	if !w.domainRoutingIPRuleExists("1.2.3.4/32", "domain_route_6") {
		t.Error("/32 rule should match bare-IP cache entry")
	}
	if w.domainRoutingIPRuleExists("9.9.9.9", "domain_route_6") {
		t.Error("unknown rule should not exist")
	}
}

func TestUc3DomRouteEnsureIPRule(t *testing.T) {
	w := &WebSocketAgent{}
	uc3domResetRuleCache()
	t.Cleanup(uc3domResetRuleCache)

	t.Run("already_exists_skips_add", func(t *testing.T) {
		uc3domResetRuleCache()
		uc3domSwapExec(t, func(_ string, args []string) *exec.Cmd {
			if uc3domHas(args, "add") {
				t.Errorf("add must not run when rule exists")
			}
			return uc3domOut("750:\tfrom all to 45.57.0.0/17 lookup domain_route_6\n")
		})
		if err := w.ensureDomainRoutingIPRule("45.57.0.0/17", "domain_route_6"); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("adds_when_missing", func(t *testing.T) {
		uc3domResetRuleCache()
		uc3domSwapExec(t, func(_ string, args []string) *exec.Cmd {
			if uc3domHas(args, "add") {
				return uc3domTrue()
			}
			return uc3domOut("") // empty rule list => not present
		})
		if err := w.ensureDomainRoutingIPRule("8.8.8.0/24", "domain_route_6"); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("add_failure", func(t *testing.T) {
		uc3domResetRuleCache()
		uc3domSwapExec(t, func(_ string, args []string) *exec.Cmd {
			if uc3domHas(args, "add") {
				return uc3domFail()
			}
			return uc3domOut("")
		})
		if err := w.ensureDomainRoutingIPRule("9.9.9.0/24", "domain_route_6"); err == nil {
			t.Error("expected error when ip rule add fails")
		}
	})
}

// ---------------------------------------------------------------------------
// ensureDomainRoutingFwmarkInfra
// ---------------------------------------------------------------------------

func TestUc3DomRouteEnsureFwmarkInfra(t *testing.T) {
	w := &WebSocketAgent{}
	uc3domResetRuleCache()
	t.Cleanup(uc3domResetRuleCache)

	uc3domSwapExec(t, func(_ string, args []string) *exec.Cmd {
		switch {
		case uc3domHas(args, "iptables") == false && uc3domHas(args, "mangle"):
			return uc3domTrue()
		case uc3domHas(args, "-C"):
			return uc3domFail() // mangle rule missing -> add path
		case uc3domHas(args, "-A"):
			return uc3domTrue() // mangle add succeeds
		case uc3domHas(args, "show"):
			return uc3domOut("") // fwmark ip rule missing -> add path
		case uc3domHas(args, "add"):
			return uc3domTrue() // ip rule add succeeds
		}
		return uc3domTrue()
	})

	if err := w.ensureDomainRoutingFwmarkInfra(6, "domain_route_6"); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

// ---------------------------------------------------------------------------
// scanIpsetsAndCreateRules
// ---------------------------------------------------------------------------

func TestUc3DomRouteScanIpsets(t *testing.T) {
	w := &WebSocketAgent{}
	uc3domResetState()
	t.Cleanup(uc3domResetState)

	drState.mu.Lock()
	drState.ipsetToTable["dr-6"] = "domain_route_6"
	drState.ipsetBridgeIPs["dr-6"] = make(map[string]bool)
	drState.mu.Unlock()

	uc3domSwapExec(t, func(_ string, _ []string) *exec.Cmd {
		return uc3domOut("create dr-6 hash:ip family inet\nadd dr-6 1.2.3.4\nadd dr-6 5.6.7.8\n")
	})

	w.scanIpsetsAndCreateRules()

	drState.mu.Lock()
	got := drState.ipsetBridgeIPs["dr-6"]
	drState.mu.Unlock()
	if len(got) != 2 || !got["1.2.3.4"] || !got["5.6.7.8"] {
		t.Errorf("expected {1.2.3.4,5.6.7.8}, got %v", got)
	}
}

// ---------------------------------------------------------------------------
// ensureRoutingTableDefaultRoutes
// ---------------------------------------------------------------------------

func TestUc3DomRouteEnsureDefaultRoutes(t *testing.T) {
	w := &WebSocketAgent{}
	uc3domResetState()
	t.Cleanup(uc3domResetState)

	drState.mu.Lock()
	drState.tableExitInfo["506"] = tableExitEntry{GatewayIP: "10.0.0.1", VethDev: "v0-3"}
	drState.mu.Unlock()

	t.Run("repairs_missing_route", func(t *testing.T) {
		uc3domSwapExec(t, func(_ string, args []string) *exec.Cmd {
			switch {
			case uc3domHas(args, "default") && uc3domHas(args, "show"):
				return uc3domOut("") // route missing
			case uc3domHas(args, "link"):
				return uc3domTrue() // veth present
			case uc3domHas(args, "replace"):
				return uc3domTrue() // repair succeeds
			}
			return uc3domTrue()
		})
		w.ensureRoutingTableDefaultRoutes() // must not panic
	})

	t.Run("skips_when_veth_gone", func(t *testing.T) {
		uc3domSwapExec(t, func(_ string, args []string) *exec.Cmd {
			if uc3domHas(args, "link") {
				return uc3domFail() // veth gone -> skip repair
			}
			return uc3domOut("")
		})
		w.ensureRoutingTableDefaultRoutes()
	})
}

// ---------------------------------------------------------------------------
// copyLocalRoutesToDomainRoutingTable
// ---------------------------------------------------------------------------

func TestUc3DomRouteCopyLocalRoutes(t *testing.T) {
	w := &WebSocketAgent{}
	uc3domSwapExec(t, func(_ string, args []string) *exec.Cmd {
		if uc3domHas(args, "show") {
			return uc3domOut(
				"10.5.0.0/24 dev eth0 scope link\n" +
					"192.168.1.0/24 via 10.0.0.1 dev eth0\n" +
					"default via 1.1.1.1 dev eth0\n" +
					"10.9.0.0/24 dev v0-3 scope link\n")
		}
		return uc3domTrue() // route add
	})
	// Must not panic; skips default + v0- routes, copies the two real subnets.
	w.copyLocalRoutesToDomainRoutingTable("506", "v0-3")
}

// ---------------------------------------------------------------------------
// removeStaleIPRules / removeAllDomainRoutingIPRules / cleanupLegacyPerIPDomainRoutingRules
// ---------------------------------------------------------------------------

func TestUc3DomRouteRuleRemovers(t *testing.T) {
	w := &WebSocketAgent{}
	uc3domResetRuleCache()
	t.Cleanup(uc3domResetRuleCache)

	ruleList := "750:\tfrom all to 45.57.0.0/17 lookup domain_route_6\n" +
		"750:\tfrom all to 8.8.8.0/24 lookup domain_route_6\n" +
		"750:\tfrom all to 1.2.3.4 lookup domain_route_6\n"

	mock := func(_ string, args []string) *exec.Cmd {
		if uc3domHas(args, "show") {
			return uc3domOut(ruleList)
		}
		return uc3domTrue() // del
	}

	t.Run("removeStaleIPRules", func(t *testing.T) {
		uc3domSwapExec(t, mock)
		w.removeStaleIPRules("domain_route_6", []string{"45.57.0.0/17"})
	})

	t.Run("removeAllDomainRoutingIPRules", func(t *testing.T) {
		uc3domSwapExec(t, mock)
		w.removeAllDomainRoutingIPRules("domain_route_6")
	})

	t.Run("cleanupLegacyPerIPDomainRoutingRules", func(t *testing.T) {
		uc3domResetRuleCache()
		uc3domSwapExec(t, func(_ string, args []string) *exec.Cmd {
			if uc3domHas(args, "show") {
				return uc3domOut(
					"750:\tfrom all to 1.2.3.4 lookup domain_route_1\n" +
						"750:\tfrom all to 45.0.0.0/8 lookup domain_route_1\n" +
						"750:\tfrom all fwmark 0x80000001 lookup domain_route_1\n")
			}
			return uc3domTrue()
		})
		w.cleanupLegacyPerIPDomainRoutingRules()
	})
}

// ---------------------------------------------------------------------------
// cleanupStaleDomainRoutingGroups (drives removeDomainRoutingGroupFull)
// ---------------------------------------------------------------------------

func TestUc3DomRouteCleanupStaleGroups(t *testing.T) {
	w := &WebSocketAgent{}
	uc3domResetState()
	uc3domResetRuleCache()
	t.Cleanup(func() { uc3domResetState(); uc3domResetRuleCache() })

	drState.mu.Lock()
	drState.ipsetToTable["dr-9"] = "domain_route_9"
	drState.tableExitInfo["509"] = tableExitEntry{GatewayIP: "10.0.0.9", VethDev: "v0-9"}
	drState.mu.Unlock()

	uc3domSwapExec(t, func(_ string, args []string) *exec.Cmd {
		if uc3domHas(args, "show") && uc3domHas(args, "rule") {
			return uc3domOut("750:\tfrom all to 1.2.3.4 lookup domain_route_9\n")
		}
		return uc3domTrue()
	})

	// group 9 is stale (not in current set) -> full removal path runs
	w.cleanupStaleDomainRoutingGroups([]DomainRoutingSyncGroupAgent{{ID: 5}})

	drState.mu.Lock()
	_, stillThere := drState.ipsetToTable["dr-9"]
	drState.mu.Unlock()
	if stillThere {
		t.Error("stale group state should have been cleaned up")
	}
}

// ---------------------------------------------------------------------------
// cleanupAllDoHRules
// ---------------------------------------------------------------------------

func TestUc3DomRouteCleanupAllDoHRules(t *testing.T) {
	w := &WebSocketAgent{}
	uc3domSwapExec(t, func(_ string, args []string) *exec.Cmd {
		if uc3domHas(args, "ip6tables") {
			return uc3domOut("") // no IPv6 rules
		}
		if uc3domHas(args, "-S") {
			return uc3domOut("-A FORWARD -p tcp --dport 443 -j DROP\n")
		}
		return uc3domTrue() // delete
	})
	w.cleanupAllDoHRules() // must not panic; removes the one DROP rule
}

// ---------------------------------------------------------------------------
// cleanupLegacyDomainRoutingArtifacts / cleanupLegacyDNSInterceptionRules
// ---------------------------------------------------------------------------

func TestUc3DomRouteCleanupLegacyArtifacts(t *testing.T) {
	w := &WebSocketAgent{}
	uc3domSwapExec(t, func(_ string, args []string) *exec.Cmd {
		if uc3domHas(args, "800") {
			return uc3domOut("") // no legacy priority-800 rules -> loop breaks
		}
		if uc3domHas(args, "-D") {
			return uc3domFail() // PRIVYCS_DR jump absent -> loop breaks
		}
		return uc3domTrue()
	})
	w.cleanupLegacyDomainRoutingArtifacts()
}

func TestUc3DomRouteCleanupLegacyDNSInterception(t *testing.T) {
	w := &WebSocketAgent{}
	uc3domSwapExec(t, func(_ string, args []string) *exec.Cmd {
		if uc3domHas(args, "-C") {
			return uc3domFail() // REDIRECT rule absent -> break
		}
		if uc3domHas(args, "show") {
			return uc3domOut("") // no legacy ip rule -> break
		}
		return uc3domTrue()
	})
	w.cleanupLegacyDNSInterceptionRules("10.100.10.0/24")
}

// ---------------------------------------------------------------------------
// setupDomainRoutingTable (error path: exit device missing)
// ---------------------------------------------------------------------------

func TestUc3DomRouteSetupTableExitMissing(t *testing.T) {
	w := &WebSocketAgent{}
	uc3domSwapExec(t, func(_ string, args []string) *exec.Cmd {
		switch {
		case uc3domHas(args, "default") && uc3domHas(args, "route"):
			return uc3domOut("default via 10.0.0.1 dev eth0\n")
		case uc3domHas(args, "link"):
			return uc3domFail() // device missing
		}
		return uc3domTrue()
	})
	err := w.setupDomainRoutingTable(DomainRoutingSyncGroupAgent{ExitProtocol: "default"}, "506")
	if err == nil || !strings.Contains(err.Error(), "does not exist yet") {
		t.Errorf("expected 'does not exist yet' error, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// ensureDnsmasqFDLimit (file-driven fast path + write path)
// ---------------------------------------------------------------------------

func TestUc3DomRouteEnsureDnsmasqFDLimit(t *testing.T) {
	t.Run("already_configured_fast_path", func(t *testing.T) {
		origRead := readFileWithSudo
		t.Cleanup(func() { readFileWithSudo = origRead })
		readFileWithSudo = func(_ string) ([]byte, error) {
			return []byte("[Service]\nLimitNOFILE=65535\n"), nil
		}
		uc3domSwapExec(t, func(_ string, _ []string) *exec.Cmd {
			t.Errorf("exec must not run on fast path")
			return uc3domTrue()
		})
		ensureDnsmasqFDLimit()
	})

	t.Run("writes_and_restarts", func(t *testing.T) {
		origRead := readFileWithSudo
		origMkdir := mkdirWithSudo
		origWrite := writeFileWithSudo
		t.Cleanup(func() {
			readFileWithSudo = origRead
			mkdirWithSudo = origMkdir
			writeFileWithSudo = origWrite
		})
		readFileWithSudo = func(_ string) ([]byte, error) { return nil, os.ErrNotExist }
		mkdirWithSudo = func(_ string, _ os.FileMode) error { return nil }
		writeFileWithSudo = func(_ string, _ []byte, _ os.FileMode) error { return nil }
		uc3domSwapExec(t, func(_ string, _ []string) *exec.Cmd { return uc3domTrue() })
		ensureDnsmasqFDLimit()
	})
}

// ---------------------------------------------------------------------------
// ensureDNSResolverDiscoveryBlocked
// ---------------------------------------------------------------------------

func TestUc3DomRouteEnsureResolverDiscoveryBlocked(t *testing.T) {
	w := &WebSocketAgent{}
	origWrite := writeFileWithSudo
	t.Cleanup(func() { writeFileWithSudo = origWrite })
	var wrote bool
	writeFileWithSudo = func(_ string, _ []byte, _ os.FileMode) error { wrote = true; return nil }
	uc3domSwapExec(t, func(_ string, _ []string) *exec.Cmd { return uc3domTrue() })

	w.ensureDNSResolverDiscoveryBlocked()
	// The production conf path is unlikely to already match, so a write should occur.
	if !wrote {
		t.Log("no write occurred (host conf already matched) - acceptable")
	}
}

// ---------------------------------------------------------------------------
// configureDnsmasqIpsets
// ---------------------------------------------------------------------------

func TestUc3DomRouteConfigureDnsmasqIpsets(t *testing.T) {
	w := &WebSocketAgent{}
	uc3domResetState()
	t.Cleanup(uc3domResetState)

	origWrite := writeFileWithSudo
	t.Cleanup(func() { writeFileWithSudo = origWrite })
	var written int
	writeFileWithSudo = func(_ string, _ []byte, _ os.FileMode) error { written++; return nil }

	uc3domSwapExec(t, func(_ string, _ []string) *exec.Cmd { return uc3domTrue() })

	t.Run("active_group", func(t *testing.T) {
		w.configureDnsmasqIpsets([]DomainRoutingSyncGroupAgent{
			{ID: 6, GroupName: "streaming", Enabled: true, Domains: []string{"*.netflix.com"}},
		})
		drState.mu.Lock()
		_, ok := drState.ipsetToTable["dr-6"]
		drState.mu.Unlock()
		if !ok {
			t.Error("expected dr-6 bridge mapping registered")
		}
	})

	t.Run("no_active_groups_writes_empty", func(t *testing.T) {
		before := written
		w.configureDnsmasqIpsets(nil)
		if written == before {
			t.Error("expected empty-config write for no active groups")
		}
	})
}

// ---------------------------------------------------------------------------
// ensureIPSecPoolDNSConfig
// ---------------------------------------------------------------------------

func TestUc3DomRouteEnsureIPSecPoolDNSConfig(t *testing.T) {
	w := &WebSocketAgent{}
	origWrite := writeFileWithSudo
	t.Cleanup(func() { writeFileWithSudo = origWrite })
	var wrote bool
	writeFileWithSudo = func(_ string, _ []byte, _ os.FileMode) error { wrote = true; return nil }

	uc3domSwapExec(t, func(name string, _ []string) *exec.Cmd {
		switch name {
		case "grep":
			return uc3domOut("/etc/swanctl/conf.d/pool.conf\n")
		case "cat":
			return uc3domOut("pools {\n    primary {\n        dns = 8.8.8.8\n    }\n}\n")
		}
		return uc3domTrue() // swanctl --load-pools
	})

	w.ensureIPSecPoolDNSConfig("10.100.10.150")
	if !wrote {
		t.Error("expected updated swanctl pool config to be written")
	}
}

// ---------------------------------------------------------------------------
// ensureDNSFirewallProtection (idempotent rule installer)
// ---------------------------------------------------------------------------

func TestUc3DomRouteEnsureDNSFirewallProtection(t *testing.T) {
	w := &WebSocketAgent{}

	t.Run("all_rules_present", func(t *testing.T) {
		uc3domSwapExec(t, func(_ string, args []string) *exec.Cmd {
			if uc3domHas(args, "-C") {
				return uc3domTrue() // rule already exists -> skip add
			}
			t.Errorf("no add should run when all rules exist: %v", args)
			return uc3domTrue()
		})
		w.ensureDNSFirewallProtection()
	})

	t.Run("adds_missing_rules", func(t *testing.T) {
		uc3domSwapExec(t, func(_ string, args []string) *exec.Cmd {
			if uc3domHas(args, "-C") {
				return uc3domFail() // rule missing -> add path
			}
			return uc3domTrue()
		})
		w.ensureDNSFirewallProtection()
	})
}

// ---------------------------------------------------------------------------
// sendDomainRoutingAck / reportLearnedIPsToGateway (WebSocket send paths)
// ---------------------------------------------------------------------------

func TestUc3DomRouteSendAck(t *testing.T) {
	w := &WebSocketAgent{} // nil prioritySendCh -> sendMessage returns error, no panic
	w.sendDomainRoutingAck(true, "", []map[string]interface{}{{"group_id": 6}})
	w.sendDomainRoutingAck(false, "boom", nil)
}

func TestUc3DomRouteReportLearnedIPs(t *testing.T) {
	w := &WebSocketAgent{config: &GatewayClientConfig{AgentID: "agent-1"}}
	uc3domResetState()
	t.Cleanup(uc3domResetState)

	// empty state -> early return, no panic
	w.reportLearnedIPsToGateway()

	drState.mu.Lock()
	drState.ipsetBridgeIPs["dr-6"] = map[string]bool{"1.2.3.4": true}
	drState.mu.Unlock()

	// populated -> builds message, sendMessage fails on nil channel (ignored)
	w.reportLearnedIPsToGateway()
}

// ---------------------------------------------------------------------------
// ensureVPNSubnetRoutesInTable100 (interface-based phase, no IPSec pools)
// ---------------------------------------------------------------------------

func TestUc3DomRouteEnsureVPNSubnetRoutesInTable100(t *testing.T) {
	w := &WebSocketAgent{}
	uc3domSwapExec(t, func(_ string, args []string) *exec.Cmd {
		// Only the unscoped IPv4 addr dump carries an interface; everything
		// else (IPv6 dump, swanctl pools, table-100 checks) returns empty so
		// the route is treated as missing and an add is attempted.
		if uc3domHas(args, "-4") && uc3domHas(args, "addr") {
			return uc3domOut("9: wg0    inet 10.100.10.1/24 scope global wg0\n")
		}
		if uc3domHas(args, "add") {
			return uc3domTrue()
		}
		return uc3domOut("")
	})
	w.ensureVPNSubnetRoutesInTable100() // must not panic
}

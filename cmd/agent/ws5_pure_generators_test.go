package main

import (
	"reflect"
	"strings"
	"testing"
)

// ============================================================================
// WS5: Pure config-generator / helper coverage
//
// These tests exercise PURE functions only: they take config structs/values
// and return strings or slices. No DB, no exec, no network, no sudo.
// Assertions are byte-faithful against the exact directives the source emits.
// ============================================================================

// ----------------------------------------------------------------------------
// parseNetworkConfig — fills the branches the existing TestParseNetworkConfig
// leaves at 47.7%: server-directive fallback, IPv6 ifconfig derivation, and
// the []interface{} / []string variants of push_routes and push_dns.
// ----------------------------------------------------------------------------

func TestWS5ParseNetworkConfigServerDirectiveFallback(t *testing.T) {
	// A non-CIDR server_network (no "/prefix") fails parseGatewayIPConfig
	// (net.ParseCIDR errors), so GatewayIP stays empty and the code takes the
	// `server` directive path: data.ServerNetwork = cidrToNetmask(sn). Since
	// cidrToNetmask also can't parse it, it returns the value verbatim.
	const sn = "10.9.0.0 255.255.255.0"
	data := &ServerConfigData{}
	parseNetworkConfig(map[string]interface{}{
		"server_network": sn,
	}, data)

	if data.GatewayIP != "" {
		t.Fatalf("expected empty GatewayIP for non-CIDR input, got %q", data.GatewayIP)
	}
	if want := cidrToNetmask(sn); data.ServerNetwork != want {
		t.Errorf("ServerNetwork = %q, want %q", data.ServerNetwork, want)
	}
	if data.ServerNetwork != sn {
		t.Errorf("ServerNetwork = %q, want verbatim %q", data.ServerNetwork, sn)
	}
}

func TestWS5ParseNetworkConfigIPv6(t *testing.T) {
	data := &ServerConfigData{}
	parseNetworkConfig(map[string]interface{}{
		"server_network_ipv6": "fd00:abcd::/64",
	}, data)

	if data.ServerNetworkIPv6 != "fd00:abcd::/64" {
		t.Errorf("ServerNetworkIPv6 = %q, want %q", data.ServerNetworkIPv6, "fd00:abcd::/64")
	}
	// Pure network form -> server synthesised as network+1 (::1), prefix 64,
	// pool starts at ::2 (avoids server), peer == pool start.
	if data.GatewayIPv6 != "fd00:abcd::1" {
		t.Errorf("GatewayIPv6 = %q, want %q", data.GatewayIPv6, "fd00:abcd::1")
	}
	if data.GatewayIPv6Prefix != 64 {
		t.Errorf("GatewayIPv6Prefix = %d, want 64", data.GatewayIPv6Prefix)
	}
	if data.PoolStartIPv6 != "fd00:abcd::2" {
		t.Errorf("PoolStartIPv6 = %q, want %q", data.PoolStartIPv6, "fd00:abcd::2")
	}
	if data.PeerIPv6 != "fd00:abcd::2" {
		t.Errorf("PeerIPv6 = %q, want %q", data.PeerIPv6, "fd00:abcd::2")
	}
	if data.PoolPrefixIPv6 != 64 {
		t.Errorf("PoolPrefixIPv6 = %d, want 64", data.PoolPrefixIPv6)
	}
}

func TestWS5ParseNetworkConfigIPv6Invalid(t *testing.T) {
	// An IPv4 CIDR passed in the IPv6 slot fails parseIPv6Network: the field
	// is stored but no ifconfig-ipv6 values are derived.
	data := &ServerConfigData{}
	parseNetworkConfig(map[string]interface{}{
		"server_network_ipv6": "10.0.0.0/24",
	}, data)

	if data.ServerNetworkIPv6 != "10.0.0.0/24" {
		t.Errorf("ServerNetworkIPv6 = %q, want stored verbatim", data.ServerNetworkIPv6)
	}
	if data.GatewayIPv6 != "" || data.PoolStartIPv6 != "" {
		t.Errorf("expected no IPv6 ifconfig derivation for IPv4 input, got gw=%q pool=%q",
			data.GatewayIPv6, data.PoolStartIPv6)
	}
}

func TestWS5ParseNetworkConfigPushRoutesArrayInterface(t *testing.T) {
	data := &ServerConfigData{}
	parseNetworkConfig(map[string]interface{}{
		"push_routes": []interface{}{" 192.168.1.0/24 ", "10.0.0.0/8", ""},
	}, data)

	// Empty entries skipped, surrounding whitespace trimmed; IPv4 CIDR is
	// rendered as "network netmask" (OpenVPN's route syntax).
	want := []string{"192.168.1.0 255.255.255.0", "10.0.0.0 255.0.0.0"}
	if !reflect.DeepEqual(data.PushRoutes, want) {
		t.Errorf("PushRoutes = %#v, want %#v", data.PushRoutes, want)
	}
}

func TestWS5ParseNetworkConfigPushRoutesStringSlice(t *testing.T) {
	data := &ServerConfigData{}
	parseNetworkConfig(map[string]interface{}{
		"push_routes": []string{"172.16.0.0/12", ""},
	}, data)

	want := []string{"172.16.0.0 255.240.0.0"}
	if !reflect.DeepEqual(data.PushRoutes, want) {
		t.Errorf("PushRoutes = %#v, want %#v", data.PushRoutes, want)
	}
}

func TestWS5ParseNetworkConfigPushDNSArrayInterface(t *testing.T) {
	data := &ServerConfigData{}
	parseNetworkConfig(map[string]interface{}{
		"push_dns": []interface{}{"8.8.8.8", " 1.1.1.1 ", ""},
	}, data)

	want := []string{"8.8.8.8", "1.1.1.1"}
	if !reflect.DeepEqual(data.PushDNS, want) {
		t.Errorf("PushDNS = %#v, want %#v", data.PushDNS, want)
	}
}

func TestWS5ParseNetworkConfigPushDNSStringSlice(t *testing.T) {
	data := &ServerConfigData{}
	parseNetworkConfig(map[string]interface{}{
		"push_dns": []string{"9.9.9.9", ""},
	}, data)

	want := []string{"9.9.9.9"}
	if !reflect.DeepEqual(data.PushDNS, want) {
		t.Errorf("PushDNS = %#v, want %#v", data.PushDNS, want)
	}
}

// ----------------------------------------------------------------------------
// appendNetworkRules — pure: builds iptables-restore lines per access type.
// ----------------------------------------------------------------------------

func TestWS5AppendNetworkRules(t *testing.T) {
	w := &WebSocketAgent{}
	const src = "10.8.0.5/32"
	const cidr = "192.168.50.0/24"
	c := privycsAccessChain

	tests := []struct {
		name    string
		network NetworkAccessEntryAgent
		want    []string
	}{
		{
			name:    "full",
			network: NetworkAccessEntryAgent{NetworkCIDR: cidr, AccessType: "full"},
			want: []string{
				"-A " + c + " -s " + src + " -d " + cidr + " -j ACCEPT",
			},
		},
		{
			name:    "ssh_only",
			network: NetworkAccessEntryAgent{NetworkCIDR: cidr, AccessType: "ssh_only"},
			want: []string{
				"-A " + c + " -s " + src + " -d " + cidr + " -p tcp --dport 22 -j ACCEPT",
			},
		},
		{
			name:    "web_only",
			network: NetworkAccessEntryAgent{NetworkCIDR: cidr, AccessType: "web_only"},
			want: []string{
				"-A " + c + " -s " + src + " -d " + cidr + " -p tcp --dport 80 -j ACCEPT",
				"-A " + c + " -s " + src + " -d " + cidr + " -p tcp --dport 443 -j ACCEPT",
			},
		},
		{
			name:    "rdp_only",
			network: NetworkAccessEntryAgent{NetworkCIDR: cidr, AccessType: "rdp_only"},
			want: []string{
				"-A " + c + " -s " + src + " -d " + cidr + " -p tcp --dport 3389 -j ACCEPT",
			},
		},
		{
			name: "custom ports and protocols",
			network: NetworkAccessEntryAgent{
				NetworkCIDR:      cidr,
				AccessType:       "custom",
				AllowedPorts:     []int{8080, 8443},
				AllowedProtocols: []string{"tcp", "udp"},
			},
			want: []string{
				"-A " + c + " -s " + src + " -d " + cidr + " -p tcp --dport 8080 -j ACCEPT",
				"-A " + c + " -s " + src + " -d " + cidr + " -p udp --dport 8080 -j ACCEPT",
				"-A " + c + " -s " + src + " -d " + cidr + " -p tcp --dport 8443 -j ACCEPT",
				"-A " + c + " -s " + src + " -d " + cidr + " -p udp --dport 8443 -j ACCEPT",
			},
		},
		{
			name: "custom ports only (default tcp)",
			network: NetworkAccessEntryAgent{
				NetworkCIDR:  cidr,
				AccessType:   "custom",
				AllowedPorts: []int{5000},
			},
			want: []string{
				"-A " + c + " -s " + src + " -d " + cidr + " -p tcp --dport 5000 -j ACCEPT",
			},
		},
		{
			name: "custom protocols only",
			network: NetworkAccessEntryAgent{
				NetworkCIDR:      cidr,
				AccessType:       "custom",
				AllowedProtocols: []string{"icmp"},
			},
			want: []string{
				"-A " + c + " -s " + src + " -d " + cidr + " -p icmp -j ACCEPT",
			},
		},
		{
			name:    "custom no ports/protocols falls back to ACCEPT all",
			network: NetworkAccessEntryAgent{NetworkCIDR: cidr, AccessType: "custom"},
			want: []string{
				"-A " + c + " -s " + src + " -d " + cidr + " -j ACCEPT",
			},
		},
		{
			// Fail closed: an unknown access type opens nothing.
			name:    "unknown access type opens nothing",
			network: NetworkAccessEntryAgent{NetworkCIDR: cidr, AccessType: "something_else"},
			want:    nil,
		},
		{
			// restricted used to fall to the default and open the whole
			// network: a grant restricted to SSH gave full access.
			name: "restricted opens only the listed ports",
			network: NetworkAccessEntryAgent{
				NetworkCIDR:      cidr,
				AccessType:       "restricted",
				AllowedProtocols: []string{"tcp"},
				AllowedPorts:     []int{22},
			},
			want: []string{
				"-A " + c + " -s " + src + " -d " + cidr + " -p tcp --dport 22 -j ACCEPT",
			},
		},
		{
			name:    "restricted without a list opens nothing",
			network: NetworkAccessEntryAgent{NetworkCIDR: cidr, AccessType: "restricted"},
			want:    nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var lines []string
			w.appendNetworkRules(&lines, src, tt.network)
			if !reflect.DeepEqual(lines, tt.want) {
				t.Errorf("appendNetworkRules() =\n%#v\nwant\n%#v", lines, tt.want)
			}
		})
	}
}

// ----------------------------------------------------------------------------
// buildAccessRuleLines — assert the deterministic, non-exec-dependent portions:
// the fixed ESTABLISHED header, DNS allow-rules, per-client DENY-first ordering,
// VPN-subnet ACCEPTs, default per-client DROP, and the trailing RETURN.
// (The overlay-veth and external-interface ACCEPT lines depend on `ip` output
// and are intentionally NOT asserted.)
// ----------------------------------------------------------------------------

func TestWS5BuildAccessRuleLinesIPv4(t *testing.T) {
	w := &WebSocketAgent{}
	c := privycsAccessChain
	rules := []NetworkAccessRuleAgent{
		{
			SourceIP: "10.8.0.7",
			AllowedNetworks: []NetworkAccessEntryAgent{
				{NetworkCIDR: "192.168.99.0/24", AccessType: "deny"},
				{NetworkCIDR: "192.168.1.0/24", AccessType: "full"},
			},
		},
	}
	vpnSubnets := []string{"10.8.0.0/24"}
	mgmtIPs := []string{"10.8.0.1"}

	lines := w.buildAccessRuleLines(rules, vpnSubnets, mgmtIPs, false)
	joined := strings.Join(lines, "\n")

	mustContain := []string{
		"-A " + c + " -m state --state ESTABLISHED,RELATED -j ACCEPT",
		"-A " + c + " -s 10.8.0.0/24 -d 10.8.0.1 -p udp --dport 53 -j ACCEPT",
		"-A " + c + " -s 10.8.0.0/24 -d 10.8.0.1 -p tcp --dport 53 -j ACCEPT",
		// SourceIP normalised to /32 host CIDR.
		"-A " + c + " -s 10.8.0.7/32 -d 192.168.99.0/24 -j DROP",
		"-A " + c + " -s 10.8.0.7/32 -d 10.8.0.0/24 -j ACCEPT",
		"-A " + c + " -s 10.8.0.7/32 -d 192.168.1.0/24 -j ACCEPT",
		"-A " + c + " -s 10.8.0.7/32 -j DROP",
		"-A " + c + " -j RETURN",
	}
	for _, want := range mustContain {
		if !strings.Contains(joined, want) {
			t.Errorf("buildAccessRuleLines() missing line:\n  %q\nfull output:\n%s", want, joined)
		}
	}

	// The DENY rule for a CIDR must precede the VPN-subnet ACCEPTs (deny-first).
	denyIdx := strings.Index(joined, "-d 192.168.99.0/24 -j DROP")
	acceptIdx := strings.Index(joined, "-d 192.168.1.0/24 -j ACCEPT")
	if denyIdx == -1 || acceptIdx == -1 || denyIdx > acceptIdx {
		t.Errorf("expected DENY rule to precede ACCEPT rule (deny=%d accept=%d)", denyIdx, acceptIdx)
	}

	// Final emitted line is always RETURN.
	if lines[len(lines)-1] != "-A "+c+" -j RETURN" {
		t.Errorf("last line = %q, want trailing RETURN", lines[len(lines)-1])
	}
}

func TestWS5BuildAccessRuleLinesIPv6HostSuffix(t *testing.T) {
	w := &WebSocketAgent{}
	c := privycsAccessChain
	rules := []NetworkAccessRuleAgent{
		{
			SourceIPv6: "fd00::5",
			AllowedNetworks: []NetworkAccessEntryAgent{
				{NetworkCIDR: "fd00:dead::/48", AccessType: "full"},
				// IPv4 CIDR must be skipped on the IPv6 chain.
				{NetworkCIDR: "192.168.1.0/24", AccessType: "full"},
			},
		},
	}
	lines := w.buildAccessRuleLines(rules, nil, nil, true)
	joined := strings.Join(lines, "\n")

	// IPv6 source normalised to /128.
	if !strings.Contains(joined, "-A "+c+" -s fd00::5/128 -d fd00:dead::/48 -j ACCEPT") {
		t.Errorf("missing IPv6 /128 ACCEPT rule, got:\n%s", joined)
	}
	// The IPv4 CIDR must NOT appear on the IPv6 chain.
	if strings.Contains(joined, "192.168.1.0/24") {
		t.Errorf("IPv4 CIDR leaked into IPv6 chain:\n%s", joined)
	}
}

func TestWS5BuildAccessRuleLinesSkipsEmptySource(t *testing.T) {
	w := &WebSocketAgent{}
	c := privycsAccessChain
	// IPv4 chain with a rule that only has an IPv6 source => skipped entirely.
	rules := []NetworkAccessRuleAgent{
		{SourceIPv6: "fd00::9", AllowedNetworks: []NetworkAccessEntryAgent{
			{NetworkCIDR: "192.168.1.0/24", AccessType: "full"},
		}},
	}
	lines := w.buildAccessRuleLines(rules, nil, nil, false)
	joined := strings.Join(lines, "\n")

	if strings.Contains(joined, "192.168.1.0/24") {
		t.Errorf("rule with empty IPv4 source should be skipped, got:\n%s", joined)
	}
	// Header + trailing RETURN always present.
	if !strings.Contains(joined, "-A "+c+" -m state --state ESTABLISHED,RELATED -j ACCEPT") {
		t.Errorf("missing ESTABLISHED header")
	}
	if lines[len(lines)-1] != "-A "+c+" -j RETURN" {
		t.Errorf("last line = %q, want trailing RETURN", lines[len(lines)-1])
	}
}

// ----------------------------------------------------------------------------
// buildCscliCommand — pure: builds the cscli decisions-add argument vector.
// (buildBlockCommand wraps this but additionally calls security validators;
// buildCscliCommand itself has no side effects.)
// ----------------------------------------------------------------------------

func TestWS5BuildCscliCommand(t *testing.T) {
	tests := []struct {
		name         string
		target       string
		isIP, isCIDR bool
		decision     string
		duration     string
		reason       string
		scenario     string
		want         []string
	}{
		{
			name:     "single IP with scenario combined into reason",
			target:   "203.0.113.5",
			isIP:     true,
			decision: "ban",
			duration: "4h",
			reason:   "Active Threat",
			scenario: "Suricata IDS Alert",
			want: []string{
				"cscli", "decisions", "add",
				"--ip", "203.0.113.5",
				"--type", "ban",
				"--duration", "4h",
				"--reason", "Suricata IDS Alert: Active Threat",
			},
		},
		{
			name:     "CIDR range without scenario keeps reason verbatim",
			target:   "203.0.113.0/24",
			isCIDR:   true,
			decision: "ban",
			duration: "1h",
			reason:   "manual block",
			scenario: "",
			want: []string{
				"cscli", "decisions", "add",
				"--range", "203.0.113.0/24",
				"--type", "ban",
				"--duration", "1h",
				"--reason", "manual block",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildCscliCommand(tt.target, tt.isIP, tt.isCIDR, tt.decision, tt.duration, tt.reason, tt.scenario)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("buildCscliCommand() =\n%#v\nwant\n%#v", got, tt.want)
			}
		})
	}
}

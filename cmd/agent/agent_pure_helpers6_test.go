package main

import (
	"strings"
	"testing"
)

// agent_pure_helpers6_test.go -- SIXTH pure-function batch for cmd/agent.
// Covers input->output helpers only (validators, parsers, converters, mappers).
// No exec, no IO, no goroutines, no DB/HTTP. All functions verified pure by
// reading source. Names prefixed Ph6 to avoid collisions with prior batches.

func TestPh6ValidateIPAddress(t *testing.T) {
	tests := []struct {
		name    string
		ip      string
		wantErr bool
	}{
		{"valid ipv4", "10.0.0.1", false},
		{"valid ipv6", "fd00::1", false},
		{"valid ipv4 zero", "0.0.0.0", false},
		{"invalid garbage", "not-an-ip", true},
		{"empty", "", true},
		{"newline injection", "10.0.0.1\nfoo", true},
		{"quote injection", "10.0.0.1\"", true},
		{"backslash injection", "10.0.0.1\\", true},
		{"carriage return", "10.0.0.1\rbar", true},
		{"with cidr", "10.0.0.0/24", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateIPAddress(tt.ip)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateIPAddress(%q) err=%v wantErr=%v", tt.ip, err, tt.wantErr)
			}
		})
	}
}

func TestPh6ValidateCIDROrRoute(t *testing.T) {
	tests := []struct {
		name    string
		route   string
		wantErr bool
	}{
		{"valid cidr", "10.0.0.0/8", false},
		{"valid ipv6 cidr", "fd00::/64", false},
		{"valid ipv6 plain", "fd00::1", false},
		{"valid openvpn netmask form", "10.0.0.0 255.0.0.0", false},
		{"plain ipv4", "10.0.0.0", false},
		{"unsafe newline", "10.0.0.0/8\nx", true},
		{"unsafe quote", "10.0.0.0/8'", true},
		{"invalid cidr", "10.0.0.0/notamask", true},
		{"invalid ipv6", ":::bad", true},
		{"invalid route component", "10.0.0.0 notanip", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateCIDROrRoute(tt.route)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateCIDROrRoute(%q) err=%v wantErr=%v", tt.route, err, tt.wantErr)
			}
		})
	}
}

func TestPh6ValidateClientName(t *testing.T) {
	long := strings.Repeat("a", 65)
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"simple", "client1", false},
		{"with allowed punctuation", "client_1.test@host-2", false},
		{"empty", "", true},
		{"too long", long, true},
		{"leading dot invalid", ".client", true},
		{"slash invalid", "a/b", true},
		{"space invalid", "a b", true},
		{"path traversal", "a..b", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateClientName(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateClientName(%q) err=%v wantErr=%v", tt.input, err, tt.wantErr)
			}
		})
	}
}

func TestPh6CidrToOpenVPNRoute(t *testing.T) {
	tests := []struct {
		name string
		cidr string
		want string
	}{
		{"slash 8", "10.0.0.0/8", "10.0.0.0 255.0.0.0"},
		{"slash 24", "192.168.1.0/24", "192.168.1.0 255.255.255.0"},
		{"slash 32", "10.1.2.3/32", "10.1.2.3 255.255.255.255"},
		{"not cidr passthrough", "10.0.0.0 255.0.0.0", "10.0.0.0 255.0.0.0"},
		{"garbage passthrough", "garbage", "garbage"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := cidrToOpenVPNRoute(tt.cidr); got != tt.want {
				t.Fatalf("cidrToOpenVPNRoute(%q)=%q want %q", tt.cidr, got, tt.want)
			}
		})
	}
}

func TestPh6RoutePrefixLength(t *testing.T) {
	tests := []struct {
		name  string
		route string
		want  int
	}{
		{"cidr 8", "10.0.0.0/8", 8},
		{"cidr 24", "192.168.1.0/24", 24},
		{"netmask form 8", "10.0.0.0 255.0.0.0", 8},
		{"netmask form 24", "192.168.1.0 255.255.255.0", 24},
		{"ipv6 cidr", "fd00::/64", 64},
		{"empty", "", -1},
		{"whitespace only", "   ", -1},
		{"bad cidr", "10.0.0.0/bad", -1},
		{"bad netmask", "10.0.0.0 notamask", -1},
		{"ipv6 netmask not v4", "10.0.0.0 fd00::1", -1},
		{"single token no slash", "10.0.0.0", -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := routePrefixLength(tt.route); got != tt.want {
				t.Fatalf("routePrefixLength(%q)=%d want %d", tt.route, got, tt.want)
			}
		})
	}
}

func TestPh6NetmaskToCIDR(t *testing.T) {
	tests := []struct {
		name string
		ip   string
		mask string
		want string
	}{
		{"24", "192.168.1.0", "255.255.255.0", "192.168.1.0/24"},
		{"8", "10.0.0.0", "255.0.0.0", "10.0.0.0/8"},
		{"32", "10.1.2.3", "255.255.255.255", "10.1.2.3/32"},
		{"invalid ip", "notanip", "255.0.0.0", ""},
		{"invalid mask", "10.0.0.0", "notamask", ""},
		{"ipv6 mask not v4", "10.0.0.0", "fd00::1", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := netmaskToCIDR(tt.ip, tt.mask); got != tt.want {
				t.Fatalf("netmaskToCIDR(%q,%q)=%q want %q", tt.ip, tt.mask, got, tt.want)
			}
		})
	}
}

func TestPh6HostToNamespaceIP(t *testing.T) {
	w := &WebSocketAgent{}
	tests := []struct {
		name string
		host string
		want string
	}{
		{"increment last octet", "10.200.0.1", "10.200.0.2"},
		{"increment from 5", "10.200.0.5", "10.200.0.6"},
		{"not four parts passthrough", "10.200.0", "10.200.0"},
		{"ipv6 passthrough", "fd00::1", "fd00::1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := w.hostToNamespaceIP(tt.host); got != tt.want {
				t.Fatalf("hostToNamespaceIP(%q)=%q want %q", tt.host, got, tt.want)
			}
		})
	}
}

func TestPh6NamespaceToHostIP(t *testing.T) {
	w := &WebSocketAgent{}
	tests := []struct {
		name string
		ns   string
		want string
	}{
		{"decrement last octet", "10.200.0.2", "10.200.0.1"},
		{"decrement from 6", "10.200.0.6", "10.200.0.5"},
		{"zero last octet kept", "10.200.0.0", "10.200.0.0"},
		{"not four parts passthrough", "10.200.0", "10.200.0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := w.namespaceToHostIP(tt.ns); got != tt.want {
				t.Fatalf("namespaceToHostIP(%q)=%q want %q", tt.ns, got, tt.want)
			}
		})
	}
}

func TestPh6ParsePinnedDNS(t *testing.T) {
	tests := []struct {
		name string
		raw  interface{}
		want []string
	}{
		{"nil", nil, nil},
		{"comma string", "1.1.1.1,8.8.8.8", []string{"1.1.1.1", "8.8.8.8"}},
		{"space string", "1.1.1.1 8.8.8.8", []string{"1.1.1.1", "8.8.8.8"}},
		{"strips cidr", "1.1.1.1/32", []string{"1.1.1.1"}},
		{"string slice", []string{"1.1.1.1", "8.8.8.8/32"}, []string{"1.1.1.1", "8.8.8.8"}},
		{"interface slice", []interface{}{"1.1.1.1", "9.9.9.9"}, []string{"1.1.1.1", "9.9.9.9"}},
		{"interface slice non-string ignored", []interface{}{"1.1.1.1", 42}, []string{"1.1.1.1"}},
		{"unsupported type", 12345, nil},
		{"empty string", "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parsePinnedDNS(tt.raw)
			if !ph6EqualStrings(got, tt.want) {
				t.Fatalf("parsePinnedDNS(%v)=%v want %v", tt.raw, got, tt.want)
			}
		})
	}
}

func TestPh6ParseNetworks(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{"empty", "", []string{}},
		{"single", "10.0.0.0/8", []string{"10.0.0.0/8"}},
		{"multiple", "10.0.0.0/8,192.168.0.0/16", []string{"10.0.0.0/8", "192.168.0.0/16"}},
		{"trims and skips blanks", " a , , b ", []string{"a", "b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseNetworks(tt.in)
			if !ph6EqualStrings(got, tt.want) {
				t.Fatalf("parseNetworks(%q)=%v want %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestPh6CalculateSubnetIndexFromPeerID(t *testing.T) {
	// Deterministic hash: same input -> same output, in encoded range.
	seen := map[int]bool{}
	for _, id := range []int{1, 2, 3, 100, 9984, 50000} {
		got := calculateSubnetIndexFromPeerID(id)
		// Re-run must be identical (purity).
		if again := calculateSubnetIndexFromPeerID(id); again != got {
			t.Fatalf("calculateSubnetIndexFromPeerID(%d) not deterministic: %d vs %d", id, got, again)
		}
		// encodedIndex = thirdOctet*256 + fourthOctet, thirdOctet in [100,255],
		// fourthOctet in {0,4,...,252}. Decode and verify ranges.
		third := got / 256
		fourth := got % 256
		if third < 100 || third > 255 {
			t.Fatalf("peerID %d: third octet %d out of [100,255]", id, third)
		}
		if fourth%4 != 0 || fourth > 252 {
			t.Fatalf("peerID %d: fourth octet %d not aligned to /30", id, fourth)
		}
		seen[got] = true
	}
	if len(seen) < 2 {
		t.Fatalf("expected hash to spread peer IDs, got %d distinct values", len(seen))
	}
}

func TestPh6ParseRulePriority1000(t *testing.T) {
	t.Run("full rule ipv4", func(t *testing.T) {
		got := parseRulePriority1000("1000:\tfrom 10.0.0.5 fwmark 0x1 lookup 100", "4")
		if got == nil {
			t.Fatal("expected non-nil entry")
		}
		if got["family"] != "ipv4" {
			t.Fatalf("family=%v want ipv4", got["family"])
		}
		if got["source"] != "10.0.0.5" {
			t.Fatalf("source=%v want 10.0.0.5", got["source"])
		}
		if got["fwmark"] != "0x1" {
			t.Fatalf("fwmark=%v want 0x1", got["fwmark"])
		}
		if got["table"] != "100" {
			t.Fatalf("table=%v want 100", got["table"])
		}
	})
	t.Run("ipv6 family label", func(t *testing.T) {
		got := parseRulePriority1000("1000: from fd00::5 lookup 200", "6")
		if got == nil || got["family"] != "ipv6" || got["table"] != "200" {
			t.Fatalf("unexpected entry: %v", got)
		}
	})
	t.Run("no colon returns nil", func(t *testing.T) {
		if got := parseRulePriority1000("from 10.0.0.5 lookup 100", "4"); got != nil {
			t.Fatalf("expected nil, got %v", got)
		}
	})
	t.Run("no lookup table returns nil", func(t *testing.T) {
		if got := parseRulePriority1000("1000: from 10.0.0.5", "4"); got != nil {
			t.Fatalf("expected nil (no table), got %v", got)
		}
	})
}

func TestPh6ExtractDefaultRouteLine(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{"present", "10.0.0.0/8 dev eth0\ndefault via 10.0.0.1 dev eth0\n", "default via 10.0.0.1 dev eth0"},
		{"trimmed", "   default via 1.2.3.4   ", "default via 1.2.3.4"},
		{"absent", "10.0.0.0/8 dev eth0\n", ""},
		{"empty", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := extractDefaultRouteLine(tt.body); got != tt.want {
				t.Fatalf("extractDefaultRouteLine(%q)=%q want %q", tt.body, got, tt.want)
			}
		})
	}
}

func TestPh6ExtractInterfaceFromNamespace(t *testing.T) {
	tests := []struct {
		name string
		ns   string
		want string
	}{
		{"strips ns prefix", "ns-myiface", "myiface"},
		{"no prefix unchanged", "myiface", "myiface"},
		{"empty", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := extractInterfaceFromNamespace(tt.ns); got != tt.want {
				t.Fatalf("extractInterfaceFromNamespace(%q)=%q want %q", tt.ns, got, tt.want)
			}
		})
	}
}

func TestPh6ValidateDeleteOverlayPayload(t *testing.T) {
	tests := []struct {
		name    string
		payload *DeleteOverlayNamespacePayload
		wantErr bool
	}{
		{"valid", &DeleteOverlayNamespacePayload{PeerID: 5, Namespace: "ns-foo"}, false},
		{"zero peer id", &DeleteOverlayNamespacePayload{PeerID: 0, Namespace: "ns-foo"}, true},
		{"negative peer id", &DeleteOverlayNamespacePayload{PeerID: -1, Namespace: "ns-foo"}, true},
		{"empty namespace", &DeleteOverlayNamespacePayload{PeerID: 5, Namespace: ""}, true},
		{"bad namespace prefix", &DeleteOverlayNamespacePayload{PeerID: 5, Namespace: "foo"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateDeleteOverlayPayload(tt.payload)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateDeleteOverlayPayload(%+v) err=%v wantErr=%v", tt.payload, err, tt.wantErr)
			}
		})
	}
}

func TestPh6ParseShieldProviderLinkParams(t *testing.T) {
	t.Run("valid with defaults", func(t *testing.T) {
		args := map[string]interface{}{
			"shield_client_subnet":  "10.100.113.0/24",
			"provider_namespace":    "ns-prov",
			"provider_veth_host_ip": "10.200.0.1/30",
			"link_id":               float64(7),
			"shield_interface_id":   float64(3),
		}
		params, err := parseShieldProviderLinkParams(args)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if params.LinkID != 7 || params.ShieldInterfaceID != 3 {
			t.Fatalf("ids not mapped: %+v", params)
		}
		if params.RoutingTableBase != 6000 {
			t.Fatalf("RoutingTableBase default=%d want 6000", params.RoutingTableBase)
		}
		if params.RoutingPriority != 100 {
			t.Fatalf("RoutingPriority default=%d want 100", params.RoutingPriority)
		}
	})
	t.Run("explicit routing overrides defaults and bypass parsing", func(t *testing.T) {
		args := map[string]interface{}{
			"shield_client_subnet":  "10.100.113.0/24",
			"provider_namespace":    "ns-prov",
			"provider_veth_host_ip": "10.200.0.1/30",
			"routing_table_base":    float64(7000),
			"routing_priority":      float64(50),
			"bypass_networks":       "192.168.0.0/16, fd00::/64 , 10.0.0.0/8",
		}
		params, err := parseShieldProviderLinkParams(args)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if params.RoutingTableBase != 7000 || params.RoutingPriority != 50 {
			t.Fatalf("routing overrides not applied: %+v", params)
		}
		// IPv6 entry must be skipped; two IPv4 entries kept.
		want := []string{"192.168.0.0/16", "10.0.0.0/8"}
		if !ph6EqualStrings(params.BypassNetworks, want) {
			t.Fatalf("BypassNetworks=%v want %v", params.BypassNetworks, want)
		}
	})
	t.Run("bypass networks as slice skips ipv6", func(t *testing.T) {
		args := map[string]interface{}{
			"shield_client_subnet":  "10.100.113.0/24",
			"provider_namespace":    "ns-prov",
			"provider_veth_host_ip": "10.200.0.1/30",
			"bypass_networks":       []interface{}{"10.0.0.0/8", "fd00::/64", ""},
		}
		params, err := parseShieldProviderLinkParams(args)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !ph6EqualStrings(params.BypassNetworks, []string{"10.0.0.0/8"}) {
			t.Fatalf("BypassNetworks=%v want [10.0.0.0/8]", params.BypassNetworks)
		}
	})
	t.Run("missing shield subnet errors", func(t *testing.T) {
		_, err := parseShieldProviderLinkParams(map[string]interface{}{
			"provider_namespace":    "ns-prov",
			"provider_veth_host_ip": "10.200.0.1/30",
		})
		if err == nil {
			t.Fatal("expected error for missing shield_client_subnet")
		}
	})
	t.Run("missing provider namespace errors", func(t *testing.T) {
		_, err := parseShieldProviderLinkParams(map[string]interface{}{
			"shield_client_subnet":  "10.100.113.0/24",
			"provider_veth_host_ip": "10.200.0.1/30",
		})
		if err == nil {
			t.Fatal("expected error for missing provider_namespace")
		}
	})
	t.Run("missing provider veth host ip errors", func(t *testing.T) {
		_, err := parseShieldProviderLinkParams(map[string]interface{}{
			"shield_client_subnet": "10.100.113.0/24",
			"provider_namespace":   "ns-prov",
		})
		if err == nil {
			t.Fatal("expected error for missing provider_veth_host_ip")
		}
	})
}

// ph6EqualStrings compares two string slices for element-wise equality,
// treating nil and empty as distinct only by length (both length 0 are equal).
func ph6EqualStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

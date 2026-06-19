package main

import (
	"reflect"
	"testing"
)

// TestParseIptablesRule verifies the pure parser that turns an
// `iptables-save -S` "-A ..." line into a structured IptablesRule.
// It must extract chain, interfaces, protocol, source/destination,
// ports, the -j target, and a de-quoted comment, while leaving the
// raw Rule string intact for reference.
func TestParseIptablesRule(t *testing.T) {
	w := &WebSocketAgent{}

	tests := []struct {
		name string
		line string
		want *IptablesRule
	}{
		{
			name: "simple accept on source",
			line: "-A INPUT -s 10.0.0.1/32 -j ACCEPT",
			want: &IptablesRule{
				Chain:  "INPUT",
				Source: "10.0.0.1/32",
				Action: "ACCEPT",
				Rule:   "INPUT -s 10.0.0.1/32 -j ACCEPT",
			},
		},
		{
			name: "dns accept loopback port 53",
			line: "-A INPUT -s 127.0.0.0/8 -p udp --dport 53 -j ACCEPT",
			want: &IptablesRule{
				Chain:           "INPUT",
				Source:          "127.0.0.0/8",
				Protocol:        "udp",
				DestinationPort: "53",
				Action:          "ACCEPT",
				Rule:            "INPUT -s 127.0.0.0/8 -p udp --dport 53 -j ACCEPT",
			},
		},
		{
			name: "full forward rule with interfaces and ports",
			line: "-A FORWARD -i wg0 -o eth0 -p tcp -s 10.8.0.0/24 -d 192.168.1.0/24 --sport 1024 --dport 443 -j DROP",
			want: &IptablesRule{
				Chain:           "FORWARD",
				InInterface:     "wg0",
				OutInterface:    "eth0",
				Protocol:        "tcp",
				Source:          "10.8.0.0/24",
				Destination:     "192.168.1.0/24",
				SourcePort:      "1024",
				DestinationPort: "443",
				Action:          "DROP",
				Rule:            "FORWARD -i wg0 -o eth0 -p tcp -s 10.8.0.0/24 -d 192.168.1.0/24 --sport 1024 --dport 443 -j DROP",
			},
		},
		{
			name: "comment is de-quoted",
			line: "-A INPUT -p tcp --dport 22 -m comment --comment \"ssh\" -j ACCEPT",
			want: &IptablesRule{
				Chain:           "INPUT",
				Protocol:        "tcp",
				DestinationPort: "22",
				Action:          "ACCEPT",
				Comment:         "ssh",
				Rule:            "INPUT -p tcp --dport 22 -m comment --comment \"ssh\" -j ACCEPT",
			},
		},
		{
			name: "masquerade postrouting via -j target into Action",
			line: "-A POSTROUTING -s 10.8.0.0/24 -o eth0 -j MASQUERADE",
			want: &IptablesRule{
				Chain:        "POSTROUTING",
				Source:       "10.8.0.0/24",
				OutInterface: "eth0",
				Action:       "MASQUERADE",
				Rule:         "POSTROUTING -s 10.8.0.0/24 -o eth0 -j MASQUERADE",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := w.parseIptablesRule(tc.line)
			if got == nil {
				t.Fatalf("parseIptablesRule(%q) = nil, want %+v", tc.line, tc.want)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("parseIptablesRule(%q)\n  got  = %+v\n  want = %+v", tc.line, got, tc.want)
			}
		})
	}
}

// TestParseIptablesRuleRejectsShort verifies the parser returns nil
// when there is no chain + at least one token after stripping "-A ".
func TestParseIptablesRuleRejectsShort(t *testing.T) {
	w := &WebSocketAgent{}

	for _, line := range []string{
		"-A INPUT",       // only chain, < 2 fields
		"-A ",            // nothing after prefix
		"",               // empty
		"-A POSTROUTING", // only chain
	} {
		if got := w.parseIptablesRule(line); got != nil {
			t.Errorf("parseIptablesRule(%q) = %+v, want nil", line, got)
		}
	}
}

// TestFilterDynamicFirewallRules verifies the safety filter that drops
// dynamically-managed rules (WireGuard, NAT/MASQUERADE, CrowdSec ipset,
// Docker, auto-generated system rules) so they are not adopted into the
// static config. Adoption + later flush of these would lock out the host.
func TestFilterDynamicFirewallRules(t *testing.T) {
	tests := []struct {
		name      string
		rules     []IptablesRule
		wantRules []IptablesRule // exact survivors, in order
	}{
		{
			name: "keep plain accept, drop wireguard in-interface",
			rules: []IptablesRule{
				{Chain: "INPUT", Source: "10.0.0.1/32", Action: "ACCEPT", Rule: "INPUT -s 10.0.0.1/32 -j ACCEPT"},
				{Chain: "FORWARD", InInterface: "wg0", Action: "ACCEPT", Rule: "FORWARD -i wg0 -j ACCEPT"},
			},
			wantRules: []IptablesRule{
				{Chain: "INPUT", Source: "10.0.0.1/32", Action: "ACCEPT", Rule: "INPUT -s 10.0.0.1/32 -j ACCEPT"},
			},
		},
		{
			name: "drop wireguard out-interface",
			rules: []IptablesRule{
				{Chain: "FORWARD", OutInterface: "wg1", Action: "ACCEPT", Rule: "FORWARD -o wg1 -j ACCEPT"},
			},
			wantRules: []IptablesRule{},
		},
		{
			name: "drop POSTROUTING chain (NAT)",
			rules: []IptablesRule{
				{Chain: "POSTROUTING", Source: "10.8.0.0/24", Action: "MASQUERADE", Rule: "POSTROUTING -s 10.8.0.0/24 -j MASQUERADE"},
			},
			wantRules: []IptablesRule{},
		},
		{
			name: "drop SNAT/DNAT by action even on non-nat chain name",
			rules: []IptablesRule{
				{Chain: "PREROUTING", Action: "DNAT", Rule: "PREROUTING -p tcp --dport 80 -j DNAT --to 10.0.0.5"},
				{Chain: "POSTROUTING", Action: "SNAT", Rule: "POSTROUTING -s 10.0.0.0/8 -j SNAT --to 1.2.3.4"},
			},
			wantRules: []IptablesRule{},
		},
		{
			name: "drop crowdsec ipset match-set rules",
			rules: []IptablesRule{
				{Chain: "INPUT", Rule: "INPUT -m set --match-set crowdsec-blacklists src -j DROP"},
				{Chain: "INPUT", Rule: "INPUT -m set --match-set crowdsec6-blacklists src -j DROP"},
			},
			wantRules: []IptablesRule{},
		},
		{
			name: "drop docker chain and docker rule",
			rules: []IptablesRule{
				{Chain: "DOCKER", Rule: "DOCKER -d 172.17.0.2 -j ACCEPT"},
				{Chain: "FORWARD", Rule: "FORWARD -o docker0 -j ACCEPT"},
			},
			wantRules: []IptablesRule{},
		},
		{
			name: "drop auto-generated/systemd comment rules",
			rules: []IptablesRule{
				{Chain: "INPUT", Comment: "systemd managed", Rule: "INPUT -j ACCEPT"},
				{Chain: "INPUT", Comment: "auto-generated by foo", Rule: "INPUT -j ACCEPT"},
			},
			wantRules: []IptablesRule{},
		},
		{
			name: "keep multiple safe static rules in order",
			rules: []IptablesRule{
				{Chain: "INPUT", DestinationPort: "22", Protocol: "tcp", Action: "ACCEPT", Rule: "INPUT -p tcp --dport 22 -j ACCEPT"},
				{Chain: "INPUT", DestinationPort: "443", Protocol: "tcp", Action: "ACCEPT", Rule: "INPUT -p tcp --dport 443 -j ACCEPT"},
			},
			wantRules: []IptablesRule{
				{Chain: "INPUT", DestinationPort: "22", Protocol: "tcp", Action: "ACCEPT", Rule: "INPUT -p tcp --dport 22 -j ACCEPT"},
				{Chain: "INPUT", DestinationPort: "443", Protocol: "tcp", Action: "ACCEPT", Rule: "INPUT -p tcp --dport 443 -j ACCEPT"},
			},
		},
		{
			name:      "empty input yields empty (non-nil) slice",
			rules:     []IptablesRule{},
			wantRules: []IptablesRule{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := filterDynamicFirewallRules(tc.rules)
			if got == nil {
				t.Fatalf("filterDynamicFirewallRules() returned nil, want non-nil slice")
			}
			if !reflect.DeepEqual(got, tc.wantRules) {
				t.Fatalf("filterDynamicFirewallRules()\n  got  = %+v\n  want = %+v", got, tc.wantRules)
			}
		})
	}
}

// TestFilterDynamicFirewallRulesRoundTrip parses realistic save-format
// lines and then filters them, asserting the parse->filter pipeline keeps
// only the static INPUT accept and drops the WireGuard FORWARD and the
// MASQUERADE rule (whose -j target lands in Action).
func TestFilterDynamicFirewallRulesRoundTrip(t *testing.T) {
	w := &WebSocketAgent{}
	lines := []string{
		"-A INPUT -s 10.100.10.0/24 -p tcp --dport 22 -j ACCEPT",
		"-A FORWARD -i wg0 -o eth0 -j ACCEPT",
		"-A POSTROUTING -s 10.8.0.0/24 -o eth0 -j MASQUERADE",
	}
	var parsed []IptablesRule
	for _, l := range lines {
		r := w.parseIptablesRule(l)
		if r == nil {
			t.Fatalf("parseIptablesRule(%q) = nil", l)
		}
		parsed = append(parsed, *r)
	}

	got := filterDynamicFirewallRules(parsed)
	if len(got) != 1 {
		t.Fatalf("expected 1 surviving static rule, got %d: %+v", len(got), got)
	}
	if got[0].Chain != "INPUT" || got[0].DestinationPort != "22" || got[0].Action != "ACCEPT" {
		t.Fatalf("survivor not the static SSH accept rule: %+v", got[0])
	}
}

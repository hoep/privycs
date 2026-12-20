package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestValidateFirewallConfigModule(t *testing.T) {
	ok := []string{
		`{"iptables":{"ipv4_rules":[{"chain":"INPUT","action":"ACCEPT","protocol":"tcp","destination_port":"8888"}],"ipv6_rules":[]}}`,
		`{"iptables":{"ipv4_rules":[{"chain":"FORWARD","action":"DROP","source":"10.0.0.0/8","in_interface":"wg0"}],"ipv6_rules":[{"chain":"INPUT","action":"ACCEPT","protocol":"icmpv6","source":"2001:db8::/32"}]}}`,
		`{"iptables":{"ipv4_rules":[{"chain":"INPUT","action":"ACCEPT","protocol":"udp","destination_port":"1000:2000","comment":"range"}]}}`,
		`{"iptables":{"ipv4_rules":[]}}`,
	}
	for _, c := range ok {
		if err := validateFirewallConfigModule(json.RawMessage(c)); err != nil {
			t.Errorf("valid config rejected: %v\n%s", err, c)
		}
	}
	bad := map[string]string{
		"chain":          `{"iptables":{"ipv4_rules":[{"chain":"PREROUTING","action":"ACCEPT"}]}}`,
		"action":         `{"iptables":{"ipv4_rules":[{"chain":"INPUT","action":"MASQUERADE"}]}}`,
		"port needs":     `{"iptables":{"ipv4_rules":[{"chain":"INPUT","action":"ACCEPT","destination_port":"22"}]}}`,
		"must be a port": `{"iptables":{"ipv4_rules":[{"chain":"INPUT","action":"ACCEPT","protocol":"tcp","destination_port":"70000"}]}}`,
		"not an IP":      `{"iptables":{"ipv4_rules":[{"chain":"INPUT","action":"ACCEPT","source":"10.0.0.300"}]}}`,
		"IPv6 address":   `{"iptables":{"ipv4_rules":[{"chain":"INPUT","action":"ACCEPT","source":"2001:db8::1"}]}}`,
		"IPv4 address":   `{"iptables":{"ipv6_rules":[{"chain":"INPUT","action":"ACCEPT","source":"10.0.0.1"}]}}`,
		"interface":      `{"iptables":{"ipv4_rules":[{"chain":"INPUT","action":"ACCEPT","in_interface":"eth0;rm"}]}}`,
		"protocol":       `{"iptables":{"ipv6_rules":[{"chain":"INPUT","action":"ACCEPT","protocol":"icmp"}]}}`,
	}
	for want, c := range bad {
		err := validateFirewallConfigModule(json.RawMessage(c))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want error containing %q, got %v", want, err)
		}
	}
}

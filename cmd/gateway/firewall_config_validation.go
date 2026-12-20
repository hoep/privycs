package main

import (
	"encoding/json"
	"fmt"
	"net"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// firewallModuleRule is one rule of the firewall_config module as the agent
// Firewall page sends it.
type firewallModuleRule struct {
	Chain           string `json:"chain"`
	InInterface     string `json:"in_interface"`
	OutInterface    string `json:"out_interface"`
	Protocol        string `json:"protocol"`
	Source          string `json:"source"`
	Destination     string `json:"destination"`
	SourcePort      string `json:"source_port"`
	DestinationPort string `json:"destination_port"`
	Action          string `json:"action"`
	Rule            string `json:"rule"`
	Comment         string `json:"comment"`
}

var fwInterfaceRE = regexp.MustCompile(`^[A-Za-z0-9_.+-]{1,15}$`)

// validateFirewallConfigModule checks the Firewall page's rules before they
// are sent to the agent. Nothing was checked: a typo in an address or port
// only surfaced as an iptables error on the agent, after the module was
// already pending, and a port without TCP/UDP can never be applied.
func validateFirewallConfigModule(raw json.RawMessage) error {
	var cfg struct {
		Iptables struct {
			IPv4Rules []firewallModuleRule `json:"ipv4_rules"`
			IPv6Rules []firewallModuleRule `json:"ipv6_rules"`
		} `json:"iptables"`
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return fmt.Errorf("desired_state is not a firewall configuration: %v", err)
	}
	for i, r := range cfg.Iptables.IPv4Rules {
		if err := validateFirewallModuleRule(r, false); err != nil {
			return fmt.Errorf("IPv4 rule %d: %v", i+1, err)
		}
	}
	for i, r := range cfg.Iptables.IPv6Rules {
		if err := validateFirewallModuleRule(r, true); err != nil {
			return fmt.Errorf("IPv6 rule %d: %v", i+1, err)
		}
	}
	return nil
}

func validateFirewallModuleRule(r firewallModuleRule, v6 bool) error {
	switch strings.ToUpper(r.Chain) {
	case "INPUT", "FORWARD", "OUTPUT":
	default:
		return fmt.Errorf("chain must be INPUT, FORWARD or OUTPUT, got %q", r.Chain)
	}
	if strings.TrimSpace(r.Rule) != "" {
		// Raw rules (older configurations) are checked argument by argument
		// on the agent.
		return nil
	}
	switch strings.ToUpper(r.Action) {
	case "ACCEPT", "DROP", "REJECT":
	default:
		return fmt.Errorf("action must be ACCEPT, DROP or REJECT, got %q", r.Action)
	}
	icmp := "icmp"
	if v6 {
		icmp = "icmpv6"
	}
	proto := strings.ToLower(r.Protocol)
	switch proto {
	case "", "tcp", "udp", icmp:
	default:
		return fmt.Errorf("protocol must be empty (all), tcp, udp or %s, got %q", icmp, r.Protocol)
	}
	for _, f := range []struct{ name, val string }{{"in interface", r.InInterface}, {"out interface", r.OutInterface}} {
		if f.val != "" && !fwInterfaceRE.MatchString(f.val) {
			return fmt.Errorf("%s %q is not an interface name", f.name, f.val)
		}
	}
	for _, f := range []struct{ name, val string }{{"source", r.Source}, {"destination", r.Destination}} {
		if f.val == "" {
			continue
		}
		if err := validateFirewallAddress(f.val, v6); err != nil {
			return fmt.Errorf("%s: %v", f.name, err)
		}
	}
	for _, f := range []struct{ name, val string }{{"source port", r.SourcePort}, {"destination port", r.DestinationPort}} {
		if f.val == "" {
			continue
		}
		if proto != "tcp" && proto != "udp" {
			return fmt.Errorf("%s needs protocol tcp or udp", f.name)
		}
		if !validFirewallPort(f.val) {
			return fmt.Errorf("%s %q must be a port (1-65535) or a range like 1000:2000", f.name, f.val)
		}
	}
	if len(r.Comment) > 256 {
		return fmt.Errorf("comment is longer than 256 characters")
	}
	for _, c := range r.Comment {
		if unicode.IsControl(c) {
			return fmt.Errorf("comment contains a control character")
		}
	}
	return nil
}

func validateFirewallAddress(s string, v6 bool) error {
	ip := net.ParseIP(s)
	if ip == nil {
		var err error
		ip, _, err = net.ParseCIDR(s)
		if err != nil {
			return fmt.Errorf("%q is not an IP address or CIDR", s)
		}
	}
	if isV6 := ip.To4() == nil; isV6 != v6 {
		if v6 {
			return fmt.Errorf("%q is an IPv4 address in an IPv6 rule", s)
		}
		return fmt.Errorf("%q is an IPv6 address in an IPv4 rule", s)
	}
	return nil
}

func validFirewallPort(s string) bool {
	parts := strings.Split(s, ":")
	if len(parts) > 2 {
		return false
	}
	prev := 0
	for _, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 || n > 65535 || n < prev {
			return false
		}
		prev = n
	}
	return true
}

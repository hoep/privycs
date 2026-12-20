package main

import (
	"os/exec"
	"strings"
	"testing"
)

// Saving the Firewall page must replace only its own rules. Until v0.9.6.39 it
// flushed INPUT/FORWARD/OUTPUT and set them to ACCEPT, removing CrowdSec,
// VPN forwarding, per-client access rules and port forwards.
func TestReplaceIptablesRules_OnlyOwnChains(t *testing.T) {
	w := &WebSocketAgent{}
	var cmds []string
	uc4FirewallSwapExec(t, func(name string, args []string) *exec.Cmd {
		line := name + " " + strings.Join(args, " ")
		cmds = append(cmds, line)
		// The jump does not exist yet; a legacy copy exists once.
		if strings.Contains(line, " -C INPUT -j ") {
			return uc4FirewallErrCmd()
		}
		if strings.Contains(line, " -D INPUT ") && strings.Count(strings.Join(cmds, "\n"), " -D INPUT ") > 1 {
			return uc4FirewallErrCmd()
		}
		return uc4FirewallOKCmd("")
	})
	applied, err := w.replaceIptablesRules("iptables", []IptablesRule{
		{Chain: "INPUT", Protocol: "tcp", DestinationPort: "22", Action: "accept"},
	})
	if err != nil || len(applied) != 1 {
		t.Fatalf("applied %v err %v", applied, err)
	}
	all := strings.Join(cmds, "\n")
	for _, forbidden := range []string{"-F INPUT", "-F FORWARD", "-F OUTPUT", " -P "} {
		if strings.Contains(all, forbidden) {
			t.Errorf("built-in chain touched (%q):\n%s", forbidden, all)
		}
	}
	for _, want := range []string{
		"iptables -F PRIVYCS-USER-INPUT",
		"iptables -I INPUT 1 -j PRIVYCS-USER-INPUT",
		"iptables -D INPUT -p tcp --dport 22 -j ACCEPT",
		"iptables -A PRIVYCS-USER-INPUT -p tcp --dport 22 -j ACCEPT",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("missing %q in:\n%s", want, all)
		}
	}
	// FORWARD and OUTPUT already have their jump (-C succeeded): no second one.
	if strings.Contains(all, "-I FORWARD 1") || strings.Contains(all, "-I OUTPUT 1") {
		t.Errorf("jump inserted although present:\n%s", all)
	}
}

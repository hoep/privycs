package main

import (
	"os/exec"
	"testing"
)

// cscli reports IPv6 decisions expanded, ipset lists them compressed; both
// must map to the same key so the ipset pass recognises the decision.
func TestCanonicalDecisionIPMatchesIPSetForm(t *testing.T) {
	expanded := "2001:0470:0001:0c84:0000:0000:0000:0016"
	compressed := "2001:470:1:c84::16"
	if got := canonicalDecisionIP(expanded); got != compressed {
		t.Fatalf("canonicalDecisionIP(%q) = %q, want %q", expanded, got, compressed)
	}
	if got := canonicalDecisionIP("1.2.3.4"); got != "1.2.3.4" {
		t.Fatalf("IPv4 changed: %q", got)
	}
	if got := canonicalDecisionIP("10.0.0.0/8"); got != "10.0.0.0/8" {
		t.Fatalf("range changed: %q", got)
	}

	uc2CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if args[len(args)-1] == "crowdsec6-blacklists" {
			return uc2CrowdsecFakeCmd("Members:\n2001:0470:0001:0c84:0000:0000:0000:0016 timeout 500\n")
		}
		return uc2CrowdsecFakeCmd("Members:\n")
	})
	r := &CrowdSecReporter{}
	ips := r.getIPsFromIPSet()
	if _, ok := ips[canonicalDecisionIP(expanded)]; !ok || len(ips) != 1 {
		t.Fatalf("ipset keys = %v, want the canonical form of %s", ips, expanded)
	}
}

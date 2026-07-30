package main

import (
	"os"
	"testing"
)

// The gateway runs its own host as the privycs-system pseudo agent and keeps a
// second copy of the whitelist-apply logic, separate from the one in cmd/agent.
// A process snapshot taken while CrowdSec was reloading traced the caller to
// bin/gateway -> sudo systemctl reload crowdsec, so this copy is the one that
// actually fires on this host. Reloading closes CrowdSec's database for 13 to 43
// seconds here, and an auto-ban issued in that window is lost, so a sync that
// changes nothing must not reload.

func ptr(s string) *string { return &s }

func TestBuildLocalWhitelistYAML_IsStableForEqualInput(t *testing.T) {
	// The change check compares rendered output, so identical input must render
	// byte-identically or every sync would look like a change.
	entries := []LocalWhitelistEntry{
		{CIDRNotation: "10.0.0.0/24", Reason: ptr("site")},
		{CIDRNotation: "10.0.1.5/32"},
	}
	if buildLocalWhitelistYAML(entries) != buildLocalWhitelistYAML(entries) {
		t.Fatal("rendering is not deterministic -- the reload skip could never trigger")
	}
	if buildLocalWhitelistYAML(entries) == buildLocalWhitelistYAML(entries[:1]) {
		t.Error("different entry sets must render differently")
	}
}

func TestLocalWhitelistParserUnchanged_FalseWhenFileAbsent(t *testing.T) {
	// The real parser path is root-owned and normally absent in tests. A missing
	// or unreadable file must never count as unchanged, otherwise the whitelist
	// would never reach CrowdSec at all.
	sam := &SystemAgentManager{}
	if _, err := os.Stat(localWhitelistParserDir + "/" + localWhitelistParserFileName); os.IsNotExist(err) {
		if sam.localWhitelistParserUnchanged([]LocalWhitelistEntry{{CIDRNotation: "10.0.0.0/24"}}) {
			t.Error("absent parser file must not be reported as unchanged")
		}
		return
	}
	t.Skip("parser file exists on this host; the absent-file branch cannot be exercised")
}

func TestLocalWhitelistParserConstants_MatchTheAgentSideLayout(t *testing.T) {
	// Both copies must target the same file. If they drift, the gateway writes a
	// whitelist the agent-side logic never sees, and vice versa.
	if localWhitelistParserDir != "/etc/crowdsec/parsers/s02-enrich" {
		t.Errorf("parser dir = %q, diverged from the agent-side path", localWhitelistParserDir)
	}
	if localWhitelistParserFileName != "privycs-whitelist.yaml" {
		t.Errorf("parser file = %q, diverged from the agent-side name", localWhitelistParserFileName)
	}
}

package main

// Coverage tests for pure helpers in system_agent_manager.go
// (Phase F-186).
//
// Bundle:
//   escapeYAMLString             -- pure char-replacement + truncation
//   generateWhitelistParserYAML  -- pure CrowdSec parser YAML builder
//   GetDeploymentMode            -- map iteration; "unknown" fallback
//   handleLocalSuricataConfig    -- TODO stub returning nil

import (
	"strings"
	"sync"
	"testing"
)

// ============================================================================
// escapeYAMLString
// ============================================================================

// CONTRACT PIN: newlines, carriage returns, and double quotes are
// the YAML-breaking chars; they MUST all be replaced (CRs dropped,
// newlines to spaces, dquotes to squotes). Drift would create
// CrowdSec parser files that fail YAML lint and the whitelist
// never applies.
func TestEscapeYAMLString_StripsBreakingChars(t *testing.T) {
	t.Parallel()
	sam := &SystemAgentManager{}
	got := sam.escapeYAMLString("line1\nline2\rline3\"quoted\"")
	if strings.Contains(got, "\n") || strings.Contains(got, "\r") || strings.Contains(got, "\"") {
		t.Errorf("escape failed: %q", got)
	}
	if !strings.Contains(got, "'quoted'") {
		t.Errorf("dquote -> squote: got %q", got)
	}
}

// CONTRACT PIN: strings longer than 100 chars are truncated to
// 97 + "...". Without truncation, a verbose reason could blow up
// the parser YAML beyond what CrowdSec parses.
func TestEscapeYAMLString_Truncates(t *testing.T) {
	t.Parallel()
	sam := &SystemAgentManager{}
	got := sam.escapeYAMLString(strings.Repeat("a", 150))
	if len(got) != 100 {
		t.Errorf("length: got %d want 100", len(got))
	}
	if !strings.HasSuffix(got, "...") {
		t.Errorf("must suffix with '...', got %q", got)
	}
}

func TestEscapeYAMLString_ShortStringPassesThrough(t *testing.T) {
	t.Parallel()
	sam := &SystemAgentManager{}
	if got := sam.escapeYAMLString("hello world"); got != "hello world" {
		t.Errorf("clean short string changed: %q", got)
	}
}

// ============================================================================
// generateWhitelistParserYAML
// ============================================================================

// CONTRACT PIN: empty entries list emits a "match nothing" stanza
// using the sentinel 255.255.255.255. Without this fallback, the
// parser file would have an empty expression list and CrowdSec
// would log a parse error at startup.
func TestGenerateWhitelistParserYAML_EmptyMatchesNothing(t *testing.T) {
	t.Parallel()
	sam := &SystemAgentManager{}
	got := sam.generateWhitelistParserYAML(nil)
	if !strings.Contains(got, "255.255.255.255") {
		t.Errorf("empty list must emit sentinel match-nothing, got %s", got)
	}
}

// CONTRACT PIN: every CIDR entry produces an IpInRange expression
// line. Operator-supplied reasons appear as YAML comments above
// the expression.
func TestGenerateWhitelistParserYAML_EntryEmission(t *testing.T) {
	t.Parallel()
	sam := &SystemAgentManager{}
	reason := "Office network"
	entries := []LocalWhitelistEntry{
		{CIDRNotation: "10.0.0.0/24", Reason: &reason},
		{CIDRNotation: "192.168.1.0/24", Reason: nil}, // nil reason -> default
	}
	got := sam.generateWhitelistParserYAML(entries)

	for _, want := range []string{
		"name: privycs/whitelist",
		"IpInRange(evt.Meta.source_ip, '10.0.0.0/24')",
		"IpInRange(evt.Meta.source_ip, '192.168.1.0/24')",
		"Office network",
		"Whitelisted by admin", // default reason
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}

// CONTRACT PIN: the YAML header MUST include "name:
// privycs/whitelist" and "whitelist:" so CrowdSec recognises the
// parser type. Renaming would silently disable the parser.
func TestGenerateWhitelistParserYAML_StructuralKeysPresent(t *testing.T) {
	t.Parallel()
	sam := &SystemAgentManager{}
	got := sam.generateWhitelistParserYAML(nil)
	for _, want := range []string{
		"name: privycs/whitelist",
		"whitelist:",
		"expression:",
		"reason:",
		"onsuccess: next_stage",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing structural key %q", want)
		}
	}
}

// ============================================================================
// GetDeploymentMode
// ============================================================================

func TestGetDeploymentMode_NoSystemAgentReturnsUnknown(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		agents:      map[string]*AgentConnection{},
		agentsMutex: sync.RWMutex{},
	}
	sam := NewSystemAgentManager(g)
	if got := sam.GetDeploymentMode(); got != "unknown" {
		t.Errorf("want 'unknown', got %q", got)
	}
}

func TestGetDeploymentMode_ReturnsSystemAgentMode(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		agents: map[string]*AgentConnection{
			"a-1": {ID: "a-1", IsSystemAgent: true, DeploymentMode: "hybrid"},
		},
		agentsMutex: sync.RWMutex{},
	}
	sam := NewSystemAgentManager(g)
	if got := sam.GetDeploymentMode(); got != "hybrid" {
		t.Errorf("got %q want hybrid", got)
	}
}

// ============================================================================
// handleLocalSuricataConfig -- TODO stub
// ============================================================================

// CONTRACT PIN: the stub returns nil. Pin this so when the real
// implementation lands, the pin breaks and forces a test update.
func TestHandleLocalSuricataConfig_StubReturnsNil(t *testing.T) {
	t.Parallel()
	sam := NewSystemAgentManager(&Gateway{})
	if err := sam.handleLocalSuricataConfig("a-1", nil); err != nil {
		t.Errorf("stub must return nil, got %v", err)
	}
}

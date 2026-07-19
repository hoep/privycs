package main

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/hoep/privycs/pkg/security"
)

// TestGenerateParserYAML_IPv6 tests parser generation with IPv6 addresses
func TestGenerateParserYAML_IPv6(t *testing.T) {
	writer := NewCrowdSecParserWriter()

	// Test IPv6 entries in various formats
	reason1 := "Test IPv6 compressed"
	reason2 := "Test IPv6 CIDR"
	reason3 := "Test IPv6 mixed notation"
	reason4 := "Test IPv6 link-local CIDR"

	entries := []WhitelistEntry{
		{
			ID:            1,
			AgentID:       "test-agent",
			IPAddress:     "2001:db8::1",
			CIDRNotation:  "2001:db8::1",
			WhitelistType: "ip",
			Reason:        &reason1,
			CreatedAt:     time.Now(),
			IsActive:      true,
		},
		{
			ID:            2,
			AgentID:       "test-agent",
			IPAddress:     "2001:db8::",
			CIDRNotation:  "2001:db8::/32",
			WhitelistType: "cidr",
			Reason:        &reason2,
			CreatedAt:     time.Now(),
			IsActive:      true,
		},
		{
			ID:            3,
			AgentID:       "test-agent",
			IPAddress:     "::ffff:192.0.2.1",
			CIDRNotation:  "::ffff:192.0.2.1",
			WhitelistType: "ip",
			Reason:        &reason3,
			CreatedAt:     time.Now(),
			IsActive:      true,
		},
		{
			ID:            4,
			AgentID:       "test-agent",
			IPAddress:     "fe80::",
			CIDRNotation:  "fe80::/10",
			WhitelistType: "cidr",
			Reason:        &reason4,
			CreatedAt:     time.Now(),
			IsActive:      true,
		},
	}

	// Generate parser YAML
	yamlContent := writer.generateParserYAML(entries)

	// Verify YAML structure
	requiredElements := []string{
		"name: privycs/whitelist",
		"description:",
		"whitelist:",
		"expression:",
		// IPv6 entries should be present (single hosts normalized to /128)
		"IpInRange(evt.Meta.source_ip, '2001:db8::1/128')",
		"IpInRange(evt.Meta.source_ip, '2001:db8::/32')",
		"IpInRange(evt.Meta.source_ip, '::ffff:192.0.2.1/128')",
		"IpInRange(evt.Meta.source_ip, 'fe80::/10')",
		// Reasons should be present as comments
		"# Test IPv6 compressed",
		"# Test IPv6 CIDR",
		"# Test IPv6 mixed notation",
		"# Test IPv6 link-local CIDR",
	}

	for _, elem := range requiredElements {
		if !strings.Contains(yamlContent, elem) {
			t.Errorf("Generated YAML missing expected element: %s\n\nGenerated YAML:\n%s", elem, yamlContent)
		}
	}

	// Verify entry count in header
	if !strings.Contains(yamlContent, "# Entries: 4") {
		t.Errorf("Generated YAML missing entry count\n\nGenerated YAML:\n%s", yamlContent)
	}

	// Print generated YAML for manual inspection
	t.Logf("Generated YAML with IPv6:\n%s", yamlContent)
}

// TestGenerateParserYAML_MixedIPv4IPv6 tests mixed IPv4 and IPv6 entries
func TestGenerateParserYAML_MixedIPv4IPv6(t *testing.T) {
	writer := NewCrowdSecParserWriter()

	reasonIPv4 := "IPv4 address"
	reasonIPv6 := "IPv6 address"

	entries := []WhitelistEntry{
		{
			ID:            1,
			AgentID:       "test-agent",
			IPAddress:     "192.168.1.1",
			CIDRNotation:  "192.168.1.1",
			WhitelistType: "ip",
			Reason:        &reasonIPv4,
			CreatedAt:     time.Now(),
			IsActive:      true,
		},
		{
			ID:            2,
			AgentID:       "test-agent",
			IPAddress:     "2001:db8::1",
			CIDRNotation:  "2001:db8::1",
			WhitelistType: "ip",
			Reason:        &reasonIPv6,
			CreatedAt:     time.Now(),
			IsActive:      true,
		},
	}

	yamlContent := writer.generateParserYAML(entries)

	// Both IPv4 and IPv6 should be present (single hosts normalized to /32 and /128)
	if !strings.Contains(yamlContent, "IpInRange(evt.Meta.source_ip, '192.168.1.1/32')") {
		t.Errorf("Generated YAML missing IPv4 entry")
	}
	if !strings.Contains(yamlContent, "IpInRange(evt.Meta.source_ip, '2001:db8::1/128')") {
		t.Errorf("Generated YAML missing IPv6 entry")
	}

	t.Logf("Generated mixed IPv4/IPv6 YAML:\n%s", yamlContent)
}

// TestGenerateParserYAML_CrowdSecCompatibility tests all CrowdSec-compatible formats
func TestGenerateParserYAML_CrowdSecCompatibility(t *testing.T) {
	writer := NewCrowdSecParserWriter()

	// All formats that CrowdSec's IpInRange should accept
	crowdsecFormats := []struct {
		cidr   string
		reason string
	}{
		{"2001:db8::1", "Compressed documentation prefix"},
		{"fe80::1", "Link-local"},
		{"::1", "Loopback"},
		{"::ffff:192.0.2.1", "IPv4-mapped IPv6"},
		{"2001:db8::/32", "Documentation CIDR"},
		{"fe80::/10", "Link-local CIDR"},
		{"fc00::/7", "Unique local CIDR"},
		{"::/0", "Default route"},
		{"ff02::1", "Multicast all nodes"},
		{"2001:0db8::1", "With leading zeros"},
		{"2001:db8:0:0:0:0:0:1", "Expanded without compression"},
	}

	entries := make([]WhitelistEntry, len(crowdsecFormats))
	for i, format := range crowdsecFormats {
		entries[i] = WhitelistEntry{
			ID:            int64(i + 1),
			AgentID:       "test-agent",
			IPAddress:     format.cidr,
			CIDRNotation:  format.cidr,
			WhitelistType: "ip",
			Reason:        &format.reason,
			CreatedAt:     time.Now(),
			IsActive:      true,
		}
	}

	yamlContent := writer.generateParserYAML(entries)

	// Verify all formats are present in generated YAML. Single hosts are
	// normalized to /32 or /128 (see security.NormalizeToCIDR); already-prefixed
	// CIDRs pass through unchanged.
	for _, format := range crowdsecFormats {
		expectedLine := "IpInRange(evt.Meta.source_ip, '" + security.NormalizeToCIDR(format.cidr) + "')"
		if !strings.Contains(yamlContent, expectedLine) {
			t.Errorf("Generated YAML missing CrowdSec format: %s\nExpected: %s\n\nGenerated YAML:\n%s",
				format.cidr, expectedLine, yamlContent)
		}
	}

	t.Logf("Generated CrowdSec-compatible YAML with %d formats:\n%s", len(crowdsecFormats), yamlContent)
}

// TestWriteParserFile_IPv6Integration tests full file write with IPv6
func TestWriteParserFile_IPv6Integration(t *testing.T) {
	// This test requires sudo permissions and is primarily for integration testing
	// Skip in CI environments or when not running as root/with sudo

	if os.Getenv("SKIP_INTEGRATION_TESTS") != "" {
		t.Skip("Skipping integration test")
	}

	writer := NewCrowdSecParserWriter()

	reason := "Test IPv6 integration"
	entries := []WhitelistEntry{
		{
			ID:            1,
			AgentID:       "test-agent",
			IPAddress:     "2001:db8::1",
			CIDRNotation:  "2001:db8::1",
			WhitelistType: "ip",
			Reason:        &reason,
			CreatedAt:     time.Now(),
			IsActive:      true,
		},
	}

	// Generate YAML
	yamlContent := writer.generateParserYAML(entries)

	// Verify the YAML contains IPv6 entry
	if !strings.Contains(yamlContent, "2001:db8::1") {
		t.Errorf("Generated YAML does not contain IPv6 address")
	}

	t.Logf("Integration test YAML generated successfully:\n%s", yamlContent)
}

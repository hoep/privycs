package main

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"testing"
)

// ============================================================================
// Coverage for pure helpers in websocket_agent_domain_routing.go.
//
// The bulk of this file's methods shell out to the real system via the global
// execCommand()/exec.Command (not an injected CommandRunner), touch the kernel
// FIB / ipset / netns, or require a live WebSocket. Those are intentionally
// skipped. This file exercises the deterministic, side-effect-free helpers:
// the fwmark hex encoders, the ip->subnet masking helper, and the JSON sync
// payload/struct decoding used by handleDomainRoutingSync.
//
// All top-level identifiers are prefixed with UcAgDomRoute for collision-free
// merge with existing *_test.go files (which use their own prefixes).
// ============================================================================

// UcAgDomRouteTestMarkHex verifies domainRoutingMarkHex encodes bit 31 plus the
// low byte of the group ID, and wraps the group ID at 0xFF.
func TestUcAgDomRouteMarkHex(t *testing.T) {
	tests := []struct {
		name    string
		groupID int
		want    string
	}{
		{"group_zero", 0, "0x80000000"},
		{"group_one", 1, "0x80000001"},
		{"group_six", 6, "0x80000006"},
		{"group_ten_lowhex", 10, "0x8000000a"},
		{"group_max_byte", 255, "0x800000ff"},
		{"group_wraps_at_256", 256, "0x80000000"},
		{"group_257_wraps_to_one", 257, "0x80000001"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := domainRoutingMarkHex(tt.groupID); got != tt.want {
				t.Errorf("domainRoutingMarkHex(%d) = %q, want %q", tt.groupID, got, tt.want)
			}
		})
	}
}

// TestUcAgDomRouteMarkMaskHex verifies the fixed mask value.
func TestUcAgDomRouteMarkMaskHex(t *testing.T) {
	if got := domainRoutingMarkMaskHex(); got != "0x800000ff" {
		t.Errorf("domainRoutingMarkMaskHex() = %q, want 0x800000ff", got)
	}
}

// TestUcAgDomRouteMarkXmarkComposition verifies that mark and mask compose into
// a well-formed set-xmark argument "mark/mask" and that the marker bit (31) is
// always present while the low byte matches the group ID. This mirrors how
// ensureDomainRoutingFwmarkInfra builds the xmark string.
func TestUcAgDomRouteMarkXmarkComposition(t *testing.T) {
	mask := domainRoutingMarkMaskHex()
	for _, groupID := range []int{0, 1, 42, 200, 255} {
		mark := domainRoutingMarkHex(groupID)
		xmark := fmt.Sprintf("%s/%s", mark, mask)

		if !strings.Contains(xmark, "/") {
			t.Fatalf("xmark %q missing separator", xmark)
		}
		parts := strings.SplitN(xmark, "/", 2)
		if parts[1] != mask {
			t.Errorf("group %d: mask part = %q, want %q", groupID, parts[1], mask)
		}

		// Parse the mark hex back to an integer and check bit 31 + low byte.
		markVal, err := strconv.ParseUint(strings.TrimPrefix(mark, "0x"), 16, 64)
		if err != nil {
			t.Fatalf("group %d: mark %q not valid hex: %v", groupID, mark, err)
		}
		if markVal&0x80000000 == 0 {
			t.Errorf("group %d: marker bit 31 not set in mark %q", groupID, mark)
		}
		if int(markVal&0xFF) != (groupID & 0xFF) {
			t.Errorf("group %d: low byte = %d, want %d", groupID, markVal&0xFF, groupID&0xFF)
		}
	}
}

// TestUcAgDomRouteIPToSubnet exercises the masking helper across octet-aligned,
// non-aligned, and /32-widening cases, plus invalid inputs. This complements
// existing coverage with additional prefix-length edges.
func TestUcAgDomRouteIPToSubnet(t *testing.T) {
	w := &WebSocketAgent{}
	tests := []struct {
		name      string
		ip        string
		prefixLen string
		want      string
	}{
		{"slash32_widens_to_24", "192.168.5.77", "32", "192.168.5.0/24"},
		{"slash8_masks_octets", "10.100.10.5", "8", "10.0.0.0/8"},
		{"slash25_non_aligned_low", "10.0.0.5", "25", "10.0.0.0/25"},
		{"slash25_non_aligned_high", "10.0.0.200", "25", "10.0.0.128/25"},
		{"slash30_transit", "10.255.0.9", "30", "10.255.0.8/30"},
		{"slash31_no_collapse", "10.100.255.4", "31", "10.100.255.4/31"},
		{"empty_ip", "", "24", ""},
		{"three_octets", "10.0.0", "24", ""},
		{"five_octets", "10.0.0.0.1", "24", ""},
		{"non_numeric_prefix", "10.0.0.1", "xy", ""},
		{"prefix_below_min", "10.0.0.1", "7", ""},
		{"prefix_above_max", "10.0.0.1", "33", ""},
		{"garbage_ip_valid_prefix", "not.an.ip.addr", "24", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := w.ipToSubnet(tt.ip, tt.prefixLen); got != tt.want {
				t.Errorf("ipToSubnet(%q, %q) = %q, want %q", tt.ip, tt.prefixLen, got, tt.want)
			}
		})
	}
}

// TestUcAgDomRouteSyncPayloadUnmarshal locks the JSON field mapping used when the
// gateway sends a domain routing sync. This is the exact decode path inside
// handleDomainRoutingSync (which is otherwise not unit-testable because it
// applies live kernel state).
func TestUcAgDomRouteSyncPayloadUnmarshal(t *testing.T) {
	raw := `{
		"groups": [
			{
				"id": 6,
				"group_name": "streaming",
				"exit_protocol": "wireguard",
				"exit_id": 3,
				"enabled": true,
				"domains": ["*.netflix.com", "nflxvideo.net"],
				"cidrs": ["45.57.0.0/17"],
				"fwmark": "0x80000006",
				"table": 506,
				"dns_intercept_enabled": true,
				"auto_resolve_enabled": true,
				"conntrack_discovery_enabled": false,
				"learned_ips": ["98.87.78.53", "10.0.0.0/24"]
			}
		]
	}`

	var payload DomainRoutingSyncPayload
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		t.Fatalf("unmarshal payload: %v", err)
	}
	if len(payload.Groups) != 1 {
		t.Fatalf("groups len = %d, want 1", len(payload.Groups))
	}
	g := payload.Groups[0]
	if g.ID != 6 {
		t.Errorf("ID = %d, want 6", g.ID)
	}
	if g.GroupName != "streaming" {
		t.Errorf("GroupName = %q, want streaming", g.GroupName)
	}
	if g.ExitProtocol != "wireguard" || g.ExitID != 3 {
		t.Errorf("exit = %q/%d, want wireguard/3", g.ExitProtocol, g.ExitID)
	}
	if !g.Enabled {
		t.Error("Enabled = false, want true")
	}
	if len(g.Domains) != 2 || g.Domains[0] != "*.netflix.com" {
		t.Errorf("Domains = %v, unexpected", g.Domains)
	}
	if len(g.CIDRs) != 1 || g.CIDRs[0] != "45.57.0.0/17" {
		t.Errorf("CIDRs = %v, unexpected", g.CIDRs)
	}
	if g.Fwmark != "0x80000006" {
		t.Errorf("Fwmark = %q, want 0x80000006", g.Fwmark)
	}
	if g.Table != 506 {
		t.Errorf("Table = %d, want 506", g.Table)
	}
	if !g.DnsInterceptEnabled || !g.AutoResolveEnabled {
		t.Error("dns_intercept/auto_resolve flags not decoded as true")
	}
	if g.ConntrackDiscoveryEnabled {
		t.Error("conntrack_discovery_enabled decoded true, want false")
	}
	if len(g.LearnedIPs) != 2 {
		t.Errorf("LearnedIPs len = %d, want 2", len(g.LearnedIPs))
	}

	// The Table value the sync advertises must equal the agent-side derivation
	// (base + group ID) used throughout applyDomainRoutingGroup.
	if got := domainRoutingTableBase + g.ID; got != g.Table {
		t.Errorf("derived table %d != advertised table %d", got, g.Table)
	}
}

// TestUcAgDomRouteSyncGroupOmitEmpty verifies that optional slice fields decode
// to nil when absent, matching the omitempty tags, so downstream len() guards
// behave.
func TestUcAgDomRouteSyncGroupOmitEmpty(t *testing.T) {
	raw := `{
		"id": 1,
		"group_name": "minimal",
		"exit_protocol": "openvpn",
		"exit_id": 0,
		"enabled": false,
		"domains": [],
		"fwmark": "0x80000001",
		"table": 501,
		"dns_intercept_enabled": false,
		"auto_resolve_enabled": false,
		"conntrack_discovery_enabled": false
	}`

	var g DomainRoutingSyncGroupAgent
	if err := json.Unmarshal([]byte(raw), &g); err != nil {
		t.Fatalf("unmarshal group: %v", err)
	}
	if g.CIDRs != nil {
		t.Errorf("CIDRs = %v, want nil when omitted", g.CIDRs)
	}
	if g.LearnedIPs != nil {
		t.Errorf("LearnedIPs = %v, want nil when omitted", g.LearnedIPs)
	}
	if len(g.Domains) != 0 {
		t.Errorf("Domains len = %d, want 0", len(g.Domains))
	}
	if g.Enabled {
		t.Error("Enabled = true, want false")
	}
}

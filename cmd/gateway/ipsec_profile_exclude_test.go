package main

import (
	"strings"
	"testing"

	"github.com/hoep/privycs/internal/gateway/services"
)

// These tests cover the dual-stack split-tunnel exclude fix across the
// IPSec client profile generators. Before the fix the IPv6 path was
// hardcoded (Windows: blanket 2000::/3; Linux: appended ::/0; iOS:
// IncludeAllNetworks=true which makes Apple ignore ExcludedRoutes), so
// IPv6 excluded networks were silently tunnelled. Assertions are made on
// the generated profile text -- the contract a client actually consumes.

func baseExcludeParams() services.MobileProfileParams {
	return services.MobileProfileParams{
		ConnectionName:     "unit-excl",
		ProfileDisplayName: "Unit Excl",
		RemoteAddress:      "vpn.example.test",
		RemoteID:           "unit@example.test",
		LocalID:            "unit@example.test",
	}
}

func TestIOSMobileConfig_ExcludedRoutesDualStack(t *testing.T) {
	p := baseExcludeParams()
	p.BypassNetworks = []string{"10.10.10.0/24", "2001:db8:b:14ee::/64"}
	p.DNSServers = []string{"10.100.10.150"}

	out, err := services.GenerateIOSMobileConfig(p, "Example CA")
	if err != nil {
		t.Fatalf("generateIOSMobileConfig: %v", err)
	}
	s := string(out)

	// IncludeAllNetworks must be gated OFF (Apple ignores ExcludedRoutes otherwise).
	if !strings.Contains(s, "<key>IncludeAllNetworks</key>") || !strings.Contains(s, "<false/>") {
		t.Errorf("IncludeAllNetworks not gated to <false/> when excludes present")
	}
	for _, want := range []string{
		"<key>IPv4</key>", "<key>IPv6</key>", "<key>OverridePrimary</key>",
		"<key>ExcludedRoutes</key>", "<key>IncludedRoutes</key>",
		"10.10.10.0", "255.255.255.0", // v4 excluded route
		"10.100.10.150", "255.255.255.255", // DNS forced through VPN (/32)
		"2001:db8:b:14ee::", "<key>DestinationPrefixLength</key>", "<integer>64</integer>",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("iOS profile missing %q", want)
		}
	}
}

func TestIOSMobileConfig_NoExcludesKeepsFullTunnel(t *testing.T) {
	p := baseExcludeParams()
	// No BypassNetworks -> behaviour must stay byte-compatible: full tunnel.
	out, err := services.GenerateIOSMobileConfig(p, "Example CA")
	if err != nil {
		t.Fatalf("generateIOSMobileConfig: %v", err)
	}
	s := string(out)
	if !strings.Contains(s, "<key>IncludeAllNetworks</key>") || !strings.Contains(s, "<true/>") {
		t.Errorf("IncludeAllNetworks must remain <true/> with no excludes")
	}
	if strings.Contains(s, "<key>IPv4</key>") || strings.Contains(s, "<key>ExcludedRoutes</key>") {
		t.Errorf("split-tunnel IPv4/ExcludedRoutes dict must NOT appear with no excludes")
	}
}

func TestWindowsProfile_IPv6ComplementAndDNS(t *testing.T) {
	p := baseExcludeParams()
	p.BypassNetworks = []string{"10.10.10.0/24", "2001:db8:b:14ee::/64"}
	p.DNSServers = []string{"10.100.10.150"}

	out, err := services.GenerateWindowsPowerShellProfile(p)
	if err != nil {
		t.Fatalf("generateWindowsPowerShellProfile: %v", err)
	}
	s := string(out)
	if strings.Contains(s, `DestinationPrefix "2000::/3"`) {
		t.Errorf("blanket 2000::/3 must NOT be present when IPv6 excludes exist")
	}
	if strings.Contains(s, `DestinationPrefix "2001:db8:b:14ee::/64"`) {
		t.Errorf("excluded IPv6 network must NOT be a VPN route")
	}
	if !strings.Contains(s, `DestinationPrefix "10.100.10.150/32"`) {
		t.Errorf("DNS server must be forced through VPN as /32 host route")
	}
}

func TestWindowsProfile_NoV6ExcludesKeepsFullV6Tunnel(t *testing.T) {
	p := baseExcludeParams()
	p.BypassNetworks = []string{"10.10.10.0/24"} // IPv4-only excludes
	out, err := services.GenerateWindowsPowerShellProfile(p)
	if err != nil {
		t.Fatalf("generateWindowsPowerShellProfile: %v", err)
	}
	if !strings.Contains(string(out), `DestinationPrefix "2000::/3"`) {
		t.Errorf("full IPv6 tunnel (2000::/3) must be preserved when no IPv6 excludes")
	}
}

func TestLinuxProfile_DualStackRemoteTS(t *testing.T) {
	p := baseExcludeParams()
	p.BypassNetworks = []string{"10.10.10.0/24", "2001:db8:b:14ee::/64"}
	out, err := generateLinuxShellProfile(p)
	if err != nil {
		t.Fatalf("generateLinuxShellProfile: %v", err)
	}
	// The excluded CIDRs legitimately appear in the script's human-readable
	// "these go via local gateway" info block. The fix is about the swanctl
	// remote_ts line specifically -- assert on that exact line only.
	var remoteTS string
	for _, ln := range strings.Split(string(out), "\n") {
		if strings.Contains(ln, "remote_ts =") {
			remoteTS = strings.TrimSpace(ln)
			break
		}
	}
	if remoteTS == "" {
		t.Fatalf("no remote_ts line found in Linux profile")
	}
	if strings.Contains(remoteTS, "10.10.10.0/24") {
		t.Errorf("excluded IPv4 net must be carved out of remote_ts, got: %s", remoteTS)
	}
	if strings.Contains(remoteTS, "2001:db8:b:14ee::/64") {
		t.Errorf("excluded IPv6 net must be carved out of remote_ts (dual-stack fix), got: %s", remoteTS)
	}
	if strings.HasSuffix(remoteTS, "0.0.0.0/0, ::/0") {
		t.Errorf("remote_ts is the blanket full-tunnel value -- excludes were not applied: %s", remoteTS)
	}
}

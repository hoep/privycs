package main

import (
	"net"
	"testing"
	"time"
)

// ws5pure2_containsProtocol covers the simple membership helper used during
// connect enrollment protocol detection.
func TestWS5Pure2_containsProtocol(t *testing.T) {
	cases := []struct {
		name      string
		protocols []string
		probe     string
		want      bool
	}{
		{"present_first", []string{"wireguard", "openvpn"}, "wireguard", true},
		{"present_last", []string{"wireguard", "openvpn", "ipsec"}, "ipsec", true},
		{"absent", []string{"wireguard"}, "openvpn", false},
		{"empty_slice", nil, "wireguard", false},
		{"empty_probe_absent", []string{"wireguard"}, "", false},
		{"empty_probe_present", []string{""}, "", true},
		{"case_sensitive", []string{"WireGuard"}, "wireguard", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := containsProtocol(tc.protocols, tc.probe); got != tc.want {
				t.Fatalf("containsProtocol(%v,%q)=%v want %v", tc.protocols, tc.probe, got, tc.want)
			}
		})
	}
}

// ws5pure2_extractDecisionStringFields covers the string-field extractor for
// CrowdSec decisions, including the IP-parse branch and the skip-on-missing path.
func TestWS5Pure2_extractDecisionStringFields(t *testing.T) {
	t.Run("all_fields", func(t *testing.T) {
		d := &CrowdSecDecision{}
		data := map[string]interface{}{
			"decision_id":   "dec-1",
			"ip_address":    "203.0.113.7",
			"decision_type": "ban",
			"origin":        "crowdsec",
			"scenario":      "ssh-bf",
			"scope":         "Ip",
			"value":         "203.0.113.7",
		}
		extractDecisionStringFields(d, data)
		if d.DecisionID == nil || *d.DecisionID != "dec-1" {
			t.Fatalf("DecisionID not set")
		}
		if d.IPAddress == nil || !d.IPAddress.Equal(net.ParseIP("203.0.113.7")) {
			t.Fatalf("IPAddress=%v", d.IPAddress)
		}
		if d.DecisionType != "ban" || d.Origin != "crowdsec" {
			t.Fatalf("type/origin not set: %q %q", d.DecisionType, d.Origin)
		}
		if d.Scenario == nil || *d.Scenario != "ssh-bf" {
			t.Fatalf("Scenario not set")
		}
		if d.Scope == nil || *d.Scope != "Ip" || d.Value == nil || *d.Value != "203.0.113.7" {
			t.Fatalf("scope/value not set")
		}
	})

	t.Run("invalid_ip_left_nil", func(t *testing.T) {
		d := &CrowdSecDecision{}
		extractDecisionStringFields(d, map[string]interface{}{"ip_address": "not-an-ip"})
		if d.IPAddress != nil {
			t.Fatalf("expected IPAddress nil for invalid ip, got %v", d.IPAddress)
		}
	})

	t.Run("wrong_type_ignored", func(t *testing.T) {
		d := &CrowdSecDecision{}
		extractDecisionStringFields(d, map[string]interface{}{
			"decision_id": 42, // not a string
			"origin":      true,
		})
		if d.DecisionID != nil || d.Origin != "" {
			t.Fatalf("non-string values must be ignored")
		}
	})

	t.Run("empty_map", func(t *testing.T) {
		d := &CrowdSecDecision{}
		extractDecisionStringFields(d, map[string]interface{}{})
		if d.DecisionID != nil || d.IPAddress != nil || d.DecisionType != "" {
			t.Fatalf("empty map should leave decision untouched")
		}
	})
}

// ws5pure2_extractDecisionTimeFields covers duration/expiry parsing branches.
func TestWS5Pure2_extractDecisionTimeFields(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		d := &CrowdSecDecision{}
		extractDecisionTimeFields(d, map[string]interface{}{
			"duration":   "4h",
			"expires_at": "2026-01-02T15:04:05Z",
		})
		if d.Duration == nil || *d.Duration != 4*time.Hour {
			t.Fatalf("Duration=%v", d.Duration)
		}
		if d.ExpiresAt == nil {
			t.Fatalf("ExpiresAt nil")
		}
		want, _ := time.Parse(time.RFC3339, "2026-01-02T15:04:05Z")
		if !d.ExpiresAt.Equal(want) {
			t.Fatalf("ExpiresAt=%v want %v", *d.ExpiresAt, want)
		}
	})

	t.Run("invalid_duration_and_time", func(t *testing.T) {
		d := &CrowdSecDecision{}
		extractDecisionTimeFields(d, map[string]interface{}{
			"duration":   "nonsense",
			"expires_at": "also-bad",
		})
		if d.Duration != nil || d.ExpiresAt != nil {
			t.Fatalf("invalid values must not set fields")
		}
	})

	t.Run("missing", func(t *testing.T) {
		d := &CrowdSecDecision{}
		extractDecisionTimeFields(d, map[string]interface{}{})
		if d.Duration != nil || d.ExpiresAt != nil {
			t.Fatalf("missing keys must leave fields nil")
		}
	})
}

// ws5pure2_extractDecisionFields covers the combined dispatcher.
func TestWS5Pure2_extractDecisionFields(t *testing.T) {
	d := &CrowdSecDecision{}
	extractDecisionFields(d, map[string]interface{}{
		"decision_type": "captcha",
		"duration":      "30m",
	})
	if d.DecisionType != "captcha" {
		t.Fatalf("string field not extracted")
	}
	if d.Duration == nil || *d.Duration != 30*time.Minute {
		t.Fatalf("time field not extracted")
	}
}

// ws5pure2_calculateMTURecommendation covers each role/protocol branch plus
// the NeedsFix flag.
func TestWS5Pure2_calculateMTURecommendation(t *testing.T) {
	cases := []struct {
		name       string
		role       string
		current    int
		protocol   string
		wantRec    int
		wantClient int
		wantFix    bool
	}{
		{"overlay_wg", "overlay_clients", 1420, "wireguard", 1420, 1340, false},
		{"overlay_ovpn", "overlay_clients", 1500, "openvpn", 1320, 1320, true},
		{"overlay_ipsec", "overlay_clients", 1320, "ipsec", 1320, 1320, false},
		{"overlay_providers", "overlay_providers", 1400, "wireguard", 1420, 0, true},
		{"routing", "routing", 1420, "wireguard", 1420, 1420, false},
		{"plain_openvpn", "server", 1500, "openvpn", 1420, 1420, true},
		{"plain_ipsec", "server", 1400, "ipsec", 1400, 1400, false},
		{"default_wg", "server", 1420, "wireguard", 1420, 1420, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := calculateMTURecommendation("if0", tc.role, tc.current, tc.protocol)
			if got.InterfaceName != "if0" || got.InterfaceRole != tc.role || got.CurrentMTU != tc.current {
				t.Fatalf("metadata not propagated: %+v", got)
			}
			if got.RecommendedMTU != tc.wantRec {
				t.Fatalf("RecommendedMTU=%d want %d", got.RecommendedMTU, tc.wantRec)
			}
			if got.ClientMTU != tc.wantClient {
				t.Fatalf("ClientMTU=%d want %d", got.ClientMTU, tc.wantClient)
			}
			if got.NeedsFix != tc.wantFix {
				t.Fatalf("NeedsFix=%v want %v", got.NeedsFix, tc.wantFix)
			}
			if got.Explanation == "" || got.EncapsulationInfo == "" {
				t.Fatalf("explanation/encapsulation must be non-empty: %+v", got)
			}
		})
	}
}

// ws5pure2_extractBulkOpenVPNUserPass covers the deliberate no-op extractor.
func TestWS5Pure2_extractBulkOpenVPNUserPass(t *testing.T) {
	user, pass, ok := extractBulkOpenVPNUserPass(nil)
	if user != "" || pass != "" || ok {
		t.Fatalf("expected empty/false, got %q %q %v", user, pass, ok)
	}
}

// ws5pure2_ipsecExtractIP covers port stripping, CIDR stripping, IPv6 handling.
func TestWS5Pure2_ipsecExtractIP(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"", ""},
		{"1.2.3.4", "1.2.3.4"},
		{"1.2.3.4:12345", "1.2.3.4"},
		{"1.2.3.4/32", "1.2.3.4"},
		{"1.2.3.4:12345", "1.2.3.4"},
		{"10.0.0.1/24", "10.0.0.1"},
		{"2001:db8::1", "2001:db8::1"}, // colon-in-host => port not stripped
		{"fe80::1/64", "fe80::1"},      // CIDR stripped, host kept
	}
	for _, tc := range cases {
		if got := ipsecExtractIP(tc.in); got != tc.want {
			t.Fatalf("ipsecExtractIP(%q)=%q want %q", tc.in, got, tc.want)
		}
	}
}

// ws5pure2_ipsecStringPtrVal covers nil and non-nil pointer deref.
func TestWS5Pure2_ipsecStringPtrVal(t *testing.T) {
	if got := ipsecStringPtrVal(nil); got != "" {
		t.Fatalf("nil ptr want empty, got %q", got)
	}
	s := "hello"
	if got := ipsecStringPtrVal(&s); got != "hello" {
		t.Fatalf("got %q", got)
	}
	empty := ""
	if got := ipsecStringPtrVal(&empty); got != "" {
		t.Fatalf("empty ptr want empty, got %q", got)
	}
}

// ws5pure2_ipsecPublicCertFileNames covers the public cert filename derivation.
func TestWS5Pure2_ipsecPublicCertFileNames(t *testing.T) {
	cert, chain := ipsecPublicCertFileNames("vpn.example.com")
	if cert == "" || chain == "" {
		t.Fatalf("empty filenames: %q %q", cert, chain)
	}
	if cert == chain {
		t.Fatalf("cert and chain must differ: %q", cert)
	}
	// Deterministic for identical input.
	cert2, chain2 := ipsecPublicCertFileNames("vpn.example.com")
	if cert != cert2 || chain != chain2 {
		t.Fatalf("non-deterministic output")
	}
}

// ws5pure2_buildSANsFromInterface covers nil/empty/set LocalID branches.
func TestWS5Pure2_buildSANsFromInterface(t *testing.T) {
	if got := buildSANsFromInterface(&CreateIPSecInterfaceRequest{}); len(got) != 0 {
		t.Fatalf("nil LocalID want empty, got %v", got)
	}
	empty := ""
	if got := buildSANsFromInterface(&CreateIPSecInterfaceRequest{LocalID: &empty}); len(got) != 0 {
		t.Fatalf("empty LocalID want empty, got %v", got)
	}
	id := "vpn.example.com"
	got := buildSANsFromInterface(&CreateIPSecInterfaceRequest{LocalID: &id})
	if len(got) != 1 || got[0] != "vpn.example.com" {
		t.Fatalf("got %v", got)
	}
}

// ws5pure2_resolveIPv6Pool covers explicit-pool short-circuit; the auto-generate
// branch is delegated to services (covered elsewhere) and just exercised here.
func TestWS5Pure2_resolveIPv6Pool(t *testing.T) {
	explicit := "fd00::/64"
	v4 := "10.8.0.0/24"
	if got := resolveIPv6Pool(&explicit, &v4); got != "fd00::/64" {
		t.Fatalf("explicit pool not returned: %q", got)
	}
	emptyExplicit := ""
	// nil ipv4 -> services returns empty string (no panic).
	if got := resolveIPv6Pool(&emptyExplicit, nil); got != "" {
		t.Fatalf("empty explicit + nil v4 want empty, got %q", got)
	}
	if got := resolveIPv6Pool(nil, nil); got != "" {
		t.Fatalf("nil explicit + nil v4 want empty, got %q", got)
	}
}

// ws5pure2_DNSConfigurationValidate covers each validation branch.
func TestWS5Pure2_DNSConfigurationValidate(t *testing.T) {
	base := func() *DNSConfiguration {
		return &DNSConfiguration{
			AgentID:         "agent-1",
			UpstreamServers: []string{"1.1.1.1"},
			CacheTTLSeconds: 300,
			CoreDNSPort:     53,
			BindMode:        "all",
		}
	}
	if err := base().Validate(); err != nil {
		t.Fatalf("valid config rejected: %v", err)
	}

	cases := []struct {
		name  string
		mut   func(*DNSConfiguration)
		field string
	}{
		{"no_agent", func(c *DNSConfiguration) { c.AgentID = "" }, "agent_id"},
		{"no_upstream", func(c *DNSConfiguration) { c.UpstreamServers = nil }, "upstream_servers"},
		{"ttl_low", func(c *DNSConfiguration) { c.CacheTTLSeconds = 0 }, "cache_ttl_seconds"},
		{"ttl_high", func(c *DNSConfiguration) { c.CacheTTLSeconds = 90000 }, "cache_ttl_seconds"},
		{"port_low", func(c *DNSConfiguration) { c.CoreDNSPort = 0 }, "coredns_port"},
		{"port_high", func(c *DNSConfiguration) { c.CoreDNSPort = 70000 }, "coredns_port"},
		{"bad_bindmode", func(c *DNSConfiguration) { c.BindMode = "bogus" }, "bind_mode"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := base()
			tc.mut(c)
			err := c.Validate()
			if err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
			ve, ok := err.(*DNSValidationError)
			if !ok {
				t.Fatalf("expected *DNSValidationError, got %T", err)
			}
			if ve.Field != tc.field {
				t.Fatalf("field=%q want %q", ve.Field, tc.field)
			}
			if ve.Error() == "" {
				t.Fatalf("Error() empty")
			}
		})
	}
}

// ws5pure2_DNSConfigurationSyncFlags covers IsSynced / NeedsSync.
func TestWS5Pure2_DNSConfigurationSyncFlags(t *testing.T) {
	cases := []struct {
		status    string
		isSynced  bool
		needsSync bool
	}{
		{"synced", true, false},
		{"pending", false, true},
		{"failed", false, true},
		{"syncing", false, false},
	}
	for _, tc := range cases {
		c := &DNSConfiguration{SyncStatus: tc.status}
		if c.IsSynced() != tc.isSynced {
			t.Fatalf("%s IsSynced=%v want %v", tc.status, c.IsSynced(), tc.isSynced)
		}
		if c.NeedsSync() != tc.needsSync {
			t.Fatalf("%s NeedsSync=%v want %v", tc.status, c.NeedsSync(), tc.needsSync)
		}
	}
}

// ws5pure2_DNSConfigurationToCorefile covers the corefile renderer with
// optional blocks and custom zones.
func TestWS5Pure2_DNSConfigurationToCorefile(t *testing.T) {
	c := &DNSConfiguration{
		UpstreamServers: []string{"1.1.1.1", "8.8.8.8"},
		CacheEnabled:    true,
		CacheTTLSeconds: 30,
		DNSSECEnabled:   true,
		LoggingEnabled:  true,
		LogQueries:      true,
		CustomZones: []DNSZone{
			{
				Zone: "internal.test",
				Records: []DNSRecord{
					{Name: "@", Type: "A", Value: "10.0.0.1"},
					{Name: "host", Type: "AAAA", Value: "fd00::1"},
					{Name: "skip", Type: "TXT", Value: "ignored"},
				},
			},
		},
	}
	out := c.ToCorefile()
	for _, want := range []string{
		".:53 {",
		"forward . 1.1.1.1 8.8.8.8",
		"dnssec",
		"errors",
		"log",
		"prometheus :9153",
		"health :8080",
		"ready :8081",
		"internal.test {",
		"hosts {",
		"10.0.0.1 internal.test", // "@" maps to the zone name
		"fd00::1 host.internal.test",
		"fallthrough",
	} {
		if !ws5pure2Contains(out, want) {
			t.Fatalf("corefile missing %q\n---\n%s", want, out)
		}
	}
	// TXT record value must NOT be rendered as a hosts entry.
	if ws5pure2Contains(out, "ignored") {
		t.Fatalf("TXT record should not appear in hosts block:\n%s", out)
	}

	// Minimal config: optional blocks disabled.
	min := &DNSConfiguration{UpstreamServers: []string{"9.9.9.9"}}
	mout := min.ToCorefile()
	if ws5pure2Contains(mout, "dnssec") || ws5pure2Contains(mout, "errors") {
		t.Fatalf("disabled blocks should be absent:\n%s", mout)
	}
	if !ws5pure2Contains(mout, "forward . 9.9.9.9") {
		t.Fatalf("forward line missing:\n%s", mout)
	}
}

// ws5pure2_mapAnswerToRecord covers A/AAAA/CNAME classification and wildcard.
func TestWS5Pure2_mapAnswerToRecord(t *testing.T) {
	cases := []struct {
		name       string
		domain     string
		answer     string
		wantDomain string
		wantType   string
		wantWild   bool
	}{
		{"a", "Host.Example.COM", "203.0.113.5", "host.example.com", "A", false},
		{"aaaa", "v6.test", "2001:db8::5", "v6.test", "AAAA", false},
		{"cname", "alias.test", "target.example.com", "alias.test", "CNAME", false},
		{"wildcard", "*.wild.test", "10.0.0.9", "wild.test", "A", true},
		{"trim_space", "  spaced.test  ", "  10.0.0.1  ", "spaced.test", "A", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := mapAnswerToRecord(tc.domain, tc.answer)
			if rec.Domain != tc.wantDomain {
				t.Fatalf("Domain=%q want %q", rec.Domain, tc.wantDomain)
			}
			if rec.RecordType != tc.wantType {
				t.Fatalf("RecordType=%q want %q", rec.RecordType, tc.wantType)
			}
			if rec.IsWildcard != tc.wantWild {
				t.Fatalf("IsWildcard=%v want %v", rec.IsWildcard, tc.wantWild)
			}
		})
	}
}

// ws5pure2_convertIPSecOverlayProviderToResponse covers credential/cert flag derivation.
func TestWS5Pure2_convertIPSecOverlayProviderToResponse(t *testing.T) {
	user := "u"
	psk := "p"
	cert := "c"
	t.Run("with_credentials_and_cert", func(t *testing.T) {
		p := IPSecOverlayProvider{
			ID: 7, AgentID: "a", Name: "n", ProviderType: "ikev2",
			AuthMethod: "psk", UsernameEncrypted: &user, PSKEncrypted: &psk,
			CertificateEncrypted: &cert, Enabled: true, ExitCount: 3, ActiveExitCount: 2,
		}
		r := convertIPSecOverlayProviderToResponse(p)
		if !r.HasCredentials || !r.HasCertificate {
			t.Fatalf("flags wrong: %+v", r)
		}
		if r.ID != 7 || r.Name != "n" || r.ExitCount != 3 || r.ActiveExitCount != 2 {
			t.Fatalf("fields not mapped: %+v", r)
		}
	})
	t.Run("no_credentials_no_cert", func(t *testing.T) {
		r := convertIPSecOverlayProviderToResponse(IPSecOverlayProvider{Name: "x"})
		if r.HasCredentials || r.HasCertificate {
			t.Fatalf("expected false flags: %+v", r)
		}
	})
	t.Run("only_psk", func(t *testing.T) {
		r := convertIPSecOverlayProviderToResponse(IPSecOverlayProvider{PSKEncrypted: &psk})
		if !r.HasCredentials {
			t.Fatalf("psk should set HasCredentials")
		}
	})
}

// ws5pure2_convertIPSecOverlayExitToResponse covers the exit struct mapper.
func TestWS5Pure2_convertIPSecOverlayExitToResponse(t *testing.T) {
	cc := "AT"
	e := IPSecOverlayExit{
		ID: 11, ProviderID: 3, ProviderName: "prov", ExitName: "exit",
		ServerHostname: "h.example.com", ServerPort: 500, CountryCode: &cc,
		Weight: 5, IsActive: true, HealthStatus: "healthy",
	}
	r := convertIPSecOverlayExitToResponse(e)
	if r.ID != 11 || r.ProviderID != 3 || r.ProviderName != "prov" {
		t.Fatalf("ids not mapped: %+v", r)
	}
	if r.ServerHostname != "h.example.com" || r.ServerPort != 500 {
		t.Fatalf("server not mapped: %+v", r)
	}
	if r.CountryCode == nil || *r.CountryCode != "AT" {
		t.Fatalf("country not mapped")
	}
	if !r.IsActive || r.HealthStatus != "healthy" || r.Weight != 5 {
		t.Fatalf("status not mapped: %+v", r)
	}
}

// ws5pure2_generateAggressiveAWGConfig covers the deterministic-structure
// generator (crypto/rand only fills magic headers).
func TestWS5Pure2_generateAggressiveAWGConfig(t *testing.T) {
	cfg, err := generateAggressiveAWGConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg == nil {
		t.Fatalf("nil config")
	}
	if cfg.Jc != 15 || cfg.Jmin != 40 || cfg.Jmax != 500 {
		t.Fatalf("junk params wrong: %+v", cfg)
	}
	if cfg.S1 != 64 || cfg.S2 != 64 || cfg.S3 != 32 || cfg.S4 != 24 {
		t.Fatalf("padding params wrong: %+v", cfg)
	}
	if cfg.I1 == "" {
		t.Fatalf("I1 mimicry should be set")
	}
	// Must pass the entity's own validation (ranges enforced there).
	if err := cfg.Validate(); err != nil {
		t.Fatalf("generated config fails entity validation: %v", err)
	}
}

// contains is a tiny substring helper local to this file to avoid pulling in
// strings just for the corefile assertions.
func ws5pure2Contains(haystack, needle string) bool {
	if len(needle) == 0 {
		return true
	}
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return true
		}
	}
	return false
}

package main

import (
	"strings"
	"testing"
)

// newTestCoreDNSManager builds a CoreDNSManager with deterministic paths so the
// generator tests do not depend on /etc/coredns or /var/lib/coredns existing.
// Only the path fields used by the pure generators (dataDir) need to be set.
func newTestCoreDNSManager() *CoreDNSManager {
	return &CoreDNSManager{
		configPath: "/tmp/test-coredns/Corefile",
		binaryPath: "/tmp/test-coredns/coredns",
		dataDir:    "/tmp/test-coredns/data",
		logPath:    "/tmp/test-coredns/coredns.log",
	}
}

// TestCoreDNSGenerateCorefileErrors covers the input-validation branches of
// GenerateCorefile (nil config, no upstream servers).
func TestCoreDNSGenerateCorefileErrors(t *testing.T) {
	m := newTestCoreDNSManager()

	if _, err := m.GenerateCorefile(nil); err == nil {
		t.Errorf("expected error for nil config, got nil")
	}

	// An empty upstream list is valid since v0.9.6.1: dnsmasq then uses the
	// discovered resolvers, and the Corefile does not depend on it.
	if _, err := m.GenerateCorefile(&CoreDNSConfig{UpstreamServers: nil}); err != nil {
		t.Errorf("empty upstream servers must not fail: %v", err)
	}
}

// TestCoreDNSGenerateCorefileCatchAll verifies the critical `.:5353` catch-all
// server block. The project REQUIRES this block to carry a `forward . 127.0.0.1:53`
// plugin; without it shielded/overlay clients (which REDIRECT :53 -> :5353) get
// SERVFAIL for external domains. We also assert metrics/health/ready/cache and
// the absence of plugins the generator does not emit (loop, dnssec).
func TestCoreDNSGenerateCorefileCatchAll(t *testing.T) {
	m := newTestCoreDNSManager()

	cfg := &CoreDNSConfig{
		ConfigVersion:   7,
		UpstreamServers: []string{"10.0.0.1"},
		CacheEnabled:    true,
		CacheTTLSeconds: 60,
		CoreDNSPort:     5353,
		PrometheusPort:  9153,
		HealthPort:      8080,
		BindMode:        "localhost",
	}

	out, err := m.GenerateCorefile(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	mustContain := []string{
		// Catch-all server block opens on the configured port.
		".:5353 {",
		// localhost bind mode -> bind 127.0.0.1
		"bind 127.0.0.1",
		// CRITICAL: catch-all MUST forward to dnsmasq or external domains SERVFAIL.
		"forward . 127.0.0.1:53 {",
		"prefer_udp",
		"cache 60",
		// prometheus/health/ready bound to the resolved internal IP (here 127.0.0.1
		// because the only bind addr is localhost).
		"prometheus 127.0.0.1:9153",
		// :8180/:8181, not :8080/:8081 -- :8080 belongs to CrowdSec's local API.
		"health 127.0.0.1:8180",
		"ready 127.0.0.1:8181",
		"reload 10s",
		// config version is rendered in the header comment.
		"# Config Version: 7",
	}
	for _, want := range mustContain {
		if !strings.Contains(out, want) {
			t.Errorf("catch-all Corefile missing %q\n---\n%s", want, out)
		}
	}

	// The forward plugin in the catch-all block must be wired to dnsmasq.
	// Assert ordering: the .:5353 block appears and contains the forward.
	catchAllIdx := strings.Index(out, ".:5353 {")
	fwdIdx := strings.Index(out, "forward . 127.0.0.1:53 {")
	if catchAllIdx < 0 || fwdIdx < 0 || fwdIdx < catchAllIdx {
		t.Errorf("catch-all forward plugin not located inside the .:5353 block (catchAll=%d fwd=%d)", catchAllIdx, fwdIdx)
	}

	// Plugins the generator deliberately does NOT emit. The loop plugin causes
	// false positives forwarding to dnsmasq; dnssec caused 2-4s timeouts and is
	// disabled in the DB. Neither should appear as a CoreDNS directive.
	for _, forbidden := range []string{"\n    loop\n", "\n    dnssec\n", "    loop\n", "    dnssec\n"} {
		if strings.Contains(out, forbidden) {
			t.Errorf("Corefile unexpectedly contains disabled plugin directive %q\n---\n%s", forbidden, out)
		}
	}
}

// TestCoreDNSGenerateCorefileDefaultPorts verifies that zero-valued ports fall
// back to the documented defaults (53 / 9153 / 8080) and that "all"/"veth" bind
// modes emit no bind directive (CoreDNS then binds to all interfaces).
func TestCoreDNSGenerateCorefileDefaultPorts(t *testing.T) {
	m := newTestCoreDNSManager()

	for _, bindMode := range []string{"all", "veth", "unknown-mode"} {
		cfg := &CoreDNSConfig{
			UpstreamServers: []string{"1.1.1.1"},
			BindMode:        bindMode,
		}
		out, err := m.GenerateCorefile(cfg)
		if err != nil {
			t.Fatalf("bindMode %s: unexpected error: %v", bindMode, err)
		}

		// :5353, NOT :53 -- dnsmasq owns :53 and CoreDNS forwards to it. The old
		// default of :53 made CoreDNS race dnsmasq for the port on every boot.
		if !strings.Contains(out, ".:5353 {") {
			t.Errorf("bindMode %s: expected default port 5353 block, got:\n%s", bindMode, out)
		}
		if strings.Contains(out, ".:53 {") {
			t.Errorf("bindMode %s: CoreDNS must never listen on :53 (dnsmasq owns it), got:\n%s", bindMode, out)
		}
		// No bind address -> metrics fall back to 127.0.0.1, no `bind` directive.
		if strings.Contains(out, "\n    bind ") {
			t.Errorf("bindMode %s: expected no bind directive for all/veth mode, got:\n%s", bindMode, out)
		}
		if !strings.Contains(out, "prometheus 127.0.0.1:9153") {
			t.Errorf("bindMode %s: expected default prometheus port 9153 bound to 127.0.0.1", bindMode)
		}
		// :8180/:8181, NOT :8080/:8081 -- :8080 is CrowdSec's local API.
		if !strings.Contains(out, "health 127.0.0.1:8180") {
			t.Errorf("bindMode %s: expected default health port 8180", bindMode)
		}
		if !strings.Contains(out, "ready 127.0.0.1:8181") {
			t.Errorf("bindMode %s: expected ready port health+1=8181", bindMode)
		}
	}
}

// TestCoreDNSRefusesReservedPorts pins the two guards that keep a CoreDNS agent
// from taking a port another service owns. Both were live incidents: a stored
// coredns_port=53 raced dnsmasq on boot (whoever lost was dead), and a stored
// health port of 8080 collided with CrowdSec's local API, leaving one of the two
// crash-looping indefinitely.
func TestCoreDNSRefusesReservedPorts(t *testing.T) {
	m := newTestCoreDNSManager()

	out, err := m.GenerateCorefile(&CoreDNSConfig{
		UpstreamServers: []string{"1.1.1.1"},
		BindMode:        "all",
		CoreDNSPort:     53,   // dnsmasq's port
		HealthPort:      8080, // CrowdSec's local API port
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if strings.Contains(out, ".:53 {") {
		t.Errorf("CoreDNS took :53 despite dnsmasq owning it:\n%s", out)
	}
	if !strings.Contains(out, ".:5353 {") {
		t.Errorf("expected the :53 request to be forced to :5353, got:\n%s", out)
	}
	if strings.Contains(out, ":8080") {
		t.Errorf("CoreDNS took :8080 despite CrowdSec's local API owning it:\n%s", out)
	}
	if !strings.Contains(out, "health 127.0.0.1:8180") {
		t.Errorf("expected the :8080 health request to be forced to :8180, got:\n%s", out)
	}
	if !strings.Contains(out, "ready 127.0.0.1:8181") {
		t.Errorf("expected ready to follow health+1 = 8181, got:\n%s", out)
	}
}

// TestCoreDNSGenerateCorefileLogging verifies the optional errors/log directives
// are only emitted when LoggingEnabled (and LogQueries) are set.
func TestCoreDNSGenerateCorefileLogging(t *testing.T) {
	m := newTestCoreDNSManager()

	// Logging disabled -> no errors/log directive in the catch-all block header.
	noLog, err := m.GenerateCorefile(&CoreDNSConfig{
		UpstreamServers: []string{"1.1.1.1"},
		BindMode:        "all",
		LoggingEnabled:  false,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(noLog, "\n    errors\n") {
		t.Errorf("expected no 'errors' directive in catch-all when logging disabled:\n%s", noLog)
	}

	// Logging + query logging enabled -> errors + log block with class denial error.
	withLog, err := m.GenerateCorefile(&CoreDNSConfig{
		UpstreamServers: []string{"1.1.1.1"},
		BindMode:        "all",
		LoggingEnabled:  true,
		LogQueries:      true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, want := range []string{"    errors\n", "    log . {\n", "        class denial error\n"} {
		if !strings.Contains(withLog, want) {
			t.Errorf("expected logging directive %q when LogQueries enabled:\n%s", want, withLog)
		}
	}
}

// TestCoreDNSGenerateCorefileDoT verifies the DNS-over-TLS server block. iOS
// forces all DNS through this DoT listener, so it must (a) appear only when DoT
// is enabled AND both cert+key are present, (b) listen on tls://.:853, (c)
// forward to dnsmasq on 127.0.0.1:53, and (d) include the optional CA file when
// provided.
func TestCoreDNSGenerateCorefileDoT(t *testing.T) {
	m := newTestCoreDNSManager()

	// DoT enabled but missing cert/key -> no DoT block.
	noDoT, err := m.GenerateCorefile(&CoreDNSConfig{
		UpstreamServers: []string{"1.1.1.1"},
		BindMode:        "all",
		DoTEnabled:      true, // but cert/key empty
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(noDoT, "tls://.:853") {
		t.Errorf("DoT block emitted without cert/key files:\n%s", noDoT)
	}

	// Fully configured DoT with CA file.
	withDoT, err := m.GenerateCorefile(&CoreDNSConfig{
		UpstreamServers: []string{"1.1.1.1"},
		CacheEnabled:    true,
		BindMode:        "localhost",
		DoTEnabled:      true,
		DoTCertFile:     "/etc/coredns/tls/cert.pem",
		DoTKeyFile:      "/etc/coredns/tls/privkey.pem",
		DoTCAFile:       "/etc/coredns/tls/chain.pem",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	dotChecks := []string{
		"tls://.:853 {",
		"tls /etc/coredns/tls/cert.pem /etc/coredns/tls/privkey.pem /etc/coredns/tls/chain.pem",
		"forward . 127.0.0.1:53 {",
		"prefer_udp",
		"cache 60",
	}
	for _, want := range dotChecks {
		if !strings.Contains(withDoT, want) {
			t.Errorf("DoT Corefile missing %q\n---\n%s", want, withDoT)
		}
	}

	// Without CA file, the tls line has only cert + key (no trailing CA path).
	noCA, err := m.GenerateCorefile(&CoreDNSConfig{
		UpstreamServers: []string{"1.1.1.1"},
		BindMode:        "all",
		DoTEnabled:      true,
		DoTCertFile:     "/c/cert.pem",
		DoTKeyFile:      "/c/key.pem",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(noCA, "tls /c/cert.pem /c/key.pem\n") {
		t.Errorf("expected tls line with cert+key only (no CA) :\n%s", noCA)
	}
}

// TestCoreDNSGenerateZoneBlock verifies custom zone blocks use the hosts plugin
// for A/AAAA records (with fallthrough) and template IN CNAME for CNAME records.
func TestCoreDNSGenerateZoneBlock(t *testing.T) {
	m := newTestCoreDNSManager()

	zone := CoreDNSZone{
		Zone: "example.internal",
		Records: []CoreDNSRecord{
			{Name: "@", Type: "A", Value: "10.0.0.5"},
			{Name: "host1", Type: "A", Value: "10.0.0.6"},
			{Name: "v6host", Type: "AAAA", Value: "fd00::1"},
			{Name: "alias", Type: "CNAME", Value: "host1.example.internal"},
		},
	}

	out := m.generateZoneBlock(zone, 5353, "127.0.0.1")

	checks := []string{
		"example.internal:5353 {",
		"bind 127.0.0.1",
		"hosts {",
		// @ record maps to the bare zone name.
		"10.0.0.5 example.internal",
		// named record appends zone.
		"10.0.0.6 host1.example.internal",
		// AAAA handled the same way as A.
		"fd00::1 v6host.example.internal",
		"fallthrough",
		// CNAME via template plugin.
		"template IN CNAME {",
		"match ^alias\\.example.internal$",
		"answer \"{{ .Name }} 60 IN CNAME host1.example.internal\"",
	}
	for _, want := range checks {
		if !strings.Contains(out, want) {
			t.Errorf("zone block missing %q\n---\n%s", want, out)
		}
	}

	// A zone with no CNAME records must NOT emit the template plugin.
	noCNAME := m.generateZoneBlock(CoreDNSZone{
		Zone:    "plain.internal",
		Records: []CoreDNSRecord{{Name: "@", Type: "A", Value: "10.1.1.1"}},
	}, 53, "")
	if strings.Contains(noCNAME, "template IN CNAME") {
		t.Errorf("did not expect CNAME template for A-only zone:\n%s", noCNAME)
	}
	// With empty bindAddr no bind directive should be emitted.
	if strings.Contains(noCNAME, "bind ") {
		t.Errorf("did not expect bind directive with empty bindAddr:\n%s", noCNAME)
	}
}

// TestCoreDNSServiceDiscoveryZoneBlock verifies the service-discovery zone uses
// the file plugin pointing at <dataDir>/<zone>.zone and is more specific than
// the catch-all (a named zone block, not `.`).
func TestCoreDNSServiceDiscoveryZoneBlock(t *testing.T) {
	m := newTestCoreDNSManager()

	out := m.generateServiceDiscoveryZoneBlockForSuffix("privycs.vpn.", 5353, "127.0.0.1")

	checks := []string{
		"# Service discovery zone for privycs.vpn",
		// trailing dot trimmed -> zone name is privycs.vpn
		"privycs.vpn:5353 {",
		"bind 127.0.0.1",
		// file plugin points at <dataDir>/<zone>.zone
		"file " + m.dataDir + "/privycs.vpn.zone",
		"reload 5s",
	}
	for _, want := range checks {
		if !strings.Contains(out, want) {
			t.Errorf("service discovery zone missing %q\n---\n%s", want, out)
		}
	}
	// Must be a named zone (more specific than the `.` catch-all).
	if strings.HasPrefix(strings.TrimSpace(out), ".:") {
		t.Errorf("service discovery zone should be named, not a catch-all:\n%s", out)
	}

	// backward-compat wrapper delegates to the suffix variant.
	wrap := m.generateServiceDiscoveryZoneBlock(&CoreDNSConfig{GlobalDomainSuffix: "corp.lan"}, 53, "")
	if !strings.Contains(wrap, "corp.lan:53 {") || !strings.Contains(wrap, "file "+m.dataDir+"/corp.lan.zone") {
		t.Errorf("backward-compat zone wrapper output unexpected:\n%s", wrap)
	}
}

// TestCoreDNSGenerateCorefileZoneSpecificity asserts the full Corefile contains
// the catch-all `.` block AND the more-specific named zone blocks (custom +
// service-discovery). CoreDNS matches the most specific zone first, so internal
// domains resolve via the file/hosts plugin while everything else falls to the
// catch-all forward.
func TestCoreDNSGenerateCorefileZoneSpecificity(t *testing.T) {
	m := newTestCoreDNSManager()

	cfg := &CoreDNSConfig{
		UpstreamServers: []string{"1.1.1.1"},
		CoreDNSPort:     5353,
		BindMode:        "all",
		CustomZones: []CoreDNSZone{
			{Zone: "custom.internal", Records: []CoreDNSRecord{{Name: "@", Type: "A", Value: "10.0.0.9"}}},
		},
		GlobalDomainSuffixes: []string{"svc.privycs.internal"},
	}

	out, err := m.GenerateCorefile(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(out, ".:5353 {") {
		t.Errorf("missing catch-all block:\n%s", out)
	}
	if !strings.Contains(out, "custom.internal:5353 {") {
		t.Errorf("missing custom zone block:\n%s", out)
	}
	if !strings.Contains(out, "svc.privycs.internal:5353 {") {
		t.Errorf("missing service-discovery zone block:\n%s", out)
	}
	if !strings.Contains(out, "file "+m.dataDir+"/svc.privycs.internal.zone") {
		t.Errorf("service-discovery zone should use the file plugin:\n%s", out)
	}

	// GlobalDomainSuffix (singular) is used when the plural list is empty.
	single, err := m.GenerateCorefile(&CoreDNSConfig{
		UpstreamServers:    []string{"1.1.1.1"},
		BindMode:           "all",
		GlobalDomainSuffix: "single.internal",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Zone blocks inherit the server port, which now defaults to 5353 (not 53).
	if !strings.Contains(single, "single.internal:5353 {") {
		t.Errorf("expected singular GlobalDomainSuffix zone block:\n%s", single)
	}
}

// TestCoreDNSPureHelpers covers the small pure helpers: getBindAddress (non-exec
// branches), getFirstInternalIP, and isPrivateIP.
func TestCoreDNSPureHelpers(t *testing.T) {
	m := newTestCoreDNSManager()

	// getBindAddress — only test branches that do not call execCommand.
	bindCases := map[string]string{
		"localhost":  "127.0.0.1",
		"veth":       "",
		"all":        "",
		"weird-mode": "",
	}
	for mode, want := range bindCases {
		if got := m.getBindAddress(mode); got != want {
			t.Errorf("getBindAddress(%q) = %q, want %q", mode, got, want)
		}
	}

	// getFirstInternalIP picks the first RFC1918 address, skipping loopback.
	ipCases := []struct {
		in   string
		want string
	}{
		{"127.0.0.1 10.100.10.150", "10.100.10.150"},
		{"127.0.0.1 192.168.1.5", "192.168.1.5"},
		{"127.0.0.1 172.16.0.9", "172.16.0.9"},
		{"127.0.0.1", "127.0.0.1"}, // nothing private -> fallback
		{"8.8.8.8", "127.0.0.1"},   // public only -> fallback
		{"", "127.0.0.1"},          // empty -> fallback
	}
	for _, tc := range ipCases {
		if got := m.getFirstInternalIP(tc.in); got != tc.want {
			t.Errorf("getFirstInternalIP(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	// isPrivateIP RFC1918 classification.
	privTrue := []string{"10.0.0.1", "10.255.255.255", "172.16.0.1", "172.31.255.255", "192.168.0.1"}
	for _, ip := range privTrue {
		if !isPrivateIP(ip) {
			t.Errorf("isPrivateIP(%q) = false, want true", ip)
		}
	}
	privFalse := []string{"8.8.8.8", "172.15.0.1", "172.32.0.1", "192.169.0.1", "1.2.3", "notanip", "256.0.0.1"}
	for _, ip := range privFalse {
		if isPrivateIP(ip) {
			t.Errorf("isPrivateIP(%q) = true, want false", ip)
		}
	}
}

// TestCorefileCacheDirective pins the cache settings of the site DNS page:
// off = no cache plugin, on = configured TTL and capacity (was always
// "cache 60" before v0.9.6.1).
func TestCorefileCacheDirective(t *testing.T) {
	cases := []struct {
		cfg  CoreDNSConfig
		want string
	}{
		{CoreDNSConfig{CacheEnabled: false, CacheTTLSeconds: 300}, ""},
		{CoreDNSConfig{CacheEnabled: true}, "    cache 60\n"},
		{CoreDNSConfig{CacheEnabled: true, CacheTTLSeconds: 600}, "    cache 600\n"},
		{CoreDNSConfig{CacheEnabled: true, CacheTTLSeconds: 300, CacheMaxSize: 5000},
			"    cache 300 {\n        success 5000\n        denial 5000\n    }\n"},
	}
	for _, c := range cases {
		if got := corefileCacheDirective(&c.cfg); got != c.want {
			t.Errorf("%+v: got %q want %q", c.cfg, got, c.want)
		}
	}
	m := newTestCoreDNSManager()
	out, err := m.GenerateCorefile(&CoreDNSConfig{BindMode: "localhost"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "cache") {
		t.Errorf("cache off must not render a cache plugin:\n%s", out)
	}
}

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// uc6coredns_ultracov_test.go — coverage for coredns_corefile_generator.go.
//
// Process-global var swaps (execCommand, readFileWithSudo, writeFileWithSudo,
// privycsConfigDir) are used in a few tests. These MUST NOT run in parallel and
// MUST be restored via t.Cleanup. No t.Parallel() anywhere in this file.

// Uc6CorednsMgr builds a CoreDNSManager rooted in a temp directory so that the
// real os.* file operations succeed without sudo. binaryPath is deliberately a
// non-existent file so IsInstalled()==false (validateCorefile becomes a no-op).
func Uc6CorednsMgr(t *testing.T) *CoreDNSManager {
	t.Helper()
	root := t.TempDir()
	return &CoreDNSManager{
		configPath: filepath.Join(root, "coredns", "Corefile"),
		binaryPath: filepath.Join(root, "bin", "coredns-does-not-exist"),
		dataDir:    filepath.Join(root, "data"),
		logPath:    filepath.Join(root, "log", "coredns.log"),
	}
}

func Uc6CorednsFullConfig() *CoreDNSConfig {
	return &CoreDNSConfig{
		ConfigID:        7,
		ConfigVersion:   42,
		UpstreamServers: []string{"1.1.1.1", "8.8.8.8"},
		CacheEnabled:    true,
		CacheTTLSeconds: 60,
		LoggingEnabled:  true,
		LogQueries:      true,
		CoreDNSPort:     53,
		PrometheusPort:  9153,
		HealthPort:      8080,
		BindMode:        "localhost",
		DoTEnabled:      true,
		DoTCertFile:     "/etc/coredns/tls/cert.pem",
		DoTKeyFile:      "/etc/coredns/tls/privkey.pem",
		DoTCAFile:       "/etc/coredns/tls/chain.pem",
		CustomZones: []CoreDNSZone{
			{
				Zone: "example.internal.",
				Records: []CoreDNSRecord{
					{Name: "@", Type: "A", Value: "10.0.0.1"},
					{Name: "host1", Type: "A", Value: "10.0.0.2"},
					{Name: "v6", Type: "AAAA", Value: "fd00::1"},
					{Name: "alias", Type: "CNAME", Value: "host1.example.internal"},
					{Name: "ignored", Type: "TXT", Value: "nope"},
				},
			},
		},
		GlobalDomainSuffixes: []string{"privycs.internal", "corp.internal."},
	}
}

func Uc6CorednsGenerateCorefileFull(t *testing.T) {
	m := Uc6CorednsMgr(t)
	out, err := m.GenerateCorefile(Uc6CorednsFullConfig())
	if err != nil {
		t.Fatalf("GenerateCorefile err: %v", err)
	}
	wantSubstrings := []string{
		"# Config Version: 42",
		".:5353 {",
		"bind 127.0.0.1",
		"prometheus 127.0.0.1:9153",
		"health 127.0.0.1:8180",
		"ready 127.0.0.1:8181",
		"forward . 127.0.0.1:53",
		"prefer_udp",
		"cache 60",
		"errors",             // logging enabled
		"class denial error", // log queries enabled
		"reload 10s",
		"tls://.:853 {", // DoT block
		"tls /etc/coredns/tls/cert.pem /etc/coredns/tls/privkey.pem /etc/coredns/tls/chain.pem",
		"example.internal.:5353 {",                    // custom zone
		"10.0.0.1 example.internal",                   // @ record
		"10.0.0.2 host1.example.internal",             // named A record
		"fd00::1 v6.example.internal",                 // AAAA record
		"template IN CNAME {",                         // CNAME template
		"Service discovery zone for privycs.internal", // suffix 1
		"Service discovery zone for corp.internal",    // suffix 2 (trailing dot trimmed)
	}
	for _, s := range wantSubstrings {
		if !strings.Contains(out, s) {
			t.Errorf("Corefile missing substring %q\n---\n%s", s, out)
		}
	}
	if strings.Contains(out, "TXT") {
		t.Errorf("TXT record should not appear in hosts block")
	}
}

func Uc6CorednsGenerateCorefileMinimal(t *testing.T) {
	m := Uc6CorednsMgr(t)
	// Zero ports -> defaults 53/9153/8080; no DoT; no logging; no zones.
	cfg := &CoreDNSConfig{
		UpstreamServers: []string{"9.9.9.9"},
		BindMode:        "all",
	}
	out, err := m.GenerateCorefile(cfg)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if !strings.Contains(out, ".:5353 {") {
		t.Errorf("expected default port 53")
	}
	if strings.Contains(out, "bind ") {
		t.Errorf("bindMode all should not emit bind directive, got:\n%s", out)
	}
	if strings.Contains(out, "tls://.:853") {
		t.Errorf("DoT should be disabled")
	}
	if strings.Contains(out, "class denial error") {
		t.Errorf("logging disabled but log block present")
	}
}

func Uc6CorednsGenerateCorefileDoTDisabledWhenMissingCert(t *testing.T) {
	m := Uc6CorednsMgr(t)
	cfg := &CoreDNSConfig{
		UpstreamServers: []string{"1.1.1.1"},
		DoTEnabled:      true,
		DoTCertFile:     "", // missing -> DoT block skipped
		DoTKeyFile:      "/x/key.pem",
	}
	out, _ := m.GenerateCorefile(cfg)
	if strings.Contains(out, "tls://.:853") {
		t.Errorf("DoT block must be skipped when cert file empty")
	}
}

func Uc6CorednsGenerateCorefileBackCompatSuffix(t *testing.T) {
	m := Uc6CorednsMgr(t)
	cfg := &CoreDNSConfig{
		UpstreamServers:    []string{"1.1.1.1"},
		GlobalDomainSuffix: "legacy.internal", // no Suffixes list -> uses singular
	}
	out, _ := m.GenerateCorefile(cfg)
	if !strings.Contains(out, "Service discovery zone for legacy.internal") {
		t.Errorf("backward-compat single suffix zone missing:\n%s", out)
	}
}

func Uc6CorednsGenerateCorefileErrors(t *testing.T) {
	m := Uc6CorednsMgr(t)
	if _, err := m.GenerateCorefile(nil); err == nil {
		t.Errorf("expected error for nil config")
	}
	// An empty upstream list is valid since v0.9.6.1 (dnsmasq then uses the
	// discovered resolvers); the Corefile does not depend on it.
	if _, err := m.GenerateCorefile(&CoreDNSConfig{}); err != nil {
		t.Errorf("empty upstream servers must not fail: %v", err)
	}
}

func Uc6CorednsZoneBlocks(t *testing.T) {
	m := Uc6CorednsMgr(t)
	m.dataDir = "/var/lib/coredns"

	// generateServiceDiscoveryZoneBlockForSuffix with bind address.
	z := m.generateServiceDiscoveryZoneBlockForSuffix("svc.internal.", 5353, "10.1.1.1")
	for _, s := range []string{"svc.internal:5353 {", "bind 10.1.1.1", "/var/lib/coredns/svc.internal.zone", "reload 5s"} {
		if !strings.Contains(z, s) {
			t.Errorf("zone block missing %q:\n%s", s, z)
		}
	}

	// Backward-compat wrapper. This is the pure renderer: it emits whatever port
	// it is handed. The dnsmasq/:53 guard deliberately lives one level up, in
	// GenerateCorefile, where the config is interpreted -- so passing 53 here must
	// still render 53.
	z2 := m.generateServiceDiscoveryZoneBlock(&CoreDNSConfig{GlobalDomainSuffix: "wrap.internal"}, 53, "")
	if !strings.Contains(z2, "wrap.internal:53 {") || strings.Contains(z2, "bind ") {
		t.Errorf("wrapper zone block unexpected:\n%s", z2)
	}
}

func Uc6CorednsGenerateZoneBlockCNAMEOnly(t *testing.T) {
	m := Uc6CorednsMgr(t)
	zone := CoreDNSZone{
		Zone: "cname.internal.",
		Records: []CoreDNSRecord{
			{Name: "www", Type: "CNAME", Value: "target.internal"},
		},
	}
	out := m.generateZoneBlock(zone, 53, "")
	if !strings.Contains(out, "template IN CNAME {") {
		t.Errorf("expected CNAME template:\n%s", out)
	}
	if !strings.Contains(out, "match ^www\\.cname.internal.$") {
		t.Errorf("expected CNAME match rule:\n%s", out)
	}
}

func Uc6CorednsGetFirstInternalIP(t *testing.T) {
	m := Uc6CorednsMgr(t)
	cases := map[string]string{
		"":                    "127.0.0.1",
		"127.0.0.1":           "127.0.0.1",
		"127.0.0.1 10.5.5.5":  "10.5.5.5",
		"8.8.8.8":             "127.0.0.1",
		"172.16.0.1":          "172.16.0.1",
		"192.168.1.1":         "192.168.1.1",
		"1.2.3.4 192.168.9.9": "192.168.9.9",
	}
	for in, want := range cases {
		if got := m.getFirstInternalIP(in); got != want {
			t.Errorf("getFirstInternalIP(%q)=%q want %q", in, got, want)
		}
	}
}

func Uc6CorednsGetBindAddress(t *testing.T) {
	m := Uc6CorednsMgr(t)
	if got := m.getBindAddress("localhost"); got != "127.0.0.1" {
		t.Errorf("localhost bind got %q", got)
	}
	for _, mode := range []string{"veth", "all", "unknown-mode", ""} {
		if got := m.getBindAddress(mode); got != "" {
			t.Errorf("mode %q expected empty bind, got %q", mode, got)
		}
	}
}

func Uc6CorednsGetInternalIPs(t *testing.T) {
	m := Uc6CorednsMgr(t)

	origExec := execCommand
	t.Cleanup(func() { execCommand = origExec })

	ipOutput := strings.Join([]string{
		"1: lo: <LOOPBACK>",
		"    inet 127.0.0.1/8 scope host lo",
		"2: eth0:",
		"    inet 10.100.10.150/24 scope global eth0",
		"    inet 10.100.10.150/24 scope global secondary eth0", // duplicate -> deduped
		"    inet 8.8.8.8/32 scope global public",               // public -> skipped
		"    inet 192.168.5.5/24 scope global eth1",
		"garbage line",
		"    inet", // short line -> skipped
	}, "\n")

	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("printf", "%s", ipOutput)
	}
	got := m.getInternalIPs()
	fields := strings.Fields(got)
	if len(fields) != 3 {
		t.Fatalf("expected 3 unique IPs (127.0.0.1, 10.100.10.150, 192.168.5.5), got %v", fields)
	}
	if fields[0] != "127.0.0.1" {
		t.Errorf("loopback must be first, got %q", got)
	}
	if strings.Contains(got, "8.8.8.8") {
		t.Errorf("public IP should be excluded: %q", got)
	}

	// getBindAddress("internal") routes through getInternalIPs.
	if bind := m.getBindAddress("internal"); !strings.Contains(bind, "10.100.10.150") {
		t.Errorf("internal bind mode should include private IP, got %q", bind)
	}

	// Error branch: command fails -> falls back to localhost.
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	}
	if got := m.getInternalIPs(); got != "127.0.0.1" {
		t.Errorf("error path should fall back to 127.0.0.1, got %q", got)
	}
}

func Uc6CorednsIsPrivateIP(t *testing.T) {
	trueCases := []string{"10.0.0.1", "10.255.255.255", "172.16.0.1", "172.31.255.255", "192.168.0.1"}
	for _, ip := range trueCases {
		if !isPrivateIP(ip) {
			t.Errorf("isPrivateIP(%q) expected true", ip)
		}
	}
	falseCases := []string{"8.8.8.8", "172.15.0.1", "172.32.0.1", "192.169.0.1", "1.2.3", "300.1.1.1", "a.b.c.d", ""}
	for _, ip := range falseCases {
		if isPrivateIP(ip) {
			t.Errorf("isPrivateIP(%q) expected false", ip)
		}
	}
}

func Uc6CorednsWriteCorefile(t *testing.T) {
	m := Uc6CorednsMgr(t)
	cfg := &CoreDNSConfig{
		UpstreamServers: []string{"1.1.1.1"},
		ConfigVersion:   3,
		BindMode:        "localhost",
	}
	if err := m.WriteCorefile(cfg); err != nil {
		t.Fatalf("WriteCorefile err: %v", err)
	}
	data, err := os.ReadFile(m.configPath)
	if err != nil {
		t.Fatalf("Corefile not written: %v", err)
	}
	if !strings.Contains(string(data), "Config Version: 3") {
		t.Errorf("Corefile content unexpected:\n%s", data)
	}
	// GetCurrentConfig should now return the stored config.
	if cur := m.GetCurrentConfig(); cur == nil || cur.ConfigVersion != 3 {
		t.Errorf("GetCurrentConfig not stored: %+v", cur)
	}
}

func Uc6CorednsWriteCorefileGenError(t *testing.T) {
	m := Uc6CorednsMgr(t)
	// nil config -> GenerateCorefile fails -> WriteCorefile returns error.
	if err := m.WriteCorefile(nil); err == nil {
		t.Errorf("expected error for a nil config")
	}
}

func Uc6CorednsWriteServiceDiscoveryZoneFile(t *testing.T) {
	m := Uc6CorednsMgr(t)
	globals := []GlobalInternalDNSRecord{
		{Hostname: "app", IP: "10.0.0.5", Type: "A", Domain: "privycs.internal"},
		{Hostname: "v6host", IP: "fd00::9", Type: "AAAA", Domain: ""},                // no domain -> all zones
		{Hostname: "other", IP: "10.0.0.6", Type: "A", Domain: "different.internal"}, // filtered out
		{Hostname: "", IP: "10.0.0.7"},                                               // skipped (no hostname)
		{Hostname: "noip", IP: ""},                                                   // skipped (no ip)
		{Hostname: "notype", IP: "10.0.0.8", Domain: "privycs.internal"},             // default type A
	}
	services := []ServiceDNSZoneEntry{
		{Hostname: "svc1", IP: "10.0.1.1"},
		{Hostname: "", IP: "10.0.1.2"}, // skipped
	}
	if err := m.WriteServiceDiscoveryZoneFile("privycs.internal.", globals, services); err != nil {
		t.Fatalf("WriteServiceDiscoveryZoneFile err: %v", err)
	}
	zonePath := filepath.Join(m.dataDir, "privycs.internal.zone")
	data, err := os.ReadFile(zonePath)
	if err != nil {
		t.Fatalf("zone file not written: %v", err)
	}
	content := string(data)
	for _, s := range []string{
		"$ORIGIN privycs.internal.",
		"IN SOA ns.privycs.internal.",
		"app", "10.0.0.5",
		"v6host", "AAAA", "fd00::9",
		"notype", "10.0.0.8",
		"svc1", "10.0.1.1",
	} {
		if !strings.Contains(content, s) {
			t.Errorf("zone file missing %q:\n%s", s, content)
		}
	}
	if strings.Contains(content, "different.internal") || strings.Contains(content, "10.0.0.6") {
		t.Errorf("record from different domain must be filtered out:\n%s", content)
	}
}

func Uc6CorednsAutoDetectDoTAlreadyConfigured(t *testing.T) {
	m := Uc6CorednsMgr(t)
	cfg := &CoreDNSConfig{DoTCertFile: "/a.pem", DoTKeyFile: "/b.pem"}
	m.autoDetectDoTCerts(cfg) // early return, no change
	if cfg.DoTEnabled {
		t.Errorf("should not enable DoT when already configured")
	}
}

func Uc6CorednsAutoDetectDoTNoSourceCerts(t *testing.T) {
	m := Uc6CorednsMgr(t)
	origDir := privycsConfigDir
	t.Cleanup(func() { privycsConfigDir = origDir })
	privycsConfigDir = t.TempDir() // signing-cert subdir absent -> src cert stat fails

	cfg := &CoreDNSConfig{}
	m.autoDetectDoTCerts(cfg)
	if cfg.DoTEnabled {
		t.Errorf("should not enable DoT when source certs absent")
	}
}

func Uc6CorednsAutoDetectDoTCopiesCerts(t *testing.T) {
	m := Uc6CorednsMgr(t)

	origDir := privycsConfigDir
	origExec := execCommand
	origRead := readFileWithSudo
	origWrite := writeFileWithSudo
	t.Cleanup(func() {
		privycsConfigDir = origDir
		execCommand = origExec
		readFileWithSudo = origRead
		writeFileWithSudo = origWrite
	})

	root := t.TempDir()
	privycsConfigDir = root
	srcDir := filepath.Join(root, "signing-cert")
	if err := os.MkdirAll(srcDir, 0755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"cert.pem", "privkey.pem", "chain.pem"} {
		if err := os.WriteFile(filepath.Join(srcDir, f), []byte("x"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	// Swap privileged primitives to harmless no-ops; the destination path
	// (/etc/coredns/tls) is a real system path we must not touch. Because the
	// mocks create nothing, autoDetectDoTCerts ends at the "not available after
	// copy" guard — exercising copyDoTCerts fully without side effects.
	execCommand = func(name string, args ...string) *exec.Cmd { return exec.Command("true") }
	readFileWithSudo = func(path string) ([]byte, error) { return []byte("data"), nil }
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error { return nil }

	// Exercise copyDoTCerts + autoDetectDoTCerts fully via mocks. The outcome
	// (DoTEnabled) depends on whether the real /etc/coredns/tls dest path already
	// holds certs on this host, so we don't assert on it — this test is purely
	// for branch coverage of the copy path without real side effects.
	cfg := &CoreDNSConfig{}
	m.autoDetectDoTCerts(cfg)
	if cfg.DoTEnabled {
		// If it did enable, the derived paths must be the dest cert/key.
		if cfg.DoTCertFile == "" || cfg.DoTKeyFile == "" {
			t.Errorf("DoT enabled but cert/key paths empty: %+v", cfg)
		}
	}
}

// Uc6CorednsCopyDoTCertsDirect drives copyDoTCerts directly against temp
// directories, using mocked exec + file primitives so no real system paths are
// touched. Covers both the chain-present and chain-absent branches.
func Uc6CorednsCopyDoTCertsDirect(t *testing.T) {
	m := Uc6CorednsMgr(t)

	origExec := execCommand
	origRead := readFileWithSudo
	origWrite := writeFileWithSudo
	t.Cleanup(func() {
		execCommand = origExec
		readFileWithSudo = origRead
		writeFileWithSudo = origWrite
	})
	execCommand = func(name string, args ...string) *exec.Cmd { return exec.Command("true") }
	readFileWithSudo = func(path string) ([]byte, error) { return []byte("pem"), nil }
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error { return nil }

	// Case 1: chain.pem present -> fullchain concat path.
	root := t.TempDir()
	srcDir := filepath.Join(root, "src1")
	dstDir := filepath.Join(root, "dst1")
	if err := os.MkdirAll(srcDir, 0755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"cert.pem", "privkey.pem", "chain.pem"} {
		if err := os.WriteFile(filepath.Join(srcDir, f), []byte("x"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	m.copyDoTCerts(srcDir, dstDir) // should not panic

	// Case 2: no chain.pem -> cert-only copy branch.
	srcDir2 := filepath.Join(root, "src2")
	dstDir2 := filepath.Join(root, "dst2")
	if err := os.MkdirAll(srcDir2, 0755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"cert.pem", "privkey.pem"} {
		if err := os.WriteFile(filepath.Join(srcDir2, f), []byte("x"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	m.copyDoTCerts(srcDir2, dstDir2) // should not panic

	// Case 3: fullchain write fails -> fallback copy branch.
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error {
		return os.ErrPermission
	}
	m.copyDoTCerts(srcDir, filepath.Join(root, "dst3"))

	// Case 4: read fails -> fallback copy branch.
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error { return nil }
	readFileWithSudo = func(path string) ([]byte, error) { return nil, os.ErrNotExist }
	m.copyDoTCerts(srcDir, filepath.Join(root, "dst4"))
}

// TestUc6Coredns_All runs the subtests sequentially (no parallelism due to global swaps).
func TestUc6Coredns_All(t *testing.T) {
	t.Run("GenerateFull", Uc6CorednsGenerateCorefileFull)
	t.Run("GenerateMinimal", Uc6CorednsGenerateCorefileMinimal)
	t.Run("DoTMissingCert", Uc6CorednsGenerateCorefileDoTDisabledWhenMissingCert)
	t.Run("BackCompatSuffix", Uc6CorednsGenerateCorefileBackCompatSuffix)
	t.Run("GenerateErrors", Uc6CorednsGenerateCorefileErrors)
	t.Run("ZoneBlocks", Uc6CorednsZoneBlocks)
	t.Run("CNAMEOnly", Uc6CorednsGenerateZoneBlockCNAMEOnly)
	t.Run("FirstInternalIP", Uc6CorednsGetFirstInternalIP)
	t.Run("BindAddress", Uc6CorednsGetBindAddress)
	t.Run("InternalIPs", Uc6CorednsGetInternalIPs)
	t.Run("IsPrivateIP", Uc6CorednsIsPrivateIP)
	t.Run("WriteCorefile", Uc6CorednsWriteCorefile)
	t.Run("WriteCorefileGenError", Uc6CorednsWriteCorefileGenError)
	t.Run("WriteZoneFile", Uc6CorednsWriteServiceDiscoveryZoneFile)
	t.Run("DoTAlreadyConfigured", Uc6CorednsAutoDetectDoTAlreadyConfigured)
	t.Run("DoTNoSourceCerts", Uc6CorednsAutoDetectDoTNoSourceCerts)
	t.Run("DoTCopiesCerts", Uc6CorednsAutoDetectDoTCopiesCerts)
	t.Run("CopyDoTCertsDirect", Uc6CorednsCopyDoTCertsDirect)
}

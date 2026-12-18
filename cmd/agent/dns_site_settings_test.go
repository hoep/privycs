package main

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func resetDnsmasqSettings(t *testing.T) {
	t.Helper()
	t.Cleanup(func() {
		siteDNSSettingsMu.Lock()
		siteDNSSettings = nil
		siteDNSSettingsMu.Unlock()
	})
}

func TestDnsmasqBuiltWithDNSSEC(t *testing.T) {
	with := "Dnsmasq version 2.91\nCompile time options: IPv6 GNU-getopt DBus auth DNSSEC loop-detect inotify"
	without := "Dnsmasq version 2.85\nCompile time options: IPv6 GNU-getopt no-DNSSEC loop-detect"
	if !dnsmasqBuiltWithDNSSEC(with) || dnsmasqBuiltWithDNSSEC(without) {
		t.Errorf("DNSSEC detection wrong: with=%v without=%v", dnsmasqBuiltWithDNSSEC(with), dnsmasqBuiltWithDNSSEC(without))
	}
}

func TestDnsmasqSettingsFromConfig(t *testing.T) {
	ok := func() (string, error) { return "/usr/share/dnsmasq/trust-anchors.conf", nil }
	no := func() (string, error) { return "", errors.New("dnsmasq on this site was built without DNSSEC") }

	s, warn := dnsmasqSettingsFromConfig(&CoreDNSConfig{
		UpstreamServers: []string{"10.100.10.8", " 2001:db8::53 ", "not-an-ip"},
		CacheEnabled:    true, CacheTTLSeconds: 300, CacheMaxSize: 5000, DNSSECEnabled: true,
	}, ok)
	if warn != "" || !s.DNSSEC || s.TrustAnchors == "" || s.CacheSize != 5000 || s.CacheMaxTTL != 300 {
		t.Errorf("settings %+v warn %q", s, warn)
	}
	if strings.Join(s.Upstreams, ",") != "10.100.10.8,2001:db8::53" {
		t.Errorf("upstreams %v", s.Upstreams)
	}

	s, warn = dnsmasqSettingsFromConfig(&CoreDNSConfig{DNSSECEnabled: true}, no)
	if s.DNSSEC || !strings.Contains(warn, "without DNSSEC") || s.CacheSize != defaultDnsmasqCacheSize {
		t.Errorf("unsupported DNSSEC must be dropped with a warning: %+v %q", s, warn)
	}
}

// The base config carries only the DEFAULT upstreams. Domain routing (exit
// routing) lives in its own file with domain-scoped server=/.../ and ipset=
// lines, which take precedence in dnsmasq; the site settings must never write
// such lines.
func TestBuildDnsmasqBaseConfigWith(t *testing.T) {
	off := buildDnsmasqBaseConfigWith([]string{"10.100.10.8"}, dnsmasqSiteSettings{})
	if !strings.Contains(off, "cache-size=0\n") || strings.Contains(off, "dnssec") {
		t.Errorf("cache off:\n%s", off)
	}
	on := buildDnsmasqBaseConfigWith([]string{"10.100.10.8", "2001:db8::53"}, dnsmasqSiteSettings{
		CacheEnabled: true, CacheSize: 5000, CacheMaxTTL: 300, DNSSEC: true, TrustAnchors: "/usr/share/dnsmasq/trust-anchors.conf",
	})
	for _, want := range []string{"server=10.100.10.8\n", "server=2001:db8::53\n", "cache-size=5000\n", "max-cache-ttl=300\n",
		"dnssec\n", "conf-file=/usr/share/dnsmasq/trust-anchors.conf\n", "bind-dynamic\n", "no-resolv\n"} {
		if !strings.Contains(on, want) {
			t.Errorf("missing %q in:\n%s", want, on)
		}
	}
	for _, line := range strings.Split(on, "\n") {
		if strings.HasPrefix(line, "server=/") || strings.HasPrefix(line, "ipset=") || strings.HasPrefix(line, "nftset=") {
			t.Errorf("base config must not carry domain routing lines: %q", line)
		}
	}
	if !dnsmasqHasDefaultUpstream(on) {
		t.Error("base config must keep a default upstream")
	}
}

// Without synced settings the base config is byte-identical to the one before
// v0.9.6.1 (cache-size=1000, no DNSSEC).
func TestBuildDnsmasqBaseConfig_DefaultsUnchanged(t *testing.T) {
	resetDnsmasqSettings(t)
	out := buildDnsmasqBaseConfig([]string{"1.1.1.1"})
	if !strings.HasSuffix(out, "no-resolv\ncache-size=1000\n") {
		t.Errorf("default tail changed:\n%s", out)
	}
}

func TestResolveDnsmasqUpstreams_ConfiguredFirst(t *testing.T) {
	resetDnsmasqSettings(t)
	rememberDnsmasqSettings(dnsmasqSiteSettings{Upstreams: []string{"10.100.10.8", "10.100.11.8"}})
	w := &WebSocketAgent{}
	if got := strings.Join(w.resolveDnsmasqUpstreams(), ","); got != "10.100.10.8,10.100.11.8" {
		t.Errorf("configured upstreams must win, got %s", got)
	}
}

// In tests the host apply is off: nothing is read, written or restarted.
func TestApplyDnsmasqSiteSettings_OffInTests(t *testing.T) {
	resetDnsmasqSettings(t)
	if dnsSyncHostApplyEnabled {
		t.Fatal("dnsSyncHostApplyEnabled must be false in tests")
	}
	origW := writeFileWithSudo
	t.Cleanup(func() { writeFileWithSudo = origW })
	writeFileWithSudo = func(string, []byte, os.FileMode) error { t.Error("host write in test"); return nil }
	if err := (&WebSocketAgent{}).applyDnsmasqSiteSettings(dnsmasqSiteSettings{Upstreams: []string{"10.0.0.1"}}); err != nil {
		t.Fatal(err)
	}
}

// fakeDnsmasqHost enables the host apply with every host seam replaced.
func fakeDnsmasqHost(t *testing.T, existing string, testFails bool) (written *[]string, cmds *[]string) {
	t.Helper()
	resetDnsmasqSettings(t)
	origE, origW, origR, origP, origOn := execCommand, writeFileWithSudo, readFileWithSudo, dnsmasqPresent, dnsSyncHostApplyEnabled
	t.Cleanup(func() {
		execCommand, writeFileWithSudo, readFileWithSudo, dnsmasqPresent, dnsSyncHostApplyEnabled = origE, origW, origR, origP, origOn
	})
	w, c := []string{}, []string{}
	dnsSyncHostApplyEnabled = true
	dnsmasqPresent = func() bool { return true }
	readFileWithSudo = func(string) ([]byte, error) { return []byte(existing), nil }
	writeFileWithSudo = func(_ string, data []byte, _ os.FileMode) error { w = append(w, string(data)); return nil }
	execCommand = func(name string, args ...string) *exec.Cmd {
		c = append(c, name+" "+strings.Join(args, " "))
		if name == "dnsmasq" && testFails {
			return exec.Command("false")
		}
		return exec.Command("true")
	}
	return &w, &c
}

func TestApplyDnsmasqSiteSettings_WritesTestsAndRestarts(t *testing.T) {
	written, cmds := fakeDnsmasqHost(t, "old", false)
	s := dnsmasqSiteSettings{Upstreams: []string{"10.100.10.8"}, CacheEnabled: true, CacheSize: 1000}
	if err := (&WebSocketAgent{}).applyDnsmasqSiteSettings(s); err != nil {
		t.Fatal(err)
	}
	if len(*written) != 1 || !strings.Contains((*written)[0], "server=10.100.10.8\n") {
		t.Errorf("written %v", *written)
	}
	if strings.Join(*cmds, "|") != "dnsmasq --test --conf-file=/etc/dnsmasq.d/00-privycs-base.conf|systemctl restart dnsmasq" {
		t.Errorf("commands %v", *cmds)
	}
}

func TestApplyDnsmasqSiteSettings_NoChangeNoRestart(t *testing.T) {
	s := dnsmasqSiteSettings{Upstreams: []string{"10.100.10.8"}, CacheEnabled: true, CacheSize: 1000}
	written, cmds := fakeDnsmasqHost(t, buildDnsmasqBaseConfigWith([]string{"10.100.10.8"}, s), false)
	if err := (&WebSocketAgent{}).applyDnsmasqSiteSettings(s); err != nil {
		t.Fatal(err)
	}
	if len(*written) != 0 || len(*cmds) != 0 {
		t.Errorf("unchanged config must not be rewritten or restarted: %v %v", *written, *cmds)
	}
}

// A config dnsmasq rejects is never activated: the previous file is restored
// and dnsmasq is not restarted.
func TestApplyDnsmasqSiteSettings_RejectedConfigRestoresPrevious(t *testing.T) {
	written, cmds := fakeDnsmasqHost(t, "previous-config", true)
	err := (&WebSocketAgent{}).applyDnsmasqSiteSettings(dnsmasqSiteSettings{Upstreams: []string{"10.100.10.8"}})
	if err == nil || !strings.Contains(err.Error(), "previous config kept") {
		t.Fatalf("expected rejection, got %v", err)
	}
	if len(*written) != 2 || (*written)[1] != "previous-config" {
		t.Errorf("previous config not restored: %v", *written)
	}
	for _, c := range *cmds {
		if strings.HasPrefix(c, "systemctl") {
			t.Errorf("dnsmasq restarted after a rejected config: %v", *cmds)
		}
	}
}

func TestJoinWarnings(t *testing.T) {
	if got := joinWarnings("", "a", "", "b"); got != "a; b" {
		t.Errorf("got %q", got)
	}
}

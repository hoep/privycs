package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The agent re-checks gateway-supplied names before writing: an invalid
// suffix gets no zone file and no Corefile block, and records whose hostname
// or IP would inject zone text are skipped.
func TestZoneWritersRejectUnsafeNames(t *testing.T) {
	files := map[string]string{}
	origRead, origWrite := readFileWithSudo, writeFileWithSudo
	t.Cleanup(func() { readFileWithSudo, writeFileWithSudo = origRead, origWrite })
	readFileWithSudo = func(p string) ([]byte, error) {
		if c, ok := files[p]; ok {
			return []byte(c), nil
		}
		return nil, os.ErrNotExist
	}
	writeFileWithSudo = func(p string, data []byte, _ os.FileMode) error { files[p] = string(data); return nil }
	uc2DnsSyncStubExec(t, func(string, ...string) *exec.Cmd { return uc2DnsSyncCmdOK("") })

	m := newTestCoreDNSManager()
	m.dataDir = t.TempDir()

	if err := m.WriteServiceDiscoveryZoneFile("../../etc/cron.d/x", nil, nil); err == nil {
		t.Fatal("expected an error for a path-traversal suffix")
	}
	for p := range files {
		if strings.Contains(p, "cron.d") {
			t.Fatalf("zone file written outside the data dir: %s", p)
		}
	}
	if out := m.generateServiceDiscoveryZoneBlockForSuffix("vpn\n. {", 5353, ""); out != "" {
		t.Fatalf("expected no Corefile block for an invalid suffix, got:\n%s", out)
	}

	global := []GlobalInternalDNSRecord{
		{Hostname: "gw", IP: "192.0.2.1", Type: "A"},
		{Hostname: "evil\n@ IN NS attacker.", IP: "192.0.2.2", Type: "A"},
		{Hostname: "v6", IP: "192.0.2.3", Type: "AAAA"},
	}
	services := []ServiceDNSZoneEntry{{Hostname: "nas", IP: "192.0.2.20"}, {Hostname: "x", IP: "192.0.2.21\nwww IN A 6.6.6.6"}}
	if err := m.WriteServiceDiscoveryZoneFile("home.test", global, services); err != nil {
		t.Fatalf("zone write: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(m.dataDir, "home.test.zone"))
	if err != nil {
		t.Fatal(err)
	}
	zone := string(raw)
	for _, want := range []string{"gw ", "192.0.2.1", "nas ", "192.0.2.20"} {
		if !strings.Contains(zone, want) {
			t.Errorf("missing %q in zone:\n%s", want, zone)
		}
	}
	for _, bad := range []string{"attacker", "192.0.2.3", "6.6.6.6"} {
		if strings.Contains(zone, bad) {
			t.Errorf("unsafe record %q written:\n%s", bad, zone)
		}
	}
}

// writeDnsmasqCoreDNSForwarding drops invalid suffixes instead of writing them
// into a dnsmasq server= line.
func TestDnsmasqForwardingSkipsInvalidSuffix(t *testing.T) {
	files := map[string]string{}
	origRead, origWrite := readFileWithSudo, writeFileWithSudo
	t.Cleanup(func() { readFileWithSudo, writeFileWithSudo = origRead, origWrite })
	readFileWithSudo = func(p string) ([]byte, error) { return nil, os.ErrNotExist }
	writeFileWithSudo = func(p string, data []byte, _ os.FileMode) error { files[p] = string(data); return nil }
	uc2DnsSyncStubExec(t, func(string, ...string) *exec.Cmd { return uc2DnsSyncCmdOK("") })

	if err := writeDnsmasqCoreDNSForwarding([]string{"home.test", "x\naddress=/#/6.6.6.6"}, 5353); err != nil {
		t.Fatalf("write: %v", err)
	}
	conf := files["/etc/dnsmasq.d/02-coredns-forwarding.conf"]
	if !strings.Contains(conf, "server=/home.test/127.0.0.1#5353") {
		t.Errorf("valid suffix missing:\n%s", conf)
	}
	if strings.Contains(conf, "6.6.6.6") {
		t.Errorf("invalid suffix written:\n%s", conf)
	}
}

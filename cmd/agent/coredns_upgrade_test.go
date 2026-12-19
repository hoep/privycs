package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCoreDNSVersionAtLeast(t *testing.T) {
	cases := []struct {
		v, min string
		want   bool
	}{
		{"1.14.7", "1.14.7", true},
		{"1.14.7", "1.11.4", true},
		{"1.11.3", "1.11.4", false},
		{"1.11.1", "1.14.7", false},
		{"2.0.0", "1.99.99", true},
		{"", "1.11.4", false},
		{"1.x.0", "1.11.4", false},
	}
	for _, c := range cases {
		if got := coreDNSVersionAtLeast(c.v, c.min); got != c.want {
			t.Errorf("coreDNSVersionAtLeast(%q, %q) = %v, want %v", c.v, c.min, got, c.want)
		}
	}
}

func TestInstalledCoreDNSVersionParsesOutput(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(string, ...string) *exec.Cmd {
		return exec.Command("printf", "maxprocs: x\nCoreDNS-1.14.7\nlinux/amd64, go1.26.6\n")
	}
	if v := installedCoreDNSVersion("/x/coredns"); v != "1.14.7" {
		t.Fatalf("got %q", v)
	}
	execCommand = func(string, ...string) *exec.Cmd { return exec.Command("false") }
	if v := installedCoreDNSVersion("/x/coredns"); v != "" {
		t.Fatalf("failing binary: got %q", v)
	}
}

func TestVerifyFileSHA256(t *testing.T) {
	p := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(p, []byte("abc"), 0o600); err != nil {
		t.Fatal(err)
	}
	const abc = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	if err := verifyFileSHA256(p, abc); err != nil {
		t.Fatalf("matching digest: %v", err)
	}
	if err := verifyFileSHA256(p, strings.Repeat("0", 64)); err == nil {
		t.Fatal("expected mismatch")
	}
}

// Every architecture the installer supports has a pinned digest.
func TestCoreDNSDigestsPinnedForSupportedArchs(t *testing.T) {
	for _, a := range []string{"amd64", "arm64"} {
		if len(coreDNSTarballSHA256[a]) != 64 {
			t.Errorf("no sha256 pinned for %s", a)
		}
	}
}

// Under go test the upgrade never touches the host.
func TestEnsureCoreDNSUpToDateDisabledInTests(t *testing.T) {
	if coreDNSUpgradeEnabled {
		t.Fatal("coreDNSUpgradeEnabled must be false under go test")
	}
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		t.Errorf("unexpected command %s %v", name, args)
		return exec.Command("true")
	}
	if err := ensureCoreDNSUpToDate(); err != nil {
		t.Fatal(err)
	}
}

// Overlay veths are bound by name (so CoreDNS gets their link-local
// addresses), other interfaces by their private and ULA addresses; public and
// link-local addresses of other interfaces are left out, and a veth carrying a
// public address falls back to its private IPv4.
func TestGetInternalBindTargets(t *testing.T) {
	listing := strings.Join([]string{
		"1: lo    inet 127.0.0.1/8 scope host lo",
		"1: lo    inet6 ::1/128 scope host",
		"2: eth0    inet 88.198.1.2/26 scope global eth0",
		"2: eth0    inet6 2a01:4f8::2/64 scope global",
		"2: eth0    inet6 fe80::1/64 scope link",
		"3: eth1    inet 10.100.10.150/24 scope global eth1",
		"4: wgShield1    inet6 fd00:100:113::254/64 scope global",
		"5: v0-33811@if4    inet 10.200.1.1/28 scope global v0-33811",
		"5: v0-33811@if4    inet6 fe80::1/64 scope link",
		"6: vi0-7@if3    inet 10.201.7.1/30 scope global vi0-7",
		"7: v0-99@if2    inet 10.200.9.1/28 scope global v0-99",
		"7: v0-99@if2    inet 203.0.113.9/32 scope global v0-99",
	}, "\n")
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(string, ...string) *exec.Cmd { return exec.Command("printf", "%s", listing) }

	got := strings.Fields(newTestCoreDNSManager().getInternalBindTargets())
	want := []string{"127.0.0.1", "::1", "10.100.10.150", "fd00:100:113::254", "v0-33811", "vi0-7", "10.200.9.1"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("got  %v\nwant %v", got, want)
	}
}

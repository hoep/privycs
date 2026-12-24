package main

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// These tests are hermetic: the package TestMain points PRIVYCS_CONNECT_SWANCTL_DIR
// at a throwaway temp dir, so configureLinux never touches a live /etc/swanctl, and
// execCommand/execCommandContext are swapped so no real swanctl process runs.

func cn2SwapExec(t *testing.T, cmd func(name string, args ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = cmd
}

func cn2SwapExecCtx(t *testing.T, cmd func(ctx context.Context, name string, args ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommandContext
	t.Cleanup(func() { execCommandContext = orig })
	execCommandContext = cmd
}

func TestCN2IPSecNameAndNew(t *testing.T) {
	p := NewIPSecProtocol(NewLogger(false))
	if p == nil || p.connName != "privycs-connect" {
		t.Fatalf("NewIPSecProtocol: got %+v", p)
	}
	if p.Name() != "ipsec" {
		t.Errorf("Name() = %q, want ipsec", p.Name())
	}
}

func TestCN2IPSecIsAvailable(t *testing.T) {
	p := NewIPSecProtocol(NewLogger(false))
	got := p.IsAvailable()
	if runtime.GOOS == "linux" {
		_, err := exec.LookPath("swanctl")
		if want := err == nil; got != want {
			t.Errorf("IsAvailable() = %v, want %v (LookPath swanctl)", got, want)
		}
	} else if !got {
		t.Errorf("IsAvailable() = false on %s, want true (built-in IKEv2)", runtime.GOOS)
	}
}

func TestCN2IPSecStatus(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("linux-only status branch")
	}
	p := NewIPSecProtocol(NewLogger(false))

	// ESTABLISHED -> Connected true
	cn2SwapExec(t, func(name string, args ...string) *exec.Cmd {
		return exec.Command("printf", "%s", "some-ike: ESTABLISHED\n")
	})
	if st := p.Status(); !st.Connected {
		t.Error("Status().Connected = false, want true when swanctl reports ESTABLISHED")
	}

	// no ESTABLISHED -> Connected false
	cn2SwapExec(t, func(name string, args ...string) *exec.Cmd {
		return exec.Command("printf", "%s", "no active sessions\n")
	})
	if st := p.Status(); st.Connected {
		t.Error("Status().Connected = true, want false when no ESTABLISHED")
	}
	if st := p.Status(); st.Protocol != "ipsec" {
		t.Errorf("Status().Protocol = %q, want ipsec", st.Protocol)
	}
}

func TestCN2IPSecConfigureBadJSON(t *testing.T) {
	p := NewIPSecProtocol(NewLogger(false))
	if err := p.Configure([]byte("{not-json")); err == nil {
		t.Error("Configure(bad json) = nil, want error")
	}
}

func TestCN2IPSecConfigureLinuxWritesToOverrideDir(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("linux-only configure branch")
	}
	// Safety belt: the swanctl dir must be the test override, never the real path.
	dir := ipsecCertDir()
	if dir == "/etc/swanctl" {
		t.Fatal("refusing to run: PRIVYCS_CONNECT_SWANCTL_DIR override not set (would touch live /etc/swanctl)")
	}
	// swanctl --load-all at the end -> no-op.
	cn2SwapExec(t, func(name string, args ...string) *exec.Cmd { return exec.Command("true") })

	cfg := IPSecConfig{
		ConnectionName: "privycs-connect",
		RemoteAddress:  "vpn.example.com",
		RemoteID:       "vpn.example.com",
		LocalID:        "client@example.com",
		IKEProposals:   "aes256-sha256-modp2048",
		ESPProposals:   "aes256-sha256",
		CACertPEM:      "-----BEGIN CERTIFICATE-----\nca\n-----END CERTIFICATE-----\n",
		ClientCertPEM:  "-----BEGIN CERTIFICATE-----\nclient\n-----END CERTIFICATE-----\n",
		ClientKeyPEM:   "-----BEGIN PRIVATE KEY-----\nkey\n-----END PRIVATE KEY-----\n",
	}
	raw, _ := json.Marshal(cfg)
	p := NewIPSecProtocol(NewLogger(false))
	if err := p.Configure(raw); err != nil {
		t.Fatalf("Configure: %v", err)
	}
	// Assert the conf + cert files landed in the OVERRIDE dir (not /etc/swanctl).
	conf := filepath.Join(dir, "conf.d", "privycs-connect.conf")
	if _, err := os.Stat(conf); err != nil {
		t.Fatalf("expected swanctl conf at %s: %v", conf, err)
	}
	for _, rel := range []string{"x509ca/privycs-ca.pem", "x509/privycs-client.pem", "private/privycs-client.pem"} {
		if _, err := os.Stat(filepath.Join(dir, rel)); err != nil {
			t.Errorf("expected cert file %s: %v", rel, err)
		}
	}
}

// cn2WithFakeSwanctlOnPath prepends a temp dir containing a no-op "swanctl" stub to
// PATH so IsAvailable() succeeds and Up() reaches upLinux deterministically,
// regardless of whether a real swanctl is installed. exec is still mocked so no real
// command runs.
func cn2WithFakeSwanctlOnPath(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "swanctl"), []byte("#!/bin/sh\nexit 0\n"), 0755); err != nil { //nolint:gosec // test stub
		t.Fatalf("write fake swanctl: %v", err)
	}
	orig := os.Getenv("PATH")
	t.Cleanup(func() { _ = os.Setenv("PATH", orig) })
	if err := os.Setenv("PATH", dir+string(os.PathListSeparator)+orig); err != nil {
		t.Fatalf("set PATH: %v", err)
	}
}

func TestCN2IPSecUpDown(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("linux-only up/down branch")
	}
	cn2WithFakeSwanctlOnPath(t) // makes IsAvailable() true so Up() -> upLinux runs
	p := NewIPSecProtocol(NewLogger(false))
	cn2SwapExecCtx(t, func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return exec.Command("true")
	})

	// swanctl present + mocked initiate -> upLinux success path.
	if err := p.Up(context.Background()); err != nil {
		t.Errorf("Up() = %v, want nil (swanctl available + mocked initiate)", err)
	}

	// upLinux failure branch: mocked command fails.
	cn2SwapExecCtx(t, func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	})
	if err := p.Up(context.Background()); err == nil {
		t.Error("Up() = nil, want error when swanctl initiate fails")
	}

	// Down: mocked terminate -> no error.
	if err := p.Down(context.Background()); err != nil {
		t.Errorf("Down() = %v, want nil", err)
	}
}

// The enrollment only stores the configuration: connecting has to hand it to
// strongSwan, with the split tunnel networks and a request for an address.
func TestIPSecUpUsesTheEnrolledConfig(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("linux-only")
	}
	cn2WithFakeSwanctlOnPath(t)
	cn2SwapExec(t, func(string, ...string) *exec.Cmd { return exec.Command("true") })
	cn2SwapExecCtx(t, func(context.Context, string, ...string) *exec.Cmd { return exec.Command("true") })
	saved := statePath("ipsec-config.json")
	if err := os.MkdirAll(filepath.Dir(saved), 0750); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Remove(saved) })
	for ts, want := range map[string]string{"10.1.0.0/16, 10.2.0.0/16": "remote_ts = 10.1.0.0/16, 10.2.0.0/16", "": "remote_ts = 0.0.0.0/0"} {
		raw, _ := json.Marshal(IPSecConfig{RemoteAddress: "vpn.example.com", LocalID: "dev@example.com", RemoteID: "vpn.example.com", RemoteTS: ts})
		if err := os.WriteFile(saved, raw, 0600); err != nil {
			t.Fatal(err)
		}
		if err := NewIPSecProtocol(NewLogger(false)).Up(context.Background()); err != nil {
			t.Fatal(err)
		}
		conf, err := os.ReadFile(filepath.Join(ipsecCertDir(), "conf.d", "privycs-connect.conf"))
		if err != nil {
			t.Fatal(err)
		}
		for _, part := range []string{want, "vips = 0.0.0.0", "    privycs-connect {", "id = dev@example.com"} {
			if !strings.Contains(string(conf), part) {
				t.Errorf("%q missing in:\n%s", part, conf)
			}
		}
	}
}

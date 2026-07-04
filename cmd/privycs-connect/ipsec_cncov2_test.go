package main

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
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

func TestCN2IPSecUpDown(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("linux-only up/down branch")
	}
	p := NewIPSecProtocol(NewLogger(false))
	cn2SwapExecCtx(t, func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return exec.Command("true")
	})

	// Up: only reachable when swanctl is available; otherwise it returns the
	// not-found error before touching execCommandContext.
	err := p.Up(context.Background())
	if _, look := exec.LookPath("swanctl"); look == nil {
		if err != nil {
			t.Errorf("Up() = %v, want nil (swanctl available + mocked initiate)", err)
		}
	} else if err == nil {
		t.Error("Up() = nil, want not-found error when swanctl absent")
	}

	// Down: mocked terminate -> no error.
	if err := p.Down(context.Background()); err != nil {
		t.Errorf("Down() = %v, want nil", err)
	}
}

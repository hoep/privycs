package main

import (
	"errors"
	"os/exec"
	"strings"
	"testing"
)

// Not parallel: execCommand, readFileWithSudo and exitConfigPaths are
// package-level DI seams swapped by these tests.

// Fixed test vectors (private key = bytes 0..31, a well-known non-secret).
const (
	fpTestPriv = "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8="
	fpTestPub  = "j0DFrbaPJWJK5bIU6nZ6bslNgp09e14a0bpvPiE4KF8="
)

func fpStubFiles(t *testing.T, files map[string]string) {
	t.Helper()
	origRead, origPaths := readFileWithSudo, exitConfigPaths
	t.Cleanup(func() { readFileWithSudo, exitConfigPaths = origRead, origPaths })
	exitConfigPaths = func(peerName string) []string {
		return []string{"/wg/" + peerName + ".conf", "/awg/" + peerName + ".conf"}
	}
	readFileWithSudo = func(path string) ([]byte, error) {
		if c, ok := files[path]; ok {
			return []byte(c), nil
		}
		return nil, errors.New("no such file")
	}
}

func fpStubWgShow(t *testing.T, output string, fail bool) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		if fail {
			return exec.Command("false")
		}
		return exec.Command("printf", "%s", output)
	}
}

func TestPublicKeyFromPrivate_KnownVector(t *testing.T) {
	got, err := publicKeyFromPrivate(fpTestPriv)
	if err != nil {
		t.Fatalf("publicKeyFromPrivate: %v", err)
	}
	if got != fpTestPub {
		t.Errorf("pub = %q, want %q", got, fpTestPub)
	}
}

func TestPublicKeyFromPrivate_Invalid(t *testing.T) {
	for _, in := range []string{"not-base64!", "AAAA"} {
		if _, err := publicKeyFromPrivate(in); err == nil {
			t.Errorf("publicKeyFromPrivate(%q): expected error", in)
		}
	}
}

func TestPrivateKeyFromConfig(t *testing.T) {
	conf := "[Interface]\n# VPN Provider Peer: X\nprivatekey =  " + fpTestPriv + "  \nAddress = 10.0.0.2/32\n\n[Peer]\nPublicKey = abc=\n"
	if got := privateKeyFromConfig(conf); got != fpTestPriv {
		t.Errorf("got %q, want %q", got, fpTestPriv)
	}
	if got := privateKeyFromConfig("[Interface]\nAddress = 10.0.0.2/32\n"); got != "" {
		t.Errorf("no key: got %q, want empty", got)
	}
}

func TestIsWireGuardKey(t *testing.T) {
	if !isWireGuardKey(fpTestPub) {
		t.Error("valid key rejected")
	}
	for _, in := range []string{"", "(none)", "AAAA"} {
		if isWireGuardKey(in) {
			t.Errorf("isWireGuardKey(%q) = true", in)
		}
	}
}

func TestConfigFilePublicKey_VanillaPath(t *testing.T) {
	fpStubFiles(t, map[string]string{"/wg/EX.conf": "[Interface]\nPrivateKey = " + fpTestPriv + "\n"})
	if got := configFilePublicKey("EX"); got != fpTestPub {
		t.Errorf("got %q, want %q", got, fpTestPub)
	}
}

func TestConfigFilePublicKey_FallsBackToAmnezia(t *testing.T) {
	fpStubFiles(t, map[string]string{"/awg/EX.conf": "[Interface]\nPrivateKey = " + fpTestPriv + "\n"})
	if got := configFilePublicKey("EX"); got != fpTestPub {
		t.Errorf("got %q, want %q", got, fpTestPub)
	}
}

func TestConfigFilePublicKey_Unknown(t *testing.T) {
	cases := map[string]map[string]string{
		"no file":     {},
		"no key":      {"/wg/EX.conf": "[Interface]\nAddress = 10.0.0.2/32\n"},
		"invalid key": {"/wg/EX.conf": "[Interface]\nPrivateKey = AAAA\n"},
	}
	for name, files := range cases {
		t.Run(name, func(t *testing.T) {
			fpStubFiles(t, files)
			if got := configFilePublicKey("EX"); got != "" {
				t.Errorf("got %q, want empty", got)
			}
		})
	}
}

func TestLiveInterfacePublicKey(t *testing.T) {
	fpStubWgShow(t, fpTestPub+"\n", false)
	if got := liveInterfacePublicKey("ns-EX", "EX"); got != fpTestPub {
		t.Errorf("got %q, want %q", got, fpTestPub)
	}
}

func TestLiveInterfacePublicKey_Unknown(t *testing.T) {
	fpStubWgShow(t, "", true)
	if got := liveInterfacePublicKey("ns-EX", "EX"); got != "" {
		t.Errorf("command failure: got %q, want empty", got)
	}
	fpStubWgShow(t, "(none)\n", false)
	if got := liveInterfacePublicKey("ns-EX", "EX"); got != "" {
		t.Errorf("garbage output: got %q, want empty", got)
	}
}

func TestExitConfigPaths_Default(t *testing.T) {
	paths := exitConfigPaths("EX")
	if len(paths) != 2 || !strings.HasPrefix(paths[0], "/etc/wireguard/") || !strings.HasPrefix(paths[1], "/etc/amnezia/") {
		t.Errorf("unexpected paths %v", paths)
	}
}

// The report is sent as healthEntryPayload's map, not as the struct: the key
// fingerprints must be IN that map or the gateway never sees them.
func TestHealthEntryPayload_CarriesKeyFingerprints(t *testing.T) {
	m := healthEntryPayload(PeerHealthEntry{PeerName: "EX", ExitType: "wireguard",
		LivePublicKey: fpTestPub, ConfigPublicKey: fpTestPub})
	if m["live_public_key"] != fpTestPub || m["config_public_key"] != fpTestPub {
		t.Errorf("fingerprints missing from the wire payload: %v", m)
	}
	if m["peer_name"] != "EX" || m["exit_type"] != "wireguard" {
		t.Errorf("base fields missing: %v", m)
	}
}

func TestHealthEntryPayload_OmitsUnknownFingerprints(t *testing.T) {
	m := healthEntryPayload(PeerHealthEntry{PeerName: "EX"})
	if _, ok := m["live_public_key"]; ok {
		t.Error("empty live key must be omitted")
	}
	if _, ok := m["config_public_key"]; ok {
		t.Error("empty config key must be omitted")
	}
}

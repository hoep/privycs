package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// withPinPath points the pinned-key file at a fresh temp path, clears any
// in-memory pin and the embedded key, and restores everything on cleanup.
func withPinPath(t *testing.T) string {
	t.Helper()
	prevPath, prevMem, prevEmb := pinnedSigningKeyPathOverride, pinnedKeyInMemory, agentSigningPubKeyHex
	path := filepath.Join(t.TempDir(), pinnedSigningKeyFileName)
	pinnedSigningKeyPathOverride = path
	pinnedKeyInMemory = ""
	agentSigningPubKeyHex = ""
	t.Cleanup(func() {
		pinnedSigningKeyPathOverride, pinnedKeyInMemory, agentSigningPubKeyHex = prevPath, prevMem, prevEmb
	})
	return path
}

func newTestKey(t *testing.T) (string, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	return hex.EncodeToString(pub), priv
}

func signFile(t *testing.T, priv ed25519.PrivateKey, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	return base64.StdEncoding.EncodeToString(ed25519.Sign(priv, data))
}

func TestPinGatewaySigningKey_FirstUsePinsAndEnforces(t *testing.T) {
	path := withPinPath(t)
	pubHex, priv := newTestKey(t)

	if got := pinGatewaySigningKey(strings.ToUpper(pubHex)); got != pinOutcomePinned {
		t.Fatalf("first use: got %q, want %q", got, pinOutcomePinned)
	}
	data, err := os.ReadFile(path)
	if err != nil || strings.TrimSpace(string(data)) != pubHex {
		t.Fatalf("pinned file = %q (err %v), want %s", data, err, pubHex)
	}
	if fi, _ := os.Stat(path); fi.Mode().Perm() != 0o644 {
		t.Errorf("pinned file mode = %v, want 0644", fi.Mode().Perm())
	}
	if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
		t.Errorf("temp file left behind: %v", err)
	}

	// The key must survive a restart: drop the in-memory copy, read from disk.
	pinnedKeyInMemory = ""
	if k, src := effectiveSigningPubKeyHex(); k != pubHex || src != "pinned" {
		t.Fatalf("effective key = %q/%q, want pinned %s", k, src, pubHex)
	}

	bin := writeTempBinary(t, []byte("agent binary v2"))
	if err := verifyAgentBinarySignature(bin, signFile(t, priv, bin)); err != nil {
		t.Errorf("valid signature from the pinned key rejected: %v", err)
	}
	if err := verifyAgentBinarySignature(bin, ""); err == nil {
		t.Error("unsigned update accepted after pinning; enforcement must apply")
	}
}

func TestPinGatewaySigningKey_SameKeyUnchanged(t *testing.T) {
	withPinPath(t)
	pubHex, _ := newTestKey(t)
	pinGatewaySigningKey(pubHex)
	pinnedKeyInMemory = ""
	if got := pinGatewaySigningKey(pubHex); got != pinOutcomeUnchanged {
		t.Fatalf("got %q, want %q", got, pinOutcomeUnchanged)
	}
}

func TestPinGatewaySigningKey_DifferentKeyIsRejected(t *testing.T) {
	path := withPinPath(t)
	firstHex, _ := newTestKey(t)
	otherHex, otherPriv := newTestKey(t)
	pinGatewaySigningKey(firstHex)
	pinnedKeyInMemory = ""

	if got := pinGatewaySigningKey(otherHex); got != pinOutcomeMismatch {
		t.Fatalf("got %q, want %q", got, pinOutcomeMismatch)
	}
	data, _ := os.ReadFile(path)
	if strings.TrimSpace(string(data)) != firstHex {
		t.Fatalf("pinned key was replaced: %q", data)
	}
	bin := writeTempBinary(t, []byte("agent binary from impostor"))
	if err := verifyAgentBinarySignature(bin, signFile(t, otherPriv, bin)); err == nil {
		t.Error("update signed by a different key accepted after a mismatch")
	}
}

func TestPinGatewaySigningKey_EmbeddedKeyWins(t *testing.T) {
	path := withPinPath(t)
	embHex, _ := newTestKey(t)
	agentSigningPubKeyHex = embHex
	otherHex, _ := newTestKey(t)

	if got := pinGatewaySigningKey(otherHex); got != pinOutcomeEmbedded {
		t.Fatalf("got %q, want %q", got, pinOutcomeEmbedded)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("an embedded-key build must not write a pinned key")
	}
	if k, src := effectiveSigningPubKeyHex(); k != embHex || src != "embedded" {
		t.Errorf("effective = %q/%q, want embedded key", k, src)
	}
}

func TestPinGatewaySigningKey_NothingOrGarbageAnnounced(t *testing.T) {
	path := withPinPath(t)
	cases := map[string]string{
		"":                       pinOutcomeNoneAnnounced,
		"   ":                    pinOutcomeNoneAnnounced,
		"not-hex":                pinOutcomeInvalid,
		strings.Repeat("ab", 16): pinOutcomeInvalid, // 16 bytes, not 32
	}
	for in, want := range cases {
		if got := pinGatewaySigningKey(in); got != want {
			t.Errorf("pin(%q) = %q, want %q", in, got, want)
		}
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("nothing may be pinned from an empty or malformed announcement")
	}
	// Still no key: legacy SHA-256-only path.
	if err := verifyAgentBinarySignature("/dev/null", ""); err != nil {
		t.Errorf("without any key verification must pass through, got %v", err)
	}
}

func TestPinGatewaySigningKey_WriteFailureKeepsKeyInMemory(t *testing.T) {
	withPinPath(t)
	pinnedSigningKeyPathOverride = filepath.Join(t.TempDir(), "missing-dir", pinnedSigningKeyFileName)
	pubHex, priv := newTestKey(t)

	if got := pinGatewaySigningKey(pubHex); got != pinOutcomePinnedMemOnly {
		t.Fatalf("got %q, want %q", got, pinOutcomePinnedMemOnly)
	}
	bin := writeTempBinary(t, []byte("agent binary"))
	if err := verifyAgentBinarySignature(bin, ""); err == nil {
		t.Error("enforcement must hold for this run even though the file could not be written")
	}
	if err := verifyAgentBinarySignature(bin, signFile(t, priv, bin)); err != nil {
		t.Errorf("valid signature rejected: %v", err)
	}
}

func TestVerifyAgentBinarySignature_CorruptPinnedFileRejects(t *testing.T) {
	path := withPinPath(t)
	if err := os.WriteFile(path, []byte("garbage\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	err := verifyAgentBinarySignature("/dev/null", base64.StdEncoding.EncodeToString(make([]byte, ed25519.SignatureSize)))
	if err == nil || !strings.Contains(err.Error(), "pinned agent-signing pubkey is invalid") {
		t.Fatalf("corrupt pinned key must reject, got %v", err)
	}
}

func TestPinnedSigningKeyPath_FailsClosedInTestsWithoutOverride(t *testing.T) {
	prev := pinnedSigningKeyPathOverride
	pinnedSigningKeyPathOverride = ""
	t.Cleanup(func() { pinnedSigningKeyPathOverride = prev })
	if p := pinnedSigningKeyPath(); p != "" {
		t.Fatalf("test binary without override must not resolve a host path, got %q", p)
	}
}

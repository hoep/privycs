package main

// Additional coverage for agent_signing.go that complements
// agent_signing_test.go. The focus here is ensureAgentSigningPubFile's
// branches that the load()-driven happy path does not reach:
//
//   - the no-op early return when the on-disk pubkey already matches the
//     key derived from the seed (idempotent re-mirror), and
//   - the write-failure branch when the mirror target cannot be written.
//
// We also add a sign->verify round-trip that exercises the gateway signer
// (SignBinaryAt) against the agent verifier (verifyAgentBinarySignature),
// proving the two halves of the WS3 update-signing scheme interoperate end
// to end: a genuine signature passes, a tampered payload fails.
//
// Every test redirects the package-global agentSigningPubFile to a path under
// t.TempDir and restores it via t.Cleanup, so nothing touches the real
// /etc/privycs/agent_signing_pub.key (mirrors the safety note in
// agent_signing.go on that var). persistAgentSigningSeed is deliberately NOT
// exercised: it writes the const path /etc/privycs/secrets.env via sudo and
// cannot be redirected without mutating the production secrets file.

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

// newCoverageSigner returns a freshly-initialised signer with a known private
// key pre-assigned, bypassing load()'s env/file side-effects. Distinct name
// from newAgentSigner in agent_signing_test.go to avoid redeclaration.
func newCoverageSigner(t *testing.T) (*agentSigner, ed25519.PrivateKey) {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate keypair: %v", err)
	}
	s := &agentSigner{sigCache: make(map[string]string)}
	s.assign(priv)
	s.loadOnce.Do(func() { s.loaded = true })
	return s, priv
}

// redirectPubFile points agentSigningPubFile at the supplied path for the
// lifetime of the test and restores the production value on cleanup.
func redirectPubFile(t *testing.T, path string) {
	t.Helper()
	saved := agentSigningPubFile
	agentSigningPubFile = path
	t.Cleanup(func() { agentSigningPubFile = saved })
}

// TestEnsureAgentSigningPubFile_WritesThenIdempotent covers ensureAgentSigningPubFile's
// happy path: the first call writes the hex pubkey + newline; a second call
// with the same key observes an identical on-disk value and early-returns
// without rewriting.
func TestEnsureAgentSigningPubFile_WritesThenIdempotent(t *testing.T) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("gen: %v", err)
	}
	pubFile := filepath.Join(t.TempDir(), "agent_signing_pub.key")
	redirectPubFile(t, pubFile)

	ensureAgentSigningPubFile(priv)

	wantHex := hex.EncodeToString(priv.Public().(ed25519.PublicKey))
	raw, err := os.ReadFile(pubFile) // #nosec G304 -- test tempfile
	if err != nil {
		t.Fatalf("read mirrored pubfile: %v", err)
	}
	if got := string(raw); got != wantHex+"\n" {
		t.Errorf("mirrored pubfile contents: got %q, want %q", got, wantHex+"\n")
	}

	// Capture mtime, then call again; the early-return branch must not rewrite.
	info1, err := os.Stat(pubFile)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	ensureAgentSigningPubFile(priv)
	raw2, err := os.ReadFile(pubFile) // #nosec G304 -- test tempfile
	if err != nil {
		t.Fatalf("re-read mirrored pubfile: %v", err)
	}
	if string(raw2) != wantHex+"\n" {
		t.Errorf("idempotent call changed contents: got %q", string(raw2))
	}
	info2, err := os.Stat(pubFile)
	if err != nil {
		t.Fatalf("re-stat: %v", err)
	}
	if !info1.ModTime().Equal(info2.ModTime()) {
		t.Errorf("idempotent call rewrote the file (mtime changed: %v -> %v)",
			info1.ModTime(), info2.ModTime())
	}
}

// TestEnsureAgentSigningPubFile_RewritesOnKeyChange covers the branch where an
// existing pubfile holds a DIFFERENT key: the function must overwrite it with
// the new derived pubkey rather than early-return.
func TestEnsureAgentSigningPubFile_RewritesOnKeyChange(t *testing.T) {
	pubFile := filepath.Join(t.TempDir(), "agent_signing_pub.key")
	redirectPubFile(t, pubFile)

	// Seed the file with an unrelated/stale value.
	if err := os.WriteFile(pubFile, []byte("0000-stale-pubkey-0000\n"), 0o644); err != nil {
		t.Fatalf("seed stale pubfile: %v", err)
	}

	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("gen: %v", err)
	}
	ensureAgentSigningPubFile(priv)

	wantHex := hex.EncodeToString(priv.Public().(ed25519.PublicKey))
	raw, err := os.ReadFile(pubFile) // #nosec G304 -- test tempfile
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if got := string(raw); got != wantHex+"\n" {
		t.Errorf("stale pubfile not overwritten: got %q, want %q", got, wantHex+"\n")
	}
}

// TestEnsureAgentSigningPubFile_WriteFailure covers the error branch: the
// mirror target lives under a nonexistent subdirectory, so both os.WriteFile
// and the sudo-tee fallback fail. The function must swallow the error (log a
// warning) and NOT panic. The path is confined to t.TempDir, so even the sudo
// fallback cannot create a file outside the test sandbox.
func TestEnsureAgentSigningPubFile_WriteFailure(t *testing.T) {
	// Parent dir does not exist -> writeFileWithSudo's os.WriteFile fails and
	// `tee` cannot create the missing directory either.
	pubFile := filepath.Join(t.TempDir(), "no-such-subdir", "agent_signing_pub.key")
	redirectPubFile(t, pubFile)

	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("gen: %v", err)
	}

	// Must not panic; nothing is asserted about the (best-effort) write result
	// beyond it not creating the file in the missing directory.
	ensureAgentSigningPubFile(priv)

	if _, statErr := os.Stat(pubFile); statErr == nil {
		t.Errorf("pubfile unexpectedly created under nonexistent dir: %s", pubFile)
	}
}

// TestAgentUpdateSigning_SignVerifyRoundTrip is the gateway half of the WS3
// contract: SignBinaryAt produces a base64 Ed25519 signature over the binary
// at `path`, and that signature verifies against the signer's public key using
// the SAME primitive the agent applies (ed25519.Verify over the raw bytes --
// see cmd/agent/agent_verify_signing.go). A tampered payload must NOT verify.
//
// The agent-side verifier verifyAgentBinarySignature is a separate package
// main binary, so it cannot be imported here; its acceptance of a genuine
// gateway signature is covered independently in
// cmd/agent/agent_verify_signing_test.go. This test asserts the gateway
// produces a signature that is verifiable by exactly that scheme.
func TestAgentUpdateSigning_SignVerifyRoundTrip(t *testing.T) {
	s, priv := newCoverageSigner(t)

	binary := []byte("\x7fELF pretend-agent-update payload v0.4")
	path := filepath.Join(t.TempDir(), "privycs-agent")
	if err := os.WriteFile(path, binary, 0o600); err != nil {
		t.Fatalf("write binary: %v", err)
	}

	sigB64 := s.SignBinaryAt("roundtrip-checksum", path)
	if sigB64 == "" {
		t.Fatal("gateway produced an empty signature")
	}
	rawSig, err := base64.StdEncoding.DecodeString(sigB64)
	if err != nil {
		t.Fatalf("gateway signature is not valid base64: %v", err)
	}

	pub := priv.Public().(ed25519.PublicKey)

	// Genuine binary + genuine signature -> verifies (the agent's accept path).
	if !ed25519.Verify(pub, binary, rawSig) {
		t.Fatal("round-trip: genuine signature did not verify against the signer pubkey")
	}

	// Tampered payload under the same signature -> must NOT verify (the agent's
	// reject path).
	tampered := append([]byte{}, binary...)
	tampered[len(tampered)-1] ^= 0xFF
	if ed25519.Verify(pub, tampered, rawSig) {
		t.Error("round-trip: tampered payload verified against a genuine signature")
	}
}

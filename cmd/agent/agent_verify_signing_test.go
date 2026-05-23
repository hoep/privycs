package main

// Tests for verifyAgentBinarySignature (plan 0.4 enforce-mode).
//
// These exercise every branch of the verifier:
//
//   - Legacy build (no embedded pubkey): both with-sig and without-sig
//     paths must return nil (no enforcement possible).
//   - Signing-capable build (pubkey embedded):
//       * empty signature              -> error
//       * malformed pubkey constant    -> error
//       * malformed base64 signature   -> error
//       * signature with wrong length  -> error
//       * unreadable binary path       -> error
//       * signature over the wrong data -> error
//       * valid signature              -> nil
//
// We swap the package-level agentSigningPubKeyHex per test and reset it on
// cleanup so subtests are independent.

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

// withEmbeddedPubKey temporarily assigns the package-level pubkey constant
// and restores it on test cleanup. Returns the matching private key so the
// caller can produce real signatures.
func withEmbeddedPubKey(t *testing.T) ed25519.PrivateKey {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate test keypair: %v", err)
	}
	prev := agentSigningPubKeyHex
	agentSigningPubKeyHex = hex.EncodeToString(pub)
	t.Cleanup(func() { agentSigningPubKeyHex = prev })
	return priv
}

// clearEmbeddedPubKey clears the package-level pubkey to simulate a legacy
// build and restores the previous value on cleanup.
func clearEmbeddedPubKey(t *testing.T) {
	t.Helper()
	prev := agentSigningPubKeyHex
	agentSigningPubKeyHex = ""
	t.Cleanup(func() { agentSigningPubKeyHex = prev })
}

// writeTempBinary returns a path to a freshly-written file with the given
// contents; the file is cleaned up automatically.
func writeTempBinary(t *testing.T, data []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "agent-binary")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write temp binary: %v", err)
	}
	return path
}

func TestVerifyAgentBinarySignature_LegacyBuildNoSig(t *testing.T) {
	clearEmbeddedPubKey(t)
	if err := verifyAgentBinarySignature("/dev/null", ""); err != nil {
		t.Errorf("legacy build with no sig should return nil, got %v", err)
	}
}

func TestVerifyAgentBinarySignature_LegacyBuildWithSig(t *testing.T) {
	clearEmbeddedPubKey(t)
	// Even with a sig provided, a legacy build cannot verify -- it must
	// pass-through, NOT reject.
	if err := verifyAgentBinarySignature("/dev/null", "any-non-empty-string"); err != nil {
		t.Errorf("legacy build with sig should still return nil, got %v", err)
	}
}

func TestVerifyAgentBinarySignature_EnforceMode_EmptySig(t *testing.T) {
	_ = withEmbeddedPubKey(t)
	err := verifyAgentBinarySignature("/dev/null", "")
	if err == nil {
		t.Fatal("expected error for empty sig in enforce mode, got nil")
	}
	if !strings.Contains(err.Error(), "lacks an Ed25519 signature") {
		t.Errorf("error should describe missing-signature condition, got %q", err)
	}
}

func TestVerifyAgentBinarySignature_EnforceMode_MalformedPubKey(t *testing.T) {
	// Bypass the helper -- assign a deliberately-broken pubkey.
	prev := agentSigningPubKeyHex
	t.Cleanup(func() { agentSigningPubKeyHex = prev })
	agentSigningPubKeyHex = "not-hex"

	err := verifyAgentBinarySignature("/dev/null", "validBase64=")
	if err == nil {
		t.Fatal("expected error for malformed pubkey, got nil")
	}
	if !strings.Contains(err.Error(), "pubkey is invalid") {
		t.Errorf("error should describe pubkey condition, got %q", err)
	}
}

func TestVerifyAgentBinarySignature_EnforceMode_PubKeyWrongSize(t *testing.T) {
	// Valid hex but wrong byte count.
	prev := agentSigningPubKeyHex
	t.Cleanup(func() { agentSigningPubKeyHex = prev })
	agentSigningPubKeyHex = "abcd" // 2 bytes -- not 32

	err := verifyAgentBinarySignature("/dev/null", "validBase64=")
	if err == nil {
		t.Fatal("expected error for wrong-size pubkey, got nil")
	}
	if !strings.Contains(err.Error(), "pubkey is invalid") {
		t.Errorf("error should describe pubkey condition, got %q", err)
	}
}

func TestVerifyAgentBinarySignature_EnforceMode_MalformedBase64(t *testing.T) {
	_ = withEmbeddedPubKey(t)
	err := verifyAgentBinarySignature("/dev/null", "!!!not-base64!!!")
	if err == nil {
		t.Fatal("expected error for malformed base64, got nil")
	}
	if !strings.Contains(err.Error(), "signature is malformed") {
		t.Errorf("error should describe sig-malformed condition, got %q", err)
	}
}

func TestVerifyAgentBinarySignature_EnforceMode_SigWrongLength(t *testing.T) {
	_ = withEmbeddedPubKey(t)
	// Well-formed base64 but only 5 bytes -- not 64 like Ed25519 sigs.
	tooShort := base64.StdEncoding.EncodeToString([]byte("short"))
	err := verifyAgentBinarySignature("/dev/null", tooShort)
	if err == nil {
		t.Fatal("expected error for short sig, got nil")
	}
	if !strings.Contains(err.Error(), "signature is malformed") {
		t.Errorf("error should describe sig-malformed condition, got %q", err)
	}
}

func TestVerifyAgentBinarySignature_EnforceMode_BinaryUnreadable(t *testing.T) {
	_ = withEmbeddedPubKey(t)
	// Pass a valid-shape sig but a nonexistent binary path.
	fakeSig := base64.StdEncoding.EncodeToString(make([]byte, ed25519.SignatureSize))
	err := verifyAgentBinarySignature("/nonexistent/path/abc-12345", fakeSig)
	if err == nil {
		t.Fatal("expected error for unreadable binary, got nil")
	}
	if !strings.Contains(err.Error(), "read update binary") {
		t.Errorf("error should describe read failure, got %q", err)
	}
}

func TestVerifyAgentBinarySignature_EnforceMode_BadSignatureOverData(t *testing.T) {
	priv := withEmbeddedPubKey(t)
	binaryData := []byte("genuine agent binary contents")
	path := writeTempBinary(t, binaryData)

	// Sign DIFFERENT data than what's at `path`.
	wrongSig := ed25519.Sign(priv, []byte("not the right contents"))
	err := verifyAgentBinarySignature(path, base64.StdEncoding.EncodeToString(wrongSig))
	if err == nil {
		t.Fatal("expected error for signature over wrong data, got nil")
	}
	if !strings.Contains(err.Error(), "does not verify") {
		t.Errorf("error should describe verification failure, got %q", err)
	}
}

func TestVerifyAgentBinarySignature_EnforceMode_ValidSignature(t *testing.T) {
	priv := withEmbeddedPubKey(t)
	binaryData := []byte("genuine agent binary contents")
	path := writeTempBinary(t, binaryData)

	goodSig := ed25519.Sign(priv, binaryData)
	if err := verifyAgentBinarySignature(path, base64.StdEncoding.EncodeToString(goodSig)); err != nil {
		t.Errorf("valid signature should verify, got %v", err)
	}
}

func TestVerifyAgentBinarySignature_EnforceMode_WrongPubKey(t *testing.T) {
	// Embed pubkey-A, sign with private-key-B. Should reject.
	_ = withEmbeddedPubKey(t) // generates and embeds pubkey A

	// Now generate a different keypair and sign with its private key.
	_, privB, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate keypair B: %v", err)
	}

	binaryData := []byte("genuine agent binary contents")
	path := writeTempBinary(t, binaryData)

	sig := ed25519.Sign(privB, binaryData)
	err = verifyAgentBinarySignature(path, base64.StdEncoding.EncodeToString(sig))
	if err == nil {
		t.Fatal("expected error: sig over correct data but with wrong key should reject")
	}
	if !strings.Contains(err.Error(), "does not verify") {
		t.Errorf("error should describe verification failure, got %q", err)
	}
}

package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

// hexKey builds a hex API key of n characters at run time (not a credential).
func hexKey(n int) string {
	return strings.Repeat("0123456789abcdef", n/16+1)[:n]
}

// Hex API keys (AbuseIPDB 80, OTX 64 characters) are valid base64 and long
// enough to look like an AES-GCM envelope. They are plaintext and must be
// encrypted, not skipped as an agent-key envelope.
func TestLooksLikeGCMEnvelope_HexPlaintextIsNotAnEnvelope(t *testing.T) {
	for _, n := range []int{40, 64, 80, 128} {
		if looksLikeGCMEnvelope(hexKey(n)) {
			t.Errorf("%d-character hex plaintext classified as an envelope", n)
		}
		if looksLikeGCMEnvelope(strings.ToUpper(hexKey(n))) {
			t.Errorf("%d-character upper-case hex plaintext classified as an envelope", n)
		}
	}
}

func TestLooksLikeGCMEnvelope_RealEnvelopes(t *testing.T) {
	agent := &AgentKeyManager{masterKey: bytes.Repeat([]byte{7}, 32)}
	for _, plain := range []string{"short", hexKey(80), "-----BEGIN PRIVATE KEY-----\nabc\n-----END PRIVATE KEY-----"} {
		env, err := agent.EncryptKey(plain)
		if err != nil {
			t.Fatal(err)
		}
		if !looksLikeGCMEnvelope(env) {
			t.Errorf("a real envelope (of %d bytes plaintext) was not recognised", len(plain))
		}
	}
	if looksLikeGCMEnvelope("-----BEGIN PRIVATE KEY-----\nabc\n-----END PRIVATE KEY-----") {
		t.Error("PEM classified as an envelope")
	}
}

// End to end through backfillRow (dry run): a hex key that the master key
// cannot open is encrypted, not skipped.
func TestBackfillRow_HexPlaintextIsEncrypted(t *testing.T) {
	g := &Gateway{agentKeyManager: &AgentKeyManager{masterKey: bytes.Repeat([]byte{3}, 32)}}
	out, err := g.backfillRow(context.Background(), encryptedColumnSpec{"threat_intel_settings", "abuseipdb_api_key"}, "1", hexKey(80), true)
	if err != nil {
		t.Fatal(err)
	}
	if out != rowEncrypted {
		t.Fatalf("outcome %v, want rowEncrypted", out)
	}
	// A foreign (agent-key) envelope is still left alone.
	foreign, _ := (&AgentKeyManager{masterKey: bytes.Repeat([]byte{9}, 32)}).EncryptKey("-----BEGIN PRIVATE KEY-----\nx\n-----END PRIVATE KEY-----")
	out, err = g.backfillRow(context.Background(), encryptedColumnSpec{"openvpn_clients", "private_key_encrypted"}, "2", foreign, true)
	if err != nil || out != rowSkippedForeignEnvelope {
		t.Fatalf("foreign envelope: outcome %v err %v", out, err)
	}
}

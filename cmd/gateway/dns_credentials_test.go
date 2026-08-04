package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// The DNS credential codec carries the whole point of encrypting this field, so
// the properties below are pinned rather than assumed:
//
//   - the encrypted form round-trips;
//   - a legacy plaintext row still resolves (the window between applying the
//     migration and running the backfill);
//   - encryption is never silently skipped;
//   - a value that is neither decryptable nor JSON reports an error rather than
//     an empty token, because an empty token surfaces much later as a confusing
//     certbot failure.

// withFieldEncryption installs a master-key manager for the duration of a test
// and restores whatever was there before.
func withFieldEncryption(t *testing.T, km *AgentKeyManager) {
	t.Helper()
	prev := fieldEncryptionManager
	fieldEncryptionManager = km
	t.Cleanup(func() { fieldEncryptionManager = prev })
}

func testKeyManager(t *testing.T) *AgentKeyManager {
	t.Helper()
	// 32 bytes -> AES-256.
	return &AgentKeyManager{masterKey: []byte("0123456789abcdef0123456789abcdef")}
}

func TestDNSCredentials_EncryptedRoundTrip(t *testing.T) {
	withFieldEncryption(t, testKeyManager(t))

	raw := json.RawMessage(`{"apiToken":"***REMOVED***","accountId":"acc"}`)
	stored, err := encodeDNSCredentials(raw)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	if strings.Contains(stored, "apiToken") {
		t.Fatalf("stored value still contains the plaintext key name: %q", stored)
	}

	got, err := decodeDNSCredentials(stored)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got["apiToken"] != "***REMOVED***" {
		t.Errorf("apiToken = %q", got["apiToken"])
	}
	if got["accountId"] != "acc" {
		t.Errorf("accountId = %q", got["accountId"])
	}
}

// CONTRACT PIN: a row the backfill has not reached is still plaintext JSON and
// must resolve. Failing closed here would take certificate issuance down for
// exactly as long as that window lasts.
func TestDNSCredentials_LegacyPlaintextStillResolves(t *testing.T) {
	withFieldEncryption(t, testKeyManager(t))

	got, err := decodeDNSCredentials(`{"apiToken":"legacy-token-value","accountId":"a1"}`)
	if err != nil {
		t.Fatalf("decode legacy plaintext: %v", err)
	}
	if got["apiToken"] != "legacy-token-value" {
		t.Errorf("apiToken = %q", got["apiToken"])
	}
}

// CONTRACT PIN: without an initialised key manager the write is REFUSED, not
// silently degraded to plaintext. EncryptedString passes through in that
// situation; this field must not, because an unencrypted credential cannot be
// un-written.
func TestDNSCredentials_RefusesToStoreUnencrypted(t *testing.T) {
	withFieldEncryption(t, nil)

	if _, err := encodeDNSCredentials(json.RawMessage(`{"apiToken":"x"}`)); err == nil {
		t.Fatal("expected an error when field encryption is uninitialised, got nil")
	}
}

func TestDNSCredentials_EmptyIsNotAnError(t *testing.T) {
	withFieldEncryption(t, testKeyManager(t))

	if s, err := encodeDNSCredentials(nil); err != nil || s != "" {
		t.Fatalf("encode(nil) = %q, %v; want empty, nil", s, err)
	}
	v, err := decodeDNSCredentials("")
	if err != nil {
		t.Fatalf("decode(empty): %v", err)
	}
	if len(v) != 0 {
		t.Errorf("decode(empty) = %v; want empty map", v)
	}
}

// A value that is neither openable nor JSON must report an error. Returning an
// empty map would hand certbot an empty token and produce a failure far from
// the cause.
func TestDNSCredentials_UndecodableReportsError(t *testing.T) {
	withFieldEncryption(t, testKeyManager(t))

	if _, err := decodeDNSCredentials("not-base64-and-not-json"); err == nil {
		t.Fatal("expected an error for an undecodable value, got nil")
	}
}

// Encrypted with a DIFFERENT master key: this is what a key rotation looks like
// to the reader. It must be an error, never a silent empty token.
func TestDNSCredentials_ForeignKeyReportsError(t *testing.T) {
	withFieldEncryption(t, &AgentKeyManager{masterKey: []byte("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")})
	stored, err := encodeDNSCredentials(json.RawMessage(`{"apiToken":"x"}`))
	if err != nil {
		t.Fatalf("encode: %v", err)
	}

	withFieldEncryption(t, &AgentKeyManager{masterKey: []byte("bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb")})
	if _, err := decodeDNSCredentials(stored); err == nil {
		t.Fatal("expected an error when the master key changed, got nil")
	}
}

func TestDNSCredentials_RejectsNonObjectJSON(t *testing.T) {
	withFieldEncryption(t, testKeyManager(t))

	if _, err := encodeDNSCredentials(json.RawMessage(`"just a string"`)); err == nil {
		t.Fatal("expected an error for non-object JSON, got nil")
	}
}

func TestDNSAPIToken(t *testing.T) {
	withFieldEncryption(t, testKeyManager(t))

	stored, err := encodeDNSCredentials(json.RawMessage(`{"apiToken":"tok"}`))
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	if got := dnsAPIToken(stored); got != "tok" {
		t.Errorf("dnsAPIToken = %q; want tok", got)
	}
	if got := dnsAPIToken("garbage"); got != "" {
		t.Errorf("dnsAPIToken(garbage) = %q; want empty", got)
	}
}

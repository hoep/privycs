package main

import "testing"

// withTestFieldEncryption installs a master-key manager for the duration of a
// test and restores the previous one afterwards. NewAgentKeyManager only needs
// the master key for EncryptKey/decryptKey (no DB), so getDB can be nil.
func withTestFieldEncryption(t *testing.T) {
	t.Helper()
	prev := fieldEncryptionManager
	t.Cleanup(func() { fieldEncryptionManager = prev })
	InitFieldEncryption(NewAgentKeyManager(nil, "unit-test-master-key"))
}

func TestEncryptedStringRoundTrip(t *testing.T) {
	withTestFieldEncryption(t)

	plain := "s3cr3t-smtp-password"
	v, err := EncryptedString(plain).Value()
	if err != nil {
		t.Fatalf("Value: %v", err)
	}
	stored, ok := v.(string)
	if !ok {
		t.Fatalf("Value returned %T, want string", v)
	}
	if stored == plain {
		t.Fatal("Value did not encrypt the plaintext")
	}

	var got EncryptedString
	if err := got.Scan(stored); err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if got.String() != plain {
		t.Fatalf("round-trip mismatch: got %q, want %q", got.String(), plain)
	}
}

func TestEncryptedStringTolerantPlaintext(t *testing.T) {
	withTestFieldEncryption(t)

	// A legacy plaintext value (not an envelope) must pass through unchanged.
	for _, legacy := range []string{
		"legacy-plaintext-password",
		"DonPedro-style#value",
		"-----BEGIN PRIVATE KEY-----\nMIIB\n-----END PRIVATE KEY-----",
	} {
		var got EncryptedString
		if err := got.Scan(legacy); err != nil {
			t.Fatalf("Scan(%q): %v", legacy, err)
		}
		if got.String() != legacy {
			t.Fatalf("legacy plaintext not preserved: got %q, want %q", got.String(), legacy)
		}
	}
}

func TestEncryptedStringPassthroughWithoutManager(t *testing.T) {
	prev := fieldEncryptionManager
	t.Cleanup(func() { fieldEncryptionManager = prev })
	fieldEncryptionManager = nil

	v, err := EncryptedString("x").Value()
	if err != nil {
		t.Fatalf("Value: %v", err)
	}
	if v.(string) != "x" {
		t.Fatalf("Value should pass through without a manager, got %v", v)
	}

	var got EncryptedString
	if err := got.Scan("y"); err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if got.String() != "y" {
		t.Fatalf("Scan should pass through without a manager, got %q", got.String())
	}
}

func TestEncryptedStringEmptyAndNil(t *testing.T) {
	withTestFieldEncryption(t)

	v, err := EncryptedString("").Value()
	if err != nil {
		t.Fatalf("Value(\"\"): %v", err)
	}
	if v.(string) != "" {
		t.Fatalf("empty string must stay empty, got %v", v)
	}

	var got EncryptedString
	if err := got.Scan(nil); err != nil {
		t.Fatalf("Scan(nil): %v", err)
	}
	if got.String() != "" {
		t.Fatalf("Scan(nil) must yield empty, got %q", got.String())
	}
}

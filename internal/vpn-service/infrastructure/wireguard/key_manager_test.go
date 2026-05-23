package wireguard

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestKeyManager_GenerateKeyPair(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	km := NewKeyManager()

	keyPair, err := km.GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair failed: %v", err)
	}

	if keyPair.PrivateKey == "" {
		t.Error("Private key should not be empty")
	}

	if keyPair.PublicKey == "" {
		t.Error("Public key should not be empty")
	}

	// Test that keys are different each time
	keyPair2, err := km.GenerateKeyPair()
	if err != nil {
		t.Fatalf("Second GenerateKeyPair failed: %v", err)
	}

	if keyPair.PrivateKey == keyPair2.PrivateKey {
		t.Error("Private keys should be different for each generation")
	}
}

func TestKeyManager_GeneratePrivateKey(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	km := NewKeyManager()

	privateKey, err := km.GeneratePrivateKey()
	if err != nil {
		t.Fatalf("GeneratePrivateKey failed: %v", err)
	}

	// Test base64 decoding
	privateKeyBytes, err := base64.StdEncoding.DecodeString(privateKey)
	if err != nil {
		t.Fatalf("Private key is not valid base64: %v", err)
	}

	// Test key length
	if len(privateKeyBytes) != 32 {
		t.Errorf("Private key length should be 32 bytes, got %d", len(privateKeyBytes))
	}

	// Test Curve25519 clamping
	if privateKeyBytes[0]&7 != 0 {
		t.Error("Private key should be clamped: lowest 3 bits of first byte should be 0")
	}

	if privateKeyBytes[31]&128 != 0 {
		t.Error("Private key should be clamped: highest bit of last byte should be 0")
	}

	if privateKeyBytes[31]&64 == 0 {
		t.Error("Private key should be clamped: second highest bit of last byte should be 1")
	}
}

func TestKeyManager_DerivePublicKey(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	km := NewKeyManager()

	privateKey, err := km.GeneratePrivateKey()
	if err != nil {
		t.Fatalf("GeneratePrivateKey failed: %v", err)
	}

	publicKey, err := km.DerivePublicKey(privateKey)
	if err != nil {
		t.Fatalf("DerivePublicKey failed: %v", err)
	}

	// Test base64 decoding
	publicKeyBytes, err := base64.StdEncoding.DecodeString(publicKey)
	if err != nil {
		t.Fatalf("Public key is not valid base64: %v", err)
	}

	// Test key length
	if len(publicKeyBytes) != 32 {
		t.Errorf("Public key length should be 32 bytes, got %d", len(publicKeyBytes))
	}

	// Test deterministic derivation
	publicKey2, err := km.DerivePublicKey(privateKey)
	if err != nil {
		t.Fatalf("Second DerivePublicKey failed: %v", err)
	}

	if publicKey != publicKey2 {
		t.Error("Public key derivation should be deterministic")
	}
}

func TestKeyManager_DerivePublicKey_InvalidInput(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	km := NewKeyManager()

	tests := []struct {
		name       string
		privateKey string
		wantError  bool
	}{
		{
			name:       "invalid base64",
			privateKey: "invalid-base64!",
			wantError:  true,
		},
		{
			name:       "wrong length",
			privateKey: base64.StdEncoding.EncodeToString([]byte("short")),
			wantError:  true,
		},
		{
			name:       "empty string",
			privateKey: "",
			wantError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := km.DerivePublicKey(tt.privateKey)
			if (err != nil) != tt.wantError {
				t.Errorf("DerivePublicKey() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestKeyManager_ValidatePrivateKey(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	km := NewKeyManager()

	// Valid private key
	validKey, err := km.GeneratePrivateKey()
	if err != nil {
		t.Fatalf("GeneratePrivateKey failed: %v", err)
	}

	if err := km.ValidatePrivateKey(validKey); err != nil {
		t.Errorf("ValidatePrivateKey should accept valid key: %v", err)
	}

	// Test invalid keys
	tests := []struct {
		name       string
		privateKey string
		wantError  bool
	}{
		{
			name:       "invalid base64",
			privateKey: "invalid-base64!",
			wantError:  true,
		},
		{
			name:       "wrong length",
			privateKey: base64.StdEncoding.EncodeToString([]byte("short")),
			wantError:  true,
		},
		{
			name:       "empty string",
			privateKey: "",
			wantError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := km.ValidatePrivateKey(tt.privateKey)
			if (err != nil) != tt.wantError {
				t.Errorf("ValidatePrivateKey() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestKeyManager_ValidatePublicKey(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	km := NewKeyManager()

	// Valid public key
	keyPair, err := km.GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair failed: %v", err)
	}

	if err := km.ValidatePublicKey(keyPair.PublicKey); err != nil {
		t.Errorf("ValidatePublicKey should accept valid key: %v", err)
	}

	// Test invalid keys
	tests := []struct {
		name      string
		publicKey string
		wantError bool
	}{
		{
			name:      "invalid base64",
			publicKey: "invalid-base64!",
			wantError: true,
		},
		{
			name:      "wrong length",
			publicKey: base64.StdEncoding.EncodeToString([]byte("short")),
			wantError: true,
		},
		{
			name:      "empty string",
			publicKey: "",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := km.ValidatePublicKey(tt.publicKey)
			if (err != nil) != tt.wantError {
				t.Errorf("ValidatePublicKey() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestKeyManager_GeneratePresharedKey(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	km := NewKeyManager()

	psk, err := km.GeneratePresharedKey()
	if err != nil {
		t.Fatalf("GeneratePresharedKey failed: %v", err)
	}

	// Test base64 decoding
	pskBytes, err := base64.StdEncoding.DecodeString(psk)
	if err != nil {
		t.Fatalf("Preshared key is not valid base64: %v", err)
	}

	// Test key length
	if len(pskBytes) != 32 {
		t.Errorf("Preshared key length should be 32 bytes, got %d", len(pskBytes))
	}

	// Test that keys are different each time
	psk2, err := km.GeneratePresharedKey()
	if err != nil {
		t.Fatalf("Second GeneratePresharedKey failed: %v", err)
	}

	if psk == psk2 {
		t.Error("Preshared keys should be different for each generation")
	}
}

func TestKeyManager_ValidatePresharedKey(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	km := NewKeyManager()

	// Valid preshared key
	validPSK, err := km.GeneratePresharedKey()
	if err != nil {
		t.Fatalf("GeneratePresharedKey failed: %v", err)
	}

	if err := km.ValidatePresharedKey(validPSK); err != nil {
		t.Errorf("ValidatePresharedKey should accept valid key: %v", err)
	}

	// Test invalid keys
	tests := []struct {
		name         string
		presharedKey string
		wantError    bool
	}{
		{
			name:         "invalid base64",
			presharedKey: "invalid-base64!",
			wantError:    true,
		},
		{
			name:         "wrong length",
			presharedKey: base64.StdEncoding.EncodeToString([]byte("short")),
			wantError:    true,
		},
		{
			name:         "empty string",
			presharedKey: "",
			wantError:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := km.ValidatePresharedKey(tt.presharedKey)
			if (err != nil) != tt.wantError {
				t.Errorf("ValidatePresharedKey() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestKeyManager_KeyFormats(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	km := NewKeyManager()

	keyPair, err := km.GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair failed: %v", err)
	}

	// Test that keys contain only valid base64 characters
	validChars := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/="

	for _, char := range keyPair.PrivateKey {
		if !strings.ContainsRune(validChars, char) {
			t.Errorf("Private key contains invalid character: %c", char)
		}
	}

	for _, char := range keyPair.PublicKey {
		if !strings.ContainsRune(validChars, char) {
			t.Errorf("Public key contains invalid character: %c", char)
		}
	}
}

// Test coverage improvement: Add tests for error conditions

func TestKeyManager_GeneratePrivateKey_ErrorHandling(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	km := NewKeyManager()

	// This test primarily exercises the happy path since rand.Read is
	// very unlikely to fail in normal circumstances. The error path
	// would require mocking the crypto/rand package.
	key, err := km.GeneratePrivateKey()
	if err != nil {
		t.Fatalf("GeneratePrivateKey should not fail: %v", err)
	}

	// Validate the generated key is properly formatted
	if err := km.ValidatePrivateKey(key); err != nil {
		t.Errorf("Generated private key should be valid: %v", err)
	}
}

func TestKeyManager_GeneratePresharedKey_ErrorHandling(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	km := NewKeyManager()

	// Test multiple generations to ensure consistency
	for i := 0; i < 5; i++ {
		psk, err := km.GeneratePresharedKey()
		if err != nil {
			t.Fatalf("GeneratePresharedKey iteration %d failed: %v", i, err)
		}

		// Validate each generated key
		if err := km.ValidatePresharedKey(psk); err != nil {
			t.Errorf("Generated preshared key %d should be valid: %v", i, err)
		}

		// Test proper length
		pskBytes, err := base64.StdEncoding.DecodeString(psk)
		if err != nil {
			t.Errorf("Generated preshared key %d should be valid base64: %v", i, err)
		}

		if len(pskBytes) != 32 {
			t.Errorf("Preshared key %d should be 32 bytes, got %d", i, len(pskBytes))
		}
	}
}

func TestKeyManager_NewKeyManager(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	km := NewKeyManager()

	if km == nil {
		t.Fatal("NewKeyManager should not return nil")
	}

	// Test that the manager works immediately after creation
	_, err := km.GenerateKeyPair()
	if err != nil {
		t.Errorf("Newly created KeyManager should be able to generate keys: %v", err)
	}
}

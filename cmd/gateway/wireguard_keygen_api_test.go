package main

import (
	"strings"
	"testing"
)

// TestGenerateWireGuardPrivateKey verifies that generateWireGuardPrivateKey produces valid private keys
func TestGenerateWireGuardPrivateKey(t *testing.T) {
	privateKey, err := generateWireGuardPrivateKey()
	if err != nil {
		t.Fatalf("generateWireGuardPrivateKey failed: %v", err)
	}

	// Verify private key is not empty
	if privateKey == "" {
		t.Error("Private key should not be empty")
	}

	// Verify private key length (WireGuard keys are 44 characters base64)
	if len(privateKey) != 44 {
		t.Errorf("Expected private key length 44, got %d", len(privateKey))
	}

	// Verify private key ends with = (base64 padding)
	if !strings.HasSuffix(privateKey, "=") {
		t.Error("Private key should end with = (base64 padding)")
	}

	// Verify private key contains only valid base64 characters
	validChars := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/="
	for _, char := range privateKey {
		if !strings.ContainsRune(validChars, char) {
			t.Errorf("Private key contains invalid character: %c", char)
		}
	}
}

// TestGenerateWireGuardPrivateKeyUniqueness verifies that each call generates unique keys
func TestGenerateWireGuardPrivateKeyUniqueness(t *testing.T) {
	keys := make(map[string]bool)
	iterations := 10

	for i := 0; i < iterations; i++ {
		privateKey, err := generateWireGuardPrivateKey()
		if err != nil {
			t.Fatalf("generateWireGuardPrivateKey failed on iteration %d: %v", i, err)
		}

		if keys[privateKey] {
			t.Errorf("Duplicate private key generated: %s", privateKey)
		}
		keys[privateKey] = true
	}

	if len(keys) != iterations {
		t.Errorf("Expected %d unique keys, got %d", iterations, len(keys))
	}
}

// TestDeriveWireGuardPublicKey verifies that deriveWireGuardPublicKey produces valid public keys
func TestDeriveWireGuardPublicKey(t *testing.T) {
	// Generate a private key first
	privateKey, err := generateWireGuardPrivateKey()
	if err != nil {
		t.Fatalf("Failed to generate private key: %v", err)
	}

	// Derive public key
	publicKey, err := deriveWireGuardPublicKey(privateKey)
	if err != nil {
		t.Fatalf("deriveWireGuardPublicKey failed: %v", err)
	}

	// Verify public key is not empty
	if publicKey == "" {
		t.Error("Public key should not be empty")
	}

	// Verify public key length (WireGuard keys are 44 characters base64)
	if len(publicKey) != 44 {
		t.Errorf("Expected public key length 44, got %d", len(publicKey))
	}

	// Verify public key ends with = (base64 padding)
	if !strings.HasSuffix(publicKey, "=") {
		t.Error("Public key should end with = (base64 padding)")
	}

	// Verify public key is different from private key
	if publicKey == privateKey {
		t.Error("Public key should be different from private key")
	}
}

// TestDeriveWireGuardPublicKeyConsistency verifies that same private key always produces same public key
func TestDeriveWireGuardPublicKeyConsistency(t *testing.T) {
	// Generate a private key
	privateKey, err := generateWireGuardPrivateKey()
	if err != nil {
		t.Fatalf("Failed to generate private key: %v", err)
	}

	// Derive public key multiple times
	iterations := 5
	var firstPublicKey string

	for i := 0; i < iterations; i++ {
		publicKey, err := deriveWireGuardPublicKey(privateKey)
		if err != nil {
			t.Fatalf("deriveWireGuardPublicKey failed on iteration %d: %v", i, err)
		}

		if i == 0 {
			firstPublicKey = publicKey
		} else if publicKey != firstPublicKey {
			t.Errorf("Public key inconsistent: expected %s, got %s", firstPublicKey, publicKey)
		}
	}
}

// TestDeriveWireGuardPublicKeyInvalidInput verifies error handling for invalid private keys
func TestDeriveWireGuardPublicKeyInvalidInput(t *testing.T) {
	testCases := []struct {
		name       string
		privateKey string
	}{
		{
			name:       "Empty private key",
			privateKey: "",
		},
		{
			name:       "Invalid base64",
			privateKey: "not-valid-base64!@#$%",
		},
		{
			name:       "Wrong length",
			privateKey: "abc123",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := deriveWireGuardPublicKey(tc.privateKey)
			if err == nil {
				t.Error("Expected error for invalid private key, got nil")
			}
		})
	}
}

// TestGenerateWireGuardPresharedKey verifies that generateWireGuardPresharedKey produces valid preshared keys
func TestGenerateWireGuardPresharedKey(t *testing.T) {
	presharedKey, err := generateWireGuardPresharedKey()
	if err != nil {
		t.Fatalf("generateWireGuardPresharedKey failed: %v", err)
	}

	// Verify preshared key is not empty
	if presharedKey == "" {
		t.Error("Preshared key should not be empty")
	}

	// Verify preshared key length (WireGuard keys are 44 characters base64)
	if len(presharedKey) != 44 {
		t.Errorf("Expected preshared key length 44, got %d", len(presharedKey))
	}

	// Verify preshared key ends with = (base64 padding)
	if !strings.HasSuffix(presharedKey, "=") {
		t.Error("Preshared key should end with = (base64 padding)")
	}

	// Verify preshared key contains only valid base64 characters
	validChars := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/="
	for _, char := range presharedKey {
		if !strings.ContainsRune(validChars, char) {
			t.Errorf("Preshared key contains invalid character: %c", char)
		}
	}
}

// TestGenerateWireGuardPresharedKeyUniqueness verifies that each call generates unique preshared keys
func TestGenerateWireGuardPresharedKeyUniqueness(t *testing.T) {
	keys := make(map[string]bool)
	iterations := 10

	for i := 0; i < iterations; i++ {
		presharedKey, err := generateWireGuardPresharedKey()
		if err != nil {
			t.Fatalf("generateWireGuardPresharedKey failed on iteration %d: %v", i, err)
		}

		if keys[presharedKey] {
			t.Errorf("Duplicate preshared key generated: %s", presharedKey)
		}
		keys[presharedKey] = true
	}

	if len(keys) != iterations {
		t.Errorf("Expected %d unique keys, got %d", iterations, len(keys))
	}
}

// TestKeyGenerationPerformance benchmarks key generation functions
func BenchmarkGenerateWireGuardPrivateKey(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, err := generateWireGuardPrivateKey()
		if err != nil {
			b.Fatalf("generateWireGuardPrivateKey failed: %v", err)
		}
	}
}

func BenchmarkDeriveWireGuardPublicKey(b *testing.B) {
	// Generate a private key once
	privateKey, err := generateWireGuardPrivateKey()
	if err != nil {
		b.Fatalf("Failed to generate private key: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := deriveWireGuardPublicKey(privateKey)
		if err != nil {
			b.Fatalf("deriveWireGuardPublicKey failed: %v", err)
		}
	}
}

func BenchmarkGenerateWireGuardPresharedKey(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, err := generateWireGuardPresharedKey()
		if err != nil {
			b.Fatalf("generateWireGuardPresharedKey failed: %v", err)
		}
	}
}

// TestFullKeyPairGeneration tests the complete key pair generation workflow
func TestFullKeyPairGeneration(t *testing.T) {
	// Generate private key
	privateKey, err := generateWireGuardPrivateKey()
	if err != nil {
		t.Fatalf("Failed to generate private key: %v", err)
	}

	// Derive public key
	publicKey, err := deriveWireGuardPublicKey(privateKey)
	if err != nil {
		t.Fatalf("Failed to derive public key: %v", err)
	}

	// Generate preshared key
	presharedKey, err := generateWireGuardPresharedKey()
	if err != nil {
		t.Fatalf("Failed to generate preshared key: %v", err)
	}

	// Verify all keys are different
	if privateKey == publicKey {
		t.Error("Private and public keys should be different")
	}
	if privateKey == presharedKey {
		t.Error("Private and preshared keys should be different")
	}
	if publicKey == presharedKey {
		t.Error("Public and preshared keys should be different")
	}

	// Verify all keys have correct length
	if len(privateKey) != 44 || len(publicKey) != 44 || len(presharedKey) != 44 {
		t.Errorf("All keys should be 44 characters, got: private=%d, public=%d, preshared=%d",
			len(privateKey), len(publicKey), len(presharedKey))
	}
}

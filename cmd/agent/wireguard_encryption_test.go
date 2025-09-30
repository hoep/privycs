package main

import (
	"encoding/base64"
	"os"
	"testing"

	"github.com/hoep/privycs/cmd/agent/infrastructure/wireguard"
)

func TestWireGuardEncryptionService(t *testing.T) {
	t.Run("NewEncryptionService_hex_key", func(t *testing.T) {
		// 32 bytes hex key (64 hex chars)
		hexKey := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

		service, err := wireguard.NewEncryptionService(hexKey)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		if service == nil {
			t.Fatal("Expected service to be created")
		}
	})

	t.Run("NewEncryptionService_base64_key", func(t *testing.T) {
		// 32 bytes in base64
		key := make([]byte, 32)
		for i := range key {
			key[i] = byte(i)
		}
		base64Key := base64.StdEncoding.EncodeToString(key)

		service, err := wireguard.NewEncryptionService(base64Key)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		if service == nil {
			t.Fatal("Expected service to be created")
		}
	})

	t.Run("NewEncryptionService_invalid_key", func(t *testing.T) {
		tests := []struct {
			name string
			key  string
		}{
			{"empty_key", ""},
			{"short_key", "short"},
			{"invalid_base64", "invalid_base64_key!@#"},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				_, err := wireguard.NewEncryptionService(tt.key)
				if err == nil {
					t.Error("Expected error for invalid key")
				}
			})
		}
	})

	t.Run("EncryptKey_and_DecryptKey", func(t *testing.T) {
		hexKey := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
		service, err := wireguard.NewEncryptionService(hexKey)
		if err != nil {
			t.Fatalf("Failed to create service: %v", err)
		}

		testKey := "test_private_key_12345"

		encrypted, err := service.EncryptKey(testKey)
		if err != nil {
			t.Fatalf("Failed to encrypt key: %v", err)
		}
		if encrypted == "" {
			t.Fatal("Expected encrypted key to be non-empty")
		}

		decrypted, err := service.DecryptKey(encrypted)
		if err != nil {
			t.Fatalf("Failed to decrypt key: %v", err)
		}
		if decrypted != testKey {
			t.Errorf("Expected %s, got %s", testKey, decrypted)
		}
	})

	t.Run("EncryptKey_empty_key", func(t *testing.T) {
		hexKey := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
		service, err := wireguard.NewEncryptionService(hexKey)
		if err != nil {
			t.Fatalf("Failed to create service: %v", err)
		}

		encrypted, err := service.EncryptKey("")
		if err != nil {
			t.Fatalf("Expected no error for empty key, got %v", err)
		}
		if encrypted != "" {
			t.Error("Expected empty encrypted key for empty input")
		}
	})

	t.Run("DecryptKey_invalid_data", func(t *testing.T) {
		hexKey := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
		service, err := wireguard.NewEncryptionService(hexKey)
		if err != nil {
			t.Fatalf("Failed to create service: %v", err)
		}

		tests := []string{
			"invalid_base64",
			"dGVzdA==", // valid base64 but too short for GCM
		}

		for _, test := range tests {
			_, err := service.DecryptKey(test)
			if err == nil {
				t.Errorf("Expected error for invalid encrypted data: %s", test)
			}
		}
	})

	t.Run("ClearKey", func(t *testing.T) {
		hexKey := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
		service, err := wireguard.NewEncryptionService(hexKey)
		if err != nil {
			t.Fatalf("Failed to create service: %v", err)
		}

		key := "sensitive_key"
		service.ClearKey(&key)
		if key != "" {
			t.Error("Expected key to be cleared")
		}

		// Test with nil pointer
		service.ClearKey(nil)

		// Test with empty key
		emptyKey := ""
		service.ClearKey(&emptyKey)
	})
}

func TestNewEncryptionServiceFromEnv(t *testing.T) {
	t.Run("with_environment_variable", func(t *testing.T) {
		// Create valid base64 key
		key := make([]byte, 32)
		for i := range key {
			key[i] = byte(i)
		}
		base64Key := base64.StdEncoding.EncodeToString(key)

		os.Setenv("PRIVYCS_AGENT_ENCRYPTION_KEY", base64Key)
		defer os.Unsetenv("PRIVYCS_AGENT_ENCRYPTION_KEY")

		service, err := wireguard.NewEncryptionServiceFromEnv()
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		if service == nil {
			t.Fatal("Expected service to be created")
		}
	})

	t.Run("without_environment_variable", func(t *testing.T) {
		os.Unsetenv("PRIVYCS_AGENT_ENCRYPTION_KEY")

		_, err := wireguard.NewEncryptionServiceFromEnv()
		if err == nil {
			t.Error("Expected error when environment variable not set")
		}
	})
}

func TestEncryptionServiceIntegration(t *testing.T) {
	t.Run("multiple_encryptions_different_results", func(t *testing.T) {
		hexKey := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
		service, err := wireguard.NewEncryptionService(hexKey)
		if err != nil {
			t.Fatalf("Failed to create service: %v", err)
		}

		testKey := "consistent_test_key"

		encrypted1, err := service.EncryptKey(testKey)
		if err != nil {
			t.Fatalf("Failed to encrypt first time: %v", err)
		}

		encrypted2, err := service.EncryptKey(testKey)
		if err != nil {
			t.Fatalf("Failed to encrypt second time: %v", err)
		}

		// Should be different due to random nonces
		if encrypted1 == encrypted2 {
			t.Error("Expected different encrypted values due to random nonces")
		}

		// But both should decrypt to same value
		decrypted1, err := service.DecryptKey(encrypted1)
		if err != nil {
			t.Fatalf("Failed to decrypt first: %v", err)
		}

		decrypted2, err := service.DecryptKey(encrypted2)
		if err != nil {
			t.Fatalf("Failed to decrypt second: %v", err)
		}

		if decrypted1 != testKey || decrypted2 != testKey {
			t.Error("Both decryptions should match original key")
		}
	})
}

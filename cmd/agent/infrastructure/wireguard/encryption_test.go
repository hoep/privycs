package wireguard

import (
	"encoding/base64"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewEncryptionService(t *testing.T) {
	tests := []struct {
		name          string
		encryptionKey string
		expectError   bool
		errorContains string
	}{
		{
			name:          "valid hex key",
			encryptionKey: "1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
			expectError:   false,
		},
		{
			name:          "valid base64 key",
			encryptionKey: base64.StdEncoding.EncodeToString(make([]byte, 32)),
			expectError:   false,
		},
		{
			name:          "empty key",
			encryptionKey: "",
			expectError:   true,
			errorContains: "encryption key not provided",
		},
		{
			name:          "invalid hex key - too short",
			encryptionKey: "1234567890abcdef",
			expectError:   true,
			errorContains: "encryption key must be 32 bytes",
		},
		{
			name:          "invalid base64",
			encryptionKey: "invalid-base64!!!",
			expectError:   true,
			errorContains: "invalid encryption key format",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, err := NewEncryptionService(tt.encryptionKey)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, service)
				if tt.errorContains != "" {
					assert.Contains(t, err.Error(), tt.errorContains)
				}
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, service)
				assert.Equal(t, 32, len(service.masterKey))
			}
		})
	}
}

func TestNewEncryptionServiceFromEnv(t *testing.T) {
	// Save original env var
	originalKey := os.Getenv("PRIVYCS_AGENT_ENCRYPTION_KEY")
	defer os.Setenv("PRIVYCS_AGENT_ENCRYPTION_KEY", originalKey)

	t.Run("valid environment key", func(t *testing.T) {
		testKey := base64.StdEncoding.EncodeToString(make([]byte, 32))
		os.Setenv("PRIVYCS_AGENT_ENCRYPTION_KEY", testKey)

		service, err := NewEncryptionServiceFromEnv()
		assert.NoError(t, err)
		assert.NotNil(t, service)
	})

	t.Run("missing environment key", func(t *testing.T) {
		os.Unsetenv("PRIVYCS_AGENT_ENCRYPTION_KEY")

		service, err := NewEncryptionServiceFromEnv()
		assert.Error(t, err)
		assert.Nil(t, service)
		assert.Contains(t, err.Error(), "environment variable not set")
	})

	t.Run("invalid environment key", func(t *testing.T) {
		os.Setenv("PRIVYCS_AGENT_ENCRYPTION_KEY", "invalid-base64")

		service, err := NewEncryptionServiceFromEnv()
		assert.Error(t, err)
		assert.Nil(t, service)
	})
}

func TestEncryptDecryptKey(t *testing.T) {
	// Create encryption service with known key
	hexKey := "1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef"
	service, err := NewEncryptionService(hexKey)
	require.NoError(t, err)

	testCases := []struct {
		name     string
		plainKey string
	}{
		{
			name:     "WireGuard private key",
			plainKey: "YB6P6U1E1BcC1o+9Z1Z2gf1r2b3c4d5e6f7g8h9i0j1k=",
		},
		{
			name:     "Short key",
			plainKey: "test123",
		},
		{
			name:     "Empty key",
			plainKey: "",
		},
		{
			name:     "Long key with special chars",
			plainKey: "this-is-a-very-long-key-with-special-chars-!@#$%^&*()",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Test encryption
			encrypted, err := service.EncryptKey(tc.plainKey)
			assert.NoError(t, err)

			// For empty key, encrypted may still be empty base64 but should not error
			if tc.plainKey != "" {
				assert.NotEmpty(t, encrypted)
				assert.NotEqual(t, tc.plainKey, encrypted)
			}

			// Test decryption
			decrypted, err := service.DecryptKey(encrypted)
			assert.NoError(t, err)
			assert.Equal(t, tc.plainKey, decrypted)
		})
	}
}

func TestEncryptKeyErrors(t *testing.T) {
	service, err := NewEncryptionService("1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef")
	require.NoError(t, err)

	// Test encryption of very large data (should still work)
	largeKey := string(make([]byte, 10000))
	encrypted, err := service.EncryptKey(largeKey)
	assert.NoError(t, err)
	assert.NotEmpty(t, encrypted)

	decrypted, err := service.DecryptKey(encrypted)
	assert.NoError(t, err)
	assert.Equal(t, largeKey, decrypted)
}

func TestDecryptKeyErrors(t *testing.T) {
	service, err := NewEncryptionService("1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef")
	require.NoError(t, err)

	testCases := []struct {
		name          string
		encryptedKey  string
		errorContains string
	}{
		{
			name:          "invalid base64",
			encryptedKey:  "invalid-base64!!!",
			errorContains: "failed to decode encrypted key",
		},
		{
			name:          "too short data",
			encryptedKey:  base64.StdEncoding.EncodeToString([]byte("short")),
			errorContains: "ciphertext too short",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			decrypted, err := service.DecryptKey(tc.encryptedKey)
			assert.Error(t, err)
			assert.Empty(t, decrypted)
			assert.Contains(t, err.Error(), tc.errorContains)
		})
	}
}

func TestClearKey(t *testing.T) {
	service, err := NewEncryptionService("1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef")
	require.NoError(t, err)

	testKey := "sensitive-key-to-clear"

	// Test clearing a normal string
	service.ClearKey(&testKey)
	// Note: testKey will be modified by ClearKey (overwritten with random data)

	// Test clearing nil pointer
	service.ClearKey(nil)
	// Should not panic

	// Test clearing empty string
	emptyKey := ""
	service.ClearKey(&emptyKey)
	// Should not panic
}

func TestEncryptionServiceEdgeCases(t *testing.T) {
	t.Run("multiple encrypt/decrypt cycles", func(t *testing.T) {
		service, err := NewEncryptionService("1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef")
		require.NoError(t, err)

		originalKey := "test-key-for-multiple-cycles"

		// Multiple encryption rounds should produce different results
		encrypted1, err := service.EncryptKey(originalKey)
		assert.NoError(t, err)

		encrypted2, err := service.EncryptKey(originalKey)
		assert.NoError(t, err)

		// Encrypted values should be different (due to random nonce)
		assert.NotEqual(t, encrypted1, encrypted2)

		// But both should decrypt to the same original
		decrypted1, err := service.DecryptKey(encrypted1)
		assert.NoError(t, err)
		assert.Equal(t, originalKey, decrypted1)

		decrypted2, err := service.DecryptKey(encrypted2)
		assert.NoError(t, err)
		assert.Equal(t, originalKey, decrypted2)
	})

	t.Run("service reuse after ClearKey", func(t *testing.T) {
		service, err := NewEncryptionService("1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef")
		require.NoError(t, err)

		testKey := "test-key"

		// Encrypt before clear
		encrypted, err := service.EncryptKey(testKey)
		assert.NoError(t, err)

		// Clear key (note: ClearKey clears string content, not the service's master key)
		testClearKey := "key-to-clear"
		service.ClearKey(&testClearKey)

		// Service should still work normally after clearing a string
		// (ClearKey affects string parameters, not the service itself)
		encryptedAfterClear, err := service.EncryptKey(testKey)
		assert.NoError(t, err)

		// Should be able to decrypt both
		decrypted1, err := service.DecryptKey(encrypted)
		assert.NoError(t, err)
		assert.Equal(t, testKey, decrypted1)

		decrypted2, err := service.DecryptKey(encryptedAfterClear)
		assert.NoError(t, err)
		assert.Equal(t, testKey, decrypted2)
	})
}

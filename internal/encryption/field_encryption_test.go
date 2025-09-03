package encryption

import (
	"crypto/rand"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestKeyManager_GenerateKey(t *testing.T) {
	km := NewKeyManager("/tmp/test.key")

	key, err := km.GenerateKey()
	require.NoError(t, err)
	assert.Len(t, key, KeySize, "Key should be 32 bytes (256 bits)")

	// Generate another key and ensure they're different
	key2, err := km.GenerateKey()
	require.NoError(t, err)
	assert.NotEqual(t, key, key2, "Generated keys should be different")
}

func TestKeyManager_SaveAndLoadKey(t *testing.T) {
	tempDir := t.TempDir()
	keyPath := filepath.Join(tempDir, "test.key")

	km := NewKeyManager(keyPath)

	// Generate and save key
	originalKey, err := km.GenerateKey()
	require.NoError(t, err)

	err = km.SaveKey(originalKey)
	require.NoError(t, err)

	// Load key and verify
	loadedKey, err := km.LoadKey()
	require.NoError(t, err)
	assert.Equal(t, originalKey, loadedKey)

	// Verify file permissions
	info, err := os.Stat(keyPath)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0600), info.Mode().Perm())
}

func TestFieldEncryption_EncryptDecrypt(t *testing.T) {
	// Setup encryption
	key := make([]byte, KeySize)
	rand.Read(key)
	fe, err := NewFieldEncryption(key)
	require.NoError(t, err)

	testCases := []struct {
		name      string
		plaintext string
	}{
		{"empty string", ""},
		{"short string", "hello"},
		{"long string", "This is a very long string with special characters"},
		{"unicode", "Security Test 测试"},
		{"email", "user@example.com"},
		{"sensitive data", "password123"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Encrypt
			encryptedField, err := fe.Encrypt(tc.plaintext)
			require.NoError(t, err)

			if tc.plaintext == "" {
				// Empty strings result in empty encrypted field
				assert.Equal(t, "", encryptedField.Data)
				return
			}

			// Verify encrypted field structure
			assert.NotEmpty(t, encryptedField.Data)
			assert.NotEmpty(t, encryptedField.Nonce)
			assert.NotEmpty(t, encryptedField.Salt)

			// Decrypt
			decrypted, err := fe.Decrypt(encryptedField)
			require.NoError(t, err)
			assert.Equal(t, tc.plaintext, decrypted)
		})
	}
}

func TestFieldEncryption_EncryptSensitiveFields(t *testing.T) {
	key := make([]byte, KeySize)
	rand.Read(key)
	fe, err := NewFieldEncryption(key)
	require.NoError(t, err)

	sensitive := map[string]string{
		"email":    "user@example.com",
		"password": "secret123",
		"phone":    "+1-555-123-4567",
	}

	// Encrypt all fields
	encrypted, err := fe.EncryptSensitiveFields(sensitive)
	require.NoError(t, err)
	assert.Len(t, encrypted, len(sensitive))

	// Decrypt all fields
	decrypted, err := fe.DecryptSensitiveFields(encrypted)
	require.NoError(t, err)

	// Verify all fields match
	for key, originalValue := range sensitive {
		assert.Equal(t, originalValue, decrypted[key])
	}
}

func TestValidateEncryptedField(t *testing.T) {
	testCases := []struct {
		name        string
		field       *EncryptedField
		expectError bool
		errorText   string
	}{
		{
			name:        "nil field",
			field:       nil,
			expectError: true,
			errorText:   "cannot be nil",
		},
		{
			name: "empty field",
			field: &EncryptedField{
				Data:  "",
				Nonce: "",
				Salt:  "",
			},
			expectError: false,
		},
		{
			name: "invalid base64 data",
			field: &EncryptedField{
				Data:  "invalid-base64",
				Nonce: "dGVzdA==",
				Salt:  "dGVzdA==",
			},
			expectError: true,
			errorText:   "invalid base64 encoded data",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateEncryptedField(tc.field)
			if tc.expectError {
				assert.Error(t, err)
				if tc.errorText != "" {
					assert.Contains(t, err.Error(), tc.errorText)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func BenchmarkFieldEncryption_Encrypt(b *testing.B) {
	key := make([]byte, KeySize)
	rand.Read(key)
	fe, _ := NewFieldEncryption(key)

	plaintext := "This is a test string for benchmarking encryption performance"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := fe.Encrypt(plaintext)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkFieldEncryption_Decrypt(b *testing.B) {
	key := make([]byte, KeySize)
	rand.Read(key)
	fe, _ := NewFieldEncryption(key)

	plaintext := "This is a test string for benchmarking decryption performance"
	encrypted, _ := fe.Encrypt(plaintext)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := fe.Decrypt(encrypted)
		if err != nil {
			b.Fatal(err)
		}
	}
}

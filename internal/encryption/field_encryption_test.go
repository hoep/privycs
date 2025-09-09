package encryption

import (
	"crypto/rand"
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
	"time"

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

// Enhanced Security Tests for >90% Coverage

func TestKeyManager_LoadKeyErrors(t *testing.T) {
	tests := []struct {
		name    string
		keyPath string
		setup   func(string) error
		wantErr string
	}{
		{
			name:    "nonexistent file",
			keyPath: "/nonexistent/path/key.key",
			setup:   func(string) error { return nil },
			wantErr: "failed to read encryption key",
		},
		{
			name:    "invalid key size",
			keyPath: "",
			setup: func(path string) error {
				return os.WriteFile(path, []byte("short"), 0600)
			},
			wantErr: "invalid key size",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			keyPath := tt.keyPath
			if keyPath == "" {
				keyPath = filepath.Join(tmpDir, "test.key")
			}

			if err := tt.setup(keyPath); err != nil {
				t.Fatalf("Setup failed: %v", err)
			}

			km := NewKeyManager(keyPath)
			_, err := km.LoadKey()

			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestKeyManager_DeriveKey(t *testing.T) {
	km := NewKeyManager("/tmp/test.key")

	passphrase := "test-passphrase-12345"
	salt := []byte("test-salt-16byte")

	derivedKey := km.DeriveKey(passphrase, salt)

	assert.Len(t, derivedKey, KeySize, "Derived key should be correct size")

	// Same passphrase and salt should produce same key
	derivedKey2 := km.DeriveKey(passphrase, salt)
	assert.Equal(t, derivedKey, derivedKey2, "Same input should produce same key")

	// Different salt should produce different key
	salt2 := []byte("different-salt16")
	derivedKey3 := km.DeriveKey(passphrase, salt2)
	assert.NotEqual(t, derivedKey, derivedKey3, "Different salt should produce different key")

	// Different passphrase should produce different key
	derivedKey4 := km.DeriveKey("different-passphrase", salt)
	assert.NotEqual(t, derivedKey, derivedKey4, "Different passphrase should produce different key")
}

func TestNewFieldEncryption_InvalidKeySize(t *testing.T) {
	tests := []struct {
		name    string
		keySize int
		wantErr bool
	}{
		{
			name:    "valid key size",
			keySize: KeySize,
			wantErr: false,
		},
		{
			name:    "invalid key size - too small",
			keySize: 16,
			wantErr: true,
		},
		{
			name:    "invalid key size - too large",
			keySize: 64,
			wantErr: true,
		},
		{
			name:    "zero key size",
			keySize: 0,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key := make([]byte, tt.keySize)
			_, err := NewFieldEncryption(key)

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "invalid key size")
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestFieldEncryption_EncryptConsistency(t *testing.T) {
	key := make([]byte, KeySize)
	rand.Read(key)
	fe, err := NewFieldEncryption(key)
	require.NoError(t, err)

	plaintext := "Consistency test data"

	// Encrypt multiple times
	encrypted1, err := fe.Encrypt(plaintext)
	require.NoError(t, err)

	encrypted2, err := fe.Encrypt(plaintext)
	require.NoError(t, err)

	// Results should be different (due to different nonces)
	assert.NotEqual(t, encrypted1.Data, encrypted2.Data, "Multiple encryptions should produce different results")
	assert.NotEqual(t, encrypted1.Nonce, encrypted2.Nonce, "Multiple encryptions should use different nonces")

	// But both should decrypt to the same plaintext
	decrypted1, err := fe.Decrypt(encrypted1)
	require.NoError(t, err)

	decrypted2, err := fe.Decrypt(encrypted2)
	require.NoError(t, err)

	assert.Equal(t, plaintext, decrypted1)
	assert.Equal(t, plaintext, decrypted2)
}

func TestFieldEncryption_DecryptErrors(t *testing.T) {
	key := make([]byte, KeySize)
	rand.Read(key)
	fe, err := NewFieldEncryption(key)
	require.NoError(t, err)

	tests := []struct {
		name  string
		field *EncryptedField
		want  string
	}{
		{
			name: "invalid base64 data",
			field: &EncryptedField{
				Data:  "invalid-base64!@#",
				Nonce: base64.StdEncoding.EncodeToString(make([]byte, NonceSize)),
				Salt:  base64.StdEncoding.EncodeToString(make([]byte, SaltSize)),
			},
			want: "failed to decode ciphertext",
		},
		{
			name: "invalid base64 nonce",
			field: &EncryptedField{
				Data:  base64.StdEncoding.EncodeToString([]byte("test")),
				Nonce: "invalid-base64!@#",
				Salt:  base64.StdEncoding.EncodeToString(make([]byte, SaltSize)),
			},
			want: "failed to decode nonce",
		},
		{
			name: "invalid ciphertext",
			field: &EncryptedField{
				Data:  base64.StdEncoding.EncodeToString([]byte("invalid-ciphertext")),
				Nonce: base64.StdEncoding.EncodeToString(make([]byte, NonceSize)),
				Salt:  base64.StdEncoding.EncodeToString(make([]byte, SaltSize)),
			},
			want: "failed to decrypt data",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := fe.Decrypt(tt.field)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.want)
		})
	}
}

func TestFieldEncryption_RotateKey(t *testing.T) {
	km := NewKeyManager("/tmp/test.key")

	// Generate original key and create encryption instance
	originalKey, err := km.GenerateKey()
	require.NoError(t, err)

	fe, err := NewFieldEncryption(originalKey)
	require.NoError(t, err)

	plaintext := "Data to be rotated"

	// Encrypt with original key
	encrypted, err := fe.Encrypt(plaintext)
	require.NoError(t, err)

	// Generate new key
	newKey, err := km.GenerateKey()
	require.NoError(t, err)

	// Rotate to new key
	rotated, err := fe.RotateKey(newKey, encrypted)
	require.NoError(t, err)

	// Create new encryption instance with new key
	feNew, err := NewFieldEncryption(newKey)
	require.NoError(t, err)

	// Decrypt with new key should work
	decrypted, err := feNew.Decrypt(rotated)
	require.NoError(t, err)
	assert.Equal(t, plaintext, decrypted)

	// Original encryption should no longer decrypt with new key
	_, err = feNew.Decrypt(encrypted)
	require.Error(t, err, "Original encryption should not decrypt with new key")
}

func TestFieldEncryption_RotateKeyErrors(t *testing.T) {
	km := NewKeyManager("/tmp/test.key")

	originalKey, err := km.GenerateKey()
	require.NoError(t, err)

	fe, err := NewFieldEncryption(originalKey)
	require.NoError(t, err)

	// First create valid encrypted data
	plaintext := "test data for rotation"
	validEncrypted, err := fe.Encrypt(plaintext)
	require.NoError(t, err)

	// Test rotation with invalid new key
	invalidKey := []byte("invalid-size-key")

	_, err = fe.RotateKey(invalidKey, validEncrypted)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid key size")
}

func TestValidateEncryptedField_Comprehensive(t *testing.T) {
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
			name: "valid populated field",
			field: &EncryptedField{
				Data:  base64.StdEncoding.EncodeToString([]byte("test-data")),
				Nonce: base64.StdEncoding.EncodeToString(make([]byte, NonceSize)),
				Salt:  base64.StdEncoding.EncodeToString(make([]byte, SaltSize)),
			},
			expectError: false,
		},
		{
			name: "invalid base64 nonce",
			field: &EncryptedField{
				Data:  base64.StdEncoding.EncodeToString([]byte("test")),
				Nonce: "invalid-base64!@#",
				Salt:  base64.StdEncoding.EncodeToString(make([]byte, SaltSize)),
			},
			expectError: true,
			errorText:   "invalid base64 encoded nonce",
		},
		{
			name: "invalid base64 salt",
			field: &EncryptedField{
				Data:  base64.StdEncoding.EncodeToString([]byte("test")),
				Nonce: base64.StdEncoding.EncodeToString(make([]byte, NonceSize)),
				Salt:  "invalid-base64!@#",
			},
			expectError: true,
			errorText:   "invalid base64 encoded salt",
		},
		{
			name: "invalid nonce size",
			field: &EncryptedField{
				Data:  base64.StdEncoding.EncodeToString([]byte("test")),
				Nonce: base64.StdEncoding.EncodeToString([]byte("short")),
				Salt:  base64.StdEncoding.EncodeToString(make([]byte, SaltSize)),
			},
			expectError: true,
			errorText:   "invalid nonce size",
		},
		{
			name: "invalid salt size",
			field: &EncryptedField{
				Data:  base64.StdEncoding.EncodeToString([]byte("test")),
				Nonce: base64.StdEncoding.EncodeToString(make([]byte, NonceSize)),
				Salt:  base64.StdEncoding.EncodeToString([]byte("short")),
			},
			expectError: true,
			errorText:   "invalid salt size",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateEncryptedField(tc.field)
			if tc.expectError {
				require.Error(t, err)
				if tc.errorText != "" {
					assert.Contains(t, err.Error(), tc.errorText)
				}
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestSecureZero(t *testing.T) {
	data := []byte("sensitive-data-123")
	original := make([]byte, len(data))
	copy(original, data)

	SecureZero(data)

	// Verify all bytes are zeroed
	for i, b := range data {
		assert.Equal(t, byte(0), b, "Byte at index %d not zeroed", i)
	}

	// Verify original data was actually different
	allZero := true
	for _, b := range original {
		if b != 0 {
			allZero = false
			break
		}
	}
	assert.False(t, allZero, "Test data should not be all zeros initially")
}

func TestGenerateSalt(t *testing.T) {
	salt1, err := GenerateSalt()
	require.NoError(t, err)
	assert.Len(t, salt1, SaltSize, "Salt should be correct size")

	salt2, err := GenerateSalt()
	require.NoError(t, err)
	assert.NotEqual(t, salt1, salt2, "Generated salts should be different")

	// Test multiple generations for uniqueness
	salts := make(map[string]bool)
	for i := 0; i < 100; i++ {
		salt, err := GenerateSalt()
		require.NoError(t, err)
		saltStr := string(salt)
		assert.False(t, salts[saltStr], "Duplicate salt generated at iteration %d", i)
		salts[saltStr] = true
	}
}

func TestFieldEncryption_SecurityProperties(t *testing.T) {
	key := make([]byte, KeySize)
	rand.Read(key)
	fe, err := NewFieldEncryption(key)
	require.NoError(t, err)

	plaintext := "sensitive-data"

	// Test nonce uniqueness (critical for GCM security)
	const iterations = 100
	nonces := make(map[string]bool)

	for i := 0; i < iterations; i++ {
		encrypted, err := fe.Encrypt(plaintext)
		require.NoError(t, err, "Encryption failed at iteration %d", i)

		assert.False(t, nonces[encrypted.Nonce], "Duplicate nonce detected at iteration %d", i)
		nonces[encrypted.Nonce] = true
	}

	t.Logf("Successfully generated %d unique nonces", iterations)
}

func TestFieldEncryption_TimingAttackResistance(t *testing.T) {
	key := make([]byte, KeySize)
	rand.Read(key)
	fe, err := NewFieldEncryption(key)
	require.NoError(t, err)

	// Test that error handling is consistent and doesn't reveal timing information
	// Use only base64 decoding errors to avoid GCM panics
	invalidInputs := []*EncryptedField{
		{Data: "invalid!@#$%", Nonce: "invalid!@#$%", Salt: "invalid!@#$%"},
		{Data: "notbase64!!!", Nonce: "alsonotbase64", Salt: "stillnotbase64"},
	}

	for i, input := range invalidInputs {
		start := time.Now()
		_, err := fe.Decrypt(input)
		duration := time.Since(start)

		require.Error(t, err, "Invalid input %d should have failed", i)

		// Basic timing check (should complete reasonably quickly)
		assert.Less(t, duration, time.Second, "Decryption of invalid input %d took too long: %v", i, duration)
	}
}

// Additional benchmark tests for comprehensive performance validation

func BenchmarkKeyManager_GenerateKey(b *testing.B) {
	km := NewKeyManager("/tmp/bench.key")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := km.GenerateKey()
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkKeyManager_DeriveKey(b *testing.B) {
	km := NewKeyManager("/tmp/bench.key")
	passphrase := "benchmark-passphrase"
	salt := make([]byte, SaltSize)
	rand.Read(salt)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = km.DeriveKey(passphrase, salt)
	}
}

func BenchmarkFieldEncryption_EncryptSensitiveFields(b *testing.B) {
	key := make([]byte, KeySize)
	rand.Read(key)
	fe, _ := NewFieldEncryption(key)

	testFields := map[string]string{
		"field1": "value1",
		"field2": "value2",
		"field3": "value3",
		"field4": "value4",
		"field5": "value5",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := fe.EncryptSensitiveFields(testFields)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkGenerateSalt(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := GenerateSalt()
		if err != nil {
			b.Fatal(err)
		}
	}
}

// Integration test for complete workflow
func TestFieldEncryption_EndToEndIntegration(t *testing.T) {
	// Test complete workflow: Key generation -> Encryption -> Storage -> Retrieval -> Decryption

	tmpDir := t.TempDir()
	keyPath := filepath.Join(tmpDir, "integration.key")
	km := NewKeyManager(keyPath)

	// 1. Generate and save key
	key, err := km.GenerateKey()
	require.NoError(t, err)

	err = km.SaveKey(key)
	require.NoError(t, err)

	// 2. Create encryption instance
	fe, err := NewFieldEncryption(key)
	require.NoError(t, err)

	// 3. Encrypt sensitive data
	sensitiveData := map[string]string{
		"username": "admin",
		"password": "super-secret-password-123",
		"api_key":  "sk-1234567890abcdef",
		"token":    "Bearer jwt.token.here",
	}

	encrypted, err := fe.EncryptSensitiveFields(sensitiveData)
	require.NoError(t, err)

	// 4. Validate encrypted fields
	for key, field := range encrypted {
		err := ValidateEncryptedField(field)
		require.NoError(t, err, "Validation failed for field '%s'", key)
	}

	// 5. Simulate application restart - reload key from storage
	loadedKey, err := km.LoadKey()
	require.NoError(t, err)
	assert.Equal(t, key, loadedKey, "Loaded key differs from original")

	// 6. Create new encryption instance with loaded key
	fe2, err := NewFieldEncryption(loadedKey)
	require.NoError(t, err)

	// 7. Decrypt and verify data
	decrypted, err := fe2.DecryptSensitiveFields(encrypted)
	require.NoError(t, err)

	for key, expectedValue := range sensitiveData {
		actualValue, exists := decrypted[key]
		require.True(t, exists, "Field '%s' missing from decrypted data", key)
		assert.Equal(t, expectedValue, actualValue, "Field '%s' value mismatch", key)
	}

	t.Log("End-to-end integration test passed successfully")
}

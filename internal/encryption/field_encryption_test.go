package encryption

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestKeyManager_GenerateKey(t *testing.T) {
	tempDir := t.TempDir()
	km := NewKeyManager(filepath.Join(tempDir, "test_key"))
	
	key, err := km.GenerateKey()
	require.NoError(t, err)
	assert.Len(t, key, KeySize)
	
	// Test that generated keys are different
	key2, err := km.GenerateKey()
	require.NoError(t, err)
	assert.NotEqual(t, key, key2)
}

func TestKeyManager_SaveAndLoadKey(t *testing.T) {
	tempDir := t.TempDir()
	keyPath := filepath.Join(tempDir, "encryption.key")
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

func TestKeyManager_DeriveKey(t *testing.T) {
	tempDir := t.TempDir()
	km := NewKeyManager(filepath.Join(tempDir, "test_key"))
	
	// Generate dynamic test passphrase and salt
	passphrase := fmt.Sprintf("test_passphrase_%d", time.Now().UnixNano())
	salt := make([]byte, 16)
	_, err := rand.Read(salt)
	require.NoError(t, err)
	
	key1 := km.DeriveKey(passphrase, salt)
	key2 := km.DeriveKey(passphrase, salt)
	
	assert.Len(t, key1, KeySize)
	assert.Equal(t, key1, key2) // Same input should produce same key
	
	// Different salt should produce different key
	salt2 := make([]byte, 16)
	_, err = rand.Read(salt2)
	require.NoError(t, err)
	key3 := km.DeriveKey(passphrase, salt2)
	assert.NotEqual(t, key1, key3)
}

func TestNewFieldEncryption(t *testing.T) {
	// Valid key
	key := make([]byte, KeySize)
	_, err := rand.Read(key)
	require.NoError(t, err)
	
	fe, err := NewFieldEncryption(key)
	require.NoError(t, err)
	assert.NotNil(t, fe)
	
	// Invalid key size
	invalidKey := make([]byte, 16) // Wrong size
	_, err = NewFieldEncryption(invalidKey)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid key size")
}

func TestFieldEncryption_EncryptDecrypt(t *testing.T) {
	// Setup
	key := make([]byte, KeySize)
	_, err := rand.Read(key)
	require.NoError(t, err)
	
	fe, err := NewFieldEncryption(key)
	require.NoError(t, err)
	
	// Generate dynamic test data
	testID := fmt.Sprintf("%d", time.Now().UnixNano())
	testCases := []struct {
		name      string
		plaintext string
	}{
		{"Simple text", fmt.Sprintf("simple_%s", testID)},
		{"Empty string", ""},
		{"Unicode text", fmt.Sprintf("unicode_%s_世界", testID)},
		{"Long text", fmt.Sprintf("long_text_%s_%s", testID, strings.Repeat("a", 100))},
		{"Special characters", fmt.Sprintf("special_%s_!@#$", testID)},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Encrypt
			encrypted, err := fe.Encrypt(tc.plaintext)
			require.NoError(t, err)
			
			if tc.plaintext == "" {
				assert.Empty(t, encrypted.Data)
				assert.Empty(t, encrypted.Nonce)
				assert.Empty(t, encrypted.Salt)
				return
			}
			
			assert.NotEmpty(t, encrypted.Data)
			assert.NotEmpty(t, encrypted.Nonce)
			assert.NotEmpty(t, encrypted.Salt)
			assert.NotEqual(t, tc.plaintext, encrypted.Data)
			
			// Decrypt
			decrypted, err := fe.Decrypt(encrypted)
			require.NoError(t, err)
			assert.Equal(t, tc.plaintext, decrypted)
		})
	}
}

func TestFieldEncryption_EncryptDecryptMultipleFields(t *testing.T) {
	// Setup
	key := make([]byte, KeySize)
	_, err := rand.Read(key)
	require.NoError(t, err)
	
	fe, err := NewFieldEncryption(key)
	require.NoError(t, err)
	
	// Test data - generate dynamic values
	testID := fmt.Sprintf("%d", time.Now().UnixNano())
	fields := map[string]string{
		"email":       fmt.Sprintf("user%s@example.com", testID),
		"ssn":         fmt.Sprintf("123-45-%s", testID[len(testID)-4:]),
		"credit_card": fmt.Sprintf("4532-1234-5678-%s", testID[len(testID)-4:]),
		"api_key":     fmt.Sprintf("sk_%s_%s", testID[len(testID)-8:], testID[len(testID)-16:len(testID)-8]),
	}
	
	// Encrypt all fields
	encrypted, err := fe.EncryptSensitiveFields(fields)
	require.NoError(t, err)
	assert.Len(t, encrypted, len(fields))
	
	// Verify each field is encrypted
	for key := range fields {
		assert.NotEmpty(t, encrypted[key].Data)
		assert.NotEmpty(t, encrypted[key].Nonce)
		assert.NotEmpty(t, encrypted[key].Salt)
	}
	
	// Decrypt all fields
	decrypted, err := fe.DecryptSensitiveFields(encrypted)
	require.NoError(t, err)
	assert.Equal(t, fields, decrypted)
}

func TestFieldEncryption_KeyRotation(t *testing.T) {
	// Setup with original key
	originalKey := make([]byte, KeySize)
	_, err := rand.Read(originalKey)
	require.NoError(t, err)
	
	fe, err := NewFieldEncryption(originalKey)
	require.NoError(t, err)
	
	plaintext := fmt.Sprintf("sensitive_data_%d", time.Now().UnixNano())
	
	// Encrypt with original key
	encrypted, err := fe.Encrypt(plaintext)
	require.NoError(t, err)
	
	// Generate new key
	newKey := make([]byte, KeySize)
	_, err = rand.Read(newKey)
	require.NoError(t, err)
	
	// Rotate key
	rotatedEncrypted, err := fe.RotateKey(newKey, encrypted)
	require.NoError(t, err)
	
	// Verify data encrypted with new key can be decrypted
	newFe, err := NewFieldEncryption(newKey)
	require.NoError(t, err)
	
	decrypted, err := newFe.Decrypt(rotatedEncrypted)
	require.NoError(t, err)
	assert.Equal(t, plaintext, decrypted)
	
	// Verify original encrypted data is different from rotated
	assert.NotEqual(t, encrypted.Data, rotatedEncrypted.Data)
	assert.NotEqual(t, encrypted.Nonce, rotatedEncrypted.Nonce)
}

func TestValidateEncryptedField(t *testing.T) {
	testCases := []struct {
		name        string
		field       *EncryptedField
		expectError bool
	}{
		{
			name:        "Nil field",
			field:       nil,
			expectError: true,
		},
		{
			name:        "Empty field",
			field:       &EncryptedField{},
			expectError: false,
		},
		{
			name: "Valid encrypted field",
			field: func() *EncryptedField {
				// Generate valid base64 data dynamically
				testData := make([]byte, 4)
				testNonce := make([]byte, 12)
				testSalt := make([]byte, 16)
				rand.Read(testData)
				rand.Read(testNonce)
				rand.Read(testSalt)
				return &EncryptedField{
					Data:  base64.StdEncoding.EncodeToString(testData),
					Nonce: base64.StdEncoding.EncodeToString(testNonce),
					Salt:  base64.StdEncoding.EncodeToString(testSalt),
				}
			}(),
			expectError: false,
		},
		{
			name: "Invalid base64 data",
			field: &EncryptedField{
				Data:  "invalid-base64!",
				Nonce: base64.StdEncoding.EncodeToString(make([]byte, 12)),
				Salt:  base64.StdEncoding.EncodeToString(make([]byte, 16)),
			},
			expectError: true,
		},
		{
			name: "Invalid base64 nonce",
			field: &EncryptedField{
				Data:  base64.StdEncoding.EncodeToString([]byte("test")),
				Nonce: "invalid-base64!",
				Salt:  base64.StdEncoding.EncodeToString(make([]byte, 16)),
			},
			expectError: true,
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateEncryptedField(tc.field)
			if tc.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestGenerateSalt(t *testing.T) {
	salt1, err := GenerateSalt()
	require.NoError(t, err)
	assert.Len(t, salt1, SaltSize)
	
	salt2, err := GenerateSalt()
	require.NoError(t, err)
	assert.Len(t, salt2, SaltSize)
	
	// Different calls should generate different salts
	assert.NotEqual(t, salt1, salt2)
}

func TestSecureZero(t *testing.T) {
	data := []byte(fmt.Sprintf("sensitive_data_%d", time.Now().UnixNano()))
	original := make([]byte, len(data))
	copy(original, data)
	
	SecureZero(data)
	
	// Verify data is zeroed
	for i, b := range data {
		assert.Zero(t, b, "byte at position %d should be zero", i)
	}
	
	// Verify original data was actually different
	assert.NotEqual(t, original, data)
}

func BenchmarkFieldEncryption_Encrypt(b *testing.B) {
	key := make([]byte, KeySize)
	rand.Read(key)
	
	fe, _ := NewFieldEncryption(key)
	plaintext := fmt.Sprintf("benchmark_data_%d_%d", time.Now().UnixNano(), time.Now().Unix())
	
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
	plaintext := fmt.Sprintf("benchmark_data_%d_%d", time.Now().UnixNano(), time.Now().Unix())
	encrypted, _ := fe.Encrypt(plaintext)
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := fe.Decrypt(encrypted)
		if err != nil {
			b.Fatal(err)
		}
	}
}
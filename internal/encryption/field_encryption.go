package encryption

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"golang.org/x/crypto/pbkdf2"
)

const (
	// AES-256-GCM key size
	KeySize = 32
	// GCM nonce size
	NonceSize = 12
	// PBKDF2 iteration count
	IterationCount = 100000
	// Salt size for key derivation
	SaltSize = 16
)

// FieldEncryption handles AES-256-GCM encryption for sensitive database fields
type FieldEncryption struct {
	gcm cipher.AEAD
}

// EncryptedField represents an encrypted database field
type EncryptedField struct {
	Data  string `json:"data"`  // Base64 encoded encrypted data
	Nonce string `json:"nonce"` // Base64 encoded nonce
	Salt  string `json:"salt"`  // Base64 encoded salt (for key derivation)
}

// KeyManager handles encryption keys with secure storage
type KeyManager struct {
	keyPath string
}

// NewKeyManager creates a new key manager with specified key storage path
func NewKeyManager(keyPath string) *KeyManager {
	return &KeyManager{
		keyPath: keyPath,
	}
}

// GenerateKey generates a new AES-256 encryption key
func (km *KeyManager) GenerateKey() ([]byte, error) {
	key := make([]byte, KeySize)
	if _, err := rand.Read(key); err != nil {
		return nil, fmt.Errorf("failed to generate encryption key: %w", err)
	}
	return key, nil
}

// SaveKey saves encryption key to secure file storage
func (km *KeyManager) SaveKey(key []byte) error {
	// Ensure key directory exists
	keyDir := filepath.Dir(km.keyPath)
	if err := os.MkdirAll(keyDir, 0700); err != nil {
		return fmt.Errorf("failed to create key directory: %w", err)
	}

	// Write key to file with restrictive permissions
	if err := os.WriteFile(km.keyPath, key, 0600); err != nil {
		return fmt.Errorf("failed to write encryption key: %w", err)
	}

	return nil
}

// LoadKey loads encryption key from secure file storage
func (km *KeyManager) LoadKey() ([]byte, error) {
	key, err := os.ReadFile(km.keyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read encryption key: %w", err)
	}

	if len(key) != KeySize {
		return nil, fmt.Errorf("invalid key size: expected %d bytes, got %d", KeySize, len(key))
	}

	return key, nil
}

// DeriveKey derives encryption key from passphrase and salt using PBKDF2
func (km *KeyManager) DeriveKey(passphrase string, salt []byte) []byte {
	return pbkdf2.Key([]byte(passphrase), salt, IterationCount, KeySize, sha256.New)
}

// NewFieldEncryption creates a new field encryption instance
func NewFieldEncryption(key []byte) (*FieldEncryption, error) {
	if len(key) != KeySize {
		return nil, fmt.Errorf("invalid key size: expected %d bytes, got %d", KeySize, len(key))
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create AES cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}

	return &FieldEncryption{
		gcm: gcm,
	}, nil
}

// Encrypt encrypts plaintext data using AES-256-GCM
func (fe *FieldEncryption) Encrypt(plaintext string) (*EncryptedField, error) {
	if plaintext == "" {
		return &EncryptedField{}, nil
	}

	// Generate random nonce
	nonce := make([]byte, NonceSize)
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("failed to generate nonce: %w", err)
	}

	// Generate random salt for additional security
	salt := make([]byte, SaltSize)
	if _, err := rand.Read(salt); err != nil {
		return nil, fmt.Errorf("failed to generate salt: %w", err)
	}

	// Encrypt the data
	// #nosec G407 - False positive: nonce is randomly generated above (line 124-127)
	ciphertext := fe.gcm.Seal(nil, nonce, []byte(plaintext), nil)

	return &EncryptedField{
		Data:  base64.StdEncoding.EncodeToString(ciphertext),
		Nonce: base64.StdEncoding.EncodeToString(nonce),
		Salt:  base64.StdEncoding.EncodeToString(salt),
	}, nil
}

// Decrypt decrypts encrypted field data using AES-256-GCM
func (fe *FieldEncryption) Decrypt(field *EncryptedField) (string, error) {
	if field.Data == "" {
		return "", nil
	}

	// Decode base64 encoded data
	ciphertext, err := base64.StdEncoding.DecodeString(field.Data)
	if err != nil {
		return "", fmt.Errorf("failed to decode ciphertext: %w", err)
	}

	nonce, err := base64.StdEncoding.DecodeString(field.Nonce)
	if err != nil {
		return "", fmt.Errorf("failed to decode nonce: %w", err)
	}

	// Decrypt the data
	plaintext, err := fe.gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("failed to decrypt data: %w", err)
	}

	return string(plaintext), nil
}

// EncryptSensitiveFields encrypts multiple sensitive fields in a map
func (fe *FieldEncryption) EncryptSensitiveFields(fields map[string]string) (map[string]*EncryptedField, error) {
	encrypted := make(map[string]*EncryptedField)

	for key, value := range fields {
		encryptedField, err := fe.Encrypt(value)
		if err != nil {
			return nil, fmt.Errorf("failed to encrypt field %s: %w", key, err)
		}
		encrypted[key] = encryptedField
	}

	return encrypted, nil
}

// DecryptSensitiveFields decrypts multiple encrypted fields
func (fe *FieldEncryption) DecryptSensitiveFields(fields map[string]*EncryptedField) (map[string]string, error) {
	decrypted := make(map[string]string)

	for key, value := range fields {
		plaintext, err := fe.Decrypt(value)
		if err != nil {
			return nil, fmt.Errorf("failed to decrypt field %s: %w", key, err)
		}
		decrypted[key] = plaintext
	}

	return decrypted, nil
}

// RotateKey rotates encryption key (re-encrypts all data with new key)
func (fe *FieldEncryption) RotateKey(newKey []byte, encryptedData *EncryptedField) (*EncryptedField, error) {
	// First decrypt with current key
	plaintext, err := fe.Decrypt(encryptedData)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt for key rotation: %w", err)
	}

	// Create new encryption instance with new key
	newEncryption, err := NewFieldEncryption(newKey)
	if err != nil {
		return nil, fmt.Errorf("failed to create new encryption instance: %w", err)
	}

	// Re-encrypt with new key
	return newEncryption.Encrypt(plaintext)
}

// ValidateEncryptedField validates encrypted field structure
func ValidateEncryptedField(field *EncryptedField) error {
	if field == nil {
		return fmt.Errorf("encrypted field cannot be nil")
	}

	if field.Data != "" {
		// Validate base64 encoding
		if _, err := base64.StdEncoding.DecodeString(field.Data); err != nil {
			return fmt.Errorf("invalid base64 encoded data: %w", err)
		}

		if _, err := base64.StdEncoding.DecodeString(field.Nonce); err != nil {
			return fmt.Errorf("invalid base64 encoded nonce: %w", err)
		}

		if _, err := base64.StdEncoding.DecodeString(field.Salt); err != nil {
			return fmt.Errorf("invalid base64 encoded salt: %w", err)
		}

		// Validate nonce size
		nonce, _ := base64.StdEncoding.DecodeString(field.Nonce)
		if len(nonce) != NonceSize {
			return fmt.Errorf("invalid nonce size: expected %d bytes, got %d", NonceSize, len(nonce))
		}

		// Validate salt size
		salt, _ := base64.StdEncoding.DecodeString(field.Salt)
		if len(salt) != SaltSize {
			return fmt.Errorf("invalid salt size: expected %d bytes, got %d", SaltSize, len(salt))
		}
	}

	return nil
}

// SecureZero securely zeros out sensitive data in memory
func SecureZero(data []byte) {
	for i := range data {
		data[i] = 0
	}
}

// GenerateSalt generates a cryptographically secure random salt
func GenerateSalt() ([]byte, error) {
	salt := make([]byte, SaltSize)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil, fmt.Errorf("failed to generate salt: %w", err)
	}
	return salt, nil
}

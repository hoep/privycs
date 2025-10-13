package wireguard

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"os"
)

// EncryptionService handles key encryption/decryption for WireGuard keys
type EncryptionService struct {
	masterKey []byte
}

// NewEncryptionService creates a new encryption service with dynamic key
func NewEncryptionService(encryptionKey string) (*EncryptionService, error) {
	if encryptionKey == "" {
		return nil, fmt.Errorf("encryption key not provided")
	}

	// Convert hex key to bytes (Gateway provides hex-encoded key)
	var masterKey []byte
	if len(encryptionKey) == 64 { // 32 bytes = 64 hex chars
		// Decode from hex
		masterKey = make([]byte, 32)
		for i := 0; i < 32; i++ {
			var b byte
			if _, err := fmt.Sscanf(encryptionKey[i*2:i*2+2], "%02x", &b); err != nil {
				return nil, fmt.Errorf("failed to decode hex encryption key at position %d: %w", i, err)
			}
			masterKey[i] = b
		}
	} else {
		// Try base64 decoding as fallback
		var err error
		masterKey, err = base64.StdEncoding.DecodeString(encryptionKey)
		if err != nil {
			return nil, fmt.Errorf("invalid encryption key format: %w", err)
		}
	}

	if len(masterKey) != 32 {
		return nil, fmt.Errorf("encryption key must be 32 bytes (256 bits), got %d bytes", len(masterKey))
	}

	return &EncryptionService{
		masterKey: masterKey,
	}, nil
}

// NewEncryptionServiceFromEnv creates encryption service from environment (legacy fallback)
func NewEncryptionServiceFromEnv() (*EncryptionService, error) {
	keyBase64 := os.Getenv("PRIVYCS_AGENT_ENCRYPTION_KEY")
	if keyBase64 == "" {
		return nil, fmt.Errorf("PRIVYCS_AGENT_ENCRYPTION_KEY environment variable not set")
	}

	return NewEncryptionService(keyBase64)
}

// EncryptKey encrypts a private or preshared key using AES-256-GCM
func (e *EncryptionService) EncryptKey(plainKey string) (string, error) {
	if plainKey == "" {
		return "", nil // Don't encrypt empty keys
	}

	block, err := aes.NewCipher(e.masterKey)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to create GCM: %w", err)
	}

	// Generate random nonce
	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("failed to generate nonce: %w", err)
	}

	// Encrypt the key
	ciphertext := gcm.Seal(nonce, nonce, []byte(plainKey), nil)

	// Return base64 encoded result
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// DecryptKey decrypts an encrypted key (for testing/verification only)
func (e *EncryptionService) DecryptKey(encryptedKey string) (string, error) {
	if encryptedKey == "" {
		return "", nil
	}

	ciphertext, err := base64.StdEncoding.DecodeString(encryptedKey)
	if err != nil {
		return "", fmt.Errorf("failed to decode encrypted key: %w", err)
	}

	block, err := aes.NewCipher(e.masterKey)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to create GCM: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return "", fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("failed to decrypt: %w", err)
	}

	return string(plaintext), nil
}

// ClearKey securely clears a key string from memory
func (e *EncryptionService) ClearKey(key *string) {
	if key == nil || *key == "" {
		return
	}

	// Overwrite with random data
	keyBytes := []byte(*key)
	if _, err := rand.Read(keyBytes); err != nil {
		// Log error but continue - this is a best-effort secure cleanup
		fmt.Fprintf(os.Stderr, "Warning: Failed to securely clear key from memory: %v\n", err)
	}
	*key = ""
}

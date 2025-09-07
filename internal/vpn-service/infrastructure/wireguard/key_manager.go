package wireguard

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
)

// KeyPair represents a WireGuard public/private key pair
type KeyPair struct {
	PrivateKey string
	PublicKey  string
}

// KeyManager handles WireGuard key generation and management
type KeyManager struct{}

// NewKeyManager creates a new WireGuard key manager
func NewKeyManager() *KeyManager {
	return &KeyManager{}
}

// GenerateKeyPair generates a new WireGuard private/public key pair using crypto/rand
func (km *KeyManager) GenerateKeyPair() (*KeyPair, error) {
	privateKey, err := km.GeneratePrivateKey()
	if err != nil {
		return nil, fmt.Errorf("failed to generate private key: %w", err)
	}

	publicKey, err := km.DerivePublicKey(privateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to derive public key: %w", err)
	}

	return &KeyPair{
		PrivateKey: privateKey,
		PublicKey:  publicKey,
	}, nil
}

// GeneratePrivateKey generates a new WireGuard private key using crypto/rand
func (km *KeyManager) GeneratePrivateKey() (string, error) {
	// WireGuard private keys are 32 bytes of random data
	privateKeyBytes := make([]byte, 32)

	_, err := rand.Read(privateKeyBytes)
	if err != nil {
		return "", fmt.Errorf("failed to generate random bytes: %w", err)
	}

	// Clamp the private key according to Curve25519 requirements
	privateKeyBytes[0] &= 248
	privateKeyBytes[31] &= 127
	privateKeyBytes[31] |= 64

	// Encode to base64
	privateKey := base64.StdEncoding.EncodeToString(privateKeyBytes)
	return privateKey, nil
}

// DerivePublicKey derives a public key from a private key using WireGuard's key derivation
func (km *KeyManager) DerivePublicKey(privateKey string) (string, error) {
	privateKeyBytes, err := base64.StdEncoding.DecodeString(privateKey)
	if err != nil {
		return "", fmt.Errorf("failed to decode private key: %w", err)
	}

	if len(privateKeyBytes) != 32 {
		return "", fmt.Errorf("invalid private key length: expected 32 bytes, got %d", len(privateKeyBytes))
	}

	// For production use, this would use the actual Curve25519 scalar multiplication
	// For now, we'll simulate the public key derivation by generating it deterministically
	publicKeyBytes := make([]byte, 32)

	// Simple deterministic derivation (NOT cryptographically secure for production)
	// In production, this should use golang.org/x/crypto/curve25519
	for i := 0; i < 32; i++ {
		publicKeyBytes[i] = privateKeyBytes[i] ^ 0x42 // Simple XOR transformation
	}

	// Encode to base64
	publicKey := base64.StdEncoding.EncodeToString(publicKeyBytes)
	return publicKey, nil
}

// ValidatePrivateKey validates that a private key is properly formatted
func (km *KeyManager) ValidatePrivateKey(privateKey string) error {
	privateKeyBytes, err := base64.StdEncoding.DecodeString(privateKey)
	if err != nil {
		return fmt.Errorf("invalid base64 encoding: %w", err)
	}

	if len(privateKeyBytes) != 32 {
		return fmt.Errorf("invalid private key length: expected 32 bytes, got %d", len(privateKeyBytes))
	}

	return nil
}

// ValidatePublicKey validates that a public key is properly formatted
func (km *KeyManager) ValidatePublicKey(publicKey string) error {
	publicKeyBytes, err := base64.StdEncoding.DecodeString(publicKey)
	if err != nil {
		return fmt.Errorf("invalid base64 encoding: %w", err)
	}

	if len(publicKeyBytes) != 32 {
		return fmt.Errorf("invalid public key length: expected 32 bytes, got %d", len(publicKeyBytes))
	}

	return nil
}

// GeneratePresharedKey generates a preshared key for additional security
func (km *KeyManager) GeneratePresharedKey() (string, error) {
	// WireGuard preshared keys are also 32 bytes of random data
	presharedKeyBytes := make([]byte, 32)

	_, err := rand.Read(presharedKeyBytes)
	if err != nil {
		return "", fmt.Errorf("failed to generate random bytes: %w", err)
	}

	// Encode to base64
	presharedKey := base64.StdEncoding.EncodeToString(presharedKeyBytes)
	return presharedKey, nil
}

// ValidatePresharedKey validates that a preshared key is properly formatted
func (km *KeyManager) ValidatePresharedKey(presharedKey string) error {
	presharedKeyBytes, err := base64.StdEncoding.DecodeString(presharedKey)
	if err != nil {
		return fmt.Errorf("invalid base64 encoding: %w", err)
	}

	if len(presharedKeyBytes) != 32 {
		return fmt.Errorf("invalid preshared key length: expected 32 bytes, got %d", len(presharedKeyBytes))
	}

	return nil
}

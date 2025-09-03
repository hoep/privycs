package repositories

import (
	"context"
	"crypto/rsa"
)

// KeyRepository defines interface for cryptographic key management
type KeyRepository interface {
	// LoadPrivateKey loads RSA private key from storage
	LoadPrivateKey(ctx context.Context, keyPath string) (*rsa.PrivateKey, error)

	// LoadPublicKey loads RSA public key from storage
	LoadPublicKey(ctx context.Context, keyPath string) (*rsa.PublicKey, error)

	// StorePrivateKey stores RSA private key to storage
	StorePrivateKey(ctx context.Context, keyPath string, privateKey *rsa.PrivateKey) error

	// StorePublicKey stores RSA public key to storage
	StorePublicKey(ctx context.Context, keyPath string, publicKey *rsa.PublicKey) error

	// GenerateKeyPair generates new RSA key pair
	GenerateKeyPair(ctx context.Context, bitSize int) (*rsa.PrivateKey, *rsa.PublicKey, error)

	// KeyExists checks if key files exist at given path
	KeyExists(ctx context.Context, keyPath string) (bool, error)

	// DeleteKeys removes key files from storage
	DeleteKeys(ctx context.Context, keyPath string) error
}

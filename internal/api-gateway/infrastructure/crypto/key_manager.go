package crypto

import (
	"context"
	"crypto/rsa"
	"fmt"

	"github.com/hoep/privycs/internal/api-gateway/domain/repositories"
	"github.com/hoep/privycs/internal/api-gateway/domain/services"
)

// keyManager implements KeyManager interface
type keyManager struct {
	keyRepo    repositories.KeyRepository
	keyPath    string
	privateKey *rsa.PrivateKey
	publicKey  *rsa.PublicKey
}

// NewKeyManager creates new key manager
func NewKeyManager(keyRepo repositories.KeyRepository, keyPath string) services.KeyManager {
	return &keyManager{
		keyRepo: keyRepo,
		keyPath: keyPath,
	}
}

// GetPrivateKey returns current private key
func (km *keyManager) GetPrivateKey(ctx context.Context) (*rsa.PrivateKey, error) {
	if km.privateKey == nil {
		if err := km.LoadKeys(ctx); err != nil {
			return nil, err
		}
	}
	return km.privateKey, nil
}

// GetPublicKey returns current public key
func (km *keyManager) GetPublicKey(ctx context.Context) (*rsa.PublicKey, error) {
	if km.publicKey == nil {
		if err := km.LoadKeys(ctx); err != nil {
			return nil, err
		}
	}
	return km.publicKey, nil
}

// LoadKeys loads existing keys or generates new ones
func (km *keyManager) LoadKeys(ctx context.Context) error {
	// Check if keys exist
	exists, err := km.keyRepo.KeyExists(ctx, km.keyPath)
	if err != nil {
		return fmt.Errorf("failed to check key existence: %w", err)
	}

	if !exists {
		return km.generateAndStoreKeys(ctx)
	}

	// Load existing keys
	privateKey, err := km.keyRepo.LoadPrivateKey(ctx, km.keyPath)
	if err != nil {
		return fmt.Errorf("failed to load private key: %w", err)
	}

	publicKey, err := km.keyRepo.LoadPublicKey(ctx, km.keyPath)
	if err != nil {
		return fmt.Errorf("failed to load public key: %w", err)
	}

	km.privateKey = privateKey
	km.publicKey = publicKey

	return nil
}

// RotateKeys generates new key pair and stores them
func (km *keyManager) RotateKeys(ctx context.Context) error {
	return km.generateAndStoreKeys(ctx)
}

// generateAndStoreKeys generates new RSA key pair and stores them
func (km *keyManager) generateAndStoreKeys(ctx context.Context) error {
	// Generate new key pair (4096 bits for enterprise security)
	privateKey, publicKey, err := km.keyRepo.GenerateKeyPair(ctx, 4096)
	if err != nil {
		return fmt.Errorf("failed to generate key pair: %w", err)
	}

	// Store private key
	if err := km.keyRepo.StorePrivateKey(ctx, km.keyPath, privateKey); err != nil {
		return fmt.Errorf("failed to store private key: %w", err)
	}

	// Store public key
	if err := km.keyRepo.StorePublicKey(ctx, km.keyPath, publicKey); err != nil {
		return fmt.Errorf("failed to store public key: %w", err)
	}

	km.privateKey = privateKey
	km.publicKey = publicKey

	return nil
}

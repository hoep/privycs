package persistence

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"

	"github.com/hoep/privycs/internal/api-gateway/domain/repositories"
)

// fileKeyRepository implements KeyRepository using filesystem storage
type fileKeyRepository struct{}

// NewFileKeyRepository creates new file-based key repository
func NewFileKeyRepository() repositories.KeyRepository {
	return &fileKeyRepository{}
}

// LoadPrivateKey loads RSA private key from filesystem
func (r *fileKeyRepository) LoadPrivateKey(ctx context.Context, keyPath string) (*rsa.PrivateKey, error) {
	privateKeyPath := filepath.Join(keyPath, "private.pem")
	data, err := os.ReadFile(privateKeyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read private key file: %w", err)
	}

	block, _ := pem.Decode(data)
	if block == nil {
		return nil, fmt.Errorf("failed to decode private key PEM")
	}

	privateKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key: %w", err)
	}

	return privateKey, nil
}

// LoadPublicKey loads RSA public key from filesystem
func (r *fileKeyRepository) LoadPublicKey(ctx context.Context, keyPath string) (*rsa.PublicKey, error) {
	publicKeyPath := filepath.Join(keyPath, "public.pem")
	data, err := os.ReadFile(publicKeyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read public key file: %w", err)
	}

	block, _ := pem.Decode(data)
	if block == nil {
		return nil, fmt.Errorf("failed to decode public key PEM")
	}

	publicKeyInterface, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse public key: %w", err)
	}

	publicKey, ok := publicKeyInterface.(*rsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("public key is not RSA")
	}

	return publicKey, nil
}

// StorePrivateKey stores RSA private key to filesystem
func (r *fileKeyRepository) StorePrivateKey(ctx context.Context, keyPath string, privateKey *rsa.PrivateKey) error {
	// Ensure directory exists with secure permissions
	if err := os.MkdirAll(keyPath, 0700); err != nil {
		return fmt.Errorf("failed to create key directory: %w", err)
	}

	// Marshal private key
	privateKeyBytes := x509.MarshalPKCS1PrivateKey(privateKey)
	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: privateKeyBytes,
	})

	// Write to file with secure permissions
	privateKeyPath := filepath.Join(keyPath, "private.pem")
	if err := os.WriteFile(privateKeyPath, privateKeyPEM, 0600); err != nil {
		return fmt.Errorf("failed to write private key: %w", err)
	}

	return nil
}

// StorePublicKey stores RSA public key to filesystem
func (r *fileKeyRepository) StorePublicKey(ctx context.Context, keyPath string, publicKey *rsa.PublicKey) error {
	// Ensure directory exists
	if err := os.MkdirAll(keyPath, 0700); err != nil {
		return fmt.Errorf("failed to create key directory: %w", err)
	}

	// Marshal public key
	publicKeyBytes, err := x509.MarshalPKIXPublicKey(publicKey)
	if err != nil {
		return fmt.Errorf("failed to marshal public key: %w", err)
	}

	publicKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: publicKeyBytes,
	})

	// Write to file
	publicKeyPath := filepath.Join(keyPath, "public.pem")
	if err := os.WriteFile(publicKeyPath, publicKeyPEM, 0644); err != nil {
		return fmt.Errorf("failed to write public key: %w", err)
	}

	return nil
}

// GenerateKeyPair generates new RSA key pair
func (r *fileKeyRepository) GenerateKeyPair(ctx context.Context, bitSize int) (*rsa.PrivateKey, *rsa.PublicKey, error) {
	privateKey, err := rsa.GenerateKey(rand.Reader, bitSize)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate RSA key: %w", err)
	}

	return privateKey, &privateKey.PublicKey, nil
}

// KeyExists checks if key files exist at given path
func (r *fileKeyRepository) KeyExists(ctx context.Context, keyPath string) (bool, error) {
	privateKeyPath := filepath.Join(keyPath, "private.pem")
	publicKeyPath := filepath.Join(keyPath, "public.pem")

	// Check if both key files exist
	if _, err := os.Stat(privateKeyPath); os.IsNotExist(err) {
		return false, nil
	} else if err != nil {
		return false, fmt.Errorf("failed to check private key: %w", err)
	}

	if _, err := os.Stat(publicKeyPath); os.IsNotExist(err) {
		return false, nil
	} else if err != nil {
		return false, fmt.Errorf("failed to check public key: %w", err)
	}

	return true, nil
}

// DeleteKeys removes key files from storage
func (r *fileKeyRepository) DeleteKeys(ctx context.Context, keyPath string) error {
	privateKeyPath := filepath.Join(keyPath, "private.pem")
	publicKeyPath := filepath.Join(keyPath, "public.pem")

	// Remove private key
	if err := os.Remove(privateKeyPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete private key: %w", err)
	}

	// Remove public key
	if err := os.Remove(publicKeyPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete public key: %w", err)
	}

	return nil
}

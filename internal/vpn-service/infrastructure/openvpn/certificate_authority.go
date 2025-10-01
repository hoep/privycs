package openvpn

import (
	"fmt"
	"os"
	"path/filepath"
)

// NewCertificateAuthority creates a new certificate authority manager
func NewCertificateAuthority(caDir string) (*CertificateAuthority, error) {
	if caDir == "" {
		return nil, fmt.Errorf("CA directory cannot be empty")
	}

	// Ensure CA directory exists
	if err := os.MkdirAll(caDir, 0700); err != nil {
		return nil, fmt.Errorf("failed to create CA directory: %w", err)
	}

	ca := &CertificateAuthority{
		caDir:       caDir,
		caKeyPath:   filepath.Join(caDir, "ca-key.pem"),
		caCertPath:  filepath.Join(caDir, "ca-cert.pem"),
		dhPath:      filepath.Join(caDir, "dh2048.pem"),
		tlsAuthPath: filepath.Join(caDir, "tls-auth.key"),
		serialPath:  filepath.Join(caDir, "serial"),
		indexPath:   filepath.Join(caDir, "index.txt"),
	}

	// Check if CA is already initialized
	if ca.isInitialized() {
		ca.initialized = true
	}

	return ca, nil
}

package openvpn

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
)

// loadCACertAndKey loads the CA certificate and private key
func (ca *CertificateAuthority) loadCACertAndKey() (*x509.Certificate, *rsa.PrivateKey, error) {
	// Load CA certificate
	caCert, err := ca.loadCACertificate()
	if err != nil {
		return nil, nil, err
	}

	// Load CA private key
	keyData, err := os.ReadFile(ca.caKeyPath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read CA private key: %w", err)
	}

	keyBlock, _ := pem.Decode(keyData)
	if keyBlock == nil {
		return nil, nil, fmt.Errorf("failed to decode CA private key PEM")
	}

	caKey, err := x509.ParsePKCS1PrivateKey(keyBlock.Bytes)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to parse CA private key: %w", err)
	}

	return caCert, caKey, nil
}

// loadCACertificate loads the CA certificate
func (ca *CertificateAuthority) loadCACertificate() (*x509.Certificate, error) {
	certData, err := os.ReadFile(ca.caCertPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read CA certificate: %w", err)
	}

	certBlock, _ := pem.Decode(certData)
	if certBlock == nil {
		return nil, fmt.Errorf("failed to decode CA certificate PEM")
	}

	caCert, err := x509.ParseCertificate(certBlock.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse CA certificate: %w", err)
	}

	return caCert, nil
}

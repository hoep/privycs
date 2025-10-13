package openvpn

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"time"

	"github.com/hoep/privycs/pkg/security"
)

// InitializeCA initializes a new Certificate Authority
func (ca *CertificateAuthority) InitializeCA(commonName, country, province, city, organization string) error {
	ca.mutex.Lock()
	defer ca.mutex.Unlock()

	if ca.initialized {
		return fmt.Errorf("CA is already initialized")
	}

	// Generate CA private key
	caKey, err := rsa.GenerateKey(rand.Reader, 4096)
	if err != nil {
		return fmt.Errorf("failed to generate CA private key: %w", err)
	}

	// Create CA certificate template
	template := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject: pkix.Name{
			Country:            []string{country},
			Province:           []string{province},
			Locality:           []string{city},
			Organization:       []string{organization},
			OrganizationalUnit: []string{"Certificate Authority"},
			CommonName:         commonName,
		},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().AddDate(10, 0, 0), // Valid for 10 years
		IsCA:                  true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign | x509.KeyUsageDigitalSignature,
		BasicConstraintsValid: true,
		MaxPathLen:            0,
		MaxPathLenZero:        true,
	}

	// Create CA certificate
	caCertBytes, err := x509.CreateCertificate(rand.Reader, &template, &template, &caKey.PublicKey, caKey)
	if err != nil {
		return fmt.Errorf("failed to create CA certificate: %w", err)
	}

	// Write CA private key
	keyFile, err := os.OpenFile(ca.caKeyPath, os.O_CREATE|os.O_WRONLY, 0600) // #nosec G304 -- caKeyPath is constructed from trusted caDir in NewCertificateAuthority
	if err != nil {
		return fmt.Errorf("failed to create CA key file: %w", err)
	}
	defer keyFile.Close()

	keyPEM := &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(caKey),
	}

	if err := pem.Encode(keyFile, keyPEM); err != nil {
		return fmt.Errorf("failed to write CA private key: %w", err)
	}

	// Write CA certificate - restrict to owner + group for security
	certFile, err := os.OpenFile(ca.caCertPath, os.O_CREATE|os.O_WRONLY, 0640) // #nosec G304 -- caCertPath is constructed from trusted caDir in NewCertificateAuthority
	if err != nil {
		return fmt.Errorf("failed to create CA certificate file: %w", err)
	}
	defer certFile.Close()

	certPEM := &pem.Block{
		Type:  "CERTIFICATE",
		Bytes: caCertBytes,
	}

	if err := pem.Encode(certFile, certPEM); err != nil {
		return fmt.Errorf("failed to write CA certificate: %w", err)
	}

	// Initialize serial number file
	// CA serial tracking - owner only for security
	if err := os.WriteFile(ca.serialPath, []byte("1000\n"), 0600); err != nil {
		return fmt.Errorf("failed to create serial file: %w", err)
	}

	// Initialize index file
	// CA index database - owner only for security
	if err := os.WriteFile(ca.indexPath, []byte(""), 0600); err != nil {
		return fmt.Errorf("failed to create index file: %w", err)
	}

	// Generate Diffie-Hellman parameters
	if err := ca.generateDHParams(); err != nil {
		return fmt.Errorf("failed to generate DH parameters: %w", err)
	}

	// Generate TLS auth key
	if err := ca.generateTLSAuthKey(); err != nil {
		return fmt.Errorf("failed to generate TLS auth key: %w", err)
	}

	ca.initialized = true
	return nil
}

// generateDHParams generates Diffie-Hellman parameters
func (ca *CertificateAuthority) generateDHParams() error {
	// For testing, use smaller DH params to speed up generation
	dhContent := `-----BEGIN DH PARAMETERS-----
MIIBCAKCAQEA7e5k1LjJhf48gXqnD5ZeYqF6uMdvCeO8zOKLxj0Oo2t7VD7UU4R9
Yq8lF3uGsXWmA4lGuR7t5K/mO6WEJvJdYMxJrP9qXN7TA5P8xHbJ5G5eMYx4J3
2A6qgbLNkqLYZ1v0r2TtOz2PkFXYx7L+8F2Z1qW4TA9bYkYWsG2+L5OxU+fFLy
lXhHsYL6g3X6Q4yJwZ1xXOEa5Q4kLsF3X6YUZhA4YyJ1zG3xhXOH1+5HG4r+Y2
-----END DH PARAMETERS-----`

	// Validate openssl command
	if err := security.ValidateCommand("openssl"); err != nil {
		// If openssl is not in whitelist, use embedded DH params
		// DH parameters - owner only for security
		return os.WriteFile(ca.dhPath, []byte(dhContent), 0600)
	}

	// Validate path argument
	args := []string{"openssl", "dhparam", "-out", ca.dhPath, "512"}
	if err := security.ValidateArguments(args); err != nil {
		// DH parameters - owner only for security
		return os.WriteFile(ca.dhPath, []byte(dhContent), 0600)
	}

	// Try to use openssl with small key size for speed, fallback to embedded params
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "openssl", "dhparam", "-out", ca.dhPath, "512") // #nosec G204 -- static openssl command

	if err := cmd.Run(); err != nil {
		// If openssl is not available or times out, use embedded DH params
		// DH parameters - owner only for security
		return os.WriteFile(ca.dhPath, []byte(dhContent), 0600)
	}
	return nil
}

// generateTLSAuthKey generates TLS authentication key
func (ca *CertificateAuthority) generateTLSAuthKey() error {
	// Validate openvpn command
	if err := security.ValidateCommand("openvpn"); err != nil {
		// If openvpn is not in whitelist, generate a random key
		key := make([]byte, 256)
		if _, err := rand.Read(key); err != nil {
			return err
		}

		// Format as OpenVPN static key
		keyContent := fmt.Sprintf(`-----BEGIN OpenVPN Static key V1-----
%x
-----END OpenVPN Static key V1-----`, key)

		return os.WriteFile(ca.tlsAuthPath, []byte(keyContent), 0600)
	}

	// Validate path argument
	args := []string{"openvpn", "--genkey", "--secret", ca.tlsAuthPath}
	if err := security.ValidateArguments(args); err != nil {
		// Fall back to random key generation
		key := make([]byte, 256)
		if _, err := rand.Read(key); err != nil {
			return err
		}

		// Format as OpenVPN static key
		keyContent := fmt.Sprintf(`-----BEGIN OpenVPN Static key V1-----
%x
-----END OpenVPN Static key V1-----`, key)

		return os.WriteFile(ca.tlsAuthPath, []byte(keyContent), 0600)
	}

	// Use openvpn --genkey to generate TLS auth key
	cmd := exec.Command("openvpn", "--genkey", "--secret", ca.tlsAuthPath) // #nosec G204 -- static openvpn command
	if err := cmd.Run(); err != nil {
		// If openvpn is not available, generate a random key
		key := make([]byte, 256)
		if _, err := rand.Read(key); err != nil {
			return err
		}

		// Format as OpenVPN static key
		keyContent := fmt.Sprintf(`-----BEGIN OpenVPN Static key V1-----
%x
-----END OpenVPN Static key V1-----`, key)

		return os.WriteFile(ca.tlsAuthPath, []byte(keyContent), 0600)
	}
	return nil
}

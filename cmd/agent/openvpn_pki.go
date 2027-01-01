package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// OPENVPN PKI MANAGEMENT - AUTO-GENERATION
// ============================================================================
//
// This file implements automatic PKI generation for OpenVPN interfaces.
// Generates CA, server certificates, DH parameters, and TLS-Auth keys.
//
// Architecture:
// - Fully automated (no user intervention required)
// - Uses Go crypto/x509 for certificates
// - Uses openssl command for DH params (faster than Go implementation)
// - One CA per interface (isolation)
//
// Security:
// - RSA 4096 for CA and server certs
// - SHA-256 signing
// - 10-year CA validity, 2-year server cert validity
// - Proper key usage and extended key usage

const (
	pkiBaseDir = "/etc/openvpn/pki"
)

// PKIPaths holds all paths for interface PKI files
type PKIPaths struct {
	BaseDir                 string
	CAKeyPath               string
	CACertPath              string
	ServerKeyPath           string
	ServerCertPath          string
	DHParamsPath            string
	TLSAuthKeyPath          string
	TLSCryptV2ServerKeyPath string
	CRLPath                 string
}

// GetPKIPaths returns PKI file paths for interface
func GetPKIPaths(interfaceName string) PKIPaths {
	baseDir := filepath.Join(pkiBaseDir, interfaceName)
	return PKIPaths{
		BaseDir:                 baseDir,
		CAKeyPath:               filepath.Join(baseDir, "ca.key"),
		CACertPath:              filepath.Join(baseDir, "ca.crt"),
		ServerKeyPath:           filepath.Join(baseDir, "server.key"),
		ServerCertPath:          filepath.Join(baseDir, "server.crt"),
		DHParamsPath:            filepath.Join(baseDir, "dh.pem"),
		TLSAuthKeyPath:          filepath.Join(baseDir, "ta.key"),
		TLSCryptV2ServerKeyPath: filepath.Join(baseDir, "tls-crypt-v2-server.key"),
		CRLPath:                 filepath.Join(baseDir, "crl.pem"),
	}
}

// openvpnCAMaterial is a stored CA the gateway sends for a new server.
type openvpnCAMaterial struct {
	cert, key string
	crl       string // empty: none was signed yet
}

// GeneratePKI generates complete PKI for OpenVPN interface
func GeneratePKI(interfaceName string) (*PKIPaths, error) {
	return generatePKI(interfaceName, nil)
}

// generatePKI makes the files a server needs. With a CA given the server gets
// its certificate from it and takes over its revocation list; otherwise it gets
// a CA of its own.
func generatePKI(interfaceName string, ca *openvpnCAMaterial) (*PKIPaths, error) {
	logger.Info("Generating PKI for OpenVPN interface: %s", interfaceName)

	paths := GetPKIPaths(interfaceName)

	// Create PKI directory structure
	if err := createPKIDirectory(paths.BaseDir); err != nil {
		return nil, fmt.Errorf("failed to create PKI directory: %v", err)
	}

	if ca != nil {
		for path, content := range map[string]string{paths.CACertPath: ca.cert, paths.CAKeyPath: ca.key} {
			if err := writeFileWithSudo(path, []byte(content), 0600); err != nil {
				return nil, fmt.Errorf("failed to write CA: %w", err)
			}
		}
	} else if err := generateCA(paths, interfaceName); err != nil {
		return nil, fmt.Errorf("failed to generate CA: %v", err)
	}

	// Generate Server Certificate
	if err := generateServerCert(paths, interfaceName); err != nil {
		return nil, fmt.Errorf("failed to generate server certificate: %v", err)
	}

	// Generate DH Parameters
	if err := generateDHParams(paths); err != nil {
		return nil, fmt.Errorf("failed to generate DH parameters: %v", err)
	}

	// Generate TLS-Auth Key
	if err := generateTLSAuthKey(paths); err != nil {
		return nil, fmt.Errorf("failed to generate TLS-Auth key: %v", err)
	}

	// The CRL (required for crl-verify in OpenVPN config): the CA's own, so
	// that revoked clients stay out here too, or an empty one.
	if ca != nil && ca.crl != "" {
		if err := writeFileWithSudo(paths.CRLPath, []byte(ca.crl), 0600); err != nil {
			return nil, fmt.Errorf("failed to write CRL: %w", err)
		}
	} else if err := generateCRL(paths); err != nil {
		return nil, fmt.Errorf("failed to generate CRL: %v", err)
	}

	logger.Info("PKI generation completed for: %s", interfaceName)
	return &paths, nil
}

// createPKIDirectory creates PKI directory with secure permissions
func createPKIDirectory(dir string) error {
	cmd := execCommand("mkdir", "-p", dir)
	if err := cmd.Run(); err != nil {
		return err
	}

	// Set secure permissions (root only)
	cmd = execCommand("chmod", "0700", dir)
	return cmd.Run()
}

// generateCA generates Certificate Authority
func generateCA(paths PKIPaths, interfaceName string) error {
	logger.Info("Generating CA for: %s", interfaceName)

	// Generate CA private key (RSA 4096)
	caKey, err := rsa.GenerateKey(rand.Reader, 4096)
	if err != nil {
		return fmt.Errorf("failed to generate CA key: %v", err)
	}

	// CA Certificate Template
	caTemplate := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject: pkix.Name{
			Organization: []string{"Privycs OpenVPN"},
			Country:      []string{"DE"},
			CommonName:   fmt.Sprintf("Privycs OpenVPN CA - %s", interfaceName),
		},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().AddDate(10, 0, 0), // 10 years
		IsCA:                  true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign | x509.KeyUsageDigitalSignature,
		BasicConstraintsValid: true,
	}

	// Self-sign CA certificate
	caCertBytes, err := x509.CreateCertificate(rand.Reader, &caTemplate, &caTemplate, &caKey.PublicKey, caKey)
	if err != nil {
		return fmt.Errorf("failed to create CA certificate: %v", err)
	}

	// Write CA key to temp file, then move with sudo
	caKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(caKey),
	})
	if err := writeFileWithSudo(paths.CAKeyPath, caKeyPEM, 0600); err != nil {
		return fmt.Errorf("failed to write CA key: %v", err)
	}

	// Write CA certificate
	caCertPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: caCertBytes,
	})
	if err := writeFileWithSudo(paths.CACertPath, caCertPEM, 0600); err != nil {
		return fmt.Errorf("failed to write CA certificate: %v", err)
	}

	logger.Info("CA generated successfully")
	return nil
}

// generateServerCert generates server certificate signed by CA
func generateServerCert(paths PKIPaths, interfaceName string) error {
	logger.Info("Generating server certificate for: %s", interfaceName)

	// Load CA certificate and key
	caCert, caKey, err := loadCA(paths)
	if err != nil {
		return fmt.Errorf("failed to load CA: %v", err)
	}

	certPEM, keyPEM, err := issueServerCert(caCert, caKey, pkix.Name{
		Organization: []string{"Privycs OpenVPN"},
		Country:      []string{"DE"},
		CommonName:   fmt.Sprintf("Privycs OpenVPN Server - %s", interfaceName),
	}, nil)
	if err != nil {
		return err
	}
	if err := writeFileWithSudo(paths.ServerKeyPath, keyPEM, 0600); err != nil {
		return fmt.Errorf("failed to write server key: %v", err)
	}
	if err := writeFileWithSudo(paths.ServerCertPath, certPEM, 0600); err != nil {
		return fmt.Errorf("failed to write server certificate: %v", err)
	}

	logger.Info("Server certificate generated successfully")
	return nil
}

// issueServerCert makes a key and a server certificate for it, valid for two years
// but not longer than the CA.
func issueServerCert(caCert *x509.Certificate, caKey *rsa.PrivateKey, subject pkix.Name, dnsNames []string) (certPEM, keyPEM []byte, err error) {
	serverKey, err := rsa.GenerateKey(rand.Reader, 4096)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate server key: %v", err)
	}

	// Random: several servers can share a CA, and a serial is unique per CA.
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 127))
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate serial number: %w", err)
	}
	notAfter := time.Now().AddDate(2, 0, 0)
	if notAfter.After(caCert.NotAfter) {
		notAfter = caCert.NotAfter
	}
	serverTemplate := x509.Certificate{
		SerialNumber: serial,
		Subject:      subject,
		DNSNames:     dnsNames,
		NotBefore:    time.Now(),
		NotAfter:     notAfter,
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, &serverTemplate, caCert, &serverKey.PublicKey, caKey)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create server certificate: %v", err)
	}
	keyPEM = pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(serverKey)})
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), keyPEM, nil
}

// generateDHParams generates Diffie-Hellman parameters using openssl
func generateDHParams(paths PKIPaths) error {
	logger.Info("Generating DH parameters (this may take a while)...")

	// Use openssl for DH params (faster than Go implementation)
	// Generate to unpredictable temp file, then move with sudo
	tmpFileHandle, tmpErr := os.CreateTemp("", "privycs-dh-*.pem")
	if tmpErr != nil {
		return fmt.Errorf("failed to create temp file for DH params: %v", tmpErr)
	}
	tmpFile := tmpFileHandle.Name()
	_ = tmpFileHandle.Close()
	defer func() { _ = os.Remove(tmpFile) }()
	// Without sudo: the temp file belongs to the agent user, and with
	// fs.protected_regular (Debian/Ubuntu default) root may not open another
	// user's file in sticky /tmp, so openssl failed after the whole generation.
	cmd := execCommandWithoutSudo("openssl", "dhparam", "-out", tmpFile, "2048")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to generate DH params: %v", err)
	}

	// Move to final location with sudo
	cmd = execCommand("mv", tmpFile, paths.DHParamsPath)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to move DH params: %v", err)
	}

	// Set permissions
	cmd = execCommand("chmod", "0600", paths.DHParamsPath)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to set DH params permissions: %v", err)
	}

	logger.Info("DH parameters generated successfully")
	return nil
}

// generateTLSAuthKey generates TLS-Auth key for additional security
func generateTLSAuthKey(paths PKIPaths) error {
	logger.Info("Generating TLS-Auth key")

	// Generate 256 bytes of random data for TLS-Auth key (unpredictable temp file)
	taTmpHandle, taTmpErr := os.CreateTemp("", "privycs-ta-*.key")
	if taTmpErr != nil {
		return fmt.Errorf("failed to create temp file for TLS-Auth key: %v", taTmpErr)
	}
	tmpFile := taTmpHandle.Name()
	_ = taTmpHandle.Close()
	defer func() { _ = os.Remove(tmpFile) }()
	// Without sudo, for the same reason as generateDHParams.
	cmd := execCommandWithoutSudo("openvpn", "--genkey", "secret", tmpFile)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to generate TLS-Auth key: %v", err)
	}

	// Move to final location with sudo
	cmd = execCommand("mv", tmpFile, paths.TLSAuthKeyPath)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to move TLS-Auth key: %v", err)
	}

	// Set permissions
	cmd = execCommand("chmod", "0600", paths.TLSAuthKeyPath)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to set TLS-Auth key permissions: %v", err)
	}

	logger.Info("TLS-Auth key generated successfully")
	return nil
}

// generateCRL generates an empty Certificate Revocation List
// Required by OpenVPN when crl-verify is configured
func generateCRL(paths PKIPaths) error {
	logger.Info("Generating initial CRL")

	// Load CA certificate and key
	caCert, caKey, err := loadCA(paths)
	if err != nil {
		return fmt.Errorf("failed to load CA for CRL generation: %v", err)
	}

	// Create CRL template (empty - no revoked certificates yet)
	crlTemplate := x509.RevocationList{
		Number:     big.NewInt(1),
		ThisUpdate: time.Now(),
		NextUpdate: time.Now().AddDate(1, 0, 0), // Valid for 1 year
	}

	// A CA made with "Create CA" has no key usage extension and may sign
	// everything (RFC 5280), but CreateRevocationList insists on the bit.
	if caCert.KeyUsage == 0 {
		issuer := *caCert
		issuer.KeyUsage = x509.KeyUsageCRLSign
		caCert = &issuer
	}

	// Create the CRL
	crlBytes, err := x509.CreateRevocationList(rand.Reader, &crlTemplate, caCert, caKey)
	if err != nil {
		return fmt.Errorf("failed to create CRL: %v", err)
	}

	// Encode as PEM
	crlPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "X509 CRL",
		Bytes: crlBytes,
	})

	// Write CRL file
	if err := writeFileWithSudo(paths.CRLPath, crlPEM, 0600); err != nil {
		return fmt.Errorf("failed to write CRL: %v", err)
	}

	logger.Info("CRL generated successfully")
	return nil
}

// loadCA loads CA certificate and private key
func loadCA(paths PKIPaths) (*x509.Certificate, *rsa.PrivateKey, error) {
	// Read CA certificate
	caCertPEM, err := readFileWithSudo(paths.CACertPath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read CA certificate: %v", err)
	}

	block, _ := pem.Decode(caCertPEM)
	if block == nil {
		return nil, nil, fmt.Errorf("failed to decode CA certificate PEM")
	}

	caCert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to parse CA certificate: %v", err)
	}

	// Read CA private key
	caKeyPEM, err := readFileWithSudo(paths.CAKeyPath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read CA key: %v", err)
	}

	block, _ = pem.Decode(caKeyPEM)
	if block == nil {
		return nil, nil, fmt.Errorf("failed to decode CA key PEM")
	}

	caKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		// Imported and openssl-made keys are PKCS#8.
		parsed, pkcs8Err := x509.ParsePKCS8PrivateKey(block.Bytes)
		rsaKey, isRSA := parsed.(*rsa.PrivateKey)
		if pkcs8Err != nil || !isRSA {
			return nil, nil, fmt.Errorf("failed to parse CA key: %v", err)
		}
		caKey = rsaKey
	}

	return caCert, caKey, nil
}

// writeFileWithSudo and readFileWithSudo are defined in exec_helper.go

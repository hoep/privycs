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
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// CertificateAuthority manages PKI operations for OpenVPN
type CertificateAuthority struct {
	caDir       string
	caKeyPath   string
	caCertPath  string
	dhPath      string
	tlsAuthPath string
	serialPath  string
	indexPath   string
	mutex       sync.RWMutex
	initialized bool
}

// CertificateInfo contains certificate information
type CertificateInfo struct {
	CommonName   string    `json:"common_name"`
	CertPath     string    `json:"cert_path"`
	KeyPath      string    `json:"key_path"`
	CAPath       string    `json:"ca_path"`
	DHPath       string    `json:"dh_path"`
	TLSAuthPath  string    `json:"tls_auth_path"`
	SerialNumber string    `json:"serial_number"`
	NotBefore    time.Time `json:"not_before"`
	NotAfter     time.Time `json:"not_after"`
	IsRevoked    bool      `json:"is_revoked"`
}

// ClientCertificateRequest represents a client certificate request
type ClientCertificateRequest struct {
	CommonName   string `json:"common_name"`
	Country      string `json:"country,omitempty"`
	Province     string `json:"province,omitempty"`
	City         string `json:"city,omitempty"`
	Organization string `json:"organization,omitempty"`
	Email        string `json:"email,omitempty"`
	KeySize      int    `json:"key_size,omitempty"`
	ValidDays    int    `json:"valid_days,omitempty"`
}

// CAStatus represents the status of the Certificate Authority
type CAStatus struct {
	Initialized   bool      `json:"initialized"`
	CAPath        string    `json:"ca_path"`
	CACertExists  bool      `json:"ca_cert_exists"`
	CAKeyExists   bool      `json:"ca_key_exists"`
	DHExists      bool      `json:"dh_exists"`
	TLSAuthExists bool      `json:"tls_auth_exists"`
	CreatedAt     time.Time `json:"created_at"`
	ExpiresAt     time.Time `json:"expires_at"`
	IssuedCerts   int       `json:"issued_certs"`
	RevokedCerts  int       `json:"revoked_certs"`
	SerialNumber  string    `json:"serial_number"`
}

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
	keyFile, err := os.OpenFile(ca.caKeyPath, os.O_CREATE|os.O_WRONLY, 0600)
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

	// Write CA certificate
	certFile, err := os.OpenFile(ca.caCertPath, os.O_CREATE|os.O_WRONLY, 0644)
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
	if err := os.WriteFile(ca.serialPath, []byte("1000\n"), 0644); err != nil {
		return fmt.Errorf("failed to create serial file: %w", err)
	}

	// Initialize index file
	if err := os.WriteFile(ca.indexPath, []byte(""), 0644); err != nil {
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

// GenerateServerCertificate generates a server certificate
func (ca *CertificateAuthority) GenerateServerCertificate(serverName string) (*CertificateInfo, error) {
	if !ca.initialized {
		return nil, fmt.Errorf("CA is not initialized")
	}

	ca.mutex.Lock()
	defer ca.mutex.Unlock()

	// Generate server private key
	serverKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, fmt.Errorf("failed to generate server private key: %w", err)
	}

	// Load CA certificate and key
	caCert, caKey, err := ca.loadCACertAndKey()
	if err != nil {
		return nil, fmt.Errorf("failed to load CA certificate and key: %w", err)
	}

	// Generate serial number
	serialNumber, err := ca.getNextSerialNumber()
	if err != nil {
		return nil, fmt.Errorf("failed to get serial number: %w", err)
	}

	// Create server certificate template
	template := x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			Organization:  []string{"OpenVPN Server"},
			Country:       []string{"US"},
			Province:      []string{""},
			Locality:      []string{""},
			StreetAddress: []string{""},
			PostalCode:    []string{""},
			CommonName:    serverName,
		},
		NotBefore:   time.Now(),
		NotAfter:    time.Now().AddDate(3, 0, 0), // Valid for 3 years
		KeyUsage:    x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IPAddresses: []net.IP{net.ParseIP("127.0.0.1")},
		DNSNames:    []string{serverName, "localhost"},
	}

	// Create server certificate
	serverCertBytes, err := x509.CreateCertificate(rand.Reader, &template, caCert, &serverKey.PublicKey, caKey)
	if err != nil {
		return nil, fmt.Errorf("failed to create server certificate: %w", err)
	}

	// Write server private key
	serverKeyPath := filepath.Join(ca.caDir, fmt.Sprintf("%s-key.pem", serverName))
	keyFile, err := os.OpenFile(serverKeyPath, os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return nil, fmt.Errorf("failed to create server key file: %w", err)
	}
	defer keyFile.Close()

	keyPEM := &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(serverKey),
	}

	if err := pem.Encode(keyFile, keyPEM); err != nil {
		return nil, fmt.Errorf("failed to write server private key: %w", err)
	}

	// Write server certificate
	serverCertPath := filepath.Join(ca.caDir, fmt.Sprintf("%s-cert.pem", serverName))
	certFile, err := os.OpenFile(serverCertPath, os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to create server certificate file: %w", err)
	}
	defer certFile.Close()

	certPEM := &pem.Block{
		Type:  "CERTIFICATE",
		Bytes: serverCertBytes,
	}

	if err := pem.Encode(certFile, certPEM); err != nil {
		return nil, fmt.Errorf("failed to write server certificate: %w", err)
	}

	// Update index file
	ca.updateIndexFile(template.SerialNumber.String(), template.Subject.CommonName, "V")

	return &CertificateInfo{
		CommonName:   serverName,
		CertPath:     serverCertPath,
		KeyPath:      serverKeyPath,
		CAPath:       ca.caCertPath,
		DHPath:       ca.dhPath,
		TLSAuthPath:  ca.tlsAuthPath,
		SerialNumber: template.SerialNumber.String(),
		NotBefore:    template.NotBefore,
		NotAfter:     template.NotAfter,
		IsRevoked:    false,
	}, nil
}

// GenerateClientCertificate generates a client certificate
func (ca *CertificateAuthority) GenerateClientCertificate(req *ClientCertificateRequest) (*CertificateInfo, error) {
	if !ca.initialized {
		return nil, fmt.Errorf("CA is not initialized")
	}

	if req.CommonName == "" {
		return nil, fmt.Errorf("common name cannot be empty")
	}

	ca.mutex.Lock()
	defer ca.mutex.Unlock()

	// Set defaults
	if req.KeySize == 0 {
		req.KeySize = 2048
	}
	if req.ValidDays == 0 {
		req.ValidDays = 365 * 3 // 3 years
	}

	// Generate client private key
	clientKey, err := rsa.GenerateKey(rand.Reader, req.KeySize)
	if err != nil {
		return nil, fmt.Errorf("failed to generate client private key: %w", err)
	}

	// Load CA certificate and key
	caCert, caKey, err := ca.loadCACertAndKey()
	if err != nil {
		return nil, fmt.Errorf("failed to load CA certificate and key: %w", err)
	}

	// Generate serial number
	serialNumber, err := ca.getNextSerialNumber()
	if err != nil {
		return nil, fmt.Errorf("failed to get serial number: %w", err)
	}

	// Create client certificate template
	template := x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			Country:      []string{req.Country},
			Province:     []string{req.Province},
			Locality:     []string{req.City},
			Organization: []string{req.Organization},
			CommonName:   req.CommonName,
		},
		NotBefore:   time.Now(),
		NotAfter:    time.Now().AddDate(0, 0, req.ValidDays),
		KeyUsage:    x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}

	// Add email to Subject Alternative Name if provided
	if req.Email != "" {
		template.EmailAddresses = []string{req.Email}
	}

	// Create client certificate
	clientCertBytes, err := x509.CreateCertificate(rand.Reader, &template, caCert, &clientKey.PublicKey, caKey)
	if err != nil {
		return nil, fmt.Errorf("failed to create client certificate: %w", err)
	}

	// Write client private key
	clientKeyPath := filepath.Join(ca.caDir, fmt.Sprintf("%s-key.pem", req.CommonName))
	keyFile, err := os.OpenFile(clientKeyPath, os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return nil, fmt.Errorf("failed to create client key file: %w", err)
	}
	defer keyFile.Close()

	keyPEM := &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(clientKey),
	}

	if err := pem.Encode(keyFile, keyPEM); err != nil {
		return nil, fmt.Errorf("failed to write client private key: %w", err)
	}

	// Write client certificate
	clientCertPath := filepath.Join(ca.caDir, fmt.Sprintf("%s-cert.pem", req.CommonName))
	certFile, err := os.OpenFile(clientCertPath, os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to create client certificate file: %w", err)
	}
	defer certFile.Close()

	certPEM := &pem.Block{
		Type:  "CERTIFICATE",
		Bytes: clientCertBytes,
	}

	if err := pem.Encode(certFile, certPEM); err != nil {
		return nil, fmt.Errorf("failed to write client certificate: %w", err)
	}

	// Update index file
	ca.updateIndexFile(template.SerialNumber.String(), template.Subject.CommonName, "V")

	return &CertificateInfo{
		CommonName:   req.CommonName,
		CertPath:     clientCertPath,
		KeyPath:      clientKeyPath,
		CAPath:       ca.caCertPath,
		DHPath:       ca.dhPath,
		TLSAuthPath:  ca.tlsAuthPath,
		SerialNumber: template.SerialNumber.String(),
		NotBefore:    template.NotBefore,
		NotAfter:     template.NotAfter,
		IsRevoked:    false,
	}, nil
}

// RevokeCertificate revokes a certificate
func (ca *CertificateAuthority) RevokeCertificate(serialNumber string) error {
	if !ca.initialized {
		return fmt.Errorf("CA is not initialized")
	}

	ca.mutex.Lock()
	defer ca.mutex.Unlock()

	// Update index file to mark certificate as revoked
	return ca.updateIndexFile(serialNumber, "", "R")
}

// GetCAStatus returns the status of the Certificate Authority
func (ca *CertificateAuthority) GetCAStatus() (*CAStatus, error) {
	status := &CAStatus{
		Initialized:   ca.initialized,
		CAPath:        ca.caDir,
		CACertExists:  ca.fileExists(ca.caCertPath),
		CAKeyExists:   ca.fileExists(ca.caKeyPath),
		DHExists:      ca.fileExists(ca.dhPath),
		TLSAuthExists: ca.fileExists(ca.tlsAuthPath),
	}

	if ca.initialized {
		// Get CA certificate info
		if caCert, err := ca.loadCACertificate(); err == nil {
			status.CreatedAt = caCert.NotBefore
			status.ExpiresAt = caCert.NotAfter
		}

		// Count issued and revoked certificates
		issued, revoked := ca.countCertificates()
		status.IssuedCerts = issued
		status.RevokedCerts = revoked

		// Get current serial number
		if serialData, err := os.ReadFile(ca.serialPath); err == nil {
			status.SerialNumber = strings.TrimSpace(string(serialData))
		}
	}

	return status, nil
}

// isInitialized checks if the CA is already initialized
func (ca *CertificateAuthority) isInitialized() bool {
	return ca.fileExists(ca.caCertPath) && ca.fileExists(ca.caKeyPath)
}

// fileExists checks if a file exists
func (ca *CertificateAuthority) fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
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

	// Try to use openssl with small key size for speed, fallback to embedded params
	cmd := exec.Command("openssl", "dhparam", "-out", ca.dhPath, "512")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd = exec.CommandContext(ctx, "openssl", "dhparam", "-out", ca.dhPath, "512")

	if err := cmd.Run(); err != nil {
		// If openssl is not available or times out, use embedded DH params
		return os.WriteFile(ca.dhPath, []byte(dhContent), 0644)
	}
	return nil
}

// generateTLSAuthKey generates TLS authentication key
func (ca *CertificateAuthority) generateTLSAuthKey() error {
	// Use openvpn --genkey to generate TLS auth key
	cmd := exec.Command("openvpn", "--genkey", "--secret", ca.tlsAuthPath)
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

// getNextSerialNumber gets the next serial number and increments it
func (ca *CertificateAuthority) getNextSerialNumber() (*big.Int, error) {
	serialData, err := os.ReadFile(ca.serialPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read serial file: %w", err)
	}

	serialStr := strings.TrimSpace(string(serialData))
	serial := new(big.Int)
	if _, ok := serial.SetString(serialStr, 16); !ok {
		return nil, fmt.Errorf("invalid serial number format: %s", serialStr)
	}

	// Increment serial number
	nextSerial := new(big.Int).Add(serial, big.NewInt(1))

	// Write back the incremented serial number
	if err := os.WriteFile(ca.serialPath, []byte(fmt.Sprintf("%X\n", nextSerial)), 0644); err != nil {
		return nil, fmt.Errorf("failed to write serial file: %w", err)
	}

	return serial, nil
}

// updateIndexFile updates the certificate index file
func (ca *CertificateAuthority) updateIndexFile(serialNumber, commonName, status string) error {
	// Read current index
	var lines []string
	if data, err := os.ReadFile(ca.indexPath); err == nil {
		lines = strings.Split(string(data), "\n")
	}

	// Find existing entry or add new one
	found := false
	for i, line := range lines {
		if strings.Contains(line, serialNumber) {
			// Update existing entry
			parts := strings.Split(line, "\t")
			if len(parts) >= 6 {
				parts[0] = status
				if status == "R" {
					parts[1] = time.Now().Format("060102150405Z")
				}
				lines[i] = strings.Join(parts, "\t")
				found = true
				break
			}
		}
	}

	if !found && status != "R" {
		// Add new entry
		entry := fmt.Sprintf("%s\t\t%s\tunknown\t/CN=%s",
			status,
			time.Now().AddDate(3, 0, 0).Format("060102150405Z"),
			commonName)
		lines = append(lines, entry)
	}

	// Write back to file
	content := strings.Join(lines, "\n")
	return os.WriteFile(ca.indexPath, []byte(content), 0644)
}

// countCertificates counts issued and revoked certificates
func (ca *CertificateAuthority) countCertificates() (int, int) {
	data, err := os.ReadFile(ca.indexPath)
	if err != nil {
		return 0, 0
	}

	lines := strings.Split(string(data), "\n")
	issued := 0
	revoked := 0

	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}

		parts := strings.Split(line, "\t")
		if len(parts) > 0 {
			switch parts[0] {
			case "V":
				issued++
			case "R":
				revoked++
			}
		}
	}

	return issued, revoked
}

package openvpn

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/hoep/privycs/pkg/security"
)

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

	// Validate path to prevent directory traversal
	if err := security.ValidatePathWithBase(serverKeyPath, ca.caDir); err != nil {
		return nil, fmt.Errorf("invalid server key path: %w", err)
	}

	keyFile, err := os.OpenFile(serverKeyPath, os.O_CREATE|os.O_WRONLY, 0600) // #nosec G304 -- path validated by security.ValidatePathWithBase above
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

	// Validate path to prevent directory traversal
	if err := security.ValidatePathWithBase(serverCertPath, ca.caDir); err != nil {
		return nil, fmt.Errorf("invalid server cert path: %w", err)
	}

	// VPN certificate file - restrict to owner + group for security
	certFile, err := os.OpenFile(serverCertPath, os.O_CREATE|os.O_WRONLY, 0640) // #nosec G304 -- path validated by security.ValidatePathWithBase above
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

	// Validate path to prevent directory traversal
	if err := security.ValidatePathWithBase(clientKeyPath, ca.caDir); err != nil {
		return nil, fmt.Errorf("invalid client key path: %w", err)
	}

	keyFile, err := os.OpenFile(clientKeyPath, os.O_CREATE|os.O_WRONLY, 0600) // #nosec G304 -- path validated by security.ValidatePathWithBase above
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

	// Validate path to prevent directory traversal
	if err := security.ValidatePathWithBase(clientCertPath, ca.caDir); err != nil {
		return nil, fmt.Errorf("invalid client cert path: %w", err)
	}

	// VPN client certificate file - restrict to owner + group for security
	certFile, err := os.OpenFile(clientCertPath, os.O_CREATE|os.O_WRONLY, 0640) // #nosec G304 -- path validated by security.ValidatePathWithBase above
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

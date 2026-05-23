package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"database/sql"
	"encoding/pem"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// WEB PKI CRYPTO - X.509 Certificate Generation for Internal Domain TLS
// ============================================================================
//
// Generates a dedicated "Privycs Web CA" (ECDSA P-384) and per-domain-suffix
// wildcard server certificates for Nginx TLS termination.
//
// This CA is SEPARATE from the IPSec CA to maintain isolation:
//   - Different ExtKeyUsage (ServerAuth vs IKE)
//   - Different trust scope (browser vs VPN auth)
//   - Independent lifecycle and rotation
//
// Certificate hierarchy:
//   Web CA (self-signed, 10 years) -> Wildcard server cert (CA-signed, 1 year)

// WebCA represents the stored Web PKI Certificate Authority
type WebCA struct {
	ID                int       `json:"id"`
	CommonName        string    `json:"common_name"`
	CACertPEM         string    `json:"ca_cert_pem"`
	CAKeyPEM          string    `json:"-"` // never expose
	KeyType           string    `json:"key_type"`
	SerialCounter     int64     `json:"serial_counter"`
	CreatedAt         time.Time `json:"created_at"`
	ExpiresAt         time.Time `json:"expires_at"`
	FingerprintSHA256 string    `json:"fingerprint_sha256"`
}

// WebCertificate represents a stored TLS certificate for a domain suffix
type WebCertificate struct {
	ID           int       `json:"id"`
	CAID         int       `json:"ca_id"`
	DomainSuffix string    `json:"domain_suffix"`
	CertPEM      string    `json:"cert_pem"`
	KeyPEM       string    `json:"-"` // never expose
	IsWildcard   bool      `json:"is_wildcard"`
	CreatedAt    time.Time `json:"created_at"`
	ExpiresAt    time.Time `json:"expires_at"`
}

// generateWebCACertKeyPair creates a self-signed ECDSA P-384 CA for web TLS.
func generateWebCACertKeyPair() (certPEM, keyPEM string, expiresAt time.Time, err error) {
	privKey, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	if err != nil {
		return "", "", time.Time{}, fmt.Errorf("failed to generate ECDSA key: %w", err)
	}

	serialNumber, err := generateSerialNumber()
	if err != nil {
		return "", "", time.Time{}, fmt.Errorf("failed to generate serial: %w", err)
	}

	notBefore := time.Now()
	notAfter := notBefore.AddDate(10, 0, 0) // 10 years

	template := &x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			CommonName:   "Privycs Web CA",
			Organization: []string{"Privycs"},
		},
		NotBefore:             notBefore,
		NotAfter:              notAfter,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
		MaxPathLen:            1,
	}

	certDER, err := x509.CreateCertificate(rand.Reader, template, template, &privKey.PublicKey, privKey)
	if err != nil {
		return "", "", time.Time{}, fmt.Errorf("failed to create CA certificate: %w", err)
	}

	certPEM = string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certDER}))

	ecDER, err := x509.MarshalECPrivateKey(privKey)
	if err != nil {
		return "", "", time.Time{}, fmt.Errorf("failed to marshal EC key: %w", err)
	}
	keyPEM = string(pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: ecDER}))

	return certPEM, keyPEM, notAfter, nil
}

// generateWebServerCert creates a wildcard TLS server certificate for a domain suffix.
// SANs: *.suffix and suffix (e.g. *.branchsite.vpn + branchsite.vpn)
func generateWebServerCert(caCertPEM, caKeyPEM string, domainSuffix string, serial int64) (certPEM, keyPEM string, expiresAt time.Time, err error) {
	caCert, err := parsePEMCertificate(caCertPEM)
	if err != nil {
		return "", "", time.Time{}, fmt.Errorf("failed to parse CA cert: %w", err)
	}

	caKeyRaw, err := parsePEMPrivateKey(caKeyPEM)
	if err != nil {
		return "", "", time.Time{}, fmt.Errorf("failed to parse CA key: %w", err)
	}

	// Generate server key (ECDSA P-256 for performance)
	serverKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return "", "", time.Time{}, fmt.Errorf("failed to generate server key: %w", err)
	}

	notBefore := time.Now()
	notAfter := notBefore.AddDate(1, 0, 0) // 1 year
	if notAfter.After(caCert.NotAfter) {
		notAfter = caCert.NotAfter
	}

	// Clean suffix
	suffix := strings.TrimSpace(strings.ToLower(domainSuffix))

	template := &x509.Certificate{
		SerialNumber: big.NewInt(serial),
		Subject: pkix.Name{
			CommonName:   "*." + suffix,
			Organization: []string{"Privycs"},
		},
		DNSNames:    []string{"*." + suffix, suffix},
		NotBefore:   notBefore,
		NotAfter:    notAfter,
		KeyUsage:    x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}

	certDER, err := x509.CreateCertificate(rand.Reader, template, caCert, &serverKey.PublicKey, caKeyRaw)
	if err != nil {
		return "", "", time.Time{}, fmt.Errorf("failed to sign server cert: %w", err)
	}

	certPEM = string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certDER}))

	ecDER, err := x509.MarshalECPrivateKey(serverKey)
	if err != nil {
		return "", "", time.Time{}, fmt.Errorf("failed to marshal server key: %w", err)
	}
	keyPEM = string(pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: ecDER}))

	return certPEM, keyPEM, notAfter, nil
}

// certFingerprint returns the SHA-256 fingerprint of a PEM certificate as colon-separated hex.
func certFingerprint(certPEM string) string {
	block, _ := pem.Decode([]byte(certPEM))
	if block == nil {
		return ""
	}
	sum := sha256.Sum256(block.Bytes)
	parts := make([]string, len(sum))
	for i, b := range sum {
		parts[i] = fmt.Sprintf("%02X", b)
	}
	return strings.Join(parts, ":")
}

// ============================================================================
// DATABASE OPERATIONS
// ============================================================================

// GetWebCA returns the current Web CA, or nil if none exists.
func GetWebCA(ctx context.Context, db *sql.DB) (*WebCA, error) {
	ca := &WebCA{}
	err := db.QueryRowContext(ctx, `
		SELECT id, common_name, ca_cert_pem, ca_key_pem, key_type,
		       serial_counter, created_at, expires_at, fingerprint_sha256
		FROM web_pki_ca ORDER BY id DESC LIMIT 1
	`).Scan(&ca.ID, &ca.CommonName, &ca.CACertPEM, &ca.CAKeyPEM, &ca.KeyType,
		&ca.SerialCounter, &ca.CreatedAt, &ca.ExpiresAt, &ca.FingerprintSHA256)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to query web CA: %w", err)
	}
	return ca, nil
}

// GetOrCreateWebCA returns the existing Web CA or generates a new one.
func GetOrCreateWebCA(ctx context.Context, db *sql.DB) (*WebCA, error) {
	ca, err := GetWebCA(ctx, db)
	if err != nil {
		return nil, err
	}
	if ca != nil {
		return ca, nil
	}

	logger.Info("No Web CA found, generating new Privycs Web CA (ECDSA P-384)")
	certPEM, keyPEM, expiresAt, err := generateWebCACertKeyPair()
	if err != nil {
		return nil, fmt.Errorf("failed to generate Web CA: %w", err)
	}

	fingerprint := certFingerprint(certPEM)

	var id int
	err = db.QueryRowContext(ctx, `
		INSERT INTO web_pki_ca (common_name, ca_cert_pem, ca_key_pem, key_type, serial_counter, expires_at, fingerprint_sha256)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`, "Privycs Web CA", certPEM, keyPEM, "ecdsa", 1, expiresAt, fingerprint).Scan(&id)
	if err != nil {
		return nil, fmt.Errorf("failed to store Web CA: %w", err)
	}

	logger.Info("Web CA created (ID=%d, expires=%s, fingerprint=%s)", id, expiresAt.Format("2006-01-02"), fingerprint)

	return &WebCA{
		ID:                id,
		CommonName:        "Privycs Web CA",
		CACertPEM:         certPEM,
		CAKeyPEM:          keyPEM,
		KeyType:           "ecdsa",
		SerialCounter:     1,
		ExpiresAt:         expiresAt,
		FingerprintSHA256: fingerprint,
	}, nil
}

// GetOrCreateWebCertForSuffix returns or generates a wildcard cert for a domain suffix.
func GetOrCreateWebCertForSuffix(ctx context.Context, db *sql.DB, ca *WebCA, suffix string) (*WebCertificate, error) {
	suffix = strings.TrimSpace(strings.ToLower(suffix))

	// Check existing
	cert := &WebCertificate{}
	err := db.QueryRowContext(ctx, `
		SELECT id, ca_id, domain_suffix, cert_pem, key_pem, is_wildcard, created_at, expires_at
		FROM web_pki_certificates WHERE domain_suffix = $1
	`, suffix).Scan(&cert.ID, &cert.CAID, &cert.DomainSuffix, &cert.CertPEM, &cert.KeyPEM,
		&cert.IsWildcard, &cert.CreatedAt, &cert.ExpiresAt)
	if err == nil {
		// Check if cert is still valid (renew if <30 days left)
		if time.Until(cert.ExpiresAt) > 30*24*time.Hour {
			return cert, nil
		}
		logger.Info("Web cert for %s expiring soon, regenerating", suffix)
		// Delete old cert, fall through to regenerate
		_, _ = db.ExecContext(ctx, `DELETE FROM web_pki_certificates WHERE id = $1`, cert.ID)
	} else if err != sql.ErrNoRows {
		return nil, fmt.Errorf("failed to query web cert for %s: %w", suffix, err)
	}

	// Get next serial
	var serial int64
	err = db.QueryRowContext(ctx, `
		UPDATE web_pki_ca SET serial_counter = serial_counter + 1
		WHERE id = $1 RETURNING serial_counter
	`, ca.ID).Scan(&serial)
	if err != nil {
		return nil, fmt.Errorf("failed to increment serial: %w", err)
	}

	logger.Info("Generating wildcard cert for *.%s (serial=%d)", suffix, serial)
	certPEM, keyPEM, expiresAt, err := generateWebServerCert(ca.CACertPEM, ca.CAKeyPEM, suffix, serial)
	if err != nil {
		return nil, fmt.Errorf("failed to generate cert for %s: %w", suffix, err)
	}

	var id int
	err = db.QueryRowContext(ctx, `
		INSERT INTO web_pki_certificates (ca_id, domain_suffix, cert_pem, key_pem, is_wildcard, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`, ca.ID, suffix, certPEM, keyPEM, true, expiresAt).Scan(&id)
	if err != nil {
		return nil, fmt.Errorf("failed to store cert for %s: %w", suffix, err)
	}

	logger.Info("Web cert created for *.%s (ID=%d, expires=%s)", suffix, id, expiresAt.Format("2006-01-02"))

	return &WebCertificate{
		ID:           id,
		CAID:         ca.ID,
		DomainSuffix: suffix,
		CertPEM:      certPEM,
		KeyPEM:       keyPEM,
		IsWildcard:   true,
		ExpiresAt:    expiresAt,
	}, nil
}

// GetAllWebCertificates returns all stored web certificates.
func GetAllWebCertificates(ctx context.Context, db *sql.DB) ([]WebCertificate, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, ca_id, domain_suffix, cert_pem, key_pem, is_wildcard, created_at, expires_at
		FROM web_pki_certificates ORDER BY domain_suffix
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to query web certs: %w", err)
	}
	defer rows.Close()

	var certs []WebCertificate
	for rows.Next() {
		var c WebCertificate
		if err := rows.Scan(&c.ID, &c.CAID, &c.DomainSuffix, &c.CertPEM, &c.KeyPEM,
			&c.IsWildcard, &c.CreatedAt, &c.ExpiresAt); err != nil {
			return nil, fmt.Errorf("failed to scan web cert: %w", err)
		}
		certs = append(certs, c)
	}
	return certs, nil
}

package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"strings"
	"time"

	gopkcs12 "software.sslmate.com/src/go-pkcs12"
)

// oidIPSecIKEIntermediate is the OID for "IP Security IKE Intermediate" (1.3.6.1.5.5.8.2.2).
// Required by Windows native IKEv2 client for MachineCertificate authentication.
// Go's x509 package has no constant for this OID, so we define it here.
var oidIPSecIKEIntermediate = asn1.ObjectIdentifier{1, 3, 6, 1, 5, 5, 8, 2, 2}

// ============================================================================
// IPSec PKI Crypto - X.509 Certificate Generation
// ============================================================================
//
// Generates real X.509 certificates for IPSec/IKEv2 authentication.
// Follows the same Go crypto/x509 patterns as cmd/agent/openvpn_pki.go.
//
// Key types supported:
//   - RSA 4096 (default, widest compatibility)
//   - ECDSA P-384 (faster, smaller keys)
//
// Certificate hierarchy:
//   CA (self-signed) -> Server cert (CA-signed) -> Client cert (CA-signed)
//
// All output is PEM-encoded for direct use with strongSwan swanctl.
// ============================================================================

// generateIPSecCACertKeyPair generates a self-signed CA certificate and private key.
// Returns PEM-encoded certificate and private key.
func generateIPSecCACertKeyPair(req *CreateIPSecCARequest) (certPEM, keyPEM string, err error) {
	// Generate key pair based on requested type
	var privKey interface{}
	var pubKey interface{}

	switch strings.ToLower(req.KeyType) {
	case "ecdsa", "ec":
		ecKey, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
		if err != nil {
			return "", "", fmt.Errorf("failed to generate ECDSA key: %w", err)
		}
		privKey = ecKey
		pubKey = &ecKey.PublicKey
	default: // "rsa" or empty
		keySize := req.KeySize
		if keySize < 2048 {
			keySize = 4096
		}
		rsaKey, err := rsa.GenerateKey(rand.Reader, keySize)
		if err != nil {
			return "", "", fmt.Errorf("failed to generate RSA key: %w", err)
		}
		privKey = rsaKey
		pubKey = &rsaKey.PublicKey
	}

	// Generate a cryptographically random serial number
	serialNumber, err := generateSerialNumber()
	if err != nil {
		return "", "", fmt.Errorf("failed to generate serial number: %w", err)
	}

	// Build subject from request fields
	subject := pkix.Name{
		CommonName: req.CommonName,
	}
	if req.Organization != nil && *req.Organization != "" {
		subject.Organization = []string{*req.Organization}
	}
	if req.OrganizationalUnit != nil && *req.OrganizationalUnit != "" {
		subject.OrganizationalUnit = []string{*req.OrganizationalUnit}
	}
	if req.Country != nil && *req.Country != "" {
		subject.Country = []string{*req.Country}
	}
	if req.State != nil && *req.State != "" {
		subject.Province = []string{*req.State}
	}
	if req.Locality != nil && *req.Locality != "" {
		subject.Locality = []string{*req.Locality}
	}

	// Calculate validity period
	notBefore := time.Now()
	validityDays := req.ValidityDays
	if validityDays <= 0 {
		validityDays = 3650 // 10 years default
	}
	notAfter := notBefore.AddDate(0, 0, validityDays)

	// Build CA certificate template
	caTemplate := &x509.Certificate{
		SerialNumber:          serialNumber,
		Subject:               subject,
		NotBefore:             notBefore,
		NotAfter:              notAfter,
		IsCA:                  true,
		MaxPathLen:            1,
		MaxPathLenZero:        false,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign | x509.KeyUsageDigitalSignature,
	}

	// Add CRL distribution points if provided
	if len(req.CRLDistributionPoints) > 0 {
		caTemplate.CRLDistributionPoints = req.CRLDistributionPoints
	}

	// Self-sign the CA certificate
	caCertBytes, err := x509.CreateCertificate(rand.Reader, caTemplate, caTemplate, pubKey, privKey)
	if err != nil {
		return "", "", fmt.Errorf("failed to create CA certificate: %w", err)
	}

	// Encode certificate to PEM
	certPEM = string(pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: caCertBytes,
	}))

	// Encode private key to PEM
	keyPEM, err = encodePrivateKeyToPEM(privKey)
	if err != nil {
		return "", "", fmt.Errorf("failed to encode CA private key: %w", err)
	}

	return certPEM, keyPEM, nil
}

// generateIPSecCertKeyPair generates a certificate signed by the given CA.
// Supports both server and client certificate types.
// Returns PEM-encoded certificate and private key.
func generateIPSecCertKeyPair(caCertPEM, caKeyPEM string, req *CreateIPSecCertificateRequest, serialNumber int64) (certPEM, keyPEM string, err error) {
	// Parse CA certificate and key
	caCert, err := parsePEMCertificate(caCertPEM)
	if err != nil {
		return "", "", fmt.Errorf("failed to parse CA certificate: %w", err)
	}

	caKey, err := parsePEMPrivateKey(caKeyPEM)
	if err != nil {
		return "", "", fmt.Errorf("failed to parse CA private key: %w", err)
	}

	// Generate key pair for the new certificate (match CA key type)
	var privKey interface{}
	var pubKey interface{}

	switch caKey.(type) {
	case *ecdsa.PrivateKey:
		ecKey, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
		if err != nil {
			return "", "", fmt.Errorf("failed to generate ECDSA key: %w", err)
		}
		privKey = ecKey
		pubKey = &ecKey.PublicKey
	default: // RSA
		rsaKey, err := rsa.GenerateKey(rand.Reader, 4096)
		if err != nil {
			return "", "", fmt.Errorf("failed to generate RSA key: %w", err)
		}
		privKey = rsaKey
		pubKey = &rsaKey.PublicKey
	}

	// Build subject
	subject := pkix.Name{
		CommonName: req.CommonName,
	}
	// Inherit organization from CA if available
	if len(caCert.Subject.Organization) > 0 {
		subject.Organization = caCert.Subject.Organization
	}

	// Calculate validity period
	notBefore := time.Now()
	validityDays := req.ValidityDays
	if validityDays <= 0 {
		validityDays = 365 // 1 year default
	}
	notAfter := notBefore.AddDate(0, 0, validityDays)

	// Ensure cert doesn't outlive the CA
	if notAfter.After(caCert.NotAfter) {
		notAfter = caCert.NotAfter
	}

	// Determine key usage and extended key usage based on certificate type
	var keyUsage x509.KeyUsage
	var extKeyUsage []x509.ExtKeyUsage

	switch strings.ToLower(req.CertificateType) {
	case "server":
		keyUsage = x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment
		extKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}
	case "client":
		// KeyEncipherment is required for Windows IKEv2 native client (MachineCertificate auth).
		// Without it, Windows returns error 13806 "no valid machine certificate found".
		keyUsage = x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment
		extKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}
	default:
		// Both server and client auth for unspecified type
		keyUsage = x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment
		extKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth}
	}

	// Build certificate template
	certTemplate := &x509.Certificate{
		SerialNumber:       big.NewInt(serialNumber),
		Subject:            subject,
		NotBefore:          notBefore,
		NotAfter:           notAfter,
		KeyUsage:           keyUsage,
		ExtKeyUsage:        extKeyUsage,
		UnknownExtKeyUsage: []asn1.ObjectIdentifier{oidIPSecIKEIntermediate},
	}

	// Add CRL Distribution Points so that clients (especially Windows IKEv2)
	// can verify the certificate's revocation status. Without a CDP, Windows
	// IKEEXT rejects the cert with "no valid machine certificate found".
	// Try CA cert first, then request override.
	if len(caCert.CRLDistributionPoints) > 0 {
		certTemplate.CRLDistributionPoints = caCert.CRLDistributionPoints
	}
	if len(req.CRLDistributionPoints) > 0 {
		certTemplate.CRLDistributionPoints = req.CRLDistributionPoints
	}

	// Clients check the server's name against these entries only, not against the
	// common name.
	if len(req.SubjectAltNames) == 0 && strings.EqualFold(req.CertificateType, "server") {
		req.SubjectAltNames = []string{req.CommonName}
	}

	// Process Subject Alternative Names
	if len(req.SubjectAltNames) > 0 {
		for _, san := range req.SubjectAltNames {
			san = strings.TrimSpace(san)
			if san == "" {
				continue
			}
			// Strip type prefixes (email:, dns:, ip:) if present -- callers
			// sometimes include these for clarity, but x509 expects raw values.
			sanLower := strings.ToLower(san)
			switch {
			case strings.HasPrefix(sanLower, "email:"):
				san = san[6:]
			case strings.HasPrefix(sanLower, "dns:"):
				san = san[4:]
			case strings.HasPrefix(sanLower, "ip:"):
				san = san[3:]
			}

			if ip := net.ParseIP(san); ip != nil {
				certTemplate.IPAddresses = append(certTemplate.IPAddresses, ip)
			} else if strings.Contains(san, "@") {
				certTemplate.EmailAddresses = append(certTemplate.EmailAddresses, san)
			} else {
				certTemplate.DNSNames = append(certTemplate.DNSNames, san)
			}
		}
	}

	// Sign certificate with CA
	certBytes, err := x509.CreateCertificate(rand.Reader, certTemplate, caCert, pubKey, caKey)
	if err != nil {
		return "", "", fmt.Errorf("failed to create certificate: %w", err)
	}

	// Encode certificate to PEM
	certPEM = string(pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: certBytes,
	}))

	// Encode private key to PEM
	keyPEM, err = encodePrivateKeyToPEM(privKey)
	if err != nil {
		return "", "", fmt.Errorf("failed to encode private key: %w", err)
	}

	return certPEM, keyPEM, nil
}

// ============================================================================
// PEM Parsing Helpers
// ============================================================================

// parsePEMCertificate decodes a PEM-encoded certificate.
func parsePEMCertificate(pemData string) (*x509.Certificate, error) {
	block, _ := pem.Decode([]byte(pemData))
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block")
	}
	if block.Type != "CERTIFICATE" {
		return nil, fmt.Errorf("unexpected PEM type: %s (expected CERTIFICATE)", block.Type)
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse X.509 certificate: %w", err)
	}
	return cert, nil
}

// parsePEMPrivateKey decodes a PEM-encoded private key (RSA or ECDSA).
func parsePEMPrivateKey(pemData string) (interface{}, error) {
	block, _ := pem.Decode([]byte(pemData))
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block")
	}

	switch block.Type {
	case "RSA PRIVATE KEY":
		return x509.ParsePKCS1PrivateKey(block.Bytes)
	case "EC PRIVATE KEY":
		return x509.ParseECPrivateKey(block.Bytes)
	case "PRIVATE KEY":
		// PKCS#8 format (can contain RSA or ECDSA)
		return x509.ParsePKCS8PrivateKey(block.Bytes)
	default:
		return nil, fmt.Errorf("unsupported PEM key type: %s", block.Type)
	}
}

// ============================================================================
// Internal Helpers
// ============================================================================

// generateSerialNumber creates a cryptographically random serial number
// for X.509 certificates (128-bit, per RFC 5280 recommendation).
func generateSerialNumber() (*big.Int, error) {
	serialNumberLimit := new(big.Int).Lsh(big.NewInt(1), 128)
	return rand.Int(rand.Reader, serialNumberLimit)
}

// encodePrivateKeyToPEM encodes an RSA or ECDSA private key to PEM format.
func encodePrivateKeyToPEM(key interface{}) (string, error) {
	switch k := key.(type) {
	case *rsa.PrivateKey:
		return string(pem.EncodeToMemory(&pem.Block{
			Type:  "RSA PRIVATE KEY",
			Bytes: x509.MarshalPKCS1PrivateKey(k),
		})), nil
	case *ecdsa.PrivateKey:
		derBytes, err := x509.MarshalECPrivateKey(k)
		if err != nil {
			return "", fmt.Errorf("failed to marshal EC private key: %w", err)
		}
		return string(pem.EncodeToMemory(&pem.Block{
			Type:  "EC PRIVATE KEY",
			Bytes: derBytes,
		})), nil
	default:
		return "", fmt.Errorf("unsupported key type: %T", key)
	}
}

// PKCS12Encoding specifies which encryption algorithm to use for PKCS#12 bundles.
// Different platforms have different PKCS12 compatibility requirements:
//   - iOS/macOS mobileconfig: SecPKCS12Import does not support Modern (AES-256-CBC)
//     encoding in profile installation context. Requires LegacyDES (3DES-CBC).
//   - Windows 11 22H2+: Default crypto policy blocks LegacyRC2 (40-bit RC2).
//     Requires Modern (AES-256-CBC) or LegacyDES (3DES-CBC).
//   - Android strongSwan: Supports all encodings.
//   - Linux openssl: Supports all encodings (-legacy flag for LegacyRC2).
type PKCS12Encoding int

const (
	// PKCS12Modern uses AES-256-CBC + PBKDF2-HMAC-SHA256. Best for Windows 11.
	PKCS12Modern PKCS12Encoding = iota
	// PKCS12LegacyDES uses pbeWithSHA1And3-KeyTripleDES-CBC. Universal compatibility
	// across iOS, macOS, Android, Windows (all versions), and Linux.
	PKCS12LegacyDES
)

// generatePKCS12Bundle creates a PKCS#12 (.p12) bundle containing the client
// certificate, private key, and CA certificate, protected by a password.
// The encoding parameter controls which encryption algorithm is used.
func generatePKCS12Bundle(caCertPEM, clientCertPEM, clientKeyPEM string, password string, encoding PKCS12Encoding) ([]byte, error) {
	return generatePKCS12BundleWithOptions(caCertPEM, clientCertPEM, clientKeyPEM, password, encoding, true)
}

// generatePKCS12BundleWithOptions extends generatePKCS12Bundle with control
// over whether the CA certificate is embedded as a chain certificate
// inside the PKCS#12. Set includeCA=false when the consumer of the bundle
// also installs the CA via a separate trust-anchor mechanism (for
// example, a `com.apple.security.root` payload elsewhere in the same
// .mobileconfig). On macOS Sequoia we observed the duplicate CA import
// (one from the trust-root payload + one as a P12 chain cert) trigger
// `CSSMERR_CSP_INVALID_KEYATTR_MASK` and silently drop the private key
// import — which left scutil --nc list empty even though the profile
// itself reported as installed. Stripping the CA from the P12 fixes
// that without losing trust because the trust-root payload covers it.
func generatePKCS12BundleWithOptions(caCertPEM, clientCertPEM, clientKeyPEM string, password string, encoding PKCS12Encoding, includeCA bool) ([]byte, error) {
	// Parse client certificate
	clientCert, err := parsePEMCertificate(clientCertPEM)
	if err != nil {
		return nil, fmt.Errorf("failed to parse client certificate: %w", err)
	}

	// Parse client private key
	clientKey, err := parsePEMPrivateKey(clientKeyPEM)
	if err != nil {
		return nil, fmt.Errorf("failed to parse client private key: %w", err)
	}

	// CA chain is optional (see includeCA reasoning above). caCertPEM may be a
	// BUNDLE (client CA + public intermediate chain + root); include EVERY cert
	// so strongSwan-based clients (Android) — which load all P12 CA certs into
	// their trust store — can build leaf -> intermediates -> root for a public
	// server cert without AIA fetch and even when the server (strongSwan 5.9.x)
	// transmits only the leaf.
	var chain []*x509.Certificate
	if includeCA {
		rest := []byte(caCertPEM)
		for {
			var block *pem.Block
			block, rest = pem.Decode(rest)
			if block == nil {
				break
			}
			if block.Type != "CERTIFICATE" {
				continue
			}
			c, perr := x509.ParseCertificate(block.Bytes)
			if perr != nil {
				return nil, fmt.Errorf("failed to parse CA certificate: %w", perr)
			}
			chain = append(chain, c)
		}
		if len(chain) == 0 {
			return nil, fmt.Errorf("failed to parse CA certificate: no certificate found in PEM")
		}
	}

	var encoder *gopkcs12.Encoder
	switch encoding {
	case PKCS12LegacyDES:
		// 3DES-CBC: works everywhere including iOS mobileconfig SecPKCS12Import
		encoder = gopkcs12.LegacyDES
	default:
		// AES-256-CBC + SHA-256 HMAC: required for Windows 11 22H2+ (blocks RC2-40bit)
		encoder = gopkcs12.Modern
	}

	pfxData, err := encoder.Encode(clientKey, clientCert, chain, password)
	if err != nil {
		return nil, fmt.Errorf("failed to encode PKCS#12: %w", err)
	}

	return pfxData, nil
}

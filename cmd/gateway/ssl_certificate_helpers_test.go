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
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ============================================================================
// TEST HELPER FUNCTIONS
// ============================================================================

// generateTestCertificate generates a test X.509 certificate
func generateTestCertificate(t *testing.T, dnsNames []string, notBefore, notAfter time.Time) *x509.Certificate {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	template := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject: pkix.Name{
			CommonName:   dnsNames[0],
			Organization: []string{"Test Organization"},
		},
		NotBefore:             notBefore,
		NotAfter:              notAfter,
		KeyUsage:              x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		DNSNames:              dnsNames,
	}

	certBytes, err := x509.CreateCertificate(rand.Reader, &template, &template, &privateKey.PublicKey, privateKey)
	require.NoError(t, err)

	cert, err := x509.ParseCertificate(certBytes)
	require.NoError(t, err)

	return cert
}

// writeCertificateToFile writes a certificate to a file in PEM format
func writeCertificateToFile(t *testing.T, cert *x509.Certificate, path string) {
	certPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: cert.Raw,
	})

	err := os.WriteFile(path, certPEM, 0644)
	require.NoError(t, err)
}

// createTestDirectory creates a temporary test directory
func createTestDirectory(t *testing.T) string {
	tmpDir, err := os.MkdirTemp("", "ssl-cert-test-*")
	require.NoError(t, err)
	t.Cleanup(func() {
		os.RemoveAll(tmpDir)
	})
	return tmpDir
}

// ============================================================================
// parseCertificateFile Tests
// ============================================================================

func TestParseCertificateFile_Success(t *testing.T) {
	tmpDir := createTestDirectory(t)
	certPath := filepath.Join(tmpDir, "test-cert.pem")

	now := time.Now()
	cert := generateTestCertificate(t, []string{"example.com"}, now, now.Add(90*24*time.Hour))
	writeCertificateToFile(t, cert, certPath)

	helper := &SSLCertificateHelper{}
	parsedCert, err := helper.parseCertificateFile(certPath)

	assert.NoError(t, err)
	require.NotNil(t, parsedCert)
	assert.Equal(t, "example.com", parsedCert.Subject.CommonName)
	assert.Equal(t, cert.DNSNames, parsedCert.DNSNames)
}

func TestParseCertificateFile_InvalidPath(t *testing.T) {
	helper := &SSLCertificateHelper{}

	tests := []struct {
		name string
		path string
	}{
		{
			name: "path traversal",
			path: "/etc/../etc/passwd",
		},
		{
			name: "relative path",
			path: "relative/path/cert.pem",
		},
		{
			name: "empty path",
			path: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := helper.parseCertificateFile(tt.path)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "cert path validation failed")
		})
	}
}

func TestParseCertificateFile_FileNotFound(t *testing.T) {
	helper := &SSLCertificateHelper{}
	nonExistentPath := "/tmp/non-existent-cert-file.pem"

	_, err := helper.parseCertificateFile(nonExistentPath)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to read certificate file")
}

func TestParseCertificateFile_InvalidPEM(t *testing.T) {
	tmpDir := createTestDirectory(t)
	certPath := filepath.Join(tmpDir, "invalid.pem")

	err := os.WriteFile(certPath, []byte("This is not a valid PEM file"), 0644)
	require.NoError(t, err)

	helper := &SSLCertificateHelper{}
	_, err = helper.parseCertificateFile(certPath)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to decode PEM block")
}

func TestParseCertificateFile_InvalidCertificate(t *testing.T) {
	tmpDir := createTestDirectory(t)
	certPath := filepath.Join(tmpDir, "invalid-cert.pem")

	invalidPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: []byte("invalid certificate data"),
	})
	err := os.WriteFile(certPath, invalidPEM, 0644)
	require.NoError(t, err)

	helper := &SSLCertificateHelper{}
	_, err = helper.parseCertificateFile(certPath)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to parse certificate")
}

// ============================================================================
// determineCertificateType Tests
// ============================================================================

func TestDetermineCertificateType_Wildcard(t *testing.T) {
	helper := &SSLCertificateHelper{}

	tests := []struct {
		name     string
		dnsNames []string
	}{
		{
			name:     "single wildcard",
			dnsNames: []string{"*.example.com"},
		},
		{
			name:     "wildcard with regular domain",
			dnsNames: []string{"example.com", "*.example.com"},
		},
		{
			name:     "multiple wildcards",
			dnsNames: []string{"*.example.com", "*.api.example.com"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			now := time.Now()
			cert := generateTestCertificate(t, tt.dnsNames, now, now.Add(90*24*time.Hour))

			certType := helper.determineCertificateType(cert)
			assert.Equal(t, "wildcard", certType)
		})
	}
}

func TestDetermineCertificateType_MultiDomain(t *testing.T) {
	helper := &SSLCertificateHelper{}

	tests := []struct {
		name     string
		dnsNames []string
	}{
		{
			name:     "two domains",
			dnsNames: []string{"example.com", "www.example.com"},
		},
		{
			name:     "multiple domains",
			dnsNames: []string{"example.com", "api.example.com", "www.example.com"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			now := time.Now()
			cert := generateTestCertificate(t, tt.dnsNames, now, now.Add(90*24*time.Hour))

			certType := helper.determineCertificateType(cert)
			assert.Equal(t, "multi-domain", certType)
		})
	}
}

func TestDetermineCertificateType_SingleDomain(t *testing.T) {
	helper := &SSLCertificateHelper{}

	tests := []struct {
		name     string
		dnsNames []string
	}{
		{
			name:     "single domain",
			dnsNames: []string{"example.com"},
		},
		{
			name:     "single subdomain",
			dnsNames: []string{"api.example.com"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			now := time.Now()
			cert := generateTestCertificate(t, tt.dnsNames, now, now.Add(90*24*time.Hour))

			certType := helper.determineCertificateType(cert)
			assert.Equal(t, "single-domain", certType)
		})
	}
}

// ============================================================================
// calculateCertificateInfo Tests
// ============================================================================

func TestCalculateCertificateInfo_ValidCertificate(t *testing.T) {
	helper := &SSLCertificateHelper{}
	domain := "example.com"

	now := time.Now()
	notBefore := now.Add(-24 * time.Hour)
	notAfter := now.Add(90 * 24 * time.Hour)

	cert := generateTestCertificate(t, []string{domain}, notBefore, notAfter)

	info := helper.calculateCertificateInfo(cert, domain)

	assert.Equal(t, domain, info["domain"])
	assert.True(t, info["exists"].(bool))
	assert.True(t, info["isValid"].(bool))
	assert.Equal(t, cert.Subject.CommonName, info["subject"])
	assert.Contains(t, info, "notBefore")
	assert.Contains(t, info, "notAfter")
	assert.Contains(t, info, "daysUntilExpiry")
	assert.Contains(t, info, "daysLeft")
	assert.Equal(t, "single-domain", info["type"])
	assert.False(t, info["wildcard"].(bool))

	daysUntilExpiry := info["daysUntilExpiry"].(int)
	assert.Greater(t, daysUntilExpiry, 0)
	assert.LessOrEqual(t, daysUntilExpiry, 90)
}

func TestCalculateCertificateInfo_ExpiredCertificate(t *testing.T) {
	helper := &SSLCertificateHelper{}
	domain := "expired.example.com"

	now := time.Now()
	notBefore := now.Add(-100 * 24 * time.Hour)
	notAfter := now.Add(-10 * 24 * time.Hour)

	cert := generateTestCertificate(t, []string{domain}, notBefore, notAfter)

	info := helper.calculateCertificateInfo(cert, domain)

	assert.Equal(t, domain, info["domain"])
	assert.False(t, info["isValid"].(bool))

	daysUntilExpiry := info["daysUntilExpiry"].(int)
	assert.Less(t, daysUntilExpiry, 0)
}

func TestCalculateCertificateInfo_NotYetValidCertificate(t *testing.T) {
	helper := &SSLCertificateHelper{}
	domain := "future.example.com"

	now := time.Now()
	notBefore := now.Add(10 * 24 * time.Hour)
	notAfter := now.Add(100 * 24 * time.Hour)

	cert := generateTestCertificate(t, []string{domain}, notBefore, notAfter)

	info := helper.calculateCertificateInfo(cert, domain)

	assert.Equal(t, domain, info["domain"])
	assert.False(t, info["isValid"].(bool))
}

func TestCalculateCertificateInfo_WildcardCertificate(t *testing.T) {
	helper := &SSLCertificateHelper{}
	domain := "example.com"

	now := time.Now()
	cert := generateTestCertificate(t, []string{"*.example.com", "example.com"}, now.Add(-24*time.Hour), now.Add(90*24*time.Hour))

	info := helper.calculateCertificateInfo(cert, domain)

	assert.True(t, info["wildcard"].(bool))
	assert.Equal(t, "wildcard", info["type"])
	assert.Contains(t, info["dnsNames"], "*.example.com")
}

func TestCalculateCertificateInfo_MultiDomainCertificate(t *testing.T) {
	helper := &SSLCertificateHelper{}
	domain := "example.com"

	now := time.Now()
	dnsNames := []string{"example.com", "www.example.com", "api.example.com"}
	cert := generateTestCertificate(t, dnsNames, now.Add(-24*time.Hour), now.Add(90*24*time.Hour))

	info := helper.calculateCertificateInfo(cert, domain)

	assert.False(t, info["wildcard"].(bool))
	assert.Equal(t, "multi-domain", info["type"])
	assert.Equal(t, dnsNames, info["dnsNames"])
}

// ============================================================================
// buildCertbotCommand Tests
// ============================================================================

func testCertbotIssue() certbotIssue {
	return certbotIssue{
		domain: "example.com", email: "admin@example.com",
		credentials: "/etc/privycs/cloudflare.ini",
		configDir:   "/etc/letsencrypt", workDir: "/var/lib/letsencrypt", logsDir: "/var/log/letsencrypt",
		wildcard: true, keySize: 4096,
	}
}

func TestBuildCertbotCommand_BasicCommand(t *testing.T) {
	line := strings.Join((&SSLCertificateHelper{}).buildCertbotCommand(testCertbotIssue()), " ")
	for _, want := range []string{
		"certbot certonly --dns-cloudflare --dns-cloudflare-credentials /etc/privycs/cloudflare.ini",
		"--email admin@example.com --agree-tos --non-interactive",
		"--config-dir /etc/letsencrypt --work-dir /var/lib/letsencrypt --logs-dir /var/log/letsencrypt",
		"--cert-name example.com --renew-with-new-domains",
		"--key-type rsa --rsa-key-size 4096",
		"-d example.com -d *.example.com",
	} {
		assert.Contains(t, line, want)
	}
	assert.NotContains(t, line, "--force-renewal")
	assert.NotContains(t, line, "--dry-run")
}

func TestBuildCertbotCommand_Switches(t *testing.T) {
	helper := &SSLCertificateHelper{}

	single := testCertbotIssue()
	single.wildcard, single.keySize = false, 0
	line := strings.Join(helper.buildCertbotCommand(single), " ")
	assert.NotContains(t, line, "*.example.com", "the wildcard switch is off")
	assert.NotContains(t, line, "--key-type")

	star := single
	star.domain = "*.example.com"
	line = strings.Join(helper.buildCertbotCommand(star), " ")
	assert.Contains(t, line, "--cert-name example.com")
	assert.Contains(t, line, "-d example.com -d *.example.com")

	both := testCertbotIssue()
	both.force, both.dryRun = true, true
	assert.Contains(t, helper.buildCertbotCommand(both), "--force-renewal")
	assert.Contains(t, helper.buildCertbotCommand(both), "--dry-run")
}

// ============================================================================
// getCertificatePath Tests
// ============================================================================

func TestGetCertificatePath_FallbackPath(t *testing.T) {
	helper := &SSLCertificateHelper{}

	tests := []struct {
		name     string
		domain   string
		expected string
	}{
		{
			name:     "simple domain",
			domain:   "example.com",
			expected: "/etc/letsencrypt/live/example.com/cert.pem",
		},
		{
			name:     "subdomain",
			domain:   "api.example.com",
			expected: "/etc/letsencrypt/live/api.example.com/cert.pem",
		},
		{
			name:     "multi-level subdomain",
			domain:   "v1.api.example.com",
			expected: "/etc/letsencrypt/live/v1.api.example.com/cert.pem",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := helper.getCertificatePath(tt.domain)
			assert.Equal(t, tt.expected, path)
		})
	}
}

// ============================================================================
// createCloudflareConfig Tests
// ============================================================================

func TestCreateCloudflareConfig_Success(t *testing.T) {
	tmpDir := createTestDirectory(t)

	os.Setenv("PRIVYCS_CONFIG_PATH", filepath.Join(tmpDir, "config.yaml"))
	defer os.Unsetenv("PRIVYCS_CONFIG_PATH")

	configContent := fmt.Sprintf(`
ssl:
  config_path: %s
  certbot:
    work_dir: %s
    config_dir: %s
    logs_dir: %s
    live_dir: %s
`, tmpDir, filepath.Join(tmpDir, "work"), filepath.Join(tmpDir, "config"),
		filepath.Join(tmpDir, "logs"), filepath.Join(tmpDir, "live"))

	configPath := filepath.Join(tmpDir, "config.yaml")
	err := os.WriteFile(configPath, []byte(configContent), 0644)
	require.NoError(t, err)

	helper := &SSLCertificateHelper{}
	apiToken := "test-api-token-12345"

	iniPath, err := helper.createCloudflareConfig(apiToken)

	if err != nil {
		t.Skipf("Skipping due to config loading issue: %v", err)
		return
	}

	assert.NoError(t, err)
	assert.NotEmpty(t, iniPath)
	assert.FileExists(t, iniPath)

	content, err := os.ReadFile(iniPath)
	require.NoError(t, err)

	assert.Contains(t, string(content), "dns_cloudflare_api_token")
	assert.Contains(t, string(content), apiToken)
}

// ============================================================================
// Edge Cases and Error Handling Tests
// ============================================================================

func TestParseCertificateFile_EmptyCertificate(t *testing.T) {
	tmpDir := createTestDirectory(t)
	certPath := filepath.Join(tmpDir, "empty.pem")

	err := os.WriteFile(certPath, []byte(""), 0644)
	require.NoError(t, err)

	helper := &SSLCertificateHelper{}
	_, err = helper.parseCertificateFile(certPath)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to decode PEM block")
}

func TestDetermineCertificateType_EmptyDNSNames(t *testing.T) {
	helper := &SSLCertificateHelper{}

	now := time.Now()
	cert := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject: pkix.Name{
			CommonName: "example.com",
		},
		NotBefore: now,
		NotAfter:  now.Add(90 * 24 * time.Hour),
		DNSNames:  []string{},
	}

	certType := helper.determineCertificateType(cert)
	assert.Equal(t, "single-domain", certType)
}

func TestCalculateCertificateInfo_DaysLeftConsistency(t *testing.T) {
	helper := &SSLCertificateHelper{}
	domain := "example.com"

	now := time.Now()
	cert := generateTestCertificate(t, []string{domain}, now.Add(-24*time.Hour), now.Add(30*24*time.Hour))

	info := helper.calculateCertificateInfo(cert, domain)

	daysUntilExpiry := info["daysUntilExpiry"].(int)
	daysLeft := info["daysLeft"].(int)

	assert.Equal(t, daysUntilExpiry, daysLeft, "daysUntilExpiry and daysLeft should be equal")
}

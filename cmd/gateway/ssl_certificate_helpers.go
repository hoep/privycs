package main

import (
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/security"
)

// SSLCertificateHelper provides utility functions for SSL certificate operations
type SSLCertificateHelper struct{}

// parseCertificateFile parses a certificate file and returns the x509 certificate
func (h *SSLCertificateHelper) parseCertificateFile(certPath string) (*x509.Certificate, error) {
	// Validate path to prevent directory traversal
	if err := security.ValidatePath(certPath); err != nil {
		return nil, fmt.Errorf("cert path validation failed for '%s': %w", certPath, err)
	}

	// Read the certificate file with sudo if needed
	var certData []byte
	var err error

	// First try normal read
	certData, err = os.ReadFile(certPath) // #nosec G304 -- path validated by security.ValidatePath above
	if err != nil {
		// If permission denied, try with sudo
		if os.IsPermission(err) {
			// Validate cat command
			if err := security.ValidateCommand("cat"); err != nil {
				return nil, fmt.Errorf("command validation failed: %w", err)
			}

			// Validate arguments
			args := []string{"cat", certPath}
			if err := security.ValidateArguments(args); err != nil {
				return nil, fmt.Errorf("argument validation failed: %w", err)
			}

			cmd := exec.Command("sudo", args...) // #nosec G204 -- arguments validated by security.ValidateArguments
			certData, err = cmd.Output()
			if err != nil {
				return nil, fmt.Errorf("failed to read certificate file: %w", err)
			}
		} else {
			return nil, fmt.Errorf("failed to read certificate file: %w", err)
		}
	}

	// Decode PEM block
	block, _ := pem.Decode(certData)
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block")
	}

	// Parse the certificate
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse certificate: %w", err)
	}

	return cert, nil
}

// determineCertificateType determines the type of certificate based on DNS names
func (h *SSLCertificateHelper) determineCertificateType(cert *x509.Certificate) string {
	// Check if any DNS name is a wildcard
	for _, name := range cert.DNSNames {
		if strings.HasPrefix(name, "*.") {
			return "wildcard"
		}
	}

	// Check if it's a multi-domain certificate
	if len(cert.DNSNames) > 1 {
		return "multi-domain"
	}

	// Single domain certificate
	return "single-domain"
}

// createWorkingDirectories creates necessary working directories for certbot
func (h *SSLCertificateHelper) createWorkingDirectories() (string, string, string, error) {
	// Load configuration to get dynamic paths
	config, err := loadPrivycsConfig()
	if err != nil {
		return "", "", "", fmt.Errorf("failed to load config: %w", err)
	}

	certbotWorkDir := config.SSL.Certbot.WorkDir
	certbotConfigDir := config.SSL.Certbot.ConfigDir
	certbotLogsDir := config.SSL.Certbot.LogsDir

	// Ensure working directories exist
	for _, dir := range []string{certbotWorkDir, certbotConfigDir, certbotLogsDir} {
		// Certbot working directories - owner + group access
		if err := os.MkdirAll(dir, 0750); err != nil {
			return "", "", "", fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	return certbotWorkDir, certbotConfigDir, certbotLogsDir, nil
}

// createCloudflareConfig creates cloudflare.ini configuration file
func (h *SSLCertificateHelper) createCloudflareConfig(apiToken string) (string, error) {
	// Load configuration to get dynamic paths
	config, err := loadPrivycsConfig()
	if err != nil {
		return "", fmt.Errorf("failed to load config: %w", err)
	}

	configDir := config.SSL.ConfigPath
	cloudflareIniPath := filepath.Join(configDir, "cloudflare.ini")

	// Ensure config directory exists
	if err := os.MkdirAll(configDir, 0700); err != nil {
		return "", fmt.Errorf("failed to create config directory: %w", err)
	}

	// Write cloudflare configuration
	cloudflareConfig := fmt.Sprintf("# Cloudflare API credentials for DNS challenge\n# Get your API token from: https://dash.cloudflare.com/profile/api-tokens\n# Required permissions: Zone:Read, DNS:Edit for all zones\n\ndns_cloudflare_api_token = %s\n", apiToken)
	if err := os.WriteFile(cloudflareIniPath, []byte(cloudflareConfig), 0600); err != nil {
		return "", fmt.Errorf("failed to write cloudflare config: %w", err)
	}

	return cloudflareIniPath, nil
}

// buildCertbotCommand builds the certbot command arguments
func (h *SSLCertificateHelper) buildCertbotCommand(domain, email, cloudflareIniPath, certbotConfigDir, certbotWorkDir, certbotLogsDir string, force, dryRun bool) []string {
	// Execute certificate generation with real-time output using sudo
	// Always generate wildcard certificate for maximum flexibility
	certDomains := []string{"-d", domain, "-d", fmt.Sprintf("*.%s", domain)}

	cmdArgs := []string{"certbot", "certonly",
		"--dns-cloudflare",
		"--dns-cloudflare-credentials", cloudflareIniPath,
		"--email", email,
		"--agree-tos",
		"--non-interactive",
		"--config-dir", certbotConfigDir,
		"--work-dir", certbotWorkDir,
		"--logs-dir", certbotLogsDir}

	if force {
		cmdArgs = append(cmdArgs, "--force-renewal")
	}

	// Add domain and wildcard
	cmdArgs = append(cmdArgs, certDomains...)

	if dryRun {
		cmdArgs = append(cmdArgs, "--dry-run")
	}

	return cmdArgs
}

// calculateCertificateInfo calculates certificate information for status response
func (h *SSLCertificateHelper) calculateCertificateInfo(certInfo *x509.Certificate, domain string) map[string]interface{} {
	// Calculate days until expiry
	daysUntilExpiry := int(time.Until(certInfo.NotAfter).Hours() / 24)
	isValid := time.Now().After(certInfo.NotBefore) && time.Now().Before(certInfo.NotAfter)

	// Check if it's a wildcard certificate
	isWildcard := false
	for _, name := range certInfo.DNSNames {
		if strings.HasPrefix(name, "*.") {
			isWildcard = true
			break
		}
	}

	return map[string]interface{}{
		"domain":  domain,
		"exists":  true,
		"isValid": isValid,
		"valid":   isValid, // alias: the not-found path returns "valid"; keep both keys consistent so either reader is correct

		"issuer":          certInfo.Issuer.CommonName,
		"subject":         certInfo.Subject.CommonName,
		"notBefore":       certInfo.NotBefore.Format("2006-01-02 15:04:05"),
		"notAfter":        certInfo.NotAfter.Format("2006-01-02 15:04:05"),
		"daysUntilExpiry": daysUntilExpiry,
		"daysLeft":        daysUntilExpiry, // For frontend compatibility
		"dnsNames":        certInfo.DNSNames,
		"wildcard":        isWildcard,
		"type":            h.determineCertificateType(certInfo),
	}
}

// getCertificatePath returns the path to the certificate file for a domain.
func (h *SSLCertificateHelper) getCertificatePath(domain string) string {
	// certbot names a wildcard cert's lineage by its BASE domain (no "*." prefix),
	// so a configured domain of "*.example.com" lives under .../live/example.com/.
	// Without stripping it, the lookup misses a perfectly valid wildcard cert, the
	// status reports exists=false, and the UI renders it as "Invalid".
	domain = strings.TrimPrefix(domain, "*.")

	// Load configuration to get dynamic paths
	config, err := loadPrivycsConfig()
	if err != nil {
		// Fallback to system default path if config loading fails
		return fmt.Sprintf("/etc/letsencrypt/live/%s/cert.pem", domain)
	}

	return filepath.Join(config.SSL.Certbot.LiveDir, domain, "cert.pem")
}

// parseCertificateForDomain resolves the certificate that actually SERVES `domain`,
// honoring wildcard lineages. certbot names a "*.example.com" cert by its base domain
// "example.com", so a status request for a subdomain like "app.example.com" finds no
// "app.example.com" lineage and would otherwise report "not found" -> the dashboard
// renders a perfectly valid wildcard cert as "Invalid". This walks up the parent
// domains and accepts a parent's cert ONLY if its SAN actually covers `domain`
// (VerifyHostname does RFC-6125 wildcard matching), so an uncovered subdomain still
// correctly reports not-found. Returns the resolved cert and the path it came from.
func (h *SSLCertificateHelper) parseCertificateForDomain(domain string) (*x509.Certificate, string, error) {
	// 1) exact lineage for the requested domain
	exactPath := h.getCertificatePath(domain)
	if certInfo, err := h.parseCertificateFile(exactPath); err == nil {
		return certInfo, exactPath, nil
	}

	// 2) walk up parent domains; accept a parent cert only if it covers `domain`
	parent := strings.TrimPrefix(domain, "*.")
	for {
		idx := strings.IndexByte(parent, '.')
		if idx < 0 {
			break
		}
		parent = parent[idx+1:]
		if !strings.Contains(parent, ".") {
			break // stop before a TLD-only lineage (e.g. "com")
		}
		parentPath := h.getCertificatePath(parent)
		if certInfo, err := h.parseCertificateFile(parentPath); err == nil {
			if certInfo.VerifyHostname(domain) == nil {
				return certInfo, parentPath, nil
			}
		}
	}

	// 3) nothing covers it -> surface the original exact-path error
	certInfo, err := h.parseCertificateFile(exactPath)
	return certInfo, exactPath, err
}

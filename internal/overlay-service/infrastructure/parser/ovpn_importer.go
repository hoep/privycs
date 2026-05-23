package parser

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

// ImportResult contains the results of importing a single .ovpn file
type ImportResult struct {
	FileName    string
	ExitName    string
	Hostname    string
	Port        int
	Protocol    string
	CountryCode string
	City        string
	AuthType    string
	HasTLS      bool
	Success     bool
	Error       string
	Warnings    []string
}

// BulkImportResult contains the results of a bulk import operation
type BulkImportResult struct {
	ProviderName      string
	ProviderType      value_objects.OpenVPNProviderType
	TotalFiles        int
	SuccessfulImports int
	FailedImports     int
	SkippedDuplicates int
	Results           []ImportResult
	SharedCA          string // Common CA across all files
	SharedCert        string // Common client cert (if any)
	SharedKey         string // Common client key (if any)
	SharedTLSAuth     string // Common TLS auth key (if any)
	SharedTLSCrypt    string // Common TLS crypt key (if any)
	TLSAuthDirection  *int
	AuthType          value_objects.OpenVPNAuthType
	DefaultCipher     string
	DefaultAuth       string
}

// Importer handles .ovpn file imports
type Importer struct {
	parser *Parser
}

// NewImporter creates a new .ovpn importer
func NewImporter() *Importer {
	return &Importer{
		parser: NewParser(),
	}
}

// ImportSingle imports a single .ovpn file
func (i *Importer) ImportSingle(filename string, content []byte) (*ImportResult, *OVPNConfig, error) {
	result := &ImportResult{
		FileName: filename,
		Warnings: make([]string, 0),
	}

	// Parse the config
	config, err := i.parser.Parse(string(content))
	if err != nil {
		result.Error = err.Error()
		result.Success = false
		return result, nil, err
	}

	config.FileName = filename
	result.Warnings = append(result.Warnings, config.Warnings...)

	// Extract basic info
	if primary := config.GetPrimaryRemote(); primary != nil {
		result.Hostname = primary.Hostname
		result.Port = config.GetEffectivePort()
		result.Protocol = config.GetEffectiveProtocol()
	}

	// Generate exit name from filename or hostname
	result.ExitName = i.generateExitName(filename, result.Hostname)

	// Extract geo
	result.CountryCode, result.City = i.extractGeo(filename, result.Hostname)

	// Auth type
	result.AuthType = config.GetAuthType()

	// TLS security
	result.HasTLS = config.HasTLSSecurity()

	result.Success = true
	return result, config, nil
}

// ImportZip imports multiple .ovpn files from a ZIP archive
func (i *Importer) ImportZip(zipContent []byte, providerName string, providerType value_objects.OpenVPNProviderType) (*BulkImportResult, []*OVPNConfig, error) {
	result := &BulkImportResult{
		ProviderName: providerName,
		ProviderType: providerType,
		Results:      make([]ImportResult, 0),
	}

	configs := make([]*OVPNConfig, 0)

	// Open ZIP
	reader, err := zip.NewReader(bytes.NewReader(zipContent), int64(len(zipContent)))
	if err != nil {
		return nil, nil, fmt.Errorf("failed to open ZIP: %w", err)
	}

	seenExitNames := make(map[string]bool)

	for _, file := range reader.File {
		// Skip directories
		if file.FileInfo().IsDir() {
			continue
		}

		// Only process .ovpn and .conf files
		ext := strings.ToLower(filepath.Ext(file.Name))
		if ext != ".ovpn" && ext != ".conf" {
			continue
		}

		result.TotalFiles++

		// Read file content
		rc, err := file.Open()
		if err != nil {
			result.Results = append(result.Results, ImportResult{
				FileName: file.Name,
				Error:    fmt.Sprintf("failed to open: %v", err),
				Success:  false,
			})
			result.FailedImports++
			continue
		}

		content, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			result.Results = append(result.Results, ImportResult{
				FileName: file.Name,
				Error:    fmt.Sprintf("failed to read: %v", err),
				Success:  false,
			})
			result.FailedImports++
			continue
		}

		// Import single file
		importResult, config, err := i.ImportSingle(filepath.Base(file.Name), content)
		if err != nil {
			result.FailedImports++
			result.Results = append(result.Results, *importResult)
			continue
		}

		// Check for duplicates
		if seenExitNames[importResult.ExitName] {
			importResult.Success = false
			importResult.Error = "duplicate exit name"
			result.SkippedDuplicates++
			result.Results = append(result.Results, *importResult)
			continue
		}
		seenExitNames[importResult.ExitName] = true

		result.SuccessfulImports++
		result.Results = append(result.Results, *importResult)
		configs = append(configs, config)
	}

	// Extract shared configuration from first successful config
	if len(configs) > 0 {
		first := configs[0]
		result.SharedCA = first.CACertificate
		result.SharedCert = first.ClientCertificate
		result.SharedKey = first.ClientKey
		result.SharedTLSAuth = first.TLSAuthKey
		result.SharedTLSCrypt = first.TLSCryptKey
		result.TLSAuthDirection = first.TLSAuthDirection
		result.DefaultCipher = first.Cipher
		result.DefaultAuth = first.Auth

		// Determine auth type
		switch first.GetAuthType() {
		case "certificate":
			result.AuthType = value_objects.Certificate
		case "userpass":
			result.AuthType = value_objects.UserPass
		case "certificate_userpass":
			result.AuthType = value_objects.CertificateUserPass
		default:
			result.AuthType = value_objects.Certificate
		}
	}

	return result, configs, nil
}

// ImportMultiple imports multiple individual .ovpn files
func (i *Importer) ImportMultiple(files map[string][]byte, providerName string, providerType value_objects.OpenVPNProviderType) (*BulkImportResult, []*OVPNConfig, error) {
	result := &BulkImportResult{
		ProviderName: providerName,
		ProviderType: providerType,
		Results:      make([]ImportResult, 0),
		TotalFiles:   len(files),
	}

	configs := make([]*OVPNConfig, 0)
	seenExitNames := make(map[string]bool)

	for filename, content := range files {
		importResult, config, err := i.ImportSingle(filename, content)
		if err != nil {
			result.FailedImports++
			result.Results = append(result.Results, *importResult)
			continue
		}

		// Check for duplicates
		if seenExitNames[importResult.ExitName] {
			importResult.Success = false
			importResult.Error = "duplicate exit name"
			result.SkippedDuplicates++
			result.Results = append(result.Results, *importResult)
			continue
		}
		seenExitNames[importResult.ExitName] = true

		result.SuccessfulImports++
		result.Results = append(result.Results, *importResult)
		configs = append(configs, config)
	}

	// Extract shared configuration
	if len(configs) > 0 {
		first := configs[0]
		result.SharedCA = first.CACertificate
		result.SharedCert = first.ClientCertificate
		result.SharedKey = first.ClientKey
		result.SharedTLSAuth = first.TLSAuthKey
		result.SharedTLSCrypt = first.TLSCryptKey
		result.TLSAuthDirection = first.TLSAuthDirection
		result.DefaultCipher = first.Cipher
		result.DefaultAuth = first.Auth

		switch first.GetAuthType() {
		case "certificate":
			result.AuthType = value_objects.Certificate
		case "userpass":
			result.AuthType = value_objects.UserPass
		case "certificate_userpass":
			result.AuthType = value_objects.CertificateUserPass
		default:
			result.AuthType = value_objects.Certificate
		}
	}

	return result, configs, nil
}

// generateExitName creates a standardized exit name
func (i *Importer) generateExitName(filename, hostname string) string {
	// Try from filename first
	name := strings.TrimSuffix(filepath.Base(filename), filepath.Ext(filename))

	// Clean up the name
	name = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			return r
		}
		return '-'
	}, name)

	// Remove consecutive dashes
	for strings.Contains(name, "--") {
		name = strings.ReplaceAll(name, "--", "-")
	}

	// Trim dashes from ends
	name = strings.Trim(name, "-")

	// Limit length
	if len(name) > 50 {
		name = name[:50]
	}

	// If name is empty or too short, use hostname
	if len(name) < 3 {
		name = strings.Split(hostname, ".")[0]
		name = strings.Map(func(r rune) rune {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' {
				return r
			}
			return '-'
		}, name)
	}

	return name
}

// extractGeo attempts to extract geographic information
func (i *Importer) extractGeo(filename, hostname string) (countryCode, city string) {
	// Try filename first
	countryCode, city = ExtractGeoFromFilename(filename)
	if countryCode != "" {
		return
	}

	// Try hostname
	countryCode, city = ExtractGeoFromHostname(hostname)
	return
}

// CreateProviderFromImport creates a provider entity from import results
func (i *Importer) CreateProviderFromImport(
	agentID string,
	result *BulkImportResult,
) (*entities.OpenVPNOverlayProvider, error) {
	if result.SharedCA == "" {
		return nil, fmt.Errorf("no CA certificate found in imported files")
	}

	provider, err := entities.NewOpenVPNOverlayProvider(
		agentID,
		result.ProviderName,
		result.ProviderType,
		result.AuthType,
		result.SharedCA,
	)
	if err != nil {
		return nil, err
	}

	// Set client certificate if available
	if result.SharedCert != "" && result.SharedKey != "" {
		if err := provider.SetClientCertificate(result.SharedCert, result.SharedKey); err != nil {
			return nil, err
		}
	}

	// Set TLS security
	if result.SharedTLSCrypt != "" {
		if err := provider.SetTLSCrypt(result.SharedTLSCrypt); err != nil {
			return nil, err
		}
	} else if result.SharedTLSAuth != "" {
		dir := 1 // Default direction
		if result.TLSAuthDirection != nil {
			dir = *result.TLSAuthDirection
		}
		if err := provider.SetTLSAuth(result.SharedTLSAuth, dir); err != nil {
			return nil, err
		}
	}

	// Set cipher and auth
	if result.DefaultCipher != "" || result.DefaultAuth != "" {
		cipher := result.DefaultCipher
		if cipher == "" {
			cipher = "AES-256-GCM"
		}
		auth := result.DefaultAuth
		if auth == "" {
			auth = "SHA512"
		}
		provider.DefaultCipher = cipher
		provider.DefaultAuth = auth
	}

	return provider, nil
}

// CreateExitFromConfig creates an exit entity from a parsed config
func (i *Importer) CreateExitFromConfig(
	providerID int,
	result *ImportResult,
	config *OVPNConfig,
) (*entities.OpenVPNOverlayExit, error) {
	exit, err := entities.NewOpenVPNOverlayExit(
		providerID,
		result.ExitName,
		result.Hostname,
		result.Port,
		result.Protocol,
	)
	if err != nil {
		return nil, err
	}

	// Set geo if available
	if result.CountryCode != "" {
		if err := exit.SetGeoLocation(result.CountryCode, "", result.City, "", 0, 0); err != nil {
			// Non-fatal, just log warning
		}
	}

	// Set cipher/auth overrides if different from defaults
	if config.Cipher != "" {
		exit.Cipher = &config.Cipher
	}
	if config.Auth != "" {
		exit.Auth = &config.Auth
	}

	return exit, nil
}

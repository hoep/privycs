package use_cases

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/application/services"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/repositories"
	"github.com/hoep/privycs/internal/overlay-service/infrastructure/config"
)

// ImportOverlayProviderUseCase handles importing overlay provider configurations
type ImportOverlayProviderUseCase struct {
	configImportService *services.ConfigImportService
	providerRepository  repositories.OverlayProviderRepository
	importRepository    repositories.ConfigImportRepository
}

// NewImportOverlayProviderUseCase creates a new import use case instance
func NewImportOverlayProviderUseCase(
	configImportService *services.ConfigImportService,
	providerRepository repositories.OverlayProviderRepository,
	importRepository repositories.ConfigImportRepository,
) *ImportOverlayProviderUseCase {
	return &ImportOverlayProviderUseCase{
		configImportService: configImportService,
		providerRepository:  providerRepository,
		importRepository:    importRepository,
	}
}

// ImportRequest contains the import request parameters (global provider pool)
type ImportRequest struct {
	ProviderName string
	CountryCode  *string
	City         *string
	ConfigFile   string // base64 encoded .conf file
	ImportedBy   *string
}

// ImportResponse contains the import result
type ImportResponse struct {
	ProviderID   uuid.UUID
	ImportID     uuid.UUID
	ImportStatus entities.ImportStatus
	Warnings     []string
}

// Execute performs the complete provider import operation
func (uc *ImportOverlayProviderUseCase) Execute(
	ctx context.Context,
	req *ImportRequest,
) (*ImportResponse, error) {
	// Step 1: Parse configuration directly (NO interface_config_imports table)
	parsedConfig, warnings, err := uc.parseConfiguration(req.ConfigFile)
	if err != nil {
		return nil, fmt.Errorf("parse config failed: %w", err)
	}

	// Step 2: Extract provider from parsed config
	provider, err := uc.extractProviderFromParsed(req, parsedConfig)
	if err != nil {
		return nil, fmt.Errorf("extract provider failed: %w", err)
	}

	// Step 3: Save provider directly to overlay_providers table
	if err := uc.providerRepository.Create(ctx, provider); err != nil {
		return nil, fmt.Errorf("save provider failed: %w", err)
	}

	return &ImportResponse{
		ProviderID:   provider.ID,
		ImportID:     provider.ID, // Use provider ID as import ID
		ImportStatus: entities.ImportSuccess,
		Warnings:     warnings,
	}, nil
}

// parseConfiguration parses base64-encoded WireGuard config
func (uc *ImportOverlayProviderUseCase) parseConfiguration(configFile string) (*config.ParsedConfig, []string, error) {
	// Decode base64
	decoded, err := base64.StdEncoding.DecodeString(configFile)
	if err != nil {
		return nil, nil, fmt.Errorf("base64 decode failed: %w", err)
	}

	// Parse decoded config
	parser := config.NewWireGuardConfigParser()
	parsedConfig, err := parser.Parse(string(decoded))
	if err != nil {
		return nil, nil, err
	}

	// Collect warnings for missing optional fields
	var warnings []string
	if parsedConfig.InterfaceSection.MTU == 0 {
		warnings = append(warnings, "MTU not specified, will use default")
	}
	if len(parsedConfig.InterfaceSection.DNS) == 0 {
		warnings = append(warnings, "DNS not specified")
	}

	return parsedConfig, warnings, nil
}

// extractProviderFromParsed creates provider entity from parsed config
func (uc *ImportOverlayProviderUseCase) extractProviderFromParsed(
	req *ImportRequest,
	parsedConfig *config.ParsedConfig,
) (*entities.OverlayProvider, error) {
	if parsedConfig.InterfaceSection == nil {
		return nil, fmt.Errorf("no [Interface] section found in config")
	}
	if len(parsedConfig.Peers) == 0 {
		return nil, fmt.Errorf("no [Peer] sections found in config")
	}

	iface := parsedConfig.InterfaceSection
	peer := parsedConfig.Peers[0] // Use first peer

	// Validate required fields
	if iface.PrivateKey == "" {
		return nil, fmt.Errorf("missing PrivateKey in [Interface] section")
	}
	if len(iface.Address) == 0 {
		return nil, fmt.Errorf("missing Address in [Interface] section")
	}
	if peer.PublicKey == "" {
		return nil, fmt.Errorf("missing PublicKey in [Peer] section")
	}
	if peer.Endpoint == "" {
		return nil, fmt.Errorf("missing Endpoint in [Peer] section")
	}

	// Generate interface name
	interfaceName := generateInterfaceName(req.ProviderName, req.CountryCode)

	// Create provider entity
	provider, err := entities.NewOverlayProvider(
		req.ProviderName,
		interfaceName,
		iface.PrivateKey,
		iface.Address[0],
		peer.PublicKey,
		peer.Endpoint,
	)
	if err != nil {
		return nil, fmt.Errorf("create provider entity failed: %w", err)
	}

	// Set imported_by
	provider.ImportedBy = req.ImportedBy

	// Set optional fields
	uc.setOptionalFields(provider, req, iface, &peer)

	return provider, nil
}

// importConfiguration uses ConfigImportService to parse and validate config
func (uc *ImportOverlayProviderUseCase) importConfiguration(
	ctx context.Context,
	req *ImportRequest,
) (*services.ImportConfigResult, error) {
	importReq := &services.ImportConfigRequest{
		InterfaceID:  0, // 0 = No interface binding for global provider pool
		ImportType:   entities.ImportOverlayProvider,
		ConfigFile:   req.ConfigFile,
		ProviderName: &req.ProviderName,
		CountryCode:  req.CountryCode,
		ImportedBy:   req.ImportedBy,
	}

	return uc.configImportService.ImportConfig(ctx, importReq)
}

// extractProvider creates OverlayProvider entity from parsed config
func (uc *ImportOverlayProviderUseCase) extractProvider(
	req *ImportRequest,
	parsedConfig *config.ParsedConfig,
) (*entities.OverlayProvider, error) {
	// Validate interface configuration
	if parsedConfig.InterfaceSection == nil {
		return nil, fmt.Errorf("no interface configuration found in config file")
	}
	iface := parsedConfig.InterfaceSection

	if iface.PrivateKey == "" {
		return nil, fmt.Errorf("interface missing PrivateKey")
	}
	if len(iface.Address) == 0 {
		return nil, fmt.Errorf("interface missing Address")
	}

	// Validate peer configuration
	if len(parsedConfig.Peers) == 0 {
		return nil, fmt.Errorf("no peer configuration found in config file")
	}

	peer := parsedConfig.Peers[0]
	if peer.Endpoint == "" {
		return nil, fmt.Errorf("peer missing endpoint configuration")
	}
	if peer.PublicKey == "" {
		return nil, fmt.Errorf("peer missing PublicKey")
	}

	// Generate interface name from provider name
	interfaceName := generateInterfaceName(req.ProviderName, req.CountryCode)

	// Create provider entity (complete routing interface)
	provider, err := entities.NewOverlayProvider(
		req.ProviderName,
		interfaceName,
		iface.PrivateKey,
		iface.Address[0], // First address
		peer.PublicKey,
		peer.Endpoint,
	)
	if err != nil {
		return nil, fmt.Errorf("create provider entity failed: %w", err)
	}

	// Set imported_by if provided
	provider.ImportedBy = req.ImportedBy

	// Set optional fields
	uc.setOptionalFields(provider, req, iface, &peer)

	return provider, nil
}

// generateInterfaceName creates interface name from provider and country
func generateInterfaceName(providerName string, countryCode *string) string {
	// Clean provider name: lowercase, replace spaces with hyphens
	clean := strings.ToLower(providerName)
	clean = strings.ReplaceAll(clean, " ", "-")

	// Start with "wg-" prefix
	name := "wg-" + clean

	// Add country code if provided
	if countryCode != nil {
		name += "-" + strings.ToLower(*countryCode)
	}

	// Truncate to 15 characters max (WireGuard interface name limit)
	if len(name) > 15 {
		// Keep "wg-" prefix and truncate the rest
		if countryCode != nil {
			// Reserve space for country code: "wg-" (3) + clean + "-" (1) + country (2) = 6 overhead
			maxCleanLen := 15 - 6
			if len(clean) > maxCleanLen {
				clean = clean[:maxCleanLen]
			}
			name = "wg-" + clean + "-" + strings.ToLower(*countryCode)
		} else {
			// Just "wg-" prefix: 3 chars overhead
			name = name[:15]
		}
	}

	return name
}

// setOptionalFields sets optional provider fields from request and peer config
func (uc *ImportOverlayProviderUseCase) setOptionalFields(
	provider *entities.OverlayProvider,
	req *ImportRequest,
	iface *config.InterfaceConfig,
	peer *config.PeerConfig,
) {
	provider.CountryCode = req.CountryCode
	provider.City = req.City

	// Set client DNS from interface section
	if len(iface.DNS) > 0 {
		provider.ClientDNS = iface.DNS
	}

	// Set MTU from interface section
	if iface.MTU > 0 {
		provider.MTU = iface.MTU
	}

	// Set peer preshared key
	if peer.PresharedKey != "" {
		provider.PeerPresharedKey = &peer.PresharedKey
	}

	// Set peer allowed IPs
	if len(peer.AllowedIPs) > 0 {
		provider.PeerAllowedIPs = peer.AllowedIPs
	}

	// Set peer persistent keepalive
	if peer.PersistentKeepalive > 0 {
		provider.PeerPersistentKeepalive = peer.PersistentKeepalive
	}

	configSource := "imported"
	provider.ConfigSource = &configSource
}

// finalizeImport links provider and marks import as success/partial
func (uc *ImportOverlayProviderUseCase) finalizeImport(
	ctx context.Context,
	importResult *services.ImportConfigResult,
	providerID uuid.UUID,
) error {
	// Link provider to import
	importResult.ConfigImport.CreatedProviderID = &providerID

	// Mark as success or partial based on warnings
	if importResult.ConfigImport.HasWarnings() {
		importResult.ConfigImport.MarkAsPartial()
	} else {
		importResult.ConfigImport.MarkAsSuccess()
	}

	// Update import record
	return uc.importRepository.Update(ctx, importResult.ConfigImport)
}

// markImportFailed marks the import as failed with error message
func (uc *ImportOverlayProviderUseCase) markImportFailed(
	ctx context.Context,
	importID uuid.UUID,
	err error,
) {
	errorMsg := err.Error()
	_ = uc.importRepository.UpdateStatus(ctx, importID, entities.ImportFailed, &errorMsg)
}

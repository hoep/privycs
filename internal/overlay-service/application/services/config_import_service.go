package services

import (
	"context"
	"encoding/base64"
	"fmt"

	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/repositories"
	"github.com/hoep/privycs/internal/overlay-service/infrastructure/config"
)

// ConfigImportService handles WireGuard configuration imports
type ConfigImportService struct {
	parser           *config.WireGuardConfigParser
	validator        *config.Validator
	securityFilter   *config.SecurityFilter
	importRepository repositories.ConfigImportRepository
}

// NewConfigImportService creates a new config import service instance
func NewConfigImportService(
	importRepository repositories.ConfigImportRepository,
) *ConfigImportService {
	return &ConfigImportService{
		parser:           config.NewWireGuardConfigParser(),
		validator:        config.NewValidator(),
		securityFilter:   config.NewSecurityFilter(),
		importRepository: importRepository,
	}
}

// ImportConfigRequest contains the import request parameters
type ImportConfigRequest struct {
	InterfaceID  int
	ImportType   entities.ImportType
	ConfigFile   string // base64 encoded
	ProviderName *string
	CountryCode  *string
	ImportedBy   *string
}

// ImportConfigResult contains the import result
type ImportConfigResult struct {
	ImportID     string
	ConfigImport *entities.ConfigImport
	ParsedConfig *config.ParsedConfig
	Warnings     []string
}

// ImportConfig performs a complete config import with validation and security filtering
func (s *ConfigImportService) ImportConfig(
	ctx context.Context,
	req *ImportConfigRequest,
) (*ImportConfigResult, error) {
	// Validate request
	if err := s.validateRequest(req); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	// Decode base64 config
	configContent, err := s.decodeConfigFile(req.ConfigFile)
	if err != nil {
		return nil, fmt.Errorf("decode config failed: %w", err)
	}

	// Create config import entity
	configImport, err := entities.NewConfigImport(
		req.InterfaceID,
		req.ImportType,
		configContent,
		req.ImportedBy,
	)
	if err != nil {
		return nil, fmt.Errorf("create config import failed: %w", err)
	}

	// Parse configuration
	parsedConfig, err := s.parser.Parse(configContent)
	if err != nil {
		configImport.MarkAsFailed(fmt.Sprintf("Parse error: %s", err.Error()))
		_ = s.importRepository.Create(ctx, configImport)
		return nil, fmt.Errorf("parse config failed: %w", err)
	}

	// Validate parsed config
	if err := s.validateParsedConfig(parsedConfig); err != nil {
		configImport.MarkAsFailed(fmt.Sprintf("Validation error: %s", err.Error()))
		_ = s.importRepository.Create(ctx, configImport)
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Security filtering
	filterResult, err := s.securityFilter.SanitizeConfig(parsedConfig)
	if err != nil {
		configImport.MarkAsFailed(fmt.Sprintf("Security filter error: %s", err.Error()))
		_ = s.importRepository.Create(ctx, configImport)
		return nil, fmt.Errorf("security filtering failed: %w", err)
	}

	// Add warnings from security filter
	for _, warning := range filterResult.Warnings {
		configImport.AddWarning(warning)
	}

	// Set provider info for overlay provider imports
	if req.ImportType == entities.ImportOverlayProvider {
		if req.ProviderName != nil {
			configImport.ProviderName = req.ProviderName
		}
		if req.CountryCode != nil {
			configImport.CountryCode = req.CountryCode
		}
	}

	// Store parsed data
	parsedData := s.convertParsedConfigToMap(parsedConfig)
	configImport.SetParsedData(parsedData)

	// Mark import status based on type
	// Note: overlay_provider imports remain "pending" until provider is created
	if req.ImportType != entities.ImportOverlayProvider {
		if filterResult.HasWarnings() {
			configImport.MarkAsPartial()
		} else {
			configImport.MarkAsSuccess()
		}
	}

	// Save to repository
	if err := s.importRepository.Create(ctx, configImport); err != nil {
		return nil, fmt.Errorf("save config import failed: %w", err)
	}

	result := &ImportConfigResult{
		ImportID:     configImport.ID.String(),
		ConfigImport: configImport,
		ParsedConfig: parsedConfig,
		Warnings:     configImport.Warnings,
	}

	return result, nil
}

// validateRequest validates the import request
func (s *ConfigImportService) validateRequest(req *ImportConfigRequest) error {
	// For overlay provider imports, InterfaceID is optional (global provider pool)
	// For other import types, InterfaceID is required
	if req.ImportType != entities.ImportOverlayProvider && req.InterfaceID <= 0 {
		return fmt.Errorf("invalid interface_id")
	}
	if req.ConfigFile == "" {
		return fmt.Errorf("config_file is required")
	}
	if req.ImportType == entities.ImportOverlayProvider {
		if req.ProviderName == nil || *req.ProviderName == "" {
			return fmt.Errorf("provider_name required for overlay_provider import")
		}
	}
	return nil
}

// decodeConfigFile decodes base64 encoded config file
func (s *ConfigImportService) decodeConfigFile(encodedConfig string) (string, error) {
	decoded, err := base64.StdEncoding.DecodeString(encodedConfig)
	if err != nil {
		return "", fmt.Errorf("base64 decode failed: %w", err)
	}
	return string(decoded), nil
}

// validateParsedConfig performs additional validation on parsed config
func (s *ConfigImportService) validateParsedConfig(
	parsedConfig *config.ParsedConfig,
) error {
	if parsedConfig.InterfaceSection != nil {
		if err := s.validator.ValidateInterfaceConfig(parsedConfig.InterfaceSection); err != nil {
			return fmt.Errorf("interface config: %w", err)
		}
	}

	for i, peer := range parsedConfig.Peers {
		if err := s.validator.ValidatePeerConfig(&peer); err != nil {
			return fmt.Errorf("peer %d: %w", i+1, err)
		}
	}

	return nil
}

// convertParsedConfigToMap converts parsed config to map for JSON storage
func (s *ConfigImportService) convertParsedConfigToMap(
	parsedConfig *config.ParsedConfig,
) map[string]interface{} {
	result := make(map[string]interface{})

	if parsedConfig.InterfaceSection != nil {
		iface := make(map[string]interface{})
		if parsedConfig.InterfaceSection.PrivateKey != "" {
			iface["private_key"] = "[REDACTED]" // Don't store private key
		}
		iface["address"] = parsedConfig.InterfaceSection.Address
		iface["dns"] = parsedConfig.InterfaceSection.DNS
		iface["mtu"] = parsedConfig.InterfaceSection.MTU
		iface["listen_port"] = parsedConfig.InterfaceSection.ListenPort
		result["interface"] = iface
	}

	peers := []map[string]interface{}{}
	for _, peer := range parsedConfig.Peers {
		peerMap := make(map[string]interface{})
		peerMap["public_key"] = peer.PublicKey
		if peer.PresharedKey != "" {
			peerMap["preshared_key"] = "[REDACTED]"
		}
		peerMap["endpoint"] = peer.Endpoint
		peerMap["allowed_ips"] = peer.AllowedIPs
		peerMap["persistent_keepalive"] = peer.PersistentKeepalive
		peers = append(peers, peerMap)
	}
	result["peers"] = peers
	result["peer_count"] = len(parsedConfig.Peers)

	return result
}

// GetImportByID retrieves a config import by ID
func (s *ConfigImportService) GetImportByID(
	ctx context.Context,
	importID string,
) (*entities.ConfigImport, error) {
	// Parse UUID would go here
	return nil, fmt.Errorf("not implemented")
}

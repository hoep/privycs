package use_cases

import (
	"context"
	"fmt"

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

// ImportRequest contains the import request parameters
type ImportRequest struct {
	InterfaceID  int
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
	// Step 1: Import and parse configuration
	importResult, err := uc.importConfiguration(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("config import failed: %w", err)
	}

	// Step 2: Extract provider configuration from parsed data
	provider, err := uc.extractProvider(req, importResult.ParsedConfig)
	if err != nil {
		uc.markImportFailed(ctx, importResult.ConfigImport.ID, err)
		return nil, fmt.Errorf("extract provider failed: %w", err)
	}

	// Step 3: Save provider to repository
	if err := uc.providerRepository.Create(ctx, provider); err != nil {
		uc.markImportFailed(ctx, importResult.ConfigImport.ID, err)
		return nil, fmt.Errorf("save provider failed: %w", err)
	}

	// Step 4: Link provider to import record and mark as success
	if err := uc.finalizeImport(ctx, importResult, provider.ID); err != nil {
		return nil, fmt.Errorf("finalize import failed: %w", err)
	}

	// Parse import ID from string to UUID
	importID, err := uuid.Parse(importResult.ImportID)
	if err != nil {
		return nil, fmt.Errorf("parse import ID failed: %w", err)
	}

	return &ImportResponse{
		ProviderID:   provider.ID,
		ImportID:     importID,
		ImportStatus: importResult.ConfigImport.ImportStatus,
		Warnings:     importResult.Warnings,
	}, nil
}

// importConfiguration uses ConfigImportService to parse and validate config
func (uc *ImportOverlayProviderUseCase) importConfiguration(
	ctx context.Context,
	req *ImportRequest,
) (*services.ImportConfigResult, error) {
	importReq := &services.ImportConfigRequest{
		InterfaceID:  req.InterfaceID,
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
	// Extract first peer from parsed config
	if len(parsedConfig.Peers) == 0 {
		return nil, fmt.Errorf("no peer configuration found in config file")
	}

	peer := parsedConfig.Peers[0]
	if peer.Endpoint == "" {
		return nil, fmt.Errorf("peer missing endpoint configuration")
	}

	// Create provider entity
	provider, err := entities.NewOverlayProvider(
		req.InterfaceID,
		req.ProviderName,
		peer.Endpoint,
		peer.PublicKey,
	)
	if err != nil {
		return nil, fmt.Errorf("create provider entity failed: %w", err)
	}

	// Set optional fields
	uc.setOptionalFields(provider, req, &peer)

	return provider, nil
}

// setOptionalFields sets optional provider fields from request and peer config
func (uc *ImportOverlayProviderUseCase) setOptionalFields(
	provider *entities.OverlayProvider,
	req *ImportRequest,
	peer *config.PeerConfig,
) {
	provider.CountryCode = req.CountryCode
	provider.City = req.City

	if peer.PresharedKey != "" {
		provider.PresharedKey = &peer.PresharedKey
	}

	if len(peer.AllowedIPs) > 0 {
		// Join allowed IPs with commas
		allowedIPs := ""
		for i, ip := range peer.AllowedIPs {
			if i > 0 {
				allowedIPs += ", "
			}
			allowedIPs += ip
		}
		provider.AllowedIPs = allowedIPs
	}

	if peer.PersistentKeepalive > 0 {
		provider.PersistentKeepalive = peer.PersistentKeepalive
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
	uc.importRepository.UpdateStatus(ctx, importID, entities.ImportFailed, &errorMsg)
}

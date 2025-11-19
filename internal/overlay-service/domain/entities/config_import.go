package entities

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// ImportType defines the type of configuration import
type ImportType string

const (
	// ImportOverlayProvider - Import as overlay provider peer
	ImportOverlayProvider ImportType = "overlay_provider"

	// ImportFullInterface - Import complete interface configuration
	ImportFullInterface ImportType = "full_interface"

	// ImportPeerOnly - Import only peer configuration
	ImportPeerOnly ImportType = "peer_only"
)

// ImportStatus defines the status of a configuration import
type ImportStatus string

const (
	// ImportPending - Import has been queued but not processed
	ImportPending ImportStatus = "pending"

	// ImportSuccess - Import completed successfully
	ImportSuccess ImportStatus = "success"

	// ImportFailed - Import failed with errors
	ImportFailed ImportStatus = "failed"

	// ImportPartial - Import partially succeeded with warnings
	ImportPartial ImportStatus = "partial"
)

// ConfigImport represents a tracked .conf file import operation
type ConfigImport struct {
	ID          uuid.UUID
	InterfaceID int

	// Import Configuration
	ImportType    ImportType
	ConfigContent string
	ParsedData    map[string]interface{}

	// Import Status
	ImportStatus ImportStatus
	ErrorMessage *string
	Warnings     []string

	// Overlay-Specific (for overlay_provider type)
	ProviderName      *string
	CountryCode       *string
	CreatedProviderID *uuid.UUID

	// Audit
	ImportedBy *string
	CreatedAt  time.Time
}

// NewConfigImport creates a new config import tracking entry
func NewConfigImport(
	interfaceID int,
	importType ImportType,
	configContent string,
	importedBy *string,
) (*ConfigImport, error) {
	// For overlay provider imports, InterfaceID is optional (global provider pool)
	// For other import types, InterfaceID is required
	if importType != ImportOverlayProvider && interfaceID <= 0 {
		return nil, fmt.Errorf("invalid interface_id")
	}
	if err := validateImportType(importType); err != nil {
		return nil, err
	}
	if configContent == "" {
		return nil, fmt.Errorf("config_content is required")
	}

	ci := &ConfigImport{
		ID:            uuid.New(),
		InterfaceID:   interfaceID,
		ImportType:    importType,
		ConfigContent: configContent,
		ImportStatus:  ImportPending,
		ImportedBy:    importedBy,
		CreatedAt:     time.Now(),
		Warnings:      []string{},
		ParsedData:    make(map[string]interface{}),
	}

	return ci, nil
}

// Validate performs validation of the config import entity
func (ci *ConfigImport) Validate() error {
	// For overlay provider imports, InterfaceID is optional (global provider pool)
	// For other import types, InterfaceID is required
	if ci.ImportType != ImportOverlayProvider && ci.InterfaceID <= 0 {
		return fmt.Errorf("invalid interface_id")
	}
	if err := validateImportType(ci.ImportType); err != nil {
		return err
	}
	if err := validateImportStatus(ci.ImportStatus); err != nil {
		return err
	}
	if ci.ConfigContent == "" {
		return fmt.Errorf("config_content is required")
	}

	// Validate type-specific requirements
	if ci.ImportStatus == ImportSuccess && ci.ImportType == ImportOverlayProvider {
		if ci.ProviderName == nil {
			return fmt.Errorf("provider_name required for successful overlay_provider import")
		}
		if ci.CreatedProviderID == nil {
			return fmt.Errorf("created_provider_id required for successful overlay_provider import")
		}
	}

	return nil
}

// MarkAsSuccess marks the import as successful
func (ci *ConfigImport) MarkAsSuccess() {
	ci.ImportStatus = ImportSuccess
}

// MarkAsFailed marks the import as failed with error message
func (ci *ConfigImport) MarkAsFailed(errorMsg string) {
	ci.ImportStatus = ImportFailed
	ci.ErrorMessage = &errorMsg
}

// MarkAsPartial marks the import as partially successful
func (ci *ConfigImport) MarkAsPartial() {
	ci.ImportStatus = ImportPartial
}

// AddWarning adds a warning message to the import
func (ci *ConfigImport) AddWarning(warning string) {
	ci.Warnings = append(ci.Warnings, warning)
}

// SetParsedData stores the structured parsed configuration
func (ci *ConfigImport) SetParsedData(data map[string]interface{}) {
	ci.ParsedData = data
}

// SetProviderInfo sets overlay provider specific information
func (ci *ConfigImport) SetProviderInfo(
	providerName, countryCode string,
	providerID uuid.UUID,
) {
	ci.ProviderName = &providerName
	ci.CountryCode = &countryCode
	ci.CreatedProviderID = &providerID
}

// IsSuccessful checks if import was successful
func (ci *ConfigImport) IsSuccessful() bool {
	return ci.ImportStatus == ImportSuccess || ci.ImportStatus == ImportPartial
}

// HasWarnings checks if import has any warnings
func (ci *ConfigImport) HasWarnings() bool {
	return len(ci.Warnings) > 0
}

// validateImportType validates import type values
func validateImportType(it ImportType) error {
	switch it {
	case ImportOverlayProvider, ImportFullInterface, ImportPeerOnly:
		return nil
	default:
		return fmt.Errorf("invalid import_type: %s", it)
	}
}

// validateImportStatus validates import status values
func validateImportStatus(is ImportStatus) error {
	switch is {
	case ImportPending, ImportSuccess, ImportFailed, ImportPartial:
		return nil
	default:
		return fmt.Errorf("invalid import_status: %s", is)
	}
}

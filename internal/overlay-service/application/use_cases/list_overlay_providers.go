package use_cases

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/repositories"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

// ListOverlayProvidersUseCase handles listing and filtering overlay providers
type ListOverlayProvidersUseCase struct {
	providerRepository repositories.OverlayProviderRepository
}

// NewListOverlayProvidersUseCase creates a new list use case instance
func NewListOverlayProvidersUseCase(
	providerRepository repositories.OverlayProviderRepository,
) *ListOverlayProvidersUseCase {
	return &ListOverlayProvidersUseCase{
		providerRepository: providerRepository,
	}
}

// ListRequest contains the list request filters
type ListRequest struct {
	InterfaceID int
	CountryCode *string
	HealthyOnly bool
}

// ProviderInfo contains provider information for list response
type ProviderInfo struct {
	ID          uuid.UUID
	ProviderName string
	CountryCode  *string
	City         *string
	Endpoint     string
	IsActive     bool
	Enabled      bool
	HealthStatus value_objects.HealthStatus
	LatencyMs    *int
}

// ListResponse contains the list of providers
type ListResponse struct {
	Providers []*ProviderInfo
	Total     int
}

// Execute retrieves and filters overlay providers
func (uc *ListOverlayProvidersUseCase) Execute(
	ctx context.Context,
	req *ListRequest,
) (*ListResponse, error) {
	// Validate request
	if err := uc.validateRequest(req); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	// Retrieve providers based on filters
	providers, err := uc.retrieveProviders(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("retrieve providers failed: %w", err)
	}

	// Convert to response format
	providerInfos := uc.convertToProviderInfos(providers)

	return &ListResponse{
		Providers: providerInfos,
		Total:     len(providerInfos),
	}, nil
}

// validateRequest validates the list request
func (uc *ListOverlayProvidersUseCase) validateRequest(req *ListRequest) error {
	if req.InterfaceID <= 0 {
		return fmt.Errorf("invalid interface_id: must be positive")
	}
	return nil
}

// retrieveProviders fetches providers based on filters
func (uc *ListOverlayProvidersUseCase) retrieveProviders(
	ctx context.Context,
	req *ListRequest,
) ([]*entities.OverlayProvider, error) {
	// Apply country filter if specified
	if req.CountryCode != nil {
		return uc.providerRepository.GetByCountry(ctx, req.InterfaceID, *req.CountryCode)
	}

	// Apply health filter if specified
	if req.HealthyOnly {
		return uc.providerRepository.GetHealthy(ctx, req.InterfaceID)
	}

	// Get all providers for interface
	return uc.providerRepository.GetByInterface(ctx, req.InterfaceID)
}

// convertToProviderInfos converts entities to provider info DTOs
func (uc *ListOverlayProvidersUseCase) convertToProviderInfos(
	providers []*entities.OverlayProvider,
) []*ProviderInfo {
	infos := make([]*ProviderInfo, 0, len(providers))

	for _, provider := range providers {
		info := &ProviderInfo{
			ID:           provider.ID,
			ProviderName: provider.ProviderName,
			CountryCode:  provider.CountryCode,
			City:         provider.City,
			Endpoint:     provider.Endpoint,
			IsActive:     provider.IsActive,
			Enabled:      provider.Enabled,
			HealthStatus: provider.HealthStatus,
			LatencyMs:    provider.LatencyMs,
		}
		infos = append(infos, info)
	}

	return infos
}

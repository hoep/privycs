package services

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"sort"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/repositories"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

// OverlaySelector implements provider selection algorithms
type OverlaySelector struct {
	providerRepository repositories.OverlayProviderRepository
	policyRepository   repositories.RoutingPolicyRepository
}

// NewOverlaySelector creates a new overlay selector service
func NewOverlaySelector(
	providerRepository repositories.OverlayProviderRepository,
	policyRepository repositories.RoutingPolicyRepository,
) *OverlaySelector {
	return &OverlaySelector{
		providerRepository: providerRepository,
		policyRepository:   policyRepository,
	}
}

// SelectProvider selects best provider based on routing policy
func (s *OverlaySelector) SelectProvider(
	ctx context.Context,
	interfaceID int,
	policy *entities.RoutingPolicy,
) (*entities.OverlayProvider, error) {
	switch policy.SelectionStrategy {
	case value_objects.Manual:
		return s.ManualSelection(ctx, policy.FallbackProviderID)
	case value_objects.LowestLatency:
		return s.LowestLatency(ctx, interfaceID, policy)
	case value_objects.CountryPreference:
		return s.CountryPreference(ctx, interfaceID, policy)
	case value_objects.RoundRobin:
		return s.RoundRobin(ctx, interfaceID)
	case value_objects.Random:
		return s.Random(ctx, interfaceID)
	default:
		return nil, fmt.Errorf("unknown selection strategy: %s", policy.SelectionStrategy)
	}
}

// ManualSelection returns manually specified provider
func (s *OverlaySelector) ManualSelection(
	ctx context.Context,
	providerID *uuid.UUID,
) (*entities.OverlayProvider, error) {
	if providerID == nil {
		return nil, fmt.Errorf("manual selection requires provider_id")
	}

	provider, err := s.providerRepository.GetByID(ctx, *providerID)
	if err != nil {
		return nil, fmt.Errorf("provider not found: %w", err)
	}

	if !provider.Enabled {
		return nil, fmt.Errorf("provider is disabled")
	}

	if !provider.IsOperational() {
		return nil, fmt.Errorf("provider is not operational")
	}

	return provider, nil
}

// LowestLatency selects provider with lowest latency
func (s *OverlaySelector) LowestLatency(
	ctx context.Context,
	interfaceID int,
	policy *entities.RoutingPolicy,
) (*entities.OverlayProvider, error) {
	providers, err := s.providerRepository.GetHealthy(ctx, interfaceID)
	if err != nil {
		return nil, fmt.Errorf("get healthy providers failed: %w", err)
	}

	if len(providers) == 0 {
		return nil, fmt.Errorf("no healthy providers available")
	}

	// Filter excluded countries
	providers = s.filterExcludedCountries(providers, policy.ExcludeCountries)
	if len(providers) == 0 {
		return nil, fmt.Errorf("no providers after country exclusion")
	}

	// Filter by max acceptable latency
	providers = s.filterByMaxLatency(providers, policy.MaxAcceptableLatencyMs)
	if len(providers) == 0 {
		return nil, fmt.Errorf("no providers within latency threshold")
	}

	return s.selectLowestLatencyFrom(providers), nil
}

// CountryPreference selects provider based on country preferences
func (s *OverlaySelector) CountryPreference(
	ctx context.Context,
	interfaceID int,
	policy *entities.RoutingPolicy,
) (*entities.OverlayProvider, error) {
	providers, err := s.providerRepository.GetHealthy(ctx, interfaceID)
	if err != nil {
		return nil, fmt.Errorf("get healthy providers failed: %w", err)
	}

	if len(providers) == 0 {
		return nil, fmt.Errorf("no healthy providers available")
	}

	// Filter excluded countries
	providers = s.filterExcludedCountries(providers, policy.ExcludeCountries)
	if len(providers) == 0 {
		return nil, fmt.Errorf("no providers after country exclusion")
	}

	// Try preferred countries in order
	for _, countryCode := range policy.PreferredCountries {
		countryProviders := s.filterByCountry(providers, countryCode)
		if len(countryProviders) > 0 {
			return s.selectLowestLatencyFrom(countryProviders), nil
		}
	}

	// Fallback: lowest latency from any country
	return s.selectLowestLatencyFrom(providers), nil
}

// RoundRobin selects next provider in rotation
func (s *OverlaySelector) RoundRobin(
	ctx context.Context,
	interfaceID int,
) (*entities.OverlayProvider, error) {
	providers, err := s.providerRepository.GetHealthy(ctx, interfaceID)
	if err != nil {
		return nil, fmt.Errorf("get healthy providers failed: %w", err)
	}

	if len(providers) == 0 {
		return nil, fmt.Errorf("no healthy providers available")
	}

	// Get currently active provider
	activeProvider, err := s.providerRepository.GetActive(ctx, interfaceID)
	if err != nil || activeProvider == nil {
		// No active provider - return first
		return providers[0], nil
	}

	// Sort by ID for consistent ordering
	sort.Slice(providers, func(i, j int) bool {
		return providers[i].ID.String() < providers[j].ID.String()
	})

	// Find current provider index
	currentIndex := s.findProviderIndex(providers, activeProvider.ID)
	if currentIndex == -1 {
		// Current provider not in healthy list - return first
		return providers[0], nil
	}

	// Select next provider (wrap around)
	nextIndex := (currentIndex + 1) % len(providers)
	return providers[nextIndex], nil
}

// Random selects random provider
func (s *OverlaySelector) Random(
	ctx context.Context,
	interfaceID int,
) (*entities.OverlayProvider, error) {
	providers, err := s.providerRepository.GetHealthy(ctx, interfaceID)
	if err != nil {
		return nil, fmt.Errorf("get healthy providers failed: %w", err)
	}

	if len(providers) == 0 {
		return nil, fmt.Errorf("no healthy providers available")
	}

	// Use crypto/rand for secure randomness
	randomIndex, err := s.secureRandomInt(len(providers))
	if err != nil {
		return nil, fmt.Errorf("random selection failed: %w", err)
	}

	return providers[randomIndex], nil
}

// filterExcludedCountries removes providers from excluded countries
func (s *OverlaySelector) filterExcludedCountries(
	providers []*entities.OverlayProvider,
	excludeList []string,
) []*entities.OverlayProvider {
	if len(excludeList) == 0 {
		return providers
	}

	excludeMap := make(map[string]bool)
	for _, country := range excludeList {
		excludeMap[country] = true
	}

	filtered := make([]*entities.OverlayProvider, 0, len(providers))
	for _, provider := range providers {
		if provider.CountryCode == nil {
			filtered = append(filtered, provider)
			continue
		}
		if !excludeMap[*provider.CountryCode] {
			filtered = append(filtered, provider)
		}
	}

	return filtered
}

// filterByCountry returns providers matching country code
func (s *OverlaySelector) filterByCountry(
	providers []*entities.OverlayProvider,
	countryCode string,
) []*entities.OverlayProvider {
	filtered := make([]*entities.OverlayProvider, 0)
	for _, provider := range providers {
		if provider.CountryCode != nil && *provider.CountryCode == countryCode {
			filtered = append(filtered, provider)
		}
	}
	return filtered
}

// filterByMaxLatency filters providers within latency threshold
func (s *OverlaySelector) filterByMaxLatency(
	providers []*entities.OverlayProvider,
	maxLatencyMs int,
) []*entities.OverlayProvider {
	if maxLatencyMs <= 0 {
		return providers
	}

	filtered := make([]*entities.OverlayProvider, 0, len(providers))
	for _, provider := range providers {
		if provider.LatencyMs != nil && *provider.LatencyMs <= maxLatencyMs {
			filtered = append(filtered, provider)
		}
	}

	return filtered
}

// selectLowestLatencyFrom selects provider with lowest latency
func (s *OverlaySelector) selectLowestLatencyFrom(
	providers []*entities.OverlayProvider,
) *entities.OverlayProvider {
	if len(providers) == 0 {
		return nil
	}

	lowest := providers[0]
	for _, provider := range providers[1:] {
		if provider.LatencyMs != nil && lowest.LatencyMs != nil {
			if *provider.LatencyMs < *lowest.LatencyMs {
				lowest = provider
			}
		}
	}

	return lowest
}

// findProviderIndex finds provider index in slice
func (s *OverlaySelector) findProviderIndex(
	providers []*entities.OverlayProvider,
	providerID uuid.UUID,
) int {
	for i, provider := range providers {
		if provider.ID == providerID {
			return i
		}
	}
	return -1
}

// secureRandomInt generates cryptographically secure random int
func (s *OverlaySelector) secureRandomInt(max int) (int, error) {
	nBig, err := rand.Int(rand.Reader, big.NewInt(int64(max)))
	if err != nil {
		return 0, err
	}
	return int(nBig.Int64()), nil
}

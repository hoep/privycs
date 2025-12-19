package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
	"sort"

	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/repositories"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

// OpenVPNOverlayManager handles OpenVPN overlay provider and exit management
type OpenVPNOverlayManager struct {
	providerRepo repositories.OpenVPNOverlayProviderRepository
	exitRepo     repositories.OpenVPNOverlayExitRepository
}

// NewOpenVPNOverlayManager creates a new OpenVPN overlay manager
func NewOpenVPNOverlayManager(
	providerRepo repositories.OpenVPNOverlayProviderRepository,
	exitRepo repositories.OpenVPNOverlayExitRepository,
) *OpenVPNOverlayManager {
	return &OpenVPNOverlayManager{
		providerRepo: providerRepo,
		exitRepo:     exitRepo,
	}
}

// ============================================================================
// Provider Operations
// ============================================================================

// CreateProvider creates a new OpenVPN overlay provider
func (m *OpenVPNOverlayManager) CreateProvider(
	ctx context.Context,
	provider *entities.OpenVPNOverlayProvider,
) error {
	// Check if provider name already exists for agent
	existing, err := m.providerRepo.GetByAgentAndName(ctx, provider.AgentID, provider.Name)
	if err == nil && existing != nil {
		return fmt.Errorf("provider with name '%s' already exists for agent", provider.Name)
	}

	return m.providerRepo.Create(ctx, provider)
}

// GetProvider retrieves a provider by ID
func (m *OpenVPNOverlayManager) GetProvider(
	ctx context.Context,
	id int,
) (*entities.OpenVPNOverlayProvider, error) {
	return m.providerRepo.GetByID(ctx, id)
}

// GetProvidersByAgent retrieves all providers for an agent
func (m *OpenVPNOverlayManager) GetProvidersByAgent(
	ctx context.Context,
	agentID string,
) ([]*entities.OpenVPNOverlayProvider, error) {
	return m.providerRepo.GetByAgentID(ctx, agentID)
}

// GetEnabledProviders retrieves enabled providers for an agent
func (m *OpenVPNOverlayManager) GetEnabledProviders(
	ctx context.Context,
	agentID string,
) ([]*entities.OpenVPNOverlayProvider, error) {
	return m.providerRepo.GetEnabled(ctx, agentID)
}

// UpdateProvider updates an existing provider
func (m *OpenVPNOverlayManager) UpdateProvider(
	ctx context.Context,
	provider *entities.OpenVPNOverlayProvider,
) error {
	return m.providerRepo.Update(ctx, provider)
}

// DeleteProvider deletes a provider and all its exits
func (m *OpenVPNOverlayManager) DeleteProvider(
	ctx context.Context,
	id int,
) error {
	// Check if provider has active exits
	activeCount, err := m.exitRepo.CountActiveByProvider(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to check active exits: %w", err)
	}
	if activeCount > 0 {
		return fmt.Errorf("cannot delete provider with %d active exits", activeCount)
	}

	return m.providerRepo.Delete(ctx, id)
}

// SetProviderEnabled enables or disables a provider
func (m *OpenVPNOverlayManager) SetProviderEnabled(
	ctx context.Context,
	id int,
	enabled bool,
) error {
	return m.providerRepo.SetEnabled(ctx, id, enabled)
}

// ============================================================================
// Exit Operations
// ============================================================================

// CreateExit creates a new OpenVPN overlay exit
func (m *OpenVPNOverlayManager) CreateExit(
	ctx context.Context,
	exit *entities.OpenVPNOverlayExit,
) error {
	// Verify provider exists
	_, err := m.providerRepo.GetByID(ctx, exit.ProviderID)
	if err != nil {
		return fmt.Errorf("provider not found: %w", err)
	}

	// Check if exit name already exists for provider
	existing, err := m.exitRepo.GetByProviderAndName(ctx, exit.ProviderID, exit.ExitName)
	if err == nil && existing != nil {
		return fmt.Errorf("exit with name '%s' already exists for provider", exit.ExitName)
	}

	return m.exitRepo.Create(ctx, exit)
}

// GetExit retrieves an exit by ID
func (m *OpenVPNOverlayManager) GetExit(
	ctx context.Context,
	id int,
) (*entities.OpenVPNOverlayExit, error) {
	return m.exitRepo.GetByID(ctx, id)
}

// GetExitsByProvider retrieves all exits for a provider
func (m *OpenVPNOverlayManager) GetExitsByProvider(
	ctx context.Context,
	providerID int,
) ([]*entities.OpenVPNOverlayExit, error) {
	return m.exitRepo.GetByProviderID(ctx, providerID)
}

// GetExitsByAgent retrieves all exits for an agent
func (m *OpenVPNOverlayManager) GetExitsByAgent(
	ctx context.Context,
	agentID string,
) ([]*entities.OpenVPNOverlayExit, error) {
	return m.exitRepo.GetByAgentID(ctx, agentID)
}

// GetActiveExits retrieves active exits for a provider
func (m *OpenVPNOverlayManager) GetActiveExits(
	ctx context.Context,
	providerID int,
) ([]*entities.OpenVPNOverlayExit, error) {
	return m.exitRepo.GetActive(ctx, providerID)
}

// GetHealthyExits retrieves healthy exits for a provider
func (m *OpenVPNOverlayManager) GetHealthyExits(
	ctx context.Context,
	providerID int,
) ([]*entities.OpenVPNOverlayExit, error) {
	return m.exitRepo.GetHealthy(ctx, providerID)
}

// GetAutostartExits retrieves exits with autostart enabled
func (m *OpenVPNOverlayManager) GetAutostartExits(
	ctx context.Context,
	agentID string,
) ([]*entities.OpenVPNOverlayExit, error) {
	return m.exitRepo.GetAutostart(ctx, agentID)
}

// GetExitByNamespace retrieves an exit by namespace name
func (m *OpenVPNOverlayManager) GetExitByNamespace(
	ctx context.Context,
	namespace string,
) (*entities.OpenVPNOverlayExit, error) {
	return m.exitRepo.GetByNamespace(ctx, namespace)
}

// UpdateExit updates an existing exit
func (m *OpenVPNOverlayManager) UpdateExit(
	ctx context.Context,
	exit *entities.OpenVPNOverlayExit,
) error {
	return m.exitRepo.Update(ctx, exit)
}

// DeleteExit deletes an exit
func (m *OpenVPNOverlayManager) DeleteExit(
	ctx context.Context,
	id int,
) error {
	// Check if exit is active
	exit, err := m.exitRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if exit.IsActive {
		return fmt.Errorf("cannot delete active exit - deactivate first")
	}

	return m.exitRepo.Delete(ctx, id)
}

// SetExitActive sets the active status of an exit
func (m *OpenVPNOverlayManager) SetExitActive(
	ctx context.Context,
	id int,
	active bool,
) error {
	return m.exitRepo.SetActive(ctx, id, active)
}

// UpdateExitHealth updates health metrics for an exit
func (m *OpenVPNOverlayManager) UpdateExitHealth(
	ctx context.Context,
	id int,
	latencyMs int,
	status value_objects.HealthStatus,
) error {
	return m.exitRepo.UpdateHealth(ctx, id, latencyMs, status)
}

// UpdateExitTrafficStats updates traffic counters for an exit
func (m *OpenVPNOverlayManager) UpdateExitTrafficStats(
	ctx context.Context,
	id int,
	bytesRx, bytesTx int64,
) error {
	return m.exitRepo.UpdateTrafficStats(ctx, id, bytesRx, bytesTx)
}

// SetExitNamespace sets namespace configuration for an exit
func (m *OpenVPNOverlayManager) SetExitNamespace(
	ctx context.Context,
	id int,
	namespace, vethHost, vethNs, vethSubnet string,
) error {
	return m.exitRepo.SetNamespace(ctx, id, namespace, vethHost, vethNs, vethSubnet)
}

// ClearExitNamespace clears namespace configuration for an exit
func (m *OpenVPNOverlayManager) ClearExitNamespace(
	ctx context.Context,
	id int,
) error {
	return m.exitRepo.ClearNamespace(ctx, id)
}

// SetExitTunnelIP sets the assigned tunnel IP for an exit
func (m *OpenVPNOverlayManager) SetExitTunnelIP(
	ctx context.Context,
	id int,
	tunnelIP string,
) error {
	return m.exitRepo.SetTunnelIP(ctx, id, tunnelIP)
}

// ============================================================================
// Exit Selection
// ============================================================================

// SelectExitInput defines input for exit selection
type SelectExitInput struct {
	ProviderID         int
	Strategy           value_objects.SelectionStrategy
	PreferredCountries []string
	ExcludeCountries   []string
	MaxLatencyMs       int
	FallbackExitID     *int
}

// SelectBestExit selects the best exit based on strategy
func (m *OpenVPNOverlayManager) SelectBestExit(
	ctx context.Context,
	input SelectExitInput,
) (*entities.OpenVPNOverlayExit, error) {
	switch input.Strategy {
	case value_objects.Manual:
		return m.selectManual(ctx, input.FallbackExitID)
	case value_objects.LowestLatency:
		return m.selectLowestLatency(ctx, input)
	case value_objects.CountryPreference:
		return m.selectByCountry(ctx, input)
	case value_objects.RoundRobin:
		return m.selectRoundRobin(ctx, input.ProviderID)
	case value_objects.Random:
		return m.selectRandom(ctx, input.ProviderID)
	default:
		return nil, fmt.Errorf("unknown selection strategy: %s", input.Strategy)
	}
}

// selectManual selects manually specified exit
func (m *OpenVPNOverlayManager) selectManual(
	ctx context.Context,
	exitID *int,
) (*entities.OpenVPNOverlayExit, error) {
	if exitID == nil {
		return nil, fmt.Errorf("manual selection requires exit_id")
	}

	exit, err := m.exitRepo.GetByID(ctx, *exitID)
	if err != nil {
		return nil, fmt.Errorf("exit not found: %w", err)
	}

	if !exit.IsOperational() {
		return nil, fmt.Errorf("exit is not operational")
	}

	return exit, nil
}

// selectLowestLatency selects exit with lowest latency
func (m *OpenVPNOverlayManager) selectLowestLatency(
	ctx context.Context,
	input SelectExitInput,
) (*entities.OpenVPNOverlayExit, error) {
	exits, err := m.exitRepo.GetHealthy(ctx, input.ProviderID)
	if err != nil {
		return nil, fmt.Errorf("get healthy exits failed: %w", err)
	}

	if len(exits) == 0 {
		return nil, fmt.Errorf("no healthy exits available")
	}

	exits = m.filterExcludedCountries(exits, input.ExcludeCountries)
	if len(exits) == 0 {
		return nil, fmt.Errorf("no exits after country exclusion")
	}

	exits = m.filterByMaxLatency(exits, input.MaxLatencyMs)
	if len(exits) == 0 {
		return nil, fmt.Errorf("no exits within latency threshold")
	}

	return m.getLowestLatencyExit(exits), nil
}

// selectByCountry selects exit based on country preferences
func (m *OpenVPNOverlayManager) selectByCountry(
	ctx context.Context,
	input SelectExitInput,
) (*entities.OpenVPNOverlayExit, error) {
	exits, err := m.exitRepo.GetHealthy(ctx, input.ProviderID)
	if err != nil {
		return nil, fmt.Errorf("get healthy exits failed: %w", err)
	}

	if len(exits) == 0 {
		return nil, fmt.Errorf("no healthy exits available")
	}

	exits = m.filterExcludedCountries(exits, input.ExcludeCountries)
	if len(exits) == 0 {
		return nil, fmt.Errorf("no exits after country exclusion")
	}

	// Try preferred countries in order
	for _, countryCode := range input.PreferredCountries {
		countryExits := m.filterByCountry(exits, countryCode)
		if len(countryExits) > 0 {
			return m.getLowestLatencyExit(countryExits), nil
		}
	}

	// Fallback: lowest latency from any country
	return m.getLowestLatencyExit(exits), nil
}

// selectRoundRobin selects next exit in rotation
func (m *OpenVPNOverlayManager) selectRoundRobin(
	ctx context.Context,
	providerID int,
) (*entities.OpenVPNOverlayExit, error) {
	exits, err := m.exitRepo.GetHealthy(ctx, providerID)
	if err != nil {
		return nil, fmt.Errorf("get healthy exits failed: %w", err)
	}

	if len(exits) == 0 {
		return nil, fmt.Errorf("no healthy exits available")
	}

	// Sort by ID for consistent ordering
	sort.Slice(exits, func(i, j int) bool {
		return exits[i].ID < exits[j].ID
	})

	// Get currently active exits
	activeExits, _ := m.exitRepo.GetActive(ctx, providerID)
	if len(activeExits) == 0 {
		return exits[0], nil
	}

	// Find current active exit index
	currentIndex := -1
	for i, exit := range exits {
		for _, active := range activeExits {
			if exit.ID == active.ID {
				currentIndex = i
				break
			}
		}
		if currentIndex >= 0 {
			break
		}
	}

	if currentIndex == -1 {
		return exits[0], nil
	}

	// Select next exit (wrap around)
	nextIndex := (currentIndex + 1) % len(exits)
	return exits[nextIndex], nil
}

// selectRandom selects random exit
func (m *OpenVPNOverlayManager) selectRandom(
	ctx context.Context,
	providerID int,
) (*entities.OpenVPNOverlayExit, error) {
	exits, err := m.exitRepo.GetHealthy(ctx, providerID)
	if err != nil {
		return nil, fmt.Errorf("get healthy exits failed: %w", err)
	}

	if len(exits) == 0 {
		return nil, fmt.Errorf("no healthy exits available")
	}

	randomIndex, err := m.secureRandomInt(len(exits))
	if err != nil {
		return nil, fmt.Errorf("random selection failed: %w", err)
	}

	return exits[randomIndex], nil
}

// ============================================================================
// Helper Functions
// ============================================================================

// filterExcludedCountries removes exits from excluded countries
func (m *OpenVPNOverlayManager) filterExcludedCountries(
	exits []*entities.OpenVPNOverlayExit,
	excludeList []string,
) []*entities.OpenVPNOverlayExit {
	if len(excludeList) == 0 {
		return exits
	}

	excludeMap := make(map[string]bool)
	for _, country := range excludeList {
		excludeMap[country] = true
	}

	filtered := make([]*entities.OpenVPNOverlayExit, 0, len(exits))
	for _, exit := range exits {
		if exit.CountryCode == nil {
			filtered = append(filtered, exit)
			continue
		}
		if !excludeMap[*exit.CountryCode] {
			filtered = append(filtered, exit)
		}
	}

	return filtered
}

// filterByCountry returns exits matching country code
func (m *OpenVPNOverlayManager) filterByCountry(
	exits []*entities.OpenVPNOverlayExit,
	countryCode string,
) []*entities.OpenVPNOverlayExit {
	filtered := make([]*entities.OpenVPNOverlayExit, 0)
	for _, exit := range exits {
		if exit.CountryCode != nil && *exit.CountryCode == countryCode {
			filtered = append(filtered, exit)
		}
	}
	return filtered
}

// filterByMaxLatency filters exits within latency threshold
func (m *OpenVPNOverlayManager) filterByMaxLatency(
	exits []*entities.OpenVPNOverlayExit,
	maxLatencyMs int,
) []*entities.OpenVPNOverlayExit {
	if maxLatencyMs <= 0 {
		return exits
	}

	filtered := make([]*entities.OpenVPNOverlayExit, 0, len(exits))
	for _, exit := range exits {
		if exit.LatencyMs != nil && *exit.LatencyMs <= maxLatencyMs {
			filtered = append(filtered, exit)
		}
	}

	return filtered
}

// getLowestLatencyExit selects exit with lowest latency
func (m *OpenVPNOverlayManager) getLowestLatencyExit(
	exits []*entities.OpenVPNOverlayExit,
) *entities.OpenVPNOverlayExit {
	if len(exits) == 0 {
		return nil
	}

	lowest := exits[0]
	for _, exit := range exits[1:] {
		if exit.LatencyMs != nil && lowest.LatencyMs != nil {
			if *exit.LatencyMs < *lowest.LatencyMs {
				lowest = exit
			}
		}
	}

	return lowest
}

// secureRandomInt generates cryptographically secure random int
func (m *OpenVPNOverlayManager) secureRandomInt(max int) (int, error) {
	nBig, err := rand.Int(rand.Reader, big.NewInt(int64(max)))
	if err != nil {
		return 0, err
	}
	return int(nBig.Int64()), nil
}

// ============================================================================
// Statistics and Summary
// ============================================================================

// ProviderSummary contains summary info for a provider
type ProviderSummary struct {
	Provider      *entities.OpenVPNOverlayProvider
	TotalExits    int
	ActiveExits   int
	HealthyExits  int
	CountryCounts map[string]int
}

// GetProviderSummary returns summary statistics for a provider
func (m *OpenVPNOverlayManager) GetProviderSummary(
	ctx context.Context,
	providerID int,
) (*ProviderSummary, error) {
	provider, err := m.providerRepo.GetByID(ctx, providerID)
	if err != nil {
		return nil, err
	}

	totalExits, err := m.exitRepo.CountByProvider(ctx, providerID)
	if err != nil {
		return nil, err
	}

	activeExits, err := m.exitRepo.CountActiveByProvider(ctx, providerID)
	if err != nil {
		return nil, err
	}

	healthyExits, err := m.exitRepo.GetHealthy(ctx, providerID)
	if err != nil {
		return nil, err
	}

	// Count exits by country
	allExits, err := m.exitRepo.GetByProviderID(ctx, providerID)
	if err != nil {
		return nil, err
	}

	countryCounts := make(map[string]int)
	for _, exit := range allExits {
		if exit.CountryCode != nil {
			countryCounts[*exit.CountryCode]++
		} else {
			countryCounts["unknown"]++
		}
	}

	return &ProviderSummary{
		Provider:      provider,
		TotalExits:    totalExits,
		ActiveExits:   activeExits,
		HealthyExits:  len(healthyExits),
		CountryCounts: countryCounts,
	}, nil
}

// ============================================================================
// Config Hash Calculation
// ============================================================================

// CalculateConfigHash calculates SHA256 hash of configuration
func CalculateConfigHash(config string) string {
	hash := sha256.Sum256([]byte(config))
	return hex.EncodeToString(hash[:])
}

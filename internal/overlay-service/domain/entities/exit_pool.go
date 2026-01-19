package entities

import (
	"fmt"
	"regexp"
	"time"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

// ExitPool represents a logical grouping of VPN exit points for routing purposes.
// Pools aggregate exits from multiple provider interfaces and support cross-protocol routing.
type ExitPool struct {
	ID uuid.UUID

	// Pool Identification
	PoolName    string
	Description string

	// Pool Configuration
	PoolType        value_objects.PoolType
	RoutingStrategy value_objects.PoolRoutingStrategy

	// Regional Configuration (for regional pools)
	RegionCodes []string // ISO 3166-1 alpha-2 country codes

	// Provider Configuration (for provider pools)
	ProviderInterfaceID   *int    // Links to overlay_providers interface
	ProviderInterfaceType *string // "wireguard" or "openvpn"

	// Routing Settings
	MaxLatencyMs         int  // Maximum acceptable latency in ms (0 = unlimited)
	HealthCheckInterval  int  // Seconds between health checks
	EnableAutoFailover   bool // Automatically switch on exit failure
	FailoverThresholdMs  int  // Latency threshold to trigger failover

	// Load Balancing
	EnableLoadBalancing bool // Distribute traffic across exits
	MaxConcurrentExits  int  // Maximum simultaneous active exits (0 = unlimited)

	// Status
	Enabled     bool
	MemberCount int // Cached count of pool members

	// Statistics (cached/aggregated)
	TotalTrafficBytes   int64
	AverageLatencyMs    *int
	HealthyExitCount    int
	DegradedExitCount   int
	OfflineExitCount    int
	LastHealthCheckTime *time.Time

	// Timestamps
	CreatedAt time.Time
	UpdatedAt time.Time
}

// poolNamePattern validates pool names
var poolNamePattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_\-\s]{0,63}$`)

// NewExitPool creates a new exit pool with validation
func NewExitPool(
	poolName string,
	poolType value_objects.PoolType,
	routingStrategy value_objects.PoolRoutingStrategy,
) (*ExitPool, error) {
	if poolName == "" {
		return nil, fmt.Errorf("pool_name required")
	}
	if !poolNamePattern.MatchString(poolName) {
		return nil, fmt.Errorf("invalid pool_name format: must be 1-64 alphanumeric characters")
	}
	if err := poolType.Validate(); err != nil {
		return nil, err
	}
	if err := routingStrategy.Validate(); err != nil {
		return nil, err
	}

	pool := &ExitPool{
		ID:                   uuid.New(),
		PoolName:             poolName,
		PoolType:             poolType,
		RoutingStrategy:      routingStrategy,
		RegionCodes:          []string{},
		MaxLatencyMs:         0,
		HealthCheckInterval:  60,
		EnableAutoFailover:   true,
		FailoverThresholdMs:  500,
		EnableLoadBalancing:  false,
		MaxConcurrentExits:   0,
		Enabled:              true,
		MemberCount:          0,
		HealthyExitCount:     0,
		DegradedExitCount:    0,
		OfflineExitCount:     0,
		CreatedAt:            time.Now(),
		UpdatedAt:            time.Now(),
	}

	return pool, nil
}

// NewRegionalExitPool creates a regional pool with country codes
func NewRegionalExitPool(
	poolName string,
	regionCodes []string,
	routingStrategy value_objects.PoolRoutingStrategy,
) (*ExitPool, error) {
	pool, err := NewExitPool(poolName, value_objects.PoolTypeRegional, routingStrategy)
	if err != nil {
		return nil, err
	}

	if err := pool.SetRegionCodes(regionCodes); err != nil {
		return nil, err
	}

	return pool, nil
}

// NewProviderExitPool creates a pool linked to a specific provider interface
func NewProviderExitPool(
	poolName string,
	providerInterfaceID int,
	providerInterfaceType string,
	routingStrategy value_objects.PoolRoutingStrategy,
) (*ExitPool, error) {
	pool, err := NewExitPool(poolName, value_objects.PoolTypeProvider, routingStrategy)
	if err != nil {
		return nil, err
	}

	if providerInterfaceID <= 0 {
		return nil, fmt.Errorf("invalid provider_interface_id: must be positive")
	}
	if providerInterfaceType != "wireguard" && providerInterfaceType != "openvpn" {
		return nil, fmt.Errorf("invalid provider_interface_type: must be wireguard or openvpn")
	}

	pool.ProviderInterfaceID = &providerInterfaceID
	pool.ProviderInterfaceType = &providerInterfaceType

	return pool, nil
}

// Validate performs comprehensive validation
func (ep *ExitPool) Validate() error {
	if ep.PoolName == "" {
		return fmt.Errorf("pool_name required")
	}
	if !poolNamePattern.MatchString(ep.PoolName) {
		return fmt.Errorf("invalid pool_name format")
	}
	if err := ep.PoolType.Validate(); err != nil {
		return err
	}
	if err := ep.RoutingStrategy.Validate(); err != nil {
		return err
	}

	// Regional pools must have region codes
	if ep.PoolType == value_objects.PoolTypeRegional && len(ep.RegionCodes) == 0 {
		return fmt.Errorf("regional pools must have at least one region_code")
	}

	// Provider pools must have provider interface
	if ep.PoolType == value_objects.PoolTypeProvider {
		if ep.ProviderInterfaceID == nil || *ep.ProviderInterfaceID <= 0 {
			return fmt.Errorf("provider pools must have a valid provider_interface_id")
		}
		if ep.ProviderInterfaceType == nil {
			return fmt.Errorf("provider pools must have a provider_interface_type")
		}
	}

	// Validate region codes
	for _, code := range ep.RegionCodes {
		if err := validateCountryCode(code); err != nil {
			return fmt.Errorf("invalid region_code: %w", err)
		}
	}

	if ep.HealthCheckInterval < 10 {
		return fmt.Errorf("health_check_interval must be >= 10 seconds")
	}

	return nil
}

// SetRegionCodes updates the region codes with validation
func (ep *ExitPool) SetRegionCodes(codes []string) error {
	for _, code := range codes {
		if err := validateCountryCode(code); err != nil {
			return err
		}
	}
	ep.RegionCodes = codes
	ep.UpdatedAt = time.Now()
	return nil
}

// AddRegionCode adds a region code if not already present
func (ep *ExitPool) AddRegionCode(code string) error {
	if err := validateCountryCode(code); err != nil {
		return err
	}
	for _, existing := range ep.RegionCodes {
		if existing == code {
			return nil // Already present
		}
	}
	ep.RegionCodes = append(ep.RegionCodes, code)
	ep.UpdatedAt = time.Now()
	return nil
}

// RemoveRegionCode removes a region code
func (ep *ExitPool) RemoveRegionCode(code string) {
	filtered := make([]string, 0, len(ep.RegionCodes))
	for _, existing := range ep.RegionCodes {
		if existing != code {
			filtered = append(filtered, existing)
		}
	}
	ep.RegionCodes = filtered
	ep.UpdatedAt = time.Now()
}

// HasRegionCode checks if pool includes a specific region
func (ep *ExitPool) HasRegionCode(code string) bool {
	for _, existing := range ep.RegionCodes {
		if existing == code {
			return true
		}
	}
	return false
}

// SetRoutingStrategy updates the routing strategy with validation
func (ep *ExitPool) SetRoutingStrategy(strategy value_objects.PoolRoutingStrategy) error {
	if err := strategy.Validate(); err != nil {
		return err
	}
	ep.RoutingStrategy = strategy
	ep.UpdatedAt = time.Now()
	return nil
}

// Enable activates the pool
func (ep *ExitPool) Enable() {
	ep.Enabled = true
	ep.UpdatedAt = time.Now()
}

// Disable deactivates the pool
func (ep *ExitPool) Disable() {
	ep.Enabled = false
	ep.UpdatedAt = time.Now()
}

// UpdateHealthStats updates the cached health statistics
func (ep *ExitPool) UpdateHealthStats(healthy, degraded, offline int, avgLatency *int) {
	ep.HealthyExitCount = healthy
	ep.DegradedExitCount = degraded
	ep.OfflineExitCount = offline
	ep.AverageLatencyMs = avgLatency
	now := time.Now()
	ep.LastHealthCheckTime = &now
	ep.UpdatedAt = now
}

// UpdateMemberCount updates the cached member count
func (ep *ExitPool) UpdateMemberCount(count int) {
	ep.MemberCount = count
	ep.UpdatedAt = time.Now()
}

// GetTotalExitCount returns total exits in the pool
func (ep *ExitPool) GetTotalExitCount() int {
	return ep.HealthyExitCount + ep.DegradedExitCount + ep.OfflineExitCount
}

// GetHealthPercentage returns the percentage of healthy exits
func (ep *ExitPool) GetHealthPercentage() float64 {
	total := ep.GetTotalExitCount()
	if total == 0 {
		return 0
	}
	return float64(ep.HealthyExitCount) / float64(total) * 100
}

// IsHealthy returns true if pool has sufficient healthy exits
func (ep *ExitPool) IsHealthy() bool {
	return ep.Enabled && ep.HealthyExitCount > 0
}

// NeedsHealthCheck returns true if health check is due
func (ep *ExitPool) NeedsHealthCheck() bool {
	if ep.LastHealthCheckTime == nil {
		return true
	}
	elapsed := time.Since(*ep.LastHealthCheckTime)
	return elapsed.Seconds() >= float64(ep.HealthCheckInterval)
}

// ShouldFailover returns true if conditions warrant automatic failover
func (ep *ExitPool) ShouldFailover(currentLatencyMs int) bool {
	if !ep.EnableAutoFailover {
		return false
	}
	if ep.FailoverThresholdMs <= 0 {
		return false
	}
	return currentLatencyMs > ep.FailoverThresholdMs
}

package entities

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

// ExitPoolMember represents a VPN exit point assigned to an exit pool.
// This is the junction entity linking pools to their member exits (cross-protocol).
type ExitPoolMember struct {
	ID uuid.UUID

	// Pool Reference
	PoolID uuid.UUID

	// Exit Reference (polymorphic - can be WireGuard peer, OpenVPN client, or IPSec connection)
	ExitID      int    // peer_id for WireGuard, client_id for OpenVPN, connection_id for IPSec
	ExitVPNType string // "wireguard", "openvpn", or "ipsec"

	// Provider Reference (where this exit comes from)
	ProviderInterfaceID   int    // The overlay_providers interface ID
	ProviderInterfaceType string // "wireguard", "openvpn", or "ipsec"

	// Exit Metadata (cached from source for display)
	ExitName        string
	CountryCode     *string
	City            *string
	Endpoint        string
	LatencyMs       *int
	HealthStatus    value_objects.HealthStatus
	LastHandshake   *time.Time
	TransferRxBytes int64
	TransferTxBytes int64

	// Routing Configuration
	Weight   int  // For weighted routing (1-100, default 100)
	Priority int  // For failover ordering (1 = highest priority)
	Enabled  bool // Can be disabled without removing from pool

	// Statistics
	SelectionCount    int64 // How many times this exit was selected
	LastSelectedAt    *time.Time
	TotalTrafficBytes int64
	FailureCount      int
	LastFailureAt     *time.Time

	// Timestamps
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewExitPoolMember creates a new pool member with validation
func NewExitPoolMember(
	poolID uuid.UUID,
	exitID int,
	exitVPNType string,
	providerInterfaceID int,
	providerInterfaceType string,
) (*ExitPoolMember, error) {
	if poolID == uuid.Nil {
		return nil, fmt.Errorf("pool_id required")
	}
	if exitID <= 0 {
		return nil, fmt.Errorf("invalid exit_id: must be positive")
	}
	if exitVPNType != "wireguard" && exitVPNType != "openvpn" && exitVPNType != "ipsec" {
		return nil, fmt.Errorf("invalid exit_vpn_type: must be wireguard, openvpn, or ipsec")
	}
	if providerInterfaceID <= 0 {
		return nil, fmt.Errorf("invalid provider_interface_id: must be positive")
	}
	if providerInterfaceType != "wireguard" && providerInterfaceType != "openvpn" && providerInterfaceType != "ipsec" {
		return nil, fmt.Errorf("invalid provider_interface_type: must be wireguard, openvpn, or ipsec")
	}

	member := &ExitPoolMember{
		ID:                    uuid.New(),
		PoolID:                poolID,
		ExitID:                exitID,
		ExitVPNType:           exitVPNType,
		ProviderInterfaceID:   providerInterfaceID,
		ProviderInterfaceType: providerInterfaceType,
		Weight:                100,
		Priority:              1,
		Enabled:               true,
		SelectionCount:        0,
		TotalTrafficBytes:     0,
		FailureCount:          0,
		HealthStatus:          value_objects.Unknown,
		CreatedAt:             time.Now(),
		UpdatedAt:             time.Now(),
	}

	return member, nil
}

// Validate performs comprehensive validation
func (epm *ExitPoolMember) Validate() error {
	if epm.PoolID == uuid.Nil {
		return fmt.Errorf("pool_id required")
	}
	if epm.ExitID <= 0 {
		return fmt.Errorf("invalid exit_id")
	}
	if epm.ExitVPNType != "wireguard" && epm.ExitVPNType != "openvpn" && epm.ExitVPNType != "ipsec" {
		return fmt.Errorf("invalid exit_vpn_type")
	}
	if epm.ProviderInterfaceID <= 0 {
		return fmt.Errorf("invalid provider_interface_id")
	}
	if epm.Weight < 1 || epm.Weight > 100 {
		return fmt.Errorf("weight must be between 1 and 100")
	}
	if epm.Priority < 1 {
		return fmt.Errorf("priority must be >= 1")
	}
	return nil
}

// SetExitMetadata updates cached exit information
func (epm *ExitPoolMember) SetExitMetadata(
	exitName string,
	countryCode *string,
	city *string,
	endpoint string,
) {
	epm.ExitName = exitName
	epm.CountryCode = countryCode
	epm.City = city
	epm.Endpoint = endpoint
	epm.UpdatedAt = time.Now()
}

// UpdateHealthStatus updates health-related fields
func (epm *ExitPoolMember) UpdateHealthStatus(
	status value_objects.HealthStatus,
	latencyMs *int,
	lastHandshake *time.Time,
) {
	epm.HealthStatus = status
	epm.LatencyMs = latencyMs
	epm.LastHandshake = lastHandshake
	epm.UpdatedAt = time.Now()
}

// UpdateTrafficStats updates transfer statistics
func (epm *ExitPoolMember) UpdateTrafficStats(rxBytes, txBytes int64) {
	epm.TransferRxBytes = rxBytes
	epm.TransferTxBytes = txBytes
	epm.TotalTrafficBytes = rxBytes + txBytes
	epm.UpdatedAt = time.Now()
}

// SetWeight updates the routing weight with validation
func (epm *ExitPoolMember) SetWeight(weight int) error {
	if weight < 1 || weight > 100 {
		return fmt.Errorf("weight must be between 1 and 100")
	}
	epm.Weight = weight
	epm.UpdatedAt = time.Now()
	return nil
}

// SetPriority updates the failover priority
func (epm *ExitPoolMember) SetPriority(priority int) error {
	if priority < 1 {
		return fmt.Errorf("priority must be >= 1")
	}
	epm.Priority = priority
	epm.UpdatedAt = time.Now()
	return nil
}

// Enable activates this member for routing
func (epm *ExitPoolMember) Enable() {
	epm.Enabled = true
	epm.UpdatedAt = time.Now()
}

// Disable deactivates this member from routing
func (epm *ExitPoolMember) Disable() {
	epm.Enabled = false
	epm.UpdatedAt = time.Now()
}

// MarkSelected records that this exit was selected for routing
func (epm *ExitPoolMember) MarkSelected() {
	epm.SelectionCount++
	now := time.Now()
	epm.LastSelectedAt = &now
	epm.UpdatedAt = now
}

// MarkFailure records a routing failure
func (epm *ExitPoolMember) MarkFailure() {
	epm.FailureCount++
	now := time.Now()
	epm.LastFailureAt = &now
	epm.UpdatedAt = now
}

// ResetFailures clears the failure counter
func (epm *ExitPoolMember) ResetFailures() {
	epm.FailureCount = 0
	epm.LastFailureAt = nil
	epm.UpdatedAt = time.Now()
}

// IsHealthy returns true if the exit is healthy and enabled
func (epm *ExitPoolMember) IsHealthy() bool {
	return epm.Enabled && epm.HealthStatus == value_objects.Healthy
}

// IsAvailable returns true if the exit can be used for routing
func (epm *ExitPoolMember) IsAvailable() bool {
	if !epm.Enabled {
		return false
	}
	// Allow healthy or degraded exits
	return epm.HealthStatus == value_objects.Healthy ||
		epm.HealthStatus == value_objects.Degraded
}

// IsCrossProtocol returns true if exit protocol differs from provider protocol
func (epm *ExitPoolMember) IsCrossProtocol() bool {
	return epm.ExitVPNType != epm.ProviderInterfaceType
}

// GetEffectiveWeight returns the weight adjusted for health status
func (epm *ExitPoolMember) GetEffectiveWeight() int {
	if !epm.IsAvailable() {
		return 0
	}
	if epm.HealthStatus == value_objects.Degraded {
		// Reduce weight for degraded exits
		return epm.Weight / 2
	}
	return epm.Weight
}

// GetLatencyScore returns a score based on latency (lower is better)
func (epm *ExitPoolMember) GetLatencyScore() int {
	if epm.LatencyMs == nil {
		return 9999 // Unknown latency gets worst score
	}
	return *epm.LatencyMs
}

// GetDisplayName returns a formatted display name
func (epm *ExitPoolMember) GetDisplayName() string {
	if epm.ExitName != "" {
		return epm.ExitName
	}
	return fmt.Sprintf("%s-%d", epm.ExitVPNType, epm.ExitID)
}

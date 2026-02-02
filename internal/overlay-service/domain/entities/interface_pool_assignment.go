package entities

import (
	"fmt"
	"net"
	"time"

	"github.com/google/uuid"
)

// InterfacePoolAssignment links an overlay_clients interface to one or more exit pools.
// This defines which pools an interface can route traffic through.
type InterfacePoolAssignment struct {
	ID uuid.UUID

	// Interface Reference (the overlay_clients interface)
	InterfaceID      int    // wireguard, openvpn, or ipsec interface ID
	InterfaceVPNType string // "wireguard", "openvpn", or "ipsec"

	// Pool Reference
	PoolID uuid.UUID

	// Routing Configuration
	Priority       int     // Order of pool selection (1 = primary)
	Weight         int     // For load balancing across pools (1-100)
	TrafficPercent float64 // Target traffic percentage (0-100, for load balancing)
	Enabled        bool

	// Traffic Matching (optional - route specific traffic to this pool)
	MatchSourceNets  []string // Source CIDRs to match
	MatchDestNets    []string // Destination CIDRs to match (empty = all)
	MatchProtocols   []string // tcp, udp, icmp (empty = all)
	MatchDescription string   // Human-readable description of the match rule

	// Statistics
	TotalTrafficBytes int64
	SelectionCount    int64
	LastUsedAt        *time.Time

	// Timestamps
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewInterfacePoolAssignment creates a new assignment with validation
func NewInterfacePoolAssignment(
	interfaceID int,
	interfaceVPNType string,
	poolID uuid.UUID,
) (*InterfacePoolAssignment, error) {
	if interfaceID <= 0 {
		return nil, fmt.Errorf("invalid interface_id: must be positive")
	}
	if interfaceVPNType != "wireguard" && interfaceVPNType != "openvpn" && interfaceVPNType != "ipsec" {
		return nil, fmt.Errorf("invalid interface_vpn_type: must be wireguard, openvpn, or ipsec")
	}
	if poolID == uuid.Nil {
		return nil, fmt.Errorf("pool_id required")
	}

	assignment := &InterfacePoolAssignment{
		ID:               uuid.New(),
		InterfaceID:      interfaceID,
		InterfaceVPNType: interfaceVPNType,
		PoolID:           poolID,
		Priority:         1,
		Weight:           100,
		TrafficPercent:   100,
		Enabled:          true,
		MatchSourceNets:  []string{},
		MatchDestNets:    []string{},
		MatchProtocols:   []string{},
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	return assignment, nil
}

// Validate performs comprehensive validation
func (ipa *InterfacePoolAssignment) Validate() error {
	if ipa.InterfaceID <= 0 {
		return fmt.Errorf("invalid interface_id")
	}
	if ipa.InterfaceVPNType != "wireguard" && ipa.InterfaceVPNType != "openvpn" && ipa.InterfaceVPNType != "ipsec" {
		return fmt.Errorf("invalid interface_vpn_type")
	}
	if ipa.PoolID == uuid.Nil {
		return fmt.Errorf("pool_id required")
	}
	if ipa.Priority < 1 {
		return fmt.Errorf("priority must be >= 1")
	}
	if ipa.Weight < 1 || ipa.Weight > 100 {
		return fmt.Errorf("weight must be between 1 and 100")
	}
	if ipa.TrafficPercent < 0 || ipa.TrafficPercent > 100 {
		return fmt.Errorf("traffic_percent must be between 0 and 100")
	}

	// Validate CIDRs
	for _, cidr := range ipa.MatchSourceNets {
		if err := validateCIDR(cidr); err != nil {
			return fmt.Errorf("invalid match_source_net: %w", err)
		}
	}
	for _, cidr := range ipa.MatchDestNets {
		if err := validateCIDR(cidr); err != nil {
			return fmt.Errorf("invalid match_dest_net: %w", err)
		}
	}

	// Validate protocols
	validProtocols := map[string]bool{"tcp": true, "udp": true, "icmp": true, "all": true}
	for _, proto := range ipa.MatchProtocols {
		if !validProtocols[proto] {
			return fmt.Errorf("invalid match_protocol: %s", proto)
		}
	}

	return nil
}

// SetPriority updates the priority
func (ipa *InterfacePoolAssignment) SetPriority(priority int) error {
	if priority < 1 {
		return fmt.Errorf("priority must be >= 1")
	}
	ipa.Priority = priority
	ipa.UpdatedAt = time.Now()
	return nil
}

// SetWeight updates the routing weight
func (ipa *InterfacePoolAssignment) SetWeight(weight int) error {
	if weight < 1 || weight > 100 {
		return fmt.Errorf("weight must be between 1 and 100")
	}
	ipa.Weight = weight
	ipa.UpdatedAt = time.Now()
	return nil
}

// SetTrafficPercent updates the traffic percentage target
func (ipa *InterfacePoolAssignment) SetTrafficPercent(percent float64) error {
	if percent < 0 || percent > 100 {
		return fmt.Errorf("traffic_percent must be between 0 and 100")
	}
	ipa.TrafficPercent = percent
	ipa.UpdatedAt = time.Now()
	return nil
}

// Enable activates this assignment
func (ipa *InterfacePoolAssignment) Enable() {
	ipa.Enabled = true
	ipa.UpdatedAt = time.Now()
}

// Disable deactivates this assignment
func (ipa *InterfacePoolAssignment) Disable() {
	ipa.Enabled = false
	ipa.UpdatedAt = time.Now()
}

// SetMatchRules updates the traffic matching rules
func (ipa *InterfacePoolAssignment) SetMatchRules(
	sourceNets []string,
	destNets []string,
	protocols []string,
	description string,
) error {
	// Validate CIDRs
	for _, cidr := range sourceNets {
		if err := validateCIDR(cidr); err != nil {
			return fmt.Errorf("invalid source_net: %w", err)
		}
	}
	for _, cidr := range destNets {
		if err := validateCIDR(cidr); err != nil {
			return fmt.Errorf("invalid dest_net: %w", err)
		}
	}

	// Validate protocols
	validProtocols := map[string]bool{"tcp": true, "udp": true, "icmp": true, "all": true}
	for _, proto := range protocols {
		if !validProtocols[proto] {
			return fmt.Errorf("invalid protocol: %s", proto)
		}
	}

	ipa.MatchSourceNets = sourceNets
	ipa.MatchDestNets = destNets
	ipa.MatchProtocols = protocols
	ipa.MatchDescription = description
	ipa.UpdatedAt = time.Now()
	return nil
}

// ClearMatchRules removes all traffic matching rules (matches all traffic)
func (ipa *InterfacePoolAssignment) ClearMatchRules() {
	ipa.MatchSourceNets = []string{}
	ipa.MatchDestNets = []string{}
	ipa.MatchProtocols = []string{}
	ipa.MatchDescription = ""
	ipa.UpdatedAt = time.Now()
}

// HasMatchRules returns true if this assignment has traffic matching rules
func (ipa *InterfacePoolAssignment) HasMatchRules() bool {
	return len(ipa.MatchSourceNets) > 0 ||
		len(ipa.MatchDestNets) > 0 ||
		len(ipa.MatchProtocols) > 0
}

// MarkUsed records that this assignment was used for routing
func (ipa *InterfacePoolAssignment) MarkUsed(trafficBytes int64) {
	ipa.SelectionCount++
	ipa.TotalTrafficBytes += trafficBytes
	now := time.Now()
	ipa.LastUsedAt = &now
	ipa.UpdatedAt = now
}

// IsPrimary returns true if this is the primary pool for the interface
func (ipa *InterfacePoolAssignment) IsPrimary() bool {
	return ipa.Priority == 1 && ipa.Enabled
}

// validateCIDR validates a CIDR notation network address
func validateCIDR(cidr string) error {
	_, _, err := net.ParseCIDR(cidr)
	if err != nil {
		return fmt.Errorf("invalid CIDR: %s (%v)", cidr, err)
	}
	return nil
}

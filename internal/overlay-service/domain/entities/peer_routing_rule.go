package entities

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// PeerRoutingRule defines routing rules for directing peer traffic through specific routing interfaces.
// Supports both geo-based routing (by country_code) and per-peer routing (by peer_id).
type PeerRoutingRule struct {
	ID int

	// Server Interface (where clients connect)
	ServerInterfaceID int

	// Routing Selector (either country OR specific peer)
	PeerCountryCode *string // "DE", "AT", "US" - route peers from this country
	PeerID          *int    // Specific peer ID - overrides country rules

	// Target Routing Interface (where to route traffic)
	RoutingInterfaceID uuid.UUID

	// Configuration
	Priority int  // Lower = higher priority
	Enabled  bool // Active/inactive

	// Metadata
	CreatedBy *string

	// Timestamps
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewPeerRoutingRuleByCountry creates a geo-based routing rule
func NewPeerRoutingRuleByCountry(
	serverInterfaceID int,
	countryCode string,
	routingInterfaceID uuid.UUID,
) (*PeerRoutingRule, error) {
	if serverInterfaceID <= 0 {
		return nil, fmt.Errorf("invalid server_interface_id")
	}
	if countryCode == "" {
		return nil, fmt.Errorf("country_code required")
	}
	if !countryCodePattern.MatchString(countryCode) {
		return nil, fmt.Errorf("invalid country_code: must be 2 uppercase letters")
	}
	if routingInterfaceID == uuid.Nil {
		return nil, fmt.Errorf("routing_interface_id required")
	}

	return &PeerRoutingRule{
		ServerInterfaceID:  serverInterfaceID,
		PeerCountryCode:    &countryCode,
		RoutingInterfaceID: routingInterfaceID,
		Priority:           0,
		Enabled:            true,
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
	}, nil
}

// NewPeerRoutingRuleByPeer creates a per-peer routing rule
func NewPeerRoutingRuleByPeer(
	serverInterfaceID int,
	peerID int,
	routingInterfaceID uuid.UUID,
) (*PeerRoutingRule, error) {
	if serverInterfaceID <= 0 {
		return nil, fmt.Errorf("invalid server_interface_id")
	}
	if peerID <= 0 {
		return nil, fmt.Errorf("invalid peer_id")
	}
	if routingInterfaceID == uuid.Nil {
		return nil, fmt.Errorf("routing_interface_id required")
	}

	return &PeerRoutingRule{
		ServerInterfaceID:  serverInterfaceID,
		PeerID:             &peerID,
		RoutingInterfaceID: routingInterfaceID,
		Priority:           0,
		Enabled:            true,
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
	}, nil
}

// Validate performs comprehensive validation
func (r *PeerRoutingRule) Validate() error {
	if r.ServerInterfaceID <= 0 {
		return fmt.Errorf("invalid server_interface_id")
	}
	if r.RoutingInterfaceID == uuid.Nil {
		return fmt.Errorf("routing_interface_id required")
	}

	// Either country_code OR peer_id must be set (not both, not neither)
	hasCountry := r.PeerCountryCode != nil && *r.PeerCountryCode != ""
	hasPeer := r.PeerID != nil && *r.PeerID > 0

	if !hasCountry && !hasPeer {
		return fmt.Errorf("either peer_country_code or peer_id required")
	}
	if hasCountry && hasPeer {
		return fmt.Errorf("cannot set both peer_country_code and peer_id")
	}

	// Validate country code format
	if hasCountry {
		if !countryCodePattern.MatchString(*r.PeerCountryCode) {
			return fmt.Errorf("invalid country_code: must be 2 uppercase letters")
		}
	}

	if r.Priority < 0 {
		return fmt.Errorf("priority cannot be negative")
	}

	return nil
}

// IsGeoBasedRule checks if this is a country-based rule
func (r *PeerRoutingRule) IsGeoBasedRule() bool {
	return r.PeerCountryCode != nil && *r.PeerCountryCode != ""
}

// IsPeerSpecificRule checks if this is a peer-specific rule
func (r *PeerRoutingRule) IsPeerSpecificRule() bool {
	return r.PeerID != nil && *r.PeerID > 0
}

// Enable activates the rule
func (r *PeerRoutingRule) Enable() {
	r.Enabled = true
	r.UpdatedAt = time.Now()
}

// Disable deactivates the rule
func (r *PeerRoutingRule) Disable() {
	r.Enabled = false
	r.UpdatedAt = time.Now()
}

// SetPriority updates rule priority
func (r *PeerRoutingRule) SetPriority(priority int) error {
	if priority < 0 {
		return fmt.Errorf("priority cannot be negative")
	}
	r.Priority = priority
	r.UpdatedAt = time.Now()
	return nil
}

// GetSelectorDescription returns human-readable rule selector
func (r *PeerRoutingRule) GetSelectorDescription() string {
	if r.IsGeoBasedRule() {
		return fmt.Sprintf("Country: %s", *r.PeerCountryCode)
	}
	if r.IsPeerSpecificRule() {
		return fmt.Sprintf("Peer ID: %d", *r.PeerID)
	}
	return "Unknown"
}

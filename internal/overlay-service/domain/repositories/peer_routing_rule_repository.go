package repositories

import (
	"context"

	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
)

// PeerRoutingRuleRepository defines interface for peer routing rule persistence
type PeerRoutingRuleRepository interface {
	// Create creates a new peer routing rule
	Create(ctx context.Context, rule *entities.PeerRoutingRule) error

	// GetByID retrieves a routing rule by ID
	GetByID(ctx context.Context, id int) (*entities.PeerRoutingRule, error)

	// GetByInterface retrieves all routing rules for an interface
	GetByInterface(ctx context.Context, interfaceID int) ([]*entities.PeerRoutingRule, error)

	// GetByInterfaceAndCountry retrieves rule for specific country
	GetByInterfaceAndCountry(ctx context.Context, interfaceID int, countryCode string) (*entities.PeerRoutingRule, error)

	// GetByInterfaceAndPeer retrieves rule for specific peer
	GetByInterfaceAndPeer(ctx context.Context, interfaceID int, peerID int) (*entities.PeerRoutingRule, error)

	// GetActiveByCountry retrieves active routing rule for country
	GetActiveByCountry(ctx context.Context, interfaceID int, countryCode string) (*entities.PeerRoutingRule, error)

	// GetActiveByPeer retrieves active routing rule for specific peer
	GetActiveByPeer(ctx context.Context, interfaceID int, peerID int) (*entities.PeerRoutingRule, error)

	// Update updates an existing routing rule
	Update(ctx context.Context, rule *entities.PeerRoutingRule) error

	// UpdatePriority updates rule priority
	UpdatePriority(ctx context.Context, id int, priority int) error

	// Enable enables a routing rule
	Enable(ctx context.Context, id int) error

	// Disable disables a routing rule
	Disable(ctx context.Context, id int) error

	// Delete deletes a routing rule
	Delete(ctx context.Context, id int) error

	// DeleteByInterfaceAndType deletes rules by interface and type (country/peer)
	DeleteByInterfaceAndType(ctx context.Context, interfaceID int, ruleType string) (int, error)

	// DeleteByInterface deletes all rules for an interface
	DeleteByInterface(ctx context.Context, interfaceID int) (int, error)

	// CountByInterface counts routing rules for an interface
	CountByInterface(ctx context.Context, interfaceID int) (int, error)

	// ListGeoRules retrieves all geo-based rules for an interface
	ListGeoRules(ctx context.Context, interfaceID int) ([]*entities.PeerRoutingRule, error)

	// ListPeerRules retrieves all peer-specific rules for an interface
	ListPeerRules(ctx context.Context, interfaceID int) ([]*entities.PeerRoutingRule, error)
}

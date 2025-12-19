package repositories

import (
	"context"
	"net"

	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

// OpenVPNOverlayClientPeerRepository defines the interface for OpenVPN overlay client peer persistence
type OpenVPNOverlayClientPeerRepository interface {
	// Create creates a new client peer
	Create(ctx context.Context, peer *entities.OpenVPNOverlayClientPeer) error

	// GetByID retrieves a client peer by ID
	GetByID(ctx context.Context, id int) (*entities.OpenVPNOverlayClientPeer, error)

	// GetByInterfaceID retrieves all peers for a client interface
	GetByInterfaceID(ctx context.Context, interfaceID int) ([]*entities.OpenVPNOverlayClientPeer, error)

	// GetByCommonName retrieves a peer by interface and common name
	GetByCommonName(ctx context.Context, interfaceID int, commonName string) (*entities.OpenVPNOverlayClientPeer, error)

	// GetConnected retrieves all connected peers for a client interface
	GetConnected(ctx context.Context, interfaceID int) ([]*entities.OpenVPNOverlayClientPeer, error)

	// GetByCountry retrieves peers filtered by client country
	GetByCountry(ctx context.Context, interfaceID int, countryCode string) ([]*entities.OpenVPNOverlayClientPeer, error)

	// GetWithRoutingOverride retrieves peers with custom routing
	GetWithRoutingOverride(ctx context.Context, interfaceID int) ([]*entities.OpenVPNOverlayClientPeer, error)

	// Update updates an existing client peer
	Update(ctx context.Context, peer *entities.OpenVPNOverlayClientPeer) error

	// UpdateConnection updates connection state
	UpdateConnection(ctx context.Context, id int, connected bool, realIP net.IP, assignedIP string) error

	// UpdateTrafficStats updates traffic counters
	UpdateTrafficStats(ctx context.Context, id int, bytesRx, bytesTx int64) error

	// UpdateGeo updates client geographic location
	UpdateGeo(ctx context.Context, id int, countryCode, city string, lat, lon float64) error

	// UpdateRouting updates peer-specific routing
	UpdateRouting(ctx context.Context, id int, policy *value_objects.RoutingPolicy, exitID *int, exitType *string) error

	// ClearRouting removes peer-specific routing
	ClearRouting(ctx context.Context, id int) error

	// Delete deletes a client peer
	Delete(ctx context.Context, id int) error

	// DeleteByInterface deletes all peers for a client interface
	DeleteByInterface(ctx context.Context, interfaceID int) error

	// CountByInterface counts peers for a client interface
	CountByInterface(ctx context.Context, interfaceID int) (int, error)

	// CountConnected counts connected peers for a client interface
	CountConnected(ctx context.Context, interfaceID int) (int, error)

	// DisconnectAll marks all peers as disconnected for a client interface
	DisconnectAll(ctx context.Context, interfaceID int) error
}

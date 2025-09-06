package repositories

import (
	"context"
	"errors"
	"net"
	"time"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// Repository error definitions
var (
	ErrPeerNotFound = errors.New("peer not found")
	ErrPeerExists   = errors.New("peer already exists")
)

// PeerRepository defines the interface for peer persistence
type PeerRepository interface {
	// Create creates a new peer
	Create(ctx context.Context, peer *entities.Peer) error

	// Update updates an existing peer
	Update(ctx context.Context, peer *entities.Peer) error

	// Delete deletes a peer
	Delete(ctx context.Context, id string) error

	// GetByID retrieves a peer by its ID
	GetByID(ctx context.Context, id string) (*entities.Peer, error)

	// GetByPublicKey retrieves a peer by its public key
	GetByPublicKey(ctx context.Context, publicKey string) (*entities.Peer, error)

	// GetByInterfaceID retrieves all peers for a specific interface
	GetByInterfaceID(ctx context.Context, interfaceID string) ([]*entities.Peer, error)

	// GetByName retrieves a peer by name
	GetByName(ctx context.Context, name string) (*entities.Peer, error)

	// GetAll retrieves all peers
	GetAll(ctx context.Context) ([]*entities.Peer, error)

	// GetByStatus retrieves all peers with a specific status
	GetByStatus(ctx context.Context, status entities.PeerStatus) ([]*entities.Peer, error)

	// GetActivePeers retrieves all active peers
	GetActivePeers(ctx context.Context) ([]*entities.Peer, error)

	// GetInactivePeers retrieves all inactive peers
	GetInactivePeers(ctx context.Context) ([]*entities.Peer, error)

	// GetExpiredPeers retrieves all expired peers
	GetExpiredPeers(ctx context.Context) ([]*entities.Peer, error)

	// GetPeersWithEndpoint retrieves all peers that have an endpoint configured
	GetPeersWithEndpoint(ctx context.Context) ([]*entities.Peer, error)

	// GetPeersByAllowedIP retrieves peers that have the specified IP in their allowed IPs
	GetPeersByAllowedIP(ctx context.Context, ip net.IPNet) ([]*entities.Peer, error)

	// UpdateHandshake updates the handshake time for a peer
	UpdateHandshake(ctx context.Context, id string, handshakeTime time.Time) error

	// UpdateTransferStats updates the transfer statistics for a peer
	UpdateTransferStats(ctx context.Context, id string, rx, tx uint64) error

	// UpdateStatus updates the status of a peer
	UpdateStatus(ctx context.Context, id string, status entities.PeerStatus) error

	// UpdateEndpoint updates the endpoint for a peer
	UpdateEndpoint(ctx context.Context, id string, endpoint *net.UDPAddr) error

	// CountByInterface counts peers by interface ID
	CountByInterface(ctx context.Context) (map[string]int, error)

	// CountByStatus counts peers by status
	CountByStatus(ctx context.Context) (map[entities.PeerStatus]int, error)

	// GetRecentlyActive retrieves peers that were active in the last duration
	GetRecentlyActive(ctx context.Context, since time.Duration) ([]*entities.Peer, error)

	// GetRecentlyCreated retrieves peers created in the last duration
	GetRecentlyCreated(ctx context.Context, since time.Duration) ([]*entities.Peer, error)

	// GetPeersWithHighTraffic retrieves peers with traffic above threshold
	GetPeersWithHighTraffic(ctx context.Context, rxThreshold, txThreshold uint64) ([]*entities.Peer, error)

	// GetStaleHandshakes retrieves peers with handshakes older than duration
	GetStaleHandshakes(ctx context.Context, olderThan time.Duration) ([]*entities.Peer, error)

	// Exists checks if a peer with the given ID exists
	Exists(ctx context.Context, id string) (bool, error)

	// PublicKeyExists checks if a peer with the given public key exists
	PublicKeyExists(ctx context.Context, publicKey string) (bool, error)

	// GetPeerMetadata retrieves metadata for a peer
	GetPeerMetadata(ctx context.Context, peerID string) (map[string]string, error)

	// SetPeerMetadata sets metadata for a peer
	SetPeerMetadata(ctx context.Context, peerID string, metadata map[string]string) error

	// DeletePeerMetadata deletes specific metadata key for a peer
	DeletePeerMetadata(ctx context.Context, peerID, key string) error

	// BulkCreate creates multiple peers in a single transaction
	BulkCreate(ctx context.Context, peers []*entities.Peer) error

	// BulkUpdate updates multiple peers in a single transaction
	BulkUpdate(ctx context.Context, peers []*entities.Peer) error

	// BulkDelete deletes multiple peers in a single transaction
	BulkDelete(ctx context.Context, peerIDs []string) error

	// GetTotalTraffic gets the sum of all peer traffic
	GetTotalTraffic(ctx context.Context) (rx, tx uint64, err error)

	// GetInterfaceTraffic gets total traffic for a specific interface
	GetInterfaceTraffic(ctx context.Context, interfaceID string) (rx, tx uint64, err error)

	// Transaction support for atomic operations
	BeginTransaction(ctx context.Context) (Transaction, error)
}

// PeerFilter represents filter criteria for peer queries
type PeerFilter struct {
	InterfaceID         string              `json:"interface_id,omitempty"`
	Status              entities.PeerStatus `json:"status,omitempty"`
	PublicKeyContains   string              `json:"public_key_contains,omitempty"`
	NameContains        string              `json:"name_contains,omitempty"`
	AllowedIPContains   string              `json:"allowed_ip_contains,omitempty"`
	EndpointHost        string              `json:"endpoint_host,omitempty"`
	EndpointPort        *int                `json:"endpoint_port,omitempty"`
	HasEndpoint         *bool               `json:"has_endpoint,omitempty"`
	MinTransferRX       *uint64             `json:"min_transfer_rx,omitempty"`
	MaxTransferRX       *uint64             `json:"max_transfer_rx,omitempty"`
	MinTransferTX       *uint64             `json:"min_transfer_tx,omitempty"`
	MaxTransferTX       *uint64             `json:"max_transfer_tx,omitempty"`
	LastHandshakeAfter  time.Time           `json:"last_handshake_after,omitempty"`
	LastHandshakeBefore time.Time           `json:"last_handshake_before,omitempty"`
	CreatedAfter        *time.Time          `json:"created_after,omitempty"`
	CreatedBefore       *time.Time          `json:"created_before,omitempty"`
	UpdatedAfter        *time.Time          `json:"updated_after,omitempty"`
	UpdatedBefore       *time.Time          `json:"updated_before,omitempty"`
	HasKeepalive        *bool               `json:"has_keepalive,omitempty"`
	MinKeepalive        *int                `json:"min_keepalive,omitempty"`
	MaxKeepalive        *int                `json:"max_keepalive,omitempty"`
}

// PeerConnectionStats represents peer connection statistics for updates
type PeerConnectionStats struct {
	TransferRX         uint64    `json:"transfer_rx"`
	TransferTX         uint64    `json:"transfer_tx"`
	LastHandshake      time.Time `json:"last_handshake"`
	LatestActivityTime time.Time `json:"latest_activity_time"`
}

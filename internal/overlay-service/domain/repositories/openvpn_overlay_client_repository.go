package repositories

import (
	"context"

	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

// OpenVPNOverlayClientRepository defines the interface for OpenVPN overlay client persistence
type OpenVPNOverlayClientRepository interface {
	// Create creates a new OpenVPN overlay client interface
	Create(ctx context.Context, client *entities.OpenVPNOverlayClient) error

	// GetByID retrieves a client interface by ID
	GetByID(ctx context.Context, id int) (*entities.OpenVPNOverlayClient, error)

	// GetByAgentID retrieves all client interfaces for an agent
	GetByAgentID(ctx context.Context, agentID string) ([]*entities.OpenVPNOverlayClient, error)

	// GetByAgentAndName retrieves a client interface by agent and name
	GetByAgentAndName(ctx context.Context, agentID, interfaceName string) (*entities.OpenVPNOverlayClient, error)

	// GetByAgentAndPort retrieves a client interface by agent, port, and protocol
	GetByAgentAndPort(ctx context.Context, agentID string, port int, protocol string) (*entities.OpenVPNOverlayClient, error)

	// GetEnabled retrieves all enabled client interfaces for an agent
	GetEnabled(ctx context.Context, agentID string) ([]*entities.OpenVPNOverlayClient, error)

	// GetRunning retrieves all running client interfaces for an agent
	GetRunning(ctx context.Context, agentID string) ([]*entities.OpenVPNOverlayClient, error)

	// GetAutostart retrieves client interfaces with autostart enabled
	GetAutostart(ctx context.Context, agentID string) ([]*entities.OpenVPNOverlayClient, error)

	// Update updates an existing client interface
	Update(ctx context.Context, client *entities.OpenVPNOverlayClient) error

	// UpdateRoutingPolicy updates the routing policy
	UpdateRoutingPolicy(ctx context.Context, id int, policy value_objects.RoutingPolicy) error

	// UpdateManualRouting updates manual routing configuration
	UpdateManualRouting(ctx context.Context, id int, providerID, exitID *int, wgPeerID *int) error

	// UpdateRoundRobin updates round-robin state
	UpdateRoundRobin(ctx context.Context, id int, currentIndex int) error

	// SetRunning sets the running state
	SetRunning(ctx context.Context, id int, running bool) error

	// SetEnabled sets the enabled state
	SetEnabled(ctx context.Context, id int, enabled bool) error

	// Delete deletes a client interface
	Delete(ctx context.Context, id int) error

	// CountByAgent counts client interfaces for an agent
	CountByAgent(ctx context.Context, agentID string) (int, error)

	// ListAll retrieves all client interfaces (for admin)
	ListAll(ctx context.Context) ([]*entities.OpenVPNOverlayClient, error)
}

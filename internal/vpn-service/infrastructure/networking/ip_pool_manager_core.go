package networking

import (
	"context"
	"fmt"
	"net"
	"sync"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// IPPoolManager manages IP address pools and routing tables at the system level
type IPPoolManager struct {
	routingTable  string
	commandRunner CommandRunner
	validator     *NetworkValidator
	mutex         sync.RWMutex
	activePools   map[string]*entities.IPPool
	routeCache    map[string][]RouteEntry
}

// CommandRunner defines interface for executing network commands
type CommandRunner interface {
	Execute(ctx context.Context, command string, args ...string) ([]byte, error)
}

// NetworkValidator validates network configurations
type NetworkValidator struct{}

// RouteEntry represents a routing table entry
type RouteEntry struct {
	Destination string `json:"destination"`
	Gateway     string `json:"gateway"`
	Interface   string `json:"interface"`
	Metric      int    `json:"metric"`
	Table       string `json:"table"`
	Type        string `json:"type"` // "unicast", "local", "broadcast", etc.
}

// NetworkInterface represents a network interface configuration
type NetworkInterface struct {
	Name      string   `json:"name"`
	Type      string   `json:"type"`
	State     string   `json:"state"`
	Addresses []string `json:"addresses"`
	MTU       int      `json:"mtu"`
}

// NewIPPoolManager creates a new IP pool manager
func NewIPPoolManager(routingTable string) *IPPoolManager {
	return &IPPoolManager{
		routingTable:  routingTable,
		commandRunner: &DefaultCommandRunner{},
		validator:     &NetworkValidator{},
		activePools:   make(map[string]*entities.IPPool),
		routeCache:    make(map[string][]RouteEntry),
	}
}

// ActivatePool activates an IP pool and configures system routing
func (m *IPPoolManager) ActivatePool(ctx context.Context, pool *entities.IPPool, interfaceName string) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	if err := m.validator.ValidatePool(pool); err != nil {
		return fmt.Errorf("pool validation failed: %w", err)
	}

	// Configure network interface for the pool
	if err := m.configurePoolInterface(ctx, pool, interfaceName); err != nil {
		return fmt.Errorf("failed to configure interface: %w", err)
	}

	// Setup routing for the pool
	if err := m.setupPoolRouting(ctx, pool, interfaceName); err != nil {
		return fmt.Errorf("failed to setup routing: %w", err)
	}

	// Add iptables rules for the pool
	if err := m.setupPoolFirewall(ctx, pool, interfaceName); err != nil {
		return fmt.Errorf("failed to setup firewall: %w", err)
	}

	// Store active pool
	m.activePools[pool.ID] = pool

	return nil
}

// DeactivatePool deactivates an IP pool and removes system routing
func (m *IPPoolManager) DeactivatePool(ctx context.Context, poolID string, interfaceName string) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	pool, exists := m.activePools[poolID]
	if !exists {
		return fmt.Errorf("pool %s is not active", poolID)
	}

	// Remove firewall rules
	if err := m.removePoolFirewall(ctx, pool, interfaceName); err != nil {
		// Log but continue - rules might not exist
		_ = err
	}

	// Remove routing
	if err := m.removePoolRouting(ctx, pool, interfaceName); err != nil {
		// Log but continue - routes might not exist
		_ = err
	}

	// Remove from active pools
	delete(m.activePools, poolID)
	delete(m.routeCache, poolID)

	return nil
}

// AllocateIP allocates an IP from the pool and configures routing
func (m *IPPoolManager) AllocateIP(ctx context.Context, pool *entities.IPPool, peerID, interfaceID string, requestedIP net.IP) (*entities.IPAllocation, error) {
	// Allocate IP from pool (domain logic)
	allocation, err := pool.AllocateIP(peerID, interfaceID, requestedIP)
	if err != nil {
		return nil, fmt.Errorf("failed to allocate IP: %w", err)
	}

	// Configure routing for the allocated IP
	if err := m.configureIPRouting(ctx, allocation, pool); err != nil {
		// Rollback allocation
		_ = pool.ReleaseIP(allocation.IP)
		return nil, fmt.Errorf("failed to configure IP routing: %w", err)
	}

	return allocation, nil
}

// ReleaseIP releases an IP allocation and removes routing
func (m *IPPoolManager) ReleaseIP(ctx context.Context, pool *entities.IPPool, ip net.IP) error {
	// Get allocation info before releasing
	allocation, exists := pool.GetAllocation(ip)
	if !exists {
		return fmt.Errorf("IP %s is not allocated", ip)
	}

	// Remove routing configuration
	if err := m.removeIPRouting(ctx, allocation, pool); err != nil {
		// Log but continue - routes might not exist
		_ = err
	}

	// Release from pool (domain logic)
	return pool.ReleaseIP(ip)
}

// GetPoolRoutes returns routing table entries for a pool
func (m *IPPoolManager) GetPoolRoutes(ctx context.Context, poolID string) ([]RouteEntry, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	if cached, exists := m.routeCache[poolID]; exists {
		return cached, nil
	}

	pool, exists := m.activePools[poolID]
	if !exists {
		return nil, fmt.Errorf("pool %s is not active", poolID)
	}

	routes, err := m.queryPoolRoutes(ctx, pool)
	if err != nil {
		return nil, fmt.Errorf("failed to query routes: %w", err)
	}

	// Cache the results
	m.routeCache[poolID] = routes

	return routes, nil
}

// GetNetworkInterfaces returns information about network interfaces
func (m *IPPoolManager) GetNetworkInterfaces(ctx context.Context) ([]NetworkInterface, error) {
	output, err := m.commandRunner.Execute(ctx, "ip", "addr", "show")
	if err != nil {
		return nil, fmt.Errorf("failed to get interfaces: %w", err)
	}

	return m.parseNetworkInterfaces(string(output)), nil
}

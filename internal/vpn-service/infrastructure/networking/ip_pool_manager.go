package networking

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"strings"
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
	}

	// Remove routing
	if err := m.removePoolRouting(ctx, pool, interfaceName); err != nil {
		// Log but continue - routes might not exist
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
		pool.ReleaseIP(allocation.IP)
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

// UpdatePoolRouting updates routing configuration for a pool
func (m *IPPoolManager) UpdatePoolRouting(ctx context.Context, pool *entities.IPPool, interfaceName string) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	// Remove existing routing
	if err := m.removePoolRouting(ctx, pool, interfaceName); err != nil {
		// Log but continue
	}

	// Setup new routing
	if err := m.setupPoolRouting(ctx, pool, interfaceName); err != nil {
		return fmt.Errorf("failed to update routing: %w", err)
	}

	// Clear cache
	delete(m.routeCache, pool.ID)

	return nil
}

// GetNetworkInterfaces returns information about network interfaces
func (m *IPPoolManager) GetNetworkInterfaces(ctx context.Context) ([]NetworkInterface, error) {
	output, err := m.commandRunner.Execute(ctx, "ip", "addr", "show")
	if err != nil {
		return nil, fmt.Errorf("failed to get interfaces: %w", err)
	}

	return m.parseNetworkInterfaces(string(output)), nil
}

// configurePoolInterface configures network interface for the pool
func (m *IPPoolManager) configurePoolInterface(ctx context.Context, pool *entities.IPPool, interfaceName string) error {
	// Add the pool network to the interface
	address := fmt.Sprintf("%s/%d", pool.Network.IP.String(), getPrefixLength(pool.Network.Mask))

	if _, err := m.commandRunner.Execute(ctx, "ip", "addr", "add", address, "dev", interfaceName); err != nil {
		// Check if address already exists
		if !strings.Contains(err.Error(), "File exists") {
			return fmt.Errorf("failed to add address to interface: %w", err)
		}
	}

	return nil
}

// setupPoolRouting configures routing for the pool
func (m *IPPoolManager) setupPoolRouting(ctx context.Context, pool *entities.IPPool, interfaceName string) error {
	// Add route for the pool network
	network := pool.Network.String()

	args := []string{"route", "add", network, "dev", interfaceName}
	if m.routingTable != "" && m.routingTable != "main" {
		args = append(args, "table", m.routingTable)
	}

	if _, err := m.commandRunner.Execute(ctx, "ip", args...); err != nil {
		// Check if route already exists
		if !strings.Contains(err.Error(), "File exists") {
			return fmt.Errorf("failed to add route: %w", err)
		}
	}

	// Add local routes for gateway if specified
	if pool.Gateway != nil {
		gatewayRoute := fmt.Sprintf("%s/32", pool.Gateway.String())
		args := []string{"route", "add", gatewayRoute, "dev", interfaceName, "scope", "link"}
		if m.routingTable != "" && m.routingTable != "main" {
			args = append(args, "table", m.routingTable)
		}

		if _, err := m.commandRunner.Execute(ctx, "ip", args...); err != nil {
			// Check if route already exists
			if !strings.Contains(err.Error(), "File exists") {
				return fmt.Errorf("failed to add gateway route: %w", err)
			}
		}
	}

	return nil
}

// removePoolRouting removes routing for the pool
func (m *IPPoolManager) removePoolRouting(ctx context.Context, pool *entities.IPPool, interfaceName string) error {
	// Remove pool network route
	network := pool.Network.String()

	args := []string{"route", "del", network, "dev", interfaceName}
	if m.routingTable != "" && m.routingTable != "main" {
		args = append(args, "table", m.routingTable)
	}

	if _, err := m.commandRunner.Execute(ctx, "ip", args...); err != nil {
		// Route might not exist, continue
	}

	// Remove gateway route if specified
	if pool.Gateway != nil {
		gatewayRoute := fmt.Sprintf("%s/32", pool.Gateway.String())
		args := []string{"route", "del", gatewayRoute, "dev", interfaceName}
		if m.routingTable != "" && m.routingTable != "main" {
			args = append(args, "table", m.routingTable)
		}

		if _, err := m.commandRunner.Execute(ctx, "ip", args...); err != nil {
			// Route might not exist, continue
		}
	}

	return nil
}

// setupPoolFirewall sets up iptables rules for the pool
func (m *IPPoolManager) setupPoolFirewall(ctx context.Context, pool *entities.IPPool, interfaceName string) error {
	network := pool.Network.String()

	// Allow traffic within the pool network
	args := []string{"-I", "FORWARD", "-s", network, "-d", network, "-i", interfaceName, "-o", interfaceName, "-j", "ACCEPT"}
	if _, err := m.commandRunner.Execute(ctx, "iptables", args...); err != nil {
		return fmt.Errorf("failed to add internal traffic rule: %w", err)
	}

	// Allow outbound traffic from pool network
	args = []string{"-I", "FORWARD", "-s", network, "-i", interfaceName, "-j", "ACCEPT"}
	if _, err := m.commandRunner.Execute(ctx, "iptables", args...); err != nil {
		return fmt.Errorf("failed to add outbound traffic rule: %w", err)
	}

	// Allow return traffic to pool network (established, related)
	args = []string{"-I", "FORWARD", "-d", network, "-o", interfaceName, "-m", "state", "--state", "ESTABLISHED,RELATED", "-j", "ACCEPT"}
	if _, err := m.commandRunner.Execute(ctx, "iptables", args...); err != nil {
		return fmt.Errorf("failed to add return traffic rule: %w", err)
	}

	return nil
}

// removePoolFirewall removes iptables rules for the pool
func (m *IPPoolManager) removePoolFirewall(ctx context.Context, pool *entities.IPPool, interfaceName string) error {
	network := pool.Network.String()

	// Remove internal traffic rule
	args := []string{"-D", "FORWARD", "-s", network, "-d", network, "-i", interfaceName, "-o", interfaceName, "-j", "ACCEPT"}
	m.commandRunner.Execute(ctx, "iptables", args...)

	// Remove outbound traffic rule
	args = []string{"-D", "FORWARD", "-s", network, "-i", interfaceName, "-j", "ACCEPT"}
	m.commandRunner.Execute(ctx, "iptables", args...)

	// Remove return traffic rule
	args = []string{"-D", "FORWARD", "-d", network, "-o", interfaceName, "-m", "state", "--state", "ESTABLISHED,RELATED", "-j", "ACCEPT"}
	m.commandRunner.Execute(ctx, "iptables", args...)

	return nil
}

// configureIPRouting configures routing for a specific IP allocation
func (m *IPPoolManager) configureIPRouting(ctx context.Context, allocation *entities.IPAllocation, pool *entities.IPPool) error {
	// Add host route for the allocated IP
	ipRoute := fmt.Sprintf("%s/32", allocation.IP.String())

	// Determine interface from InterfaceID
	// This would typically require a mapping from InterfaceID to actual interface name
	interfaceName := allocation.InterfaceID // Simplified assumption

	args := []string{"route", "add", ipRoute, "dev", interfaceName}
	if m.routingTable != "" && m.routingTable != "main" {
		args = append(args, "table", m.routingTable)
	}

	if _, err := m.commandRunner.Execute(ctx, "ip", args...); err != nil {
		// Check if route already exists
		if !strings.Contains(err.Error(), "File exists") {
			return fmt.Errorf("failed to add IP route: %w", err)
		}
	}

	return nil
}

// removeIPRouting removes routing for a specific IP allocation
func (m *IPPoolManager) removeIPRouting(ctx context.Context, allocation *entities.IPAllocation, pool *entities.IPPool) error {
	// Remove host route for the allocated IP
	ipRoute := fmt.Sprintf("%s/32", allocation.IP.String())

	// Determine interface from InterfaceID
	interfaceName := allocation.InterfaceID // Simplified assumption

	args := []string{"route", "del", ipRoute, "dev", interfaceName}
	if m.routingTable != "" && m.routingTable != "main" {
		args = append(args, "table", m.routingTable)
	}

	if _, err := m.commandRunner.Execute(ctx, "ip", args...); err != nil {
		// Route might not exist, continue
	}

	return nil
}

// queryPoolRoutes queries routing table for pool-related routes
func (m *IPPoolManager) queryPoolRoutes(ctx context.Context, pool *entities.IPPool) ([]RouteEntry, error) {
	args := []string{"route", "show"}
	if m.routingTable != "" && m.routingTable != "main" {
		args = append(args, "table", m.routingTable)
	}

	output, err := m.commandRunner.Execute(ctx, "ip", args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query routes: %w", err)
	}

	return m.parseRouteOutput(string(output), pool), nil
}

// parseRouteOutput parses ip route output and filters for pool-related routes
func (m *IPPoolManager) parseRouteOutput(output string, pool *entities.IPPool) []RouteEntry {
	var routes []RouteEntry
	lines := strings.Split(output, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		route := m.parseRouteLine(line)

		// Filter routes related to the pool network
		if m.isRouteRelatedToPool(route, pool) {
			routes = append(routes, route)
		}
	}

	return routes
}

// parseRouteLine parses a single route line
func (m *IPPoolManager) parseRouteLine(line string) RouteEntry {
	fields := strings.Fields(line)
	route := RouteEntry{
		Table: m.routingTable,
		Type:  "unicast", // default
	}

	if len(fields) > 0 {
		route.Destination = fields[0]
	}

	for i, field := range fields {
		switch field {
		case "via":
			if i+1 < len(fields) {
				route.Gateway = fields[i+1]
			}
		case "dev":
			if i+1 < len(fields) {
				route.Interface = fields[i+1]
			}
		case "metric":
			if i+1 < len(fields) {
				metric, _ := strconv.Atoi(fields[i+1])
				route.Metric = metric
			}
		case "scope":
			// Handle scope information
		case "src":
			// Handle source routing
		}
	}

	return route
}

// isRouteRelatedToPool checks if a route is related to the pool
func (m *IPPoolManager) isRouteRelatedToPool(route RouteEntry, pool *entities.IPPool) bool {
	// Check if destination is within pool network
	if route.Destination == "" {
		return false
	}

	_, destNet, err := net.ParseCIDR(route.Destination)
	if err != nil {
		// Try parsing as single IP
		destIP := net.ParseIP(route.Destination)
		if destIP == nil {
			return false
		}
		return pool.Network.Contains(destIP)
	}

	// Check if networks overlap
	return m.networksOverlap(pool.Network, destNet)
}

// networksOverlap checks if two networks overlap
func (m *IPPoolManager) networksOverlap(net1, net2 *net.IPNet) bool {
	return net1.Contains(net2.IP) || net2.Contains(net1.IP)
}

// parseNetworkInterfaces parses ip addr show output
func (m *IPPoolManager) parseNetworkInterfaces(output string) []NetworkInterface {
	var interfaces []NetworkInterface
	var currentInterface *NetworkInterface

	lines := strings.Split(output, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Interface line starts with number
		if strings.Contains(line, ":") && (strings.HasPrefix(line, "1:") || strings.HasPrefix(line, "2:") || strings.Contains(line, ": ")) {
			if currentInterface != nil {
				interfaces = append(interfaces, *currentInterface)
			}
			currentInterface = m.parseInterfaceLine(line)
		} else if currentInterface != nil && strings.HasPrefix(line, "inet") {
			// Address line
			address := m.parseAddressLine(line)
			if address != "" {
				currentInterface.Addresses = append(currentInterface.Addresses, address)
			}
		}
	}

	if currentInterface != nil {
		interfaces = append(interfaces, *currentInterface)
	}

	return interfaces
}

// parseInterfaceLine parses an interface line
func (m *IPPoolManager) parseInterfaceLine(line string) *NetworkInterface {
	fields := strings.Fields(line)
	if len(fields) < 2 {
		return nil
	}

	// Interface name is typically the second field, with colon removed
	name := strings.TrimSuffix(fields[1], ":")

	iface := &NetworkInterface{
		Name: name,
		Type: "unknown",
	}

	// Parse flags and state
	for _, field := range fields {
		if strings.Contains(field, "UP") {
			iface.State = "up"
		} else if strings.Contains(field, "DOWN") {
			iface.State = "down"
		}

		if strings.HasPrefix(field, "mtu") {
			mtuStr := strings.TrimPrefix(field, "mtu")
			if mtu, err := strconv.Atoi(mtuStr); err == nil {
				iface.MTU = mtu
			}
		}
	}

	return iface
}

// parseAddressLine parses an address line
func (m *IPPoolManager) parseAddressLine(line string) string {
	fields := strings.Fields(line)
	if len(fields) >= 2 {
		return fields[1] // Second field is typically the address
	}
	return ""
}

// getPrefixLength gets prefix length from network mask
func getPrefixLength(mask net.IPMask) int {
	ones, _ := mask.Size()
	return ones
}

// ValidatePool validates pool configuration
func (v *NetworkValidator) ValidatePool(pool *entities.IPPool) error {
	if pool.Network == nil {
		return fmt.Errorf("pool network is required")
	}

	if pool.Name == "" {
		return fmt.Errorf("pool name is required")
	}

	// Validate network is not too small
	ones, bits := pool.Network.Mask.Size()
	if bits-ones < 2 {
		return fmt.Errorf("network too small (needs at least 4 addresses)")
	}

	return nil
}

// DefaultCommandRunner implements CommandRunner interface
type DefaultCommandRunner struct{}

func (r *DefaultCommandRunner) Execute(ctx context.Context, command string, args ...string) ([]byte, error) {
	// This would use exec.CommandContext in a real implementation
	// For now, return a placeholder
	return []byte(""), fmt.Errorf("command execution not implemented in this context")
}

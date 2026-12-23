package usecases

import (
	"context"
	"fmt"
	"log"
	"net"
	"strings"
)

// RoutingIntegrationManager synchronizes Route Assignments with WireGuard Peer AllowedIPs
// This ensures that routes assigned to agents are automatically reflected in WireGuard configurations
type RoutingIntegrationManager struct {
	routingRepo RoutingRepository
}

// RoutingRepository defines interface for routing data access
type RoutingRepository interface {
	GetActiveRouteAssignmentsForAgent(ctx context.Context, agentID string) ([]RouteAssignment, error)
	GetRouteTemplateByID(ctx context.Context, templateID string) (*RouteTemplate, error)
	GetNetworkByCIDR(ctx context.Context, cidr string) (*Network, error)
	GetInterfaceByNameAndAgent(ctx context.Context, name, agentID string) (*WireGuardInterface, error)
	GetPeersForInterface(ctx context.Context, interfaceID string) ([]WireGuardPeer, error)
	UpdatePeerAllowedIPs(ctx context.Context, peerID string, allowedIPs []string) error
	MarkInterfaceForConfigUpdate(ctx context.Context, interfaceID string) error
}

// RouteAssignment represents a route assignment to an agent or agent group
type RouteAssignment struct {
	ID                string
	RouteTemplateID   string
	TargetType        string // "agent" or "agent_group"
	AgentID           string
	AgentGroupID      string
	Enabled           bool
	OverrideGateway   string
	OverrideInterface string
}

// RouteTemplate represents a reusable route template
type RouteTemplate struct {
	ID                   string
	TemplateName         string
	DestinationNetworkID string
	DestinationCIDR      string
	Gateway              string
	InterfaceName        string
	Metric               int
}

// Network represents a network entity
type Network struct {
	ID          string
	NetworkName string
	NetworkCIDR string
}

// WireGuardInterface represents a WireGuard interface
type WireGuardInterface struct {
	ID            string
	Name          string
	AgentID       string
	InterfaceType string // "client", "server", "router"
}

// WireGuardPeer represents a WireGuard peer
type WireGuardPeer struct {
	ID          string
	InterfaceID string
	PublicKey   string
	Endpoint    string
	AllowedIPs  []string
	VPNIPv4     string // Peer's VPN IP address for routing
	VPNIPv6     string
}

// ResolvedRoute combines route assignment with template and network details
type ResolvedRoute struct {
	AssignmentID    string
	TemplateName    string
	DestinationCIDR string
	Gateway         string
	InterfaceName   string
	Metric          int
}

// NewRoutingIntegrationManager creates a new routing integration manager
func NewRoutingIntegrationManager(repo RoutingRepository) *RoutingIntegrationManager {
	return &RoutingIntegrationManager{
		routingRepo: repo,
	}
}

// SyncRoutesWithWireGuardAllowedIPs synchronizes all routes for an agent with WireGuard AllowedIPs
// This is called when:
// - Agent connects to Gateway
// - Route assignments are bulk-modified
// - Manual sync is triggered
//
// Logic:
//  1. Get all active route assignments for agent
//  2. Group routes by interface name
//  3. For each interface, find matching peer and update AllowedIPs
//  4. Mark interfaces for config update
func (r *RoutingIntegrationManager) SyncRoutesWithWireGuardAllowedIPs(ctx context.Context, agentID string) error {
	if agentID == "" {
		return fmt.Errorf("agent_id cannot be empty")
	}

	// Step 1: Get all active route assignments for agent
	assignments, err := r.routingRepo.GetActiveRouteAssignmentsForAgent(ctx, agentID)
	if err != nil {
		return fmt.Errorf("failed to get route assignments for agent %s: %w", agentID, err)
	}

	if len(assignments) == 0 {
		log.Printf("INFO: No active route assignments for agent %s, skipping WireGuard sync", agentID)
		return nil
	}

	// Step 2: Resolve all routes (get template details, network CIDRs)
	resolvedRoutes, err := r.resolveRouteAssignments(ctx, assignments)
	if err != nil {
		return fmt.Errorf("failed to resolve route assignments: %w", err)
	}

	// Step 3: Group routes by interface name
	routesByInterface := r.groupRoutesByInterface(resolvedRoutes)

	// Step 4: For each interface, update peer AllowedIPs
	for interfaceName, routes := range routesByInterface {
		if interfaceName == "" {
			// A plain route via its gateway: no WireGuard peer carries it.
			continue
		}
		err := r.syncInterfaceRoutes(ctx, agentID, interfaceName, routes)
		if err != nil {
			// Log error but continue with other interfaces
			log.Printf("ERROR: Failed to sync routes for interface %s on agent %s: %v",
				interfaceName, agentID, err)
			continue
		}
	}

	log.Printf("INFO: Successfully synced %d route assignments to WireGuard for agent %s",
		len(resolvedRoutes), agentID)

	return nil
}

// AddRouteToWireGuardAllowedIPs adds a single route assignment to WireGuard peer AllowedIPs
// This is called when:
// - New route assignment is created
// - Route assignment is enabled
//
// Logic:
//  1. Resolve route template details
//  2. Find WireGuard interface and peer
//  3. Add destination CIDR to peer AllowedIPs
//  4. Trigger config update
func (r *RoutingIntegrationManager) AddRouteToWireGuardAllowedIPs(ctx context.Context, assignment RouteAssignment, agentID string) error {
	// Resolve route template
	template, err := r.routingRepo.GetRouteTemplateByID(ctx, assignment.RouteTemplateID)
	if err != nil {
		return fmt.Errorf("failed to get route template: %w", err)
	}

	// Resolve destination CIDR
	destinationCIDR, err := r.resolveDestinationCIDR(ctx, template)
	if err != nil {
		return fmt.Errorf("failed to resolve destination CIDR: %w", err)
	}

	// Determine interface name (use override if provided)
	interfaceName := template.InterfaceName
	if assignment.OverrideInterface != "" {
		interfaceName = assignment.OverrideInterface
	}

	if interfaceName == "" {
		return nil // a plain route via its gateway: no WireGuard peer carries it
	}

	// Determine gateway (use override if provided)
	gateway := template.Gateway
	if assignment.OverrideGateway != "" {
		gateway = assignment.OverrideGateway
	}

	// Find WireGuard interface
	wgInterface, err := r.routingRepo.GetInterfaceByNameAndAgent(ctx, interfaceName, agentID)
	if err != nil {
		return fmt.Errorf("failed to find interface %s on agent %s: %w", interfaceName, agentID, err)
	}

	// Find peer for this route
	peer, err := r.FindPeerForRoute(ctx, wgInterface, gateway)
	if err != nil {
		return fmt.Errorf("failed to find peer for route: %w", err)
	}

	// Add destination CIDR to peer AllowedIPs
	err = r.addCIDRToPeerAllowedIPs(ctx, peer, destinationCIDR)
	if err != nil {
		return fmt.Errorf("failed to update peer AllowedIPs: %w", err)
	}

	// Mark interface for config update
	err = r.routingRepo.MarkInterfaceForConfigUpdate(ctx, wgInterface.ID)
	if err != nil {
		log.Printf("WARNING: Failed to mark interface %s for config update: %v", wgInterface.ID, err)
	}

	log.Printf("INFO: Added route %s to peer %s AllowedIPs for interface %s",
		destinationCIDR, peer.ID, interfaceName)

	return nil
}

// RemoveRouteFromWireGuardAllowedIPs removes a route assignment from WireGuard peer AllowedIPs
// This is called when:
// - Route assignment is deleted
// - Route assignment is disabled
//
// Logic:
//  1. Resolve route template details
//  2. Find WireGuard interface and peer
//  3. Remove destination CIDR from peer AllowedIPs
//  4. Trigger config update
func (r *RoutingIntegrationManager) RemoveRouteFromWireGuardAllowedIPs(ctx context.Context, assignment RouteAssignment, agentID string) error {
	// Resolve route template
	template, err := r.routingRepo.GetRouteTemplateByID(ctx, assignment.RouteTemplateID)
	if err != nil {
		return fmt.Errorf("failed to get route template: %w", err)
	}

	// Resolve destination CIDR
	destinationCIDR, err := r.resolveDestinationCIDR(ctx, template)
	if err != nil {
		return fmt.Errorf("failed to resolve destination CIDR: %w", err)
	}

	// Determine interface name
	interfaceName := template.InterfaceName
	if assignment.OverrideInterface != "" {
		interfaceName = assignment.OverrideInterface
	}

	if interfaceName == "" {
		return nil // a plain route via its gateway: no WireGuard peer carries it
	}

	// Determine gateway
	gateway := template.Gateway
	if assignment.OverrideGateway != "" {
		gateway = assignment.OverrideGateway
	}

	// Find WireGuard interface
	wgInterface, err := r.routingRepo.GetInterfaceByNameAndAgent(ctx, interfaceName, agentID)
	if err != nil {
		return fmt.Errorf("failed to find interface %s on agent %s: %w", interfaceName, agentID, err)
	}

	// Find peer for this route
	peer, err := r.FindPeerForRoute(ctx, wgInterface, gateway)
	if err != nil {
		return fmt.Errorf("failed to find peer for route: %w", err)
	}

	// Remove destination CIDR from peer AllowedIPs
	err = r.removeCIDRFromPeerAllowedIPs(ctx, peer, destinationCIDR)
	if err != nil {
		return fmt.Errorf("failed to update peer AllowedIPs: %w", err)
	}

	// Mark interface for config update
	err = r.routingRepo.MarkInterfaceForConfigUpdate(ctx, wgInterface.ID)
	if err != nil {
		log.Printf("WARNING: Failed to mark interface %s for config update: %v", wgInterface.ID, err)
	}

	log.Printf("INFO: Removed route %s from peer %s AllowedIPs for interface %s",
		destinationCIDR, peer.ID, interfaceName)

	return nil
}

// FindPeerForRoute finds the correct WireGuard peer to handle traffic for a route
// This is a critical function that implements the peer selection algorithm
//
// Preference Order:
//  1. Exact endpoint IP match (peer.Endpoint IP == gateway)
//  2. VPN IP match (peer.VPNIPv4 == gateway) - MOST COMMON
//  3. Single peer on client mode interface (no choice)
//
// Returns error if:
// - Interface has no peers
// - Multiple peers and no match found
func (r *RoutingIntegrationManager) FindPeerForRoute(ctx context.Context, wgInterface *WireGuardInterface, gateway string) (*WireGuardPeer, error) {
	// Get all peers for interface
	peers, err := r.routingRepo.GetPeersForInterface(ctx, wgInterface.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get peers for interface %s: %w", wgInterface.Name, err)
	}

	if len(peers) == 0 {
		return nil, fmt.Errorf("interface %s has no peers configured", wgInterface.Name)
	}

	// Case 1: Single peer (client mode) - easy choice
	if len(peers) == 1 {
		log.Printf("INFO: Interface %s has single peer, using peer %s for route",
			wgInterface.Name, peers[0].ID)
		return &peers[0], nil
	}

	// Case 2: Multiple peers - need to match on gateway
	// Try exact endpoint IP match first
	for i := range peers {
		peer := &peers[i]
		if r.endpointMatchesGateway(peer.Endpoint, gateway) {
			log.Printf("INFO: Found peer %s with endpoint matching gateway %s",
				peer.ID, gateway)
			return peer, nil
		}
	}

	// Try VPN IP match (most common scenario)
	for i := range peers {
		peer := &peers[i]
		if peer.VPNIPv4 == gateway || peer.VPNIPv6 == gateway {
			log.Printf("INFO: Found peer %s with VPN IP matching gateway %s",
				peer.ID, gateway)
			return peer, nil
		}
	}

	// No match found
	return nil, fmt.Errorf("no peer found for gateway %s on interface %s (tried endpoint and VPN IP matching)",
		gateway, wgInterface.Name)
}

// Helper Functions

// resolveRouteAssignments resolves route templates and network details for assignments
func (r *RoutingIntegrationManager) resolveRouteAssignments(ctx context.Context, assignments []RouteAssignment) ([]ResolvedRoute, error) {
	var resolved []ResolvedRoute

	for _, assignment := range assignments {
		template, err := r.routingRepo.GetRouteTemplateByID(ctx, assignment.RouteTemplateID)
		if err != nil {
			log.Printf("WARNING: Failed to resolve template %s: %v", assignment.RouteTemplateID, err)
			continue
		}

		destinationCIDR, err := r.resolveDestinationCIDR(ctx, template)
		if err != nil {
			log.Printf("WARNING: Failed to resolve destination CIDR for template %s: %v", template.ID, err)
			continue
		}

		// Determine final interface name and gateway (with overrides)
		interfaceName := template.InterfaceName
		if assignment.OverrideInterface != "" {
			interfaceName = assignment.OverrideInterface
		}

		gateway := template.Gateway
		if assignment.OverrideGateway != "" {
			gateway = assignment.OverrideGateway
		}

		resolved = append(resolved, ResolvedRoute{
			AssignmentID:    assignment.ID,
			TemplateName:    template.TemplateName,
			DestinationCIDR: destinationCIDR,
			Gateway:         gateway,
			InterfaceName:   interfaceName,
			Metric:          template.Metric,
		})
	}

	return resolved, nil
}

// resolveDestinationCIDR resolves the destination CIDR from template
// If DestinationNetworkID is set, fetch network CIDR from database
// Otherwise use DestinationCIDR from template
func (r *RoutingIntegrationManager) resolveDestinationCIDR(ctx context.Context, template *RouteTemplate) (string, error) {
	// If template has direct CIDR, use it
	if template.DestinationCIDR != "" {
		return template.DestinationCIDR, nil
	}

	// Otherwise fetch from network
	if template.DestinationNetworkID == "" {
		return "", fmt.Errorf("template %s has neither destination_cidr nor destination_network_id", template.ID)
	}

	network, err := r.routingRepo.GetNetworkByCIDR(ctx, template.DestinationNetworkID)
	if err != nil {
		return "", fmt.Errorf("failed to resolve network %s: %w", template.DestinationNetworkID, err)
	}

	return network.NetworkCIDR, nil
}

// groupRoutesByInterface groups resolved routes by interface name
func (r *RoutingIntegrationManager) groupRoutesByInterface(routes []ResolvedRoute) map[string][]ResolvedRoute {
	grouped := make(map[string][]ResolvedRoute)

	for _, route := range routes {
		grouped[route.InterfaceName] = append(grouped[route.InterfaceName], route)
	}

	return grouped
}

// syncInterfaceRoutes syncs all routes for a specific interface
func (r *RoutingIntegrationManager) syncInterfaceRoutes(ctx context.Context, agentID, interfaceName string, routes []ResolvedRoute) error {
	// Get WireGuard interface
	wgInterface, err := r.routingRepo.GetInterfaceByNameAndAgent(ctx, interfaceName, agentID)
	if err != nil {
		return fmt.Errorf("failed to find interface %s: %w", interfaceName, err)
	}

	// Group routes by gateway (multiple routes can share same peer)
	routesByGateway := make(map[string][]string) // gateway -> []destinationCIDRs
	for _, route := range routes {
		routesByGateway[route.Gateway] = append(routesByGateway[route.Gateway], route.DestinationCIDR)
	}

	// For each gateway, find peer and update AllowedIPs
	for gateway, cidrs := range routesByGateway {
		peer, err := r.FindPeerForRoute(ctx, wgInterface, gateway)
		if err != nil {
			log.Printf("ERROR: Failed to find peer for gateway %s on interface %s: %v",
				gateway, interfaceName, err)
			continue
		}

		// Update peer AllowedIPs to include all route destination CIDRs
		err = r.syncPeerAllowedIPsWithRoutes(ctx, peer, cidrs)
		if err != nil {
			log.Printf("ERROR: Failed to sync peer %s AllowedIPs: %v", peer.ID, err)
			continue
		}
	}

	// Mark interface for config update
	return r.routingRepo.MarkInterfaceForConfigUpdate(ctx, wgInterface.ID)
}

// syncPeerAllowedIPsWithRoutes ensures peer AllowedIPs includes all route CIDRs
func (r *RoutingIntegrationManager) syncPeerAllowedIPsWithRoutes(ctx context.Context, peer *WireGuardPeer, routeCIDRs []string) error {
	// Add each route CIDR if not already present
	modified := false
	currentAllowedIPs := peer.AllowedIPs

	for _, cidr := range routeCIDRs {
		if !containsCIDR(currentAllowedIPs, cidr) {
			currentAllowedIPs = append(currentAllowedIPs, cidr)
			modified = true
		}
	}

	// Only update if modified
	if modified {
		err := r.routingRepo.UpdatePeerAllowedIPs(ctx, peer.ID, currentAllowedIPs)
		if err != nil {
			return fmt.Errorf("failed to update peer AllowedIPs: %w", err)
		}
		log.Printf("INFO: Synced peer %s AllowedIPs, added %d route CIDRs", peer.ID, len(routeCIDRs))
	}

	return nil
}

// addCIDRToPeerAllowedIPs adds a single CIDR to peer AllowedIPs if not already present
func (r *RoutingIntegrationManager) addCIDRToPeerAllowedIPs(ctx context.Context, peer *WireGuardPeer, cidr string) error {
	// Check if already present
	if containsCIDR(peer.AllowedIPs, cidr) {
		log.Printf("INFO: Peer %s already has CIDR %s in AllowedIPs, skipping", peer.ID, cidr)
		return nil
	}

	// Add CIDR
	updatedAllowedIPs := append([]string{}, peer.AllowedIPs...)
	updatedAllowedIPs = append(updatedAllowedIPs, cidr)

	// Update in database
	err := r.routingRepo.UpdatePeerAllowedIPs(ctx, peer.ID, updatedAllowedIPs)
	if err != nil {
		return fmt.Errorf("failed to update peer AllowedIPs: %w", err)
	}

	return nil
}

// removeCIDRFromPeerAllowedIPs removes a CIDR from peer AllowedIPs
func (r *RoutingIntegrationManager) removeCIDRFromPeerAllowedIPs(ctx context.Context, peer *WireGuardPeer, cidr string) error {
	// Check if present
	if !containsCIDR(peer.AllowedIPs, cidr) {
		log.Printf("INFO: Peer %s does not have CIDR %s in AllowedIPs, skipping removal", peer.ID, cidr)
		return nil
	}

	// Remove CIDR
	var updatedAllowedIPs []string
	for _, existingCIDR := range peer.AllowedIPs {
		if existingCIDR != cidr {
			updatedAllowedIPs = append(updatedAllowedIPs, existingCIDR)
		}
	}

	// Update in database
	err := r.routingRepo.UpdatePeerAllowedIPs(ctx, peer.ID, updatedAllowedIPs)
	if err != nil {
		return fmt.Errorf("failed to update peer AllowedIPs: %w", err)
	}

	return nil
}

// endpointMatchesGateway checks if peer endpoint IP matches gateway
// Endpoint format: "1.2.3.4:51820" or "[::1]:51820"
// Gateway format: "1.2.3.4" or "::1"
func (r *RoutingIntegrationManager) endpointMatchesGateway(endpoint, gateway string) bool {
	if endpoint == "" || gateway == "" {
		return false
	}

	// Parse endpoint to extract IP
	// Endpoint format: IP:PORT or [IPv6]:PORT
	var endpointIP string

	// Check for IPv6 format [::1]:port
	if strings.HasPrefix(endpoint, "[") {
		closeBracket := strings.Index(endpoint, "]")
		if closeBracket > 0 {
			endpointIP = endpoint[1:closeBracket]
		}
	} else {
		// IPv4 format: IP:port
		parts := strings.Split(endpoint, ":")
		if len(parts) > 0 {
			endpointIP = parts[0]
		}
	}

	// Compare IPs
	endpointIPParsed := net.ParseIP(endpointIP)
	gatewayIPParsed := net.ParseIP(gateway)

	if endpointIPParsed == nil || gatewayIPParsed == nil {
		return false
	}

	return endpointIPParsed.Equal(gatewayIPParsed)
}

// containsCIDR checks if a CIDR is present in a list
func containsCIDR(cidrs []string, cidr string) bool {
	for _, c := range cidrs {
		if c == cidr {
			return true
		}
	}
	return false
}

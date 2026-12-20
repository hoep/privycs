package main

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"sync"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// OverlaySubnetAllocator manages veth subnet allocation with collision avoidance
// Subnets are allocated from 10.100.0.0 - 10.255.255.0 range with configurable prefix
// Architecture: Prefix length is loaded dynamically from agent_configurations table
type OverlaySubnetAllocator struct {
	getDB func() *sql.DB
	mu    sync.Mutex
}

// NewOverlaySubnetAllocator creates a new subnet allocator
func NewOverlaySubnetAllocator(getDB func() *sql.DB) *OverlaySubnetAllocator {
	return &OverlaySubnetAllocator{
		getDB: getDB,
	}
}

// OverlayNetworkConfig holds the overlay network configuration for an agent
type OverlayNetworkConfig struct {
	BaseSubnet   string // e.g., "10.200.0.0/16"
	PrefixLength int    // e.g., 28
	FirstOctet   int    // Parsed from BaseSubnet, e.g., 10
	SecondOctet  int    // Parsed from BaseSubnet, e.g., 200
	// Third-octet range of the base: a /16 spans 0..255, a /20 sixteen values
	// from its own third octet, a /24 one. Zero ThirdCount = the whole /16.
	ThirdStart int
	ThirdCount int
}

// baseThirdOctetRange returns the third-octet range a base CIDR covers inside
// its first two octets. Bases wider than /16 are kept to their first /16 (the
// allocator works on FirstOctet.SecondOctet.x.y).
func baseThirdOctetRange(baseSubnet string) (start, count int) {
	_, n, err := net.ParseCIDR(baseSubnet)
	if err != nil || n.IP.To4() == nil {
		return 0, 256
	}
	ones, _ := n.Mask.Size()
	if ones <= 16 {
		return 0, 256
	}
	if ones > 24 {
		ones = 24
	}
	return int(n.IP.To4()[2]), 1 << (24 - ones)
}

// getOverlayConfigForAgent loads overlay network configuration from agent_configurations
// Falls back to defaults if not configured
func (a *OverlaySubnetAllocator) getOverlayConfigForAgent(ctx context.Context, db *sql.DB, agentID string) OverlayNetworkConfig {
	var baseSubnet string
	var prefixLength int

	err := repository.NewOverlaySubnetAllocatorSQL(db).
		GetOverlayConfigForAgentRow(ctx, agentID).Scan(&baseSubnet, &prefixLength)

	if err != nil {
		// /30 like the column default, the API's default and the page; this
		// fallback used /28, so an agent without a stored value got other
		// subnets than its Overlay page showed.
		logger.Debug("No overlay config for agent %s, using defaults (10.200.0.0/16, /30)", agentID)
		return OverlayNetworkConfig{
			BaseSubnet:   "10.200.0.0/16",
			PrefixLength: 30,
			FirstOctet:   10,
			SecondOctet:  200,
		}
	}

	// Validate prefix length range
	if prefixLength < 24 || prefixLength > 30 {
		logger.Warning("Invalid prefix length %d for agent %s, using default 30", prefixLength, agentID)
		prefixLength = 30
	}

	// Parse base subnet to extract first two octets
	var firstOctet, secondOctet int
	_, err = fmt.Sscanf(baseSubnet, "%d.%d.", &firstOctet, &secondOctet)
	if err != nil {
		logger.Warning("Failed to parse base subnet %s for agent %s, using 10.200", baseSubnet, agentID)
		firstOctet = 10
		secondOctet = 200
	}

	logger.Debug("Loaded overlay config for agent %s: base=%s, prefix=/%d", agentID, baseSubnet, prefixLength)

	thirdStart, thirdCount := baseThirdOctetRange(baseSubnet)
	return OverlayNetworkConfig{
		BaseSubnet:   baseSubnet,
		PrefixLength: prefixLength,
		FirstOctet:   firstOctet,
		SecondOctet:  secondOctet,
		ThirdStart:   thirdStart,
		ThirdCount:   thirdCount,
	}
}

// AllocateSubnetForAgent allocates a unique veth subnet for a peer on a specific agent
// Returns the subnet CIDR (e.g., "10.200.16.0/28") and the encoded index
// If the peer already has a subnet allocated, returns that one
// Uses the configured base subnet from agent_configurations (e.g., 10.200.0.0/16)
func (a *OverlaySubnetAllocator) AllocateSubnetForAgent(ctx context.Context, peerID int, agentID string) (string, int, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	db := a.getDB()

	// Load overlay config from agent configuration (base subnet + prefix length)
	config := a.getOverlayConfigForAgent(ctx, db, agentID)

	// Check if peer already has a subnet allocated
	var existingSubnet sql.NullString
	err := repository.NewOverlaySubnetAllocatorSQL(db).
		GetPeerOverlaySubnetRow(ctx, peerID).Scan(&existingSubnet)

	if err == nil && existingSubnet.Valid && existingSubnet.String != "" {
		// Parse existing subnet to get encoded index
		subnet := existingSubnet.String
		encodedIndex := parseSubnetToIndex(subnet)
		logger.Debug("Peer %d already has subnet %s allocated", peerID, subnet)
		return subnet, encodedIndex, nil
	}

	// Calculate initial subnet based on hash
	initialIndex := calculateHashIndex(peerID)
	subnet, encodedIndex := findFreeSubnetWithConfig(ctx, db, initialIndex, config)

	// Store the allocated subnet
	err = repository.NewOverlaySubnetAllocatorSQL(db).SetPeerOverlaySubnet(ctx, subnet, peerID)
	if err != nil {
		logger.Warning("Failed to store allocated subnet for peer %d: %v", peerID, err)
		// Continue anyway - allocation still works, just not persisted
	}

	logger.Info("Allocated subnet %s for peer %d (agent: %s, base: %s, prefix: /%d)",
		subnet, peerID, agentID, config.BaseSubnet, config.PrefixLength)

	return subnet, encodedIndex, nil
}

// calculateHashIndex uses Knuth's multiplicative hash to get initial subnet index
// Uses fixed modulo 9984 for backwards compatibility with existing allocations
func calculateHashIndex(peerID int) int {
	const primeMult uint64 = 2654435761
	hash := uint64(peerID) * primeMult
	hash ^= (hash >> 16)
	return int(hash % 9984) // 156 third octets * 64 fourth octet positions
}

// findFreeSubnetWithConfig finds a free subnet starting from the given index
// Uses the configured base subnet (e.g., 10.200.0.0/16) to allocate within that range
// prefixLength determines subnet size: /28=16 IPs, /29=8 IPs, /30=4 IPs
func findFreeSubnetWithConfig(ctx context.Context, db *sql.DB, startIndex int, config OverlayNetworkConfig) (string, int) {
	// Calculate subnets per octet based on prefix length
	// /28 = 16 IPs, so 256/16 = 16 subnets per fourth octet range
	// /30 = 4 IPs, so 256/4 = 64 subnets per fourth octet range
	subnetSize := 1 << (32 - config.PrefixLength) // Number of IPs per subnet
	subnetsPerOctet := 256 / subnetSize

	// Total available subnets within a /16: 256 third octets * subnetsPerOctet
	// For /28 with 16 subnets per octet: 256 * 16 = 4096 subnets
	thirdCount := config.ThirdCount
	if thirdCount <= 0 {
		thirdCount = 256
	}
	totalSubnets := thirdCount * subnetsPerOctet

	// Normalize startIndex to subnet count
	normalizedStart := startIndex % totalSubnets

	// Try up to totalSubnets times to find a free slot
	for attempt := 0; attempt < totalSubnets; attempt++ {
		index := (normalizedStart + attempt) % totalSubnets

		// Calculate third and fourth octets within the base subnet range
		// Base subnet: FirstOctet.SecondOctet.0.0/16
		// Allocated subnet: FirstOctet.SecondOctet.ThirdOctet.FourthOctet/PrefixLength
		thirdOctet := config.ThirdStart + index/subnetsPerOctet
		fourthOctet := (index % subnetsPerOctet) * subnetSize

		subnet := fmt.Sprintf("%d.%d.%d.%d/%d",
			config.FirstOctet, config.SecondOctet, thirdOctet, fourthOctet, config.PrefixLength)

		// Check if subnet is already in use
		var count int
		err := repository.NewOverlaySubnetAllocatorSQL(db).
			CountPeersOverlappingSubnetRow(ctx, subnet).Scan(&count)

		if err != nil {
			logger.Warning("Error checking subnet %s: %v", subnet, err)
			continue
		}

		if count == 0 {
			// Found a free subnet
			encodedIndex := thirdOctet*256 + fourthOctet
			return subnet, encodedIndex
		}

		logger.Debug("Subnet %s already in use, trying next...", subnet)
	}

	// Fallback: all subnets in use (shouldn't happen with 4096+ subnets for /28)
	// Return the initially calculated one and log error
	thirdOctet := config.ThirdStart + normalizedStart/subnetsPerOctet
	fourthOctet := (normalizedStart % subnetsPerOctet) * subnetSize
	subnet := fmt.Sprintf("%d.%d.%d.%d/%d",
		config.FirstOctet, config.SecondOctet, thirdOctet, fourthOctet, config.PrefixLength)
	encodedIndex := thirdOctet*256 + fourthOctet

	logger.Error("All subnets appear to be in use! Returning fallback subnet %s", subnet)
	return subnet, encodedIndex
}

// parseSubnetToIndex extracts the encoded index from a subnet CIDR
func parseSubnetToIndex(subnet string) int {
	var thirdOctet, fourthOctet, prefix int
	_, err := fmt.Sscanf(subnet, "10.%d.%d.0/%d", &thirdOctet, &fourthOctet, &prefix)
	if err != nil {
		return 0
	}
	return thirdOctet*256 + fourthOctet
}

// ReleaseSubnet releases a subnet allocation when a peer is deleted
func (a *OverlaySubnetAllocator) ReleaseSubnet(ctx context.Context, peerID int) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	err := repository.NewWireGuardSQL(a.getDB()).ClearPeerOverlayVethSubnet(ctx, peerID)

	if err != nil {
		return fmt.Errorf("failed to release subnet for peer %d: %w", peerID, err)
	}

	logger.Debug("Released subnet allocation for peer %d", peerID)
	return nil
}

// GetAllocatedSubnet returns the currently allocated subnet for a peer
func (a *OverlaySubnetAllocator) GetAllocatedSubnet(ctx context.Context, peerID int) (string, error) {
	var subnet sql.NullString
	err := repository.NewWireGuardSQL(a.getDB()).GetPeerOverlayVethSubnetRow(ctx, peerID).Scan(&subnet)

	if err != nil {
		return "", err
	}

	if !subnet.Valid {
		return "", nil
	}

	return subnet.String, nil
}

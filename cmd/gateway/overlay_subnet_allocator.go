package main

import (
	"context"
	"database/sql"
	"fmt"
	"sync"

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
}

// getOverlayConfigForAgent loads overlay network configuration from agent_configurations
// Falls back to defaults if not configured
func (a *OverlaySubnetAllocator) getOverlayConfigForAgent(ctx context.Context, db *sql.DB, agentID string) OverlayNetworkConfig {
	var baseSubnet string
	var prefixLength int

	err := db.QueryRowContext(ctx, `
		SELECT
			COALESCE(overlay_veth_base_subnet::text, '10.200.0.0/16'),
			COALESCE(overlay_veth_prefix_length, 28)
		FROM agent_configurations
		WHERE agent_id = $1
	`, agentID).Scan(&baseSubnet, &prefixLength)

	if err != nil {
		logger.Debug("No overlay config for agent %s, using defaults (10.200.0.0/16, /28)", agentID)
		return OverlayNetworkConfig{
			BaseSubnet:   "10.200.0.0/16",
			PrefixLength: 28,
			FirstOctet:   10,
			SecondOctet:  200,
		}
	}

	// Validate prefix length range
	if prefixLength < 24 || prefixLength > 30 {
		logger.Warning("Invalid prefix length %d for agent %s, using default 28", prefixLength, agentID)
		prefixLength = 28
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

	return OverlayNetworkConfig{
		BaseSubnet:   baseSubnet,
		PrefixLength: prefixLength,
		FirstOctet:   firstOctet,
		SecondOctet:  secondOctet,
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
	err := db.QueryRowContext(ctx, `
		SELECT overlay_veth_subnet::text
		FROM wireguard_peers
		WHERE id = $1 AND overlay_veth_subnet IS NOT NULL
	`, peerID).Scan(&existingSubnet)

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
	_, err = db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET overlay_veth_subnet = $1::cidr
		WHERE id = $2
	`, subnet, peerID)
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
	totalSubnets := 256 * subnetsPerOctet

	// Normalize startIndex to subnet count
	normalizedStart := startIndex % totalSubnets

	// Try up to totalSubnets times to find a free slot
	for attempt := 0; attempt < totalSubnets; attempt++ {
		index := (normalizedStart + attempt) % totalSubnets

		// Calculate third and fourth octets within the base subnet range
		// Base subnet: FirstOctet.SecondOctet.0.0/16
		// Allocated subnet: FirstOctet.SecondOctet.ThirdOctet.FourthOctet/PrefixLength
		thirdOctet := index / subnetsPerOctet
		fourthOctet := (index % subnetsPerOctet) * subnetSize

		subnet := fmt.Sprintf("%d.%d.%d.%d/%d",
			config.FirstOctet, config.SecondOctet, thirdOctet, fourthOctet, config.PrefixLength)

		// Check if subnet is already in use
		var count int
		err := db.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM wireguard_peers
			WHERE overlay_veth_subnet = $1::cidr
		`, subnet).Scan(&count)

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
	thirdOctet := normalizedStart / subnetsPerOctet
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

	_, err := a.getDB().ExecContext(ctx, `
		UPDATE wireguard_peers
		SET overlay_veth_subnet = NULL
		WHERE id = $1
	`, peerID)

	if err != nil {
		return fmt.Errorf("failed to release subnet for peer %d: %w", peerID, err)
	}

	logger.Debug("Released subnet allocation for peer %d", peerID)
	return nil
}

// GetAllocatedSubnet returns the currently allocated subnet for a peer
func (a *OverlaySubnetAllocator) GetAllocatedSubnet(ctx context.Context, peerID int) (string, error) {
	var subnet sql.NullString
	err := a.getDB().QueryRowContext(ctx, `
		SELECT overlay_veth_subnet::text
		FROM wireguard_peers
		WHERE id = $1
	`, peerID).Scan(&subnet)

	if err != nil {
		return "", err
	}

	if !subnet.Valid {
		return "", nil
	}

	return subnet.String, nil
}

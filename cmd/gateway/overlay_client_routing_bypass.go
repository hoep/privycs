package main

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"strings"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// BypassNetwork represents a network that bypasses VPN routing
type BypassNetwork struct {
	ID          int    `json:"id"`
	Network     string `json:"network"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"`
	Priority    int    `json:"priority"`
}

// GetBypassNetworks returns all bypass networks for an interface
func (m *OverlayClientRoutingManager) GetBypassNetworks(
	ctx context.Context,
	interfaceID int,
) ([]BypassNetwork, error) {
	db := m.getDB()

	rows, err := repository.NewOverlayRoutingSQL(db).BypassNetworksByInterfaceRows(ctx, interfaceID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var networks []BypassNetwork
	for rows.Next() {
		var n BypassNetwork
		var desc sql.NullString
		if err := rows.Scan(&n.ID, &n.Network, &desc, &n.Enabled, &n.Priority); err != nil {
			continue
		}
		n.Description = desc.String
		networks = append(networks, n)
	}

	return networks, nil
}

// AddBypassNetwork adds a new bypass network
func (m *OverlayClientRoutingManager) AddBypassNetwork(
	ctx context.Context,
	interfaceID int,
	network string,
	description string,
	priority int,
) (int, error) {
	// Validate CIDR
	_, _, err := net.ParseCIDR(network)
	if err != nil {
		return 0, fmt.Errorf("invalid CIDR: %w", err)
	}

	id, err := repository.NewOverlayRoutingSQL(m.getDB()).InsertBypassNetwork(ctx, interfaceID, network, description, priority)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate") {
			return 0, fmt.Errorf("network %s already exists for this interface", network)
		}
		return 0, err
	}

	return id, nil
}

// DeleteBypassNetwork removes a bypass network
func (m *OverlayClientRoutingManager) DeleteBypassNetwork(ctx context.Context, networkID int) error {
	return repository.NewOverlayRoutingSQL(m.getDB()).DeleteBypassNetwork(ctx, networkID)
}

// PeerBypassNetworkEntry represents a bypass or excluded network entry
type PeerBypassNetworkEntry struct {
	Network     string `json:"network"`
	NetworkName string `json:"network_name,omitempty"` // Name from networks table if available
	Enabled     bool   `json:"enabled"`
	NetworkType string `json:"network_type"` // "bypass" (server-side ip rule) or "excluded" (client-side net_gateway)
}

// GetPeerBypassNetworks returns bypass or excluded networks from peer_bypass_networks or ipsec_bypass_networks table
// Supports WireGuard peers (peer_id), OpenVPN clients (openvpn_client_id), and IPSec connections
// networkType: "bypass" (default), "excluded", or "" (both types)
func (m *OverlayClientRoutingManager) GetPeerBypassNetworks(
	ctx context.Context,
	clientID int,
	networkType ...string,
) ([]PeerBypassNetworkEntry, error) {
	db := m.getDB()

	// Determine network type filter
	ntFilter := "bypass" // default
	if len(networkType) > 0 && networkType[0] != "" {
		ntFilter = networkType[0]
	}

	// Detect client type
	clientType, exists := m.DetectClientType(ctx, clientID)
	if !exists {
		return nil, sql.ErrNoRows
	}

	// Build a map of CIDR -> network name from networks table
	networkNames := make(map[string]string)
	rows, err := repository.NewNetworksSQL(db).ListCIDRsAndNamesRows(ctx)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var cidr, name string
			if err := rows.Scan(&cidr, &name); err == nil {
				networkNames[cidr] = name
			}
		}
	}

	var networks []PeerBypassNetworkEntry

	// IPSec connections use ipsec_bypass_networks table (separate from peer_bypass_networks)
	if clientType == ClientTypeIPSec {
		// Bug was binding the variadic `networkType` slice to $2 instead of
		// the resolved `ntFilter` string - the placeholder compared against
		// a slice literal never matched a row, so the UI showed an empty
		// list even after the user added bypass networks. ADD still worked
		// (it used a separate local `nt` variable), so networks were saved
		// to ipsec_bypass_networks but invisible in the routing-policy edit
		// modal.
		ipsecRows, err := repository.NewIPSecSQL(db).BypassNetworksByConnectionAndTypeRows(ctx, clientID, ntFilter)
		if err == nil {
			defer ipsecRows.Close()
			for ipsecRows.Next() {
				var network string
				var enabled bool
				var ntype string
				if err := ipsecRows.Scan(&network, &enabled, &ntype); err != nil {
					continue
				}
				entry := PeerBypassNetworkEntry{
					Network:     network,
					Enabled:     enabled,
					NetworkType: ntype,
				}
				if name, ok := networkNames[network]; ok {
					entry.NetworkName = name
				}
				networks = append(networks, entry)
			}
		}
		return networks, nil
	}

	// Query based on client type (WireGuard or OpenVPN) with network_type filter
	var networkRows *sql.Rows
	if clientType == ClientTypeOpenVPN {
		networkRows, err = repository.NewOpenVPNSQL(db).ClientBypassNetworksByTypeRows(ctx, clientID, ntFilter)
	} else {
		networkRows, err = repository.NewWireGuardSQL(db).PeerBypassNetworksByTypeRows(ctx, clientID, ntFilter)
	}

	if err == nil {
		defer networkRows.Close()
		for networkRows.Next() {
			var network string
			var enabled bool
			var nt string

			if err := networkRows.Scan(&network, &enabled, &nt); err != nil {
				continue
			}

			entry := PeerBypassNetworkEntry{
				Network:     network,
				Enabled:     enabled,
				NetworkType: nt,
			}
			// Look up network name
			if name, ok := networkNames[network]; ok {
				entry.NetworkName = name
			}
			networks = append(networks, entry)
		}
	}

	// If no networks found in peer_bypass_networks table, fall back to server_networks field
	// (legacy implementation - only applies to WireGuard peers on non-overlay interfaces with bypass type)
	// NOTE: For overlay_clients, server_networks stores the CLIENT-SIDE AllowedIPs (split-tunnel CIDRs),
	// NOT bypass networks. Only use this fallback for routing/server interfaces where server_networks
	// truly represents bypass networks.
	if len(networks) == 0 && clientType == ClientTypeWireGuard && ntFilter == "bypass" {
		serverNetworks, interfaceRole, err := repository.NewWireGuardSQL(db).GetPeerServerNetworksAndRole(ctx, clientID)
		if err != nil && err != sql.ErrNoRows {
			return nil, err
		}

		// Skip fallback for overlay_clients — server_networks is client AllowedIPs, not bypass networks
		if interfaceRole.Valid && interfaceRole.String == "overlay_clients" {
			// No fallback
		} else if serverNetworks.Valid && serverNetworks.String != "" {
			// Parse comma-separated networks
			for _, network := range strings.Split(serverNetworks.String, ",") {
				network = strings.TrimSpace(network)
				if network != "" {
					entry := PeerBypassNetworkEntry{
						Network:     network,
						Enabled:     true,
						NetworkType: "bypass",
					}
					// Look up network name
					if name, ok := networkNames[network]; ok {
						entry.NetworkName = name
					}
					networks = append(networks, entry)
				}
			}
		}
	}

	return networks, nil
}

// AddPeerBypassNetwork adds a bypass or excluded network for a WireGuard peer or OpenVPN client
// networkType: "bypass" (default) or "excluded"
func (m *OverlayClientRoutingManager) AddPeerBypassNetwork(
	ctx context.Context,
	clientID int,
	network string,
	networkType ...string,
) error {
	// Validate CIDR
	_, _, err := net.ParseCIDR(network)
	if err != nil {
		return fmt.Errorf("invalid CIDR: %w", err)
	}

	// Determine network type
	nt := "bypass"
	if len(networkType) > 0 && networkType[0] != "" {
		nt = networkType[0]
	}
	if nt != "bypass" && nt != "excluded" {
		return fmt.Errorf("invalid network_type: %s (must be 'bypass' or 'excluded')", nt)
	}

	db := m.getDB()

	// Detect client type
	clientType, exists := m.DetectClientType(ctx, clientID)
	if !exists {
		return fmt.Errorf("client not found: %d", clientID)
	}

	// Insert into appropriate bypass networks table
	switch clientType {
	case ClientTypeIPSec:
		err = repository.NewIPSecSQL(db).InsertConnectionBypassNetwork(ctx, clientID, network, nt)
	case ClientTypeOpenVPN:
		err = repository.NewOpenVPNSQL(db).InsertClientBypassNetwork(ctx, clientID, network, nt)
	default:
		err = repository.NewWireGuardSQL(db).InsertPeerBypassNetwork(ctx, clientID, network, nt)
	}

	if err != nil {
		return fmt.Errorf("failed to add %s network: %w", nt, err)
	}

	return nil
}

// DeletePeerBypassNetwork removes a bypass or excluded network for a WireGuard peer or OpenVPN client
// networkType: "bypass" (default) or "excluded"
func (m *OverlayClientRoutingManager) DeletePeerBypassNetwork(
	ctx context.Context,
	clientID int,
	network string,
	networkType ...string,
) error {
	db := m.getDB()

	// Determine network type
	nt := "bypass"
	if len(networkType) > 0 && networkType[0] != "" {
		nt = networkType[0]
	}

	// Detect client type
	clientType, exists := m.DetectClientType(ctx, clientID)
	if !exists {
		return fmt.Errorf("client not found: %d", clientID)
	}

	// Delete from appropriate bypass networks table based on client type
	var result sql.Result
	var err error
	switch clientType {
	case ClientTypeIPSec:
		result, err = repository.NewIPSecSQL(db).DeleteConnectionBypassNetwork(ctx, clientID, network, nt)
	case ClientTypeOpenVPN:
		result, err = repository.NewOpenVPNSQL(db).DeleteClientBypassNetwork(ctx, clientID, network, nt)
	default:
		result, err = repository.NewWireGuardSQL(db).DeletePeerBypassNetwork(ctx, clientID, network, nt)
	}

	if err == nil {
		rowsAffected, _ := result.RowsAffected()
		if rowsAffected > 0 {
			return nil
		}
	}

	// For WireGuard peers only: fall back to server_networks field (legacy implementation, bypass only)
	if clientType == ClientTypeWireGuard && nt == "bypass" {
		wgRepo := repository.NewWireGuardSQL(db)
		serverNetworks, err := wgRepo.GetPeerServerNetworks(ctx, clientID)
		if err != nil {
			if err == sql.ErrNoRows {
				return nil
			}
			return err
		}

		if !serverNetworks.Valid || serverNetworks.String == "" {
			return nil
		}

		var remainingNetworks []string
		found := false
		for _, n := range strings.Split(serverNetworks.String, ",") {
			n = strings.TrimSpace(n)
			if n != "" {
				if n == network {
					found = true
				} else {
					remainingNetworks = append(remainingNetworks, n)
				}
			}
		}

		if !found {
			return nil
		}

		var newServerNetworks *string
		if len(remainingNetworks) > 0 {
			joined := strings.Join(remainingNetworks, ",")
			newServerNetworks = &joined
		}

		return wgRepo.SetPeerServerNetworks(ctx, clientID, newServerNetworks)
	}

	return nil
}

// GetAllBypassNetworksForPeer returns combined interface and peer bypass networks
func (m *OverlayClientRoutingManager) GetAllBypassNetworksForPeer(
	ctx context.Context,
	peerID int,
) ([]string, error) {
	db := m.getDB()

	// Get interface ID for this peer
	interfaceID, err := repository.NewWireGuardSQL(db).GetPeerInterfaceID(ctx, peerID)
	if err != nil {
		return nil, err
	}

	var networks []string

	// Get interface-level bypass networks
	interfaceNetworks, err := m.GetBypassNetworks(ctx, interfaceID)
	if err == nil {
		for _, n := range interfaceNetworks {
			if n.Enabled {
				networks = append(networks, n.Network)
			}
		}
	}

	// Get peer-level bypass networks from peer_bypass_networks table (new implementation)
	peerNetworks, err := m.GetPeerBypassNetworks(ctx, peerID)
	if err == nil {
		for _, n := range peerNetworks {
			if n.Enabled {
				networks = append(networks, n.Network)
			}
		}
	}

	return networks, nil
}

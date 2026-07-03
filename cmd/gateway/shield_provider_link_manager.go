package main

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// HELPER FUNCTIONS
// ============================================================================

func validateCreateShieldLinkRequest(req *CreateShieldLinkRequest) error {
	if req.ShieldInterfaceID == 0 {
		return fmt.Errorf("shield_interface_id is required")
	}
	if req.ShieldInterfaceType != "wireguard" && req.ShieldInterfaceType != "openvpn" {
		return fmt.Errorf("shield_interface_type must be 'wireguard' or 'openvpn'")
	}
	if req.ProviderType != "wireguard" && req.ProviderType != "openvpn" {
		return fmt.Errorf("provider_type must be 'wireguard' or 'openvpn'")
	}
	if req.ProviderID == 0 {
		return fmt.Errorf("provider_id is required")
	}
	return nil
}

// ShieldInterfaceInfo holds shield interface details
type ShieldInterfaceInfo struct {
	InterfaceID   int
	InterfaceType string
	InterfaceName string
	AgentID       string
	ClientSubnet  string
}

// ProviderInfo holds provider details
type ProviderInfo struct {
	ProviderType string
	ProviderID   int
	InterfaceID  int // WireGuard interface ID (for constraint compliance)
	ProviderName string
	Namespace    string
	VethHost     string
	VethNs       string
	VethHostIP   string
	VethNsIP     string
	TunnelDevice string
	AgentID      string
	IsActive     bool
}

func (m *ShieldProviderLinkManager) getShieldInterfaceInfo(ctx context.Context, interfaceID int, interfaceType string) (*ShieldInterfaceInfo, error) {
	db := m.getDB()

	info := &ShieldInterfaceInfo{
		InterfaceType: interfaceType,
	}

	shieldRepo := repository.NewShieldProviderLinkSQL(db)
	var err error
	if interfaceType == "wireguard" {
		err = shieldRepo.GetShieldInterfaceInfoWGRow(ctx, interfaceID).Scan(
			&info.InterfaceID, &info.InterfaceName, &info.AgentID, &info.ClientSubnet,
		)
	} else {
		// Try openvpn_overlay_clients first (new table)
		err = shieldRepo.GetShieldInterfaceInfoOVPNRow(ctx, interfaceID).Scan(
			&info.InterfaceID, &info.InterfaceName, &info.AgentID, &info.ClientSubnet,
		)
		if err != nil {
			// Fallback to openvpn_interfaces with overlay_clients role (legacy)
			err = shieldRepo.GetShieldInterfaceInfoOVPNLegacyRow(ctx, interfaceID).Scan(
				&info.InterfaceID, &info.InterfaceName, &info.AgentID, &info.ClientSubnet,
			)
		}
	}

	if err != nil {
		return nil, fmt.Errorf("shield interface not found: %w", err)
	}

	// Normalize subnet (e.g., "10.100.113.1/24" -> "10.100.113.0/24")
	if strings.Contains(info.ClientSubnet, "/") {
		info.ClientSubnet = normalizeSubnet(info.ClientSubnet)
	}

	return info, nil
}

func (m *ShieldProviderLinkManager) getProviderInfo(ctx context.Context, providerType string, providerID int) (*ProviderInfo, error) {
	db := m.getDB()

	info := &ProviderInfo{}

	shieldRepo := repository.NewShieldProviderLinkSQL(db)
	if providerType == "wireguard" {
		// For WireGuard providers, also fetch interface_id from wireguard_peers
		err := shieldRepo.GetProviderInfoWGRow(ctx, providerType, providerID).Scan(
			&info.ProviderType, &info.ProviderID, &info.ProviderName, &info.Namespace,
			&info.VethHost, &info.VethNs, &info.VethHostIP, &info.VethNsIP,
			&info.TunnelDevice, &info.AgentID, &info.IsActive, &info.InterfaceID,
		)
		if err != nil {
			return nil, fmt.Errorf("provider not found: %w", err)
		}
	} else {
		// For OpenVPN providers, no interface_id needed
		err := shieldRepo.GetProviderInfoNonWGRow(ctx, providerType, providerID).Scan(
			&info.ProviderType, &info.ProviderID, &info.ProviderName, &info.Namespace,
			&info.VethHost, &info.VethNs, &info.VethHostIP, &info.VethNsIP,
			&info.TunnelDevice, &info.AgentID, &info.IsActive,
		)
		if err != nil {
			return nil, fmt.Errorf("provider not found: %w", err)
		}
	}

	return info, nil
}

func (m *ShieldProviderLinkManager) createLink(ctx context.Context, shield *ShieldInterfaceInfo, provider *ProviderInfo) (*ShieldLinkResponse, error) {
	db := m.getDB()

	// Get next routing table number
	routingTableBase, err := repository.NewShieldProviderLinkSQL(db).NextRoutingTableNumber(ctx)
	if err != nil {
		routingTableBase = 6000
	}

	// Insert link
	var linkID int
	var wgPeerID, wgInterfaceID, ovpnExitID sql.NullInt64

	if provider.ProviderType == "wireguard" {
		wgPeerID = sql.NullInt64{Int64: int64(provider.ProviderID), Valid: true}
		wgInterfaceID = sql.NullInt64{Int64: int64(provider.InterfaceID), Valid: provider.InterfaceID > 0}
	} else {
		ovpnExitID = sql.NullInt64{Int64: int64(provider.ProviderID), Valid: true}
	}

	err = repository.NewShieldProviderLinkSQL(db).InsertLinkRow(ctx,
		shield.InterfaceID, shield.InterfaceType, shield.InterfaceName,
		shield.AgentID, shield.ClientSubnet,
		provider.ProviderType, provider.AgentID,
		wgPeerID, wgInterfaceID, ovpnExitID,
		provider.Namespace, provider.VethHost, provider.VethNs,
		provider.VethHostIP, provider.VethNsIP, provider.TunnelDevice,
		routingTableBase,
	).Scan(&linkID)
	if err != nil {
		return nil, fmt.Errorf("failed to insert link: %w", err)
	}

	logger.Info("Created shield-provider link %d: %s shield (%s) -> %s provider (%s)",
		linkID, shield.InterfaceType, shield.InterfaceName, provider.ProviderType, provider.Namespace)

	return &ShieldLinkResponse{
		ID:                   linkID,
		ShieldInterfaceID:    shield.InterfaceID,
		ShieldInterfaceType:  shield.InterfaceType,
		ShieldInterfaceName:  shield.InterfaceName,
		ShieldClientSubnet:   shield.ClientSubnet,
		ShieldAgentID:        shield.AgentID,
		ProviderType:         provider.ProviderType,
		ProviderID:           provider.ProviderID,
		ProviderName:         provider.ProviderName,
		ProviderNamespace:    provider.Namespace,
		ProviderTunnelDevice: provider.TunnelDevice,
		ProviderAgentID:      provider.AgentID,
		LinkStatus:           "pending",
		CreatedAt:            time.Now(),
	}, nil
}

// LinkDetails holds full link details from database
type LinkDetails struct {
	ID                   int
	ShieldInterfaceID    int
	ShieldInterfaceType  string
	ShieldInterfaceName  string
	ShieldAgentID        string
	ShieldClientSubnet   string
	ProviderType         string
	ProviderAgentID      string
	ProviderNamespace    string
	ProviderVethHost     string
	ProviderVethNs       string
	ProviderVethHostIP   string
	ProviderVethNsIP     string
	ProviderTunnelDevice string
	RoutingTableBase     int
	RoutingPriority      int
	LinkStatus           string
}

func (m *ShieldProviderLinkManager) getLinkByID(ctx context.Context, linkID int) (*LinkDetails, error) {
	db := m.getDB()

	link := &LinkDetails{}
	err := repository.NewShieldProviderLinkSQL(db).GetLinkByIDRow(ctx, linkID).Scan(
		&link.ID, &link.ShieldInterfaceID, &link.ShieldInterfaceType, &link.ShieldInterfaceName,
		&link.ShieldAgentID, &link.ShieldClientSubnet,
		&link.ProviderType, &link.ProviderAgentID, &link.ProviderNamespace,
		&link.ProviderVethHost, &link.ProviderVethNs, &link.ProviderVethHostIP, &link.ProviderVethNsIP,
		&link.ProviderTunnelDevice, &link.RoutingTableBase, &link.RoutingPriority, &link.LinkStatus,
	)
	if err != nil {
		return nil, fmt.Errorf("link not found: %w", err)
	}

	return link, nil
}

func (m *ShieldProviderLinkManager) updateLinkStatus(ctx context.Context, linkID int, status, lastError string) error {
	return repository.NewShieldProviderLinkSQL(m.getDB()).UpdateLinkStatusAndError(ctx, status, lastError, linkID)
}

// getBypassNetworks retrieves all push_routes from clients on the shield interface
// These are "networks behind server" that should be routed locally, not via VPN exit
// For OpenVPN interfaces, it queries openvpn_clients.push_routes
// For WireGuard interfaces, it queries wireguard_peers.server_networks
func (m *ShieldProviderLinkManager) getBypassNetworks(ctx context.Context, interfaceID int, interfaceType string) []string {
	db := m.getDB()
	networkSet := make(map[string]bool)

	shieldRepo := repository.NewShieldProviderLinkSQL(db)
	if interfaceType == "openvpn" {
		// Query OpenVPN clients for push_routes
		rows, err := shieldRepo.ListOpenVPNClientPushRoutesRows(ctx, interfaceID)
		if err != nil {
			logger.Warning("Failed to query OpenVPN client push_routes: %v", err)
			return nil
		}
		defer rows.Close()

		for rows.Next() {
			var pushRoutes []string
			if err := rows.Scan((*pqStringArray)(&pushRoutes)); err != nil {
				continue
			}
			for _, route := range pushRoutes {
				route = strings.TrimSpace(route)
				// Skip empty and IPv6 routes (table 50 may not have IPv6)
				if route != "" && !strings.Contains(route, ":") {
					networkSet[route] = true
				}
			}
		}
	} else if interfaceType == "wireguard" {
		// Query WireGuard peers for server_networks
		rows, err := shieldRepo.ListWireGuardPeerServerNetworksRows(ctx, interfaceID)
		if err != nil {
			logger.Warning("Failed to query WireGuard peer server_networks: %v", err)
			return nil
		}
		defer rows.Close()

		for rows.Next() {
			var serverNetworks []string
			if err := rows.Scan((*pqStringArray)(&serverNetworks)); err != nil {
				continue
			}
			for _, network := range serverNetworks {
				network = strings.TrimSpace(network)
				if network != "" && !strings.Contains(network, ":") {
					networkSet[network] = true
				}
			}
		}
	}

	// Convert set to slice
	networks := make([]string, 0, len(networkSet))
	for network := range networkSet {
		networks = append(networks, network)
	}

	return networks
}

// pqStringArray is a helper type for scanning PostgreSQL TEXT[] arrays
type pqStringArray []string

func (a *pqStringArray) Scan(src interface{}) error {
	if src == nil {
		*a = nil
		return nil
	}

	switch v := src.(type) {
	case []byte:
		// Parse PostgreSQL array format: {val1,val2,...}
		s := string(v)
		if s == "{}" || s == "" {
			*a = nil
			return nil
		}
		s = strings.TrimPrefix(s, "{")
		s = strings.TrimSuffix(s, "}")
		if s == "" {
			*a = nil
			return nil
		}
		*a = strings.Split(s, ",")
		return nil
	default:
		return fmt.Errorf("cannot scan %T into pqStringArray", src)
	}
}

// normalizeSubnet converts an IP/mask to network/mask (e.g., "10.100.113.1/24" -> "10.100.113.0/24")
func normalizeSubnet(addr string) string {
	parts := strings.Split(addr, "/")
	if len(parts) != 2 {
		return addr
	}

	ip := parts[0]
	mask := parts[1]

	// Parse mask
	maskBits, err := strconv.Atoi(mask)
	if err != nil {
		return addr
	}

	// Parse IP and apply mask
	ipParts := strings.Split(ip, ".")
	if len(ipParts) != 4 {
		return addr
	}

	// For /24, set last octet to 0
	if maskBits >= 24 {
		return fmt.Sprintf("%s.%s.%s.0/%s", ipParts[0], ipParts[1], ipParts[2], mask)
	}

	return addr
}

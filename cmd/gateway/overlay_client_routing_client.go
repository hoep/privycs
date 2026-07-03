package main

import (
	"context"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// UpdateClientGeoInfo updates the client's geographic information based on their IP
func (m *OverlayClientRoutingManager) UpdateClientGeoInfo(ctx context.Context, peerID int, clientIP string) error {
	geoInfo := m.geoIP.Lookup(clientIP)
	if geoInfo == nil {
		return nil // No geo info available
	}

	return repository.NewWireGuardSQL(m.getDB()).SetPeerGeoInfo(
		ctx, peerID, clientIP, geoInfo.CountryCode, geoInfo.City, geoInfo.Latitude, geoInfo.Longitude,
	)
}

// UpdateClientRTT updates the client's measured round-trip time
func (m *OverlayClientRoutingManager) UpdateClientRTT(ctx context.Context, peerID int, rttMs float64) error {
	return repository.NewWireGuardSQL(m.getDB()).SetPeerRTT(ctx, peerID, rttMs)
}

// ClientType represents the type of overlay client
type ClientType string

const (
	ClientTypeWireGuard ClientType = "wireguard"
	ClientTypeOpenVPN   ClientType = "openvpn"
	ClientTypeIPSec     ClientType = "ipsec"
)

// DetectClientType determines if an ID belongs to a WireGuard peer, OpenVPN client, or IPSec connection
// Returns the client type and whether the client exists
func (m *OverlayClientRoutingManager) DetectClientType(ctx context.Context, id int) (ClientType, bool) {
	db := m.getDB()

	// First check if it's an OpenVPN client (overlay shield clients have interface_role = 'overlay_clients')
	ovRepo := repository.NewOpenVPNSQL(db)
	if count, err := ovRepo.CountOverlayClientsByID(ctx, id); err == nil && count > 0 {
		return ClientTypeOpenVPN, true
	}

	// Check if it's a WireGuard peer (overlay shield clients have interface_role = 'overlay_clients')
	if count, err := repository.NewWireGuardSQL(db).CountOverlayClientPeersByID(ctx, id); err == nil && count > 0 {
		return ClientTypeWireGuard, true
	}

	// Check if it's an IPSec connection (overlay shield clients have interface_role = 'overlay_clients')
	if count, err := repository.NewIPSecSQL(db).CountOverlayConnectionsByID(ctx, id); err == nil && count > 0 {
		return ClientTypeIPSec, true
	}

	// Fallback: check any OpenVPN client (for excluded networks on non-overlay clients)
	if count, err := ovRepo.CountClientsByID(ctx, id); err == nil && count > 0 {
		return ClientTypeOpenVPN, true
	}

	// Fallback: check any WireGuard peer (for backwards compatibility)
	exists, perr := repository.NewWireGuardSQL(db).PeerExists(ctx, id)
	if perr == nil && exists {
		return ClientTypeWireGuard, true
	}

	return "", false
}

package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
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

// Errors of ResolveClientType. respondClientTypeError maps them to a status.
var (
	errClientTypeInvalid   = errors.New("client_protocol must be wireguard, openvpn or ipsec")
	errClientNotFound      = errors.New("client not found")
	errClientTypeAmbiguous = errors.New("this client id exists for more than one protocol; client_protocol is required")
)

// ResolveClientType says which protocol table a client id belongs to.
//
// WireGuard peers, OpenVPN clients and IPSec connections are numbered
// independently, so the id alone does not identify a client: an IPSec
// connection and an OpenVPN client on another site can both be number 92. The
// type used to be guessed from the id, OpenVPN before IPSec, and the exit
// routing dialog of such an IPSec connection showed and changed the OpenVPN
// client. The caller therefore declares the protocol. Without a declaration the
// id is accepted only when it exists for exactly one protocol.
//
// A failed lookup is returned as an error, never as "not found".
func (m *OverlayClientRoutingManager) ResolveClientType(ctx context.Context, id int, declared string) (ClientType, error) {
	db := m.getDB()
	lookups := []struct {
		clientType ClientType
		exists     func(context.Context, int) (bool, error)
	}{
		{ClientTypeWireGuard, repository.NewWireGuardSQL(db).PeerExists},
		{ClientTypeOpenVPN, repository.NewOpenVPNSQL(db).ClientExists},
		{ClientTypeIPSec, repository.NewIPSecSQL(db).ConnectionExists},
	}

	known := declared == ""
	var found []ClientType
	for _, l := range lookups {
		if declared != "" && declared != string(l.clientType) {
			continue
		}
		known = true
		exists, err := l.exists(ctx, id)
		if err != nil {
			return "", fmt.Errorf("look up %s client %d: %w", l.clientType, id, err)
		}
		if exists {
			found = append(found, l.clientType)
		}
	}
	switch {
	case !known:
		return "", errClientTypeInvalid
	case len(found) == 0:
		return "", errClientNotFound
	case len(found) > 1:
		return "", errClientTypeAmbiguous
	}
	return found[0], nil
}

// requestClientType resolves the client of a /overlay/routing/peer/{peerId}
// request from its client_protocol query parameter.
func (m *OverlayClientRoutingManager) requestClientType(r *http.Request, id int) (ClientType, error) {
	return m.ResolveClientType(r.Context(), id, r.URL.Query().Get("client_protocol"))
}

// respondClientTypeError answers a request whose client could not be resolved.
func respondClientTypeError(w http.ResponseWriter, id int, err error) {
	switch {
	case errors.Is(err, errClientTypeInvalid):
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
	case errors.Is(err, errClientNotFound):
		respondWithError(w, http.StatusNotFound, "Client not found", nil)
	case errors.Is(err, errClientTypeAmbiguous):
		respondWithError(w, http.StatusConflict, err.Error(), nil)
	default:
		logger.Error("Failed to resolve client %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to look up the client", nil)
	}
}

// clientInterfaceID returns the interface a client belongs to, 0 when unknown.
func clientInterfaceID(ctx context.Context, db *sql.DB, clientType ClientType, id int) int {
	switch clientType {
	case ClientTypeOpenVPN:
		return resolveOVPNClientInterface(ctx, db, id)
	case ClientTypeIPSec:
		return resolveIPSecConnInterface(ctx, db, id)
	default:
		return resolveWGPeerInterface(ctx, db, id)
	}
}

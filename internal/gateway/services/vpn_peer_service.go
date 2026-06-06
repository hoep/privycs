package services

import (
	"context"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// VPNPeerStore is the subset of *repository.VPNPeersRepository that
// VPNPeerService needs (consumer-defined interface -> unit-testable with a fake).
type VPNPeerStore interface {
	CreateVPNPeer(ctx context.Context, req *repository.CreateVPNPeerRequest) (*repository.VPNPeer, error)
}

// VPNPeerService orchestrates VPN-peer write operations. Currently it owns the
// create-peer required-field validation that previously sat inline in the
// handler; the request is built (and the authenticated user attributed) by the
// handler since that is HTTP-context-coupled.
type VPNPeerService struct {
	store VPNPeerStore
}

// NewVPNPeerService constructs the service from a store
// (*repository.VPNPeersRepository satisfies VPNPeerStore).
func NewVPNPeerService(store VPNPeerStore) *VPNPeerService {
	return &VPNPeerService{store: store}
}

// CreateVPNPeer validates the required fields (peer_name, interface_id, vpn_ip)
// then persists the peer. A missing required field yields a *ValidationError.
func (s *VPNPeerService) CreateVPNPeer(ctx context.Context, req *repository.CreateVPNPeerRequest) (*repository.VPNPeer, error) {
	if req.PeerName == "" {
		return nil, &ValidationError{Msg: "peer_name is required"}
	}
	if req.InterfaceID == 0 {
		return nil, &ValidationError{Msg: "interface_id is required"}
	}
	if req.VPNIP == "" {
		return nil, &ValidationError{Msg: "vpn_ip is required"}
	}

	return s.store.CreateVPNPeer(ctx, req)
}

package services

import (
	"context"
	"errors"
	"testing"

	"github.com/hoep/privycs/internal/gateway/repository"
)

type fakeVPNPeerStore struct {
	called    bool
	createErr error
	peer      *repository.VPNPeer
}

func (f *fakeVPNPeerStore) CreateVPNPeer(_ context.Context, _ *repository.CreateVPNPeerRequest) (*repository.VPNPeer, error) {
	f.called = true
	return f.peer, f.createErr
}

func validPeerReq() *repository.CreateVPNPeerRequest {
	return &repository.CreateVPNPeerRequest{
		PeerName:    "laptop",
		InterfaceID: 2,
		VPNIP:       "10.8.0.5",
	}
}

func TestVPNPeerService_CreateVPNPeer_Validation(t *testing.T) {
	store := &fakeVPNPeerStore{}
	svc := NewVPNPeerService(store)

	cases := map[string]struct {
		mutate  func(*repository.CreateVPNPeerRequest)
		wantMsg string
	}{
		"no peer_name":    {func(r *repository.CreateVPNPeerRequest) { r.PeerName = "" }, "peer_name is required"},
		"no interface_id": {func(r *repository.CreateVPNPeerRequest) { r.InterfaceID = 0 }, "interface_id is required"},
		"no vpn_ip":       {func(r *repository.CreateVPNPeerRequest) { r.VPNIP = "" }, "vpn_ip is required"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			req := validPeerReq()
			c.mutate(req)

			_, err := svc.CreateVPNPeer(context.Background(), req)
			var ve *ValidationError
			if !errors.As(err, &ve) {
				t.Fatalf("expected *ValidationError, got %v", err)
			}
			if ve.Msg != c.wantMsg {
				t.Errorf("Msg = %q, want %q", ve.Msg, c.wantMsg)
			}
			if store.called {
				t.Error("store must not be called on invalid input")
			}
		})
	}
}

func TestVPNPeerService_CreateVPNPeer_Happy(t *testing.T) {
	store := &fakeVPNPeerStore{peer: &repository.VPNPeer{}}
	svc := NewVPNPeerService(store)

	peer, err := svc.CreateVPNPeer(context.Background(), validPeerReq())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !store.called {
		t.Error("store.CreateVPNPeer was not called")
	}
	if peer != store.peer {
		t.Error("returned peer should be the stored one")
	}
}

func TestVPNPeerService_CreateVPNPeer_StoreError(t *testing.T) {
	store := &fakeVPNPeerStore{createErr: errors.New("db down")}
	svc := NewVPNPeerService(store)

	_, err := svc.CreateVPNPeer(context.Background(), validPeerReq())
	if err == nil || err.Error() != "db down" {
		t.Fatalf("expected store error to propagate, got %v", err)
	}
	var ve *ValidationError
	if errors.As(err, &ve) {
		t.Error("a store error must not be a ValidationError")
	}
}

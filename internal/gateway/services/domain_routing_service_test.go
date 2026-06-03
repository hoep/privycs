package services

import (
	"context"
	"errors"
	"testing"

	"github.com/hoep/privycs/internal/gateway/repository"
)

type fakeDomainRoutingStore struct {
	created   *repository.DomainRoutingGroup
	createErr error
}

func (f *fakeDomainRoutingStore) CreateGroup(_ context.Context, g *repository.DomainRoutingGroup) error {
	f.created = g
	return f.createErr
}

func boolPtr(b bool) *bool { return &b }

func validGroupInput() CreateGroupInput {
	return CreateGroupInput{
		AgentID:      "agent-1",
		GroupName:    "streaming",
		ExitProtocol: "wireguard",
		ExitID:       5,
	}
}

func TestDomainRoutingService_CreateGroup_Validation(t *testing.T) {
	svc := NewDomainRoutingService(&fakeDomainRoutingStore{})

	cases := map[string]struct {
		mutate  func(*CreateGroupInput)
		wantMsg string
	}{
		"no group_name":       {func(in *CreateGroupInput) { in.GroupName = "" }, "group_name is required"},
		"no exit_protocol":    {func(in *CreateGroupInput) { in.ExitProtocol = "" }, "exit_protocol is required"},
		"bad exit_protocol":   {func(in *CreateGroupInput) { in.ExitProtocol = "carrier-pigeon" }, "exit_protocol must be wireguard, openvpn, ipsec, or default"},
		"vpn without exit_id": {func(in *CreateGroupInput) { in.ExitID = 0 }, "exit_id is required for VPN protocols"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			in := validGroupInput()
			c.mutate(&in)

			_, err := svc.CreateGroup(context.Background(), in)
			var ve *ValidationError
			if !errors.As(err, &ve) {
				t.Fatalf("expected *ValidationError, got %v", err)
			}
			if ve.Msg != c.wantMsg {
				t.Errorf("Msg = %q, want %q", ve.Msg, c.wantMsg)
			}
		})
	}
}

func TestDomainRoutingService_CreateGroup_DefaultProtocolAllowsZeroExitID(t *testing.T) {
	store := &fakeDomainRoutingStore{}
	svc := NewDomainRoutingService(store)

	in := validGroupInput()
	in.ExitProtocol = "default"
	in.ExitID = 0

	if _, err := svc.CreateGroup(context.Background(), in); err != nil {
		t.Fatalf("default protocol with exit_id 0 should be valid, got %v", err)
	}
}

func TestDomainRoutingService_CreateGroup_DefaultsAndNormalization(t *testing.T) {
	store := &fakeDomainRoutingStore{}
	svc := NewDomainRoutingService(store)

	in := validGroupInput()
	in.ExitProtocol = "WireGuard" // mixed case -> normalized

	group, err := svc.CreateGroup(context.Background(), in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if store.created.ExitProtocol != "wireguard" {
		t.Errorf("ExitProtocol = %q, want lower-cased wireguard", store.created.ExitProtocol)
	}
	if !store.created.Enabled || !store.created.DnsInterceptEnabled || !store.created.AutoResolveEnabled {
		t.Errorf("enabled/dns_intercept/auto_resolve should default true: %+v", store.created)
	}
	if store.created.ConntrackDiscoveryEnabled {
		t.Error("conntrack_discovery should default false")
	}
	if group != store.created {
		t.Error("returned group should be the persisted one")
	}
}

func TestDomainRoutingService_CreateGroup_ExplicitBoolsRespected(t *testing.T) {
	store := &fakeDomainRoutingStore{}
	svc := NewDomainRoutingService(store)

	in := validGroupInput()
	in.Enabled = boolPtr(false)
	in.DnsInterceptEnabled = boolPtr(false)
	in.AutoResolveEnabled = boolPtr(false)
	in.ConntrackDiscoveryEnabled = boolPtr(true)

	if _, err := svc.CreateGroup(context.Background(), in); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if store.created.Enabled || store.created.DnsInterceptEnabled || store.created.AutoResolveEnabled {
		t.Errorf("explicit false bools were overridden: %+v", store.created)
	}
	if !store.created.ConntrackDiscoveryEnabled {
		t.Error("explicit conntrack true was dropped")
	}
}

func TestDomainRoutingService_CreateGroup_DuplicateConflict(t *testing.T) {
	store := &fakeDomainRoutingStore{createErr: errors.New("pq: duplicate key value violates unique constraint")}
	svc := NewDomainRoutingService(store)

	_, err := svc.CreateGroup(context.Background(), validGroupInput())
	var ce *ConflictError
	if !errors.As(err, &ce) {
		t.Fatalf("expected *ConflictError, got %v", err)
	}
	if ce.Msg != "Group 'streaming' already exists for this agent" {
		t.Errorf("unexpected conflict message: %q", ce.Msg)
	}
}

func TestDomainRoutingService_CreateGroup_StoreError(t *testing.T) {
	store := &fakeDomainRoutingStore{createErr: errors.New("connection refused")}
	svc := NewDomainRoutingService(store)

	_, err := svc.CreateGroup(context.Background(), validGroupInput())
	if err == nil || err.Error() != "connection refused" {
		t.Fatalf("expected raw store error, got %v", err)
	}
	var ve *ValidationError
	var ce *ConflictError
	if errors.As(err, &ve) || errors.As(err, &ce) {
		t.Error("a generic store error must not be Validation/Conflict")
	}
}

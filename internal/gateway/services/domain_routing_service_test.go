package services

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/hoep/privycs/internal/gateway/repository"
)

type fakeDomainRoutingStore struct {
	created   *repository.DomainRoutingGroup
	createErr error

	updateArgs *updatedGroup
	updateErr  error
}

type updatedGroup struct {
	id                                            int
	groupName, description, exitProtocol          string
	exitID                                        int
	enabled, dnsIntercept, autoResolve, conntrack bool
}

func (f *fakeDomainRoutingStore) CreateGroup(_ context.Context, g *repository.DomainRoutingGroup) error {
	f.created = g
	return f.createErr
}

func (f *fakeDomainRoutingStore) UpdateGroup(_ context.Context, id int, groupName, description, exitProtocol string, exitID int, enabled, dnsIntercept, autoResolve, conntrack bool) error {
	f.updateArgs = &updatedGroup{id, groupName, description, exitProtocol, exitID, enabled, dnsIntercept, autoResolve, conntrack}
	return f.updateErr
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

func TestDomainRoutingService_MergeAndUpdateGroup_KeepsExistingForUnset(t *testing.T) {
	store := &fakeDomainRoutingStore{}
	svc := NewDomainRoutingService(store)
	existing := &repository.DomainRoutingGroup{
		AgentID: "a", GroupName: "old", Description: "olddesc", ExitProtocol: "wireguard", ExitID: 3,
		Enabled: true, DnsInterceptEnabled: true, AutoResolveEnabled: true, ConntrackDiscoveryEnabled: false,
	}

	// Only the group name is provided; everything else must keep existing values.
	if err := svc.MergeAndUpdateGroup(context.Background(), 11, existing, UpdateGroupInput{GroupName: "new"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	ua := store.updateArgs
	if ua == nil {
		t.Fatal("UpdateGroup was not called")
	}
	if ua.id != 11 || ua.groupName != "new" {
		t.Errorf("id/name = (%d, %q), want (11, new)", ua.id, ua.groupName)
	}
	if ua.exitProtocol != "wireguard" || ua.exitID != 3 {
		t.Errorf("unset exit fields not kept from existing: %+v", ua)
	}
	if !ua.enabled || !ua.dnsIntercept || !ua.autoResolve || ua.conntrack {
		t.Errorf("unset bool fields not kept from existing: %+v", ua)
	}
}

func TestDomainRoutingService_MergeAndUpdateGroup_ExplicitOverrides(t *testing.T) {
	store := &fakeDomainRoutingStore{}
	svc := NewDomainRoutingService(store)
	existing := &repository.DomainRoutingGroup{GroupName: "old", ExitProtocol: "wireguard", ExitID: 3, Enabled: true}

	err := svc.MergeAndUpdateGroup(context.Background(), 1, existing, UpdateGroupInput{
		ExitProtocol: "openvpn",
		ExitID:       9,
		Enabled:      boolPtr(false),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	ua := store.updateArgs
	if ua.exitProtocol != "openvpn" || ua.exitID != 9 || ua.enabled {
		t.Errorf("explicit overrides not applied: %+v", ua)
	}
}

func TestDomainRoutingService_MergeAndUpdateGroup_NotFound(t *testing.T) {
	store := &fakeDomainRoutingStore{updateErr: errors.New("not found")}
	svc := NewDomainRoutingService(store)

	err := svc.MergeAndUpdateGroup(context.Background(), 1, &repository.DomainRoutingGroup{}, UpdateGroupInput{})
	var nfe *NotFoundError
	if !errors.As(err, &nfe) {
		t.Fatalf("expected *NotFoundError, got %v", err)
	}
}

func TestNormalizeRulePattern(t *testing.T) {
	good := map[string][2]string{
		"  Example.COM  ":     {"example.com", "domain"},
		"*.cdn.example.com":   {"*.cdn.example.com", "domain"},
		"example.com.":        {"example.com", "domain"},
		"_dmarc.a-b.example":  {"_dmarc.a-b.example", "domain"},
		"xn--bcher-kva.de":    {"xn--bcher-kva.de", "domain"},
		"192.0.2.7":           {"192.0.2.7/32", "ip_range"},
		"192.0.2.7/24":        {"192.0.2.0/24", "ip_range"},
		"dmqdd6h.example.net": {"dmqdd6h.example.net", "domain"},
	}
	for in, want := range good {
		got, kind, err := NormalizeRulePattern(in)
		if err != nil || got != want[0] || kind != want[1] {
			t.Errorf("%q: got %q %q %v", in, got, kind, err)
		}
	}
	bad := map[string]string{
		"":                       "domain_pattern is required",
		"foo bar.com":            "whitespace",
		"a.com\nserver=/b.com/1": "whitespace",
		"https://example.com/x":  "without https://",
		"example.com/path":       "without https://",
		"localhost":              "neither a domain",
		"exam*ple.com":           "neither a domain",
		"-a.example.com":         "neither a domain",
		"192.0.2.300":            "neither a domain",
		"0.0.0.0/0":              "all traffic",
		"2001:db8::/32":          "IPv6",
		"2001:db8::1":            "IPv6",
	}
	for in, want := range bad {
		got, _, err := NormalizeRulePattern(in)
		var ve *ValidationError
		if !errors.As(err, &ve) || !strings.Contains(ve.Msg, want) {
			t.Errorf("%q: got %q %v, want %q", in, got, err, want)
		}
	}
}

func TestDomainRoutingService_ExitAndName(t *testing.T) {
	ctx := context.Background()
	store := &fakeDomainRoutingStore{}
	svc := NewDomainRoutingService(store)
	svc.ExitExists = func(_ context.Context, _, protocol string, id int) (bool, error) {
		if id == 99 {
			return false, errors.New("boom")
		}
		return protocol == "openvpn" && id == 9, nil
	}
	var ve *ValidationError
	if _, err := svc.CreateGroup(ctx, CreateGroupInput{AgentID: "a", GroupName: "x", ExitProtocol: "wireguard", ExitID: 9}); !errors.As(err, &ve) {
		t.Errorf("exit of another protocol accepted: %v", err)
	}
	if _, err := svc.CreateGroup(ctx, CreateGroupInput{AgentID: "a", GroupName: "x", ExitProtocol: "wireguard", ExitID: 99}); err == nil || errors.As(err, &ve) {
		t.Errorf("a failed check is not the user's fault: %v", err)
	}
	if _, err := svc.CreateGroup(ctx, CreateGroupInput{AgentID: "a", GroupName: "x\ny", ExitProtocol: "default"}); !errors.As(err, &ve) {
		t.Errorf("line break in the name accepted: %v", err)
	}
	if g, err := svc.CreateGroup(ctx, CreateGroupInput{AgentID: "a", GroupName: " x ", ExitProtocol: "OpenVPN", ExitID: 9}); err != nil || g.GroupName != "x" || g.ExitProtocol != "openvpn" {
		t.Errorf("got %+v %v", g, err)
	}

	existing := &repository.DomainRoutingGroup{GroupName: "x", Description: "d", ExitProtocol: "wireguard", ExitID: 3}
	// The exit is gone; the rule can still be switched off, but not moved to
	// another one that is not there.
	if err := svc.MergeAndUpdateGroup(ctx, 1, existing, UpdateGroupInput{Enabled: boolPtr(false)}); err != nil {
		t.Errorf("%v", err)
	}
	if store.updateArgs.description != "d" {
		t.Errorf("description lost: %+v", store.updateArgs)
	}
	if err := svc.MergeAndUpdateGroup(ctx, 1, existing, UpdateGroupInput{ExitID: 4}); !errors.As(err, &ve) {
		t.Errorf("got %v", err)
	}
	empty := ""
	if err := svc.MergeAndUpdateGroup(ctx, 1, existing, UpdateGroupInput{ExitProtocol: "default", Description: &empty}); err != nil {
		t.Errorf("%v", err)
	}
	if u := store.updateArgs; u.exitProtocol != "default" || u.exitID != 0 || u.description != "" {
		t.Errorf("got %+v", u)
	}
	store.updateErr = errors.New("duplicate key value")
	var ce *ConflictError
	if err := svc.MergeAndUpdateGroup(ctx, 1, existing, UpdateGroupInput{GroupName: "y"}); !errors.As(err, &ce) {
		t.Errorf("got %v", err)
	}
}

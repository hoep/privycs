package services

import (
	"context"
	"fmt"
	"strings"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// DomainRoutingGroupStore is the subset of *repository.DomainRoutingRepository
// that DomainRoutingService needs (consumer-defined interface -> unit-testable
// with a fake; no DB).
type DomainRoutingGroupStore interface {
	CreateGroup(ctx context.Context, group *repository.DomainRoutingGroup) error
}

// DomainRoutingService orchestrates domain-routing group operations: input
// validation, exit-protocol whitelisting, layer-option defaulting and entry
// construction that previously lived inline in the HTTP handlers. The post-write
// agent sync (syncDomainRoutingToAgent, coupled to the WS hub) stays in the
// handler; the actual DNS/table-100 routing application is agent-side and
// untouched.
type DomainRoutingService struct {
	store DomainRoutingGroupStore
}

// NewDomainRoutingService constructs the service from a store
// (*repository.DomainRoutingRepository satisfies DomainRoutingGroupStore).
func NewDomainRoutingService(store DomainRoutingGroupStore) *DomainRoutingService {
	return &DomainRoutingService{store: store}
}

// CreateGroupInput carries the decoded request fields for creating a domain
// routing group. The optional *bool fields distinguish "unset" (apply default)
// from an explicit false.
type CreateGroupInput struct {
	AgentID                   string
	GroupName                 string
	Description               string
	ExitProtocol              string
	ExitID                    int
	Enabled                   *bool
	DnsInterceptEnabled       *bool
	AutoResolveEnabled        *bool
	ConntrackDiscoveryEnabled *bool
}

var validExitProtocols = map[string]bool{"wireguard": true, "openvpn": true, "ipsec": true, "default": true}

// CreateGroup validates the input, applies layer-option defaults (enabled/
// dns_intercept/auto_resolve default true, conntrack_discovery default false),
// builds the group (exit_protocol normalized to lower-case) and persists it.
// Returns a *ValidationError for bad input, a *ConflictError when the group name
// already exists for the agent, or the raw store error otherwise.
func (s *DomainRoutingService) CreateGroup(ctx context.Context, in CreateGroupInput) (*repository.DomainRoutingGroup, error) {
	if in.GroupName == "" {
		return nil, &ValidationError{Msg: "group_name is required"}
	}
	if in.ExitProtocol == "" {
		return nil, &ValidationError{Msg: "exit_protocol is required"}
	}
	if !validExitProtocols[strings.ToLower(in.ExitProtocol)] {
		return nil, &ValidationError{Msg: "exit_protocol must be wireguard, openvpn, ipsec, or default"}
	}
	// exit_id is required for VPN protocols, optional (0) for the default gateway.
	if in.ExitID == 0 && strings.ToLower(in.ExitProtocol) != "default" {
		return nil, &ValidationError{Msg: "exit_id is required for VPN protocols"}
	}

	enabled := true
	if in.Enabled != nil {
		enabled = *in.Enabled
	}
	dnsIntercept := true
	if in.DnsInterceptEnabled != nil {
		dnsIntercept = *in.DnsInterceptEnabled
	}
	autoResolve := true
	if in.AutoResolveEnabled != nil {
		autoResolve = *in.AutoResolveEnabled
	}
	conntrackDiscovery := false
	if in.ConntrackDiscoveryEnabled != nil {
		conntrackDiscovery = *in.ConntrackDiscoveryEnabled
	}

	group := &repository.DomainRoutingGroup{
		AgentID:                   in.AgentID,
		GroupName:                 in.GroupName,
		Description:               in.Description,
		ExitProtocol:              strings.ToLower(in.ExitProtocol),
		ExitID:                    in.ExitID,
		Enabled:                   enabled,
		DnsInterceptEnabled:       dnsIntercept,
		AutoResolveEnabled:        autoResolve,
		ConntrackDiscoveryEnabled: conntrackDiscovery,
	}

	if err := s.store.CreateGroup(ctx, group); err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique") {
			return nil, &ConflictError{Msg: fmt.Sprintf("Group '%s' already exists for this agent", in.GroupName)}
		}
		return nil, err
	}

	return group, nil
}

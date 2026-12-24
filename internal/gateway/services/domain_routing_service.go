package services

import (
	"context"
	"fmt"
	"net/netip"
	"regexp"
	"strings"
	"unicode"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// DomainRoutingGroupStore is the subset of *repository.DomainRoutingRepository
// that DomainRoutingService needs (consumer-defined interface -> unit-testable
// with a fake; no DB).
type DomainRoutingGroupStore interface {
	CreateGroup(ctx context.Context, group *repository.DomainRoutingGroup) error
	UpdateGroup(ctx context.Context, id int, groupName, description, exitProtocol string, exitID int, enabled, dnsInterceptEnabled, autoResolveEnabled, conntrackDiscoveryEnabled bool) error
}

// DomainRoutingService orchestrates domain-routing group operations: input
// validation, exit-protocol whitelisting, layer-option defaulting and entry
// construction that previously lived inline in the HTTP handlers. The post-write
// agent sync (syncDomainRoutingToAgent, coupled to the WS hub) stays in the
// handler; the actual DNS/table-100 routing application is agent-side and
// untouched.
type DomainRoutingService struct {
	store DomainRoutingGroupStore
	// ExitExists, if set, tells whether a site has the exit. Without the check a
	// rule could name an exit that is not there and would never route anything.
	ExitExists func(ctx context.Context, agentID, exitProtocol string, exitID int) (bool, error)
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

// DomainRoutingGroupName checks the name of a rule and returns it trimmed.
func DomainRoutingGroupName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", &ValidationError{Msg: "group_name is required"}
	}
	if strings.ContainsFunc(name, unicode.IsControl) {
		return "", &ValidationError{Msg: "The name must not contain line breaks or control characters"}
	}
	return name, nil
}

// CheckExit checks the exit of a rule and returns it the way it is stored.
func (s *DomainRoutingService) CheckExit(ctx context.Context, agentID, exitProtocol string, exitID int) (string, int, error) {
	exitProtocol = strings.ToLower(strings.TrimSpace(exitProtocol))
	if exitProtocol == "" {
		return "", 0, &ValidationError{Msg: "exit_protocol is required"}
	}
	if !validExitProtocols[exitProtocol] {
		return "", 0, &ValidationError{Msg: "exit_protocol must be wireguard, openvpn, ipsec, or default"}
	}
	if exitProtocol == "default" {
		return exitProtocol, 0, nil
	}
	if exitID == 0 {
		return "", 0, &ValidationError{Msg: "exit_id is required for VPN protocols"}
	}
	if s.ExitExists != nil {
		found, err := s.ExitExists(ctx, agentID, exitProtocol, exitID)
		if err != nil {
			return "", 0, err
		}
		if !found {
			return "", 0, &ValidationError{Msg: "The selected exit does not exist on this site"}
		}
	}
	return exitProtocol, exitID, nil
}

var validExitProtocols = map[string]bool{"wireguard": true, "openvpn": true, "ipsec": true, "default": true}

// CreateGroup validates the input, applies layer-option defaults (enabled/
// dns_intercept/auto_resolve default true, conntrack_discovery default false),
// builds the group (exit_protocol normalized to lower-case) and persists it.
// Returns a *ValidationError for bad input, a *ConflictError when the group name
// already exists for the agent, or the raw store error otherwise.
func (s *DomainRoutingService) CreateGroup(ctx context.Context, in CreateGroupInput) (*repository.DomainRoutingGroup, error) {
	name, err := DomainRoutingGroupName(in.GroupName)
	if err != nil {
		return nil, err
	}
	exitProtocol, exitID, err := s.CheckExit(ctx, in.AgentID, in.ExitProtocol, in.ExitID)
	if err != nil {
		return nil, err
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
		GroupName:                 name,
		Description:               in.Description,
		ExitProtocol:              exitProtocol,
		ExitID:                    exitID,
		Enabled:                   enabled,
		DnsInterceptEnabled:       dnsIntercept,
		AutoResolveEnabled:        autoResolve,
		ConntrackDiscoveryEnabled: conntrackDiscovery,
	}

	if err := s.store.CreateGroup(ctx, group); err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique") {
			return nil, &ConflictError{Msg: fmt.Sprintf("Group '%s' already exists for this agent", name)}
		}
		return nil, err
	}

	return group, nil
}

// UpdateGroupInput carries the decoded request fields for updating a group. Empty
// string / zero / nil-pointer fields fall back to the existing group's value.
type UpdateGroupInput struct {
	GroupName                 string
	Description               *string
	ExitProtocol              string
	ExitID                    int
	Enabled                   *bool
	DnsInterceptEnabled       *bool
	AutoResolveEnabled        *bool
	ConntrackDiscoveryEnabled *bool
}

// MergeAndUpdateGroup merges the provided fields over the existing group (unset
// fields keep the existing value) and persists the result. The caller loads
// `existing` (so its own not-found / read-error handling is preserved) and runs
// the post-update agent sync. A not-found on write yields a *NotFoundError.
func (s *DomainRoutingService) MergeAndUpdateGroup(ctx context.Context, groupID int, existing *repository.DomainRoutingGroup, in UpdateGroupInput) error {
	groupName := existing.GroupName
	if in.GroupName != "" {
		var err error
		if groupName, err = DomainRoutingGroupName(in.GroupName); err != nil {
			return err
		}
	}
	description := existing.Description
	if in.Description != nil {
		description = *in.Description
	}
	exitProtocol, exitID := existing.ExitProtocol, existing.ExitID
	if in.ExitProtocol != "" {
		exitProtocol = strings.ToLower(strings.TrimSpace(in.ExitProtocol))
	}
	if in.ExitID != 0 {
		exitID = in.ExitID
	}
	// A rule whose exit is gone can still be renamed or switched off.
	if exitProtocol != existing.ExitProtocol || exitID != existing.ExitID {
		var err error
		if exitProtocol, exitID, err = s.CheckExit(ctx, existing.AgentID, exitProtocol, exitID); err != nil {
			return err
		}
	}
	enabled := existing.Enabled
	if in.Enabled != nil {
		enabled = *in.Enabled
	}
	dnsIntercept := existing.DnsInterceptEnabled
	if in.DnsInterceptEnabled != nil {
		dnsIntercept = *in.DnsInterceptEnabled
	}
	autoResolve := existing.AutoResolveEnabled
	if in.AutoResolveEnabled != nil {
		autoResolve = *in.AutoResolveEnabled
	}
	conntrackDiscovery := existing.ConntrackDiscoveryEnabled
	if in.ConntrackDiscoveryEnabled != nil {
		conntrackDiscovery = *in.ConntrackDiscoveryEnabled
	}

	if err := s.store.UpdateGroup(ctx, groupID, groupName, description, exitProtocol, exitID, enabled, dnsIntercept, autoResolve, conntrackDiscovery); err != nil {
		if err.Error() == "not found" {
			return &NotFoundError{Msg: "Group not found"}
		}
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique") {
			return &ConflictError{Msg: fmt.Sprintf("Group '%s' already exists for this agent", groupName)}
		}
		return err
	}

	return nil
}

// routedDomain is a domain name with at least one dot, in lower case. The last
// part starts with a letter, so a mistyped address is not taken for a name.
var routedDomain = regexp.MustCompile(`^([a-z0-9_]([a-z0-9_-]{0,61}[a-z0-9_])?\.)+[a-z]([a-z0-9-]{0,61}[a-z0-9])?$`)

// NormalizeRulePattern checks what the user entered for a rule and returns it
// the way it is stored, with its type: "domain", or "ip_range" for an address or
// a network. The type is found out here, because a network stored as a domain
// ends up in the DNS configuration and is never routed.
func NormalizeRulePattern(pattern string) (normalized, ruleType string, err error) {
	pattern = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(pattern)), ".")
	if pattern == "" {
		return "", "", &ValidationError{Msg: "domain_pattern is required"}
	}
	if strings.ContainsFunc(pattern, unicode.IsSpace) {
		return "", "", &ValidationError{Msg: "domain_pattern must not contain whitespace"}
	}

	prefix, prefixErr := netip.ParsePrefix(pattern)
	if addr, addrErr := netip.ParseAddr(pattern); addrErr == nil && addr.Zone() == "" {
		prefix, prefixErr = netip.PrefixFrom(addr, addr.BitLen()), nil
	}
	if prefixErr == nil {
		switch {
		case !prefix.Addr().Is4():
			return "", "", &ValidationError{Msg: "IPv6 networks cannot be routed by these rules; enter an IPv4 network or a domain"}
		case prefix.Bits() == 0:
			return "", "", &ValidationError{Msg: "0.0.0.0/0 would send all traffic through the exit; assign the exit to the users instead"}
		}
		return prefix.Masked().String(), "ip_range", nil
	}

	if strings.Contains(pattern, "/") {
		return "", "", &ValidationError{Msg: "Enter only the domain, such as example.com, without https:// or a path"}
	}
	if len(pattern) > 253 || !routedDomain.MatchString(strings.TrimPrefix(pattern, "*.")) {
		return "", "", &ValidationError{Msg: fmt.Sprintf("'%s' is neither a domain such as example.com nor an IPv4 network such as 192.0.2.0/24", pattern)}
	}
	return pattern, "domain", nil
}

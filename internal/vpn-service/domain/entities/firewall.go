package entities

import (
	"errors"
	"net"
	"time"
)

// Firewall-specific errors
var (
	ErrFirewallRuleNotFound = errors.New("firewall rule not found")
	ErrInvalidPriority      = errors.New("invalid priority value")
	ErrInvalidID            = errors.New("invalid ID")
	ErrInvalidName          = errors.New("invalid name")
	ErrInvalidInterfaceID   = errors.New("invalid interface ID")
)

// FirewallAction represents the action to take on a firewall rule
type FirewallAction string

const (
	ActionAccept FirewallAction = "accept"
	ActionDrop   FirewallAction = "drop"
	ActionReject FirewallAction = "reject"
)

// FirewallDirection represents the direction of traffic
type FirewallDirection string

const (
	DirectionInbound  FirewallDirection = "inbound"
	DirectionOutbound FirewallDirection = "outbound"
)

// FirewallProtocol represents the network protocol
type FirewallProtocol string

const (
	ProtocolTCP  FirewallProtocol = "tcp"
	ProtocolUDP  FirewallProtocol = "udp"
	ProtocolICMP FirewallProtocol = "icmp"
	ProtocolAny  FirewallProtocol = "any"
)

// FirewallRule represents a single firewall rule
type FirewallRule struct {
	ID              string            `json:"id"`
	Name            string            `json:"name"`
	Enabled         bool              `json:"enabled"`
	Action          FirewallAction    `json:"action"`
	Direction       FirewallDirection `json:"direction"`
	Protocol        FirewallProtocol  `json:"protocol"`
	SourceIP        net.IP            `json:"source_ip"`
	SourceCIDR      *net.IPNet        `json:"source_cidr,omitempty"`
	DestinationIP   net.IP            `json:"destination_ip"`
	DestinationCIDR *net.IPNet        `json:"destination_cidr,omitempty"`
	SourcePort      uint16            `json:"source_port,omitempty"`
	DestinationPort uint16            `json:"destination_port,omitempty"`
	Priority        int               `json:"priority"`
	CreatedAt       time.Time         `json:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at"`
}

// SecurityPolicy represents a comprehensive security policy
type SecurityPolicy struct {
	ID                    string         `json:"id"`
	Name                  string         `json:"name"`
	InterfaceID           string         `json:"interface_id"`
	DefaultInboundAction  FirewallAction `json:"default_inbound_action"`
	DefaultOutboundAction FirewallAction `json:"default_outbound_action"`
	Rules                 []FirewallRule `json:"rules"`
	Enabled               bool           `json:"enabled"`
	CreatedAt             time.Time      `json:"created_at"`
	UpdatedAt             time.Time      `json:"updated_at"`
}

// NewFirewallRule creates a new firewall rule with validation
func NewFirewallRule(id, name string, action FirewallAction, direction FirewallDirection, protocol FirewallProtocol) (*FirewallRule, error) {
	rule := &FirewallRule{
		ID:        id,
		Name:      name,
		Enabled:   true,
		Action:    action,
		Direction: direction,
		Protocol:  protocol,
		Priority:  100,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	return rule, nil
}

// NewSecurityPolicy creates a new security policy with validation
func NewSecurityPolicy(id, name, interfaceID string, defaultInbound, defaultOutbound FirewallAction) (*SecurityPolicy, error) {
	policy := &SecurityPolicy{
		ID:                    id,
		Name:                  name,
		InterfaceID:           interfaceID,
		DefaultInboundAction:  defaultInbound,
		DefaultOutboundAction: defaultOutbound,
		Rules:                 make([]FirewallRule, 0),
		Enabled:               true,
		CreatedAt:             time.Now(),
		UpdatedAt:             time.Now(),
	}

	return policy, nil
}

// Validate validates the firewall rule
func (r *FirewallRule) Validate() error {
	if r.ID == "" {
		return ErrInvalidID
	}

	if r.Name == "" {
		return ErrInvalidName
	}

	if r.Priority < 0 || r.Priority > 1000 {
		return ErrInvalidPriority
	}

	return nil
}

// Validate validates the security policy
func (p *SecurityPolicy) Validate() error {
	if p.ID == "" {
		return ErrInvalidID
	}

	if p.Name == "" {
		return ErrInvalidName
	}

	if p.InterfaceID == "" {
		return ErrInvalidInterfaceID
	}

	return nil
}

// AddRule adds a firewall rule to the security policy
func (p *SecurityPolicy) AddRule(rule FirewallRule) error {
	if err := rule.Validate(); err != nil {
		return err
	}

	p.Rules = append(p.Rules, rule)
	p.UpdatedAt = time.Now()

	return nil
}

// RemoveRule removes a firewall rule from the security policy
func (p *SecurityPolicy) RemoveRule(ruleID string) error {
	for i, rule := range p.Rules {
		if rule.ID == ruleID {
			p.Rules = append(p.Rules[:i], p.Rules[i+1:]...)
			p.UpdatedAt = time.Now()
			return nil
		}
	}

	return ErrFirewallRuleNotFound
}

// GetRuleByID retrieves a firewall rule by ID
func (p *SecurityPolicy) GetRuleByID(ruleID string) (*FirewallRule, error) {
	for _, rule := range p.Rules {
		if rule.ID == ruleID {
			return &rule, nil
		}
	}

	return nil, ErrFirewallRuleNotFound
}

package entities

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
)

// FirewallRuleID represents a unique identifier for firewall rules
type FirewallRuleID string

// FirewallChain represents the iptables chain
type FirewallChain string

const (
	ChainInput       FirewallChain = "INPUT"
	ChainOutput      FirewallChain = "OUTPUT"
	ChainForward     FirewallChain = "FORWARD"
	ChainPrerouting  FirewallChain = "PREROUTING"
	ChainPostrouting FirewallChain = "POSTROUTING"
)

// Protocol represents network protocols
type Protocol string

const (
	ProtocolTCP  Protocol = "tcp"
	ProtocolUDP  Protocol = "udp"
	ProtocolICMP Protocol = "icmp"
	ProtocolALL  Protocol = "all"
)

// FirewallAction represents the action to take
type FirewallAction string

const (
	ActionAccept     FirewallAction = "ACCEPT"
	ActionDrop       FirewallAction = "DROP"
	ActionReject     FirewallAction = "REJECT"
	ActionLog        FirewallAction = "LOG"
	ActionMasquerade FirewallAction = "MASQUERADE"
	ActionDNAT       FirewallAction = "DNAT"
	ActionSNAT       FirewallAction = "SNAT"
)

// RuleStatus represents the status of a firewall rule
type RuleStatus string

const (
	RuleStatusActive   RuleStatus = "active"
	RuleStatusInactive RuleStatus = "inactive"
	RuleStatusPending  RuleStatus = "pending"
)

// PortRange represents a range of ports
type PortRange struct {
	Start int `json:"start" validate:"min=1,max=65535"`
	End   int `json:"end" validate:"min=1,max=65535"`
}

// FirewallRule represents a comprehensive firewall rule for iptables
type FirewallRule struct {
	ID          FirewallRuleID `json:"id" validate:"required"`
	Name        string         `json:"name" validate:"required,min=3,max=100"`
	Description string         `json:"description,omitempty"`

	// Rule positioning
	Chain    FirewallChain `json:"chain" validate:"required"`
	Position int           `json:"position" validate:"min=1"`
	Priority int           `json:"priority" validate:"min=1,max=1000"`

	// Network matching
	Protocol        Protocol `json:"protocol" validate:"required"`
	SourceIP        string   `json:"source_ip,omitempty"`
	SourceMask      string   `json:"source_mask,omitempty"`
	DestinationIP   string   `json:"destination_ip,omitempty"`
	DestinationMask string   `json:"destination_mask,omitempty"`

	// Port matching
	SourcePorts      []PortRange `json:"source_ports,omitempty"`
	DestinationPorts []PortRange `json:"destination_ports,omitempty"`

	// Interface matching
	InputInterface  string `json:"input_interface,omitempty"`
	OutputInterface string `json:"output_interface,omitempty"`

	// Action and target
	Action FirewallAction `json:"action" validate:"required"`
	Target string         `json:"target,omitempty"` // For NAT rules (DNAT/SNAT target)

	// Connection state
	ConnectionState []string `json:"connection_state,omitempty"` // NEW, ESTABLISHED, RELATED, INVALID

	// Advanced options
	LogPrefix string            `json:"log_prefix,omitempty"`
	LogLevel  string            `json:"log_level,omitempty"`
	RateLimit string            `json:"rate_limit,omitempty"`
	Modules   []string          `json:"modules,omitempty"` // iptables modules
	Options   map[string]string `json:"options,omitempty"` // Custom iptables options

	// Rule metadata
	Status    RuleStatus `json:"status" validate:"required"`
	CreatedAt time.Time  `json:"created_at"`
	CreatedBy string     `json:"created_by" validate:"required"`
	UpdatedAt time.Time  `json:"updated_at"`
	UpdatedBy string     `json:"updated_by" validate:"required"`

	// Compliance and tagging
	Tags           []string          `json:"tags,omitempty"`
	PolicyID       PolicyID          `json:"policy_id,omitempty"`
	ComplianceData map[string]string `json:"compliance_data,omitempty"`
}

// NewFirewallRule creates a new firewall rule with validation
func NewFirewallRule(name, description string, chain FirewallChain, protocol Protocol, action FirewallAction, createdBy string) (*FirewallRule, error) {
	if err := validateRuleName(name); err != nil {
		return nil, fmt.Errorf("invalid rule name: %w", err)
	}

	if chain == "" {
		return nil, fmt.Errorf("chain is required")
	}

	if protocol == "" {
		return nil, fmt.Errorf("protocol is required")
	}

	if action == "" {
		return nil, fmt.Errorf("action is required")
	}

	if createdBy == "" {
		return nil, fmt.Errorf("created by is required")
	}

	return &FirewallRule{
		ID:             FirewallRuleID(generateFirewallRuleID()),
		Name:           name,
		Description:    description,
		Chain:          chain,
		Position:       1,
		Priority:       500, // Default middle priority
		Protocol:       protocol,
		Action:         action,
		Status:         RuleStatusPending,
		CreatedAt:      time.Now().UTC(),
		CreatedBy:      createdBy,
		UpdatedAt:      time.Now().UTC(),
		UpdatedBy:      createdBy,
		Tags:           []string{},
		Options:        make(map[string]string),
		ComplianceData: make(map[string]string),
	}, nil
}

// SetSourceNetwork sets the source IP and mask
func (fr *FirewallRule) SetSourceNetwork(ip, mask string) error {
	if ip != "" {
		if err := validateIPAddress(ip); err != nil {
			return fmt.Errorf("invalid source IP: %w", err)
		}
	}

	if mask != "" && ip != "" {
		if err := validateNetworkMask(ip, mask); err != nil {
			return fmt.Errorf("invalid source network: %w", err)
		}
	}

	fr.SourceIP = ip
	fr.SourceMask = mask
	fr.UpdatedAt = time.Now().UTC()
	return nil
}

// SetDestinationNetwork sets the destination IP and mask
func (fr *FirewallRule) SetDestinationNetwork(ip, mask string) error {
	if ip != "" {
		if err := validateIPAddress(ip); err != nil {
			return fmt.Errorf("invalid destination IP: %w", err)
		}
	}

	if mask != "" && ip != "" {
		if err := validateNetworkMask(ip, mask); err != nil {
			return fmt.Errorf("invalid destination network: %w", err)
		}
	}

	fr.DestinationIP = ip
	fr.DestinationMask = mask
	fr.UpdatedAt = time.Now().UTC()
	return nil
}

// AddSourcePort adds a source port range
func (fr *FirewallRule) AddSourcePort(start, end int) error {
	if err := validatePortRange(start, end); err != nil {
		return fmt.Errorf("invalid source port range: %w", err)
	}

	portRange := PortRange{Start: start, End: end}
	fr.SourcePorts = append(fr.SourcePorts, portRange)
	fr.UpdatedAt = time.Now().UTC()
	return nil
}

// AddDestinationPort adds a destination port range
func (fr *FirewallRule) AddDestinationPort(start, end int) error {
	if err := validatePortRange(start, end); err != nil {
		return fmt.Errorf("invalid destination port range: %w", err)
	}

	portRange := PortRange{Start: start, End: end}
	fr.DestinationPorts = append(fr.DestinationPorts, portRange)
	fr.UpdatedAt = time.Now().UTC()
	return nil
}

// SetInterfaces sets input and output interfaces
func (fr *FirewallRule) SetInterfaces(inputInterface, outputInterface string) error {
	if inputInterface != "" {
		if err := validateInterface(inputInterface); err != nil {
			return fmt.Errorf("invalid input interface: %w", err)
		}
	}

	if outputInterface != "" {
		if err := validateInterface(outputInterface); err != nil {
			return fmt.Errorf("invalid output interface: %w", err)
		}
	}

	fr.InputInterface = inputInterface
	fr.OutputInterface = outputInterface
	fr.UpdatedAt = time.Now().UTC()
	return nil
}

// SetConnectionStates sets connection tracking states
func (fr *FirewallRule) SetConnectionStates(states []string) error {
	validStates := map[string]bool{
		"NEW":         true,
		"ESTABLISHED": true,
		"RELATED":     true,
		"INVALID":     true,
	}

	for _, state := range states {
		if !validStates[strings.ToUpper(state)] {
			return fmt.Errorf("invalid connection state: %s", state)
		}
	}

	fr.ConnectionState = states
	fr.UpdatedAt = time.Now().UTC()
	return nil
}

// SetNATTarget sets the NAT target for DNAT/SNAT rules
func (fr *FirewallRule) SetNATTarget(target string) error {
	if fr.Action != ActionDNAT && fr.Action != ActionSNAT {
		return fmt.Errorf("NAT target only valid for DNAT/SNAT actions")
	}

	if target == "" {
		return fmt.Errorf("NAT target cannot be empty")
	}

	// Validate target format (IP:port or IP)
	if err := validateNATTarget(target); err != nil {
		return fmt.Errorf("invalid NAT target: %w", err)
	}

	fr.Target = target
	fr.UpdatedAt = time.Now().UTC()
	return nil
}

// SetLogOptions sets logging options for LOG actions
func (fr *FirewallRule) SetLogOptions(prefix, level string) error {
	if fr.Action != ActionLog {
		return fmt.Errorf("log options only valid for LOG actions")
	}

	if len(prefix) > 29 {
		return fmt.Errorf("log prefix cannot exceed 29 characters")
	}

	fr.LogPrefix = prefix
	fr.LogLevel = level
	fr.UpdatedAt = time.Now().UTC()
	return nil
}

// Activate activates the firewall rule
func (fr *FirewallRule) Activate(updatedBy string) error {
	if err := fr.Validate(); err != nil {
		return fmt.Errorf("cannot activate invalid rule: %w", err)
	}

	fr.Status = RuleStatusActive
	fr.UpdatedAt = time.Now().UTC()
	fr.UpdatedBy = updatedBy
	return nil
}

// Deactivate deactivates the firewall rule
func (fr *FirewallRule) Deactivate(updatedBy string) {
	fr.Status = RuleStatusInactive
	fr.UpdatedAt = time.Now().UTC()
	fr.UpdatedBy = updatedBy
}

// IsActive returns true if the rule is active
func (fr *FirewallRule) IsActive() bool {
	return fr.Status == RuleStatusActive
}

// GenerateIptablesCommand generates the iptables command string
func (fr *FirewallRule) GenerateIptablesCommand() (string, error) {
	if err := fr.Validate(); err != nil {
		return "", fmt.Errorf("cannot generate command for invalid rule: %w", err)
	}

	var cmd strings.Builder
	cmd.WriteString("iptables")

	// Add chain
	cmd.WriteString(" -A ")
	cmd.WriteString(string(fr.Chain))

	// Add protocol
	if fr.Protocol != ProtocolALL {
		cmd.WriteString(" -p ")
		cmd.WriteString(string(fr.Protocol))
	}

	// Add source
	if fr.SourceIP != "" {
		cmd.WriteString(" -s ")
		cmd.WriteString(fr.SourceIP)
		if fr.SourceMask != "" {
			cmd.WriteString("/")
			cmd.WriteString(fr.SourceMask)
		}
	}

	// Add destination
	if fr.DestinationIP != "" {
		cmd.WriteString(" -d ")
		cmd.WriteString(fr.DestinationIP)
		if fr.DestinationMask != "" {
			cmd.WriteString("/")
			cmd.WriteString(fr.DestinationMask)
		}
	}

	// Add input interface
	if fr.InputInterface != "" {
		cmd.WriteString(" -i ")
		cmd.WriteString(fr.InputInterface)
	}

	// Add output interface
	if fr.OutputInterface != "" {
		cmd.WriteString(" -o ")
		cmd.WriteString(fr.OutputInterface)
	}

	// Add source ports
	if len(fr.SourcePorts) > 0 && fr.Protocol != ProtocolICMP {
		cmd.WriteString(" --sport ")
		cmd.WriteString(formatPortRanges(fr.SourcePorts))
	}

	// Add destination ports
	if len(fr.DestinationPorts) > 0 && fr.Protocol != ProtocolICMP {
		cmd.WriteString(" --dport ")
		cmd.WriteString(formatPortRanges(fr.DestinationPorts))
	}

	// Add connection state
	if len(fr.ConnectionState) > 0 {
		cmd.WriteString(" -m conntrack --ctstate ")
		cmd.WriteString(strings.Join(fr.ConnectionState, ","))
	}

	// Add rate limiting
	if fr.RateLimit != "" {
		cmd.WriteString(" -m limit --limit ")
		cmd.WriteString(fr.RateLimit)
	}

	// Add action
	cmd.WriteString(" -j ")
	cmd.WriteString(string(fr.Action))

	// Add target for NAT
	if fr.Target != "" {
		cmd.WriteString(" --to-destination ")
		cmd.WriteString(fr.Target)
	}

	// Add log options
	if fr.Action == ActionLog {
		if fr.LogPrefix != "" {
			cmd.WriteString(" --log-prefix \"")
			cmd.WriteString(fr.LogPrefix)
			cmd.WriteString("\"")
		}
		if fr.LogLevel != "" {
			cmd.WriteString(" --log-level ")
			cmd.WriteString(fr.LogLevel)
		}
	}

	return cmd.String(), nil
}

// Validate validates the firewall rule
func (fr *FirewallRule) Validate() error {
	if fr.ID == "" {
		return fmt.Errorf("rule ID is required")
	}

	if err := validateRuleName(fr.Name); err != nil {
		return fmt.Errorf("invalid rule name: %w", err)
	}

	if fr.Chain == "" {
		return fmt.Errorf("chain is required")
	}

	if fr.Protocol == "" {
		return fmt.Errorf("protocol is required")
	}

	if fr.Action == "" {
		return fmt.Errorf("action is required")
	}

	if fr.CreatedBy == "" {
		return fmt.Errorf("created by is required")
	}

	if fr.UpdatedBy == "" {
		return fmt.Errorf("updated by is required")
	}

	// Validate NAT rules
	if (fr.Action == ActionDNAT || fr.Action == ActionSNAT) && fr.Target == "" {
		return fmt.Errorf("NAT rules require a target")
	}

	// Validate port ranges
	for _, portRange := range fr.SourcePorts {
		if err := validatePortRange(portRange.Start, portRange.End); err != nil {
			return fmt.Errorf("invalid source port range: %w", err)
		}
	}

	for _, portRange := range fr.DestinationPorts {
		if err := validatePortRange(portRange.Start, portRange.End); err != nil {
			return fmt.Errorf("invalid destination port range: %w", err)
		}
	}

	return nil
}

// Helper functions

func validateRuleName(name string) error {
	if len(name) < 3 || len(name) > 100 {
		return fmt.Errorf("name must be between 3 and 100 characters")
	}
	return nil
}

func validateIPAddress(ip string) error {
	if net.ParseIP(ip) == nil {
		return fmt.Errorf("invalid IP address: %s", ip)
	}
	return nil
}

func validateNetworkMask(ip, mask string) error {
	_, _, err := net.ParseCIDR(ip + "/" + mask)
	if err != nil {
		return fmt.Errorf("invalid network: %s/%s", ip, mask)
	}
	return nil
}

func validatePortRange(start, end int) error {
	if start < 1 || start > 65535 {
		return fmt.Errorf("start port must be between 1 and 65535")
	}
	if end < 1 || end > 65535 {
		return fmt.Errorf("end port must be between 1 and 65535")
	}
	if start > end {
		return fmt.Errorf("start port cannot be greater than end port")
	}
	return nil
}

func validateInterface(iface string) error {
	if len(iface) == 0 || len(iface) > 15 {
		return fmt.Errorf("interface name must be between 1 and 15 characters")
	}
	return nil
}

func validateNATTarget(target string) error {
	parts := strings.Split(target, ":")
	if len(parts) > 2 {
		return fmt.Errorf("invalid target format")
	}

	// Validate IP part
	if err := validateIPAddress(parts[0]); err != nil {
		return err
	}

	// Validate port part if present
	if len(parts) == 2 {
		port, err := strconv.Atoi(parts[1])
		if err != nil {
			return fmt.Errorf("invalid port in target")
		}
		if port < 1 || port > 65535 {
			return fmt.Errorf("port must be between 1 and 65535")
		}
	}

	return nil
}

func formatPortRanges(ranges []PortRange) string {
	var parts []string
	for _, pr := range ranges {
		if pr.Start == pr.End {
			parts = append(parts, strconv.Itoa(pr.Start))
		} else {
			parts = append(parts, fmt.Sprintf("%d:%d", pr.Start, pr.End))
		}
	}
	return strings.Join(parts, ",")
}

func generateFirewallRuleID() string {
	return fmt.Sprintf("fwr_%d_%s", time.Now().Unix(), generateRandomString(8))
}

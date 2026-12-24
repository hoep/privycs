package entities

import (
	"fmt"
	"strings"
	"time"
)

// OpenVPNClientType represents the type of OpenVPN client
type OpenVPNClientType string

const (
	ClientTypeStandard   OpenVPNClientType = "standard"
	ClientTypeSiteToSite OpenVPNClientType = "site-to-site"
	ClientTypeMobile     OpenVPNClientType = "mobile"
	ClientTypeServer     OpenVPNClientType = "server"
	ClientTypeRouter     OpenVPNClientType = "router"
)

// OpenVPNClientTemplate represents a reusable configuration template for OpenVPN clients
// This mirrors the WireGuard PeerTemplate pattern for consistent API design
type OpenVPNClientTemplate struct {
	ID            int    `json:"id"`
	TemplateName  string `json:"template_name"`
	InterfaceID   int    `json:"interface_id"`
	InterfaceName string `json:"interface_name,omitempty"` // Populated from join
	InterfaceRole string `json:"interface_role,omitempty"` // Populated from join

	// Tunnel Configuration
	TunnelType      TunnelType `json:"tunnel_type"`      // full or split
	RedirectGateway bool       `json:"redirect_gateway"` // Push redirect-gateway to client

	// Routing Configuration (mirrors WireGuard pattern)
	PushRoutes     []string `json:"push_routes"`     // Networks TO push to client (push "route ...")
	IRoute         []string `json:"iroute"`          // Networks FROM client (iroute x.x.x.x)
	BypassNetworks []string `json:"bypass_networks"` // Networks to bypass VPN (for overlay_clients)
	// ExcludedNetworks stay outside the tunnel, on the device itself.
	ExcludedNetworks []string `json:"excluded_networks"`

	// DNS Configuration
	PushDNS []string `json:"push_dns"` // DNS servers to push to client

	// Additional Push Options
	PushOptions []string `json:"push_options"` // Additional push directives

	// Client Type
	ClientType OpenVPNClientType `json:"client_type"` // standard, site-to-site, mobile, server, router

	// Connection Options
	KeepalivePing    int  `json:"keepalive_ping"`    // Ping interval (0-300)
	KeepaliveTimeout int  `json:"keepalive_timeout"` // Timeout (0-3600)
	PushReset        bool `json:"push_reset"`        // Reset server push options for this client

	// VPN Provider Template Defaults (for overlay_providers interfaces)
	DefaultUsername string `json:"default_username,omitempty"` // Default VPN provider username
	// DefaultPassword is the default VPN provider password, stored encrypted
	// by the gateway. Write-only: it never appears in a response; the gateway
	// fills it into a new exit when the client form names the template.
	DefaultPassword    string `json:"-"`
	HasDefaultPassword bool   `json:"has_default_password"`

	// Metadata
	Description string    `json:"description"`
	CreatedBy   string    `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// NewOpenVPNClientTemplate creates a new OpenVPN client template with validation
func NewOpenVPNClientTemplate(
	templateName string,
	interfaceID int,
	tunnelType TunnelType,
	clientType OpenVPNClientType,
) (*OpenVPNClientTemplate, error) {
	if templateName == "" {
		return nil, fmt.Errorf("template name cannot be empty")
	}

	if len(templateName) > 100 {
		return nil, fmt.Errorf("template name cannot exceed 100 characters")
	}

	if interfaceID <= 0 {
		return nil, fmt.Errorf("invalid interface ID: %d", interfaceID)
	}

	if err := ValidateTunnelType(tunnelType); err != nil {
		return nil, err
	}

	if err := ValidateOpenVPNClientType(clientType); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	return &OpenVPNClientTemplate{
		TemplateName:     templateName,
		InterfaceID:      interfaceID,
		TunnelType:       tunnelType,
		ClientType:       clientType,
		RedirectGateway:  tunnelType == TunnelTypeFull, // Default to true for full tunnel
		KeepalivePing:    10,                           // Default keepalive
		KeepaliveTimeout: 120,                          // Default timeout
		PushRoutes:       []string{},
		IRoute:           []string{},
		BypassNetworks:   []string{},
		ExcludedNetworks: []string{},
		PushDNS:          []string{},
		PushOptions:      []string{},
		CreatedAt:        now,
		UpdatedAt:        now,
	}, nil
}

// ValidateOpenVPNClientType validates the client type
func ValidateOpenVPNClientType(clientType OpenVPNClientType) error {
	switch clientType {
	case ClientTypeStandard, ClientTypeSiteToSite, ClientTypeMobile, ClientTypeServer, ClientTypeRouter:
		return nil
	case "":
		return nil // Allow empty, will default to standard
	default:
		return fmt.Errorf("invalid client type: %s (must be 'standard', 'site-to-site', 'mobile', 'server', or 'router')", clientType)
	}
}

// ValidateKeepaliveTimeout validates the keepalive timeout
func ValidateKeepaliveTimeout(timeout int) error {
	if timeout < 0 || timeout > 3600 {
		return fmt.Errorf("keepalive timeout must be between 0 and 3600 seconds, got %d", timeout)
	}
	return nil
}

// Validate performs comprehensive validation on the OpenVPN client template
func (oct *OpenVPNClientTemplate) Validate() error {
	if oct.TemplateName == "" {
		return fmt.Errorf("template name is required")
	}

	if len(oct.TemplateName) > 100 {
		return fmt.Errorf("template name cannot exceed 100 characters")
	}

	if oct.InterfaceID <= 0 {
		return fmt.Errorf("invalid interface ID: %d", oct.InterfaceID)
	}

	if err := ValidateTunnelType(oct.TunnelType); err != nil {
		return err
	}

	if err := ValidateOpenVPNClientType(oct.ClientType); err != nil {
		return err
	}

	if err := ValidateKeepalive(oct.KeepalivePing); err != nil {
		return fmt.Errorf("keepalive ping: %w", err)
	}

	if err := ValidateKeepaliveTimeout(oct.KeepaliveTimeout); err != nil {
		return err
	}

	// Validate networks for split tunneling
	if oct.TunnelType == TunnelTypeSplit {
		if len(oct.PushRoutes) == 0 && len(oct.IRoute) == 0 {
			return fmt.Errorf("split tunnel requires at least one push_route or iroute")
		}

		if err := ValidateNetworks(oct.PushRoutes); err != nil {
			return fmt.Errorf("invalid push_routes: %w", err)
		}

		if err := ValidateNetworks(oct.IRoute); err != nil {
			return fmt.Errorf("invalid iroutes: %w", err)
		}
	}

	// Validate DNS servers
	for _, dns := range oct.PushDNS {
		if dns == "" {
			return fmt.Errorf("empty DNS server in push_dns")
		}
	}

	return nil
}

// SetPushRoutes sets the push routes with validation
func (oct *OpenVPNClientTemplate) SetPushRoutes(routes []string) error {
	if err := ValidateNetworks(routes); err != nil {
		return err
	}
	oct.PushRoutes = routes
	oct.UpdatedAt = time.Now().UTC()
	return nil
}

// SetIRoute sets the iroutes with validation
func (oct *OpenVPNClientTemplate) SetIRoute(routes []string) error {
	if err := ValidateNetworks(routes); err != nil {
		return err
	}
	oct.IRoute = routes
	oct.UpdatedAt = time.Now().UTC()
	return nil
}

// SetPushDNS sets the DNS servers to push
func (oct *OpenVPNClientTemplate) SetPushDNS(dns []string) {
	// Clean DNS entries
	cleanDNS := make([]string, 0, len(dns))
	for _, d := range dns {
		d = strings.TrimSpace(d)
		if d != "" {
			cleanDNS = append(cleanDNS, d)
		}
	}
	oct.PushDNS = cleanDNS
	oct.UpdatedAt = time.Now().UTC()
}

// SetPushOptions sets additional push options
func (oct *OpenVPNClientTemplate) SetPushOptions(options []string) {
	oct.PushOptions = options
	oct.UpdatedAt = time.Now().UTC()
}

// SetKeepalive sets the keepalive configuration
func (oct *OpenVPNClientTemplate) SetKeepalive(ping, timeout int) error {
	if err := ValidateKeepalive(ping); err != nil {
		return fmt.Errorf("keepalive ping: %w", err)
	}
	if err := ValidateKeepaliveTimeout(timeout); err != nil {
		return err
	}
	oct.KeepalivePing = ping
	oct.KeepaliveTimeout = timeout
	oct.UpdatedAt = time.Now().UTC()
	return nil
}

// SetDescription sets the template description
func (oct *OpenVPNClientTemplate) SetDescription(description string) {
	oct.Description = strings.TrimSpace(description)
	oct.UpdatedAt = time.Now().UTC()
}

// GetDisplayName returns a user-friendly display name
func (oct *OpenVPNClientTemplate) GetDisplayName() string {
	return oct.TemplateName
}

// GetTypeDescription returns a description of the tunnel type
func (oct *OpenVPNClientTemplate) GetTypeDescription() string {
	switch oct.TunnelType {
	case TunnelTypeFull:
		return "Full Tunnel (All traffic through VPN)"
	case TunnelTypeSplit:
		return "Split Tunnel (Specific networks only)"
	default:
		return string(oct.TunnelType)
	}
}

// GetClientTypeDescription returns a description of the client type
func (oct *OpenVPNClientTemplate) GetClientTypeDescription() string {
	switch oct.ClientType {
	case ClientTypeStandard:
		return "Standard Client (Remote Access)"
	case ClientTypeSiteToSite:
		return "Site-to-Site (Branch Office)"
	case ClientTypeMobile:
		return "Mobile Client (Nomadic)"
	case ClientTypeServer:
		return "Server Role (P2P Server)"
	case ClientTypeRouter:
		return "Router (Routing Node)"
	default:
		return string(oct.ClientType)
	}
}

// IsSystemTemplate checks if this is a system-provided template
func (oct *OpenVPNClientTemplate) IsSystemTemplate() bool {
	return oct.CreatedBy == "system"
}

// Clone creates a deep copy of the template
func (oct *OpenVPNClientTemplate) Clone() *OpenVPNClientTemplate {
	clone := *oct
	clone.PushRoutes = make([]string, len(oct.PushRoutes))
	copy(clone.PushRoutes, oct.PushRoutes)
	clone.IRoute = make([]string, len(oct.IRoute))
	copy(clone.IRoute, oct.IRoute)
	clone.BypassNetworks = make([]string, len(oct.BypassNetworks))
	copy(clone.BypassNetworks, oct.BypassNetworks)
	clone.ExcludedNetworks = append([]string{}, oct.ExcludedNetworks...)
	clone.PushDNS = make([]string, len(oct.PushDNS))
	copy(clone.PushDNS, oct.PushDNS)
	clone.PushOptions = make([]string, len(oct.PushOptions))
	copy(clone.PushOptions, oct.PushOptions)
	return &clone
}

// GenerateCCDConfig generates the CCD (Client Config Directory) content for this template
func (oct *OpenVPNClientTemplate) GenerateCCDConfig() string {
	var config strings.Builder

	// Push reset if configured
	if oct.PushReset {
		config.WriteString("push-reset\n")
	}

	// IRoute entries (networks behind the client)
	for _, route := range oct.IRoute {
		config.WriteString(fmt.Sprintf("iroute %s\n", route))
	}

	// Push routes (networks TO the client)
	for _, route := range oct.PushRoutes {
		config.WriteString(fmt.Sprintf("push \"route %s\"\n", route))
	}

	// Push DNS servers
	for _, dns := range oct.PushDNS {
		config.WriteString(fmt.Sprintf("push \"dhcp-option DNS %s\"\n", dns))
	}

	// Additional push options
	for _, opt := range oct.PushOptions {
		config.WriteString(fmt.Sprintf("push \"%s\"\n", opt))
	}

	// Redirect gateway for full tunnel
	if oct.RedirectGateway {
		config.WriteString("push \"redirect-gateway def1 bypass-dhcp\"\n")
	}

	return config.String()
}

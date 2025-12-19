package entities

import (
	"fmt"
	"regexp"
	"time"

	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

// OpenVPNOverlayProvider represents a VPN provider with shared authentication
// for OpenVPN overlay exits (e.g., Mullvad, NordVPN, ProtonVPN)
type OpenVPNOverlayProvider struct {
	ID      int
	AgentID string

	// Identification
	Name         string
	Description  *string
	ProviderType value_objects.OpenVPNProviderType

	// Authentication (provider-wide, encrypted in DB)
	AuthType value_objects.OpenVPNAuthType

	// Certificates (PEM encoded)
	CACertificate        string
	ClientCertificate    *string // Optional for userpass-only
	ClientKeyEncrypted   *string // AES-256-GCM encrypted

	// User/Pass Auth
	AuthUsername          *string
	AuthPasswordEncrypted *string // AES-256-GCM encrypted

	// TLS Auth/Crypt
	TLSAuthKey       *string
	TLSAuthDirection *int // 0 or 1
	TLSCryptKey      *string

	// Default Connection Settings
	DefaultPort     int
	DefaultProtocol string
	DefaultCipher   string
	DefaultAuth     string

	// DCO (Data Channel Offload)
	UseDCO bool

	// Additional OpenVPN options
	ExtraOptions *string

	// Status
	Enabled bool

	// Audit
	CreatedAt time.Time
	UpdatedAt time.Time
	CreatedBy *string
}

// providerNamePattern validates provider names
var providerNamePattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_\- ]{0,253}[a-zA-Z0-9]$|^[a-zA-Z0-9]$`)

// NewOpenVPNOverlayProvider creates a new provider with validation
func NewOpenVPNOverlayProvider(
	agentID string,
	name string,
	providerType value_objects.OpenVPNProviderType,
	authType value_objects.OpenVPNAuthType,
	caCertificate string,
) (*OpenVPNOverlayProvider, error) {
	if agentID == "" {
		return nil, fmt.Errorf("agent_id required")
	}
	if name == "" {
		return nil, fmt.Errorf("name required")
	}
	if !providerNamePattern.MatchString(name) {
		return nil, fmt.Errorf("invalid name format: must be 1-255 alphanumeric characters")
	}
	if err := providerType.Validate(); err != nil {
		return nil, fmt.Errorf("invalid provider_type: %w", err)
	}
	if err := authType.Validate(); err != nil {
		return nil, fmt.Errorf("invalid auth_type: %w", err)
	}
	if caCertificate == "" {
		return nil, fmt.Errorf("ca_certificate required")
	}

	now := time.Now()
	provider := &OpenVPNOverlayProvider{
		AgentID:         agentID,
		Name:            name,
		ProviderType:    providerType,
		AuthType:        authType,
		CACertificate:   caCertificate,
		DefaultPort:     providerType.DefaultPort(),
		DefaultProtocol: providerType.DefaultProtocol(),
		DefaultCipher:   providerType.DefaultCipher(),
		DefaultAuth:     providerType.DefaultAuth(),
		UseDCO:          providerType.SupportsDCO(),
		Enabled:         true,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	return provider, nil
}

// Validate performs comprehensive validation
func (p *OpenVPNOverlayProvider) Validate() error {
	if p.AgentID == "" {
		return fmt.Errorf("agent_id required")
	}
	if p.Name == "" {
		return fmt.Errorf("name required")
	}
	if !providerNamePattern.MatchString(p.Name) {
		return fmt.Errorf("invalid name format")
	}
	if err := p.ProviderType.Validate(); err != nil {
		return err
	}
	if err := p.AuthType.Validate(); err != nil {
		return err
	}
	if p.CACertificate == "" {
		return fmt.Errorf("ca_certificate required")
	}

	// Validate auth requirements
	if p.AuthType.RequiresCertificate() {
		if p.ClientCertificate == nil || *p.ClientCertificate == "" {
			return fmt.Errorf("client_certificate required for auth type %s", p.AuthType)
		}
		if p.ClientKeyEncrypted == nil || *p.ClientKeyEncrypted == "" {
			return fmt.Errorf("client_key required for auth type %s", p.AuthType)
		}
	}
	if p.AuthType.RequiresUserPass() {
		if p.AuthUsername == nil || *p.AuthUsername == "" {
			return fmt.Errorf("auth_username required for auth type %s", p.AuthType)
		}
		if p.AuthPasswordEncrypted == nil || *p.AuthPasswordEncrypted == "" {
			return fmt.Errorf("auth_password required for auth type %s", p.AuthType)
		}
	}

	// Validate TLS auth direction
	if p.TLSAuthDirection != nil {
		if *p.TLSAuthDirection != 0 && *p.TLSAuthDirection != 1 {
			return fmt.Errorf("tls_auth_direction must be 0 or 1")
		}
	}

	// Validate port
	if p.DefaultPort <= 0 || p.DefaultPort > 65535 {
		return fmt.Errorf("invalid default_port: must be 1-65535")
	}

	// Validate protocol
	validProtocols := map[string]bool{"udp": true, "tcp": true, "udp6": true, "tcp6": true}
	if !validProtocols[p.DefaultProtocol] {
		return fmt.Errorf("invalid default_protocol: must be udp, tcp, udp6, or tcp6")
	}

	return nil
}

// SetDescription sets the provider description
func (p *OpenVPNOverlayProvider) SetDescription(desc string) {
	p.Description = &desc
	p.UpdatedAt = time.Now()
}

// SetClientCertificate sets the client certificate and key
func (p *OpenVPNOverlayProvider) SetClientCertificate(cert, keyEncrypted string) error {
	if cert == "" {
		return fmt.Errorf("certificate required")
	}
	if keyEncrypted == "" {
		return fmt.Errorf("key required")
	}
	p.ClientCertificate = &cert
	p.ClientKeyEncrypted = &keyEncrypted
	p.UpdatedAt = time.Now()
	return nil
}

// SetUserPassAuth sets the username/password authentication
func (p *OpenVPNOverlayProvider) SetUserPassAuth(username, passwordEncrypted string) error {
	if username == "" {
		return fmt.Errorf("username required")
	}
	if passwordEncrypted == "" {
		return fmt.Errorf("password required")
	}
	p.AuthUsername = &username
	p.AuthPasswordEncrypted = &passwordEncrypted
	p.UpdatedAt = time.Now()
	return nil
}

// SetTLSAuth sets TLS authentication key
func (p *OpenVPNOverlayProvider) SetTLSAuth(key string, direction int) error {
	if key == "" {
		return fmt.Errorf("tls_auth_key required")
	}
	if direction != 0 && direction != 1 {
		return fmt.Errorf("tls_auth_direction must be 0 or 1")
	}
	p.TLSAuthKey = &key
	p.TLSAuthDirection = &direction
	p.TLSCryptKey = nil // Clear tls-crypt if using tls-auth
	p.UpdatedAt = time.Now()
	return nil
}

// SetTLSCrypt sets TLS-Crypt key (alternative to TLS-Auth)
func (p *OpenVPNOverlayProvider) SetTLSCrypt(key string) error {
	if key == "" {
		return fmt.Errorf("tls_crypt_key required")
	}
	p.TLSCryptKey = &key
	p.TLSAuthKey = nil       // Clear tls-auth if using tls-crypt
	p.TLSAuthDirection = nil
	p.UpdatedAt = time.Now()
	return nil
}

// SetConnectionDefaults sets default connection parameters
func (p *OpenVPNOverlayProvider) SetConnectionDefaults(port int, protocol, cipher, auth string) error {
	if port <= 0 || port > 65535 {
		return fmt.Errorf("invalid port: must be 1-65535")
	}
	validProtocols := map[string]bool{"udp": true, "tcp": true, "udp6": true, "tcp6": true}
	if !validProtocols[protocol] {
		return fmt.Errorf("invalid protocol: must be udp, tcp, udp6, or tcp6")
	}

	p.DefaultPort = port
	p.DefaultProtocol = protocol
	p.DefaultCipher = cipher
	p.DefaultAuth = auth
	p.UpdatedAt = time.Now()
	return nil
}

// SetDCO enables or disables Data Channel Offload
func (p *OpenVPNOverlayProvider) SetDCO(enabled bool) {
	p.UseDCO = enabled
	p.UpdatedAt = time.Now()
}

// SetExtraOptions sets additional OpenVPN options
func (p *OpenVPNOverlayProvider) SetExtraOptions(options string) {
	if options == "" {
		p.ExtraOptions = nil
	} else {
		p.ExtraOptions = &options
	}
	p.UpdatedAt = time.Now()
}

// Enable enables the provider
func (p *OpenVPNOverlayProvider) Enable() {
	p.Enabled = true
	p.UpdatedAt = time.Now()
}

// Disable disables the provider
func (p *OpenVPNOverlayProvider) Disable() {
	p.Enabled = false
	p.UpdatedAt = time.Now()
}

// IsActive checks if provider is enabled
func (p *OpenVPNOverlayProvider) IsActive() bool {
	return p.Enabled
}

// HasTLSSecurity checks if TLS auth or crypt is configured
func (p *OpenVPNOverlayProvider) HasTLSSecurity() bool {
	return (p.TLSAuthKey != nil && *p.TLSAuthKey != "") ||
		(p.TLSCryptKey != nil && *p.TLSCryptKey != "")
}

// UsesTLSCrypt checks if provider uses tls-crypt (vs tls-auth)
func (p *OpenVPNOverlayProvider) UsesTLSCrypt() bool {
	return p.TLSCryptKey != nil && *p.TLSCryptKey != ""
}

package repositories

import (
	"context"
	"errors"
	"net"
	"time"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// Repository error definitions
var (
	ErrDNSConfigNotFound = errors.New("DNS configuration not found")
	ErrDNSConfigExists   = errors.New("DNS configuration already exists")
)

// DNSConfigRepository defines the interface for DNS configuration persistence
type DNSConfigRepository interface {
	// Create creates a new DNS configuration
	Create(ctx context.Context, config *entities.DNSConfig) error

	// Update updates an existing DNS configuration
	Update(ctx context.Context, config *entities.DNSConfig) error

	// Delete deletes a DNS configuration
	Delete(ctx context.Context, id string) error

	// GetByID retrieves a DNS configuration by its ID
	GetByID(ctx context.Context, id string) (*entities.DNSConfig, error)

	// GetByName retrieves a DNS configuration by its name
	GetByName(ctx context.Context, name string) (*entities.DNSConfig, error)

	// GetAll retrieves all DNS configurations
	GetAll(ctx context.Context) ([]*entities.DNSConfig, error)

	// GetByProvider retrieves all DNS configurations for a specific provider
	GetByProvider(ctx context.Context, provider entities.DNSProvider) ([]*entities.DNSConfig, error)

	// GetByMode retrieves all DNS configurations with a specific mode
	GetByMode(ctx context.Context, mode entities.DNSMode) ([]*entities.DNSConfig, error)

	// GetActiveConfigs retrieves all non-system DNS configurations
	GetActiveConfigs(ctx context.Context) ([]*entities.DNSConfig, error)

	// GetConfigsWithDNSSec retrieves all configurations with DNSSEC enabled
	GetConfigsWithDNSSec(ctx context.Context) ([]*entities.DNSConfig, error)

	// GetConfigsWithCaching retrieves all configurations with caching enabled
	GetConfigsWithCaching(ctx context.Context) ([]*entities.DNSConfig, error)

	// GetConfigsWithRateLimit retrieves all configurations with rate limiting enabled
	GetConfigsWithRateLimit(ctx context.Context) ([]*entities.DNSConfig, error)

	// GetConfigsByServer retrieves configurations using a specific DNS server
	GetConfigsByServer(ctx context.Context, server net.IP) ([]*entities.DNSConfig, error)

	// SaveSearchDomain adds a search domain to a configuration
	SaveSearchDomain(ctx context.Context, configID, domain string) error

	// DeleteSearchDomain removes a search domain from a configuration
	DeleteSearchDomain(ctx context.Context, configID, domain string) error

	// GetSearchDomains retrieves all search domains for a configuration
	GetSearchDomains(ctx context.Context, configID string) ([]string, error)

	// SaveDomainOverride adds/updates a domain override
	SaveDomainOverride(ctx context.Context, configID, domain string, servers []net.IP) error

	// DeleteDomainOverride removes a domain override
	DeleteDomainOverride(ctx context.Context, configID, domain string) error

	// GetDomainOverrides retrieves all domain overrides for a configuration
	GetDomainOverrides(ctx context.Context, configID string) (map[string][]net.IP, error)

	// GetDomainOverride retrieves servers for a specific domain override
	GetDomainOverride(ctx context.Context, configID, domain string) ([]net.IP, error)

	// SaveBlockedDomain adds a blocked domain to a configuration
	SaveBlockedDomain(ctx context.Context, configID, domain string) error

	// DeleteBlockedDomain removes a blocked domain from a configuration
	DeleteBlockedDomain(ctx context.Context, configID, domain string) error

	// GetBlockedDomains retrieves all blocked domains for a configuration
	GetBlockedDomains(ctx context.Context, configID string) ([]string, error)

	// IsBlockedDomain checks if a domain is blocked in a configuration
	IsBlockedDomain(ctx context.Context, configID, domain string) (bool, error)

	// UpdateServers updates the DNS servers for a configuration
	UpdateServers(ctx context.Context, configID string, servers []net.IP) error

	// GetServers retrieves all DNS servers for a configuration
	GetServers(ctx context.Context, configID string) ([]net.IP, error)

	// UpdateDNSSecStatus updates the DNSSEC status
	UpdateDNSSecStatus(ctx context.Context, configID string, enabled bool) error

	// UpdateCacheSettings updates cache settings
	UpdateCacheSettings(ctx context.Context, configID string, enabled bool, ttl time.Duration) error

	// UpdateRateLimitSettings updates rate limit settings
	UpdateRateLimitSettings(ctx context.Context, configID string, enabled bool, perSecond int) error

	// GetConfigsWithIPv6 retrieves configurations with IPv6 enabled
	GetConfigsWithIPv6(ctx context.Context) ([]*entities.DNSConfig, error)

	// GetConfigsWithHTTPS retrieves configurations with DNS over HTTPS enabled
	GetConfigsWithHTTPS(ctx context.Context) ([]*entities.DNSConfig, error)

	// GetConfigsWithTLS retrieves configurations with DNS over TLS enabled
	GetConfigsWithTLS(ctx context.Context) ([]*entities.DNSConfig, error)

	// CountByProvider counts configurations by DNS provider
	CountByProvider(ctx context.Context) (map[entities.DNSProvider]int, error)

	// CountByMode counts configurations by DNS mode
	CountByMode(ctx context.Context) (map[entities.DNSMode]int, error)

	// GetRecentlyCreated retrieves configurations created in the last duration
	GetRecentlyCreated(ctx context.Context, since time.Duration) ([]*entities.DNSConfig, error)

	// GetRecentlyUpdated retrieves configurations updated in the last duration
	GetRecentlyUpdated(ctx context.Context, since time.Duration) ([]*entities.DNSConfig, error)

	// ValidateConfig validates a DNS configuration
	ValidateConfig(ctx context.Context, config *entities.DNSConfig) error

	// GetDefault retrieves the default DNS configuration
	GetDefault(ctx context.Context) (*entities.DNSConfig, error)

	// SetDefault sets a configuration as the default
	SetDefault(ctx context.Context, configID string) error

	// Exists checks if a configuration with the given ID exists
	Exists(ctx context.Context, id string) (bool, error)

	// NameExists checks if a configuration with the given name exists
	NameExists(ctx context.Context, name string) (bool, error)

	// BulkCreateSearchDomains creates multiple search domains in a single transaction
	BulkCreateSearchDomains(ctx context.Context, configID string, domains []string) error

	// BulkDeleteSearchDomains deletes multiple search domains in a single transaction
	BulkDeleteSearchDomains(ctx context.Context, configID string, domains []string) error

	// BulkCreateBlockedDomains creates multiple blocked domains in a single transaction
	BulkCreateBlockedDomains(ctx context.Context, configID string, domains []string) error

	// BulkDeleteBlockedDomains deletes multiple blocked domains in a single transaction
	BulkDeleteBlockedDomains(ctx context.Context, configID string, domains []string) error

	// ExportResolvConf exports configuration in resolv.conf format
	ExportResolvConf(ctx context.Context, configID string) (string, error)

	// ImportFromResolvConf creates configuration from resolv.conf format
	ImportFromResolvConf(ctx context.Context, name, resolvConf string) (*entities.DNSConfig, error)

	// GetConfigHistory retrieves configuration change history
	GetConfigHistory(ctx context.Context, configID string, limit int) ([]DNSConfigSnapshot, error)

	// Transaction support for atomic operations
	BeginTransaction(ctx context.Context) (Transaction, error)
}

// DNSConfigSnapshot represents a point-in-time configuration snapshot
type DNSConfigSnapshot struct {
	Timestamp   time.Time              `json:"timestamp"`
	ConfigID    string                 `json:"config_id"`
	Name        string                 `json:"name"`
	Provider    entities.DNSProvider   `json:"provider"`
	Mode        entities.DNSMode       `json:"mode"`
	ServersJSON string                 `json:"servers_json"`
	Changes     map[string]interface{} `json:"changes,omitempty"`
}

// DNSConfigFilter represents filter criteria for DNS configuration queries
type DNSConfigFilter struct {
	Provider         entities.DNSProvider `json:"provider,omitempty"`
	Mode             entities.DNSMode     `json:"mode,omitempty"`
	InterfaceID      string               `json:"interface_id,omitempty"`
	DNSSecEnabled    *bool                `json:"dnssec_enabled,omitempty"`
	CachingEnabled   *bool                `json:"caching_enabled,omitempty"`
	RateLimitEnabled *bool                `json:"rate_limit_enabled,omitempty"`
	IPv6Enabled      *bool                `json:"ipv6_enabled,omitempty"`
	HTTPSEnabled     *bool                `json:"https_enabled,omitempty"`
	TLSEnabled       *bool                `json:"tls_enabled,omitempty"`
	IsDefault        *bool                `json:"is_default,omitempty"`
	CreatedAfter     *time.Time           `json:"created_after,omitempty"`
	CreatedBefore    *time.Time           `json:"created_before,omitempty"`
	UpdatedAfter     *time.Time           `json:"updated_after,omitempty"`
	UpdatedBefore    *time.Time           `json:"updated_before,omitempty"`
	NameContains     string               `json:"name_contains,omitempty"`
}

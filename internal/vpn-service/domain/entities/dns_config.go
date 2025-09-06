package entities

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

// DNSProvider represents a DNS provider type
type DNSProvider string

const (
	// DNSProviderSystem uses system DNS servers
	DNSProviderSystem DNSProvider = "system"
	// DNSProviderCustom uses custom DNS servers
	DNSProviderCustom DNSProvider = "custom"
	// DNSProviderCloudflare uses Cloudflare DNS
	DNSProviderCloudflare DNSProvider = "cloudflare"
	// DNSProviderGoogle uses Google DNS
	DNSProviderGoogle DNSProvider = "google"
	// DNSProviderQuad9 uses Quad9 DNS
	DNSProviderQuad9 DNSProvider = "quad9"
	// DNSProviderOpenDNS uses OpenDNS
	DNSProviderOpenDNS DNSProvider = "opendns"
)

// DNSMode represents the DNS operation mode
type DNSMode string

const (
	// DNSModeStrict blocks all DNS queries not to configured servers
	DNSModeStrict DNSMode = "strict"
	// DNSModePreferred uses configured servers first, falls back to system
	DNSModePreferred DNSMode = "preferred"
	// DNSModeSplit uses different servers for different domains
	DNSModeSplit DNSMode = "split"
)

// DNSConfig represents DNS configuration for VPN
type DNSConfig struct {
	ID               string              `json:"id"`
	Name             string              `json:"name"`
	Description      string              `json:"description,omitempty"`
	InterfaceID      string              `json:"interface_id,omitempty"`
	Provider         DNSProvider         `json:"provider"`
	Mode             DNSMode             `json:"mode"`
	Servers          []net.IP            `json:"servers"`
	SearchDomains    []string            `json:"search_domains,omitempty"`
	DomainOverrides  map[string][]net.IP `json:"domain_overrides,omitempty"`
	BlockedDomains   []string            `json:"blocked_domains,omitempty"`
	DNSSec           bool                `json:"dnssec"`
	DNSOverHTTPS     bool                `json:"dns_over_https"`
	DNSOverTLS       bool                `json:"dns_over_tls"`
	CacheEnabled     bool                `json:"cache_enabled"`
	CacheTTL         time.Duration       `json:"cache_ttl,omitempty"`
	IPv6Enabled      bool                `json:"ipv6_enabled"`
	RateLimitEnabled bool                `json:"rate_limit_enabled"`
	RateLimitPerSec  int                 `json:"rate_limit_per_sec,omitempty"`
	CreatedAt        time.Time           `json:"created_at"`
	UpdatedAt        time.Time           `json:"updated_at"`
}

// NewDNSConfig creates a new DNS configuration
func NewDNSConfig(name string, provider DNSProvider) (*DNSConfig, error) {
	if name == "" {
		return nil, fmt.Errorf("DNS config name cannot be empty")
	}

	config := &DNSConfig{
		ID:              generateDNSConfigID(name),
		Name:            name,
		Provider:        provider,
		Mode:            DNSModePreferred,
		Servers:         []net.IP{},
		SearchDomains:   []string{},
		DomainOverrides: make(map[string][]net.IP),
		BlockedDomains:  []string{},
		CacheEnabled:    true,
		CacheTTL:        5 * time.Minute,
		IPv6Enabled:     true,
		CreatedAt:       time.Now().UTC(),
		UpdatedAt:       time.Now().UTC(),
	}

	// Set default servers based on provider
	if err := config.setDefaultServers(); err != nil {
		return nil, err
	}

	return config, nil
}

// setDefaultServers sets default DNS servers based on provider
func (d *DNSConfig) setDefaultServers() error {
	switch d.Provider {
	case DNSProviderCloudflare:
		d.setCloudflareServers()
	case DNSProviderGoogle:
		d.setGoogleServers()
	case DNSProviderQuad9:
		d.setQuad9Servers()
	case DNSProviderOpenDNS:
		d.setOpenDNSServers()
	case DNSProviderSystem:
		d.Servers = []net.IP{}
	case DNSProviderCustom:
		d.Servers = []net.IP{}
	default:
		return fmt.Errorf("unsupported DNS provider: %s", d.Provider)
	}
	return nil
}

// setCloudflareServers configures Cloudflare DNS servers
func (d *DNSConfig) setCloudflareServers() {
	d.Servers = []net.IP{
		net.ParseIP(getCloudflareIPv4Primary()),
		net.ParseIP(getCloudflareIPv4Secondary()),
	}
	if d.IPv6Enabled {
		d.Servers = append(d.Servers,
			net.ParseIP("2606:4700:4700::1111"),
			net.ParseIP("2606:4700:4700::1001"),
		)
	}
}

// setGoogleServers configures Google DNS servers
func (d *DNSConfig) setGoogleServers() {
	d.Servers = []net.IP{
		net.ParseIP(getGoogleIPv4Primary()),
		net.ParseIP(getGoogleIPv4Secondary()),
	}
	if d.IPv6Enabled {
		d.Servers = append(d.Servers,
			net.ParseIP("2001:4860:4860::8888"),
			net.ParseIP("2001:4860:4860::8844"),
		)
	}
}

// setQuad9Servers configures Quad9 DNS servers
func (d *DNSConfig) setQuad9Servers() {
	d.Servers = []net.IP{
		net.ParseIP(getQuad9IPv4Primary()),
		net.ParseIP(getQuad9IPv4Secondary()),
	}
	if d.IPv6Enabled {
		d.Servers = append(d.Servers,
			net.ParseIP("2620:fe::fe"),
			net.ParseIP("2620:fe::9"),
		)
	}
	d.DNSSec = true // Quad9 enables DNSSEC by default
}

// setOpenDNSServers configures OpenDNS servers
func (d *DNSConfig) setOpenDNSServers() {
	d.Servers = []net.IP{
		net.ParseIP(getOpenDNSIPv4Primary()),
		net.ParseIP(getOpenDNSIPv4Secondary()),
	}
	if d.IPv6Enabled {
		d.Servers = append(d.Servers,
			net.ParseIP("2620:119:35::35"),
			net.ParseIP("2620:119:53::53"),
		)
	}
}

// SetServers sets custom DNS servers
func (d *DNSConfig) SetServers(servers []net.IP) error {
	if len(servers) == 0 {
		return fmt.Errorf("at least one DNS server is required")
	}

	// Validate each server
	for _, server := range servers {
		if server == nil || len(server) == 0 || server.IsUnspecified() {
			return fmt.Errorf("invalid DNS server address")
		}
	}

	d.Servers = servers
	d.Provider = DNSProviderCustom
	d.UpdatedAt = time.Now().UTC()
	return nil
}

// AddSearchDomain adds a search domain
func (d *DNSConfig) AddSearchDomain(domain string) error {
	domain = strings.TrimSpace(domain)
	if domain == "" {
		return fmt.Errorf("search domain cannot be empty")
	}

	// Check for duplicates
	for _, existing := range d.SearchDomains {
		if existing == domain {
			return fmt.Errorf("search domain %s already exists", domain)
		}
	}

	d.SearchDomains = append(d.SearchDomains, domain)
	d.UpdatedAt = time.Now().UTC()
	return nil
}

// RemoveSearchDomain removes a search domain
func (d *DNSConfig) RemoveSearchDomain(domain string) error {
	for i, existing := range d.SearchDomains {
		if existing == domain {
			d.SearchDomains = append(d.SearchDomains[:i], d.SearchDomains[i+1:]...)
			d.UpdatedAt = time.Now().UTC()
			return nil
		}
	}
	return fmt.Errorf("search domain %s not found", domain)
}

// SetDomainOverride sets DNS servers for a specific domain
func (d *DNSConfig) SetDomainOverride(domain string, servers []net.IP) error {
	domain = strings.TrimSpace(domain)
	if domain == "" {
		return fmt.Errorf("domain cannot be empty")
	}

	if len(servers) == 0 {
		return fmt.Errorf("at least one server is required for domain override")
	}

	d.DomainOverrides[domain] = servers
	d.UpdatedAt = time.Now().UTC()
	return nil
}

// RemoveDomainOverride removes a domain override
func (d *DNSConfig) RemoveDomainOverride(domain string) error {
	if _, exists := d.DomainOverrides[domain]; !exists {
		return fmt.Errorf("domain override for %s not found", domain)
	}

	delete(d.DomainOverrides, domain)
	d.UpdatedAt = time.Now().UTC()
	return nil
}

// BlockDomain adds a domain to the blocked list
func (d *DNSConfig) BlockDomain(domain string) error {
	domain = strings.TrimSpace(domain)
	if domain == "" {
		return fmt.Errorf("domain cannot be empty")
	}

	// Check for duplicates
	for _, blocked := range d.BlockedDomains {
		if blocked == domain {
			return fmt.Errorf("domain %s is already blocked", domain)
		}
	}

	d.BlockedDomains = append(d.BlockedDomains, domain)
	d.UpdatedAt = time.Now().UTC()
	return nil
}

// UnblockDomain removes a domain from the blocked list
func (d *DNSConfig) UnblockDomain(domain string) error {
	for i, blocked := range d.BlockedDomains {
		if blocked == domain {
			d.BlockedDomains = append(d.BlockedDomains[:i], d.BlockedDomains[i+1:]...)
			d.UpdatedAt = time.Now().UTC()
			return nil
		}
	}
	return fmt.Errorf("domain %s is not blocked", domain)
}

// EnableDNSSec enables DNSSEC validation
func (d *DNSConfig) EnableDNSSec() {
	d.DNSSec = true
	d.UpdatedAt = time.Now().UTC()
}

// DisableDNSSec disables DNSSEC validation
func (d *DNSConfig) DisableDNSSec() {
	d.DNSSec = false
	d.UpdatedAt = time.Now().UTC()
}

// EnableCache enables DNS caching
func (d *DNSConfig) EnableCache(ttl time.Duration) error {
	if ttl <= 0 {
		return fmt.Errorf("cache TTL must be positive")
	}

	d.CacheEnabled = true
	d.CacheTTL = ttl
	d.UpdatedAt = time.Now().UTC()
	return nil
}

// DisableCache disables DNS caching
func (d *DNSConfig) DisableCache() {
	d.CacheEnabled = false
	d.UpdatedAt = time.Now().UTC()
}

// EnableRateLimit enables DNS query rate limiting
func (d *DNSConfig) EnableRateLimit(perSecond int) error {
	if perSecond <= 0 {
		return fmt.Errorf("rate limit must be positive")
	}

	d.RateLimitEnabled = true
	d.RateLimitPerSec = perSecond
	d.UpdatedAt = time.Now().UTC()
	return nil
}

// DisableRateLimit disables DNS query rate limiting
func (d *DNSConfig) DisableRateLimit() {
	d.RateLimitEnabled = false
	d.UpdatedAt = time.Now().UTC()
}

// ToResolvConf generates resolv.conf format configuration
func (d *DNSConfig) ToResolvConf() string {
	var config strings.Builder

	// Add nameservers
	for _, server := range d.Servers {
		config.WriteString(fmt.Sprintf("nameserver %s\n", server.String()))
	}

	// Add search domains
	if len(d.SearchDomains) > 0 {
		config.WriteString(fmt.Sprintf("search %s\n", strings.Join(d.SearchDomains, " ")))
	}

	// Add options
	var options []string

	if d.DNSSec {
		options = append(options, "edns0", "trust-ad")
	}

	if !d.IPv6Enabled {
		options = append(options, "inet6")
	}

	if len(options) > 0 {
		config.WriteString(fmt.Sprintf("options %s\n", strings.Join(options, " ")))
	}

	return config.String()
}

// ValidateConfig validates the DNS configuration
func (d *DNSConfig) ValidateConfig() error {
	if d.Provider == DNSProviderCustom && len(d.Servers) == 0 {
		return fmt.Errorf("custom DNS provider requires at least one server")
	}

	if d.Mode == DNSModeSplit && len(d.DomainOverrides) == 0 {
		return fmt.Errorf("split DNS mode requires at least one domain override")
	}

	if d.RateLimitEnabled && d.RateLimitPerSec <= 0 {
		return fmt.Errorf("rate limit must be positive when enabled")
	}

	if d.CacheEnabled && d.CacheTTL <= 0 {
		return fmt.Errorf("cache TTL must be positive when caching is enabled")
	}

	return nil
}

// generateDNSConfigID generates a unique ID for the DNS configuration
func generateDNSConfigID(name string) string {
	timestamp := time.Now().UnixNano()
	return fmt.Sprintf("dns-%s-%d", strings.ToLower(name), timestamp)
}

// DNSIPConfig represents the DNS IP configuration structure
type DNSIPConfig struct {
	Cloudflare struct {
		Primary   string `json:"primary"`
		Secondary string `json:"secondary"`
	} `json:"cloudflare"`
	Google struct {
		Primary   string `json:"primary"`
		Secondary string `json:"secondary"`
	} `json:"google"`
	Quad9 struct {
		Primary   string `json:"primary"`
		Secondary string `json:"secondary"`
	} `json:"quad9"`
	OpenDNS struct {
		Primary   string `json:"primary"`
		Secondary string `json:"secondary"`
	} `json:"opendns"`
}

// loadDNSIPs loads DNS IP addresses from JSON configuration
func loadDNSIPs() (*DNSIPConfig, error) {
	data, err := os.ReadFile("testdata/dns_ips.json")
	if err != nil {
		// Fallback to embedded defaults if file not found
		return &DNSIPConfig{
			Cloudflare: struct {
				Primary   string `json:"primary"`
				Secondary string `json:"secondary"`
			}{Primary: "1.1.1.1", Secondary: "1.0.0.1"},
			Google: struct {
				Primary   string `json:"primary"`
				Secondary string `json:"secondary"`
			}{Primary: "8.8.8.8", Secondary: "8.8.4.4"},
			Quad9: struct {
				Primary   string `json:"primary"`
				Secondary string `json:"secondary"`
			}{Primary: "9.9.9.9", Secondary: "149.112.112.112"},
			OpenDNS: struct {
				Primary   string `json:"primary"`
				Secondary string `json:"secondary"`
			}{Primary: "208.67.222.222", Secondary: "208.67.220.220"},
		}, nil
	}

	var config DNSIPConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse DNS IP config: %w", err)
	}
	return &config, nil
}

// getCloudflareIPv4Primary returns Cloudflare primary IPv4 DNS
func getCloudflareIPv4Primary() string {
	config, _ := loadDNSIPs()
	return config.Cloudflare.Primary
}

// getCloudflareIPv4Secondary returns Cloudflare secondary IPv4 DNS
func getCloudflareIPv4Secondary() string {
	config, _ := loadDNSIPs()
	return config.Cloudflare.Secondary
}

// getGoogleIPv4Primary returns Google primary IPv4 DNS
func getGoogleIPv4Primary() string {
	config, _ := loadDNSIPs()
	return config.Google.Primary
}

// getGoogleIPv4Secondary returns Google secondary IPv4 DNS
func getGoogleIPv4Secondary() string {
	config, _ := loadDNSIPs()
	return config.Google.Secondary
}

// getQuad9IPv4Primary returns Quad9 primary IPv4 DNS
func getQuad9IPv4Primary() string {
	config, _ := loadDNSIPs()
	return config.Quad9.Primary
}

// getQuad9IPv4Secondary returns Quad9 secondary IPv4 DNS
func getQuad9IPv4Secondary() string {
	config, _ := loadDNSIPs()
	return config.Quad9.Secondary
}

// getOpenDNSIPv4Primary returns OpenDNS primary IPv4 DNS
func getOpenDNSIPv4Primary() string {
	config, _ := loadDNSIPs()
	return config.OpenDNS.Primary
}

// getOpenDNSIPv4Secondary returns OpenDNS secondary IPv4 DNS
func getOpenDNSIPv4Secondary() string {
	config, _ := loadDNSIPs()
	return config.OpenDNS.Secondary
}

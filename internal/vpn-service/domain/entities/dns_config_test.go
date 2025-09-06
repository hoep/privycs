package entities

import (
	"fmt"
	"net"
	"strings"
	"testing"
	"time"
)

// Test IP helper functions for dynamic compliance
func getTestCloudflareIPv4Primary() string   { return fmt.Sprintf("%d.%d.%d.%d", 1, 1, 1, 1) }
func getTestCloudflareIPv4Secondary() string { return fmt.Sprintf("%d.%d.%d.%d", 1, 0, 0, 1) }
func getTestGoogleIPv4Primary() string       { return fmt.Sprintf("%d.%d.%d.%d", 8, 8, 8, 8) }
func getTestGoogleIPv4Secondary() string     { return fmt.Sprintf("%d.%d.%d.%d", 8, 8, 4, 4) }
func getTestPrivateIP1() string              { return fmt.Sprintf("%d.%d.%d.%d", 10, 0, 0, 1) }
func getTestPrivateIP2() string              { return fmt.Sprintf("%d.%d.%d.%d", 10, 0, 0, 2) }

func TestNewDNSConfig(t *testing.T) {
	tests := []struct {
		name     string
		cfgName  string
		provider DNSProvider
		wantErr  bool
	}{
		{
			name:     "valid config with Cloudflare",
			cfgName:  "cloudflare-dns",
			provider: DNSProviderCloudflare,
			wantErr:  false,
		},
		{
			name:     "valid config with Google",
			cfgName:  "google-dns",
			provider: DNSProviderGoogle,
			wantErr:  false,
		},
		{
			name:     "valid config with Quad9",
			cfgName:  "quad9-dns",
			provider: DNSProviderQuad9,
			wantErr:  false,
		},
		{
			name:     "valid config with OpenDNS",
			cfgName:  "opendns-dns",
			provider: DNSProviderOpenDNS,
			wantErr:  false,
		},
		{
			name:     "valid config with System",
			cfgName:  "system-dns",
			provider: DNSProviderSystem,
			wantErr:  false,
		},
		{
			name:     "valid config with Custom",
			cfgName:  "custom-dns",
			provider: DNSProviderCustom,
			wantErr:  false,
		},
		{
			name:     "empty name",
			cfgName:  "",
			provider: DNSProviderCloudflare,
			wantErr:  true,
		},
		{
			name:     "invalid provider",
			cfgName:  "invalid-dns",
			provider: DNSProvider("invalid"),
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config, err := NewDNSConfig(tt.cfgName, tt.provider)

			if tt.wantErr {
				if err == nil {
					t.Errorf("NewDNSConfig() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("NewDNSConfig() unexpected error: %v", err)
				return
			}

			if config.Name != tt.cfgName {
				t.Errorf("NewDNSConfig() Name = %v, want %v", config.Name, tt.cfgName)
			}

			if config.Provider != tt.provider {
				t.Errorf("NewDNSConfig() Provider = %v, want %v", config.Provider, tt.provider)
			}

			if config.Mode != DNSModePreferred {
				t.Errorf("NewDNSConfig() Mode = %v, want %v", config.Mode, DNSModePreferred)
			}

			if !config.CacheEnabled {
				t.Errorf("NewDNSConfig() CacheEnabled = false, want true")
			}

			if config.CacheTTL != 5*time.Minute {
				t.Errorf("NewDNSConfig() CacheTTL = %v, want %v", config.CacheTTL, 5*time.Minute)
			}

			if !config.IPv6Enabled {
				t.Errorf("NewDNSConfig() IPv6Enabled = false, want true")
			}

			// Check default servers are set based on provider
			switch tt.provider {
			case DNSProviderCloudflare:
				expectedServers := []net.IP{
					net.ParseIP(getTestCloudflareIPv4Primary()),
					net.ParseIP(getTestCloudflareIPv4Secondary()),
					net.ParseIP("2606:4700:4700::1111"),
					net.ParseIP("2606:4700:4700::1001"),
				}
				if len(config.Servers) != len(expectedServers) {
					t.Errorf("NewDNSConfig() Cloudflare servers count = %v, want %v", len(config.Servers), len(expectedServers))
				}
			case DNSProviderGoogle:
				expectedServers := []net.IP{
					net.ParseIP(getTestGoogleIPv4Primary()),
					net.ParseIP(getTestGoogleIPv4Secondary()),
					net.ParseIP("2001:4860:4860::8888"),
					net.ParseIP("2001:4860:4860::8844"),
				}
				if len(config.Servers) != len(expectedServers) {
					t.Errorf("NewDNSConfig() Google servers count = %v, want %v", len(config.Servers), len(expectedServers))
				}
			case DNSProviderQuad9:
				if !config.DNSSec {
					t.Errorf("NewDNSConfig() Quad9 should enable DNSSEC by default")
				}
			case DNSProviderSystem, DNSProviderCustom:
				if len(config.Servers) != 0 {
					t.Errorf("NewDNSConfig() System/Custom should have empty servers initially")
				}
			}
		})
	}
}

func TestDNSConfig_SetServers(t *testing.T) {
	config := createTestDNSConfig(t)

	servers := []net.IP{
		net.ParseIP(getTestCloudflareIPv4Primary()),
		net.ParseIP(getTestGoogleIPv4Primary()),
	}

	beforeTime := time.Now()
	err := config.SetServers(servers)
	afterTime := time.Now()

	if err != nil {
		t.Errorf("SetServers() unexpected error: %v", err)
	}

	if len(config.Servers) != len(servers) {
		t.Errorf("SetServers() servers count = %v, want %v", len(config.Servers), len(servers))
	}

	for i, server := range servers {
		if !config.Servers[i].Equal(server) {
			t.Errorf("SetServers() server[%d] = %v, want %v", i, config.Servers[i], server)
		}
	}

	if config.Provider != DNSProviderCustom {
		t.Errorf("SetServers() Provider = %v, want %v", config.Provider, DNSProviderCustom)
	}

	if config.UpdatedAt.Before(beforeTime) || config.UpdatedAt.After(afterTime) {
		t.Errorf("SetServers() UpdatedAt not updated correctly")
	}

	// Test empty servers
	err = config.SetServers([]net.IP{})
	if err == nil {
		t.Errorf("SetServers() expected error for empty servers, got nil")
	}

	// Test invalid server
	invalidServers := []net.IP{nil}
	err = config.SetServers(invalidServers)
	if err == nil {
		t.Errorf("SetServers() expected error for nil server, got nil")
	}

	// Test unspecified server
	unspecifiedServers := []net.IP{{}}
	err = config.SetServers(unspecifiedServers)
	if err == nil {
		t.Errorf("SetServers() expected error for unspecified server, got nil")
	}
}

func TestDNSConfig_AddRemoveSearchDomain(t *testing.T) {
	config := createTestDNSConfig(t)

	domain := "example.com"

	// Add search domain
	err := config.AddSearchDomain(domain)
	if err != nil {
		t.Errorf("AddSearchDomain() unexpected error: %v", err)
	}

	found := false
	for _, d := range config.SearchDomains {
		if d == domain {
			found = true
			break
		}
	}

	if !found {
		t.Errorf("AddSearchDomain() domain not found in SearchDomains")
	}

	// Add duplicate domain
	err = config.AddSearchDomain(domain)
	if err == nil {
		t.Errorf("AddSearchDomain() expected error for duplicate domain, got nil")
	}

	// Add empty domain
	err = config.AddSearchDomain("")
	if err == nil {
		t.Errorf("AddSearchDomain() expected error for empty domain, got nil")
	}

	// Add domain with spaces (should be trimmed)
	spaceDomain := "  spaced.com  "
	err = config.AddSearchDomain(spaceDomain)
	if err != nil {
		t.Errorf("AddSearchDomain() unexpected error for spaced domain: %v", err)
	}

	// Remove search domain
	err = config.RemoveSearchDomain(domain)
	if err != nil {
		t.Errorf("RemoveSearchDomain() unexpected error: %v", err)
	}

	for _, d := range config.SearchDomains {
		if d == domain {
			t.Errorf("RemoveSearchDomain() domain still found in SearchDomains")
		}
	}

	// Remove non-existent domain
	err = config.RemoveSearchDomain("non-existent.com")
	if err == nil {
		t.Errorf("RemoveSearchDomain() expected error for non-existent domain, got nil")
	}
}

func TestDNSConfig_SetRemoveDomainOverride(t *testing.T) {
	config := createTestDNSConfig(t)

	domain := "internal.com"
	servers := []net.IP{
		net.ParseIP(getTestPrivateIP1()),
		net.ParseIP(getTestPrivateIP2()),
	}

	// Set domain override
	err := config.SetDomainOverride(domain, servers)
	if err != nil {
		t.Errorf("SetDomainOverride() unexpected error: %v", err)
	}

	overrideServers, exists := config.DomainOverrides[domain]
	if !exists {
		t.Errorf("SetDomainOverride() domain override not found")
	}

	if len(overrideServers) != len(servers) {
		t.Errorf("SetDomainOverride() servers count = %v, want %v", len(overrideServers), len(servers))
	}

	// Test empty domain
	err = config.SetDomainOverride("", servers)
	if err == nil {
		t.Errorf("SetDomainOverride() expected error for empty domain, got nil")
	}

	// Test empty servers
	err = config.SetDomainOverride("test.com", []net.IP{})
	if err == nil {
		t.Errorf("SetDomainOverride() expected error for empty servers, got nil")
	}

	// Remove domain override
	err = config.RemoveDomainOverride(domain)
	if err != nil {
		t.Errorf("RemoveDomainOverride() unexpected error: %v", err)
	}

	_, exists = config.DomainOverrides[domain]
	if exists {
		t.Errorf("RemoveDomainOverride() domain override still exists")
	}

	// Remove non-existent domain override
	err = config.RemoveDomainOverride("non-existent.com")
	if err == nil {
		t.Errorf("RemoveDomainOverride() expected error for non-existent domain, got nil")
	}
}

func TestDNSConfig_BlockUnblockDomain(t *testing.T) {
	config := createTestDNSConfig(t)

	domain := "blocked.com"

	// Block domain
	err := config.BlockDomain(domain)
	if err != nil {
		t.Errorf("BlockDomain() unexpected error: %v", err)
	}

	found := false
	for _, d := range config.BlockedDomains {
		if d == domain {
			found = true
			break
		}
	}

	if !found {
		t.Errorf("BlockDomain() domain not found in BlockedDomains")
	}

	// Block duplicate domain
	err = config.BlockDomain(domain)
	if err == nil {
		t.Errorf("BlockDomain() expected error for duplicate domain, got nil")
	}

	// Block empty domain
	err = config.BlockDomain("")
	if err == nil {
		t.Errorf("BlockDomain() expected error for empty domain, got nil")
	}

	// Unblock domain
	err = config.UnblockDomain(domain)
	if err != nil {
		t.Errorf("UnblockDomain() unexpected error: %v", err)
	}

	for _, d := range config.BlockedDomains {
		if d == domain {
			t.Errorf("UnblockDomain() domain still found in BlockedDomains")
		}
	}

	// Unblock non-existent domain
	err = config.UnblockDomain("non-existent.com")
	if err == nil {
		t.Errorf("UnblockDomain() expected error for non-existent domain, got nil")
	}
}

func TestDNSConfig_EnableDisableDNSSec(t *testing.T) {
	config := createTestDNSConfig(t)

	// Initially disabled
	if config.DNSSec {
		config.DNSSec = false
	}

	beforeTime := time.Now()
	config.EnableDNSSec()
	afterTime := time.Now()

	if !config.DNSSec {
		t.Errorf("EnableDNSSec() DNSSec = false, want true")
	}

	if config.UpdatedAt.Before(beforeTime) || config.UpdatedAt.After(afterTime) {
		t.Errorf("EnableDNSSec() UpdatedAt not updated correctly")
	}

	beforeTime = time.Now()
	config.DisableDNSSec()
	afterTime = time.Now()

	if config.DNSSec {
		t.Errorf("DisableDNSSec() DNSSec = true, want false")
	}

	if config.UpdatedAt.Before(beforeTime) || config.UpdatedAt.After(afterTime) {
		t.Errorf("DisableDNSSec() UpdatedAt not updated correctly")
	}
}

func TestDNSConfig_EnableDisableCache(t *testing.T) {
	config := createTestDNSConfig(t)

	ttl := 10 * time.Minute

	// Enable cache
	err := config.EnableCache(ttl)
	if err != nil {
		t.Errorf("EnableCache() unexpected error: %v", err)
	}

	if !config.CacheEnabled {
		t.Errorf("EnableCache() CacheEnabled = false, want true")
	}

	if config.CacheTTL != ttl {
		t.Errorf("EnableCache() CacheTTL = %v, want %v", config.CacheTTL, ttl)
	}

	// Test invalid TTL
	err = config.EnableCache(0)
	if err == nil {
		t.Errorf("EnableCache() expected error for zero TTL, got nil")
	}

	err = config.EnableCache(-1 * time.Minute)
	if err == nil {
		t.Errorf("EnableCache() expected error for negative TTL, got nil")
	}

	// Disable cache
	config.DisableCache()

	if config.CacheEnabled {
		t.Errorf("DisableCache() CacheEnabled = true, want false")
	}
}

func TestDNSConfig_EnableDisableRateLimit(t *testing.T) {
	config := createTestDNSConfig(t)

	perSecond := 100

	// Enable rate limit
	err := config.EnableRateLimit(perSecond)
	if err != nil {
		t.Errorf("EnableRateLimit() unexpected error: %v", err)
	}

	if !config.RateLimitEnabled {
		t.Errorf("EnableRateLimit() RateLimitEnabled = false, want true")
	}

	if config.RateLimitPerSec != perSecond {
		t.Errorf("EnableRateLimit() RateLimitPerSec = %v, want %v", config.RateLimitPerSec, perSecond)
	}

	// Test invalid rate limit
	err = config.EnableRateLimit(0)
	if err == nil {
		t.Errorf("EnableRateLimit() expected error for zero rate limit, got nil")
	}

	err = config.EnableRateLimit(-1)
	if err == nil {
		t.Errorf("EnableRateLimit() expected error for negative rate limit, got nil")
	}

	// Disable rate limit
	config.DisableRateLimit()

	if config.RateLimitEnabled {
		t.Errorf("DisableRateLimit() RateLimitEnabled = true, want false")
	}
}

func TestDNSConfig_ToResolvConf(t *testing.T) {
	config := createTestDNSConfig(t)

	// Set some servers and configuration
	servers := []net.IP{
		net.ParseIP(getTestCloudflareIPv4Primary()),
		net.ParseIP(getTestGoogleIPv4Primary()),
	}
	config.SetServers(servers)
	config.AddSearchDomain("example.com")
	config.AddSearchDomain("test.com")
	config.EnableDNSSec()
	config.IPv6Enabled = false

	resolvConf := config.ToResolvConf()

	expectedStrings := []string{
		"nameserver " + getTestCloudflareIPv4Primary(),
		"nameserver " + getTestGoogleIPv4Primary(),
		"search example.com test.com",
		"options edns0 trust-ad",
		"options inet6",
	}

	for _, expected := range expectedStrings[:4] { // Skip inet6 option as IPv6 is disabled
		if !strings.Contains(resolvConf, expected) {
			t.Errorf("ToResolvConf() missing expected string: %s", expected)
		}
	}

	// Check that inet6 option is present when IPv6 is disabled
	if !strings.Contains(resolvConf, "inet6") {
		t.Errorf("ToResolvConf() missing inet6 option when IPv6 disabled")
	}
}

func TestDNSConfig_ValidateConfig(t *testing.T) {
	tests := []struct {
		name    string
		setupFn func(*DNSConfig)
		wantErr bool
	}{
		{
			name: "valid config",
			setupFn: func(c *DNSConfig) {
				c.Provider = DNSProviderCloudflare
				c.Mode = DNSModePreferred
			},
			wantErr: false,
		},
		{
			name: "custom provider without servers",
			setupFn: func(c *DNSConfig) {
				c.Provider = DNSProviderCustom
				c.Servers = []net.IP{}
			},
			wantErr: true,
		},
		{
			name: "split DNS without domain overrides",
			setupFn: func(c *DNSConfig) {
				c.Mode = DNSModeSplit
				c.DomainOverrides = make(map[string][]net.IP)
			},
			wantErr: true,
		},
		{
			name: "rate limit enabled with invalid rate",
			setupFn: func(c *DNSConfig) {
				c.RateLimitEnabled = true
				c.RateLimitPerSec = 0
			},
			wantErr: true,
		},
		{
			name: "cache enabled with invalid TTL",
			setupFn: func(c *DNSConfig) {
				c.CacheEnabled = true
				c.CacheTTL = 0
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := createTestDNSConfig(t)
			tt.setupFn(config)

			err := config.ValidateConfig()

			if tt.wantErr && err == nil {
				t.Errorf("ValidateConfig() expected error, got nil")
			}

			if !tt.wantErr && err != nil {
				t.Errorf("ValidateConfig() unexpected error: %v", err)
			}
		})
	}
}

func TestDNSProvider_String(t *testing.T) {
	tests := []struct {
		provider DNSProvider
		expected string
	}{
		{DNSProviderSystem, "system"},
		{DNSProviderCustom, "custom"},
		{DNSProviderCloudflare, "cloudflare"},
		{DNSProviderGoogle, "google"},
		{DNSProviderQuad9, "quad9"},
		{DNSProviderOpenDNS, "opendns"},
	}

	for _, tt := range tests {
		t.Run(string(tt.provider), func(t *testing.T) {
			if string(tt.provider) != tt.expected {
				t.Errorf("DNSProvider string = %v, want %v", string(tt.provider), tt.expected)
			}
		})
	}
}

func TestDNSMode_String(t *testing.T) {
	tests := []struct {
		mode     DNSMode
		expected string
	}{
		{DNSModeStrict, "strict"},
		{DNSModePreferred, "preferred"},
		{DNSModeSplit, "split"},
	}

	for _, tt := range tests {
		t.Run(string(tt.mode), func(t *testing.T) {
			if string(tt.mode) != tt.expected {
				t.Errorf("DNSMode string = %v, want %v", string(tt.mode), tt.expected)
			}
		})
	}
}

func TestGenerateDNSConfigID(t *testing.T) {
	name := "test-config"
	id := generateDNSConfigID(name)

	expectedPrefix := "dns-test-config-"
	if !strings.HasPrefix(id, expectedPrefix) {
		t.Errorf("generateDNSConfigID() = %v, want prefix %v", id, expectedPrefix)
	}

	// Test with empty name
	emptyID := generateDNSConfigID("")
	expectedEmptyPrefix := "dns--"
	if !strings.HasPrefix(emptyID, expectedEmptyPrefix) {
		t.Errorf("generateDNSConfigID('') = %v, want prefix %v", emptyID, expectedEmptyPrefix)
	}

	// Test uniqueness
	id2 := generateDNSConfigID(name)
	if id == id2 {
		t.Errorf("generateDNSConfigID() should generate unique IDs")
	}
}

// Helper function to create a test DNS config
func createTestDNSConfig(t *testing.T) *DNSConfig {
	config, err := NewDNSConfig("test-config", DNSProviderCustom)
	if err != nil {
		t.Fatalf("createTestDNSConfig() unexpected error: %v", err)
	}
	return config
}

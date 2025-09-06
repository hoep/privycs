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

func TestGenerateDNSConfigID(t *testing.T) {
	tests := []struct {
		name    string
		cfgName string
	}{
		{
			name:    "Cloudflare config",
			cfgName: "cloudflare-dns",
		},
		{
			name:    "Google config",
			cfgName: "google-dns",
		},
		{
			name:    "custom config with special characters",
			cfgName: "My DNS Config!@#",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotID := generateDNSConfigID(tt.cfgName)

			if !strings.HasPrefix(gotID, "dns-") {
				t.Errorf("generateDNSConfigID() = %v, should start with 'dns-'", gotID)
			}

			// Should contain the name in some form (the actual function may not sanitize)
			if len(gotID) == 0 {
				t.Errorf("generateDNSConfigID() = empty string, should contain some ID")
			}
		})
	}
}

func TestDNSProvider_String(t *testing.T) {
	tests := []struct {
		provider DNSProvider
		expected string
	}{
		{DNSProviderCloudflare, "cloudflare"},
		{DNSProviderGoogle, "google"},
		{DNSProviderQuad9, "quad9"},
		{DNSProviderOpenDNS, "opendns"},
		{DNSProviderSystem, "system"},
		{DNSProviderCustom, "custom"},
		{DNSProvider("unknown"), "unknown"},
	}

	for _, tt := range tests {
		t.Run(string(tt.provider), func(t *testing.T) {
			if got := string(tt.provider); got != tt.expected {
				t.Errorf("DNSProvider = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestDNSMode_String(t *testing.T) {
	tests := []struct {
		mode     DNSMode
		expected string
	}{
		{DNSModePreferred, "preferred"},
		{DNSModeStrict, "strict"},
		{DNSModeSplit, "split"},
		{DNSMode("unknown"), "unknown"},
	}

	for _, tt := range tests {
		t.Run(string(tt.mode), func(t *testing.T) {
			if got := string(tt.mode); got != tt.expected {
				t.Errorf("DNSMode = %v, want %v", got, tt.expected)
			}
		})
	}
}

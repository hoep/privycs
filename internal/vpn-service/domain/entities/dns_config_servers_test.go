package entities

import (
	"fmt"
	"net"
	"testing"
	"time"
)

// Test helper to create a DNS config for testing
func createTestDNSConfig(t *testing.T) *DNSConfig {
	config, err := NewDNSConfig("test-config", DNSProviderCustom)
	if err != nil {
		t.Fatalf("createTestDNSConfig() unexpected error: %v", err)
	}
	return config
}

func TestDNSConfig_SetServers(t *testing.T) {
	config := createTestDNSConfig(t)

	servers := []net.IP{
		net.ParseIP(fmt.Sprintf("%d.%d.%d.%d", 1, 1, 1, 1)),
		net.ParseIP(fmt.Sprintf("%d.%d.%d.%d", 8, 8, 8, 8)),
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

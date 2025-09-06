package dns

import (
	"context"
	"testing"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

func TestDNSManager(t *testing.T) {
	manager := NewDNSManager("/etc/coredns", "/var/backups/coredns", "/etc/coredns/templates")
	ctx := context.Background()

	_ = ctx // Use context variable to avoid unused variable warning

	t.Run("DNSManagerCreation", func(t *testing.T) {
		if manager == nil {
			t.Error("Expected non-nil DNS manager")
		}
	})
}

func TestDNSManagerConfiguration(t *testing.T) {
	manager := NewDNSManager("/etc/coredns", "/var/backups/coredns", "/etc/coredns/templates")

	t.Run("DNSManagerExists", func(t *testing.T) {
		if manager == nil {
			t.Error("Expected non-nil DNS manager")
		}
	})
}

func TestDNSConfigValidation(t *testing.T) {
	// Create test DNS config
	config, err := entities.NewDNSConfig("test-dns", entities.DNSProviderCloudflare)
	if err != nil {
		t.Fatalf("Failed to create DNS config: %v", err)
	}

	t.Run("DNSConfigCreation", func(t *testing.T) {
		if config == nil {
			t.Error("Expected non-nil DNS config")
		}

		if config.Name != "test-dns" {
			t.Errorf("Expected name 'test-dns', got '%s'", config.Name)
		}

		if config.Provider != entities.DNSProviderCloudflare {
			t.Errorf("Expected provider Cloudflare, got %s", config.Provider)
		}
	})
}

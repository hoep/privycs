package dns

import (
	"context"
	"testing"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// Benchmark tests for DNS manager operations - performance critical paths

func BenchmarkNewDNSManager(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = NewDNSManager("/etc/dns", "/etc/dns/backup", "/etc/resolv.conf")
	}
}

func BenchmarkDNSManager_generateSystemConfig(b *testing.B) {
	manager := NewDNSManager("/etc/dns", "/etc/dns/backup", "/etc/resolv.conf")
	config, _ := entities.NewDNSConfig("bench-config", entities.DNSProviderCloudflare)
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := manager.generateSystemConfig(ctx, config)
		if err != nil {
			b.Fatalf("generateSystemConfig failed: %v", err)
		}
	}
}

func BenchmarkDefaultDNSCommandExecutor_Execute(b *testing.B) {
	executor := &DefaultDNSCommandExecutor{}
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = executor.Execute(ctx, "echo", "test")
	}
}

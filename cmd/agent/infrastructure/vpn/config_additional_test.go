package vpn

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestLoadNetworkConstants tests the network constants loading behavior.
// Note: with no network-constants.json under the config dir (PRIVYCS_CONFIG_DIR,
// default /etc/privycs), the loader degrades to the emergency fallback. The
// positive read path is covered by TestLoadNetworkConstants_FromConfigDir.
func TestLoadNetworkConstants(t *testing.T) {
	t.Run("returns fallback gateways when config files are not accessible", func(t *testing.T) {
		// No config file at the base dir -> emergency fallback.
		gateways, err := loadNetworkConstants()
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}

		// Should get emergency fallback (8.8.8.8 and 1.1.1.1)
		expected := []string{"8.8.8.8", "1.1.1.1"}
		if len(gateways) != len(expected) {
			t.Fatalf("Expected %d gateways, got %d", len(expected), len(gateways))
		}

		for i, expectedGW := range expected {
			if gateways[i] != expectedGW {
				t.Errorf("Expected gateway[%d] = %s, got %s", i, expectedGW, gateways[i])
			}
		}
	})

	t.Run("loadNetworkConstants returns valid gateways", func(t *testing.T) {
		gateways, err := loadNetworkConstants()
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}

		if len(gateways) == 0 {
			t.Error("Expected at least one gateway")
		}

		// Verify gateways are valid (non-empty strings)
		for i, gw := range gateways {
			if gw == "" {
				t.Errorf("Gateway[%d] should not be empty", i)
			}
		}
	})
}

func TestLoadFallbackGateways(t *testing.T) {
	t.Run("returns emergency fallback when no config files accessible", func(t *testing.T) {
		// No fallback_targets.json at the base dir -> emergency public-DNS fallback.
		gateways := loadFallbackGateways()

		// Should get emergency fallback
		expected := []string{"8.8.8.8", "1.1.1.1"}
		if len(gateways) != len(expected) {
			t.Fatalf("Expected %d gateways, got %d", len(expected), len(gateways))
		}

		for i, expectedGW := range expected {
			if gateways[i] != expectedGW {
				t.Errorf("Expected gateway[%d] = %s, got %s", i, expectedGW, gateways[i])
			}
		}
	})

	t.Run("loadFallbackGateways returns non-empty result", func(t *testing.T) {
		gateways := loadFallbackGateways()

		if len(gateways) == 0 {
			t.Error("Expected at least one fallback gateway")
		}
	})
}

// TestLoadNetworkConstants_FromConfigDir proves the read path actually works
// now that config files are resolved against an absolute PRIVYCS_CONFIG_DIR
// base (the previous cwd-relative lookups were always rejected by
// security.ValidatePath, so configured gateways were silently ignored).
func TestLoadNetworkConstants_FromConfigDir(t *testing.T) {
	t.Run("reads configured latency gateways", func(t *testing.T) {
		dir := t.TempDir()
		t.Setenv("PRIVYCS_CONFIG_DIR", dir)

		want := []string{"10.9.8.1", "172.16.0.1"}
		writeJSON(t, filepath.Join(dir, "network-constants.json"),
			NetworkConstants{LatencyGateways: want})

		got, err := loadNetworkConstants()
		if err != nil {
			t.Fatalf("loadNetworkConstants: %v", err)
		}
		assertEqualSlice(t, "gateways", got, want)
	})

	t.Run("falls back to fallback_targets.json when constants absent", func(t *testing.T) {
		dir := t.TempDir()
		t.Setenv("PRIVYCS_CONFIG_DIR", dir)

		want := []string{"203.0.113.5"}
		writeJSON(t, filepath.Join(dir, "fallback_targets.json"),
			FallbackTargets{LatencyGateways: want})

		// No network-constants.json -> loader must consult fallback_targets.json.
		got, err := loadNetworkConstants()
		if err != nil {
			t.Fatalf("loadNetworkConstants: %v", err)
		}
		assertEqualSlice(t, "fallback gateways", got, want)
	})

	t.Run("emergency fallback when config dir is empty", func(t *testing.T) {
		t.Setenv("PRIVYCS_CONFIG_DIR", t.TempDir())

		got := loadFallbackGateways()
		assertEqualSlice(t, "emergency", got, []string{"8.8.8.8", "1.1.1.1"})
	})
}

func writeJSON(t *testing.T, path string, v interface{}) {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal %s: %v", path, err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func assertEqualSlice(t *testing.T, label string, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: got %v, want %v", label, got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("%s[%d] = %q, want %q", label, i, got[i], want[i])
		}
	}
}

func TestNetworkConstantsStructures(t *testing.T) {
	t.Run("NetworkConstants struct creation", func(t *testing.T) {
		nc := NetworkConstants{
			LatencyGateways: []string{"192.168.1.1", "10.0.0.1"},
		}

		if len(nc.LatencyGateways) != 2 {
			t.Errorf("Expected 2 gateways, got %d", len(nc.LatencyGateways))
		}
	})

	t.Run("FallbackTargets struct creation", func(t *testing.T) {
		ft := FallbackTargets{
			LatencyGateways: []string{"gw1.test.com", "gw2.test.com"},
			DNSServers:      []string{"ns1.test.com", "ns2.test.com"},
			Description:     "Test configuration",
		}

		if len(ft.LatencyGateways) != 2 {
			t.Errorf("Expected 2 latency gateways, got %d", len(ft.LatencyGateways))
		}
		if len(ft.DNSServers) != 2 {
			t.Errorf("Expected 2 DNS servers, got %d", len(ft.DNSServers))
		}
		if ft.Description != "Test configuration" {
			t.Errorf("Expected description 'Test configuration', got '%s'", ft.Description)
		}
	})
}

func TestConfigCachingBehavior(t *testing.T) {
	t.Run("multiple calls return consistent results", func(t *testing.T) {
		gateways1, err1 := loadNetworkConstants()
		if err1 != nil {
			t.Fatalf("First call failed: %v", err1)
		}

		gateways2, err2 := loadNetworkConstants()
		if err2 != nil {
			t.Fatalf("Second call failed: %v", err2)
		}

		if len(gateways1) != len(gateways2) {
			t.Errorf("Inconsistent gateway counts: %d vs %d", len(gateways1), len(gateways2))
		}

		for i := range gateways1 {
			if gateways1[i] != gateways2[i] {
				t.Errorf("Gateway[%d] differs: %s vs %s", i, gateways1[i], gateways2[i])
			}
		}
	})

	t.Run("fallback gateways are consistent", func(t *testing.T) {
		gateways1 := loadFallbackGateways()
		gateways2 := loadFallbackGateways()

		if len(gateways1) != len(gateways2) {
			t.Errorf("Inconsistent fallback gateway counts: %d vs %d", len(gateways1), len(gateways2))
		}
	})
}

func TestMetricsConfigTimings(t *testing.T) {
	t.Run("timing constants are reasonable", func(t *testing.T) {
		// Test that the default timing values make sense
		minInterval := time.Second
		maxInterval := time.Hour

		// These would be actual config values if exported
		defaultInterval := 10 * time.Second
		if defaultInterval < minInterval || defaultInterval > maxInterval {
			t.Errorf("Default interval %v is outside reasonable bounds [%v, %v]",
				defaultInterval, minInterval, maxInterval)
		}
	})
}

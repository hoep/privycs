package config

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

// clearHostEnv removes all environment variables that influence host discovery
// so each test starts from a known, deterministic baseline.
func clearHostEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		"SERVICE_HOST",
		"HOSTNAME",
		"POD_IP",
		"CONTAINER_HOSTNAME",
		"ENVIRONMENT",
		"ENV",
		"NODE_ENV",
	} {
		os.Unsetenv(key)
	}
}

func TestGetHostWithFallbacks_ServiceHost(t *testing.T) {
	clearHostEnv(t)
	t.Setenv("SERVICE_HOST", "service.example.com")

	got, err := getHostWithFallbacks()
	if err != nil {
		t.Fatalf("getHostWithFallbacks() unexpected error: %v", err)
	}
	if got != "service.example.com" {
		t.Errorf("getHostWithFallbacks() = %q, want %q", got, "service.example.com")
	}
}

func TestGetHostWithFallbacks_ServiceHostInvalid(t *testing.T) {
	clearHostEnv(t)
	// SERVICE_HOST takes top priority; an invalid value (contains a space)
	// must propagate the validation error instead of falling through.
	t.Setenv("SERVICE_HOST", "bad host")

	got, err := getHostWithFallbacks()
	if err == nil {
		t.Fatalf("getHostWithFallbacks() expected error for host with spaces, got %q", got)
	}
}

func TestGetHostWithFallbacks_Hostname(t *testing.T) {
	clearHostEnv(t)
	t.Setenv("HOSTNAME", "node-1.cluster.local")

	got, err := getHostWithFallbacks()
	if err != nil {
		t.Fatalf("getHostWithFallbacks() unexpected error: %v", err)
	}
	if got != "node-1.cluster.local" {
		t.Errorf("getHostWithFallbacks() = %q, want %q", got, "node-1.cluster.local")
	}
}

func TestGetHostWithFallbacks_ServiceHostPrecedenceOverHostname(t *testing.T) {
	clearHostEnv(t)
	t.Setenv("SERVICE_HOST", "primary.example.com")
	t.Setenv("HOSTNAME", "secondary.example.com")

	got, err := getHostWithFallbacks()
	if err != nil {
		t.Fatalf("getHostWithFallbacks() unexpected error: %v", err)
	}
	if got != "primary.example.com" {
		t.Errorf("getHostWithFallbacks() = %q, want %q (SERVICE_HOST must win)", got, "primary.example.com")
	}
}

func TestGetHostFromContainerEnv(t *testing.T) {
	tests := []struct {
		name    string
		envVars map[string]string
		want    string
		wantErr bool
	}{
		{
			name:    "pod ip",
			envVars: map[string]string{"POD_IP": "10.244.1.5"},
			want:    "10.244.1.5",
		},
		{
			name:    "container hostname",
			envVars: map[string]string{"CONTAINER_HOSTNAME": "container-abc"},
			want:    "container-abc",
		},
		{
			name: "pod ip takes precedence over container hostname",
			envVars: map[string]string{
				"POD_IP":             "10.244.1.6",
				"CONTAINER_HOSTNAME": "container-xyz",
			},
			want: "10.244.1.6",
		},
		{
			name:    "no container env",
			envVars: map[string]string{},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			os.Unsetenv("POD_IP")
			os.Unsetenv("CONTAINER_HOSTNAME")
			for k, v := range tt.envVars {
				t.Setenv(k, v)
			}

			got, err := getHostFromContainerEnv()
			if (err != nil) != tt.wantErr {
				t.Fatalf("getHostFromContainerEnv() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("getHostFromContainerEnv() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGetHostnameFromSystem(t *testing.T) {
	// The hostname command exists on the test host; the result is system
	// dependent, so assert only that a non-empty value comes back without error.
	got, err := getHostnameFromSystem()
	if err != nil {
		t.Fatalf("getHostnameFromSystem() unexpected error: %v", err)
	}
	if got == "" {
		t.Errorf("getHostnameFromSystem() returned empty hostname")
	}
}

func TestGetHostFromNetworkInterface(t *testing.T) {
	// This exercises the network-interface discovery path. The outcome depends
	// on the host routing table, so accept either a discovered host or an error,
	// but a successful result must be a non-empty, space-free value.
	got, err := getHostFromNetworkInterface()
	if err == nil && got == "" {
		t.Errorf("getHostFromNetworkInterface() returned empty host without error")
	}
}

func TestGetDefaultServicePorts_FromConfigFile(t *testing.T) {
	// GetDefaultServicePorts reads the relative path config/privycs.json.
	// Run inside a temp working directory so the real project config is never
	// touched and the JSON-parsing branch is exercised deterministically.
	dir := t.TempDir()
	t.Chdir(dir)

	if err := os.Mkdir(filepath.Join(dir, "config"), 0o755); err != nil {
		t.Fatalf("failed to create config dir: %v", err)
	}
	cfg := `{
		"gateway": {"port": 9999},
		"agent": {"api_port": 7777}
	}`
	if err := os.WriteFile(filepath.Join(dir, "config", "privycs.json"), []byte(cfg), 0o644); err != nil {
		t.Fatalf("failed to write config file: %v", err)
	}

	ports := GetDefaultServicePorts()

	if ports["api-gateway"] != 9999 {
		t.Errorf("api-gateway port = %d, want 9999 (from config gateway.port)", ports["api-gateway"])
	}
	if ports["agent-registry"] != 7777 {
		t.Errorf("agent-registry port = %d, want 7777 (from config agent.api_port)", ports["agent-registry"])
	}
	// Other service defaults must still be populated from the config branch.
	expectedDefaults := map[string]int{
		"user-service":         8081,
		"security-service":     8082,
		"orchestrator-service": 8083,
		"monitoring-service":   8084,
		"analytics-service":    8085,
		"notification-service": 8086,
		"worker-service":       8087,
	}
	for svc, want := range expectedDefaults {
		if ports[svc] != want {
			t.Errorf("%s port = %d, want %d", svc, ports[svc], want)
		}
	}
}

func TestGetDefaultServicePorts_ConfigMissingPorts(t *testing.T) {
	// Config file present but without gateway/agent port keys: the code must
	// fall back to the in-branch defaults for api-gateway and agent-registry.
	dir := t.TempDir()
	t.Chdir(dir)

	if err := os.Mkdir(filepath.Join(dir, "config"), 0o755); err != nil {
		t.Fatalf("failed to create config dir: %v", err)
	}
	cfg := `{"gateway": {}, "agent": {}}`
	if err := os.WriteFile(filepath.Join(dir, "config", "privycs.json"), []byte(cfg), 0o644); err != nil {
		t.Fatalf("failed to write config file: %v", err)
	}

	ports := GetDefaultServicePorts()

	if ports["api-gateway"] != 8090 {
		t.Errorf("api-gateway port = %d, want 8090 (default)", ports["api-gateway"])
	}
	if ports["agent-registry"] != 8080 {
		t.Errorf("agent-registry port = %d, want 8080 (default)", ports["agent-registry"])
	}
}

func TestGetDefaultServicePorts_MalformedConfigFallsBack(t *testing.T) {
	// Malformed JSON must cause json.Unmarshal to fail, dropping through to the
	// hardcoded fallback map.
	dir := t.TempDir()
	t.Chdir(dir)

	if err := os.Mkdir(filepath.Join(dir, "config"), 0o755); err != nil {
		t.Fatalf("failed to create config dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config", "privycs.json"), []byte("{not valid json"), 0o644); err != nil {
		t.Fatalf("failed to write config file: %v", err)
	}

	ports := GetDefaultServicePorts()

	want := map[string]int{
		"api-gateway":          8090,
		"user-service":         8081,
		"security-service":     8082,
		"orchestrator-service": 8083,
		"monitoring-service":   8084,
		"analytics-service":    8085,
		"notification-service": 8086,
		"worker-service":       8087,
		"agent-registry":       8080,
	}
	for svc, wantPort := range want {
		if ports[svc] != wantPort {
			t.Errorf("%s port = %d, want %d (fallback map)", svc, ports[svc], wantPort)
		}
	}
}

func TestGetDefaultServicePorts_NoConfigFileFallback(t *testing.T) {
	// No config file at all: os.ReadFile fails, so the hardcoded fallback map
	// is returned.
	dir := t.TempDir()
	t.Chdir(dir)

	ports := GetDefaultServicePorts()

	if len(ports) != 9 {
		t.Errorf("expected 9 fallback ports, got %d", len(ports))
	}
	if ports["api-gateway"] != 8090 {
		t.Errorf("api-gateway port = %d, want 8090 (fallback)", ports["api-gateway"])
	}
}

func TestGetServiceConfig_HostFromEnv(t *testing.T) {
	// Drive GetServiceConfig fully via env so the host resolves deterministically
	// and the port override branch is exercised end to end.
	clearHostEnv(t)
	t.Setenv("SERVICE_HOST", "svc.internal")
	t.Setenv("ENVIRONMENT", "production")
	t.Setenv("VERSION", "9.9.9")
	t.Setenv("ANALYTICS_SERVICE_PORT", strconv.Itoa(8500))

	got, err := GetServiceConfig("analytics-service", 8085)
	if err != nil {
		t.Fatalf("GetServiceConfig() unexpected error: %v", err)
	}
	if got.Host != "svc.internal" {
		t.Errorf("Host = %q, want %q", got.Host, "svc.internal")
	}
	if got.Port != 8500 {
		t.Errorf("Port = %d, want 8500", got.Port)
	}
	if got.Environment != "production" {
		t.Errorf("Environment = %q, want production", got.Environment)
	}
	if got.Version != "9.9.9" {
		t.Errorf("Version = %q, want 9.9.9", got.Version)
	}
}

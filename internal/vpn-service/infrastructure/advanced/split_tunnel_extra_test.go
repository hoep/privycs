package advanced

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// dangerousArg is an argument value that trips the security package's
// dangerous-pattern matcher. It lets us exercise the argument-validation
// error branches of functions that would otherwise shell out, without
// ever executing a real ip/iptables command.
const dangerousArg = "10.0.0.0/8; $(rm -rf /)"

// --- config_loader.go coverage ---

func TestLoadNetworkConfig(t *testing.T) {
	cfg, err := LoadNetworkConfig()
	if err != nil {
		t.Fatalf("LoadNetworkConfig returned error: %v", err)
	}
	if cfg == nil {
		t.Fatal("LoadNetworkConfig returned nil config")
	}
	if cfg.PrivateSubnets["class_a"] == "" {
		t.Error("expected class_a private subnet to be populated")
	}
	if cfg.PublicDNS["google_primary"] == "" {
		t.Error("expected google_primary public DNS to be populated")
	}
	if len(cfg.TestNetworks) == 0 {
		t.Error("expected test networks to be populated")
	}

	// Second call should hit the cached fast-path and return the same pointer.
	cfg2, err := LoadNetworkConfig()
	if err != nil {
		t.Fatalf("second LoadNetworkConfig returned error: %v", err)
	}
	if cfg2 != cfg {
		t.Error("expected cached config pointer to be reused on second call")
	}
}

// TestConfigLoader_NotFoundPath exercises the config-not-found error branches
// of findConfigFile/LoadNetworkConfig and the empty-slice fallbacks of the
// Get* accessors by running with a working directory that has no config file.
// It carefully saves and restores both the working directory and the package
// config cache so other tests are unaffected.
func TestConfigLoader_NotFoundPath(t *testing.T) {
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd failed: %v", err)
	}

	// Snapshot and reset the package-level cache.
	configMutex.Lock()
	savedConfig := networkConfig
	savedLoaded := configLoaded
	networkConfig = nil
	configLoaded = false
	configMutex.Unlock()

	// Restore everything once the test completes.
	t.Cleanup(func() {
		_ = os.Chdir(origWD)
		configMutex.Lock()
		networkConfig = savedConfig
		configLoaded = savedLoaded
		configMutex.Unlock()
	})

	// A directory with no project config above it.
	tmp := t.TempDir()
	if err := os.Chdir(tmp); err != nil {
		t.Fatalf("chdir to tmp failed: %v", err)
	}

	if path := findConfigFile(); path != "" {
		t.Errorf("expected empty path when no config exists, got %q", path)
	}

	if _, err := LoadNetworkConfig(); err == nil {
		t.Error("expected error when config file not found")
	}

	// Accessors must degrade to empty slices/maps, not panic.
	if got := GetPrivateSubnets(); len(got) != 0 {
		t.Errorf("expected empty private subnets on missing config, got %v", got)
	}
	if got := GetLocalNetworks(); len(got) != 0 {
		t.Errorf("expected empty local networks on missing config, got %v", got)
	}
	if got := GetPublicDNSServers(); len(got) != 0 {
		t.Errorf("expected empty public DNS on missing config, got %v", got)
	}
	if got := GetTestNetworkConfig(); len(got) != 0 {
		t.Errorf("expected empty test network config on missing config, got %v", got)
	}
}

// TestLoadNetworkConfig_InvalidJSON points the loader at a config directory
// containing malformed JSON, exercising the json.Unmarshal error branch.
func TestLoadNetworkConfig_InvalidJSON(t *testing.T) {
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd failed: %v", err)
	}

	configMutex.Lock()
	savedConfig := networkConfig
	savedLoaded := configLoaded
	networkConfig = nil
	configLoaded = false
	configMutex.Unlock()

	t.Cleanup(func() {
		_ = os.Chdir(origWD)
		configMutex.Lock()
		networkConfig = savedConfig
		configLoaded = savedLoaded
		configMutex.Unlock()
	})

	tmp := t.TempDir()
	cfgDir := filepath.Join(tmp, "config")
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatalf("mkdir config failed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(cfgDir, "network-constants.json"), []byte("{ not valid json"), 0o600); err != nil {
		t.Fatalf("write config failed: %v", err)
	}
	if err := os.Chdir(tmp); err != nil {
		t.Fatalf("chdir failed: %v", err)
	}

	if _, err := LoadNetworkConfig(); err == nil {
		t.Error("expected parse error for malformed JSON config")
	} else if !strings.Contains(err.Error(), "parse network config") {
		t.Errorf("expected parse error, got: %v", err)
	}
}

func TestFindConfigFile(t *testing.T) {
	path := findConfigFile()
	if path == "" {
		t.Fatal("findConfigFile returned empty path; config/network-constants.json not found")
	}
	if !strings.HasSuffix(path, "network-constants.json") {
		t.Errorf("expected config path to end with network-constants.json, got %q", path)
	}
}

func TestGetPrivateSubnets(t *testing.T) {
	subnets := GetPrivateSubnets()
	if len(subnets) != 3 {
		t.Fatalf("expected 3 private subnets, got %d", len(subnets))
	}
	for i, s := range subnets {
		if !strings.Contains(s, "/") {
			t.Errorf("private subnet %d is not CIDR: %q", i, s)
		}
	}
}

func TestGetLocalNetworks(t *testing.T) {
	nets := GetLocalNetworks()
	if len(nets) != 4 {
		t.Fatalf("expected 4 local networks (incl. link-local), got %d", len(nets))
	}
	// Link-local must be the 4th entry.
	if !strings.HasPrefix(nets[3], "169.254.") {
		t.Errorf("expected 4th local network to be link-local 169.254.x, got %q", nets[3])
	}
}

func TestGetPublicDNSServers(t *testing.T) {
	dns := GetPublicDNSServers()
	if len(dns) != 3 {
		t.Fatalf("expected 3 public DNS servers, got %d", len(dns))
	}
	for i, d := range dns {
		if d == "" {
			t.Errorf("public DNS server %d is empty", i)
		}
	}
}

func TestGetTestNetworkConfig(t *testing.T) {
	cfg := GetTestNetworkConfig()
	if len(cfg) == 0 {
		t.Fatal("expected non-empty test network config")
	}
	if cfg["vpn_gateway"] == "" {
		t.Error("expected vpn_gateway to be present in test network config")
	}
}

// --- getInterfaceDetails coverage (no exec, uses net package) ---

func TestGetInterfaceDetails_Loopback(t *testing.T) {
	stm := NewSplitTunnelManager()

	iface, err := stm.getInterfaceDetails("lo")
	if err != nil {
		t.Fatalf("getInterfaceDetails(lo) failed: %v", err)
	}
	if iface.Name != "lo" {
		t.Errorf("expected name 'lo', got %q", iface.Name)
	}
	// Loopback is not wg*/tun*/tap*, so it must classify as physical.
	if iface.Type != "physical" {
		t.Errorf("expected loopback type 'physical', got %q", iface.Type)
	}
	if !iface.Enabled {
		t.Error("expected interface to be enabled")
	}
	// Loopback always has 127.0.0.1.
	if iface.IPAddress != "127.0.0.1" {
		t.Errorf("expected loopback IP 127.0.0.1, got %q", iface.IPAddress)
	}
	if iface.Subnet == "" {
		t.Error("expected loopback subnet to be populated")
	}
}

func TestGetInterfaceDetails_NotFound(t *testing.T) {
	stm := NewSplitTunnelManager()

	_, err := stm.getInterfaceDetails("nonexistent-iface-xyz")
	if err == nil {
		t.Fatal("expected error for non-existent interface")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("expected 'not found' in error, got: %v", err)
	}
}

// --- EnableSplitTunnel: valid mode accepted, then fails on interface lookup ---

func TestEnableSplitTunnel_ValidModesReachInterfaceLookup(t *testing.T) {
	ctx := context.Background()

	for _, mode := range []string{"inclusive", "exclusive", "intelligent"} {
		t.Run(mode, func(t *testing.T) {
			stm := NewSplitTunnelManager()
			policy := &SplitTunnelPolicy{Mode: mode, Enabled: true}

			// A non-existent VPN interface makes getInterfaceDetails fail
			// before any ip/iptables command runs. This proves the mode
			// passed validation and execution reached the interface lookup.
			err := stm.EnableSplitTunnel(ctx, "nonexistent-iface-xyz", policy)
			if err == nil {
				t.Fatal("expected error from interface lookup")
			}
			if !strings.Contains(err.Error(), "failed to get VPN interface details") {
				t.Errorf("expected VPN interface details error for mode %s, got: %v", mode, err)
			}
		})
	}
}

// --- addRoute argument construction + validation error branch ---

func TestAddRoute_ArgumentValidationFails(t *testing.T) {
	stm := NewSplitTunnelManager()
	ctx := context.Background()

	tests := []struct {
		name  string
		route *RouteConfig
	}{
		{
			name: "dangerous destination",
			route: &RouteConfig{
				Destination: dangerousArg,
				Interface:   "eth0",
				Table:       "main",
			},
		},
		{
			// Minimal route: empty gateway/interface, "main" table, zero metric.
			// All optional-argument clauses are skipped, so only the destination
			// is built, and validation rejects it.
			name: "dangerous destination only",
			route: &RouteConfig{
				Destination: dangerousArg,
				Table:       "main",
			},
		},
		{
			name: "dangerous gateway with via clause",
			route: &RouteConfig{
				Destination: "10.0.0.0/8",
				Gateway:     dangerousArg,
				Interface:   "eth0",
				Table:       "200",
				Metric:      50,
			},
		},
		{
			// Clean destination/gateway/interface plus a positive metric, but a
			// dangerous table value. This exercises the full optional-argument
			// construction (via, dev, table, metric) before validation rejects it.
			name: "dangerous table after metric construction",
			route: &RouteConfig{
				Destination: "10.0.0.0/8",
				Gateway:     "10.0.0.1",
				Interface:   "eth0",
				Metric:      100,
				Table:       "200" + dangerousArg,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := stm.addRoute(ctx, tt.route)
			if err == nil {
				t.Fatal("expected argument validation to fail")
			}
			if !strings.Contains(err.Error(), "argument validation failed for route") {
				t.Errorf("expected argument-validation error, got: %v", err)
			}
		})
	}
}

// --- createRoutingTable is a benign no-op stub ---

func TestCreateRoutingTable(t *testing.T) {
	stm := NewSplitTunnelManager()
	if err := stm.createRoutingTable(context.Background()); err != nil {
		t.Errorf("createRoutingTable should be a no-op returning nil, got: %v", err)
	}
}

// --- removeRoutingRules / removeIptablesRules skip invalid entries safely ---

func TestRemoveRoutingRules_SkipsDangerousArgs(t *testing.T) {
	stm := NewSplitTunnelManager()

	// Seed an ip rule whose tokens trip argument validation, and a route
	// whose destination does the same. Both must be skipped (logged warning)
	// without ever running a command, and the function returns nil.
	stm.ipRouteRules = []string{dangerousArg}
	stm.routes = map[string]*RouteConfig{
		dangerousArg: {Destination: dangerousArg, Table: "200"},
	}

	if err := stm.removeRoutingRules(context.Background()); err != nil {
		t.Errorf("removeRoutingRules should swallow per-rule errors and return nil, got: %v", err)
	}
}

func TestRemoveIptablesRules_SkipsDangerousArgs(t *testing.T) {
	stm := NewSplitTunnelManager()

	stm.iptablesRules = []string{dangerousArg}

	if err := stm.removeIptablesRules(context.Background()); err != nil {
		t.Errorf("removeIptablesRules should swallow per-rule errors and return nil, got: %v", err)
	}
}

// --- isInSubnetList additional edge cases ---

func TestIsInSubnetList_EdgeCases(t *testing.T) {
	stm := NewSplitTunnelManager()

	tests := []struct {
		name   string
		subnet string
		list   []string
		want   bool
	}{
		{"present", "10.0.0.0/8", []string{"172.16.0.0/12", "10.0.0.0/8"}, true},
		{"absent", "192.168.0.0/16", []string{"10.0.0.0/8"}, false},
		{"nil list", "10.0.0.0/8", nil, false},
		{"empty subnet not in list", "", []string{"10.0.0.0/8"}, false},
		{"empty subnet in list", "", []string{""}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := stm.isInSubnetList(tt.subnet, tt.list); got != tt.want {
				t.Errorf("isInSubnetList(%q, %v) = %v, want %v", tt.subnet, tt.list, got, tt.want)
			}
		})
	}
}

// --- DisableSplitTunnel clears populated state ---

func TestDisableSplitTunnel_ClearsPopulatedState(t *testing.T) {
	stm := NewSplitTunnelManager()
	ctx := context.Background()

	// Populate state. Use dangerous tokens so the per-rule removal commands
	// are skipped during validation rather than executed.
	stm.interfaces["wg0"] = &TunnelInterface{Name: "wg0", Type: "wireguard"}
	stm.interfaces["eth0"] = &TunnelInterface{Name: "eth0", Type: "physical"}
	stm.routes = map[string]*RouteConfig{
		dangerousArg: {Destination: dangerousArg, Table: "200"},
	}
	stm.iptablesRules = []string{dangerousArg}
	stm.ipRouteRules = []string{dangerousArg}

	if err := stm.DisableSplitTunnel(ctx, "wg0"); err != nil {
		t.Fatalf("DisableSplitTunnel returned error: %v", err)
	}

	if _, exists := stm.interfaces["wg0"]; exists {
		t.Error("expected wg0 interface to be deleted")
	}
	if len(stm.routes) != 0 {
		t.Errorf("expected routes cleared, got %d", len(stm.routes))
	}
	if len(stm.iptablesRules) != 0 {
		t.Errorf("expected iptables rules cleared, got %d", len(stm.iptablesRules))
	}
	if len(stm.ipRouteRules) != 0 {
		t.Errorf("expected ip route rules cleared, got %d", len(stm.ipRouteRules))
	}
}

// --- apply* mode internals (validation-error branch, no real exec) ---

func TestApplyInclusiveMode_DefaultRouteArgValidationFails(t *testing.T) {
	stm := NewSplitTunnelManager()
	ctx := context.Background()

	vpn := &TunnelInterface{Name: "wg0", Gateway: "10.8.0.1"}
	// A dangerous default-gateway value makes the default-route argument
	// validation fail before any `ip route add` command is executed.
	def := &TunnelInterface{Name: "eth0", Gateway: dangerousArg}

	err := stm.applyInclusiveMode(ctx, vpn, def, &SplitTunnelPolicy{Mode: "inclusive"})
	if err == nil {
		t.Fatal("expected default-route argument validation to fail")
	}
	if !strings.Contains(err.Error(), "argument validation failed for default route") {
		t.Errorf("expected default-route validation error, got: %v", err)
	}
}

func TestApplyExclusiveMode_BypassRouteFails(t *testing.T) {
	stm := NewSplitTunnelManager()
	ctx := context.Background()

	vpn := &TunnelInterface{Name: "wg0", Gateway: "10.8.0.1"}
	def := &TunnelInterface{Name: "eth0", Gateway: "10.0.0.1"}
	policy := &SplitTunnelPolicy{
		Mode:          "exclusive",
		BypassSubnets: []string{dangerousArg},
	}

	err := stm.applyExclusiveMode(ctx, vpn, def, policy)
	if err == nil {
		t.Fatal("expected bypass-route addition to fail")
	}
	if !strings.Contains(err.Error(), "failed to add bypass route") {
		t.Errorf("expected bypass-route error, got: %v", err)
	}
}

func TestApplyIntelligentMode_AppendsLocalNetworksThenFails(t *testing.T) {
	stm := NewSplitTunnelManager()
	ctx := context.Background()

	vpn := &TunnelInterface{Name: "wg0", Gateway: "10.8.0.1"}
	def := &TunnelInterface{Name: "eth0", Gateway: "10.0.0.1"}
	// A leading dangerous bypass subnet is processed first by the addRoute
	// loop, so execution fails after the local-network append loop has run.
	policy := &SplitTunnelPolicy{
		Mode:          "intelligent",
		BypassSubnets: []string{dangerousArg},
	}

	err := stm.applyIntelligentMode(ctx, vpn, def, policy)
	if err == nil {
		t.Fatal("expected intelligent mode to fail in exclusive sub-path")
	}
	// The intelligent mode must have appended the four RFC1918/link-local
	// networks (skipping any already in ForceSubnets) before failing.
	if len(policy.BypassSubnets) != 5 {
		t.Errorf("expected 5 bypass subnets (1 original + 4 local), got %d: %v",
			len(policy.BypassSubnets), policy.BypassSubnets)
	}
}

func TestApplyIntelligentMode_SkipsForcedLocalNetwork(t *testing.T) {
	stm := NewSplitTunnelManager()
	ctx := context.Background()

	vpn := &TunnelInterface{Name: "wg0", Gateway: "10.8.0.1"}
	def := &TunnelInterface{Name: "eth0", Gateway: "10.0.0.1"}

	local := GetLocalNetworks()
	if len(local) == 0 {
		t.Skip("local networks unavailable")
	}
	// Force the first local network so it is NOT added to bypass; the
	// dangerous entry then aborts execution before any command runs.
	policy := &SplitTunnelPolicy{
		Mode:          "intelligent",
		ForceSubnets:  []string{local[0]},
		BypassSubnets: []string{dangerousArg},
	}

	err := stm.applyIntelligentMode(ctx, vpn, def, policy)
	if err == nil {
		t.Fatal("expected intelligent mode to fail")
	}
	// One forced local network is skipped, so 1 original + 3 appended = 4.
	if len(policy.BypassSubnets) != len(local) {
		t.Errorf("expected %d bypass subnets (forced local skipped), got %d",
			len(local), len(policy.BypassSubnets))
	}
}

// --- configureDNS / configureSplitDNS branches ---

func TestConfigureDNS_AllModes(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name      string
		policy    *SplitTunnelPolicy
		wantErr   bool
		errSubstr string
	}{
		{
			name:      "vpn mode dangerous dns",
			policy:    &SplitTunnelPolicy{DNSMode: "vpn", VPNDNS: []string{dangerousArg}},
			wantErr:   true,
			errSubstr: "argument validation failed for DNS VPN rule",
		},
		{
			name:      "local mode dangerous dns",
			policy:    &SplitTunnelPolicy{DNSMode: "local", LocalDNS: []string{dangerousArg}},
			wantErr:   true,
			errSubstr: "argument validation failed for DNS local rule",
		},
		{
			name: "split mode dangerous dns",
			policy: &SplitTunnelPolicy{
				DNSMode:      "split",
				VPNDNS:       []string{dangerousArg},
				ForceSubnets: []string{"10.0.0.0/8"},
			},
			wantErr:   true,
			errSubstr: "argument validation failed for split DNS rule",
		},
		{
			name:    "empty mode is a no-op",
			policy:  &SplitTunnelPolicy{DNSMode: ""},
			wantErr: false,
		},
		{
			name:    "vpn mode no servers is a no-op",
			policy:  &SplitTunnelPolicy{DNSMode: "vpn"},
			wantErr: false,
		},
		{
			name: "split mode no servers is a no-op",
			policy: &SplitTunnelPolicy{
				DNSMode:      "split",
				ForceSubnets: []string{"10.0.0.0/8"},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stm := NewSplitTunnelManager()
			err := stm.configureDNS(ctx, tt.policy)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if !strings.Contains(err.Error(), tt.errSubstr) {
					t.Errorf("expected error containing %q, got: %v", tt.errSubstr, err)
				}
				return
			}
			if err != nil {
				t.Errorf("expected no error, got: %v", err)
			}
		})
	}
}

func TestConfigureSplitDNS_Direct(t *testing.T) {
	ctx := context.Background()

	// No VPN DNS servers: the nested loop body never runs, returns nil.
	stm := NewSplitTunnelManager()
	if err := stm.configureSplitDNS(ctx, &SplitTunnelPolicy{
		ForceSubnets: []string{"10.0.0.0/8"},
	}); err != nil {
		t.Errorf("expected no-op nil for empty VPNDNS, got: %v", err)
	}

	// Dangerous DNS entry with multiple force subnets: the rule for the first
	// (subnet, dns) pair trips argument validation before any command runs.
	stm2 := NewSplitTunnelManager()
	err := stm2.configureSplitDNS(ctx, &SplitTunnelPolicy{
		VPNDNS:       []string{dangerousArg},
		ForceSubnets: []string{"10.0.0.0/8", "172.16.0.0/12"},
	})
	if err == nil {
		t.Fatal("expected split DNS argument validation to fail")
	}
	if !strings.Contains(err.Error(), "argument validation failed for split DNS rule") {
		t.Errorf("expected split DNS validation error, got: %v", err)
	}
}

// --- configureApplicationRouting (mkdir/tee path, no ip/iptables executed) ---

func TestConfigureApplicationRouting_FailsWritingClassID(t *testing.T) {
	stm := NewSplitTunnelManager()
	ctx := context.Background()

	// As a non-root test process, creating the net_cls cgroup is only a
	// warning, and writing the classid file via `tee` fails. The function
	// therefore returns the cgroup-classid error and never reaches the
	// iptables command. No ip/iptables command is executed.
	err := stm.configureApplicationRouting(ctx, &SplitTunnelPolicy{
		ForceApps: []string{"firefox", "chrome"},
	})
	if err == nil {
		t.Skip("running as root: cgroup classid write unexpectedly succeeded; skipping negative assertion")
	}
	if !strings.Contains(err.Error(), "cgroup class ID") {
		t.Errorf("expected cgroup class ID error, got: %v", err)
	}
	// No iptables rule should have been recorded since we failed before that step.
	if len(stm.iptablesRules) != 0 {
		t.Errorf("expected no iptables rules recorded, got %d", len(stm.iptablesRules))
	}
}

// --- GetStatus reflects populated interface/route counts ---

func TestGetStatus_Populated(t *testing.T) {
	stm := NewSplitTunnelManager()
	stm.interfaces["wg0"] = &TunnelInterface{Name: "wg0"}
	stm.iptablesRules = []string{"rule-a", "rule-b"}
	stm.ipRouteRules = []string{"iprule-a"}

	status := stm.GetStatus()

	if enabled, ok := status["enabled"].(bool); !ok || !enabled {
		t.Error("expected enabled=true when interfaces present")
	}
	if n, ok := status["iptables_rules"].(int); !ok || n != 2 {
		t.Errorf("expected iptables_rules=2, got %v", status["iptables_rules"])
	}
	if n, ok := status["ip_rules"].(int); !ok || n != 1 {
		t.Errorf("expected ip_rules=1, got %v", status["ip_rules"])
	}
}

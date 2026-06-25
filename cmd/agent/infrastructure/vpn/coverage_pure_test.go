package vpn

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// --- agent_vpn_manager_stats.go pure parsers ---

func TestIsHandshakeActive(t *testing.T) {
	avm := &AgentVPNManager{}

	cases := []struct {
		name string
		in   string
		want bool
	}{
		{"now", "now", true},
		{"seconds ago", "42 seconds ago", true},
		{"single second ago", "1 second ago", true},
		{"one minute ago active", "1 minute ago", true},
		{"five minutes ago active", "5 minutes ago", true},
		{"six minutes ago inactive", "6 minutes ago", false},
		{"hours ago inactive", "2 hours ago", false},
		{"days ago inactive", "3 days ago", false},
		{"empty inactive", "", false},
		{"unparseable minute count", "many minutes ago", false},
		{"mixed case still active", "10 Seconds Ago", true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := avm.isHandshakeActive(c.in); got != c.want {
				t.Errorf("isHandshakeActive(%q) = %v, want %v", c.in, got, c.want)
			}
		})
	}
}

func TestParseDataSize(t *testing.T) {
	avm := &AgentVPNManager{}

	cases := []struct {
		name string
		in   string
		want int64
	}{
		{"bytes", "512 B received", 512},
		{"kib", "1 KiB sent", 1024},
		{"mib", "2 MiB received", 2 * 1024 * 1024},
		{"gib", "1 GiB sent", 1024 * 1024 * 1024},
		{"kb decimal", "1 kB received", 1000},
		{"mb decimal", "1 MB sent", 1000 * 1000},
		{"gb decimal", "1 GB received", 1000 * 1000 * 1000},
		{"fractional mib", "1.5 MiB received", int64(1.5 * float64(1024*1024))},
		{"unknown unit", "10 XiB received", 0},
		{"missing unit", "10 received", 0},
		{"non numeric", "abc MiB received", 0},
		{"empty", "", 0},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := avm.parseDataSize(c.in); got != c.want {
				t.Errorf("parseDataSize(%q) = %d, want %d", c.in, got, c.want)
			}
		})
	}
}

func TestParseTransferLine(t *testing.T) {
	avm := &AgentVPNManager{}

	t.Run("both received and sent", func(t *testing.T) {
		rx, tx := avm.parseTransferLine("1.47 MiB received, 1.34 MiB sent")
		mib := float64(1024 * 1024)
		rxVal := 1.47
		txVal := 1.34
		wantRx := int64(rxVal * mib)
		wantTx := int64(txVal * mib)
		if rx != wantRx {
			t.Errorf("rx = %d, want %d", rx, wantRx)
		}
		if tx != wantTx {
			t.Errorf("tx = %d, want %d", tx, wantTx)
		}
	})

	t.Run("only received", func(t *testing.T) {
		rx, tx := avm.parseTransferLine("100 B received")
		if rx != 100 {
			t.Errorf("rx = %d, want 100", rx)
		}
		if tx != 0 {
			t.Errorf("tx = %d, want 0", tx)
		}
	})

	t.Run("empty", func(t *testing.T) {
		rx, tx := avm.parseTransferLine("")
		if rx != 0 || tx != 0 {
			t.Errorf("expected 0,0 got %d,%d", rx, tx)
		}
	})
}

// --- gateway_discovery.go pure parsers ---

func TestParseSubnetBase(t *testing.T) {
	ws := &MetricsWebSocketService{}

	cases := []struct {
		name string
		in   string
		want string
	}{
		{"valid /24", "10.100.10.0/24", "10.100.10"},
		{"valid host normalized", "192.168.1.50/24", "192.168.1"},
		{"no slash", "10.0.0.1", ""},
		{"invalid cidr", "not-a-cidr/24", ""},
		{"ipv6 not four octets", "fd00::/64", ""},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := ws.parseSubnetBase(c.in); got != c.want {
				t.Errorf("parseSubnetBase(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}

func TestParsePingLatency(t *testing.T) {
	ws := &MetricsWebSocketService{}

	t.Run("extracts latency", func(t *testing.T) {
		out := []byte("PING 10.0.0.1: 56 data bytes\n64 bytes from 10.0.0.1: icmp_seq=0 ttl=64 time=1.234 ms\n")
		got := ws.parsePingLatency(out)
		if got != 1.234 {
			t.Errorf("got %v, want 1.234", got)
		}
	})

	t.Run("no time field returns zero", func(t *testing.T) {
		out := []byte("PING 10.0.0.1: 56 data bytes\nrequest timeout\n")
		if got := ws.parsePingLatency(out); got != 0 {
			t.Errorf("got %v, want 0", got)
		}
	})

	t.Run("empty input returns zero", func(t *testing.T) {
		if got := ws.parsePingLatency([]byte("")); got != 0 {
			t.Errorf("got %v, want 0", got)
		}
	})
}

func TestFilterNetworkRanges(t *testing.T) {
	ws := &MetricsWebSocketService{}

	cases := []struct {
		name string
		in   string
		want []string
	}{
		{"keeps subnets drops /32", "10.0.0.0/24, 192.168.1.5/32", []string{"10.0.0.0/24"}},
		{"multiple subnets", "10.0.0.0/24, 172.16.0.0/16", []string{"10.0.0.0/24", "172.16.0.0/16"}},
		{"all /32 dropped", "1.1.1.1/32, 2.2.2.2/32", nil},
		{"no cidr dropped", "1.1.1.1, 2.2.2.2", nil},
		{"empty", "", nil},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := ws.filterNetworkRanges(c.in)
			if len(got) != len(c.want) {
				t.Fatalf("filterNetworkRanges(%q) = %v, want %v", c.in, got, c.want)
			}
			for i := range got {
				if got[i] != c.want[i] {
					t.Errorf("index %d: got %q want %q", i, got[i], c.want[i])
				}
			}
		})
	}
}

func TestParseRoutingSubnets(t *testing.T) {
	ws := &MetricsWebSocketService{}

	t.Run("parses allowed ips into subnets", func(t *testing.T) {
		out := []byte("interface: wg0\n  peer: ABC\n  allowed ips: 10.8.0.0/24, 10.9.0.5/32\n")
		got := ws.parseRoutingSubnets(out)
		if len(got) != 1 || got[0] != "10.8.0.0/24" {
			t.Errorf("got %v, want [10.8.0.0/24]", got)
		}
	})

	t.Run("no allowed ips returns empty", func(t *testing.T) {
		out := []byte("interface: wg0\n  peer: ABC\n")
		if got := ws.parseRoutingSubnets(out); len(got) != 0 {
			t.Errorf("got %v, want empty", got)
		}
	})
}

func TestShouldProcessSubnet(t *testing.T) {
	ws := &MetricsWebSocketService{}
	if ws.shouldProcessSubnet("10.0.0.1/32") {
		t.Error("expected /32 to be skipped")
	}
	if !ws.shouldProcessSubnet("10.0.0.0/24") {
		t.Error("expected /24 to be processed")
	}
}

func TestShouldValidateCache(t *testing.T) {
	ws := &MetricsWebSocketService{}
	now := time.Now()
	key := "iface-not-seen-before:10.0.0.0/24"

	// No prior check recorded -> must validate.
	if !ws.shouldValidateCache(key, now) {
		t.Error("expected validation needed when no prior check exists")
	}

	// Recent check (well within interval) -> no validation.
	recentKey := "iface-recent:10.0.0.0/24"
	lastGatewayCheck[recentKey] = now
	if ws.shouldValidateCache(recentKey, now.Add(time.Second)) {
		t.Error("expected no validation needed within interval")
	}
	delete(lastGatewayCheck, recentKey)

	// Stale check (beyond interval) -> validate.
	staleKey := "iface-stale:10.0.0.0/24"
	lastGatewayCheck[staleKey] = now.Add(-10 * time.Minute)
	if !ws.shouldValidateCache(staleKey, now) {
		t.Error("expected validation needed when interval exceeded")
	}
	delete(lastGatewayCheck, staleKey)
}

func TestBuildGatewayCandidates(t *testing.T) {
	ws := &MetricsWebSocketService{}
	candidates := ws.buildGatewayCandidates("10.0.0")
	if len(candidates) == 0 {
		t.Fatal("expected at least one candidate")
	}
	for _, c := range candidates {
		if !strings.HasPrefix(c, "10.0.0.") {
			t.Errorf("candidate %q does not use provided base", c)
		}
	}
}

func TestGatewayDBFunctionsNilDB(t *testing.T) {
	ws := &MetricsWebSocketService{db: nil, agentID: "agent-x"}

	if got := ws.getCachedGateway("wg0", "10.0.0.0/24"); got != "" {
		t.Errorf("getCachedGateway with nil db = %q, want empty", got)
	}

	// These must be no-ops (no panic) when db is nil.
	ws.cacheGateway("wg0", "10.0.0.0/24", "10.0.0.1")
	ws.updateGatewayStats("wg0", "10.0.0.0/24", "10.0.0.1", 5, true)
}

// --- config_loader.go ---

func TestGetDefaultGatewayConfig(t *testing.T) {
	cl := NewConfigLoader()
	cfg := cl.getDefaultGatewayConfig()
	if len(cfg.GatewayCandidates.StandardIPs) == 0 {
		t.Error("expected default standard IPs")
	}
	if cfg.PingConfig.Command != "ping" {
		t.Errorf("expected ping command, got %q", cfg.PingConfig.Command)
	}
	if cfg.GatewayCandidates.CacheIntervalMins != 5 {
		t.Errorf("expected default cache interval 5, got %d", cfg.GatewayCandidates.CacheIntervalMins)
	}
}

func TestGetCacheInterval(t *testing.T) {
	cfg := &GatewayConfig{}
	cfg.GatewayCandidates.CacheIntervalMins = 7
	if got := cfg.GetCacheInterval(); got != 7*time.Minute {
		t.Errorf("GetCacheInterval = %v, want %v", got, 7*time.Minute)
	}
}

func TestLoadGatewayConfigDefaultWhenMissing(t *testing.T) {
	cl := &ConfigLoader{configPath: t.TempDir()}
	cfg, err := cl.LoadGatewayConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Missing file -> default config returned.
	if cfg.PingConfig.Command != "ping" {
		t.Errorf("expected default config when file missing, got command %q", cfg.PingConfig.Command)
	}
}

func TestLoadGatewayConfigFromFile(t *testing.T) {
	dir := t.TempDir()
	cfg := GatewayConfig{}
	cfg.GatewayCandidates.StandardIPs = []string{".5"}
	cfg.GatewayCandidates.CacheIntervalMins = 11
	cfg.PingConfig.Command = "ping"
	cfg.PingConfig.TimeoutSeconds = 3
	data, _ := json.Marshal(cfg)
	if err := os.WriteFile(filepath.Join(dir, "gateway_config.json"), data, 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}

	cl := &ConfigLoader{configPath: dir}
	got, err := cl.LoadGatewayConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.GatewayCandidates.CacheIntervalMins != 11 {
		t.Errorf("got interval %d, want 11", got.GatewayCandidates.CacheIntervalMins)
	}
}

func TestLoadGatewayConfigInvalidJSON(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "gateway_config.json"), []byte("{not-json"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	cl := &ConfigLoader{configPath: dir}
	got, err := cl.LoadGatewayConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Invalid JSON -> falls back to default config.
	if got.PingConfig.Command != "ping" {
		t.Errorf("expected default fallback on invalid JSON, got command %q", got.PingConfig.Command)
	}
}

func TestLoadFallbackTargetsDefaultWhenMissing(t *testing.T) {
	cl := &ConfigLoader{configPath: t.TempDir()}
	targets, err := cl.LoadFallbackTargets()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(targets) != 2 || targets[0] != "8.8.8.8" || targets[1] != "1.1.1.1" {
		t.Errorf("expected default DNS servers, got %v", targets)
	}
}

func TestLoadFallbackTargetsFromFile(t *testing.T) {
	dir := t.TempDir()
	ft := FallbackTargets{DNSServers: []string{"9.9.9.9"}}
	data, _ := json.Marshal(ft)
	if err := os.WriteFile(filepath.Join(dir, "fallback_targets.json"), data, 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	cl := &ConfigLoader{configPath: dir}
	targets, err := cl.LoadFallbackTargets()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(targets) != 1 || targets[0] != "9.9.9.9" {
		t.Errorf("got %v, want [9.9.9.9]", targets)
	}
}

func TestLoadFallbackTargetsInvalidJSON(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "fallback_targets.json"), []byte("{bad"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	cl := &ConfigLoader{configPath: dir}
	targets, err := cl.LoadFallbackTargets()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(targets) != 2 || targets[0] != "8.8.8.8" {
		t.Errorf("expected default fallback on invalid JSON, got %v", targets)
	}
}

// --- remote_deployment_engine.go step builders ---

func TestCreateStep(t *testing.T) {
	s := createStep("validate", "Validate request")
	if s.Name != "validate" || s.Description != "Validate request" {
		t.Errorf("unexpected step fields: %+v", s)
	}
	if s.Status != "pending" || s.Progress != 0 {
		t.Errorf("expected pending/0, got %s/%d", s.Status, s.Progress)
	}
}

func TestGetInitialAndFinalSteps(t *testing.T) {
	initial := getInitialSteps()
	if len(initial) != 2 || initial[0].Name != "validate" || initial[1].Name != "prepare" {
		t.Errorf("unexpected initial steps: %+v", initial)
	}
	final := getFinalSteps()
	if len(final) != 2 || final[0].Name != "verify" || final[1].Name != "finalize" {
		t.Errorf("unexpected final steps: %+v", final)
	}
}

func TestGetVPNSteps(t *testing.T) {
	cases := []struct {
		vpnType string
		count   int
	}{
		{"wireguard", 1},
		{"openvpn", 1},
		{"both", 2},
		{"unknown", 0},
		{"", 0},
	}
	for _, c := range cases {
		t.Run(c.vpnType, func(t *testing.T) {
			if got := getVPNSteps(c.vpnType); len(got) != c.count {
				t.Errorf("getVPNSteps(%q) returned %d steps, want %d", c.vpnType, len(got), c.count)
			}
		})
	}
}

func TestGetFeatureSteps(t *testing.T) {
	steps := getFeatureSteps([]string{"split_tunnel", "performance"})
	if len(steps) != 2 {
		t.Fatalf("expected 2 steps, got %d", len(steps))
	}
	if steps[0].Name != "split_tunnel" || !strings.Contains(steps[0].Description, "split_tunnel") {
		t.Errorf("unexpected feature step: %+v", steps[0])
	}
	if got := getFeatureSteps(nil); len(got) != 0 {
		t.Errorf("expected 0 steps for nil features, got %d", len(got))
	}
}

func TestCreateDeploymentSteps(t *testing.T) {
	rds := NewRemoteDeploymentService(&AgentVPNManager{}, 0)
	req := &RemoteDeploymentRequest{VPNType: "both", Features: []string{"performance"}}
	steps := rds.createDeploymentSteps(req)
	// 2 initial + 2 vpn (both) + 1 feature + 2 final = 7
	if len(steps) != 7 {
		t.Errorf("expected 7 steps, got %d: %+v", len(steps), steps)
	}
}

func TestGenerateDeploymentID(t *testing.T) {
	a := generateDeploymentID()
	b := generateDeploymentID()
	if !strings.HasPrefix(a, "deploy-") {
		t.Errorf("expected deploy- prefix, got %q", a)
	}
	if a == b {
		t.Error("expected unique deployment IDs")
	}
}

func TestGenerateAuthToken(t *testing.T) {
	tok := generateAuthToken()
	if tok == "" {
		t.Fatal("expected non-empty token")
	}
	if !strings.HasPrefix(tok, "token-") {
		t.Errorf("expected token- prefix, got %q", tok)
	}
}

func TestUpdateDeploymentMutators(t *testing.T) {
	rds := NewRemoteDeploymentService(&AgentVPNManager{}, 0)
	id := "dep-1"
	rds.deployments[id] = &DeploymentTracker{
		ID:       id,
		Status:   &TrackerStatus{State: "pending"},
		Progress: &TrackerProgress{},
	}

	rds.updateDeploymentStatus(id, "deploying", 10)
	if rds.deployments[id].Status.State != "deploying" || rds.deployments[id].Progress.Percent != 10 {
		t.Error("updateDeploymentStatus did not apply state/progress")
	}

	rds.updateDeploymentProgress(id, 55)
	if rds.deployments[id].Progress.Percent != 55 {
		t.Error("updateDeploymentProgress did not apply percent")
	}

	rds.updateDeploymentError(id, "boom")
	if rds.deployments[id].Status.Error != "boom" {
		t.Error("updateDeploymentError did not apply error")
	}

	// Terminal state must set EndTime.
	rds.updateDeploymentStatus(id, "deployed", 100)
	if rds.deployments[id].Status.EndTime == nil {
		t.Error("expected EndTime to be set on terminal state")
	}

	// Unknown deployment id must be a safe no-op.
	rds.updateDeploymentStatus("missing", "deploying", 1)
	rds.updateDeploymentProgress("missing", 1)
	rds.updateDeploymentError("missing", "x")
}

// --- remote_deployment_handlers.go HTTP handlers ---

func decodeResponse(t *testing.T, body []byte) DeploymentResponse {
	t.Helper()
	var resp DeploymentResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		t.Fatalf("decode response: %v (body=%s)", err, body)
	}
	return resp
}

func TestSendSuccessAndErrorResponse(t *testing.T) {
	rds := NewRemoteDeploymentService(&AgentVPNManager{}, 0)

	t.Run("success", func(t *testing.T) {
		w := httptest.NewRecorder()
		rds.sendSuccessResponse(w, "ok", map[string]string{"k": "v"})
		if w.Code != http.StatusOK {
			t.Errorf("code = %d, want 200", w.Code)
		}
		resp := decodeResponse(t, w.Body.Bytes())
		if !resp.Success || resp.Message != "ok" {
			t.Errorf("unexpected response: %+v", resp)
		}
		if w.Header().Get("Content-Type") != "application/json" {
			t.Error("expected JSON content type")
		}
	})

	t.Run("error", func(t *testing.T) {
		w := httptest.NewRecorder()
		rds.sendErrorResponse(w, "bad", http.StatusBadRequest)
		if w.Code != http.StatusBadRequest {
			t.Errorf("code = %d, want 400", w.Code)
		}
		resp := decodeResponse(t, w.Body.Bytes())
		if resp.Success || resp.Message != "bad" {
			t.Errorf("unexpected response: %+v", resp)
		}
	})
}

func TestHandleSimpleHealth(t *testing.T) {
	rds := NewRemoteDeploymentService(&AgentVPNManager{}, 0)
	w := httptest.NewRecorder()
	rds.handleSimpleHealth(w, httptest.NewRequest(http.MethodGet, "/health", nil))
	if w.Code != http.StatusOK {
		t.Errorf("code = %d, want 200", w.Code)
	}
	var m map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if m["status"] != "healthy" {
		t.Errorf("status = %q, want healthy", m["status"])
	}
}

func TestHandleDashboardStats(t *testing.T) {
	rds := NewRemoteDeploymentService(&AgentVPNManager{}, 0)

	t.Run("get", func(t *testing.T) {
		w := httptest.NewRecorder()
		rds.handleDashboardStats(w, httptest.NewRequest(http.MethodGet, "/api/dashboard/stats", nil))
		if w.Code != http.StatusOK {
			t.Errorf("code = %d, want 200", w.Code)
		}
		var m map[string]interface{}
		if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if m["systemHealth"] != "healthy" {
			t.Errorf("systemHealth = %v, want healthy", m["systemHealth"])
		}
	})

	t.Run("wrong method", func(t *testing.T) {
		w := httptest.NewRecorder()
		rds.handleDashboardStats(w, httptest.NewRequest(http.MethodPost, "/api/dashboard/stats", nil))
		if w.Code != http.StatusMethodNotAllowed {
			t.Errorf("code = %d, want 405", w.Code)
		}
	})
}

func TestHandleServers(t *testing.T) {
	rds := NewRemoteDeploymentService(&AgentVPNManager{}, 0)

	t.Run("get", func(t *testing.T) {
		w := httptest.NewRecorder()
		rds.handleServers(w, httptest.NewRequest(http.MethodGet, "/api/servers", nil))
		if w.Code != http.StatusOK {
			t.Errorf("code = %d, want 200", w.Code)
		}
		var servers []map[string]interface{}
		if err := json.Unmarshal(w.Body.Bytes(), &servers); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if len(servers) != 1 || servers[0]["type"] != "agent" {
			t.Errorf("unexpected servers payload: %+v", servers)
		}
	})

	t.Run("wrong method", func(t *testing.T) {
		w := httptest.NewRecorder()
		rds.handleServers(w, httptest.NewRequest(http.MethodPut, "/api/servers", nil))
		if w.Code != http.StatusMethodNotAllowed {
			t.Errorf("code = %d, want 405", w.Code)
		}
	})
}

func TestHandleDeployMethodNotAllowed(t *testing.T) {
	rds := NewRemoteDeploymentService(&AgentVPNManager{}, 0)
	w := httptest.NewRecorder()
	rds.handleDeploy(w, httptest.NewRequest(http.MethodGet, "/api/v1/deploy", nil))
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("code = %d, want 405", w.Code)
	}
}

func TestHandleDeployInvalidBody(t *testing.T) {
	rds := NewRemoteDeploymentService(&AgentVPNManager{}, 0)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/deploy", strings.NewReader("{not-json"))
	rds.handleDeploy(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("code = %d, want 400", w.Code)
	}
}

func TestHandleStatusAndHealthWrongMethod(t *testing.T) {
	rds := NewRemoteDeploymentService(&AgentVPNManager{}, 0)

	for _, tc := range []struct {
		name string
		fn   func(http.ResponseWriter, *http.Request)
	}{
		{"status", rds.handleStatus},
		{"health", rds.handleHealth},
		{"deployments", rds.handleDeployments},
		{"deploymentStatus", rds.handleDeploymentStatus},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			tc.fn(w, httptest.NewRequest(http.MethodDelete, "/x", nil))
			if w.Code != http.StatusMethodNotAllowed {
				t.Errorf("code = %d, want 405", w.Code)
			}
		})
	}
}

func TestHandleStopWrongMethod(t *testing.T) {
	rds := NewRemoteDeploymentService(&AgentVPNManager{}, 0)
	w := httptest.NewRecorder()
	rds.handleStop(w, httptest.NewRequest(http.MethodGet, "/api/v1/stop", nil))
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("code = %d, want 405", w.Code)
	}
}

func TestHandleDeploymentsEmpty(t *testing.T) {
	rds := NewRemoteDeploymentService(&AgentVPNManager{}, 0)
	w := httptest.NewRecorder()
	rds.handleDeployments(w, httptest.NewRequest(http.MethodGet, "/api/v1/deployments", nil))
	if w.Code != http.StatusOK {
		t.Errorf("code = %d, want 200", w.Code)
	}
	resp := decodeResponse(t, w.Body.Bytes())
	if !resp.Success {
		t.Error("expected success listing deployments")
	}
}

func TestHandleDeploymentStatusNotFound(t *testing.T) {
	rds := NewRemoteDeploymentService(&AgentVPNManager{}, 0)
	w := httptest.NewRecorder()
	rds.handleDeploymentStatus(w, httptest.NewRequest(http.MethodGet, "/api/v1/deployments/missing-id", nil))
	if w.Code != http.StatusNotFound {
		t.Errorf("code = %d, want 404", w.Code)
	}
}

func TestHandleDeploymentStatusEmptyID(t *testing.T) {
	rds := NewRemoteDeploymentService(&AgentVPNManager{}, 0)
	w := httptest.NewRecorder()
	rds.handleDeploymentStatus(w, httptest.NewRequest(http.MethodGet, "/api/v1/deployments/", nil))
	if w.Code != http.StatusBadRequest {
		t.Errorf("code = %d, want 400", w.Code)
	}
}

func TestHandleDeploymentStatusFound(t *testing.T) {
	rds := NewRemoteDeploymentService(&AgentVPNManager{}, 0)
	id := "dep-found"
	rds.deployments[id] = &DeploymentTracker{
		ID:       id,
		Status:   &TrackerStatus{State: "pending"},
		Progress: &TrackerProgress{},
	}
	w := httptest.NewRecorder()
	rds.handleDeploymentStatus(w, httptest.NewRequest(http.MethodGet, "/api/v1/deployments/"+id, nil))
	if w.Code != http.StatusOK {
		t.Errorf("code = %d, want 200", w.Code)
	}
	resp := decodeResponse(t, w.Body.Bytes())
	if !resp.Success {
		t.Error("expected success for found deployment")
	}
}

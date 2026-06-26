package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// agent_pure_helpers5_test.go -- FIFTH batch of pure-function unit tests for the
// cmd/agent package (package main). These cover input->output helpers only:
// parsers, builders and config-text generators. No exec, no os.Exit, no
// goroutines, no DB/HTTP, no sudo file reads. All names use the ph5/Ph5 prefix
// to avoid collisions with prior batches (suricata_auto_update_test.go,
// agent_pure_helpers_test.go, agent_pure_helpers2_test.go,
// agent_pure_helpers3_test.go, agent_pure_helpers4_test.go).

// ----------------------------------------------------------------------------
// ipsec_commands.go: publicCertSendCertReq
// ----------------------------------------------------------------------------

func TestPh5PublicCertSendCertReq(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"always", "no"},
		{"", ""},
		{"ifasked", ""},
		{"never", ""},
	}
	for _, tc := range cases {
		if got := publicCertSendCertReq(tc.in); got != tc.want {
			t.Errorf("publicCertSendCertReq(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// ----------------------------------------------------------------------------
// ipsec_commands.go: parseIPSecRequest
// ----------------------------------------------------------------------------

func TestPh5ParseIPSecRequest(t *testing.T) {
	args := map[string]interface{}{
		"interface_name": "ipsRoad1",
		"interface_type": "roadwarrior",
		"version":        float64(2),
		"auth_method":    "pubkey",
		"local_id":       "vpn.example.com",
		"remote_id":      "client@example.com",
		"local_addrs":    []interface{}{"%any"},
		"remote_addrs":   []interface{}{"%any"},
		"pool_name":      "ipsRoad1-pool",
		"pool_addrs":     "10.10.10.0/24",
		"eap_enabled":    true,
	}
	req, err := parseIPSecRequest(args)
	if err != nil {
		t.Fatalf("parseIPSecRequest returned error: %v", err)
	}
	if req.InterfaceName != "ipsRoad1" {
		t.Errorf("InterfaceName = %q, want ipsRoad1", req.InterfaceName)
	}
	if req.InterfaceType != "roadwarrior" {
		t.Errorf("InterfaceType = %q, want roadwarrior", req.InterfaceType)
	}
	if req.Version != 2 {
		t.Errorf("Version = %d, want 2", req.Version)
	}
	if req.AuthMethod != "pubkey" {
		t.Errorf("AuthMethod = %q, want pubkey", req.AuthMethod)
	}
	if req.LocalID != "vpn.example.com" {
		t.Errorf("LocalID = %q, want vpn.example.com", req.LocalID)
	}
	if req.RemoteID != "client@example.com" {
		t.Errorf("RemoteID = %q, want client@example.com", req.RemoteID)
	}
	if len(req.LocalAddrs) != 1 || req.LocalAddrs[0] != "%any" {
		t.Errorf("LocalAddrs = %v, want [%%any]", req.LocalAddrs)
	}
	if req.PoolName != "ipsRoad1-pool" {
		t.Errorf("PoolName = %q, want ipsRoad1-pool", req.PoolName)
	}
	if req.PoolAddrs != "10.10.10.0/24" {
		t.Errorf("PoolAddrs = %q, want 10.10.10.0/24", req.PoolAddrs)
	}
	if !req.EAPEnabled {
		t.Errorf("EAPEnabled = false, want true")
	}
}

func TestPh5ParseIPSecRequestEmpty(t *testing.T) {
	req, err := parseIPSecRequest(map[string]interface{}{})
	if err != nil {
		t.Fatalf("parseIPSecRequest(empty) returned error: %v", err)
	}
	if req == nil {
		t.Fatal("parseIPSecRequest(empty) returned nil request")
	}
	if req.InterfaceName != "" || req.Version != 0 {
		t.Errorf("empty request not zero-valued: %+v", req)
	}
}

// ----------------------------------------------------------------------------
// ipsec_commands.go: buildSwanctlConfigFromRequest
// ----------------------------------------------------------------------------

func TestPh5BuildSwanctlConfigFromRequestDefaults(t *testing.T) {
	// A request with only the interface name exercises every default branch.
	req := &IPSecCommandRequest{InterfaceName: "ipsRoad1"}
	cfg := buildSwanctlConfigFromRequest(req)

	if cfg == nil {
		t.Fatal("buildSwanctlConfigFromRequest returned nil")
	}
	conn, ok := cfg.Connections["ipsRoad1"]
	if !ok {
		t.Fatalf("connection ipsRoad1 not present, got keys: %v", cfg.Connections)
	}

	// Defaults applied to the request itself.
	if req.Version != 2 {
		t.Errorf("default Version = %d, want 2", req.Version)
	}
	if req.AuthMethod != "pubkey" {
		t.Errorf("default AuthMethod = %q, want pubkey", req.AuthMethod)
	}
	if req.Mode != "tunnel" {
		t.Errorf("default Mode = %q, want tunnel", req.Mode)
	}
	if req.StartAction != "trap" {
		t.Errorf("default StartAction = %q, want trap", req.StartAction)
	}
	if req.CloseAction != "none" {
		t.Errorf("default CloseAction = %q, want none", req.CloseAction)
	}
	if req.DPDAction != "restart" {
		t.Errorf("default DPDAction = %q, want restart", req.DPDAction)
	}
	if req.IKELifetime != DefaultIKELifetime {
		t.Errorf("default IKELifetime = %q, want %q", req.IKELifetime, DefaultIKELifetime)
	}
	if req.ESPLifetime != DefaultESPLifetime {
		t.Errorf("default ESPLifetime = %q, want %q", req.ESPLifetime, DefaultESPLifetime)
	}
	if req.DPDDelay != DefaultDPDDelay {
		t.Errorf("default DPDDelay = %q, want %q", req.DPDDelay, DefaultDPDDelay)
	}
	if req.DPDTimeout != DefaultDPDTimeout {
		t.Errorf("default DPDTimeout = %q, want %q", req.DPDTimeout, DefaultDPDTimeout)
	}
	wantLocalTS := []string{"0.0.0.0/0", "::/0"}
	if strings.Join(req.LocalTS, ",") != strings.Join(wantLocalTS, ",") {
		t.Errorf("default LocalTS = %v, want %v", req.LocalTS, wantLocalTS)
	}
	if len(req.RemoteTS) != 1 || req.RemoteTS[0] != "dynamic" {
		t.Errorf("default RemoteTS = %v, want [dynamic]", req.RemoteTS)
	}
	if len(req.IKEProposals) == 0 || len(req.ESPProposals) == 0 {
		t.Errorf("default proposals empty: ike=%v esp=%v", req.IKEProposals, req.ESPProposals)
	}

	// Connection-level invariants.
	if conn.Unique != "replace" {
		t.Errorf("conn.Unique = %q, want replace", conn.Unique)
	}
	if conn.Fragmentation != "yes" {
		t.Errorf("conn.Fragmentation = %q, want yes", conn.Fragmentation)
	}
	if conn.RekeyTime != DefaultIKELifetime {
		t.Errorf("conn.RekeyTime = %q, want %q", conn.RekeyTime, DefaultIKELifetime)
	}
	if conn.Local == nil || conn.Local.Auth != "pubkey" {
		t.Errorf("conn.Local auth not pubkey: %+v", conn.Local)
	}
	if conn.Remote == nil || conn.Remote.Auth != "pubkey" {
		t.Errorf("conn.Remote auth not pubkey: %+v", conn.Remote)
	}

	// Child SA invariants.
	child, ok := conn.Children["ipsRoad1-child"]
	if !ok {
		t.Fatalf("child ipsRoad1-child not present, got: %v", conn.Children)
	}
	if child.SetMarkIn != "0x1/0xffffffff" {
		t.Errorf("child.SetMarkIn = %q, want 0x1/0xffffffff", child.SetMarkIn)
	}
	// Default (non-EAP) rekey time follows ESPLifetime.
	if child.RekeyTime != DefaultESPLifetime {
		t.Errorf("child.RekeyTime = %q, want %q", child.RekeyTime, DefaultESPLifetime)
	}
	if child.Mode != "tunnel" {
		t.Errorf("child.Mode = %q, want tunnel", child.Mode)
	}
}

func TestPh5BuildSwanctlConfigFromRequestEAPRekeyZero(t *testing.T) {
	req := &IPSecCommandRequest{InterfaceName: "ipsRoad2", EAPEnabled: true}
	cfg := buildSwanctlConfigFromRequest(req)
	child := cfg.Connections["ipsRoad2"].Children["ipsRoad2-child"]
	// EAP-enabled interfaces disable server-initiated child rekeying.
	if child.RekeyTime != "0" {
		t.Errorf("EAP child.RekeyTime = %q, want 0", child.RekeyTime)
	}
}

func TestPh5BuildSwanctlConfigFromRequestPool(t *testing.T) {
	req := &IPSecCommandRequest{
		InterfaceName: "ipsRoad3",
		PoolName:      "ipsRoad3-pool",
		PoolAddrs:     "10.20.30.0/24",
		PoolAddrsIPv6: "fd99::/64",
		PoolDNS:       []string{"10.20.30.1"},
	}
	cfg := buildSwanctlConfigFromRequest(req)

	conn := cfg.Connections["ipsRoad3"]
	// Dual-stack: the connection references both the IPv4 and IPv6 pools.
	wantPools := []string{"ipsRoad3-pool", "ipsRoad3-pool-v6"}
	if strings.Join(conn.Pools, ",") != strings.Join(wantPools, ",") {
		t.Errorf("conn.Pools = %v, want %v", conn.Pools, wantPools)
	}

	pool, ok := cfg.Pools["ipsRoad3-pool"]
	if !ok {
		t.Fatalf("pool ipsRoad3-pool not present, got: %v", cfg.Pools)
	}
	if pool.Addrs != "10.20.30.0/24" {
		t.Errorf("pool.Addrs = %q, want 10.20.30.0/24", pool.Addrs)
	}
	if len(pool.DNS) != 1 || pool.DNS[0] != "10.20.30.1" {
		t.Errorf("pool.DNS = %v, want [10.20.30.1]", pool.DNS)
	}
	// IPv6 pool should be created alongside the IPv4 pool.
	if _, ok := cfg.Pools["ipsRoad3-pool-v6"]; !ok {
		t.Errorf("ipv6 pool ipsRoad3-pool-v6 not present, got: %v", cfg.Pools)
	}
}

func TestPh5BuildSwanctlConfigSendCertReqSuppressed(t *testing.T) {
	req := &IPSecCommandRequest{InterfaceName: "ipsPub1", SendCert: "always"}
	cfg := buildSwanctlConfigFromRequest(req)
	conn := cfg.Connections["ipsPub1"]
	if conn.SendCert != "always" {
		t.Errorf("conn.SendCert = %q, want always", conn.SendCert)
	}
	// Public-cert interfaces must suppress the certreq.
	if conn.SendCertReq != "no" {
		t.Errorf("conn.SendCertReq = %q, want no", conn.SendCertReq)
	}
}

// ----------------------------------------------------------------------------
// ipsec_config_generator.go: GenerateConfigTemplate (pure text generator)
//
// NOTE: swanctlTemplate references a {{.Timestamp}} field that does not exist
// on *SwanctlConfig, so text/template's missing-field rule makes Execute fail.
// This is the live (unused) behaviour of the function; we assert it explicitly
// rather than claim a happy path the code cannot produce.
// ----------------------------------------------------------------------------

func TestPh5GenerateConfigTemplateReturnsTemplateError(t *testing.T) {
	g := NewIPSecConfigGenerator()
	cfg := BuildRoadwarriorConfig("ipsRoad1", "vpn.example.com", "ipsRoad1-pool",
		[]string{"10.10.10.1"}, "pubkey")
	out, err := g.GenerateConfigTemplate(cfg)
	if err == nil {
		t.Fatalf("expected template execution error, got output:\n%s", out)
	}
	if !strings.Contains(err.Error(), "failed to execute template") {
		t.Errorf("err = %v, want 'failed to execute template'", err)
	}
}

// ----------------------------------------------------------------------------
// crowdsec_whitelist_handler.go: parseWhitelistSyncCommand
// ----------------------------------------------------------------------------

func TestPh5ParseWhitelistSyncCommand(t *testing.T) {
	w := &WebSocketAgent{}
	data := map[string]interface{}{
		"command": "whitelist_sync",
		"sync_id": "sync-abc123",
		"entries": []interface{}{
			map[string]interface{}{
				"cidr_notation":  "10.0.0.0/24",
				"whitelist_type": "manual",
			},
		},
	}
	cmd, err := w.parseWhitelistSyncCommand(data)
	if err != nil {
		t.Fatalf("parseWhitelistSyncCommand returned error: %v", err)
	}
	if cmd.Command != "whitelist_sync" {
		t.Errorf("Command = %q, want whitelist_sync", cmd.Command)
	}
	if cmd.SyncID != "sync-abc123" {
		t.Errorf("SyncID = %q, want sync-abc123", cmd.SyncID)
	}
	if len(cmd.Entries) != 1 {
		t.Fatalf("len(Entries) = %d, want 1", len(cmd.Entries))
	}
	if cmd.Entries[0].CIDRNotation != "10.0.0.0/24" {
		t.Errorf("entry CIDRNotation = %q, want 10.0.0.0/24", cmd.Entries[0].CIDRNotation)
	}
}

func TestPh5ParseWhitelistSyncCommandGeneratesSyncID(t *testing.T) {
	w := &WebSocketAgent{}
	data := map[string]interface{}{
		"command": "whitelist_sync",
	}
	cmd, err := w.parseWhitelistSyncCommand(data)
	if err != nil {
		t.Fatalf("parseWhitelistSyncCommand returned error: %v", err)
	}
	// A missing sync_id must be auto-generated with a "sync-" prefix.
	if !strings.HasPrefix(cmd.SyncID, "sync-") {
		t.Errorf("auto SyncID = %q, want sync- prefix", cmd.SyncID)
	}
}

// ----------------------------------------------------------------------------
// crowdsec_whitelist_watcher.go: parseWhitelistFile (YAML parser)
// ----------------------------------------------------------------------------

func TestPh5ParseWhitelistFile(t *testing.T) {
	// parseWhitelistFile reads a local file from the watcher's parserPath and
	// parses its YAML body. We write a temp file (plain os IO, no sudo/exec).
	yaml := `name: privycs/whitelist
description: test whitelist
whitelist:
  reason: privycs managed
  expression:
    - "# corporate uplink"
    - "IpInRange(evt.Meta.source_ip, '10.0.0.0/24')"
    - "# branch office"
    - "IpInRange(evt.Meta.source_ip, '192.168.5.0/24')"
`
	dir := t.TempDir()
	path := filepath.Join(dir, "whitelist.yaml")
	if err := os.WriteFile(path, []byte(yaml), 0o600); err != nil {
		t.Fatalf("failed to write temp whitelist file: %v", err)
	}

	w := &WhitelistFileWatcher{parserPath: path}
	entries, err := w.parseWhitelistFile()
	if err != nil {
		t.Fatalf("parseWhitelistFile returned error: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("len(entries) = %d, want 2 (got %+v)", len(entries), entries)
	}
	if entries[0].CIDRNotation != "10.0.0.0/24" {
		t.Errorf("entries[0].CIDRNotation = %q, want 10.0.0.0/24", entries[0].CIDRNotation)
	}
	if entries[0].Reason != "corporate uplink" {
		t.Errorf("entries[0].Reason = %q, want 'corporate uplink'", entries[0].Reason)
	}
	if entries[1].CIDRNotation != "192.168.5.0/24" {
		t.Errorf("entries[1].CIDRNotation = %q, want 192.168.5.0/24", entries[1].CIDRNotation)
	}
	if entries[1].Reason != "branch office" {
		t.Errorf("entries[1].Reason = %q, want 'branch office'", entries[1].Reason)
	}
}

func TestPh5ParseWhitelistFileMissing(t *testing.T) {
	w := &WhitelistFileWatcher{parserPath: filepath.Join(t.TempDir(), "does-not-exist.yaml")}
	if _, err := w.parseWhitelistFile(); err == nil {
		t.Error("parseWhitelistFile on missing file: expected error, got nil")
	}
}

// ----------------------------------------------------------------------------
// ipsec_metrics_collector.go: parseIPSecTrafficMetrics (swanctl output parser)
// ----------------------------------------------------------------------------

func TestPh5ParseIPSecTrafficMetrics(t *testing.T) {
	// Representative swanctl --list-sas output for a single established IKE SA
	// with one installed child SA carrying in/out byte counters.
	out := strings.Join([]string{
		"ipsShield1: #750, ESTABLISHED, IKEv2, abcd1234_i 5678_r",
		"  remote 'user@example.com' @ 2a03:1234::1[4500] [10.100.126.2]",
		"  ipsShield1-child: #362, reqid 2, INSTALLED, TUNNEL, ESP",
		"    in  ce4e3109, 1050486 bytes, 4566 packets, ...",
		"    out 05e818b7, 4137621 bytes, 5850 packets, ...",
	}, "\n")

	result := parseIPSecTrafficMetrics(out)
	if len(result) != 1 {
		t.Fatalf("len(result) = %d, want 1 (got %+v)", len(result), result)
	}
	iface := result[0]
	if iface.InterfaceName != "ipsShield1" {
		t.Errorf("InterfaceName = %q, want ipsShield1", iface.InterfaceName)
	}
	if len(iface.Connections) != 1 {
		t.Fatalf("len(Connections) = %d, want 1", len(iface.Connections))
	}
	conn := iface.Connections[0]
	if conn.RemoteID != "user@example.com" {
		t.Errorf("RemoteID = %q, want user@example.com", conn.RemoteID)
	}
	if conn.VirtualIP != "10.100.126.2" {
		t.Errorf("VirtualIP = %q, want 10.100.126.2", conn.VirtualIP)
	}
	if conn.BytesIn != 1050486 {
		t.Errorf("BytesIn = %d, want 1050486", conn.BytesIn)
	}
	if conn.BytesOut != 4137621 {
		t.Errorf("BytesOut = %d, want 4137621", conn.BytesOut)
	}
	if !conn.IsConnected {
		t.Error("IsConnected = false, want true")
	}
}

func TestPh5ParseIPSecTrafficMetricsEmpty(t *testing.T) {
	if got := parseIPSecTrafficMetrics(""); len(got) != 0 {
		t.Errorf("parseIPSecTrafficMetrics(\"\") = %v, want empty", got)
	}
	// Output without any ESTABLISHED IKE SA yields no interfaces.
	if got := parseIPSecTrafficMetrics("no sa here\njust noise"); len(got) != 0 {
		t.Errorf("parseIPSecTrafficMetrics(noise) = %v, want empty", got)
	}
}

// ----------------------------------------------------------------------------
// suricata_reporter.go: convertToSuricataAlert (EVE entry -> alert map)
// ----------------------------------------------------------------------------

func TestPh5ConvertToSuricataAlert(t *testing.T) {
	r := &SuricataReporter{
		agent: &WebSocketAgent{config: &GatewayClientConfig{AgentID: "agent-xyz"}},
	}
	entry := map[string]interface{}{
		"timestamp": "2026-06-25T10:00:00.000000+0000",
		"flow_id":   float64(123456789),
		"in_iface":  "eth0",
		"src_ip":    "203.0.113.9",
		"src_port":  float64(44321),
		"dest_ip":   "10.0.0.5",
		"dest_port": float64(443),
		"proto":     "TCP",
		"alert": map[string]interface{}{
			"signature":    "ET SCAN suspicious",
			"signature_id": float64(2100366),
			"gid":          float64(1),
			"rev":          float64(3),
			"category":     "Attempted Information Leak",
			"severity":     float64(2),
			"action":       "allowed",
		},
		"http": map[string]interface{}{
			"hostname":    "example.com",
			"url":         "/login",
			"http_method": "GET",
			"status":      float64(200),
		},
		"payload_printable": "GET /login",
	}

	alert := r.convertToSuricataAlert(entry)

	if alert["agent_id"] != "agent-xyz" {
		t.Errorf("agent_id = %v, want agent-xyz", alert["agent_id"])
	}
	if alert["event_type"] != "alert" {
		t.Errorf("event_type = %v, want alert", alert["event_type"])
	}
	if alert["src_ip"] != "203.0.113.9" {
		t.Errorf("src_ip = %v, want 203.0.113.9", alert["src_ip"])
	}
	if alert["dest_ip"] != "10.0.0.5" {
		t.Errorf("dest_ip = %v, want 10.0.0.5", alert["dest_ip"])
	}
	if alert["proto"] != "TCP" {
		t.Errorf("proto = %v, want TCP", alert["proto"])
	}
	if alert["signature"] != "ET SCAN suspicious" {
		t.Errorf("signature = %v, want 'ET SCAN suspicious'", alert["signature"])
	}
	if alert["category"] != "Attempted Information Leak" {
		t.Errorf("category = %v, want 'Attempted Information Leak'", alert["category"])
	}
	// The alert_id must be deterministically prefixed.
	id, ok := alert["alert_id"].(string)
	if !ok || !strings.HasPrefix(id, "suricata-") {
		t.Errorf("alert_id = %v, want 'suricata-' prefix", alert["alert_id"])
	}
	// Nested HTTP object must be carried over.
	httpObj, ok := alert["http"].(map[string]interface{})
	if !ok {
		t.Fatalf("http not a map: %T", alert["http"])
	}
	if httpObj["hostname"] != "example.com" {
		t.Errorf("http.hostname = %v, want example.com", httpObj["hostname"])
	}
	if alert["payload_printable"] != "GET /login" {
		t.Errorf("payload_printable = %v, want 'GET /login'", alert["payload_printable"])
	}
}

func TestPh5ConvertToSuricataAlertMinimal(t *testing.T) {
	r := &SuricataReporter{
		agent: &WebSocketAgent{config: &GatewayClientConfig{AgentID: "a1"}},
	}
	// An entry without a nested alert/http/payload still produces a valid map.
	alert := r.convertToSuricataAlert(map[string]interface{}{
		"src_ip":  "1.2.3.4",
		"dest_ip": "5.6.7.8",
	})
	if alert["agent_id"] != "a1" {
		t.Errorf("agent_id = %v, want a1", alert["agent_id"])
	}
	if alert["event_type"] != "alert" {
		t.Errorf("event_type = %v, want alert", alert["event_type"])
	}
	if _, present := alert["http"]; present {
		t.Errorf("http should be absent when entry has no http object")
	}
}

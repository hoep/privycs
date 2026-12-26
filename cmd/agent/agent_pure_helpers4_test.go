package main

import (
	"testing"
)

// agent_pure_helpers4_test.go -- FOURTH batch of pure-function unit tests for the
// cmd/agent package (package main). These cover input->output helpers only: parsers,
// formatters, validators, builders and config text generators. No exec, no os.Exit,
// no goroutines, no DB/HTTP, no sudo file reads. All names use the ph4/Ph4 prefix to
// avoid collisions with prior batches.

// ----------------------------------------------------------------------------
// traffic_flow_collector.go: parseConntrackLine
// ----------------------------------------------------------------------------

func TestPh4ParseConntrackLine(t *testing.T) {
	c := &TrafficFlowCollector{}

	t.Run("too_few_fields_returns_nil", func(t *testing.T) {
		if got := c.parseConntrackLine("ipv4 2 tcp"); got != nil {
			t.Fatalf("expected nil for short line, got %+v", got)
		}
	})

	t.Run("missing_src_dst_returns_nil", func(t *testing.T) {
		// Six fields but no src=/dst= -> SrcIP/DstIP empty -> nil.
		if got := c.parseConntrackLine("ipv4 2 tcp 6 431995 ESTABLISHED"); got != nil {
			t.Fatalf("expected nil when src/dst missing, got %+v", got)
		}
	})

	t.Run("tcp_full_line", func(t *testing.T) {
		line := "ipv4 2 tcp 6 431995 ESTABLISHED src=10.100.10.5 dst=10.100.10.150 dport=443 bytes=1000 src=10.100.10.150 dst=10.100.10.5 bytes=2000"
		got := c.parseConntrackLine(line)
		if got == nil {
			t.Fatal("expected non-nil flow")
		}
		if got.Protocol != "tcp" {
			t.Errorf("Protocol = %q, want tcp", got.Protocol)
		}
		if got.SrcIP != "10.100.10.5" {
			t.Errorf("SrcIP = %q, want 10.100.10.5", got.SrcIP)
		}
		if got.DstIP != "10.100.10.150" {
			t.Errorf("DstIP = %q, want 10.100.10.150", got.DstIP)
		}
		if got.DstPort != 443 {
			t.Errorf("DstPort = %d, want 443", got.DstPort)
		}
		if got.TxBytes != 1000 {
			t.Errorf("TxBytes = %d, want 1000", got.TxBytes)
		}
		if got.RxBytes != 2000 {
			t.Errorf("RxBytes = %d, want 2000", got.RxBytes)
		}
		if got.State != "ESTABLISHED" {
			t.Errorf("State = %q, want ESTABLISHED", got.State)
		}
		if got.ConnectionCount != 1 {
			t.Errorf("ConnectionCount = %d, want 1", got.ConnectionCount)
		}
	})

	t.Run("udp_numeric_proto", func(t *testing.T) {
		// Field index 2 is "17" (udp numeric).
		line := "ipv4 17 17 6 30 src=10.0.0.1 dst=10.0.0.2"
		got := c.parseConntrackLine(line)
		if got == nil {
			t.Fatal("expected non-nil flow")
		}
		if got.Protocol != "udp" {
			t.Errorf("Protocol = %q, want udp", got.Protocol)
		}
	})

	t.Run("unknown_proto_passthrough", func(t *testing.T) {
		line := "ipv4 1 icmp 6 30 src=10.0.0.1 dst=10.0.0.2"
		got := c.parseConntrackLine(line)
		if got == nil {
			t.Fatal("expected non-nil flow")
		}
		if got.Protocol != "icmp" {
			t.Errorf("Protocol = %q, want icmp", got.Protocol)
		}
	})
}

// ----------------------------------------------------------------------------
// traffic_flow_collector.go: parseSSLine
// ----------------------------------------------------------------------------

func TestPh4ParseSSLine(t *testing.T) {
	c := &TrafficFlowCollector{}

	t.Run("short_line_nil", func(t *testing.T) {
		if got := c.parseSSLine("ESTAB 0 0 1.2.3.4:22"); got != nil {
			t.Fatalf("expected nil, got %+v", got)
		}
	})

	t.Run("ipv4_with_process", func(t *testing.T) {
		line := `ESTAB 0 0 10.100.10.150:443 10.100.10.5:51000 users:(("nginx",pid=123,fd=4))`
		got := c.parseSSLine(line)
		if got == nil {
			t.Fatal("expected non-nil flow")
		}
		if got.Protocol != "tcp" {
			t.Errorf("Protocol = %q, want tcp", got.Protocol)
		}
		if got.State != "ESTAB" {
			t.Errorf("State = %q, want ESTAB", got.State)
		}
		if got.SrcIP != "10.100.10.150" {
			t.Errorf("SrcIP = %q, want 10.100.10.150", got.SrcIP)
		}
		if got.DstIP != "10.100.10.5" {
			t.Errorf("DstIP = %q, want 10.100.10.5", got.DstIP)
		}
		if got.DstPort != 51000 {
			t.Errorf("DstPort = %d, want 51000", got.DstPort)
		}
		if got.ProcessName != "nginx" {
			t.Errorf("ProcessName = %q, want nginx", got.ProcessName)
		}
	})

	t.Run("no_process_field", func(t *testing.T) {
		line := `ESTAB 0 0 10.0.0.1:80 10.0.0.2:40000`
		got := c.parseSSLine(line)
		if got == nil {
			t.Fatal("expected non-nil flow")
		}
		if got.ProcessName != "" {
			t.Errorf("ProcessName = %q, want empty", got.ProcessName)
		}
	})
}

// ----------------------------------------------------------------------------
// traffic_flow_collector.go: parseSSAddress / normalizeIP
// ----------------------------------------------------------------------------

func TestPh4ParseSSAddress(t *testing.T) {
	tests := []struct {
		name     string
		addr     string
		wantHost string
		wantPort int
		wantErr  bool
	}{
		{"ipv4", "10.0.0.1:443", "10.0.0.1", 443, false},
		{"ipv6_bracket", "[::1]:8080", "::1", 8080, false},
		{"ipv6_no_close_bracket", "[::1", "[::1", 0, true},
		{"no_colon", "hostonly", "hostonly", 0, false},
		{"ipv6_bracket_no_port", "[fe80::1]", "fe80::1", 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			host, port, err := parseSSAddress(tt.addr)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if host != tt.wantHost {
				t.Errorf("host = %q, want %q", host, tt.wantHost)
			}
			if port != tt.wantPort {
				t.Errorf("port = %d, want %d", port, tt.wantPort)
			}
		})
	}
}

func TestPh4NormalizeIP(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"::ffff:10.100.10.5", "10.100.10.5"},
		{"10.100.10.5", "10.100.10.5"},
		{"fe80::1", "fe80::1"},
		{"", ""},
	}
	for _, tt := range tests {
		if got := normalizeIP(tt.in); got != tt.want {
			t.Errorf("normalizeIP(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

// ----------------------------------------------------------------------------
// websocket_agent_dns.go: splitLines / containsString / findString / parseMetricValue / parsePrometheusMetrics
// ----------------------------------------------------------------------------

func TestPh4SplitLines(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{"empty", "", nil},
		{"single_no_newline", "abc", []string{"abc"}},
		{"two_lines", "a\nb", []string{"a", "b"}},
		{"trailing_newline", "a\n", []string{"a"}},
		{"blank_middle", "a\n\nb", []string{"a", "", "b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := splitLines(tt.in)
			if len(got) != len(tt.want) {
				t.Fatalf("len = %d (%q), want %d (%q)", len(got), got, len(tt.want), tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("line[%d] = %q, want %q", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestPh4ContainsAndFindString(t *testing.T) {
	if !containsString("coredns_dns_requests_total 5", "requests_total") {
		t.Error("containsString should find substring")
	}
	if containsString("short", "muchlongerneedle") {
		t.Error("containsString must be false when needle longer than haystack")
	}
	if containsString("abc", "xyz") {
		t.Error("containsString should be false for absent substring")
	}
	if got := findString("hello world", "world"); got != 6 {
		t.Errorf("findString = %d, want 6", got)
	}
	if got := findString("hello", "zzz"); got != -1 {
		t.Errorf("findString absent = %d, want -1", got)
	}
}

func TestPh4ParseMetricValue(t *testing.T) {
	tests := []struct {
		name string
		line string
		want float64
	}{
		{"integer", "coredns_dns_requests_total 42", 42},
		{"float", "metric{a=\"b\"} 3.5", 3.5},
		{"no_space", "novalue", 0},
		{"trailing_value", "go_goroutines 17", 17},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parseMetricValue(tt.line); got != tt.want {
				t.Errorf("parseMetricValue(%q) = %v, want %v", tt.line, got, tt.want)
			}
		})
	}
}

func TestPh4ParsePrometheusMetrics(t *testing.T) {
	w := &WebSocketAgent{}
	out := `# HELP coredns_dns_requests_total Counter
coredns_dns_requests_total{zone="."} 100
coredns_cache_hits_total{type="success"} 80
coredns_cache_misses_total{type="success"} 20
coredns_dns_responses_total{rcode="NOERROR"} 90
coredns_dns_responses_total{rcode="NXDOMAIN"} 5
coredns_dns_responses_total{rcode="SERVFAIL"} 3
coredns_dns_responses_total{rcode="REFUSED"} 2
coredns_forward_requests_total{to="1.1.1.1"} 50
coredns_forward_healthcheck_failures_total{to="1.1.1.1"} 1
go_goroutines 12
`
	m := w.parsePrometheusMetrics(out)

	if m["queries_total"].(int64) != 100 {
		t.Errorf("queries_total = %v, want 100", m["queries_total"])
	}
	if m["cache_hits"].(int64) != 80 {
		t.Errorf("cache_hits = %v, want 80", m["cache_hits"])
	}
	if m["cache_misses"].(int64) != 20 {
		t.Errorf("cache_misses = %v, want 20", m["cache_misses"])
	}
	if m["response_noerror"].(int64) != 90 {
		t.Errorf("response_noerror = %v, want 90", m["response_noerror"])
	}
	if m["response_nxdomain"].(int64) != 5 {
		t.Errorf("response_nxdomain = %v, want 5", m["response_nxdomain"])
	}
	if m["response_servfail"].(int64) != 3 {
		t.Errorf("response_servfail = %v, want 3", m["response_servfail"])
	}
	if m["response_refused"].(int64) != 2 {
		t.Errorf("response_refused = %v, want 2", m["response_refused"])
	}
	if m["upstream_requests_total"].(int64) != 50 {
		t.Errorf("upstream_requests_total = %v, want 50", m["upstream_requests_total"])
	}
	if m["upstream_errors"].(int64) != 1 {
		t.Errorf("upstream_errors = %v, want 1", m["upstream_errors"])
	}
	if m["coredns_goroutines"].(int) != 12 {
		t.Errorf("coredns_goroutines = %v, want 12", m["coredns_goroutines"])
	}
	// hit ratio = 80 / (80+20) = 0.8
	if ratio := m["cache_hit_ratio"].(float64); ratio != 0.8 {
		t.Errorf("cache_hit_ratio = %v, want 0.8", ratio)
	}
}

func TestPh4ParsePrometheusMetricsEmpty(t *testing.T) {
	w := &WebSocketAgent{}
	m := w.parsePrometheusMetrics("")
	if m["queries_total"].(int64) != 0 {
		t.Errorf("queries_total default = %v, want 0", m["queries_total"])
	}
	if m["cache_hit_ratio"].(float64) != 0 {
		t.Errorf("cache_hit_ratio default = %v, want 0", m["cache_hit_ratio"])
	}
}

// ----------------------------------------------------------------------------
// websocket_agent_domain_routing.go: ipToSubnet / domainRoutingMarkMaskHex
// ----------------------------------------------------------------------------

func TestPh4IPToSubnet(t *testing.T) {
	w := &WebSocketAgent{}
	tests := []struct {
		name      string
		ip        string
		prefixLen string
		want      string
	}{
		{"slash32_widens_to_24", "10.100.10.5", "32", "10.100.10.0/24"},
		{"slash24_network", "10.100.10.5", "24", "10.100.10.0/24"},
		{"slash31_transit_no_collapse", "10.100.255.4", "31", "10.100.255.4/31"},
		{"slash16", "10.100.10.5", "16", "10.100.0.0/16"},
		{"not_four_octets", "10.100.10", "24", ""},
		{"bad_prefix_non_numeric", "10.0.0.1", "ab", ""},
		{"prefix_out_of_range_low", "10.0.0.1", "7", ""},
		{"prefix_out_of_range_high", "10.0.0.1", "33", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := w.ipToSubnet(tt.ip, tt.prefixLen); got != tt.want {
				t.Errorf("ipToSubnet(%q,%q) = %q, want %q", tt.ip, tt.prefixLen, got, tt.want)
			}
		})
	}
}

func TestPh4DomainRoutingMarkMaskHex(t *testing.T) {
	if got := domainRoutingMarkMaskHex(); got != "0x800000ff" {
		t.Errorf("domainRoutingMarkMaskHex = %q, want 0x800000ff", got)
	}
}

// ----------------------------------------------------------------------------
// websocket_agent_backup.go: formatBackupSize
// ----------------------------------------------------------------------------

func TestPh4FormatBackupSize(t *testing.T) {
	tests := []struct {
		size int64
		want string
	}{
		{0, "0 B"},
		{512, "512 B"},
		{1024, "1.0 KB"},
		{1536, "1.5 KB"},
		{1048576, "1.0 MB"},
		{1073741824, "1.0 GB"},
		{1610612736, "1.5 GB"},
	}
	for _, tt := range tests {
		if got := formatBackupSize(tt.size); got != tt.want {
			t.Errorf("formatBackupSize(%d) = %q, want %q", tt.size, got, tt.want)
		}
	}
}

// ----------------------------------------------------------------------------
// system_updates_commands.go: classifyAgentOutputLine
// ----------------------------------------------------------------------------

func TestPh4ClassifyAgentOutputLine(t *testing.T) {
	tests := []struct {
		line string
		want string
	}{
		{"E: Something error occurred", "error"},
		{"Operation failed badly", "error"},
		{"warning: deprecated", "warning"},
		{"this may warn you", "warning"},
		{"Unpacking package", "success"},
		{"Setting up nginx", "success"},
		{"installation complete", "success"},
		{"Done.", "success"},
		{"Reading package lists", "info"},
		{"", "info"},
	}
	for _, tt := range tests {
		if got := classifyAgentOutputLine(tt.line); got != tt.want {
			t.Errorf("classifyAgentOutputLine(%q) = %q, want %q", tt.line, got, tt.want)
		}
	}
}

// ----------------------------------------------------------------------------
// fragmentation_monitor.go: FormatFragWarning
// ----------------------------------------------------------------------------

func TestPh4FormatFragWarning(t *testing.T) {
	t.Run("frag_fails", func(t *testing.T) {
		s := &FragmentationStats{IPFragFails: 7}
		got := s.FormatFragWarning()
		if got == "" {
			t.Fatal("expected non-empty warning for frag fails")
		}
	})
	t.Run("high_creates", func(t *testing.T) {
		s := &FragmentationStats{IPFragCreates: 150}
		if got := s.FormatFragWarning(); got == "" {
			t.Fatal("expected warning for high fragmentation rate")
		}
	})
	t.Run("creates_below_threshold", func(t *testing.T) {
		s := &FragmentationStats{IPFragCreates: 50}
		if got := s.FormatFragWarning(); got != "" {
			t.Errorf("expected empty warning, got %q", got)
		}
	})
	t.Run("none", func(t *testing.T) {
		s := &FragmentationStats{}
		if got := s.FormatFragWarning(); got != "" {
			t.Errorf("expected empty warning, got %q", got)
		}
	})
}

// ----------------------------------------------------------------------------
// websocket_agent_adapter.go: convertToMapInterface
// ----------------------------------------------------------------------------

func TestPh4ConvertToMapInterface(t *testing.T) {
	t.Run("already_map", func(t *testing.T) {
		in := map[string]interface{}{"a": 1.0, "b": "x"}
		got := convertToMapInterface(in)
		if got["b"] != "x" {
			t.Errorf("got[b] = %v, want x", got["b"])
		}
	})
	t.Run("struct_marshaled", func(t *testing.T) {
		type sample struct {
			Name  string `json:"name"`
			Count int    `json:"count"`
		}
		got := convertToMapInterface(sample{Name: "foo", Count: 3})
		if got["name"] != "foo" {
			t.Errorf("got[name] = %v, want foo", got["name"])
		}
		// JSON numbers unmarshal to float64.
		if got["count"].(float64) != 3 {
			t.Errorf("got[count] = %v, want 3", got["count"])
		}
	})
	t.Run("nil_falls_back", func(t *testing.T) {
		got := convertToMapInterface(nil)
		if _, ok := got["data"]; !ok {
			t.Error("expected fallback map with data key for nil input")
		}
	})
	t.Run("unmarshalable_to_map_falls_back", func(t *testing.T) {
		// A plain int marshals fine but does not unmarshal into a map -> fallback.
		got := convertToMapInterface(42)
		if got["data"] != 42 {
			t.Errorf("expected fallback data=42, got %v", got["data"])
		}
	})
}

// ----------------------------------------------------------------------------
// ns_checker_client.go: parseNSCheckResponse
// ----------------------------------------------------------------------------

func TestPh4ParseNSCheckResponse(t *testing.T) {
	tests := []struct {
		name        string
		line        string
		wantOK      bool
		wantLatency float64
	}{
		{"ok_with_latency", "OK 12.5", true, 12.5},
		{"ok_with_extra_whitespace", "  OK 8 \n", true, 8},
		{"ok_trimmed_to_bare_is_false", "OK ", false, 0},
		{"ok_bare_no_space", "OK", false, 0},
		{"ok_bad_latency", "OK notanumber", true, 0},
		{"fail", "FAIL timeout", false, 0},
		{"empty", "", false, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ok, lat := parseNSCheckResponse(tt.line)
			if ok != tt.wantOK {
				t.Errorf("ok = %v, want %v", ok, tt.wantOK)
			}
			if lat != tt.wantLatency {
				t.Errorf("latency = %v, want %v", lat, tt.wantLatency)
			}
		})
	}
}

// ----------------------------------------------------------------------------
// suricata_install.go: validateHomenetCIDRs
// ----------------------------------------------------------------------------

func TestPh4ValidateHomenetCIDRs(t *testing.T) {
	w := &WebSocketAgent{}
	tests := []struct {
		name    string
		homeNet string
		wantErr bool
	}{
		{"single_valid", "10.0.0.0/8", false},
		{"multi_valid", "10.0.0.0/8, 192.168.0.0/16", false},
		{"missing_slash", "10.0.0.0", true},
		{"too_many_slashes", "10.0.0.0/8/16", true},
		{"not_four_octets", "10.0.0/24", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := w.validateHomenetCIDRs(tt.homeNet)
			if (err != nil) != tt.wantErr {
				t.Errorf("err = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// ----------------------------------------------------------------------------
// websocket_agent_log_rotation.go: validateLogRotationConfig / generateLogrotateContent
// ----------------------------------------------------------------------------

func TestPh4ValidateLogRotationConfig(t *testing.T) {
	w := &WebSocketAgent{}
	valid := &LogRotationConfig{Frequency: "daily", RetentionDays: 7, MaxSizeMB: 100}
	if err := w.validateLogRotationConfig(valid); err != nil {
		t.Errorf("valid config rejected: %v", err)
	}

	tests := []struct {
		name string
		cfg  *LogRotationConfig
	}{
		{"bad_frequency", &LogRotationConfig{Frequency: "hourly", RetentionDays: 7, MaxSizeMB: 100}},
		{"retention_zero", &LogRotationConfig{Frequency: "weekly", RetentionDays: 0, MaxSizeMB: 100}},
		{"retention_too_high", &LogRotationConfig{Frequency: "weekly", RetentionDays: 400, MaxSizeMB: 100}},
		{"size_zero", &LogRotationConfig{Frequency: "monthly", RetentionDays: 7, MaxSizeMB: 0}},
		{"size_too_high", &LogRotationConfig{Frequency: "monthly", RetentionDays: 7, MaxSizeMB: 20000}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := w.validateLogRotationConfig(tt.cfg); err == nil {
				t.Errorf("expected error for %s", tt.name)
			}
		})
	}
}

func TestPh4GenerateLogrotateContent(t *testing.T) {
	w := &WebSocketAgent{}
	cfg := &LogRotationConfig{
		Frequency:     "daily",
		RetentionDays: 14,
		MaxSizeMB:     50,
		Compress:      true,
		DelayCompress: true,
		Missingok:     true,
		Notifempty:    true,
		CreateMode:    "0640",
		CreateOwner:   "root",
		CreateGroup:   "adm",
		PostrotateCmd: "systemctl reload rsyslog",
		// duplicate + blank path must be deduplicated / dropped
		LogPaths: []string{"/var/log/a.log", "/var/log/a.log", "  ", "/var/log/b.log"},
	}
	out := w.generateLogrotateContent(cfg)

	wantSubs := []string{
		"/var/log/a.log /var/log/b.log {",
		"    daily\n",
		"    rotate 14\n",
		"    maxsize 50M\n",
		"    compress\n",
		"    delaycompress\n",
		"    missingok\n",
		"    notifempty\n",
		"    create 0640 root adm\n",
		"    postrotate\n",
		"        systemctl reload rsyslog\n",
		"    endscript\n",
		"}\n",
	}
	for _, sub := range wantSubs {
		if !containsString(out, sub) {
			t.Errorf("generated content missing %q\n---\n%s", sub, out)
		}
	}
	// path "  " (blank after trim) must not appear duplicated
	if findString(out, "/var/log/a.log /var/log/a.log") >= 0 {
		t.Error("duplicate path was not deduplicated")
	}
}

func TestPh4GenerateLogrotateContentMinimal(t *testing.T) {
	w := &WebSocketAgent{}
	cfg := &LogRotationConfig{
		Frequency:     "weekly",
		RetentionDays: 4,
		MaxSizeMB:     10,
		LogPaths:      []string{"/var/log/c.log"},
	}
	out := w.generateLogrotateContent(cfg)
	if findString(out, "compress") >= 0 {
		t.Error("compress should be absent when not set")
	}
	if findString(out, "postrotate") >= 0 {
		t.Error("postrotate should be absent when not set")
	}
	if findString(out, "create ") >= 0 {
		t.Error("create line should be absent when CreateMode empty")
	}
}

// ----------------------------------------------------------------------------
// openvpn_config_monitor.go: parseConfigFromString (via parseConfigLine)
// ----------------------------------------------------------------------------

func TestPh4ParseConfigFromString(t *testing.T) {
	m := &OpenVPNConfigMonitor{}
	content := `# comment
; semicolon comment

port 1194
proto TCP
dev tun5
server 10.8.0.0 255.255.255.0
management 127.0.0.1 7505
max-clients 50
cipher AES-256-GCM
auth SHA256
tls-crypt ta.key
comp-lzo
persist-key
persist-tun
keepalive 10 120
push "dhcp-option DNS 10.8.0.1"
push "route 192.168.50.0 255.255.255.0"
client-to-client
duplicate-cn
`
	iface, err := m.parseConfigFromString("/etc/openvpn/server/ovpnTest.conf", content)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if iface.Name != "ovpnTest" {
		t.Errorf("Name = %q, want ovpnTest", iface.Name)
	}
	if iface.Port != 1194 {
		t.Errorf("Port = %d, want 1194", iface.Port)
	}
	if iface.Protocol != "tcp" {
		t.Errorf("Protocol = %q, want tcp", iface.Protocol)
	}
	if iface.Device != "tun" || iface.DeviceName != "tun5" {
		t.Errorf("Device/DeviceName = %q/%q, want tun/tun5", iface.Device, iface.DeviceName)
	}
	if iface.ServerNetwork != "10.8.0.0" || iface.ServerNetmask != "255.255.255.0" {
		t.Errorf("Server = %q/%q", iface.ServerNetwork, iface.ServerNetmask)
	}
	if iface.ManagementPort != 7505 {
		t.Errorf("ManagementPort = %d, want 7505", iface.ManagementPort)
	}
	if iface.MaxClients != 50 {
		t.Errorf("MaxClients = %d, want 50", iface.MaxClients)
	}
	if iface.Cipher != "AES-256-GCM" {
		t.Errorf("Cipher = %q", iface.Cipher)
	}
	if iface.Auth != "SHA256" {
		t.Errorf("Auth = %q", iface.Auth)
	}
	if !iface.TLSAuth || !iface.CompLZO || !iface.PersistKey || !iface.PersistTun {
		t.Errorf("bool flags = %+v", iface)
	}
	if iface.Keepalive != "10 120" {
		t.Errorf("Keepalive = %q, want '10 120'", iface.Keepalive)
	}
	if len(iface.DNSServers) != 1 || iface.DNSServers[0] != "10.8.0.1" {
		t.Errorf("DNSServers = %v", iface.DNSServers)
	}
	if len(iface.Routes) != 1 || iface.Routes[0] != "192.168.50.0 255.255.255.0" {
		t.Errorf("Routes = %v", iface.Routes)
	}
	if !iface.ClientToClient || !iface.DuplicateCN {
		t.Errorf("ClientToClient/DuplicateCN not set: %+v", iface)
	}
}

func TestPh4ParseConfigFromStringDefaults(t *testing.T) {
	m := &OpenVPNConfigMonitor{}
	iface, err := m.parseConfigFromString("/x/ovpnEmpty.conf", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if iface.Protocol != "udp" {
		t.Errorf("default Protocol = %q, want udp", iface.Protocol)
	}
	if iface.Device != "tun" {
		t.Errorf("default Device = %q, want tun", iface.Device)
	}
}

// ----------------------------------------------------------------------------
// suricata_yaml_editor.go: ParseCurrentTuningFromYAML
// ----------------------------------------------------------------------------

func TestPh4ParseCurrentTuningFromYAML(t *testing.T) {
	t.Run("eth0_block_parsed", func(t *testing.T) {
		yaml := `vars:
  foo: bar
af-packet:
  - interface: eth0
    threads: 4
    ring-size: 2048
    block-size: 32768
  - interface: eth1
    threads: 8
`
		p := ParseCurrentTuningFromYAML(yaml)
		if p.Threads != 4 {
			t.Errorf("Threads = %d, want 4", p.Threads)
		}
		if p.RingSize != 2048 {
			t.Errorf("RingSize = %d, want 2048", p.RingSize)
		}
		if p.BlockSize != 32768 {
			t.Errorf("BlockSize = %d, want 32768", p.BlockSize)
		}
	})

	t.Run("no_af_packet_returns_zero", func(t *testing.T) {
		p := ParseCurrentTuningFromYAML("vars:\n  x: 1\n")
		if p.Threads != 0 || p.RingSize != 0 || p.BlockSize != 0 {
			t.Errorf("expected zero params, got %+v", p)
		}
	})

	t.Run("af_packet_other_interface_name", func(t *testing.T) {
		yaml := `af-packet:
  - interface: eth1
    threads: 9
`
		p := ParseCurrentTuningFromYAML(yaml)
		if p.Threads != 9 {
			t.Errorf("Threads = %d, want 9 (first named interface)", p.Threads)
		}
	})
}

// ----------------------------------------------------------------------------
// ovpn_overlay_config.go: ResolveOvpnVethSubnet
// ----------------------------------------------------------------------------

func TestPh4ResolveOvpnVethSubnet(t *testing.T) {
	t.Run("nil_entry_uses_calculation", func(t *testing.T) {
		host, ns, hostNoMask, cidr := ResolveOvpnVethSubnet(nil)
		// exitID 0 -> subnetIndex = (0 % 250) + 1 = 1, prefix 30, base 10.201
		if host != "10.201.1.1/30" {
			t.Errorf("host = %q, want 10.201.1.1/30", host)
		}
		if ns != "10.201.1.2/30" {
			t.Errorf("ns = %q, want 10.201.1.2/30", ns)
		}
		if hostNoMask != "10.201.1.1" {
			t.Errorf("hostNoMask = %q, want 10.201.1.1", hostNoMask)
		}
		if cidr != "10.201.1.0/30" {
			t.Errorf("cidr = %q, want 10.201.1.0/30", cidr)
		}
	})

	t.Run("explicit_veth_subnet_used_verbatim", func(t *testing.T) {
		entry := &OvpnOverlayExitEntry{ExitID: 7, VethSubnet: "10.201.42.0/30"}
		host, ns, hostNoMask, cidr := ResolveOvpnVethSubnet(entry)
		if host != "10.201.42.1/30" {
			t.Errorf("host = %q, want 10.201.42.1/30", host)
		}
		if ns != "10.201.42.2/30" {
			t.Errorf("ns = %q, want 10.201.42.2/30", ns)
		}
		if hostNoMask != "10.201.42.1" {
			t.Errorf("hostNoMask = %q, want 10.201.42.1", hostNoMask)
		}
		if cidr != "10.201.42.0/30" {
			t.Errorf("cidr = %q, want 10.201.42.0/30", cidr)
		}
	})

	t.Run("entry_without_subnet_uses_exit_id", func(t *testing.T) {
		entry := &OvpnOverlayExitEntry{ExitID: 5}
		host, _, _, cidr := ResolveOvpnVethSubnet(entry)
		// subnetIndex = (5 % 250) + 1 = 6
		if host != "10.201.6.1/30" {
			t.Errorf("host = %q, want 10.201.6.1/30", host)
		}
		if cidr != "10.201.6.0/30" {
			t.Errorf("cidr = %q, want 10.201.6.0/30", cidr)
		}
	})
}

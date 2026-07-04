package main

import (
	"encoding/base64"
	"net/http/httptest"
	"strings"
	"testing"
)

// validWGKey is a valid base64-encoded 32-byte WireGuard key used across the
// peer-validation tests. It decodes to a non-zero 32-byte value.
const validWGKey = "uUbeH/7RSAHCpJr+wbGjdnlXChQ65wBJleyS8Igw7Qw="

func TestNormalizeGoArch(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"amd64", "amd64"},
		{"x86_64", "amd64"},
		{"x64", "amd64"},
		{"AMD64", "amd64"},
		{"  X86_64 ", "amd64"},
		{"arm64", "arm64"},
		{"aarch64", "arm64"},
		{"AArch64", "arm64"},
		{"riscv64", ""},
		{"", ""},
		{"   ", ""},
	}
	for _, c := range cases {
		if got := normalizeGoArch(c.in); got != c.want {
			t.Errorf("normalizeGoArch(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestNormalizeBulkOpenVPNProtocol(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"udp", "udp"},
		{"tcp", "tcp"},
		{"udp6", "udp6"},
		{"tcp6", "tcp6"},
		{"UDP", "udp"},
		// The canonical-value branch returns ToLower of the original (untrimmed)
		// input, so surrounding whitespace is preserved by design.
		{"  TCP6 ", "  tcp6 "},
		{"tcp-client", "tcp"},
		{"tcp4", "tcp"},
		{"udp4", "udp"},
		{"garbage", "udp"},
		{"", "udp"},
	}
	for _, c := range cases {
		if got := normalizeBulkOpenVPNProtocol(c.in); got != c.want {
			t.Errorf("normalizeBulkOpenVPNProtocol(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestDeriveIPSecRemoteIDFromConnectionName(t *testing.T) {
	cases := []struct {
		name    string
		conn    string
		localID string
		want    string
	}{
		{"basic with localid", "Test Laptop Client", "vpn.example.com", "test-laptop-client@vpn.example.com"},
		{"underscores converted", "host_a_b", "id", "host-a-b@id"},
		{"trim and lower", "  Foo Bar ", "ID", "foo-bar@ID"},
		{"empty connection", "", "id", ""},
		{"whitespace only connection", "   ", "id", ""},
		{"no localid", "Foo Bar", "", "foo-bar"},
	}
	for _, c := range cases {
		if got := deriveIPSecRemoteIDFromConnectionName(c.conn, c.localID); got != c.want {
			t.Errorf("%s: deriveIPSecRemoteIDFromConnectionName(%q,%q) = %q, want %q", c.name, c.conn, c.localID, got, c.want)
		}
	}
}

func TestSanitizeInterfaceName(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"abc", "wg_abc"},
		{"a-b.c", "wg_a_b_c"},
		{"ABC_123", "wg_ABC_123"},
		{"with spaces!", "wg_with_spaces_"},
		// 15 chars input -> truncated to 12 then prefixed
		{"abcdefghijklmnop", "wg_abcdefghijkl"},
	}
	for _, c := range cases {
		got := sanitizeInterfaceName(c.in)
		if got != c.want {
			t.Errorf("sanitizeInterfaceName(%q) = %q, want %q", c.in, got, c.want)
		}
		if !strings.HasPrefix(got, "wg_") {
			t.Errorf("sanitizeInterfaceName(%q) missing wg_ prefix: %q", c.in, got)
		}
		// Result body (after prefix) must be at most 12 chars.
		if len(got)-3 > 12 {
			t.Errorf("sanitizeInterfaceName(%q) body too long: %q", c.in, got)
		}
	}
}

func TestTruncateString(t *testing.T) {
	cases := []struct {
		in     string
		maxLen int
		want   string
	}{
		{"hello", 10, "hello"},
		{"hello", 5, "hello"},
		{"hello world", 8, "hello..."},
		{"abcdef", 3, "abc"},
		{"abcdef", 2, "ab"},
		{"abcdef", 0, ""},
	}
	for _, c := range cases {
		if got := truncateString(c.in, c.maxLen); got != c.want {
			t.Errorf("truncateString(%q,%d) = %q, want %q", c.in, c.maxLen, got, c.want)
		}
	}
}

func TestFormatSeverityForActivity(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"critical", "critical"},
		{"high", "error"},
		{"medium", "warning"},
		{"low", "info"},
		{"unknown", "info"},
		{"", "info"},
	}
	for _, c := range cases {
		if got := formatSeverityForActivity(c.in); got != c.want {
			t.Errorf("formatSeverityForActivity(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestFormatBytesPerSecond(t *testing.T) {
	cases := []struct {
		in   int64
		want string
	}{
		{0, "0 B/s"},
		{512, "512 B/s"},
		{1024, "1.0 KB/s"},
		{1536, "1.5 KB/s"},
		{1048576, "1.0 MB/s"},
		{1073741824, "1.0 GB/s"},
	}
	for _, c := range cases {
		if got := formatBytesPerSecond(c.in); got != c.want {
			t.Errorf("formatBytesPerSecond(%d) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestGatewayFormatBytes(t *testing.T) {
	g := &Gateway{}
	cases := []struct {
		in   uint64
		want string
	}{
		{0, "0 B"},
		{1023, "1023 B"},
		{1024, "1.0 KB"},
		{1536, "1.5 KB"},
		{1048576, "1.0 MB"},
		{1073741824, "1.0 GB"},
	}
	for _, c := range cases {
		if got := g.formatBytes(c.in); got != c.want {
			t.Errorf("formatBytes(%d) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestNotificationSeverityColor(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"critical", dsColorError},
		{"error", dsColorError},
		{"warning", dsColorWarning},
		{"success", dsColorSuccess},
		{"info", dsColorInfo},
		{"CRITICAL", dsColorError},
		{"", dsColorInfo},
		{"weird", dsColorInfo},
	}
	for _, c := range cases {
		if got := notificationSeverityColor(NotificationSeverity(c.in)); got != c.want {
			t.Errorf("notificationSeverityColor(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestNotificationSeverityLabel(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"info", "INFO"},
		{"warning", "WARNING"},
		{"", "INFO"},
		{"  ", "INFO"},
		{" critical ", "CRITICAL"},
	}
	for _, c := range cases {
		if got := notificationSeverityLabel(NotificationSeverity(c.in)); got != c.want {
			t.Errorf("notificationSeverityLabel(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestValidateGatewayLogRotationConfig(t *testing.T) {
	t.Run("disabled passes regardless", func(t *testing.T) {
		cfg := &GatewayLogRotationConfig{Enabled: false, Frequency: "bogus"}
		if err := validateGatewayLogRotationConfig(cfg); err != nil {
			t.Errorf("disabled config should pass, got %v", err)
		}
	})
	t.Run("valid", func(t *testing.T) {
		cfg := &GatewayLogRotationConfig{Enabled: true, Frequency: "daily", RetentionDays: 7, MaxSizeMB: 100}
		if err := validateGatewayLogRotationConfig(cfg); err != nil {
			t.Errorf("valid config should pass, got %v", err)
		}
	})
	t.Run("bad frequency", func(t *testing.T) {
		cfg := &GatewayLogRotationConfig{Enabled: true, Frequency: "yearly", RetentionDays: 7, MaxSizeMB: 100}
		if err := validateGatewayLogRotationConfig(cfg); err == nil {
			t.Error("bad frequency should fail")
		}
	})
	t.Run("retention out of range", func(t *testing.T) {
		for _, rd := range []int{0, 366} {
			cfg := &GatewayLogRotationConfig{Enabled: true, Frequency: "weekly", RetentionDays: rd, MaxSizeMB: 100}
			if err := validateGatewayLogRotationConfig(cfg); err == nil {
				t.Errorf("retention %d should fail", rd)
			}
		}
	})
	t.Run("size out of range", func(t *testing.T) {
		for _, ms := range []int{0, 10241} {
			cfg := &GatewayLogRotationConfig{Enabled: true, Frequency: "monthly", RetentionDays: 30, MaxSizeMB: ms}
			if err := validateGatewayLogRotationConfig(cfg); err == nil {
				t.Errorf("max size %d should fail", ms)
			}
		}
	})
}

func pcInt(i int) *int    { return &i }
func pcBool(b bool) *bool { return &b }

func TestValidateDNSSyncSourceRequest(t *testing.T) {
	cases := []struct {
		name   string
		req    *dnsSyncSourceRequest
		wantOK bool
	}{
		{"valid adguard", &dnsSyncSourceRequest{Type: "adguard", URL: "http://h"}, true},
		{"valid pihole upper+space", &dnsSyncSourceRequest{Type: " PiHole ", URL: "http://h"}, true},
		{"bad type", &dnsSyncSourceRequest{Type: "unbound", URL: "http://h"}, false},
		{"missing url", &dnsSyncSourceRequest{Type: "adguard", URL: "  "}, false},
		{"negative priority", &dnsSyncSourceRequest{Type: "adguard", URL: "http://h", Priority: pcInt(-1)}, false},
		{"zero priority ok", &dnsSyncSourceRequest{Type: "adguard", URL: "http://h", Priority: pcInt(0)}, true},
		{"interval too low", &dnsSyncSourceRequest{Type: "adguard", URL: "http://h", SyncIntervalSeconds: pcInt(29)}, false},
		{"interval ok", &dnsSyncSourceRequest{Type: "adguard", URL: "http://h", SyncIntervalSeconds: pcInt(30)}, true},
	}
	for _, c := range cases {
		_, ok := validateDNSSyncSourceRequest(c.req)
		if ok != c.wantOK {
			t.Errorf("%s: validateDNSSyncSourceRequest ok = %v, want %v", c.name, ok, c.wantOK)
		}
	}
}

func TestValueOrAndValueOrBool(t *testing.T) {
	if got := valueOr(nil, 7); got != 7 {
		t.Errorf("valueOr(nil,7) = %d, want 7", got)
	}
	if got := valueOr(pcInt(3), 7); got != 3 {
		t.Errorf("valueOr(3,7) = %d, want 3", got)
	}
	if got := valueOrBool(nil, true); got != true {
		t.Errorf("valueOrBool(nil,true) = %v, want true", got)
	}
	if got := valueOrBool(pcBool(false), true); got != false {
		t.Errorf("valueOrBool(false,true) = %v, want false", got)
	}
}

func TestValidateWireGuardKey(t *testing.T) {
	t.Run("required but empty", func(t *testing.T) {
		if err := validateWireGuardKey("", "public_key", true); err == nil {
			t.Error("empty required key should fail")
		}
	})
	t.Run("optional empty ok", func(t *testing.T) {
		if err := validateWireGuardKey("", "private_key", false); err != nil {
			t.Errorf("empty optional key should pass, got %v", err)
		}
	})
	t.Run("placeholder rejected", func(t *testing.T) {
		if err := validateWireGuardKey("YOUR_PUBLIC_KEY_HERE_PLACEHOLDER_PADDING==", "public_key", true); err == nil {
			t.Error("placeholder key should fail")
		}
	})
	t.Run("wrong length", func(t *testing.T) {
		if err := validateWireGuardKey("abc", "public_key", true); err == nil {
			t.Error("short key should fail")
		}
	})
	t.Run("not base64", func(t *testing.T) {
		bad := strings.Repeat("$", 44)
		if err := validateWireGuardKey(bad, "public_key", true); err == nil {
			t.Error("non-base64 key should fail")
		}
	})
	t.Run("all zeros rejected", func(t *testing.T) {
		zeros := base64.StdEncoding.EncodeToString(make([]byte, 32))
		if err := validateWireGuardKey(zeros, "public_key", true); err == nil {
			t.Error("all-zero key should fail")
		}
	})
	t.Run("valid key", func(t *testing.T) {
		if err := validateWireGuardKey(validWGKey, "public_key", true); err != nil {
			t.Errorf("valid key should pass, got %v", err)
		}
	})
}

func TestValidateAddPeerRequestPure(t *testing.T) {
	g := &Gateway{}

	t.Run("client full tunnel valid", func(t *testing.T) {
		req := &AddPeerRequest{
			PublicKey:     validWGKey,
			WgInterfaceIP: "10.0.0.2/32",
			TunnelType:    "full",
		}
		if err := g.validateAddPeerRequest(req, false); err != nil {
			t.Errorf("valid client request should pass, got %v", err)
		}
	})
	t.Run("client missing wg ip", func(t *testing.T) {
		req := &AddPeerRequest{PublicKey: validWGKey, TunnelType: "full"}
		if err := g.validateAddPeerRequest(req, false); err == nil {
			t.Error("missing wg_interface_ip should fail")
		}
	})
	t.Run("client bad tunnel type", func(t *testing.T) {
		req := &AddPeerRequest{PublicKey: validWGKey, WgInterfaceIP: "10.0.0.2/32", TunnelType: "weird"}
		if err := g.validateAddPeerRequest(req, false); err == nil {
			t.Error("bad tunnel_type should fail")
		}
	})
	t.Run("split tunnel needs networks", func(t *testing.T) {
		req := &AddPeerRequest{PublicKey: validWGKey, WgInterfaceIP: "10.0.0.2/32", TunnelType: "split"}
		if err := g.validateAddPeerRequest(req, false); err == nil {
			t.Error("split tunnel with no networks should fail")
		}
	})
	t.Run("split tunnel with networks ok", func(t *testing.T) {
		req := &AddPeerRequest{PublicKey: validWGKey, WgInterfaceIP: "10.0.0.2/32", TunnelType: "split", ServerNetworks: "192.168.0.0/24"}
		if err := g.validateAddPeerRequest(req, false); err != nil {
			t.Errorf("split tunnel with networks should pass, got %v", err)
		}
	})
	t.Run("vpn provider requires endpoint", func(t *testing.T) {
		req := &AddPeerRequest{PublicKey: validWGKey}
		if err := g.validateAddPeerRequest(req, true); err == nil {
			t.Error("vpn provider without endpoint should fail")
		}
	})
	t.Run("vpn provider endpoint needs port", func(t *testing.T) {
		req := &AddPeerRequest{PublicKey: validWGKey, Endpoint: "vpn.example.com"}
		if err := g.validateAddPeerRequest(req, true); err == nil {
			t.Error("vpn provider endpoint without port should fail")
		}
	})
	t.Run("vpn provider valid endpoint", func(t *testing.T) {
		req := &AddPeerRequest{PublicKey: validWGKey, Endpoint: "vpn.example.com:51820"}
		if err := g.validateAddPeerRequest(req, true); err != nil {
			t.Errorf("valid vpn provider should pass, got %v", err)
		}
	})
	t.Run("bad public key", func(t *testing.T) {
		req := &AddPeerRequest{PublicKey: "tooshort", WgInterfaceIP: "10.0.0.2/32", TunnelType: "full"}
		if err := g.validateAddPeerRequest(req, false); err == nil {
			t.Error("bad public key should fail")
		}
	})
}

func TestBuildAllowedIPsPure(t *testing.T) {
	g := &Gateway{}
	cases := []struct {
		name string
		req  *AddPeerRequest
		want []string
	}{
		{"both", &AddPeerRequest{WgInterfaceIP: "10.0.0.2/32", WgInterfaceIPv6: "fd00::2/128"}, []string{"10.0.0.2/32", "fd00::2/128"}},
		{"v4 only", &AddPeerRequest{WgInterfaceIP: "10.0.0.2/32"}, []string{"10.0.0.2/32"}},
		{"none", &AddPeerRequest{}, nil},
	}
	for _, c := range cases {
		got := g.buildAllowedIPs(c.req)
		if len(got) != len(c.want) {
			t.Errorf("%s: buildAllowedIPs len = %d, want %d (%v)", c.name, len(got), len(c.want), got)
			continue
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("%s: buildAllowedIPs[%d] = %q, want %q", c.name, i, got[i], c.want[i])
			}
		}
	}
}

func TestCollectIDs(t *testing.T) {
	in := []*AgentConnection{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	got := collectIDs(in)
	want := []string{"a", "b", "c"}
	if len(got) != len(want) {
		t.Fatalf("collectIDs len = %d, want %d", len(got), len(want))
	}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("collectIDs[%d] = %q, want %q", i, got[i], want[i])
		}
	}
	if got := collectIDs(nil); len(got) != 0 {
		t.Errorf("collectIDs(nil) len = %d, want 0", len(got))
	}
}

func TestParseDLQFilter(t *testing.T) {
	h := &DLQAPIHandlers{}

	t.Run("defaults", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/dlq", nil)
		f, err := h.parseDLQFilter(r)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if f.Limit != 100 {
			t.Errorf("default limit = %d, want 100", f.Limit)
		}
	})

	t.Run("string and int filters", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/dlq?command_type=ping&agent_id=ag1&min_retry_count=2&max_retry_count=5&limit=50&offset=10&sort_by=created_at&sort_order=desc", nil)
		f, err := h.parseDLQFilter(r)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if f.CommandType != "ping" || f.AgentID != "ag1" {
			t.Errorf("string filters wrong: %+v", f)
		}
		if f.MinRetryCount == nil || *f.MinRetryCount != 2 {
			t.Errorf("min_retry_count = %v, want 2", f.MinRetryCount)
		}
		if f.MaxRetryCount == nil || *f.MaxRetryCount != 5 {
			t.Errorf("max_retry_count = %v, want 5", f.MaxRetryCount)
		}
		if f.Limit != 50 || f.Offset != 10 {
			t.Errorf("limit/offset = %d/%d, want 50/10", f.Limit, f.Offset)
		}
		if f.SortBy != "created_at" || f.SortOrder != "desc" {
			t.Errorf("sort = %q/%q", f.SortBy, f.SortOrder)
		}
	})

	t.Run("invalid command id", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/dlq?command_id=not-a-uuid", nil)
		if _, err := h.parseDLQFilter(r); err == nil {
			t.Error("invalid command_id should error")
		}
	})

	t.Run("invalid min retry", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/dlq?min_retry_count=abc", nil)
		if _, err := h.parseDLQFilter(r); err == nil {
			t.Error("invalid min_retry_count should error")
		}
	})

	t.Run("invalid limit too big", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/dlq?limit=99999", nil)
		if _, err := h.parseDLQFilter(r); err == nil {
			t.Error("limit > 1000 should error")
		}
	})

	t.Run("invalid offset negative", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/dlq?offset=-5", nil)
		if _, err := h.parseDLQFilter(r); err == nil {
			t.Error("negative offset should error")
		}
	})

	t.Run("invalid created_after format", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/dlq?created_after=yesterday", nil)
		if _, err := h.parseDLQFilter(r); err == nil {
			t.Error("bad created_after should error")
		}
	})
}

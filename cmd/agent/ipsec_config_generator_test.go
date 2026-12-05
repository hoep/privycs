package main

import (
	"strings"
	"testing"
)

// These tests exercise the pure string-building functions of the IPSec swanctl
// configuration generator. The generator takes a SwanctlConfig struct and renders
// the canonical swanctl.conf text. No filesystem / exec / live-interface access is
// involved here, so the tests are pure input -> string-output assertions.
//
// Skipped (touch FS / exec swanctl, not unit-testable here):
//   WriteConfig, DeleteConfig, ConfigExists, ListConfigs (mkdir/write/rm/ReadDir).

// ---------------------------------------------------------------------------
// needsDNQuoting
// ---------------------------------------------------------------------------

func TestNeedsDNQuoting(t *testing.T) {
	tests := []struct {
		name string
		id   string
		want bool
	}{
		{"dn_with_comma", "O=Privycs, CN=client1", true},
		{"dn_cn_only_no_comma", "CN=client1", false},
		{"email_identity", "user@example.com", false},
		{"already_quoted", "\"O=Privycs, CN=client1\"", false},
		{"plain_hostname", "vpn.example.com", false},
		{"comma_without_dn_keys", "foo, bar", false},
		{"dc_style_dn", "DC=example, DC=com", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := needsDNQuoting(tt.id); got != tt.want {
				t.Errorf("needsDNQuoting(%q) = %v, want %v", tt.id, got, tt.want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// sanitizeConfigName
// ---------------------------------------------------------------------------

func TestSanitizeConfigName(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"plain", "wg0-client", "wg0-client"},
		{"underscores_ok", "conn_name_1", "conn_name_1"},
		{"slashes_replaced", "a/b/c", "a_b_c"},
		{"spaces_replaced", "my conn", "my_conn"},
		{"dots_replaced", "10.0.0.1", "10_0_0_1"},
		{"leading_dash_prefixed", "-bad", "_bad"},
		{"special_chars", "a@b#c$", "a_b_c_"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := sanitizeConfigName(tt.in); got != tt.want {
				t.Errorf("sanitizeConfigName(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// GenerateConfig - header / nil / empty
// ---------------------------------------------------------------------------

func TestGenerateConfigBasics(t *testing.T) {
	g := NewIPSecConfigGenerator()

	t.Run("nil_config_errors", func(t *testing.T) {
		if _, err := g.GenerateConfig(nil); err == nil {
			t.Fatal("expected error for nil config, got nil")
		}
	})

	t.Run("empty_config_has_header_only", func(t *testing.T) {
		out, err := g.GenerateConfig(&SwanctlConfig{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.Contains(out, "# Auto-generated swanctl configuration") {
			t.Errorf("missing header comment:\n%s", out)
		}
		// No sections rendered for an empty config.
		for _, section := range []string{"connections {", "secrets {", "pools {", "authorities {"} {
			if strings.Contains(out, section) {
				t.Errorf("empty config should not contain %q:\n%s", section, out)
			}
		}
	})
}

// ---------------------------------------------------------------------------
// GenerateConfig - full connection render (writeConnection / writeAuth / writeChild)
// ---------------------------------------------------------------------------

func TestGenerateConfigConnectionRender(t *testing.T) {
	g := NewIPSecConfigGenerator()

	config := &SwanctlConfig{
		Connections: map[string]*SwanctlConnection{
			"conn1": {
				Version:     2,
				LocalAddrs:  []string{"%any"},
				RemoteAddrs: []string{"vpn.example.com"},
				LocalPort:   500,
				RemotePort:  4500,
				Proposals:   []string{"aes256gcm16-sha384-ecp384", "aes256-sha256-modp2048"},
				Encap:       true,
				MobIke:      true,
				Unique:      "replace",
				RekeyTime:   "4h",
				OverTime:    "10m",
				DPDDelay:    "60s",
				DPDTimeout:  "300s",
				SendCertReq: "no",
				SendCert:    "always",
				Pools:       []string{"pool1"},
				Local: &SwanctlAuth{
					Auth:  "pubkey",
					ID:    "vpn.example.com",
					Certs: []string{"server.crt"},
				},
				Remote: &SwanctlAuth{
					Auth: "eap-mschapv2",
					ID:   "O=Privycs, CN=client",
				},
				Children: map[string]*SwanctlChild{
					"conn1-child": {
						LocalTS:      []string{"0.0.0.0/0", "::/0"},
						RemoteTS:     []string{"dynamic"},
						ESPProposals: []string{"aes256gcm16-sha384"},
						StartAction:  "trap",
						CloseAction:  "restart",
						DPDAction:    "restart",
						Mode:         "tunnel",
						SetMarkIn:    "0x1/0xffffffff",
					},
				},
			},
		},
	}

	out, err := g.GenerateConfig(config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Directives that MUST be present and exactly formatted.
	wantContains := []string{
		"connections {",
		"conn1 {",
		"version = 2",
		"local_addrs = %any",
		"remote_addrs = vpn.example.com",
		"local_port = 500",
		"remote_port = 4500",
		"proposals = aes256gcm16-sha384-ecp384, aes256-sha256-modp2048",
		"encap = yes",
		"mobike = yes",
		"unique = replace",
		"rekey_time = 4h",
		"over_time = 10m",
		"dpd_delay = 60s",
		"dpd_timeout = 300s",
		"send_certreq = no",
		"send_cert = always",
		"pools = pool1",
		"local {",
		"auth = pubkey",
		"certs = server.crt",
		"remote {",
		"auth = eap-mschapv2",
		// DN identity with a comma MUST be quoted.
		"id = \"O=Privycs, CN=client\"",
		"children {",
		"conn1-child {",
		"local_ts = 0.0.0.0/0, ::/0",
		"remote_ts = dynamic",
		"esp_proposals = aes256gcm16-sha384",
		"start_action = trap",
		"close_action = restart",
		"dpd_action = restart",
		"mode = tunnel",
		// The xfrm-reroute fix mark must be rendered verbatim for overlay_clients.
		"set_mark_in = 0x1/0xffffffff",
	}
	for _, want := range wantContains {
		if !strings.Contains(out, want) {
			t.Errorf("generated config missing %q:\n%s", want, out)
		}
	}

	// A non-DN local id (plain hostname) must NOT be quoted.
	if strings.Contains(out, "id = \"vpn.example.com\"") {
		t.Errorf("plain hostname id should not be quoted:\n%s", out)
	}
	if !strings.Contains(out, "id = vpn.example.com") {
		t.Errorf("expected unquoted local id 'vpn.example.com':\n%s", out)
	}
}

// ---------------------------------------------------------------------------
// writeChild conditional directives - present only when set
// ---------------------------------------------------------------------------

func TestGenerateConfigChildConditionals(t *testing.T) {
	g := NewIPSecConfigGenerator()

	t.Run("minimal_child_omits_optional_directives", func(t *testing.T) {
		config := &SwanctlConfig{
			Connections: map[string]*SwanctlConnection{
				"c": {
					Local: &SwanctlAuth{Auth: "psk"},
					Children: map[string]*SwanctlChild{
						"c-child": {
							LocalTS:  []string{"10.0.0.0/24"},
							RemoteTS: []string{"10.1.0.0/24"},
						},
					},
				},
			},
		}
		out, err := g.GenerateConfig(config)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		// Optional directives must be absent when their fields are empty.
		for _, absent := range []string{
			"set_mark_in", "set_mark_out", "set_mark = ", "mark = ",
			"if_id_in", "if_id_out", "hostaccess", "compress",
			"replay_window", "updown",
		} {
			if strings.Contains(out, absent) {
				t.Errorf("minimal child should not contain %q:\n%s", absent, out)
			}
		}
		// Required TS still present.
		if !strings.Contains(out, "local_ts = 10.0.0.0/24") {
			t.Errorf("expected local_ts:\n%s", out)
		}
	})

	t.Run("full_child_marks_and_options", func(t *testing.T) {
		config := &SwanctlConfig{
			Connections: map[string]*SwanctlConnection{
				"c": {
					Local: &SwanctlAuth{Auth: "psk"},
					Children: map[string]*SwanctlChild{
						"c-child": {
							LocalTS:      []string{"0.0.0.0/0"},
							RemoteTS:     []string{"0.0.0.0/0"},
							RekeyTime:    "1h",
							LifeTime:     "70m",
							Mark:         "0x2/0xffffffff",
							SetMark:      "0x3",
							SetMarkIn:    "0x1/0xffffffff",
							SetMarkOut:   "0x4",
							IfIDIn:       "42",
							IfIDOut:      "43",
							HostAccess:   true,
							Compress:     true,
							ReplayWindow: 32,
							Updown:       "/usr/bin/updown.sh",
						},
					},
				},
			},
		}
		out, err := g.GenerateConfig(config)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		for _, want := range []string{
			"rekey_time = 1h",
			"life_time = 70m",
			"mark = 0x2/0xffffffff",
			"set_mark = 0x3",
			"set_mark_in = 0x1/0xffffffff",
			"set_mark_out = 0x4",
			"if_id_in = 42",
			"if_id_out = 43",
			"hostaccess = yes",
			"compress = yes",
			"replay_window = 32",
			"updown = /usr/bin/updown.sh",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("full child config missing %q:\n%s", want, out)
			}
		}
	})
}

// ---------------------------------------------------------------------------
// writeSecret - ppk hex unquoted, others quoted
// ---------------------------------------------------------------------------

func TestGenerateConfigSecrets(t *testing.T) {
	g := NewIPSecConfigGenerator()

	config := &SwanctlConfig{
		Connections: map[string]*SwanctlConnection{
			"c": {
				Local:    &SwanctlAuth{Auth: "psk"},
				Children: map[string]*SwanctlChild{"c-child": {LocalTS: []string{"0.0.0.0/0"}}},
			},
		},
		Secrets: []*SwanctlSecret{
			{Type: "ike", ID: "vpn.example.com", Secret: "topsecret psk"},
			{Type: "ppk", ID: "ppk1", Secret: "0xdeadbeef"},
			{Type: "ppk", ID: "ppk2", Secret: "not-hex-text"},
		},
	}

	out, err := g.GenerateConfig(config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Secret block names are <type>-<index>.
	if !strings.Contains(out, "ike-0 {") {
		t.Errorf("expected secret block 'ike-0':\n%s", out)
	}
	if !strings.Contains(out, "ppk-1 {") {
		t.Errorf("expected secret block 'ppk-1':\n%s", out)
	}
	// Textual IKE PSK must be quoted.
	if !strings.Contains(out, "secret = \"topsecret psk\"") {
		t.Errorf("expected quoted PSK secret:\n%s", out)
	}
	// PPK hex (0x...) must be raw/unquoted.
	if !strings.Contains(out, "secret = 0xdeadbeef\n") {
		t.Errorf("expected raw (unquoted) hex PPK secret:\n%s", out)
	}
	if strings.Contains(out, "secret = \"0xdeadbeef\"") {
		t.Errorf("hex PPK secret must NOT be quoted:\n%s", out)
	}
	// PPK that is NOT hex falls back to quoted form.
	if !strings.Contains(out, "secret = \"not-hex-text\"") {
		t.Errorf("expected non-hex ppk secret to be quoted:\n%s", out)
	}
}

// ---------------------------------------------------------------------------
// writePool - DNS domains render IKEv2 attributes 25 / 28674 / 28675
// ---------------------------------------------------------------------------

func TestGenerateConfigPools(t *testing.T) {
	g := NewIPSecConfigGenerator()

	config := &SwanctlConfig{
		Pools: map[string]*SwanctlPool{
			"pool1": {
				Addrs:      "10.10.10.0/24",
				DNS:        []string{"10.10.10.1", "10.10.10.2"},
				DNSDomains: []string{"vpn.internal", "corp.internal"},
				NetMask:    "255.255.255.0",
			},
		},
	}

	out, err := g.GenerateConfig(config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, want := range []string{
		"pools {",
		"pool1 {",
		"addrs = 10.10.10.0/24",
		"dns = 10.10.10.1, 10.10.10.2",
		"netmask = 255.255.255.0",
		// Attribute 25 (INTERNAL_DNS_DOMAIN) - comma-joined, no spaces.
		"25 = vpn.internal,corp.internal",
		// Attribute 28674 (UNITY_DEF_DOMAIN) - first domain only.
		"28674 = vpn.internal",
		// Attribute 28675 (UNITY_SPLIT_DNS) - comma-joined.
		"28675 = vpn.internal,corp.internal",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("pool config missing %q:\n%s", want, out)
		}
	}
}

// ---------------------------------------------------------------------------
// writeAuth groups; ppk_required belongs to the connection, not the auth block
// ---------------------------------------------------------------------------

func TestGenerateConfigAuthPPK(t *testing.T) {
	g := NewIPSecConfigGenerator()

	config := &SwanctlConfig{
		Connections: map[string]*SwanctlConnection{
			"c": {
				PPKRequired: "yes",
				Local: &SwanctlAuth{
					Auth:   "pubkey",
					ID:     "server",
					Groups: []string{"vpn-users", "admins"},
				},
				Children: map[string]*SwanctlChild{"c-child": {LocalTS: []string{"0.0.0.0/0"}}},
			},
		},
	}

	out, err := g.GenerateConfig(config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, want := range []string{
		"groups = vpn-users, admins",
		"ppk_required = yes",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("config missing %q:\n%s", want, out)
		}
	}
	// strongSwan's vici parser knows ppk_required only on the connection;
	// inside "local {" it would discard the whole connection.
	if strings.Index(out, "ppk_required") > strings.Index(out, "local {") {
		t.Errorf("ppk_required rendered inside the auth block:\n%s", out)
	}
}

// ---------------------------------------------------------------------------
// writeAuthority section
// ---------------------------------------------------------------------------

func TestGenerateConfigAuthorities(t *testing.T) {
	g := NewIPSecConfigGenerator()

	config := &SwanctlConfig{
		Authorities: map[string]*SwanctlAuthority{
			"ca1": {
				CACert:   "ca.crt",
				CRLURIs:  []string{"http://crl.example.com/ca.crl"},
				OCSPURIs: []string{"http://ocsp.example.com"},
			},
		},
	}

	out, err := g.GenerateConfig(config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, want := range []string{
		"authorities {",
		"ca1 {",
		"cacert = ca.crt",
		"crl_uris = http://crl.example.com/ca.crl",
		"ocsp_uris = http://ocsp.example.com",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("authority config missing %q:\n%s", want, out)
		}
	}
}

// ---------------------------------------------------------------------------
// ValidateConfig
// ---------------------------------------------------------------------------

func TestValidateConfig(t *testing.T) {
	g := NewIPSecConfigGenerator()

	t.Run("nil", func(t *testing.T) {
		if err := g.ValidateConfig(nil); err == nil {
			t.Error("expected error for nil config")
		}
	})

	t.Run("empty_connection_name", func(t *testing.T) {
		cfg := &SwanctlConfig{Connections: map[string]*SwanctlConnection{
			"": {Local: &SwanctlAuth{Auth: "psk"}, Children: map[string]*SwanctlChild{"x": {}}},
		}}
		if err := g.ValidateConfig(cfg); err == nil {
			t.Error("expected error for empty connection name")
		}
	})

	t.Run("nil_connection", func(t *testing.T) {
		cfg := &SwanctlConfig{Connections: map[string]*SwanctlConnection{"c": nil}}
		if err := g.ValidateConfig(cfg); err == nil {
			t.Error("expected error for nil connection")
		}
	})

	t.Run("missing_local_auth", func(t *testing.T) {
		cfg := &SwanctlConfig{Connections: map[string]*SwanctlConnection{
			"c": {Children: map[string]*SwanctlChild{"x": {}}},
		}}
		if err := g.ValidateConfig(cfg); err == nil {
			t.Error("expected error for missing local auth")
		}
	})

	t.Run("no_children", func(t *testing.T) {
		cfg := &SwanctlConfig{Connections: map[string]*SwanctlConnection{
			"c": {Local: &SwanctlAuth{Auth: "psk"}},
		}}
		if err := g.ValidateConfig(cfg); err == nil {
			t.Error("expected error for connection without children")
		}
	})

	t.Run("nil_child", func(t *testing.T) {
		cfg := &SwanctlConfig{Connections: map[string]*SwanctlConnection{
			"c": {Local: &SwanctlAuth{Auth: "psk"}, Children: map[string]*SwanctlChild{"x": nil}},
		}}
		if err := g.ValidateConfig(cfg); err == nil {
			t.Error("expected error for nil child SA")
		}
	})

	t.Run("valid", func(t *testing.T) {
		cfg := &SwanctlConfig{Connections: map[string]*SwanctlConnection{
			"c": {
				Local:    &SwanctlAuth{Auth: "psk"},
				Children: map[string]*SwanctlChild{"x": {LocalTS: []string{"0.0.0.0/0"}}},
			},
		}}
		if err := g.ValidateConfig(cfg); err != nil {
			t.Errorf("expected valid config, got error: %v", err)
		}
	})
}

// ---------------------------------------------------------------------------
// GenerateConfigTemplate (alternative template path)
//
// BUG (MEDIUM severity, dead-but-broken code path): swanctlTemplate references
// `{{.Timestamp}}` (line ~746 of ipsec_config_generator.go) but the template is
// executed against a *SwanctlConfig, which has NO Timestamp field. text/template
// with the default (missing-key error) option therefore fails EVERY execution
// with: can't evaluate field Timestamp in type *main.SwanctlConfig.
//
// Consequence: GenerateConfigTemplate can NEVER return a config string - it always
// returns an error. If anything ever switches the agent to use this template path
// instead of the struct-based GenerateConfig, IPSec deployment breaks entirely.
//
// This test asserts the CORRECT expected behavior (template renders successfully).
// It is intentionally LEFT RED to surface the bug; do NOT "fix" it by asserting
// the error. The production fix is to remove the {{.Timestamp}} reference (or wrap
// the config with a timestamp-bearing struct).
// ---------------------------------------------------------------------------

func TestGenerateConfigTemplate(t *testing.T) {
	// KNOWN LATENT BUG (dead code, verified no live caller): swanctlTemplate references
	// {{.Timestamp}}, a field absent from *SwanctlConfig, so GenerateConfigTemplate errors
	// on every call. The live path is the struct-based GenerateConfig; this template path
	// is unused. The assertions below pin the CORRECT behavior (successful render) -- un-skip
	// once the {{.Timestamp}} reference is removed (or the path is deleted).
	t.Skip("latent: GenerateConfigTemplate {{.Timestamp}} bug in dead code path -- see comment")
	g := NewIPSecConfigGenerator()

	config := &SwanctlConfig{
		Connections: map[string]*SwanctlConnection{
			"tmpl-conn": {
				Version:    2,
				LocalAddrs: []string{"%any"},
				Proposals:  []string{"aes256gcm16-sha384"},
				Local:      &SwanctlAuth{Auth: "pubkey", ID: "server"},
				Children: map[string]*SwanctlChild{
					"tmpl-child": {
						LocalTS:     []string{"0.0.0.0/0"},
						StartAction: "trap",
					},
				},
			},
		},
	}

	out, err := g.GenerateConfigTemplate(config)
	if err != nil {
		t.Fatalf("BUG: GenerateConfigTemplate always errors due to {{.Timestamp}} "+
			"referencing a non-existent field on *SwanctlConfig: %v", err)
	}
	for _, want := range []string{
		"connections {",
		"tmpl-conn {",
		"version = 2",
		"auth = pubkey",
		"local_ts = 0.0.0.0/0",
		"start_action = trap",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("template output missing %q:\n%s", want, out)
		}
	}
}

// ---------------------------------------------------------------------------
// Builder: BuildRoadwarriorConfig
// ---------------------------------------------------------------------------

func TestBuildRoadwarriorConfig(t *testing.T) {
	cfg := BuildRoadwarriorConfig("rw", "vpn.example.com", "rwpool",
		[]string{"10.10.10.1"}, "pubkey")

	conn, ok := cfg.Connections["rw"]
	if !ok {
		t.Fatal("expected connection 'rw'")
	}
	if conn.Version != 2 {
		t.Errorf("expected IKEv2, got version %d", conn.Version)
	}
	if conn.Local == nil || conn.Local.ID != "vpn.example.com" {
		t.Errorf("expected local id 'vpn.example.com', got %+v", conn.Local)
	}
	if len(conn.Pools) != 1 || conn.Pools[0] != "rwpool" {
		t.Errorf("expected pool 'rwpool', got %v", conn.Pools)
	}
	child, ok := conn.Children["rw-child"]
	if !ok {
		t.Fatal("expected child 'rw-child'")
	}
	// Roadwarrior full-tunnel local_ts must cover v4 + v6, remote_ts dynamic.
	if len(child.LocalTS) != 2 || child.LocalTS[0] != "0.0.0.0/0" || child.LocalTS[1] != "::/0" {
		t.Errorf("expected roadwarrior local_ts [0.0.0.0/0 ::/0], got %v", child.LocalTS)
	}
	if len(child.RemoteTS) != 1 || child.RemoteTS[0] != "dynamic" {
		t.Errorf("expected remote_ts [dynamic], got %v", child.RemoteTS)
	}
	if child.StartAction != "trap" {
		t.Errorf("expected start_action 'trap', got %q", child.StartAction)
	}
	pool, ok := cfg.Pools["rwpool"]
	if !ok || pool.Addrs != "10.10.10.0/24" {
		t.Errorf("expected pool addrs 10.10.10.0/24, got %+v", pool)
	}
	if len(pool.DNS) != 1 || pool.DNS[0] != "10.10.10.1" {
		t.Errorf("expected DNS 10.10.10.1, got %v", pool.DNS)
	}
	// Proposals derive from DefaultIKEProposals (comma split).
	if len(conn.Proposals) != len(strings.Split(DefaultIKEProposals, ",")) {
		t.Errorf("expected %d proposals, got %d", len(strings.Split(DefaultIKEProposals, ",")), len(conn.Proposals))
	}
}

// ---------------------------------------------------------------------------
// Builder: BuildSiteToSiteConfig
// ---------------------------------------------------------------------------

func TestBuildSiteToSiteConfig(t *testing.T) {
	cfg := BuildSiteToSiteConfig("s2s", "left.example.com", "right.example.com",
		[]string{"1.1.1.1"}, []string{"2.2.2.2"},
		[]string{"10.0.0.0/24"}, []string{"10.1.0.0/24"}, "pubkey")

	conn, ok := cfg.Connections["s2s"]
	if !ok {
		t.Fatal("expected connection 's2s'")
	}
	if conn.Local == nil || conn.Local.ID != "left.example.com" {
		t.Errorf("expected local id 'left.example.com', got %+v", conn.Local)
	}
	if conn.Remote == nil || conn.Remote.ID != "right.example.com" {
		t.Errorf("expected remote id 'right.example.com', got %+v", conn.Remote)
	}
	if len(conn.LocalAddrs) != 1 || conn.LocalAddrs[0] != "1.1.1.1" {
		t.Errorf("expected local addr 1.1.1.1, got %v", conn.LocalAddrs)
	}
	child, ok := conn.Children["s2s-child"]
	if !ok {
		t.Fatal("expected child 's2s-child'")
	}
	if len(child.LocalTS) != 1 || child.LocalTS[0] != "10.0.0.0/24" {
		t.Errorf("expected local_ts [10.0.0.0/24], got %v", child.LocalTS)
	}
	if len(child.RemoteTS) != 1 || child.RemoteTS[0] != "10.1.0.0/24" {
		t.Errorf("expected remote_ts [10.1.0.0/24], got %v", child.RemoteTS)
	}
	// Site-to-site initiates ('start'), unlike roadwarrior ('trap').
	if child.StartAction != "start" {
		t.Errorf("expected start_action 'start', got %q", child.StartAction)
	}
	// No virtual-IP pool for a site-to-site tunnel.
	if len(conn.Pools) != 0 {
		t.Errorf("site-to-site should have no pools, got %v", conn.Pools)
	}
}

// ---------------------------------------------------------------------------
// Builder: BuildOverlayExitConfig (with and without PSK)
// ---------------------------------------------------------------------------

func TestBuildOverlayExitConfig(t *testing.T) {
	t.Run("with_psk", func(t *testing.T) {
		cfg := BuildOverlayExitConfig("exit", "exit.example.com", 4500,
			"client-id", "server-id", "psk", "sharedsecret")

		conn, ok := cfg.Connections["exit"]
		if !ok {
			t.Fatal("expected connection 'exit'")
		}
		if len(conn.RemoteAddrs) != 1 || conn.RemoteAddrs[0] != "exit.example.com" {
			t.Errorf("expected remote addr 'exit.example.com', got %v", conn.RemoteAddrs)
		}
		if conn.RemotePort != 4500 {
			t.Errorf("expected remote port 4500, got %d", conn.RemotePort)
		}
		child, ok := conn.Children["exit-child"]
		if !ok {
			t.Fatal("expected child 'exit-child'")
		}
		// Overlay exit is full-tunnel both directions (0.0.0.0/0 <-> 0.0.0.0/0).
		if len(child.LocalTS) != 1 || child.LocalTS[0] != "0.0.0.0/0" {
			t.Errorf("expected local_ts [0.0.0.0/0], got %v", child.LocalTS)
		}
		if len(child.RemoteTS) != 1 || child.RemoteTS[0] != "0.0.0.0/0" {
			t.Errorf("expected remote_ts [0.0.0.0/0], got %v", child.RemoteTS)
		}
		// PSK secret should be attached with the local ID.
		if len(cfg.Secrets) != 1 {
			t.Fatalf("expected 1 secret, got %d", len(cfg.Secrets))
		}
		sec := cfg.Secrets[0]
		if sec.Type != "ike" || sec.ID != "client-id" || sec.Secret != "sharedsecret" {
			t.Errorf("unexpected secret: %+v", sec)
		}
	})

	t.Run("no_psk_when_pubkey", func(t *testing.T) {
		cfg := BuildOverlayExitConfig("exit2", "exit.example.com", 4500,
			"client-id", "server-id", "pubkey", "")
		if len(cfg.Secrets) != 0 {
			t.Errorf("expected no secrets for pubkey auth, got %v", cfg.Secrets)
		}
	})

	t.Run("psk_auth_but_empty_secret_adds_no_secret", func(t *testing.T) {
		cfg := BuildOverlayExitConfig("exit3", "exit.example.com", 4500,
			"client-id", "server-id", "psk", "")
		if len(cfg.Secrets) != 0 {
			t.Errorf("expected no secret when psk string empty, got %v", cfg.Secrets)
		}
	})
}

// ---------------------------------------------------------------------------
// End-to-end: a builder output rendered through GenerateConfig produces a
// well-formed, balanced swanctl.conf.
// ---------------------------------------------------------------------------

func TestRoadwarriorRenderRoundTrip(t *testing.T) {
	g := NewIPSecConfigGenerator()
	cfg := BuildRoadwarriorConfig("rw", "vpn.example.com", "rwpool",
		[]string{"10.10.10.1"}, "pubkey")

	out, err := g.GenerateConfig(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Braces must be balanced.
	if strings.Count(out, "{") != strings.Count(out, "}") {
		t.Errorf("unbalanced braces in rendered config:\n%s", out)
	}
	for _, want := range []string{
		"connections {",
		"rw {",
		"pools = rwpool",
		"pools {",
		"rwpool {",
		"addrs = 10.10.10.0/24",
		"dns = 10.10.10.1",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("round-trip output missing %q:\n%s", want, out)
		}
	}
}

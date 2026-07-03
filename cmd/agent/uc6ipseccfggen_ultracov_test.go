package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// ============================================================================
// Coverage tests for cmd/agent/ipsec_config_generator.go
// Every top-level identifier is prefixed "Uc6IpsecCfgGen" to avoid collisions
// with the many other *_ultracov_test.go files in this package.
// Global var swaps (execCommand/writeFileWithSudo/mkdirWithSudo) => never
// t.Parallel(); always restore via t.Cleanup.
// ============================================================================

// Uc6IpsecCfgGenFullConfig returns a richly-populated SwanctlConfig that exercises
// every branch of the writer functions.
func Uc6IpsecCfgGenFullConfig() *SwanctlConfig {
	return &SwanctlConfig{
		Authorities: map[string]*SwanctlAuthority{
			"ca1": {
				Name:     "ca1",
				CACert:   "ca.pem",
				File:     "ca.pem",
				CRLURIs:  []string{"http://crl1", "http://crl2"},
				OCSPURIs: []string{"http://ocsp1"},
			},
		},
		Connections: map[string]*SwanctlConnection{
			"conn1": {
				Name:          "conn1",
				Version:       2,
				LocalAddrs:    []string{"%any"},
				RemoteAddrs:   []string{"1.2.3.4"},
				LocalPort:     500,
				RemotePort:    4500,
				Proposals:     []string{"aes256gcm16-sha384-ecp384"},
				Encap:         true,
				Fragmentation: "yes",
				MobIke:        true,
				Unique:        "replace",
				RekeyTime:     "4h",
				OverTime:      "10m",
				DPDDelay:      "60s",
				DPDTimeout:    "300s",
				SendCertReq:   "no",
				SendCert:      "always",
				Pools:         []string{"pool1"},
				Local: &SwanctlAuth{
					Auth:        "pubkey",
					ID:          "O=Privycs, CN=server",
					EAPType:     "eap-tls",
					Certs:       []string{"server.pem"},
					CACerts:     []string{"ca.pem"},
					Pubkeys:     []string{"pub.pem"},
					Groups:      []string{"admins"},
					PPKID:       "ppk-1",
					PPKRequired: "yes",
				},
				Remote: &SwanctlAuth{
					Auth: "eap-mschapv2",
					ID:   "user@example.com",
				},
				Children: map[string]*SwanctlChild{
					"child1": {
						Name:         "child1",
						LocalTS:      []string{"0.0.0.0/0", "::/0"},
						RemoteTS:     []string{"dynamic"},
						ESPProposals: []string{"aes256gcm16-sha384"},
						RekeyTime:    "1h",
						LifeTime:     "2h",
						Mode:         "tunnel",
						StartAction:  "trap",
						CloseAction:  "restart",
						DPDAction:    "restart",
						HostAccess:   true,
						ReplayWindow: 32,
						Compress:     true,
						Mark:         "0x1/0xffffffff",
						SetMark:      "0x2",
						SetMarkIn:    "0x1/0xffffffff",
						SetMarkOut:   "0x3",
						IfIDIn:       "42",
						IfIDOut:      "43",
						Updown:       "/etc/updown.sh",
					},
				},
			},
		},
		Secrets: []*SwanctlSecret{
			{Type: "ike", ID: "server", Secret: "topsecret", File: "psk.file", Owners: []string{"o1", "o2"}},
			{Type: "ppk", ID: "ppk-1", Secret: "0xdeadbeef"},
			{Type: "eap", ID: "user", Secret: "password with spaces"},
		},
		Pools: map[string]*SwanctlPool{
			"pool1": {
				Name:       "pool1",
				Addrs:      "10.10.10.0/24",
				DNS:        []string{"10.10.10.1", "10.10.10.2"},
				NBNS:       []string{"10.10.10.3"},
				DHCPServer: "10.10.10.4",
				NetMask:    "255.255.255.0",
				Split:      []string{"10.0.0.0/8"},
				DNSDomains: []string{"corp.local", "vpn.local"},
			},
		},
	}
}

func Uc6IpsecCfgGenTestGenerateConfigFull(t *testing.T) {
	g := NewIPSecConfigGenerator()
	out, err := g.GenerateConfig(Uc6IpsecCfgGenFullConfig())
	if err != nil {
		t.Fatalf("GenerateConfig: %v", err)
	}
	for _, want := range []string{
		"authorities {",
		"cacert = ca.pem",
		"crl_uris = http://crl1, http://crl2",
		"ocsp_uris = http://ocsp1",
		"connections {",
		"version = 2",
		"local_addrs = %any",
		"remote_addrs = 1.2.3.4",
		"local_port = 500",
		"remote_port = 4500",
		"encap = yes",
		"fragmentation = yes",
		"mobike = yes",
		"unique = replace",
		"rekey_time = 4h",
		"over_time = 10m",
		"dpd_delay = 60s",
		"dpd_timeout = 300s",
		"send_certreq = no",
		"send_cert = always",
		"pools = pool1",
		"auth = pubkey",
		"id = \"O=Privycs, CN=server\"", // DN quoting
		"ppk_id = ppk-1",
		"ppk_required = yes",
		"children {",
		"local_ts = 0.0.0.0/0, ::/0",
		"remote_ts = dynamic",
		"esp_proposals = aes256gcm16-sha384",
		"life_time = 2h",
		"mode = tunnel",
		"start_action = trap",
		"hostaccess = yes",
		"replay_window = 32",
		"compress = yes",
		"set_mark_in = 0x1/0xffffffff",
		"if_id_in = 42",
		"updown = /etc/updown.sh",
		"secrets {",
		"secret = \"topsecret\"",
		"secret = 0xdeadbeef", // ppk raw hex, no quotes
		"secret = \"password with spaces\"",
		"pools {",
		"addrs = 10.10.10.0/24",
		"dns = 10.10.10.1, 10.10.10.2",
		"nbns = 10.10.10.3",
		"dhcp = 10.10.10.4",
		"netmask = 255.255.255.0",
		"split = 10.0.0.0/8",
		"25 = corp.local,vpn.local",
		"28674 = corp.local",
		"28675 = corp.local,vpn.local",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("GenerateConfig output missing %q", want)
		}
	}
}

func Uc6IpsecCfgGenTestGenerateConfigNil(t *testing.T) {
	g := NewIPSecConfigGenerator()
	if _, err := g.GenerateConfig(nil); err == nil {
		t.Error("expected error for nil config")
	}
}

func Uc6IpsecCfgGenTestGenerateConfigEmpty(t *testing.T) {
	g := NewIPSecConfigGenerator()
	out, err := g.GenerateConfig(&SwanctlConfig{})
	if err != nil {
		t.Fatalf("GenerateConfig empty: %v", err)
	}
	if !strings.Contains(out, "Auto-generated") {
		t.Error("expected header comment for empty config")
	}
	// No sections should be emitted for empty maps.
	if strings.Contains(out, "connections {") || strings.Contains(out, "pools {") {
		t.Error("empty config should not emit connection/pool sections")
	}
}

func Uc6IpsecCfgGenTestNeedsDNQuoting(t *testing.T) {
	cases := []struct {
		id   string
		want bool
	}{
		{"O=Privycs, CN=server", true},
		{"CN=a, C=US", true},
		{"user@example.com", false},         // email
		{"\"O=Privycs, CN=x\"", false},      // already quoted
		{"CN=singlevalue", false},           // DN key but no comma
		{"plainidentity", false},            // no key=value, no comma
		{"OU=Eng, DC=corp, DC=local", true}, // multiple DN prefixes + comma
		{"just, a, list", false},            // commas but no DN prefix
	}
	for _, c := range cases {
		if got := needsDNQuoting(c.id); got != c.want {
			t.Errorf("needsDNQuoting(%q) = %v, want %v", c.id, got, c.want)
		}
	}
}

func Uc6IpsecCfgGenTestSanitizeConfigName(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"valid-name_1", "valid-name_1"},
		{"has spaces/and*chars", "has_spaces_and_chars"},
		{"-leadingdash", "_leadingdash"},
		{"clean123", "clean123"},
		{"a.b.c", "a_b_c"},
	}
	for _, c := range cases {
		if got := sanitizeConfigName(c.in); got != c.want {
			t.Errorf("sanitizeConfigName(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func Uc6IpsecCfgGenTestValidateConfig(t *testing.T) {
	g := NewIPSecConfigGenerator()

	if err := g.ValidateConfig(nil); err == nil {
		t.Error("nil config should be invalid")
	}

	// Empty name key.
	if err := g.ValidateConfig(&SwanctlConfig{
		Connections: map[string]*SwanctlConnection{"": {Local: &SwanctlAuth{Auth: "psk"}, Children: map[string]*SwanctlChild{"c": {}}}},
	}); err == nil {
		t.Error("empty connection name should be invalid")
	}

	// Nil connection.
	if err := g.ValidateConfig(&SwanctlConfig{
		Connections: map[string]*SwanctlConnection{"c1": nil},
	}); err == nil {
		t.Error("nil connection should be invalid")
	}

	// Missing local auth.
	if err := g.ValidateConfig(&SwanctlConfig{
		Connections: map[string]*SwanctlConnection{"c1": {Children: map[string]*SwanctlChild{"c": {}}}},
	}); err == nil {
		t.Error("missing local auth should be invalid")
	}

	// No children.
	if err := g.ValidateConfig(&SwanctlConfig{
		Connections: map[string]*SwanctlConnection{"c1": {Local: &SwanctlAuth{Auth: "psk"}}},
	}); err == nil {
		t.Error("missing children should be invalid")
	}

	// Empty child name.
	if err := g.ValidateConfig(&SwanctlConfig{
		Connections: map[string]*SwanctlConnection{"c1": {Local: &SwanctlAuth{Auth: "psk"}, Children: map[string]*SwanctlChild{"": {}}}},
	}); err == nil {
		t.Error("empty child name should be invalid")
	}

	// Nil child.
	if err := g.ValidateConfig(&SwanctlConfig{
		Connections: map[string]*SwanctlConnection{"c1": {Local: &SwanctlAuth{Auth: "psk"}, Children: map[string]*SwanctlChild{"ch": nil}}},
	}); err == nil {
		t.Error("nil child should be invalid")
	}

	// Valid.
	if err := g.ValidateConfig(&SwanctlConfig{
		Connections: map[string]*SwanctlConnection{"c1": {Local: &SwanctlAuth{Auth: "psk"}, Children: map[string]*SwanctlChild{"ch": {}}}},
	}); err != nil {
		t.Errorf("valid config should pass: %v", err)
	}
}

func Uc6IpsecCfgGenTestGenerateConfigTemplate(t *testing.T) {
	// The embedded template references {{.Timestamp}}, which is not a field of
	// SwanctlConfig, so template execution always fails. Exercise both the
	// parse-success path and the execute-error path.
	g := NewIPSecConfigGenerator()
	_, err := g.GenerateConfigTemplate(Uc6IpsecCfgGenFullConfig())
	if err == nil {
		t.Fatal("expected execute error from missing Timestamp field")
	}
	if !strings.Contains(err.Error(), "failed to execute template") {
		t.Errorf("unexpected error: %v", err)
	}
}

func Uc6IpsecCfgGenTestBuildRoadwarriorConfig(t *testing.T) {
	cfg := BuildRoadwarriorConfig("rw", "vpn.example.com", "rwpool", []string{"10.0.0.1"}, "pubkey")
	conn, ok := cfg.Connections["rw"]
	if !ok {
		t.Fatal("missing connection rw")
	}
	if conn.Version != 2 || conn.Local == nil || conn.Local.ID != "vpn.example.com" {
		t.Error("unexpected roadwarrior connection")
	}
	child, ok := conn.Children["rw-child"]
	if !ok || child.StartAction != "trap" || child.Mode != "tunnel" {
		t.Error("unexpected roadwarrior child")
	}
	pool, ok := cfg.Pools["rwpool"]
	if !ok || pool.Addrs != "10.10.10.0/24" || len(pool.DNS) != 1 {
		t.Error("unexpected roadwarrior pool")
	}
	// The whole config should render cleanly.
	if _, err := NewIPSecConfigGenerator().GenerateConfig(cfg); err != nil {
		t.Errorf("render roadwarrior: %v", err)
	}
}

func Uc6IpsecCfgGenTestBuildSiteToSiteConfig(t *testing.T) {
	cfg := BuildSiteToSiteConfig("s2s", "left", "right",
		[]string{"1.1.1.1"}, []string{"2.2.2.2"},
		[]string{"10.1.0.0/24"}, []string{"10.2.0.0/24"}, "psk")
	conn, ok := cfg.Connections["s2s"]
	if !ok {
		t.Fatal("missing connection s2s")
	}
	if conn.Local.ID != "left" || conn.Remote.ID != "right" {
		t.Error("unexpected s2s IDs")
	}
	child := conn.Children["s2s-child"]
	if child == nil || child.StartAction != "start" {
		t.Error("unexpected s2s child start action")
	}
	if len(child.LocalTS) != 1 || child.LocalTS[0] != "10.1.0.0/24" {
		t.Error("unexpected s2s local TS")
	}
	if cfg.Pools != nil {
		t.Error("s2s config should have no pools")
	}
}

func Uc6IpsecCfgGenTestBuildOverlayExitConfigWithPSK(t *testing.T) {
	cfg := BuildOverlayExitConfig("ovl", "exit.example.com", 4500, "local", "remote", "psk", "sharedkey")
	conn := cfg.Connections["ovl"]
	if conn == nil || conn.RemotePort != 4500 || conn.RemoteAddrs[0] != "exit.example.com" {
		t.Fatal("unexpected overlay connection")
	}
	if len(cfg.Secrets) != 1 || cfg.Secrets[0].Secret != "sharedkey" || cfg.Secrets[0].Type != "ike" {
		t.Error("expected PSK secret in overlay config")
	}
}

func Uc6IpsecCfgGenTestBuildOverlayExitConfigNoPSK(t *testing.T) {
	// psk auth but empty secret => no secrets block.
	cfg := BuildOverlayExitConfig("ovl", "exit.example.com", 500, "local", "remote", "psk", "")
	if cfg.Secrets != nil {
		t.Error("empty PSK should produce no secrets")
	}
	// non-psk auth with a psk value => still no secrets.
	cfg2 := BuildOverlayExitConfig("ovl2", "exit.example.com", 500, "local", "remote", "pubkey", "ignored")
	if cfg2.Secrets != nil {
		t.Error("non-psk auth should produce no secrets")
	}
}

func Uc6IpsecCfgGenTestWriteConfigSuccess(t *testing.T) {
	var mkdirPath string
	var writtenPath string
	var writtenData []byte

	origMkdir := mkdirWithSudo
	origWrite := writeFileWithSudo
	t.Cleanup(func() { mkdirWithSudo = origMkdir; writeFileWithSudo = origWrite })

	mkdirWithSudo = func(path string, perm os.FileMode) error { mkdirPath = path; return nil }
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error {
		writtenPath = path
		writtenData = data
		return nil
	}

	g := NewIPSecConfigGenerator()
	g.SetConfigDir("/tmp/uc6-swanctl")
	path, err := g.WriteConfig("my/conn name", BuildRoadwarriorConfig("rw", "id", "p", []string{"1.1.1.1"}, "psk"))
	if err != nil {
		t.Fatalf("WriteConfig: %v", err)
	}
	if mkdirPath != "/tmp/uc6-swanctl" {
		t.Errorf("mkdir path = %q", mkdirPath)
	}
	// name is sanitized: my/conn name -> my_conn_name
	if !strings.HasSuffix(path, "my_conn_name.conf") || path != writtenPath {
		t.Errorf("unexpected write path %q (returned %q)", writtenPath, path)
	}
	if !strings.Contains(string(writtenData), "connections {") {
		t.Error("written data missing connections section")
	}
}

func Uc6IpsecCfgGenTestWriteConfigNilConfig(t *testing.T) {
	g := NewIPSecConfigGenerator()
	if _, err := g.WriteConfig("x", nil); err == nil {
		t.Error("expected error generating nil config")
	}
}

func Uc6IpsecCfgGenTestWriteConfigMkdirError(t *testing.T) {
	origMkdir := mkdirWithSudo
	origWrite := writeFileWithSudo
	t.Cleanup(func() { mkdirWithSudo = origMkdir; writeFileWithSudo = origWrite })

	mkdirWithSudo = func(path string, perm os.FileMode) error { return os.ErrPermission }
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error { return nil }

	g := NewIPSecConfigGenerator()
	if _, err := g.WriteConfig("x", &SwanctlConfig{}); err == nil {
		t.Error("expected mkdir error")
	}
}

func Uc6IpsecCfgGenTestWriteConfigWriteError(t *testing.T) {
	origMkdir := mkdirWithSudo
	origWrite := writeFileWithSudo
	t.Cleanup(func() { mkdirWithSudo = origMkdir; writeFileWithSudo = origWrite })

	mkdirWithSudo = func(path string, perm os.FileMode) error { return nil }
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error { return os.ErrPermission }

	g := NewIPSecConfigGenerator()
	if _, err := g.WriteConfig("x", &SwanctlConfig{}); err == nil {
		t.Error("expected write error")
	}
}

func Uc6IpsecCfgGenTestDeleteConfigSuccess(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("true")
	}
	g := NewIPSecConfigGenerator()
	if err := g.DeleteConfig("some name"); err != nil {
		t.Errorf("DeleteConfig should succeed: %v", err)
	}
}

func Uc6IpsecCfgGenTestDeleteConfigError(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	}
	g := NewIPSecConfigGenerator()
	if err := g.DeleteConfig("some name"); err == nil {
		t.Error("DeleteConfig should return error on non-zero exit")
	}
}

func Uc6IpsecCfgGenTestConfigExistsAndList(t *testing.T) {
	dir := t.TempDir()
	g := NewIPSecConfigGenerator()
	g.SetConfigDir(dir)

	// Nothing there yet.
	if g.ConfigExists("nope") {
		t.Error("ConfigExists should be false for missing file")
	}

	// Create a couple of real files.
	if err := os.WriteFile(filepath.Join(dir, "alpha.conf"), []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "beta.conf"), []byte("y"), 0600); err != nil {
		t.Fatal(err)
	}
	// A non-conf file and a subdirectory should be ignored by ListConfigs.
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("z"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "sub.conf"), 0755); err != nil {
		t.Fatal(err)
	}

	if !g.ConfigExists("alpha") {
		t.Error("ConfigExists should find alpha")
	}

	configs, err := g.ListConfigs()
	if err != nil {
		t.Fatalf("ListConfigs: %v", err)
	}
	found := map[string]bool{}
	for _, c := range configs {
		found[c] = true
	}
	if !found["alpha"] || !found["beta"] {
		t.Errorf("ListConfigs missing entries: %v", configs)
	}
	if found["notes"] || found["sub"] {
		t.Errorf("ListConfigs should not include non-conf or dirs: %v", configs)
	}
}

func Uc6IpsecCfgGenTestListConfigsMissingDir(t *testing.T) {
	g := NewIPSecConfigGenerator()
	g.SetConfigDir(filepath.Join(t.TempDir(), "does-not-exist"))
	configs, err := g.ListConfigs()
	if err != nil {
		t.Fatalf("ListConfigs on missing dir should not error: %v", err)
	}
	if len(configs) != 0 {
		t.Errorf("expected empty list, got %v", configs)
	}
}

// Uc6IpsecCfgGenTestAll drives all sub-tests. Group under one Test function so
// the whole file matches the `Uc6IpsecCfgGen` run filter while individual
// var-swapping sub-tests remain sequential (no t.Parallel anywhere).
func TestUc6IpsecCfgGenAll(t *testing.T) {
	t.Run("GenerateConfigFull", Uc6IpsecCfgGenTestGenerateConfigFull)
	t.Run("GenerateConfigNil", Uc6IpsecCfgGenTestGenerateConfigNil)
	t.Run("GenerateConfigEmpty", Uc6IpsecCfgGenTestGenerateConfigEmpty)
	t.Run("NeedsDNQuoting", Uc6IpsecCfgGenTestNeedsDNQuoting)
	t.Run("SanitizeConfigName", Uc6IpsecCfgGenTestSanitizeConfigName)
	t.Run("ValidateConfig", Uc6IpsecCfgGenTestValidateConfig)
	t.Run("GenerateConfigTemplate", Uc6IpsecCfgGenTestGenerateConfigTemplate)
	t.Run("BuildRoadwarriorConfig", Uc6IpsecCfgGenTestBuildRoadwarriorConfig)
	t.Run("BuildSiteToSiteConfig", Uc6IpsecCfgGenTestBuildSiteToSiteConfig)
	t.Run("BuildOverlayExitConfigWithPSK", Uc6IpsecCfgGenTestBuildOverlayExitConfigWithPSK)
	t.Run("BuildOverlayExitConfigNoPSK", Uc6IpsecCfgGenTestBuildOverlayExitConfigNoPSK)
	t.Run("WriteConfigSuccess", Uc6IpsecCfgGenTestWriteConfigSuccess)
	t.Run("WriteConfigNilConfig", Uc6IpsecCfgGenTestWriteConfigNilConfig)
	t.Run("WriteConfigMkdirError", Uc6IpsecCfgGenTestWriteConfigMkdirError)
	t.Run("WriteConfigWriteError", Uc6IpsecCfgGenTestWriteConfigWriteError)
	t.Run("DeleteConfigSuccess", Uc6IpsecCfgGenTestDeleteConfigSuccess)
	t.Run("DeleteConfigError", Uc6IpsecCfgGenTestDeleteConfigError)
	t.Run("ConfigExistsAndList", Uc6IpsecCfgGenTestConfigExistsAndList)
	t.Run("ListConfigsMissingDir", Uc6IpsecCfgGenTestListConfigsMissingDir)
}

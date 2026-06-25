package openvpn

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateServerConfig(t *testing.T) {
	ct := NewConfigTemplates()

	testCases := []struct {
		name    string
		config  *ServerConfig
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid config",
			config: &ServerConfig{
				ServerName: "srv",
				Port:       1194,
				Protocol:   "udp",
				Network:    "10.8.0.0",
				Netmask:    "255.255.255.0",
				MaxClients: 50,
				Verbosity:  3,
			},
			wantErr: false,
		},
		{
			name:    "empty server name",
			config:  &ServerConfig{Port: 1194, Protocol: "udp", Network: "10.8.0.0", Netmask: "255.255.255.0"},
			wantErr: true,
			errMsg:  "server name is required",
		},
		{
			name:    "port too low",
			config:  &ServerConfig{ServerName: "s", Port: 0, Protocol: "udp"},
			wantErr: true,
			errMsg:  "port must be between",
		},
		{
			name:    "port too high",
			config:  &ServerConfig{ServerName: "s", Port: 70000, Protocol: "udp"},
			wantErr: true,
			errMsg:  "port must be between",
		},
		{
			name:    "invalid protocol",
			config:  &ServerConfig{ServerName: "s", Port: 1194, Protocol: "sctp"},
			wantErr: true,
			errMsg:  "protocol must be",
		},
		{
			name:    "missing network",
			config:  &ServerConfig{ServerName: "s", Port: 1194, Protocol: "tcp", Network: "", Netmask: "255.255.255.0"},
			wantErr: true,
			errMsg:  "network is required",
		},
		{
			name:    "missing netmask",
			config:  &ServerConfig{ServerName: "s", Port: 1194, Protocol: "tcp", Network: "10.8.0.0", Netmask: ""},
			wantErr: true,
			errMsg:  "netmask is required",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := ct.ValidateServerConfig(tc.config)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error but got nil")
				}
				if tc.errMsg != "" && !strings.Contains(err.Error(), tc.errMsg) {
					t.Errorf("expected error containing %q, got %q", tc.errMsg, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
	}
}

func TestValidateServerConfigNormalizesDefaults(t *testing.T) {
	ct := NewConfigTemplates()

	// MaxClients < 1 and out-of-range Verbosity are normalized in place.
	cfg := &ServerConfig{
		ServerName: "srv",
		Port:       1194,
		Protocol:   "udp",
		Network:    "10.8.0.0",
		Netmask:    "255.255.255.0",
		MaxClients: 0,
		Verbosity:  99,
	}
	if err := ct.ValidateServerConfig(cfg); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if cfg.MaxClients != 100 {
		t.Errorf("expected MaxClients normalized to 100, got %d", cfg.MaxClients)
	}
	if cfg.Verbosity != 3 {
		t.Errorf("expected Verbosity normalized to 3, got %d", cfg.Verbosity)
	}

	cfgNeg := &ServerConfig{
		ServerName: "srv",
		Port:       1194,
		Protocol:   "tcp",
		Network:    "10.8.0.0",
		Netmask:    "255.255.255.0",
		Verbosity:  -1,
	}
	if err := ct.ValidateServerConfig(cfgNeg); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if cfgNeg.Verbosity != 3 {
		t.Errorf("expected negative Verbosity normalized to 3, got %d", cfgNeg.Verbosity)
	}
}

func TestGetDefaultServerConfig(t *testing.T) {
	ct := NewConfigTemplates()

	t.Run("default network", func(t *testing.T) {
		t.Setenv("OPENVPN_NETWORK", "")
		cfg := ct.GetDefaultServerConfig("my-server")
		if cfg.ServerName != "my-server" {
			t.Errorf("expected ServerName my-server, got %s", cfg.ServerName)
		}
		if cfg.Port != 1194 {
			t.Errorf("expected port 1194, got %d", cfg.Port)
		}
		if cfg.Protocol != "udp" {
			t.Errorf("expected protocol udp, got %s", cfg.Protocol)
		}
		if cfg.Network != "10.8.0.0" {
			t.Errorf("expected default network 10.8.0.0, got %s", cfg.Network)
		}
		if cfg.Netmask != "255.255.255.0" {
			t.Errorf("expected netmask 255.255.255.0, got %s", cfg.Netmask)
		}
		if cfg.Cipher != "AES-256-GCM" {
			t.Errorf("expected cipher AES-256-GCM, got %s", cfg.Cipher)
		}
		if cfg.MaxClients != 100 {
			t.Errorf("expected MaxClients 100, got %d", cfg.MaxClients)
		}
		if len(cfg.PushRoutes) != 1 || cfg.PushRoutes[0] != "0.0.0.0 0.0.0.0" {
			t.Errorf("unexpected PushRoutes: %v", cfg.PushRoutes)
		}
	})

	t.Run("network from env", func(t *testing.T) {
		t.Setenv("OPENVPN_NETWORK", "172.16.0.0")
		cfg := ct.GetDefaultServerConfig("srv")
		if cfg.Network != "172.16.0.0" {
			t.Errorf("expected env network 172.16.0.0, got %s", cfg.Network)
		}
	})
}

func TestGetAvailableCiphers(t *testing.T) {
	ct := NewConfigTemplates()
	ciphers := ct.GetAvailableCiphers()
	if len(ciphers) != 7 {
		t.Fatalf("expected 7 ciphers, got %d", len(ciphers))
	}
	if ciphers[0] != "AES-256-GCM" {
		t.Errorf("expected first cipher AES-256-GCM, got %s", ciphers[0])
	}
	found := false
	for _, c := range ciphers {
		if c == "CHACHA20-POLY1305" {
			found = true
		}
	}
	if !found {
		t.Error("expected CHACHA20-POLY1305 in cipher list")
	}
}

func TestGetAvailableAuthMethods(t *testing.T) {
	ct := NewConfigTemplates()
	methods := ct.GetAvailableAuthMethods()
	if len(methods) != 5 {
		t.Fatalf("expected 5 auth methods, got %d", len(methods))
	}
	if methods[0] != "SHA256" {
		t.Errorf("expected first auth method SHA256, got %s", methods[0])
	}
}

func TestCreateEasyRSAConfig(t *testing.T) {
	ct := NewConfigTemplates()
	cfg, err := ct.CreateEasyRSAConfig("/tmp/ca")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, want := range []string{
		"EASYRSA_REQ_COUNTRY",
		"EASYRSA_KEY_SIZE       2048",
		"EASYRSA_ALGO           rsa",
		"EASYRSA_DIGEST         \"sha256\"",
	} {
		if !strings.Contains(cfg, want) {
			t.Errorf("expected easy-rsa config to contain %q", want)
		}
	}
}

func TestGenerateServerConfigContent(t *testing.T) {
	ct := NewConfigTemplates()
	cfg := &ServerConfig{
		ServerName:       "ovpn1",
		Port:             1194,
		Protocol:         "udp",
		Network:          "10.8.0.0",
		Netmask:          "255.255.255.0",
		CAPath:           "/etc/openvpn/ca.crt",
		CertPath:         "/etc/openvpn/server.crt",
		KeyPath:          "/etc/openvpn/server.key",
		DHPath:           "/etc/openvpn/dh.pem",
		TLSAuthPath:      "/etc/openvpn/ta.key",
		Cipher:           "AES-256-GCM",
		Auth:             "SHA256",
		DNS1:             "8.8.8.8",
		DNS2:             "8.8.4.4",
		Routes:           []string{"10.0.0.0 255.0.0.0"},
		PushRoutes:       []string{"192.168.1.0 255.255.255.0"},
		MaxClients:       50,
		Duplicate:        true,
		ClientToClient:   true,
		Verbosity:        4,
		StatusFile:       "/var/log/status.log",
		LogFile:          "/var/log/openvpn.log",
		CompLZO:          true,
		PersistKey:       true,
		PersistTun:       true,
		KeepAlive:        "10 60",
		Management:       "127.0.0.1 7505",
		CustomDirectives: []string{"sndbuf 0", "rcvbuf 0"},
	}

	out, err := ct.GenerateServerConfig(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, want := range []string{
		"OpenVPN Server Configuration: ovpn1",
		"port 1194",
		"proto udp",
		"server 10.8.0.0 255.255.255.0",
		"ca /etc/openvpn/ca.crt",
		"tls-auth /etc/openvpn/ta.key 0",
		"cipher AES-256-GCM",
		"push \"dhcp-option DNS 8.8.8.8\"",
		"route 10.0.0.0 255.0.0.0",
		"push \"route 192.168.1.0 255.255.255.0\"",
		"max-clients 50",
		"duplicate-cn",
		"client-to-client",
		"keepalive 10 60",
		"comp-lzo",
		"management 127.0.0.1 7505",
		"sndbuf 0",
		"float",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected server config to contain %q", want)
		}
	}
}

func TestGenerateClientConfig(t *testing.T) {
	ct := NewConfigTemplates()
	certInfo := &CertificateInfo{
		CAPath:      "/etc/openvpn/ca.crt",
		CertPath:    "/etc/openvpn/client.crt",
		KeyPath:     "/etc/openvpn/client.key",
		TLSAuthPath: "/etc/openvpn/ta.key",
	}

	t.Run("nil options uses defaults", func(t *testing.T) {
		out, err := ct.GenerateClientConfig("client1", "vpn.example.com", 1194, "udp", certInfo, nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		for _, want := range []string{
			"OpenVPN Client Configuration: client1",
			"client",
			"remote vpn.example.com 1194 udp",
			"ca /etc/openvpn/ca.crt",
			"tls-auth /etc/openvpn/ta.key 1",
			"cipher AES-256-GCM",
			"auth SHA256",
			"remote-cert-tls server",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("expected client config to contain %q", want)
			}
		}
	})

	t.Run("explicit options", func(t *testing.T) {
		opts := &ClientConfigOptions{
			Cipher:           "AES-128-GCM",
			Auth:             "SHA512",
			CompLZO:          true,
			PersistKey:       true,
			PersistTun:       true,
			Verbosity:        5,
			CustomDirectives: []string{"mssfix 1400"},
		}
		out, err := ct.GenerateClientConfig("c2", "10.0.0.1", 443, "tcp", certInfo, opts)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		for _, want := range []string{
			"cipher AES-128-GCM",
			"auth SHA512",
			"comp-lzo",
			"verb 5",
			"mssfix 1400",
			"remote 10.0.0.1 443 tcp",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("expected client config to contain %q", want)
			}
		}
	})
}

func TestReadFileContent(t *testing.T) {
	t.Run("empty path", func(t *testing.T) {
		_, err := readFileContent("")
		if err == nil {
			t.Fatal("expected error for empty path")
		}
		if !strings.Contains(err.Error(), "file path is empty") {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("nonexistent file", func(t *testing.T) {
		dir := t.TempDir()
		_, err := readFileContent(filepath.Join(dir, "does-not-exist.pem"))
		if err == nil {
			t.Fatal("expected error for nonexistent file")
		}
	})

	t.Run("existing file is trimmed", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "file.txt")
		if err := os.WriteFile(path, []byte("  hello world\n\n"), 0600); err != nil {
			t.Fatalf("failed to write temp file: %v", err)
		}
		content, err := readFileContent(path)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if content != "hello world" {
			t.Errorf("expected trimmed content %q, got %q", "hello world", content)
		}
	})
}

func TestGenerateInlineClientConfig(t *testing.T) {
	ct := NewConfigTemplates()
	dir := t.TempDir()

	caPath := filepath.Join(dir, "ca.crt")
	certPath := filepath.Join(dir, "client.crt")
	keyPath := filepath.Join(dir, "client.key")
	taPath := filepath.Join(dir, "ta.key")

	if err := os.WriteFile(caPath, []byte("CA-DATA"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(certPath, []byte("CERT-DATA"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyPath, []byte("KEY-DATA"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(taPath, []byte("TA-DATA"), 0600); err != nil {
		t.Fatal(err)
	}

	t.Run("with tls-auth inlined", func(t *testing.T) {
		certInfo := &CertificateInfo{
			CAPath:      caPath,
			CertPath:    certPath,
			KeyPath:     keyPath,
			TLSAuthPath: taPath,
		}
		out, err := ct.GenerateInlineClientConfig("c", "host", 1194, "udp", certInfo, nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		for _, want := range []string{
			"<ca>\nCA-DATA</ca>",
			"<cert>\nCERT-DATA</cert>",
			"<key>\nKEY-DATA</key>",
			"<tls-auth>\nTA-DATA</tls-auth>\nkey-direction 1",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("expected inline config to contain %q\ngot:\n%s", want, out)
			}
		}
		// Original file-reference lines must be replaced.
		if strings.Contains(out, "ca "+caPath) {
			t.Errorf("expected ca file reference to be replaced")
		}
	})

	t.Run("without tls-auth", func(t *testing.T) {
		certInfo := &CertificateInfo{
			CAPath:   caPath,
			CertPath: certPath,
			KeyPath:  keyPath,
		}
		out, err := ct.GenerateInlineClientConfig("c", "host", 1194, "udp", certInfo, nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.Contains(out, "<ca>\nCA-DATA</ca>") {
			t.Error("expected ca inlined")
		}
		if strings.Contains(out, "<tls-auth>") {
			t.Error("did not expect tls-auth block without TLSAuthPath")
		}
	})

	t.Run("missing CA file errors", func(t *testing.T) {
		certInfo := &CertificateInfo{
			CAPath:   filepath.Join(dir, "missing-ca.crt"),
			CertPath: certPath,
			KeyPath:  keyPath,
		}
		_, err := ct.GenerateInlineClientConfig("c", "host", 1194, "udp", certInfo, nil)
		if err == nil {
			t.Fatal("expected error when CA file is missing")
		}
		if !strings.Contains(err.Error(), "failed to read CA certificate") {
			t.Errorf("unexpected error: %v", err)
		}
	})
}

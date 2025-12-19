package parser

import (
	"strings"
	"testing"
)

// Sample Mullvad config for testing
const mullvadSampleConfig = `client
dev tun
proto udp
remote at-vie-ovpn-001.relays.mullvad.net 1301
cipher AES-256-GCM
resolv-retry infinite
nobind
persist-key
persist-tun
verb 3
remote-cert-tls server
ping 10
ping-restart 60
sndbuf 524288
rcvbuf 524288
tun-mtu 1500

<ca>
-----BEGIN CERTIFICATE-----
MIIGIzCCBAugAwIBAgIJAK6BqXN9GHI0MA0GCSqGSIb3DQEBCwUAMIGfMQswCQYD
VQQGEwJTRTESMBAGA1UECAwJVmFzdGVyYXMxEjAQBgNVBAcMCVZhc3RlcmFzMRIw
...truncated for test...
-----END CERTIFICATE-----
</ca>

<cert>
-----BEGIN CERTIFICATE-----
MIIGkDCCBHigAwIBAgIRANwdJJqZsS8N8C8VBY0BhiEwDQYJKoZIhvcNAQELBQAw
...truncated for test...
-----END CERTIFICATE-----
</cert>

<key>
-----BEGIN PRIVATE KEY-----
MIIJQgIBADANBgkqhkiG9w0BAQEFAASCCSwwggkoAgEAAoICAQDDkp1f8gVxXNtW
...truncated for test...
-----END PRIVATE KEY-----
</key>
`

const nordvpnSampleConfig = `client
dev tun
proto udp
remote de-fra.nordvpn.com 1194 udp
resolv-retry infinite
remote-random
nobind
tun-mtu 1500
tun-mtu-extra 32
mssfix 1450
persist-key
persist-tun
ping 15
ping-restart 0
ping-timer-rem
reneg-sec 0
comp-lzo no
remote-cert-tls server
auth-user-pass
verb 3
pull
fast-io
cipher AES-256-CBC
auth SHA512

<ca>
-----BEGIN CERTIFICATE-----
MIIFCjCCAvKgAwIBAgIBATANBgkqhkiG9w0BAQ0FAMARMQ8wDQYDVQQDDAZOb3Jk
...truncated for test...
-----END CERTIFICATE-----
</ca>

<tls-auth>
-----BEGIN OpenVPN Static key V1-----
e685bdaf659a25a200e2b9e39e51ff03
...truncated for test...
-----END OpenVPN Static key V1-----
</tls-auth>
key-direction 1
`

func TestParserBasic(t *testing.T) {
	parser := NewParser()

	config, err := parser.Parse(mullvadSampleConfig)
	if err != nil {
		t.Fatalf("Failed to parse Mullvad config: %v", err)
	}

	// Check remote
	if len(config.Remote) != 1 {
		t.Errorf("Expected 1 remote, got %d", len(config.Remote))
	}

	if config.Remote[0].Hostname != "at-vie-ovpn-001.relays.mullvad.net" {
		t.Errorf("Wrong hostname: %s", config.Remote[0].Hostname)
	}

	if config.Remote[0].Port != 1301 {
		t.Errorf("Wrong port: %d", config.Remote[0].Port)
	}

	// Check protocol
	if config.Protocol != "udp" {
		t.Errorf("Wrong protocol: %s", config.Protocol)
	}

	// Check cipher
	if config.Cipher != "AES-256-GCM" {
		t.Errorf("Wrong cipher: %s", config.Cipher)
	}

	// Check CA was extracted
	if config.CACertificate == "" {
		t.Error("CA certificate not extracted")
	}

	if !strings.Contains(config.CACertificate, "BEGIN CERTIFICATE") {
		t.Error("CA certificate doesn't look like a certificate")
	}

	// Check client cert was extracted
	if config.ClientCertificate == "" {
		t.Error("Client certificate not extracted")
	}

	// Check client key was extracted
	if config.ClientKey == "" {
		t.Error("Client key not extracted")
	}

	// Check auth type
	if config.GetAuthType() != "certificate" {
		t.Errorf("Wrong auth type: %s", config.GetAuthType())
	}
}

func TestParserNordVPN(t *testing.T) {
	parser := NewParser()

	config, err := parser.Parse(nordvpnSampleConfig)
	if err != nil {
		t.Fatalf("Failed to parse NordVPN config: %v", err)
	}

	// Check remote
	if len(config.Remote) != 1 {
		t.Errorf("Expected 1 remote, got %d", len(config.Remote))
	}

	if config.Remote[0].Hostname != "de-fra.nordvpn.com" {
		t.Errorf("Wrong hostname: %s", config.Remote[0].Hostname)
	}

	// NordVPN has port in remote line
	if config.Remote[0].Port != 1194 {
		t.Errorf("Wrong port: %d", config.Remote[0].Port)
	}

	// Check cipher
	if config.Cipher != "AES-256-CBC" {
		t.Errorf("Wrong cipher: %s", config.Cipher)
	}

	// Check auth
	if config.Auth != "SHA512" {
		t.Errorf("Wrong auth: %s", config.Auth)
	}

	// Check user/pass auth
	if !config.AuthUserPass {
		t.Error("Expected auth-user-pass to be set")
	}

	// Check TLS auth
	if config.TLSAuthKey == "" {
		t.Error("TLS auth key not extracted")
	}

	if config.TLSAuthDirection == nil || *config.TLSAuthDirection != 1 {
		t.Error("TLS auth direction not set correctly")
	}

	// Check auth type
	if config.GetAuthType() != "userpass" {
		t.Errorf("Wrong auth type: %s", config.GetAuthType())
	}
}

func TestParserMultipleRemotes(t *testing.T) {
	config := `client
dev tun
proto udp
remote server1.example.com 1194
remote server2.example.com 1195 tcp
remote server3.example.com

<ca>
-----BEGIN CERTIFICATE-----
TEST
-----END CERTIFICATE-----
</ca>
`
	parser := NewParser()
	parsed, err := parser.Parse(config)
	if err != nil {
		t.Fatalf("Failed to parse: %v", err)
	}

	if len(parsed.Remote) != 3 {
		t.Errorf("Expected 3 remotes, got %d", len(parsed.Remote))
	}

	// First remote
	if parsed.Remote[0].Port != 1194 {
		t.Errorf("First remote port wrong: %d", parsed.Remote[0].Port)
	}

	// Second remote with explicit TCP
	if parsed.Remote[1].Port != 1195 {
		t.Errorf("Second remote port wrong: %d", parsed.Remote[1].Port)
	}
	if parsed.Remote[1].Protocol != "tcp" {
		t.Errorf("Second remote protocol wrong: %s", parsed.Remote[1].Protocol)
	}

	// Third remote uses global port
	if parsed.Remote[2].Port != 1194 {
		t.Errorf("Third remote port wrong: %d", parsed.Remote[2].Port)
	}
}

func TestParserTLSCrypt(t *testing.T) {
	config := `client
dev tun
remote server.example.com 1194

<ca>
-----BEGIN CERTIFICATE-----
TEST
-----END CERTIFICATE-----
</ca>

<tls-crypt>
-----BEGIN OpenVPN Static key V1-----
abcdef123456
-----END OpenVPN Static key V1-----
</tls-crypt>
`
	parser := NewParser()
	parsed, err := parser.Parse(config)
	if err != nil {
		t.Fatalf("Failed to parse: %v", err)
	}

	if parsed.TLSCryptKey == "" {
		t.Error("TLS crypt key not extracted")
	}

	if !parsed.UsesTLSCrypt() {
		t.Error("UsesTLSCrypt should return true")
	}

	if !parsed.HasTLSSecurity() {
		t.Error("HasTLSSecurity should return true")
	}
}

func TestParserValidation(t *testing.T) {
	// Missing remote
	config1 := `client
dev tun
<ca>
-----BEGIN CERTIFICATE-----
TEST
-----END CERTIFICATE-----
</ca>
`
	parser := NewParser()
	_, err := parser.Parse(config1)
	if err == nil {
		t.Error("Expected error for missing remote")
	}

	// Missing CA
	config2 := `client
dev tun
remote server.example.com 1194
`
	_, err = parser.Parse(config2)
	if err == nil {
		t.Error("Expected error for missing CA")
	}
}

func TestExtractGeoFromHostname(t *testing.T) {
	tests := []struct {
		hostname    string
		wantCountry string
		wantCity    string
	}{
		{"at-vie-ovpn-001.mullvad.net", "AT", "Vie"},
		{"de-fra-wg-001.mullvad.net", "DE", "Fra"},
		{"us-nyc-001.example.com", "US", "Nyc"},
		{"server.example.com", "", ""},
		{"ch-zur.nordvpn.com", "CH", "Zur"},
	}

	for _, tt := range tests {
		country, city := ExtractGeoFromHostname(tt.hostname)
		if country != tt.wantCountry {
			t.Errorf("ExtractGeoFromHostname(%q) country = %q, want %q", tt.hostname, country, tt.wantCountry)
		}
		if city != tt.wantCity {
			t.Errorf("ExtractGeoFromHostname(%q) city = %q, want %q", tt.hostname, city, tt.wantCity)
		}
	}
}

func TestExtractGeoFromFilename(t *testing.T) {
	tests := []struct {
		filename    string
		wantCountry string
		wantCity    string
	}{
		{"AT-Vienna.ovpn", "AT", "Vienna"},
		{"DE-Frankfurt.conf", "DE", "Frankfurt"},
		{"US_NewYork.ovpn", "US", "Newyork"},
		{"CH.ovpn", "CH", ""},
		{"random-server.ovpn", "", ""},
	}

	for _, tt := range tests {
		country, city := ExtractGeoFromFilename(tt.filename)
		if country != tt.wantCountry {
			t.Errorf("ExtractGeoFromFilename(%q) country = %q, want %q", tt.filename, country, tt.wantCountry)
		}
		if city != tt.wantCity {
			t.Errorf("ExtractGeoFromFilename(%q) city = %q, want %q", tt.filename, city, tt.wantCity)
		}
	}
}

func TestParserKeepalive(t *testing.T) {
	config := `client
dev tun
remote server.example.com 1194
keepalive 10 120

<ca>
-----BEGIN CERTIFICATE-----
TEST
-----END CERTIFICATE-----
</ca>
`
	parser := NewParser()
	parsed, err := parser.Parse(config)
	if err != nil {
		t.Fatalf("Failed to parse: %v", err)
	}

	if parsed.Keepalive == nil {
		t.Fatal("Keepalive not parsed")
	}

	if parsed.Keepalive.Interval != 10 {
		t.Errorf("Wrong keepalive interval: %d", parsed.Keepalive.Interval)
	}

	if parsed.Keepalive.Timeout != 120 {
		t.Errorf("Wrong keepalive timeout: %d", parsed.Keepalive.Timeout)
	}
}

func TestOVPNConfigHelpers(t *testing.T) {
	config := &OVPNConfig{
		Remote: []RemoteServer{
			{Hostname: "server.example.com", Port: 1194, Protocol: ""},
		},
		Port:     1194,
		Protocol: "udp",
	}

	// Test GetPrimaryRemote
	primary := config.GetPrimaryRemote()
	if primary == nil {
		t.Fatal("GetPrimaryRemote returned nil")
	}
	if primary.Hostname != "server.example.com" {
		t.Errorf("Wrong primary hostname: %s", primary.Hostname)
	}

	// Test GetEffectivePort
	if config.GetEffectivePort() != 1194 {
		t.Errorf("Wrong effective port: %d", config.GetEffectivePort())
	}

	// Test GetEffectiveProtocol (should use global since remote has no protocol)
	if config.GetEffectiveProtocol() != "udp" {
		t.Errorf("Wrong effective protocol: %s", config.GetEffectiveProtocol())
	}

	// Test with remote having protocol
	config.Remote[0].Protocol = "tcp"
	if config.GetEffectiveProtocol() != "tcp" {
		t.Errorf("Should use remote protocol: %s", config.GetEffectiveProtocol())
	}
}

func TestParserCompression(t *testing.T) {
	config := `client
dev tun
remote server.example.com 1194
compress lz4-v2

<ca>
-----BEGIN CERTIFICATE-----
TEST
-----END CERTIFICATE-----
</ca>
`
	parser := NewParser()
	parsed, err := parser.Parse(config)
	if err != nil {
		t.Fatalf("Failed to parse: %v", err)
	}

	if parsed.Compress != "lz4-v2" {
		t.Errorf("Wrong compress value: %s", parsed.Compress)
	}
}

func TestParserProtoVariants(t *testing.T) {
	tests := []struct {
		proto string
		want  string
	}{
		{"udp", "udp"},
		{"tcp", "tcp"},
		{"tcp-client", "tcp"},
		{"udp4", "udp"},
		{"tcp4", "tcp"},
		{"udp6", "udp6"},
		{"tcp6", "tcp6"},
	}

	for _, tt := range tests {
		config := `client
dev tun
proto ` + tt.proto + `
remote server.example.com 1194

<ca>
-----BEGIN CERTIFICATE-----
TEST
-----END CERTIFICATE-----
</ca>
`
		parser := NewParser()
		parsed, err := parser.Parse(config)
		if err != nil {
			t.Fatalf("Failed to parse with proto %s: %v", tt.proto, err)
		}

		if parsed.Protocol != tt.want {
			t.Errorf("Proto %s: got %s, want %s", tt.proto, parsed.Protocol, tt.want)
		}
	}
}

package parser

// Tests for the .ovpn Importer (single / bulk / ZIP) and for the parser
// branches not yet exercised by ovpn_parser_test.go (parsePort, parseDevType,
// parseTLSCipher, parseTLSAuth, parseVerifyX509Name, NewStrictParser, strict
// error propagation, and several error / edge branches).
//
// All inputs are pure strings / byte slices; the assertions read the real
// returned struct fields and real error strings.

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"

	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

// minimalValidConfig is the smallest .ovpn the parser accepts: one remote and
// an inline <ca> block.
func minimalValidConfig(hostname string) string {
	return `client
dev tun
remote ` + hostname + ` 1194

<ca>
-----BEGIN CERTIFICATE-----
TESTCA
-----END CERTIFICATE-----
</ca>
`
}

// fullCertConfig has CA + client cert + key so it counts as certificate auth.
const fullCertConfig = `client
dev tun
proto udp
remote at-vie-ovpn-001.relays.mullvad.net 1301

<ca>
-----BEGIN CERTIFICATE-----
TESTCA
-----END CERTIFICATE-----
</ca>

<cert>
-----BEGIN CERTIFICATE-----
TESTCERT
-----END CERTIFICATE-----
</cert>

<key>
-----BEGIN PRIVATE KEY-----
TESTKEY
-----END PRIVATE KEY-----
</key>
`

func TestImportSingle_Success(t *testing.T) {
	imp := NewImporter()
	result, config, err := imp.ImportSingle("AT-Vienna.ovpn", []byte(fullCertConfig))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Fatalf("expected success, got error %q", result.Error)
	}
	if result.Hostname != "at-vie-ovpn-001.relays.mullvad.net" {
		t.Errorf("wrong hostname: %s", result.Hostname)
	}
	if result.Port != 1301 {
		t.Errorf("wrong port: %d", result.Port)
	}
	if result.Protocol != "udp" {
		t.Errorf("wrong protocol: %s", result.Protocol)
	}
	if result.AuthType != "certificate" {
		t.Errorf("wrong auth type: %s", result.AuthType)
	}
	// Geo should come from filename (AT-Vienna).
	if result.CountryCode != "AT" || result.City != "Vienna" {
		t.Errorf("wrong geo: %q / %q", result.CountryCode, result.City)
	}
	if config == nil {
		t.Fatal("expected non-nil config")
	}
	if config.FileName != "AT-Vienna.ovpn" {
		t.Errorf("config FileName not set: %q", config.FileName)
	}
}

func TestImportSingle_GeoFromHostname(t *testing.T) {
	imp := NewImporter()
	// Filename has no geo, so it must fall back to the hostname pattern.
	result, _, err := imp.ImportSingle("server.ovpn", []byte(fullCertConfig))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.CountryCode != "AT" || result.City != "Vie" {
		t.Errorf("expected geo from hostname AT/Vie, got %q/%q", result.CountryCode, result.City)
	}
}

func TestImportSingle_ParseError(t *testing.T) {
	imp := NewImporter()
	// Missing remote -> validation error.
	bad := `client
dev tun
<ca>
-----BEGIN CERTIFICATE-----
TESTCA
-----END CERTIFICATE-----
</ca>
`
	result, config, err := imp.ImportSingle("bad.ovpn", []byte(bad))
	if err == nil {
		t.Fatal("expected error for missing remote")
	}
	if config != nil {
		t.Error("config should be nil on parse failure")
	}
	if result.Success {
		t.Error("result.Success should be false")
	}
	if result.Error == "" {
		t.Error("result.Error should be populated")
	}
}

func TestImportSingle_HasTLS(t *testing.T) {
	imp := NewImporter()
	cfg := `client
dev tun
remote server.example.com 1194

<ca>
-----BEGIN CERTIFICATE-----
TESTCA
-----END CERTIFICATE-----
</ca>

<tls-crypt>
-----BEGIN OpenVPN Static key V1-----
abcdef
-----END OpenVPN Static key V1-----
</tls-crypt>
`
	result, _, err := imp.ImportSingle("x.ovpn", []byte(cfg))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.HasTLS {
		t.Error("expected HasTLS true for tls-crypt config")
	}
}

func TestGenerateExitName(t *testing.T) {
	imp := NewImporter()
	tests := []struct {
		filename string
		hostname string
		want     string
	}{
		{"AT-Vienna.ovpn", "host.example.com", "AT-Vienna"},
		{"weird@name!.ovpn", "host.example.com", "weird-name"},
		{"multi---dash.ovpn", "host.example.com", "multi-dash"},
		{"---.ovpn", "fallbackhost.example.com", "fallbackhost"}, // too short -> hostname
		{".ovpn", "myserver.vpn.net", "myserver"},                // empty -> hostname first label
	}
	for _, tt := range tests {
		got := imp.generateExitName(tt.filename, tt.hostname)
		if got != tt.want {
			t.Errorf("generateExitName(%q,%q) = %q, want %q", tt.filename, tt.hostname, got, tt.want)
		}
	}
}

func TestGenerateExitName_LengthCapped(t *testing.T) {
	imp := NewImporter()
	long := strings.Repeat("a", 80) + ".ovpn"
	got := imp.generateExitName(long, "host.example.com")
	if len(got) != 50 {
		t.Errorf("expected name capped at 50, got len %d (%q)", len(got), got)
	}
}

func TestImportMultiple_DeduplicatesAndShares(t *testing.T) {
	imp := NewImporter()
	files := map[string][]byte{
		"AT-Vienna.ovpn": []byte(fullCertConfig),
	}
	result, configs, err := imp.ImportMultiple(files, "MyProvider", value_objects.Mullvad)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.TotalFiles != 1 {
		t.Errorf("wrong TotalFiles: %d", result.TotalFiles)
	}
	if result.SuccessfulImports != 1 {
		t.Errorf("wrong SuccessfulImports: %d", result.SuccessfulImports)
	}
	if len(configs) != 1 {
		t.Fatalf("wrong config count: %d", len(configs))
	}
	if result.SharedCA == "" {
		t.Error("SharedCA should be populated from first config")
	}
	if result.AuthType != value_objects.Certificate {
		t.Errorf("expected Certificate auth type, got %s", result.AuthType)
	}
}

func TestImportMultiple_FailedImportCounted(t *testing.T) {
	imp := NewImporter()
	files := map[string][]byte{
		"bad.ovpn": []byte("dev tun\n"), // no remote, no CA
	}
	result, configs, err := imp.ImportMultiple(files, "P", value_objects.Mullvad)
	if err != nil {
		t.Fatalf("unexpected outer error: %v", err)
	}
	if result.FailedImports != 1 {
		t.Errorf("expected 1 failed import, got %d", result.FailedImports)
	}
	if len(configs) != 0 {
		t.Errorf("expected 0 configs, got %d", len(configs))
	}
}

// makeZip builds an in-memory ZIP archive from name->content entries.
func makeZip(t *testing.T, entries map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range entries {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("zip create: %v", err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatalf("zip write: %v", err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}
	return buf.Bytes()
}

func TestImportZip_Success(t *testing.T) {
	imp := NewImporter()
	zipBytes := makeZip(t, map[string]string{
		"AT-Vienna.ovpn":    fullCertConfig,
		"DE-Frankfurt.ovpn": minimalValidConfig("de-fra.example.com"),
		"readme.txt":        "ignore me", // wrong extension, skipped
	})
	result, configs, err := imp.ImportZip(zipBytes, "Prov", value_objects.Mullvad)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.TotalFiles != 2 {
		t.Errorf("expected 2 processed files, got %d", result.TotalFiles)
	}
	if result.SuccessfulImports != 2 {
		t.Errorf("expected 2 successful imports, got %d", result.SuccessfulImports)
	}
	if len(configs) != 2 {
		t.Errorf("expected 2 configs, got %d", len(configs))
	}
	if result.SharedCA == "" {
		t.Error("SharedCA should be populated")
	}
}

func TestImportZip_DuplicateExitNames(t *testing.T) {
	imp := NewImporter()
	// Two files whose basename (and thus exit name) collide after extension strip.
	zipBytes := makeZip(t, map[string]string{
		"dup.ovpn": minimalValidConfig("a.example.com"),
		"dup.conf": minimalValidConfig("b.example.com"),
	})
	result, _, err := imp.ImportZip(zipBytes, "Prov", value_objects.Mullvad)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.SkippedDuplicates != 1 {
		t.Errorf("expected 1 skipped duplicate, got %d", result.SkippedDuplicates)
	}
	if result.SuccessfulImports != 1 {
		t.Errorf("expected 1 successful import, got %d", result.SuccessfulImports)
	}
}

func TestImportZip_InvalidArchive(t *testing.T) {
	imp := NewImporter()
	_, _, err := imp.ImportZip([]byte("not a zip"), "Prov", value_objects.Mullvad)
	if err == nil {
		t.Fatal("expected error for invalid ZIP archive")
	}
	if !strings.Contains(err.Error(), "failed to open ZIP") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestImportZip_FailedParseInZip(t *testing.T) {
	imp := NewImporter()
	zipBytes := makeZip(t, map[string]string{
		"bad.ovpn": "dev tun\n", // no remote / CA -> fails
	})
	result, configs, err := imp.ImportZip(zipBytes, "Prov", value_objects.Mullvad)
	if err != nil {
		t.Fatalf("unexpected outer error: %v", err)
	}
	if result.FailedImports != 1 {
		t.Errorf("expected 1 failed import, got %d", result.FailedImports)
	}
	if len(configs) != 0 {
		t.Errorf("expected no configs, got %d", len(configs))
	}
}

func TestCreateProviderFromImport_NoCA(t *testing.T) {
	imp := NewImporter()
	_, err := imp.CreateProviderFromImport("agent-1", &BulkImportResult{
		ProviderName: "P",
		ProviderType: value_objects.Mullvad,
		AuthType:     value_objects.Certificate,
	})
	if err == nil {
		t.Fatal("expected error when SharedCA is empty")
	}
	if !strings.Contains(err.Error(), "no CA certificate") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestCreateProviderFromImport_CertWithTLSAuth(t *testing.T) {
	imp := NewImporter()
	dir := 1
	res := &BulkImportResult{
		ProviderName:     "MyProvider",
		ProviderType:     value_objects.Mullvad,
		AuthType:         value_objects.Certificate,
		SharedCA:         "-----BEGIN CERTIFICATE-----\nCA\n-----END CERTIFICATE-----",
		SharedCert:       "-----BEGIN CERTIFICATE-----\nCERT\n-----END CERTIFICATE-----",
		SharedKey:        "-----BEGIN PRIVATE KEY-----\nKEY\n-----END PRIVATE KEY-----",
		SharedTLSAuth:    "ta-key-blob",
		TLSAuthDirection: &dir,
		DefaultCipher:    "AES-256-GCM",
		DefaultAuth:      "SHA512",
	}
	provider, err := imp.CreateProviderFromImport("agent-1", res)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if provider == nil {
		t.Fatal("expected non-nil provider")
	}
	if provider.ClientCertificate == nil {
		t.Error("client certificate should be set")
	}
	if provider.TLSAuthKey == nil || *provider.TLSAuthKey != "ta-key-blob" {
		t.Error("TLS auth key should be set")
	}
	if provider.DefaultCipher != "AES-256-GCM" {
		t.Errorf("wrong cipher: %s", provider.DefaultCipher)
	}
}

func TestCreateProviderFromImport_TLSCryptAndDefaults(t *testing.T) {
	imp := NewImporter()
	res := &BulkImportResult{
		ProviderName:   "MyProvider",
		ProviderType:   value_objects.Mullvad,
		AuthType:       value_objects.Certificate,
		SharedCA:       "-----BEGIN CERTIFICATE-----\nCA\n-----END CERTIFICATE-----",
		SharedTLSCrypt: "tc-key-blob",
		// No cipher/auth -> defaults applied.
	}
	provider, err := imp.CreateProviderFromImport("agent-1", res)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if provider.TLSCryptKey == nil || *provider.TLSCryptKey != "tc-key-blob" {
		t.Error("TLS crypt key should be set")
	}
}

func TestCreateExitFromConfig(t *testing.T) {
	imp := NewImporter()
	cipher := "AES-128-CBC"
	auth := "SHA256"
	config := &OVPNConfig{Cipher: cipher, Auth: auth}
	result := &ImportResult{
		ExitName:    "AT-Vienna",
		Hostname:    "vpn.example.com",
		Port:        1194,
		Protocol:    "udp",
		CountryCode: "AT",
		City:        "Vienna",
	}
	exit, err := imp.CreateExitFromConfig(1, result, config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if exit.ExitName != "AT-Vienna" {
		t.Errorf("wrong exit name: %s", exit.ExitName)
	}
	if exit.Cipher == nil || *exit.Cipher != cipher {
		t.Error("cipher override should be set on exit")
	}
	if exit.Auth == nil || *exit.Auth != auth {
		t.Error("auth override should be set on exit")
	}
}

func TestCreateExitFromConfig_InvalidPort(t *testing.T) {
	imp := NewImporter()
	result := &ImportResult{
		ExitName: "AT-Vienna",
		Hostname: "vpn.example.com",
		Port:     0, // invalid -> NewOpenVPNOverlayExit fails
		Protocol: "udp",
	}
	_, err := imp.CreateExitFromConfig(1, result, &OVPNConfig{})
	if err == nil {
		t.Fatal("expected error for invalid port")
	}
}

// ---- Parser branches not covered elsewhere ----

func TestParsePort_ValidAndInvalid(t *testing.T) {
	parser := NewParser()

	cfg := minimalValidConfig("server.example.com")
	cfg = "port 443\n" + cfg
	parsed, err := parser.Parse(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if parsed.Port != 443 {
		t.Errorf("expected port 443, got %d", parsed.Port)
	}

	// Non-strict parser records a ParseError for an out-of-range port but
	// still parses.
	badRange := "port 70000\n" + minimalValidConfig("server.example.com")
	parsed, err = parser.Parse(badRange)
	if err != nil {
		t.Fatalf("non-strict parser should not fail outright: %v", err)
	}
	if len(parsed.ParseErrors) == 0 {
		t.Error("expected a ParseError for out-of-range port")
	}
}

func TestParsePort_NonNumeric(t *testing.T) {
	parser := NewParser()
	cfg := "port abc\n" + minimalValidConfig("server.example.com")
	parsed, err := parser.Parse(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(parsed.ParseErrors) == 0 {
		t.Error("expected ParseError for non-numeric port")
	}
}

func TestStrictParser_PropagatesError(t *testing.T) {
	parser := NewStrictParser()
	cfg := "port abc\n" + minimalValidConfig("server.example.com")
	_, err := parser.Parse(cfg)
	if err == nil {
		t.Fatal("strict parser should fail on invalid port directive")
	}
	if !strings.Contains(err.Error(), "parse error at line") {
		t.Errorf("unexpected strict error: %v", err)
	}
}

func TestParseDevType(t *testing.T) {
	parser := NewParser()
	// No `dev` directive here, so parseDevType is the sole driver of DeviceType.
	cfg := `client
dev-type tap
remote server.example.com 1194

<ca>
-----BEGIN CERTIFICATE-----
CA
-----END CERTIFICATE-----
</ca>
`
	parsed, err := parser.Parse(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if parsed.DeviceType != "tap" {
		t.Errorf("expected dev-type tap, got %s", parsed.DeviceType)
	}

	// Invalid dev-type records a parse error in non-strict mode.
	bad := "dev-type bogus\n" + minimalValidConfig("server.example.com")
	parsed, err = parser.Parse(bad)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(parsed.ParseErrors) == 0 {
		t.Error("expected ParseError for invalid dev-type")
	}
}

func TestParseTLSCipher(t *testing.T) {
	parser := NewParser()
	cfg := "tls-cipher TLS-DHE-RSA-WITH-AES-256-GCM-SHA384\n" + minimalValidConfig("server.example.com")
	parsed, err := parser.Parse(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if parsed.TLSCipher != "TLS-DHE-RSA-WITH-AES-256-GCM-SHA384" {
		t.Errorf("wrong tls-cipher: %s", parsed.TLSCipher)
	}
}

func TestParseTLSAuth_DirectionArg(t *testing.T) {
	parser := NewParser()
	// tls-auth with a trailing direction argument (no inline block here, the
	// <tls-auth> extraction runs first and finds nothing).
	cfg := "tls-auth ta.key 1\n" + minimalValidConfig("server.example.com")
	parsed, err := parser.Parse(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if parsed.TLSAuthDirection == nil || *parsed.TLSAuthDirection != 1 {
		t.Error("expected tls-auth direction 1 to be parsed")
	}
}

func TestParseVerifyX509Name(t *testing.T) {
	parser := NewParser()
	cfg := "verify-x509-name server-name name-prefix\n" + minimalValidConfig("server.example.com")
	parsed, err := parser.Parse(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if parsed.VerifyX509Name != "server-name" {
		t.Errorf("wrong verify-x509-name: %s", parsed.VerifyX509Name)
	}
	if parsed.VerifyX509NameType != "name-prefix" {
		t.Errorf("wrong verify-x509-name type: %s", parsed.VerifyX509NameType)
	}
}

func TestParseVerifyX509Name_MissingArg(t *testing.T) {
	parser := NewParser()
	cfg := "verify-x509-name\n" + minimalValidConfig("server.example.com")
	parsed, err := parser.Parse(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(parsed.ParseErrors) == 0 {
		t.Error("expected ParseError for verify-x509-name without arg")
	}
}

func TestParseKeyDirection_Variants(t *testing.T) {
	parser := NewParser()

	// Invalid (out of {0,1}) -> parse error recorded.
	cfg := "key-direction 5\n" + minimalValidConfig("server.example.com")
	parsed, err := parser.Parse(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(parsed.ParseErrors) == 0 {
		t.Error("expected ParseError for key-direction 5")
	}

	// Non-numeric -> parse error recorded.
	cfg2 := "key-direction x\n" + minimalValidConfig("server.example.com")
	parsed2, err := parser.Parse(cfg2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(parsed2.ParseErrors) == 0 {
		t.Error("expected ParseError for non-numeric key-direction")
	}
}

func TestParseKeepalive_Errors(t *testing.T) {
	parser := NewParser()

	// Too few args.
	cfg := "keepalive 10\n" + minimalValidConfig("server.example.com")
	parsed, err := parser.Parse(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(parsed.ParseErrors) == 0 {
		t.Error("expected ParseError for keepalive with one arg")
	}

	// Non-numeric interval.
	cfg2 := "keepalive a 120\n" + minimalValidConfig("server.example.com")
	parsed2, _ := parser.Parse(cfg2)
	if len(parsed2.ParseErrors) == 0 {
		t.Error("expected ParseError for non-numeric keepalive interval")
	}

	// Non-numeric timeout.
	cfg3 := "keepalive 10 z\n" + minimalValidConfig("server.example.com")
	parsed3, _ := parser.Parse(cfg3)
	if len(parsed3.ParseErrors) == 0 {
		t.Error("expected ParseError for non-numeric keepalive timeout")
	}
}

func TestParseRemote_NoHostname(t *testing.T) {
	parser := NewParser()
	cfg := "remote\n" + "<ca>\n-----BEGIN CERTIFICATE-----\nCA\n-----END CERTIFICATE-----\n</ca>\n"
	_, err := parser.Parse(cfg)
	// remote with no hostname records a parse error, and no valid remote means
	// validation also fails.
	if err == nil {
		t.Fatal("expected validation error (no remote)")
	}
}

func TestParseCipher_AndAuth_Uppercase(t *testing.T) {
	parser := NewParser()
	cfg := "cipher aes-256-gcm\nauth sha512\n" + minimalValidConfig("server.example.com")
	parsed, err := parser.Parse(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if parsed.Cipher != "AES-256-GCM" {
		t.Errorf("cipher not uppercased: %s", parsed.Cipher)
	}
	if parsed.Auth != "SHA512" {
		t.Errorf("auth not uppercased: %s", parsed.Auth)
	}
}

func TestParseDev_TapAndExternalFileRefs(t *testing.T) {
	parser := NewParser()
	cfg := `client
dev tap0
ca somefile.crt
keepalive 10 120
remote server.example.com 1194

<ca>
-----BEGIN CERTIFICATE-----
CA
-----END CERTIFICATE-----
</ca>
`
	parsed, err := parser.Parse(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if parsed.DeviceType != "tap" {
		t.Errorf("expected tap device, got %s", parsed.DeviceType)
	}
	// External 'ca somefile.crt' file ref should produce a warning.
	foundWarn := false
	for _, w := range parsed.Warnings {
		if strings.Contains(w, "external file reference") {
			foundWarn = true
		}
	}
	if !foundWarn {
		t.Error("expected a warning for external file reference")
	}
}

func TestParse_UnknownDirective(t *testing.T) {
	parser := NewParser()
	cfg := "totally-unknown-directive foo\n" + minimalValidConfig("server.example.com")
	parsed, err := parser.Parse(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	foundWarn := false
	for _, w := range parsed.Warnings {
		if strings.Contains(w, "unknown directive") {
			foundWarn = true
		}
	}
	if !foundWarn {
		t.Error("expected an 'unknown directive' warning")
	}
	if len(parsed.ExtraOptions) == 0 {
		t.Error("unknown directive should be stored in ExtraOptions")
	}
}

func TestParse_CommentsAndBlankLinesSkipped(t *testing.T) {
	parser := NewParser()
	cfg := `# a comment
; another comment

client
remote server.example.com 1194

<ca>
-----BEGIN CERTIFICATE-----
CA
-----END CERTIFICATE-----
</ca>
`
	parsed, err := parser.Parse(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(parsed.Remote) != 1 {
		t.Errorf("expected 1 remote, got %d", len(parsed.Remote))
	}
}

func TestExtractBlock_NoEndTag(t *testing.T) {
	parser := NewParser()
	// Open <ca> with no closing tag: extractBlock returns content unchanged,
	// so the CA stays empty and validation fails.
	cfg := `client
remote server.example.com 1194
<ca>
-----BEGIN CERTIFICATE-----
CA
`
	_, err := parser.Parse(cfg)
	if err == nil {
		t.Fatal("expected CA-required error when <ca> block is unterminated")
	}
	if !strings.Contains(err.Error(), "CA certificate required") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestGetAuthType_CertAndUserPass(t *testing.T) {
	c := &OVPNConfig{
		ClientCertificate: "cert",
		ClientKey:         "key",
		AuthUserPass:      true,
	}
	if c.GetAuthType() != "certificate_userpass" {
		t.Errorf("expected certificate_userpass, got %s", c.GetAuthType())
	}
}

func TestGetAuthType_DefaultWhenNothing(t *testing.T) {
	c := &OVPNConfig{}
	if c.GetAuthType() != "certificate" {
		t.Errorf("expected default certificate, got %s", c.GetAuthType())
	}
}

func TestGetPrimaryRemote_Empty(t *testing.T) {
	c := &OVPNConfig{}
	if c.GetPrimaryRemote() != nil {
		t.Error("expected nil primary remote for empty config")
	}
	// GetEffectivePort falls back to the global Port when no remote present.
	c.Port = 1194
	if c.GetEffectivePort() != 1194 {
		t.Errorf("expected global port fallback 1194, got %d", c.GetEffectivePort())
	}
}

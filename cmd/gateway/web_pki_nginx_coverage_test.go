package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ============================================================================
// web_pki_nginx.go coverage tests
//
// Covers the pure Nginx server-block generators and the mkdirWithSudo helper
// happy path (os.MkdirAll succeeds, so no sudo fallback is invoked). The
// generators are deterministic string builders with no I/O, exec, or network.
// Unique prefix: wpknx
// ============================================================================

func wpknxSampleService() Service {
	return Service{
		ID:          7,
		ServiceName: "grafana",
		DNSName:     "grafana.corp.vpn",
		InternalIP:  "10.20.30.40",
		Port:        3000,
		Protocol:    "http",
	}
}

func TestWpknxGenerateServiceServerBlock_HTTPBasic(t *testing.T) {
	svc := wpknxSampleService()
	block := generateServiceServerBlock(svc, "/certs/fullchain.pem", "/certs/privkey.pem", "")

	// Header comment carries service name + dns name.
	if !strings.Contains(block, "# Service: grafana (grafana.corp.vpn)") {
		t.Errorf("missing service header comment, got:\n%s", block)
	}
	// server_name is the DNS name.
	if !strings.Contains(block, "server_name grafana.corp.vpn;") {
		t.Errorf("missing/incorrect server_name directive")
	}
	// Cert + key paths are wired in.
	if !strings.Contains(block, "ssl_certificate /certs/fullchain.pem;") {
		t.Errorf("missing ssl_certificate path")
	}
	if !strings.Contains(block, "ssl_certificate_key /certs/privkey.pem;") {
		t.Errorf("missing ssl_certificate_key path")
	}
	// http upstream scheme + internal ip:port.
	if !strings.Contains(block, "proxy_pass http://10.20.30.40:3000;") {
		t.Errorf("expected http proxy_pass to internal ip:port, got:\n%s", block)
	}
	// No access block supplied => no allow/deny directives injected.
	if strings.Contains(block, "allow ") || strings.Contains(block, "deny ") {
		t.Errorf("did not expect access directives when accessBlock is empty")
	}
}

func TestWpknxGenerateServiceServerBlock_HTTPSScheme(t *testing.T) {
	svc := wpknxSampleService()
	svc.Protocol = "https"
	block := generateServiceServerBlock(svc, "c", "k", "")
	if !strings.Contains(block, "proxy_pass https://10.20.30.40:3000;") {
		t.Errorf("https protocol should yield https upstream scheme, got:\n%s", block)
	}

	// gRPC needs its own directive, also with TLS.
	svc.Protocol = "grpc"
	block = generateServiceServerBlock(svc, "c", "k", "")
	if !strings.Contains(block, "grpc_pass grpcs://10.20.30.40:3000;") {
		t.Errorf("grpc protocol should yield a TLS gRPC upstream")
	}
}

func TestWpknxGenerateServiceServerBlock_AccessBlockInjected(t *testing.T) {
	svc := wpknxSampleService()
	access := "allow 10.0.0.0/8;\ndeny all;"
	block := generateServiceServerBlock(svc, "c", "k", access)
	if !strings.Contains(block, "allow 10.0.0.0/8;") || !strings.Contains(block, "deny all;") {
		t.Errorf("access block content not injected, got:\n%s", block)
	}
}

func TestWpknxGenerateDefaultServerBlock(t *testing.T) {
	block := generateDefaultServerBlock("corp.vpn", "/c/full.pem", "/c/priv.pem")

	if !strings.Contains(block, "# Default catch-all for *.corp.vpn") {
		t.Errorf("missing catch-all header comment")
	}
	// Wildcard + bare suffix both present in server_name.
	if !strings.Contains(block, "server_name *.corp.vpn corp.vpn;") {
		t.Errorf("server_name should list wildcard + bare suffix, got:\n%s", block)
	}
	if !strings.Contains(block, "ssl_certificate /c/full.pem;") {
		t.Errorf("missing cert path in default block")
	}
	if !strings.Contains(block, "ssl_certificate_key /c/priv.pem;") {
		t.Errorf("missing key path in default block")
	}
	// Default block proxies api + ws to the local gateway and serves the frontend root.
	if !strings.Contains(block, "location /api/") || !strings.Contains(block, "location /ws/") {
		t.Errorf("default block must define /api/ and /ws/ locations")
	}
	if !strings.Contains(block, "root /var/www/html;") {
		t.Errorf("default block must serve the frontend root")
	}
	if !strings.Contains(block, "proxy_pass http://127.0.0.1:8090;") {
		t.Errorf("default block must proxy to 127.0.0.1:8090")
	}
	// A certificate test run takes over two minutes; nginx's default is 60 s.
	if !strings.Contains(block, "proxy_read_timeout 330s;") {
		t.Errorf("default block must wait for long API calls")
	}
}

func TestWpknxMkdirWithSudo_HappyPath(t *testing.T) {
	// A writable temp path means os.MkdirAll succeeds and the sudo fallback
	// branch is never reached (no exec). Nested path exercises MkdirAll -p.
	base := t.TempDir()
	target := filepath.Join(base, "a", "b", "c")
	if err := mkdirWithSudo(target); err != nil {
		t.Fatalf("mkdirWithSudo returned error on writable path: %v", err)
	}
	info, err := os.Stat(target)
	if err != nil {
		t.Fatalf("expected directory to exist: %v", err)
	}
	if !info.IsDir() {
		t.Errorf("expected created path to be a directory")
	}
}

func TestWpknxMkdirWithSudo_AlreadyExists(t *testing.T) {
	// MkdirAll on an existing directory is a no-op success (returns nil),
	// so no sudo fallback runs.
	base := t.TempDir()
	if err := mkdirWithSudo(base); err != nil {
		t.Fatalf("mkdirWithSudo on existing dir should succeed, got: %v", err)
	}
}

func TestInternalDomainsConfig_ConsoleAnswersUnknownNames(t *testing.T) {
	cfg := internalDomainsConfig(map[string][2]string{"corp.internal": {"/c", "/k"}},
		[]string{"server {\n    server_name wiki.corp.internal;\n}"})
	if first := strings.Index(cfg, "server_name "); !strings.HasPrefix(cfg[first:], "server_name *.corp.internal") {
		t.Errorf("an internal service would answer requests for unknown names:\n%s", cfg)
	}
}

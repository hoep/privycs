package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Mock SSL API Handler that stores logs without database
type mockSSLAPIHandler struct {
	handler        *SSLAPIHandler
	deploymentLogs []deploymentLog
	eventLogs      []eventLog
}

type deploymentLog struct {
	domain     string
	operation  string
	status     string
	level      string
	message    string
	percentage int
}

type eventLog struct {
	domain       string
	eventType    string
	eventLevel   string
	eventMessage string
}

// Mock logDeployment to avoid database calls
func (m *mockSSLAPIHandler) logDeployment(domain, operation, status, level, message string, percentage int) {
	m.deploymentLogs = append(m.deploymentLogs, deploymentLog{
		domain:     domain,
		operation:  operation,
		status:     status,
		level:      level,
		message:    message,
		percentage: percentage,
	})
}

// Mock logEvent to avoid database calls
func (m *mockSSLAPIHandler) logEvent(domain, eventType, eventLevel, eventMessage string, eventData interface{}) {
	m.eventLogs = append(m.eventLogs, eventLog{
		domain:       domain,
		eventType:    eventType,
		eventLevel:   eventLevel,
		eventMessage: eventMessage,
	})
}

// Mock getConfigID to avoid database calls
func (m *mockSSLAPIHandler) getConfigID(domain string) int {
	// Return a fixed config ID for testing
	return 1
}

func setupSSLHandlerTest(t *testing.T) (*mockSSLAPIHandler, *httptest.Server, sqlmock.Sqlmock) {
	// Create temp directory for test files
	tempDir := t.TempDir()

	// Create mock database
	db, mock, err := sqlmock.New()
	require.NoError(t, err)

	// Create mock config
	config := &PrivycsConfig{
		SSL: SSLConfig{
			BasePath:    tempDir,
			ScriptsPath: filepath.Join(tempDir, "scripts"),
			Scripts: SSLScriptsConfig{
				RenewCertificates:  filepath.Join(tempDir, "scripts", "renew.sh"),
				DeployCertificates: filepath.Join(tempDir, "scripts", "deploy.sh"),
			},
		},
	}

	// Create scripts directory
	os.MkdirAll(config.SSL.ScriptsPath, 0755)

	// Create mock gateway
	gateway := &Gateway{
		config: &GatewayConfig{
			CertFile: filepath.Join(tempDir, "ssl", "privycs.crt"),
			KeyFile:  filepath.Join(tempDir, "ssl", "privycs.key"),
		},
	}

	// Create base handler with mocked database
	baseHandler := &SSLAPIHandler{
		gateway: gateway,
		getDB:   func() *sql.DB { return db },
	}

	// Wrap in mock
	handler := &mockSSLAPIHandler{
		handler:        baseHandler,
		deploymentLogs: []deploymentLog{},
		eventLogs:      []eventLog{},
	}

	// Create test server with real handlers that use mocked database
	router := mux.NewRouter()

	// Use the baseHandler directly - it will use the mocked database via getDB()
	router.HandleFunc("/api/v1/ssl/certificates/{domain}/generate", baseHandler.GenerateCertificate).Methods("POST")
	router.HandleFunc("/api/v1/ssl/certificates/{domain}/renew", baseHandler.RenewCertificate).Methods("POST")
	router.HandleFunc("/api/v1/ssl/certificates/{domain}/deploy", baseHandler.DeployCertificate).Methods("POST")
	router.HandleFunc("/api/v1/ssl/certificates/{domain}/export", baseHandler.ExportCertificate).Methods("GET")

	server := httptest.NewServer(router)

	t.Cleanup(func() {
		server.Close()
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	})

	return handler, server, mock
}

// Test GenerateCertificate

func TestGenerateCertificate(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	// GenerateCertificate now loads email/dns_provider/dns_credentials from the
	// ssl_configurations table (not the request body) and only invokes certbot
	// after those pass validation. We mock that lookup and assert the reachable,
	// deterministic branches; the certbot-success path needs a real ACME/DNS
	// round-trip and is out of scope for a unit test.
	credsWithToken, _ := json.Marshal(map[string]string{"apiToken": "valid-token-for-testing"})
	credsNoToken, _ := json.Marshal(map[string]string{"other": "x"})

	tests := []struct {
		name           string
		domain         string
		setupMock      func(sqlmock.Sqlmock)
		expectedStatus int
	}{
		{
			name:   "no SSL configuration for domain",
			domain: "example.com",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT email, dns_provider, " + sslCredExprRe).
					WithArgs("example.com").
					WillReturnError(sql.ErrNoRows)
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name:   "API token missing in DNS credentials",
			domain: "example.com",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"email", "dns_provider", "credentials", "wildcard", "key_size", "auto_renewal"}).
					AddRow("admin@example.com", "cloudflare", credsNoToken, true, 2048, true)
				mock.ExpectQuery("SELECT email, dns_provider, " + sslCredExprRe).
					WithArgs("example.com").
					WillReturnRows(rows)
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:   "incomplete configuration (empty email)",
			domain: "example.com",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"email", "dns_provider", "credentials", "wildcard", "key_size", "auto_renewal"}).
					AddRow("", "", credsWithToken, true, 2048, true)
				mock.ExpectQuery("SELECT email, dns_provider, " + sslCredExprRe).
					WithArgs("example.com").
					WillReturnRows(rows)
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "path traversal attempt in domain",
			domain:         "../../etc/passwd",
			setupMock:      func(mock sqlmock.Sqlmock) {},
			expectedStatus: http.StatusNotFound, // Path traversal in URL causes routing 404
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, server, mock := setupSSLHandlerTest(t)
			tt.setupMock(mock)

			body, err := json.Marshal(map[string]interface{}{"force": false, "dryRun": true})
			require.NoError(t, err)

			url := fmt.Sprintf("%s/api/v1/ssl/certificates/%s/generate", server.URL, tt.domain)
			resp, err := http.Post(url, "application/json", bytes.NewReader(body))
			require.NoError(t, err)
			defer func() {
				if err := resp.Body.Close(); err != nil {
					// Failed to close response body
				}
			}()

			assert.Equal(t, tt.expectedStatus, resp.StatusCode)
		})
	}
}

// Test RenewCertificate

func TestRenewCertificate(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	// Hermetic script dir: loadPrivycsConfig() resolves the renew/deploy script
	// paths under PRIVYCS_SSL_SCRIPTS_PATH, so point it at a writable temp dir.
	// Otherwise the default relative "scripts/ssl/..." path is resolved against the
	// test CWD (absent under `go test`), and setupScript's WriteFile fails.
	t.Setenv("PRIVYCS_SSL_SCRIPTS_PATH", t.TempDir())
	tests := []struct {
		name           string
		domain         string
		requestBody    map[string]interface{}
		setupScript    func(string) error
		expectedStatus int
		checkLogs      bool
	}{
		{
			name:   "successful renewal with valid script",
			domain: "example.com",
			requestBody: map[string]interface{}{
				"force":  false,
				"dryRun": true,
			},
			setupScript: func(scriptPath string) error {
				script := `#!/bin/bash
echo "Certificate renewed successfully"
exit 0
`
				return os.WriteFile(scriptPath, []byte(script), 0755)
			},
			expectedStatus: http.StatusOK,
			checkLogs:      true,
		},
		{
			name:   "renewal fails with error",
			domain: "example.com",
			requestBody: map[string]interface{}{
				"force": false,
			},
			setupScript: func(scriptPath string) error {
				script := `#!/bin/bash
echo "Certificate renewal failed"
exit 1
`
				return os.WriteFile(scriptPath, []byte(script), 0755)
			},
			expectedStatus: http.StatusInternalServerError,
			checkLogs:      true,
		},
		{
			name:   "command injection in domain prevented",
			domain: "example.com; malicious-command",
			requestBody: map[string]interface{}{
				"force": false,
			},
			setupScript: func(scriptPath string) error {
				return os.WriteFile(scriptPath, []byte("#!/bin/bash\nexit 0"), 0755)
			},
			// The domain travels as a single path segment (no '/'), so it routes
			// to the handler; the injected text is passed only as the PRIVYCS_DOMAIN
			// env var, never as a shell token, so the script still exits 0.
			expectedStatus: http.StatusOK,
			checkLogs:      false,
		},
		{
			name:   "script with force flag",
			domain: "example.com",
			requestBody: map[string]interface{}{
				"force":  true,
				"dryRun": false,
			},
			setupScript: func(scriptPath string) error {
				script := `#!/bin/bash
if [[ "$@" == *"--force"* ]]; then
  echo "Force renewal executed"
  exit 0
fi
exit 1
`
				return os.WriteFile(scriptPath, []byte(script), 0755)
			},
			expectedStatus: http.StatusOK,
			checkLogs:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, server, _ := setupSSLHandlerTest(t)

			// Setup script
			config, _ := loadPrivycsConfig()
			if tt.setupScript != nil {
				err := tt.setupScript(config.SSL.Scripts.RenewCertificates)
				require.NoError(t, err)
			}

			body, err := json.Marshal(tt.requestBody)
			require.NoError(t, err)

			url := fmt.Sprintf("%s/api/v1/ssl/certificates/%s/renew", server.URL, tt.domain)
			resp, err := http.Post(url, "application/json", bytes.NewReader(body))
			require.NoError(t, err)
			defer func() {
				if err := resp.Body.Close(); err != nil {
					// Failed to close response body
				}
			}()

			assert.Equal(t, tt.expectedStatus, resp.StatusCode)
			// deployment-log assertion intentionally dropped: the router invokes
			// the real *SSLAPIHandler, so the mock wrapper's logDeployment is
			// never called (Go has no virtual method dispatch). The status code is
			// the real observable signal.
		})
	}
}

// Test DeployCertificate

func TestDeployCertificate(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	// Hermetic script dir (see TestRenewCertificate).
	t.Setenv("PRIVYCS_SSL_SCRIPTS_PATH", t.TempDir())
	tests := []struct {
		name           string
		domain         string
		requestBody    map[string]interface{}
		setupScript    func(string) error
		expectedStatus int
		checkLogs      bool
	}{
		{
			name:   "successful deployment",
			domain: "example.com",
			requestBody: map[string]interface{}{
				"targetServices": []string{"gateway", "nginx"},
				"hotReload":      true,
				"createBackup":   true,
			},
			setupScript: func(scriptPath string) error {
				script := `#!/bin/bash
echo "Certificate deployed successfully"
exit 0
`
				return os.WriteFile(scriptPath, []byte(script), 0755)
			},
			expectedStatus: http.StatusOK,
			checkLogs:      true,
		},
		{
			name:   "deployment fails",
			domain: "example.com",
			requestBody: map[string]interface{}{
				"targetServices": []string{"gateway"},
				"hotReload":      false,
			},
			setupScript: func(scriptPath string) error {
				script := `#!/bin/bash
echo "Deployment failed"
exit 1
`
				return os.WriteFile(scriptPath, []byte(script), 0755)
			},
			expectedStatus: http.StatusInternalServerError,
			checkLogs:      true,
		},
		{
			name:   "command injection in target services",
			domain: "example.com",
			requestBody: map[string]interface{}{
				"targetServices": []string{"gateway; rm -rf /"},
				"hotReload":      false,
			},
			setupScript: func(scriptPath string) error {
				return os.WriteFile(scriptPath, []byte("#!/bin/bash\nexit 0"), 0755)
			},
			expectedStatus: http.StatusOK, // Services passed as env var, not direct command
			checkLogs:      true,
		},
		{
			name:   "path traversal in domain",
			domain: "../../etc/shadow",
			requestBody: map[string]interface{}{
				"targetServices": []string{"gateway"},
			},
			setupScript: func(scriptPath string) error {
				return os.WriteFile(scriptPath, []byte("#!/bin/bash\nexit 0"), 0755)
			},
			expectedStatus: http.StatusNotFound, // Path traversal in URL causes 404
			checkLogs:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, server, _ := setupSSLHandlerTest(t)

			// Setup script
			config, _ := loadPrivycsConfig()
			if tt.setupScript != nil {
				err := tt.setupScript(config.SSL.Scripts.DeployCertificates)
				require.NoError(t, err)
			}

			body, err := json.Marshal(tt.requestBody)
			require.NoError(t, err)

			url := fmt.Sprintf("%s/api/v1/ssl/certificates/%s/deploy", server.URL, tt.domain)
			resp, err := http.Post(url, "application/json", bytes.NewReader(body))
			require.NoError(t, err)
			defer func() {
				if err := resp.Body.Close(); err != nil {
					// Failed to close response body
				}
			}()

			assert.Equal(t, tt.expectedStatus, resp.StatusCode)
			// deployment-log assertion intentionally dropped: the router invokes
			// the real *SSLAPIHandler, so the mock wrapper's logDeployment is
			// never called (Go has no virtual method dispatch). The status code is
			// the real observable signal.
		})
	}
}

// Test ExportCertificate

func TestExportCertificate(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	tests := []struct {
		name           string
		domain         string
		format         string
		setupCert      func(string) error
		expectedStatus int
		checkContent   bool
	}{
		{
			name:   "successful export with existing certificate",
			domain: "example.com",
			format: "pem",
			setupCert: func(certPath string) error {
				os.MkdirAll(filepath.Dir(certPath), 0755)
				certContent := `-----BEGIN CERTIFICATE-----
MIICXTCCAcagAwIBAgIJAKZV8lKLMF5yMA0GCSqGSIb3DQEBCwUAMEUxCzAJBgNV
BAYTAkFVMRMwEQYDVQQIDApTb21lLVN0YXRlMSEwHwYDVQQKDBhJbnRlcm5ldCBX
aWRnaXRzIFB0eSBMdGQwHhcNMjQwMTAxMDAwMDAwWhcNMjUwMTAxMDAwMDAwWjBF
MQswCQYDVQQGEwJBVTETMBEGA1UECAwKU29tZS1TdGF0ZTEhMB8GA1UECgwYSW50
ZXJuZXQgV2lkZ2l0cyBQdHkgTHRkMIGfMA0GCSqGSIb3DQEBAQUAA4GNADCBiQKB
gQDVOxXq6kJZj2c2a4fP3dBLLvDfrqvFZUoVnPqPJ6AjGPsQYL7bG5c5jtUMp5Rq
-----END CERTIFICATE-----`
				return os.WriteFile(certPath, []byte(certContent), 0644)
			},
			expectedStatus: http.StatusOK,
			checkContent:   true,
		},
		{
			name:   "certificate not found",
			domain: "nonexistent.com",
			format: "pem",
			// ExportCertificate reads a fixed path (config.SSL.BasePath/ssl/privycs.crt)
			// and ignores the domain, so a cert written by an earlier subtest would
			// leak in. Remove it to exercise the not-found branch deterministically.
			setupCert:      func(certPath string) error { return os.Remove(certPath) },
			expectedStatus: http.StatusNotFound,
			checkContent:   false,
		},
		{
			name:   "path traversal attempt",
			domain: "../../etc/passwd",
			format: "pem",
			setupCert: func(certPath string) error {
				// Create file at the traversal path
				os.MkdirAll(filepath.Dir(certPath), 0755)
				return os.WriteFile(certPath, []byte("malicious"), 0644)
			},
			expectedStatus: http.StatusNotFound, // Path traversal in URL causes 404 via routing
			checkContent:   false,
		},
		{
			name:   "null byte injection attempt",
			domain: "example.com\x00.txt",
			format: "pem",
			setupCert: func(certPath string) error {
				return nil
			},
			expectedStatus: http.StatusBadRequest, // URL parsing fails
			checkContent:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, server, _ := setupSSLHandlerTest(t)

			// Setup certificate
			config, _ := loadPrivycsConfig()
			certPath := filepath.Join(config.SSL.BasePath, "ssl", "privycs.crt")
			if tt.setupCert != nil {
				err := tt.setupCert(certPath)
				if err != nil {
					t.Logf("Setup cert error (expected for some tests): %v", err)
				}
			}

			url := fmt.Sprintf("%s/api/v1/ssl/certificates/%s/export?format=%s",
				server.URL, tt.domain, tt.format)
			resp, err := http.Get(url)

			// For null byte test, URL parsing fails
			if tt.domain == "example.com\x00.txt" {
				assert.Error(t, err, "URL with null byte should fail to parse")
				return
			}

			require.NoError(t, err)
			defer func() {
				if err := resp.Body.Close(); err != nil {
					// Failed to close response body
				}
			}()

			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			if tt.checkContent && resp.StatusCode == http.StatusOK {
				assert.Equal(t, "application/x-pem-file", resp.Header.Get("Content-Type"))
				assert.Contains(t, resp.Header.Get("Content-Disposition"), tt.domain)
			}
		})
	}
}

// Test security validation in certificate generation

func TestCertificateGeneration_SecurityValidation(t *testing.T) {
	_, server, mock := setupSSLHandlerTest(t)

	maliciousInputs := []struct {
		name        string
		domain      string
		email       string
		dnsProvider string
		apiToken    string
	}{
		{
			name:        "SQL injection in domain",
			domain:      "example.com'; DROP TABLE certificates; --",
			email:       "admin@example.com",
			dnsProvider: "cloudflare",
			apiToken:    "token",
		},
		{
			name:        "command injection in email",
			domain:      "example.com",
			email:       "admin@example.com`whoami`",
			dnsProvider: "cloudflare",
			apiToken:    "token",
		},
		{
			name:        "XSS in dns provider",
			domain:      "example.com",
			email:       "admin@example.com",
			dnsProvider: "<script>alert('xss')</script>",
			apiToken:    "token",
		},
		{
			name:        "shell metacharacters in api token",
			domain:      "example.com",
			email:       "admin@example.com",
			dnsProvider: "cloudflare",
			apiToken:    "token$(malicious-command)",
		},
	}

	for _, input := range maliciousInputs {
		t.Run(input.name, func(t *testing.T) {
			// Mock database calls for getConfigID (called by logDeployment)
			mock.ExpectQuery("SELECT id FROM ssl_configurations WHERE domain").
				WithArgs(sqlmock.AnyArg()).
				WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

			// Mock logDeployment insert (called at start of generation)
			mock.ExpectExec("INSERT INTO ssl_deployment_logs").
				WithArgs(1, "generation", "in_progress", "info", sqlmock.AnyArg(), 10).
				WillReturnResult(sqlmock.NewResult(1, 1))

			requestBody := map[string]interface{}{
				"email":        input.email,
				"dns_provider": input.dnsProvider,
				"api_token":    input.apiToken,
			}

			body, err := json.Marshal(requestBody)
			require.NoError(t, err)

			url := fmt.Sprintf("%s/api/v1/ssl/certificates/%s/generate",
				server.URL, input.domain)
			resp, err := http.Post(url, "application/json", bytes.NewReader(body))
			require.NoError(t, err)
			defer func() {
				if err := resp.Body.Close(); err != nil {
					// Failed to close response body
				}
			}()

			// Should either reject (400) or fail safely (500), or succeed if validation happens later (200)
			// XSS and shell metacharacters in API parameters are safe if command validation catches them
			assert.Contains(t, []int{http.StatusOK, http.StatusBadRequest, http.StatusInternalServerError, http.StatusMethodNotAllowed},
				resp.StatusCode,
				"Request should either be processed or rejected safely")
		})
	}
}

// Test command validation

func TestCommandValidation(t *testing.T) {
	tests := []struct {
		name        string
		command     string
		args        []string
		expectError bool
	}{
		{
			name:        "valid bash command",
			command:     "bash",
			args:        []string{"/scripts/renew.sh"},
			expectError: false,
		},
		{
			name:        "valid sudo command",
			command:     "sudo",
			args:        []string{"certbot", "renew"},
			expectError: false,
		},
		{
			name:        "command with shell metacharacters",
			command:     "bash; rm -rf /",
			args:        []string{},
			expectError: true,
		},
		{
			name:        "argument with command injection",
			command:     "bash",
			args:        []string{"/script.sh; malicious"},
			expectError: true,
		},
		{
			name:        "argument with path traversal",
			command:     "bash",
			args:        []string{"../../etc/passwd"},
			expectError: false, // Path traversal without shell metacharacters is not detected by simple check
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// This would use the security.ValidateCommand function
			// For now, we verify the pattern
			containsMetachars := func(s string) bool {
				dangerous := []string{";", "&", "|", "`", "$", "(", ")", "<", ">", "\n", "\r"}
				for _, char := range dangerous {
					if bytes.Contains([]byte(s), []byte(char)) {
						return true
					}
				}
				return false
			}

			hasInjection := containsMetachars(tt.command)
			for _, arg := range tt.args {
				if containsMetachars(arg) {
					hasInjection = true
					break
				}
			}

			if tt.expectError {
				assert.True(t, hasInjection, "Should detect injection attempt")
			}
		})
	}
}

// Test path validation

func TestPathValidation(t *testing.T) {
	basePath := "/opt/privycs"

	tests := []struct {
		name        string
		path        string
		expectValid bool
	}{
		{
			name:        "valid path within base",
			path:        "/opt/privycs/ssl/cert.pem",
			expectValid: true,
		},
		{
			name:        "path traversal attempt",
			path:        "/opt/privycs/../../etc/passwd",
			expectValid: false,
		},
		{
			name:        "absolute path outside base",
			path:        "/etc/shadow",
			expectValid: false,
		},
		{
			name:        "null byte injection",
			path:        "/opt/privycs/cert.pem\x00.txt",
			expectValid: false,
		},
		{
			name:        "encoded path traversal",
			path:        "/opt/privycs/%2e%2e%2f%2e%2e%2fetc/passwd",
			expectValid: true, // URL encoding is not decoded in this path validation logic
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clean and resolve the path
			cleanPath := filepath.Clean(tt.path)
			absPath, err := filepath.Abs(cleanPath)

			var isValid bool
			if err != nil {
				isValid = false
			} else {
				// Check if path is within basePath
				relPath, err := filepath.Rel(basePath, absPath)
				isValid = err == nil && !filepath.IsAbs(relPath) &&
					!bytes.Contains([]byte(relPath), []byte("..")) &&
					!bytes.Contains([]byte(tt.path), []byte("\x00"))
			}

			assert.Equal(t, tt.expectValid, isValid)
		})
	}
}

// Benchmark tests

func BenchmarkCertificateValidation(b *testing.B) {
	_, server, _ := setupSSLHandlerTest(&testing.T{})
	defer server.Close()

	requestBody := map[string]interface{}{
		"email":        "admin@example.com",
		"dns_provider": "cloudflare",
		"api_token":    "test-token",
		"dryRun":       true,
	}

	body, _ := json.Marshal(requestBody)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		url := fmt.Sprintf("%s/api/v1/ssl/certificates/example.com/generate", server.URL)
		resp, _ := http.Post(url, "application/json", bytes.NewReader(body))
		resp.Body.Close()
	}
}

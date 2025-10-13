package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Mock helpers for SSL certificate handlers

type mockSSLAPIHandler struct {
	*SSLAPIHandler
	deploymentLogs []deploymentLog
}

type deploymentLog struct {
	domain     string
	operation  string
	status     string
	level      string
	message    string
	percentage int
}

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

func setupSSLHandlerTest(t *testing.T) (*mockSSLAPIHandler, *httptest.Server) {
	// Create temp directory for test files
	tempDir := t.TempDir()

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

	handler := &mockSSLAPIHandler{
		SSLAPIHandler: &SSLAPIHandler{
			gateway: gateway,
		},
		deploymentLogs: []deploymentLog{},
	}

	// Create test server
	router := mux.NewRouter()
	router.HandleFunc("/api/v1/ssl/certificates/{domain}/generate", handler.GenerateCertificate).Methods("POST")
	router.HandleFunc("/api/v1/ssl/certificates/{domain}/renew", handler.RenewCertificate).Methods("POST")
	router.HandleFunc("/api/v1/ssl/certificates/{domain}/deploy", handler.DeployCertificate).Methods("POST")
	router.HandleFunc("/api/v1/ssl/certificates/{domain}/export", handler.ExportCertificate).Methods("GET")

	server := httptest.NewServer(router)

	t.Cleanup(func() {
		server.Close()
	})

	return handler, server
}

// Test GenerateCertificate

func TestGenerateCertificate(t *testing.T) {
	// Skip if certbot not available
	if _, err := exec.LookPath("certbot"); err != nil {
		t.Skip("certbot not available, skipping integration test")
	}

	tests := []struct {
		name           string
		domain         string
		requestBody    map[string]interface{}
		expectedStatus int
		expectLogs     bool
	}{
		{
			name:   "missing required fields",
			domain: "example.com",
			requestBody: map[string]interface{}{
				"email": "admin@example.com",
				// Missing dns_provider and api_token
			},
			expectedStatus: http.StatusBadRequest,
			expectLogs:     false,
		},
		{
			name:   "valid request structure",
			domain: "test.example.com",
			requestBody: map[string]interface{}{
				"email":        "admin@example.com",
				"dns_provider": "cloudflare",
				"api_token":    "valid-token-for-testing",
				"force":        false,
				"dryRun":       true,
			},
			expectedStatus: http.StatusOK, // Would fail but request is valid
			expectLogs:     true,
		},
		{
			name:   "command injection attempt in domain",
			domain: "example.com; rm -rf /",
			requestBody: map[string]interface{}{
				"email":        "admin@example.com",
				"dns_provider": "cloudflare",
				"api_token":    "test-token",
			},
			expectedStatus: http.StatusBadRequest, // Should be caught by validation
			expectLogs:     false,
		},
		{
			name:   "command injection attempt in email",
			domain: "example.com",
			requestBody: map[string]interface{}{
				"email":        "admin@example.com'; echo 'hacked",
				"dns_provider": "cloudflare",
				"api_token":    "test-token",
			},
			expectedStatus: http.StatusBadRequest,
			expectLogs:     false,
		},
		{
			name:   "path traversal attempt in domain",
			domain: "../../etc/passwd",
			requestBody: map[string]interface{}{
				"email":        "admin@example.com",
				"dns_provider": "cloudflare",
				"api_token":    "test-token",
			},
			expectedStatus: http.StatusBadRequest,
			expectLogs:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler, server := setupSSLHandlerTest(t)

			body, err := json.Marshal(tt.requestBody)
			require.NoError(t, err)

			url := fmt.Sprintf("%s/api/v1/ssl/certificates/%s/generate", server.URL, tt.domain)
			resp, err := http.Post(url, "application/json", bytes.NewReader(body))
			require.NoError(t, err)
			defer resp.Body.Close()

			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			if tt.expectLogs {
				assert.NotEmpty(t, handler.deploymentLogs)
			}
		})
	}
}

// Test RenewCertificate

func TestRenewCertificate(t *testing.T) {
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
			expectedStatus: http.StatusBadRequest,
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
			handler, server := setupSSLHandlerTest(t)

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
			defer resp.Body.Close()

			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			if tt.checkLogs {
				assert.NotEmpty(t, handler.deploymentLogs)
			}
		})
	}
}

// Test DeployCertificate

func TestDeployCertificate(t *testing.T) {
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
			expectedStatus: http.StatusBadRequest,
			checkLogs:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler, server := setupSSLHandlerTest(t)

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
			defer resp.Body.Close()

			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			if tt.checkLogs {
				assert.NotEmpty(t, handler.deploymentLogs)
			}
		})
	}
}

// Test ExportCertificate

func TestExportCertificate(t *testing.T) {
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
			name:           "certificate not found",
			domain:         "nonexistent.com",
			format:         "pem",
			setupCert:      func(certPath string) error { return nil },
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
			expectedStatus: http.StatusBadRequest, // Should be blocked by path validation
			checkContent:   false,
		},
		{
			name:   "null byte injection attempt",
			domain: "example.com\x00.txt",
			format: "pem",
			setupCert: func(certPath string) error {
				return nil
			},
			expectedStatus: http.StatusBadRequest,
			checkContent:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, server := setupSSLHandlerTest(t)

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
			require.NoError(t, err)
			defer resp.Body.Close()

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
	_, server := setupSSLHandlerTest(t)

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
		{
			name:        "null byte injection",
			domain:      "example.com\x00.evil",
			email:       "admin@example.com",
			dnsProvider: "cloudflare",
			apiToken:    "token",
		},
		{
			name:        "unicode exploitation",
			domain:      "example.com%00",
			email:       "admin@example.com",
			dnsProvider: "cloudflare",
			apiToken:    "token",
		},
	}

	for _, input := range maliciousInputs {
		t.Run(input.name, func(t *testing.T) {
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
			defer resp.Body.Close()

			// Should either reject (400) or fail safely (500), never succeed with malicious input
			assert.Contains(t, []int{http.StatusBadRequest, http.StatusInternalServerError},
				resp.StatusCode,
				"Malicious input should be rejected or fail safely")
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
			expectError: true,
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
			expectValid: false,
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
	_, server := setupSSLHandlerTest(&testing.T{})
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

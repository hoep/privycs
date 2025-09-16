package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestSSLAPIHandler_GetDefaultConfiguration tests the GetDefaultConfiguration endpoint
func TestSSLAPIHandler_GetDefaultConfiguration(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	handler := &SSLAPIHandler{db: db}

	t.Run("Success - Returns Default Configuration", func(t *testing.T) {
		mock.ExpectQuery("SELECT domain, email, dns_provider").
			WillReturnRows(sqlmock.NewRows([]string{
				"domain", "email", "dns_provider", "api_token", "account_id",
				"auto_renewal", "wildcard", "certificate_type", "key_size",
			}).AddRow(
				"example.com", "admin@example.com", "cloudflare", "test-token", "acc-123",
				true, false, "rsa", 4096,
			))

		req := httptest.NewRequest(http.MethodGet, "/api/v1/ssl/config", nil)
		w := httptest.NewRecorder()

		handler.GetDefaultConfiguration(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		
		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, "example.com", response["domain"])
		assert.Equal(t, "admin@example.com", response["email"])
	})

	t.Run("No Configuration Found", func(t *testing.T) {
		mock.ExpectQuery("SELECT domain, email, dns_provider").
			WillReturnError(sql.ErrNoRows)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/ssl/config", nil)
		w := httptest.NewRecorder()

		handler.GetDefaultConfiguration(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		
		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, "", response["domain"])
		assert.Equal(t, float64(2048), response["keySize"])
	})
}

// TestSSLAPIHandler_SaveConfiguration tests the SaveConfiguration endpoint
func TestSSLAPIHandler_SaveConfiguration(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	handler := &SSLAPIHandler{db: db}

	t.Run("Success - Save New Configuration", func(t *testing.T) {
		config := map[string]interface{}{
			"domain":      "example.com",
			"email":       "admin@example.com",
			"dnsProvider": "cloudflare",
			"apiToken":    "test-token",
			"autoRenewal": true,
			"wildcard":    false,
		}

		body, _ := json.Marshal(config)

		mock.ExpectExec("INSERT INTO ssl_configurations").
			WillReturnResult(sqlmock.NewResult(1, 1))

		req := httptest.NewRequest(http.MethodPost, "/api/v1/ssl/config", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		handler.SaveConfiguration(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		
		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, true, response["success"])
	})

	t.Run("Invalid JSON", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/ssl/config", strings.NewReader("invalid json"))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		handler.SaveConfiguration(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("Database Error", func(t *testing.T) {
		config := map[string]interface{}{
			"domain": "example.com",
			"email":  "admin@example.com",
		}

		body, _ := json.Marshal(config)

		mock.ExpectExec("INSERT INTO ssl_configurations").
			WillReturnError(fmt.Errorf("database error"))

		req := httptest.NewRequest(http.MethodPost, "/api/v1/ssl/config", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		handler.SaveConfiguration(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

// TestSSLAPIHandler_GenerateCertificate tests the GenerateCertificate endpoint
func TestSSLAPIHandler_GenerateCertificate(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	handler := &SSLAPIHandler{db: db}

	t.Run("Missing Required Parameters", func(t *testing.T) {
		config := map[string]interface{}{
			"email": "admin@example.com",
		}

		body, _ := json.Marshal(config)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/ssl/certificate/example.com/generate", bytes.NewReader(body))
		req = mux.SetURLVars(req, map[string]string{"domain": "example.com"})
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		handler.GenerateCertificate(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "Missing required fields")
	})

	t.Run("Valid Request Parameters", func(t *testing.T) {
		config := map[string]interface{}{
			"email":        "admin@example.com",
			"dns_provider": "cloudflare",
			"api_token":    "test-token",
			"dryRun":       true,
		}

		body, _ := json.Marshal(config)

		// Mock database calls
		mock.ExpectExec("INSERT INTO ssl_deployments").
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectExec("UPDATE ssl_deployments").
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectExec("INSERT INTO ssl_events").
			WillReturnResult(sqlmock.NewResult(1, 1))

		req := httptest.NewRequest(http.MethodPost, "/api/v1/ssl/certificate/example.com/generate", bytes.NewReader(body))
		req = mux.SetURLVars(req, map[string]string{"domain": "example.com"})
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		// Note: This will try to execute certbot, which will fail in test environment
		// but we can still test the request validation and initial processing
		handler.GenerateCertificate(w, req)

		// Check that streaming headers are set
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))
		assert.Equal(t, "chunked", w.Header().Get("Transfer-Encoding"))
		
		// Response will contain progress messages and error (since certbot won't actually run)
		body_str := w.Body.String()
		assert.Contains(t, body_str, "Starting certificate generation")
	})
}

// TestSSLAPIHandler_GetCertificateStatus tests the GetCertificateStatus endpoint
func TestSSLAPIHandler_GetCertificateStatus(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	handler := &SSLAPIHandler{db: db}

	t.Run("Certificate Found", func(t *testing.T) {
		mock.ExpectQuery("SELECT issued_at, expires_at, issuer").
			WillReturnRows(sqlmock.NewRows([]string{
				"issued_at", "expires_at", "issuer", "serial_number", "key_type", "key_size", "san_domains",
			}).AddRow(
				time.Now().Add(-30*24*time.Hour), time.Now().Add(60*24*time.Hour), 
				"Let's Encrypt", "123456", "RSA", 2048, "example.com,www.example.com",
			))

		req := httptest.NewRequest(http.MethodGet, "/api/v1/ssl/certificate/example.com/status", nil)
		req = mux.SetURLVars(req, map[string]string{"domain": "example.com"})
		w := httptest.NewRecorder()

		handler.GetCertificateStatus(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		
		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, true, response["exists"])
		assert.Equal(t, true, response["valid"])
	})

	t.Run("Certificate Not Found", func(t *testing.T) {
		mock.ExpectQuery("SELECT issued_at, expires_at, issuer").
			WillReturnError(sql.ErrNoRows)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/ssl/certificate/example.com/status", nil)
		req = mux.SetURLVars(req, map[string]string{"domain": "example.com"})
		w := httptest.NewRecorder()

		handler.GetCertificateStatus(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		
		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, false, response["exists"])
	})
}

// TestSSLAPIHandler_GetHealthDashboard tests the GetHealthDashboard endpoint
func TestSSLAPIHandler_GetHealthDashboard(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	handler := &SSLAPIHandler{db: db}

	t.Run("Success - Returns Health Dashboard", func(t *testing.T) {
		// Mock active certificates query
		mock.ExpectQuery("SELECT COUNT").
			WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(5))

		// Mock expiring soon query
		mock.ExpectQuery("SELECT COUNT.*expires_at").
			WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))

		// Mock expired query
		mock.ExpectQuery("SELECT COUNT.*expires_at <").
			WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

		// Mock recent deployments query
		mock.ExpectQuery("SELECT deployment_id, domain, action").
			WillReturnRows(sqlmock.NewRows([]string{
				"deployment_id", "domain", "action", "status", "message", "started_at", "completed_at",
			}).AddRow(
				1, "example.com", "generation", "completed", "Success", time.Now(), time.Now(),
			))

		// Mock upcoming renewals query
		mock.ExpectQuery("SELECT domain, expires_at FROM ssl_certificates").
			WillReturnRows(sqlmock.NewRows([]string{
				"domain", "expires_at",
			}).AddRow(
				"example.com", time.Now().Add(20*24*time.Hour),
			))

		req := httptest.NewRequest(http.MethodGet, "/api/v1/ssl/health/dashboard", nil)
		w := httptest.NewRecorder()

		handler.GetHealthDashboard(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		
		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		
		summary := response["summary"].(map[string]interface{})
		assert.Equal(t, float64(5), summary["active_certificates"])
		assert.Equal(t, float64(2), summary["expiring_soon"])
		assert.Equal(t, float64(1), summary["expired"])
	})

	t.Run("Database Error", func(t *testing.T) {
		mock.ExpectQuery("SELECT COUNT").
			WillReturnError(fmt.Errorf("database error"))

		req := httptest.NewRequest(http.MethodGet, "/api/v1/ssl/health/dashboard", nil)
		w := httptest.NewRecorder()

		handler.GetHealthDashboard(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

// TestSSLAPIHandler_ReloadServices tests the ReloadServices endpoint
func TestSSLAPIHandler_ReloadServices(t *testing.T) {
	db, _, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	handler := &SSLAPIHandler{db: db}

	t.Run("Reload Services Request", func(t *testing.T) {
		config := map[string]interface{}{
			"services": []string{"nginx", "apache"},
		}

		body, _ := json.Marshal(config)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/ssl/services/reload", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		handler.ReloadServices(w, req)

		// This will fail to actually reload services in test environment
		// but we can verify the response structure
		assert.Equal(t, http.StatusOK, w.Code)
		
		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Contains(t, response, "results")
	})
}

// TestSSLAPIHandler_StreamDeploymentLogs tests the StreamDeploymentLogs endpoint
func TestSSLAPIHandler_StreamDeploymentLogs(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	handler := &SSLAPIHandler{db: db}

	t.Run("Stream Logs", func(t *testing.T) {
		mock.ExpectQuery("SELECT log_entry, created_at FROM ssl_deployment_logs").
			WillReturnRows(sqlmock.NewRows([]string{
				"log_entry", "created_at",
			}).AddRow(
				"Starting certificate generation", time.Now(),
			).AddRow(
				"Certificate generated successfully", time.Now(),
			))

		req := httptest.NewRequest(http.MethodGet, "/api/v1/ssl/logs/example.com/stream", nil)
		req = mux.SetURLVars(req, map[string]string{"domain": "example.com"})
		w := httptest.NewRecorder()

		handler.StreamDeploymentLogs(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "text/event-stream", w.Header().Get("Content-Type"))
		
		body := w.Body.String()
		assert.Contains(t, body, "Starting certificate generation")
		assert.Contains(t, body, "Certificate generated successfully")
	})
}

// TestSSLAPIHandler_GetEvents tests the GetEvents endpoint
func TestSSLAPIHandler_GetEvents(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	handler := &SSLAPIHandler{db: db}

	t.Run("Get Events with Limit", func(t *testing.T) {
		mock.ExpectQuery("SELECT event_id, event_type, severity").
			WillReturnRows(sqlmock.NewRows([]string{
				"event_id", "event_type", "severity", "message", "metadata", "created_at",
			}).AddRow(
				1, "certificate_generated", "info", "Certificate generated", "{}", time.Now(),
			).AddRow(
				2, "certificate_expired", "warning", "Certificate expired", "{}", time.Now(),
			))

		req := httptest.NewRequest(http.MethodGet, "/api/v1/ssl/events/example.com?limit=10", nil)
		req = mux.SetURLVars(req, map[string]string{"domain": "example.com"})
		w := httptest.NewRecorder()

		handler.GetEvents(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		
		var response []map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Len(t, response, 2)
		assert.Equal(t, "certificate_generated", response[0]["event_type"])
	})
}

// TestSSLAPIHandler_RunHealthCheck tests the RunHealthCheck endpoint
func TestSSLAPIHandler_RunHealthCheck(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	handler := &SSLAPIHandler{db: db}

	t.Run("Run Health Check", func(t *testing.T) {
		// Mock certificate check
		mock.ExpectQuery("SELECT expires_at FROM ssl_certificates").
			WillReturnRows(sqlmock.NewRows([]string{"expires_at"}).
				AddRow(time.Now().Add(30*24*time.Hour)))

		// Mock insert health check result
		mock.ExpectExec("INSERT INTO ssl_health_checks").
			WillReturnResult(sqlmock.NewResult(1, 1))

		req := httptest.NewRequest(http.MethodPost, "/api/v1/ssl/health/example.com/check", nil)
		req = mux.SetURLVars(req, map[string]string{"domain": "example.com"})
		w := httptest.NewRecorder()

		handler.RunHealthCheck(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		
		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, "example.com", response["domain"])
		assert.Contains(t, response, "certificate_valid")
	})
}

// TestSSLAPIHandler_Helpers tests helper methods
func TestSSLAPIHandler_Helpers(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	handler := &SSLAPIHandler{db: db}

	t.Run("logDeployment", func(t *testing.T) {
		mock.ExpectExec("INSERT INTO ssl_deployments").
			WillReturnResult(sqlmock.NewResult(1, 1))

		handler.logDeployment("example.com", "test", "started", "info", "Test message", 0)
		
		// Verify expectations
		err = mock.ExpectationsWereMet()
		assert.NoError(t, err)
	})

	t.Run("logEvent", func(t *testing.T) {
		mock.ExpectExec("INSERT INTO ssl_events").
			WillReturnResult(sqlmock.NewResult(1, 1))

		metadata := map[string]interface{}{"key": "value"}
		handler.logEvent("example.com", "test_event", "info", "Test event", metadata)
		
		// Verify expectations
		err = mock.ExpectationsWereMet()
		assert.NoError(t, err)
	})
}

// BenchmarkSSLAPIHandler_GenerateCertificate benchmarks the certificate generation
func BenchmarkSSLAPIHandler_GenerateCertificate(b *testing.B) {
	db, mock, _ := sqlmock.New()
	defer db.Close()

	handler := &SSLAPIHandler{db: db}

	config := map[string]interface{}{
		"email":        "admin@example.com",
		"dns_provider": "cloudflare",
		"api_token":    "test-token",
		"dryRun":       true,
	}

	body, _ := json.Marshal(config)

	for i := 0; i < b.N; i++ {
		mock.ExpectExec("INSERT INTO ssl_deployments").
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectExec("UPDATE ssl_deployments").
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectExec("INSERT INTO ssl_events").
			WillReturnResult(sqlmock.NewResult(1, 1))

		req := httptest.NewRequest(http.MethodPost, "/api/v1/ssl/certificate/example.com/generate", bytes.NewReader(body))
		req = mux.SetURLVars(req, map[string]string{"domain": "example.com"})
		w := httptest.NewRecorder()

		handler.GenerateCertificate(w, req)
	}
}

// TestSSLAPIHandler_UpdateConfiguration tests the UpdateConfiguration endpoint
func TestSSLAPIHandler_UpdateConfiguration(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	handler := &SSLAPIHandler{db: db}

	t.Run("Success - Update Configuration", func(t *testing.T) {
		config := map[string]interface{}{
			"email":       "updated@example.com",
			"autoRenewal": false,
		}

		body, _ := json.Marshal(config)

		mock.ExpectExec("UPDATE ssl_configurations").
			WillReturnResult(sqlmock.NewResult(1, 1))

		req := httptest.NewRequest(http.MethodPut, "/api/v1/ssl/config/example.com", bytes.NewReader(body))
		req = mux.SetURLVars(req, map[string]string{"domain": "example.com"})
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		handler.UpdateConfiguration(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		
		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, true, response["success"])
	})
}

// TestSSLAPIHandler_TestConfiguration tests the TestConfiguration endpoint  
func TestSSLAPIHandler_TestConfiguration(t *testing.T) {
	db, _, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	handler := &SSLAPIHandler{db: db}

	t.Run("Test Configuration", func(t *testing.T) {
		config := map[string]interface{}{
			"domain":      "test.example.com",
			"dnsProvider": "cloudflare",
			"apiToken":    "test-token",
		}

		body, _ := json.Marshal(config)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/ssl/config/test", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		handler.TestConfiguration(w, req)

		// Will fail in test environment but we can verify response structure
		assert.Equal(t, http.StatusOK, w.Code)
		
		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Contains(t, response, "dns_validation")
	})
}

// TestSSLAPIHandler_ExportCertificate tests the ExportCertificate endpoint
func TestSSLAPIHandler_ExportCertificate(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	handler := &SSLAPIHandler{db: db}

	t.Run("Export Certificate", func(t *testing.T) {
		mock.ExpectQuery("SELECT certificate_pem, private_key_pem, chain_pem").
			WillReturnRows(sqlmock.NewRows([]string{
				"certificate_pem", "private_key_pem", "chain_pem",
			}).AddRow(
				"-----BEGIN CERTIFICATE-----", "-----BEGIN PRIVATE KEY-----", "-----BEGIN CERTIFICATE-----",
			))

		req := httptest.NewRequest(http.MethodGet, "/api/v1/ssl/certificate/example.com/export?format=pem", nil)
		req = mux.SetURLVars(req, map[string]string{"domain": "example.com"})
		w := httptest.NewRecorder()

		handler.ExportCertificate(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "application/x-pem-file", w.Header().Get("Content-Type"))
		assert.Contains(t, w.Header().Get("Content-Disposition"), "example.com.pem")
	})
}

// TestStreamingResponse tests real-time streaming functionality
func TestStreamingResponse(t *testing.T) {
	// Test that streaming works correctly with chunked transfer encoding
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Transfer-Encoding", "chunked")
		
		// Simulate streaming progress
		messages := []string{
			`{"type":"progress","message":"Starting..."}`,
			`{"type":"progress","message":"Processing..."}`,
			`{"type":"success","message":"Complete"}`,
		}
		
		for _, msg := range messages {
			w.Write([]byte(msg + "\n"))
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
			time.Sleep(10 * time.Millisecond)
		}
	})

	server := httptest.NewServer(handler)
	defer server.Close()

	resp, err := http.Get(server.URL)
	require.NoError(t, err)
	defer resp.Body.Close()

	// Read streaming response
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	lines := strings.Split(strings.TrimSpace(string(body)), "\n")
	assert.Len(t, lines, 3)
	assert.Contains(t, lines[0], "Starting...")
	assert.Contains(t, lines[1], "Processing...")
	assert.Contains(t, lines[2], "Complete")
}
package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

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

	handler := &SSLAPIHandler{getDB: func() *sql.DB { return db }}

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
		assert.Equal(t, true, response["success"])

		// Config is nested under "config" field
		config := response["config"].(map[string]interface{})
		assert.Equal(t, "example.com", config["domain"])
		assert.Equal(t, "admin@example.com", config["email"])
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
		assert.Equal(t, true, response["success"])

		// Config is nested under "config" field with default values
		config := response["config"].(map[string]interface{})
		assert.Equal(t, "", config["domain"])
		assert.Equal(t, float64(2048), config["keySize"])
	})
}

// TestSSLAPIHandler_SaveConfiguration tests the SaveConfiguration endpoint
func TestSSLAPIHandler_SaveConfiguration(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	handler := &SSLAPIHandler{getDB: func() *sql.DB { return db }}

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

// TestSSLAPIHandler_UpdateConfiguration tests the UpdateConfiguration endpoint
func TestSSLAPIHandler_UpdateConfiguration(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	handler := &SSLAPIHandler{getDB: func() *sql.DB { return db }}

	t.Run("Success - Update Configuration", func(t *testing.T) {
		config := map[string]interface{}{
			"domain":      "example.com",
			"email":       "updated@example.com",
			"dnsProvider": "cloudflare",
			"apiToken":    "test-token",
			"autoRenewal": false,
		}

		body, _ := json.Marshal(config)

		// UpdateConfiguration calls SaveConfiguration which uses INSERT...ON CONFLICT
		mock.ExpectQuery("INSERT INTO ssl_configurations").
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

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

	handler := &SSLAPIHandler{getDB: func() *sql.DB { return db }}

	t.Run("Test Configuration", func(t *testing.T) {
		config := map[string]interface{}{
			"domain":         "test.example.com",
			"dnsProvider":    "cloudflare",
			"dnsCredentials": map[string]string{"apiToken": "test-token", "accountId": "test-account"},
		}

		body, _ := json.Marshal(config)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/ssl/config/test", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		handler.TestConfiguration(w, req)

		// Will fail in test environment due to network call, but structure should be correct
		assert.Equal(t, http.StatusOK, w.Code)

		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		// The response will contain success and message fields
		assert.Contains(t, response, "success")
		assert.Contains(t, response, "message")
	})
}

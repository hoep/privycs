package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestSSLAPIHandler_GetHealthDashboard tests the GetHealthDashboard endpoint
func TestSSLAPIHandler_GetHealthDashboard(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	handler := &SSLAPIHandler{getDB: func() *sql.DB { return db }}

	t.Run("Success - Returns Health Dashboard", func(t *testing.T) {
		// Mock the ssl_dashboard query that actually executes
		mock.ExpectQuery("SELECT domain, auto_renewal, renewal_threshold").
			WillReturnRows(sqlmock.NewRows([]string{
				"domain", "auto_renewal", "renewal_threshold", "certificate_id",
				"is_valid", "days_until_expiry", "expires_at", "issuer",
				"certificate_status", "deployed_services", "renewals_last_30_days",
				"last_config_update", "last_validated",
			}).AddRow(
				"example.com", true, 30, 1,
				true, 60, time.Now().Add(60*24*time.Hour), "Let's Encrypt",
				"active", 2, 1,
				time.Now(), time.Now(),
			))

		req := httptest.NewRequest(http.MethodGet, "/api/v1/ssl/health/dashboard", nil)
		w := httptest.NewRecorder()

		handler.GetHealthDashboard(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response []map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Len(t, response, 1)
		assert.Equal(t, "example.com", response[0]["domain"])
		assert.Equal(t, true, response[0]["autoRenewal"])
	})

	t.Run("Database Error", func(t *testing.T) {
		mock.ExpectQuery("SELECT domain, auto_renewal, renewal_threshold").
			WillReturnError(fmt.Errorf("database error"))

		req := httptest.NewRequest(http.MethodGet, "/api/v1/ssl/health/dashboard", nil)
		w := httptest.NewRecorder()

		handler.GetHealthDashboard(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

// TestSSLAPIHandler_RunHealthCheck tests the RunHealthCheck endpoint
func TestSSLAPIHandler_RunHealthCheck(t *testing.T) {
	db, _, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	handler := &SSLAPIHandler{getDB: func() *sql.DB { return db }}

	t.Run("Run Health Check", func(t *testing.T) {
		// No database mocks needed - RunHealthCheck executes shell scripts
		req := httptest.NewRequest(http.MethodPost, "/api/v1/ssl/health/example.com/check", nil)
		req = mux.SetURLVars(req, map[string]string{"domain": "example.com"})
		w := httptest.NewRecorder()

		handler.RunHealthCheck(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		// Check for the actual response structure
		assert.Contains(t, response, "success")
		assert.Contains(t, response, "status")
		assert.Contains(t, response, "output")
	})
}

// TestSSLAPIHandler_ReloadServices tests the ReloadServices endpoint
func TestSSLAPIHandler_ReloadServices(t *testing.T) {
	db, _, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	handler := &SSLAPIHandler{getDB: func() *sql.DB { return db }}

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

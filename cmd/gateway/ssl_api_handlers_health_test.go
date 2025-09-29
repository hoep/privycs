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

// TestSSLAPIHandler_RunHealthCheck tests the RunHealthCheck endpoint
func TestSSLAPIHandler_RunHealthCheck(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	handler := &SSLAPIHandler{getDB: func() *sql.DB { return db }}

	t.Run("Run Health Check", func(t *testing.T) {
		// Mock certificate check
		mock.ExpectQuery("SELECT expires_at FROM ssl_certificates").
			WillReturnRows(sqlmock.NewRows([]string{"expires_at"}).
				AddRow(time.Now().Add(30 * 24 * time.Hour)))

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

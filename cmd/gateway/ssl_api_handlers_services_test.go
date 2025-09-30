package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestSSLAPIHandler_GetServiceStatus tests the GetServiceStatus endpoint
func TestSSLAPIHandler_GetServiceStatus(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	handler := &SSLAPIHandler{getDB: func() *sql.DB { return db }}

	t.Run("Success - Returns Service Status", func(t *testing.T) {
		mock.ExpectQuery("SELECT service_name, service_type, deployment_status").
			WillReturnRows(sqlmock.NewRows([]string{
				"service_name", "service_type", "deployment_status", "health_status",
				"last_deployed", "last_reloaded", "health_checked_at",
			}).AddRow(
				"nginx", "web_server", "deployed", "healthy",
				time.Now(), time.Now(), time.Now(),
			).AddRow(
				"apache", "web_server", "pending", "unknown",
				nil, nil, nil,
			))

		req := httptest.NewRequest(http.MethodGet, "/api/v1/ssl/services/example.com/status", nil)
		req = mux.SetURLVars(req, map[string]string{"domain": "example.com"})
		w := httptest.NewRecorder()

		handler.GetServiceStatus(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response []map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Len(t, response, 2)
		assert.Equal(t, "nginx", response[0]["name"])
		assert.Equal(t, "deployed", response[0]["deploymentStatus"])
		assert.Equal(t, "apache", response[1]["name"])
		assert.Equal(t, "pending", response[1]["deploymentStatus"])
	})

	t.Run("Database Error", func(t *testing.T) {
		mock.ExpectQuery("SELECT service_name, service_type, deployment_status").
			WillReturnError(sql.ErrConnDone)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/ssl/services/example.com/status", nil)
		req = mux.SetURLVars(req, map[string]string{"domain": "example.com"})
		w := httptest.NewRecorder()

		handler.GetServiceStatus(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

// TestSSLAPIHandler_ReloadServicesExtended tests the ReloadServices endpoint with extended scenarios
func TestSSLAPIHandler_ReloadServicesExtended(t *testing.T) {
	db, _, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	// Create a mock gateway for testing
	mockGateway := &Gateway{
		config: &GatewayConfig{
			CertFile: "/tmp/test.crt",
			KeyFile:  "/tmp/test.key",
		},
	}

	handler := &SSLAPIHandler{
		getDB:   func() *sql.DB { return db },
		gateway: mockGateway,
	}

	t.Run("Success - Reload Services", func(t *testing.T) {
		request := map[string]interface{}{
			"services":     []string{"nginx", "apache"},
			"forceRestart": false,
		}
		body, _ := json.Marshal(request)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/ssl/services/reload", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		handler.ReloadServices(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Contains(t, response, "results")

		results := response["results"].([]interface{})
		assert.Len(t, results, 2)
	})

	t.Run("Invalid JSON", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/ssl/services/reload", bytes.NewReader([]byte("invalid json")))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		handler.ReloadServices(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

// TestSSLAPIHandler_GetAvailableServices tests the GetAvailableServices endpoint
func TestSSLAPIHandler_GetAvailableServices(t *testing.T) {
	db, _, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	handler := &SSLAPIHandler{getDB: func() *sql.DB { return db }}

	t.Run("Success - Returns Available Services", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/ssl/services/available", nil)
		w := httptest.NewRecorder()

		handler.GetAvailableServices(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Contains(t, response, "services")

		services := response["services"].([]interface{})
		assert.Greater(t, len(services), 0)

		// Check that gateway service is included
		found := false
		for _, service := range services {
			serviceMap := service.(map[string]interface{})
			if serviceMap["name"] == "gateway" {
				found = true
				break
			}
		}
		assert.True(t, found, "Gateway service should be in the list")
	})
}

// BenchmarkSSLAPIHandler_GetServiceStatus benchmarks service status retrieval
func BenchmarkSSLAPIHandler_GetServiceStatus(b *testing.B) {
	db, mock, _ := sqlmock.New()
	defer db.Close()

	handler := &SSLAPIHandler{getDB: func() *sql.DB { return db }}

	for i := 0; i < b.N; i++ {
		mock.ExpectQuery("SELECT service_name, service_type, deployment_status").
			WillReturnRows(sqlmock.NewRows([]string{
				"service_name", "service_type", "deployment_status", "health_status",
				"last_deployed", "last_reloaded", "health_checked_at",
			}).AddRow(
				"nginx", "web_server", "deployed", "healthy",
				time.Now(), time.Now(), time.Now(),
			))

		req := httptest.NewRequest(http.MethodGet, "/api/v1/ssl/services/example.com/status", nil)
		req = mux.SetURLVars(req, map[string]string{"domain": "example.com"})
		w := httptest.NewRecorder()

		handler.GetServiceStatus(w, req)
	}
}

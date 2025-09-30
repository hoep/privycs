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

// TestSSLAPIHandler_GetDeploymentLogs tests the GetDeploymentLogs endpoint
func TestSSLAPIHandler_GetDeploymentLogs(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	handler := &SSLAPIHandler{getDB: func() *sql.DB { return db }}

	t.Run("Success - Returns Deployment Logs", func(t *testing.T) {
		mock.ExpectQuery("SELECT id, operation_type, operation_status").
			WillReturnRows(sqlmock.NewRows([]string{
				"id", "operation_type", "operation_status", "log_level", "message",
				"progress_percentage", "started_at", "completed_at", "created_at",
			}).AddRow(
				1, "generation", "completed", "info", "Certificate generated successfully",
				100, time.Now(), time.Now(), time.Now(),
			))

		req := httptest.NewRequest(http.MethodGet, "/api/v1/ssl/logs/example.com", nil)
		req = mux.SetURLVars(req, map[string]string{"domain": "example.com"})
		w := httptest.NewRecorder()

		handler.GetDeploymentLogs(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response []map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Len(t, response, 1)
		assert.Equal(t, float64(1), response[0]["id"])
		assert.Equal(t, "generation", response[0]["operation"])
		assert.Equal(t, "completed", response[0]["status"])
	})

	t.Run("Success - With Level Filter", func(t *testing.T) {
		mock.ExpectQuery("SELECT id, operation_type, operation_status").
			WillReturnRows(sqlmock.NewRows([]string{
				"id", "operation_type", "operation_status", "log_level", "message",
				"progress_percentage", "started_at", "completed_at", "created_at",
			}).AddRow(
				2, "renewal", "failed", "error", "Certificate renewal failed",
				50, time.Now(), nil, time.Now(),
			))

		req := httptest.NewRequest(http.MethodGet, "/api/v1/ssl/logs/example.com?level=error", nil)
		req = mux.SetURLVars(req, map[string]string{"domain": "example.com"})
		w := httptest.NewRecorder()

		handler.GetDeploymentLogs(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response []map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Len(t, response, 1)
		assert.Equal(t, "error", response[0]["level"])
	})

	t.Run("Database Error", func(t *testing.T) {
		mock.ExpectQuery("SELECT id, operation_type, operation_status").
			WillReturnError(sql.ErrConnDone)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/ssl/logs/example.com", nil)
		req = mux.SetURLVars(req, map[string]string{"domain": "example.com"})
		w := httptest.NewRecorder()

		handler.GetDeploymentLogs(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

// TestSSLAPIHandler_ClearDeploymentLogs tests the ClearDeploymentLogs endpoint
func TestSSLAPIHandler_ClearDeploymentLogs(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	handler := &SSLAPIHandler{getDB: func() *sql.DB { return db }}

	t.Run("Success - Clear All Logs", func(t *testing.T) {
		mock.ExpectExec("DELETE FROM ssl_deployment_logs").
			WillReturnResult(sqlmock.NewResult(0, 5))

		req := httptest.NewRequest(http.MethodDelete, "/api/v1/ssl/logs/example.com", nil)
		req = mux.SetURLVars(req, map[string]string{"domain": "example.com"})
		w := httptest.NewRecorder()

		handler.ClearDeploymentLogs(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, true, response["success"])
		assert.Equal(t, float64(5), response["rowsDeleted"])
	})

	t.Run("Success - Clear Logs with Date Filter", func(t *testing.T) {
		request := map[string]interface{}{
			"olderThan": "2023-01-01T00:00:00Z",
		}
		body, _ := json.Marshal(request)

		mock.ExpectExec("DELETE FROM ssl_deployment_logs").
			WillReturnResult(sqlmock.NewResult(0, 3))

		req := httptest.NewRequest(http.MethodDelete, "/api/v1/ssl/logs/example.com", bytes.NewReader(body))
		req = mux.SetURLVars(req, map[string]string{"domain": "example.com"})
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		handler.ClearDeploymentLogs(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, true, response["success"])
		assert.Equal(t, float64(3), response["rowsDeleted"])
	})

	t.Run("Database Error", func(t *testing.T) {
		mock.ExpectExec("DELETE FROM ssl_deployment_logs").
			WillReturnError(sql.ErrConnDone)

		req := httptest.NewRequest(http.MethodDelete, "/api/v1/ssl/logs/example.com", nil)
		req = mux.SetURLVars(req, map[string]string{"domain": "example.com"})
		w := httptest.NewRecorder()

		handler.ClearDeploymentLogs(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

// TestSSLAPIHandler_StreamDeploymentLogsHeaders tests the StreamDeploymentLogs headers
func TestSSLAPIHandler_StreamDeploymentLogsHeaders(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	handler := &SSLAPIHandler{getDB: func() *sql.DB { return db }}

	t.Run("Success - Stream Headers", func(t *testing.T) {
		// Mock the streaming query (it will be called at least once)
		mock.ExpectQuery("SELECT id, operation_type, operation_status").
			WillReturnRows(sqlmock.NewRows([]string{
				"id", "operation_type", "operation_status", "log_level", "message",
				"progress_percentage", "created_at",
			}).AddRow(
				1, "generation", "in_progress", "info", "Starting certificate generation",
				25, time.Now(),
			))

		req := httptest.NewRequest(http.MethodGet, "/api/v1/ssl/logs/example.com/stream", nil)
		req = mux.SetURLVars(req, map[string]string{"domain": "example.com"})
		w := httptest.NewRecorder()

		// Start streaming in goroutine
		done := make(chan bool)
		go func() {
			handler.StreamDeploymentLogs(w, req)
			done <- true
		}()

		// Let it run briefly to test headers and initial response
		time.Sleep(100 * time.Millisecond)

		// Cancel the request context to stop streaming
		// Since we can't easily cancel the context in this test setup,
		// we'll just verify the headers were set correctly
		assert.Equal(t, "text/event-stream", w.Header().Get("Content-Type"))
		assert.Equal(t, "no-cache", w.Header().Get("Cache-Control"))
		assert.Equal(t, "keep-alive", w.Header().Get("Connection"))
	})
}

// BenchmarkSSLAPIHandler_GetDeploymentLogs benchmarks log retrieval
func BenchmarkSSLAPIHandler_GetDeploymentLogs(b *testing.B) {
	db, mock, _ := sqlmock.New()
	defer db.Close()

	handler := &SSLAPIHandler{getDB: func() *sql.DB { return db }}

	for i := 0; i < b.N; i++ {
		mock.ExpectQuery("SELECT id, operation_type, operation_status").
			WillReturnRows(sqlmock.NewRows([]string{
				"id", "operation_type", "operation_status", "log_level", "message",
				"progress_percentage", "started_at", "completed_at", "created_at",
			}).AddRow(
				1, "generation", "completed", "info", "Certificate generated",
				100, time.Now(), time.Now(), time.Now(),
			))

		req := httptest.NewRequest(http.MethodGet, "/api/v1/ssl/logs/example.com", nil)
		req = mux.SetURLVars(req, map[string]string{"domain": "example.com"})
		w := httptest.NewRecorder()

		handler.GetDeploymentLogs(w, req)
	}
}

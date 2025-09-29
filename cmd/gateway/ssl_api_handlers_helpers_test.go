package main

import (
	"database/sql"
	"encoding/json"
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

// TestSSLAPIHandler_StreamDeploymentLogs tests the StreamDeploymentLogs endpoint
func TestSSLAPIHandler_StreamDeploymentLogs(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	handler := &SSLAPIHandler{getDB: func() *sql.DB { return db }}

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

	handler := &SSLAPIHandler{getDB: func() *sql.DB { return db }}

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

// TestSSLAPIHandler_Helpers tests helper methods
func TestSSLAPIHandler_Helpers(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	handler := &SSLAPIHandler{getDB: func() *sql.DB { return db }}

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

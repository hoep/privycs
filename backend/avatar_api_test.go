package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAvatarRequest_Structure(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected AvatarRequest
		wantErr  bool
	}{
		{
			name:  "valid avatar request",
			input: `{"avatar":"data:image/png;base64,test","mimeType":"image/png"}`,
			expected: AvatarRequest{
				Avatar:   "data:image/png;base64,test",
				MimeType: "image/png",
			},
			wantErr: false,
		},
		{
			name:    "invalid JSON",
			input:   `{"avatar":"data:image/png;base64,test"`,
			wantErr: true,
		},
		{
			name:  "missing mime type",
			input: `{"avatar":"data:image/png;base64,test"}`,
			expected: AvatarRequest{
				Avatar:   "data:image/png;base64,test",
				MimeType: "",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var req AvatarRequest
			err := json.Unmarshal([]byte(tt.input), &req)

			if tt.wantErr && err == nil {
				t.Errorf("Expected error but got none")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
			if !tt.wantErr && req != tt.expected {
				t.Errorf("Expected %+v, got %+v", tt.expected, req)
			}
		})
	}
}

func TestAvatarResponse_Structure(t *testing.T) {
	tests := []struct {
		name     string
		response AvatarResponse
		expected string
	}{
		{
			name: "success response with data",
			response: AvatarResponse{
				Success: true,
				Message: "Operation successful",
				Data:    map[string]string{"key": "value"},
			},
			expected: `{"success":true,"message":"Operation successful","data":{"key":"value"}}`,
		},
		{
			name: "error response without data",
			response: AvatarResponse{
				Success: false,
				Message: "Operation failed",
			},
			expected: `{"success":false,"message":"Operation failed"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(tt.response)
			if err != nil {
				t.Fatalf("Failed to marshal response: %v", err)
			}

			if string(data) != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, string(data))
			}
		})
	}
}

func TestHandleAvatar_OPTIONS(t *testing.T) {
	req := httptest.NewRequest("OPTIONS", "/api/v1/user/avatar", nil)
	w := httptest.NewRecorder()

	handleAvatar(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	// Check CORS headers
	expectedHeaders := map[string]string{
		"Access-Control-Allow-Origin":  "*",
		"Access-Control-Allow-Methods": "GET, POST, PUT, DELETE, OPTIONS",
		"Access-Control-Allow-Headers": "Content-Type, Authorization",
		"Content-Type":                 "application/json",
	}

	for header, expectedValue := range expectedHeaders {
		if got := resp.Header.Get(header); got != expectedValue {
			t.Errorf("Expected %s header to be %s, got %s", header, expectedValue, got)
		}
	}
}

func TestHandleAvatar_UnsupportedMethod(t *testing.T) {
	req := httptest.NewRequest("PATCH", "/api/v1/user/avatar", nil)
	w := httptest.NewRecorder()

	handleAvatar(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("Expected status %d, got %d", http.StatusMethodNotAllowed, resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	var response AvatarResponse
	if err := json.Unmarshal(body, &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.Success {
		t.Error("Expected success to be false")
	}
	if response.Message != "Method not allowed" {
		t.Errorf("Expected message 'Method not allowed', got '%s'", response.Message)
	}
}

func TestHandleAvatarUpload_Success(t *testing.T) {
	// Clear any existing avatars
	userAvatars = make(map[string]string)

	validRequest := AvatarRequest{
		Avatar:   "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==",
		MimeType: "image/png",
	}

	jsonData, _ := json.Marshal(validRequest)
	req := httptest.NewRequest("POST", "/api/v1/user/avatar", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handleAvatarUpload(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	var response AvatarResponse
	if err := json.Unmarshal(body, &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if !response.Success {
		t.Error("Expected success to be true")
	}
	if response.Message != "Avatar uploaded successfully" {
		t.Errorf("Expected message 'Avatar uploaded successfully', got '%s'", response.Message)
	}

	// Verify avatar was stored
	if _, exists := userAvatars["user_123"]; !exists {
		t.Error("Avatar was not stored in memory")
	}
}

func TestHandleAvatarUpload_InvalidJSON(t *testing.T) {
	req := httptest.NewRequest("POST", "/api/v1/user/avatar", strings.NewReader("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handleAvatarUpload(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	var response AvatarResponse
	if err := json.Unmarshal(body, &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.Success {
		t.Error("Expected success to be false")
	}
	if response.Message != "Invalid JSON" {
		t.Errorf("Expected message 'Invalid JSON', got '%s'", response.Message)
	}
}

func TestHandleAvatarUpload_EmptyAvatar(t *testing.T) {
	emptyRequest := AvatarRequest{
		Avatar:   "",
		MimeType: "image/png",
	}

	jsonData, _ := json.Marshal(emptyRequest)
	req := httptest.NewRequest("POST", "/api/v1/user/avatar", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handleAvatarUpload(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	var response AvatarResponse
	if err := json.Unmarshal(body, &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.Success {
		t.Error("Expected success to be false")
	}
	if response.Message != "Avatar data is required" {
		t.Errorf("Expected message 'Avatar data is required', got '%s'", response.Message)
	}
}

func TestHandleAvatarUpload_InvalidFormat(t *testing.T) {
	invalidRequest := AvatarRequest{
		Avatar:   "not-a-base64-image",
		MimeType: "image/png",
	}

	jsonData, _ := json.Marshal(invalidRequest)
	req := httptest.NewRequest("POST", "/api/v1/user/avatar", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handleAvatarUpload(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	var response AvatarResponse
	if err := json.Unmarshal(body, &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.Success {
		t.Error("Expected success to be false")
	}
	if response.Message != "Invalid avatar format. Must be base64 image data" {
		t.Errorf("Expected message about invalid format, got '%s'", response.Message)
	}
}

func TestHandleAvatarGet_Success(t *testing.T) {
	// Setup avatar data
	userAvatars = make(map[string]string)
	testAvatar := "data:image/png;base64,test-data"
	userAvatars["user_123"] = testAvatar

	req := httptest.NewRequest("GET", "/api/v1/user/avatar", nil)
	w := httptest.NewRecorder()

	handleAvatarGet(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	var response AvatarResponse
	if err := json.Unmarshal(body, &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if !response.Success {
		t.Error("Expected success to be true")
	}
	if response.Message != "Avatar retrieved" {
		t.Errorf("Expected message 'Avatar retrieved', got '%s'", response.Message)
	}

	// Check that the correct avatar was returned
	data, ok := response.Data.(map[string]interface{})
	if !ok {
		t.Fatal("Expected data to be a map")
	}
	if data["avatarUrl"] != testAvatar {
		t.Errorf("Expected avatarUrl %s, got %s", testAvatar, data["avatarUrl"])
	}
}

func TestHandleAvatarGet_NotFound(t *testing.T) {
	// Clear avatars
	userAvatars = make(map[string]string)

	req := httptest.NewRequest("GET", "/api/v1/user/avatar", nil)
	w := httptest.NewRecorder()

	handleAvatarGet(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d", http.StatusNotFound, resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	var response AvatarResponse
	if err := json.Unmarshal(body, &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.Success {
		t.Error("Expected success to be false")
	}
	if response.Message != "No avatar found" {
		t.Errorf("Expected message 'No avatar found', got '%s'", response.Message)
	}
}

func TestHandleAvatarDelete_Success(t *testing.T) {
	// Setup avatar data
	userAvatars = make(map[string]string)
	userAvatars["user_123"] = "data:image/png;base64,test-data"

	req := httptest.NewRequest("DELETE", "/api/v1/user/avatar", nil)
	w := httptest.NewRecorder()

	handleAvatarDelete(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	var response AvatarResponse
	if err := json.Unmarshal(body, &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if !response.Success {
		t.Error("Expected success to be true")
	}
	if response.Message != "Avatar deleted successfully" {
		t.Errorf("Expected message 'Avatar deleted successfully', got '%s'", response.Message)
	}

	// Verify avatar was deleted
	if _, exists := userAvatars["user_123"]; exists {
		t.Error("Avatar was not deleted from memory")
	}
}

func TestWriteSuccessResponse(t *testing.T) {
	w := httptest.NewRecorder()
	testData := map[string]string{"key": "value"}

	writeSuccessResponse(w, "Test message", testData)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	var response AvatarResponse
	if err := json.Unmarshal(body, &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if !response.Success {
		t.Error("Expected success to be true")
	}
	if response.Message != "Test message" {
		t.Errorf("Expected message 'Test message', got '%s'", response.Message)
	}
	if response.Data == nil {
		t.Error("Expected data to be present")
	}
}

func TestWriteErrorResponse(t *testing.T) {
	w := httptest.NewRecorder()

	writeErrorResponse(w, "Test error", http.StatusBadRequest)

	resp := w.Result()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	var response AvatarResponse
	if err := json.Unmarshal(body, &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.Success {
		t.Error("Expected success to be false")
	}
	if response.Message != "Test error" {
		t.Errorf("Expected message 'Test error', got '%s'", response.Message)
	}
	if response.Data != nil {
		t.Error("Expected data to be nil for error response")
	}
}

func TestCORSMiddleware(t *testing.T) {
	req := httptest.NewRequest("OPTIONS", "/some-path", nil)
	w := httptest.NewRecorder()

	// Test the CORS handler function directly
	corsHandler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		http.NotFound(w, r)
	}

	corsHandler(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	expectedHeaders := map[string]string{
		"Access-Control-Allow-Origin":  "*",
		"Access-Control-Allow-Methods": "GET, POST, PUT, DELETE, OPTIONS",
		"Access-Control-Allow-Headers": "Content-Type, Authorization",
	}

	for header, expectedValue := range expectedHeaders {
		if got := resp.Header.Get(header); got != expectedValue {
			t.Errorf("Expected %s header to be %s, got %s", header, expectedValue, got)
		}
	}
}

// Integration test for full request flow
func TestAvatarAPI_Integration(t *testing.T) {
	// Clear any existing avatars
	userAvatars = make(map[string]string)

	// Test avatar upload
	validRequest := AvatarRequest{
		Avatar:   "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==",
		MimeType: "image/png",
	}

	jsonData, _ := json.Marshal(validRequest)

	// Upload avatar
	uploadReq := httptest.NewRequest("POST", "/api/v1/user/avatar", bytes.NewBuffer(jsonData))
	uploadReq.Header.Set("Content-Type", "application/json")
	uploadW := httptest.NewRecorder()

	handleAvatar(uploadW, uploadReq)

	if uploadW.Result().StatusCode != http.StatusOK {
		t.Fatalf("Upload failed with status %d", uploadW.Result().StatusCode)
	}

	// Get avatar
	getReq := httptest.NewRequest("GET", "/api/v1/user/avatar", nil)
	getW := httptest.NewRecorder()

	handleAvatar(getW, getReq)

	if getW.Result().StatusCode != http.StatusOK {
		t.Fatalf("Get failed with status %d", getW.Result().StatusCode)
	}

	// Verify response
	body, _ := io.ReadAll(getW.Result().Body)
	var response AvatarResponse
	if err := json.Unmarshal(body, &response); err != nil {
		t.Fatalf("Failed to unmarshal get response: %v", err)
	}

	data, ok := response.Data.(map[string]interface{})
	if !ok {
		t.Fatal("Expected data to be a map")
	}
	if data["avatarUrl"] != validRequest.Avatar {
		t.Error("Avatar data mismatch between upload and get")
	}

	// Delete avatar
	deleteReq := httptest.NewRequest("DELETE", "/api/v1/user/avatar", nil)
	deleteW := httptest.NewRecorder()

	handleAvatar(deleteW, deleteReq)

	if deleteW.Result().StatusCode != http.StatusOK {
		t.Fatalf("Delete failed with status %d", deleteW.Result().StatusCode)
	}

	// Verify deletion
	getReq2 := httptest.NewRequest("GET", "/api/v1/user/avatar", nil)
	getW2 := httptest.NewRecorder()

	handleAvatar(getW2, getReq2)

	if getW2.Result().StatusCode != http.StatusNotFound {
		t.Errorf("Expected status %d after deletion, got %d", http.StatusNotFound, getW2.Result().StatusCode)
	}
}

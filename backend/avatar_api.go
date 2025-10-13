package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
)

// AvatarRequest represents the avatar upload request
type AvatarRequest struct {
	Avatar   string `json:"avatar"`
	MimeType string `json:"mimeType"`
}

// AvatarResponse represents the API response
type AvatarResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// In-memory storage for avatars (in production, use database)
var userAvatars = make(map[string]string)

// setupAvatarRoutes sets up the avatar API endpoints
func setupAvatarRoutes() {
	http.HandleFunc("/api/v1/user/avatar", handleAvatar)

	// CORS middleware
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		http.NotFound(w, r)
	})
}

func handleAvatar(w http.ResponseWriter, r *http.Request) {
	// Set CORS headers
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	switch r.Method {
	case "POST":
		handleAvatarUpload(w, r)
	case "GET":
		handleAvatarGet(w, r)
	case "DELETE":
		handleAvatarDelete(w, r)
	default:
		writeErrorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func handleAvatarUpload(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeErrorResponse(w, "Failed to read request body", http.StatusBadRequest)
		return
	}

	var req AvatarRequest
	if err := json.Unmarshal(body, &req); err != nil {
		writeErrorResponse(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Validate avatar data
	if req.Avatar == "" {
		writeErrorResponse(w, "Avatar data is required", http.StatusBadRequest)
		return
	}

	// Validate base64 data
	if !strings.HasPrefix(req.Avatar, "data:image/") {
		writeErrorResponse(w, "Invalid avatar format. Must be base64 image data", http.StatusBadRequest)
		return
	}

	// For demo purposes, use a fixed user ID
	// In production, extract from JWT token
	userID := "user_123"

	// Store avatar in memory (in production, save to database)
	userAvatars[userID] = req.Avatar

	log.Printf("Avatar uploaded for user %s, size: %d bytes", userID, len(req.Avatar))

	writeSuccessResponse(w, "Avatar uploaded successfully", map[string]string{
		"avatarUrl": req.Avatar,
	})
}

func handleAvatarGet(w http.ResponseWriter, r *http.Request) {
	// For demo purposes, use a fixed user ID
	userID := "user_123"

	avatar, exists := userAvatars[userID]
	if !exists {
		writeErrorResponse(w, "No avatar found", http.StatusNotFound)
		return
	}

	writeSuccessResponse(w, "Avatar retrieved", map[string]string{
		"avatarUrl": avatar,
	})
}

func handleAvatarDelete(w http.ResponseWriter, r *http.Request) {
	// For demo purposes, use a fixed user ID
	userID := "user_123"

	delete(userAvatars, userID)

	log.Printf("Avatar deleted for user %s", userID)

	writeSuccessResponse(w, "Avatar deleted successfully", nil)
}

func writeSuccessResponse(w http.ResponseWriter, message string, data any) {
	response := AvatarResponse{
		Success: true,
		Message: message,
		Data:    data,
	}

	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("ERROR: Failed to encode JSON response: %v", err)
	}
}

func writeErrorResponse(w http.ResponseWriter, message string, statusCode int) {
	response := AvatarResponse{
		Success: false,
		Message: message,
	}

	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("ERROR: Failed to encode JSON response: %v", err)
	}
}

func main() {
	setupAvatarRoutes()

	fmt.Println("Avatar API server starting on :8081...")
	log.Fatal(http.ListenAndServe(":8081", nil))
}

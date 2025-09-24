package main

import (
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/hoep/privycs/pkg/logger"
	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
)

type UserAvatarAPIHandler struct {
	getDB func() *sql.DB // Function to get database connection from pool
}

type AvatarRequest struct {
	Avatar   string `json:"avatar"`
	MimeType string `json:"mimeType"`
}

type AvatarResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Avatar  string `json:"avatar,omitempty"`
}

func NewUserAvatarAPIHandler(getDB func() *sql.DB) *UserAvatarAPIHandler {
	return &UserAvatarAPIHandler{
		getDB: getDB,
	}
}

// getCorsOrigins loads CORS origins from privycs.json (NO HARDCODING!)
func (h *UserAvatarAPIHandler) getCorsOrigins() []string {
	// Read privycs.json directly
	data, err := os.ReadFile("config/privycs.json")
	if err != nil {
		logger.Error("Failed to read privycs.json for CORS origins: %v", err)
		return []string{}
	}
	
	var config map[string]interface{}
	if err := json.Unmarshal(data, &config); err != nil {
		logger.Error("Failed to parse privycs.json for CORS origins: %v", err)
		return []string{}
	}
	
	// Extract gateway.cors_origins from config
	if gatewayConfig, ok := config["gateway"].(map[string]interface{}); ok {
		if corsOrigins, ok := gatewayConfig["cors_origins"].([]interface{}); ok {
			var origins []string
			for _, origin := range corsOrigins {
				if originStr, ok := origin.(string); ok {
					origins = append(origins, originStr)
				}
			}
			return origins
		}
	}
	
	// Fallback: return empty slice - will allow any origin
	return []string{}
}

func (h *UserAvatarAPIHandler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/api/v1/user/avatar", h.handleAvatar).Methods("GET", "POST", "DELETE", "OPTIONS")
}

func (h *UserAvatarAPIHandler) handleAvatar(w http.ResponseWriter, r *http.Request) {
	// CORS is already handled by nginx - don't add duplicate headers
	// Only set Content-Type for JSON responses
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	switch r.Method {
	case "GET":
		h.getAvatar(w, r)
	case "POST":
		h.uploadAvatar(w, r)
	case "DELETE":
		h.removeAvatar(w, r)
	default:
		h.sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *UserAvatarAPIHandler) getAvatar(w http.ResponseWriter, r *http.Request) {
	userID := h.getUserID(r)
	
	var avatar sql.NullString
	var mimeType sql.NullString
	
	query := `SELECT avatar, mime_type FROM users WHERE id = $1`
	err := h.getDB().QueryRow(query, userID).Scan(&avatar, &mimeType)
	
	if err != nil {
		if err == sql.ErrNoRows {
			h.sendJSON(w, AvatarResponse{
				Success: true,
				Message: "No avatar found",
				Avatar:  "",
			})
			return
		}
		logger.Error("Failed to get avatar: %v", err)
		h.sendError(w, "Failed to get avatar", http.StatusInternalServerError)
		return
	}

	response := AvatarResponse{
		Success: true,
		Message: "Avatar retrieved successfully",
	}
	
	if avatar.Valid {
		response.Avatar = avatar.String
	}

	h.sendJSON(w, response)
}

func (h *UserAvatarAPIHandler) uploadAvatar(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		h.sendError(w, "Failed to read request body", http.StatusBadRequest)
		return
	}

	var req AvatarRequest
	if err := json.Unmarshal(body, &req); err != nil {
		h.sendError(w, "Invalid JSON format", http.StatusBadRequest)
		return
	}

	// Validate avatar data
	if req.Avatar == "" {
		h.sendError(w, "Avatar data is required", http.StatusBadRequest)
		return
	}

	if req.MimeType == "" {
		h.sendError(w, "MIME type is required", http.StatusBadRequest)
		return
	}

	// Validate MIME type
	allowedTypes := []string{"image/jpeg", "image/jpg", "image/png", "image/gif", "image/webp"}
	valid := false
	for _, t := range allowedTypes {
		if req.MimeType == t {
			valid = true
			break
		}
	}
	if !valid {
		h.sendError(w, "Invalid image type. Allowed: JPEG, PNG, GIF, WebP", http.StatusBadRequest)
		return
	}

	userID := h.getUserID(r)
	
	// Create users table if it doesn't exist
	h.ensureUsersTable()
	
	// Insert or update user avatar
	query := `
		INSERT INTO users (id, avatar, mime_type, updated_at) 
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (id) 
		DO UPDATE SET 
			avatar = EXCLUDED.avatar,
			mime_type = EXCLUDED.mime_type,
			updated_at = EXCLUDED.updated_at
	`
	
	_, err = h.getDB().Exec(query, userID, req.Avatar, req.MimeType, time.Now())
	if err != nil {
		logger.Error("Failed to save avatar: %v", err)
		h.sendError(w, "Failed to save avatar", http.StatusInternalServerError)
		return
	}

	logger.Info("Avatar uploaded successfully for user %s", userID)
	
	h.sendJSON(w, AvatarResponse{
		Success: true,
		Message: "Avatar uploaded successfully",
		Avatar:  req.Avatar,
	})
}

func (h *UserAvatarAPIHandler) removeAvatar(w http.ResponseWriter, r *http.Request) {
	userID := h.getUserID(r)
	
	query := `UPDATE users SET avatar = NULL, mime_type = NULL, updated_at = $1 WHERE id = $2`
	_, err := h.getDB().Exec(query, time.Now(), userID)
	if err != nil {
		logger.Error("Failed to remove avatar: %v", err)
		h.sendError(w, "Failed to remove avatar", http.StatusInternalServerError)
		return
	}

	logger.Info("Avatar removed successfully for user %s", userID)
	
	h.sendJSON(w, AvatarResponse{
		Success: true,
		Message: "Avatar removed successfully",
	})
}

func (h *UserAvatarAPIHandler) ensureUsersTable() {
	createTableQuery := `
		CREATE TABLE IF NOT EXISTS users (
			id VARCHAR(255) PRIMARY KEY,
			avatar TEXT,
			mime_type VARCHAR(100),
			first_name VARCHAR(255),
			last_name VARCHAR(255),
			email VARCHAR(255),
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`
	
	_, err := h.getDB().Exec(createTableQuery)
	if err != nil {
		logger.Error("Failed to create users table: %v", err)
	}
}

func (h *UserAvatarAPIHandler) getUserID(r *http.Request) string {
	// For demo purposes, use a default user ID
	// In production, this would come from JWT token or session
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		userID = "demo-user-1"
	}
	return userID
}

func (h *UserAvatarAPIHandler) sendJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func (h *UserAvatarAPIHandler) sendError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	
	response := AvatarResponse{
		Success: false,
		Message: message,
	}
	
	json.NewEncoder(w).Encode(response)
}
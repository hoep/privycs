package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/lib/pq"
)

// UserManagementAPI handles all user management endpoints
type UserManagementAPI struct {
	gateway *Gateway
	db      *sql.DB
}

// NewUserManagementAPI creates a new user management API handler
func NewUserManagementAPI(gateway *Gateway) *UserManagementAPI {
	return &UserManagementAPI{
		gateway: gateway,
		db:      gateway.connectionPool.GetDB(),
	}
}

// UserListResponse represents the response for user list endpoint
type UserListResponse struct {
	Users      []UserDetails `json:"users"`
	TotalCount int           `json:"total_count"`
	Page       int           `json:"page"`
	PageSize   int           `json:"page_size"`
}

// OAuthProviderInfo represents OAuth provider information for a user
type OAuthProviderInfo struct {
	Name         string `json:"name"`
	ProviderType string `json:"provider_type"`
	IconURL      string `json:"icon_url"`
	LinkedAt     string `json:"linked_at"`
}

// UserDetails represents detailed user information
type UserDetails struct {
	ID              string              `json:"id"`
	Email           string              `json:"email"`
	FirstName       string              `json:"first_name"`
	LastName        string              `json:"last_name"`
	FullName        string              `json:"full_name"`
	Role            string              `json:"role"`
	IsActive        bool                `json:"is_active"`
	IsVerified      bool                `json:"is_verified"`
	MFAEnabled      bool                `json:"mfa_enabled"`
	PasskeysEnabled bool                `json:"passkeys_enabled"`
	OAuthEnabled    bool                `json:"oauth_enabled"`
	OAuthProviders  []OAuthProviderInfo `json:"oauth_providers"`
	CreatedAt       time.Time           `json:"created_at"`
	UpdatedAt       time.Time           `json:"updated_at"`
	LastLoginAt     *time.Time          `json:"last_login_at,omitempty"`
	LoginCount      int                 `json:"login_count"`
	Avatar          string              `json:"avatar,omitempty"`
	MimeType        string              `json:"mime_type,omitempty"`
	IsOnline        bool                `json:"is_online"`
	SessionCount    int                 `json:"session_count"`
}

// RoleUpdateRequest represents a request to update user role
type RoleUpdateRequest struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
}

// RegisterUserManagementEndpoints registers all user management API endpoints
func (api *UserManagementAPI) RegisterUserManagementEndpoints(router *mux.Router, authMiddleware *AuthMiddleware) {
	log.Println("Registering User Management API endpoints...")

	// All endpoints require authentication and admin role
	adminOnly := authMiddleware.RequireRole("admin")

	// User statistics - MUST BE BEFORE /api/v1/users/{id} to avoid routing conflict
	router.HandleFunc("/api/v1/users/stats",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					adminOnly(api.GetUserStats))))).Methods("GET", "OPTIONS")

	// User list and search
	router.HandleFunc("/api/v1/users",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					adminOnly(api.GetUsers))))).Methods("GET", "OPTIONS")

	// Single user details
	router.HandleFunc("/api/v1/users/{id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					adminOnly(api.GetUser))))).Methods("GET", "OPTIONS")

	// Update user (general update)
	router.HandleFunc("/api/v1/users/{id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					adminOnly(api.UpdateUser))))).Methods("PUT", "OPTIONS")

	// Update user role
	router.HandleFunc("/api/v1/users/{id}/role",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					adminOnly(api.UpdateUserRole))))).Methods("PUT", "OPTIONS")

	// Toggle user active status
	router.HandleFunc("/api/v1/users/{id}/toggle-active",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					adminOnly(api.ToggleUserActive))))).Methods("POST", "OPTIONS")

	// Create new user
	router.HandleFunc("/api/v1/users",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					adminOnly(api.CreateUser))))).Methods("POST", "OPTIONS")

	// Delete user
	router.HandleFunc("/api/v1/users/{id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					adminOnly(api.DeleteUser))))).Methods("DELETE", "OPTIONS")

	log.Println("User Management API endpoints registered successfully")
}

// GetUsers returns a list of users with pagination and filtering
func (api *UserManagementAPI) GetUsers(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	page := 1
	pageSize := 50
	sortBy := r.URL.Query().Get("sort")
	if sortBy == "" {
		sortBy = "created_at"
	}
	sortOrder := r.URL.Query().Get("order")
	if sortOrder == "" {
		sortOrder = "DESC"
	}
	searchTerm := r.URL.Query().Get("search")
	roleFilter := r.URL.Query().Get("role")
	activeFilter := r.URL.Query().Get("active")

	// Map frontend column names to database column names
	columnMapping := map[string]string{
		"name":          "first_name",
		"email":         "email",
		"role":          "role",
		"last_login_at": "last_login_at",
		"created_at":    "created_at",
	}

	// Check if we need to map the column name
	if mappedColumn, exists := columnMapping[sortBy]; exists {
		sortBy = mappedColumn
	}

	// Validate sort column to prevent SQL injection
	validSortColumns := map[string]bool{
		"email": true, "first_name": true, "last_name": true,
		"role": true, "created_at": true, "last_login_at": true,
		"login_count": true,
	}
	if !validSortColumns[sortBy] {
		sortBy = "created_at"
	}

	// Normalize sort order
	if sortOrder == "asc" {
		sortOrder = "ASC"
	} else if sortOrder == "desc" {
		sortOrder = "DESC"
	} else {
		sortOrder = "DESC"
	}

	// Build query
	query := `
		SELECT 
			u.id, u.email, u.first_name, u.last_name, u.role, 
			u.is_active, u.is_verified, u.mfa_enabled,
			u.created_at, u.updated_at, u.last_login_at, u.login_count,
			u.avatar, u.mime_type,
			(SELECT COUNT(*) FROM user_passkeys WHERE user_id = u.id) > 0 as passkeys_enabled,
			(SELECT COUNT(*) FROM user_oauth_accounts WHERE user_id = u.id AND account_status = 'active') > 0 as oauth_enabled,
			(SELECT COUNT(*) FROM user_sessions WHERE user_id = u.id AND expires_at > NOW()) as session_count,
			(
				CASE WHEN EXISTS (
					SELECT 1 FROM user_sessions WHERE user_id = u.id AND expires_at > NOW()
					UNION
					SELECT 1 FROM auth_audit_log 
					WHERE user_id = u.id AND action = 'login' 
					AND success = true 
					AND created_at > NOW() - INTERVAL '72 hours'
				) THEN true ELSE false END
			) as is_online
		FROM users u
		WHERE 1=1
	`

	var args []interface{}
	argCount := 0

	// Add search filter
	if searchTerm != "" {
		argCount++
		query += fmt.Sprintf(` AND (
			LOWER(u.email) LIKE LOWER($%d) OR 
			LOWER(u.first_name) LIKE LOWER($%d) OR 
			LOWER(u.last_name) LIKE LOWER($%d)
		)`, argCount, argCount, argCount)
		args = append(args, "%"+searchTerm+"%")
	}

	// Add role filter
	if roleFilter != "" {
		argCount++
		query += fmt.Sprintf(` AND u.role = $%d`, argCount)
		args = append(args, roleFilter)
	}

	// Add active filter
	if activeFilter == "true" {
		query += ` AND u.is_active = true`
	} else if activeFilter == "false" {
		query += ` AND u.is_active = false`
	}

	// Add sorting
	if sortOrder != "ASC" && sortOrder != "DESC" {
		sortOrder = "DESC"
	}
	query += fmt.Sprintf(` ORDER BY u.%s %s`, sortBy, sortOrder)

	// Add pagination
	offset := (page - 1) * pageSize
	query += fmt.Sprintf(` LIMIT %d OFFSET %d`, pageSize, offset)

	// Execute query
	rows, err := api.db.Query(query, args...)
	if err != nil {
		log.Printf("ERROR: Failed to query users: %v", err)
		api.sendJSONError(w, "Failed to retrieve users", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var users []UserDetails
	for rows.Next() {
		var user UserDetails
		var firstName, lastName, avatar, mimeType, email sql.NullString

		err := rows.Scan(
			&user.ID, &email, &firstName, &lastName, &user.Role,
			&user.IsActive, &user.IsVerified, &user.MFAEnabled,
			&user.CreatedAt, &user.UpdatedAt, &user.LastLoginAt, &user.LoginCount,
			&avatar, &mimeType,
			&user.PasskeysEnabled, &user.OAuthEnabled, &user.SessionCount, &user.IsOnline,
		)
		if err != nil {
			log.Printf("ERROR: Failed to scan user row: %v", err)
			continue
		}

		user.Email = email.String
		user.FirstName = firstName.String
		user.LastName = lastName.String
		user.FullName = strings.TrimSpace(user.FirstName + " " + user.LastName)
		user.Avatar = avatar.String
		user.MimeType = mimeType.String
		user.IsOnline = user.SessionCount > 0

		users = append(users, user)
	}

	// Load OAuth provider information for each user
	for i := range users {
		oauthProviders, err := api.loadOAuthProvidersForUser(users[i].ID)
		if err != nil {
			log.Printf("ERROR: Failed to load OAuth providers for user %s: %v", users[i].ID, err)
			users[i].OAuthProviders = []OAuthProviderInfo{}
		} else {
			users[i].OAuthProviders = oauthProviders
		}
	}

	// Get total count
	countQuery := `SELECT COUNT(*) FROM users u WHERE 1=1`
	if searchTerm != "" {
		countQuery += ` AND (
			LOWER(u.email) LIKE LOWER($1) OR 
			LOWER(u.first_name) LIKE LOWER($1) OR 
			LOWER(u.last_name) LIKE LOWER($1)
		)`
	}
	if roleFilter != "" {
		if searchTerm != "" {
			countQuery += ` AND u.role = $2`
		} else {
			countQuery += ` AND u.role = $1`
		}
	}

	var totalCount int
	countArgs := []interface{}{}
	if searchTerm != "" {
		countArgs = append(countArgs, "%"+searchTerm+"%")
	}
	if roleFilter != "" {
		countArgs = append(countArgs, roleFilter)
	}

	err = api.db.QueryRow(countQuery, countArgs...).Scan(&totalCount)
	if err != nil {
		log.Printf("ERROR: Failed to get user count: %v", err)
		totalCount = len(users)
	}

	// Send response
	response := UserListResponse{
		Users:      users,
		TotalCount: totalCount,
		Page:       page,
		PageSize:   pageSize,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetUser returns a single user's details
func (api *UserManagementAPI) GetUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["id"]

	query := `
		SELECT 
			u.id, u.email, u.first_name, u.last_name, u.role, 
			u.is_active, u.is_verified, u.mfa_enabled,
			u.created_at, u.updated_at, u.last_login_at, u.login_count,
			u.avatar, u.mime_type,
			(SELECT COUNT(*) FROM user_passkeys WHERE user_id = u.id) > 0 as passkeys_enabled,
			(SELECT COUNT(*) FROM user_sessions WHERE user_id = u.id AND expires_at > NOW()) as session_count
		FROM users u
		WHERE u.id = $1
	`

	var user UserDetails
	var firstName, lastName, avatar, mimeType sql.NullString

	err := api.db.QueryRow(query, userID).Scan(
		&user.ID, &user.Email, &firstName, &lastName, &user.Role,
		&user.IsActive, &user.IsVerified, &user.MFAEnabled,
		&user.CreatedAt, &user.UpdatedAt, &user.LastLoginAt, &user.LoginCount,
		&avatar, &mimeType,
		&user.PasskeysEnabled, &user.SessionCount,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			api.sendJSONError(w, "User not found", http.StatusNotFound)
		} else {
			log.Printf("ERROR: Failed to get user: %v", err)
			api.sendJSONError(w, "Failed to retrieve user", http.StatusInternalServerError)
		}
		return
	}

	user.FirstName = firstName.String
	user.LastName = lastName.String
	user.FullName = strings.TrimSpace(user.FirstName + " " + user.LastName)
	user.Avatar = avatar.String
	user.MimeType = mimeType.String
	user.IsOnline = user.SessionCount > 0

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

// UpdateUser updates user details
func (api *UserManagementAPI) UpdateUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["id"]

	var updateReq struct {
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Email     string `json:"email"`
		Role      string `json:"role"`
		IsActive  *bool  `json:"is_active"`
	}

	if err := json.NewDecoder(r.Body).Decode(&updateReq); err != nil {
		api.sendJSONError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Build update query dynamically
	updates := []string{"updated_at = NOW()"}
	args := []interface{}{}
	argCount := 1

	if updateReq.FirstName != "" {
		updates = append(updates, fmt.Sprintf("first_name = $%d", argCount))
		args = append(args, updateReq.FirstName)
		argCount++
	}

	if updateReq.LastName != "" {
		updates = append(updates, fmt.Sprintf("last_name = $%d", argCount))
		args = append(args, updateReq.LastName)
		argCount++
	}

	if updateReq.Email != "" {
		updates = append(updates, fmt.Sprintf("email = $%d", argCount))
		args = append(args, updateReq.Email)
		argCount++
	}

	if updateReq.Role != "" {
		// Validate role
		validRoles := map[string]bool{"admin": true, "manager": true, "user": true, "viewer": true}
		if !validRoles[updateReq.Role] {
			api.sendJSONError(w, "Invalid role", http.StatusBadRequest)
			return
		}
		updates = append(updates, fmt.Sprintf("role = $%d", argCount))
		args = append(args, updateReq.Role)
		argCount++
	}

	if updateReq.IsActive != nil {
		updates = append(updates, fmt.Sprintf("is_active = $%d", argCount))
		args = append(args, *updateReq.IsActive)
		argCount++
	}

	args = append(args, userID)
	query := fmt.Sprintf(`UPDATE users SET %s WHERE id = $%d`, strings.Join(updates, ", "), argCount)

	_, err := api.db.Exec(query, args...)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" {
			api.sendJSONError(w, "Email already exists", http.StatusConflict)
			return
		}
		log.Printf("ERROR: Failed to update user: %v", err)
		api.sendJSONError(w, "Failed to update user", http.StatusInternalServerError)
		return
	}

	api.sendJSONSuccess(w, "User updated successfully")
}

// UpdateUserRole updates a user's role
func (api *UserManagementAPI) UpdateUserRole(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["id"]

	var req RoleUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.sendJSONError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate role
	validRoles := []string{"admin", "user", "manager", "viewer"}
	isValidRole := false
	for _, role := range validRoles {
		if req.Role == role {
			isValidRole = true
			break
		}
	}

	if !isValidRole {
		api.sendJSONError(w, "Invalid role. Must be one of: admin, user, manager, viewer", http.StatusBadRequest)
		return
	}

	// Get current user from context
	claims, _ := GetUserClaims(r)
	if claims.UserID == userID && req.Role != "admin" {
		api.sendJSONError(w, "Cannot remove admin role from yourself", http.StatusForbidden)
		return
	}

	// Update role
	query := `UPDATE users SET role = $1, updated_at = NOW() WHERE id = $2`
	result, err := api.db.Exec(query, req.Role, userID)
	if err != nil {
		log.Printf("ERROR: Failed to update user role: %v", err)
		api.sendJSONError(w, "Failed to update user role", http.StatusInternalServerError)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		api.sendJSONError(w, "User not found", http.StatusNotFound)
		return
	}

	// Log the role change in audit log
	api.logAuditEvent(claims.UserID, "USER_ROLE_CHANGED", fmt.Sprintf("Changed role for user %s to %s", userID, req.Role))

	api.sendJSONSuccess(w, fmt.Sprintf("User role updated to %s", req.Role))
}

// ToggleUserActive toggles a user's active status
func (api *UserManagementAPI) ToggleUserActive(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["id"]

	// Get current user from context
	claims, _ := GetUserClaims(r)
	if claims.UserID == userID {
		api.sendJSONError(w, "Cannot deactivate your own account", http.StatusForbidden)
		return
	}

	// Toggle active status
	query := `UPDATE users SET is_active = NOT is_active, updated_at = NOW() WHERE id = $1 RETURNING is_active`

	var newStatus bool
	err := api.db.QueryRow(query, userID).Scan(&newStatus)
	if err != nil {
		if err == sql.ErrNoRows {
			api.sendJSONError(w, "User not found", http.StatusNotFound)
		} else {
			log.Printf("ERROR: Failed to toggle user active status: %v", err)
			api.sendJSONError(w, "Failed to update user status", http.StatusInternalServerError)
		}
		return
	}

	// If deactivating, invalidate all user sessions
	if !newStatus {
		api.gateway.jwtManager.InvalidateUserSessions(userID, "Account deactivated")
	}

	statusText := "activated"
	if !newStatus {
		statusText = "deactivated"
	}

	api.logAuditEvent(claims.UserID, "USER_STATUS_CHANGED", fmt.Sprintf("User %s %s", userID, statusText))
	api.sendJSONSuccess(w, fmt.Sprintf("User %s successfully", statusText))
}

// DeleteUser deletes a user account
func (api *UserManagementAPI) DeleteUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["id"]

	// Get current user from context
	claims, _ := GetUserClaims(r)
	if claims.UserID == userID {
		api.sendJSONError(w, "Cannot delete your own account", http.StatusForbidden)
		return
	}

	// Start transaction
	tx, err := api.db.Begin()
	if err != nil {
		log.Printf("ERROR: Failed to start transaction: %v", err)
		api.sendJSONError(w, "Failed to delete user", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	// Invalidate all user sessions first
	api.gateway.jwtManager.InvalidateUserSessions(userID, "Account deleted")

	// Delete user (cascades to related tables)
	query := `DELETE FROM users WHERE id = $1`
	result, err := tx.Exec(query, userID)
	if err != nil {
		log.Printf("ERROR: Failed to delete user: %v", err)
		api.sendJSONError(w, "Failed to delete user", http.StatusInternalServerError)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		api.sendJSONError(w, "User not found", http.StatusNotFound)
		return
	}

	// Commit transaction
	if err = tx.Commit(); err != nil {
		log.Printf("ERROR: Failed to commit transaction: %v", err)
		api.sendJSONError(w, "Failed to delete user", http.StatusInternalServerError)
		return
	}

	api.logAuditEvent(claims.UserID, "USER_DELETED", fmt.Sprintf("Deleted user %s", userID))
	api.sendJSONSuccess(w, "User deleted successfully")
}

// GetUserStats returns user statistics
func (api *UserManagementAPI) GetUserStats(w http.ResponseWriter, r *http.Request) {
	stats := make(map[string]interface{})

	// Total users
	var totalUsers int
	err := api.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&totalUsers)
	if err != nil {
		log.Printf("ERROR: Failed to get total users: %v", err)
	}
	stats["total_users"] = totalUsers

	// Active users
	var activeUsers int
	err = api.db.QueryRow(`SELECT COUNT(*) FROM users WHERE is_active = true`).Scan(&activeUsers)
	if err != nil {
		log.Printf("ERROR: Failed to get active users: %v", err)
	}
	stats["active_users"] = activeUsers

	// Online users (have active sessions OR recent login activity within 24 hours)
	var onlineUsers int
	err = api.db.QueryRow(`
		SELECT COUNT(DISTINCT user_id) FROM (
			SELECT user_id FROM user_sessions WHERE expires_at > NOW()
			UNION
			SELECT user_id FROM auth_audit_log 
			WHERE action = 'login' 
			AND success = true 
			AND created_at > NOW() - INTERVAL '72 hours'
		) as online_user_ids
	`).Scan(&onlineUsers)
	if err != nil {
		log.Printf("ERROR: Failed to get online users: %v", err)
	}
	stats["online_users"] = onlineUsers

	// Users by role
	roleStats := make(map[string]int)
	rows, err := api.db.Query(`SELECT role, COUNT(*) FROM users GROUP BY role`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var role string
			var count int
			if err := rows.Scan(&role, &count); err == nil {
				roleStats[role] = count
			}
		}
	}
	stats["users_by_role"] = roleStats

	// MFA enabled users
	var mfaUsers int
	err = api.db.QueryRow(`SELECT COUNT(*) FROM users WHERE mfa_enabled = true`).Scan(&mfaUsers)
	if err != nil {
		log.Printf("ERROR: Failed to get MFA users: %v", err)
	}
	stats["mfa_enabled_users"] = mfaUsers

	// Users with passkeys
	var passkeyUsers int
	err = api.db.QueryRow(`SELECT COUNT(DISTINCT user_id) FROM user_passkeys`).Scan(&passkeyUsers)
	if err != nil {
		log.Printf("ERROR: Failed to get passkey users: %v", err)
	}
	stats["passkey_users"] = passkeyUsers

	// Recent signups (last 7 days)
	var recentSignups int
	err = api.db.QueryRow(`SELECT COUNT(*) FROM users WHERE created_at > NOW() - INTERVAL '7 days'`).Scan(&recentSignups)
	if err != nil {
		log.Printf("ERROR: Failed to get recent signups: %v", err)
	}
	stats["recent_signups"] = recentSignups

	// Unverified users
	var unverifiedUsers int
	err = api.db.QueryRow(`SELECT COUNT(*) FROM users WHERE is_verified = false`).Scan(&unverifiedUsers)
	if err != nil {
		log.Printf("ERROR: Failed to get unverified users: %v", err)
	}
	stats["unverified_users"] = unverifiedUsers

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

// CreateUser creates a new user
func (api *UserManagementAPI) CreateUser(w http.ResponseWriter, r *http.Request) {

	// Parse request body
	var req struct {
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Email     string `json:"email"`
		Password  string `json:"password"`
		Role      string `json:"role"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("ERROR: Failed to decode request body: %v", err)
		api.sendJSONError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if req.Email == "" || req.Password == "" || req.FirstName == "" || req.LastName == "" {
		api.sendJSONError(w, "Missing required fields: email, password, first_name, last_name", http.StatusBadRequest)
		return
	}

	// Set default role if not provided
	if req.Role == "" {
		req.Role = "user"
	}

	// Validate role
	validRoles := []string{"admin", "manager", "user", "viewer"}
	roleValid := false
	for _, role := range validRoles {
		if req.Role == role {
			roleValid = true
			break
		}
	}
	if !roleValid {
		api.sendJSONError(w, "Invalid role. Must be one of: admin, manager, user, viewer", http.StatusBadRequest)
		return
	}

	// Check if email already exists
	var existingCount int
	err := api.db.QueryRow("SELECT COUNT(*) FROM users WHERE email = $1", req.Email).Scan(&existingCount)
	if err != nil {
		log.Printf("ERROR: Failed to check existing email: %v", err)
		api.sendJSONError(w, "Database error", http.StatusInternalServerError)
		return
	}
	if existingCount > 0 {
		api.sendJSONError(w, "User with this email already exists", http.StatusConflict)
		return
	}

	// Hash password using auth service
	hashedPassword, err := api.gateway.authManager.GetAuthService().HashPassword(req.Password)
	if err != nil {
		log.Printf("ERROR: Failed to hash password: %v", err)
		api.sendJSONError(w, "Failed to process password", http.StatusInternalServerError)
		return
	}

	// Generate user ID
	userID := strings.ToLower(strings.ReplaceAll(req.FirstName+"_"+req.LastName, " ", "_"))

	// Check if ID already exists and add number suffix if needed
	originalID := userID
	counter := 1
	for {
		var count int
		err := api.db.QueryRow("SELECT COUNT(*) FROM users WHERE id = $1", userID).Scan(&count)
		if err != nil {
			log.Printf("ERROR: Failed to check existing user ID: %v", err)
			api.sendJSONError(w, "Database error", http.StatusInternalServerError)
			return
		}
		if count == 0 {
			break
		}
		counter++
		userID = fmt.Sprintf("%s_%d", originalID, counter)
	}

	// Insert new user
	query := `
		INSERT INTO users (
			id, email, password_hash, role, first_name, last_name, 
			is_active, mfa_enabled, totp_enabled, passkey_enabled,
			failed_attempts, password_changed_at, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, true, false, false, false, 0, 
			CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		)
	`

	_, err = api.db.Exec(query, userID, req.Email, hashedPassword, req.Role, req.FirstName, req.LastName)
	if err != nil {
		log.Printf("ERROR: Failed to insert user: %v", err)
		api.sendJSONError(w, "Failed to create user", http.StatusInternalServerError)
		return
	}

	// Create default user settings with 5 minute session timeout for new users
	settingsQuery := `
		INSERT INTO user_settings (user_id, session_timeout) 
		VALUES ($1, $2)
		ON CONFLICT (user_id) DO NOTHING
	`
	_, err = api.db.Exec(settingsQuery, userID, 5)
	if err != nil {
		log.Printf("Warning: Failed to create default settings for new user %s: %v", userID, err)
	}

	// Log the user creation
	api.gateway.authManager.GetAuthService().LogAuthEvent(userID, req.Email, "user_created", r.RemoteAddr, "admin-panel", true, "User created via admin panel")

	// Return success response with user data
	newUser := map[string]interface{}{
		"id":         userID,
		"email":      req.Email,
		"first_name": req.FirstName,
		"last_name":  req.LastName,
		"role":       req.Role,
		"is_active":  true,
		"created_at": time.Now(),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "User created successfully",
		"user":    newUser,
	})

	log.Printf("User created successfully: %s (%s)", req.Email, userID)
}

// Helper methods

func (api *UserManagementAPI) sendJSONError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": false,
		"message": message,
	})
}

func (api *UserManagementAPI) sendJSONSuccess(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": message,
	})
}

func (api *UserManagementAPI) logAuditEvent(userID, eventType, details string) {
	query := `
		INSERT INTO auth_audit_log (user_id, event_type, details, ip_address, user_agent, created_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
	`
	_, err := api.db.Exec(query, userID, eventType, details, "", "System")
	if err != nil {
		log.Printf("WARNING: Failed to log audit event: %v", err)
	}
}

// loadOAuthProvidersForUser loads all OAuth providers linked to a specific user
func (api *UserManagementAPI) loadOAuthProvidersForUser(userID string) ([]OAuthProviderInfo, error) {
	query := `
		SELECT p.name, p.provider_type, p.icon_url, uoa.linked_at
		FROM user_oauth_accounts uoa
		JOIN oauth_providers p ON uoa.provider_id = p.id
		WHERE uoa.user_id = $1 AND uoa.account_status = 'active'
		ORDER BY uoa.linked_at DESC
	`

	rows, err := api.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query OAuth providers: %w", err)
	}
	defer rows.Close()

	var providers []OAuthProviderInfo
	for rows.Next() {
		var provider OAuthProviderInfo
		var iconURL sql.NullString
		var linkedAt time.Time

		err := rows.Scan(&provider.Name, &provider.ProviderType, &iconURL, &linkedAt)
		if err != nil {
			log.Printf("ERROR: Failed to scan OAuth provider row: %v", err)
			continue
		}

		provider.IconURL = iconURL.String
		provider.LinkedAt = linkedAt.Format("2006-01-02")

		providers = append(providers, provider)
	}

	return providers, nil
}

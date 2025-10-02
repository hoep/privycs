package main

import (
	"database/sql"
)

// UserManagementService handles all user management business logic and data operations
type UserManagementService struct {
	db          *sql.DB
	authManager *AuthManager
	jwtManager  *JWTManager
}

package main

import (
	"database/sql"
)

// NewUserManagementService creates a new user management service
func NewUserManagementService(db *sql.DB, authManager *AuthManager, jwtManager *JWTManager) *UserManagementService {
	return &UserManagementService{
		db:          db,
		authManager: authManager,
		jwtManager:  jwtManager,
	}
}

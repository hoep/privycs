package main

import (
	"database/sql"
)

// SecurityRotationAPI handles security credential rotation endpoints
type SecurityRotationAPI struct {
	db                *sql.DB
	gateway           *Gateway
	connectionPool    *ConnectionPoolManager
	jwtManager        *JWTManager
	rateLimiter       *RateLimiter
	securityValidator *SecurityValidator
	auditLogger       *AuditLogger
}

// DatabasePasswordRotationRequest represents the request payload for database password rotation
type DatabasePasswordRotationRequest struct {
	NewPassword string `json:"new_password"`
	Username    string `json:"username"`
}

// JWTSecretRotationRequest represents the request payload for JWT secret rotation
type JWTSecretRotationRequest struct {
	NewSecret string `json:"new_secret"`
	// Generate makes the server create the secret; it never leaves the server.
	Generate bool `json:"generate"`
}

// SecurityRotationResponse represents the response for security rotation operations
type SecurityRotationResponse struct {
	Success   bool   `json:"success"`
	Message   string `json:"message"`
	Operation string `json:"operation"`
	Timestamp string `json:"timestamp"`
}

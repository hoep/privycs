package main

import (
	"database/sql"
	"time"
)

// NewSecurityRotationAPI creates a new security rotation API handler
func NewSecurityRotationAPI(db *sql.DB, gateway *Gateway, connectionPool *ConnectionPoolManager, jwtManager *JWTManager, complianceDB *sql.DB) *SecurityRotationAPI {
	return &SecurityRotationAPI{
		db:                db,
		gateway:           gateway,
		connectionPool:    connectionPool,
		jwtManager:        jwtManager,
		rateLimiter:       NewRateLimiter(100, time.Hour),
		securityValidator: NewSecurityValidator(),
		auditLogger:       NewAuditLogger(func() *sql.DB { return connectionPool.GetDB() }, complianceDB),
	}
}

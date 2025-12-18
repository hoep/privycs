package main

import (
	"database/sql"
)

// =============================================================================
// DNS CONFIGURATION REPOSITORY - MAIN FILE
// =============================================================================
// Repository for CoreDNS configuration management per Agent/Site.
// Gateway stores configuration in PostgreSQL, pushes to Agents via WebSocket.
// Agents use this configuration to generate CoreDNS Corefile.
//
// Split into multiple files for maintainability:
// - dns_repository.go        - Repository struct and constructor
// - dns_repository_config.go - Configuration CRUD operations
// - dns_repository_metrics.go - Metrics operations
// - dns_repository_audit.go  - Audit operations and helpers

// DNSRepository handles all DNS configuration database operations
type DNSRepository struct {
	db *sql.DB
}

// NewDNSRepository creates a new DNS repository
func NewDNSRepository(db *sql.DB) *DNSRepository {
	return &DNSRepository{db: db}
}

// joinSetClauses joins SET clauses with commas for UPDATE query
func joinSetClauses(clauses []string) string {
	result := ""
	for i, clause := range clauses {
		if i > 0 {
			result += ", "
		}
		result += clause
	}
	return result
}

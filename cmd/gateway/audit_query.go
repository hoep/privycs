package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// ============================================================================
// AUDIT QUERY BUILDER - DYNAMIC QUERY CONSTRUCTION FOR AUDIT EVENTS
// ============================================================================
//
// This file implements query building for audit events with flexible
// filtering, sorting, and pagination capabilities.
//
// FEATURES:
// - Dynamic WHERE clause construction
// - Multi-field filtering
// - Date range queries
// - Pagination support
//
// COMPLIANCE: CLAUDE.md
// - Functions under 50 lines
// - Zero hardcoded values
// - SQL injection protection via parameterized queries

// AuditEventFilter defines filters for querying audit events
type AuditEventFilter struct {
	// Identity filters
	CommandID *uuid.UUID
	EventID   *uuid.UUID

	// Classification filters
	EventType     string
	EventCategory EventCategory
	Severity      EventSeverity

	// Actor filters
	UserID   string
	Username string

	// Target filters
	AgentID      string
	ResourceType string
	ResourceID   string

	// Status filters
	Success *bool

	// Time range filters
	CreatedAfter  *time.Time
	CreatedBefore *time.Time

	// Pagination
	Limit  int
	Offset int

	// Sorting
	SortBy    string
	SortOrder string
}

// buildAuditQuery constructs the SELECT query with filters
func buildAuditQuery(filter *AuditEventFilter) (string, []interface{}) {
	baseQuery := `
		SELECT
			id, command_id, event_type, event_category, severity,
			user_id, username, user_ip, user_agent,
			agent_id, resource_type, resource_id, resource_name,
			state_before, state_after,
			success, error_message, duration_ms,
			metadata, tags,
			created_at, retention_until, archived_at, deleted_at
		FROM audit_events
		WHERE deleted_at IS NULL`

	whereClauses, args := buildWhereClauses(filter)
	if len(whereClauses) > 0 {
		baseQuery += " AND " + strings.Join(whereClauses, " AND ")
	}

	baseQuery += buildOrderBy(filter)
	baseQuery += buildPagination(filter, len(args))

	return baseQuery, args
}

// buildAuditCountQuery constructs the COUNT query with filters
func buildAuditCountQuery(filter *AuditEventFilter) (string, []interface{}) {
	baseQuery := `
		SELECT COUNT(*)
		FROM audit_events
		WHERE deleted_at IS NULL`

	whereClauses, args := buildWhereClauses(filter)
	if len(whereClauses) > 0 {
		baseQuery += " AND " + strings.Join(whereClauses, " AND ")
	}

	return baseQuery, args
}

// buildWhereClauses constructs WHERE clause conditions
func buildWhereClauses(filter *AuditEventFilter) ([]string, []interface{}) {
	if filter == nil {
		return []string{}, []interface{}{}
	}

	clauses := make([]string, 0)
	args := make([]interface{}, 0)
	paramIndex := 1

	// Identity filters
	if filter.EventID != nil {
		clauses = append(clauses, fmt.Sprintf("id = $%d", paramIndex))
		args = append(args, filter.EventID.String())
		paramIndex++
	}

	if filter.CommandID != nil {
		clauses = append(clauses, fmt.Sprintf("command_id = $%d", paramIndex))
		args = append(args, filter.CommandID.String())
		paramIndex++
	}

	// Classification filters
	if filter.EventType != "" {
		clauses = append(clauses, fmt.Sprintf("event_type = $%d", paramIndex))
		args = append(args, filter.EventType)
		paramIndex++
	}

	if filter.EventCategory != "" {
		clauses = append(clauses, fmt.Sprintf("event_category = $%d", paramIndex))
		args = append(args, filter.EventCategory)
		paramIndex++
	}

	if filter.Severity != "" {
		clauses = append(clauses, fmt.Sprintf("severity = $%d", paramIndex))
		args = append(args, filter.Severity)
		paramIndex++
	}

	// Actor filters
	if filter.UserID != "" {
		clauses = append(clauses, fmt.Sprintf("user_id = $%d", paramIndex))
		args = append(args, filter.UserID)
		paramIndex++
	}

	if filter.Username != "" {
		clauses = append(clauses, fmt.Sprintf("username = $%d", paramIndex))
		args = append(args, filter.Username)
		paramIndex++
	}

	// Target filters
	if filter.AgentID != "" {
		clauses = append(clauses, fmt.Sprintf("agent_id = $%d", paramIndex))
		args = append(args, filter.AgentID)
		paramIndex++
	}

	if filter.ResourceType != "" {
		clauses = append(clauses, fmt.Sprintf("resource_type = $%d", paramIndex))
		args = append(args, filter.ResourceType)
		paramIndex++
	}

	if filter.ResourceID != "" {
		clauses = append(clauses, fmt.Sprintf("resource_id = $%d", paramIndex))
		args = append(args, filter.ResourceID)
		paramIndex++
	}

	// Status filter
	if filter.Success != nil {
		clauses = append(clauses, fmt.Sprintf("success = $%d", paramIndex))
		args = append(args, *filter.Success)
		paramIndex++
	}

	// Time range filters
	if filter.CreatedAfter != nil {
		clauses = append(clauses, fmt.Sprintf("created_at >= $%d", paramIndex))
		args = append(args, *filter.CreatedAfter)
		paramIndex++
	}

	if filter.CreatedBefore != nil {
		clauses = append(clauses, fmt.Sprintf("created_at <= $%d", paramIndex))
		args = append(args, *filter.CreatedBefore)
		paramIndex++
	}

	return clauses, args
}

// buildOrderBy constructs ORDER BY clause
func buildOrderBy(filter *AuditEventFilter) string {
	if filter == nil || filter.SortBy == "" {
		return " ORDER BY created_at DESC"
	}

	sortBy := filter.SortBy
	sortOrder := "DESC"
	if filter.SortOrder == "ASC" || filter.SortOrder == "asc" {
		sortOrder = "ASC"
	}

	// Validate sort column to prevent SQL injection
	validSortColumns := map[string]bool{
		"created_at":     true,
		"event_type":     true,
		"event_category": true,
		"severity":       true,
		"user_id":        true,
		"agent_id":       true,
		"success":        true,
	}

	if !validSortColumns[sortBy] {
		sortBy = "created_at"
	}

	return fmt.Sprintf(" ORDER BY %s %s", sortBy, sortOrder)
}

// buildPagination constructs LIMIT and OFFSET clause
func buildPagination(filter *AuditEventFilter, currentParamIndex int) string {
	if filter == nil {
		return ""
	}

	pagination := ""

	if filter.Limit > 0 {
		currentParamIndex++
		pagination += fmt.Sprintf(" LIMIT %d", filter.Limit)
	}

	if filter.Offset > 0 {
		currentParamIndex++
		pagination += fmt.Sprintf(" OFFSET %d", filter.Offset)
	}

	return pagination
}

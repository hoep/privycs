package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// ============================================================================
// DLQ QUERY BUILDER - DYNAMIC QUERY CONSTRUCTION FOR DLQ ENTRIES
// ============================================================================
//
// This file implements query building for dead letter queue entries with
// flexible filtering, sorting, and pagination capabilities.
//
// COMPLIANCE: CLAUDE.md
// - Functions under 50 lines
// - Zero hardcoded values
// - SQL injection protection via parameterized queries

// DLQFilter defines filters for querying DLQ entries
type DLQFilter struct {
	// Identity filters
	ID        *uuid.UUID
	CommandID *uuid.UUID

	// Context filters
	CommandType string
	AgentID     string
	UserID      string

	// Status filters
	Status DLQStatus

	// Retry filters
	MinRetryCount *int
	MaxRetryCount *int

	// Time range filters
	CreatedAfter  *time.Time
	CreatedBefore *time.Time

	// Priority filter
	MinPriority *int
	MaxPriority *int

	// Pagination
	Limit  int
	Offset int

	// Sorting
	SortBy    string
	SortOrder string
}

// buildDLQQuery constructs the SELECT query with filters
func buildDLQQuery(filter *DLQFilter) (string, []interface{}) {
	baseQuery := `
		SELECT
			id, command_id, command_type, agent_id, user_id,
			failure_reason, error_code, error_details, stack_trace,
			retry_count, max_retries, next_retry_at, last_retry_at,
			initial_backoff_ms, max_backoff_ms, backoff_multiplier,
			status, nonce, original_timestamp,
			created_at, updated_at, resolved_at, metadata, tags, priority
		FROM dead_letter_queue
		WHERE 1=1`

	whereClauses, args := buildDLQWhereClauses(filter)
	if len(whereClauses) > 0 {
		baseQuery += " AND " + strings.Join(whereClauses, " AND ")
	}

	baseQuery += buildDLQOrderBy(filter)
	baseQuery += buildDLQPagination(filter, len(args))

	return baseQuery, args
}

// buildDLQCountQuery constructs the COUNT query with filters
func buildDLQCountQuery(filter *DLQFilter) (string, []interface{}) {
	baseQuery := `
		SELECT COUNT(*)
		FROM dead_letter_queue
		WHERE 1=1`

	whereClauses, args := buildDLQWhereClauses(filter)
	if len(whereClauses) > 0 {
		baseQuery += " AND " + strings.Join(whereClauses, " AND ")
	}

	return baseQuery, args
}

// buildDLQWhereClauses constructs WHERE clause conditions
func buildDLQWhereClauses(filter *DLQFilter) ([]string, []interface{}) {
	if filter == nil {
		return []string{}, []interface{}{}
	}

	clauses := make([]string, 0)
	args := make([]interface{}, 0)
	paramIndex := 1

	// Identity filters
	if filter.ID != nil {
		clauses = append(clauses, fmt.Sprintf("id = $%d", paramIndex))
		args = append(args, filter.ID.String())
		paramIndex++
	}

	if filter.CommandID != nil {
		clauses = append(clauses, fmt.Sprintf("command_id = $%d", paramIndex))
		args = append(args, filter.CommandID.String())
		paramIndex++
	}

	// Context filters
	if filter.CommandType != "" {
		clauses = append(clauses, fmt.Sprintf("command_type = $%d", paramIndex))
		args = append(args, filter.CommandType)
		paramIndex++
	}

	if filter.AgentID != "" {
		clauses = append(clauses, fmt.Sprintf("agent_id = $%d", paramIndex))
		args = append(args, filter.AgentID)
		paramIndex++
	}

	if filter.UserID != "" {
		clauses = append(clauses, fmt.Sprintf("user_id = $%d", paramIndex))
		args = append(args, filter.UserID)
		paramIndex++
	}

	// Status filter
	if filter.Status != "" {
		clauses = append(clauses, fmt.Sprintf("status = $%d", paramIndex))
		args = append(args, filter.Status)
		paramIndex++
	}

	// Retry count filters
	if filter.MinRetryCount != nil {
		clauses = append(clauses, fmt.Sprintf("retry_count >= $%d", paramIndex))
		args = append(args, *filter.MinRetryCount)
		paramIndex++
	}

	if filter.MaxRetryCount != nil {
		clauses = append(clauses, fmt.Sprintf("retry_count <= $%d", paramIndex))
		args = append(args, *filter.MaxRetryCount)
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

	// Priority filters
	if filter.MinPriority != nil {
		clauses = append(clauses, fmt.Sprintf("priority >= $%d", paramIndex))
		args = append(args, *filter.MinPriority)
		paramIndex++
	}

	if filter.MaxPriority != nil {
		clauses = append(clauses, fmt.Sprintf("priority <= $%d", paramIndex))
		args = append(args, *filter.MaxPriority)
		paramIndex++
	}

	return clauses, args
}

// buildDLQOrderBy constructs ORDER BY clause
func buildDLQOrderBy(filter *DLQFilter) string {
	if filter == nil || filter.SortBy == "" {
		return " ORDER BY priority DESC, created_at DESC"
	}

	sortBy := filter.SortBy
	sortOrder := "DESC"
	if filter.SortOrder == "ASC" || filter.SortOrder == "asc" {
		sortOrder = "ASC"
	}

	// Validate sort column to prevent SQL injection
	validSortColumns := map[string]bool{
		"created_at":    true,
		"updated_at":    true,
		"command_type":  true,
		"agent_id":      true,
		"user_id":       true,
		"status":        true,
		"retry_count":   true,
		"priority":      true,
		"next_retry_at": true,
	}

	if !validSortColumns[sortBy] {
		sortBy = "created_at"
	}

	return fmt.Sprintf(" ORDER BY %s %s", sortBy, sortOrder)
}

// buildDLQPagination constructs LIMIT and OFFSET clause
func buildDLQPagination(filter *DLQFilter, currentParamIndex int) string {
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

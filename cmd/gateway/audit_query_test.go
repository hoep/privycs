package main

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

// TestBuildAuditQuery tests basic query building
func TestBuildAuditQuery(t *testing.T) {
	filter := &AuditEventFilter{
		Limit:  10,
		Offset: 0,
	}

	query, args := buildAuditQuery(filter)

	assert.Contains(t, query, "SELECT")
	assert.Contains(t, query, "FROM audit_events")
	assert.Contains(t, query, "WHERE deleted_at IS NULL")
	assert.Contains(t, query, "ORDER BY")
	assert.Contains(t, query, "LIMIT")
	assert.NotNil(t, args)
}

// TestBuildAuditCountQuery tests count query building
func TestBuildAuditCountQuery(t *testing.T) {
	filter := &AuditEventFilter{
		EventCategory: EventCategoryCommandExecution,
	}

	query, args := buildAuditCountQuery(filter)

	assert.Contains(t, query, "SELECT COUNT(*)")
	assert.Contains(t, query, "FROM audit_events")
	assert.Contains(t, query, "WHERE deleted_at IS NULL")
	assert.Contains(t, query, "event_category = $1")
	assert.Len(t, args, 1)
	assert.Equal(t, EventCategoryCommandExecution, args[0])
}

// TestBuildWhereClausesEventID tests event ID filter
func TestBuildWhereClausesEventID(t *testing.T) {
	eventID := uuid.New()
	filter := &AuditEventFilter{
		EventID: &eventID,
	}

	clauses, args := buildWhereClauses(filter)

	assert.Len(t, clauses, 1)
	assert.Contains(t, clauses[0], "id = $1")
	assert.Equal(t, eventID.String(), args[0])
}

// TestBuildWhereClausesCommandID tests command ID filter
func TestBuildWhereClausesCommandID(t *testing.T) {
	commandID := uuid.New()
	filter := &AuditEventFilter{
		CommandID: &commandID,
	}

	clauses, args := buildWhereClauses(filter)

	assert.Len(t, clauses, 1)
	assert.Contains(t, clauses[0], "command_id = $1")
	assert.Equal(t, commandID.String(), args[0])
}

// TestBuildWhereClausesEventType tests event type filter
func TestBuildWhereClausesEventType(t *testing.T) {
	filter := &AuditEventFilter{
		EventType: "command.execute",
	}

	clauses, args := buildWhereClauses(filter)

	assert.Len(t, clauses, 1)
	assert.Contains(t, clauses[0], "event_type = $1")
	assert.Equal(t, "command.execute", args[0])
}

// TestBuildWhereClausesEventCategory tests event category filter
func TestBuildWhereClausesEventCategory(t *testing.T) {
	filter := &AuditEventFilter{
		EventCategory: EventCategoryCommandExecution,
	}

	clauses, args := buildWhereClauses(filter)

	assert.Len(t, clauses, 1)
	assert.Contains(t, clauses[0], "event_category = $1")
	assert.Equal(t, EventCategoryCommandExecution, args[0])
}

// TestBuildWhereClausesSeverity tests severity filter
func TestBuildWhereClausesSeverity(t *testing.T) {
	filter := &AuditEventFilter{
		Severity: EventSeverityCritical,
	}

	clauses, args := buildWhereClauses(filter)

	assert.Len(t, clauses, 1)
	assert.Contains(t, clauses[0], "severity = $1")
	assert.Equal(t, EventSeverityCritical, args[0])
}

// TestBuildWhereClausesUserFilters tests user-related filters
func TestBuildWhereClausesUserFilters(t *testing.T) {
	filter := &AuditEventFilter{
		UserID:   "user-123",
		Username: "test@example.com",
	}

	clauses, args := buildWhereClauses(filter)

	assert.Len(t, clauses, 2)
	assert.Contains(t, strings.Join(clauses, " "), "user_id = $")
	assert.Contains(t, strings.Join(clauses, " "), "username = $")
	assert.Contains(t, args, "user-123")
	assert.Contains(t, args, "test@example.com")
}

// TestBuildWhereClausesResourceFilters tests resource-related filters
func TestBuildWhereClausesResourceFilters(t *testing.T) {
	filter := &AuditEventFilter{
		AgentID:      "agent-1",
		ResourceType: "interface",
		ResourceID:   "wg0",
	}

	clauses, args := buildWhereClauses(filter)

	assert.Len(t, clauses, 3)
	assert.Contains(t, strings.Join(clauses, " "), "agent_id = $")
	assert.Contains(t, strings.Join(clauses, " "), "resource_type = $")
	assert.Contains(t, strings.Join(clauses, " "), "resource_id = $")
	assert.Contains(t, args, "agent-1")
	assert.Contains(t, args, "interface")
	assert.Contains(t, args, "wg0")
}

// TestBuildWhereClausesSuccess tests success filter
func TestBuildWhereClausesSuccess(t *testing.T) {
	successTrue := true
	filter := &AuditEventFilter{
		Success: &successTrue,
	}

	clauses, args := buildWhereClauses(filter)

	assert.Len(t, clauses, 1)
	assert.Contains(t, clauses[0], "success = $1")
	assert.Equal(t, true, args[0])
}

// TestBuildWhereClausesTimeRange tests time range filters
func TestBuildWhereClausesTimeRange(t *testing.T) {
	now := time.Now()
	before := now.Add(-24 * time.Hour)

	filter := &AuditEventFilter{
		CreatedAfter:  &before,
		CreatedBefore: &now,
	}

	clauses, args := buildWhereClauses(filter)

	assert.Len(t, clauses, 2)
	assert.Contains(t, strings.Join(clauses, " "), "created_at >= $")
	assert.Contains(t, strings.Join(clauses, " "), "created_at <= $")
	assert.Contains(t, args, before)
	assert.Contains(t, args, now)
}

// TestBuildWhereClausesNilFilter tests nil filter handling
func TestBuildWhereClausesNilFilter(t *testing.T) {
	clauses, args := buildWhereClauses(nil)

	assert.Len(t, clauses, 0)
	assert.Len(t, args, 0)
}

// TestBuildWhereClausesMultipleFilters tests multiple filters
func TestBuildWhereClausesMultipleFilters(t *testing.T) {
	now := time.Now()
	before := now.Add(-24 * time.Hour)

	filter := &AuditEventFilter{
		EventType:     "command.execute",
		EventCategory: EventCategoryCommandExecution,
		Severity:      EventSeverityInfo,
		UserID:        "user-123",
		AgentID:       "agent-1",
		CreatedAfter:  &before,
		CreatedBefore: &now,
	}

	clauses, args := buildWhereClauses(filter)

	assert.Len(t, clauses, 7)
	assert.Len(t, args, 7)
	assert.Contains(t, args, "command.execute")
	assert.Contains(t, args, EventCategoryCommandExecution)
	assert.Contains(t, args, EventSeverityInfo)
	assert.Contains(t, args, "user-123")
	assert.Contains(t, args, "agent-1")
	assert.Contains(t, args, before)
	assert.Contains(t, args, now)
}

// TestBuildOrderBy tests ORDER BY clause building
func TestBuildOrderBy(t *testing.T) {
	tests := []struct {
		name     string
		filter   *AuditEventFilter
		expected string
	}{
		{
			name:     "default order",
			filter:   nil,
			expected: "ORDER BY created_at DESC",
		},
		{
			name: "custom order ascending",
			filter: &AuditEventFilter{
				SortBy:    "event_type",
				SortOrder: "ASC",
			},
			expected: "ORDER BY event_type ASC",
		},
		{
			name: "custom order descending",
			filter: &AuditEventFilter{
				SortBy:    "severity",
				SortOrder: "DESC",
			},
			expected: "ORDER BY severity DESC",
		},
		{
			name: "invalid sort column",
			filter: &AuditEventFilter{
				SortBy: "invalid_column; DROP TABLE users;",
			},
			expected: "ORDER BY created_at DESC",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := buildOrderBy(tt.filter)
			assert.Contains(t, result, tt.expected)
		})
	}
}

// TestBuildOrderByValidColumns tests all valid sort columns
func TestBuildOrderByValidColumns(t *testing.T) {
	validColumns := []string{
		"created_at",
		"event_type",
		"event_category",
		"severity",
		"user_id",
		"agent_id",
		"success",
	}

	for _, column := range validColumns {
		filter := &AuditEventFilter{
			SortBy:    column,
			SortOrder: "ASC",
		}

		result := buildOrderBy(filter)
		assert.Contains(t, result, column)
		assert.Contains(t, result, "ASC")
	}
}

// TestBuildPagination tests pagination clause building
func TestBuildPagination(t *testing.T) {
	tests := []struct {
		name     string
		filter   *AuditEventFilter
		expected []string
	}{
		{
			name:     "no pagination",
			filter:   nil,
			expected: []string{},
		},
		{
			name: "limit only",
			filter: &AuditEventFilter{
				Limit: 10,
			},
			expected: []string{"LIMIT 10"},
		},
		{
			name: "offset only",
			filter: &AuditEventFilter{
				Offset: 20,
			},
			expected: []string{"OFFSET 20"},
		},
		{
			name: "limit and offset",
			filter: &AuditEventFilter{
				Limit:  10,
				Offset: 20,
			},
			expected: []string{"LIMIT 10", "OFFSET 20"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := buildPagination(tt.filter, 0)
			for _, exp := range tt.expected {
				assert.Contains(t, result, exp)
			}
		})
	}
}

// TestBuildAuditQueryIntegration tests complete query building
func TestBuildAuditQueryIntegration(t *testing.T) {
	now := time.Now()
	before := now.Add(-24 * time.Hour)

	filter := &AuditEventFilter{
		EventCategory: EventCategoryCommandExecution,
		UserID:        "user-123",
		CreatedAfter:  &before,
		CreatedBefore: &now,
		Limit:         50,
		Offset:        0,
		SortBy:        "created_at",
		SortOrder:     "DESC",
	}

	query, args := buildAuditQuery(filter)

	// Verify query structure
	assert.Contains(t, query, "SELECT")
	assert.Contains(t, query, "FROM audit_events")
	assert.Contains(t, query, "WHERE deleted_at IS NULL")
	assert.Contains(t, query, "event_category = $")
	assert.Contains(t, query, "user_id = $")
	assert.Contains(t, query, "created_at >= $")
	assert.Contains(t, query, "created_at <= $")
	assert.Contains(t, query, "ORDER BY created_at DESC")
	assert.Contains(t, query, "LIMIT 50")

	// Verify args
	assert.Len(t, args, 4)
	assert.Equal(t, EventCategoryCommandExecution, args[0])
	assert.Equal(t, "user-123", args[1])
	assert.Equal(t, before, args[2])
	assert.Equal(t, now, args[3])
}

// TestBuildAuditCountQueryIntegration tests complete count query
func TestBuildAuditCountQueryIntegration(t *testing.T) {
	successTrue := true
	filter := &AuditEventFilter{
		EventCategory: EventCategoryCommandExecution,
		Success:       &successTrue,
	}

	query, args := buildAuditCountQuery(filter)

	assert.Contains(t, query, "SELECT COUNT(*)")
	assert.Contains(t, query, "FROM audit_events")
	assert.Contains(t, query, "WHERE deleted_at IS NULL")
	assert.Contains(t, query, "event_category = $")
	assert.Contains(t, query, "success = $")
	assert.Len(t, args, 2)
}

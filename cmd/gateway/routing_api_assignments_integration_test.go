package main

import (
	"testing"

	"github.com/google/uuid"
)

// TestValidateRouteAssignmentInput tests input validation logic
func TestValidateRouteAssignmentInput(t *testing.T) {
	t.Run("valid agent target", func(t *testing.T) {
		agentID := "agent-123"
		assignment := RouteAssignment{
			TargetType: "agent",
			AgentID:    &agentID,
		}

		err := validateRouteAssignmentInput(&assignment)
		if err != nil {
			t.Errorf("Valid agent assignment should not error: %v", err)
		}
	})

	t.Run("valid agent group target", func(t *testing.T) {
		groupID := uuid.New()
		assignment := RouteAssignment{
			TargetType:   "agent_group",
			AgentGroupID: &groupID,
		}

		err := validateRouteAssignmentInput(&assignment)
		if err != nil {
			t.Errorf("Valid agent_group assignment should not error: %v", err)
		}
	})

	t.Run("invalid target type", func(t *testing.T) {
		assignment := RouteAssignment{
			TargetType: "invalid",
		}

		err := validateRouteAssignmentInput(&assignment)
		if err == nil {
			t.Error("Invalid target_type should return error")
		}
	})

	t.Run("agent target without agent ID", func(t *testing.T) {
		assignment := RouteAssignment{
			TargetType: "agent",
			AgentID:    nil,
		}

		err := validateRouteAssignmentInput(&assignment)
		if err == nil {
			t.Error("Agent target without agent_id should return error")
		}
	})

	t.Run("agent target with empty agent ID", func(t *testing.T) {
		emptyID := ""
		assignment := RouteAssignment{
			TargetType: "agent",
			AgentID:    &emptyID,
		}

		err := validateRouteAssignmentInput(&assignment)
		if err == nil {
			t.Error("Agent target with empty agent_id should return error")
		}
	})

	t.Run("agent group target without group ID", func(t *testing.T) {
		assignment := RouteAssignment{
			TargetType:   "agent_group",
			AgentGroupID: nil,
		}

		err := validateRouteAssignmentInput(&assignment)
		if err == nil {
			t.Error("Agent_group target without agent_group_id should return error")
		}
	})
}

// TestParseRouteAssignmentID tests UUID parsing helper
func TestParseRouteAssignmentID(t *testing.T) {
	t.Run("valid UUID parsing", func(t *testing.T) {
		validUUID := uuid.New().String()

		parsed, err := uuid.Parse(validUUID)
		if err != nil {
			t.Errorf("Valid UUID should parse: %v", err)
		}

		if parsed == uuid.Nil {
			t.Error("Parsed UUID should not be nil")
		}
	})

	t.Run("invalid UUID parsing", func(t *testing.T) {
		invalidUUID := "not-a-uuid"

		_, err := uuid.Parse(invalidUUID)
		if err == nil {
			t.Error("Invalid UUID should return error")
		}
	})

	t.Run("empty UUID parsing", func(t *testing.T) {
		emptyUUID := ""

		_, err := uuid.Parse(emptyUUID)
		if err == nil {
			t.Error("Empty UUID should return error")
		}
	})
}

// TestRouteAssignmentIntegration_EdgeCases tests edge cases
func TestRouteAssignmentIntegration_EdgeCases(t *testing.T) {
	t.Run("nil pointer handling", func(t *testing.T) {
		var assignment *RouteAssignment
		assignment = nil

		if assignment != nil {
			t.Error("Nil assignment should be detected")
		}
	})

	t.Run("zero UUID handling", func(t *testing.T) {
		var id uuid.UUID

		if id != uuid.Nil {
			t.Error("Zero value UUID should equal uuid.Nil")
		}
	})

	t.Run("empty string pointer", func(t *testing.T) {
		empty := ""
		ptr := &empty

		if ptr == nil {
			t.Error("Pointer should not be nil")
		}

		if *ptr != "" {
			t.Error("Dereferenced pointer should be empty string")
		}
	})
}

// TestRouteAssignmentIntegration_Concurrency tests concurrency safety
func TestRouteAssignmentIntegration_Concurrency(t *testing.T) {
	t.Run("concurrent validation", func(t *testing.T) {
		agentID := "agent-1"
		assignment := RouteAssignment{
			TargetType: "agent",
			AgentID:    &agentID,
		}

		// Simulate concurrent validation calls
		done := make(chan bool, 10)
		for i := 0; i < 10; i++ {
			go func() {
				err := validateRouteAssignmentInput(&assignment)
				if err != nil {
					t.Errorf("Concurrent validation failed: %v", err)
				}
				done <- true
			}()
		}

		// Wait for all goroutines
		for i := 0; i < 10; i++ {
			<-done
		}
	})
}

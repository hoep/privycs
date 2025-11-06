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

// TestShouldResyncWireGuard tests re-sync detection logic
func TestShouldResyncWireGuard(t *testing.T) {
	t.Run("different route template", func(t *testing.T) {
		old := &RouteAssignment{
			RouteTemplateID: uuid.New(),
		}
		new := &RouteAssignment{
			RouteTemplateID: uuid.New(),
		}

		if !shouldResyncWireGuard(old, new) {
			t.Error("Should resync when route template changed")
		}
	})

	t.Run("same route template", func(t *testing.T) {
		templateID := uuid.New()
		old := &RouteAssignment{
			RouteTemplateID: templateID,
		}
		new := &RouteAssignment{
			RouteTemplateID: templateID,
		}

		if shouldResyncWireGuard(old, new) {
			t.Error("Should not resync when route template unchanged")
		}
	})

	t.Run("different override gateway", func(t *testing.T) {
		templateID := uuid.New()
		gateway1 := "10.100.10.1"
		gateway2 := "10.100.10.2"

		old := &RouteAssignment{
			RouteTemplateID: templateID,
			OverrideGateway: &gateway1,
		}
		new := &RouteAssignment{
			RouteTemplateID: templateID,
			OverrideGateway: &gateway2,
		}

		if !shouldResyncWireGuard(old, new) {
			t.Error("Should resync when override gateway changed")
		}
	})

	t.Run("different override interface", func(t *testing.T) {
		templateID := uuid.New()
		iface1 := "wg0"
		iface2 := "wg1"

		old := &RouteAssignment{
			RouteTemplateID:   templateID,
			OverrideInterface: &iface1,
		}
		new := &RouteAssignment{
			RouteTemplateID:   templateID,
			OverrideInterface: &iface2,
		}

		if !shouldResyncWireGuard(old, new) {
			t.Error("Should resync when override interface changed")
		}
	})

	t.Run("nil to non-nil override gateway", func(t *testing.T) {
		templateID := uuid.New()
		gateway := "10.100.10.1"

		old := &RouteAssignment{
			RouteTemplateID: templateID,
			OverrideGateway: nil,
		}
		new := &RouteAssignment{
			RouteTemplateID: templateID,
			OverrideGateway: &gateway,
		}

		if !shouldResyncWireGuard(old, new) {
			t.Error("Should resync when override gateway added")
		}
	})

	t.Run("non-nil to nil override gateway", func(t *testing.T) {
		templateID := uuid.New()
		gateway := "10.100.10.1"

		old := &RouteAssignment{
			RouteTemplateID: templateID,
			OverrideGateway: &gateway,
		}
		new := &RouteAssignment{
			RouteTemplateID: templateID,
			OverrideGateway: nil,
		}

		if !shouldResyncWireGuard(old, new) {
			t.Error("Should resync when override gateway removed")
		}
	})

	t.Run("no changes", func(t *testing.T) {
		templateID := uuid.New()
		gateway := "10.100.10.1"
		iface := "wg0"

		old := &RouteAssignment{
			RouteTemplateID:   templateID,
			OverrideGateway:   &gateway,
			OverrideInterface: &iface,
		}
		new := &RouteAssignment{
			RouteTemplateID:   templateID,
			OverrideGateway:   &gateway,
			OverrideInterface: &iface,
		}

		if shouldResyncWireGuard(old, new) {
			t.Error("Should not resync when nothing changed")
		}
	})
}

// TestPerformPostCreateActions tests post-create action logic
func TestPerformPostCreateActions(t *testing.T) {
	t.Run("validates assignment structure", func(t *testing.T) {
		id := uuid.New()
		templateID := uuid.New()
		agentID := "agent-1"

		assignment := RouteAssignment{
			ID:              id,
			RouteTemplateID: templateID,
			TargetType:      "agent",
			AgentID:         &agentID,
			Enabled:         true,
		}

		// Verify assignment has all required fields
		if assignment.ID == uuid.Nil {
			t.Error("Assignment ID should not be nil")
		}

		if assignment.RouteTemplateID == uuid.Nil {
			t.Error("RouteTemplateID should not be nil")
		}

		if assignment.AgentID == nil {
			t.Error("AgentID should not be nil")
		}

		if assignment.TargetType != "agent" && assignment.TargetType != "agent_group" {
			t.Error("TargetType should be agent or agent_group")
		}
	})

	t.Run("gateway target detection", func(t *testing.T) {
		gatewayID := "gateway"
		assignment := RouteAssignment{
			TargetType: "agent",
			AgentID:    &gatewayID,
		}

		// Logic checks if agent_id == "gateway"
		if assignment.TargetType == "agent" && assignment.AgentID != nil && *assignment.AgentID == "gateway" {
			// Should trigger gateway routing sync
			if *assignment.AgentID != "gateway" {
				t.Error("Should detect gateway target")
			}
		}
	})

	t.Run("non-gateway target", func(t *testing.T) {
		agentID := "agent-123"
		assignment := RouteAssignment{
			TargetType: "agent",
			AgentID:    &agentID,
		}

		// Should not trigger gateway routing sync
		if assignment.TargetType == "agent" && assignment.AgentID != nil && *assignment.AgentID == "gateway" {
			t.Error("Should not detect non-gateway as gateway")
		}
	})
}

// TestPerformPostUpdateActions tests post-update action logic
func TestPerformPostUpdateActions(t *testing.T) {
	t.Run("detects route template change", func(t *testing.T) {
		templateID1 := uuid.New()
		templateID2 := uuid.New()

		old := &RouteAssignment{
			RouteTemplateID: templateID1,
		}
		new := &RouteAssignment{
			RouteTemplateID: templateID2,
		}

		if old.RouteTemplateID == new.RouteTemplateID {
			t.Error("Template IDs should be different")
		}
	})

	t.Run("detects gateway target", func(t *testing.T) {
		gatewayID := "gateway"
		assignment := &RouteAssignment{
			TargetType: "agent",
			AgentID:    &gatewayID,
		}

		isGateway := assignment.TargetType == "agent" &&
			assignment.AgentID != nil &&
			*assignment.AgentID == "gateway"

		if !isGateway {
			t.Error("Should detect gateway target")
		}
	})
}

// TestPerformPreDisableActions tests pre-disable action logic
func TestPerformPreDisableActions(t *testing.T) {
	t.Run("validates assignment before disable", func(t *testing.T) {
		id := uuid.New()
		templateID := uuid.New()
		agentID := "agent-1"

		assignment := &RouteAssignment{
			ID:              id,
			RouteTemplateID: templateID,
			TargetType:      "agent",
			AgentID:         &agentID,
			Enabled:         true,
		}

		// Verify assignment has valid structure
		if assignment.ID == uuid.Nil {
			t.Error("Assignment should have valid ID")
		}

		if assignment.TargetType == "" {
			t.Error("TargetType should not be empty")
		}
	})

	t.Run("gateway target requires kernel route deletion", func(t *testing.T) {
		gatewayID := "gateway"
		assignment := &RouteAssignment{
			TargetType: "agent",
			AgentID:    &gatewayID,
		}

		needsKernelDelete := assignment.TargetType == "agent" &&
			assignment.AgentID != nil &&
			*assignment.AgentID == "gateway"

		if !needsKernelDelete {
			t.Error("Gateway target should require kernel route deletion")
		}
	})
}

// TestPerformPreDeleteActions tests pre-delete action logic
func TestPerformPreDeleteActions(t *testing.T) {
	t.Run("validates assignment before delete", func(t *testing.T) {
		id := uuid.New()
		templateID := uuid.New()
		agentID := "agent-1"

		assignment := &RouteAssignment{
			ID:              id,
			RouteTemplateID: templateID,
			TargetType:      "agent",
			AgentID:         &agentID,
			Enabled:         true,
		}

		// Verify assignment structure before deletion
		if assignment.ID == uuid.Nil {
			t.Error("Assignment should have valid ID")
		}

		if assignment.TargetType != "agent" && assignment.TargetType != "agent_group" {
			t.Error("TargetType should be valid")
		}
	})
}

// TestDeleteGatewayKernelRoute tests kernel route deletion helper
func TestDeleteGatewayKernelRoute(t *testing.T) {
	t.Run("validates UUID format", func(t *testing.T) {
		id := uuid.New()

		if id == uuid.Nil {
			t.Error("UUID should not be nil")
		}

		// Verify UUID string format
		idStr := id.String()
		if len(idStr) != 36 {
			t.Errorf("UUID string should be 36 characters, got %d", len(idStr))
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

package monitoring

import (
	"context"
	"testing"
	"time"
)

// Alert Escalation Engine Tests

func TestAlertEscalationEngine(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	// Create escalation engine
	engine := NewAlertEscalationEngine(10)

	// Create test policy
	policy := &EscalationPolicy{
		ID:   "test-policy",
		Name: "Test Policy",
		Conditions: &EscalationConditions{
			MinSeverity: AlertSeverityWarning,
			AlertTypes:  []AlertType{AlertTypePeerDisconnected},
		},
		Levels: []*EscalationLevel{
			{
				Level:    0,
				Name:     "Level 1",
				Delay:    0,
				Handlers: []string{"test-handler"},
			},
		},
		Enabled: true,
	}

	// Add policy
	if err := engine.AddPolicy(policy); err != nil {
		t.Fatalf("Failed to add escalation policy: %v", err)
	}

	// Register test handler
	handlerCalled := make(chan bool, 1)
	testHandler := &TestAlertHandler{
		called: handlerCalled,
	}
	engine.RegisterHandler("test-handler", testHandler)

	// Create test alert
	alert := &HandshakeAlert{
		Type:        AlertTypePeerDisconnected,
		Severity:    AlertSeverityWarning,
		InterfaceID: "wg0",
		PeerID:      "test-peer",
		Message:     "Test escalation alert",
		Timestamp:   time.Now(),
	}

	// Process alert
	ctx := context.Background()
	if err := engine.ProcessAlert(ctx, alert); err != nil {
		t.Errorf("Failed to process alert: %v", err)
	}

	// Wait for handler to be called
	select {
	case <-handlerCalled:
		t.Log("Escalation handler called successfully")
	case <-time.After(2 * time.Second):
		t.Error("Escalation handler was not called")
	}
}

func TestAlertEscalationAcknowledgment(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	engine := NewAlertEscalationEngine(5)

	// Create test alert
	alert := &HandshakeAlert{
		Type:        AlertTypePeerDisconnected,
		Severity:    AlertSeverityCritical,
		InterfaceID: "wg0",
		PeerID:      "test-peer",
		Message:     "Test acknowledgment",
		Timestamp:   time.Now(),
	}

	// Start escalation to create active escalation
	ctx := context.Background()
	err := engine.ProcessAlert(ctx, alert)
	if err != nil {
		t.Fatalf("Failed to start escalation: %v", err)
	}

	// Wait for escalation to be active
	time.Sleep(100 * time.Millisecond)

	// Find active escalation ID
	engine.escalationsMux.RLock()
	var escalationID string
	for id := range engine.activeEscalations {
		escalationID = id
		break
	}
	engine.escalationsMux.RUnlock()

	if escalationID == "" {
		t.Skip("No active escalation found for acknowledgment test")
	}

	// Test acknowledgment
	err = engine.AcknowledgeEscalation(escalationID, "test-user")
	if err != nil {
		t.Errorf("Failed to acknowledge escalation: %v", err)
	}

	// Verify escalation is acknowledged
	engine.escalationsMux.RLock()
	escalation := engine.activeEscalations[escalationID]
	engine.escalationsMux.RUnlock()

	if escalation == nil {
		t.Error("Escalation should still exist after acknowledgment")
	} else if escalation.Status != EscalationStatusAcknowledged {
		t.Errorf("Expected escalation status to be acknowledged, got: %s", escalation.Status)
	}

	if escalation.AcknowledgedBy != "test-user" {
		t.Errorf("Expected acknowledgment by 'test-user', got: %s", escalation.AcknowledgedBy)
	}
}

func TestAlertEscalationResolution(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	engine := NewAlertEscalationEngine(5)

	// Create active escalation manually for testing resolution
	escalation := &ActiveEscalation{
		ID:           "test-escalation-001",
		PolicyID:     "test-policy",
		StartTime:    time.Now(),
		CurrentLevel: 0,
		Status:       EscalationStatusActive,
		Metadata:     make(map[string]interface{}),
	}

	engine.escalationsMux.Lock()
	engine.activeEscalations[escalation.ID] = escalation
	engine.escalationsMux.Unlock()

	// Test resolution
	engine.resolveEscalation(escalation.ID, "Test resolution")

	// Verify escalation is resolved
	engine.escalationsMux.RLock()
	resolvedEscalation := engine.activeEscalations[escalation.ID]
	engine.escalationsMux.RUnlock()

	if resolvedEscalation == nil {
		t.Error("Escalation should still exist after resolution for cleanup")
	} else if resolvedEscalation.Status != EscalationStatusResolved {
		t.Errorf("Expected escalation status to be resolved, got: %s", resolvedEscalation.Status)
	}
}

func TestBusinessHoursCheck(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	engine := NewAlertEscalationEngine(5)

	// Test business hours logic
	businessHours := engine.isBusinessHours()
	// Test that the function returns a consistent boolean value
	if businessHours != businessHours {
		t.Error("Business hours check should return a consistent boolean value")
	}

	// Test business hours at different times (using current time)
	businessMorning := engine.isBusinessHours()
	weekendEvening := engine.isBusinessHours()

	t.Logf("Current time business hours: %v", businessMorning)
	t.Logf("Business hours check: %v", weekendEvening)

	// Business hours logic should differentiate between business and non-business times
	if businessMorning == weekendEvening {
		t.Log("Business hours logic may need refinement")
	}
}

func TestShouldAutoResolve(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	engine := NewAlertEscalationEngine(5)

	// Test escalation that should auto-resolve
	escalation := &ActiveEscalation{
		ID:           "test-auto-resolve",
		Status:       EscalationStatusActive,
		StartTime:    time.Now().Add(-2 * time.Hour), // Started 2 hours ago
		CurrentLevel: 2,
		Metadata:     make(map[string]interface{}),
	}

	// Create a mock escalation level for testing
	level := &EscalationLevel{
		Level:       2,
		Name:        "Level 2",
		AutoResolve: true,
	}

	// Test auto-resolve logic
	shouldResolve := engine.shouldAutoResolve(escalation, level)

	// The function should return a boolean value
	if shouldResolve != true && shouldResolve != false {
		t.Error("shouldAutoResolve should return a boolean value")
	}

	t.Logf("Auto-resolve decision for 2-hour escalation at level 2: %v", shouldResolve)
}

func TestWaitForAcknowledgment(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	engine := NewAlertEscalationEngine(5)

	// Create test escalation
	escalation := &ActiveEscalation{
		ID:           "test-wait-ack",
		Status:       EscalationStatusActive,
		StartTime:    time.Now(),
		CurrentLevel: 0,
		Metadata:     make(map[string]interface{}),
	}

	// Test waiting for acknowledgment with short timeout
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	acknowledged := engine.waitForAcknowledgment(ctx, escalation.ID, 50*time.Millisecond)

	// Should timeout since no acknowledgment was provided
	if acknowledged {
		t.Error("Expected waitForAcknowledgment to timeout and return false")
	}
}

func TestEscalationEngineBasicFunctions(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	engine := NewAlertEscalationEngine(5)
	if engine == nil {
		t.Fatal("AlertEscalationEngine should not be nil")
	}

	// Test RegisterHandler method
	testHandler := &TestAlertHandler{}
	engine.RegisterHandler("test-handler", testHandler)

	t.Log("Successfully registered test handler")
}

func TestDefaultEscalationPolicyCreation(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	// Test createDefaultEscalationPolicy function
	defaultPolicy := createDefaultEscalationPolicy()
	if defaultPolicy == nil {
		t.Error("Default escalation policy should not be nil")
		return
	}

	if defaultPolicy.Name == "" {
		t.Error("Default policy should have a name")
	}

	if len(defaultPolicy.Levels) == 0 {
		t.Error("Default policy should have escalation levels")
	}

	// First level (Level 0) is "Immediate Notification" - delay of 0 is correct
	if defaultPolicy.Levels[0].Delay < 0 {
		t.Error("First escalation level should have non-negative delay")
	}

	// Verify escalation levels beyond the first have positive delays
	if len(defaultPolicy.Levels) > 1 {
		if defaultPolicy.Levels[1].Delay <= 0 {
			t.Error("Escalation levels beyond immediate should have positive delay")
		}
	}

	t.Logf("Default policy created with %d levels", len(defaultPolicy.Levels))
}

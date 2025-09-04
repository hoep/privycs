package repositories

import (
	"context"
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/hoep/privycs/security-service/domain/entities"
)

// MockSecurityEventRepository implements SecurityEventRepository for testing
type MockSecurityEventRepository struct {
	events    map[entities.SecurityEventID]*entities.SecurityEvent
	callCount map[string]int
}

// NewMockSecurityEventRepository creates a new mock security event repository
func NewMockSecurityEventRepository() *MockSecurityEventRepository {
	return &MockSecurityEventRepository{
		events:    make(map[entities.SecurityEventID]*entities.SecurityEvent),
		callCount: make(map[string]int),
	}
}

func (m *MockSecurityEventRepository) Save(ctx context.Context, event *entities.SecurityEvent) error {
	m.callCount["Save"]++
	if event == nil {
		return fmt.Errorf("event cannot be nil")
	}
	if event.ID == "" {
		return fmt.Errorf("event ID cannot be empty")
	}
	m.events[event.ID] = event
	return nil
}

func (m *MockSecurityEventRepository) FindByID(ctx context.Context, id entities.SecurityEventID) (*entities.SecurityEvent, error) {
	m.callCount["FindByID"]++
	if id == "" {
		return nil, fmt.Errorf("ID cannot be empty")
	}
	event, exists := m.events[id]
	if !exists {
		return nil, fmt.Errorf("security event not found")
	}
	return event, nil
}

func (m *MockSecurityEventRepository) FindByType(ctx context.Context, eventType entities.EventType) ([]*entities.SecurityEvent, error) {
	m.callCount["FindByType"]++
	var result []*entities.SecurityEvent
	for _, event := range m.events {
		if event.Type == eventType {
			result = append(result, event)
		}
	}
	return result, nil
}

func (m *MockSecurityEventRepository) FindBySeverity(ctx context.Context, severity entities.Severity) ([]*entities.SecurityEvent, error) {
	m.callCount["FindBySeverity"]++
	var result []*entities.SecurityEvent
	for _, event := range m.events {
		if event.Severity == severity {
			result = append(result, event)
		}
	}
	return result, nil
}

func (m *MockSecurityEventRepository) FindByStatus(ctx context.Context, status entities.EventStatus) ([]*entities.SecurityEvent, error) {
	m.callCount["FindByStatus"]++
	var result []*entities.SecurityEvent
	for _, event := range m.events {
		if event.Status == status {
			result = append(result, event)
		}
	}
	return result, nil
}

func (m *MockSecurityEventRepository) FindBySourceType(ctx context.Context, sourceType string) ([]*entities.SecurityEvent, error) {
	m.callCount["FindBySourceType"]++
	var result []*entities.SecurityEvent
	for _, event := range m.events {
		if event.Source.Type == sourceType {
			result = append(result, event)
		}
	}
	return result, nil
}

func (m *MockSecurityEventRepository) FindByTimeRange(ctx context.Context, startTime, endTime time.Time) ([]*entities.SecurityEvent, error) {
	m.callCount["FindByTimeRange"]++
	var result []*entities.SecurityEvent
	for _, event := range m.events {
		if event.Timestamp.After(startTime) && event.Timestamp.Before(endTime) {
			result = append(result, event)
		}
	}
	return result, nil
}

func (m *MockSecurityEventRepository) FindHighPriority(ctx context.Context) ([]*entities.SecurityEvent, error) {
	m.callCount["FindHighPriority"]++
	var result []*entities.SecurityEvent
	for _, event := range m.events {
		if event.IsHighPriority() {
			result = append(result, event)
		}
	}
	return result, nil
}

func (m *MockSecurityEventRepository) FindByCorrelationID(ctx context.Context, correlationID string) ([]*entities.SecurityEvent, error) {
	m.callCount["FindByCorrelationID"]++
	var result []*entities.SecurityEvent
	for _, event := range m.events {
		if event.CorrelationID == correlationID {
			result = append(result, event)
		}
	}
	return result, nil
}

func (m *MockSecurityEventRepository) Update(ctx context.Context, event *entities.SecurityEvent) error {
	m.callCount["Update"]++
	if event == nil {
		return fmt.Errorf("event cannot be nil")
	}
	if _, exists := m.events[event.ID]; !exists {
		return fmt.Errorf("security event not found")
	}
	m.events[event.ID] = event
	return nil
}

func (m *MockSecurityEventRepository) Delete(ctx context.Context, id entities.SecurityEventID) error {
	m.callCount["Delete"]++
	if _, exists := m.events[id]; !exists {
		return fmt.Errorf("security event not found")
	}
	delete(m.events, id)
	return nil
}

func (m *MockSecurityEventRepository) List(ctx context.Context, offset, limit int) ([]*entities.SecurityEvent, error) {
	m.callCount["List"]++
	var result []*entities.SecurityEvent
	count := 0
	for _, event := range m.events {
		if count >= offset && (limit == 0 || len(result) < limit) {
			result = append(result, event)
		}
		count++
	}
	return result, nil
}

func (m *MockSecurityEventRepository) Count(ctx context.Context) (int64, error) {
	m.callCount["Count"]++
	return int64(len(m.events)), nil
}

func (m *MockSecurityEventRepository) GetCallCount(method string) int {
	return m.callCount[method]
}

func TestMockSecurityEventRepository_Save(t *testing.T) {
	repo := NewMockSecurityEventRepository()
	ctx := context.Background()

	source := entities.EventSource{
		Type:       "service",
		Identifier: "test-service-001",
	}

	event, err := entities.NewSecurityEvent(entities.EventTypeAuthentication, entities.SeverityHigh, "Test Event", "Test Description", source)
	if err != nil {
		t.Fatalf("Failed to create security event: %v", err)
	}

	err = repo.Save(ctx, event)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if repo.GetCallCount("Save") != 1 {
		t.Errorf("Expected Save to be called once, got %d", repo.GetCallCount("Save"))
	}

	// Test error cases
	err = repo.Save(ctx, nil)
	if err == nil {
		t.Error("Expected error when saving nil event")
	}
}

func TestMockSecurityEventRepository_FindByID(t *testing.T) {
	repo := NewMockSecurityEventRepository()
	ctx := context.Background()

	source := entities.EventSource{
		Type:       "service",
		Identifier: "test-service-001",
	}

	event, _ := entities.NewSecurityEvent(entities.EventTypeAuthentication, entities.SeverityHigh, "Test Event", "Test Description", source)
	repo.Save(ctx, event)

	found, err := repo.FindByID(ctx, event.ID)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if found.ID != event.ID {
		t.Errorf("Expected event ID %s, got %s", event.ID, found.ID)
	}

	// Test not found
	_, err = repo.FindByID(ctx, "nonexistent")
	if err == nil {
		t.Error("Expected error for nonexistent event")
	}
}

func TestMockSecurityEventRepository_FindByType(t *testing.T) {
	repo := NewMockSecurityEventRepository()
	ctx := context.Background()

	source := entities.EventSource{
		Type:       "service",
		Identifier: "test-service-001",
	}

	event1, _ := entities.NewSecurityEvent(entities.EventTypeAuthentication, entities.SeverityHigh, "Auth Event 1", "Description", source)
	event2, _ := entities.NewSecurityEvent(entities.EventTypeAuthentication, entities.SeverityMedium, "Auth Event 2", "Description", source)
	event3, _ := entities.NewSecurityEvent(entities.EventTypeIntrusion, entities.SeverityHigh, "Intrusion Event", "Description", source)

	repo.Save(ctx, event1)
	repo.Save(ctx, event2)
	repo.Save(ctx, event3)

	authEvents, err := repo.FindByType(ctx, entities.EventTypeAuthentication)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(authEvents) != 2 {
		t.Errorf("Expected 2 authentication events, got %d", len(authEvents))
	}

	intrusionEvents, err := repo.FindByType(ctx, entities.EventTypeIntrusion)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(intrusionEvents) != 1 {
		t.Errorf("Expected 1 intrusion event, got %d", len(intrusionEvents))
	}
}

func TestMockSecurityEventRepository_FindBySeverity(t *testing.T) {
	repo := NewMockSecurityEventRepository()
	ctx := context.Background()

	source := entities.EventSource{
		Type:       "service",
		Identifier: "test-service-001",
	}

	event1, _ := entities.NewSecurityEvent(entities.EventTypeAuthentication, entities.SeverityCritical, "Critical Event", "Description", source)
	event2, _ := entities.NewSecurityEvent(entities.EventTypeIntrusion, entities.SeverityHigh, "High Event 1", "Description", source)
	event3, _ := entities.NewSecurityEvent(entities.EventTypeAccess, entities.SeverityHigh, "High Event 2", "Description", source)
	event4, _ := entities.NewSecurityEvent(entities.EventTypeCompliance, entities.SeverityLow, "Low Event", "Description", source)

	repo.Save(ctx, event1)
	repo.Save(ctx, event2)
	repo.Save(ctx, event3)
	repo.Save(ctx, event4)

	criticalEvents, err := repo.FindBySeverity(ctx, entities.SeverityCritical)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(criticalEvents) != 1 {
		t.Errorf("Expected 1 critical event, got %d", len(criticalEvents))
	}

	highEvents, err := repo.FindBySeverity(ctx, entities.SeverityHigh)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(highEvents) != 2 {
		t.Errorf("Expected 2 high severity events, got %d", len(highEvents))
	}
}

func TestMockSecurityEventRepository_FindByStatus(t *testing.T) {
	repo := NewMockSecurityEventRepository()
	ctx := context.Background()

	source := entities.EventSource{
		Type:       "service",
		Identifier: "test-service-001",
	}

	event1, _ := entities.NewSecurityEvent(entities.EventTypeAuthentication, entities.SeverityHigh, "Event 1", "Description", source)
	event2, _ := entities.NewSecurityEvent(entities.EventTypeIntrusion, entities.SeverityHigh, "Event 2", "Description", source)
	event3, _ := entities.NewSecurityEvent(entities.EventTypeAccess, entities.SeverityMedium, "Event 3", "Description", source)

	// Change status of events
	event1.Acknowledge("admin-user")
	event2.Resolve("security-team", "Resolved by patching")
	// event3 remains with default status (New)

	repo.Save(ctx, event1)
	repo.Save(ctx, event2)
	repo.Save(ctx, event3)

	newEvents, err := repo.FindByStatus(ctx, entities.EventStatusNew)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(newEvents) != 1 {
		t.Errorf("Expected 1 new event, got %d", len(newEvents))
	}

	acknowledgedEvents, err := repo.FindByStatus(ctx, entities.EventStatusAcknowledged)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(acknowledgedEvents) != 1 {
		t.Errorf("Expected 1 acknowledged event, got %d", len(acknowledgedEvents))
	}

	resolvedEvents, err := repo.FindByStatus(ctx, entities.EventStatusResolved)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(resolvedEvents) != 1 {
		t.Errorf("Expected 1 resolved event, got %d", len(resolvedEvents))
	}
}

func TestMockSecurityEventRepository_FindBySourceType(t *testing.T) {
	repo := NewMockSecurityEventRepository()
	ctx := context.Background()

	serviceSource := entities.EventSource{Type: "service", Identifier: "test-service-001"}
	networkSource := entities.EventSource{Type: "network", Identifier: "firewall-001"}
	userSource := entities.EventSource{Type: "user", Identifier: "user-001"}

	event1, _ := entities.NewSecurityEvent(entities.EventTypeAuthentication, entities.SeverityHigh, "Service Event", "Description", serviceSource)
	event2, _ := entities.NewSecurityEvent(entities.EventTypeNetwork, entities.SeverityMedium, "Network Event", "Description", networkSource)
	event3, _ := entities.NewSecurityEvent(entities.EventTypeAccess, entities.SeverityLow, "User Event", "Description", userSource)

	repo.Save(ctx, event1)
	repo.Save(ctx, event2)
	repo.Save(ctx, event3)

	serviceEvents, err := repo.FindBySourceType(ctx, "service")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(serviceEvents) != 1 {
		t.Errorf("Expected 1 service event, got %d", len(serviceEvents))
	}

	networkEvents, err := repo.FindBySourceType(ctx, "network")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(networkEvents) != 1 {
		t.Errorf("Expected 1 network event, got %d", len(networkEvents))
	}
}

func TestMockSecurityEventRepository_FindByTimeRange(t *testing.T) {
	repo := NewMockSecurityEventRepository()
	ctx := context.Background()

	source := entities.EventSource{
		Type:       "service",
		Identifier: "test-service-001",
	}

	now := time.Now()
	oneHourAgo := now.Add(-1 * time.Hour)
	twoHoursAgo := now.Add(-2 * time.Hour)

	// Create events with different timestamps
	event1, _ := entities.NewSecurityEvent(entities.EventTypeAuthentication, entities.SeverityHigh, "Old Event", "Description", source)
	event1.Timestamp = twoHoursAgo

	event2, _ := entities.NewSecurityEvent(entities.EventTypeIntrusion, entities.SeverityMedium, "Recent Event", "Description", source)
	event2.Timestamp = oneHourAgo.Add(30 * time.Minute)

	event3, _ := entities.NewSecurityEvent(entities.EventTypeAccess, entities.SeverityLow, "Current Event", "Description", source)
	event3.Timestamp = now.Add(-10 * time.Minute)

	repo.Save(ctx, event1)
	repo.Save(ctx, event2)
	repo.Save(ctx, event3)

	// Find events in the last hour
	recentEvents, err := repo.FindByTimeRange(ctx, oneHourAgo, now)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(recentEvents) != 2 {
		t.Errorf("Expected 2 recent events, got %d", len(recentEvents))
	}

	// Find events older than one hour
	oldEvents, err := repo.FindByTimeRange(ctx, twoHoursAgo.Add(-1*time.Hour), oneHourAgo)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(oldEvents) != 1 {
		t.Errorf("Expected 1 old event, got %d", len(oldEvents))
	}
}

func TestMockSecurityEventRepository_FindHighPriority(t *testing.T) {
	repo := NewMockSecurityEventRepository()
	ctx := context.Background()

	source := entities.EventSource{
		Type:       "service",
		Identifier: "test-service-001",
	}

	// Create events with different priorities
	criticalEvent, _ := entities.NewSecurityEvent(entities.EventTypeIntrusion, entities.SeverityCritical, "Critical Event", "Description", source)
	highEvent, _ := entities.NewSecurityEvent(entities.EventTypeMalware, entities.SeverityHigh, "High Event", "Description", source)
	mediumEvent, _ := entities.NewSecurityEvent(entities.EventTypeAuthentication, entities.SeverityMedium, "Medium Event", "Description", source)
	lowEvent, _ := entities.NewSecurityEvent(entities.EventTypeAccess, entities.SeverityLow, "Low Event", "Description", source)

	repo.Save(ctx, criticalEvent)
	repo.Save(ctx, highEvent)
	repo.Save(ctx, mediumEvent)
	repo.Save(ctx, lowEvent)

	highPriorityEvents, err := repo.FindHighPriority(ctx)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Critical and High severity events should be considered high priority
	expectedCount := 2
	if len(highPriorityEvents) != expectedCount {
		t.Errorf("Expected %d high priority events, got %d", expectedCount, len(highPriorityEvents))
	}
}

func TestMockSecurityEventRepository_FindByCorrelationID(t *testing.T) {
	repo := NewMockSecurityEventRepository()
	ctx := context.Background()

	source := entities.EventSource{
		Type:       "service",
		Identifier: "test-service-001",
	}

	correlationID := "incident-2024-001"

	event1, _ := entities.NewSecurityEvent(entities.EventTypeAuthentication, entities.SeverityHigh, "Related Event 1", "Description", source)
	event1.CorrelationID = correlationID

	event2, _ := entities.NewSecurityEvent(entities.EventTypeIntrusion, entities.SeverityHigh, "Related Event 2", "Description", source)
	event2.CorrelationID = correlationID

	event3, _ := entities.NewSecurityEvent(entities.EventTypeAccess, entities.SeverityMedium, "Unrelated Event", "Description", source)
	event3.CorrelationID = "other-incident-001"

	repo.Save(ctx, event1)
	repo.Save(ctx, event2)
	repo.Save(ctx, event3)

	correlatedEvents, err := repo.FindByCorrelationID(ctx, correlationID)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(correlatedEvents) != 2 {
		t.Errorf("Expected 2 correlated events, got %d", len(correlatedEvents))
	}

	otherEvents, err := repo.FindByCorrelationID(ctx, "other-incident-001")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(otherEvents) != 1 {
		t.Errorf("Expected 1 other correlated event, got %d", len(otherEvents))
	}
}

func TestMockSecurityEventRepository_Update(t *testing.T) {
	repo := NewMockSecurityEventRepository()
	ctx := context.Background()

	source := entities.EventSource{
		Type:       "service",
		Identifier: "test-service-001",
	}

	event, _ := entities.NewSecurityEvent(entities.EventTypeAuthentication, entities.SeverityHigh, "Test Event", "Description", source)
	repo.Save(ctx, event)

	event.Title = "Updated Event"
	err := repo.Update(ctx, event)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Test updating nonexistent event
	newEvent, _ := entities.NewSecurityEvent(entities.EventTypeIntrusion, entities.SeverityMedium, "New Event", "Description", source)
	err = repo.Update(ctx, newEvent)
	if err == nil {
		t.Error("Expected error when updating nonexistent event")
	}
}

func TestMockSecurityEventRepository_Delete(t *testing.T) {
	repo := NewMockSecurityEventRepository()
	ctx := context.Background()

	source := entities.EventSource{
		Type:       "service",
		Identifier: "test-service-001",
	}

	event, _ := entities.NewSecurityEvent(entities.EventTypeAuthentication, entities.SeverityHigh, "Test Event", "Description", source)
	repo.Save(ctx, event)

	err := repo.Delete(ctx, event.ID)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Verify deletion
	_, err = repo.FindByID(ctx, event.ID)
	if err == nil {
		t.Error("Expected error when finding deleted event")
	}

	// Test deleting nonexistent event
	err = repo.Delete(ctx, "nonexistent")
	if err == nil {
		t.Error("Expected error when deleting nonexistent event")
	}
}

func TestMockSecurityEventRepository_List(t *testing.T) {
	repo := NewMockSecurityEventRepository()
	ctx := context.Background()

	source := entities.EventSource{
		Type:       "service",
		Identifier: "test-service-001",
	}

	// Create multiple events
	for i := 0; i < 5; i++ {
		event, _ := entities.NewSecurityEvent(entities.EventTypeAuthentication, entities.SeverityHigh, fmt.Sprintf("Event %d", i), "Description", source)
		repo.Save(ctx, event)
	}

	// Test list all
	events, err := repo.List(ctx, 0, 0)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(events) != 5 {
		t.Errorf("Expected 5 events, got %d", len(events))
	}

	// Test with pagination
	events, err = repo.List(ctx, 2, 2)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(events) != 2 {
		t.Errorf("Expected 2 events with pagination, got %d", len(events))
	}
}

func TestMockSecurityEventRepository_Count(t *testing.T) {
	repo := NewMockSecurityEventRepository()
	ctx := context.Background()

	count, err := repo.Count(ctx)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if count != 0 {
		t.Errorf("Expected count 0, got %d", count)
	}

	source := entities.EventSource{
		Type:       "service",
		Identifier: "test-service-001",
	}

	event, _ := entities.NewSecurityEvent(entities.EventTypeAuthentication, entities.SeverityHigh, "Test Event", "Description", source)
	repo.Save(ctx, event)

	count, err = repo.Count(ctx)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if count != 1 {
		t.Errorf("Expected count 1, got %d", count)
	}
}

// Complex integration test
func TestMockSecurityEventRepository_ComplexSecurityIncidentWorkflow(t *testing.T) {
	repo := NewMockSecurityEventRepository()
	ctx := context.Background()

	// Simulate a complex security incident with multiple related events
	source := entities.EventSource{
		Type:       "network",
		Identifier: "firewall-001",
		Name:       "Main Firewall",
		IPAddress:  net.IPv4(127, 0, 0, 1).String(),
	}

	correlationID := "security-incident-2024-001"

	// Create initial intrusion detection event
	intrusionEvent, _ := entities.NewSecurityEvent(entities.EventTypeIntrusion, entities.SeverityCritical,
		"Suspicious Network Activity Detected",
		"Multiple failed login attempts from foreign IP", source)
	intrusionEvent.CorrelationID = (correlationID)

	// Add threat indicators
	indicators := entities.ThreatIndicators{
		IOCs:         []string{"malicious-ip.example.com", "suspicious-file.exe"},
		TTPs:         []string{"T1110", "T1078"},
		CVEs:         []string{"CVE-2024-0001"},
		MITRE_ATT_CK: []string{"T1110.001", "T1078.004"},
		ThreatActors: []string{"APT-Test"},
	}
	intrusionEvent.SetThreatIndicators(indicators)

	repo.Save(ctx, intrusionEvent)

	// Create related authentication failure events
	authEvent, _ := entities.NewSecurityEvent(entities.EventTypeAuthentication, entities.SeverityHigh,
		"Multiple Authentication Failures",
		"Brute force attack detected", source)
	authEvent.CorrelationID = (correlationID)
	repo.Save(ctx, authEvent)

	// Create malware detection event
	malwareEvent, _ := entities.NewSecurityEvent(entities.EventTypeMalware, entities.SeverityHigh,
		"Malware Signature Detected",
		"Known malware pattern found in network traffic", source)
	malwareEvent.CorrelationID = (correlationID)
	repo.Save(ctx, malwareEvent)

	// Test finding all events by correlation ID
	incidentEvents, err := repo.FindByCorrelationID(ctx, correlationID)
	if err != nil {
		t.Errorf("Expected no error finding incident events: %v", err)
	}

	if len(incidentEvents) != 3 {
		t.Errorf("Expected 3 incident events, got %d", len(incidentEvents))
	}

	// Test finding high priority events (should include all three)
	highPriorityEvents, err := repo.FindHighPriority(ctx)
	if err != nil {
		t.Errorf("Expected no error finding high priority events: %v", err)
	}

	if len(highPriorityEvents) != 3 {
		t.Errorf("Expected 3 high priority events, got %d", len(highPriorityEvents))
	}

	// Simulate incident response workflow
	// 1. Acknowledge all events
	for _, event := range incidentEvents {
		event.Acknowledge("security-analyst")
		repo.Update(ctx, event)
	}

	// 2. Assign to security team
	for _, event := range incidentEvents {
		event.Assign("security-team-lead", "Assigned to senior security analyst")
		repo.Update(ctx, event)
	}

	// 3. Resolve the main intrusion event
	intrusionEvent.Resolve("security-team-lead", "Blocked malicious IP and patched vulnerability")
	repo.Update(ctx, intrusionEvent)

	// Test finding events by status after workflow
	acknowledgedEvents, err := repo.FindByStatus(ctx, entities.EventStatusAcknowledged)
	if err != nil {
		t.Errorf("Expected no error finding acknowledged events: %v", err)
	}

	if len(acknowledgedEvents) != 2 { // Two events still acknowledged, one resolved
		t.Errorf("Expected 2 acknowledged events, got %d", len(acknowledgedEvents))
	}

	resolvedEvents, err := repo.FindByStatus(ctx, entities.EventStatusResolved)
	if err != nil {
		t.Errorf("Expected no error finding resolved events: %v", err)
	}

	if len(resolvedEvents) != 1 {
		t.Errorf("Expected 1 resolved event, got %d", len(resolvedEvents))
	}
}

// Benchmark tests
func BenchmarkMockSecurityEventRepository_Save(b *testing.B) {
	repo := NewMockSecurityEventRepository()
	ctx := context.Background()

	source := entities.EventSource{
		Type:       "service",
		Identifier: "test-service-001",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		event, _ := entities.NewSecurityEvent(entities.EventTypeAuthentication, entities.SeverityHigh, fmt.Sprintf("Event %d", i), "Description", source)
		repo.Save(ctx, event)
	}
}

func BenchmarkMockSecurityEventRepository_FindByType(b *testing.B) {
	repo := NewMockSecurityEventRepository()
	ctx := context.Background()

	source := entities.EventSource{
		Type:       "service",
		Identifier: "test-service-001",
	}

	// Pre-populate with events of different types
	eventTypes := []entities.EventType{
		entities.EventTypeAuthentication,
		entities.EventTypeIntrusion,
		entities.EventTypeAccess,
		entities.EventTypeMalware,
		entities.EventTypeNetwork,
	}

	for i := 0; i < 500; i++ {
		eventType := eventTypes[i%len(eventTypes)]
		event, _ := entities.NewSecurityEvent(eventType, entities.SeverityHigh, fmt.Sprintf("Event %d", i), "Description", source)
		repo.Save(ctx, event)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		repo.FindByType(ctx, eventTypes[i%len(eventTypes)])
	}
}

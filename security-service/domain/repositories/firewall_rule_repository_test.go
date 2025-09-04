package repositories

import (
	"context"
	"fmt"
	"net"
	"testing"

	"github.com/hoep/privycs/security-service/domain/entities"
)

// MockFirewallRuleRepository implements FirewallRuleRepository for testing
type MockFirewallRuleRepository struct {
	rules     map[entities.FirewallRuleID]*entities.FirewallRule
	callCount map[string]int
}

// NewMockFirewallRuleRepository creates a new mock firewall rule repository
func NewMockFirewallRuleRepository() *MockFirewallRuleRepository {
	return &MockFirewallRuleRepository{
		rules:     make(map[entities.FirewallRuleID]*entities.FirewallRule),
		callCount: make(map[string]int),
	}
}

func (m *MockFirewallRuleRepository) Save(ctx context.Context, rule *entities.FirewallRule) error {
	m.callCount["Save"]++
	if rule == nil {
		return fmt.Errorf("rule cannot be nil")
	}
	if rule.ID == "" {
		return fmt.Errorf("rule ID cannot be empty")
	}
	m.rules[rule.ID] = rule
	return nil
}

func (m *MockFirewallRuleRepository) FindByID(ctx context.Context, id entities.FirewallRuleID) (*entities.FirewallRule, error) {
	m.callCount["FindByID"]++
	if id == "" {
		return nil, fmt.Errorf("ID cannot be empty")
	}
	rule, exists := m.rules[id]
	if !exists {
		return nil, fmt.Errorf("firewall rule not found")
	}
	return rule, nil
}

func (m *MockFirewallRuleRepository) FindByChain(ctx context.Context, chain entities.FirewallChain) ([]*entities.FirewallRule, error) {
	m.callCount["FindByChain"]++
	var result []*entities.FirewallRule
	for _, rule := range m.rules {
		if rule.Chain == chain {
			result = append(result, rule)
		}
	}
	return result, nil
}

func (m *MockFirewallRuleRepository) FindActive(ctx context.Context) ([]*entities.FirewallRule, error) {
	m.callCount["FindActive"]++
	var result []*entities.FirewallRule
	for _, rule := range m.rules {
		if rule.IsActive() {
			result = append(result, rule)
		}
	}
	return result, nil
}

func (m *MockFirewallRuleRepository) FindByProtocol(ctx context.Context, protocol entities.Protocol) ([]*entities.FirewallRule, error) {
	m.callCount["FindByProtocol"]++
	var result []*entities.FirewallRule
	for _, rule := range m.rules {
		if rule.Protocol == protocol {
			result = append(result, rule)
		}
	}
	return result, nil
}

func (m *MockFirewallRuleRepository) Update(ctx context.Context, rule *entities.FirewallRule) error {
	m.callCount["Update"]++
	if rule == nil {
		return fmt.Errorf("rule cannot be nil")
	}
	if _, exists := m.rules[rule.ID]; !exists {
		return fmt.Errorf("firewall rule not found")
	}
	m.rules[rule.ID] = rule
	return nil
}

func (m *MockFirewallRuleRepository) Delete(ctx context.Context, id entities.FirewallRuleID) error {
	m.callCount["Delete"]++
	if _, exists := m.rules[id]; !exists {
		return fmt.Errorf("firewall rule not found")
	}
	delete(m.rules, id)
	return nil
}

func (m *MockFirewallRuleRepository) List(ctx context.Context, offset, limit int) ([]*entities.FirewallRule, error) {
	m.callCount["List"]++
	var result []*entities.FirewallRule
	count := 0
	for _, rule := range m.rules {
		if count >= offset && (limit == 0 || len(result) < limit) {
			result = append(result, rule)
		}
		count++
	}
	return result, nil
}

func (m *MockFirewallRuleRepository) Count(ctx context.Context) (int64, error) {
	m.callCount["Count"]++
	return int64(len(m.rules)), nil
}

func (m *MockFirewallRuleRepository) GetCallCount(method string) int {
	return m.callCount[method]
}

func TestMockFirewallRuleRepository_Save(t *testing.T) {
	repo := NewMockFirewallRuleRepository()
	ctx := context.Background()

	rule, err := entities.NewFirewallRule("Test Rule", "Test Description", entities.ChainInput, entities.ProtocolTCP, entities.ActionAccept, "test-user")
	if err != nil {
		t.Fatalf("Failed to create firewall rule: %v", err)
	}

	err = repo.Save(ctx, rule)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if repo.GetCallCount("Save") != 1 {
		t.Errorf("Expected Save to be called once, got %d", repo.GetCallCount("Save"))
	}

	// Test error cases
	err = repo.Save(ctx, nil)
	if err == nil {
		t.Error("Expected error when saving nil rule")
	}
}

func TestMockFirewallRuleRepository_FindByID(t *testing.T) {
	repo := NewMockFirewallRuleRepository()
	ctx := context.Background()

	rule, _ := entities.NewFirewallRule("Test Rule", "Test Description", entities.ChainInput, entities.ProtocolTCP, entities.ActionAccept, "test-user")
	repo.Save(ctx, rule)

	found, err := repo.FindByID(ctx, rule.ID)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if found.ID != rule.ID {
		t.Errorf("Expected rule ID %s, got %s", rule.ID, found.ID)
	}

	// Test not found
	_, err = repo.FindByID(ctx, "nonexistent")
	if err == nil {
		t.Error("Expected error for nonexistent rule")
	}
}

func TestMockFirewallRuleRepository_FindByChain(t *testing.T) {
	repo := NewMockFirewallRuleRepository()
	ctx := context.Background()

	rule1, _ := entities.NewFirewallRule("Input Rule", "Description", entities.ChainInput, entities.ProtocolTCP, entities.ActionAccept, "test-user")
	rule2, _ := entities.NewFirewallRule("Output Rule", "Description", entities.ChainOutput, entities.ProtocolUDP, entities.ActionDrop, "test-user")
	rule3, _ := entities.NewFirewallRule("Another Input Rule", "Description", entities.ChainInput, entities.ProtocolICMP, entities.ActionAccept, "test-user")

	repo.Save(ctx, rule1)
	repo.Save(ctx, rule2)
	repo.Save(ctx, rule3)

	inputRules, err := repo.FindByChain(ctx, entities.ChainInput)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(inputRules) != 2 {
		t.Errorf("Expected 2 INPUT rules, got %d", len(inputRules))
	}

	outputRules, err := repo.FindByChain(ctx, entities.ChainOutput)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(outputRules) != 1 {
		t.Errorf("Expected 1 OUTPUT rule, got %d", len(outputRules))
	}
}

func TestMockFirewallRuleRepository_FindActive(t *testing.T) {
	repo := NewMockFirewallRuleRepository()
	ctx := context.Background()

	rule1, _ := entities.NewFirewallRule("Active Rule", "Description", entities.ChainInput, entities.ProtocolTCP, entities.ActionAccept, "test-user")
	rule2, _ := entities.NewFirewallRule("Inactive Rule", "Description", entities.ChainInput, entities.ProtocolUDP, entities.ActionDrop, "test-user")

	rule1.Activate("test-admin")
	// rule2 remains inactive

	repo.Save(ctx, rule1)
	repo.Save(ctx, rule2)

	activeRules, err := repo.FindActive(ctx)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(activeRules) != 1 {
		t.Errorf("Expected 1 active rule, got %d", len(activeRules))
	}

	if activeRules[0].ID != rule1.ID {
		t.Errorf("Expected active rule ID %s, got %s", rule1.ID, activeRules[0].ID)
	}
}

func TestMockFirewallRuleRepository_FindByProtocol(t *testing.T) {
	repo := NewMockFirewallRuleRepository()
	ctx := context.Background()

	tcpRule, _ := entities.NewFirewallRule("TCP Rule", "Description", entities.ChainInput, entities.ProtocolTCP, entities.ActionAccept, "test-user")
	udpRule, _ := entities.NewFirewallRule("UDP Rule", "Description", entities.ChainInput, entities.ProtocolUDP, entities.ActionDrop, "test-user")
	icmpRule, _ := entities.NewFirewallRule("ICMP Rule", "Description", entities.ChainInput, entities.ProtocolICMP, entities.ActionAccept, "test-user")

	repo.Save(ctx, tcpRule)
	repo.Save(ctx, udpRule)
	repo.Save(ctx, icmpRule)

	tcpRules, err := repo.FindByProtocol(ctx, entities.ProtocolTCP)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(tcpRules) != 1 {
		t.Errorf("Expected 1 TCP rule, got %d", len(tcpRules))
	}

	if tcpRules[0].Protocol != entities.ProtocolTCP {
		t.Errorf("Expected TCP protocol, got %s", tcpRules[0].Protocol)
	}
}

func TestMockFirewallRuleRepository_Update(t *testing.T) {
	repo := NewMockFirewallRuleRepository()
	ctx := context.Background()

	rule, _ := entities.NewFirewallRule("Test Rule", "Description", entities.ChainInput, entities.ProtocolTCP, entities.ActionAccept, "test-user")
	repo.Save(ctx, rule)

	rule.Name = "Updated Rule"
	err := repo.Update(ctx, rule)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Test updating nonexistent rule
	newRule, _ := entities.NewFirewallRule("New Rule", "Description", entities.ChainInput, entities.ProtocolTCP, entities.ActionAccept, "test-user")
	err = repo.Update(ctx, newRule)
	if err == nil {
		t.Error("Expected error when updating nonexistent rule")
	}
}

func TestMockFirewallRuleRepository_Delete(t *testing.T) {
	repo := NewMockFirewallRuleRepository()
	ctx := context.Background()

	rule, _ := entities.NewFirewallRule("Test Rule", "Description", entities.ChainInput, entities.ProtocolTCP, entities.ActionAccept, "test-user")
	repo.Save(ctx, rule)

	err := repo.Delete(ctx, rule.ID)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Verify deletion
	_, err = repo.FindByID(ctx, rule.ID)
	if err == nil {
		t.Error("Expected error when finding deleted rule")
	}

	// Test deleting nonexistent rule
	err = repo.Delete(ctx, "nonexistent")
	if err == nil {
		t.Error("Expected error when deleting nonexistent rule")
	}
}

func TestMockFirewallRuleRepository_List(t *testing.T) {
	repo := NewMockFirewallRuleRepository()
	ctx := context.Background()

	// Create multiple rules
	for i := 0; i < 5; i++ {
		rule, _ := entities.NewFirewallRule(fmt.Sprintf("Rule %d", i), "Description", entities.ChainInput, entities.ProtocolTCP, entities.ActionAccept, "test-user")
		repo.Save(ctx, rule)
	}

	// Test list all
	rules, err := repo.List(ctx, 0, 0)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(rules) != 5 {
		t.Errorf("Expected 5 rules, got %d", len(rules))
	}

	// Test with pagination
	rules, err = repo.List(ctx, 2, 2)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(rules) != 2 {
		t.Errorf("Expected 2 rules with pagination, got %d", len(rules))
	}
}

func TestMockFirewallRuleRepository_Count(t *testing.T) {
	repo := NewMockFirewallRuleRepository()
	ctx := context.Background()

	count, err := repo.Count(ctx)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if count != 0 {
		t.Errorf("Expected count 0, got %d", count)
	}

	rule, _ := entities.NewFirewallRule("Test Rule", "Description", entities.ChainInput, entities.ProtocolTCP, entities.ActionAccept, "test-user")
	repo.Save(ctx, rule)

	count, err = repo.Count(ctx)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if count != 1 {
		t.Errorf("Expected count 1, got %d", count)
	}
}

// Complex integration tests
func TestMockFirewallRuleRepository_ComplexRuleManagement(t *testing.T) {
	repo := NewMockFirewallRuleRepository()
	ctx := context.Background()

	// Create a complex rule with multiple configurations
	rule, err := entities.NewFirewallRule("Complex Rule", "A complex firewall rule", entities.ChainForward, entities.ProtocolTCP, entities.ActionAccept, "test-user")
	if err != nil {
		t.Fatalf("Failed to create complex rule: %v", err)
	}

	// Configure the rule with various options
	rule.SetSourceNetwork(net.IPv4(127, 0, 0, 0).String(), "8")
	rule.SetDestinationNetwork(net.IPv4(127, 0, 0, 0).String(), "24")
	rule.AddSourcePort(1024, 65535)
	rule.AddDestinationPort(80, 80)
	rule.AddDestinationPort(443, 443)
	rule.SetInterfaces("eth0", "eth1")
	rule.SetConnectionStates([]string{"NEW", "ESTABLISHED"})

	// Save the complex rule
	err = repo.Save(ctx, rule)
	if err != nil {
		t.Errorf("Failed to save complex rule: %v", err)
	}

	// Retrieve and verify
	retrieved, err := repo.FindByID(ctx, rule.ID)
	if err != nil {
		t.Errorf("Failed to retrieve complex rule: %v", err)
	}

	if retrieved.Name != "Complex Rule" {
		t.Errorf("Expected rule name 'Complex Rule', got %s", retrieved.Name)
	}

	if retrieved.Chain != entities.ChainForward {
		t.Errorf("Expected FORWARD chain, got %s", retrieved.Chain)
	}

	// Test rule activation and retrieval
	rule.Activate("test-admin")
	repo.Update(ctx, rule)

	activeRules, err := repo.FindActive(ctx)
	if err != nil {
		t.Errorf("Failed to find active rules: %v", err)
	}

	if len(activeRules) != 1 {
		t.Errorf("Expected 1 active rule, got %d", len(activeRules))
	}

	// Test filtering by chain
	forwardRules, err := repo.FindByChain(ctx, entities.ChainForward)
	if err != nil {
		t.Errorf("Failed to find FORWARD rules: %v", err)
	}

	if len(forwardRules) != 1 {
		t.Errorf("Expected 1 FORWARD rule, got %d", len(forwardRules))
	}
}

// Benchmark tests
func BenchmarkMockFirewallRuleRepository_Save(b *testing.B) {
	repo := NewMockFirewallRuleRepository()
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rule, _ := entities.NewFirewallRule(fmt.Sprintf("Rule %d", i), "Description", entities.ChainInput, entities.ProtocolTCP, entities.ActionAccept, "test-user")
		repo.Save(ctx, rule)
	}
}

func BenchmarkMockFirewallRuleRepository_FindByID(b *testing.B) {
	repo := NewMockFirewallRuleRepository()
	ctx := context.Background()

	// Pre-populate with rules
	var ruleIDs []entities.FirewallRuleID
	for i := 0; i < 100; i++ {
		rule, _ := entities.NewFirewallRule(fmt.Sprintf("Rule %d", i), "Description", entities.ChainInput, entities.ProtocolTCP, entities.ActionAccept, "test-user")
		repo.Save(ctx, rule)
		ruleIDs = append(ruleIDs, rule.ID)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		repo.FindByID(ctx, ruleIDs[i%len(ruleIDs)])
	}
}

func BenchmarkMockFirewallRuleRepository_FindByChain(b *testing.B) {
	repo := NewMockFirewallRuleRepository()
	ctx := context.Background()

	// Pre-populate with rules across different chains
	chains := []entities.FirewallChain{entities.ChainInput, entities.ChainOutput, entities.ChainForward}
	for i := 0; i < 300; i++ {
		rule, _ := entities.NewFirewallRule(fmt.Sprintf("Rule %d", i), "Description", chains[i%len(chains)], entities.ProtocolTCP, entities.ActionAccept, "test-user")
		repo.Save(ctx, rule)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		repo.FindByChain(ctx, chains[i%len(chains)])
	}
}

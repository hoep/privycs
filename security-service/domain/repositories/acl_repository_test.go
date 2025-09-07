package repositories

import (
	"context"
	"fmt"
	"testing"

	"github.com/hoep/privycs/security-service/domain/entities"
)

// MockACLRepository implements ACLRepository for testing
type MockACLRepository struct {
	acls      map[entities.ACLID]*entities.ACL
	callCount map[string]int
}

// NewMockACLRepository creates a new mock ACL repository
func NewMockACLRepository() *MockACLRepository {
	return &MockACLRepository{
		acls:      make(map[entities.ACLID]*entities.ACL),
		callCount: make(map[string]int),
	}
}

func (m *MockACLRepository) Save(ctx context.Context, acl *entities.ACL) error {
	m.callCount["Save"]++
	if acl == nil {
		return fmt.Errorf("acl cannot be nil")
	}
	if acl.ID == "" {
		return fmt.Errorf("acl ID cannot be empty")
	}
	m.acls[acl.ID] = acl
	return nil
}

func (m *MockACLRepository) FindByID(ctx context.Context, id entities.ACLID) (*entities.ACL, error) {
	m.callCount["FindByID"]++
	if id == "" {
		return nil, fmt.Errorf("ID cannot be empty")
	}
	acl, exists := m.acls[id]
	if !exists {
		return nil, fmt.Errorf("ACL not found")
	}
	return acl, nil
}

func (m *MockACLRepository) FindByResource(ctx context.Context, resourceType entities.ResourceType, resourceID string) ([]*entities.ACL, error) {
	m.callCount["FindByResource"]++
	var result []*entities.ACL
	for _, acl := range m.acls {
		if acl.Resource.Type == resourceType && acl.Resource.Identifier == resourceID {
			result = append(result, acl)
		}
	}
	return result, nil
}

func (m *MockACLRepository) FindActive(ctx context.Context) ([]*entities.ACL, error) {
	m.callCount["FindActive"]++
	var result []*entities.ACL
	for _, acl := range m.acls {
		if acl.IsActive() {
			result = append(result, acl)
		}
	}
	return result, nil
}

func (m *MockACLRepository) Update(ctx context.Context, acl *entities.ACL) error {
	m.callCount["Update"]++
	if acl == nil {
		return fmt.Errorf("acl cannot be nil")
	}
	if _, exists := m.acls[acl.ID]; !exists {
		return fmt.Errorf("ACL not found")
	}
	m.acls[acl.ID] = acl
	return nil
}

func (m *MockACLRepository) Delete(ctx context.Context, id entities.ACLID) error {
	m.callCount["Delete"]++
	if _, exists := m.acls[id]; !exists {
		return fmt.Errorf("ACL not found")
	}
	delete(m.acls, id)
	return nil
}

func (m *MockACLRepository) List(ctx context.Context, offset, limit int) ([]*entities.ACL, error) {
	m.callCount["List"]++
	var result []*entities.ACL
	count := 0
	for _, acl := range m.acls {
		if count >= offset && (limit == 0 || len(result) < limit) {
			result = append(result, acl)
		}
		count++
	}
	return result, nil
}

func (m *MockACLRepository) Count(ctx context.Context) (int64, error) {
	m.callCount["Count"]++
	return int64(len(m.acls)), nil
}

func (m *MockACLRepository) GetCallCount(method string) int {
	return m.callCount[method]
}

func TestMockACLRepository_Save(t *testing.T) {
	repo := NewMockACLRepository()
	ctx := context.Background()

	resource := entities.Resource{
		Type:       entities.ResourceTypeServer,
		Identifier: "server-001",
	}

	acl, err := entities.NewACL("Test ACL", "Test Description", resource, entities.EffectAllow, "test-user")
	if err != nil {
		t.Fatalf("Failed to create ACL: %v", err)
	}

	err = repo.Save(ctx, acl)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if repo.GetCallCount("Save") != 1 {
		t.Errorf("Expected Save to be called once, got %d", repo.GetCallCount("Save"))
	}

	// Test error cases
	err = repo.Save(ctx, nil)
	if err == nil {
		t.Error("Expected error when saving nil ACL")
	}
}

func TestMockACLRepository_FindByID(t *testing.T) {
	repo := NewMockACLRepository()
	ctx := context.Background()

	resource := entities.Resource{
		Type:       entities.ResourceTypeServer,
		Identifier: "server-001",
	}

	acl, _ := entities.NewACL("Test ACL", "Test Description", resource, entities.EffectAllow, "test-user")
	repo.Save(ctx, acl)

	found, err := repo.FindByID(ctx, acl.ID)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if found.ID != acl.ID {
		t.Errorf("Expected ACL ID %s, got %s", acl.ID, found.ID)
	}

	// Test not found
	_, err = repo.FindByID(ctx, "nonexistent")
	if err == nil {
		t.Error("Expected error for nonexistent ACL")
	}
}

func TestMockACLRepository_FindByResource(t *testing.T) {
	repo := NewMockACLRepository()
	ctx := context.Background()

	resource := entities.Resource{
		Type:       entities.ResourceTypeServer,
		Identifier: "server-001",
	}

	acl1, _ := entities.NewACL("Test ACL 1", "Test Description", resource, entities.EffectAllow, "test-user")
	acl2, _ := entities.NewACL("Test ACL 2", "Test Description", resource, entities.EffectDeny, "test-user")

	repo.Save(ctx, acl1)
	repo.Save(ctx, acl2)

	acls, err := repo.FindByResource(ctx, entities.ResourceTypeServer, "server-001")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(acls) != 2 {
		t.Errorf("Expected 2 ACLs, got %d", len(acls))
	}
}

func TestMockACLRepository_FindActive(t *testing.T) {
	repo := NewMockACLRepository()
	ctx := context.Background()

	resource := entities.Resource{
		Type:       entities.ResourceTypeServer,
		Identifier: "server-001",
	}

	acl1, _ := entities.NewACL("Active ACL", "Test Description", resource, entities.EffectAllow, "test-user")
	acl2, _ := entities.NewACL("Inactive ACL", "Test Description", resource, entities.EffectDeny, "test-user")

	// Add entries to acl1 so it can be activated
	principal := entities.Principal{Type: entities.PrincipalTypeUser, Identifier: "test-user"}
	entry := entities.ACLEntry{
		ID:          "entry-1",
		Principal:   principal,
		Permissions: []entities.Permission{entities.PermissionRead},
		Effect:      entities.EffectAllow,
		Conditions:  []entities.Condition{},
		Priority:    100,
	}
	err := acl1.AddEntry(entry)
	if err != nil {
		t.Errorf("Failed to add entry to ACL: %v", err)
	}

	err = acl1.Activate("test-user")
	if err != nil {
		t.Errorf("Failed to activate ACL: %v", err)
	}
	// acl2 remains inactive

	repo.Save(ctx, acl1)
	repo.Save(ctx, acl2)

	activeACLs, err := repo.FindActive(ctx)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(activeACLs) != 1 {
		t.Errorf("Expected 1 active ACL, got %d", len(activeACLs))
	}

	if activeACLs[0].ID != acl1.ID {
		t.Errorf("Expected active ACL ID %s, got %s", acl1.ID, activeACLs[0].ID)
	}
}

func TestMockACLRepository_Update(t *testing.T) {
	repo := NewMockACLRepository()
	ctx := context.Background()

	resource := entities.Resource{
		Type:       entities.ResourceTypeServer,
		Identifier: "server-001",
	}

	acl, _ := entities.NewACL("Test ACL", "Test Description", resource, entities.EffectAllow, "test-user")
	repo.Save(ctx, acl)

	acl.Name = "Updated ACL"
	err := repo.Update(ctx, acl)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Test updating nonexistent ACL
	newACL, _ := entities.NewACL("New ACL", "Test Description", resource, entities.EffectAllow, "test-user")
	err = repo.Update(ctx, newACL)
	if err == nil {
		t.Error("Expected error when updating nonexistent ACL")
	}
}

func TestMockACLRepository_Delete(t *testing.T) {
	repo := NewMockACLRepository()
	ctx := context.Background()

	resource := entities.Resource{
		Type:       entities.ResourceTypeServer,
		Identifier: "server-001",
	}

	acl, _ := entities.NewACL("Test ACL", "Test Description", resource, entities.EffectAllow, "test-user")
	repo.Save(ctx, acl)

	err := repo.Delete(ctx, acl.ID)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Verify deletion
	_, err = repo.FindByID(ctx, acl.ID)
	if err == nil {
		t.Error("Expected error when finding deleted ACL")
	}

	// Test deleting nonexistent ACL
	err = repo.Delete(ctx, "nonexistent")
	if err == nil {
		t.Error("Expected error when deleting nonexistent ACL")
	}
}

func TestMockACLRepository_List(t *testing.T) {
	repo := NewMockACLRepository()
	ctx := context.Background()

	resource := entities.Resource{
		Type:       entities.ResourceTypeServer,
		Identifier: "server-001",
	}

	// Create multiple ACLs
	for i := 0; i < 5; i++ {
		acl, _ := entities.NewACL(fmt.Sprintf("ACL %d", i), "Test Description", resource, entities.EffectAllow, "test-user")
		repo.Save(ctx, acl)
	}

	// Test list all
	acls, err := repo.List(ctx, 0, 0)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(acls) != 5 {
		t.Errorf("Expected 5 ACLs, got %d", len(acls))
	}

	// Test with pagination
	acls, err = repo.List(ctx, 2, 2)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(acls) != 2 {
		t.Errorf("Expected 2 ACLs with pagination, got %d", len(acls))
	}
}

func TestMockACLRepository_Count(t *testing.T) {
	repo := NewMockACLRepository()
	ctx := context.Background()

	count, err := repo.Count(ctx)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if count != 0 {
		t.Errorf("Expected count 0, got %d", count)
	}

	resource := entities.Resource{
		Type:       entities.ResourceTypeServer,
		Identifier: "server-001",
	}

	acl, _ := entities.NewACL("Test ACL", "Test Description", resource, entities.EffectAllow, "test-user")
	repo.Save(ctx, acl)

	count, err = repo.Count(ctx)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if count != 1 {
		t.Errorf("Expected count 1, got %d", count)
	}
}

// Benchmark tests
func BenchmarkMockACLRepository_Save(b *testing.B) {
	repo := NewMockACLRepository()
	ctx := context.Background()

	resource := entities.Resource{
		Type:       entities.ResourceTypeServer,
		Identifier: "server-001",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		acl, _ := entities.NewACL(fmt.Sprintf("ACL %d", i), "Test Description", resource, entities.EffectAllow, "test-user")
		repo.Save(ctx, acl)
	}
}

func BenchmarkMockACLRepository_FindByID(b *testing.B) {
	repo := NewMockACLRepository()
	ctx := context.Background()

	resource := entities.Resource{
		Type:       entities.ResourceTypeServer,
		Identifier: "server-001",
	}

	// Pre-populate with ACLs
	var aclIDs []entities.ACLID
	for i := 0; i < 100; i++ {
		acl, _ := entities.NewACL(fmt.Sprintf("ACL %d", i), "Test Description", resource, entities.EffectAllow, "test-user")
		repo.Save(ctx, acl)
		aclIDs = append(aclIDs, acl.ID)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		repo.FindByID(ctx, aclIDs[i%len(aclIDs)])
	}
}

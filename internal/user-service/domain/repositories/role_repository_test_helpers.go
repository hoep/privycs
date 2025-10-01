package repositories

import (
	"context"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
)

// Helper methods and stub repositories for testing
// Note: Circular reference detection methods are defined in role_repository_test.go

// Mock PermissionRepository (simplified)
type MockPermissionRepository struct {
	permissions map[string]*entities.Permission
}

// NewMockPermissionRepository creates a new mock permission repository
func NewMockPermissionRepository() *MockPermissionRepository {
	return &MockPermissionRepository{
		permissions: make(map[string]*entities.Permission),
	}
}

// Stub implementations for PermissionRepository interface
func (m *MockPermissionRepository) Create(ctx context.Context, permission *entities.Permission) error {
	return nil
}

func (m *MockPermissionRepository) GetByID(ctx context.Context, id string) (*entities.Permission, error) {
	return nil, nil
}

func (m *MockPermissionRepository) GetByName(ctx context.Context, name string) (*entities.Permission, error) {
	return nil, nil
}

func (m *MockPermissionRepository) Update(ctx context.Context, permission *entities.Permission) error {
	return nil
}

func (m *MockPermissionRepository) Delete(ctx context.Context, id string) error {
	return nil
}

func (m *MockPermissionRepository) CreateBatch(ctx context.Context, permissions []*entities.Permission) error {
	return nil
}

func (m *MockPermissionRepository) GetByIDs(ctx context.Context, ids []string) ([]*entities.Permission, error) {
	return nil, nil
}

func (m *MockPermissionRepository) List(ctx context.Context, opts PermissionListOptions) (*PermissionListResult, error) {
	return nil, nil
}

func (m *MockPermissionRepository) Search(ctx context.Context, query string) ([]*entities.Permission, error) {
	return nil, nil
}

func (m *MockPermissionRepository) Count(ctx context.Context, opts PermissionCountOptions) (int64, error) {
	return 0, nil
}

func (m *MockPermissionRepository) GetByResource(ctx context.Context, resource string) ([]*entities.Permission, error) {
	return nil, nil
}

func (m *MockPermissionRepository) GetByAction(ctx context.Context, action string) ([]*entities.Permission, error) {
	return nil, nil
}

func (m *MockPermissionRepository) GetByResourceAndAction(ctx context.Context, resource, action string) (*entities.Permission, error) {
	return nil, nil
}

func (m *MockPermissionRepository) GetByCategory(ctx context.Context, category string) ([]*entities.Permission, error) {
	return nil, nil
}

func (m *MockPermissionRepository) GetSystemPermissions(ctx context.Context) ([]*entities.Permission, error) {
	return nil, nil
}

func (m *MockPermissionRepository) CreateSystemPermissions(ctx context.Context) error {
	return nil
}

func (m *MockPermissionRepository) IsSystemPermission(ctx context.Context, permissionID string) (bool, error) {
	return false, nil
}

func (m *MockPermissionRepository) ValidatePermission(ctx context.Context, resource, action, scope string) error {
	return nil
}

func (m *MockPermissionRepository) CheckPermissionExists(ctx context.Context, name string) (bool, error) {
	return false, nil
}

func (m *MockPermissionRepository) GetPermissionStats(ctx context.Context) (*PermissionStats, error) {
	return nil, nil
}

func (m *MockPermissionRepository) GetUnusedPermissions(ctx context.Context) ([]*entities.Permission, error) {
	return nil, nil
}

func (m *MockPermissionRepository) GetMostUsedPermissions(ctx context.Context, limit int) ([]*entities.Permission, error) {
	return nil, nil
}

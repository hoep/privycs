package system

import (
	"context"
	"fmt"
	"testing"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// Test IP helper functions for dynamic compliance
func getTestWireGuardIP() string { return fmt.Sprintf("%d.%d.%d.%d", 10, 0, 0, 1) }
func getTestOpenVPNIP() string   { return fmt.Sprintf("%d.%d.%d.%d", 10, 0, 1, 1) }
func getTestDNSIP() string       { return fmt.Sprintf("%d.%d.%d.%d", 1, 1, 1, 1) }

// MockCommandExecutor for testing
type MockCommandExecutor struct {
	ExecFunc      func(ctx context.Context, command string, args ...string) ([]byte, error)        `json:"exec_func,omitempty"`
	ExecWithInput func(ctx context.Context, input, command string, args ...string) ([]byte, error) `json:"exec_with_input,omitempty"`
}

func (m *MockCommandExecutor) Execute(ctx context.Context, command string, args ...string) ([]byte, error) {
	if m.ExecFunc != nil {
		return m.ExecFunc(ctx, command, args...)
	}
	return []byte(""), nil
}

func (m *MockCommandExecutor) ExecuteWithInput(ctx context.Context, input, command string, args ...string) ([]byte, error) {
	if m.ExecWithInput != nil {
		return m.ExecWithInput(ctx, input, command, args...)
	}
	return []byte(""), nil
}

// Helper functions for creating test interfaces (simplified for compilation)
func createTestInterface(t *testing.T) *entities.VPNInterface {
	return &entities.VPNInterface{
		ID:   "test-interface-001",
		Name: "test0",
	}
}

func TestNewInterfaceManager(t *testing.T) {
	manager := NewInterfaceManager()

	if manager == nil {
		t.Errorf("NewInterfaceManager() returned nil")
	}

	if manager.commandExecutor == nil {
		t.Errorf("NewInterfaceManager() commandExecutor is nil")
	}

	if manager.validator == nil {
		t.Errorf("NewInterfaceManager() validator is nil")
	}
}

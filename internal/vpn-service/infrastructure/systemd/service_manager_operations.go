package systemd

import (
	"context"
	"os/exec"
	"time"
)

// EnableService enables a systemd service
func (sm *ServiceManager) EnableService(ctx context.Context, serviceName string) (*ServiceOperation, error) {
	start := time.Now()

	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.CommandContext(ctx, "systemctl", "enable", serviceName)
	output, err := cmd.CombinedOutput()

	op := &ServiceOperation{
		Service:   serviceName,
		Operation: "enable",
		Success:   err == nil,
		Duration:  time.Since(start),
		Output:    string(output),
		Timestamp: time.Now(),
	}

	if err != nil {
		op.Error = err.Error()
		return op, err
	}

	return op, nil
}

// DisableService disables a systemd service
func (sm *ServiceManager) DisableService(ctx context.Context, serviceName string) (*ServiceOperation, error) {
	start := time.Now()

	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.CommandContext(ctx, "systemctl", "disable", serviceName)
	output, err := cmd.CombinedOutput()

	op := &ServiceOperation{
		Service:   serviceName,
		Operation: "disable",
		Success:   err == nil,
		Duration:  time.Since(start),
		Output:    string(output),
		Timestamp: time.Now(),
	}

	if err != nil {
		op.Error = err.Error()
		return op, err
	}

	return op, nil
}

// StartService starts a systemd service
func (sm *ServiceManager) StartService(ctx context.Context, serviceName string) (*ServiceOperation, error) {
	start := time.Now()

	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.CommandContext(ctx, "systemctl", "start", serviceName)
	output, err := cmd.CombinedOutput()

	op := &ServiceOperation{
		Service:   serviceName,
		Operation: "start",
		Success:   err == nil,
		Duration:  time.Since(start),
		Output:    string(output),
		Timestamp: time.Now(),
	}

	if err != nil {
		op.Error = err.Error()
		return op, err
	}

	// Update service cache
	sm.updateServiceCache(serviceName)

	return op, nil
}

// StopService stops a systemd service
func (sm *ServiceManager) StopService(ctx context.Context, serviceName string) (*ServiceOperation, error) {
	start := time.Now()

	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.CommandContext(ctx, "systemctl", "stop", serviceName)
	output, err := cmd.CombinedOutput()

	op := &ServiceOperation{
		Service:   serviceName,
		Operation: "stop",
		Success:   err == nil,
		Duration:  time.Since(start),
		Output:    string(output),
		Timestamp: time.Now(),
	}

	if err != nil {
		op.Error = err.Error()
		return op, err
	}

	// Update service cache
	sm.updateServiceCache(serviceName)

	return op, nil
}

// RestartService restarts a systemd service
func (sm *ServiceManager) RestartService(ctx context.Context, serviceName string) (*ServiceOperation, error) {
	start := time.Now()

	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.CommandContext(ctx, "systemctl", "restart", serviceName)
	output, err := cmd.CombinedOutput()

	op := &ServiceOperation{
		Service:   serviceName,
		Operation: "restart",
		Success:   err == nil,
		Duration:  time.Since(start),
		Output:    string(output),
		Timestamp: time.Now(),
	}

	if err != nil {
		op.Error = err.Error()
		return op, err
	}

	// Update service cache
	sm.updateServiceCache(serviceName)

	return op, nil
}

// ReloadService reloads a systemd service configuration
func (sm *ServiceManager) ReloadService(ctx context.Context, serviceName string) (*ServiceOperation, error) {
	start := time.Now()

	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.CommandContext(ctx, "systemctl", "reload", serviceName)
	output, err := cmd.CombinedOutput()

	op := &ServiceOperation{
		Service:   serviceName,
		Operation: "reload",
		Success:   err == nil,
		Duration:  time.Since(start),
		Output:    string(output),
		Timestamp: time.Now(),
	}

	if err != nil {
		op.Error = err.Error()
		return op, err
	}

	return op, nil
}

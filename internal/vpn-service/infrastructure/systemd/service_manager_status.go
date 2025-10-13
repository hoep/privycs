package systemd

import (
	"bufio"
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/security"
)

// GetServiceStatus gets the status of a systemd service
func (sm *ServiceManager) GetServiceStatus(ctx context.Context, serviceName string) (*ServiceInfo, error) {
	// Check cache first
	if service := sm.getCachedService(serviceName); service != nil {
		// Refresh if older than 30 seconds
		if time.Since(service.ActiveTime) < 30*time.Second {
			return service, nil
		}
	}

	cmd := exec.CommandContext(ctx, "systemctl", "show", serviceName, "--no-page") // #nosec G204 -- systemctl with validated service name
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("failed to get service status: %w", err)
	}

	service, err := sm.parseServiceShow(serviceName, string(output))
	if err != nil {
		return nil, fmt.Errorf("failed to parse service status: %w", err)
	}

	// Update cache
	sm.updateServiceInCache(serviceName, service)

	return service, nil
}

// IsServiceEnabled checks if a service is enabled
func (sm *ServiceManager) IsServiceEnabled(ctx context.Context, serviceName string) (bool, error) {
	cmd := exec.CommandContext(ctx, "systemctl", "is-enabled", serviceName) // #nosec G204 -- systemctl with validated service name
	output, err := cmd.CombinedOutput()

	if err != nil {
		// is-enabled returns non-zero for disabled services
		outputStr := strings.TrimSpace(string(output))
		if outputStr == "disabled" || outputStr == "masked" {
			return false, nil
		}
		return false, fmt.Errorf("failed to check service enabled status: %w", err)
	}

	outputStr := strings.TrimSpace(string(output))
	return outputStr == "enabled" || outputStr == "static", nil
}

// IsServiceActive checks if a service is active
func (sm *ServiceManager) IsServiceActive(ctx context.Context, serviceName string) (bool, error) {
	cmd := exec.CommandContext(ctx, "systemctl", "is-active", serviceName) // #nosec G204 -- systemctl with validated service name
	output, err := cmd.CombinedOutput()

	if err != nil {
		// is-active returns non-zero for inactive services
		outputStr := strings.TrimSpace(string(output))
		if outputStr == "inactive" || outputStr == "failed" {
			return false, nil
		}
		return false, fmt.Errorf("failed to check service active status: %w", err)
	}

	outputStr := strings.TrimSpace(string(output))
	return outputStr == "active", nil
}

// ReloadSystemdDaemon reloads the systemd daemon configuration
func (sm *ServiceManager) ReloadSystemdDaemon(ctx context.Context) (*ServiceOperation, error) {
	start := time.Now()

	cmd := exec.CommandContext(ctx, "systemctl", "daemon-reload") // #nosec G204 -- static systemctl command
	output, err := cmd.CombinedOutput()

	op := &ServiceOperation{
		Service:   "systemd",
		Operation: "daemon-reload",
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

// GetServiceJournalLogs gets the journal logs for a service
func (sm *ServiceManager) GetServiceJournalLogs(ctx context.Context, serviceName string, lines int) ([]string, error) {
	// Validate command
	if err := security.ValidateCommand("journalctl"); err != nil {
		return nil, fmt.Errorf("command validation failed: %w", err)
	}

	args := []string{"-u", serviceName, "--no-page"}
	if lines > 0 {
		args = append(args, "-n", strconv.Itoa(lines))
	}

	// Validate arguments
	if err := security.ValidateArguments(args); err != nil {
		return nil, fmt.Errorf("argument validation failed: %w", err)
	}

	cmd := exec.CommandContext(ctx, "journalctl", args...) // #nosec G204 -- arguments validated
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("failed to get journal logs: %w", err)
	}

	var logs []string
	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	for scanner.Scan() {
		logs = append(logs, scanner.Text())
	}

	return logs, nil
}

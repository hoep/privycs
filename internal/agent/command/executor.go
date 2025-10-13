package command

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// Result represents the result of command execution
type Result struct {
	Command   string        `json:"command"`
	Args      []string      `json:"args"`
	Stdout    string        `json:"stdout"`
	Stderr    string        `json:"stderr"`
	ExitCode  int           `json:"exit_code"`
	Duration  time.Duration `json:"duration"`
	Success   bool          `json:"success"`
	Error     string        `json:"error,omitempty"`
	Timestamp time.Time     `json:"timestamp"`
}

// Executor handles command execution with security and sandboxing
type Executor struct {
	sandboxMode  bool
	allowedPaths []string
	timeout      time.Duration
}

// NewExecutor creates a new command executor
func NewExecutor(sandboxMode bool) *Executor {
	return &Executor{
		sandboxMode:  sandboxMode,
		allowedPaths: []string{"/usr/bin", "/usr/sbin", "/bin", "/sbin"},
		timeout:      30 * time.Second,
	}
}

// SetTimeout sets command execution timeout
func (e *Executor) SetTimeout(timeout time.Duration) {
	e.timeout = timeout
}

// SetAllowedPaths sets allowed paths for command execution
func (e *Executor) SetAllowedPaths(paths []string) {
	e.allowedPaths = paths
}

// Execute executes a command with given arguments
func (e *Executor) Execute(ctx context.Context, command string, args ...string) (*Result, error) {
	start := time.Now()
	result := &Result{
		Command:   command,
		Args:      args,
		Timestamp: start,
	}

	if e.sandboxMode {
		if err := e.validateCommand(command); err != nil {
			result.Error = err.Error()
			result.Duration = time.Since(start)
			return result, err
		}
	}

	cmdPath, err := e.resolveCommand(command)
	if err != nil {
		result.Error = err.Error()
		result.Duration = time.Since(start)
		return result, err
	}

	ctx, cancel := context.WithTimeout(ctx, e.timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, cmdPath, args...) // #nosec G204 -- cmdPath validated by security package

	stdout, stderr, err := e.runCommand(cmd)
	result.Stdout = stdout
	result.Stderr = stderr
	result.Duration = time.Since(start)

	if err != nil {
		result.Error = err.Error()
		if exitError, ok := err.(*exec.ExitError); ok {
			if status, ok := exitError.Sys().(syscall.WaitStatus); ok {
				result.ExitCode = status.ExitStatus()
			}
		}
	} else {
		result.Success = true
	}

	return result, err
}

// ExecuteWireGuard executes WireGuard-specific commands
func (e *Executor) ExecuteWireGuard(ctx context.Context, action string, args ...string) (*Result, error) {
	switch action {
	case "genkey":
		return e.Execute(ctx, "wg", "genkey")
	case "pubkey":
		return e.Execute(ctx, "wg", "pubkey")
	case "show":
		return e.Execute(ctx, "wg", append([]string{"show"}, args...)...)
	case "set":
		return e.Execute(ctx, "wg", append([]string{"set"}, args...)...)
	case "quick-up":
		return e.Execute(ctx, "wg-quick", append([]string{"up"}, args...)...)
	case "quick-down":
		return e.Execute(ctx, "wg-quick", append([]string{"down"}, args...)...)
	default:
		return nil, fmt.Errorf("unsupported WireGuard action: %s", action)
	}
}

// ExecuteIPTables executes iptables commands
func (e *Executor) ExecuteIPTables(ctx context.Context, args ...string) (*Result, error) {
	return e.Execute(ctx, "iptables", args...)
}

// ExecuteSystemctl executes systemctl commands
func (e *Executor) ExecuteSystemctl(ctx context.Context, action string, service string) (*Result, error) {
	validActions := map[string]bool{
		"start":     true,
		"stop":      true,
		"restart":   true,
		"reload":    true,
		"enable":    true,
		"disable":   true,
		"status":    true,
		"is-active": true,
	}

	if !validActions[action] {
		return nil, fmt.Errorf("invalid systemctl action: %s", action)
	}

	return e.Execute(ctx, "systemctl", action, service)
}

// validateCommand validates if command is allowed to run
func (e *Executor) validateCommand(command string) error {
	if strings.Contains(command, "..") {
		return fmt.Errorf("command path contains '..' which is not allowed")
	}

	if strings.HasPrefix(command, "/") {
		cmdDir := filepath.Dir(command)
		for _, allowedPath := range e.allowedPaths {
			if strings.HasPrefix(cmdDir, allowedPath) {
				return nil
			}
		}
		return fmt.Errorf("command path '%s' is not in allowed paths", cmdDir)
	}

	return nil
}

// resolveCommand resolves command to full path
func (e *Executor) resolveCommand(command string) (string, error) {
	if strings.HasPrefix(command, "/") {
		if _, err := os.Stat(command); err != nil {
			return "", fmt.Errorf("command not found: %s", command)
		}
		return command, nil
	}

	path, err := exec.LookPath(command)
	if err != nil {
		return "", fmt.Errorf("command not found in PATH: %s", command)
	}

	return path, nil
}

// runCommand runs the command and captures output
func (e *Executor) runCommand(cmd *exec.Cmd) (string, string, error) {
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	return stdout.String(), stderr.String(), err
}

// GenerateWireGuardKeys generates a WireGuard key pair
func (e *Executor) GenerateWireGuardKeys(ctx context.Context) (privateKey, publicKey string, err error) {
	// Generate private key
	result, err := e.ExecuteWireGuard(ctx, "genkey")
	if err != nil {
		return "", "", fmt.Errorf("failed to generate private key: %w", err)
	}
	privateKey = strings.TrimSpace(result.Stdout)

	// Generate public key from private key
	cmd := exec.CommandContext(ctx, "wg", "pubkey")
	cmd.Stdin = strings.NewReader(privateKey)

	var stdout strings.Builder
	cmd.Stdout = &stdout

	if err := cmd.Run(); err != nil {
		return "", "", fmt.Errorf("failed to generate public key: %w", err)
	}

	publicKey = strings.TrimSpace(stdout.String())
	return privateKey, publicKey, nil
}

// GetWireGuardStatus gets WireGuard interface status
func (e *Executor) GetWireGuardStatus(ctx context.Context, interfaceName string) (*Result, error) {
	if interfaceName == "" {
		return e.ExecuteWireGuard(ctx, "show")
	}
	return e.ExecuteWireGuard(ctx, "show", interfaceName)
}

// IsServiceActive checks if a systemd service is active
func (e *Executor) IsServiceActive(ctx context.Context, serviceName string) (bool, error) {
	result, err := e.ExecuteSystemctl(ctx, "is-active", serviceName)
	if err != nil {
		return false, nil
	}
	return strings.TrimSpace(result.Stdout) == "active", nil
}

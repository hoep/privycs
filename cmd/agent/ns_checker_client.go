package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// NSCheckerClient manages a persistent ns-checker subprocess for zero-fork
// namespace health checks. The subprocess is the same agent binary started
// with --ns-checker flag, running as root via sudo.
type NSCheckerClient struct {
	mu      sync.Mutex
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	stdout  *bufio.Scanner
	running bool
}

var globalNSChecker *NSCheckerClient
var nsCheckerOnce sync.Once

// GetNSChecker returns the singleton NSCheckerClient, starting the subprocess if needed.
func GetNSChecker() *NSCheckerClient {
	nsCheckerOnce.Do(func() {
		globalNSChecker = &NSCheckerClient{}
		if err := globalNSChecker.start(); err != nil {
			logger.Warning("[NSChecker] Failed to start subprocess: %v (falling back to exec)", err)
		}
	})
	return globalNSChecker
}

// start launches the agent binary in --ns-checker mode via sudo.
func (c *NSCheckerClient) start() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.running {
		return nil
	}

	// Find our own binary path
	selfPath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("cannot find own binary: %w", err)
	}

	// Start ourselves with --ns-checker flag via sudo
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.Command("sudo", selfPath, "--ns-checker")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("stdin pipe: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		_ = stdin.Close()
		return fmt.Errorf("stdout pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		_ = stdin.Close()
		return fmt.Errorf("start ns-checker subprocess: %w", err)
	}

	c.cmd = cmd
	c.stdin = stdin
	c.stdout = bufio.NewScanner(stdout)
	c.stdout.Buffer(make([]byte, 0, 256*1024), 256*1024)
	c.running = true

	// Verify with PING/PONG
	if _, err := fmt.Fprintln(c.stdin, "PING"); err != nil {
		c.stopLocked()
		return fmt.Errorf("ping write failed: %w", err)
	}
	if c.stdout.Scan() {
		if strings.TrimSpace(c.stdout.Text()) == "PONG" {
			logger.Info("[NSChecker] Subprocess started (PID: %d, binary: %s)", cmd.Process.Pid, selfPath)
			return nil
		}
	}
	c.stopLocked()
	return fmt.Errorf("ping/pong handshake failed")
}

// stopLocked terminates the subprocess. Caller must hold c.mu.
func (c *NSCheckerClient) stopLocked() {
	if c.stdin != nil {
		_ = c.stdin.Close()
	}
	if c.cmd != nil && c.cmd.Process != nil {
		_ = c.cmd.Process.Kill()
		_ = c.cmd.Wait()
	}
	c.running = false
	c.cmd = nil
	c.stdin = nil
	c.stdout = nil
}

// restartLocked kills and restarts the subprocess. Caller must hold c.mu.
func (c *NSCheckerClient) restartLocked() error {
	c.stopLocked()
	// Need to temporarily release and reacquire lock since start() takes it
	c.mu.Unlock()
	err := c.start()
	c.mu.Lock()
	return err
}

// Check performs a single TCP health check inside a namespace.
// Returns (reachable, latencyMs). Falls back to exec-based check on subprocess failure.
func (c *NSCheckerClient) Check(namespace, address string, timeout time.Duration) (bool, float64) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.running {
		// Try to start, fall back if we can't
		c.mu.Unlock()
		if err := c.start(); err != nil {
			c.mu.Lock()
			return fallbackExecCheck(namespace, address, timeout)
		}
		c.mu.Lock()
		if !c.running {
			return fallbackExecCheck(namespace, address, timeout)
		}
	}

	timeoutMs := int(timeout.Milliseconds())
	line := fmt.Sprintf("CHECK %s %s %d", namespace, address, timeoutMs)

	if _, err := fmt.Fprintln(c.stdin, line); err != nil {
		logger.Warning("[NSChecker] Write failed, restarting: %v", err)
		if err := c.restartLocked(); err != nil {
			return fallbackExecCheck(namespace, address, timeout)
		}
		if _, err := fmt.Fprintln(c.stdin, line); err != nil {
			return fallbackExecCheck(namespace, address, timeout)
		}
	}

	if !c.stdout.Scan() {
		logger.Warning("[NSChecker] Read failed, restarting subprocess")
		_ = c.restartLocked()
		return fallbackExecCheck(namespace, address, timeout)
	}

	return parseNSCheckResponse(c.stdout.Text())
}

// BatchCheck performs TCP health checks for multiple namespaces in parallel.
// Returns map[namespace]latencyMs (0 = unreachable).
func (c *NSCheckerClient) BatchCheck(namespaces []string, address string, timeout time.Duration) map[string]float64 {
	if len(namespaces) == 0 {
		return nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.running {
		c.mu.Unlock()
		if err := c.start(); err != nil {
			c.mu.Lock()
			return fallbackBatchExecCheck(namespaces, address, timeout)
		}
		c.mu.Lock()
		if !c.running {
			return fallbackBatchExecCheck(namespaces, address, timeout)
		}
	}

	timeoutMs := int(timeout.Milliseconds())

	// Send BATCH header + lines
	if _, err := fmt.Fprintf(c.stdin, "BATCH %d\n", len(namespaces)); err != nil {
		logger.Warning("[NSChecker] Batch header write failed: %v", err)
		return fallbackBatchExecCheck(namespaces, address, timeout)
	}
	for _, ns := range namespaces {
		if _, err := fmt.Fprintf(c.stdin, "%s %s %d\n", ns, address, timeoutMs); err != nil {
			logger.Warning("[NSChecker] Batch line write failed: %v", err)
			return fallbackBatchExecCheck(namespaces, address, timeout)
		}
	}

	// Read RESULT lines until BATCH_DONE
	results := make(map[string]float64, len(namespaces))
	for c.stdout.Scan() {
		text := strings.TrimSpace(c.stdout.Text())
		if text == "BATCH_DONE" {
			break
		}
		fields := strings.Fields(text)
		if len(fields) >= 3 && fields[0] == "RESULT" {
			ns := fields[1]
			if fields[2] == "FAIL" {
				results[ns] = 0
			} else if latency, err := strconv.ParseFloat(fields[2], 64); err == nil {
				results[ns] = latency
			} else {
				results[ns] = 0
			}
		}
	}
	return results
}

// parseNSCheckResponse parses "OK 23.4" or "FAIL reason".
func parseNSCheckResponse(line string) (bool, float64) {
	line = strings.TrimSpace(line)
	if strings.HasPrefix(line, "OK ") {
		parts := strings.Fields(line)
		if len(parts) >= 2 {
			if latency, err := strconv.ParseFloat(parts[1], 64); err == nil {
				return true, latency
			}
		}
		return true, 0
	}
	return false, 0
}

// fallbackExecCheck uses the old exec-based approach when subprocess is unavailable.
func fallbackExecCheck(namespace, address string, timeout time.Duration) (bool, float64) {
	host := strings.Split(address, ":")[0]

	// Validate namespace and host to prevent shell injection
	if err := validateShellIdentifier(namespace); err != nil {
		return false, 0
	}
	// Host must be a valid IP or hostname (alphanumeric, dots, colons for IPv6)
	if !validHostRe.MatchString(host) {
		return false, 0
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout+time.Second)
	defer cancel()

	start := time.Now()
	// #nosec G204 -- namespace and host validated above
	cmd := exec.CommandContext(ctx, "sudo", "ip", "netns", "exec", namespace,
		"bash", "-c", fmt.Sprintf("echo -n | timeout %d openssl s_client -connect %s:443 2>/dev/null | grep -q CONNECTED",
			int(timeout.Seconds()), host))
	if err := cmd.Run(); err == nil {
		return true, float64(time.Since(start).Milliseconds())
	}
	return false, 0
}

// validHostRe matches valid hostnames and IP addresses (no shell metacharacters)
var validHostRe = regexp.MustCompile(`^[a-zA-Z0-9._:-]+$`)

// fallbackBatchExecCheck uses individual exec-based checks as fallback.
func fallbackBatchExecCheck(namespaces []string, address string, timeout time.Duration) map[string]float64 {
	results := make(map[string]float64, len(namespaces))
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 20)

	for _, ns := range namespaces {
		wg.Add(1)
		go func(namespace string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			ok, latency := fallbackExecCheck(namespace, address, timeout)
			mu.Lock()
			if ok {
				results[namespace] = latency
			} else {
				results[namespace] = 0
			}
			mu.Unlock()
		}(ns)
	}
	wg.Wait()
	return results
}

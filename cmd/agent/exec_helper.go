package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

// ============================================================================
// CENTRALIZED COMMAND EXECUTION HELPERS
// ============================================================================
//
// All system commands in the agent MUST go through these helpers.
// This ensures consistent sudo usage and provides a single audit point.
//
// Usage rules:
//   - Use execCommand() for all system commands (auto-prepends sudo)
//   - Use execCommandContext() for commands with context/timeout (auto-prepends sudo)
//   - Use writeFileWithSudo() for writing files to privileged directories
//   - Use readFileWithSudo() for reading files from privileged directories
//   - Use mkdirWithSudo() for creating directories in privileged locations
//   - Use execCommandWithoutSudo() ONLY when sudo must NOT be used
//
// IMPORTANT: Since execCommand() already prepends sudo, do NOT pass "sudo"
// as the command name. This would result in "sudo sudo ..." execution.
//   CORRECT:   execCommand("swanctl", "--load-all")     // -> sudo swanctl --load-all
//   INCORRECT: execCommand("sudo", "swanctl", "--load-all") // -> sudo sudo swanctl --load-all
// ============================================================================

// execCommand wraps exec.Command to automatically prepend sudo for all system commands.
// This function should be used instead of exec.Command directly throughout the agent.
//
// Usage:
//
//	cmd := execCommand("ip", "addr", "show")  // becomes: sudo ip addr show
//	cmd := execCommand("wg", "show")          // becomes: sudo wg show
//	cmd := execCommand("swanctl", "--load-all") // becomes: sudo swanctl --load-all
//
// execCommand is a package-level var (not a plain func) so tests can swap it
// (e.g. to return a Cmd that runs a TestHelperProcess) to exercise the ~1200
// call sites that shell out, without touching any call site. The default value
// is the real sudo-aware implementation, so runtime behavior is unchanged.
var execCommand = func(name string, args ...string) *exec.Cmd {
	// The agent may run as root OR as any sudo-capable user. When already root,
	// run the command directly -- wrapping it in sudo is unnecessary and can
	// inject sudo's own stderr (e.g. "unable to resolve host <name>") into
	// CombinedOutput(), which breaks exact-match parsers (e.g. isSuricataRunning
	// comparing against "active"). This does NOT require any specific username.
	if os.Geteuid() == 0 {
		// #nosec G204 -- command name is a constant; args are validated/internally-derived identifiers, not unsanitized end-user input
		return exec.Command(name, args...)
	}
	sudoArgs := append([]string{name}, args...)
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	return exec.Command("sudo", sudoArgs...)
}

// execCommandContext wraps exec.CommandContext to automatically prepend sudo.
// Use this instead of exec.CommandContext for commands that need a context/timeout.
//
// Usage:
//
//	cmd := execCommandContext(ctx, "ping", "-c", "1", host)  // becomes: sudo ping -c 1 host
//	cmd := execCommandContext(ctx, "wg", "show", "interfaces") // becomes: sudo wg show interfaces
var execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
	// See execCommand: skip the sudo wrapper when already root so sudo's stderr
	// cannot pollute command output, and so the agent works as root or any
	// sudo-capable user (not only as the privycs user).
	if os.Geteuid() == 0 {
		// #nosec G204 -- command name is a constant; args are validated/internally-derived identifiers, not unsanitized end-user input
		return exec.CommandContext(ctx, name, args...)
	}
	sudoArgs := append([]string{name}, args...)
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	return exec.CommandContext(ctx, "sudo", sudoArgs...)
}

// execCommandWithoutSudo is for rare cases where sudo should NOT be used.
// Use this ONLY when you explicitly need to run without elevated privileges.
var execCommandWithoutSudo = func(name string, args ...string) *exec.Cmd { //nolint:gocritic // DI seam: must stay a func literal so tests can swap it; unlambda's exec.Command reference would also drop the #nosec below
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	return exec.Command(name, args...)
}

// ============================================================================
// SUDO FILE OPERATIONS
// ============================================================================

// writeFileWithSudo writes a file to a privileged location using sudo.
// The content goes to a temp file, from there next to the target, and replaces the
// target in one step once it is on disk (see replaceFileInOneStep).
//
// Usage:
//
//	err := writeFileWithSudo("/etc/swanctl/x509ca/ca.pem", certData, 0644)
//	err := writeFileWithSudo("/etc/swanctl/private/key.pem", keyData, 0600)
var writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error {
	// Write to temp file with unpredictable name (prevents TOCTOU symlink attacks)
	tmpFileHandle, err := os.CreateTemp("", "privycs-sudo-*.tmp")
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	tmpFile := tmpFileHandle.Name()
	if _, err := tmpFileHandle.Write(data); err != nil {
		_ = tmpFileHandle.Close()
		_ = os.Remove(tmpFile)
		return fmt.Errorf("failed to write temp file: %w", err)
	}
	_ = tmpFileHandle.Close()
	// Clean up temp file on any error path
	defer func() { _ = os.Remove(tmpFile) }()

	defer lockFileWrite(path)()
	next := nextToFile(path)
	if output, err := execCommand("mv", "-f", tmpFile, next).CombinedOutput(); err != nil {
		_ = execCommand("rm", "-f", "--", next).Run()
		return fmt.Errorf("sudo mv failed: %w - %s", err, strings.TrimSpace(string(output)))
	}
	if output, err := execCommand("chmod", fmt.Sprintf("%o", perm), next).CombinedOutput(); err != nil {
		_ = execCommand("rm", "-f", "--", next).Run()
		return fmt.Errorf("sudo chmod failed: %w - %s", err, strings.TrimSpace(string(output)))
	}
	return replaceFileInOneStep(next, path)
}

// fileWriteLocks holds one lock per file.
var fileWriteLocks sync.Map

// lockFileWrite keeps two writers of the same file apart: both prepare it under
// the same name. Usage: defer lockFileWrite(path)()
func lockFileWrite(path string) func() {
	l, _ := fileWriteLocks.LoadOrStore(path, &sync.Mutex{})
	mu := l.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

// nextToFile names the new content of a file until it replaces the old one. It
// is hidden: nothing that reads a whole directory (*.conf, dnsmasq) picks it up.
func nextToFile(path string) string {
	return filepath.Join(filepath.Dir(path), "."+filepath.Base(path)+".privycs-new")
}

// replaceFileInOneStep brings next to disk and renames it over path. After a
// power loss there is either the old file or the new one, never a part of it.
// Moving a file in from /tmp does not give that: /tmp is often a file system of
// its own, and the move then is a copy.
func replaceFileInOneStep(next, path string) error {
	for _, step := range [][]string{{"sync", next}, {"mv", "-f", next, path}} {
		if output, err := execCommand(step[0], step[1:]...).CombinedOutput(); err != nil {
			_ = execCommand("rm", "-f", "--", next).Run()
			return fmt.Errorf("failed to replace %s (%s): %w - %s", path, step[0], err, strings.TrimSpace(string(output)))
		}
	}
	return nil
}

// writeRootConfigWithSudo writes a secret config file (WireGuard .conf with a
// private key) into a root-owned directory: mode 0600, owner root:root.
var writeRootConfigWithSudo = func(path string, data []byte) error {
	return writeRootFile(path, data, 0600)
}

// writeRootFile writes a file that belongs to root and replaces the old one in
// one step.
func writeRootFile(path string, data []byte, perm os.FileMode) error {
	defer lockFileWrite(path)()
	next := nextToFile(path)
	fail := func(step string, output []byte, err error) error {
		_ = execCommand("rm", "-f", "--", next).Run()
		return fmt.Errorf("failed to write %s (%s): %w - %s", path, step, err, strings.TrimSpace(string(output)))
	}
	// Create it empty with its final mode: a key is never readable to others.
	if output, err := execCommand("install", "-m", fmt.Sprintf("%o", perm), "/dev/null", next).CombinedOutput(); err != nil {
		return fail("create", output, err)
	}
	write := execCommand("tee", next)
	write.Stdin = bytes.NewReader(data)
	var stderr bytes.Buffer
	write.Stderr = &stderr // stdout repeats the content, private key included
	if err := write.Run(); err != nil {
		return fail("write", stderr.Bytes(), err)
	}
	return replaceFileInOneStep(next, path)
}

// removeFilesWithSudo is the counterpart of writeFileWithSudo: it deletes
// files in root-owned locations (/etc/wireguard, /etc/openvpn, /var/run, ...)
// with sudo rm -f. os.Remove fails there with "permission denied" when the
// agent runs as an unprivileged sudo user. Missing files are not an error.
var removeFilesWithSudo = func(paths ...string) error {
	if len(paths) == 0 {
		return nil
	}
	args := append([]string{"-f", "--"}, paths...)
	if output, err := execCommand("rm", args...).CombinedOutput(); err != nil { // #nosec G204 -- fixed command, paths are agent-built
		return fmt.Errorf("sudo rm failed: %v - %s", err, strings.TrimSpace(string(output)))
	}
	return nil
}

// readFileWithSudo reads a file from a privileged location using sudo cat.
//
// Usage:
//
//	data, err := readFileWithSudo("/etc/swanctl/private/key.pem")
var readFileWithSudo = func(path string) ([]byte, error) {
	cmd := execCommand("cat", path)
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("sudo cat %s failed: %w", path, err)
	}
	return output, nil
}

// mkdirWithSudo creates a directory (including parents) with sudo.
//
// Usage:
//
//	err := mkdirWithSudo("/etc/swanctl/x509ca", 0755)
//	err := mkdirWithSudo("/etc/swanctl/private", 0700)
var mkdirWithSudo = func(path string, perm os.FileMode) error {
	cmd := execCommand("mkdir", "-p", path)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("sudo mkdir -p %s failed: %v - %s", path, err, string(output))
	}

	cmd = execCommand("chmod", fmt.Sprintf("%o", perm), path)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("sudo chmod %s failed: %v - %s", path, err, string(output))
	}

	return nil
}

// appendFileWithSudo appends data to a file using sudo tee -a.
// This avoids shell injection by passing the path as an argument (not interpolated in a shell string).
var appendFileWithSudo = func(path string, data []byte) error {
	cmd := execCommand("tee", "-a", path)
	cmd.Stdin = strings.NewReader(string(data))
	// Discard stdout (tee echoes input to stdout)
	cmd.Stdout = nil
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("sudo tee -a %s failed: %v - %s", path, err, string(output))
	}
	return nil
}

// validateShellIdentifier validates that a string is safe for use as an identifier
// (routing table name, namespace name, etc.) — alphanumeric plus hyphens/underscores only.
var validIdentifierRe = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

func validateShellIdentifier(name string) error {
	if name == "" {
		return fmt.Errorf("identifier cannot be empty")
	}
	if len(name) > 64 {
		return fmt.Errorf("identifier too long: %s", name)
	}
	if !validIdentifierRe.MatchString(name) {
		return fmt.Errorf("invalid identifier (must be alphanumeric/hyphen/underscore): %s", name)
	}
	return nil
}

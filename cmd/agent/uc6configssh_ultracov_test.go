package main

import (
	"os/exec"
	"strings"
	"testing"
)

// ============================================================================
// Coverage for cmd/agent/config_ssh.go
//
// These SSH detection/management helpers shell out exclusively through the
// swappable package-level `execCommand` var, so they are unit-testable by
// swapping it. The file-writing setters (setSSHPortSystemd / setSSHPortLegacy)
// touch real /etc paths and are only exercised indirectly through the safe
// no-op path of setSSHPort (currentPort == newPort) to avoid mutating the host.
//
// NOTE: execCommand is a process-global var. NEVER t.Parallel(); ALWAYS restore
// via t.Cleanup.
// ============================================================================

// Uc6ConfigSshOK returns a command that exits 0 with no output.
func Uc6ConfigSshOK() *exec.Cmd { return exec.Command("true") }

// Uc6ConfigSshFail returns a command that exits non-zero.
func Uc6ConfigSshFail() *exec.Cmd { return exec.Command("false") }

// Uc6ConfigSshOut returns a command whose combined output is exactly s.
func Uc6ConfigSshOut(s string) *exec.Cmd { return exec.Command("printf", "%s", s) }

// Uc6ConfigSshSwapExec swaps execCommand with fn and restores on cleanup.
func Uc6ConfigSshSwapExec(t *testing.T, fn func(string, ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// ---------------------------------------------------------------------------
// detectSSHPortSystemd
// ---------------------------------------------------------------------------

func TestUc6ConfigSshDetectSystemd(t *testing.T) {
	cases := []struct {
		name     string
		isActive bool
		showOut  string
		showFail bool
		want     int
	}{
		{"active-ipv6-port", true, "Listen=[::]:22 (Stream)", false, 22},
		{"active-ipv4-port", true, "Listen=0.0.0.0:2222 (Stream)", false, 2222},
		{"not-active", false, "", false, 0},
		{"active-show-fails", true, "", true, 0},
		{"active-no-port-match", true, "Listen=/run/foo (Stream)", false, 0},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			Uc6ConfigSshSwapExec(t, func(name string, args ...string) *exec.Cmd {
				joined := strings.Join(args, " ")
				switch {
				case strings.Contains(joined, "is-active"):
					if tc.isActive {
						return Uc6ConfigSshOK()
					}
					return Uc6ConfigSshFail()
				case strings.Contains(joined, "show"):
					if tc.showFail {
						return Uc6ConfigSshFail()
					}
					return Uc6ConfigSshOut(tc.showOut)
				default:
					return Uc6ConfigSshFail()
				}
			})
			w := &WebSocketAgent{}
			if got := w.detectSSHPortSystemd(); got != tc.want {
				t.Fatalf("detectSSHPortSystemd()=%d want %d", got, tc.want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// detectSSHPortSocket
// ---------------------------------------------------------------------------

func TestUc6ConfigSshDetectSocket(t *testing.T) {
	const sshLine = `LISTEN 0 128 0.0.0.0:2200 0.0.0.0:* users:(("sshd",pid=1,fd=3))`
	const sshLineV6 = `LISTEN 0 128 [::]:22 [::]:* users:(("sshd",pid=1,fd=4))`

	t.Run("ss-success-ipv4", func(t *testing.T) {
		Uc6ConfigSshSwapExec(t, func(name string, args ...string) *exec.Cmd {
			if name == "ss" {
				return Uc6ConfigSshOut(sshLine)
			}
			return Uc6ConfigSshFail()
		})
		if got := (&WebSocketAgent{}).detectSSHPortSocket(); got != 2200 {
			t.Fatalf("got %d want 2200", got)
		}
	})

	t.Run("ss-fails-netstat-success", func(t *testing.T) {
		Uc6ConfigSshSwapExec(t, func(name string, args ...string) *exec.Cmd {
			switch name {
			case "ss":
				return Uc6ConfigSshFail()
			case "netstat":
				return Uc6ConfigSshOut(sshLineV6)
			}
			return Uc6ConfigSshFail()
		})
		if got := (&WebSocketAgent{}).detectSSHPortSocket(); got != 22 {
			t.Fatalf("got %d want 22", got)
		}
	})

	t.Run("both-fail", func(t *testing.T) {
		Uc6ConfigSshSwapExec(t, func(name string, args ...string) *exec.Cmd {
			return Uc6ConfigSshFail()
		})
		if got := (&WebSocketAgent{}).detectSSHPortSocket(); got != 0 {
			t.Fatalf("got %d want 0", got)
		}
	})

	t.Run("ss-success-no-sshd-line", func(t *testing.T) {
		Uc6ConfigSshSwapExec(t, func(name string, args ...string) *exec.Cmd {
			if name == "ss" {
				return Uc6ConfigSshOut("LISTEN 0 128 0.0.0.0:80 0.0.0.0:* users:((\"nginx\",pid=9))")
			}
			return Uc6ConfigSshFail()
		})
		if got := (&WebSocketAgent{}).detectSSHPortSocket(); got != 0 {
			t.Fatalf("got %d want 0", got)
		}
	})
}

// ---------------------------------------------------------------------------
// detectSSHPortConfig -- reads real /etc paths (may or may not exist); just
// exercise it and assert the contract (0 when absent, or a valid 1..65535).
// ---------------------------------------------------------------------------

func TestUc6ConfigSshDetectConfig(t *testing.T) {
	got := (&WebSocketAgent{}).detectSSHPortConfig()
	if got < 0 || got > 65535 {
		t.Fatalf("detectSSHPortConfig()=%d out of range", got)
	}
}

// ---------------------------------------------------------------------------
// isSystemdSocketSSH
// ---------------------------------------------------------------------------

func TestUc6ConfigSshIsSystemdSocket(t *testing.T) {
	t.Run("exists", func(t *testing.T) {
		Uc6ConfigSshSwapExec(t, func(name string, args ...string) *exec.Cmd {
			return Uc6ConfigSshOK()
		})
		if !(&WebSocketAgent{}).isSystemdSocketSSH() {
			t.Fatalf("expected true when systemctl cat succeeds")
		}
	})
	t.Run("missing", func(t *testing.T) {
		Uc6ConfigSshSwapExec(t, func(name string, args ...string) *exec.Cmd {
			return Uc6ConfigSshFail()
		})
		if (&WebSocketAgent{}).isSystemdSocketSSH() {
			t.Fatalf("expected false when systemctl cat fails")
		}
	})
}

// ---------------------------------------------------------------------------
// detectSSHPort (orchestrator)
// ---------------------------------------------------------------------------

func TestUc6ConfigSshDetectPort(t *testing.T) {
	t.Run("via-systemd", func(t *testing.T) {
		Uc6ConfigSshSwapExec(t, func(name string, args ...string) *exec.Cmd {
			joined := strings.Join(args, " ")
			switch {
			case strings.Contains(joined, "is-active"):
				return Uc6ConfigSshOK()
			case strings.Contains(joined, "show"):
				return Uc6ConfigSshOut("Listen=0.0.0.0:2022 (Stream)")
			}
			return Uc6ConfigSshFail()
		})
		if got := (&WebSocketAgent{}).detectSSHPort(); got != 2022 {
			t.Fatalf("got %d want 2022", got)
		}
	})

	t.Run("fallback-to-socket", func(t *testing.T) {
		Uc6ConfigSshSwapExec(t, func(name string, args ...string) *exec.Cmd {
			// systemd path fails (is-active false), socket path succeeds.
			if name == "ss" {
				return Uc6ConfigSshOut(`LISTEN 0 128 0.0.0.0:2244 0.0.0.0:* users:(("sshd",pid=1))`)
			}
			return Uc6ConfigSshFail()
		})
		if got := (&WebSocketAgent{}).detectSSHPort(); got != 2244 {
			t.Fatalf("got %d want 2244", got)
		}
	})

	t.Run("fallback-default-or-config", func(t *testing.T) {
		// All exec paths fail; detection falls through to sshd_config parsing
		// and ultimately the hardcoded default (22). Result is always > 0.
		Uc6ConfigSshSwapExec(t, func(name string, args ...string) *exec.Cmd {
			return Uc6ConfigSshFail()
		})
		if got := (&WebSocketAgent{}).detectSSHPort(); got <= 0 {
			t.Fatalf("expected positive port, got %d", got)
		}
	})
}

// ---------------------------------------------------------------------------
// setSSHPort -- validation + no-op branches (avoids the file-mutating setters).
// ---------------------------------------------------------------------------

func TestUc6ConfigSshSetPortInvalid(t *testing.T) {
	w := &WebSocketAgent{}
	if err := w.setSSHPort(0); err == nil {
		t.Fatalf("expected error for port 0")
	}
	if err := w.setSSHPort(70000); err == nil {
		t.Fatalf("expected error for port 70000")
	}
}

func TestUc6ConfigSshSetPortNoChange(t *testing.T) {
	// detectSSHPort resolves to 22 via systemd; setting to 22 is a no-op and
	// must return nil without touching any files or the isSystemdSocketSSH path.
	Uc6ConfigSshSwapExec(t, func(name string, args ...string) *exec.Cmd {
		joined := strings.Join(args, " ")
		switch {
		case strings.Contains(joined, "is-active"):
			return Uc6ConfigSshOK()
		case strings.Contains(joined, "show"):
			return Uc6ConfigSshOut("Listen=[::]:22 (Stream)")
		}
		return Uc6ConfigSshFail()
	})
	if err := (&WebSocketAgent{}).setSSHPort(22); err != nil {
		t.Fatalf("expected no-op success, got %v", err)
	}
}

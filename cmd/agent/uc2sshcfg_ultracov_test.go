package main

import (
	"os/exec"
	"testing"
)

// ----------------------------------------------------------------------------
// Test helpers: canned *exec.Cmd producers for the swappable execCommand var.
// ----------------------------------------------------------------------------

// Uc2SshCfgOKCmd returns a command that exits 0 with no output (Run() -> nil).
func Uc2SshCfgOKCmd() *exec.Cmd { return exec.Command("true") }

// Uc2SshCfgFailCmd returns a command that exits non-zero (Run()/*Output -> err).
func Uc2SshCfgFailCmd() *exec.Cmd { return exec.Command("false") }

// Uc2SshCfgOutCmd returns a command whose stdout is exactly s (exit 0).
func Uc2SshCfgOutCmd(s string) *exec.Cmd { return exec.Command("printf", "%s", s) }

// Uc2SshCfgSwapExec swaps execCommand for dispatch and restores it on cleanup.
func Uc2SshCfgSwapExec(t *testing.T, dispatch func(name string, args ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = dispatch
}

// ----------------------------------------------------------------------------
// detectSSHPortSystemd
// ----------------------------------------------------------------------------

func TestUc2SshCfgDetectSystemdSuccess(t *testing.T) {
	Uc2SshCfgSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if len(args) >= 1 && args[0] == "is-active" {
			return Uc2SshCfgOKCmd()
		}
		if len(args) >= 1 && args[0] == "show" {
			return Uc2SshCfgOutCmd("Listen=[::]:2222 (Stream)\n")
		}
		return Uc2SshCfgFailCmd()
	})

	w := &WebSocketAgent{}
	if got := w.detectSSHPortSystemd(); got != 2222 {
		t.Fatalf("detectSSHPortSystemd = %d, want 2222", got)
	}
}

func TestUc2SshCfgDetectSystemdIPv4Listen(t *testing.T) {
	Uc2SshCfgSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if len(args) >= 1 && args[0] == "is-active" {
			return Uc2SshCfgOKCmd()
		}
		if len(args) >= 1 && args[0] == "show" {
			return Uc2SshCfgOutCmd("Listen=0.0.0.0:2020 (Stream)\n")
		}
		return Uc2SshCfgFailCmd()
	})

	w := &WebSocketAgent{}
	if got := w.detectSSHPortSystemd(); got != 2020 {
		t.Fatalf("detectSSHPortSystemd = %d, want 2020", got)
	}
}

func TestUc2SshCfgDetectSystemdInactive(t *testing.T) {
	// is-active fails -> not using socket activation -> 0.
	Uc2SshCfgSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc2SshCfgFailCmd()
	})

	w := &WebSocketAgent{}
	if got := w.detectSSHPortSystemd(); got != 0 {
		t.Fatalf("detectSSHPortSystemd = %d, want 0", got)
	}
}

func TestUc2SshCfgDetectSystemdShowFails(t *testing.T) {
	// is-active ok, but show command fails -> 0.
	Uc2SshCfgSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if len(args) >= 1 && args[0] == "is-active" {
			return Uc2SshCfgOKCmd()
		}
		return Uc2SshCfgFailCmd()
	})

	w := &WebSocketAgent{}
	if got := w.detectSSHPortSystemd(); got != 0 {
		t.Fatalf("detectSSHPortSystemd = %d, want 0", got)
	}
}

func TestUc2SshCfgDetectSystemdNoPortInOutput(t *testing.T) {
	// is-active ok, show returns text with no port -> 0.
	Uc2SshCfgSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if len(args) >= 1 && args[0] == "is-active" {
			return Uc2SshCfgOKCmd()
		}
		if len(args) >= 1 && args[0] == "show" {
			return Uc2SshCfgOutCmd("Listen=/run/something (Stream)\n")
		}
		return Uc2SshCfgFailCmd()
	})

	w := &WebSocketAgent{}
	if got := w.detectSSHPortSystemd(); got != 0 {
		t.Fatalf("detectSSHPortSystemd = %d, want 0", got)
	}
}

// ----------------------------------------------------------------------------
// detectSSHPortSocket
// ----------------------------------------------------------------------------

func TestUc2SshCfgDetectSocketSS(t *testing.T) {
	// ss succeeds and returns an sshd listen line.
	ssOut := "State  Recv-Q Send-Q Local Address:Port Peer Address:Port Process\n" +
		"LISTEN 0      128    0.0.0.0:2200      0.0.0.0:*         users:((\"sshd\",pid=123,fd=3))\n"
	Uc2SshCfgSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "ss" {
			return Uc2SshCfgOutCmd(ssOut)
		}
		return Uc2SshCfgFailCmd()
	})

	w := &WebSocketAgent{}
	if got := w.detectSSHPortSocket(); got != 2200 {
		t.Fatalf("detectSSHPortSocket = %d, want 2200", got)
	}
}

func TestUc2SshCfgDetectSocketIPv6(t *testing.T) {
	ssOut := "LISTEN 0 128 [::]:2222 [::]:* users:((\"sshd\",pid=99,fd=4))\n"
	Uc2SshCfgSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "ss" {
			return Uc2SshCfgOutCmd(ssOut)
		}
		return Uc2SshCfgFailCmd()
	})

	w := &WebSocketAgent{}
	if got := w.detectSSHPortSocket(); got != 2222 {
		t.Fatalf("detectSSHPortSocket = %d, want 2222", got)
	}
}

func TestUc2SshCfgDetectSocketNetstatFallback(t *testing.T) {
	// ss fails -> fall back to netstat which returns an sshd line.
	nsOut := "tcp 0 0 0.0.0.0:2244 0.0.0.0:* LISTEN 555/sshd\n"
	Uc2SshCfgSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "netstat" {
			return Uc2SshCfgOutCmd(nsOut)
		}
		// ss (and anything else) fails.
		return Uc2SshCfgFailCmd()
	})

	w := &WebSocketAgent{}
	if got := w.detectSSHPortSocket(); got != 2244 {
		t.Fatalf("detectSSHPortSocket = %d, want 2244", got)
	}
}

func TestUc2SshCfgDetectSocketBothFail(t *testing.T) {
	// ss and netstat both fail -> 0.
	Uc2SshCfgSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc2SshCfgFailCmd()
	})

	w := &WebSocketAgent{}
	if got := w.detectSSHPortSocket(); got != 0 {
		t.Fatalf("detectSSHPortSocket = %d, want 0", got)
	}
}

func TestUc2SshCfgDetectSocketNoSSHLine(t *testing.T) {
	// ss succeeds but no sshd line present -> 0.
	Uc2SshCfgSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "ss" {
			return Uc2SshCfgOutCmd("LISTEN 0 128 0.0.0.0:5432 0.0.0.0:* users:((\"postgres\"))\n")
		}
		return Uc2SshCfgFailCmd()
	})

	w := &WebSocketAgent{}
	if got := w.detectSSHPortSocket(); got != 0 {
		t.Fatalf("detectSSHPortSocket = %d, want 0", got)
	}
}

// ----------------------------------------------------------------------------
// isSystemdSocketSSH
// ----------------------------------------------------------------------------

func TestUc2SshCfgIsSystemdSocketTrue(t *testing.T) {
	Uc2SshCfgSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc2SshCfgOKCmd()
	})

	w := &WebSocketAgent{}
	if !w.isSystemdSocketSSH() {
		t.Fatal("isSystemdSocketSSH = false, want true")
	}
}

func TestUc2SshCfgIsSystemdSocketFalse(t *testing.T) {
	Uc2SshCfgSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc2SshCfgFailCmd()
	})

	w := &WebSocketAgent{}
	if w.isSystemdSocketSSH() {
		t.Fatal("isSystemdSocketSSH = true, want false")
	}
}

// ----------------------------------------------------------------------------
// detectSSHPort (orchestrator, systemd branch)
// ----------------------------------------------------------------------------

func TestUc2SshCfgDetectSSHPortViaSystemd(t *testing.T) {
	Uc2SshCfgSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if len(args) >= 1 && args[0] == "is-active" {
			return Uc2SshCfgOKCmd()
		}
		if len(args) >= 1 && args[0] == "show" {
			return Uc2SshCfgOutCmd("Listen=[::]:2277 (Stream)\n")
		}
		return Uc2SshCfgFailCmd()
	})

	w := &WebSocketAgent{}
	if got := w.detectSSHPort(); got != 2277 {
		t.Fatalf("detectSSHPort = %d, want 2277", got)
	}
}

func TestUc2SshCfgDetectSSHPortViaSocket(t *testing.T) {
	// systemd path yields nothing (is-active fails), socket path yields a port.
	ssOut := "LISTEN 0 128 0.0.0.0:2299 0.0.0.0:* users:((\"sshd\",pid=1,fd=3))\n"
	Uc2SshCfgSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "ss" {
			return Uc2SshCfgOutCmd(ssOut)
		}
		return Uc2SshCfgFailCmd()
	})

	w := &WebSocketAgent{}
	if got := w.detectSSHPort(); got != 2299 {
		t.Fatalf("detectSSHPort = %d, want 2299", got)
	}
}

// ----------------------------------------------------------------------------
// setSSHPort (validation + no-change short circuits, no /etc writes)
// ----------------------------------------------------------------------------

func TestUc2SshCfgSetSSHPortInvalidLow(t *testing.T) {
	w := &WebSocketAgent{}
	if err := w.setSSHPort(0); err == nil {
		t.Fatal("setSSHPort(0) error = nil, want error")
	}
}

func TestUc2SshCfgSetSSHPortInvalidHigh(t *testing.T) {
	w := &WebSocketAgent{}
	if err := w.setSSHPort(70000); err == nil {
		t.Fatal("setSSHPort(70000) error = nil, want error")
	}
}

func TestUc2SshCfgSetSSHPortNoChange(t *testing.T) {
	// detectSSHPort resolves to 2222 (systemd), and we request 2222 -> no-op nil,
	// so no privileged file writes are attempted.
	Uc2SshCfgSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if len(args) >= 1 && args[0] == "is-active" {
			return Uc2SshCfgOKCmd()
		}
		if len(args) >= 1 && args[0] == "show" {
			return Uc2SshCfgOutCmd("Listen=[::]:2222 (Stream)\n")
		}
		return Uc2SshCfgFailCmd()
	})

	w := &WebSocketAgent{}
	if err := w.setSSHPort(2222); err != nil {
		t.Fatalf("setSSHPort(2222) error = %v, want nil (no change)", err)
	}
}

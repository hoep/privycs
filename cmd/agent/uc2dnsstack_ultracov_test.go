package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// ============================================================================
// uc2dnsstack_ultracov_test.go
//
// Coverage for cmd/agent/dns_stack_deploy.go achieved by swapping the now
// package-level exec/file primitives (execCommand, writeFileWithSudo,
// mkdirWithSudo) with canned stubs. All identifiers are prefixed "Uc2DnsStack"
// to stay collision-free with other *_ultracov_test.go files.
//
// NOTE: none of these tests call t.Parallel() because they mutate global vars.
// Every swap is restored via t.Cleanup.
// ============================================================================

// uc2DnsStackTrue returns a *exec.Cmd that runs successfully (exit 0, no output).
func uc2DnsStackTrue() *exec.Cmd { return exec.Command("true") }

// uc2DnsStackFalse returns a *exec.Cmd that exits non-zero.
func uc2DnsStackFalse() *exec.Cmd { return exec.Command("false") }

// uc2DnsStackPrintf returns a *exec.Cmd whose stdout is exactly s (no newline).
func uc2DnsStackPrintf(s string) *exec.Cmd { return exec.Command("printf", "%s", s) }

// uc2DnsStackResult type-asserts a CommandResult.Result to its map form.
func uc2DnsStackResult(t *testing.T, res *CommandResult) map[string]interface{} {
	t.Helper()
	m, ok := res.Result.(map[string]interface{})
	if !ok {
		t.Fatalf("expected Result to be a map, got %T", res.Result)
	}
	return m
}

// uc2DnsStackSwapExec swaps the package-level execCommand var and registers a
// cleanup to restore it.
func uc2DnsStackSwapExec(t *testing.T, fn func(string, ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// ----------------------------------------------------------------------------
// binaryOnPath
// ----------------------------------------------------------------------------

func TestUc2DnsStackBinaryOnPath(t *testing.T) {
	// Success: `which` exits 0.
	uc2DnsStackSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name != "which" {
			t.Fatalf("expected which, got %s", name)
		}
		return uc2DnsStackTrue()
	})
	if !binaryOnPath("dnsmasq") {
		t.Fatalf("binaryOnPath should be true when which exits 0")
	}

	// Failure: `which` exits non-zero.
	uc2DnsStackSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc2DnsStackFalse()
	})
	if binaryOnPath("dnsmasq") {
		t.Fatalf("binaryOnPath should be false when which exits non-zero")
	}
}

// ----------------------------------------------------------------------------
// isSystemServiceActive
// ----------------------------------------------------------------------------

func TestUc2DnsStackIsSystemServiceActive(t *testing.T) {
	// "active" output -> true.
	uc2DnsStackSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc2DnsStackPrintf("active\n")
	})
	if !isSystemServiceActive("coredns") {
		t.Fatalf("expected active service to report true")
	}

	// Non-"active" output -> false.
	uc2DnsStackSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc2DnsStackPrintf("inactive\n")
	})
	if isSystemServiceActive("coredns") {
		t.Fatalf("expected inactive service to report false")
	}

	// Command error (non-zero exit) -> false.
	uc2DnsStackSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc2DnsStackFalse()
	})
	if isSystemServiceActive("coredns") {
		t.Fatalf("expected errored is-active to report false")
	}
}

// ----------------------------------------------------------------------------
// isDnsmasqPresent
// ----------------------------------------------------------------------------

func TestUc2DnsStackIsDnsmasqPresent(t *testing.T) {
	uc2DnsStackSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc2DnsStackTrue()
	})
	if !isDnsmasqPresent() {
		t.Fatalf("expected dnsmasq present")
	}

	uc2DnsStackSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc2DnsStackFalse()
	})
	if isDnsmasqPresent() {
		t.Fatalf("expected dnsmasq absent")
	}
}

// ----------------------------------------------------------------------------
// isCoreDNSPresent
// ----------------------------------------------------------------------------

func TestUc2DnsStackIsCoreDNSPresent(t *testing.T) {
	// Binary resolvable via which AND service active -> true.
	uc2DnsStackSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "systemctl" && len(args) >= 1 && args[0] == "is-active" {
			return uc2DnsStackPrintf("active")
		}
		// which coredns -> success
		return uc2DnsStackTrue()
	})
	if !isCoreDNSPresent() {
		t.Fatalf("expected coredns present when binary resolvable and service active")
	}

	// Service inactive -> false (regardless of binary presence).
	uc2DnsStackSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "systemctl" && len(args) >= 1 && args[0] == "is-active" {
			return uc2DnsStackPrintf("inactive")
		}
		return uc2DnsStackTrue()
	})
	if isCoreDNSPresent() {
		t.Fatalf("expected coredns absent when service inactive")
	}

	// Binary NOT on PATH and stat miss -> false without even checking service.
	// (Only reachable when coreDNSBinaryPath does not exist on the host.)
	if _, statErr := os.Stat(coreDNSBinaryPath); statErr != nil {
		uc2DnsStackSwapExec(t, func(name string, args ...string) *exec.Cmd {
			if name == "which" {
				return uc2DnsStackFalse()
			}
			return uc2DnsStackTrue()
		})
		if isCoreDNSPresent() {
			t.Fatalf("expected coredns absent when binary not found")
		}
	}
}

// ----------------------------------------------------------------------------
// detectDnsmasqInstallCommand
// ----------------------------------------------------------------------------

func TestUc2DnsStackDetectDnsmasqInstallCommand(t *testing.T) {
	// whichOnly returns a swap that reports success only for `which <target>`.
	whichOnly := func(target string) func(string, ...string) *exec.Cmd {
		return func(name string, args ...string) *exec.Cmd {
			if name == "which" && len(args) == 1 && args[0] == target {
				return uc2DnsStackTrue()
			}
			if name == "which" {
				return uc2DnsStackFalse()
			}
			return uc2DnsStackTrue()
		}
	}

	cases := []struct {
		bin      string
		wantMgr  string
		wantHead string // first install arg
	}{
		{"apt-get", "apt-get", "install"},
		{"dnf", "dnf", "install"},
		{"yum", "yum", "install"},
		{"zypper", "zypper", "--non-interactive"},
		{"pacman", "pacman", "-S"},
		{"apk", "apk", "add"},
	}
	for _, c := range cases {
		uc2DnsStackSwapExec(t, whichOnly(c.bin))
		mgr, args := detectDnsmasqInstallCommand()
		if mgr != c.wantMgr {
			t.Fatalf("for %s: expected mgr %q, got %q", c.bin, c.wantMgr, mgr)
		}
		if len(args) == 0 || args[0] != c.wantHead {
			t.Fatalf("for %s: expected first arg %q, got %v", c.bin, c.wantHead, args)
		}
		if args[len(args)-1] != "dnsmasq" {
			t.Fatalf("for %s: expected package dnsmasq, got %v", c.bin, args)
		}
	}

	// No supported package manager -> ("", nil).
	uc2DnsStackSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc2DnsStackFalse()
	})
	mgr, args := detectDnsmasqInstallCommand()
	if mgr != "" || args != nil {
		t.Fatalf("expected empty mgr with no package manager, got %q / %v", mgr, args)
	}
}

// ----------------------------------------------------------------------------
// ensureDnsmasqInstalled
// ----------------------------------------------------------------------------

func TestUc2DnsStackEnsureDnsmasqInstalledAlreadyPresent(t *testing.T) {
	// dnsmasq already present -> nil, package manager untouched.
	uc2DnsStackSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "which" && len(args) == 1 && args[0] == "dnsmasq" {
			return uc2DnsStackTrue()
		}
		if name != "which" {
			t.Fatalf("package manager should not be invoked, saw %s", name)
		}
		return uc2DnsStackTrue()
	})
	if err := ensureDnsmasqInstalled(); err != nil {
		t.Fatalf("expected nil when dnsmasq already present, got %v", err)
	}
}

func TestUc2DnsStackEnsureDnsmasqInstalledNoPackageManager(t *testing.T) {
	// Not present + no package manager -> descriptive error.
	uc2DnsStackSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc2DnsStackFalse()
	})
	err := ensureDnsmasqInstalled()
	if err == nil || !strings.Contains(err.Error(), "no supported package manager") {
		t.Fatalf("expected no-package-manager error, got %v", err)
	}
}

func TestUc2DnsStackEnsureDnsmasqInstalledSuccess(t *testing.T) {
	// Not present initially; apt-get available; install succeeds; then present.
	dnsmasqChecks := 0
	uc2DnsStackSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "which" && len(args) == 1 && args[0] == "dnsmasq" {
			dnsmasqChecks++
			if dnsmasqChecks == 1 {
				return uc2DnsStackFalse() // absent before install
			}
			return uc2DnsStackTrue() // present after install
		}
		if name == "which" && len(args) == 1 && args[0] == "apt-get" {
			return uc2DnsStackTrue()
		}
		if name == "which" {
			return uc2DnsStackFalse()
		}
		// the actual `apt-get install ...` command
		return uc2DnsStackTrue()
	})
	if err := ensureDnsmasqInstalled(); err != nil {
		t.Fatalf("expected successful install, got %v", err)
	}
}

func TestUc2DnsStackEnsureDnsmasqInstalledInstallFails(t *testing.T) {
	// apt-get present but the install command exits non-zero.
	uc2DnsStackSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "which" && len(args) == 1 && args[0] == "dnsmasq" {
			return uc2DnsStackFalse()
		}
		if name == "which" && len(args) == 1 && args[0] == "apt-get" {
			return uc2DnsStackTrue()
		}
		if name == "which" {
			return uc2DnsStackFalse()
		}
		return uc2DnsStackFalse() // install fails
	})
	err := ensureDnsmasqInstalled()
	if err == nil || !strings.Contains(err.Error(), "install dnsmasq failed") {
		t.Fatalf("expected install-failed error, got %v", err)
	}
}

func TestUc2DnsStackEnsureDnsmasqInstalledSuccessButStillAbsent(t *testing.T) {
	// Install reports success but the binary never appears -> post-check error.
	uc2DnsStackSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "which" && len(args) == 1 && args[0] == "dnsmasq" {
			return uc2DnsStackFalse() // never present
		}
		if name == "which" && len(args) == 1 && args[0] == "apt-get" {
			return uc2DnsStackTrue()
		}
		if name == "which" {
			return uc2DnsStackFalse()
		}
		return uc2DnsStackTrue() // install "succeeds"
	})
	err := ensureDnsmasqInstalled()
	if err == nil || !strings.Contains(err.Error(), "binary still not found") {
		t.Fatalf("expected binary-still-not-found error, got %v", err)
	}
}

// ----------------------------------------------------------------------------
// coreDNSArch
// ----------------------------------------------------------------------------

func TestUc2DnsStackCoreDNSArch(t *testing.T) {
	arch, err := coreDNSArch()
	switch runtime.GOARCH {
	case "amd64", "arm64":
		if err != nil {
			t.Fatalf("expected supported arch, got err %v", err)
		}
		if arch != runtime.GOARCH {
			t.Fatalf("expected arch %q, got %q", runtime.GOARCH, arch)
		}
	default:
		if err == nil {
			t.Fatalf("expected error for unsupported arch %q", runtime.GOARCH)
		}
	}
}

// ----------------------------------------------------------------------------
// downloadAndInstallCoreDNSBinary
// ----------------------------------------------------------------------------

// uc2DnsStackFakeTarball makes a stubbed curl write a fake tarball to its -o
// path and pins that file's sha256 for amd64, so the digest check passes.
func uc2DnsStackFakeTarball(t *testing.T) func(args []string) {
	t.Helper()
	const content = "fake-coredns-tarball"
	sum := sha256.Sum256([]byte(content))
	orig := coreDNSTarballSHA256["amd64"]
	coreDNSTarballSHA256["amd64"] = hex.EncodeToString(sum[:])
	t.Cleanup(func() { coreDNSTarballSHA256["amd64"] = orig })
	return func(args []string) {
		for i, a := range args {
			if a == "-o" && i+1 < len(args) {
				_ = os.WriteFile(args[i+1], []byte(content), 0o600)
			}
		}
	}
}

func TestUc2DnsStackDownloadAndInstallCoreDNSBinarySuccess(t *testing.T) {
	// curl succeeds; tar "extracts" the coredns binary into -C dir; install succeeds.
	writeTarball := uc2DnsStackFakeTarball(t)
	uc2DnsStackSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch name {
		case "curl":
			writeTarball(args)
			return uc2DnsStackTrue()
		case "tar":
			for i, a := range args {
				if a == "-C" && i+1 < len(args) {
					_ = os.WriteFile(filepath.Join(args[i+1], "coredns"), []byte("bin"), 0755)
				}
			}
			return uc2DnsStackTrue()
		case "install":
			return uc2DnsStackTrue()
		}
		return uc2DnsStackTrue()
	})
	if err := downloadAndInstallCoreDNSBinary("amd64"); err != nil {
		t.Fatalf("expected successful download+install, got %v", err)
	}
}

func TestUc2DnsStackDownloadAndInstallCoreDNSBinaryDownloadFails(t *testing.T) {
	uc2DnsStackSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "curl" {
			return uc2DnsStackFalse()
		}
		return uc2DnsStackTrue()
	})
	err := downloadAndInstallCoreDNSBinary("amd64")
	if err == nil || !strings.Contains(err.Error(), "failed to download CoreDNS") {
		t.Fatalf("expected download error, got %v", err)
	}
}

func TestUc2DnsStackDownloadAndInstallCoreDNSBinaryMissingBinary(t *testing.T) {
	// tar succeeds but produces no coredns binary -> stat miss.
	writeTarball := uc2DnsStackFakeTarball(t)
	uc2DnsStackSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "curl" {
			writeTarball(args)
		}
		return uc2DnsStackTrue()
	})
	err := downloadAndInstallCoreDNSBinary("amd64")
	if err == nil || !strings.Contains(err.Error(), "did not contain expected") {
		t.Fatalf("expected missing-binary error, got %v", err)
	}
}

// A download whose sha256 is not the pinned one is refused before extracting.
func TestUc2DnsStackDownloadAndInstallCoreDNSBinaryDigestMismatch(t *testing.T) {
	uc2DnsStackSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "curl" {
			for i, a := range args {
				if a == "-o" && i+1 < len(args) {
					_ = os.WriteFile(args[i+1], []byte("tampered"), 0o600)
				}
			}
		}
		if name == "tar" {
			t.Error("tar must not run for a tarball with the wrong digest")
		}
		return uc2DnsStackTrue()
	})
	err := downloadAndInstallCoreDNSBinary("amd64")
	if err == nil || !strings.Contains(err.Error(), "sha256 mismatch") {
		t.Fatalf("expected digest error, got %v", err)
	}
}

func TestUc2DnsStackDownloadAndInstallCoreDNSBinaryExtractFails(t *testing.T) {
	writeTarball := uc2DnsStackFakeTarball(t)
	uc2DnsStackSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "curl" {
			writeTarball(args)
		}
		if name == "tar" {
			return uc2DnsStackFalse()
		}
		return uc2DnsStackTrue()
	})
	err := downloadAndInstallCoreDNSBinary("amd64")
	if err == nil || !strings.Contains(err.Error(), "failed to extract CoreDNS") {
		t.Fatalf("expected extract error, got %v", err)
	}
}

// ----------------------------------------------------------------------------
// installCoreDNSServiceUnit
// ----------------------------------------------------------------------------

func TestUc2DnsStackInstallCoreDNSServiceUnit(t *testing.T) {
	// Success: file write + daemon-reload both succeed.
	origWrite := writeFileWithSudo
	t.Cleanup(func() { writeFileWithSudo = origWrite })

	var wrotePath string
	var wroteBody string
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error {
		wrotePath = path
		wroteBody = string(data)
		return nil
	}
	uc2DnsStackSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc2DnsStackTrue()
	})
	if err := installCoreDNSServiceUnit(); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if wrotePath != coreDNSServiceUnitPath {
		t.Fatalf("expected unit written to %s, got %s", coreDNSServiceUnitPath, wrotePath)
	}
	if !strings.Contains(wroteBody, coreDNSBinaryPath) || !strings.Contains(wroteBody, coreDNSCorefilePath) {
		t.Fatalf("unit body missing binary/Corefile references: %s", wroteBody)
	}
	// CAP_DAC_READ_SEARCH must stay in the unit: without it, bounded-root CoreDNS
	// cannot read the 640 coredns-owned DoT private key and crash-loops the moment
	// DoT is enabled. Pin it so it is not "cleaned up" as a stray capability.
	if !strings.Contains(wroteBody, "CAP_DAC_READ_SEARCH") {
		t.Fatalf("unit body must grant CAP_DAC_READ_SEARCH so CoreDNS can read the DoT key: %s", wroteBody)
	}
	// Without a start limit systemd keeps trying until the overlay interfaces named
	// in the Corefile exist; with one, CoreDNS stayed down after a reboot.
	if !strings.Contains(wroteBody, "StartLimitIntervalSec=0") {
		t.Fatalf("systemd must not give up on CoreDNS at boot: %s", wroteBody)
	}

	// Failure: writeFileWithSudo errors.
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error {
		return os.ErrPermission
	}
	if err := installCoreDNSServiceUnit(); err == nil {
		t.Fatalf("expected error when unit write fails")
	}

	// Failure: daemon-reload exits non-zero.
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error { return nil }
	uc2DnsStackSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc2DnsStackFalse()
	})
	err := installCoreDNSServiceUnit()
	if err == nil || !strings.Contains(err.Error(), "daemon-reload failed") {
		t.Fatalf("expected daemon-reload error, got %v", err)
	}
}

// ----------------------------------------------------------------------------
// startCoreDNSService
// ----------------------------------------------------------------------------

func TestUc2DnsStackStartCoreDNSService(t *testing.T) {
	// enable + start both succeed.
	uc2DnsStackSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc2DnsStackTrue()
	})
	if err := startCoreDNSService(); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}

	// enable warns (non-zero) but start still succeeds -> nil.
	uc2DnsStackSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "systemctl" && len(args) >= 1 && args[0] == "enable" {
			return uc2DnsStackFalse()
		}
		return uc2DnsStackTrue()
	})
	if err := startCoreDNSService(); err != nil {
		t.Fatalf("expected nil when only enable warns, got %v", err)
	}

	// start fails -> error.
	uc2DnsStackSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "systemctl" && len(args) >= 1 && args[0] == "start" {
			return uc2DnsStackFalse()
		}
		return uc2DnsStackTrue()
	})
	err := startCoreDNSService()
	if err == nil || !strings.Contains(err.Error(), "start coredns failed") {
		t.Fatalf("expected start-failed error, got %v", err)
	}
}

// ----------------------------------------------------------------------------
// ensureCoreDNSInstalled
// ----------------------------------------------------------------------------

func TestUc2DnsStackEnsureCoreDNSInstalledAlreadyPresent(t *testing.T) {
	// isCoreDNSPresent() true (which coredns + service active) -> immediate nil.
	uc2DnsStackSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "systemctl" && len(args) >= 1 && args[0] == "is-active" {
			return uc2DnsStackPrintf("active")
		}
		return uc2DnsStackTrue()
	})
	if err := ensureCoreDNSInstalled(); err != nil {
		t.Fatalf("expected nil when coredns already present, got %v", err)
	}
}

func TestUc2DnsStackEnsureCoreDNSInstalledFullInstall(t *testing.T) {
	// Not present -> download + service unit + start. All primitives stubbed.
	origWrite := writeFileWithSudo
	origMkdir := mkdirWithSudo
	t.Cleanup(func() {
		writeFileWithSudo = origWrite
		mkdirWithSudo = origMkdir
	})
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error { return nil }
	mkdirWithSudo = func(path string, perm os.FileMode) error { return nil }

	writeTarball := uc2DnsStackFakeTarball(t)
	uc2DnsStackSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "systemctl" && len(args) >= 1 && args[0] == "is-active" {
			return uc2DnsStackPrintf("inactive") // force isCoreDNSPresent() false
		}
		if name == "curl" {
			writeTarball(args)
		}
		if name == "tar" {
			for i, a := range args {
				if a == "-C" && i+1 < len(args) {
					_ = os.WriteFile(filepath.Join(args[i+1], "coredns"), []byte("bin"), 0755)
				}
			}
			return uc2DnsStackTrue()
		}
		return uc2DnsStackTrue()
	})
	if err := ensureCoreDNSInstalled(); err != nil {
		t.Fatalf("expected successful full install, got %v", err)
	}
}

func TestUc2DnsStackEnsureCoreDNSInstalledDownloadFails(t *testing.T) {
	// Not present + curl download fails -> error propagated.
	// Only meaningful when the real binary path is absent (so download runs).
	if _, statErr := os.Stat(coreDNSBinaryPath); statErr == nil {
		t.Skipf("%s exists on host; download path not exercised", coreDNSBinaryPath)
	}
	uc2DnsStackSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "systemctl" && len(args) >= 1 && args[0] == "is-active" {
			return uc2DnsStackPrintf("inactive")
		}
		if name == "curl" {
			return uc2DnsStackFalse()
		}
		return uc2DnsStackTrue()
	})
	err := ensureCoreDNSInstalled()
	if err == nil || !strings.Contains(err.Error(), "failed to download CoreDNS") {
		t.Fatalf("expected download error, got %v", err)
	}
}

// ----------------------------------------------------------------------------
// deployDNSStack (handler)
// ----------------------------------------------------------------------------

func TestUc2DnsStackDeployDNSStackDnsmasqAlreadyNoCoreDNS(t *testing.T) {
	// dnsmasq present, install_coredns=false, coredns service inactive.
	uc2DnsStackSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "systemctl" && len(args) >= 1 && args[0] == "is-active" {
			return uc2DnsStackPrintf("inactive")
		}
		// which / iptables checks / firewall rule adds all succeed.
		return uc2DnsStackTrue()
	})

	w := &WebSocketAgent{}
	res := w.deployDNSStack(map[string]interface{}{"install_coredns": false})
	if res == nil || !res.Success {
		t.Fatalf("expected success result, got %+v", res)
	}
	r := uc2DnsStackResult(t, res)
	if r["dnsmasq"] != "already_present" {
		t.Fatalf("expected dnsmasq already_present, got %v", r["dnsmasq"])
	}
	if r["coredns"] != "skipped" {
		t.Fatalf("expected coredns skipped, got %v", r["coredns"])
	}
	if r["dns_firewall"] != "applied" {
		t.Fatalf("expected dns_firewall applied, got %v", r["dns_firewall"])
	}
	if r["dns_routing_capable"] != true {
		t.Fatalf("expected dns_routing_capable true, got %v", r["dns_routing_capable"])
	}
	if r["coredns_installed"] != false {
		t.Fatalf("expected coredns_installed false, got %v", r["coredns_installed"])
	}
}

func TestUc2DnsStackDeployDNSStackDnsmasqFails(t *testing.T) {
	// dnsmasq absent + no package manager -> failure, no firewall applied.
	uc2DnsStackSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "systemctl" && len(args) >= 1 && args[0] == "is-active" {
			return uc2DnsStackPrintf("inactive")
		}
		if name == "which" {
			return uc2DnsStackFalse()
		}
		return uc2DnsStackTrue()
	})

	w := &WebSocketAgent{}
	res := w.deployDNSStack(map[string]interface{}{"install_coredns": false})
	if res == nil || res.Success {
		t.Fatalf("expected failure result, got %+v", res)
	}
	r := uc2DnsStackResult(t, res)
	if r["dnsmasq"] != "failed" {
		t.Fatalf("expected dnsmasq failed, got %v", r["dnsmasq"])
	}
	if _, ok := r["dnsmasq_error"]; !ok {
		t.Fatalf("expected dnsmasq_error to be set")
	}
	if _, ok := r["dns_firewall"]; ok {
		t.Fatalf("expected no dns_firewall key when dnsmasq absent")
	}
	if r["dns_routing_capable"] != false {
		t.Fatalf("expected dns_routing_capable false, got %v", r["dns_routing_capable"])
	}
}

func TestUc2DnsStackDeployDNSStackCoreDNSAlreadyPresent(t *testing.T) {
	// dnsmasq present + install_coredns=true + coredns already active.
	uc2DnsStackSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "systemctl" && len(args) >= 1 && args[0] == "is-active" {
			return uc2DnsStackPrintf("active")
		}
		return uc2DnsStackTrue()
	})

	w := &WebSocketAgent{}
	res := w.deployDNSStack(map[string]interface{}{"install_coredns": true})
	if res == nil || !res.Success {
		t.Fatalf("expected success result, got %+v", res)
	}
	r := uc2DnsStackResult(t, res)
	if r["dnsmasq"] != "already_present" {
		t.Fatalf("expected dnsmasq already_present, got %v", r["dnsmasq"])
	}
	if r["coredns"] != "already_present" {
		t.Fatalf("expected coredns already_present, got %v", r["coredns"])
	}
	if r["coredns_installed"] != true {
		t.Fatalf("expected coredns_installed true, got %v", r["coredns_installed"])
	}
}

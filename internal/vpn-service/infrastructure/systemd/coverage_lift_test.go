package systemd

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// shortCtx returns a short-lived context for exec-based operations so a failing
// systemctl call cannot hang the test suite.
func shortCtx(t *testing.T) (context.Context, context.CancelFunc) {
	t.Helper()
	return context.WithTimeout(context.Background(), 5*time.Second)
}

// assertOpShape verifies the invariant fields of a ServiceOperation result.
// On a non-root / sandboxed test host the underlying systemctl call fails, so
// Success must be false and Error non-empty; if it unexpectedly succeeds we only
// require the bookkeeping fields to be coherent.
func assertOpShape(t *testing.T, op *ServiceOperation, service, operation string) {
	t.Helper()
	if op == nil {
		t.Fatalf("operation %q returned nil ServiceOperation", operation)
	}
	if op.Service != service {
		t.Errorf("Service = %q, want %q", op.Service, service)
	}
	if op.Operation != operation {
		t.Errorf("Operation = %q, want %q", op.Operation, operation)
	}
	if op.Timestamp.IsZero() {
		t.Error("Timestamp should be set")
	}
	if op.Success && op.Error != "" {
		t.Errorf("Success=true but Error is non-empty: %q", op.Error)
	}
	if !op.Success && op.Error == "" {
		t.Error("Success=false but Error is empty")
	}
}

// TestServiceOperationsErrorBranches drives the operation methods that were
// previously uncovered. Against a non-existent unit on an unprivileged host
// systemctl returns a non-zero exit, exercising the error branch of each method.
func TestServiceOperationsErrorBranches(t *testing.T) {
	sm := NewServiceManager()
	const unit = "privycs-nonexistent-unit-coverage-test.service"

	cases := []struct {
		name      string
		operation string
		call      func(ctx context.Context) (*ServiceOperation, error)
	}{
		{"Enable", "enable", func(ctx context.Context) (*ServiceOperation, error) { return sm.EnableService(ctx, unit) }},
		{"Disable", "disable", func(ctx context.Context) (*ServiceOperation, error) { return sm.DisableService(ctx, unit) }},
		{"Start", "start", func(ctx context.Context) (*ServiceOperation, error) { return sm.StartService(ctx, unit) }},
		{"Stop", "stop", func(ctx context.Context) (*ServiceOperation, error) { return sm.StopService(ctx, unit) }},
		{"Restart", "restart", func(ctx context.Context) (*ServiceOperation, error) { return sm.RestartService(ctx, unit) }},
		{"Reload", "reload", func(ctx context.Context) (*ServiceOperation, error) { return sm.ReloadService(ctx, unit) }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := shortCtx(t)
			defer cancel()

			op, err := tc.call(ctx)
			assertOpShape(t, op, unit, tc.operation)

			// On the typical sandboxed test host the call fails; when it does,
			// the returned error must mirror op.Error.
			if err != nil {
				if op.Success {
					t.Error("err != nil but op.Success == true")
				}
				if op.Error != err.Error() {
					t.Errorf("op.Error = %q, want %q", op.Error, err.Error())
				}
			}
		})
	}
}

// TestGetServiceJournalLogsValidation covers the validation branch of
// GetServiceJournalLogs. The "journalctl" binary is not in the command
// whitelist of pkg/security, so ValidateCommand rejects it up front and the
// method returns a "command validation failed" error before any exec. The lines
// argument still exercises the two arg-build branches (with and without "-n").
func TestGetServiceJournalLogsValidation(t *testing.T) {
	sm := NewServiceManager()

	cases := []struct {
		name  string
		svc   string
		lines int
	}{
		{"NoLineLimit", "privycs-nonexistent-unit.service", 0},
		{"WithLineLimit", "privycs-nonexistent-unit.service", 10},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := shortCtx(t)
			defer cancel()

			logs, err := sm.GetServiceJournalLogs(ctx, tc.svc, tc.lines)
			if err == nil {
				t.Fatal("expected command validation error (journalctl not whitelisted)")
			}
			if !strings.Contains(err.Error(), "command validation failed") {
				t.Errorf("error = %q, want it to mention command validation", err.Error())
			}
			if logs != nil {
				t.Errorf("logs should be nil on validation failure, got %v", logs)
			}
		})
	}
}

// TestGetInterfaceLogsValidation covers GetInterfaceLogs, which composes the
// wg-quick@ unit name and delegates to GetServiceJournalLogs.
func TestGetInterfaceLogsValidation(t *testing.T) {
	wg := NewWireGuardIntegration(t.TempDir())

	ctx, cancel := shortCtx(t)
	defer cancel()

	// Valid interface name -> valid unit name -> passes validation, hits exec.
	logs, err := wg.GetInterfaceLogs(ctx, "wg0", 3)
	if err != nil && logs != nil {
		t.Errorf("on error logs should be nil, got %v", logs)
	}
}

// TestGetServiceManager covers the trivial accessor and verifies it returns the
// same instance held by the integration.
func TestGetServiceManager(t *testing.T) {
	wg := NewWireGuardIntegration(t.TempDir())
	sm := wg.GetServiceManager()
	if sm == nil {
		t.Fatal("GetServiceManager returned nil")
	}
	if sm != wg.serviceManager {
		t.Error("GetServiceManager did not return the integration's own service manager")
	}
	// Calling twice yields the same pointer (no fresh allocation).
	if wg.GetServiceManager() != sm {
		t.Error("GetServiceManager returned a different instance on second call")
	}
}

// TestCreateWireGuardServiceOverrideNilConfigDefault exercises the nil-config
// default branch of CreateWireGuardServiceOverride. The function writes under
// /etc/systemd/system which is not writable in the test sandbox, so it returns
// a mkdir error; the important coverage is the default-config construction path
// taken before the write.
func TestCreateWireGuardServiceOverrideNilConfigDefault(t *testing.T) {
	sm := NewServiceManager()

	err := sm.CreateWireGuardServiceOverride("wgcov0", nil)
	// On an unprivileged host the /etc/systemd/system mkdir fails; if the host
	// happens to allow it, the call succeeds. Both are acceptable; we only
	// require that a failure surfaces a descriptive error.
	if err != nil {
		if !strings.Contains(err.Error(), "override") {
			t.Errorf("error = %q, want it to mention the override step", err.Error())
		}
	} else {
		// Best-effort cleanup if the write unexpectedly succeeded.
		_ = sm.RemoveWireGuardServiceOverride("wgcov0")
	}
}

// TestRemoveWireGuardServiceOverrideNonExistent covers the IsNotExist branch of
// RemoveWireGuardServiceOverride. RemoveAll on a non-existent directory returns
// nil, so the method must report success.
func TestRemoveWireGuardServiceOverrideNonExistent(t *testing.T) {
	sm := NewServiceManager()
	if err := sm.RemoveWireGuardServiceOverride("definitely-absent-iface-xyz"); err != nil {
		t.Errorf("removing a non-existent override should be a no-op, got %v", err)
	}
}

// TestUpdateInterfaceConfigNoRestart covers UpdateInterfaceConfig in the
// restart=false path using an isolated config directory, asserting the file is
// written verbatim.
func TestUpdateInterfaceConfigNoRestart(t *testing.T) {
	dir := t.TempDir()
	wg := NewWireGuardIntegration(dir)

	ctx, cancel := shortCtx(t)
	defer cancel()

	const content = "[Interface]\nPrivateKey = test\nAddress = 10.0.0.1/24\n"
	if err := wg.UpdateInterfaceConfig(ctx, "wg9", content, false); err != nil {
		t.Fatalf("UpdateInterfaceConfig(restart=false) error: %v", err)
	}

	written, err := os.ReadFile(filepath.Join(dir, "wg9.conf"))
	if err != nil {
		t.Fatalf("config file was not written: %v", err)
	}
	if string(written) != content {
		t.Errorf("written config = %q, want %q", string(written), content)
	}
}

// TestDeployInterfaceInvalidName covers the early invalid-interface-name guard
// in DeployInterface (validation failure before any filesystem or systemd work).
func TestDeployInterfaceInvalidName(t *testing.T) {
	wg := NewWireGuardIntegration(t.TempDir())

	ctx, cancel := shortCtx(t)
	defer cancel()

	dep, err := wg.DeployInterface(ctx, "bad name with spaces", "[Interface]\n", nil)
	if err == nil {
		t.Fatal("expected error for invalid interface name")
	}
	if dep == nil {
		t.Fatal("deployment result should be non-nil even on validation failure")
	}
	if dep.Success {
		t.Error("Success should be false for invalid interface name")
	}
	if dep.ErrorMessage != "invalid interface name" {
		t.Errorf("ErrorMessage = %q, want %q", dep.ErrorMessage, "invalid interface name")
	}
	if dep.EndTime.IsZero() {
		t.Error("EndTime should be set on early return")
	}
	if dep.EndTime.Before(dep.StartTime) {
		t.Error("EndTime should not precede StartTime")
	}
}

// TestEnableDisableWireGuardInterfaceEmptyName covers the empty-name guards in
// the WireGuard enable/disable helpers (pure validation, no exec).
func TestEnableDisableWireGuardInterfaceEmptyName(t *testing.T) {
	sm := NewServiceManager()

	ctx, cancel := shortCtx(t)
	defer cancel()

	t.Run("Enable", func(t *testing.T) {
		op, err := sm.EnableWireGuardInterface(ctx, "")
		if err == nil {
			t.Fatal("expected error for empty interface name")
		}
		if op != nil {
			t.Errorf("op should be nil on empty-name guard, got %v", op)
		}
	})

	t.Run("Disable", func(t *testing.T) {
		op, err := sm.DisableWireGuardInterface(ctx, "")
		if err == nil {
			t.Fatal("expected error for empty interface name")
		}
		if op != nil {
			t.Errorf("op should be nil on empty-name guard, got %v", op)
		}
	})
}

// TestUndeployInterface drives UndeployInterface end-to-end against an isolated
// config directory. The systemctl/daemon-reload steps fail on an unprivileged
// host (logged as warnings, swallowed by design), but the config-file removal
// and the overall Success=true bookkeeping are deterministic.
func TestUndeployInterface(t *testing.T) {
	t.Run("ConfigFilePresent", func(t *testing.T) {
		dir := t.TempDir()
		wg := NewWireGuardIntegration(dir)
		cfg := filepath.Join(dir, "wgU0.conf")
		if err := os.WriteFile(cfg, []byte("[Interface]\nPrivateKey = x\n"), 0o600); err != nil {
			t.Fatalf("seed config: %v", err)
		}

		ctx, cancel := shortCtx(t)
		defer cancel()

		dep, err := wg.UndeployInterface(ctx, "wgU0")
		if err != nil {
			t.Fatalf("UndeployInterface error: %v", err)
		}
		if dep == nil || !dep.Success {
			t.Fatalf("expected Success=true deployment, got %+v", dep)
		}
		if dep.ConfigPath != cfg {
			t.Errorf("ConfigPath = %q, want %q", dep.ConfigPath, cfg)
		}
		if _, statErr := os.Stat(cfg); !os.IsNotExist(statErr) {
			t.Error("config file should have been removed")
		}
		if dep.EndTime.IsZero() {
			t.Error("EndTime should be set")
		}
	})

	t.Run("ConfigFileAbsent", func(t *testing.T) {
		dir := t.TempDir()
		wg := NewWireGuardIntegration(dir)

		ctx, cancel := shortCtx(t)
		defer cancel()

		// No config file present -> os.Remove returns IsNotExist, which the
		// method tolerates; Success must still be true.
		dep, err := wg.UndeployInterface(ctx, "neverDeployed")
		if err != nil {
			t.Fatalf("UndeployInterface error: %v", err)
		}
		if dep == nil || !dep.Success {
			t.Fatalf("expected Success=true deployment, got %+v", dep)
		}
	})
}

// TestListAllInterfaceServicesWithConfigFiles covers the "config files without a
// matching service" branch of ListAllInterfaceServices by seeding the isolated
// config directory with a .conf file. systemctl list-units yields no real
// wg-quick units on the test host, so the seeded file drives the fallback loop.
func TestListAllInterfaceServicesWithConfigFiles(t *testing.T) {
	dir := t.TempDir()
	wg := NewWireGuardIntegration(dir)
	if err := os.WriteFile(filepath.Join(dir, "wgL0.conf"), []byte("[Interface]\nPrivateKey = x\n"), 0o600); err != nil {
		t.Fatalf("seed config: %v", err)
	}

	ctx, cancel := shortCtx(t)
	defer cancel()

	statuses, err := wg.ListAllInterfaceServices(ctx)
	if err != nil {
		t.Fatalf("ListAllInterfaceServices error: %v", err)
	}

	// The seeded config should surface as an interface entry. Each returned
	// status must carry the interface name it was derived from.
	found := false
	for _, s := range statuses {
		if s == nil {
			t.Fatal("nil status in result slice")
		}
		if s.InterfaceName == "wgL0" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected interface wgL0 from seeded config, got %d statuses", len(statuses))
	}
}

// TestEnableDisableWireGuardInterfaceValidName covers the non-empty-name path of
// the WireGuard enable/disable helpers. On an unprivileged host the underlying
// systemctl enable/start fails, so EnableWireGuardInterface returns its
// enable-failure branch; DisableWireGuardInterface tolerates a failed stop and
// proceeds to disable.
func TestEnableDisableWireGuardInterfaceValidName(t *testing.T) {
	sm := NewServiceManager()

	ctx, cancel := shortCtx(t)
	defer cancel()

	t.Run("Enable", func(t *testing.T) {
		op, err := sm.EnableWireGuardInterface(ctx, "wgE0")
		// We don't require failure (a root host could succeed); we require a
		// coherent result shape addressing the wg-quick@ unit.
		if op == nil {
			t.Fatal("EnableWireGuardInterface returned nil op")
		}
		if !strings.Contains(op.Service, "wg-quick@wgE0") {
			t.Errorf("Service = %q, want it to reference wg-quick@wgE0", op.Service)
		}
		if err != nil && op.Success {
			t.Error("op.Success must be false when err != nil")
		}
	})

	t.Run("Disable", func(t *testing.T) {
		op, err := sm.DisableWireGuardInterface(ctx, "wgE0")
		if op == nil {
			t.Fatal("DisableWireGuardInterface returned nil op")
		}
		if !strings.Contains(op.Service, "wg-quick@wgE0") {
			t.Errorf("Service = %q, want it to reference wg-quick@wgE0", op.Service)
		}
		if err != nil && op.Success {
			t.Error("op.Success must be false when err != nil")
		}
	})
}

// TestReloadSystemdDaemonResultShape covers ReloadSystemdDaemon, ensuring the
// returned operation is well-formed regardless of host privileges.
func TestReloadSystemdDaemonResultShape(t *testing.T) {
	sm := NewServiceManager()

	ctx, cancel := shortCtx(t)
	defer cancel()

	op, err := sm.ReloadSystemdDaemon(ctx)
	if op == nil {
		t.Fatal("ReloadSystemdDaemon returned nil operation")
	}
	if op.Service != "systemd" {
		t.Errorf("Service = %q, want %q", op.Service, "systemd")
	}
	if op.Operation != "daemon-reload" {
		t.Errorf("Operation = %q, want %q", op.Operation, "daemon-reload")
	}
	if op.Timestamp.IsZero() {
		t.Error("Timestamp should be set")
	}
	if err != nil && op.Success {
		t.Error("op.Success must be false when err != nil")
	}
}

package main

import (
	"os"
	"os/exec"
	"testing"
	"time"
)

// =============================================================================
// Coverage for cmd/agent/suricata_tuning_manager.go
//
// Pure functions (parseCpuList) are exercised directly. Exec/file-backed
// functions are exercised by swapping the package-level `execCommand` seam.
// Process-global swaps => never t.Parallel(); always restore via t.Cleanup.
// =============================================================================

// Uc10SuriTuneSwapExec swaps the package-level execCommand var, returning a
// restore that is also registered with t.Cleanup.
func Uc10SuriTuneSwapExec(t *testing.T, fn func(name string, args ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// ---------------------------------------------------------------------------
// parseCpuList — pure, no swaps needed
// ---------------------------------------------------------------------------

func TestUc10SuriTuneParseCpuList(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want int
	}{
		{"empty", "", 0},
		{"single", "0", 1},
		{"list", "0,3,7,8", 4},
		{"singleRange", "0-15", 16},
		{"multiRange", "0-2,5-7", 6},
		{"rangeSameLoHi", "3-3", 1},
		{"mixed", "0-1,4,6-6", 4},
		{"trailingEmptyParts", "0-2,,3", 4},
		{"whitespacePadded", " 0-2 , 4 ", 4},
		{"reversedRangeIgnored", "5-2", 0},
		{"nonNumericIgnored", "abc", 0},
		{"partialGarbage", "0-2,foo,5", 4},
		{"leadingComma", ",0,1", 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := parseCpuList(tc.in); got != tc.want {
				t.Fatalf("parseCpuList(%q) = %d, want %d", tc.in, got, tc.want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// DetectEffectiveCores — reads cgroup files, falls back to runtime.NumCPU().
// Whatever the host looks like, the result must be a sane positive count.
// ---------------------------------------------------------------------------

func TestUc10SuriTuneDetectEffectiveCores(t *testing.T) {
	got := DetectEffectiveCores()
	if got < 1 {
		t.Fatalf("DetectEffectiveCores() = %d, want >= 1", got)
	}
}

// ---------------------------------------------------------------------------
// SuricataTuningCapabilityCheck
// ---------------------------------------------------------------------------

func TestUc10SuriTuneCapabilityCheckDisabledByEnv(t *testing.T) {
	t.Setenv(suricataAutoTuneEnvVar, "1")
	if err := SuricataTuningCapabilityCheck(); err == nil {
		t.Fatalf("expected error when %s=1", suricataAutoTuneEnvVar)
	}
}

func TestUc10SuriTuneCapabilityCheckUnitPresent(t *testing.T) {
	t.Setenv(suricataAutoTuneEnvVar, "0")
	if _, err := os.Stat(suricataConfigPath); err != nil {
		t.Skipf("suricata.yaml not present on host (%v); stat branch would short-circuit", err)
	}
	// systemctl output contains the unit name -> capability granted.
	Uc10SuriTuneSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return exec.Command("printf", "%s", "suricata.service enabled enabled")
	})
	if err := SuricataTuningCapabilityCheck(); err != nil {
		t.Fatalf("expected nil (unit present), got %v", err)
	}
}

func TestUc10SuriTuneCapabilityCheckUnitMissing(t *testing.T) {
	t.Setenv(suricataAutoTuneEnvVar, "0")
	if _, err := os.Stat(suricataConfigPath); err != nil {
		t.Skipf("suricata.yaml not present on host (%v); stat branch would short-circuit", err)
	}
	// systemctl reports nothing -> capability denied.
	Uc10SuriTuneSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return exec.Command("printf", "%s", "")
	})
	if err := SuricataTuningCapabilityCheck(); err == nil {
		t.Fatalf("expected error when unit not listed")
	}
}

func TestUc10SuriTuneCapabilityCheckExecError(t *testing.T) {
	t.Setenv(suricataAutoTuneEnvVar, "0")
	if _, err := os.Stat(suricataConfigPath); err != nil {
		t.Skipf("suricata.yaml not present on host (%v); stat branch would short-circuit", err)
	}
	// Command exits non-zero -> capability denied via the err branch.
	Uc10SuriTuneSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	})
	if err := SuricataTuningCapabilityCheck(); err == nil {
		t.Fatalf("expected error when systemctl exits non-zero")
	}
}

// ---------------------------------------------------------------------------
// waitForSuricataActive
// ---------------------------------------------------------------------------

func TestUc10SuriTuneWaitForActiveSuccess(t *testing.T) {
	Uc10SuriTuneSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return exec.Command("printf", "%s", "active\n")
	})
	if err := waitForSuricataActive(2 * time.Second); err != nil {
		t.Fatalf("expected nil when is-active reports active, got %v", err)
	}
}

func TestUc10SuriTuneWaitForActiveTimeout(t *testing.T) {
	Uc10SuriTuneSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	})
	// Tiny timeout: deadline already passed -> immediate error, no sleeping.
	if err := waitForSuricataActive(time.Millisecond); err == nil {
		t.Fatalf("expected timeout error, got nil")
	}
}

// ---------------------------------------------------------------------------
// pruneOldSuricataTuningBackups — exercises the ReadDir + filter + threshold
// path. execCommand is swapped to a harmless no-op so no real `rm` runs even
// if the host happens to carry stray backups.
// ---------------------------------------------------------------------------

func TestUc10SuriTunePruneBackupsNoPanic(t *testing.T) {
	Uc10SuriTuneSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return exec.Command("true")
	})
	// Must not panic regardless of whether /etc/suricata exists.
	pruneOldSuricataTuningBackups()
}

// ---------------------------------------------------------------------------
// ApplySuricataTuning
// ---------------------------------------------------------------------------

// Capability miss => silent skip returning (nil, nil).
func TestUc10SuriTuneApplyCapabilityMissSilentSkip(t *testing.T) {
	t.Setenv(suricataAutoTuneEnvVar, "1")
	res, err := ApplySuricataTuning(SuricataTuningConfigAgent{Enabled: true})
	if err != nil {
		t.Fatalf("expected nil error on capability miss, got %v", err)
	}
	if res != nil {
		t.Fatalf("expected nil result on capability miss, got %+v", res)
	}
}

// Capability granted but tuning disabled => NoChange, no file writes.
func TestUc10SuriTuneApplyDisabledNoChange(t *testing.T) {
	t.Setenv(suricataAutoTuneEnvVar, "0")
	if _, err := os.Stat(suricataConfigPath); err != nil {
		t.Skipf("suricata.yaml not present on host (%v); capability check would short-circuit", err)
	}
	Uc10SuriTuneSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return exec.Command("printf", "%s", "suricata.service enabled enabled")
	})
	res, err := ApplySuricataTuning(SuricataTuningConfigAgent{Enabled: false})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if res == nil || !res.NoChange {
		t.Fatalf("expected NoChange result, got %+v", res)
	}
}

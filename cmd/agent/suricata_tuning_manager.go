package main

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// =============================================================================
// SURICATA TUNING MANAGER (agent-side, separate from HOME_NET manager)
// =============================================================================
// Responsibilities:
//   1. Detect whether Suricata is present on this host (capability gate)
//   2. Detect effective CPU count from cgroup cpuset (LXC-aware)
//   3. Read /etc/suricata/suricata.yaml, edit threads/ring-size/block-size
//   4. Validate with `suricata -T`
//   5. Restart suricata.service (worker count needs full restart)
//   6. Report applied state + backup path back to gateway
//
// The HOME_NET manager (cmd/agent/suricata_config_manager.go) handles a
// different concern and reuses `suricataConfigPath`. We reuse the same
// constant here.

const (
	suricataServiceUnitName  = "suricata.service"
	suricataAutoTuneEnvVar   = "PRIVYCS_DISABLE_SURICATA_AUTOTUNE"
	suricataTuningBackupTag  = ".privycs-tuning.bak"
	suricataTuningMaxBackups = 5
)

// SuricataAutoTuneResult is returned by ApplySuricataTuning, ack'd to gateway.
type SuricataAutoTuneResult struct {
	NoChange       bool
	AppliedThreads int
	DetectedCores  int
	BackupFile     string
}

// SuricataTuningConfigAgent mirrors the Gateway's SuricataTuningConfig
// for use on the agent side.
type SuricataTuningConfigAgent struct {
	Enabled         bool   `json:"enabled"`
	AutoDetectCores bool   `json:"auto_detect_cores"`
	Threads         int    `json:"threads"`
	RingSize        int    `json:"ring_size"`
	BlockSize       int    `json:"block_size"`
	ClusterType     string `json:"cluster_type"`
	Version         int    `json:"version"`
}

// SuricataTuningCapabilityCheck returns nil if this agent should manage
// Suricata tuning, otherwise an error explaining why it should not.
// Callers should treat any non-nil return as "skip silently".
func SuricataTuningCapabilityCheck() error {
	if os.Getenv(suricataAutoTuneEnvVar) == "1" {
		return fmt.Errorf("disabled by env var %s", suricataAutoTuneEnvVar)
	}
	if _, err := os.Stat(suricataConfigPath); err != nil {
		return fmt.Errorf("suricata.yaml not present at %s", suricataConfigPath)
	}
	out, err := execCommand("systemctl", "list-unit-files", suricataServiceUnitName, "--no-legend", "--no-pager").CombinedOutput()
	if err != nil || !strings.Contains(string(out), "suricata.service") {
		return fmt.Errorf("suricata.service systemd unit not found")
	}
	return nil
}

// DetectEffectiveCores returns the number of CPUs this agent can actually use.
// Three-tier fallback: cgroup v2 → cgroup v1 → runtime.NumCPU().
func DetectEffectiveCores() int {
	if data, err := os.ReadFile("/sys/fs/cgroup/cpuset.cpus.effective"); err == nil {
		if n := parseCpuList(strings.TrimSpace(string(data))); n > 0 {
			return n
		}
	}
	if data, err := os.ReadFile("/sys/fs/cgroup/cpuset/cpuset.cpus"); err == nil {
		if n := parseCpuList(strings.TrimSpace(string(data))); n > 0 {
			return n
		}
	}
	return runtime.NumCPU()
}

// parseCpuList counts CPUs in a list like "0-2,5-7" or "0,3,7,8" or "0-15".
func parseCpuList(s string) int {
	if s == "" {
		return 0
	}
	count := 0
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if dash := strings.Index(part, "-"); dash >= 0 {
			lo, err1 := strconv.Atoi(part[:dash])
			hi, err2 := strconv.Atoi(part[dash+1:])
			if err1 == nil && err2 == nil && hi >= lo {
				count += hi - lo + 1
			}
		} else {
			if _, err := strconv.Atoi(part); err == nil {
				count++
			}
		}
	}
	return count
}

// ApplySuricataTuning executes the full apply flow.
// Returns nil result on capability miss (silent skip), error on hard failure.
func ApplySuricataTuning(desired SuricataTuningConfigAgent) (*SuricataAutoTuneResult, error) {
	if err := SuricataTuningCapabilityCheck(); err != nil {
		logger.Debug("Suricata tuning skipped: %v", err)
		return nil, nil
	}

	if !desired.Enabled {
		logger.Info("Suricata tuning disabled in config — leaving suricata.yaml untouched")
		return &SuricataAutoTuneResult{NoChange: true}, nil
	}

	cores := DetectEffectiveCores()
	threads := desired.Threads
	if desired.AutoDetectCores || threads < 1 {
		threads = cores
	}
	if threads < 1 {
		threads = 1
	}

	params := SuricataTuningParams{
		Threads:   threads,
		RingSize:  desired.RingSize,
		BlockSize: desired.BlockSize,
	}

	current, err := os.ReadFile(suricataConfigPath)
	if err != nil {
		return nil, fmt.Errorf("read suricata.yaml: %w", err)
	}

	// Idempotency: parse current and compare
	currentParams := ParseCurrentTuningFromYAML(string(current))
	if currentParams.Threads == params.Threads &&
		currentParams.RingSize == params.RingSize &&
		currentParams.BlockSize == params.BlockSize {
		logger.Info("Suricata tuning already matches desired (threads=%d, ring=%d, block=%d) — no-op",
			params.Threads, params.RingSize, params.BlockSize)
		return &SuricataAutoTuneResult{
			NoChange:       true,
			AppliedThreads: params.Threads,
			DetectedCores:  cores,
		}, nil
	}

	newContent, changed, err := ApplyTuningToYAML(string(current), params)
	if err != nil {
		return nil, fmt.Errorf("edit yaml: %w", err)
	}
	if !changed {
		return &SuricataAutoTuneResult{
			NoChange:       true,
			AppliedThreads: params.Threads,
			DetectedCores:  cores,
		}, nil
	}

	// Backup before overwrite
	backupPath := fmt.Sprintf("%s%s-%s", suricataConfigPath, suricataTuningBackupTag, time.Now().UTC().Format("20060102-150405"))
	if err := writeFileWithSudo(backupPath, current, 0o644); err != nil {
		return nil, fmt.Errorf("backup current yaml: %w", err)
	}
	pruneOldSuricataTuningBackups()

	// Write new YAML
	if err := writeFileWithSudo(suricataConfigPath, []byte(newContent), 0o644); err != nil {
		return nil, fmt.Errorf("write new yaml: %w", err)
	}

	// Validate via suricata -T (full config load + rule parse, no run)
	out, err := execCommand("suricata", "-T", "-c", suricataConfigPath).CombinedOutput()
	if err != nil {
		logger.Error("suricata -T failed: %v\nOutput: %s", err, string(out))
		if restoreErr := writeFileWithSudo(suricataConfigPath, current, 0o644); restoreErr != nil {
			logger.Error("Rollback also failed: %v", restoreErr)
		}
		return nil, fmt.Errorf("suricata -T validation failed: %v", err)
	}

	logger.Info("Restarting suricata.service for tuning apply (threads %d→%d, ring %d→%d, block %d→%d)",
		currentParams.Threads, params.Threads,
		currentParams.RingSize, params.RingSize,
		currentParams.BlockSize, params.BlockSize)

	if restartOut, restartErr := execCommand("systemctl", "restart", suricataServiceUnitName).CombinedOutput(); restartErr != nil {
		logger.Error("systemctl restart suricata failed: %v\nOutput: %s", restartErr, string(restartOut))
		_ = writeFileWithSudo(suricataConfigPath, current, 0o644)
		return nil, fmt.Errorf("systemctl restart failed: %v", restartErr)
	}

	if err := waitForSuricataActive(30 * time.Second); err != nil {
		logger.Warning("Suricata did not become active within 30s: %v", err)
	}

	return &SuricataAutoTuneResult{
		NoChange:       false,
		AppliedThreads: params.Threads,
		DetectedCores:  cores,
		BackupFile:     backupPath,
	}, nil
}

func waitForSuricataActive(timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		out, err := execCommand("systemctl", "is-active", suricataServiceUnitName).CombinedOutput()
		if err == nil && strings.TrimSpace(string(out)) == "active" {
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	return fmt.Errorf("suricata.service did not become active within %s", timeout)
}

func pruneOldSuricataTuningBackups() {
	entries, err := os.ReadDir("/etc/suricata")
	if err != nil {
		return
	}
	var backups []string
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "suricata.yaml"+suricataTuningBackupTag+"-") {
			backups = append(backups, e.Name())
		}
	}
	if len(backups) <= suricataTuningMaxBackups {
		return
	}
	for i := 0; i < len(backups)-1; i++ {
		for j := i + 1; j < len(backups); j++ {
			if backups[i] > backups[j] {
				backups[i], backups[j] = backups[j], backups[i]
			}
		}
	}
	toDelete := backups[:len(backups)-suricataTuningMaxBackups]
	for _, name := range toDelete {
		path := "/etc/suricata/" + name
		if err := execCommand("rm", "-f", path).Run(); err != nil {
			logger.Warning("Failed to prune old suricata backup %s: %v", path, err)
		}
	}
}

package main

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// ============================================================================
// Coverage tests for cmd/agent/websocket_agent_backup.go
//
// These tests exercise the agent config backup/restore handlers by swapping the
// process-global execCommand var (and the backup dir/dirs/globs vars) so no real
// filesystem mutation or privileged shell-out happens. Because those swaps are
// process-global, NONE of these tests may run in parallel; every swap is
// restored via t.Cleanup.
// ============================================================================

// uc4BackupCmdOK returns an *exec.Cmd that exits 0 and prints stdout verbatim.
func uc4BackupCmdOK(stdout string) *exec.Cmd {
	return exec.Command("printf", "%s", stdout)
}

// uc4BackupCmdFail returns an *exec.Cmd that exits non-zero with no output.
func uc4BackupCmdFail() *exec.Cmd {
	return exec.Command("false")
}

// uc4BackupCmdFailFatal returns an *exec.Cmd that exits non-zero and prints the
// tar "fatal" marker to stdout (captured by CombinedOutput).
func uc4BackupCmdFailFatal() *exec.Cmd {
	return exec.Command("sh", "-c", "echo 'tar: Exiting with failure status due to previous errors'; exit 2")
}

// uc4BackupCmdWarn returns an *exec.Cmd that exits non-zero with a non-fatal
// tar warning (does NOT contain the fatal marker).
func uc4BackupCmdWarn() *exec.Cmd {
	return exec.Command("sh", "-c", "echo 'tar: file changed as we read it'; exit 1")
}

// uc4BackupAgent builds a minimal WebSocketAgent whose sendMessage() succeeds
// (buffered priority channel) so handlers can be driven without a live socket.
func uc4BackupAgent() *WebSocketAgent {
	return &WebSocketAgent{
		config:         &GatewayClientConfig{AgentID: "uc4-agent"},
		prioritySendCh: make(chan []byte, 64),
	}
}

// uc4BackupSwapExec installs a fake execCommand for the duration of the test.
func uc4BackupSwapExec(t *testing.T, fn func(string, ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// uc4BackupSwapVars temporarily overrides the backup dir/dirs/globs package vars.
func uc4BackupSwapVars(t *testing.T, dir string, dirs, globs []string) {
	t.Helper()
	od, odd, og := agentBackupDir, agentBackupDirs, agentBackupGlobs
	t.Cleanup(func() { agentBackupDir, agentBackupDirs, agentBackupGlobs = od, odd, og })
	agentBackupDir, agentBackupDirs, agentBackupGlobs = dir, dirs, globs
}

// uc4BackupNextMsg pops one enqueued GatewayMessage (fails if none pending).
func uc4BackupNextMsg(t *testing.T, w *WebSocketAgent) GatewayMessage {
	t.Helper()
	select {
	case raw := <-w.prioritySendCh:
		var m GatewayMessage
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatalf("unmarshal message: %v", err)
		}
		return m
	default:
		t.Fatalf("expected a message to be sent, got none")
		return GatewayMessage{}
	}
}

// ---------------------------------------------------------------------------
// formatBackupSize (pure)
// ---------------------------------------------------------------------------

func TestUc4BackupFormatBackupSize(t *testing.T) {
	cases := []struct {
		in   int64
		want string
	}{
		{0, "0 B"},
		{512, "512 B"},
		{1024, "1.0 KB"},
		{1536, "1.5 KB"},
		{1024 * 1024, "1.0 MB"},
		{3 * 1024 * 1024, "3.0 MB"},
		{1024 * 1024 * 1024, "1.0 GB"},
		{5 * 1024 * 1024 * 1024, "5.0 GB"},
	}
	for _, c := range cases {
		if got := formatBackupSize(c.in); got != c.want {
			t.Errorf("formatBackupSize(%d) = %q, want %q", c.in, got, c.want)
		}
	}
}

// ---------------------------------------------------------------------------
// isAllowedRestorePath (pure)
// ---------------------------------------------------------------------------

func TestUc4BackupIsAllowedRestorePath(t *testing.T) {
	allowed := []string{
		"/etc/wireguard/wg0.conf",
		"/etc/swanctl/swanctl.conf",
		"/etc/openvpn/server/server.conf",
		"/etc/iptables/rules.v4",
		"/etc/sysctl.d/99-privycs.conf",
		"/etc/coredns/Corefile",
		"/etc/dnsmasq.d/00-privycs-base.conf",
		"/var/lib/privycs/state.json",
		"/etc/systemd/system/multi-user.target.wants/wg-quick@wg0.service",
		"/etc/systemd/system/multi-user.target.wants/awg-quick@awg0.service",
		"/etc/systemd/system/multi-user.target.wants/openvpn-server@ovn.service",
	}
	for _, p := range allowed {
		if !isAllowedRestorePath(p) {
			t.Errorf("isAllowedRestorePath(%q) = false, want true", p)
		}
	}
	disallowed := []string{
		"/etc/passwd",
		"/root/.ssh/authorized_keys",
		"/etc/shadow",
		"/etc/systemd/system/multi-user.target.wants/other.service",
		"/etc/systemd/system/multi-user.target.wants/wg-quick@/../../other.service",
		"relative/path",
		"",
	}
	for _, p := range disallowed {
		if isAllowedRestorePath(p) {
			t.Errorf("isAllowedRestorePath(%q) = true, want false", p)
		}
	}
}

// ---------------------------------------------------------------------------
// handleAgentBackupList
// ---------------------------------------------------------------------------

func TestUc4BackupListError(t *testing.T) {
	uc4BackupSwapVars(t, "/var/backups/privycs", nil, nil)
	uc4BackupSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc4BackupCmdFail() // ls fails -> directory missing
	})
	w := uc4BackupAgent()
	w.handleAgentBackupList(map[string]interface{}{"request_id": "r1"})

	m := uc4BackupNextMsg(t, w)
	if m.Type != "agent_backup_list" {
		t.Fatalf("type = %q", m.Type)
	}
	if m.RequestID != "r1" {
		t.Errorf("request_id = %q", m.RequestID)
	}
	if cnt, _ := m.Data["count"].(float64); cnt != 0 {
		t.Errorf("count = %v, want 0", m.Data["count"])
	}
}

func TestUc4BackupListSuccessSorted(t *testing.T) {
	uc4BackupSwapVars(t, "/var/backups/privycs", nil, nil)
	lsOut := strings.Join([]string{
		"agent_backup_hostA_20260101_010101.tar.gz",
		"agent_backup_hostB_20260102_020202.tar.gz",
		"not-a-backup.txt",
		"",
	}, "\n")
	uc4BackupSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch name {
		case "ls":
			return uc4BackupCmdOK(lsOut)
		case "stat":
			// args: ["--printf=%s\n%Y", "<fullpath>"]
			path := ""
			if len(args) >= 2 {
				path = args[1]
			}
			if strings.Contains(path, "hostA") {
				return uc4BackupCmdOK("1024\n1700000000")
			}
			return uc4BackupCmdOK("2048\n1700000100")
		}
		return uc4BackupCmdFail()
	})
	w := uc4BackupAgent()
	w.handleAgentBackupList(map[string]interface{}{"request_id": "r2"})

	m := uc4BackupNextMsg(t, w)
	if cnt, _ := m.Data["count"].(float64); cnt != 2 {
		t.Fatalf("count = %v, want 2", m.Data["count"])
	}
	backups, ok := m.Data["backups"].([]interface{})
	if !ok || len(backups) != 2 {
		t.Fatalf("backups = %#v", m.Data["backups"])
	}
	// Newest first: hostB (epoch 1700000100) before hostA.
	first := backups[0].(map[string]interface{})
	if !strings.Contains(first["name"].(string), "hostB") {
		t.Errorf("expected hostB first, got %v", first["name"])
	}
}

// ---------------------------------------------------------------------------
// handleAgentBackupDownload
// ---------------------------------------------------------------------------

func TestUc4BackupDownloadMissingFilename(t *testing.T) {
	w := uc4BackupAgent()
	w.handleAgentBackupDownload(map[string]interface{}{"request_id": "d0"})
	m := uc4BackupNextMsg(t, w)
	if m.Type != "agent_backup_data" || m.Data["success"].(bool) {
		t.Fatalf("expected failure data msg, got %#v", m)
	}
}

func TestUc4BackupDownloadInvalidFilename(t *testing.T) {
	w := uc4BackupAgent()
	w.handleAgentBackupDownload(map[string]interface{}{
		"request_id": "d1",
		"filename":   "evil.txt",
	})
	m := uc4BackupNextMsg(t, w)
	if m.Data["success"].(bool) {
		t.Fatalf("expected invalid filename failure, got %#v", m)
	}
}

func TestUc4BackupDownloadSuccess(t *testing.T) {
	uc4BackupSwapVars(t, "/var/backups/privycs", nil, nil)
	payload := "backup-bytes-here"
	uc4BackupSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "cat" {
			return uc4BackupCmdOK(payload)
		}
		return uc4BackupCmdFail()
	})
	w := uc4BackupAgent()
	w.handleAgentBackupDownload(map[string]interface{}{
		"request_id": "d2",
		"filename":   "agent_backup_host_20260101_010101.tar.gz",
	})
	m := uc4BackupNextMsg(t, w)
	if !m.Data["success"].(bool) {
		t.Fatalf("expected success, got %#v", m)
	}
	if m.Data["data"].(string) != base64.StdEncoding.EncodeToString([]byte(payload)) {
		t.Errorf("data mismatch: %v", m.Data["data"])
	}
}

func TestUc4BackupDownloadReadError(t *testing.T) {
	uc4BackupSwapVars(t, "/var/backups/privycs", nil, nil)
	uc4BackupSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc4BackupCmdFail() // cat fails
	})
	w := uc4BackupAgent()
	w.handleAgentBackupDownload(map[string]interface{}{
		"request_id": "d3",
		"filename":   "agent_backup_host_20260101_010101.tar.gz",
	})
	m := uc4BackupNextMsg(t, w)
	if m.Data["success"].(bool) {
		t.Fatalf("expected read failure, got %#v", m)
	}
}

// ---------------------------------------------------------------------------
// handleAgentBackupDelete
// ---------------------------------------------------------------------------

func TestUc4BackupDeleteMissingFilename(t *testing.T) {
	w := uc4BackupAgent()
	w.handleAgentBackupDelete(map[string]interface{}{"request_id": "x0"})
	m := uc4BackupNextMsg(t, w)
	if m.Data["success"].(bool) {
		t.Fatalf("expected missing-filename failure, got %#v", m)
	}
}

func TestUc4BackupDeleteInvalidFilename(t *testing.T) {
	w := uc4BackupAgent()
	w.handleAgentBackupDelete(map[string]interface{}{
		"request_id": "x1",
		"filename":   "../../etc/passwd",
	})
	m := uc4BackupNextMsg(t, w)
	if m.Data["success"].(bool) {
		t.Fatalf("expected invalid-filename failure, got %#v", m)
	}
}

func TestUc4BackupDeleteSuccess(t *testing.T) {
	uc4BackupSwapVars(t, "/var/backups/privycs", nil, nil)
	uc4BackupSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "rm" {
			return uc4BackupCmdOK("")
		}
		return uc4BackupCmdFail()
	})
	w := uc4BackupAgent()
	w.handleAgentBackupDelete(map[string]interface{}{
		"request_id": "x2",
		"filename":   "agent_backup_host_20260101_010101.tar.gz",
	})
	m := uc4BackupNextMsg(t, w)
	if !m.Data["success"].(bool) {
		t.Fatalf("expected delete success, got %#v", m)
	}
}

func TestUc4BackupDeleteFailure(t *testing.T) {
	uc4BackupSwapVars(t, "/var/backups/privycs", nil, nil)
	uc4BackupSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc4BackupCmdFail() // rm fails
	})
	w := uc4BackupAgent()
	w.handleAgentBackupDelete(map[string]interface{}{
		"request_id": "x3",
		"filename":   "agent_backup_host_20260101_010101.tar.gz",
	})
	m := uc4BackupNextMsg(t, w)
	if m.Data["success"].(bool) {
		t.Fatalf("expected delete failure, got %#v", m)
	}
}

// ---------------------------------------------------------------------------
// handleAgentBackupCreate
// ---------------------------------------------------------------------------

func TestUc4BackupCreateMkdirFailure(t *testing.T) {
	uc4BackupSwapVars(t, "/var/backups/privycs", nil, nil)
	uc4BackupSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc4BackupCmdFail() // mkdir fails
	})
	w := uc4BackupAgent()
	w.handleAgentBackupCreate(map[string]interface{}{})
	m := uc4BackupNextMsg(t, w)
	if m.Data["status"].(string) != "error" {
		t.Fatalf("expected error status, got %#v", m)
	}
}

func TestUc4BackupCreateNoConfigFiles(t *testing.T) {
	// No dirs and no globs -> zero tar paths -> "completed" with file_count 0.
	uc4BackupSwapVars(t, "/var/backups/privycs", []string{}, []string{})
	uc4BackupSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "mkdir" {
			return uc4BackupCmdOK("")
		}
		return uc4BackupCmdFail()
	})
	w := uc4BackupAgent()
	w.handleAgentBackupCreate(map[string]interface{}{})
	m := uc4BackupNextMsg(t, w)
	if m.Data["status"].(string) != "completed" {
		t.Fatalf("expected completed, got %#v", m)
	}
	if fc, _ := m.Data["file_count"].(float64); fc != 0 {
		t.Errorf("file_count = %v, want 0", m.Data["file_count"])
	}
}

func TestUc4BackupCreateTarFatalError(t *testing.T) {
	uc4BackupSwapVars(t, "/var/backups/privycs", []string{"/fake/wg"}, []string{})
	uc4BackupSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case name == "mkdir":
			return uc4BackupCmdOK("")
		case name == "stat":
			return uc4BackupCmdOK("") // dir exists
		case name == "tar" && len(args) > 0 && args[0] == "czf":
			return uc4BackupCmdFailFatal()
		}
		return uc4BackupCmdFail()
	})
	w := uc4BackupAgent()
	w.handleAgentBackupCreate(map[string]interface{}{})
	m := uc4BackupNextMsg(t, w)
	if m.Data["status"].(string) != "error" {
		t.Fatalf("expected error (fatal tar), got %#v", m)
	}
}

func TestUc4BackupCreateSuccessWithWarning(t *testing.T) {
	// tar czf emits a non-fatal warning (exit 1, no fatal marker) -> proceeds.
	uc4BackupSwapVars(t, "/var/backups/privycs", []string{"/fake/wg", "/fake/ovpn"}, []string{})
	listing := "etc/wireguard/wg0.conf\netc/wireguard/\netc/openvpn/server/server.conf\n"
	uc4BackupSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case name == "mkdir":
			return uc4BackupCmdOK("")
		case name == "stat" && len(args) > 0 && args[0] == "--printf=%s":
			return uc4BackupCmdOK("4096")
		case name == "stat":
			return uc4BackupCmdOK("") // dir exists checks
		case name == "tar" && len(args) > 0 && args[0] == "czf":
			return uc4BackupCmdWarn()
		case name == "tar" && len(args) > 0 && args[0] == "tzf":
			return uc4BackupCmdOK(listing)
		}
		return uc4BackupCmdFail()
	})
	w := uc4BackupAgent()
	w.handleAgentBackupCreate(map[string]interface{}{})
	m := uc4BackupNextMsg(t, w)
	if m.Data["status"].(string) != "completed" {
		t.Fatalf("expected completed, got %#v", m)
	}
	if fc, _ := m.Data["file_count"].(float64); fc != 2 {
		t.Errorf("file_count = %v, want 2 (dir entry skipped)", m.Data["file_count"])
	}
	if sz, _ := m.Data["size_bytes"].(float64); sz != 4096 {
		t.Errorf("size_bytes = %v, want 4096", m.Data["size_bytes"])
	}
}

// ---------------------------------------------------------------------------
// handleAgentBackupRestore
// ---------------------------------------------------------------------------

func TestUc4BackupRestoreMissingFilename(t *testing.T) {
	w := uc4BackupAgent()
	w.handleAgentBackupRestore(map[string]interface{}{})
	m := uc4BackupNextMsg(t, w)
	if m.Data["status"].(string) != "error" {
		t.Fatalf("expected error, got %#v", m)
	}
}

func TestUc4BackupRestoreInvalidFilename(t *testing.T) {
	w := uc4BackupAgent()
	w.handleAgentBackupRestore(map[string]interface{}{"filename": "bad.zip"})
	m := uc4BackupNextMsg(t, w)
	if m.Data["status"].(string) != "error" {
		t.Fatalf("expected error, got %#v", m)
	}
}

func TestUc4BackupRestoreFileNotFound(t *testing.T) {
	uc4BackupSwapVars(t, "/var/backups/privycs", nil, nil)
	uc4BackupSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc4BackupCmdFail() // stat fails -> not found
	})
	w := uc4BackupAgent()
	w.handleAgentBackupRestore(map[string]interface{}{
		"filename": "agent_backup_host_20260101_010101.tar.gz",
	})
	m := uc4BackupNextMsg(t, w)
	if m.Data["status"].(string) != "error" {
		t.Fatalf("expected error (not found), got %#v", m)
	}
}

func TestUc4BackupRestoreNoAllowedFiles(t *testing.T) {
	uc4BackupSwapVars(t, "/var/backups/privycs", nil, nil)
	uc4BackupSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case name == "stat":
			return uc4BackupCmdOK("") // file exists
		case name == "tar" && len(args) > 0 && args[0] == "tzf":
			return uc4BackupCmdOK("etc/passwd\nroot/.bashrc\n")
		}
		return uc4BackupCmdFail()
	})
	w := uc4BackupAgent()
	w.handleAgentBackupRestore(map[string]interface{}{
		"filename": "agent_backup_host_20260101_010101.tar.gz",
	})
	m := uc4BackupNextMsg(t, w)
	if m.Data["status"].(string) != "error" {
		t.Fatalf("expected error (no restorable files), got %#v", m)
	}
}

func TestUc4BackupRestoreListError(t *testing.T) {
	uc4BackupSwapVars(t, "/var/backups/privycs", nil, nil)
	uc4BackupSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case name == "stat":
			return uc4BackupCmdOK("")
		case name == "tar" && len(args) > 0 && args[0] == "tzf":
			return uc4BackupCmdFail()
		}
		return uc4BackupCmdFail()
	})
	w := uc4BackupAgent()
	w.handleAgentBackupRestore(map[string]interface{}{
		"filename": "agent_backup_host_20260101_010101.tar.gz",
	})
	m := uc4BackupNextMsg(t, w)
	if m.Data["status"].(string) != "error" {
		t.Fatalf("expected error (list failed), got %#v", m)
	}
}

func TestUc4BackupRestoreSuccessWithSkips(t *testing.T) {
	uc4BackupSwapVars(t, "/var/backups/privycs", nil, nil)
	listing := "etc/wireguard/wg0.conf\netc/wireguard/\netc/passwd\netc/sysctl.d/99-privycs.conf\n"
	uc4BackupSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case name == "stat":
			return uc4BackupCmdOK("")
		case name == "tar" && len(args) > 0 && args[0] == "tzf":
			return uc4BackupCmdOK(listing)
		case name == "tar" && len(args) > 0 && args[0] == "xzf":
			return uc4BackupCmdOK("")
		case name == "systemctl", name == "sysctl":
			return uc4BackupCmdOK("")
		}
		return uc4BackupCmdOK("")
	})
	w := uc4BackupAgent()
	w.handleAgentBackupRestore(map[string]interface{}{
		"filename": "agent_backup_host_20260101_010101.tar.gz",
	})
	m := uc4BackupNextMsg(t, w)
	if m.Data["status"].(string) != "completed" {
		t.Fatalf("expected completed, got %#v", m)
	}
	if fc, _ := m.Data["file_count"].(float64); fc != 2 {
		t.Errorf("file_count = %v, want 2", m.Data["file_count"])
	}
	skipped, _ := m.Data["skipped_files"].([]interface{})
	if len(skipped) != 1 {
		t.Errorf("skipped_files = %v, want 1", m.Data["skipped_files"])
	}
}

func TestUc4BackupRestoreExtractError(t *testing.T) {
	uc4BackupSwapVars(t, "/var/backups/privycs", nil, nil)
	listing := "etc/wireguard/wg0.conf\n"
	uc4BackupSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case name == "stat":
			return uc4BackupCmdOK("")
		case name == "tar" && len(args) > 0 && args[0] == "tzf":
			return uc4BackupCmdOK(listing)
		case name == "tar" && len(args) > 0 && args[0] == "xzf":
			return exec.Command("sh", "-c", "echo 'extract boom' >&2; exit 2")
		case name == "systemctl":
			return uc4BackupCmdOK("")
		}
		return uc4BackupCmdOK("")
	})
	w := uc4BackupAgent()
	w.handleAgentBackupRestore(map[string]interface{}{
		"filename": "agent_backup_host_20260101_010101.tar.gz",
	})
	m := uc4BackupNextMsg(t, w)
	if m.Data["status"].(string) != "completed_with_errors" {
		t.Fatalf("expected completed_with_errors, got %#v", m)
	}
}

// ---------------------------------------------------------------------------
// restartAffectedServices (direct)
// ---------------------------------------------------------------------------

func TestUc4BackupRestartServicesAllSuccess(t *testing.T) {
	uc4BackupSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc4BackupCmdOK("")
	})
	w := uc4BackupAgent()
	res := w.restartAffectedServices([]string{
		"/etc/sysctl.d/99-privycs.conf",
		"/etc/iptables/rules.v4",
		"/etc/wireguard/wg0.conf",
		"/etc/swanctl/swanctl.conf",
		"/etc/openvpn/server/server.conf",
	})
	if res["sysctl"] != "reloaded" {
		t.Errorf("sysctl = %q", res["sysctl"])
	}
	if res["iptables"] != "restored" {
		t.Errorf("iptables = %q", res["iptables"])
	}
	if res["wireguard-wg0"] != "restarted" {
		t.Errorf("wireguard = %q", res["wireguard-wg0"])
	}
	if res["strongswan"] != "restarted" {
		t.Errorf("strongswan = %q", res["strongswan"])
	}
	if res["openvpn-server"] != "restarted" {
		t.Errorf("openvpn = %q", res["openvpn-server"])
	}
}

func TestUc4BackupRestartServicesAllFailure(t *testing.T) {
	// Everything fails: exercises failure branches, the wireguard glob fallback,
	// and the nested strongswan -> strongswan-swanctl fallback.
	uc4BackupSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if len(args) > 0 && args[0] == "is-enabled" {
			return uc4BackupCmdOK("")
		}
		return uc4BackupCmdFail()
	})
	w := uc4BackupAgent()
	res := w.restartAffectedServices([]string{
		"/etc/sysctl.d/99-privycs.conf",
		"/etc/iptables/rules.v4",
		"/etc/swanctl/swanctl.conf",
		"/etc/openvpn/server/server.conf",
	})
	if !strings.HasPrefix(res["sysctl"], "failed") {
		t.Errorf("sysctl = %q, want failed", res["sysctl"])
	}
	if !strings.HasPrefix(res["iptables"], "failed") {
		t.Errorf("iptables = %q, want failed", res["iptables"])
	}
	if !strings.HasPrefix(res["strongswan"], "failed") {
		t.Errorf("strongswan = %q, want failed", res["strongswan"])
	}
	if !strings.HasPrefix(res["openvpn-server"], "failed") {
		t.Errorf("openvpn = %q, want failed", res["openvpn-server"])
	}
}

func TestUc4BackupRestartServicesNone(t *testing.T) {
	// No relevant prefixes -> no commands, empty result map.
	uc4BackupSwapExec(t, func(name string, args ...string) *exec.Cmd {
		t.Fatalf("execCommand should not be called; name=%s", name)
		return nil
	})
	w := uc4BackupAgent()
	res := w.restartAffectedServices([]string{"/var/lib/privycs/state.json"})
	if len(res) != 0 {
		t.Errorf("expected empty result, got %#v", res)
	}
}

// A restore of swanctl config must never start the legacy strongswan-starter
// (a second charon splits the IKE sockets from the loaded connections). It
// disables the starter first, then restarts the swanctl charon, falling back
// to the older Debian unit name.
func TestUc4BackupRestartStrongSwanNeverStartsStarter(t *testing.T) {
	for _, tc := range []struct {
		name       string
		failUnit   string
		wantLast   string
		wantResult string
	}{
		{"strongswan unit", "", "systemctl restart strongswan", "restarted"},
		{"older debian name", "strongswan", "systemctl restart strongswan-swanctl", "restarted"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls []string
			uc4BackupSwapExec(t, func(name string, args ...string) *exec.Cmd {
				line := name + " " + strings.Join(args, " ")
				calls = append(calls, line)
				if tc.failUnit != "" && line == "systemctl restart "+tc.failUnit {
					return uc4BackupCmdFail()
				}
				return uc4BackupCmdOK("")
			})
			res := uc4BackupAgent().restartAffectedServices([]string{"/etc/swanctl/swanctl.conf"})
			if res["strongswan"] != tc.wantResult {
				t.Errorf("strongswan = %q, want %q", res["strongswan"], tc.wantResult)
			}
			if len(calls) == 0 || calls[0] != "systemctl disable --now strongswan-starter" {
				t.Errorf("first call = %v, want the starter disabled first", calls)
			}
			if calls[len(calls)-1] != tc.wantLast {
				t.Errorf("last call = %q, want %q", calls[len(calls)-1], tc.wantLast)
			}
			for _, c := range calls {
				if strings.Contains(c, "restart strongswan-starter") || strings.Contains(c, "start strongswan-starter") {
					t.Errorf("legacy starter started: %q", c)
				}
			}
		})
	}
}

// Only the interfaces from the archive are restarted, with the unit that
// serves them, and one that is switched off stays off.
func TestUc4BackupRestartOnlyRestoredActiveUnits(t *testing.T) {
	var restarted []string
	uc4BackupSwapExec(t, func(name string, args ...string) *exec.Cmd {
		line := name + " " + strings.Join(args, " ")
		if strings.Contains(line, "is-") && strings.Contains(line, "wg-off") {
			return uc4BackupCmdFail()
		}
		if strings.HasPrefix(line, "systemctl restart ") {
			restarted = append(restarted, args[1])
		}
		return uc4BackupCmdOK("")
	})
	res := uc4BackupAgent().restartAffectedServices([]string{
		"/etc/wireguard/wg0.conf", "/etc/wireguard/wg-off.conf", "/etc/wireguard/wg0.key",
		"/etc/amnezia/amneziawg/awg1.conf",
		"/etc/openvpn/server/ovpn1.conf", "/etc/openvpn/server/keys/ta.key",
	})
	want := "awg-quick@awg1.service wg-quick@wg0.service openvpn-server@ovpn1"
	if got := strings.Join(restarted, " "); got != want {
		t.Errorf("restarted %q, want %q", got, want)
	}
	if res["wireguard-wg-off"] != "not active, left as it is" {
		t.Errorf("wg-off = %q", res["wireguard-wg-off"])
	}
}

// Files outside the allowed directories stay out, and a service that does not
// start is an error of the restore.
func TestUc4BackupRestoreExtractsAllowedFilesOnly(t *testing.T) {
	root := t.TempDir()
	list := filepath.Join(root, "list")
	uc4BackupSwapExec(t, func(name string, args ...string) *exec.Cmd {
		line := name + " " + strings.Join(args, " ")
		switch {
		case strings.HasPrefix(line, "tar tzf"):
			return uc4BackupCmdOK("etc/wireguard/wg0.conf\netc/shadow\n")
		case strings.HasPrefix(line, "tar xzf"):
			return exec.Command("sh", "-c", "cat > "+list)
		case strings.HasPrefix(line, "systemctl restart"):
			return uc4BackupCmdFail()
		}
		return uc4BackupCmdOK("")
	})
	w := uc4BackupAgent()
	w.handleAgentBackupRestore(map[string]interface{}{"filename": "agent_backup_x.tar.gz"})
	got, err := os.ReadFile(list)
	if err != nil || string(got) != "etc/wireguard/wg0.conf\n" {
		t.Errorf("extracted %q (%v)", got, err)
	}
	m := uc4BackupNextMsg(t, w)
	if m.Data["status"] != "completed_with_errors" || m.Data["operation"] != "restore" ||
		!strings.Contains(m.Data["message"].(string), "wireguard-wg0 failed") {
		t.Errorf("status message = %#v", m.Data)
	}
}

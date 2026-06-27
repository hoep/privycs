package openvpn

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

// ws5NewManager builds a ServerManager rooted at a temp dir (no exec/root).
func ws5NewManager(t *testing.T) *ServerManager {
	t.Helper()
	tmp := t.TempDir()
	sm, err := NewServerManager(
		filepath.Join(tmp, "config"),
		filepath.Join(tmp, "log"),
		filepath.Join(tmp, "pid"),
	)
	if err != nil {
		t.Fatalf("NewServerManager error: %v", err)
	}
	return sm
}

// TestWS5_UpdateServerClients_ParsesStatusFile verifies the OpenVPN
// status-file parser extracts clients and aggregates byte counters.
func TestWS5_UpdateServerClients_ParsesStatusFile(t *testing.T) {
	sm := ws5NewManager(t)

	statusFile := filepath.Join(t.TempDir(), "status.log")
	// OpenVPN status v1: header/Updated lines (<5 fields) are ignored; only the
	// comma-separated client rows with >=5 fields are parsed. Rows after
	// "ROUTING TABLE" are excluded by the inClientList toggle.
	content := "OpenVPN CLIENT LIST\n" +
		"Updated,Mon Jun 23 10:00:00 2025\n" +
		"alice,203.0.113.5:443,10.8.0.2,1000,2000,Mon Jun 23 09:00:00 2025\n" +
		"bob,203.0.113.6:443,10.8.0.3,300,400,Mon Jun 23 09:30:00 2025\n" +
		"ROUTING TABLE\n" +
		"10.8.0.2,alice,203.0.113.5:443,Mon Jun 23 09:00:00 2025\n"
	if err := os.WriteFile(statusFile, []byte(content), 0o600); err != nil {
		t.Fatalf("write status file: %v", err)
	}

	inst := &ServerInstance{Name: "srv1", StatusPath: statusFile}
	sm.updateServerClients(inst)

	if inst.ClientCount != 2 {
		t.Fatalf("expected 2 clients, got %d", inst.ClientCount)
	}
	if inst.BytesReceived != 1300 {
		t.Errorf("expected aggregated BytesReceived 1300, got %d", inst.BytesReceived)
	}
	if inst.BytesSent != 2400 {
		t.Errorf("expected aggregated BytesSent 2400, got %d", inst.BytesSent)
	}
	if inst.Clients[0].CommonName != "alice" || inst.Clients[0].VirtualAddress != "10.8.0.2" {
		t.Errorf("unexpected first client: %+v", inst.Clients[0])
	}
	if inst.Clients[0].ConnectedSince.IsZero() {
		t.Error("ConnectedSince should be parsed for a 6-field row")
	}
}

func TestWS5_UpdateServerClients_NoStatusPath(t *testing.T) {
	sm := ws5NewManager(t)
	inst := &ServerInstance{Name: "srv1", StatusPath: ""}
	sm.updateServerClients(inst) // must be a no-op, no panic.
	if inst.ClientCount != 0 || inst.Clients != nil {
		t.Errorf("empty StatusPath should leave instance untouched, got count=%d", inst.ClientCount)
	}
}

func TestWS5_UpdateServerClients_MissingFile(t *testing.T) {
	sm := ws5NewManager(t)
	inst := &ServerInstance{Name: "srv1", StatusPath: filepath.Join(t.TempDir(), "nope.log")}
	sm.updateServerClients(inst) // open error returns early.
	if inst.ClientCount != 0 {
		t.Errorf("missing status file should leave count 0, got %d", inst.ClientCount)
	}
}

func TestWS5_UpdateServerClients_MalformedRowsSkipped(t *testing.T) {
	sm := ws5NewManager(t)
	statusFile := filepath.Join(t.TempDir(), "status.log")
	content := "OpenVPN CLIENT LIST\n" +
		"too,few,fields\n" + // <5 fields, skipped
		"carol,203.0.113.9:443,10.8.0.4,notnum,alsonotnum\n" + // bad byte counts kept as client, 0 bytes
		"ROUTING TABLE\n"
	if err := os.WriteFile(statusFile, []byte(content), 0o600); err != nil {
		t.Fatalf("write status file: %v", err)
	}
	inst := &ServerInstance{Name: "srv1", StatusPath: statusFile}
	sm.updateServerClients(inst)

	if inst.ClientCount != 1 {
		t.Fatalf("expected only the 5-field row to be parsed, got %d", inst.ClientCount)
	}
	if inst.BytesReceived != 0 || inst.BytesSent != 0 {
		t.Errorf("unparseable byte counters should aggregate to 0, got recv=%d sent=%d",
			inst.BytesReceived, inst.BytesSent)
	}
}

// TestWS5_UpdateServerPID_ReadsPidFile checks PID-file based discovery.
// Uses the current process PID so isProcessRunning returns true without exec.
func TestWS5_UpdateServerPID_ReadsPidFile(t *testing.T) {
	sm := ws5NewManager(t)

	pidFile := filepath.Join(t.TempDir(), "srv.pid")
	if err := os.WriteFile(pidFile, []byte(strconv.Itoa(os.Getpid())+"\n"), 0o600); err != nil {
		t.Fatalf("write pid file: %v", err)
	}

	inst := &ServerInstance{Name: "srv1", PidPath: pidFile}
	sm.servers["srv1"] = inst

	sm.updateServerPID("srv1")

	if inst.PID != os.Getpid() {
		t.Errorf("expected PID %d, got %d", os.Getpid(), inst.PID)
	}
	if !inst.IsRunning || inst.Status != "running" {
		t.Errorf("expected running status for live PID, got running=%v status=%q", inst.IsRunning, inst.Status)
	}
}

func TestWS5_UpdateServerPID_UnknownServerNoop(t *testing.T) {
	sm := ws5NewManager(t)
	sm.updateServerPID("does-not-exist") // nil instance branch, must not panic.
}

func TestWS5_UpdateServerPID_MissingPidFile(t *testing.T) {
	sm := ws5NewManager(t)
	inst := &ServerInstance{Name: "srv1", PidPath: filepath.Join(t.TempDir(), "absent.pid")}
	sm.servers["srv1"] = inst
	sm.updateServerPID("srv1")
	if inst.PID != 0 || inst.IsRunning {
		t.Errorf("missing PID file should leave instance stopped, got PID=%d running=%v", inst.PID, inst.IsRunning)
	}
}

// TestWS5_GetStats_AggregatesInstances verifies the read-only aggregation.
func TestWS5_GetStats_AggregatesInstances(t *testing.T) {
	sm := ws5NewManager(t)
	sm.servers["a"] = &ServerInstance{IsRunning: true, ClientCount: 2, BytesReceived: 100, BytesSent: 50}
	sm.servers["b"] = &ServerInstance{IsRunning: false, ClientCount: 1, BytesReceived: 20, BytesSent: 30}

	stats := sm.GetStats()

	if stats["total_servers"].(int) != 2 {
		t.Errorf("total_servers = %v, want 2", stats["total_servers"])
	}
	if stats["running_servers"].(int) != 1 {
		t.Errorf("running_servers = %v, want 1", stats["running_servers"])
	}
	if stats["total_clients"].(int) != 3 {
		t.Errorf("total_clients = %v, want 3", stats["total_clients"])
	}
	if stats["total_bytes_received"].(int64) != 120 {
		t.Errorf("total_bytes_received = %v, want 120", stats["total_bytes_received"])
	}
	if stats["total_bytes_sent"].(int64) != 80 {
		t.Errorf("total_bytes_sent = %v, want 80", stats["total_bytes_sent"])
	}
	if stats["config_directory"].(string) != sm.configDir {
		t.Error("config_directory should reflect the manager's configDir")
	}
}

// TestWS5_UpdateServerStatus_SetsStoppedForDeadPID exercises updateServerStatus
// for an instance whose stored PID is not running. PID 0 -> goes through the
// PID-file path; an obviously dead high PID -> stopped. We use a guaranteed
// dead PID by writing no PID and leaving PID at a sentinel handled below.
func TestWS5_UpdateServerStatus_PopulatesStatistics(t *testing.T) {
	sm := ws5NewManager(t)
	inst := &ServerInstance{
		Name:        "srv1",
		StatusPath:  "", // skip client parse
		PID:         0,
		PidPath:     filepath.Join(t.TempDir(), "absent.pid"),
		StartTime:   time.Now().Add(-30 * time.Second),
		ClientCount: 0,
	}
	sm.servers["srv1"] = inst

	sm.updateServerStatus(inst)

	if inst.Statistics == nil {
		t.Fatal("updateServerStatus must populate Statistics")
	}
	if _, ok := inst.Statistics["uptime_seconds"]; !ok {
		t.Error("Statistics should include uptime_seconds")
	}
	if _, ok := inst.Statistics["last_updated"]; !ok {
		t.Error("Statistics should include last_updated")
	}
}

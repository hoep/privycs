package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// Uc10VpnMetricsFakeCmd returns an *exec.Cmd whose stdout is exactly `out`.
func Uc10VpnMetricsFakeCmd(out string) *exec.Cmd {
	return exec.Command("printf", "%s", out)
}

// Uc10VpnMetricsFailCmd returns an *exec.Cmd that exits non-zero.
func Uc10VpnMetricsFailCmd() *exec.Cmd {
	return exec.Command("false")
}

// ---- parseBytes (pure) ----

func TestUc10VpnMetricsParseBytes(t *testing.T) {
	cases := []struct {
		in   string
		want int64
	}{
		{"1024 B received", 1024},
		{"1 KiB received", 1024},
		{"2 MiB sent", 2 * 1024 * 1024},
		{"3 GiB received", 3 * 1024 * 1024 * 1024},
		{"0 B sent", 0},
		{"", 0},
		{"512 received", 512},
		{"1.5 KiB sent", 1536},
	}
	for _, c := range cases {
		if got := parseBytes(c.in); got != c.want {
			t.Errorf("parseBytes(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

// ---- isHandshakeRecent (pure method) ----

func TestUc10VpnMetricsIsHandshakeRecent(t *testing.T) {
	v := NewVPNMetricsCollector()
	recent := []string{
		"35 seconds ago",
		"1 minute, 5 seconds ago",
		"2 minutes ago",
		"3 minute ago",
	}
	for _, h := range recent {
		if !v.isHandshakeRecent(h) {
			t.Errorf("isHandshakeRecent(%q) = false, want true", h)
		}
	}
	stale := []string{
		"5 minutes ago",
		"10 minutes, 3 seconds ago",
		"1 hour ago",
		"",
		"3 minutes ago",
	}
	for _, h := range stale {
		if v.isHandshakeRecent(h) {
			t.Errorf("isHandshakeRecent(%q) = true, want false", h)
		}
	}
}

// ---- calculatePacketLossPerInterface (execCommand seam) ----

func TestUc10VpnMetricsCalcPacketLossPerInterface(t *testing.T) {
	v := NewVPNMetricsCollector()

	orig := execCommand
	t.Cleanup(func() { execCommand = orig })

	// wg0: rx bytes=1000 packets=100 errs=5 ... tx bytes=2000 packets=200 errs=5
	// totalPackets=300 totalErrors=10 -> 3.333% -> 3.3
	// eth0 is ignored (no wg prefix). wgshort has too few fields.
	procNetDev := "wg0: 1000 100 5 0 0 0 0 0 2000 200 5 0 0 0 0 0\n" +
		"eth0: 9 9 9 0 0 0 0 0 9 9 9 0 0 0 0 0\n" +
		"wgshort: 1 2 3\n"
	execCommand = func(name string, args ...string) *exec.Cmd {
		return Uc10VpnMetricsFakeCmd(procNetDev)
	}

	got := v.calculatePacketLossPerInterface()
	if len(got) != 1 {
		t.Fatalf("expected exactly one wg interface, got %d: %v", len(got), got)
	}
	if loss, ok := got["wg0"]; !ok || loss != 3.3 {
		t.Errorf("wg0 loss = %v (ok=%v), want 3.3", loss, ok)
	}
	if _, ok := got["eth0"]; ok {
		t.Errorf("eth0 should be filtered out")
	}
}

func TestUc10VpnMetricsCalcPacketLossPerInterfaceCmdError(t *testing.T) {
	v := NewVPNMetricsCollector()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return Uc10VpnMetricsFailCmd()
	}
	got := v.calculatePacketLossPerInterface()
	if len(got) != 0 {
		t.Errorf("expected empty map on command error, got %v", got)
	}
}

// ---- calculatePacketLossForInterface (execCommand seam + validator) ----

func TestUc10VpnMetricsCalcPacketLossForInterface(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })

	// tun0: totalPackets=300 totalErrors=0 -> 0
	procNetDev := "tun0: 1000 200 0 0 0 0 0 0 2000 100 0 0 0 0 0 0\n"
	execCommand = func(name string, args ...string) *exec.Cmd {
		return Uc10VpnMetricsFakeCmd(procNetDev)
	}

	got := calculatePacketLossForInterface("tun")
	if loss, ok := got["tun0"]; !ok || loss != 0.0 {
		t.Errorf("tun0 loss = %v (ok=%v), want 0.0", loss, ok)
	}
}

func TestUc10VpnMetricsCalcPacketLossForInterfaceInvalidPrefix(t *testing.T) {
	// Invalid identifier must short-circuit before touching execCommand.
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		t.Fatalf("execCommand must not be called for invalid prefix")
		return nil
	}
	if got := calculatePacketLossForInterface(""); len(got) != 0 {
		t.Errorf("empty prefix should yield empty map, got %v", got)
	}
	if got := calculatePacketLossForInterface("bad;rm"); len(got) != 0 {
		t.Errorf("shell-unsafe prefix should yield empty map, got %v", got)
	}
}

func TestUc10VpnMetricsCalcPacketLossForInterfaceCmdError(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return Uc10VpnMetricsFailCmd()
	}
	if got := calculatePacketLossForInterface("tun"); len(got) != 0 {
		t.Errorf("expected empty map on command error, got %v", got)
	}
}

// ---- pingVPNPeer / pingPeer / pingPeerFast (runCommandContext seam) ----

func TestUc10VpnMetricsPingVPNPeerSuccess(t *testing.T) {
	orig := runCommandContext
	t.Cleanup(func() { runCommandContext = orig })
	pingOut := "PING 1.2.3.4 56 data bytes\n64 bytes from 1.2.3.4: icmp_seq=1 ttl=64 time=12.3 ms\n"
	runCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return Uc10VpnMetricsFakeCmd(pingOut)
	}
	if lat := pingVPNPeer("1.2.3.4"); lat != 12.3 {
		t.Errorf("pingVPNPeer latency = %v, want 12.3", lat)
	}
}

func TestUc10VpnMetricsPingVPNPeerError(t *testing.T) {
	orig := runCommandContext
	t.Cleanup(func() { runCommandContext = orig })
	runCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return Uc10VpnMetricsFailCmd()
	}
	if lat := pingVPNPeer("1.2.3.4"); lat != 0 {
		t.Errorf("pingVPNPeer on error = %v, want 0", lat)
	}
}

func TestUc10VpnMetricsPingVPNPeerNoTimeField(t *testing.T) {
	orig := runCommandContext
	t.Cleanup(func() { runCommandContext = orig })
	runCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return Uc10VpnMetricsFakeCmd("no latency information here\n")
	}
	if lat := pingVPNPeer("1.2.3.4"); lat != 0 {
		t.Errorf("pingVPNPeer without time= = %v, want 0", lat)
	}
}

func TestUc10VpnMetricsPingPeerAndFast(t *testing.T) {
	v := NewVPNMetricsCollector()
	orig := runCommandContext
	t.Cleanup(func() { runCommandContext = orig })
	pingOut := "64 bytes from 10.0.0.1: icmp_seq=1 ttl=64 time=7.89 ms\n"
	runCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return Uc10VpnMetricsFakeCmd(pingOut)
	}
	if lat := v.pingPeer("10.0.0.1"); lat != 7.89 {
		t.Errorf("pingPeer = %v, want 7.89", lat)
	}
	if lat := v.pingPeerFast("10.0.0.1"); lat != 7.89 {
		t.Errorf("pingPeerFast = %v, want 7.89", lat)
	}
}

func TestUc10VpnMetricsPingPeerError(t *testing.T) {
	v := NewVPNMetricsCollector()
	orig := runCommandContext
	t.Cleanup(func() { runCommandContext = orig })
	runCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return Uc10VpnMetricsFailCmd()
	}
	if lat := v.pingPeer("10.0.0.1"); lat != 0 {
		t.Errorf("pingPeer on error = %v, want 0", lat)
	}
}

// ---- checkConfigChanges (filesystem-backed, confPath override) ----

func TestUc10VpnMetricsCheckConfigChanges(t *testing.T) {
	dir := t.TempDir()
	confFile := filepath.Join(dir, "wg0.conf")
	if err := os.WriteFile(confFile, []byte("[Interface]\nPrivateKey=abc\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	v := NewVPNMetricsCollector()
	v.confPath = dir + string(os.PathSeparator)

	// First pass: file is new -> reported as modified.
	changes := v.checkConfigChanges()
	if len(changes) != 1 {
		t.Fatalf("expected 1 change on first pass, got %d: %v", len(changes), changes)
	}
	if changes[0]["file"] != "wg0.conf" || changes[0]["action"] != "modified" {
		t.Errorf("unexpected change entry: %v", changes[0])
	}

	// Second pass: unchanged mtime -> no changes.
	changes2 := v.checkConfigChanges()
	if len(changes2) != 0 {
		t.Errorf("expected 0 changes on unchanged second pass, got %d: %v", len(changes2), changes2)
	}

	// Modify mtime into the future -> reported again.
	future := time.Now().Add(2 * time.Hour)
	if err := os.Chtimes(confFile, future, future); err != nil {
		t.Fatal(err)
	}
	changes3 := v.checkConfigChanges()
	if len(changes3) != 1 {
		t.Errorf("expected 1 change after mtime bump, got %d: %v", len(changes3), changes3)
	}
}

func TestUc10VpnMetricsCheckConfigChangesEmptyDir(t *testing.T) {
	v := NewVPNMetricsCollector()
	v.confPath = t.TempDir() + string(os.PathSeparator)
	if changes := v.checkConfigChanges(); len(changes) != 0 {
		t.Errorf("empty dir should yield no changes, got %v", changes)
	}
}

// ---- collectInterfaceMetrics (runCommand + execCommand seams) ----

func TestUc10VpnMetricsCollectInterfaceMetrics(t *testing.T) {
	v := NewVPNMetricsCollector()

	origRun := runCommand
	origExec := execCommand
	t.Cleanup(func() {
		runCommand = origRun
		execCommand = origExec
	})

	// NOTE: collectInterfaceMetrics' inner peer-detail loop always rescans from
	// global line index 1, so the peer's detail lines must sit directly after
	// the interface header for them to be parsed (matches the source behavior).
	wgOut := "interface: wg0\n" +
		"  allowed ips: 10.8.0.2/32\n" +
		"  latest handshake: 20 seconds ago\n" +
		"  transfer: 1 KiB received, 2 KiB sent\n\n" +
		"peer: peerkeyAAA\n"

	runCommand = func(name string, args ...string) (string, error) {
		if name == "wg" {
			return wgOut, nil
		}
		// awg not installed; netns list empty -> no namespace goroutines.
		return "", nil
	}
	// ping seam for the active-peer fast ping (single /32 host).
	origPingCtx := runCommandContext
	t.Cleanup(func() { runCommandContext = origPingCtx })
	runCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return Uc10VpnMetricsFakeCmd("64 bytes: time=3.0 ms\n")
	}
	execCommand = func(name string, args ...string) *exec.Cmd {
		// /proc/net/dev grep for packet loss.
		return Uc10VpnMetricsFakeCmd("wg0: 1000 100 0 0 0 0 0 0 2000 100 0 0 0 0 0 0\n")
	}

	ifaces := v.collectInterfaceMetrics()
	if len(ifaces) != 1 {
		t.Fatalf("expected 1 interface, got %d: %v", len(ifaces), ifaces)
	}
	iface := ifaces[0]
	if iface["name"] != "wg0" {
		t.Errorf("interface name = %v, want wg0", iface["name"])
	}
	if iface["total_peers"] != 1 {
		t.Errorf("total_peers = %v, want 1", iface["total_peers"])
	}
	if iface["active_peers"] != 1 {
		t.Errorf("active_peers = %v, want 1", iface["active_peers"])
	}
	if rx, ok := iface["total_rx_bytes"].(int64); !ok || rx != 1024 {
		t.Errorf("total_rx_bytes = %v, want 1024", iface["total_rx_bytes"])
	}
	if pl, ok := iface["packet_loss_percent"].(float64); !ok || pl != 0.0 {
		t.Errorf("packet_loss_percent = %v, want 0.0", iface["packet_loss_percent"])
	}
}

func TestUc10VpnMetricsCollectInterfaceMetricsEmpty(t *testing.T) {
	v := NewVPNMetricsCollector()
	origRun := runCommand
	t.Cleanup(func() { runCommand = origRun })
	runCommand = func(name string, args ...string) (string, error) {
		return "", nil
	}
	if ifaces := v.collectInterfaceMetrics(); len(ifaces) != 0 {
		t.Errorf("expected no interfaces with empty wg output, got %v", ifaces)
	}
}

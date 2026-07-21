package main

import (
	"runtime"
	"strings"
	"testing"
	"time"
)

// ws5_pure3_* — additional PURE-function coverage for cmd/agent.
// These tests deliberately exercise ONLY functions that have no DB, exec,
// network, sudo or filesystem side effects (or only their no-op/error paths
// that avoid such effects). See the per-test notes for why each is pure.

// ---------------------------------------------------------------------------
// buildBlockCommand (crowdsec_commands.go)
// Pure: only calls security.{ValidateCommand,ValidateIPOrCIDR,ValidateArguments}
// + buildCscliCommand — all string/regexp/net.ParseIP, no I/O.
// ---------------------------------------------------------------------------

func TestWS5Pure3BuildBlockCommand(t *testing.T) {
	tests := []struct {
		name      string
		ip        string
		decision  string
		duration  string
		reason    string
		scenario  string
		wantErr   bool
		wantFlag  string // expected target flag (--ip or --range)
		wantValue string
	}{
		{
			name:      "single ipv4 ban",
			ip:        "192.0.2.10",
			decision:  "ban",
			duration:  "4h",
			reason:    "manual block",
			scenario:  "crowdsecurity-ssh-bf",
			wantErr:   false,
			wantFlag:  "--ip",
			wantValue: "192.0.2.10",
		},
		{
			name:      "cidr range ban",
			ip:        "198.51.100.0/24",
			decision:  "ban",
			duration:  "1h",
			reason:    "subnet block",
			scenario:  "",
			wantErr:   false,
			wantFlag:  "--range",
			wantValue: "198.51.100.0/24",
		},
		{
			name:     "invalid ip",
			ip:       "not-an-ip",
			decision: "ban",
			duration: "1h",
			reason:   "bad",
			scenario: "",
			wantErr:  true,
		},
		{
			name:     "empty ip",
			ip:       "",
			decision: "ban",
			duration: "1h",
			reason:   "bad",
			scenario: "",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args, err := buildBlockCommand(tt.ip, tt.decision, tt.duration, tt.reason, tt.scenario)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got args=%v", args)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(args) < 3 || args[0] != "cscli" || args[1] != "decisions" || args[2] != "add" {
				t.Fatalf("unexpected command prefix: %v", args)
			}
			joined := strings.Join(args, " ")
			if !strings.Contains(joined, tt.wantFlag+" "+tt.wantValue) {
				t.Errorf("expected %s %s in args, got %v", tt.wantFlag, tt.wantValue, args)
			}
			// --type/--duration/--reason must all be present
			for _, flag := range []string{"--type", "--duration", "--reason"} {
				if !ws5p3Contains(args, flag) {
					t.Errorf("missing flag %s in %v", flag, args)
				}
			}
			// When scenario is set it must be prefixed onto --reason.
			if tt.scenario != "" {
				if !strings.Contains(joined, tt.scenario+": "+tt.reason) {
					t.Errorf("scenario not combined into reason: %v", args)
				}
			}
		})
	}
}

func ws5p3Contains(ss []string, want string) bool {
	for _, s := range ss {
		if s == want {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// coreDNSArch (dns_stack_deploy.go)
// Pure: switch on runtime.GOARCH; no I/O.
// ---------------------------------------------------------------------------

func TestWS5Pure3CoreDNSArch(t *testing.T) {
	arch, err := coreDNSArch()
	switch runtime.GOARCH {
	case "amd64":
		if err != nil || arch != "amd64" {
			t.Fatalf("amd64: got (%q,%v)", arch, err)
		}
	case "arm64":
		if err != nil || arch != "arm64" {
			t.Fatalf("arm64: got (%q,%v)", arch, err)
		}
	default:
		if err == nil {
			t.Fatalf("expected error for unsupported arch %s, got %q", runtime.GOARCH, arch)
		}
		if arch != "" {
			t.Fatalf("expected empty arch on error, got %q", arch)
		}
	}
}

// ---------------------------------------------------------------------------
// isVPNPrivateIP / isVPNRelevant (traffic_flow_collector.go)
// Pure: net.ParseIP + byte comparisons.
// ---------------------------------------------------------------------------

func TestWS5Pure3IsVPNPrivateIP(t *testing.T) {
	tests := []struct {
		ip   string
		want bool
	}{
		{"10.0.0.1", true},
		{"10.255.255.255", true},
		{"172.16.0.1", true},
		{"172.31.255.254", true},
		{"172.15.0.1", false}, // just below the /12 range
		{"172.32.0.1", false}, // just above the /12 range
		{"192.168.1.1", true},
		{"192.169.1.1", false},
		{"8.8.8.8", false},
		{"", false},
		{"not-an-ip", false},
		{"::1", false}, // IPv6 loopback is not a VPN private v4
	}
	for _, tt := range tests {
		t.Run(tt.ip, func(t *testing.T) {
			if got := isVPNPrivateIP(tt.ip); got != tt.want {
				t.Errorf("isVPNPrivateIP(%q)=%v want %v", tt.ip, got, tt.want)
			}
		})
	}
}

func TestWS5Pure3IsVPNRelevant(t *testing.T) {
	c := &TrafficFlowCollector{}
	tests := []struct {
		name string
		src  string
		dst  string
		want bool
	}{
		{"src private", "10.0.0.5", "8.8.8.8", true},
		{"dst private", "8.8.8.8", "192.168.0.5", true},
		{"both private", "10.1.2.3", "172.16.0.9", true},
		{"neither private", "8.8.8.8", "1.1.1.1", false},
		{"both invalid", "x", "y", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := c.isVPNRelevant(tt.src, tt.dst); got != tt.want {
				t.Errorf("isVPNRelevant(%q,%q)=%v want %v", tt.src, tt.dst, got, tt.want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// aggregateFlows (traffic_flow_collector.go)
// Pure: map-based aggregation over a slice; no I/O.
// ---------------------------------------------------------------------------

func TestWS5Pure3AggregateFlows(t *testing.T) {
	c := &TrafficFlowCollector{}

	t.Run("empty input", func(t *testing.T) {
		out := c.aggregateFlows(nil)
		if len(out) != 0 {
			t.Fatalf("expected empty, got %v", out)
		}
	})

	t.Run("merges identical keys and sums bytes", func(t *testing.T) {
		in := []TrafficFlow{
			{Protocol: "tcp", SrcIP: "10.0.0.1", DstIP: "10.0.0.2", DstPort: 443, RxBytes: 100, TxBytes: 10},
			{Protocol: "tcp", SrcIP: "10.0.0.1", DstIP: "10.0.0.2", DstPort: 443, RxBytes: 50, TxBytes: 5, State: "ESTAB", ProcessName: "curl", InterfaceName: "wg0"},
			{Protocol: "udp", SrcIP: "10.0.0.1", DstIP: "10.0.0.2", DstPort: 443, RxBytes: 7, TxBytes: 1},
		}
		out := c.aggregateFlows(in)
		// Two distinct keys: tcp/443 and udp/443.
		if len(out) != 2 {
			t.Fatalf("expected 2 aggregated flows, got %d: %+v", len(out), out)
		}
		var tcpFlow *TrafficFlow
		for i := range out {
			if out[i].Protocol == "tcp" {
				tcpFlow = &out[i]
			}
		}
		if tcpFlow == nil {
			t.Fatalf("tcp flow missing: %+v", out)
		}
		if tcpFlow.RxBytes != 150 || tcpFlow.TxBytes != 15 {
			t.Errorf("byte sums wrong: rx=%d tx=%d", tcpFlow.RxBytes, tcpFlow.TxBytes)
		}
		// The first flow of a group is copied verbatim (ConnectionCount seeded
		// from its input value, 0 here); each subsequent merge increments by 1.
		// Two flows merged -> 0 (seed) + 1 (second) = 1.
		if tcpFlow.ConnectionCount != 1 {
			t.Errorf("connection count = %d want 1", tcpFlow.ConnectionCount)
		}
		// First-non-empty-wins for the descriptive fields (filled by 2nd entry).
		if tcpFlow.State != "ESTAB" || tcpFlow.ProcessName != "curl" || tcpFlow.InterfaceName != "wg0" {
			t.Errorf("descriptive fields not backfilled: %+v", tcpFlow)
		}
	})
}

// ---------------------------------------------------------------------------
// getUpgradeCommand (system_updates_commands.go)
// The supported branches build (but do NOT run) an *exec.Cmd; the default
// branch is a pure error return. We assert on the deterministic argument
// suffix (the base command + its flags), which is stable regardless of the
// sudo prefix that execCommand may add when not root.
// ---------------------------------------------------------------------------

func TestWS5Pure3GetUpgradeCommand(t *testing.T) {
	tests := []struct {
		pm       PackageManager
		wantErr  bool
		wantBase string // expected base binary in the arg list
	}{
		{PackageManagerAPT, false, "apt-get"},
		{PackageManagerPacman, false, "pacman"},
		{PackageManagerDNF, false, "dnf"},
		{PackageManagerYUM, false, "yum"},
		{PackageManagerZypper, false, "zypper"},
		{PackageManagerAPK, false, "apk"},
		{PackageManager("bogus"), true, ""},
	}
	for _, tt := range tests {
		t.Run(string(tt.pm), func(t *testing.T) {
			cmd, err := getUpgradeCommand(tt.pm)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error for %q", tt.pm)
				}
				if cmd != nil {
					t.Fatalf("expected nil cmd on error, got %v", cmd.Args)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if cmd == nil {
				t.Fatalf("nil cmd for %q", tt.pm)
			}
			if !ws5p3Contains(cmd.Args, tt.wantBase) {
				t.Errorf("base %q not in args %v", tt.wantBase, cmd.Args)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// aptCommand (suricata_install.go)
// Builds (does NOT run) an *exec.Cmd and sets DEBIAN_FRONTEND in its Env.
// We assert on the deterministic Args suffix + the noninteractive env var.
// ---------------------------------------------------------------------------

func TestWS5Pure3AptCommand(t *testing.T) {
	cmd := aptCommand("install", "-y", "suricata")
	if cmd == nil {
		t.Fatal("nil cmd")
	}
	for _, want := range []string{"apt-get", "install", "-y", "suricata"} {
		if !ws5p3Contains(cmd.Args, want) {
			t.Errorf("arg %q missing from %v", want, cmd.Args)
		}
	}
	found := false
	for _, e := range cmd.Env {
		if e == "DEBIAN_FRONTEND=noninteractive" {
			found = true
		}
	}
	if !found {
		t.Errorf("DEBIAN_FRONTEND=noninteractive not set in Env")
	}
}

// ---------------------------------------------------------------------------
// determineConnectionStatus (shield_metrics_collector.go)
// Only the zero-handshake branch is pure (returns immediately, before the
// stateful peerConnTracker is consulted). We restrict the test to that path
// to keep it race-clean and free of shared-state mutation.
// ---------------------------------------------------------------------------

func TestWS5Pure3DetermineConnectionStatusDisconnected(t *testing.T) {
	c := &ShieldMetricsCollector{}
	got := c.determineConnectionStatus("wgShieldTest", ShieldPeerData{
		PublicKey:       "k1",
		LatestHandshake: time.Time{}, // zero -> disconnected (no tracker call)
	})
	if got != "disconnected" {
		t.Errorf("got %q want disconnected", got)
	}
}

// ---------------------------------------------------------------------------
// processParsedEntry (suricata_reporter.go)
// Only the no-op dispatch branches are pure: a missing event_type returns
// early, and unhandled event types fall through the default (no-op). The
// "alert"/"stats" branches mutate reporter state and are intentionally not
// exercised here.
// ---------------------------------------------------------------------------

func TestWS5Pure3ProcessParsedEntryNoop(t *testing.T) {
	r := &SuricataReporter{}
	tests := []struct {
		name  string
		entry map[string]interface{}
	}{
		{"missing event_type", map[string]interface{}{"foo": "bar"}},
		{"event_type not a string", map[string]interface{}{"event_type": 123}},
		{"unhandled flow event", map[string]interface{}{"event_type": "flow"}},
		{"unhandled dns event", map[string]interface{}{"event_type": "dns"}},
		{"empty map", map[string]interface{}{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Must not panic and must not touch the (nil) agent/buffer.
			r.processParsedEntry(tt.entry)
			if len(r.alertBuffer) != 0 {
				t.Errorf("alertBuffer mutated on no-op path: %v", r.alertBuffer)
			}
		})
	}
}

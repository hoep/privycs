package main

// Tests for nat_traversal_server.go (19 funcs, all at 0%%).
// What this covers without spinning up a real STUN/TURN listener:
//   - The 11 pionLogger* logger-bridge methods (Trace/Debug/Info/Warn/Error
//     in their msg + format variants, plus the LoggerFactory.NewLogger).
//   - NewNATTraversalServer constructor.
//   - Start() short-circuit when BOTH STUN and TURN are disabled (returns
//     nil without binding any ports -- critical contract).
//   - Stop() no-op when never started.
//   - Reload() non-restart branch (no listener changes, both disabled).
//   - IsRunning / ListenAddress / UptimeSeconds when never started.
//   - detectExternalIP -- best-effort UDP dial, returns either a real IP
//     or "0.0.0.0" depending on the test environment (both are valid).
// Out of scope: a real Start() that binds UDP/TCP, the AuthHandler
// closure invocation (needs a TURN client), and Reload restart path
// (needs Start() to have succeeded).

import (
	"net"
	"testing"
)

// ============================================================================
// pionLoggerFactory + pionLogger -- 11 funcs in total
// ============================================================================

func TestPionLoggerFactory_NewLogger(t *testing.T) {
	t.Parallel()
	f := &pionLoggerFactory{}
	got := f.NewLogger("turn-scope")
	if got == nil {
		t.Fatal("NewLogger returned nil")
	}
	// Concrete type pin: must produce a *pionLogger with the requested scope.
	pl, ok := got.(*pionLogger)
	if !ok {
		t.Fatalf("NewLogger returned %T, want *pionLogger", got)
	}
	if pl.scope != "turn-scope" {
		t.Errorf("scope = %q want turn-scope", pl.scope)
	}
}

func TestPionLogger_AllMethodsNoPanic(t *testing.T) {
	t.Parallel()
	// All 10 pionLogger methods are thin wrappers over plogger or noops.
	// Smoke-test: each must accept its args and not panic. We don't assert
	// on log output because it goes to the global plogger sink.
	l := &pionLogger{scope: "test"}

	// Noop tier (Trace + Debug -- intentionally silent at our log level).
	l.Trace("trace msg")
	l.Tracef("trace %s", "fmt")
	l.Debug("debug msg")
	l.Debugf("debug %s", "fmt")

	// Forwarding tier.
	l.Info("info msg")
	l.Infof("info %s", "fmt")
	l.Warn("warn msg")
	l.Warnf("warn %s", "fmt")
	l.Error("error msg")
	l.Errorf("error %s", "fmt")
}

// ============================================================================
// NewNATTraversalServer -- constructor
// ============================================================================

func TestNewNATTraversalServer(t *testing.T) {
	t.Parallel()
	cfg := NATTraversalConfig{
		NATTraversalSTUNConfig: NATTraversalSTUNConfig{STUNEnabled: false, STUNPort: 3478},
	}
	// credSvc can be nil because the short-circuit Start() path never
	// touches it.
	s := NewNATTraversalServer(cfg, nil)
	if s == nil {
		t.Fatal("constructor returned nil")
	}
	if s.config.STUNPort != 3478 {
		t.Errorf("config not stored: STUNPort = %d", s.config.STUNPort)
	}
	if s.running {
		t.Error("freshly-constructed server must NOT be running")
	}
}

// ============================================================================
// Start -- "both disabled" short-circuit (returns nil, binds no ports)
// ============================================================================

// CONTRACT PIN: when STUNEnabled=false AND TURNEnabled=false, Start() must
// be a successful no-op. A regression that bound ports anyway would leak
// listeners on every gateway restart.
func TestNATTraversalServer_Start_NoopWhenBothDisabled(t *testing.T) {
	t.Parallel()
	cfg := NATTraversalConfig{
		NATTraversalSTUNConfig: NATTraversalSTUNConfig{STUNEnabled: false},
		NATTraversalTURNConfig: NATTraversalTURNConfig{TURNEnabled: false},
	}
	s := NewNATTraversalServer(cfg, nil)
	if err := s.Start(); err != nil {
		t.Fatalf("Start should return nil when both disabled, got: %v", err)
	}
	if s.IsRunning() {
		t.Error("Start short-circuit must NOT mark server running")
	}
	if s.udpListener != nil || s.tcpListener != nil {
		t.Error("Start short-circuit must NOT create listeners")
	}
}

// ============================================================================
// Stop -- no-op when never started
// ============================================================================

func TestNATTraversalServer_Stop_NoopWhenNotRunning(t *testing.T) {
	t.Parallel()
	s := NewNATTraversalServer(NATTraversalConfig{}, nil)
	if err := s.Stop(); err != nil {
		t.Errorf("Stop on fresh server should be no-op, got: %v", err)
	}
}

// ============================================================================
// Reload -- non-restart path (no listener changes)
// ============================================================================

func TestNATTraversalServer_Reload_NoRestartNeeded(t *testing.T) {
	t.Parallel()
	cfg := NATTraversalConfig{
		NATTraversalSTUNConfig: NATTraversalSTUNConfig{STUNEnabled: false},
		NATTraversalTURNConfig: NATTraversalTURNConfig{TURNEnabled: false},
	}
	s := NewNATTraversalServer(cfg, nil)
	// Reload with config that doesn't change any restart-triggering field;
	// since wasRunning=false too, the function takes the no-restart branch.
	newCfg := cfg
	newCfg.TURNMaxAllocations = 999 // not a restart-trigger field
	if err := s.Reload(newCfg); err != nil {
		t.Errorf("non-restart reload should succeed, got: %v", err)
	}
	if s.config.TURNMaxAllocations != 999 {
		t.Errorf("config not updated: TURNMaxAllocations = %d", s.config.TURNMaxAllocations)
	}
}

// ============================================================================
// IsRunning / ListenAddress / UptimeSeconds when never started
// ============================================================================

func TestNATTraversalServer_IsRunning_FreshIsFalse(t *testing.T) {
	t.Parallel()
	s := NewNATTraversalServer(NATTraversalConfig{}, nil)
	if s.IsRunning() {
		t.Error("freshly-constructed server must report not running")
	}
}

func TestNATTraversalServer_ListenAddress_FreshIsEmpty(t *testing.T) {
	t.Parallel()
	s := NewNATTraversalServer(NATTraversalConfig{
		NATTraversalSTUNConfig: NATTraversalSTUNConfig{STUNPort: 3478},
	}, nil)
	// Contract: when not running, ListenAddress returns "" (not a half-formed
	// address that callers might try to dial).
	if got := s.ListenAddress(); got != "" {
		t.Errorf("ListenAddress when not running = %q want \"\"", got)
	}
	// Force running=true to exercise the formatted-address branch.
	s.mu.Lock()
	s.running = true
	s.mu.Unlock()
	if got := s.ListenAddress(); got != "0.0.0.0:3478" {
		t.Errorf("ListenAddress when running = %q want 0.0.0.0:3478", got)
	}
}

func TestNATTraversalServer_UptimeSeconds_FreshIsZero(t *testing.T) {
	t.Parallel()
	s := NewNATTraversalServer(NATTraversalConfig{}, nil)
	if got := s.UptimeSeconds(); got != 0 {
		t.Errorf("UptimeSeconds when not running = %d want 0", got)
	}
}

// ============================================================================
// detectExternalIP -- best-effort UDP probe
// ============================================================================

// CONTRACT PIN: detectExternalIP must NEVER panic and must ALWAYS return
// a non-empty string -- either a real local IP or the "0.0.0.0" fallback.
// Callers (Start) use this as input to net.ParseIP and would crash on "".
func TestDetectExternalIP_NeverEmptyNeverPanics(t *testing.T) {
	t.Parallel()
	got := detectExternalIP()
	if got == "" {
		t.Fatal("detectExternalIP returned empty string -- breaks Start contract")
	}
	// Whatever it returns must be a parseable IP (real-local OR "0.0.0.0").
	if net.ParseIP(got) == nil {
		t.Errorf("detectExternalIP returned unparseable IP: %q", got)
	}
}

package logger

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// memoryOutput is a test LogOutput sink that records entries in memory.
type memoryOutput struct {
	mu       sync.Mutex
	name     string
	logs     []StructuredLog
	writeErr error
	closeErr error
	closed   bool
}

func (m *memoryOutput) Write(log StructuredLog) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.writeErr != nil {
		return m.writeErr
	}
	m.logs = append(m.logs, log)
	return nil
}

func (m *memoryOutput) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.closed = true
	return m.closeErr
}

func (m *memoryOutput) Name() string { return m.name }

func (m *memoryOutput) count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.logs)
}

func (m *memoryOutput) entries() []StructuredLog {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := make([]StructuredLog, len(m.logs))
	copy(cp, m.logs)
	return cp
}

// -----------------------------------------------------------------------------
// structured.go
// -----------------------------------------------------------------------------

func TestNewStructuredLogger(t *testing.T) {
	out := &memoryOutput{name: "mem"}
	cfg := LoggerConfig{
		Component: "agent",
		AgentID:   "agent-1",
		Level:     DEBUG,
		Outputs:   []LogOutput{out},
	}
	l := NewStructuredLogger(cfg)
	if l == nil {
		t.Fatal("NewStructuredLogger returned nil")
	}
	if l.component != "agent" {
		t.Errorf("component = %q, want %q", l.component, "agent")
	}
	if l.agentID != "agent-1" {
		t.Errorf("agentID = %q, want %q", l.agentID, "agent-1")
	}
	if l.GetLevel() != DEBUG {
		t.Errorf("level = %v, want DEBUG", l.GetLevel())
	}
	if l.context == nil {
		t.Error("context map not initialized")
	}
}

func TestStructuredLogger_LevelMethods(t *testing.T) {
	out := &memoryOutput{name: "mem"}
	l := NewStructuredLogger(LoggerConfig{
		Component: "c",
		Level:     TRACE,
		Outputs:   []LogOutput{out},
	})

	l.Trace("trace %d", 1)
	l.Debug("debug %d", 2)
	l.Info("info %d", 3)
	l.Warning("warn %d", 4)
	l.Error("error %d", 5)

	entries := out.entries()
	if len(entries) != 5 {
		t.Fatalf("got %d entries, want 5", len(entries))
	}

	wantLevels := []string{"TRACE", "DEBUG", "INFO", "WARNING", "ERROR"}
	for i, want := range wantLevels {
		if entries[i].Level != want {
			t.Errorf("entry[%d].Level = %q, want %q", i, entries[i].Level, want)
		}
		if entries[i].Component != "c" {
			t.Errorf("entry[%d].Component = %q, want %q", i, entries[i].Component, "c")
		}
		if entries[i].Source != "agent" {
			t.Errorf("entry[%d].Source = %q, want %q", i, entries[i].Source, "agent")
		}
	}

	// Error entries must carry a stack trace.
	if entries[4].StackTrace == "" {
		t.Error("ERROR entry missing stack trace")
	}
	if !strings.Contains(entries[4].StackTrace, ".go:") {
		t.Errorf("stack trace looks malformed: %q", entries[4].StackTrace)
	}
	// Non-error entries must not have a stack trace.
	if entries[2].StackTrace != "" {
		t.Errorf("INFO entry should not have stack trace, got %q", entries[2].StackTrace)
	}

	// Message rendering.
	if entries[2].Message != "info 3" {
		t.Errorf("INFO message = %q, want %q", entries[2].Message, "info 3")
	}
}

func TestStructuredLogger_LevelFiltering(t *testing.T) {
	out := &memoryOutput{name: "mem"}
	l := NewStructuredLogger(LoggerConfig{
		Component: "c",
		Level:     WARNING,
		Outputs:   []LogOutput{out},
	})

	l.Debug("dropped")
	l.Info("dropped")
	l.Warning("kept")
	l.Error("kept")

	entries := out.entries()
	if len(entries) != 2 {
		t.Fatalf("got %d entries, want 2 (only WARNING+ERROR)", len(entries))
	}
	if entries[0].Level != "WARNING" || entries[1].Level != "ERROR" {
		t.Errorf("unexpected kept levels: %q, %q", entries[0].Level, entries[1].Level)
	}
}

func TestStructuredLogger_SetGetLevel(t *testing.T) {
	l := NewStructuredLogger(LoggerConfig{Component: "c", Level: INFO})
	if l.GetLevel() != INFO {
		t.Fatalf("initial level = %v, want INFO", l.GetLevel())
	}
	l.SetLevel(ERROR)
	if l.GetLevel() != ERROR {
		t.Errorf("after SetLevel: level = %v, want ERROR", l.GetLevel())
	}
}

func TestStructuredLogger_WithContext(t *testing.T) {
	out := &memoryOutput{name: "mem"}
	base := NewStructuredLogger(LoggerConfig{
		Component: "c",
		Level:     DEBUG,
		Outputs:   []LogOutput{out},
	})

	child := base.WithContext(map[string]interface{}{"request_id": "abc", "user": "u1"})
	grand := child.WithContext(map[string]interface{}{"user": "u2", "extra": 7})

	// Base must remain context-free.
	base.Info("base")
	child.Info("child")
	grand.Info("grand")

	entries := out.entries()
	if len(entries) != 3 {
		t.Fatalf("got %d entries, want 3", len(entries))
	}

	if entries[0].Context != nil {
		t.Errorf("base entry should have no context, got %v", entries[0].Context)
	}
	if entries[1].Context["request_id"] != "abc" || entries[1].Context["user"] != "u1" {
		t.Errorf("child context wrong: %v", entries[1].Context)
	}
	// Grand inherits request_id, overrides user, adds extra.
	gc := entries[2].Context
	if gc["request_id"] != "abc" {
		t.Errorf("grand should inherit request_id, got %v", gc["request_id"])
	}
	if gc["user"] != "u2" {
		t.Errorf("grand should override user to u2, got %v", gc["user"])
	}
	if gc["extra"] != 7 {
		t.Errorf("grand should add extra=7, got %v", gc["extra"])
	}
}

func TestStructuredLogger_AddRemoveOutput(t *testing.T) {
	a := &memoryOutput{name: "a"}
	b := &memoryOutput{name: "b"}
	l := NewStructuredLogger(LoggerConfig{Component: "c", Level: DEBUG, Outputs: []LogOutput{a}})

	l.AddOutput(b)
	l.Info("to both")
	if a.count() != 1 || b.count() != 1 {
		t.Fatalf("after AddOutput: a=%d b=%d, want 1/1", a.count(), b.count())
	}

	l.RemoveOutput("a")
	l.Info("to b only")
	if a.count() != 1 {
		t.Errorf("a should not have received more, got %d", a.count())
	}
	if b.count() != 2 {
		t.Errorf("b should have 2, got %d", b.count())
	}

	// Removing a non-existent output is a no-op.
	l.RemoveOutput("nonexistent")
	l.Info("still b")
	if b.count() != 3 {
		t.Errorf("b should have 3 after no-op remove, got %d", b.count())
	}
}

func TestStructuredLogger_Close(t *testing.T) {
	a := &memoryOutput{name: "a"}
	b := &memoryOutput{name: "b", closeErr: errors.New("close failed")}
	l := NewStructuredLogger(LoggerConfig{Component: "c", Level: DEBUG, Outputs: []LogOutput{a, b}})

	err := l.Close()
	if err == nil {
		t.Fatal("Close should return last error when an output fails")
	}
	if !a.closed || !b.closed {
		t.Errorf("all outputs should be closed: a=%v b=%v", a.closed, b.closed)
	}
}

func TestStructuredLogger_CloseNoError(t *testing.T) {
	a := &memoryOutput{name: "a"}
	l := NewStructuredLogger(LoggerConfig{Component: "c", Level: DEBUG, Outputs: []LogOutput{a}})
	if err := l.Close(); err != nil {
		t.Errorf("Close should succeed, got %v", err)
	}
}

func TestStructuredLogger_WriteErrorFallback(t *testing.T) {
	// An output that fails on Write must not panic; the logger falls back to stderr.
	bad := &memoryOutput{name: "bad", writeErr: errors.New("write failed")}
	good := &memoryOutput{name: "good"}
	l := NewStructuredLogger(LoggerConfig{
		Component: "c",
		Level:     DEBUG,
		Outputs:   []LogOutput{bad, good},
	})
	l.Info("hello")
	if good.count() != 1 {
		t.Errorf("good output should still receive the log, got %d", good.count())
	}
}

func TestSetGetGlobalLogger(t *testing.T) {
	original := GetGlobalLogger()
	t.Cleanup(func() { SetGlobalLogger(original) })

	l := NewStructuredLogger(LoggerConfig{Component: "global", Level: INFO})
	SetGlobalLogger(l)
	if GetGlobalLogger() != l {
		t.Error("GetGlobalLogger did not return the set instance")
	}

	SetGlobalLogger(nil)
	if GetGlobalLogger() != nil {
		t.Error("GetGlobalLogger should return nil after setting nil")
	}
}

// -----------------------------------------------------------------------------
// config.go
// -----------------------------------------------------------------------------

func TestNewLogConfigManager(t *testing.T) {
	m := NewLogConfigManager()
	if m == nil {
		t.Fatal("NewLogConfigManager returned nil")
	}
	gc := m.GetGlobalConfig()
	if gc.Level != INFO {
		t.Errorf("default level = %v, want INFO", gc.Level)
	}
	if gc.Component != "global" {
		t.Errorf("default component = %q, want global", gc.Component)
	}
	if gc.Modules == nil {
		t.Error("modules map not initialized")
	}
}

func TestLogConfigManager_GlobalConfig(t *testing.T) {
	m := NewLogConfigManager()
	cfg := LogConfig{Level: ERROR, Component: "svc", Modules: map[string]LogLevel{"net": DEBUG}}
	m.SetGlobalConfig(cfg)
	got := m.GetGlobalConfig()
	if got.Level != ERROR {
		t.Errorf("level = %v, want ERROR", got.Level)
	}
	if got.Component != "svc" {
		t.Errorf("component = %q, want svc", got.Component)
	}
	if got.Modules["net"] != DEBUG {
		t.Errorf("module net = %v, want DEBUG", got.Modules["net"])
	}
}

func TestLogConfigManager_SetGlobalConfig_UpdatesGlobalLoggerAndCallbacks(t *testing.T) {
	// Exercise the globalLoggerPtr.Load() update path and callback fan-out.
	prevGlobal := globalLoggerPtr.Load()
	t.Cleanup(func() { globalLoggerPtr.Store(prevGlobal) })
	globalLoggerPtr.Store(NewLogger("test", INFO))

	m := NewLogConfigManager()

	done := make(chan LogConfig, 1)
	m.RegisterUpdateCallback(func(c LogConfig) {
		done <- c
	})

	m.SetGlobalConfig(LogConfig{Level: ERROR, Component: "svc"})

	if globalLoggerPtr.Load().GetLevel() != ERROR {
		t.Errorf("globalLoggerPtr.Load() level = %v, want ERROR", globalLoggerPtr.Load().GetLevel())
	}

	select {
	case c := <-done:
		if c.Level != ERROR {
			t.Errorf("callback level = %v, want ERROR", c.Level)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("update callback was not invoked")
	}
}

func TestLogConfigManager_ComponentConfig(t *testing.T) {
	m := NewLogConfigManager()

	// Unknown component falls back to global config, exists=false.
	got, exists := m.GetComponentConfig("missing")
	if exists {
		t.Error("missing component should report exists=false")
	}
	if got.Component != "global" {
		t.Errorf("fallback config component = %q, want global", got.Component)
	}

	m.SetComponentConfig("vpn", LogConfig{Level: DEBUG})
	got, exists = m.GetComponentConfig("vpn")
	if !exists {
		t.Error("vpn component should exist after set")
	}
	if got.Level != DEBUG {
		t.Errorf("vpn level = %v, want DEBUG", got.Level)
	}
	// SetComponentConfig overwrites Component with the key.
	if got.Component != "vpn" {
		t.Errorf("component name = %q, want vpn", got.Component)
	}
}

func TestLogConfig_ToJSON_FromJSON(t *testing.T) {
	cfg := &LogConfig{Level: WARNING, Component: "x", Modules: map[string]LogLevel{"a": ERROR}}
	data, err := cfg.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON error: %v", err)
	}
	if !strings.Contains(string(data), `"component":"x"`) {
		t.Errorf("JSON missing component: %s", data)
	}

	parsed, err := LogConfigFromJSON(data)
	if err != nil {
		t.Fatalf("LogConfigFromJSON error: %v", err)
	}
	if parsed.Level != WARNING || parsed.Component != "x" || parsed.Modules["a"] != ERROR {
		t.Errorf("round-trip mismatch: %+v", parsed)
	}
}

func TestLogConfigFromJSON_Invalid(t *testing.T) {
	_, err := LogConfigFromJSON([]byte("{not valid json"))
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestGlobalConfigManagerHelpers(t *testing.T) {
	// Reset the package-level manager so GetGlobalConfigManager lazy-inits it.
	prev := globalConfigManager
	t.Cleanup(func() { globalConfigManager = prev })
	globalConfigManager = nil

	m := GetGlobalConfigManager()
	if m == nil {
		t.Fatal("GetGlobalConfigManager returned nil")
	}
	// Second call returns the same lazily-created instance.
	if GetGlobalConfigManager() != m {
		t.Error("GetGlobalConfigManager should be idempotent")
	}

	SetGlobalLogConfig(LogConfig{Level: TRACE, Component: "gw"})
	got := GetGlobalLogConfig()
	if got.Level != TRACE || got.Component != "gw" {
		t.Errorf("global log config = %+v, want TRACE/gw", got)
	}
}

func TestInitGlobalConfigManager(t *testing.T) {
	prev := globalConfigManager
	t.Cleanup(func() { globalConfigManager = prev })

	InitGlobalConfigManager()
	if globalConfigManager == nil {
		t.Fatal("InitGlobalConfigManager did not set the manager")
	}
}

// -----------------------------------------------------------------------------
// structured_outputs.go
// -----------------------------------------------------------------------------

func TestConsoleOutput(t *testing.T) {
	c := NewConsoleOutput()
	if c == nil {
		t.Fatal("NewConsoleOutput returned nil")
	}
	if c.Name() != "console" {
		t.Errorf("Name = %q, want console", c.Name())
	}
	log := StructuredLog{
		Timestamp: time.Now(),
		Level:     "INFO",
		Component: "c",
		Message:   "hi",
		Source:    "agent",
		Context:   map[string]interface{}{"k": "v"},
	}
	if err := c.Write(log); err != nil {
		t.Errorf("Write error: %v", err)
	}
	// No-source and no-context branch.
	if err := c.Write(StructuredLog{Timestamp: time.Now(), Level: "DEBUG", Component: "c", Message: "plain"}); err != nil {
		t.Errorf("Write error: %v", err)
	}
	if err := c.Close(); err != nil {
		t.Errorf("Close error: %v", err)
	}
}

func TestFileOutput_WriteAndReadBack(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sub", "test.log")

	f, err := NewFileOutput(path)
	if err != nil {
		t.Fatalf("NewFileOutput error: %v", err)
	}
	if f.Name() != "file" {
		t.Errorf("Name = %q, want file", f.Name())
	}

	logs := []StructuredLog{
		{Timestamp: time.Now(), Level: "INFO", Component: "c", Message: "first"},
		{Timestamp: time.Now(), Level: "ERROR", Component: "c", Message: "boom"},   // triggers Sync
		{Timestamp: time.Now(), Level: "WARNING", Component: "c", Message: "warn"}, // triggers Sync
	}
	for _, l := range logs {
		if err := f.Write(l); err != nil {
			t.Fatalf("Write error: %v", err)
		}
	}

	if err := f.Sync(); err != nil {
		t.Errorf("Sync error: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Errorf("Close error: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading log file: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 3 {
		t.Fatalf("got %d log lines, want 3", len(lines))
	}
	var parsed StructuredLog
	if err := json.Unmarshal([]byte(lines[0]), &parsed); err != nil {
		t.Fatalf("first line not valid JSON: %v", err)
	}
	if parsed.Message != "first" {
		t.Errorf("first message = %q, want first", parsed.Message)
	}
}

func TestNewFileOutput_NoDirectoryComponent(t *testing.T) {
	// A bare filename has no directory part; exercise that branch using a temp cwd.
	dir := t.TempDir()
	prev, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(prev) })

	f, err := NewFileOutput("bare.log")
	if err != nil {
		t.Fatalf("NewFileOutput error: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Errorf("Close error: %v", err)
	}
}

func TestNewFileOutput_OpenError(t *testing.T) {
	dir := t.TempDir()
	// Create a regular file, then attempt to use it as a directory in the path.
	clash := filepath.Join(dir, "file")
	if err := os.WriteFile(clash, []byte("x"), 0600); err != nil {
		t.Fatalf("setup: %v", err)
	}
	_, err := NewFileOutput(filepath.Join(clash, "nested.log"))
	if err == nil {
		t.Error("expected error when directory path collides with a file")
	}
}

func TestFileOutput_CloseNilFile(t *testing.T) {
	f := &FileOutput{}
	if err := f.Close(); err != nil {
		t.Errorf("Close on nil file should be no-op, got %v", err)
	}
	if err := f.Sync(); err != nil {
		t.Errorf("Sync on nil file should be no-op, got %v", err)
	}
}

// fakeBatcher implements LogBatcher for WebSocketOutput tests.
type fakeBatcher struct {
	mu      sync.Mutex
	added   []StructuredLog
	flushed bool
	stopped bool
}

func (b *fakeBatcher) AddLog(log StructuredLog) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.added = append(b.added, log)
}

func (b *fakeBatcher) Flush() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.flushed = true
}

func (b *fakeBatcher) Stop() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.stopped = true
}

func TestWebSocketOutput(t *testing.T) {
	b := &fakeBatcher{}
	w := NewWebSocketOutput(b)
	if w.Name() != "websocket" {
		t.Errorf("Name = %q, want websocket", w.Name())
	}

	if err := w.Write(StructuredLog{Message: "m"}); err != nil {
		t.Errorf("Write error: %v", err)
	}
	b.mu.Lock()
	addedLen := len(b.added)
	b.mu.Unlock()
	if addedLen != 1 {
		t.Errorf("batcher got %d logs, want 1", addedLen)
	}

	if err := w.Close(); err != nil {
		t.Errorf("Close error: %v", err)
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.flushed || !b.stopped {
		t.Errorf("Close should flush+stop: flushed=%v stopped=%v", b.flushed, b.stopped)
	}
}

func TestWebSocketOutput_NilBatcher(t *testing.T) {
	w := NewWebSocketOutput(nil)
	if err := w.Write(StructuredLog{}); err == nil {
		t.Error("Write with nil batcher should error")
	}
	// Close with nil batcher must be a no-op.
	if err := w.Close(); err != nil {
		t.Errorf("Close with nil batcher should be no-op, got %v", err)
	}
}

// -----------------------------------------------------------------------------
// websocket.go
// -----------------------------------------------------------------------------

func TestNewLogLevelMessage_ToJSON_FromJSON(t *testing.T) {
	cfg := LogConfig{Level: DEBUG, Component: "gw"}
	msg := NewLogLevelMessage(cfg)
	if msg.Type != MsgTypeLogConfig {
		t.Errorf("type = %q, want %q", msg.Type, MsgTypeLogConfig)
	}
	if msg.Config.Component != "gw" {
		t.Errorf("config component = %q, want gw", msg.Config.Component)
	}

	data, err := msg.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON error: %v", err)
	}
	parsed, err := LogLevelMessageFromJSON(data)
	if err != nil {
		t.Fatalf("LogLevelMessageFromJSON error: %v", err)
	}
	if parsed.Config.Component != "gw" || parsed.Config.Level != DEBUG {
		t.Errorf("round-trip mismatch: %+v", parsed.Config)
	}
}

func TestNewLogControlMessage_ToJSON_FromJSON(t *testing.T) {
	msg := NewLogControlMessage(ActionSetLevel, map[string]interface{}{"level": "DEBUG"})
	if msg.Type != MsgTypeLogControl {
		t.Errorf("type = %q, want %q", msg.Type, MsgTypeLogControl)
	}
	if msg.Action != ActionSetLevel {
		t.Errorf("action = %q, want %q", msg.Action, ActionSetLevel)
	}

	data, err := msg.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON error: %v", err)
	}
	parsed, err := LogControlMessageFromJSON(data)
	if err != nil {
		t.Fatalf("LogControlMessageFromJSON error: %v", err)
	}
	if parsed.Action != ActionSetLevel || parsed.Data["level"] != "DEBUG" {
		t.Errorf("round-trip mismatch: %+v", parsed)
	}
}

func TestLogLevelMessageFromJSON_Invalid(t *testing.T) {
	if _, err := LogLevelMessageFromJSON([]byte("not json")); err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestLogControlMessageFromJSON_Invalid(t *testing.T) {
	if _, err := LogControlMessageFromJSON([]byte("not json")); err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestWebSocketLogHandler_ControlMessages(t *testing.T) {
	// Ensure a global logger exists so Set/GetGlobalLevel operate predictably.
	prevGlobal := globalLoggerPtr.Load()
	t.Cleanup(func() { globalLoggerPtr.Store(prevGlobal) })
	globalLoggerPtr.Store(NewLogger("test", INFO))

	sendChan := make(chan []byte, 8)
	h := NewWebSocketLogHandler(sendChan)
	if h.configManager == nil {
		t.Fatal("handler configManager not set")
	}

	cases := []struct {
		name   string
		action string
		data   map[string]interface{}
	}{
		{"set_level", ActionSetLevel, map[string]interface{}{"level": "ERROR"}},
		{"get_level", ActionGetLevel, nil},
		{"enable_debug", ActionEnableDebug, nil},
		{"disable_debug", ActionDisableDebug, nil},
		{"get_status", ActionGetStatus, nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			msg := NewLogControlMessage(tc.action, tc.data)
			data, err := msg.ToJSON()
			if err != nil {
				t.Fatalf("ToJSON error: %v", err)
			}
			if err := h.HandleMessage(data); err != nil {
				t.Fatalf("HandleMessage error: %v", err)
			}
			// Each handled control action emits at least one response.
			select {
			case <-sendChan:
			case <-time.After(time.Second):
				t.Fatalf("expected a response on sendChan for action %q", tc.action)
			}
		})
	}

	// Verify enable_debug actually set the level on the global logger.
	enableMsg := NewLogControlMessage(ActionEnableDebug, nil)
	d, _ := enableMsg.ToJSON()
	_ = h.HandleMessage(d)
	<-sendChan
	if GetGlobalLevel() != DEBUG {
		t.Errorf("after enable_debug, global level = %v, want DEBUG", GetGlobalLevel())
	}
}

func TestWebSocketLogHandler_ConfigMessage(t *testing.T) {
	prev := globalConfigManager
	t.Cleanup(func() { globalConfigManager = prev })
	globalConfigManager = NewLogConfigManager()

	sendChan := make(chan []byte, 1)
	h := NewWebSocketLogHandler(sendChan)

	// Note: a well-formed config message also unmarshals cleanly into a
	// LogControlMessage (extra "config" field ignored, empty Action), so
	// HandleMessage routes it down the control path. We therefore exercise
	// handleConfigMessage directly to verify the config-application logic.
	cfg := LogConfig{Level: WARNING, Component: "gw"}
	msg := NewLogLevelMessage(cfg)
	if err := h.handleConfigMessage(msg); err != nil {
		t.Fatalf("handleConfigMessage error: %v", err)
	}
	got := h.configManager.GetGlobalConfig()
	if got.Level != WARNING || got.Component != "gw" {
		t.Errorf("config not applied: %+v", got)
	}
}

func TestWebSocketLogHandler_UnknownFormat(t *testing.T) {
	sendChan := make(chan []byte, 1)
	h := NewWebSocketLogHandler(sendChan)
	// A raw JSON array parses as neither control nor config message struct...
	// but both unmarshals will fail, so we expect the unknown-format error.
	err := h.HandleMessage([]byte("[1,2,3]"))
	if err == nil {
		t.Error("expected error for unknown message format")
	}
	if !strings.Contains(err.Error(), "unknown log message format") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestWebSocketLogHandler_BroadcastLogLevel(t *testing.T) {
	sendChan := make(chan []byte, 1)
	h := NewWebSocketLogHandler(sendChan)
	h.BroadcastLogLevel(ERROR)

	select {
	case data := <-sendChan:
		parsed, err := LogLevelMessageFromJSON(data)
		if err != nil {
			t.Fatalf("broadcast payload not a level message: %v", err)
		}
		if parsed.Config.Level != ERROR {
			t.Errorf("broadcast level = %v, want ERROR", parsed.Config.Level)
		}
		if parsed.Config.Component != "gateway" {
			t.Errorf("broadcast component = %q, want gateway", parsed.Config.Component)
		}
	case <-time.After(time.Second):
		t.Fatal("BroadcastLogLevel did not send a message")
	}
}

// -----------------------------------------------------------------------------
// logger.go: cover the previously-uncovered Trace paths.
// -----------------------------------------------------------------------------

func TestLogger_Trace_Emits(t *testing.T) {
	l := NewLogger("c", TRACE)
	// Should not panic; TRACE level allows trace output.
	l.Trace("trace %d", 1)
	// At INFO level, trace is gated off.
	l.SetLevel(INFO)
	l.Trace("not emitted")
}

func TestGlobalTrace_FallbackPath(t *testing.T) {
	// With no structured logger but a simple global logger present,
	// the global Trace function uses the fallback branch.
	prevStruct := GetGlobalLogger()
	prevGlobal := globalLoggerPtr.Load()
	t.Cleanup(func() {
		SetGlobalLogger(prevStruct)
		globalLoggerPtr.Store(prevGlobal)
	})

	SetGlobalLogger(nil)
	globalLoggerPtr.Store(NewLogger("c", TRACE))
	Trace("fallback trace %d", 1)

	// With a structured logger present, the structured branch is used.
	out := &memoryOutput{name: "mem"}
	SetGlobalLogger(NewStructuredLogger(LoggerConfig{Component: "c", Level: TRACE, Outputs: []LogOutput{out}}))
	Trace("structured trace")
	if out.count() != 1 {
		t.Errorf("structured Trace should have emitted 1 log, got %d", out.count())
	}
}

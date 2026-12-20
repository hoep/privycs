package logger

import (
	"bytes"
	"log"
	"os"
	"strings"
	"testing"
)

func TestLogLevel_String(t *testing.T) {
	tests := []struct {
		name  string
		level LogLevel
		want  string
	}{
		{
			name:  "DEBUG level",
			level: DEBUG,
			want:  "DEBUG",
		},
		{
			name:  "INFO level",
			level: INFO,
			want:  "INFO",
		},
		{
			name:  "WARNING level",
			level: WARNING,
			want:  "WARNING",
		},
		{
			name:  "ERROR level",
			level: ERROR,
			want:  "ERROR",
		},
		{
			name:  "unknown level",
			level: LogLevel(99),
			want:  "UNKNOWN",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.level.String()
			if got != tt.want {
				t.Errorf("LogLevel.String() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseLogLevel(t *testing.T) {
	tests := []struct {
		name  string
		level string
		want  LogLevel
	}{
		{
			name:  "debug lowercase",
			level: "debug",
			want:  DEBUG,
		},
		{
			name:  "DEBUG uppercase",
			level: "DEBUG",
			want:  DEBUG,
		},
		{
			name:  "info mixed case",
			level: "Info",
			want:  INFO,
		},
		{
			name:  "WARNING uppercase",
			level: "WARNING",
			want:  WARNING,
		},
		{
			name:  "error lowercase",
			level: "error",
			want:  ERROR,
		},
		{
			name:  "unknown level defaults to INFO",
			level: "invalid",
			want:  INFO,
		},
		{
			name:  "empty string defaults to INFO",
			level: "",
			want:  INFO,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseLogLevel(tt.level)
			if got != tt.want {
				t.Errorf("ParseLogLevel() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewLogger(t *testing.T) {
	component := "test-component"
	level := INFO

	logger := NewLogger(component, level)

	if logger.component != component {
		t.Errorf("NewLogger() component = %v, want %v", logger.component, component)
	}
	if got := LogLevel(logger.level.Load()); got != level {
		t.Errorf("NewLogger() level = %v, want %v", got, level)
	}
	if logger.logger == nil {
		t.Error("NewLogger() did not create internal logger")
	}
}

func TestLogger_SetLevel_GetLevel(t *testing.T) {
	logger := NewLogger("test", INFO)

	// Test initial level
	if got := logger.GetLevel(); got != INFO {
		t.Errorf("Initial GetLevel() = %v, want %v", got, INFO)
	}

	// Test setting new level
	logger.SetLevel(DEBUG)
	if got := logger.GetLevel(); got != DEBUG {
		t.Errorf("After SetLevel(DEBUG), GetLevel() = %v, want %v", got, DEBUG)
	}

	// Test setting another level
	logger.SetLevel(ERROR)
	if got := logger.GetLevel(); got != ERROR {
		t.Errorf("After SetLevel(ERROR), GetLevel() = %v, want %v", got, ERROR)
	}
}

func TestLogger_LoggingMethods(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger("test-component", DEBUG)
	logger.logger = log.New(&buf, "", 0) // Remove timestamp for easier testing

	tests := []struct {
		name     string
		method   func(string, ...interface{})
		level    LogLevel
		message  string
		args     []interface{}
		expected string
	}{
		{
			name:     "Debug message",
			method:   logger.Debug,
			level:    DEBUG,
			message:  "debug message",
			args:     []interface{}{},
			expected: "DEBUG] test-component: debug message",
		},
		{
			name:     "Info message with args",
			method:   logger.Info,
			level:    INFO,
			message:  "info message %s %d",
			args:     []interface{}{"test", 123},
			expected: "INFO] test-component: info message test 123",
		},
		{
			name:     "Warning message",
			method:   logger.Warning,
			level:    WARNING,
			message:  "warning message",
			args:     []interface{}{},
			expected: "WARNING] test-component: warning message",
		},
		{
			name:     "Error message",
			method:   logger.Error,
			level:    ERROR,
			message:  "error message",
			args:     []interface{}{},
			expected: "ERROR] test-component: error message",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf.Reset()
			tt.method(tt.message, tt.args...)

			output := buf.String()
			if !strings.Contains(output, tt.expected) {
				t.Errorf("Expected log output to contain %q, got %q", tt.expected, output)
			}
		})
	}
}

func TestLogger_LoggingLevelFiltering(t *testing.T) {
	var buf bytes.Buffer

	tests := []struct {
		name        string
		loggerLevel LogLevel
		logMethod   string
		shouldLog   bool
	}{
		// DEBUG level logger should log everything
		{"DEBUG logger logs DEBUG", DEBUG, "Debug", true},
		{"DEBUG logger logs INFO", DEBUG, "Info", true},
		{"DEBUG logger logs WARNING", DEBUG, "Warning", true},
		{"DEBUG logger logs ERROR", DEBUG, "Error", true},

		// INFO level logger should not log DEBUG
		{"INFO logger skips DEBUG", INFO, "Debug", false},
		{"INFO logger logs INFO", INFO, "Info", true},
		{"INFO logger logs WARNING", INFO, "Warning", true},
		{"INFO logger logs ERROR", INFO, "Error", true},

		// WARNING level logger should only log WARNING and ERROR
		{"WARNING logger skips DEBUG", WARNING, "Debug", false},
		{"WARNING logger skips INFO", WARNING, "Info", false},
		{"WARNING logger logs WARNING", WARNING, "Warning", true},
		{"WARNING logger logs ERROR", WARNING, "Error", true},

		// ERROR level logger should only log ERROR
		{"ERROR logger skips DEBUG", ERROR, "Debug", false},
		{"ERROR logger skips INFO", ERROR, "Info", false},
		{"ERROR logger skips WARNING", ERROR, "Warning", false},
		{"ERROR logger logs ERROR", ERROR, "Error", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf.Reset()
			logger := NewLogger("test", tt.loggerLevel)
			logger.logger = log.New(&buf, "", 0)

			// Call the appropriate log method
			switch tt.logMethod {
			case "Debug":
				logger.Debug("test message")
			case "Info":
				logger.Info("test message")
			case "Warning":
				logger.Warning("test message")
			case "Error":
				logger.Error("test message")
			}

			output := buf.String()
			hasOutput := len(strings.TrimSpace(output)) > 0

			if tt.shouldLog && !hasOutput {
				t.Errorf("Expected log output but got none")
			}
			if !tt.shouldLog && hasOutput {
				t.Errorf("Expected no log output but got: %q", output)
			}
		})
	}
}

func TestInitGlobalLogger(t *testing.T) {
	// Reset global logger
	globalLoggerPtr.Store(nil)

	component := "global-test"
	level := WARNING

	InitGlobalLogger(component, level)

	if globalLoggerPtr.Load() == nil {
		t.Error("InitGlobalLogger() did not initialize global logger")
		return
	}

	if globalLoggerPtr.Load().component != component {
		t.Errorf("InitGlobalLogger() component = %v, want %v", globalLoggerPtr.Load().component, component)
	}
	if got := LogLevel(globalLoggerPtr.Load().level.Load()); got != level {
		t.Errorf("InitGlobalLogger() level = %v, want %v", got, level)
	}

	// Reset for other tests
	globalLoggerPtr.Store(nil)
}

func TestSetGlobalLevel_GetGlobalLevel(t *testing.T) {
	// Test with no global logger
	globalLoggerPtr.Store(nil)
	if got := GetGlobalLevel(); got != INFO {
		t.Errorf("GetGlobalLevel() with no global logger = %v, want %v", got, INFO)
	}

	// SetGlobalLevel should not panic with no global logger
	SetGlobalLevel(DEBUG)

	// Initialize global logger and test
	InitGlobalLogger("test", INFO)

	if got := GetGlobalLevel(); got != INFO {
		t.Errorf("GetGlobalLevel() = %v, want %v", got, INFO)
	}

	SetGlobalLevel(ERROR)
	if got := GetGlobalLevel(); got != ERROR {
		t.Errorf("After SetGlobalLevel(ERROR), GetGlobalLevel() = %v, want %v", got, ERROR)
	}

	// Reset for other tests
	globalLoggerPtr.Store(nil)
}

func TestGlobalLoggingFunctions(t *testing.T) {
	var buf bytes.Buffer

	// Test with no global logger (should not panic)
	globalLoggerPtr.Store(nil)
	Debug("test")
	Info("test")
	Warning("test")
	Error("test")

	// Initialize global logger for testing
	InitGlobalLogger("global", DEBUG)
	globalLoggerPtr.Load().logger = log.New(&buf, "", 0)

	tests := []struct {
		name     string
		function func(string, ...interface{})
		message  string
		expected string
	}{
		{
			name:     "Global Debug",
			function: Debug,
			message:  "global debug",
			expected: "DEBUG] global: global debug",
		},
		{
			name:     "Global Info",
			function: Info,
			message:  "global info",
			expected: "INFO] global: global info",
		},
		{
			name:     "Global Warning",
			function: Warning,
			message:  "global warning",
			expected: "WARNING] global: global warning",
		},
		{
			name:     "Global Error",
			function: Error,
			message:  "global error",
			expected: "ERROR] global: global error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf.Reset()
			tt.function(tt.message)

			output := buf.String()
			if !strings.Contains(output, tt.expected) {
				t.Errorf("Expected global log output to contain %q, got %q", tt.expected, output)
			}
		})
	}

	// Reset for other tests
	globalLoggerPtr.Store(nil)
}

func TestLogLevelFromEnv(t *testing.T) {
	tests := []struct {
		name         string
		envVar       string
		envValue     string
		defaultLevel LogLevel
		expected     LogLevel
	}{
		{
			name:         "environment variable set to DEBUG",
			envVar:       "LOG_LEVEL",
			envValue:     "DEBUG",
			defaultLevel: INFO,
			expected:     DEBUG,
		},
		{
			name:         "environment variable set to ERROR",
			envVar:       "APP_LOG_LEVEL",
			envValue:     "error",
			defaultLevel: INFO,
			expected:     ERROR,
		},
		{
			name:         "environment variable not set uses default",
			envVar:       "MISSING_LOG_LEVEL",
			envValue:     "",
			defaultLevel: WARNING,
			expected:     WARNING,
		},
		{
			name:         "invalid environment variable uses default",
			envVar:       "LOG_LEVEL",
			envValue:     "INVALID",
			defaultLevel: ERROR,
			expected:     INFO, // ParseLogLevel returns INFO for invalid values
		},
		{
			name:         "empty environment variable uses default",
			envVar:       "LOG_LEVEL",
			envValue:     "",
			defaultLevel: DEBUG,
			expected:     DEBUG,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clear the environment variable first
			os.Unsetenv(tt.envVar)

			// Set if not empty
			if tt.envValue != "" {
				os.Setenv(tt.envVar, tt.envValue)
			}

			got := LogLevelFromEnv(tt.envVar, tt.defaultLevel)
			if got != tt.expected {
				t.Errorf("LogLevelFromEnv() = %v, want %v", got, tt.expected)
			}

			// Clean up
			os.Unsetenv(tt.envVar)
		})
	}
}

func TestLogger_LogFormat(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger("format-test", INFO)
	logger.logger = log.New(&buf, "", 0)

	logger.Info("test message")

	output := buf.String()

	// Check that output contains expected components
	expectedComponents := []string{
		"[INFO]",
		"format-test:",
		"test message",
	}

	for _, component := range expectedComponents {
		if !strings.Contains(output, component) {
			t.Errorf("Log output missing component %q, got: %q", component, output)
		}
	}

	// Check basic timestamp format (should contain date-like pattern)
	if !strings.Contains(output, "/") || !strings.Contains(output, ":") {
		t.Errorf("Log output appears to be missing timestamp, got: %q", output)
	}
}

func TestLogger_ConcurrentSafety(t *testing.T) {
	logger := NewLogger("concurrent-test", DEBUG)

	// Test that multiple goroutines can log concurrently without panic
	done := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		go func(id int) {
			defer func() { done <- true }()
			logger.Debug("Debug message from goroutine %d", id)
			logger.Info("Info message from goroutine %d", id)
			logger.Warning("Warning message from goroutine %d", id)
			logger.Error("Error message from goroutine %d", id)
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}

	// If we reach here without panic, the test passes
}

func TestLogger_SetLevelConcurrentSafety(t *testing.T) {
	logger := NewLogger("level-test", INFO)

	done := make(chan bool, 5)

	// Multiple goroutines setting level concurrently
	for i := 0; i < 5; i++ {
		go func(id int) {
			defer func() { done <- true }()
			levels := []LogLevel{DEBUG, INFO, WARNING, ERROR}
			level := levels[id%len(levels)]
			logger.SetLevel(level)
			_ = logger.GetLevel()
		}(i)
	}

	// Wait for completion
	for i := 0; i < 5; i++ {
		<-done
	}

	// Verify final level is one of the valid levels
	finalLevel := logger.GetLevel()
	validLevels := []LogLevel{DEBUG, INFO, WARNING, ERROR}
	isValid := false
	for _, level := range validLevels {
		if finalLevel == level {
			isValid = true
			break
		}
	}

	if !isValid {
		t.Errorf("Final log level %v is not valid", finalLevel)
	}
}

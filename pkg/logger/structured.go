package logger

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"
)

// StructuredLogger provides structured logging with multiple outputs
type StructuredLogger struct {
	component string
	agentID   string
	level     LogLevel
	outputs   []LogOutput
	mutex     sync.RWMutex
	context   map[string]interface{}
}

// NewStructuredLogger creates a new structured logger
func NewStructuredLogger(config LoggerConfig) *StructuredLogger {
	return &StructuredLogger{
		component: config.Component,
		agentID:   config.AgentID,
		level:     config.Level,
		outputs:   config.Outputs,
		context:   make(map[string]interface{}),
	}
}

// Trace logs a trace message (most verbose, below Debug)
func (l *StructuredLogger) Trace(format string, args ...interface{}) {
	l.log(TRACE, format, args...)
}

// Debug logs a debug message
func (l *StructuredLogger) Debug(format string, args ...interface{}) {
	l.log(DEBUG, format, args...)
}

// Info logs an info message
func (l *StructuredLogger) Info(format string, args ...interface{}) {
	l.log(INFO, format, args...)
}

// Warning logs a warning message
func (l *StructuredLogger) Warning(format string, args ...interface{}) {
	l.log(WARNING, format, args...)
}

// Error logs an error message
func (l *StructuredLogger) Error(format string, args ...interface{}) {
	l.log(ERROR, format, args...)
}

// WithContext creates a new logger with additional context
func (l *StructuredLogger) WithContext(ctx map[string]interface{}) *StructuredLogger {
	l.mutex.RLock()
	defer l.mutex.RUnlock()

	// Copy current context
	newContext := make(map[string]interface{})
	for k, v := range l.context {
		newContext[k] = v
	}

	// Add new context
	for k, v := range ctx {
		newContext[k] = v
	}

	return &StructuredLogger{
		component: l.component,
		agentID:   l.agentID,
		level:     l.level,
		outputs:   l.outputs,
		context:   newContext,
	}
}

// SetLevel updates the log level
func (l *StructuredLogger) SetLevel(level LogLevel) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	l.level = level
}

// GetLevel returns the current log level
func (l *StructuredLogger) GetLevel() LogLevel {
	l.mutex.RLock()
	defer l.mutex.RUnlock()
	return l.level
}

// AddOutput adds a new output destination
func (l *StructuredLogger) AddOutput(output LogOutput) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	l.outputs = append(l.outputs, output)
}

// RemoveOutput removes an output destination by name
func (l *StructuredLogger) RemoveOutput(name string) {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	filtered := make([]LogOutput, 0)
	for _, output := range l.outputs {
		if output.Name() != name {
			filtered = append(filtered, output)
		}
	}
	l.outputs = filtered
}

// Close closes all output destinations
func (l *StructuredLogger) Close() error {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	var lastErr error
	for _, output := range l.outputs {
		if err := output.Close(); err != nil {
			lastErr = err
		}
	}
	return lastErr
}

// log is the internal logging function
func (l *StructuredLogger) log(level LogLevel, format string, args ...interface{}) {
	l.mutex.RLock()
	currentLevel := l.level
	l.mutex.RUnlock()

	// Filter based on log level
	if level < currentLevel {
		return
	}

	// Create log entry
	logEntry := StructuredLog{
		Timestamp: time.Now(),
		Level:     level.String(),
		Component: l.component,
		Message:   fmt.Sprintf(format, args...),
		AgentID:   l.agentID,
		Source:    "agent",
	}

	// Add context if present
	l.mutex.RLock()
	if len(l.context) > 0 {
		logEntry.Context = make(map[string]interface{})
		for k, v := range l.context {
			logEntry.Context[k] = v
		}
	}
	l.mutex.RUnlock()

	// Add stack trace for errors
	if level == ERROR {
		logEntry.StackTrace = l.getStackTrace()
	}

	// Write to all outputs
	l.mutex.RLock()
	outputs := l.outputs
	l.mutex.RUnlock()

	for _, output := range outputs {
		if err := output.Write(logEntry); err != nil {
			// Fallback to stderr if output fails
			fmt.Fprintf(os.Stderr, "Failed to write log to %s: %v\n", output.Name(), err)
		}
	}
}

// getStackTrace captures the current stack trace
func (l *StructuredLogger) getStackTrace() string {
	const depth = 32
	var pcs [depth]uintptr
	n := runtime.Callers(3, pcs[:])
	frames := runtime.CallersFrames(pcs[:n])

	var trace strings.Builder
	for {
		frame, more := frames.Next()
		trace.WriteString(fmt.Sprintf("%s\n\t%s:%d\n", frame.Function, frame.File, frame.Line))
		if !more {
			break
		}
	}
	return trace.String()
}

// Global structured logger instance (separate from logger.go's simple logger)
var globalStructuredLogger *StructuredLogger
var globalStructuredLoggerMutex sync.RWMutex

// SetGlobalLogger sets the global structured logger instance
func SetGlobalLogger(logger *StructuredLogger) {
	globalStructuredLoggerMutex.Lock()
	defer globalStructuredLoggerMutex.Unlock()
	globalStructuredLogger = logger
}

// GetGlobalLogger returns the global structured logger instance
func GetGlobalLogger() *StructuredLogger {
	globalStructuredLoggerMutex.RLock()
	defer globalStructuredLoggerMutex.RUnlock()
	return globalStructuredLogger
}

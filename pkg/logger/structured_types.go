package logger

import (
	"time"
)

// Note: LogLevel, DEBUG, INFO, WARNING, ERROR constants and their methods
// are defined in logger.go and reused here for backward compatibility

// StructuredLog represents a single log entry with structured data
type StructuredLog struct {
	Timestamp  time.Time              `json:"timestamp"`
	Level      string                 `json:"level"`
	Component  string                 `json:"component"`
	Message    string                 `json:"message"`
	Context    map[string]interface{} `json:"context,omitempty"`
	AgentID    string                 `json:"agent_id,omitempty"`
	StackTrace string                 `json:"stack_trace,omitempty"`
	Source     string                 `json:"source,omitempty"` // console, dmesg, journalctl, wg-show
}

// LogOutput defines the interface for log output destinations
type LogOutput interface {
	// Write writes a log entry to the output destination
	Write(log StructuredLog) error
	// Close closes the output destination
	Close() error
	// Name returns the output destination name
	Name() string
}

// LoggerConfig holds configuration for a structured logger
type LoggerConfig struct {
	Component    string
	AgentID      string
	Level        LogLevel
	Outputs      []LogOutput
	EnableLocal  bool
	EnableRemote bool
}

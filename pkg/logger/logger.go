package logger

import (
	"fmt"
	"log"
	"os"
	"strings"
	"sync/atomic"
	"time"
)

// LogLevel represents the logging level
type LogLevel int

const (
	TRACE   LogLevel = -1
	DEBUG   LogLevel = 0
	INFO    LogLevel = 1
	WARNING LogLevel = 2
	ERROR   LogLevel = 3
)

// String returns the string representation of the log level
func (l LogLevel) String() string {
	switch l {
	case TRACE:
		return "TRACE"
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARNING:
		return "WARNING"
	case ERROR:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

// ParseLogLevel parses a string into a LogLevel
func ParseLogLevel(level string) LogLevel {
	switch strings.ToUpper(level) {
	case "TRACE":
		return TRACE
	case "DEBUG":
		return DEBUG
	case "INFO":
		return INFO
	case "WARNING":
		return WARNING
	case "ERROR":
		return ERROR
	default:
		return INFO
	}
}

// Logger represents a structured logger.
// level is stored atomically so SetLevel/GetLevel and the level-gate reads
// in each log method are race-free under concurrent reconfiguration.
type Logger struct {
	level     atomic.Int32
	component string
	logger    *log.Logger
}

// NewLogger creates a new logger instance
func NewLogger(component string, level LogLevel) *Logger {
	l := &Logger{
		component: component,
		logger:    log.New(os.Stdout, "", 0),
	}
	// #nosec G115 -- LogLevel is a small enum (0..5), cannot overflow int32
	l.level.Store(int32(level))
	return l
}

// SetLevel updates the logging level
func (l *Logger) SetLevel(level LogLevel) {
	// #nosec G115 -- LogLevel is a small enum (0..5), cannot overflow int32
	l.level.Store(int32(level))
}

// GetLevel returns the current logging level
func (l *Logger) GetLevel() LogLevel {
	return LogLevel(l.level.Load())
}

// Trace logs a trace message (most verbose, below Debug)
func (l *Logger) Trace(format string, args ...interface{}) {
	if LogLevel(l.level.Load()) <= TRACE {
		l.log(TRACE, format, args...)
	}
}

// Debug logs a debug message
func (l *Logger) Debug(format string, args ...interface{}) {
	if LogLevel(l.level.Load()) <= DEBUG {
		l.log(DEBUG, format, args...)
	}
}

// Info logs an info message
func (l *Logger) Info(format string, args ...interface{}) {
	if LogLevel(l.level.Load()) <= INFO {
		l.log(INFO, format, args...)
	}
}

// Warning logs a warning message
func (l *Logger) Warning(format string, args ...interface{}) {
	if LogLevel(l.level.Load()) <= WARNING {
		l.log(WARNING, format, args...)
	}
}

// Error logs an error message
func (l *Logger) Error(format string, args ...interface{}) {
	if LogLevel(l.level.Load()) <= ERROR {
		l.log(ERROR, format, args...)
	}
}

// log formats and outputs the log message
func (l *Logger) log(level LogLevel, format string, args ...interface{}) {
	timestamp := time.Now().Format("2006/01/02 15:04:05")
	message := fmt.Sprintf(format, args...)
	logLine := fmt.Sprintf("%s [%s] %s: %s", timestamp, level.String(), l.component, message)
	l.logger.Println(logLine)
}

// Global logger instance. Atomic: tests (and InitGlobalLogger) replace it
// while other goroutines log, which the race detector flagged.
var globalLoggerPtr atomic.Pointer[Logger]

// InitGlobalLogger initializes the global logger
func InitGlobalLogger(component string, level LogLevel) {
	globalLoggerPtr.Store(NewLogger(component, level))
}

// SetGlobalLevel sets the global logging level
func SetGlobalLevel(level LogLevel) {
	if globalLogger := globalLoggerPtr.Load(); globalLogger != nil {
		globalLogger.SetLevel(level)
	}
}

// GetGlobalLevel returns the current global logging level
func GetGlobalLevel() LogLevel {
	if globalLogger := globalLoggerPtr.Load(); globalLogger != nil {
		return globalLogger.GetLevel()
	}
	return INFO
}

// Global logging functions - now use structured logger if available
func Trace(format string, args ...interface{}) {
	structuredLogger := GetGlobalLogger()
	if structuredLogger != nil {
		structuredLogger.Trace(format, args...)
		return
	}

	if globalLogger := globalLoggerPtr.Load(); globalLogger != nil {
		globalLogger.Trace(format, args...)
	}
}

func Debug(format string, args ...interface{}) {
	// Use structured logger if available
	structuredLogger := GetGlobalLogger()
	if structuredLogger != nil {
		structuredLogger.Debug(format, args...)
		return
	}

	// Fallback to simple logger
	if globalLogger := globalLoggerPtr.Load(); globalLogger != nil {
		globalLogger.Debug(format, args...)
	}
}

func Info(format string, args ...interface{}) {
	// Use structured logger if available
	structuredLogger := GetGlobalLogger()
	if structuredLogger != nil {
		structuredLogger.Info(format, args...)
		return
	}

	// Fallback to simple logger
	if globalLogger := globalLoggerPtr.Load(); globalLogger != nil {
		globalLogger.Info(format, args...)
	}
}

func Warning(format string, args ...interface{}) {
	// Use structured logger if available
	structuredLogger := GetGlobalLogger()
	if structuredLogger != nil {
		structuredLogger.Warning(format, args...)
		return
	}

	// Fallback to simple logger
	if globalLogger := globalLoggerPtr.Load(); globalLogger != nil {
		globalLogger.Warning(format, args...)
	}
}

func Error(format string, args ...interface{}) {
	// Use structured logger if available
	structuredLogger := GetGlobalLogger()
	if structuredLogger != nil {
		structuredLogger.Error(format, args...)
		return
	}

	// Fallback to simple logger
	if globalLogger := globalLoggerPtr.Load(); globalLogger != nil {
		globalLogger.Error(format, args...)
	}
}

// LogLevelFromEnv gets log level from environment variable
func LogLevelFromEnv(envVar string, defaultLevel LogLevel) LogLevel {
	levelStr := os.Getenv(envVar)
	if levelStr == "" {
		return defaultLevel
	}
	return ParseLogLevel(levelStr)
}

package main

import (
	"fmt"
	"os"
	"sync"
	"time"
)

// Logger provides timestamped console + file logging
type Logger struct {
	verbose bool
	mu      sync.Mutex
	logFile *os.File
}

// NewLogger creates a new logger
func NewLogger(verbose bool) *Logger {
	return &Logger{verbose: verbose}
}

// EnableFileLogging opens a log file for writing (appends)
func (l *Logger) EnableFileLogging(path string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	// #nosec G304 -- privycs-connect reads its own config/state/update file at an internal path
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to open log file %s: %v\n", path, err)
		return
	}
	l.logFile = f
}

// Close closes the log file
func (l *Logger) Close() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.logFile != nil {
		_ = l.logFile.Close()
		l.logFile = nil
	}
}

func (l *Logger) timestamp() string {
	return time.Now().Format("15:04:05")
}

func (l *Logger) write(level, format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	line := fmt.Sprintf("[%s] %s%s\n", l.timestamp(), level, msg)
	fmt.Print(line)

	l.mu.Lock()
	defer l.mu.Unlock()
	if l.logFile != nil {
		_, _ = l.logFile.WriteString(line)
	}
}

// Info logs an informational message
func (l *Logger) Info(format string, args ...interface{}) {
	l.write("", format, args...)
}

// Warning logs a warning message
func (l *Logger) Warning(format string, args ...interface{}) {
	l.write("WARN: ", format, args...)
}

// Error logs an error message
func (l *Logger) Error(format string, args ...interface{}) {
	l.write("ERROR: ", format, args...)
}

// Debug logs a debug message (only in verbose mode)
func (l *Logger) Debug(format string, args ...interface{}) {
	if !l.verbose {
		return
	}
	l.write("DEBUG: ", format, args...)
}

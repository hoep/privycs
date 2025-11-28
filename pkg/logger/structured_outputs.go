package logger

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
)

// ConsoleOutput writes logs to stdout with human-readable formatting
type ConsoleOutput struct {
	mutex sync.Mutex
}

// NewConsoleOutput creates a new console output
func NewConsoleOutput() *ConsoleOutput {
	return &ConsoleOutput{}
}

// Write writes a log entry to stdout
func (c *ConsoleOutput) Write(log StructuredLog) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	// Format: 2025-11-16T14:32:15.123+01:00 [INFO] [component] message
	timestamp := log.Timestamp.Format("2006-01-02T15:04:05.000Z07:00")

	// Add context if present
	contextStr := ""
	if len(log.Context) > 0 {
		contextJSON, _ := json.Marshal(log.Context)
		contextStr = fmt.Sprintf(" %s", string(contextJSON))
	}

	// Add source if present
	sourceStr := ""
	if log.Source != "" {
		sourceStr = fmt.Sprintf(" [%s]", log.Source)
	}

	fmt.Fprintf(os.Stdout, "%s [%s] [%s]%s %s%s\n",
		timestamp,
		log.Level,
		log.Component,
		sourceStr,
		log.Message,
		contextStr,
	)

	return nil
}

// Close closes the console output (no-op)
func (c *ConsoleOutput) Close() error {
	return nil
}

// Name returns the output name
func (c *ConsoleOutput) Name() string {
	return "console"
}

// WebSocketOutput sends logs to gateway via WebSocket
type WebSocketOutput struct {
	batcher LogBatcher
	mutex   sync.Mutex
}

// LogBatcher defines the interface for batching logs before sending
type LogBatcher interface {
	AddLog(log StructuredLog)
	Flush()
	Stop()
}

// NewWebSocketOutput creates a new WebSocket output
func NewWebSocketOutput(batcher LogBatcher) *WebSocketOutput {
	return &WebSocketOutput{
		batcher: batcher,
	}
}

// Write adds a log entry to the batch queue for WebSocket transmission
func (w *WebSocketOutput) Write(log StructuredLog) error {
	if w.batcher == nil {
		return fmt.Errorf("batcher not initialized")
	}

	w.mutex.Lock()
	defer w.mutex.Unlock()

	w.batcher.AddLog(log)
	return nil
}

// Close stops the WebSocket output and flushes remaining logs
func (w *WebSocketOutput) Close() error {
	if w.batcher != nil {
		w.batcher.Flush()
		w.batcher.Stop()
	}
	return nil
}

// Name returns the output name
func (w *WebSocketOutput) Name() string {
	return "websocket"
}

// FileOutput writes logs to a file with optional rotation
type FileOutput struct {
	file     *os.File
	filePath string
	mutex    sync.Mutex
}

// NewFileOutput creates a new file output
// filePath: path to the log file (directories will be created if needed)
func NewFileOutput(filePath string) (*FileOutput, error) {
	// Create directory if it doesn't exist
	dir := filePath[:len(filePath)-len(filePath[len(filePath)-1:])]
	for i := len(filePath) - 1; i >= 0; i-- {
		if filePath[i] == '/' {
			dir = filePath[:i]
			break
		}
	}

	if dir != "" {
		// #nosec G301 -- log directory needs 0755 for service access
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create log directory: %w", err)
		}
	}

	// Open file in append mode, create if not exists
	// #nosec G302 G304 -- log file path is from configuration, not user input; 0644 is appropriate for log files
	file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open log file: %w", err)
	}

	return &FileOutput{
		file:     file,
		filePath: filePath,
	}, nil
}

// Write writes a log entry to the file in JSON format
func (f *FileOutput) Write(log StructuredLog) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	// Serialize log as JSON
	logJSON, err := json.Marshal(log)
	if err != nil {
		return fmt.Errorf("failed to marshal log: %w", err)
	}

	// Write to file with newline
	if _, err := f.file.Write(append(logJSON, '\n')); err != nil {
		return fmt.Errorf("failed to write log: %w", err)
	}

	// Sync to disk for important logs (can be optimized later with buffering)
	if log.Level == "ERROR" || log.Level == "WARNING" {
		_ = f.file.Sync()
	}

	return nil
}

// Close closes the file output
func (f *FileOutput) Close() error {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	if f.file != nil {
		// Final sync before close
		_ = f.file.Sync()
		return f.file.Close()
	}
	return nil
}

// Name returns the output name
func (f *FileOutput) Name() string {
	return "file"
}

// Sync forces a write of buffered data to disk
func (f *FileOutput) Sync() error {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	if f.file != nil {
		return f.file.Sync()
	}
	return nil
}

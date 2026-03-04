package main

import (
	"log"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// AgentLogBatcher batches structured logs before sending to gateway
// CLAUDE.md Compliance: WebSocket-only communication, no direct database access
type AgentLogBatcher struct {
	logs          []logger.StructuredLog
	mutex         sync.Mutex
	batchSize     int
	flushInterval time.Duration
	wsAgent       *WebSocketAgent
	shutdownCh    chan struct{}
	wg            sync.WaitGroup
	localBuffer   *LogRingBuffer
}

// LogRingBuffer provides resilient log storage when gateway is unavailable
type LogRingBuffer struct {
	logs     []logger.StructuredLog
	maxSize  int
	writePos int
	readPos  int
	count    int
	mutex    sync.RWMutex
}

// NewLogRingBuffer creates a new ring buffer for log storage
func NewLogRingBuffer(maxSize int) *LogRingBuffer {
	return &LogRingBuffer{
		logs:    make([]logger.StructuredLog, maxSize),
		maxSize: maxSize,
	}
}

// Add adds a log to the ring buffer
func (rb *LogRingBuffer) Add(log logger.StructuredLog) {
	rb.mutex.Lock()
	defer rb.mutex.Unlock()

	rb.logs[rb.writePos] = log
	rb.writePos = (rb.writePos + 1) % rb.maxSize

	if rb.count < rb.maxSize {
		rb.count++
	} else {
		// Buffer full, advance read position (FIFO)
		rb.readPos = (rb.readPos + 1) % rb.maxSize
	}
}

// DrainAll retrieves all logs from the buffer
func (rb *LogRingBuffer) DrainAll() []logger.StructuredLog {
	rb.mutex.Lock()
	defer rb.mutex.Unlock()

	if rb.count == 0 {
		return nil
	}

	result := make([]logger.StructuredLog, rb.count)
	pos := rb.readPos

	for i := 0; i < rb.count; i++ {
		result[i] = rb.logs[pos]
		pos = (pos + 1) % rb.maxSize
	}

	// Reset buffer
	rb.count = 0
	rb.readPos = 0
	rb.writePos = 0

	return result
}

// IsFull returns true if the buffer is full
func (rb *LogRingBuffer) IsFull() bool {
	rb.mutex.RLock()
	defer rb.mutex.RUnlock()
	return rb.count >= rb.maxSize
}

// Count returns the number of logs in the buffer
func (rb *LogRingBuffer) Count() int {
	rb.mutex.RLock()
	defer rb.mutex.RUnlock()
	return rb.count
}

// NewAgentLogBatcher creates a new log batcher for agent
func NewAgentLogBatcher(wsAgent *WebSocketAgent, batchSize int, flushInterval time.Duration) *AgentLogBatcher {
	return &AgentLogBatcher{
		logs:          make([]logger.StructuredLog, 0, batchSize),
		batchSize:     batchSize,
		flushInterval: flushInterval,
		wsAgent:       wsAgent,
		shutdownCh:    make(chan struct{}),
		localBuffer:   NewLogRingBuffer(10000), // 10k logs offline buffer
	}
}

// Start starts the batch processor
func (b *AgentLogBatcher) Start() {
	b.wg.Add(1)
	go b.processBatches()
	log.Printf("[INFO] AgentLogBatcher started (batch_size=%d, flush_interval=%v)", b.batchSize, b.flushInterval)
}

// Stop stops the batch processor and flushes remaining logs
func (b *AgentLogBatcher) Stop() {
	close(b.shutdownCh)

	// Wait with timeout to prevent shutdown hang
	done := make(chan struct{})
	go func() {
		b.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		// Clean shutdown completed
	case <-time.After(2 * time.Second):
		// Timeout - goroutine is stuck, proceed anyway
		// Logs will be lost but process can exit cleanly
		return
	}
}

// AddLog adds a log entry to the batch
// Implements logger.LogBatcher interface
func (b *AgentLogBatcher) AddLog(logEntry logger.StructuredLog) {
	b.mutex.Lock()
	defer b.mutex.Unlock()

	b.logs = append(b.logs, logEntry)

	// Flush if batch size reached
	if len(b.logs) >= b.batchSize {
		b.flushLocked()
	}
}

// Flush manually flushes the current batch
func (b *AgentLogBatcher) Flush() {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	b.flushLocked()
}

// flushLocked flushes logs without acquiring lock (caller must hold lock)
func (b *AgentLogBatcher) flushLocked() {
	if len(b.logs) == 0 {
		return
	}

	// Check if WebSocket is connected
	if b.wsAgent == nil || !b.wsAgent.IsConnected() {
		// Gateway not available - store in local buffer
		for _, logEntry := range b.logs {
			b.localBuffer.Add(logEntry)
		}
		// CRITICAL: Use standard log here, NOT logger.* — calling logger.Warning()
		// from inside the logging pipeline causes recursive mutex deadlock:
		// WebSocketOutput.Write() [holds mutex] → AddLog() → flushLocked() →
		// logger.Warning() → WebSocketOutput.Write() [deadlock on mutex]
		log.Printf("[WARNING] Gateway unavailable, buffered %d logs locally (buffer size: %d)",
			len(b.logs), b.localBuffer.Count())
		b.logs = b.logs[:0]
		return
	}

	// Send logs to gateway
	b.sendBatch(b.logs)
	b.logs = b.logs[:0]
}

// sendBatch sends a batch of logs to the gateway via WebSocket
func (b *AgentLogBatcher) sendBatch(logs []logger.StructuredLog) {
	if len(logs) == 0 {
		return
	}

	// Convert logs to interface{} array for JSON serialization
	logsInterface := make([]interface{}, len(logs))
	for i, logEntry := range logs {
		logsInterface[i] = map[string]interface{}{
			"timestamp":   logEntry.Timestamp.Format(time.RFC3339),
			"level":       logEntry.Level,
			"component":   logEntry.Component,
			"message":     logEntry.Message,
			"context":     logEntry.Context,
			"agent_id":    logEntry.AgentID,
			"stack_trace": logEntry.StackTrace,
			"source":      logEntry.Source,
		}
	}

	// Create WebSocket message
	msg := GatewayMessage{
		Type:      "agent_log_batch",
		AgentID:   b.wsAgent.config.AgentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"logs":         logsInterface,
			"count":        len(logs),
			"period_start": logs[0].Timestamp.Format(time.RFC3339),
			"period_end":   logs[len(logs)-1].Timestamp.Format(time.RFC3339),
		},
	}

	// Send via WebSocket — use standard log to avoid recursive deadlock
	if err := b.wsAgent.SendMessage(msg); err != nil {
		log.Printf("[ERROR] Failed to send log batch: %v", err)
	}
}

// processBatches runs the periodic flush loop
func (b *AgentLogBatcher) processBatches() {
	defer b.wg.Done()

	ticker := time.NewTicker(b.flushInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			// Periodic flush
			b.Flush()

			// Try to send buffered logs if gateway is available
			b.flushBufferedLogs()

		case <-b.shutdownCh:
			// Final flush before shutdown
			b.Flush()
			return
		}
	}
}

// flushBufferedLogs sends locally buffered logs when gateway becomes available
func (b *AgentLogBatcher) flushBufferedLogs() {
	if b.wsAgent == nil || !b.wsAgent.IsConnected() {
		return
	}

	bufferedLogs := b.localBuffer.DrainAll()
	if len(bufferedLogs) == 0 {
		return
	}

	// Use standard log to avoid recursive deadlock in logging pipeline
	log.Printf("[INFO] Gateway reconnected, transmitting %d buffered logs", len(bufferedLogs))

	// Send in batches
	for i := 0; i < len(bufferedLogs); i += b.batchSize {
		end := i + b.batchSize
		if end > len(bufferedLogs) {
			end = len(bufferedLogs)
		}

		batch := bufferedLogs[i:end]
		b.sendBatch(batch)
	}
}

// GetBufferedCount returns the number of logs in the local buffer
func (b *AgentLogBatcher) GetBufferedCount() int {
	return b.localBuffer.Count()
}

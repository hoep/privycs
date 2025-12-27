package main

import (
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// InitializeStructuredLogging initializes the global structured logger for the agent
// CLAUDE.md Compliance: WebSocket-only communication, proper logger configuration
// Note: Structured logs are sent via WebSocket to Gateway and stored in PostgreSQL.
// File-based structured logging was removed to avoid duplicate storage.
func (a *Agent) InitializeStructuredLogging() error {
	// Create console output
	consoleOutput := logger.NewConsoleOutput()

	// Create WebSocket output with batcher
	// Logs are sent to Gateway via WebSocket and stored in PostgreSQL agent_logs table
	logBatcher := NewAgentLogBatcher(a.wsAgent, 50, 5*time.Second)
	logBatcher.Start()
	wsOutput := logger.NewWebSocketOutput(logBatcher)

	// Store batcher reference for shutdown
	a.logBatcher = logBatcher

	// Build outputs list (Console for local viewing, WebSocket for persistence in DB)
	outputs := []logger.LogOutput{consoleOutput, wsOutput}

	// Configure structured logger
	config := logger.LoggerConfig{
		Component:    "agent",
		AgentID:      a.serverID,
		Level:        logger.DEBUG, // Default level - include DEBUG logs
		Outputs:      outputs,
		EnableLocal:  true,
		EnableRemote: true,
	}

	// Create and set global logger
	structuredLogger := logger.NewStructuredLogger(config)
	logger.SetGlobalLogger(structuredLogger)

	// Store reference for dynamic updates
	a.structuredLogger = structuredLogger

	logger.Info("Structured logging initialized with Console and WebSocket outputs")

	// NOTE: Do not send test logs here - wait for WebSocket authentication to complete first
	// Test logs will be sent after authentication is confirmed

	return nil
}

// UpdateLogLevel updates the log level at runtime
func (a *Agent) UpdateLogLevel(level string) {
	if a.structuredLogger == nil {
		return
	}

	newLevel := logger.ParseLogLevel(level)
	a.structuredLogger.SetLevel(newLevel)

	logger.Info("Log level updated to: %s", level)
}

// UpdateComponentLogLevel updates log level for a specific component (future enhancement)
func (a *Agent) UpdateComponentLogLevel(component string, level string) {
	// Currently we have a single global logger
	// This can be extended to support per-component loggers
	logger.Info("Component log level update requested: %s -> %s", component, level)
}

// ShutdownLogging gracefully shuts down the logging system
func (a *Agent) ShutdownLogging() {
	if a.logBatcher != nil {
		logger.Info("Flushing remaining logs before shutdown...")
		a.logBatcher.Flush()
		a.logBatcher.Stop()
	}

	if a.structuredLogger != nil {
		_ = a.structuredLogger.Close()
	}
}

// handleLogConfigUpdate handles log configuration updates from gateway
func (w *WebSocketAgent) handleLogConfigUpdate(msg GatewayMessage) {
	globalLevel, _ := msg.Data["global_level"].(string)
	componentLevels, _ := msg.Data["component_levels"].(map[string]interface{})
	enableRemote, _ := msg.Data["enable_remote_logging"].(bool)

	logger.Info("Received log config update: global_level=%s, enable_remote=%v",
		globalLevel, enableRemote)

	// Update global log level
	if globalLevel != "" {
		newLevel := logger.ParseLogLevel(globalLevel)
		if structuredLogger := logger.GetGlobalLogger(); structuredLogger != nil {
			structuredLogger.SetLevel(newLevel)
			logger.Info("Global log level updated to: %s", globalLevel)
		}
	}

	// Handle component-specific levels (future enhancement)
	if len(componentLevels) > 0 {
		for component, level := range componentLevels {
			levelStr, ok := level.(string)
			if ok {
				logger.Info("Component log level: %s -> %s", component, levelStr)
				// TODO: Implement per-component logger registry
			}
		}
	}

	// Enable/disable remote logging
	if !enableRemote {
		// Remove WebSocket output
		if structuredLogger := logger.GetGlobalLogger(); structuredLogger != nil {
			structuredLogger.RemoveOutput("websocket")
			logger.Info("Remote logging disabled")
		}
	}
}

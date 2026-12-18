package main

import (
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// InitializeStructuredLogging initializes the global structured logger for the agent
// CLAUDE.md Compliance: WebSocket-only communication, proper logger configuration
// Note: Structured logs are sent via WebSocket to Gateway and stored in PostgreSQL.
// Remote logging level is configurable to avoid database bloat.
func (a *Agent) InitializeStructuredLogging() error {
	// Load logging configuration
	cfg, _ := loadPrivycsConfig()

	// Determine remote logging settings from config
	enableRemoteLogging := true // Default: enabled
	remoteLogLevel := "WARNING" // Default: only WARNING and ERROR to DB (saves 99%+ space)

	if cfg != nil && cfg.Logging.RemoteLogLevel != "" {
		remoteLogLevel = cfg.Logging.RemoteLogLevel
	}
	if cfg != nil {
		// If explicitly set to false, disable remote logging
		// Note: EnableRemoteLogging defaults to false in Go, so we check if config was loaded
		if cfg.Logging.RemoteLogLevel != "" || cfg.Logging.EnableDebug {
			enableRemoteLogging = cfg.Logging.EnableRemoteLogging
		}
	}

	// Create console output (always enabled for local troubleshooting)
	consoleOutput := logger.NewConsoleOutput()

	// Build outputs list
	outputs := []logger.LogOutput{consoleOutput}

	// Only add WebSocket output if remote logging is enabled
	if enableRemoteLogging {
		logBatcher := NewAgentLogBatcher(a.wsAgent, 50, 5*time.Second)
		logBatcher.Start()
		wsOutput := logger.NewWebSocketOutput(logBatcher)
		outputs = append(outputs, wsOutput)
		a.logBatcher = logBatcher
		if a.wsAgent != nil {
			a.wsAgent.remoteLogOutputMu.Lock()
			a.wsAgent.remoteLogOutput = wsOutput
			a.wsAgent.remoteLogOutputMu.Unlock()
		}
	}

	// Parse the configured log level
	// CRITICAL: Use INFO for global level so console shows INFO logs
	// The remote_log_level only affects what goes to WebSocket/database
	// Using WARNING as global level would filter out all INFO logs from console!
	globalLevel := logger.INFO // Console always shows INFO and above
	if cfg != nil && cfg.Logging.EnableDebug {
		globalLevel = logger.DEBUG
	}

	// Configure structured logger
	config := logger.LoggerConfig{
		Component:    "agent",
		AgentID:      a.serverID,
		Level:        globalLevel, // Use INFO for console, not remote_log_level
		Outputs:      outputs,
		EnableLocal:  true,
		EnableRemote: enableRemoteLogging,
	}

	// Create and set global logger
	structuredLogger := logger.NewStructuredLogger(config)
	logger.SetGlobalLogger(structuredLogger)

	// Store reference for dynamic updates
	a.structuredLogger = structuredLogger

	if enableRemoteLogging {
		logger.Info("Structured logging initialized: remote_level=%s (Console + WebSocket)", remoteLogLevel)
	} else {
		logger.Info("Structured logging initialized: remote logging DISABLED (Console only)")
	}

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

	// Enable/disable remote logging. Switching it on again used to do nothing:
	// only "off" was handled, so remote logs stayed off until a restart.
	w.setRemoteLogging(enableRemote)
}

// setRemoteLogging attaches or detaches the WebSocket log output. An agent
// that started with remote logging off creates the output on first enable.
func (w *WebSocketAgent) setRemoteLogging(enable bool) {
	structuredLogger := logger.GetGlobalLogger()
	if structuredLogger == nil {
		return
	}
	// Remove first in both cases so enabling twice never adds a second output.
	structuredLogger.RemoveOutput("websocket")
	if !enable {
		logger.Info("Remote logging disabled")
		return
	}
	w.remoteLogOutputMu.Lock()
	if w.remoteLogOutput == nil {
		batcher := NewAgentLogBatcher(w, 50, 5*time.Second)
		batcher.Start()
		w.remoteLogOutput = logger.NewWebSocketOutput(batcher)
	}
	out := w.remoteLogOutput
	w.remoteLogOutputMu.Unlock()
	structuredLogger.AddOutput(out)
	logger.Info("Remote logging enabled")
}

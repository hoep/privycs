package logger

import (
	"encoding/json"
	"sync"
)

// LogConfig represents logging configuration
type LogConfig struct {
	Level     LogLevel            `json:"level"`
	Component string              `json:"component"`
	Modules   map[string]LogLevel `json:"modules,omitempty"`
}

// LogConfigManager manages logging configuration across components
type LogConfigManager struct {
	mu               sync.RWMutex
	globalConfig     LogConfig
	componentConfigs map[string]LogConfig
	updateCallbacks  []func(LogConfig)
}

// NewLogConfigManager creates a new log config manager
func NewLogConfigManager() *LogConfigManager {
	return &LogConfigManager{
		globalConfig: LogConfig{
			Level:     INFO,
			Component: "global",
			Modules:   make(map[string]LogLevel),
		},
		componentConfigs: make(map[string]LogConfig),
		updateCallbacks:  make([]func(LogConfig), 0),
	}
}

// SetGlobalConfig sets the global logging configuration
func (lcm *LogConfigManager) SetGlobalConfig(config LogConfig) {
	lcm.mu.Lock()
	defer lcm.mu.Unlock()

	lcm.globalConfig = config

	// Update global logger if initialized
	if globalLogger := globalLoggerPtr.Load(); globalLogger != nil {
		globalLogger.SetLevel(config.Level)
	}

	// Notify callbacks
	for _, callback := range lcm.updateCallbacks {
		go callback(config)
	}
}

// GetGlobalConfig returns the current global configuration
func (lcm *LogConfigManager) GetGlobalConfig() LogConfig {
	lcm.mu.RLock()
	defer lcm.mu.RUnlock()
	return lcm.globalConfig
}

// SetComponentConfig sets configuration for a specific component
func (lcm *LogConfigManager) SetComponentConfig(component string, config LogConfig) {
	lcm.mu.Lock()
	defer lcm.mu.Unlock()

	config.Component = component
	lcm.componentConfigs[component] = config
}

// GetComponentConfig returns configuration for a specific component
func (lcm *LogConfigManager) GetComponentConfig(component string) (LogConfig, bool) {
	lcm.mu.RLock()
	defer lcm.mu.RUnlock()

	config, exists := lcm.componentConfigs[component]
	if !exists {
		// Return global config as fallback
		return lcm.globalConfig, false
	}
	return config, true
}

// RegisterUpdateCallback registers a callback for configuration updates
func (lcm *LogConfigManager) RegisterUpdateCallback(callback func(LogConfig)) {
	lcm.mu.Lock()
	defer lcm.mu.Unlock()
	lcm.updateCallbacks = append(lcm.updateCallbacks, callback)
}

// ToJSON converts log config to JSON
func (lc *LogConfig) ToJSON() ([]byte, error) {
	return json.Marshal(lc)
}

// FromJSON creates log config from JSON
func LogConfigFromJSON(data []byte) (*LogConfig, error) {
	var config LogConfig
	err := json.Unmarshal(data, &config)
	if err != nil {
		return nil, err
	}
	return &config, nil
}

// Global config manager instance
var globalConfigManager *LogConfigManager

// InitGlobalConfigManager initializes the global config manager
func InitGlobalConfigManager() {
	globalConfigManager = NewLogConfigManager()
}

// GetGlobalConfigManager returns the global config manager
func GetGlobalConfigManager() *LogConfigManager {
	if globalConfigManager == nil {
		InitGlobalConfigManager()
	}
	return globalConfigManager
}

// SetGlobalLogConfig sets global logging configuration
func SetGlobalLogConfig(config LogConfig) {
	GetGlobalConfigManager().SetGlobalConfig(config)
}

// GetGlobalLogConfig returns the current global logging configuration
func GetGlobalLogConfig() LogConfig {
	return GetGlobalConfigManager().GetGlobalConfig()
}

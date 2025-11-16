package main

import (
	"github.com/hoep/privycs/pkg/logger"
)

// GetEncryptionKey returns the current encryption key (thread-safe)
func (w *WebSocketAgent) GetEncryptionKey() string {
	w.mutex.RLock()
	defer w.mutex.RUnlock()
	return w.encryptionKey
}

// HasEncryptionKey checks if encryption key is available
func (w *WebSocketAgent) HasEncryptionKey() bool {
	w.mutex.RLock()
	defer w.mutex.RUnlock()
	return w.encryptionKey != ""
}

// notifyEncryptionKeyAvailable notifies other components that encryption key is ready
func (w *WebSocketAgent) notifyEncryptionKeyAvailable() {
	// This will be called by the main agent to activate WireGuard monitor
	logger.Info("Encryption key available - WireGuard monitor can be activated")
}

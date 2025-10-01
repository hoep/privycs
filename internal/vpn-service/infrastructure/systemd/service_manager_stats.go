package systemd

// GetStats returns service manager statistics
func (sm *ServiceManager) GetStats() map[string]interface{} {
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	return map[string]interface{}{
		"cached_services": len(sm.services),
		"service_timeout": sm.serviceTimeout.String(),
	}
}

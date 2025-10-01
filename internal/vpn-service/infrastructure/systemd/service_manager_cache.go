package systemd

import (
	"context"
	"time"
)

// getCachedService gets a service from the cache
func (sm *ServiceManager) getCachedService(serviceName string) *ServiceInfo {
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	return sm.services[serviceName]
}

// updateServiceInCache updates a service in the cache
func (sm *ServiceManager) updateServiceInCache(serviceName string, service *ServiceInfo) {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()

	sm.services[serviceName] = service
}

// updateServiceCache updates the service cache by getting fresh status
func (sm *ServiceManager) updateServiceCache(serviceName string) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		service, err := sm.GetServiceStatus(ctx, serviceName)
		if err == nil {
			sm.updateServiceInCache(serviceName, service)
		}
	}()
}

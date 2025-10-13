package openvpn

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"
)

// GetServerStatus gets the current status of a server instance
func (sm *ServerManager) GetServerStatus(ctx context.Context, serverName string) (*ServerInstance, error) {
	sm.mutex.RLock()
	instance, exists := sm.servers[serverName]
	sm.mutex.RUnlock()

	if !exists {
		return nil, fmt.Errorf("server %s not found", serverName)
	}

	// Update runtime status
	sm.updateServerStatus(instance)

	return instance, nil
}

// ListServers lists all configured server instances
func (sm *ServerManager) ListServers(ctx context.Context) ([]*ServerInstance, error) {
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	var servers []*ServerInstance
	for _, instance := range sm.servers {
		// Update status for each server
		sm.updateServerStatus(instance)
		servers = append(servers, instance)
	}

	return servers, nil
}

// DeleteServer removes a server configuration and stops it if running
func (sm *ServerManager) DeleteServer(ctx context.Context, serverName string) (*ServerOperation, error) {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()

	instance, exists := sm.servers[serverName]
	if !exists {
		return nil, fmt.Errorf("server %s not found", serverName)
	}

	start := time.Now()

	// Stop server if running
	if instance.IsRunning {
		_, err := sm.StopServer(ctx, serverName)
		if err != nil {
			return &ServerOperation{
				Server:    serverName,
				Operation: "delete",
				Success:   false,
				Duration:  time.Since(start),
				Error:     fmt.Sprintf("failed to stop server before deletion: %v", err),
				Timestamp: time.Now(),
			}, err
		}
	}

	// Remove configuration file
	if err := os.Remove(instance.ConfigPath); err != nil && !os.IsNotExist(err) {
		return &ServerOperation{
			Server:    serverName,
			Operation: "delete",
			Success:   false,
			Duration:  time.Since(start),
			Error:     fmt.Sprintf("failed to remove configuration file: %v", err),
			Timestamp: time.Now(),
		}, err
	}

	// Remove log files (best-effort cleanup, errors are non-critical)
	if err := os.Remove(instance.LogPath); err != nil && !os.IsNotExist(err) {
		log.Printf("Warning: Failed to remove log file %s: %v", instance.LogPath, err)
	}
	if err := os.Remove(instance.StatusPath); err != nil && !os.IsNotExist(err) {
		log.Printf("Warning: Failed to remove status file %s: %v", instance.StatusPath, err)
	}
	if err := os.Remove(instance.PidPath); err != nil && !os.IsNotExist(err) {
		log.Printf("Warning: Failed to remove PID file %s: %v", instance.PidPath, err)
	}

	// Remove from servers map
	delete(sm.servers, serverName)

	return &ServerOperation{
		Server:    serverName,
		Operation: "delete",
		Success:   true,
		Duration:  time.Since(start),
		Output:    "Server deleted successfully",
		Timestamp: time.Now(),
	}, nil
}

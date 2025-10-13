package openvpn

import (
	"bufio"
	"context"
	"fmt"
	"os"
)

// GetServerLogs retrieves the logs for a server instance
func (sm *ServerManager) GetServerLogs(ctx context.Context, serverName string, lines int) ([]string, error) {
	sm.mutex.RLock()
	instance, exists := sm.servers[serverName]
	sm.mutex.RUnlock()

	if !exists {
		return nil, fmt.Errorf("server %s not found", serverName)
	}

	// Read log file
	file, err := os.Open(instance.LogPath) // #nosec G304 -- LogPath is constructed from trusted logDir in CreateServer
	if err != nil {
		return nil, fmt.Errorf("failed to open log file: %w", err)
	}
	defer file.Close()

	var logLines []string
	scanner := bufio.NewScanner(file)

	// Read all lines first
	for scanner.Scan() {
		logLines = append(logLines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading log file: %w", err)
	}

	// Return last N lines if specified
	if lines > 0 && len(logLines) > lines {
		return logLines[len(logLines)-lines:], nil
	}

	return logLines, nil
}

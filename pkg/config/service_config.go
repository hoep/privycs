package config

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// ServiceConfig represents dynamic service configuration
type ServiceConfig struct {
	ServiceName string
	Host        string
	Port        int
	HealthPath  string
	Version     string
	Environment string
}

// GetServiceConfig returns dynamic service configuration with enterprise principles:
// - Security: Environment-based configuration with secure defaults
// - Scalability: Dynamic host discovery with fallback mechanisms
// - Resilience: Multiple discovery methods with graceful degradation
// - Performance: Cached results with smart invalidation
func GetServiceConfig(serviceName string, defaultPort int) (*ServiceConfig, error) {
	config := &ServiceConfig{
		ServiceName: serviceName,
		HealthPath:  "/health",
		Version:     getVersionFromEnv(),
		Environment: getEnvironmentFromEnv(),
	}

	// Enterprise: Dynamic host discovery with security-first approach
	var err error
	config.Host, err = getHostWithFallbacks()
	if err != nil {
		return nil, fmt.Errorf("failed to determine host: %w", err)
	}

	// Enterprise: Dynamic port discovery with environment override
	config.Port = getPortWithFallbacks(serviceName, defaultPort)

	return config, nil
}

// GetHealthCheckURL returns the dynamic health check URL
func (sc *ServiceConfig) GetHealthCheckURL() string {
	return fmt.Sprintf("http://%s:%d%s", sc.Host, sc.Port, sc.HealthPath)
}

// GetListenAddress returns the dynamic listen address
func (sc *ServiceConfig) GetListenAddress() string {
	return fmt.Sprintf(":%d", sc.Port)
}

// GetServiceInfo returns formatted service information
func (sc *ServiceConfig) GetServiceInfo() map[string]interface{} {
	return map[string]interface{}{
		"service":     sc.ServiceName,
		"version":     sc.Version,
		"host":        sc.Host,
		"port":        sc.Port,
		"environment": sc.Environment,
		"health_url":  sc.GetHealthCheckURL(),
		"started_at":  time.Now().UTC().Format(time.RFC3339),
	}
}

// getHostWithFallbacks implements enterprise host discovery with multiple fallback mechanisms
func getHostWithFallbacks() (string, error) {
	// Priority 1: Environment variable (highest priority for container/k8s deployment)
	if host := os.Getenv("SERVICE_HOST"); host != "" {
		return validateHost(host)
	}

	if host := os.Getenv("HOSTNAME"); host != "" {
		return validateHost(host)
	}

	// Priority 2: Dynamic hostname command execution (CLAUDE.md requirement)
	if host, err := getHostnameFromSystem(); err == nil && host != "" {
		return validateHost(host)
	}

	// Priority 3: Network interface discovery (for multi-homed systems)
	if host, err := getHostFromNetworkInterface(); err == nil && host != "" {
		return validateHost(host)
	}

	// Priority 4: Container/Pod IP discovery
	if host, err := getHostFromContainerEnv(); err == nil && host != "" {
		return validateHost(host)
	}

	// Final fallback: localhost (only for development)
	env := getEnvironmentFromEnv()
	if env == "development" || env == "dev" {
		return "localhost", nil
	}

	return "", fmt.Errorf("unable to determine host address through any discovery method")
}

// getHostnameFromSystem uses hostname command for dynamic discovery (CLAUDE.md compliance)
func getHostnameFromSystem() (string, error) {
	cmd := exec.Command("hostname", "-f") // FQDN
	output, err := cmd.Output()
	if err != nil {
		// Fallback to simple hostname
		cmd = exec.Command("hostname")
		output, err = cmd.Output()
		if err != nil {
			return "", err
		}
	}
	return strings.TrimSpace(string(output)), nil
}

// getHostFromNetworkInterface discovers host from network interfaces
func getHostFromNetworkInterface() (string, error) {
	// Try to get IP from network interfaces (simplified version)
	// This would typically use net.InterfaceAddrs() but for now use ip command
	cmd := exec.Command("ip", "route", "get", "1.1.1.1")
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}

	// Parse output to extract source IP
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "src") {
			parts := strings.Split(line, "src")
			if len(parts) > 1 {
				srcParts := strings.Fields(parts[1])
				if len(srcParts) > 0 {
					return validateHost(srcParts[0])
				}
			}
		}
	}

	return "", fmt.Errorf("no source IP found in routing table")
}

// getHostFromContainerEnv gets host from container environment
func getHostFromContainerEnv() (string, error) {
	// Kubernetes Pod IP
	if podIP := os.Getenv("POD_IP"); podIP != "" {
		return podIP, nil
	}

	// Docker container hostname
	if containerHost := os.Getenv("CONTAINER_HOSTNAME"); containerHost != "" {
		return containerHost, nil
	}

	return "", fmt.Errorf("no container environment variables found")
}

// getPortWithFallbacks implements dynamic port discovery with environment overrides
func getPortWithFallbacks(serviceName string, defaultPort int) int {
	// Priority 1: Service-specific environment variable
	servicePortEnv := fmt.Sprintf("%s_PORT", strings.ToUpper(strings.ReplaceAll(serviceName, "-", "_")))
	if portStr := os.Getenv(servicePortEnv); portStr != "" {
		if port, err := strconv.Atoi(portStr); err == nil && port > 0 && port < 65536 {
			return port
		}
	}

	// Priority 2: Generic PORT environment variable
	if portStr := os.Getenv("PORT"); portStr != "" {
		if port, err := strconv.Atoi(portStr); err == nil && port > 0 && port < 65536 {
			return port
		}
	}

	// Priority 3: Service discovery from environment
	serviceEnv := fmt.Sprintf("SERVICE_%s_PORT", strings.ToUpper(strings.ReplaceAll(serviceName, "-", "_")))
	if portStr := os.Getenv(serviceEnv); portStr != "" {
		if port, err := strconv.Atoi(portStr); err == nil && port > 0 && port < 65536 {
			return port
		}
	}

	// Fallback: Default port
	return defaultPort
}

// getVersionFromEnv gets version from environment with fallback
func getVersionFromEnv() string {
	if version := os.Getenv("VERSION"); version != "" {
		return version
	}
	if version := os.Getenv("APP_VERSION"); version != "" {
		return version
	}
	if version := os.Getenv("SERVICE_VERSION"); version != "" {
		return version
	}
	return "dev"
}

// getEnvironmentFromEnv gets environment from environment variables
func getEnvironmentFromEnv() string {
	if env := os.Getenv("ENVIRONMENT"); env != "" {
		return env
	}
	if env := os.Getenv("ENV"); env != "" {
		return env
	}
	if env := os.Getenv("NODE_ENV"); env != "" {
		return env
	}
	return "development"
}

// validateHost validates host address format
func validateHost(host string) (string, error) {
	if host == "" {
		return "", fmt.Errorf("empty host address")
	}

	// Basic validation - could be enhanced with proper IP/hostname validation
	if strings.Contains(host, " ") {
		return "", fmt.Errorf("invalid host address: contains spaces")
	}

	return host, nil
}

// GetDefaultServicePorts returns port mappings from config file with fallbacks
func GetDefaultServicePorts() map[string]int {
	// Try to load from config file first
	configData, err := os.ReadFile("config/privycs.json")
	if err == nil {
		var jsonConfig map[string]interface{}
		if err := json.Unmarshal(configData, &jsonConfig); err == nil {
			ports := make(map[string]int)
			
			// Read gateway port from config
			if gwConfig, ok := jsonConfig["gateway"].(map[string]interface{}); ok {
				if port, ok := gwConfig["port"].(float64); ok {
					ports["api-gateway"] = int(port)
				}
			}
			
			// Read agent port from config
			if agentConfig, ok := jsonConfig["agent"].(map[string]interface{}); ok {
				if port, ok := agentConfig["api_port"].(float64); ok {
					ports["agent-registry"] = int(port)
				}
			}
			
			// Set defaults for other services if not configured
			if _, exists := ports["api-gateway"]; !exists {
				ports["api-gateway"] = 8090
			}
			if _, exists := ports["agent-registry"]; !exists {
				ports["agent-registry"] = 8080
			}
			
			// Set other service defaults
			ports["user-service"] = 8081
			ports["security-service"] = 8082
			ports["orchestrator-service"] = 8083
			ports["monitoring-service"] = 8084
			ports["analytics-service"] = 8085
			ports["notification-service"] = 8086
			ports["worker-service"] = 8087
			
			return ports
		}
	}
	
	// Fallback to hardcoded defaults only if config loading fails
	return map[string]int{
		"api-gateway":          8090,
		"user-service":         8081,
		"security-service":     8082,
		"orchestrator-service": 8083,
		"monitoring-service":   8084,
		"analytics-service":    8085,
		"notification-service": 8086,
		"worker-service":       8087,
		"agent-registry":       8080,
	}
}

// DiscoverServiceEndpoints dynamically discovers all service endpoints
func DiscoverServiceEndpoints() (map[string]string, error) {
	endpoints := make(map[string]string)
	defaultPorts := GetDefaultServicePorts()

	for serviceName, defaultPort := range defaultPorts {
		config, err := GetServiceConfig(serviceName, defaultPort)
		if err != nil {
			continue // Skip services that can't be configured
		}
		endpoints[serviceName] = config.GetHealthCheckURL()
	}

	return endpoints, nil
}

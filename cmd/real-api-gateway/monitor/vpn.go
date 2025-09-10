package monitor

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/hoep/privycs/cmd/real-api-gateway/types"
)

func GetRealServers() ([]types.Server, error) {
	var servers []types.Server

	wireGuard, err := GetWireGuardServers()
	if err != nil {
		return nil, fmt.Errorf("failed to get WireGuard servers: %v", err)
	}
	servers = append(servers, wireGuard...)

	openVPN, err := GetOpenVPNServers()
	if err != nil {
		return nil, fmt.Errorf("failed to get OpenVPN servers: %v", err)
	}
	servers = append(servers, openVPN...)

	if len(servers) == 0 {
		return []types.Server{}, nil
	}

	return servers, nil
}

func GetWireGuardServers() ([]types.Server, error) {
	var servers []types.Server

	cmd := exec.Command("wg", "show", "all")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("wg command failed: %v", err)
	}

	if len(output) == 0 {
		return servers, nil
	}

	lines := strings.Split(string(output), "\n")
	var currentInterface string
	var peerCount int

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "interface:") {
			if currentInterface != "" {
				server := types.Server{
					ID:             fmt.Sprintf("wg-%s", currentInterface),
					Name:           fmt.Sprintf("WireGuard-%s", currentInterface),
					Type:           "WireGuard",
					Status:         "running",
					Location:       "Local System",
					IPAddress:      GetInterfaceIP(currentInterface),
					ConnectedUsers: peerCount,
					CreatedAt:      time.Now().Format(time.RFC3339),
				}
				servers = append(servers, server)
			}

			currentInterface = strings.TrimSpace(strings.TrimPrefix(line, "interface:"))
			peerCount = 0
		} else if strings.HasPrefix(line, "peer:") {
			peerCount++
		}
	}

	if currentInterface != "" {
		server := types.Server{
			ID:             fmt.Sprintf("wg-%s", currentInterface),
			Name:           fmt.Sprintf("WireGuard-%s", currentInterface),
			Type:           "WireGuard",
			Status:         "running",
			Location:       "Local System",
			IPAddress:      GetInterfaceIP(currentInterface),
			ConnectedUsers: peerCount,
			CreatedAt:      time.Now().Format(time.RFC3339),
		}
		servers = append(servers, server)
	}

	return servers, nil
}

func GetOpenVPNServers() ([]types.Server, error) {
	var servers []types.Server

	cmd := exec.Command("pgrep", "-f", "openvpn")
	output, err := cmd.Output()
	if err != nil {
		return servers, nil
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	processCount := 0
	for _, line := range lines {
		if strings.TrimSpace(line) != "" {
			processCount++
		}
	}

	if processCount > 0 {
		server := types.Server{
			ID:             "openvpn-001",
			Name:           "OpenVPN Server",
			Type:           "OpenVPN",
			Status:         "running",
			Location:       "Local System",
			IPAddress:      GetOpenVPNServerIP(),
			ConnectedUsers: 0,
			CreatedAt:      time.Now().Format(time.RFC3339),
		}
		servers = append(servers, server)
	}

	return servers, nil
}

func GetInterfaceIP(interfaceName string) string {
	cmd := exec.Command("ip", "addr", "show", interfaceName)
	output, err := cmd.Output()
	if err != nil {
		return "Unknown"
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "inet ") && !strings.Contains(line, "inet6") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				ip := strings.Split(fields[1], "/")[0]
				return ip
			}
		}
	}

	return "Unknown"
}

func GetOpenVPNServerIP() string {
	cmd := exec.Command("ip", "route", "show", "default")
	output, err := cmd.Output()
	if err != nil {
		return "Unknown"
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "default via") {
			fields := strings.Fields(line)
			if len(fields) >= 3 {
				return fields[2]
			}
		}
	}

	return "Unknown"
}

func GetRealInterfaces() ([]types.Interface, error) {
	var interfaces []types.Interface

	wgInterfaces, err := GetWireGuardInterfaces()
	if err != nil {
		return nil, fmt.Errorf("failed to get WireGuard interfaces: %v", err)
	}
	interfaces = append(interfaces, wgInterfaces...)

	ovpnInterfaces, err := GetOpenVPNInterfaces()
	if err != nil {
		return nil, fmt.Errorf("failed to get OpenVPN interfaces: %v", err)
	}
	interfaces = append(interfaces, ovpnInterfaces...)

	return interfaces, nil
}

func GetWireGuardInterfaces() ([]types.Interface, error) {
	var interfaces []types.Interface

	cmd := exec.Command("wg", "show", "all")
	output, err := cmd.Output()
	if err != nil {
		return interfaces, nil
	}

	lines := strings.Split(string(output), "\n")
	var currentInterface string
	var peerCount int
	var port int

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "interface:") {
			if currentInterface != "" {
				iface := types.Interface{
					ID:       fmt.Sprintf("wg-%s", currentInterface),
					Name:     currentInterface,
					Type:     "VPN",
					Network:  GetInterfaceNetwork(currentInterface),
					Protocol: "WireGuard",
					Status:   "up",
					Peers:    peerCount,
					Port:     port,
					Traffic:  "0 B",
				}
				interfaces = append(interfaces, iface)
			}

			currentInterface = strings.TrimSpace(strings.TrimPrefix(line, "interface:"))
			peerCount = 0
			port = 51820
		} else if strings.HasPrefix(line, "peer:") {
			peerCount++
		} else if strings.Contains(line, "listening port") {
			fields := strings.Fields(line)
			for i, field := range fields {
				if field == "port" && i+1 < len(fields) {
					if p, err := fmt.Sscanf(fields[i+1], "%d", &port); p == 1 && err == nil {
						break
					}
				}
			}
		}
	}

	if currentInterface != "" {
		iface := types.Interface{
			ID:       fmt.Sprintf("wg-%s", currentInterface),
			Name:     currentInterface,
			Type:     "VPN",
			Network:  GetInterfaceNetwork(currentInterface),
			Protocol: "WireGuard",
			Status:   "up",
			Peers:    peerCount,
			Port:     port,
			Traffic:  "0 B",
		}
		interfaces = append(interfaces, iface)
	}

	return interfaces, nil
}

func GetOpenVPNInterfaces() ([]types.Interface, error) {
	var interfaces []types.Interface

	cmd := exec.Command("pgrep", "-f", "openvpn")
	if output, err := cmd.Output(); err == nil && len(strings.TrimSpace(string(output))) > 0 {
		// Get network from environment or use default
		network := os.Getenv("VPN_NETWORK")
		if network == "" {
			network = "10.8.0.0/24" // Default VPN network
		}

		iface := types.Interface{
			ID:       "openvpn-001",
			Name:     "tun0",
			Type:     "VPN",
			Network:  network,
			Protocol: "OpenVPN",
			Status:   "up",
			Peers:    0,
			Port:     1194,
			Traffic:  "0 B",
		}
		interfaces = append(interfaces, iface)
	}

	return interfaces, nil
}

func GetInterfaceNetwork(interfaceName string) string {
	cmd := exec.Command("ip", "addr", "show", interfaceName)
	output, err := cmd.Output()
	if err != nil {
		return "Unknown"
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "inet ") && !strings.Contains(line, "inet6") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				return fields[1]
			}
		}
	}

	return "Unknown"
}

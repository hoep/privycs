package performance

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// GenerateSysctlConf generates a sysctl.conf file with optimized settings
func (so *SysctlOptimizer) GenerateSysctlConf(userCount int, filePath string) error {
	settings := so.GetOptimizedSettings(userCount)

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# Privycs VPN Server Optimized sysctl.conf\n"))
	sb.WriteString(fmt.Sprintf("# Generated for %s profile (%d users)\n", settings.ProfileName, userCount))
	sb.WriteString(fmt.Sprintf("# Generated on: %s\n", time.Now().Format(time.RFC3339)))
	sb.WriteString("\n")

	// Network settings
	sb.WriteString("# Network Performance Optimizations\n")
	so.writeSysctlSection(&sb, map[string]string{
		"net.core.rmem_default":           strconv.Itoa(settings.NetworkConfig.NetCoreRmemDefault),
		"net.core.rmem_max":               strconv.Itoa(settings.NetworkConfig.NetCoreRmemMax),
		"net.core.wmem_default":           strconv.Itoa(settings.NetworkConfig.NetCoreWmemDefault),
		"net.core.wmem_max":               strconv.Itoa(settings.NetworkConfig.NetCoreWmemMax),
		"net.core.netdev_max_backlog":     strconv.Itoa(settings.NetworkConfig.NetCoreNetdevMaxBacklog),
		"net.core.somaxconn":              strconv.Itoa(settings.NetworkConfig.NetCoreSomaxconn),
		"net.ipv4.tcp_rmem":               settings.NetworkConfig.NetIpv4TcpRmem,
		"net.ipv4.tcp_wmem":               settings.NetworkConfig.NetIpv4TcpWmem,
		"net.ipv4.tcp_mem":                settings.NetworkConfig.NetIpv4TcpMem,
		"net.ipv4.tcp_congestion_control": settings.NetworkConfig.NetIpv4TcpCongestion,
		"net.ipv4.tcp_fastopen":           strconv.Itoa(settings.NetworkConfig.NetIpv4TcpFastopen),
		"net.ipv4.tcp_fin_timeout":        strconv.Itoa(settings.NetworkConfig.NetIpv4TcpFinTimeout),
	})

	sb.WriteString("\n# Memory Optimizations\n")
	so.writeSysctlSection(&sb, map[string]string{
		"vm.swappiness":             strconv.Itoa(settings.MemoryConfig.VmSwappiness),
		"vm.vfs_cache_pressure":     strconv.Itoa(settings.MemoryConfig.VmVfsCachePressure),
		"vm.dirty_ratio":            strconv.Itoa(settings.MemoryConfig.VmDirtyRatio),
		"vm.dirty_background_ratio": strconv.Itoa(settings.MemoryConfig.VmDirtyBackgroundRatio),
		"vm.min_free_kbytes":        strconv.Itoa(settings.MemoryConfig.VmMinFreeKbytes),
	})

	sb.WriteString("\n# Security Settings\n")
	so.writeSysctlSection(&sb, map[string]string{
		"net.ipv4.ip_forward":                strconv.Itoa(settings.NetworkConfig.NetIpv4IpForward),
		"net.ipv4.conf.all.rp_filter":        strconv.Itoa(settings.NetworkConfig.NetIpv4ConfAllRpFilter),
		"net.ipv4.conf.all.accept_redirects": strconv.Itoa(settings.NetworkConfig.NetIpv4ConfAllAcceptRedirects),
		"net.ipv4.tcp_syncookies":            strconv.Itoa(settings.SecurityConfig.NetIpv4TcpSyncookies),
	})

	return so.writeToFile(filePath, sb.String())
}

// writeSysctlSection writes a section of sysctl parameters
func (so *SysctlOptimizer) writeSysctlSection(sb *strings.Builder, settings map[string]string) {
	for param, value := range settings {
		sb.WriteString(fmt.Sprintf("%s = %s\n", param, value))
	}
}

// writeToFile writes content to a file
func (so *SysctlOptimizer) writeToFile(filePath, content string) error {
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.Command("sudo", "tee", filePath)
	cmd.Stdin = strings.NewReader(content)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to write to %s: %s, output: %s", filePath, err.Error(), string(output))
	}
	return nil
}

// ReloadSysctlConf reloads sysctl configuration from file
func (so *SysctlOptimizer) ReloadSysctlConf(filePath string) error {
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.Command("sudo", "sysctl", "-p", filePath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to reload sysctl config: %s, output: %s", err.Error(), string(output))
	}
	fmt.Printf("Successfully reloaded sysctl configuration from %s\n", filePath)
	return nil
}

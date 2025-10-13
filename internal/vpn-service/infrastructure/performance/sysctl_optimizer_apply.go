package performance

import (
	"fmt"
	"os/exec"
	"strconv"
	"time"

	"github.com/hoep/privycs/pkg/security"
)

// OptimizeForUserCount applies sysctl optimizations for the given user count
func (so *SysctlOptimizer) OptimizeForUserCount(userCount int) error {
	settings := so.GetOptimizedSettings(userCount)

	// Check if we need to apply new settings
	if so.appliedProfile == settings.ProfileName {
		return nil // Already optimized for this profile
	}

	fmt.Printf("Applying %s sysctl optimizations for %d users\n", settings.ProfileName, userCount)

	// Apply network settings
	if err := so.applyNetworkSettings(&settings.NetworkConfig); err != nil {
		return fmt.Errorf("failed to apply network settings: %w", err)
	}

	// Apply memory settings
	if err := so.applyMemorySettings(&settings.MemoryConfig); err != nil {
		return fmt.Errorf("failed to apply memory settings: %w", err)
	}

	// Apply file settings
	if err := so.applyFileSettings(&settings.FileConfig); err != nil {
		return fmt.Errorf("failed to apply file settings: %w", err)
	}

	// Apply security settings
	if err := so.applySecuritySettings(&settings.SecurityConfig); err != nil {
		return fmt.Errorf("failed to apply security settings: %w", err)
	}

	// Update metrics
	so.appliedProfile = settings.ProfileName
	so.currentUserCount = userCount
	so.lastOptimization = time.Now()
	so.metrics.OptimizationsApplied++
	so.metrics.LastOptimization = time.Now()
	so.metrics.CurrentProfile = settings.ProfileName

	fmt.Printf("Successfully applied %s optimizations\n", settings.ProfileName)
	return nil
}

// applyNetworkSettings applies network-related sysctl parameters
func (so *SysctlOptimizer) applyNetworkSettings(config *NetworkSettings) error {
	settings := map[string]string{
		// Core network settings
		"net.core.rmem_default":       strconv.Itoa(config.NetCoreRmemDefault),
		"net.core.rmem_max":           strconv.Itoa(config.NetCoreRmemMax),
		"net.core.wmem_default":       strconv.Itoa(config.NetCoreWmemDefault),
		"net.core.wmem_max":           strconv.Itoa(config.NetCoreWmemMax),
		"net.core.netdev_max_backlog": strconv.Itoa(config.NetCoreNetdevMaxBacklog),
		"net.core.netdev_budget":      strconv.Itoa(config.NetCoreNetdevBudget),
		"net.core.somaxconn":          strconv.Itoa(config.NetCoreSomaxconn),

		// TCP settings
		"net.ipv4.tcp_rmem":               config.NetIpv4TcpRmem,
		"net.ipv4.tcp_wmem":               config.NetIpv4TcpWmem,
		"net.ipv4.tcp_mem":                config.NetIpv4TcpMem,
		"net.ipv4.tcp_congestion_control": config.NetIpv4TcpCongestion,
		"net.ipv4.tcp_fastopen":           strconv.Itoa(config.NetIpv4TcpFastopen),
		"net.ipv4.tcp_tw_reuse":           strconv.Itoa(config.NetIpv4TcpTw),
		"net.ipv4.tcp_fin_timeout":        strconv.Itoa(config.NetIpv4TcpFinTimeout),
		"net.ipv4.tcp_mtu_probing":        strconv.Itoa(config.NetIpv4TcpMtuProbing),
		"net.ipv4.tcp_keepalive_time":     strconv.Itoa(config.NetIpv4TcpKeepaliveTime),
		"net.ipv4.tcp_keepalive_intvl":    strconv.Itoa(config.NetIpv4TcpKeepaliveIntvl),
		"net.ipv4.tcp_keepalive_probes":   strconv.Itoa(config.NetIpv4TcpKeepaliveProbes),

		// UDP settings
		"net.ipv4.udp_mem":      config.NetIpv4UdpMem,
		"net.ipv4.udp_rmem_min": strconv.Itoa(config.NetIpv4UdpRmemMin),
		"net.ipv4.udp_wmem_min": strconv.Itoa(config.NetIpv4UdpWmemMin),

		// Connection tracking
		"net.netfilter.nf_conntrack_max":                strconv.Itoa(config.NetNetfilterNfConntrackMax),
		"net.netfilter.nf_conntrack_buckets":            strconv.Itoa(config.NetNetfilterNfConntrackBuckets),
		"net.netfilter.nf_conntrack_udp_timeout":        strconv.Itoa(config.NetNetfilterNfConntrackUdpTimeout),
		"net.netfilter.nf_conntrack_udp_timeout_stream": strconv.Itoa(config.NetNetfilterNfConntrackUdpTimeoutStream),

		// IPv4 settings
		"net.ipv4.ip_forward":                   strconv.Itoa(config.NetIpv4IpForward),
		"net.ipv4.conf.all.rp_filter":           strconv.Itoa(config.NetIpv4ConfAllRpFilter),
		"net.ipv4.conf.all.accept_redirects":    strconv.Itoa(config.NetIpv4ConfAllAcceptRedirects),
		"net.ipv4.conf.all.send_redirects":      strconv.Itoa(config.NetIpv4ConfAllSendRedirects),
		"net.ipv4.conf.all.accept_source_route": strconv.Itoa(config.NetIpv4ConfAllAcceptSourceRoute),
		"net.ipv4.route.gc_thresh":              strconv.Itoa(config.NetIpv4RouteGcThresh),

		// IPv6 settings
		"net.ipv6.conf.all.forwarding":              strconv.Itoa(config.NetIpv6ConfAllForwarding),
		"net.ipv6.conf.all.accept_ra":               strconv.Itoa(config.NetIpv6ConfAllAcceptRa),
		"net.ipv6.conf.default.accept_ra":           strconv.Itoa(config.NetIpv6ConfDefaultAcceptRa),
		"net.ipv6.conf.all.accept_source_route":     strconv.Itoa(config.NetIpv6ConfAllAcceptSourceRoute),
		"net.ipv6.conf.default.accept_source_route": strconv.Itoa(config.NetIpv6ConfDefaultAcceptSourceRoute),
		"net.ipv6.conf.all.rp_filter":               strconv.Itoa(config.NetIpv6ConfAllRpFilter),
		"net.ipv6.conf.default.rp_filter":           strconv.Itoa(config.NetIpv6ConfDefaultRpFilter),
		"net.ipv6.route.max_size":                   strconv.Itoa(config.NetIpv6RouteMaxSize),
	}

	return so.applySysctlSettings(settings)
}

// applyMemorySettings applies memory-related sysctl parameters
func (so *SysctlOptimizer) applyMemorySettings(config *MemorySettings) error {
	settings := map[string]string{
		"vm.swappiness":             strconv.Itoa(config.VmSwappiness),
		"vm.vfs_cache_pressure":     strconv.Itoa(config.VmVfsCachePressure),
		"vm.dirty_ratio":            strconv.Itoa(config.VmDirtyRatio),
		"vm.dirty_background_ratio": strconv.Itoa(config.VmDirtyBackgroundRatio),
		"vm.overcommit_memory":      strconv.Itoa(config.VmOvercommitMemory),
		"vm.min_free_kbytes":        strconv.Itoa(config.VmMinFreeKbytes),
	}

	return so.applySysctlSettings(settings)
}

// applyFileSettings applies file system related sysctl parameters
func (so *SysctlOptimizer) applyFileSettings(config *FileSettings) error {
	settings := map[string]string{
		"fs.file-max":                   strconv.Itoa(config.FsFileMax),
		"fs.inotify.max_user_watches":   strconv.Itoa(config.FsInotifyMaxUserWatches),
		"fs.inotify.max_user_instances": strconv.Itoa(config.FsInotifyMaxUserInstances),
	}

	return so.applySysctlSettings(settings)
}

// applySecuritySettings applies security-related sysctl parameters
func (so *SysctlOptimizer) applySecuritySettings(config *SecuritySettings) error {
	settings := map[string]string{
		"kernel.dmesg_restrict":                      strconv.Itoa(config.KernelDmesgRestrict),
		"kernel.kptr_restrict":                       strconv.Itoa(config.KernelKptrRestrict),
		"net.ipv4.icmp_echo_ignore_broadcasts":       strconv.Itoa(config.NetIpv4IcmpEchoIgnoreBroadcasts),
		"net.ipv4.icmp_ignore_bogus_error_responses": strconv.Itoa(config.NetIpv4IcmpIgnoreBogusErrorResponses),
		"net.ipv4.tcp_synack_retries":                strconv.Itoa(config.NetIpv4TcpSynackRetries),
		"net.ipv4.tcp_syncookies":                    strconv.Itoa(config.NetIpv4TcpSyncookies),
	}

	return so.applySysctlSettings(settings)
}

// applySysctlSettings applies a map of sysctl settings
func (so *SysctlOptimizer) applySysctlSettings(settings map[string]string) error {
	for param, value := range settings {
		if err := so.setSysctlParam(param, value); err != nil {
			return fmt.Errorf("failed to set %s=%s: %w", param, value, err)
		}
		so.metrics.ParametersModified[param] = value
	}
	return nil
}

// setSysctlParam sets a single sysctl parameter
func (so *SysctlOptimizer) setSysctlParam(param, value string) error {
	// Validate command
	if err := security.ValidateCommand("sysctl"); err != nil {
		return fmt.Errorf("command validation failed: %w", err)
	}

	// Validate arguments
	args := []string{"-w", param + "=" + value}
	if err := security.ValidateArguments(args); err != nil {
		return fmt.Errorf("argument validation failed: %w", err)
	}

	cmd := exec.Command("sysctl", args...) // #nosec G204 -- arguments validated by security package
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("sysctl command failed: %s, output: %s", err.Error(), string(output))
	}

	fmt.Printf("Applied: %s = %s\n", param, value)
	return nil
}

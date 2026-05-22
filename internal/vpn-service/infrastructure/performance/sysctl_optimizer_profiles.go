package performance

// GetOptimizedSettings returns optimized sysctl settings based on user count
func (so *SysctlOptimizer) GetOptimizedSettings(userCount int) *UserProfileSettings {
	switch {
	case userCount < 100:
		return so.getSmallScaleSettings()
	case userCount <= 500:
		return so.getMediumScaleSettings()
	default:
		return so.getLargeScaleSettings()
	}
}

// getSmallScaleSettings returns settings for <100 users (wireguard-tuning-light.conf)
func (so *SysctlOptimizer) getSmallScaleSettings() *UserProfileSettings {
	return &UserProfileSettings{
		ProfileName: "small_scale",
		MinUsers:    0,
		MaxUsers:    99,
		// #nosec G101 -- sysctl kernel-tuning constants (buffer sizes, conntrack limits), not credentials
		NetworkConfig: NetworkSettings{
			// Light settings for <100 users - memory-friendly
			NetCoreRmemDefault:      4194304,  // 4MB default receive buffer
			NetCoreRmemMax:          33554432, // 32MB max receive buffer
			NetCoreWmemDefault:      4194304,  // 4MB default send buffer
			NetCoreWmemMax:          33554432, // 32MB max send buffer
			NetCoreNetdevMaxBacklog: 4096,     // 4K backlog
			NetCoreNetdevBudget:     300,      // Standard budget
			NetCoreSomaxconn:        128,      // Standard listen queue

			NetIpv4TcpRmem:            "4096 87380 33554432",     // 4KB min, 85KB default, 32MB max
			NetIpv4TcpWmem:            "4096 65536 33554432",     // 4KB min, 64KB default, 32MB max
			NetIpv4TcpMem:             "2097152 3145728 8388608", // TCP memory limits (2MB, 3MB, 8MB)
			NetIpv4TcpCongestion:      "bbr",                     // BBR congestion control
			NetIpv4TcpFastopen:        1,                         // Enable TCP Fast Open
			NetIpv4TcpTw:              1,                         // Enable TIME_WAIT socket reuse
			NetIpv4TcpFinTimeout:      30,                        // 30s FIN timeout
			NetIpv4TcpMtuProbing:      1,                         // Enable TCP MTU probing
			NetIpv4TcpKeepaliveTime:   7200,                      // 2 hours keepalive
			NetIpv4TcpKeepaliveIntvl:  75,                        // 75s keepalive interval
			NetIpv4TcpKeepaliveProbes: 9,                         // 9 keepalive probes

			NetIpv4UdpMem:     "2097152 3145728 8388608", // UDP memory limits
			NetIpv4UdpRmemMin: 4096,                      // 4KB UDP receive minimum
			NetIpv4UdpWmemMin: 4096,                      // 4KB UDP send minimum

			NetNetfilterNfConntrackMax:              65536, // 64K connection tracking entries
			NetNetfilterNfConntrackBuckets:          16384, // 16K buckets
			NetNetfilterNfConntrackUdpTimeout:       30,    // 30s UDP timeout
			NetNetfilterNfConntrackUdpTimeoutStream: 180,   // 180s UDP stream timeout

			NetIpv4IpForward:                1,     // Enable IP forwarding
			NetIpv4ConfAllRpFilter:          1,     // Enable strict reverse path filtering
			NetIpv4ConfAllAcceptRedirects:   0,     // Disable ICMP redirects
			NetIpv4ConfAllSendRedirects:     0,     // Disable sending redirects
			NetIpv4ConfAllAcceptSourceRoute: 0,     // Disable source routing
			NetIpv4RouteGcThresh:            32768, // IPv4 route GC threshold

			// IPv6 Settings for light profile
			NetIpv6ConfAllForwarding:            1,     // Enable IPv6 forwarding
			NetIpv6ConfAllAcceptRa:              0,     // Disable IPv6 RA
			NetIpv6ConfDefaultAcceptRa:          0,     // Disable default IPv6 RA
			NetIpv6ConfAllAcceptSourceRoute:     0,     // Disable IPv6 source routing
			NetIpv6ConfDefaultAcceptSourceRoute: 0,     // Disable default IPv6 source routing
			NetIpv6ConfAllRpFilter:              0,     // Disable IPv6 RP filter
			NetIpv6ConfDefaultRpFilter:          0,     // Disable default IPv6 RP filter
			NetIpv6RouteMaxSize:                 16384, // 16K IPv6 routes
		},
		MemoryConfig: MemorySettings{
			VmSwappiness:           10,    // Low swappiness for better performance
			VmVfsCachePressure:     50,    // Standard VFS cache pressure
			VmDirtyRatio:           20,    // 20% dirty page ratio
			VmDirtyBackgroundRatio: 10,    // 10% background dirty ratio
			VmOvercommitMemory:     0,     // Heuristic overcommit
			VmMinFreeKbytes:        65536, // 64MB minimum free memory
		},
		FileConfig: FileSettings{
			FsFileMax:                 204800, // 200K file handles
			FsInotifyMaxUserWatches:   8192,   // 8K inotify watches
			FsInotifyMaxUserInstances: 128,    // 128 inotify instances
		},
		SecurityConfig: SecuritySettings{
			KernelDmesgRestrict:                  1, // Restrict dmesg
			KernelKptrRestrict:                   1, // Restrict kernel pointers
			NetIpv4IcmpEchoIgnoreBroadcasts:      1, // Ignore broadcast pings
			NetIpv4IcmpIgnoreBogusErrorResponses: 1, // Ignore bogus ICMP
			NetIpv4TcpSynackRetries:              5, // 5 SYN-ACK retries
			NetIpv4TcpSyncookies:                 1, // Enable SYN cookies
		},
	}
}

// getMediumScaleSettings returns settings for 100-500 users (wireguard-tuning-mid.conf)
func (so *SysctlOptimizer) getMediumScaleSettings() *UserProfileSettings {
	return &UserProfileSettings{
		ProfileName: "medium_scale",
		MinUsers:    100,
		MaxUsers:    500,
		// #nosec G101 -- sysctl kernel-tuning constants (buffer sizes, conntrack limits), not credentials
		NetworkConfig: NetworkSettings{
			// Balanced settings for 100-500 users
			NetCoreRmemDefault:      8388608,  // 8MB default receive buffer
			NetCoreRmemMax:          67108864, // 64MB max receive buffer
			NetCoreWmemDefault:      8388608,  // 8MB default send buffer
			NetCoreWmemMax:          67108864, // 64MB max send buffer
			NetCoreNetdevMaxBacklog: 8192,     // 8K backlog (etwas höher, aber nicht extrem)
			NetCoreNetdevBudget:     600,      // Increased budget
			NetCoreSomaxconn:        512,      // Larger listen queue

			NetIpv4TcpRmem:            "4096 87380 67108864",      // 4KB min, 85KB default, 64MB max
			NetIpv4TcpWmem:            "4096 65536 67108864",      // 4KB min, 64KB default, 64MB max
			NetIpv4TcpMem:             "2621440 3670016 12582912", // Enhanced TCP memory limits
			NetIpv4TcpCongestion:      "bbr",                      // BBR congestion control for better throughput
			NetIpv4TcpFastopen:        1,                          // Enable TCP Fast Open
			NetIpv4TcpTw:              1,                          // Enable TIME_WAIT socket reuse
			NetIpv4TcpFinTimeout:      15,                         // Reduced FIN timeout for faster cleanup
			NetIpv4TcpKeepaliveTime:   3600,                       // 1 hour keepalive
			NetIpv4TcpKeepaliveIntvl:  60,                         // 60s keepalive interval
			NetIpv4TcpKeepaliveProbes: 6,                          // 6 keepalive probes

			NetIpv4TcpMtuProbing: 1, // Enable TCP MTU probing

			NetIpv4UdpMem:     "2621440 3670016 12582912", // UDP memory limits
			NetIpv4UdpRmemMin: 4096,                       // 4KB UDP receive minimum
			NetIpv4UdpWmemMin: 4096,                       // 4KB UDP send minimum

			NetNetfilterNfConntrackMax:              131072, // 128K connection tracking entries
			NetNetfilterNfConntrackBuckets:          32768,  // 32K buckets
			NetNetfilterNfConntrackUdpTimeout:       30,     // 30s UDP timeout
			NetNetfilterNfConntrackUdpTimeoutStream: 180,    // 180s UDP stream timeout

			NetIpv4IpForward:                1,     // Enable IP forwarding
			NetIpv4ConfAllRpFilter:          1,     // Enable strict reverse path filtering
			NetIpv4ConfAllAcceptRedirects:   0,     // Disable ICMP redirects
			NetIpv4ConfAllSendRedirects:     0,     // Disable sending redirects
			NetIpv4ConfAllAcceptSourceRoute: 0,     // Disable source routing
			NetIpv4RouteGcThresh:            65536, // IPv4 route GC threshold

			// IPv6 Settings for medium profile
			NetIpv6ConfAllForwarding:            1,     // Enable IPv6 forwarding
			NetIpv6ConfAllAcceptRa:              0,     // Disable IPv6 RA
			NetIpv6ConfDefaultAcceptRa:          0,     // Disable default IPv6 RA
			NetIpv6ConfAllAcceptSourceRoute:     0,     // Disable IPv6 source routing
			NetIpv6ConfDefaultAcceptSourceRoute: 0,     // Disable default IPv6 source routing
			NetIpv6ConfAllRpFilter:              0,     // Disable IPv6 RP filter
			NetIpv6ConfDefaultRpFilter:          0,     // Disable default IPv6 RP filter
			NetIpv6RouteMaxSize:                 32768, // 32K IPv6 routes
		},
		MemoryConfig: MemorySettings{
			VmSwappiness:           5,      // Very low swappiness for performance
			VmVfsCachePressure:     50,     // Standard VFS cache pressure
			VmDirtyRatio:           15,     // 15% dirty page ratio
			VmDirtyBackgroundRatio: 5,      // 5% background dirty ratio
			VmOvercommitMemory:     1,      // Always overcommit
			VmMinFreeKbytes:        131072, // 128MB minimum free memory
		},
		FileConfig: FileSettings{
			FsFileMax:                 1048576, // 1M file handles
			FsInotifyMaxUserWatches:   32768,   // 32K inotify watches
			FsInotifyMaxUserInstances: 512,     // 512 inotify instances
		},
		SecurityConfig: SecuritySettings{
			KernelDmesgRestrict:                  1, // Restrict dmesg
			KernelKptrRestrict:                   1, // Restrict kernel pointers
			NetIpv4IcmpEchoIgnoreBroadcasts:      1, // Ignore broadcast pings
			NetIpv4IcmpIgnoreBogusErrorResponses: 1, // Ignore bogus ICMP
			NetIpv4TcpSynackRetries:              3, // Reduced SYN-ACK retries for faster failover
			NetIpv4TcpSyncookies:                 1, // Enable SYN cookies
		},
	}
}

// getLargeScaleSettings returns settings for >500 users (wireguard-tuning-heavy.conf)
func (so *SysctlOptimizer) getLargeScaleSettings() *UserProfileSettings {
	return &UserProfileSettings{
		ProfileName: "large_scale",
		MinUsers:    501,
		MaxUsers:    99999,
		// #nosec G101 -- sysctl kernel-tuning constants (buffer sizes, conntrack limits), not credentials
		NetworkConfig: NetworkSettings{
			// High-performance settings for 500+ users
			NetCoreRmemDefault:      8388608,   // 8MB default receive buffer
			NetCoreRmemMax:          134217728, // 128MB max receive buffer
			NetCoreWmemDefault:      8388608,   // 8MB default send buffer
			NetCoreWmemMax:          134217728, // 128MB max send buffer
			NetCoreNetdevMaxBacklog: 16384,     // 16K backlog for high throughput
			NetCoreNetdevBudget:     1000,      // High budget for processing
			NetCoreSomaxconn:        2048,      // Large listen queue

			NetIpv4TcpRmem:            "4096 87380 134217728",     // 4KB min, 85KB default, 128MB max
			NetIpv4TcpWmem:            "4096 65536 134217728",     // 4KB min, 64KB default, 128MB max
			NetIpv4TcpMem:             "3145728 4194304 16777216", // High-performance TCP memory limits (3MB, 4MB, 16MB)
			NetIpv4TcpCongestion:      "bbr",                      // BBR for maximum throughput
			NetIpv4TcpFastopen:        1,                          // Enable TCP Fast Open
			NetIpv4TcpTw:              1,                          // Enable TIME_WAIT socket reuse
			NetIpv4TcpFinTimeout:      10,                         // Fast FIN timeout for rapid connection cleanup
			NetIpv4TcpKeepaliveTime:   1800,                       // 30 minute keepalive for efficiency
			NetIpv4TcpKeepaliveIntvl:  30,                         // 30s keepalive interval
			NetIpv4TcpKeepaliveProbes: 3,                          // 3 keepalive probes for fast detection

			NetIpv4TcpMtuProbing: 1, // Enable TCP MTU probing

			NetIpv4UdpMem:     "3145728 4194304 16777216", // UDP memory limits (3MB, 4MB, 16MB)
			NetIpv4UdpRmemMin: 8192,                       // 8KB UDP receive minimum
			NetIpv4UdpWmemMin: 8192,                       // 8KB UDP send minimum

			NetNetfilterNfConntrackMax:              262144, // 256K connection tracking entries
			NetNetfilterNfConntrackBuckets:          65536,  // 64K buckets
			NetNetfilterNfConntrackUdpTimeout:       30,     // 30s UDP timeout
			NetNetfilterNfConntrackUdpTimeoutStream: 180,    // 180s UDP stream timeout

			NetIpv4IpForward:                1,      // Enable IP forwarding
			NetIpv4ConfAllRpFilter:          1,      // Enable strict reverse path filtering
			NetIpv4ConfAllAcceptRedirects:   0,      // Disable ICMP redirects
			NetIpv4ConfAllSendRedirects:     0,      // Disable sending redirects
			NetIpv4ConfAllAcceptSourceRoute: 0,      // Disable source routing
			NetIpv4RouteGcThresh:            131072, // IPv4 route GC threshold

			// IPv6 Settings for heavy profile
			NetIpv6ConfAllForwarding:            1,     // Enable IPv6 forwarding
			NetIpv6ConfAllAcceptRa:              0,     // Disable IPv6 RA
			NetIpv6ConfDefaultAcceptRa:          0,     // Disable default IPv6 RA
			NetIpv6ConfAllAcceptSourceRoute:     0,     // Disable IPv6 source routing
			NetIpv6ConfDefaultAcceptSourceRoute: 0,     // Disable default IPv6 source routing
			NetIpv6ConfAllRpFilter:              0,     // Disable IPv6 RP filter
			NetIpv6ConfDefaultRpFilter:          0,     // Disable default IPv6 RP filter
			NetIpv6RouteMaxSize:                 65536, // 64K IPv6 routes
		},
		MemoryConfig: MemorySettings{
			VmSwappiness:           1,      // Minimal swappiness for maximum performance
			VmVfsCachePressure:     50,     // Standard VFS cache pressure
			VmDirtyRatio:           10,     // 10% dirty page ratio for fast I/O
			VmDirtyBackgroundRatio: 3,      // 3% background dirty ratio
			VmOvercommitMemory:     1,      // Always overcommit for maximum utilization
			VmMinFreeKbytes:        262144, // 256MB minimum free memory
		},
		FileConfig: FileSettings{
			FsFileMax:                 2097152, // 2M file handles
			FsInotifyMaxUserWatches:   131072,  // 128K inotify watches
			FsInotifyMaxUserInstances: 2048,    // 2K inotify instances
		},
		SecurityConfig: SecuritySettings{
			KernelDmesgRestrict:                  1, // Restrict dmesg
			KernelKptrRestrict:                   1, // Restrict kernel pointers
			NetIpv4IcmpEchoIgnoreBroadcasts:      1, // Ignore broadcast pings
			NetIpv4IcmpIgnoreBogusErrorResponses: 1, // Ignore bogus ICMP
			NetIpv4TcpSynackRetries:              2, // Minimal SYN-ACK retries for fast failover
			NetIpv4TcpSyncookies:                 1, // Enable SYN cookies
		},
	}
}

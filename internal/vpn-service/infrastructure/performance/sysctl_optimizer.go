package performance

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// SysctlOptimizer optimizes kernel parameters based on user load
type SysctlOptimizer struct {
	currentUserCount int
	lastOptimization time.Time
	appliedProfile   string
	metrics          *SysctlMetrics
	autoOptimize     bool
}

// SysctlMetrics tracks sysctl optimization metrics
type SysctlMetrics struct {
	OptimizationsApplied int
	LastOptimization     time.Time
	CurrentProfile       string
	ParametersModified   map[string]string
}

// UserProfileSettings defines sysctl settings for different user ranges
type UserProfileSettings struct {
	ProfileName    string
	MinUsers       int
	MaxUsers       int
	NetworkConfig  NetworkSettings
	MemoryConfig   MemorySettings
	FileConfig     FileSettings
	SecurityConfig SecuritySettings
}

// NetworkSettings contains network-related kernel parameters
type NetworkSettings struct {
	// TCP/IP Stack Optimization
	NetCoreRmemDefault      int // Default TCP receive buffer size
	NetCoreRmemMax          int // Maximum TCP receive buffer size
	NetCoreWmemDefault      int // Default TCP send buffer size
	NetCoreWmemMax          int // Maximum TCP send buffer size
	NetCoreNetdevMaxBacklog int // Maximum network device backlog
	NetCoreNetdevBudget     int // Network device budget
	NetCoreSomaxconn        int // Maximum listen queue backlog

	// TCP Settings
	NetIpv4TcpRmem            string // TCP receive buffer sizes
	NetIpv4TcpWmem            string // TCP send buffer sizes
	NetIpv4TcpMem             string // TCP memory limits
	NetIpv4TcpCongestion      string // TCP congestion control algorithm
	NetIpv4TcpFastopen        int    // TCP Fast Open
	NetIpv4TcpTw              int    // TCP Time-Wait settings
	NetIpv4TcpFinTimeout      int    // TCP FIN timeout
	NetIpv4TcpMtuProbing      int    // TCP MTU probing
	NetIpv4TcpKeepaliveTime   int    // TCP keepalive time
	NetIpv4TcpKeepaliveIntvl  int    // TCP keepalive interval
	NetIpv4TcpKeepaliveProbes int    // TCP keepalive probes

	// UDP Settings
	NetIpv4UdpMem     string // UDP memory limits
	NetIpv4UdpRmemMin int    // UDP receive buffer minimum
	NetIpv4UdpWmemMin int    // UDP send buffer minimum

	// Connection Tracking
	NetNetfilterNfConntrackMax              int // Maximum connection tracking entries
	NetNetfilterNfConntrackBuckets          int // Connection tracking hash buckets
	NetNetfilterNfConntrackUdpTimeout       int // UDP connection timeout
	NetNetfilterNfConntrackUdpTimeoutStream int // UDP stream timeout

	// IPv4 Settings
	NetIpv4IpForward                int // Enable IP forwarding
	NetIpv4ConfAllRpFilter          int // Reverse path filtering
	NetIpv4ConfAllAcceptRedirects   int // Accept redirects
	NetIpv4ConfAllSendRedirects     int // Send redirects
	NetIpv4ConfAllAcceptSourceRoute int // Accept source routing
	NetIpv4RouteGcThresh            int // IPv4 route garbage collection threshold

	// IPv6 Settings
	NetIpv6ConfAllForwarding            int // IPv6 forwarding
	NetIpv6ConfAllAcceptRa              int // Accept IPv6 Router Advertisements
	NetIpv6ConfDefaultAcceptRa          int // Default accept IPv6 RA
	NetIpv6ConfAllAcceptSourceRoute     int // Accept IPv6 source routing
	NetIpv6ConfDefaultAcceptSourceRoute int // Default accept IPv6 source routing
	NetIpv6ConfAllRpFilter              int // IPv6 reverse path filtering
	NetIpv6ConfDefaultRpFilter          int // Default IPv6 reverse path filtering
	NetIpv6RouteMaxSize                 int // Maximum IPv6 routing table size
}

// MemorySettings contains memory-related kernel parameters
type MemorySettings struct {
	VmSwappiness           int // Memory swappiness
	VmVfsCachePressure     int // VFS cache pressure
	VmDirtyRatio           int // Dirty page ratio
	VmDirtyBackgroundRatio int // Background dirty ratio
	VmOvercommitMemory     int // Memory overcommit policy
	VmMinFreeKbytes        int // Minimum free memory
}

// FileSettings contains file system related parameters
type FileSettings struct {
	FsFileMax                 int // Maximum file handles
	FsInotifyMaxUserWatches   int // Maximum inotify watches per user
	FsInotifyMaxUserInstances int // Maximum inotify instances per user
}

// SecuritySettings contains security-related parameters
type SecuritySettings struct {
	KernelDmesgRestrict                  int // Restrict dmesg access
	KernelKptrRestrict                   int // Restrict kernel pointer access
	NetIpv4IcmpEchoIgnoreBroadcasts      int // Ignore ICMP broadcast pings
	NetIpv4IcmpIgnoreBogusErrorResponses int // Ignore bogus ICMP error responses
	NetIpv4TcpSynackRetries              int // TCP SYN-ACK retries
	NetIpv4TcpSyncookies                 int // TCP SYN cookies
}

// NewSysctlOptimizer creates a new sysctl optimizer
func NewSysctlOptimizer() *SysctlOptimizer {
	return &SysctlOptimizer{
		currentUserCount: 0,
		lastOptimization: time.Time{},
		appliedProfile:   "",
		metrics: &SysctlMetrics{
			ParametersModified: make(map[string]string),
		},
		autoOptimize: true,
	}
}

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
	cmd := exec.Command("sysctl", "-w", param+"="+value)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("sysctl command failed: %s, output: %s", err.Error(), string(output))
	}

	fmt.Printf("Applied: %s = %s\n", param, value)
	return nil
}

// GetCurrentSettings returns the currently applied settings profile
func (so *SysctlOptimizer) GetCurrentSettings() string {
	return so.appliedProfile
}

// GetMetrics returns optimization metrics
func (so *SysctlOptimizer) GetMetrics() *SysctlMetrics {
	return so.metrics
}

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
	cmd := exec.Command("sudo", "sysctl", "-p", filePath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to reload sysctl config: %s, output: %s", err.Error(), string(output))
	}
	fmt.Printf("Successfully reloaded sysctl configuration from %s\n", filePath)
	return nil
}

package performance

import (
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

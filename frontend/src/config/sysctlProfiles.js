// Sysctl optimization profiles based on user count
// Converted from internal/vpn-service/infrastructure/performance/sysctl_optimizer_profiles.go

export const SYSCTL_PROFILES = {
  small_scale: {
    name: 'Small Scale (<100 users)',
    description: 'Light settings for <100 users - memory-friendly configuration',
    minUsers: 0,
    maxUsers: 99,
    parameters: {
      // Network Core Settings
      'net.core.rmem_default': '4194304',
      'net.core.rmem_max': '33554432',
      'net.core.wmem_default': '4194304',
      'net.core.wmem_max': '33554432',
      'net.core.netdev_max_backlog': '4096',
      'net.core.netdev_budget': '300',
      'net.core.somaxconn': '128',

      // TCP Settings
      'net.ipv4.tcp_rmem': '4096 87380 33554432',
      'net.ipv4.tcp_wmem': '4096 65536 33554432',
      'net.ipv4.tcp_mem': '2097152 3145728 8388608',
      'net.ipv4.tcp_congestion_control': 'bbr',
      'net.ipv4.tcp_fastopen': '1',
      'net.ipv4.tcp_tw_reuse': '1',
      'net.ipv4.tcp_fin_timeout': '30',
      'net.ipv4.tcp_mtu_probing': '1',
      'net.ipv4.tcp_keepalive_time': '7200',
      'net.ipv4.tcp_keepalive_intvl': '75',
      'net.ipv4.tcp_keepalive_probes': '9',

      // UDP Settings
      'net.ipv4.udp_mem': '2097152 3145728 8388608',
      'net.ipv4.udp_rmem_min': '4096',
      'net.ipv4.udp_wmem_min': '4096',

      // Connection Tracking
      'net.netfilter.nf_conntrack_max': '65536',
      'net.netfilter.nf_conntrack_buckets': '16384',
      'net.netfilter.nf_conntrack_udp_timeout': '30',
      'net.netfilter.nf_conntrack_udp_timeout_stream': '180',

      // IPv4 Forwarding & Security
      'net.ipv4.ip_forward': '1',
      'net.ipv4.conf.all.rp_filter': '1',
      'net.ipv4.conf.all.accept_redirects': '0',
      'net.ipv4.conf.all.send_redirects': '0',
      'net.ipv4.conf.all.accept_source_route': '0',
      'net.ipv4.route.gc_thresh': '32768',

      // IPv6 Settings
      'net.ipv6.conf.all.forwarding': '1',
      'net.ipv6.conf.all.accept_ra': '0',
      'net.ipv6.conf.default.accept_ra': '0',
      'net.ipv6.conf.all.accept_source_route': '0',
      'net.ipv6.conf.default.accept_source_route': '0',
      'net.ipv6.route.max_size': '16384',

      // Memory Management
      'vm.swappiness': '10',
      'vm.vfs_cache_pressure': '50',
      'vm.dirty_ratio': '20',
      'vm.dirty_background_ratio': '10',
      'vm.overcommit_memory': '0',
      'vm.min_free_kbytes': '65536',

      // File System
      'fs.file-max': '204800',
      'fs.inotify.max_user_watches': '8192',
      'fs.inotify.max_user_instances': '128',

      // Security
      'kernel.dmesg_restrict': '1',
      'kernel.kptr_restrict': '1',
      'net.ipv4.icmp_echo_ignore_broadcasts': '1',
      'net.ipv4.icmp_ignore_bogus_error_responses': '1',
      'net.ipv4.tcp_synack_retries': '5',
      'net.ipv4.tcp_syncookies': '1'
    }
  },

  medium_scale: {
    name: 'Medium Scale (100-500 users)',
    description: 'Balanced settings for 100-500 users - optimal performance/resource trade-off',
    minUsers: 100,
    maxUsers: 500,
    parameters: {
      // Network Core Settings
      'net.core.rmem_default': '8388608',
      'net.core.rmem_max': '67108864',
      'net.core.wmem_default': '8388608',
      'net.core.wmem_max': '67108864',
      'net.core.netdev_max_backlog': '8192',
      'net.core.netdev_budget': '600',
      'net.core.somaxconn': '512',

      // TCP Settings
      'net.ipv4.tcp_rmem': '4096 87380 67108864',
      'net.ipv4.tcp_wmem': '4096 65536 67108864',
      'net.ipv4.tcp_mem': '2621440 3670016 12582912',
      'net.ipv4.tcp_congestion_control': 'bbr',
      'net.ipv4.tcp_fastopen': '1',
      'net.ipv4.tcp_tw_reuse': '1',
      'net.ipv4.tcp_fin_timeout': '15',
      'net.ipv4.tcp_mtu_probing': '1',
      'net.ipv4.tcp_keepalive_time': '3600',
      'net.ipv4.tcp_keepalive_intvl': '60',
      'net.ipv4.tcp_keepalive_probes': '6',

      // UDP Settings
      'net.ipv4.udp_mem': '2621440 3670016 12582912',
      'net.ipv4.udp_rmem_min': '4096',
      'net.ipv4.udp_wmem_min': '4096',

      // Connection Tracking
      'net.netfilter.nf_conntrack_max': '131072',
      'net.netfilter.nf_conntrack_buckets': '32768',
      'net.netfilter.nf_conntrack_udp_timeout': '30',
      'net.netfilter.nf_conntrack_udp_timeout_stream': '180',

      // IPv4 Forwarding & Security
      'net.ipv4.ip_forward': '1',
      'net.ipv4.conf.all.rp_filter': '1',
      'net.ipv4.conf.all.accept_redirects': '0',
      'net.ipv4.conf.all.send_redirects': '0',
      'net.ipv4.conf.all.accept_source_route': '0',
      'net.ipv4.route.gc_thresh': '65536',

      // IPv6 Settings
      'net.ipv6.conf.all.forwarding': '1',
      'net.ipv6.conf.all.accept_ra': '0',
      'net.ipv6.conf.default.accept_ra': '0',
      'net.ipv6.conf.all.accept_source_route': '0',
      'net.ipv6.conf.default.accept_source_route': '0',
      'net.ipv6.route.max_size': '32768',

      // Memory Management
      'vm.swappiness': '5',
      'vm.vfs_cache_pressure': '50',
      'vm.dirty_ratio': '15',
      'vm.dirty_background_ratio': '5',
      'vm.overcommit_memory': '1',
      'vm.min_free_kbytes': '131072',

      // File System
      'fs.file-max': '1048576',
      'fs.inotify.max_user_watches': '32768',
      'fs.inotify.max_user_instances': '512',

      // Security
      'kernel.dmesg_restrict': '1',
      'kernel.kptr_restrict': '1',
      'net.ipv4.icmp_echo_ignore_broadcasts': '1',
      'net.ipv4.icmp_ignore_bogus_error_responses': '1',
      'net.ipv4.tcp_synack_retries': '3',
      'net.ipv4.tcp_syncookies': '1'
    }
  },

  large_scale: {
    name: 'Large Scale (>500 users)',
    description: 'High-performance settings for 500+ users - maximum throughput',
    minUsers: 501,
    maxUsers: 99999,
    parameters: {
      // Network Core Settings
      'net.core.rmem_default': '8388608',
      'net.core.rmem_max': '134217728',
      'net.core.wmem_default': '8388608',
      'net.core.wmem_max': '134217728',
      'net.core.netdev_max_backlog': '16384',
      'net.core.netdev_budget': '1000',
      'net.core.somaxconn': '2048',

      // TCP Settings
      'net.ipv4.tcp_rmem': '4096 87380 134217728',
      'net.ipv4.tcp_wmem': '4096 65536 134217728',
      'net.ipv4.tcp_mem': '3145728 4194304 16777216',
      'net.ipv4.tcp_congestion_control': 'bbr',
      'net.ipv4.tcp_fastopen': '1',
      'net.ipv4.tcp_tw_reuse': '1',
      'net.ipv4.tcp_fin_timeout': '10',
      'net.ipv4.tcp_mtu_probing': '1',
      'net.ipv4.tcp_keepalive_time': '1800',
      'net.ipv4.tcp_keepalive_intvl': '30',
      'net.ipv4.tcp_keepalive_probes': '3',

      // UDP Settings
      'net.ipv4.udp_mem': '3145728 4194304 16777216',
      'net.ipv4.udp_rmem_min': '8192',
      'net.ipv4.udp_wmem_min': '8192',

      // Connection Tracking
      'net.netfilter.nf_conntrack_max': '262144',
      'net.netfilter.nf_conntrack_buckets': '65536',
      'net.netfilter.nf_conntrack_udp_timeout': '30',
      'net.netfilter.nf_conntrack_udp_timeout_stream': '180',

      // IPv4 Forwarding & Security
      'net.ipv4.ip_forward': '1',
      'net.ipv4.conf.all.rp_filter': '1',
      'net.ipv4.conf.all.accept_redirects': '0',
      'net.ipv4.conf.all.send_redirects': '0',
      'net.ipv4.conf.all.accept_source_route': '0',
      'net.ipv4.route.gc_thresh': '131072',

      // IPv6 Settings
      'net.ipv6.conf.all.forwarding': '1',
      'net.ipv6.conf.all.accept_ra': '0',
      'net.ipv6.conf.default.accept_ra': '0',
      'net.ipv6.conf.all.accept_source_route': '0',
      'net.ipv6.conf.default.accept_source_route': '0',
      'net.ipv6.route.max_size': '65536',

      // Memory Management
      'vm.swappiness': '1',
      'vm.vfs_cache_pressure': '50',
      'vm.dirty_ratio': '10',
      'vm.dirty_background_ratio': '3',
      'vm.overcommit_memory': '1',
      'vm.min_free_kbytes': '262144',

      // File System
      'fs.file-max': '2097152',
      'fs.inotify.max_user_watches': '131072',
      'fs.inotify.max_user_instances': '2048',

      // Security
      'kernel.dmesg_restrict': '1',
      'kernel.kptr_restrict': '1',
      'net.ipv4.icmp_echo_ignore_broadcasts': '1',
      'net.ipv4.icmp_ignore_bogus_error_responses': '1',
      'net.ipv4.tcp_synack_retries': '2',
      'net.ipv4.tcp_syncookies': '1'
    }
  }
}

// Get recommended profile based on user count
export function getRecommendedProfile(userCount) {
  if (userCount < 100) return 'small_scale'
  if (userCount <= 500) return 'medium_scale'
  return 'large_scale'
}

// Get profile by name
export function getProfile(profileName) {
  return SYSCTL_PROFILES[profileName] || SYSCTL_PROFILES.small_scale
}

// Convert profile parameters to sysctl array format
export function profileToSysctlArray(profileName) {
  const profile = getProfile(profileName)
  return Object.entries(profile.parameters).map(([key, value]) => ({
    key,
    value
  }))
}

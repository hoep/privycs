import { tr } from '@/i18n'
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { apiRequest } from '@/config/api.js'

/**
 * Vue 3 Composable for database-based agent VPN metrics
 * Provides reactive data for agent summary, VPN aggregated metrics, and agent status
 *
 * Implementation features:
 * - HTTP API-based data fetching (not WebSocket)
 * - Configurable auto-refresh intervals
 * - Error handling with loading states
 * - Reactive data updates
 * - Memory leak prevention
 * - Performance optimized
 */
export function useAgentMetrics(options = {}) {
  // Configuration
  const config = {
    autoRefresh: options.autoRefresh !== false, // Default: true
    refreshInterval: options.refreshInterval || 5000, // Default: 5 seconds (configurable)
    enableAgentSummary: options.enableAgentSummary !== false,
    enableVpnAggregated: options.enableVpnAggregated !== false,
    enableAgentStatus: options.enableAgentStatus !== false,
    ...options
  }

  // Loading states
  const isLoading = ref(false)
  const isInitialLoad = ref(true)
  const lastUpdate = ref(null)
  const error = ref(null)

  // Agent metrics data - reactive
  const agentSummary = ref(null)
  const vpnAggregated = ref(null)
  const agentStatus = ref(null)

  // Auto-refresh timer
  let refreshTimer = null
  let isDestroyed = ref(false)

  // API endpoints
  const endpoints = {
    agentSummary: '/api/v1/agents/summary',
    vpnAggregated: '/api/v1/agents/vpn/aggregated',
    agentStatus: '/api/v1/agents/status'
  }

  /**
   * Fetch agent summary metrics
   */
  const fetchAgentSummary = async () => {
    if (!config.enableAgentSummary) return null

    try {
      const data = await apiRequest(endpoints.agentSummary)
      return data
    } catch (err) {
      console.error('Error fetching agent summary:', err)
      throw err
    }
  }

  /**
   * Fetch VPN aggregated metrics
   */
  const fetchVpnAggregated = async () => {
    if (!config.enableVpnAggregated) return null

    try {
      const data = await apiRequest(endpoints.vpnAggregated)
      return data
    } catch (err) {
      console.error('Error fetching VPN aggregated metrics:', err)
      throw err
    }
  }

  /**
   * Fetch agent status metrics
   */
  const fetchAgentStatus = async () => {
    if (!config.enableAgentStatus) return null

    try {
      const data = await apiRequest(endpoints.agentStatus)
      return data
    } catch (err) {
      console.error('Error fetching agent status:', err)
      throw err
    }
  }

  /**
   * Fetch all enabled metrics in parallel
   */
  const fetchAllMetrics = async () => {
    if (isDestroyed.value) return

    // Only show loading on initial load, not on refreshes
    if (isInitialLoad.value) {
      isLoading.value = true
    }
    error.value = null

    try {
      // Create array of promises for enabled endpoints only
      const promises = []
      const promiseKeys = []

      if (config.enableAgentSummary) {
        promises.push(fetchAgentSummary())
        promiseKeys.push('agentSummary')
      }

      if (config.enableVpnAggregated) {
        promises.push(fetchVpnAggregated())
        promiseKeys.push('vpnAggregated')
      }

      if (config.enableAgentStatus) {
        promises.push(fetchAgentStatus())
        promiseKeys.push('agentStatus')
      }

      // Execute all promises in parallel
      const results = await Promise.allSettled(promises)

      // Process results
      results.forEach((result, index) => {
        const key = promiseKeys[index]

        if (result.status === 'fulfilled') {
          // Update reactive data based on key
          switch (key) {
            case 'agentSummary':
              agentSummary.value = result.value
              break
            case 'vpnAggregated':
              vpnAggregated.value = result.value
              break
            case 'agentStatus':
              agentStatus.value = result.value
              break
          }
        } else {
          console.error(`Failed to fetch ${key}:`, result.reason)
        }
      })

      lastUpdate.value = new Date()
      isInitialLoad.value = false

    } catch (err) {
      console.error('Error fetching agent metrics:', err)
      error.value = err.message
    } finally {
      isLoading.value = false
    }
  }

  /**
   * Start auto-refresh timer
   */
  const startAutoRefresh = () => {
    if (!config.autoRefresh || refreshTimer) return

    refreshTimer = setInterval(() => {
      if (!isDestroyed.value) {
        fetchAllMetrics()
      }
    }, config.refreshInterval)
  }

  /**
   * Stop auto-refresh timer
   */
  const stopAutoRefresh = () => {
    if (refreshTimer) {
      clearInterval(refreshTimer)
      refreshTimer = null
    }
  }

  /**
   * Manually refresh metrics
   */
  const refresh = async () => {
    await fetchAllMetrics()
  }

  /**
   * Reset all data and restart
   */
  const reset = () => {
    stopAutoRefresh()
    agentSummary.value = null
    vpnAggregated.value = null
    agentStatus.value = null
    lastUpdate.value = null
    error.value = null
    isInitialLoad.value = true
    isLoading.value = false

    if (config.autoRefresh) {
      startAutoRefresh()
    }
  }

  /**
   * Update refresh interval dynamically
   */
  const updateRefreshInterval = (newInterval) => {
    config.refreshInterval = newInterval
    if (config.autoRefresh) {
      stopAutoRefresh()
      startAutoRefresh()
    }
  }

  // Computed properties for processed metrics
  const summary = computed(() => {
    if (!agentSummary.value) return null

    return {
      total_agents: agentSummary.value.total_agents || 0,
      active_agents: agentSummary.value.total_agents || 0, // Use total_agents as active agents
      connected_peers: agentSummary.value.connected_peers || 0, // Total connected peers (users + VPN providers)
      total_peers: agentSummary.value.total_peers || 0, // Use the new total_peers field from API
      total_interfaces: agentSummary.value.vpn_endpoints || 0, // Map vpn_endpoints to total_interfaces
      running_endpoints: agentSummary.value.running_endpoints ?? agentSummary.value.vpn_endpoints ?? 0,
      wireguard_endpoints: agentSummary.value.wireguard_endpoints || 0,
      openvpn_endpoints: agentSummary.value.openvpn_endpoints || 0,
      vpn_provider_peers_connected: agentSummary.value.vpn_provider_peers_connected || 0,
      vpn_provider_peers_healthy: agentSummary.value.vpn_provider_peers_healthy || 0,
      vpn_provider_peers_total: agentSummary.value.vpn_provider_peers_total || 0,
      total_users: agentSummary.value.total_users || 0,
      connected_users: agentSummary.value.connected_users || 0,
      // OpenVPN Client Statistics
      openvpn_clients_connected: agentSummary.value.openvpn_clients_connected || 0,
      openvpn_clients_total: agentSummary.value.openvpn_clients_total || 0,
      openvpn_exits_connected: agentSummary.value.openvpn_exits_connected || 0,
      openvpn_exits_healthy: agentSummary.value.openvpn_exits_healthy || 0,
      openvpn_exits_total: agentSummary.value.openvpn_exits_total || 0,
      // IPSec Statistics
      ipsec_endpoints: agentSummary.value.ipsec_endpoints || 0,
      ipsec_connections_connected: agentSummary.value.ipsec_connections_connected || 0,
      ipsec_connections_total: agentSummary.value.ipsec_connections_total || 0,
      ipsec_exits_connected: agentSummary.value.ipsec_exits_connected || 0,
      ipsec_exits_healthy: agentSummary.value.ipsec_exits_healthy || 0,
      ipsec_exits_total: agentSummary.value.ipsec_exits_total || 0,
      last_updated: agentSummary.value.timestamp || null,

      // Health indicators
      health: {
        agent_connectivity: (agentSummary.value.total_agents || 0) / Math.max(agentSummary.value.total_agents || 1, 1),
        peer_connectivity: (agentSummary.value.connected_peers || 0) / Math.max((agentSummary.value.total_peers || 1), 1)
      }
    }
  })

  const aggregatedVpn = computed(() => {
    if (!vpnAggregated.value) return null

    return {
      total_bandwidth_mbps: vpnAggregated.value.total_bandwidth_mbps || 0,
      total_traffic_bytes: vpnAggregated.value.total_traffic_bytes || 0,
      traffic_formatted: vpnAggregated.value.traffic_formatted || '0 B',
      average_latency: vpnAggregated.value.avg_latency_ms || 0,
      total_throughput_rx: 0, // Not available in current API
      total_throughput_tx: 0, // Not available in current API
      total_packet_loss: vpnAggregated.value.avg_packet_loss || 0,
      peak_connections: 0, // Not available in current API
      availability_percentage: vpnAggregated.value.total_bandwidth_mbps > 0 ? 100 : 0, // Approximate based on bandwidth
      last_updated: vpnAggregated.value.timestamp || null,

      // Metrics Flow Information
      metrics_flow: vpnAggregated.value.metrics_flow || {
        status: 'disconnected',
        last_update_time: null,
        seconds_since_update: 0,
        healthy: false
      },

      // Formatted values
      formatted: {
        total_throughput: formatThroughput(vpnAggregated.value.total_bandwidth_mbps * 1000 * 1000 / 8), // Convert Mbps to bytes/sec
        average_latency: formatLatency(vpnAggregated.value.avg_latency_ms || 0),
        packet_loss: formatPacketLoss(vpnAggregated.value.avg_packet_loss || 0),
        availability: vpnAggregated.value.total_bandwidth_mbps > 0 ? '100.0%' : '0.0%',
        metrics_flow_status: formatMetricsFlowStatus(vpnAggregated.value.metrics_flow)
      }
    }
  })

  const status = computed(() => {
    if (!agentStatus.value) return null

    const agents = agentStatus.value.agents || []
    const onlineAgents = agents.filter(agent => agent.status === 'online')
    const offlineAgents = agents.filter(agent => agent.status === 'offline')

    return {
      agents: agents,
      online_count: onlineAgents.length,
      offline_count: offlineAgents.length,
      warning_count: 0, // Not available in current API
      critical_count: 0, // Not available in current API
      last_updated: agentStatus.value.timestamp || null,

      // Status breakdown
      status_breakdown: {
        online: onlineAgents.length,
        offline: offlineAgents.length,
        warning: 0,
        critical: 0
      }
    }
  })

  // Overall health computed from all metrics
  const overallHealth = computed(() => {
    const summaryData = summary.value
    const statusData = status.value
    const vpnData = aggregatedVpn.value

    if (!summaryData && !statusData) return null

    let healthScore = 100
    let issues = []

    // Agent connectivity health: share of known agents that are online.
    // summary.health.agent_connectivity is total/total (always 1, or 0 when the
    // summary counts no agents with recent VPN data), so it cannot measure this.
    const knownAgents = statusData?.agents?.length || 0
    if (knownAgents > 0 && (statusData.online_count || 0) / knownAgents < 0.9) {
      healthScore -= 20
      issues.push(tr('Low agent connectivity'))
    }

    // Interface availability health (VPN Service health based on interfaces)
    if (summaryData?.total_interfaces === 0) {
      healthScore -= 15
      issues.push(tr('No VPN interfaces active'))
    }

    // Critical agents
    if (statusData?.critical_count > 0) {
      healthScore -= 30
      issues.push(tr('{0} critical agents', [statusData.critical_count]))
    }

    // Warning agents
    if (statusData?.warning_count > 0) {
      healthScore -= 10
      issues.push(tr('{0} agents with warnings', [statusData.warning_count]))
    }

    // VPN performance issues
    if (vpnData?.average_latency > 100) {
      healthScore -= 10
      issues.push(tr('High average latency'))
    }

    if (vpnData?.total_packet_loss > 5) {
      healthScore -= 15
      issues.push(tr('High packet loss'))
    }

    // availability_percentage is only "bandwidth > 0 ? 100 : 0", so an idle but
    // healthy system read as unavailable. It is not a health signal; the
    // metrics-flow check below covers a VPN side that stopped reporting.

    // Metrics Flow health - subtract 50% if disconnected (>30s old)
    if (vpnData?.metrics_flow && !vpnData.metrics_flow.healthy) {
      healthScore -= 50
      issues.push(tr('Metrics flow disconnected'))
    }

    return {
      score: Math.max(0, Math.min(100, healthScore)),
      status: healthScore > 80 ? 'excellent' :
              healthScore > 60 ? 'good' :
              healthScore > 40 ? 'warning' : 'critical',
      issues
    }
  })

  // Status helpers
  const hasData = computed(() => {
    return !!(agentSummary.value || vpnAggregated.value || agentStatus.value)
  })

  const isHealthy = computed(() => {
    return overallHealth.value?.score > 70
  })

  const dataStatus = computed(() => {
    if (isLoading.value && isInitialLoad.value) return 'loading'
    if (error.value) return 'error'
    if (hasData.value) return 'ready'
    return 'no-data'
  })

  // Lifecycle management
  onMounted(() => {
    // Initial data fetch
    fetchAllMetrics()

    // Start auto-refresh if enabled
    if (config.autoRefresh) {
      startAutoRefresh()
    }
  })

  onUnmounted(() => {
    isDestroyed.value = true
    stopAutoRefresh()
  })

  // Helper functions
  function formatThroughput(bytesPerSecond) {
    if (bytesPerSecond === 0) return '0 B/s'

    const k = 1024
    const sizes = ['B/s', 'KB/s', 'MB/s', 'GB/s', 'TB/s']
    const i = Math.floor(Math.log(bytesPerSecond) / Math.log(k))
    return parseFloat((bytesPerSecond / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i]
  }

  function formatLatency(ms) {
    if (ms === 0) return '0.0ms'
    return `${ms.toFixed(1)}ms`
  }

  function formatPacketLoss(percentage) {
    if (percentage === 0) return '0.0%'
    return `${percentage.toFixed(1)}%`
  }

  function formatPercentage(value) {
    return `${value.toFixed(1)}%`
  }

  function formatMetricsFlowStatus(metricsFlow) {
    if (!metricsFlow) return tr('Disconnected')

    if (metricsFlow.healthy) {
      return `${metricsFlow.seconds_since_update}s`
    } else {
      return tr('Disconnected')
    }
  }

  // Public API
  return {
    // Raw data
    agentSummary: computed(() => agentSummary.value),
    vpnAggregated: computed(() => vpnAggregated.value),
    agentStatus: computed(() => agentStatus.value),

    // Processed data
    summary,
    aggregatedVpn,
    status,
    overallHealth,

    // State
    isLoading: computed(() => isLoading.value),
    isInitialLoad: computed(() => isInitialLoad.value),
    error: computed(() => error.value),
    lastUpdate: computed(() => lastUpdate.value),
    hasData,
    isHealthy,
    dataStatus,

    // Control methods
    refresh,
    reset,
    startAutoRefresh,
    stopAutoRefresh,
    updateRefreshInterval,

    // Config
    config: computed(() => ({ ...config }))
  }
}

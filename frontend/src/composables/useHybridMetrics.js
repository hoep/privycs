import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { useRealtimeMetrics } from './useRealtimeMetrics.js'
import { useAgentMetrics } from './useAgentMetrics.js'

/**
 * Vue 3 Composable for hybrid metrics combining Gateway WebSocket and Agent database data
 * Provides unified reactive data interface for dashboard components
 * 
 * Implementation features:
 * - Gateway system metrics (CPU, Memory, Network) from WebSocket
 * - Agent VPN metrics (endpoints, clients, bandwidth) from Database
 * - Combined interface maintaining compatibility with existing components
 * - Intelligent data prioritization and fallback mechanisms
 * - Real-time status tracking and health monitoring
 * - Performance optimized with computed caching
 */
export function useHybridMetrics(options = {}) {
  // Configuration with intelligent defaults
  const config = {
    enableGatewayMetrics: options.enableGatewayMetrics !== false, // Default: true
    enableAgentMetrics: options.enableAgentMetrics !== false,     // Default: true
    
    // Gateway WebSocket options
    gatewayOptions: {
      reconnectInterval: 3000,
      maxReconnectAttempts: Infinity,
      heartbeatInterval: 15000,
      ...options.gatewayOptions
    },
    
    // Agent API options
    agentOptions: {
      autoRefresh: true,
      refreshInterval: 5000,
      enableAgentSummary: true,
      enableVpnAggregated: true,
      enableAgentStatus: true,
      ...options.agentOptions
    },
    
    // Data prioritization
    preferAgentVpnData: options.preferAgentVpnData !== false, // Prefer Agent VPN data over Gateway
    fallbackToGatewayData: options.fallbackToGatewayData !== false, // Fallback if Agent unavailable
    
    ...options
  }

  // Initialize underlying composables
  const gatewayMetrics = config.enableGatewayMetrics ? 
    useRealtimeMetrics(config.gatewayOptions) : 
    createNullMetrics()
    
  const agentMetrics = config.enableAgentMetrics ? 
    useAgentMetrics(config.agentOptions) : 
    createNullMetrics()

  // Hybrid state tracking
  const hybridState = ref({
    gatewayConnected: false,
    agentDataAvailable: false,
    lastGatewayUpdate: null,
    lastAgentUpdate: null,
    dataSource: 'hybrid' // 'gateway', 'agent', 'hybrid'
  })

  // Watch for data availability changes
  watch([
    () => gatewayMetrics.isConnected?.value,
    () => gatewayMetrics.lastUpdate?.value,
    () => agentMetrics.hasData?.value,
    () => agentMetrics.lastUpdate?.value
  ], ([gatewayConnected, gatewayUpdate, agentAvailable, agentUpdate]) => {
    hybridState.value = {
      gatewayConnected: !!gatewayConnected,
      agentDataAvailable: !!agentAvailable,
      lastGatewayUpdate: gatewayUpdate,
      lastAgentUpdate: agentUpdate,
      dataSource: determineDataSource(gatewayConnected, agentAvailable)
    }
  })

  // Combined connection status
  const isConnected = computed(() => {
    return hybridState.value.gatewayConnected || hybridState.value.agentDataAvailable
  })

  const isLoading = computed(() => {
    const gatewayLoading = gatewayMetrics.isConnecting?.value || false
    const agentLoading = agentMetrics.isLoading?.value || false
    return gatewayLoading || agentLoading
  })

  const connectionError = computed(() => {
    return gatewayMetrics.connectionError?.value || agentMetrics.error?.value || null
  })

  const lastUpdate = computed(() => {
    const gatewayTime = hybridState.value.lastGatewayUpdate
    const agentTime = hybridState.value.lastAgentUpdate
    
    if (!gatewayTime && !agentTime) return null
    if (!gatewayTime) return agentTime
    if (!agentTime) return gatewayTime
    
    return gatewayTime > agentTime ? gatewayTime : agentTime
  })

  // Unified metrics combining Gateway and Agent data
  const metrics = computed(() => {
    const gateway = gatewayMetrics.metrics?.value
    const agent = agentMetrics.summary?.value
    const vpnAggregated = agentMetrics.aggregatedVpn?.value
    
    if (!gateway && !agent) return null

    // Build combined metrics structure
    return {
      // Agent information (prioritize Agent data, fallback to Gateway)
      agent: {
        id: agent?.last_updated || gateway?.agent?.id || 'hybrid-system',
        location: gateway?.agent?.location || 'Local Gateway',
        timestamp: lastUpdate.value || new Date()
      },

      // System metrics (from Gateway WebSocket - real-time)
      system: gateway?.system ? {
        // Basic system properties for DashboardView compatibility
        connected_agents: getConnectedAgents(),
        cpu_usage: gateway.system.cpu_usage || 0,
        memory_usage: gateway.system.memory_usage || 0,
        disk_usage: gateway.system.disk_usage || 0,
        load_average: gateway.system.load_average || 0,
        uptime_seconds: gateway.system.uptime_seconds || 0,
        
        // Structured system properties
        cpu: gateway.system.cpu || {
          usage_percent: gateway.system.cpu_usage || 0,
          usage: gateway.system.cpu_usage || 0,
          cores: 4
        },
        memory: gateway.system.memory || {
          used_percent: gateway.system.memory_usage || 0,
          total_bytes: 0,
          used_bytes: 0
        },
        disk: gateway.system.disk || {
          used_percent: gateway.system.disk_usage || 0,
          total_bytes: 0,
          used_bytes: 0
        },
        network: gateway.system.network || {
          total_rx_bytes: 0,
          total_tx_bytes: 0,
          interfaces: [],
          connections: 0
        },
        vpn: buildHybridVpnMetrics(gateway.system.vpn, agent, vpnAggregated)
      } : null,

      // Top-level network for DashboardView compatibility (Gateway WebSocket)
      network: gateway?.network || {
        bytes_received: 0,
        bytes_sent: 0,
        packets_recv: 0,
        packets_sent: 0,
        total_traffic: 0,
        total_rx_bytes: 0,
        total_tx_bytes: 0,
        interfaces: [],
        connections: 0
      }
    }
  })

  // Unified system health combining both data sources
  const systemHealth = computed(() => {
    const gatewayHealth = gatewayMetrics.systemHealth?.value
    const agentHealth = agentMetrics.overallHealth?.value
    
    if (!gatewayHealth && !agentHealth) return null

    // Combine health scores with intelligent weighting
    let combinedScore = 100
    const issues = []

    // Gateway system health (weighted 60% for system resources)
    if (gatewayHealth) {
      combinedScore = combinedScore * 0.6 + gatewayHealth.score * 0.4
      issues.push(...(gatewayHealth.issues || []))
    }

    // Agent health (weighted 40% for VPN/infrastructure health)
    if (agentHealth) {
      combinedScore = combinedScore * 0.4 + agentHealth.score * 0.6
      issues.push(...(agentHealth.issues || []))
    }

    return {
      score: Math.round(combinedScore),
      status: combinedScore > 80 ? 'excellent' : 
              combinedScore > 60 ? 'good' : 
              combinedScore > 40 ? 'warning' : 'critical',
      issues: [...new Set(issues)], // Remove duplicates
      sources: {
        gateway: gatewayHealth?.score || null,
        agent: agentHealth?.score || null
      }
    }
  })

  // Enhanced performance metrics combining both sources
  const performanceMetrics = computed(() => {
    const gatewayPerf = gatewayMetrics.performanceMetrics?.value
    const agentSummary = agentMetrics.summary?.value
    const vpnAggregated = agentMetrics.aggregatedVpn?.value
    
    if (!gatewayPerf && !agentSummary) return null

    return {
      // System performance from Gateway (real-time)
      cpu: gatewayPerf?.cpu || {
        current: 0,
        status: 'good',
        trend: 'stable'
      },
      memory: gatewayPerf?.memory || {
        current: 0,
        status: 'good',
        trend: 'stable'
      },
      network: gatewayPerf?.network || {
        totalTraffic: '0 B',
        interfaces: 0,
        connections: 0,
        throughput: '0 B/s'
      },
      
      // VPN performance from Agent database (aggregated)
      vpn: buildHybridVpnPerformance(gatewayPerf?.vpn, agentSummary, vpnAggregated)
    }
  })

  // Legacy compatibility for DashboardView.vue
  const currentMetrics = computed(() => {
    const base = gatewayMetrics.currentMetrics?.value
    const agent = agentMetrics.summary?.value
    
    if (!base && !agent) return null

    return {
      system: {
        connected_agents: getConnectedAgents(),
        cpu_usage: base?.system?.cpu_usage || 0,
        memory_usage: base?.system?.memory_usage || 0,
        disk_usage: base?.system?.disk_usage || 0,
        load_average: base?.system?.load_average || 0,
        external_latency: base?.system?.external_latency || []
      },
      network: base?.network || {
        bytes_received: 0,
        bytes_sent: 0,
        total_traffic: 0,
        total_rx_bytes: 0,
        total_tx_bytes: 0
      }
    }
  })

  // Raw metrics from both sources
  const rawMetrics = computed(() => ({
    gateway: gatewayMetrics.rawMetrics?.value || null,
    agent: {
      summary: agentMetrics.agentSummary?.value || null,
      vpnAggregated: agentMetrics.vpnAggregated?.value || null,
      status: agentMetrics.agentStatus?.value || null
    }
  }))

  // Data source status information
  const dataSourceInfo = computed(() => ({
    current: hybridState.value.dataSource,
    gateway: {
      connected: hybridState.value.gatewayConnected,
      lastUpdate: hybridState.value.lastGatewayUpdate,
      status: gatewayMetrics.connectionStatus?.value || 'unknown'
    },
    agent: {
      available: hybridState.value.agentDataAvailable,
      lastUpdate: hybridState.value.lastAgentUpdate,
      status: agentMetrics.dataStatus?.value || 'unknown'
    }
  }))

  // Control methods
  const refresh = async () => {
    const promises = []
    
    if (gatewayMetrics.forceReconnect) {
      promises.push(Promise.resolve(gatewayMetrics.forceReconnect()))
    }
    
    if (agentMetrics.refresh) {
      promises.push(agentMetrics.refresh())
    }
    
    await Promise.allSettled(promises)
  }

  const disconnect = () => {
    if (gatewayMetrics.disconnect) {
      gatewayMetrics.disconnect()
    }
    
    if (agentMetrics.stopAutoRefresh) {
      agentMetrics.stopAutoRefresh()
    }
  }

  const connect = () => {
    if (gatewayMetrics.connect) {
      gatewayMetrics.connect()
    }
    
    if (agentMetrics.startAutoRefresh) {
      agentMetrics.startAutoRefresh()
    }
  }

  // Helper functions
  function determineDataSource(gatewayConnected, agentAvailable) {
    if (gatewayConnected && agentAvailable) return 'hybrid'
    if (gatewayConnected) return 'gateway'
    if (agentAvailable) return 'agent'
    return 'none'
  }

  function getConnectedAgents() {
    const agentSummary = agentMetrics.summary?.value
    const gatewayData = gatewayMetrics.metrics?.value
    
    // Prioritize Agent database data for accurate agent count
    if (agentSummary?.active_agents !== undefined) {
      return agentSummary.active_agents
    }
    
    // Fallback to Gateway data
    if (gatewayData?.system?.connected_agents !== undefined) {
      return gatewayData.system.connected_agents
    }
    
    return 0
  }

  function buildHybridVpnMetrics(gatewayVpn, agentSummary, vpnAggregated) {
    // Prioritize Agent data for VPN metrics (more accurate from database)
    const baseMetrics = {
      active_connections: agentSummary?.connected_peers || gatewayVpn?.active_connections || 0,
      total_peers: agentSummary?.total_peers || gatewayVpn?.total_peers || 0,
      connected_peers: agentSummary?.connected_peers || gatewayVpn?.connected_peers || 0,
      vpn_interfaces: gatewayVpn?.vpn_interfaces || [],
      total_traffic: vpnAggregated?.total_throughput_rx + vpnAggregated?.total_throughput_tx || 0,
      
      performance: {
        packet_loss_percent: vpnAggregated?.total_packet_loss || gatewayVpn?.performance?.packet_loss_percent || 0,
        latency_ms: vpnAggregated?.average_latency || gatewayVpn?.performance?.latency_ms || 0,
        availability_percent: vpnAggregated?.availability_percentage || gatewayVpn?.performance?.availability_percent || 100
      },
      
      traffic: {
        throughput_value: vpnAggregated?.formatted?.total_throughput || gatewayVpn?.traffic?.throughput_value || '0 B',
        throughput_unit: '/s'
      }
    }
    
    return baseMetrics
  }

  function buildHybridVpnPerformance(gatewayVpn, agentSummary, vpnAggregated) {
    return {
      connections: agentSummary?.connected_peers || gatewayVpn?.connections || 0,
      peers: agentSummary?.total_peers || gatewayVpn?.peers || 0,
      interfaces: gatewayVpn?.interfaces || [],
      
      // Performance metrics prioritizing Agent data
      throughput: vpnAggregated?.formatted?.total_throughput || gatewayVpn?.throughput || '0 B/s',
      latency: vpnAggregated?.formatted?.average_latency || gatewayVpn?.latency || '0.0ms',
      packetLoss: vpnAggregated?.formatted?.packet_loss || gatewayVpn?.packetLoss || '0.0',
      availability: vpnAggregated?.formatted?.availability || gatewayVpn?.availability || '100.0%',
      
      // Trends from Gateway (real-time calculation)
      throughputTrend: gatewayVpn?.throughputTrend || 'stable',
      latencyTrend: gatewayVpn?.latencyTrend || 'stable'
    }
  }

  function createNullMetrics() {
    return {
      isConnected: ref(false),
      isConnecting: ref(false),
      connectionError: ref(null),
      lastUpdate: ref(null),
      metrics: ref(null),
      systemHealth: ref(null),
      performanceMetrics: ref(null),
      currentMetrics: ref(null),
      rawMetrics: ref(null),
      hasData: ref(false),
      isLoading: ref(false),
      error: ref(null),
      dataStatus: ref('disabled')
    }
  }

  // Lifecycle management
  onMounted(() => {
    // Both composables handle their own mounting lifecycle
    // We just need to track their state
  })

  onUnmounted(() => {
    // Both composables handle their own cleanup
  })

  // Public API - maintains compatibility with useRealtimeMetrics while adding hybrid features
  return {
    // Connection state (hybrid)
    isConnected,
    isConnecting: isLoading,
    connectionError,
    lastConnected: computed(() => lastUpdate.value),
    lastUpdate,
    reconnectAttempts: computed(() => gatewayMetrics.reconnectAttempts?.value || 0),
    isPageVisible: computed(() => gatewayMetrics.isPageVisible?.value || true),

    // Metrics data (hybrid)
    metrics,
    rawMetrics,
    currentMetrics, // Legacy compatibility
    systemHealth,
    performanceMetrics,
    vpnMetrics: computed(() => gatewayMetrics.vpnMetrics?.value || null), // Gateway VPN data

    // Connection control
    connect,
    disconnect,
    forceReconnect: refresh,
    refresh,
    
    // Status helpers (hybrid)
    isHealthy: computed(() => systemHealth.value?.score > 70),
    hasMetrics: computed(() => !!metrics.value),
    connectionStatus: computed(() => {
      if (isConnected.value) return 'connected'
      if (isLoading.value) return 'connecting'
      if (connectionError.value) return 'error'
      return 'disconnected'
    }),
    
    // Hybrid-specific features
    dataSourceInfo,
    hybridState: computed(() => hybridState.value),
    
    // Individual source access
    gatewayMetrics: computed(() => gatewayMetrics),
    agentMetrics: computed(() => agentMetrics),
    
    // Configuration
    config: computed(() => ({ ...config })),
    
    // Helper functions
    getMetricColorClass: gatewayMetrics.getMetricColorClass || (() => '')
  }
}
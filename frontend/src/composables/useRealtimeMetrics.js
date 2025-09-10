import { ref, reactive, onMounted, onUnmounted, computed } from 'vue'

/**
 * Vue 3 Composable for real-time metrics via WebSocket
 * Provides reactive system metrics from Agent with automatic reconnection
 * 
 * ULTRATHINK Implementation:
 * - Automatic reconnection with exponential backoff
 * - Error handling and status tracking
 * - Reactive data updates
 * - Memory leak prevention
 * - Performance optimized
 */
export function useRealtimeMetrics(options = {}) {
  // Connect to Gateway instead of Agent - WebSocket on port 8090 (dev mode)
  const wsHost = window.location.hostname || '10.100.10.150'
  const wsUrl = `ws://${wsHost}:8090/ws/metrics`
  
  // Configuration
  const config = {
    url: options.url || wsUrl,
    reconnectInterval: options.reconnectInterval || 3000,
    maxReconnectAttempts: options.maxReconnectAttempts || 10,
    heartbeatInterval: options.heartbeatInterval || 30000,
    ...options
  }

  // Connection state
  const isConnected = ref(false)
  const isConnecting = ref(false)
  const connectionError = ref(null)
  const lastConnected = ref(null)
  const reconnectAttempts = ref(0)

  // Raw metrics data - reactive
  const rawMetrics = ref(null)
  const lastUpdate = ref(null)

  // WebSocket instance
  let websocket = null
  let reconnectTimer = null
  let heartbeatTimer = null

  // Processed metrics - computed for performance
  const metrics = computed(() => {
    if (!rawMetrics.value?.data?.system) return null
    
    const system = rawMetrics.value.data.system
    return {
      agent: {
        id: rawMetrics.value.agent_id,
        location: rawMetrics.value.location,
        timestamp: rawMetrics.value.timestamp
      },
      system: {
        cpu: system.cpu,
        memory: system.memory,
        network: system.network,
        disk: system.disk,
        vpn: system.vpn,
        processes: system.processes,
        uptime: system.uptime,
        loadAvg: system.load_avg
      }
    }
  })

  // System health computed metrics
  const systemHealth = computed(() => {
    if (!metrics.value) return null

    const cpu = metrics.value.system.cpu
    const memory = metrics.value.system.memory
    const vpn = metrics.value.system.vpn

    // Calculate overall health score (0-100)
    let healthScore = 100

    // CPU health impact
    if (cpu?.usage_percent > 90) healthScore -= 30
    else if (cpu?.usage_percent > 75) healthScore -= 15
    else if (cpu?.usage_percent > 60) healthScore -= 5

    // Memory health impact
    if (memory?.used_percent > 95) healthScore -= 25
    else if (memory?.used_percent > 85) healthScore -= 10
    else if (memory?.used_percent > 75) healthScore -= 5

    // VPN health impact
    if (vpn?.active_connections === 0) healthScore -= 20
    else if (vpn?.performance?.packet_loss_percent > 5) healthScore -= 15
    else if (vpn?.performance?.latency_ms > 100) healthScore -= 10

    return {
      score: Math.max(0, Math.min(100, healthScore)),
      status: healthScore > 80 ? 'excellent' : 
              healthScore > 60 ? 'good' : 
              healthScore > 40 ? 'warning' : 'critical',
      issues: getHealthIssues(cpu, memory, vpn)
    }
  })

  // Performance metrics for dashboard
  const performanceMetrics = computed(() => {
    if (!metrics.value) return null

    return {
      cpu: {
        current: metrics.value.system.cpu?.usage_percent || 0,
        status: getCPUStatus(metrics.value.system.cpu?.usage_percent || 0),
        trend: 'stable'
      },
      memory: {
        current: metrics.value.system.memory?.used_percent || 0,
        status: getMemoryStatus(metrics.value.system.memory?.used_percent || 0),
        trend: 'stable'
      },
      network: {
        totalTraffic: formatBytes(
          (metrics.value.system.network?.total_rx_bytes || 0) + 
          (metrics.value.system.network?.total_tx_bytes || 0)
        ),
        interfaces: metrics.value.system.network?.interfaces?.length || 0,
        connections: metrics.value.system.network?.active_connections || metrics.value.system.network?.connections || 0,
        throughput: calculateNetworkThroughput(metrics.value.system.network)
      },
      vpn: {
        connections: metrics.value.system.vpn?.active_connections || 0,
        peers: metrics.value.system.vpn?.total_peers || 0,
        throughput: formatDynamicThroughput(metrics.value.system.vpn?.traffic),
        latency: `${(metrics.value.system.vpn?.performance?.latency_ms || 0).toFixed(1)}ms`,
        packetLoss: (metrics.value.system.vpn?.performance?.packet_loss_percent || 0).toFixed(1),
        availability: `${(metrics.value.system.vpn?.performance?.availability_percent || 100).toFixed(2)}%`,
        throughputTrend: calculateVpnThroughputTrend(metrics.value.system.vpn?.traffic?.throughput_value || 0),
        latencyTrend: calculateVpnLatencyTrend(metrics.value.system.vpn?.performance?.latency_ms || 0)
      }
    }
  })

  // Connection management
  const connect = () => {
    if (isConnecting.value || isConnected.value) return

    isConnecting.value = true
    connectionError.value = null

    try {
      websocket = new WebSocket(config.url)

      websocket.onopen = () => {
        console.log('WebSocket connected to metrics service')
        isConnected.value = true
        isConnecting.value = false
        lastConnected.value = new Date()
        reconnectAttempts.value = 0
        connectionError.value = null

        // Start heartbeat
        startHeartbeat()
      }

      websocket.onmessage = (event) => {
        try {
          const data = JSON.parse(event.data)
          if (data.type === 'system_metrics') {
            rawMetrics.value = data
            lastUpdate.value = new Date()
          }
        } catch (error) {
          console.error('Error parsing WebSocket message:', error)
        }
      }

      websocket.onclose = (event) => {
        console.log('WebSocket connection closed:', event.code, event.reason)
        isConnected.value = false
        isConnecting.value = false
        stopHeartbeat()

        // Auto-reconnect if not intentionally closed
        if (event.code !== 1000 && reconnectAttempts.value < config.maxReconnectAttempts) {
          scheduleReconnect()
        }
      }

      websocket.onerror = (error) => {
        console.error('WebSocket error:', error)
        connectionError.value = 'WebSocket connection error'
        isConnecting.value = false
      }

    } catch (error) {
      console.error('Failed to create WebSocket connection:', error)
      connectionError.value = error.message
      isConnecting.value = false
    }
  }

  const disconnect = () => {
    if (websocket) {
      websocket.close(1000, 'Manual disconnect')
      websocket = null
    }
    clearReconnectTimer()
    stopHeartbeat()
    isConnected.value = false
    isConnecting.value = false
  }

  const scheduleReconnect = () => {
    if (reconnectTimer) return

    reconnectAttempts.value++
    const delay = Math.min(1000 * Math.pow(2, reconnectAttempts.value), 30000) // Exponential backoff, max 30s

    console.log(`Reconnecting to metrics service in ${delay}ms (attempt ${reconnectAttempts.value})`)
    
    reconnectTimer = setTimeout(() => {
      reconnectTimer = null
      connect()
    }, delay)
  }

  const clearReconnectTimer = () => {
    if (reconnectTimer) {
      clearTimeout(reconnectTimer)
      reconnectTimer = null
    }
  }

  const startHeartbeat = () => {
    heartbeatTimer = setInterval(() => {
      if (websocket && websocket.readyState === WebSocket.OPEN) {
        websocket.send(JSON.stringify({ type: 'ping' }))
      }
    }, config.heartbeatInterval)
  }

  const stopHeartbeat = () => {
    if (heartbeatTimer) {
      clearInterval(heartbeatTimer)
      heartbeatTimer = null
    }
  }

  // Lifecycle management
  onMounted(() => {
    connect()
  })

  onUnmounted(() => {
    disconnect()
  })

  // Helper functions
  function getHealthIssues(cpu, memory, vpn) {
    const issues = []
    
    if (cpu?.usage_percent > 90) issues.push('High CPU usage')
    if (memory?.used_percent > 95) issues.push('Critical memory usage')
    if (vpn?.active_connections === 0) issues.push('No VPN connections')
    if (vpn?.performance?.packet_loss_percent > 5) issues.push('High packet loss')
    if (vpn?.performance?.latency_ms > 100) issues.push('High latency')
    
    return issues
  }

  function getCPUStatus(usage) {
    if (usage > 90) return 'critical'
    if (usage > 75) return 'warning'
    if (usage > 50) return 'moderate'
    return 'good'
  }

  function getMemoryStatus(usage) {
    if (usage > 95) return 'critical'
    if (usage > 85) return 'warning'
    if (usage > 75) return 'moderate'
    return 'good'
  }

  // New function to get metric color classes based on health thresholds
  function getMetricColorClass(metric, value) {
    switch (metric) {
      case 'cpu':
        if (value > 90) return 'text-red-400'      // -30 points
        if (value > 75) return 'text-yellow-400'   // -15 points
        if (value > 60) return 'text-yellow-400'   // -5 points
        return ''  // normal/no color
      
      case 'memory':
        if (value > 95) return 'text-red-400'      // -25 points
        if (value > 85) return 'text-yellow-400'   // -10 points
        if (value > 75) return 'text-yellow-400'   // -5 points
        return ''  // normal/no color
      
      case 'vpn_connections':
        if (value === 0) return 'text-red-400'     // -20 points
        return ''  // normal/no color
      
      case 'packet_loss':
        if (value > 5) return 'text-red-400'       // -15 points
        return ''  // normal/no color
      
      case 'latency':
        if (value > 100) return 'text-yellow-400'  // -10 points
        return ''  // normal/no color
      
      default:
        return ''  // normal/no color
    }
  }

  function formatBytes(bytes) {
    if (bytes === 0) return '0 Bytes'
    const k = 1024
    const sizes = ['Bytes', 'KB', 'MB', 'GB', 'TB']
    const i = Math.floor(Math.log(bytes) / Math.log(k))
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
  }

  function formatThroughput(mbps) {
    if (mbps === 0) return '0 B/s'
    
    // Convert Mbps to bytes per second
    const bytesPerSecond = mbps * 1024 * 1024
    
    // Smart unit selection
    if (bytesPerSecond < 1024) {
      return `${Math.round(bytesPerSecond)} B/s`
    } else if (bytesPerSecond < 1024 * 1024) {
      return `${(bytesPerSecond / 1024).toFixed(1)} KB/s`
    } else if (bytesPerSecond < 1024 * 1024 * 1024) {
      return `${(bytesPerSecond / (1024 * 1024)).toFixed(1)} MB/s`
    } else {
      return `${(bytesPerSecond / (1024 * 1024 * 1024)).toFixed(1)} GB/s`
    }
  }

  function formatDynamicThroughput(traffic) {
    if (!traffic) return '0 B/s'
    
    // Use new dynamic fields from backend
    const throughputValue = traffic.throughput_value || 0
    const throughputUnit = traffic.throughput_unit || 'MB/s'
    
    if (throughputValue === 0) return '0 B/s'
    
    // Return formatted value with unit
    return `${throughputValue} ${throughputUnit}`
  }

  function calculateNetworkThroughput(network) {
    if (!network?.interfaces?.length) return '0 B/s'
    
    // Real-time throughput calculation based on byte deltas over time
    const currentTime = Date.now()
    const currentTotalBytes = (network.total_rx_bytes || 0) + (network.total_tx_bytes || 0)
    
    // Initialize or get previous measurement from window global storage - separate from DashboardView
    if (!window.realtimeMetricsPrevMeasurement || !window.realtimeMetricsPrevMeasurement.timestamp) {
      window.realtimeMetricsPrevMeasurement = {
        totalBytes: currentTotalBytes,
        timestamp: currentTime
      }
      return '0 B/s'
    }
    
    // Calculate deltas
    const byteDelta = currentTotalBytes - window.realtimeMetricsPrevMeasurement.totalBytes
    const timeDelta = (currentTime - window.realtimeMetricsPrevMeasurement.timestamp) / 1000 // seconds
    
    // Update previous measurement for next calculation
    window.realtimeMetricsPrevMeasurement = {
      totalBytes: currentTotalBytes,
      timestamp: currentTime
    }
    
    // Calculate bytes per second (avoid division by zero)
    if (timeDelta <= 0) return '0 B/s'
    const bytesPerSecond = byteDelta / timeDelta
    
    // Format as readable throughput
    return formatBytes(bytesPerSecond) + '/s'
  }

  function calculateVpnThroughputTrend(currentThroughput) {
    if (!window.vpnThroughputTrend) {
      window.vpnThroughputTrend = { 
        previous: currentThroughput, 
        lastTrend: null,
        unchangedCount: 0 
      }
      return { type: 'stable', text: '' }
    }
    
    const previous = window.vpnThroughputTrend.previous
    const change = Math.abs(currentThroughput - previous)
    const direction = currentThroughput - previous
    
    // Very sensitive threshold - even tiny changes show trends
    const threshold = Math.max(0.1, previous * 0.05) // 5% of current value or 0.1 minimum
    
    let newTrend
    if (change >= threshold) {
      // Significant change detected
      newTrend = direction > 0 ? 'increase' : 'decrease'
      window.vpnThroughputTrend.unchangedCount = 0
    } else {
      // Small or no change - keep showing last trend for continuity  
      if (window.vpnThroughputTrend.lastTrend && window.vpnThroughputTrend.unchangedCount < 3) {
        newTrend = window.vpnThroughputTrend.lastTrend
        window.vpnThroughputTrend.unchangedCount++
      } else {
        newTrend = 'stable'
        window.vpnThroughputTrend.unchangedCount = 0
      }
    }
    
    window.vpnThroughputTrend.previous = currentThroughput
    window.vpnThroughputTrend.lastTrend = newTrend === 'stable' ? window.vpnThroughputTrend.lastTrend : newTrend
    
    return { type: newTrend, text: '' }
  }

  function calculateVpnLatencyTrend(currentLatency) {
    if (!window.vpnLatencyTrend) {
      window.vpnLatencyTrend = { previous: currentLatency }
      return { type: 'stable', text: '' }
    }
    
    const previous = window.vpnLatencyTrend.previous
    const change = currentLatency - previous
    
    window.vpnLatencyTrend.previous = currentLatency
    
    // Always show trend, no minimum threshold
    // For latency: decrease = good (green arrow down), increase = bad (red arrow up)
    if (change < 0) {
      return { type: 'decrease', text: '' } // Lower latency is better
    } else if (change > 0) {
      return { type: 'increase', text: '' } // Higher latency is worse
    } else {
      return { type: 'stable', text: '' }
    }
  }

  // Public API
  return {
    // Connection state
    isConnected: readonly(isConnected),
    isConnecting: readonly(isConnecting),
    connectionError: readonly(connectionError),
    lastConnected: readonly(lastConnected),
    lastUpdate: readonly(lastUpdate),
    reconnectAttempts: readonly(reconnectAttempts),

    // Metrics data
    metrics: readonly(metrics),
    rawMetrics: readonly(rawMetrics),
    systemHealth: readonly(systemHealth),
    performanceMetrics: readonly(performanceMetrics),

    // Connection control
    connect,
    disconnect,
    
    // Status helpers
    isHealthy: computed(() => systemHealth.value?.score > 70),
    hasMetrics: computed(() => !!metrics.value),
    connectionStatus: computed(() => {
      if (isConnected.value) return 'connected'
      if (isConnecting.value) return 'connecting'
      if (connectionError.value) return 'error'
      return 'disconnected'
    }),
    
    // Helper functions
    getMetricColorClass
  }
}

// Helper function to make refs readonly
function readonly(ref) {
  return computed(() => ref.value)
}
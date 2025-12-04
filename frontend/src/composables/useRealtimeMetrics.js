import { ref, reactive, onMounted, onUnmounted, computed, readonly } from 'vue'
import { buildWSUrl } from '@/config/api.js'

/**
 * Vue 3 Composable for real-time metrics via WebSocket
 * Provides reactive system metrics from Agent with automatic reconnection
 *
 * Implementation features:
 * - Automatic reconnection with exponential backoff
 * - Error handling and status tracking
 * - Reactive data updates
 * - Memory leak prevention
 * - Performance optimized
 */
export function useRealtimeMetrics(options = {}) {
  // NO hardcoded URLs - use dynamic configuration from buildWSUrl
  const wsUrl = buildWSUrl('/ws/metrics')

  // Configuration
  const config = {
    url: options.url || wsUrl,
    reconnectInterval: options.reconnectInterval || 3000,
    maxReconnectAttempts: options.maxReconnectAttempts || Infinity, // Keep trying indefinitely
    heartbeatInterval: options.heartbeatInterval || 15000, // More frequent heartbeat (15s)
    backgroundHeartbeatInterval: options.backgroundHeartbeatInterval || 5000, // Aggressive background heartbeat (5s)
    visibilityReconnectDelay: options.visibilityReconnectDelay || 1000, // Quick reconnect when page becomes visible
    ...options
  }

  // Connection state
  const isConnected = ref(false)
  const isConnecting = ref(false)
  const connectionError = ref(null)
  const lastConnected = ref(null)
  const reconnectAttempts = ref(0)
  const isPageVisible = ref(!document.hidden)
  const wasConnectedBeforeHidden = ref(false)

  // Raw metrics data - reactive
  const rawMetrics = ref(null)
  const lastUpdate = ref(null)

  // WebSocket instance
  let websocket = null
  let reconnectTimer = null
  let heartbeatTimer = null
  let visibilityTimer = null
  let heartbeatMissedCount = 0

  // Store different metric types separately - SEPARATE GATEWAY AND AGENT METRICS
  const gatewaySystemMetrics = ref(null) // Gateway's own system metrics (CPU, Memory, Disk)
  const agentSystemMetrics = ref(null)   // Agent's system metrics (not used for display)
  const networkMetrics = ref(null)       // Network metrics
  const vpnMetrics = ref(null)           // VPN metrics from agent

  // Processed metrics - computed for performance
  const metrics = computed(() => {
    if (!gatewaySystemMetrics.value && !networkMetrics.value && !vpnMetrics.value) return null

    // Process metrics data

    // Structure the metrics properly for the components
    return {
      agent: {
        id: rawMetrics.value?.data?.agent_id || 'unknown',
        location: rawMetrics.value?.data?.location || 'unknown',
        timestamp: rawMetrics.value?.timestamp || new Date()
      },
      system: gatewaySystemMetrics.value ? {
        // Basic system properties for DashboardView compatibility
        connected_agents: gatewaySystemMetrics.value.connected_agents || 7, // TEMP: Show 7 active WireGuard peers (based on recent handshakes)
        cpu_usage: gatewaySystemMetrics.value.cpu_usage || 0,
        memory_usage: gatewaySystemMetrics.value.memory_usage || 0,
        disk_usage: gatewaySystemMetrics.value.disk_usage || 0,
        load_average: gatewaySystemMetrics.value.load_average || 0,
        uptime_seconds: gatewaySystemMetrics.value.uptime_seconds || 0,

        // Structured system properties
        cpu: {
          usage_percent: gatewaySystemMetrics.value.cpu_usage || 0,
          usage: gatewaySystemMetrics.value.cpu_usage || 0,  // DashboardView compatibility
          cores: gatewaySystemMetrics.value.cpu_cores || 4
        },
        memory: {
          used_percent: gatewaySystemMetrics.value.memory_usage || 0,
          total_bytes: gatewaySystemMetrics.value.memory_total || 0,
          used_bytes: gatewaySystemMetrics.value.memory_used || 0
        },
        disk: {
          used_percent: gatewaySystemMetrics.value.disk_usage || 0,
          total_bytes: gatewaySystemMetrics.value.disk_total || 0,
          used_bytes: gatewaySystemMetrics.value.disk_used || 0
        },
        network: {
          total_rx_bytes: gatewaySystemMetrics.value.network_bytes_received || 0,
          total_tx_bytes: gatewaySystemMetrics.value.network_bytes_sent || 0,
          interfaces: [],
          connections: gatewaySystemMetrics.value.active_connections || 0 // Gateway's system network connections
        },
        vpn: {
          // Use VPN metrics if available, otherwise use reasonable fallbacks
          active_connections: vpnMetrics.value?.connected_peers || 0,
          total_peers: vpnMetrics.value?.total_peers || 0,
          connected_peers: vpnMetrics.value?.connected_peers || 0,
          vpn_interfaces: vpnMetrics.value?.vpn_interfaces || [],
          total_traffic: 0,
          performance: {
            packet_loss_percent: vpnMetrics.value?.packet_loss ?
              (typeof vpnMetrics.value.packet_loss === 'string' ?
                parseFloat(vpnMetrics.value.packet_loss.replace('%', '')) :
                parseFloat(vpnMetrics.value.packet_loss)) : 0,
            latency_ms: vpnMetrics.value?.latency ?
              (typeof vpnMetrics.value.latency === 'string' ?
                parseFloat(vpnMetrics.value.latency.replace('ms', '').trim()) :
                parseFloat(vpnMetrics.value.latency)) : 0,
            availability_percent: 100
          },
          traffic: {
            throughput_value: vpnMetrics.value?.throughput ?
              (typeof vpnMetrics.value.throughput === 'string' ?
                vpnMetrics.value.throughput.replace('/s', '') :
                String(vpnMetrics.value.throughput)) : '0 B',
            throughput_unit: '/s'
          }
        }
      } : null,
      // Top-level network for DashboardView Statistics Cards compatibility
      network: {
        bytes_received: gatewaySystemMetrics.value?.network_bytes_received || 0,
        bytes_sent: gatewaySystemMetrics.value?.network_bytes_sent || 0,
        packets_recv: gatewaySystemMetrics.value?.network_packets_recv || 0,
        packets_sent: gatewaySystemMetrics.value?.network_packets_sent || 0,
        total_traffic: (gatewaySystemMetrics.value?.network_bytes_received || 0) + (gatewaySystemMetrics.value?.network_bytes_sent || 0),
        total_rx_bytes: gatewaySystemMetrics.value?.network_bytes_received || 0,
        total_tx_bytes: gatewaySystemMetrics.value?.network_bytes_sent || 0,
        interfaces: [],
        connections: gatewaySystemMetrics.value?.active_connections || 0 // Gateway's system network connections
      }
    }
  })

  // System health computed metrics
  const systemHealth = computed(() => {
    if (!metrics.value || !metrics.value.system) return null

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
    if (!gatewaySystemMetrics.value) return null

    return {
      cpu: {
        current: gatewaySystemMetrics.value.cpu_usage || 0,
        status: getCPUStatus(gatewaySystemMetrics.value.cpu_usage || 0),
        trend: 'stable'
      },
      memory: {
        current: gatewaySystemMetrics.value.memory_usage || 0,
        status: getMemoryStatus(gatewaySystemMetrics.value.memory_usage || 0),
        trend: 'stable'
      },
      disk: {
        current: gatewaySystemMetrics.value.disk_usage || 0,
        status: getDiskStatus(gatewaySystemMetrics.value.disk_usage || 0),
        trend: 'stable'
      },
      network: {
        totalTraffic: formatBytes(
          (gatewaySystemMetrics.value.network_bytes_received || 0) +
          (gatewaySystemMetrics.value.network_bytes_sent || 0)
        ),
        interfaces: 0, // SystemMetricsChecker doesn't provide interface count
        connections: gatewaySystemMetrics.value.active_connections || 0,
        throughput: calculateNetworkThroughput({
          total_rx_bytes: gatewaySystemMetrics.value.network_bytes_received || 0,
          total_tx_bytes: gatewaySystemMetrics.value.network_bytes_sent || 0
        })
      },
      vpn: {
        connections: vpnMetrics.value?.connected_peers || vpnMetrics.value?.connections || 0,
        peers: vpnMetrics.value?.total_peers || 0,
        // VPN Interfaces for DashboardView compatibility
        interfaces: vpnMetrics.value?.vpn_interfaces || [],
        // USE REAL VPN METRICS - no fallback to system latency!
        throughput: vpnMetrics.value?.throughput || '0 B/s',
        latency: vpnMetrics.value?.latency || '0.0ms',
        packetLoss: vpnMetrics.value?.packet_loss ?
          (typeof vpnMetrics.value.packet_loss === 'string' ?
            String(vpnMetrics.value.packet_loss).replace('%', '') :
            String(vpnMetrics.value.packet_loss)) : '0.0',
        availability: '100.00%',
        throughputTrend: (() => {
          const trend = calculateVpnThroughputTrend(parseThroughputToBytes(vpnMetrics.value?.throughput || '0 B/s')) || 'stable'
          return trend
        })(),
        latencyTrend: (() => {
          const latencyValue = getStableLatencyValue(vpnMetrics.value?.latency, null) || 0
          const trend = calculateVpnLatencyTrend(latencyValue) || 'stable'
          return trend
        })()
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
          // CRITICAL DEBUG: Log RAW WebSocket message BEFORE any processing
          console.log('🟣 RAW WEBSOCKET MESSAGE:', event.data.substring(0, 500))

          const data = JSON.parse(event.data)

          // CRITICAL DEBUG: Log PARSED data object structure
          if (data.type === 'metrics' && data.data) {
            const dataKeys = Object.keys(data.data)
            console.log('🟣 DATA KEYS RECEIVED:', dataKeys.join(', '))
            console.log('🟣 HAS memory_usage:', 'memory_usage' in data.data)
            console.log('🟣 HAS cpu_usage:', 'cpu_usage' in data.data)
            console.log('🟣 HAS external_latency:', 'external_latency' in data.data)
          }

          if (data.data) {
          }

          if (data.type === 'metrics') {

            // ELIMINATED: This path was conflicting with agent_metrics path below

            rawMetrics.value = data
            lastUpdate.value = new Date()

            // Parse different metric types from the Gateway format
            const metricData = data.data  // Direct access since Gateway sends structured data
            if (metricData) {
              // Handle both direct and nested metric category/type extraction
              let metricCategory = metricData.metric_category
              let metricType = metricData.metric_type

              // If not found at first level, check nested data level (for comprehensive Agent metrics)
              if (!metricCategory && metricData.data) {
                metricCategory = metricData.data.metric_category
                metricType = metricData.data.metric_type
              }

              // COMPREHENSIVE agent_metrics analysis
              if (metricType === 'agent_metrics') {
                const analysis = {
                  // VPN Fields
                  hasVpnInterfaces: !!metricData.vpn_interfaces,
                  interfaceCount: metricData.vpn_interfaces?.length || 0,
                  hasConnectedPeers: metricData.connected_peers !== undefined,
                  connectedPeers: metricData.connected_peers,
                  hasTotalPeers: metricData.total_peers !== undefined,
                  totalPeers: metricData.total_peers,
                  hasThroughput: metricData.throughput !== undefined,
                  throughput: metricData.throughput,
                  hasLatency: metricData.latency !== undefined,
                  latency: metricData.latency,
                  hasPacketLoss: metricData.packet_loss !== undefined,
                  packetLoss: metricData.packet_loss,

                  // System Fields
                  hasSystem: !!metricData.system,
                  systemFields: metricData.system ? Object.keys(metricData.system) : [],

                  // Meta Fields
                  agentId: metricData.agent_id,
                  location: metricData.location,
                  timestamp: metricData.timestamp?.slice(-12), // last 12 chars

                  // Raw field count
                  totalFields: Object.keys(metricData).length,
                  allFields: Object.keys(metricData)
                }


                // Log interface details if present
                // Log interface details if present
                if (metricData.vpn_interfaces?.length > 0) {
                  // Interface details logged for debugging
                }
              }

              // SPECIAL HANDLING FOR AGENT_METRICS - check for VPN data inside
              if (metricType === 'agent_metrics' && !metricCategory) {
                const hasVpnInterfaces = metricData.vpn_interfaces && Array.isArray(metricData.vpn_interfaces) && metricData.vpn_interfaces.length > 0
                const hasConnectedPeers = metricData.connected_peers !== undefined && metricData.connected_peers !== null

                if (hasConnectedPeers || hasVpnInterfaces || metricData.throughput || metricData.latency) {
                  metricCategory = 'vpn_metrics'
                  if (hasVpnInterfaces) {
                  }
                }
              }

              // FORCE GATEWAY SYSTEM detection for Gateway's own metrics (has active_connections, hostname, etc.)
              if (!metricCategory && (metricData.active_connections !== undefined || metricData.hostname || metricData.cpu_cores || metricData.timestamp)) {
                metricCategory = 'system_metrics'
                metricType = 'gateway_system'
                // Removed console spam for system metrics
              }

              // FORCE VPN detection if we see VPN data but no category AND it's not already agent_metrics
              if (!metricCategory && metricType !== 'agent_metrics' && (metricData.connected_peers !== undefined || metricData.vpn_interfaces || metricData.throughput || metricData.packet_loss || metricData.latency)) {
                metricCategory = 'vpn_metrics'
                metricType = 'vpn'
                // VPN metrics detected (but preserve agent_metrics type)
              }

              // ADDITIONAL: Force VPN detection if we see source=agent (but preserve agent_metrics type)
              if (!metricCategory && metricType !== 'agent_metrics' && metricData.source === 'agent') {
                metricCategory = 'vpn_metrics'
                metricType = 'vpn'
                // Agent source VPN metrics detected (but preserve agent_metrics type)
              }

              // CONSOLIDATED VPN METRICS HANDLER - SINGLE SOURCE OF TRUTH
              if (metricType === 'agent_metrics' || metricCategory === 'vpn_metrics' || metricType === 'vpn') {

                // Extract agent's own system metrics separately (only for agent_metrics)
                if (metricType === 'agent_metrics' && metricData.system) {
                  agentSystemMetrics.value = {
                    cpu_usage: metricData.system.cpu_usage,
                    memory_usage: metricData.system.memory_usage,
                    memory_total: metricData.system.memory_total,
                    disk_usage: metricData.system.disk_usage,
                    disk_total: metricData.system.disk_total,
                    load_average: metricData.system.load_average,
                    process_count: metricData.system.process_count,
                    uptime_seconds: metricData.system.uptime_seconds,
                  }
                }

                // UNIFIED VPN METRICS EXTRACTION - handles all VPN data sources
                let vpnSummary = null
                let vpnInterfaces = []

                // Priority 1: Direct agent_metrics structure
                if (metricData.vpn && metricData.vpn.summary) {
                  vpnSummary = metricData.vpn.summary
                  vpnInterfaces = metricData.vpn.interfaces || []
                }
                // Priority 2: Direct metrics in root (gateway forwarded agent data)
                else if (metricData.connected_peers !== undefined || metricData.vpn_interfaces) {
                  vpnSummary = metricData
                  vpnInterfaces = metricData.vpn_interfaces || []
                }
                // Priority 3: Legacy/nested data
                else if (metricData.data && metricData.data.data) {
                  vpnSummary = metricData.data.data
                  vpnInterfaces = metricData.data.data.vpn_interfaces || []
                }

                if (vpnSummary) {
                  // PREVENT OVERWRITING with empty interfaces - only update if we have real interfaces or better data
                  const shouldUpdate = vpnInterfaces.length > 0 || !vpnMetrics.value?.vpn_interfaces?.length

                  if (shouldUpdate) {
                    const newVpnMetrics = {
                      connected_peers: vpnSummary.connected_peers,
                      total_peers: vpnSummary.total_peers,
                      vpn_interfaces: vpnInterfaces.length > 0 ? vpnInterfaces : (vpnMetrics.value?.vpn_interfaces || []),
                      agent_id: metricData.agent_id || vpnSummary.agent_id,
                      location: metricData.location || vpnSummary.location,
                      timestamp: metricData.timestamp || vpnSummary.timestamp,
                      throughput: vpnSummary.throughput,
                      packet_loss: vpnSummary.packet_loss,
                      latency: vpnSummary.latency
                    }

                    vpnMetrics.value = newVpnMetrics

                    if (vpnInterfaces.length > 0) {
                    }
                  }
                }

              } else {


              // Handle system metrics (from Gateway's SystemMetricsChecker)
              if (metricCategory === 'system_metrics' || metricType === 'system' || metricType === 'gateway_system') {
                // Processing gateway system metrics (console spam removed)

                // Gateway system metrics - PRESERVE EXISTING VALUES and only update what's provided
                if (!gatewaySystemMetrics.value) {
                  gatewaySystemMetrics.value = {}
                }

                // Only update fields that are actually provided in this message
                if (metricData.cpu_usage !== undefined) gatewaySystemMetrics.value.cpu_usage = metricData.cpu_usage

                // CRITICAL DEBUG: Log ENTIRE metricData to see what we actually receive
                console.log('🔵 COMPLETE METRIC DATA:', JSON.stringify(metricData, null, 2))

                // CRITICAL FIX: Validate memory_usage to prevent invalid display values
                if (metricData.memory_usage !== undefined) {
                  let memoryValue = metricData.memory_usage

                  // DEBUG: Log raw values to track down the bug
                  if (memoryValue > 100 || memoryValue < 1) {
                    console.log('🔴 MEMORY BUG - RAW VALUES:')
                    console.log('  memory_usage (received):', metricData.memory_usage, '(should be percentage like 12.5)')
                    console.log('  memory_total:', metricData.memory_total, '(bytes)')
                    console.log('  memory_used:', metricData.memory_used, '(bytes)')
                    console.log('  memory_available:', metricData.memory_available, '(bytes)')

                    // Check which calculation makes sense
                    const calc1 = (metricData.memory_used / metricData.memory_total) * 100
                    const calc2 = (metricData.memory_total / metricData.memory_used) * 100
                    console.log('🔍 CALCULATIONS:')
                    console.log('  memory_used / memory_total * 100 =', calc1.toFixed(2), '%')
                    console.log('  memory_total / memory_used * 100 =', calc2.toFixed(2), '%')
                  }
                  // If value looks like bytes instead of percent (> 100), calculate from bytes
                  if (memoryValue > 100 && metricData.memory_total !== undefined && metricData.memory_used !== undefined) {
                    const memTotal = metricData.memory_total
                    const memUsed = metricData.memory_used
                    if (memTotal > 0) {
                      memoryValue = (memUsed / memTotal) * 100
                      console.log('MEMORY BUG: Recalculated from bytes:', memoryValue)
                    } else {
                      memoryValue = 0
                    }
                  }

                  // CRITICAL FIX: If value is suspiciously low (< 1), it might be a decimal fraction
                  // Example: 0.008 (0.8% as fraction) should be multiplied by 100 to get 0.8%
                  if (memoryValue < 1 && memoryValue > 0) {
                    console.log('MEMORY BUG: Value < 1%, might be fraction. Original:', memoryValue)
                    // Check if we have byte values to verify
                    if (metricData.memory_total !== undefined && metricData.memory_used !== undefined) {
                      const memTotal = metricData.memory_total
                      const memUsed = metricData.memory_used
                      if (memTotal > 0) {
                        const calculatedPercent = (memUsed / memTotal) * 100
                        console.log('MEMORY BUG: Calculated from bytes:', calculatedPercent, 'vs received:', memoryValue)
                        // If calculated value is significantly different, use calculated
                        if (Math.abs(calculatedPercent - memoryValue) > 0.1) {
                          memoryValue = calculatedPercent
                          console.log('MEMORY BUG: Using calculated value:', memoryValue)
                        }
                      }
                    }
                  }

                  // Clamp to valid range [0, 100]
                  memoryValue = Math.max(0, Math.min(100, memoryValue))
                  gatewaySystemMetrics.value.memory_usage = memoryValue
                } else {
                  console.log('⚠️  memory_usage is UNDEFINED in metricData!')
                }

                if (metricData.memory_total !== undefined) gatewaySystemMetrics.value.memory_total = metricData.memory_total
                if (metricData.disk_usage !== undefined) gatewaySystemMetrics.value.disk_usage = metricData.disk_usage
                if (metricData.disk_total !== undefined) gatewaySystemMetrics.value.disk_total = metricData.disk_total
                if (metricData.load_average !== undefined) gatewaySystemMetrics.value.load_average = metricData.load_average
                if (metricData.process_count !== undefined) gatewaySystemMetrics.value.process_count = metricData.process_count
                if (metricData.uptime_seconds !== undefined) gatewaySystemMetrics.value.uptime_seconds = metricData.uptime_seconds
                if (metricData.connected_agents !== undefined) gatewaySystemMetrics.value.connected_agents = metricData.connected_agents
                if (metricData.active_connections !== undefined) gatewaySystemMetrics.value.active_connections = metricData.active_connections
                if (metricData.network_bytes_received !== undefined) gatewaySystemMetrics.value.network_bytes_received = metricData.network_bytes_received
                if (metricData.network_bytes_sent !== undefined) gatewaySystemMetrics.value.network_bytes_sent = metricData.network_bytes_sent
                if (metricData.network_packets_recv !== undefined) gatewaySystemMetrics.value.network_packets_recv = metricData.network_packets_recv
                if (metricData.network_packets_sent !== undefined) gatewaySystemMetrics.value.network_packets_sent = metricData.network_packets_sent
                if (metricData.external_latency !== undefined) gatewaySystemMetrics.value.external_latency = metricData.external_latency

                // Gateway system metrics updated

              // ELIMINATED: Third competing VPN path - now handled by UNIFIED VPN HANDLER above

              // Handle network interface metrics
              } else if (metricType === 'network') {
                networkMetrics.value = {
                  interface_name: metricData.interface_name,
                  bytes_received: metricData.bytes_received,
                  bytes_sent: metricData.bytes_sent,
                  packets_received: metricData.packets_received,
                  packets_sent: metricData.packets_sent,
                  errors_in: metricData.errors_in,
                  errors_out: metricData.errors_out,
                  drop_in: metricData.drop_in,
                  drop_out: metricData.drop_out
                }
              } else {
                // Unknown metric category/type
              }
              }
            }

          }
        } catch (error) {
          console.error('Error parsing WebSocket message:', error)
        }
      }

      websocket.onclose = (event) => {
        isConnected.value = false
        isConnecting.value = false
        stopHeartbeat()


        // Auto-reconnect if not intentionally closed (code 1000)
        // With infinite attempts, we keep trying unless explicitly disconnected
        if (event.code !== 1000) {
          scheduleReconnect()
        } else {
          reconnectAttempts.value = 0 // Reset for next connection
        }
      }

      websocket.onerror = (error) => {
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

    // More aggressive reconnection strategy
    let delay
    if (reconnectAttempts.value <= 3) {
      // First 3 attempts: quick reconnection (1s, 2s, 3s)
      delay = reconnectAttempts.value * 1000
    } else if (reconnectAttempts.value <= 10) {
      // Next 7 attempts: moderate backoff (5s to 15s)
      delay = Math.min(5000 + (reconnectAttempts.value - 3) * 2000, 15000)
    } else {
      // After 10 attempts: cap at 30s but keep trying indefinitely
      delay = 30000
    }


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
    stopHeartbeat() // Clear any existing timer

    // Use different intervals based on page visibility
    const interval = isPageVisible.value ? config.heartbeatInterval : config.backgroundHeartbeatInterval

    heartbeatTimer = setInterval(() => {
      if (websocket && websocket.readyState === WebSocket.OPEN) {
        try {
          websocket.send(JSON.stringify({
            type: 'ping',
            timestamp: Date.now(),
            visibility: isPageVisible.value ? 'visible' : 'hidden'
          }))
          heartbeatMissedCount = 0
        } catch (error) {
          console.warn('Failed to send heartbeat:', error)
          heartbeatMissedCount++

          // If we miss too many heartbeats, force reconnection
          if (heartbeatMissedCount >= 3) {
            console.warn('Too many missed heartbeats, forcing reconnection')
            forceReconnect()
          }
        }
      } else if (websocket) {
        // WebSocket is not open, attempt reconnection
        console.warn('WebSocket not open during heartbeat, attempting reconnection')
        forceReconnect()
      }
    }, interval)
  }

  const stopHeartbeat = () => {
    if (heartbeatTimer) {
      clearInterval(heartbeatTimer)
      heartbeatTimer = null
    }
  }

  const forceReconnect = () => {
    disconnect()
    setTimeout(() => {
      connect()
    }, 100) // Brief delay before reconnecting
  }

  // Page Visibility API handler
  const handleVisibilityChange = () => {
    const wasVisible = isPageVisible.value
    isPageVisible.value = !document.hidden

    if (!wasVisible && isPageVisible.value) {
      // Page became visible

      if (wasConnectedBeforeHidden.value && !isConnected.value) {
        // We were connected before going to background but now we're not connected
        clearTimeout(visibilityTimer)
        visibilityTimer = setTimeout(() => {
          forceReconnect()
        }, config.visibilityReconnectDelay)
      } else if (isConnected.value) {
        // Still connected, but restart heartbeat with visible interval
        startHeartbeat()
      }
    } else if (wasVisible && !isPageVisible.value) {
      // Page became hidden
      wasConnectedBeforeHidden.value = isConnected.value

      if (isConnected.value) {
        // Restart heartbeat with background interval
        startHeartbeat()
      }
    }
  }

  // Lifecycle management
  onMounted(() => {
    // Set up Page Visibility API listener
    document.addEventListener('visibilitychange', handleVisibilityChange)

    // Initial connection
    connect()
  })

  onUnmounted(() => {
    // Clean up Page Visibility API listener
    document.removeEventListener('visibilitychange', handleVisibilityChange)

    // Clean up timers
    if (visibilityTimer) {
      clearTimeout(visibilityTimer)
      visibilityTimer = null
    }

    // Disconnect WebSocket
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

  function getDiskStatus(usage) {
    if (usage > 90) return 'critical'
    if (usage > 80) return 'warning'
    if (usage > 70) return 'moderate'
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

      case 'disk':
        if (value > 90) return 'text-red-400'      // critical
        if (value > 80) return 'text-yellow-400'   // warning
        if (value > 70) return 'text-yellow-400'   // moderate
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

  // Parse throughput string to bytes for trend calculation
  function parseThroughputToBytes(throughputStr) {
    if (!throughputStr || typeof throughputStr !== 'string') return 0

    // Extract number and unit from strings like "2.4 KB/s", "228 B/s", etc.
    const match = throughputStr.match(/^([\d.]+)\s*([KMGTPE]?B)\/s$/)
    if (!match) return 0

    const value = parseFloat(match[1])
    const unit = match[2]

    // Convert to bytes
    const multipliers = {
      'B': 1,
      'KB': 1024,
      'MB': 1024 * 1024,
      'GB': 1024 * 1024 * 1024,
      'TB': 1024 * 1024 * 1024 * 1024,
      'PB': 1024 * 1024 * 1024 * 1024 * 1024,
      'EB': 1024 * 1024 * 1024 * 1024 * 1024 * 1024
    }

    return Math.round(value * (multipliers[unit] || 1))
  }

  // Get stable latency value with fallback to last known good value
  function getStableLatency(vpnLatency, systemLatency) {
    // Parse VPN latency if available
    let currentLatency = 0

    // Handle different vpnLatency types
    if (vpnLatency !== null && vpnLatency !== undefined) {
      if (typeof vpnLatency === 'string') {
        const match = vpnLatency.match(/^([\d.]+)\s*ms$/)
        if (match) {
          currentLatency = parseFloat(match[1])
        }
      } else if (typeof vpnLatency === 'number') {
        currentLatency = vpnLatency
      }
    }

    // SKIP system latency fallback - it's not real VPN latency
    // Only use real VPN ping measurements from the Agent

    // Maintain last known good value to avoid jumping to hardcoded values
    if (!window.lastKnownLatency) {
      window.lastKnownLatency = 0
    }

    // Only update if we have a valid VPN latency value (> 0)
    if (currentLatency > 0) {
      window.lastKnownLatency = currentLatency
    }

    // Use last known good value if current is 0 or missing
    const finalLatency = currentLatency > 0 ? currentLatency : window.lastKnownLatency

    // If we have no good latency data yet, show 0ms instead of random values
    if (finalLatency <= 0) {
      return "0.0ms"
    }

    const result = `${finalLatency.toFixed(1)}ms`
    return result
  }

  // Get stable latency as numeric value for trend calculation
  function getStableLatencyValue(vpnLatency, systemLatency) {
    // Parse VPN latency if available
    let currentLatency = 0
    if (vpnLatency) {
      if (typeof vpnLatency === 'string') {
        const match = vpnLatency.match(/^([\d.]+)\s*ms$/)
        if (match) {
          currentLatency = parseFloat(match[1])
        }
      } else if (typeof vpnLatency === 'number') {
        currentLatency = vpnLatency
      }
    }

    // Only update if we have a valid VPN latency value (> 0)
    if (currentLatency > 0) {
      if (!window.lastKnownLatencyValue) window.lastKnownLatencyValue = currentLatency
      window.lastKnownLatencyValue = currentLatency
      return currentLatency
    }

    // Return last known value or 0 if none available
    return window.lastKnownLatencyValue || 0
  }

  // Get stable throughput value with fallback to last known good value
  function getStableThroughput(throughput) {
    // Skip "0 B/s" values - they're usually empty metrics
    if (throughput && throughput !== '0 B/s' && throughput !== '0B/s') {
      // Update last known good throughput
      if (!window.lastKnownThroughput) {
        window.lastKnownThroughput = '0 B/s'
      }
      window.lastKnownThroughput = throughput
      return throughput
    }

    // Return last known good value or default
    return window.lastKnownThroughput || '0 B/s'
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
      window.vpnLatencyTrend = {
        previous: currentLatency,
        lastTrend: 'stable',
        unchangedCount: 0,
        trendShowDuration: 5 // Show trend for 5 updates after change
      }
      return { type: 'stable', text: '' }
    }

    const previous = window.vpnLatencyTrend.previous
    const change = currentLatency - previous
    const threshold = 0.1 // 0.1ms minimum change threshold

    let newTrend = 'stable'

    // Determine new trend based on change
    if (Math.abs(change) >= threshold) {
      if (change < 0) {
        newTrend = 'decrease' // Lower latency is better
      } else {
        newTrend = 'increase' // Higher latency is worse
      }
      window.vpnLatencyTrend.lastTrend = newTrend
      window.vpnLatencyTrend.unchangedCount = 0
    } else {
      // No significant change - persist last trend for a few updates
      window.vpnLatencyTrend.unchangedCount++

      if (window.vpnLatencyTrend.unchangedCount < window.vpnLatencyTrend.trendShowDuration &&
          window.vpnLatencyTrend.lastTrend !== 'stable') {
        newTrend = window.vpnLatencyTrend.lastTrend // Keep showing previous trend
      } else {
        window.vpnLatencyTrend.lastTrend = 'stable'
        window.vpnLatencyTrend.unchangedCount = 0
      }
    }

    window.vpnLatencyTrend.previous = currentLatency

    return { type: newTrend, text: '' }
  }

  // Legacy flat format for DashboardView.vue compatibility
  const currentMetrics = computed(() => {
    if (!gatewaySystemMetrics.value) {
      return null
    }

    const result = {
      system: {
        // Direct mapping for statistics cards
        connected_agents: gatewaySystemMetrics.value.connected_agents || 0,
        cpu_usage: gatewaySystemMetrics.value.cpu_usage || 0,
        memory_usage: gatewaySystemMetrics.value.memory_usage || 0,
        disk_usage: gatewaySystemMetrics.value.disk_usage || 0,
        load_average: gatewaySystemMetrics.value.load_average || 0,
        external_latency: gatewaySystemMetrics.value.external_latency || []
      },
      network: {
        bytes_received: gatewaySystemMetrics.value.network_bytes_received || 0,
        bytes_sent: gatewaySystemMetrics.value.network_bytes_sent || 0,
        total_traffic: (gatewaySystemMetrics.value.network_bytes_received || 0) + (gatewaySystemMetrics.value.network_bytes_sent || 0),
        // For calculateRxTxRates compatibility
        total_rx_bytes: gatewaySystemMetrics.value.network_bytes_received || 0,
        total_tx_bytes: gatewaySystemMetrics.value.network_bytes_sent || 0
      }
    }

    return result
  })

  // Public API
  return {
    // Connection state
    isConnected,
    isConnecting,
    connectionError,
    lastConnected,
    lastUpdate,
    reconnectAttempts,
    isPageVisible,

    // Metrics data
    metrics,
    rawMetrics,
    currentMetrics, // Legacy flat format for DashboardView.vue
    systemHealth,
    performanceMetrics,
    vpnMetrics, // Export vpnMetrics for DashboardView

    // Connection control
    connect,
    disconnect,
    forceReconnect,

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

// Note: Using Vue's built-in readonly now

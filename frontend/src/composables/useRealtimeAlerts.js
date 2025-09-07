import { ref, watch, computed } from 'vue'
import { useToast } from '@/composables/useToast'

/**
 * Vue 3 Composable for real-time system alerts
 * Monitors metrics and generates alerts based on thresholds
 * 
 * ULTRATHINK Implementation:
 * - Configurable alert thresholds
 * - Rate limiting to prevent spam
 * - Persistent alert history
 * - Severity classification
 * - Auto-resolution tracking
 */
export function useRealtimeAlerts(options = {}) {
  const { addToast } = useToast()

  // Configuration
  const config = {
    // CPU thresholds
    cpuWarningThreshold: options.cpuWarningThreshold || 75,
    cpuCriticalThreshold: options.cpuCriticalThreshold || 90,
    
    // Memory thresholds
    memoryWarningThreshold: options.memoryWarningThreshold || 85,
    memoryCriticalThreshold: options.memoryCriticalThreshold || 95,
    
    // VPN thresholds
    vpnLatencyWarningThreshold: options.vpnLatencyWarningThreshold || 100,
    vpnLatencyCriticalThreshold: options.vpnLatencyCriticalThreshold || 200,
    vpnPacketLossWarningThreshold: options.vpnPacketLossWarningThreshold || 2,
    vpnPacketLossCriticalThreshold: options.vpnPacketLossCriticalThreshold || 5,
    vpnAvailabilityWarningThreshold: options.vpnAvailabilityWarningThreshold || 98,
    vpnAvailabilityCriticalThreshold: options.vpnAvailabilityCriticalThreshold || 95,
    
    // Alert rate limiting (minimum time between same alert type)
    alertCooldown: options.alertCooldown || 300000, // 5 minutes
    
    // Maximum alerts to keep in history
    maxAlertHistory: options.maxAlertHistory || 100,
    
    ...options
  }

  // Alert state
  const alerts = ref([])
  const activeAlerts = ref(new Map()) // Track active alerts by type
  const alertCooldowns = ref(new Map()) // Track cooldown timers
  const alertHistory = ref([])

  // Alert statistics
  const alertStats = computed(() => {
    const now = Date.now()
    const last24h = alerts.value.filter(alert => now - alert.timestamp < 24 * 60 * 60 * 1000)
    const lastHour = alerts.value.filter(alert => now - alert.timestamp < 60 * 60 * 1000)
    
    return {
      total: alerts.value.length,
      last24h: last24h.length,
      lastHour: lastHour.length,
      critical: alerts.value.filter(alert => alert.severity === 'critical').length,
      warning: alerts.value.filter(alert => alert.severity === 'warning').length,
      resolved: alerts.value.filter(alert => alert.resolved).length
    }
  })

  // Current system status
  const systemStatus = computed(() => {
    const criticalCount = Array.from(activeAlerts.value.values())
      .filter(alert => alert.severity === 'critical').length
    const warningCount = Array.from(activeAlerts.value.values())
      .filter(alert => alert.severity === 'warning').length

    if (criticalCount > 0) return 'critical'
    if (warningCount > 0) return 'warning'
    return 'healthy'
  })

  // Monitor metrics and generate alerts
  function monitorMetrics(metrics) {
    if (!metrics?.system) return

    const timestamp = Date.now()
    
    // Monitor CPU
    monitorCPU(metrics.system.cpu, timestamp)
    
    // Monitor Memory
    monitorMemory(metrics.system.memory, timestamp)
    
    // Monitor VPN
    if (metrics.system.vpn) {
      monitorVPN(metrics.system.vpn, timestamp)
    }
    
    // Monitor Network
    if (metrics.system.network) {
      monitorNetwork(metrics.system.network, timestamp)
    }

    // Clean up old cooldowns
    cleanupCooldowns()
  }

  // CPU monitoring
  function monitorCPU(cpu, timestamp) {
    const usage = cpu.usage
    const alertType = 'cpu_usage'

    if (usage >= config.cpuCriticalThreshold) {
      createAlert({
        type: alertType,
        severity: 'critical',
        title: 'Critical CPU Usage',
        message: `CPU usage is at ${usage.toFixed(1)}% (threshold: ${config.cpuCriticalThreshold}%)`,
        value: usage,
        threshold: config.cpuCriticalThreshold,
        timestamp,
        category: 'system',
        icon: 'cpu',
        actions: [
          { label: 'View Processes', action: 'view_processes' },
          { label: 'View Details', action: 'view_cpu_details' }
        ]
      })
    } else if (usage >= config.cpuWarningThreshold) {
      createAlert({
        type: alertType,
        severity: 'warning',
        title: 'High CPU Usage',
        message: `CPU usage is at ${usage.toFixed(1)}% (threshold: ${config.cpuWarningThreshold}%)`,
        value: usage,
        threshold: config.cpuWarningThreshold,
        timestamp,
        category: 'system',
        icon: 'cpu',
        actions: [
          { label: 'View Details', action: 'view_cpu_details' }
        ]
      })
    } else {
      // Resolve CPU alert if it exists
      resolveAlert(alertType)
    }
  }

  // Memory monitoring
  function monitorMemory(memory, timestamp) {
    const usage = memory.used_percent
    const alertType = 'memory_usage'

    if (usage >= config.memoryCriticalThreshold) {
      createAlert({
        type: alertType,
        severity: 'critical',
        title: 'Critical Memory Usage',
        message: `Memory usage is at ${usage.toFixed(1)}% (threshold: ${config.memoryCriticalThreshold}%)`,
        value: usage,
        threshold: config.memoryCriticalThreshold,
        timestamp,
        category: 'system',
        icon: 'memory',
        actions: [
          { label: 'View Processes', action: 'view_processes' },
          { label: 'Free Memory', action: 'free_memory' }
        ]
      })
    } else if (usage >= config.memoryWarningThreshold) {
      createAlert({
        type: alertType,
        severity: 'warning',
        title: 'High Memory Usage',
        message: `Memory usage is at ${usage.toFixed(1)}% (threshold: ${config.memoryWarningThreshold}%)`,
        value: usage,
        threshold: config.memoryWarningThreshold,
        timestamp,
        category: 'system',
        icon: 'memory',
        actions: [
          { label: 'View Details', action: 'view_memory_details' }
        ]
      })
    } else {
      resolveAlert(alertType)
    }
  }

  // VPN monitoring
  function monitorVPN(vpn, timestamp) {
    // Monitor VPN connections
    if (vpn.active_connections === 0) {
      createAlert({
        type: 'vpn_no_connections',
        severity: 'warning',
        title: 'No VPN Connections',
        message: 'No active VPN connections detected',
        value: 0,
        timestamp,
        category: 'vpn',
        icon: 'vpn',
        actions: [
          { label: 'Check VPN Config', action: 'check_vpn_config' },
          { label: 'Restart VPN', action: 'restart_vpn' }
        ]
      })
    } else {
      resolveAlert('vpn_no_connections')
    }

    // Monitor VPN performance
    if (vpn.performance) {
      const { latency, packet_loss, availability } = vpn.performance

      // Latency alerts
      if (latency >= config.vpnLatencyCriticalThreshold) {
        createAlert({
          type: 'vpn_high_latency',
          severity: 'critical',
          title: 'Critical VPN Latency',
          message: `VPN latency is ${latency.toFixed(1)}ms (threshold: ${config.vpnLatencyCriticalThreshold}ms)`,
          value: latency,
          threshold: config.vpnLatencyCriticalThreshold,
          timestamp,
          category: 'vpn',
          icon: 'latency'
        })
      } else if (latency >= config.vpnLatencyWarningThreshold) {
        createAlert({
          type: 'vpn_high_latency',
          severity: 'warning',
          title: 'High VPN Latency',
          message: `VPN latency is ${latency.toFixed(1)}ms (threshold: ${config.vpnLatencyWarningThreshold}ms)`,
          value: latency,
          threshold: config.vpnLatencyWarningThreshold,
          timestamp,
          category: 'vpn',
          icon: 'latency'
        })
      } else {
        resolveAlert('vpn_high_latency')
      }

      // Packet loss alerts
      if (packet_loss >= config.vpnPacketLossCriticalThreshold) {
        createAlert({
          type: 'vpn_packet_loss',
          severity: 'critical',
          title: 'Critical VPN Packet Loss',
          message: `VPN packet loss is ${packet_loss.toFixed(2)}% (threshold: ${config.vpnPacketLossCriticalThreshold}%)`,
          value: packet_loss,
          threshold: config.vpnPacketLossCriticalThreshold,
          timestamp,
          category: 'vpn',
          icon: 'packet_loss'
        })
      } else if (packet_loss >= config.vpnPacketLossWarningThreshold) {
        createAlert({
          type: 'vpn_packet_loss',
          severity: 'warning',
          title: 'VPN Packet Loss Detected',
          message: `VPN packet loss is ${packet_loss.toFixed(2)}% (threshold: ${config.vpnPacketLossWarningThreshold}%)`,
          value: packet_loss,
          threshold: config.vpnPacketLossWarningThreshold,
          timestamp,
          category: 'vpn',
          icon: 'packet_loss'
        })
      } else {
        resolveAlert('vpn_packet_loss')
      }

      // Availability alerts
      if (availability < config.vpnAvailabilityCriticalThreshold) {
        createAlert({
          type: 'vpn_low_availability',
          severity: 'critical',
          title: 'Critical VPN Availability',
          message: `VPN availability is ${availability.toFixed(2)}% (threshold: ${config.vpnAvailabilityCriticalThreshold}%)`,
          value: availability,
          threshold: config.vpnAvailabilityCriticalThreshold,
          timestamp,
          category: 'vpn',
          icon: 'availability'
        })
      } else if (availability < config.vpnAvailabilityWarningThreshold) {
        createAlert({
          type: 'vpn_low_availability',
          severity: 'warning',
          title: 'Low VPN Availability',
          message: `VPN availability is ${availability.toFixed(2)}% (threshold: ${config.vpnAvailabilityWarningThreshold}%)`,
          value: availability,
          threshold: config.vpnAvailabilityWarningThreshold,
          timestamp,
          category: 'vpn',
          icon: 'availability'
        })
      } else {
        resolveAlert('vpn_low_availability')
      }
    }
  }

  // Network monitoring
  function monitorNetwork(network, timestamp) {
    // Monitor for network interface down
    if (network.interfaces) {
      const downInterfaces = network.interfaces.filter(iface => iface.status !== 'up')
      
      if (downInterfaces.length > 0) {
        downInterfaces.forEach(iface => {
          createAlert({
            type: `network_interface_down_${iface.name}`,
            severity: 'warning',
            title: 'Network Interface Down',
            message: `Network interface ${iface.name} is down`,
            timestamp,
            category: 'network',
            icon: 'network',
            actions: [
              { label: 'Check Interface', action: 'check_interface', params: { interface: iface.name } }
            ]
          })
        })
      } else {
        // Resolve interface down alerts
        network.interfaces.forEach(iface => {
          resolveAlert(`network_interface_down_${iface.name}`)
        })
      }
    }
  }

  // Create or update alert
  function createAlert(alertData) {
    const { type } = alertData

    // Check cooldown
    if (isInCooldown(type)) {
      return
    }

    // Create alert object
    const alert = {
      id: generateAlertId(),
      ...alertData,
      resolved: false,
      resolvedAt: null,
      acknowledgedAt: null
    }

    // Add to alerts array
    alerts.value.unshift(alert)

    // Update active alerts
    activeAlerts.value.set(type, alert)

    // Add to history
    addToAlertHistory(alert)

    // Set cooldown
    setCooldown(type)

    // Show toast notification
    showToastNotification(alert)

    // Trim alerts if too many
    if (alerts.value.length > config.maxAlertHistory) {
      alerts.value = alerts.value.slice(0, config.maxAlertHistory)
    }
  }

  // Resolve alert
  function resolveAlert(type) {
    if (activeAlerts.value.has(type)) {
      const alert = activeAlerts.value.get(type)
      alert.resolved = true
      alert.resolvedAt = Date.now()
      
      activeAlerts.value.delete(type)
      
      // Show resolution toast for critical alerts
      if (alert.severity === 'critical') {
        addToast({
          type: 'success',
          title: 'Alert Resolved',
          message: `${alert.title} has been resolved`,
          duration: 5000
        })
      }
    }
  }

  // Helper functions
  function isInCooldown(type) {
    const cooldownEnd = alertCooldowns.value.get(type)
    return cooldownEnd && Date.now() < cooldownEnd
  }

  function setCooldown(type) {
    alertCooldowns.value.set(type, Date.now() + config.alertCooldown)
  }

  function cleanupCooldowns() {
    const now = Date.now()
    for (const [type, cooldownEnd] of alertCooldowns.value.entries()) {
      if (now >= cooldownEnd) {
        alertCooldowns.value.delete(type)
      }
    }
  }

  function generateAlertId() {
    return `alert_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`
  }

  function addToAlertHistory(alert) {
    alertHistory.value.unshift({
      ...alert,
      historicalTimestamp: Date.now()
    })

    // Keep only last 1000 historical alerts
    if (alertHistory.value.length > 1000) {
      alertHistory.value = alertHistory.value.slice(0, 1000)
    }
  }

  function showToastNotification(alert) {
    const toastType = alert.severity === 'critical' ? 'error' : 'warning'
    
    addToast({
      type: toastType,
      title: alert.title,
      message: alert.message,
      duration: alert.severity === 'critical' ? 0 : 8000, // Critical alerts don't auto-dismiss
      persistent: alert.severity === 'critical',
      actions: alert.actions || []
    })
  }

  // Alert management functions
  function acknowledgeAlert(alertId) {
    const alert = alerts.value.find(a => a.id === alertId)
    if (alert && !alert.acknowledgedAt) {
      alert.acknowledgedAt = Date.now()
    }
  }

  function dismissAlert(alertId) {
    const alertIndex = alerts.value.findIndex(a => a.id === alertId)
    if (alertIndex !== -1) {
      const alert = alerts.value[alertIndex]
      if (activeAlerts.value.has(alert.type)) {
        activeAlerts.value.delete(alert.type)
      }
      alerts.value.splice(alertIndex, 1)
    }
  }

  function clearAllAlerts() {
    alerts.value = []
    activeAlerts.value.clear()
  }

  function clearResolvedAlerts() {
    alerts.value = alerts.value.filter(alert => !alert.resolved)
  }

  // Public API
  return {
    // Alert data
    alerts: readonly(alerts),
    activeAlerts: computed(() => Array.from(activeAlerts.value.values())),
    alertHistory: readonly(alertHistory),
    alertStats,
    systemStatus,

    // Monitoring
    monitorMetrics,

    // Alert management
    acknowledgeAlert,
    dismissAlert,
    clearAllAlerts,
    clearResolvedAlerts,

    // Configuration
    config,
    
    // Status helpers
    hasActiveAlerts: computed(() => activeAlerts.value.size > 0),
    criticalAlertCount: computed(() => 
      Array.from(activeAlerts.value.values()).filter(alert => alert.severity === 'critical').length
    ),
    warningAlertCount: computed(() => 
      Array.from(activeAlerts.value.values()).filter(alert => alert.severity === 'warning').length
    )
  }
}

// Helper function to make refs readonly
function readonly(ref) {
  return computed(() => ref.value)
}
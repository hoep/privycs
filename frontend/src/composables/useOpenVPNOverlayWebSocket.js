/**
 * useOpenVPNOverlayWebSocket - Vue 3 Composable for OpenVPN Overlay Real-Time Updates
 *
 * Provides reactive state management for OpenVPN overlay exits (VPN exit points).
 * Uses the singleton WebSocket connection from useWebSocket.
 *
 * ARCHITECTURE:
 * - Uses existing WebSocket singleton (no duplicate connections)
 * - Subscribes to OpenVPN Overlay-specific message types
 * - Provides reactive refs for exit state and health
 * - Auto-cleanup on component unmount
 *
 * SUPPORTED EVENTS (from Gateway):
 * - ovpn_overlay_exit_status: Exit status change (active, inactive, error)
 * - ovpn_overlay_full_sync: Full state sync from agent
 * - ovpn_overlay_activation_result: Activation success/failure
 * - ovpn_overlay_deactivation_result: Deactivation success/failure
 * - ovpn_overlay_health_check: Health check results
 *
 * NAMESPACE SYSTEM:
 * - Each exit runs in isolated network namespace (ns-ovpn-{exit_name})
 * - veth pairs connect namespace to host (v0-ovpn-{id} <-> v1-ovpn-{id})
 * - Supports routing through both OpenVPN AND WireGuard exits
 */

import { tr } from '@/i18n'
import { ref, reactive, onMounted, onUnmounted, computed } from 'vue'
import { useWebSocket } from './useWebSocket'
import { useToast } from './useToast'

// Reactive state - shared across all components using this composable
const exits = reactive(new Map())           // exitId -> exit state
const providers = reactive(new Map())       // providerId -> provider info
const healthStatus = reactive(new Map())    // exitId -> health metrics
const lastUpdate = ref(null)
const isSubscribed = ref(false)

// Unified routing state (supports both WireGuard and OpenVPN)
const unifiedExits = reactive(new Map())    // Combined WG + OVPN exits

// Event handlers storage for cleanup
let unsubscribers = []

/**
 * Main composable function
 * @param {Object} options - Configuration options
 * @param {boolean} options.showToasts - Show toast notifications for events (default: true)
 * @param {Function} options.onExitStatusChange - Callback for exit status changes
 * @param {Function} options.onActivationResult - Callback for activation results
 * @param {Function} options.onHealthUpdate - Callback for health updates
 * @returns {Object} Reactive state and methods
 */
export function useOpenVPNOverlayWebSocket(options = {}) {
  const { connected, on } = useWebSocket()
  const toast = useToast()

  const config = {
    showToasts: options.showToasts !== false,
    onExitStatusChange: options.onExitStatusChange || null,
    onActivationResult: options.onActivationResult || null,
    onDeactivationResult: options.onDeactivationResult || null,
    onHealthUpdate: options.onHealthUpdate || null,
    onFullSync: options.onFullSync || null,
    ...options
  }

  // ============================================================================
  // EVENT HANDLERS
  // ============================================================================

  /**
   * Handle exit status update
   * Message format: { exit_id, exit_name, status, namespace_up, openvpn_up, tunnel_ip, latency_ms, bytes_rx, bytes_tx }
   */
  const handleExitStatus = (data) => {
    if (!data || !data.exit_id) return

    const exitId = String(data.exit_id)
    const existing = exits.get(exitId) || {}

    // Determine overall health status
    const isHealthy = data.status === 'active' && data.namespace_up && data.openvpn_up

    exits.set(exitId, {
      ...existing,
      id: data.exit_id,
      exitName: data.exit_name,
      status: data.status,
      namespaceUp: data.namespace_up,
      openvpnUp: data.openvpn_up,
      tunnelIp: data.tunnel_ip,
      latencyMs: data.latency_ms,
      bytesReceived: data.bytes_rx,
      bytesSent: data.bytes_tx,
      isHealthy,
      lastUpdate: new Date()
    })

    // Update health status map
    healthStatus.set(exitId, {
      exitId: data.exit_id,
      status: isHealthy ? 'healthy' : (data.status === 'error' ? 'error' : 'degraded'),
      latencyMs: data.latency_ms,
      namespaceUp: data.namespace_up,
      openvpnUp: data.openvpn_up,
      lastCheck: new Date()
    })

    // Update unified exits map (for cross-protocol routing)
    unifiedExits.set(`ovpn-${exitId}`, {
      id: data.exit_id,
      name: data.exit_name,
      protocol: 'openvpn',
      status: data.status,
      isHealthy,
      latencyMs: data.latency_ms,
      lastUpdate: new Date()
    })

    lastUpdate.value = new Date()

    // Show toast notification
    if (config.showToasts && data.status) {
      const statusMessages = {
        active: { type: 'success', msg: tr('OpenVPN exit {0} is now active', [data.exit_name]) },
        starting: { type: 'info', msg: tr('OpenVPN exit {0} is starting...', [data.exit_name]) },
        stopping: { type: 'info', msg: tr('OpenVPN exit {0} is stopping...', [data.exit_name]) },
        inactive: { type: 'warning', msg: tr('OpenVPN exit {0} is inactive', [data.exit_name]) },
        error: { type: 'error', msg: tr('OpenVPN exit {0} has an error', [data.exit_name]) },
        disconnected: { type: 'warning', msg: tr('OpenVPN exit {0} lost connectivity', [data.exit_name]) }
      }

      const notification = statusMessages[data.status]
      if (notification) {
        toast[notification.type](notification.msg)
      }
    }

    // Call custom callback if provided
    if (config.onExitStatusChange) {
      config.onExitStatusChange(data)
    }
  }

  /**
   * Handle full state sync from agent
   * Message format: { agent_id, exits: [{ exit_id, exit_name, status, namespace_up, openvpn_up, ... }] }
   */
  const handleFullSync = (data) => {
    if (!data || !data.exits) return

    for (const exitData of data.exits) {
      const exitId = String(exitData.exit_id)
      const isHealthy = exitData.status === 'active' && exitData.namespace_up && exitData.openvpn_up

      exits.set(exitId, {
        id: exitData.exit_id,
        exitName: exitData.exit_name,
        providerId: exitData.provider_id,
        status: exitData.status,
        namespaceUp: exitData.namespace_up,
        openvpnUp: exitData.openvpn_up,
        autostart: exitData.autostart,
        configHash: exitData.config_hash,
        useDco: exitData.use_dco,
        tunnelIp: exitData.tunnel_ip,
        latencyMs: exitData.latency_ms,
        bytesReceived: exitData.bytes_rx,
        bytesSent: exitData.bytes_tx,
        lastStart: exitData.last_start,
        lastError: exitData.last_error,
        retryCount: exitData.retry_count,
        isHealthy,
        lastUpdate: new Date()
      })

      // Update health status
      healthStatus.set(exitId, {
        exitId: exitData.exit_id,
        status: isHealthy ? 'healthy' : (exitData.status === 'error' ? 'error' : 'degraded'),
        latencyMs: exitData.latency_ms,
        namespaceUp: exitData.namespace_up,
        openvpnUp: exitData.openvpn_up,
        lastCheck: new Date()
      })

      // Update unified exits map
      unifiedExits.set(`ovpn-${exitId}`, {
        id: exitData.exit_id,
        name: exitData.exit_name,
        protocol: 'openvpn',
        status: exitData.status,
        isHealthy,
        latencyMs: exitData.latency_ms,
        lastUpdate: new Date()
      })
    }

    lastUpdate.value = new Date()

    if (config.onFullSync) {
      config.onFullSync(data)
    }
  }

  /**
   * Handle activation result
   * Message format: { exit_id, exit_name, success, error, timestamp }
   */
  const handleActivationResult = (data) => {
    if (!data) return

    const exitId = String(data.exit_id)
    const existing = exits.get(exitId) || {}

    if (data.success) {
      exits.set(exitId, {
        ...existing,
        id: data.exit_id,
        exitName: data.exit_name,
        status: 'active',
        lastUpdate: new Date()
      })

      if (config.showToasts) {
        toast.success(tr('OpenVPN exit {0} activated successfully', [data.exit_name]))
      }
    } else {
      exits.set(exitId, {
        ...existing,
        id: data.exit_id,
        exitName: data.exit_name,
        status: 'error',
        lastError: data.error,
        lastUpdate: new Date()
      })

      if (config.showToasts) {
        toast.error(tr('Failed to activate {0}: {1}', [data.exit_name, data.error]))
      }
    }

    lastUpdate.value = new Date()

    if (config.onActivationResult) {
      config.onActivationResult(data)
    }
  }

  /**
   * Handle deactivation result
   * Message format: { exit_id, exit_name, success, error, timestamp }
   */
  const handleDeactivationResult = (data) => {
    if (!data) return

    const exitId = String(data.exit_id)
    const existing = exits.get(exitId) || {}

    if (data.success) {
      exits.set(exitId, {
        ...existing,
        id: data.exit_id,
        exitName: data.exit_name,
        status: 'inactive',
        namespaceUp: false,
        openvpnUp: false,
        isHealthy: false,
        lastUpdate: new Date()
      })

      if (config.showToasts) {
        toast.info(tr('OpenVPN exit {0} deactivated', [data.exit_name]))
      }
    } else {
      if (config.showToasts) {
        toast.error(tr('Failed to deactivate {0}: {1}', [data.exit_name, data.error]))
      }
    }

    lastUpdate.value = new Date()

    if (config.onDeactivationResult) {
      config.onDeactivationResult(data)
    }
  }

  /**
   * Handle health check result
   * Message format: { exit_id, exit_name, healthy, latency_ms, error }
   */
  const handleHealthCheck = (data) => {
    if (!data || !data.exit_id) return

    const exitId = String(data.exit_id)
    const existing = exits.get(exitId) || {}

    healthStatus.set(exitId, {
      exitId: data.exit_id,
      status: data.healthy ? 'healthy' : 'unhealthy',
      latencyMs: data.latency_ms,
      error: data.error,
      lastCheck: new Date()
    })

    // Update exit health flag
    if (existing.id) {
      exits.set(exitId, {
        ...existing,
        isHealthy: data.healthy,
        latencyMs: data.latency_ms,
        lastUpdate: new Date()
      })
    }

    lastUpdate.value = new Date()

    if (config.onHealthUpdate) {
      config.onHealthUpdate(data)
    }
  }

  // ============================================================================
  // SUBSCRIPTION MANAGEMENT
  // ============================================================================

  /**
   * Subscribe to all OpenVPN Overlay WebSocket events
   */
  const subscribe = () => {
    if (isSubscribed.value) return

    // Subscribe to each event type
    unsubscribers.push(on('ovpn_overlay_exit_status', handleExitStatus))
    unsubscribers.push(on('ovpn_overlay_full_sync', handleFullSync))
    unsubscribers.push(on('ovpn_overlay_activation_result', handleActivationResult))
    unsubscribers.push(on('ovpn_overlay_deactivation_result', handleDeactivationResult))
    unsubscribers.push(on('ovpn_overlay_health_check', handleHealthCheck))

    isSubscribed.value = true
  }

  /**
   * Unsubscribe from all OpenVPN Overlay WebSocket events
   */
  const unsubscribe = () => {
    for (const unsub of unsubscribers) {
      if (typeof unsub === 'function') {
        unsub()
      }
    }
    unsubscribers = []
    isSubscribed.value = false
  }

  // ============================================================================
  // COMPUTED PROPERTIES
  // ============================================================================

  /**
   * Get all exits as array
   */
  const exitList = computed(() => {
    return Array.from(exits.values())
  })

  /**
   * Get active exits only
   */
  const activeExits = computed(() => {
    return Array.from(exits.values()).filter(e => e.status === 'active')
  })

  /**
   * Get healthy exits only
   */
  const healthyExits = computed(() => {
    return Array.from(exits.values()).filter(e => e.isHealthy)
  })

  /**
   * Get unhealthy exits
   */
  const unhealthyExits = computed(() => {
    return Array.from(exits.values()).filter(e => !e.isHealthy && e.status !== 'inactive')
  })

  /**
   * Get total active exit count
   */
  const activeExitCount = computed(() => {
    return activeExits.value.length
  })

  /**
   * Get total healthy exit count
   */
  const healthyExitCount = computed(() => {
    return healthyExits.value.length
  })

  /**
   * Get exits by provider
   */
  const exitsByProvider = computed(() => {
    const byProvider = new Map()
    for (const exit of exits.values()) {
      const providerId = exit.providerId || 0
      if (!byProvider.has(providerId)) {
        byProvider.set(providerId, [])
      }
      byProvider.get(providerId).push(exit)
    }
    return byProvider
  })

  /**
   * Get all unified exits (WireGuard + OpenVPN) for cross-protocol routing
   */
  const allUnifiedExits = computed(() => {
    return Array.from(unifiedExits.values())
  })

  /**
   * Get exit by ID
   * @param {number|string} id - Exit ID
   * @returns {Object|undefined} Exit state
   */
  const getExit = (id) => {
    return exits.get(String(id))
  }

  /**
   * Get health status for an exit
   * @param {number|string} exitId - Exit ID
   * @returns {Object|undefined} Health status
   */
  const getHealthStatus = (exitId) => {
    return healthStatus.get(String(exitId))
  }

  /**
   * Get exits for a specific provider
   * @param {number} providerId - Provider ID
   * @returns {Array} Array of exits
   */
  const getExitsByProvider = (providerId) => {
    return Array.from(exits.values()).filter(e => e.providerId === providerId)
  }

  // ============================================================================
  // UTILITY METHODS
  // ============================================================================

  /**
   * Clear all cached state
   */
  const clearState = () => {
    exits.clear()
    providers.clear()
    healthStatus.clear()
    unifiedExits.clear()
    lastUpdate.value = null
  }

  /**
   * Update exit state manually (e.g., after API call)
   * @param {Object} exitData - Exit data from API
   */
  const updateExitState = (exitData) => {
    if (!exitData || !exitData.id) return

    const exitId = String(exitData.id)
    const existing = exits.get(exitId) || {}
    const isHealthy = exitData.is_active && exitData.health_status === 'healthy'

    exits.set(exitId, {
      ...existing,
      id: exitData.id,
      exitName: exitData.exit_name,
      providerId: exitData.provider_id,
      status: exitData.is_active ? 'active' : 'inactive',
      namespaceUp: exitData.namespace_name !== '',
      isHealthy,
      latencyMs: exitData.latency_ms,
      bytesReceived: exitData.bytes_received,
      bytesSent: exitData.bytes_sent,
      lastUpdate: new Date()
    })

    // Update unified exits
    unifiedExits.set(`ovpn-${exitId}`, {
      id: exitData.id,
      name: exitData.exit_name,
      protocol: 'openvpn',
      status: exitData.is_active ? 'active' : 'inactive',
      isHealthy,
      latencyMs: exitData.latency_ms,
      lastUpdate: new Date()
    })
  }

  /**
   * Add WireGuard exit to unified routing (called from WireGuard composable)
   * @param {Object} wgExit - WireGuard exit data
   */
  const addWireGuardExit = (wgExit) => {
    if (!wgExit || !wgExit.id) return

    unifiedExits.set(`wg-${wgExit.id}`, {
      id: wgExit.id,
      name: wgExit.peerName || wgExit.name,
      protocol: 'wireguard',
      status: wgExit.status,
      isHealthy: wgExit.status === 'active',
      latencyMs: wgExit.latencyMs,
      lastUpdate: new Date()
    })
  }

  /**
   * Get best exit for routing (lowest latency healthy exit)
   * @param {string} protocol - 'wireguard', 'openvpn', or 'any'
   * @returns {Object|null} Best exit or null
   */
  const getBestExit = (protocol = 'any') => {
    let candidates = Array.from(unifiedExits.values())
      .filter(e => e.isHealthy)

    if (protocol !== 'any') {
      candidates = candidates.filter(e => e.protocol === protocol)
    }

    if (candidates.length === 0) return null

    // Sort by latency (lowest first)
    candidates.sort((a, b) => (a.latencyMs || 999) - (b.latencyMs || 999))
    return candidates[0]
  }

  // ============================================================================
  // LIFECYCLE
  // ============================================================================

  onMounted(() => {
    subscribe()
  })

  onUnmounted(() => {
    unsubscribe()
  })

  // ============================================================================
  // PUBLIC API
  // ============================================================================

  return {
    // Connection state
    connected,
    isSubscribed,
    lastUpdate,

    // Reactive state
    exits,
    providers,
    healthStatus,
    unifiedExits,

    // Computed properties
    exitList,
    activeExits,
    healthyExits,
    unhealthyExits,
    activeExitCount,
    healthyExitCount,
    exitsByProvider,
    allUnifiedExits,

    // Methods
    getExit,
    getHealthStatus,
    getExitsByProvider,
    updateExitState,
    addWireGuardExit,
    getBestExit,
    clearState,
    subscribe,
    unsubscribe
  }
}

export default useOpenVPNOverlayWebSocket

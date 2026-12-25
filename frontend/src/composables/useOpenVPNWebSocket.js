/**
 * useOpenVPNWebSocket - Vue 3 Composable for OpenVPN Real-Time Updates
 *
 * Provides reactive state management for OpenVPN interfaces, clients, and metrics
 * using the singleton WebSocket connection from useWebSocket.
 *
 * ARCHITECTURE:
 * - Uses existing WebSocket singleton (no duplicate connections)
 * - Subscribes to OpenVPN-specific message types
 * - Provides reactive refs for interface/client state
 * - Auto-cleanup on component unmount
 *
 * SUPPORTED EVENTS (from Gateway):
 * - openvpn_interface_status: Interface state changes (starting, active, stopped, error)
 * - openvpn_client_connected: Client connection event
 * - openvpn_client_disconnected: Client disconnection event
 * - openvpn_client_stats: Traffic statistics update
 * - openvpn_status_sync: Periodic full status synchronization
 * - openvpn_metrics: Interface metrics (throughput, latency, etc.)
 *
 * CLAUDE.md COMPLIANCE:
 * - NO hardcoded values
 * - Proper error handling
 * - Vue 3 Composition API
 * - Memory leak prevention via cleanup
 */

import { tr } from '@/i18n'
import { ref, reactive, onMounted, onUnmounted, computed } from 'vue'
import { useWebSocket } from './useWebSocket'
import { useToast } from './useToast'

// Reactive state - shared across all components using this composable
const interfaces = reactive(new Map())      // interfaceId -> interface state
const clients = reactive(new Map())         // clientId -> client state
const interfaceMetrics = reactive(new Map()) // interfaceId -> metrics
const lastUpdate = ref(null)
const isSubscribed = ref(false)

// Event handlers storage for cleanup
let unsubscribers = []

/**
 * Main composable function
 * @param {Object} options - Configuration options
 * @param {boolean} options.showToasts - Show toast notifications for events (default: true)
 * @param {Function} options.onInterfaceStatusChange - Callback for interface status changes
 * @param {Function} options.onClientConnected - Callback for client connections
 * @param {Function} options.onClientDisconnected - Callback for client disconnections
 * @returns {Object} Reactive state and methods
 */
export function useOpenVPNWebSocket(options = {}) {
  const { connected, on } = useWebSocket()
  const toast = useToast()

  const config = {
    showToasts: options.showToasts !== false,
    onInterfaceStatusChange: options.onInterfaceStatusChange || null,
    onClientConnected: options.onClientConnected || null,
    onClientDisconnected: options.onClientDisconnected || null,
    onMetricsUpdate: options.onMetricsUpdate || null,
    ...options
  }

  // ============================================================================
  // EVENT HANDLERS
  // ============================================================================

  /**
   * Handle interface status update
   * Message format: { interface_id, interface_name, agent_id, status, process_id, connected_clients }
   */
  const handleInterfaceStatus = (data) => {
    if (!data || !data.interface_id) return

    const interfaceId = String(data.interface_id)
    const existing = interfaces.get(interfaceId) || {}

    interfaces.set(interfaceId, {
      ...existing,
      id: data.interface_id,
      interfaceName: data.interface_name,
      agentId: data.agent_id,
      status: data.status,
      processId: data.process_id,
      connectedClients: data.connected_client_count || 0,
      lastUpdate: new Date()
    })

    lastUpdate.value = new Date()

    // Show toast notification
    if (config.showToasts && data.status) {
      const statusMessages = {
        active: { type: 'success', msg: tr('OpenVPN {0} is now active', [data.interface_name]) },
        starting: { type: 'info', msg: tr('OpenVPN {0} is starting...', [data.interface_name]) },
        stopping: { type: 'info', msg: tr('OpenVPN {0} is stopping...', [data.interface_name]) },
        stopped: { type: 'warning', msg: tr('OpenVPN {0} has stopped', [data.interface_name]) },
        error: { type: 'error', msg: tr('OpenVPN {0} encountered an error', [data.interface_name]) }
      }

      const notification = statusMessages[data.status]
      if (notification) {
        toast[notification.type](notification.msg)
      }
    }

    // Call custom callback if provided
    if (config.onInterfaceStatusChange) {
      config.onInterfaceStatusChange(data)
    }
  }

  /**
   * Handle client connection event
   * Message format: { interface_id, interface_name, client_id, client_name, common_name, real_address, virtual_address }
   */
  const handleClientConnected = (data) => {
    if (!data) return

    const clientKey = data.client_id ? String(data.client_id) : `${data.interface_id}-${data.common_name || data.client_name}`

    clients.set(clientKey, {
      id: data.client_id,
      interfaceId: data.interface_id,
      interfaceName: data.interface_name,
      clientName: data.client_name || data.common_name,
      commonName: data.common_name,
      realAddress: data.real_address,
      virtualAddress: data.virtual_address,
      isConnected: true,
      connectedAt: new Date(),
      lastUpdate: new Date(),
      bytesReceived: 0,
      bytesSent: 0
    })

    // Update interface connected client count
    const interfaceId = String(data.interface_id)
    const iface = interfaces.get(interfaceId)
    if (iface) {
      iface.connectedClients = (iface.connectedClients || 0) + 1
      iface.lastUpdate = new Date()
    }

    lastUpdate.value = new Date()

    if (config.showToasts) {
      toast.success(tr('Client {0} connected to {1}', [data.client_name || data.common_name, data.interface_name]))
    }

    if (config.onClientConnected) {
      config.onClientConnected(data)
    }
  }

  /**
   * Handle client disconnection event
   * Message format: { interface_id, interface_name, client_name, bytes_received, bytes_sent, duration }
   */
  const handleClientDisconnected = (data) => {
    if (!data) return

    const clientKey = data.client_id ? String(data.client_id) : `${data.interface_id}-${data.client_name}`
    const existing = clients.get(clientKey)

    if (existing) {
      clients.set(clientKey, {
        ...existing,
        isConnected: false,
        disconnectedAt: new Date(),
        lastUpdate: new Date(),
        bytesReceived: data.bytes_received || existing.bytesReceived,
        bytesSent: data.bytes_sent || existing.bytesSent,
        duration: data.duration
      })
    }

    // Update interface connected client count
    const interfaceId = String(data.interface_id)
    const iface = interfaces.get(interfaceId)
    if (iface && iface.connectedClients > 0) {
      iface.connectedClients = iface.connectedClients - 1
      iface.lastUpdate = new Date()
    }

    lastUpdate.value = new Date()

    if (config.showToasts) {
      toast.info(tr('Client {0} disconnected from {1}', [data.client_name, data.interface_name]))
    }

    if (config.onClientDisconnected) {
      config.onClientDisconnected(data)
    }
  }

  /**
   * Handle client statistics update
   * Message format: { interface_id, interface_name, clients: [{ client_name, bytes_received, bytes_sent }] }
   */
  const handleClientStats = (data) => {
    if (!data || !data.clients) return

    const interfaceId = String(data.interface_id)

    for (const clientStat of data.clients) {
      const clientKey = `${interfaceId}-${clientStat.client_name}`
      const existing = clients.get(clientKey)

      if (existing) {
        clients.set(clientKey, {
          ...existing,
          bytesReceived: clientStat.bytes_received,
          bytesSent: clientStat.bytes_sent,
          lastUpdate: new Date()
        })
      }
    }

    lastUpdate.value = new Date()
  }

  /**
   * Handle full status sync
   * Message format: { agent_id, interfaces: [{ id, name, status, connected_clients: [...] }] }
   */
  const handleStatusSync = (data) => {
    if (!data) return

    // If we receive a list of connected clients, update all client states
    if (data.connected_clients && Array.isArray(data.connected_clients)) {
      const connectedSet = new Set(data.connected_clients)

      // Mark clients not in the set as disconnected
      for (const [key, client] of clients.entries()) {
        const clientName = client.clientName || client.commonName
        if (client.isConnected && !connectedSet.has(clientName)) {
          clients.set(key, {
            ...client,
            isConnected: false,
            disconnectedAt: new Date(),
            lastUpdate: new Date()
          })
        }
      }
    }

    // If we receive full interface data, update interfaces
    if (data.interfaces && Array.isArray(data.interfaces)) {
      for (const ifaceData of data.interfaces) {
        const interfaceId = String(ifaceData.id)
        const existing = interfaces.get(interfaceId) || {}

        interfaces.set(interfaceId, {
          ...existing,
          id: ifaceData.id,
          interfaceName: ifaceData.name,
          status: ifaceData.status,
          connectedClients: ifaceData.connected_clients?.length || 0,
          lastUpdate: new Date()
        })
      }
    }

    lastUpdate.value = new Date()
  }

  /**
   * Handle metrics update
   * Message format: { interface_id, throughput, latency_ms, packet_loss, bytes_in, bytes_out }
   */
  const handleMetrics = (data) => {
    if (!data || !data.interface_id) return

    const interfaceId = String(data.interface_id)

    interfaceMetrics.set(interfaceId, {
      interfaceId: data.interface_id,
      throughput: data.throughput,
      latencyMs: data.latency_ms,
      packetLoss: data.packet_loss,
      bytesIn: data.bytes_in,
      bytesOut: data.bytes_out,
      connectedClients: data.connected_clients,
      lastUpdate: new Date()
    })

    lastUpdate.value = new Date()

    if (config.onMetricsUpdate) {
      config.onMetricsUpdate(data)
    }
  }

  // ============================================================================
  // SUBSCRIPTION MANAGEMENT
  // ============================================================================

  /**
   * Subscribe to all OpenVPN WebSocket events
   */
  const subscribe = () => {
    if (isSubscribed.value) return

    // Subscribe to each event type
    unsubscribers.push(on('openvpn_interface_status', handleInterfaceStatus))
    unsubscribers.push(on('openvpn_client_connected', handleClientConnected))
    unsubscribers.push(on('openvpn_client_disconnected', handleClientDisconnected))
    unsubscribers.push(on('openvpn_client_stats', handleClientStats))
    unsubscribers.push(on('openvpn_status_sync', handleStatusSync))
    unsubscribers.push(on('openvpn_metrics', handleMetrics))

    isSubscribed.value = true
  }

  /**
   * Unsubscribe from all OpenVPN WebSocket events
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
   * Get all interfaces as array
   */
  const interfaceList = computed(() => {
    return Array.from(interfaces.values())
  })

  /**
   * Get all clients as array
   */
  const clientList = computed(() => {
    return Array.from(clients.values())
  })

  /**
   * Get connected clients only
   */
  const connectedClients = computed(() => {
    return Array.from(clients.values()).filter(c => c.isConnected)
  })

  /**
   * Get total connected client count
   */
  const totalConnectedClients = computed(() => {
    return connectedClients.value.length
  })

  /**
   * Get active interfaces count
   */
  const activeInterfacesCount = computed(() => {
    return Array.from(interfaces.values()).filter(i => i.status === 'active').length
  })

  /**
   * Get interface by ID
   * @param {number|string} id - Interface ID
   * @returns {Object|undefined} Interface state
   */
  const getInterface = (id) => {
    return interfaces.get(String(id))
  }

  /**
   * Get clients for a specific interface
   * @param {number|string} interfaceId - Interface ID
   * @returns {Array} Array of clients
   */
  const getInterfaceClients = (interfaceId) => {
    const id = String(interfaceId)
    return Array.from(clients.values()).filter(c => String(c.interfaceId) === id)
  }

  /**
   * Get metrics for a specific interface
   * @param {number|string} interfaceId - Interface ID
   * @returns {Object|undefined} Interface metrics
   */
  const getInterfaceMetrics = (interfaceId) => {
    return interfaceMetrics.get(String(interfaceId))
  }

  // ============================================================================
  // UTILITY METHODS
  // ============================================================================

  /**
   * Clear all cached state
   */
  const clearState = () => {
    interfaces.clear()
    clients.clear()
    interfaceMetrics.clear()
    lastUpdate.value = null
  }

  /**
   * Update interface state manually (e.g., after API call)
   * @param {Object} ifaceData - Interface data from API
   */
  const updateInterfaceState = (ifaceData) => {
    if (!ifaceData || !ifaceData.id) return

    const interfaceId = String(ifaceData.id)
    const existing = interfaces.get(interfaceId) || {}

    interfaces.set(interfaceId, {
      ...existing,
      id: ifaceData.id,
      interfaceName: ifaceData.interface_name,
      agentId: ifaceData.agent_id,
      status: ifaceData.status,
      connectedClients: ifaceData.connected_clients || 0,
      lastUpdate: new Date()
    })
  }

  /**
   * Update client state manually (e.g., after API call)
   * @param {Object} clientData - Client data from API
   */
  const updateClientState = (clientData) => {
    if (!clientData) return

    const clientKey = clientData.id ? String(clientData.id) : `${clientData.interface_id}-${clientData.client_name}`
    const existing = clients.get(clientKey) || {}

    clients.set(clientKey, {
      ...existing,
      id: clientData.id,
      interfaceId: clientData.interface_id,
      clientName: clientData.client_name,
      commonName: clientData.certificate_cn,
      isConnected: clientData.is_connected,
      realAddress: clientData.real_address,
      virtualAddress: clientData.virtual_address,
      bytesReceived: clientData.bytes_received || 0,
      bytesSent: clientData.bytes_sent || 0,
      lastUpdate: new Date()
    })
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
    interfaces,
    clients,
    interfaceMetrics,

    // Computed properties
    interfaceList,
    clientList,
    connectedClients,
    totalConnectedClients,
    activeInterfacesCount,

    // Methods
    getInterface,
    getInterfaceClients,
    getInterfaceMetrics,
    updateInterfaceState,
    updateClientState,
    clearState,
    subscribe,
    unsubscribe
  }
}

export default useOpenVPNWebSocket

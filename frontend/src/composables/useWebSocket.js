import { ref, onMounted, onUnmounted } from 'vue'
import { buildWSUrl } from '@/config/api.js'

// Singleton WebSocket instance - shared across all components
const ws = ref(null)
const connected = ref(false)
const messageHandlers = new Map()
let pingInterval = null
let reconnectTimeout = null
let isConnecting = false

// Connect function - only creates ONE connection
const connect = () => {
  // Prevent multiple simultaneous connection attempts
  if (ws.value || isConnecting) {
    return
  }

  isConnecting = true

  // Clear any existing reconnect timeout
  if (reconnectTimeout) {
    clearTimeout(reconnectTimeout)
    reconnectTimeout = null
  }

  // Use same nginx-compatible WebSocket URL building as dashboard
  // Use /ws/metrics endpoint (same as dashboard) for browser WebSocket connections
  const wsUrl = buildWSUrl('/ws/metrics')

  ws.value = new WebSocket(wsUrl)

  ws.value.onopen = () => {
    connected.value = true
    isConnecting = false

    // Authentication is handled by the httpOnly auth-token cookie, which the
    // browser attaches automatically on the same-origin WebSocket handshake.
    // No token is read from JS storage, so the JWT is never exposed to XSS.

    // Start heartbeat ping every 30 seconds
    if (pingInterval) {
      clearInterval(pingInterval)
    }
    pingInterval = setInterval(() => {
      if (ws.value && connected.value) {
        try {
          ws.value.send(JSON.stringify({ type: 'ping', timestamp: Date.now() }))
        } catch (error) {
          console.error('[WebSocket] Failed to send ping:', error)
        }
      }
    }, 30000) // 30 seconds
  }

    ws.value.onmessage = (event) => {
      try {
        const message = JSON.parse(event.data)

        // Handle pong response silently
        if (message.type === 'pong') {
          return
        }

        // Debug: Log OpenVPN events
        if (message.type && message.type.startsWith('openvpn_')) {
        }

        // Call all registered handlers for this message type
        const handlers = messageHandlers.get(message.type)
        if (handlers) {
          handlers.forEach(handler => handler(message.data))
        } else if (message.type && message.type.startsWith('openvpn_')) {
          console.warn('[WebSocket] No handlers registered for:', message.type)
        }
      } catch (error) {
        console.error('[WebSocket] Failed to parse message:', error)
      }
    }

  ws.value.onerror = (error) => {
    console.error('[WebSocket] Error:', error)
    isConnecting = false
  }

  ws.value.onclose = (event) => {
    connected.value = false
    isConnecting = false
    ws.value = null

    // Clear ping interval
    if (pingInterval) {
      clearInterval(pingInterval)
      pingInterval = null
    }

    // Attempt reconnect after 5 seconds
    reconnectTimeout = setTimeout(() => {
      connect()
    }, 5000)
  }
}

const disconnect = () => {
  // Clear timers
  if (pingInterval) {
    clearInterval(pingInterval)
    pingInterval = null
  }
  if (reconnectTimeout) {
    clearTimeout(reconnectTimeout)
    reconnectTimeout = null
  }

  if (ws.value) {
    const sock = ws.value
    ws.value = null
    // Closing a socket that is still CONNECTING logs "WebSocket is closed
    // before the connection is established". Defer the close until it opens.
    if (sock.readyState === WebSocket.CONNECTING) {
      sock.onopen = () => {
        try { sock.close() } catch (e) { /* already gone */ }
      }
    } else {
      sock.close()
    }
  }

  connected.value = false
  isConnecting = false
}

const on = (messageType, handler) => {
  if (!messageHandlers.has(messageType)) {
    messageHandlers.set(messageType, new Set())
  }
  messageHandlers.get(messageType).add(handler)

  // Return unsubscribe function
  return () => {
    const handlers = messageHandlers.get(messageType)
    if (handlers) {
      handlers.delete(handler)
    }
  }
}

const send = (message) => {
  if (ws.value && connected.value) {
    ws.value.send(JSON.stringify(message))
  } else {
    console.warn('[WebSocket] Cannot send message - not connected')
  }
}

// Export singleton instance
export function useWebSocket() {
  return {
    connected,
    connect,
    disconnect,
    on,
    send
  }
}

import { ref, onMounted, onUnmounted } from 'vue'
import { buildWSUrl } from '@/config/api.js'

const ws = ref(null)
const connected = ref(false)
const messageHandlers = new Map()

export function useWebSocket() {
  const connect = () => {
    // Use same nginx-compatible WebSocket URL building as dashboard
    // Use /ws/metrics endpoint (same as dashboard) for browser WebSocket connections
    const wsUrl = buildWSUrl('/ws/metrics')

    ws.value = new WebSocket(wsUrl)

    ws.value.onopen = () => {
      console.log('[WebSocket] Connected to gateway')
      connected.value = true
    }

    ws.value.onmessage = (event) => {
      try {
        const message = JSON.parse(event.data)

        // Call all registered handlers for this message type
        const handlers = messageHandlers.get(message.type)
        if (handlers) {
          handlers.forEach(handler => handler(message.data))
        }
      } catch (error) {
        console.error('[WebSocket] Failed to parse message:', error)
      }
    }

    ws.value.onerror = (error) => {
      console.error('[WebSocket] Error:', error)
    }

    ws.value.onclose = () => {
      console.log('[WebSocket] Disconnected from gateway')
      connected.value = false

      // Attempt reconnect after 5 seconds
      setTimeout(() => {
        console.log('[WebSocket] Attempting reconnect...')
        connect()
      }, 5000)
    }
  }

  const disconnect = () => {
    if (ws.value) {
      ws.value.close()
      ws.value = null
    }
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

  return {
    connected,
    connect,
    disconnect,
    on,
    send
  }
}

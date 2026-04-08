import { defineStore } from 'pinia'
import { ref, onMounted, onUnmounted } from 'vue'
import { Status, Connect, Disconnect, SetProtocol, GetAvailableProtocols, GetVersion } from '../../wailsjs/go/main/App'
import { EventsOn } from '../../wailsjs/runtime/runtime'

export const useVpnStore = defineStore('vpn', () => {
  const status = ref<any>(null)
  const protocols = ref<any[]>([])
  const version = ref('')
  const loading = ref(false)
  const error = ref('')

  async function fetchStatus() {
    try {
      status.value = await Status()
      error.value = ''
    } catch (e: any) {
      error.value = e?.toString() || 'Failed to get status'
    }
  }

  async function fetchProtocols() {
    try {
      protocols.value = await GetAvailableProtocols()
    } catch (e: any) {
      console.error('Failed to get protocols:', e)
    }
  }

  async function connect(protocol?: string) {
    loading.value = true
    error.value = ''
    try {
      const result = await Connect(protocol || '')
      status.value = result
    } catch (e: any) {
      error.value = e?.toString() || 'Connection failed'
    } finally {
      loading.value = false
    }
  }

  async function disconnect() {
    loading.value = true
    error.value = ''
    try {
      await Disconnect()
      await fetchStatus()
    } catch (e: any) {
      error.value = e?.toString() || 'Disconnect failed'
    } finally {
      loading.value = false
    }
  }

  async function switchProtocol(protocol: string) {
    loading.value = true
    error.value = ''
    try {
      await SetProtocol(protocol)
      await fetchStatus()
    } catch (e: any) {
      error.value = e?.toString() || 'Protocol switch failed'
    } finally {
      loading.value = false
    }
  }

  // Listen for real-time status updates from Go backend
  let unsubscribe: (() => void) | null = null

  function startListening() {
    unsubscribe = EventsOn('vpn:status', (data: any) => {
      status.value = data
    })
  }

  function stopListening() {
    if (unsubscribe) {
      unsubscribe()
      unsubscribe = null
    }
  }

  // Initialize
  async function init() {
    await fetchStatus()
    await fetchProtocols()
    version.value = await GetVersion()
    startListening()
  }

  return {
    status,
    protocols,
    version,
    loading,
    error,
    fetchStatus,
    fetchProtocols,
    connect,
    disconnect,
    switchProtocol,
    init,
    startListening,
    stopListening,
  }
})

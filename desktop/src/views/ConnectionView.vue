<template>
  <div class="p-6 flex flex-col items-center">
    <!-- Connection Status Circle -->
    <div class="mt-4 mb-6 relative">
      <div class="w-44 h-44 rounded-full flex items-center justify-center"
        :class="isConnected ? 'bg-primary-500/5' : (hasConfig ? 'bg-gray-800/50' : 'bg-gray-800/30')">
        <div v-if="isConnected" class="absolute inset-0 rounded-full border-2 border-primary-500/30 pulse-ring"></div>
        <button @click="toggleConnection" :disabled="connecting"
          class="w-36 h-36 rounded-full flex flex-col items-center justify-center transition-all duration-300 focus:outline-none"
          :class="isConnected
            ? 'bg-gradient-to-br from-primary-500 to-primary-600 shadow-lg shadow-primary-500/25 hover:shadow-primary-500/40'
            : 'bg-gray-800 border-2 border-gray-600 hover:border-gray-500'">
          <svg v-if="connecting" class="w-10 h-10 text-white animate-spin" fill="none" viewBox="0 0 24 24">
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"></path>
          </svg>
          <img v-else src="@/assets/logo.png" alt="Privycs"
            class="w-14 h-14 rounded-xl"
            :class="isConnected ? 'opacity-100' : 'opacity-50 grayscale'" />
          <span class="text-xs font-semibold mt-2" :class="isConnected ? 'text-white/90' : 'text-gray-400'">
            {{ connecting ? 'Connecting...' : (isConnected ? 'Connected' : 'Connect') }}
          </span>
        </button>
      </div>
    </div>

    <!-- Protocol Badge + Server -->
    <div class="flex items-center gap-2 mb-4">
      <span class="px-3 py-1 rounded-full text-xs font-medium" :class="protocolColor">
        {{ activeProtocol?.toUpperCase() || 'WIREGUARD' }}
      </span>
      <span v-if="serverAddress" class="text-xs text-gray-500 truncate max-w-[200px]">{{ serverAddress }}</span>
    </div>

    <!-- Transfer Stats (show when connected OR when we have config loaded) -->
    <div v-if="isConnected" class="w-full max-w-sm grid grid-cols-2 gap-3 mb-4">
      <div class="bg-gray-800/50 rounded-xl p-3 text-center">
        <div class="flex items-center justify-center gap-1 mb-1">
          <svg class="w-3.5 h-3.5 text-green-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 14l-7 7m0 0l-7-7m7 7V3" />
          </svg>
          <span class="text-xs text-gray-500">Download</span>
        </div>
        <span class="text-lg font-semibold text-white">{{ formatBytes(bytesRx) }}</span>
      </div>
      <div class="bg-gray-800/50 rounded-xl p-3 text-center">
        <div class="flex items-center justify-center gap-1 mb-1">
          <svg class="w-3.5 h-3.5 text-blue-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 10l7-7m0 0l7 7m-7-7v18" />
          </svg>
          <span class="text-xs text-gray-500">Upload</span>
        </div>
        <span class="text-lg font-semibold text-white">{{ formatBytes(bytesTx) }}</span>
      </div>
    </div>

    <!-- Connection Details (always show if we have config data) -->
    <div class="w-full max-w-sm space-y-2">
      <div v-if="localAddress" class="flex justify-between items-center py-2 px-3 bg-gray-800/30 rounded-lg">
        <span class="text-xs text-gray-500">VPN IP</span>
        <span class="text-xs text-gray-300 font-mono">{{ localAddress }}</span>
      </div>
      <div v-if="serverAddress" class="flex justify-between items-center py-2 px-3 bg-gray-800/30 rounded-lg">
        <span class="text-xs text-gray-500">Endpoint</span>
        <span class="text-xs text-gray-300 font-mono truncate max-w-[200px]">{{ serverAddress }}</span>
      </div>
      <div v-if="dnsServers" class="flex justify-between items-center py-2 px-3 bg-gray-800/30 rounded-lg">
        <span class="text-xs text-gray-500">DNS</span>
        <span class="text-xs text-gray-300 font-mono truncate max-w-[200px]">{{ dnsServers }}</span>
      </div>
      <div v-if="allowedIPs" class="flex justify-between items-center py-2 px-3 bg-gray-800/30 rounded-lg">
        <span class="text-xs text-gray-500">Routing</span>
        <span class="text-xs text-gray-300 font-mono truncate max-w-[200px]">{{ allowedIPs === '0.0.0.0/0, ::/0' || allowedIPs === '0.0.0.0/0' ? 'Full tunnel' : 'Split tunnel' }}</span>
      </div>
      <div v-if="connectedAt" class="flex justify-between items-center py-2 px-3 bg-gray-800/30 rounded-lg">
        <span class="text-xs text-gray-500">Connected</span>
        <span class="text-xs text-gray-300">{{ connectedDuration }}</span>
      </div>
      <div v-if="lastHandshake" class="flex justify-between items-center py-2 px-3 bg-gray-800/30 rounded-lg">
        <span class="text-xs text-gray-500">Last Handshake</span>
        <span class="text-xs text-gray-300">{{ lastHandshake }}</span>
      </div>
      <div v-if="configFilename" class="flex justify-between items-center py-2 px-3 bg-gray-800/30 rounded-lg">
        <span class="text-xs text-gray-500">Config</span>
        <span class="text-xs text-gray-300 truncate max-w-[200px]">{{ configFilename }}</span>
      </div>
    </div>

    <!-- Daemon Status Notice -->
    <div v-if="!daemonOnline && hasConfig" class="w-full max-w-sm mt-4 p-3 bg-yellow-500/10 border border-yellow-500/20 rounded-lg">
      <p class="text-xs text-yellow-400 text-center">VPN daemon not running. Start as administrator to connect.</p>
    </div>

    <!-- Error -->
    <p v-if="error" class="mt-3 text-xs text-red-400 text-center max-w-sm">{{ error }}</p>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { daemon, type DaemonStatus } from '@/services/daemon'

const props = defineProps<{ status: DaemonStatus | null }>()
const emit = defineEmits(['refresh'])

const connecting = ref(false)
const error = ref('')
const localConfig = ref<any>(null)

onMounted(() => {
  try {
    const saved = localStorage.getItem('privycs_vpn_config')
    if (saved) localConfig.value = JSON.parse(saved)
  } catch {}
  // Don't restore localConnected from localStorage — only trust daemon status
  // or a successful connect() call in this session
})

const daemonOnline = computed(() => !!props.status)
const hasConfig = computed(() => !!localConfig.value?.content)
const localConnected = ref(false)
const isConnected = computed(() => props.status?.connection?.connected ?? localConnected.value)
const activeProtocol = computed(() => props.status?.active_protocol || localConfig.value?.protocol || 'wireguard')

function parseConfigField(field: string): string {
  if (!localConfig.value?.content) return ''
  const re = new RegExp(field + '\\s*=\\s*(.+)', 'i')
  const match = localConfig.value.content.match(re)
  return match ? match[1].trim() : ''
}

const serverAddress = computed(() => props.status?.connection?.server_address || parseConfigField('Endpoint'))
const localAddress = computed(() => props.status?.connection?.local_address || parseConfigField('Address'))
const dnsServers = computed(() => parseConfigField('DNS'))
const allowedIPs = computed(() => parseConfigField('AllowedIPs'))
const configFilename = computed(() => localConfig.value?.filename || '')
const bytesRx = computed(() => props.status?.connection?.bytes_rx || 0)
const bytesTx = computed(() => props.status?.connection?.bytes_tx || 0)
const connectedAt = computed(() => props.status?.connection?.connected_at || '')
const lastHandshake = computed(() => props.status?.connection?.last_handshake || '')

const protocolColor = computed(() => {
  switch (activeProtocol.value) {
    case 'wireguard': return 'bg-purple-500/20 text-purple-300'
    case 'openvpn': return 'bg-orange-500/20 text-orange-300'
    case 'ipsec': return 'bg-blue-500/20 text-blue-300'
    default: return 'bg-gray-700 text-gray-300'
  }
})

const connectedDuration = computed(() => {
  if (!connectedAt.value) return ''
  const start = new Date(connectedAt.value)
  const now = new Date()
  const diff = Math.floor((now.getTime() - start.getTime()) / 1000)
  const h = Math.floor(diff / 3600)
  const m = Math.floor((diff % 3600) / 60)
  const s = diff % 60
  if (h > 0) return `${h}h ${m}m`
  if (m > 0) return `${m}m ${s}s`
  return `${s}s`
})

async function toggleConnection() {
  connecting.value = true
  error.value = ''

  try {
    if (isConnected.value) {
      await daemon.disconnect()
      localConnected.value = false
      localStorage.setItem('privycs_vpn_connected', 'false')
    } else {
      if (localConfig.value?.content) {
        try {
          await daemon.importConfig(
            localConfig.value.protocol || 'wireguard',
            localConfig.value.content,
            localConfig.value.filename || 'imported.conf'
          )
        } catch {}
      }
      await daemon.connect()
      localConnected.value = true
      localStorage.setItem('privycs_vpn_connected', 'true')
    }
    emit('refresh')
  } catch (e: any) {
    const msg = e?.message || e?.toString() || ''
    if (msg.includes('daemon') || msg.includes('Failed to connect')) {
      error.value = 'VPN daemon is not running. Start as administrator first.'
    } else {
      error.value = msg || 'Connection failed'
    }
  } finally {
    connecting.value = false
  }
}

function formatBytes(bytes: number): string {
  if (bytes === 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(1024))
  return (bytes / Math.pow(1024, i)).toFixed(1) + ' ' + units[i]
}
</script>

<template>
  <div class="p-5 flex flex-col items-center min-h-[calc(100vh-7rem)]">
    <!-- No WireGuard installed -->
    <div v-if="status && !status.wireguard_installed" class="w-full max-w-sm mt-8 text-center">
      <img src="@/assets/logo.png" alt="Privycs" class="w-16 h-16 mx-auto mb-4 rounded-2xl opacity-50" />
      <h2 class="text-lg font-bold text-white mb-2">WireGuard Required</h2>
      <p class="text-sm text-gray-400 mb-4">Install WireGuard for Windows to use Privycs VPN.</p>
      <a href="https://www.wireguard.com/install/" target="_blank"
        class="inline-block px-6 py-2.5 bg-primary-500 hover:bg-primary-600 text-white font-medium rounded-lg text-sm transition-colors">
        Download WireGuard
      </a>
    </div>

    <!-- No config loaded — show import -->
    <div v-else-if="status && !status.config_loaded" class="w-full max-w-sm mt-6">
      <div class="text-center mb-6">
        <img src="@/assets/logo.png" alt="Privycs" class="w-20 h-20 mx-auto mb-4 rounded-2xl" />
        <h1 class="text-xl font-bold text-white">Privycs VPN</h1>
        <p class="text-sm text-gray-400 mt-1">Import your VPN configuration to get started</p>
      </div>

      <!-- Hidden file input -->
      <input ref="fileInput" type="file" class="hidden" accept=".conf" @change="handleFileSelect" />

      <div class="border-2 border-dashed border-gray-600 rounded-xl p-8 text-center cursor-pointer hover:border-primary-500/50 hover:bg-primary-500/5 transition-all"
        @click="($refs.fileInput as HTMLInputElement)?.click()">
        <svg class="w-10 h-10 mx-auto text-gray-500 mb-3" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
          <path stroke-linecap="round" stroke-linejoin="round" d="M7 16a4 4 0 01-.88-7.903A5 5 0 1115.9 6L16 6a5 5 0 011 9.9M15 13l-3-3m0 0l-3 3m3-3v12" />
        </svg>
        <p class="text-sm text-gray-300 font-medium">Click to select .conf file</p>
        <p class="text-xs text-gray-500 mt-1">WireGuard configuration</p>
      </div>

      <p v-if="error" class="mt-3 text-xs text-red-400 text-center">{{ error }}</p>
    </div>

    <!-- Config loaded — show connection UI -->
    <template v-else-if="status">
      <!-- Connect Button -->
      <div class="mt-4 mb-5 relative">
        <div class="w-40 h-40 rounded-full flex items-center justify-center"
          :class="status.connected ? 'bg-primary-500/5' : 'bg-gray-800/50'">
          <div v-if="status.connected" class="absolute inset-0 rounded-full border-2 border-primary-500/30 pulse-ring"></div>
          <button @click="toggleConnection" :disabled="busy"
            class="w-32 h-32 rounded-full flex flex-col items-center justify-center transition-all duration-300 focus:outline-none"
            :class="status.connected
              ? 'bg-gradient-to-br from-primary-500 to-primary-600 shadow-lg shadow-primary-500/25 hover:shadow-primary-500/40'
              : 'bg-gray-800 border-2 border-gray-600 hover:border-gray-500'">
            <svg v-if="busy" class="w-8 h-8 text-white animate-spin" fill="none" viewBox="0 0 24 24">
              <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
              <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"></path>
            </svg>
            <img v-else src="@/assets/logo.png" alt="Privycs"
              class="w-12 h-12 rounded-xl transition-all"
              :class="status.connected ? 'opacity-100' : 'opacity-40 grayscale'" />
            <span class="text-[11px] font-semibold mt-1.5" :class="status.connected ? 'text-white/90' : 'text-gray-400'">
              {{ busy ? (status.connected ? 'Disconnecting...' : 'Connecting...') : (status.connected ? 'Connected' : 'Connect') }}
            </span>
          </button>
        </div>
      </div>

      <!-- Protocol + Server -->
      <div class="flex items-center gap-2 mb-4">
        <span class="px-2.5 py-0.5 rounded-full text-[11px] font-medium bg-purple-500/20 text-purple-300">WIREGUARD</span>
        <span v-if="status.endpoint" class="text-xs text-gray-500 truncate max-w-[180px]">{{ status.endpoint }}</span>
      </div>

      <!-- Transfer Stats -->
      <div v-if="status.connected" class="w-full max-w-sm grid grid-cols-2 gap-3 mb-4">
        <div class="bg-gray-800/50 rounded-xl p-3 text-center">
          <div class="flex items-center justify-center gap-1 mb-1">
            <svg class="w-3 h-3 text-green-400" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2.5">
              <path stroke-linecap="round" stroke-linejoin="round" d="M19 14l-7 7m0 0l-7-7m7 7V3" />
            </svg>
            <span class="text-[10px] text-gray-500">Download</span>
          </div>
          <span class="text-base font-semibold text-white">{{ status.transfer_rx || '0 B' }}</span>
        </div>
        <div class="bg-gray-800/50 rounded-xl p-3 text-center">
          <div class="flex items-center justify-center gap-1 mb-1">
            <svg class="w-3 h-3 text-blue-400" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2.5">
              <path stroke-linecap="round" stroke-linejoin="round" d="M5 10l7-7m0 0l7 7m-7-7v18" />
            </svg>
            <span class="text-[10px] text-gray-500">Upload</span>
          </div>
          <span class="text-base font-semibold text-white">{{ status.transfer_tx || '0 B' }}</span>
        </div>
      </div>

      <!-- Connection Details -->
      <div class="w-full max-w-sm space-y-1.5">
        <div v-if="status.address" class="flex justify-between items-center py-1.5 px-3 bg-gray-800/30 rounded-lg">
          <span class="text-[11px] text-gray-500">VPN IP</span>
          <span class="text-[11px] text-gray-300 font-mono">{{ status.address }}</span>
        </div>
        <div v-if="status.endpoint" class="flex justify-between items-center py-1.5 px-3 bg-gray-800/30 rounded-lg">
          <span class="text-[11px] text-gray-500">Endpoint</span>
          <span class="text-[11px] text-gray-300 font-mono truncate max-w-[180px]">{{ status.endpoint }}</span>
        </div>
        <div v-if="status.dns" class="flex justify-between items-center py-1.5 px-3 bg-gray-800/30 rounded-lg">
          <span class="text-[11px] text-gray-500">DNS</span>
          <span class="text-[11px] text-gray-300 font-mono truncate max-w-[180px]">{{ status.dns }}</span>
        </div>
        <div v-if="status.allowed_ips" class="flex justify-between items-center py-1.5 px-3 bg-gray-800/30 rounded-lg">
          <span class="text-[11px] text-gray-500">Routing</span>
          <span class="text-[11px] text-gray-300">{{ status.allowed_ips.includes('0.0.0.0/0') ? 'Full tunnel' : 'Split tunnel' }}</span>
        </div>
        <div v-if="status.last_handshake" class="flex justify-between items-center py-1.5 px-3 bg-gray-800/30 rounded-lg">
          <span class="text-[11px] text-gray-500">Handshake</span>
          <span class="text-[11px] text-gray-300">{{ status.last_handshake }}</span>
        </div>
        <div v-if="status.config_filename" class="flex justify-between items-center py-1.5 px-3 bg-gray-800/30 rounded-lg">
          <span class="text-[11px] text-gray-500">Config</span>
          <span class="text-[11px] text-gray-300 truncate max-w-[180px]">{{ status.config_filename }}</span>
        </div>
      </div>

      <!-- Error -->
      <p v-if="error" class="mt-3 text-xs text-red-400 text-center max-w-sm">{{ error }}</p>
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { vpn, type VpnStatus } from '@/services/daemon'

const props = defineProps<{ status: VpnStatus | null }>()
const emit = defineEmits(['refresh'])
const fileInput = ref<HTMLInputElement | null>(null)
const busy = ref(false)
const error = ref('')

async function toggleConnection() {
  if (!props.status) return
  busy.value = true
  error.value = ''

  try {
    if (props.status.connected) {
      await vpn.disconnect()
    } else {
      await vpn.connect()
    }
    emit('refresh')
  } catch (e: any) {
    error.value = e?.toString() || 'Failed'
  } finally {
    busy.value = false
    // Refresh status after a short delay
    setTimeout(() => emit('refresh'), 500)
  }
}

function handleFileSelect(e: Event) {
  const input = e.target as HTMLInputElement
  if (!input.files?.length) return
  const file = input.files[0]

  if (!file.name.toLowerCase().endsWith('.conf')) {
    error.value = 'Only .conf files supported'
    return
  }

  const reader = new FileReader()
  reader.onload = async () => {
    try {
      await vpn.importConfig(reader.result as string, file.name)
      emit('refresh')
    } catch (e: any) {
      error.value = e?.toString() || 'Import failed'
    }
  }
  reader.readAsText(file)
}
</script>

<template>
  <div class="p-4">
    <h2 class="text-sm font-semibold text-gray-300 mb-4">Select Server</h2>

    <!-- Search -->
    <div class="relative mb-4">
      <input v-model="search" type="text" placeholder="Search servers..."
        class="w-full pl-9 pr-3 py-2 bg-gray-800 border border-gray-700 rounded-lg text-sm text-white placeholder-gray-500 focus:outline-none focus:border-primary-500" />
      <svg class="w-4 h-4 text-gray-500 absolute left-3 top-2.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
      </svg>
    </div>

    <!-- Server List -->
    <div class="space-y-2">
      <div v-if="loading" class="text-center py-8">
        <svg class="w-6 h-6 mx-auto text-gray-500 animate-spin" fill="none" viewBox="0 0 24 24">
          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"></path>
        </svg>
      </div>

      <div v-else-if="filteredServers.length === 0" class="text-center py-8 text-sm text-gray-500">
        No servers available
      </div>

      <button v-for="server in filteredServers" :key="server.agent_id"
        @click="selectServer(server)"
        class="w-full flex items-center gap-3 p-3 bg-gray-800/50 hover:bg-gray-800 rounded-xl border transition-colors"
        :class="selectedServer?.agent_id === server.agent_id ? 'border-primary-500/50' : 'border-transparent'">
        <!-- Country flag placeholder -->
        <div class="w-8 h-8 rounded-lg bg-gray-700 flex items-center justify-center text-xs font-bold"
          :class="server.is_connected ? 'text-green-400' : 'text-gray-500'">
          {{ server.country_code || '??' }}
        </div>
        <div class="flex-1 text-left">
          <div class="text-sm font-medium text-white">{{ server.name }}</div>
          <div class="text-xs text-gray-500">{{ server.fqdn || server.ipv4 }}</div>
        </div>
        <div class="flex items-center gap-2">
          <!-- Protocol badges -->
          <span v-for="proto in server.protocols" :key="proto"
            class="px-1.5 py-0.5 rounded text-[9px] font-medium uppercase"
            :class="protocolBadge(proto)">
            {{ proto.slice(0, 2) }}
          </span>
          <!-- Latency -->
          <span v-if="server.latency_ms" class="text-xs text-gray-400">{{ Math.round(server.latency_ms) }}ms</span>
          <!-- Status -->
          <span class="w-2 h-2 rounded-full" :class="server.is_connected ? 'bg-green-400' : 'bg-gray-600'"></span>
        </div>
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { daemon, type GatewayInfo } from '@/services/daemon'

const search = ref('')
const loading = ref(true)
const servers = ref<GatewayInfo[]>([])
const selectedServer = ref<GatewayInfo | null>(null)

const filteredServers = computed(() => {
  if (!search.value) return servers.value
  const q = search.value.toLowerCase()
  return servers.value.filter(s =>
    s.name.toLowerCase().includes(q) ||
    s.fqdn?.toLowerCase().includes(q) ||
    s.country_code?.toLowerCase().includes(q)
  )
})

function protocolBadge(proto: string) {
  switch (proto) {
    case 'wireguard': return 'bg-purple-500/20 text-purple-300'
    case 'openvpn': return 'bg-orange-500/20 text-orange-300'
    case 'ipsec': return 'bg-blue-500/20 text-blue-300'
    default: return 'bg-gray-700 text-gray-400'
  }
}

function selectServer(server: GatewayInfo) {
  selectedServer.value = server
}

onMounted(async () => {
  try {
    servers.value = await daemon.getGateways()
  } catch {
    // Daemon not running or no gateways
  } finally {
    loading.value = false
  }
})
</script>

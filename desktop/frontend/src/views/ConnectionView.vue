<template>
  <div class="p-5 flex flex-col items-center min-h-[calc(100vh-7rem)]">
    <!-- No connections yet -->
    <div v-if="showWelcome" class="w-full max-w-sm mt-8 text-center">
      <div class="w-20 h-20 mx-auto mb-4 rounded-2xl bg-primary-600/20 flex items-center justify-center">
        <ShieldCheckIcon class="w-10 h-10 text-primary-400" />
      </div>
      <h2 class="text-lg font-bold text-white mb-2">Welcome to Privycs VPN</h2>
      <p class="text-sm text-gray-400 mb-6">Import a VPN config to get started</p>
      <router-link to="/add" class="btn-primary px-6 py-2.5 rounded-md text-sm">
        Add Connection
      </router-link>
    </div>

    <!-- Connection UI -->
    <template v-else>
      <!-- Connect Button -->
      <div class="mt-4 mb-5 relative">
        <div class="w-40 h-40 rounded-full flex items-center justify-center"
          :class="isConnected ? 'bg-primary-500/5' : 'bg-gray-800/50'">
          <div v-if="isConnected" class="absolute inset-0 rounded-full border-2 border-primary-500/30 pulse-ring"></div>
          <button @click="toggleConnection" :disabled="vpn.loading"
            class="w-32 h-32 rounded-full flex flex-col items-center justify-center transition-all duration-300 focus:outline-none"
            :class="isConnected
              ? 'bg-gradient-to-br from-primary-500 to-primary-600 shadow-lg shadow-primary-500/25 hover:shadow-primary-500/40'
              : 'bg-gray-800 border-2 border-gray-600 hover:border-gray-500'">
            <ArrowPathIcon v-if="vpn.loading" class="w-8 h-8 text-white animate-spin" />
            <ShieldCheckIcon v-else class="w-12 h-12 transition-all"
              :class="isConnected ? 'text-white' : 'text-gray-500'" />
            <span class="text-[11px] font-semibold mt-1.5" :class="isConnected ? 'text-white/90' : 'text-gray-400'">
              {{ connectionLabel }}
            </span>
          </button>
        </div>
      </div>

      <!-- Uptime -->
      <div v-if="isConnected && vpn.status?.uptime" class="mb-3">
        <span class="text-lg font-mono text-white">{{ vpn.status.uptime }}</span>
      </div>

      <!-- Connection Name -->
      <div v-if="vpn.status?.connection_name" class="mb-2">
        <span class="text-sm font-medium text-gray-300">{{ vpn.status.connection_name }}</span>
      </div>

      <!-- Protocol Switcher with proper protocol icons and colors -->
      <div class="flex items-center gap-1.5 mb-4">
        <button
          v-for="proto in connectionProtocols"
          :key="proto"
          @click="switchProtocol(proto)"
          :disabled="vpn.loading"
          class="flex items-center gap-1 px-2.5 py-1 rounded-full text-[11px] font-medium transition-all"
          :class="vpn.status?.active_protocol === proto
            ? protocolBadgeActive(proto)
            : 'bg-gray-700/50 text-gray-500 hover:text-gray-300'"
        >
          <component :is="protocolIcon(proto)" class="w-3 h-3" />
          {{ protocolLabel(proto) }}
        </button>
        <router-link
          :to="{ path: '/add', query: { connectionId: vpn.status?.connection_id } }"
          class="px-2 py-1 rounded-full text-[11px] text-gray-600 hover:text-gray-400 bg-gray-800/30 hover:bg-gray-700/50 transition-all"
          title="Add another protocol config"
        >
          +
        </router-link>
      </div>

      <!-- Server Address -->
      <div v-if="vpn.status?.server_address" class="mb-4">
        <span class="text-xs text-gray-500 truncate max-w-[250px] block text-center">
          {{ vpn.status.server_address }}
        </span>
      </div>

      <!-- Transfer Stats -->
      <div v-if="isConnected" class="w-full max-w-sm grid grid-cols-2 gap-3 mb-4">
        <div class="card p-3 text-center">
          <div class="flex items-center justify-center gap-1 mb-1">
            <ArrowDownTrayIcon class="w-3 h-3 text-green-400" />
            <span class="text-[10px] text-gray-500">Download</span>
          </div>
          <span class="text-base font-semibold text-white">{{ formatBytes(vpn.status?.bytes_rx) }}</span>
        </div>
        <div class="card p-3 text-center">
          <div class="flex items-center justify-center gap-1 mb-1">
            <ArrowUpTrayIcon class="w-3 h-3 text-blue-400" />
            <span class="text-[10px] text-gray-500">Upload</span>
          </div>
          <span class="text-base font-semibold text-white">{{ formatBytes(vpn.status?.bytes_tx) }}</span>
        </div>
      </div>

      <!-- Connection Details -->
      <div class="w-full max-w-sm space-y-1.5">
        <div v-if="vpn.status?.local_address" class="flex justify-between items-center py-1.5 px-3 bg-gray-800 rounded-lg">
          <span class="text-[11px] text-gray-500">VPN IP</span>
          <span class="text-[11px] text-gray-300 font-mono">{{ vpn.status.local_address }}</span>
        </div>
        <div v-if="vpn.status?.server_address" class="flex justify-between items-center py-1.5 px-3 bg-gray-800 rounded-lg">
          <span class="text-[11px] text-gray-500">Endpoint</span>
          <span class="text-[11px] text-gray-300 font-mono truncate max-w-[180px]">{{ vpn.status.server_address }}</span>
        </div>
        <div v-if="vpn.status?.last_handshake" class="flex justify-between items-center py-1.5 px-3 bg-gray-800 rounded-lg">
          <span class="text-[11px] text-gray-500">Handshake</span>
          <span class="text-[11px] text-gray-300">{{ vpn.status.last_handshake }}</span>
        </div>
        <div v-if="vpn.status?.kill_switch_enabled" class="flex justify-between items-center py-1.5 px-3 bg-gray-800 rounded-lg">
          <span class="text-[11px] text-gray-500">Kill Switch</span>
          <span class="text-[11px] text-green-400">Active</span>
        </div>
      </div>

      <!-- Error -->
      <p v-if="vpn.error" class="mt-3 text-xs text-red-400 text-center max-w-sm">{{ vpn.error }}</p>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, markRaw } from 'vue'
import { useVpnStore } from '@/stores/vpn'
import { SwitchConnectionProtocol } from '../../wailsjs/go/main/App'
import {
  ShieldCheckIcon,
  ArrowPathIcon,
  ArrowDownTrayIcon,
  ArrowUpTrayIcon,
  LockClosedIcon,
  GlobeAltIcon,
} from '@heroicons/vue/24/outline'

const vpn = useVpnStore()

// Robust connected state — use status from Go backend
const isConnected = computed(() => {
  return vpn.status?.connected === true
})

const showWelcome = computed(() => {
  if (!vpn.status) return true
  if (isConnected.value) return false
  if (vpn.status.connection_name) return false
  if (vpn.status.connection_protocols?.length > 0) return false
  return true
})

const connectionLabel = computed(() => {
  if (vpn.loading) {
    return isConnected.value ? 'Disconnecting...' : 'Connecting...'
  }
  return isConnected.value ? 'Connected' : 'Connect'
})

const connectionProtocols = computed(() => {
  return vpn.status?.connection_protocols || []
})

async function toggleConnection() {
  if (isConnected.value) {
    await vpn.disconnect()
  } else {
    await vpn.connect()
  }
}

async function switchProtocol(proto: string) {
  if (proto === vpn.status?.active_protocol) return
  vpn.loading = true
  vpn.error = ''
  try {
    await SwitchConnectionProtocol(proto)
    await vpn.fetchStatus()
  } catch (e: any) {
    vpn.error = e?.toString() || 'Protocol switch failed'
  } finally {
    vpn.loading = false
  }
}

// Protocol-specific icons matching the Privycs design system
function protocolIcon(proto: string) {
  switch (proto) {
    case 'wireguard': return markRaw(ShieldCheckIcon)   // shield = security/speed
    case 'openvpn': return markRaw(LockClosedIcon)      // lock = encryption
    case 'ipsec': return markRaw(GlobeAltIcon)           // globe = enterprise/native
    default: return markRaw(ShieldCheckIcon)
  }
}

function protocolLabel(proto: string): string {
  switch (proto) {
    case 'wireguard': return 'WireGuard'
    case 'openvpn': return 'OpenVPN'
    case 'ipsec': return 'IPSec'
    default: return proto
  }
}

// Protocol badge colors matching the Privycs web dashboard
function protocolBadgeActive(proto: string): string {
  switch (proto) {
    case 'wireguard': return 'bg-purple-500/20 text-purple-300 ring-1 ring-purple-500/30'
    case 'openvpn': return 'bg-orange-500/20 text-orange-300 ring-1 ring-orange-500/30'
    case 'ipsec': return 'bg-blue-500/20 text-blue-300 ring-1 ring-blue-500/30'
    default: return 'bg-gray-500/20 text-gray-300'
  }
}

function formatBytes(bytes: number | undefined): string {
  if (!bytes || bytes === 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(1024))
  return (bytes / Math.pow(1024, i)).toFixed(1) + ' ' + units[i]
}
</script>

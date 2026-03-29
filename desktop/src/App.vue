<template>
  <div class="min-h-screen bg-gray-900 flex flex-col">
    <!-- Header -->
    <header class="flex items-center justify-between px-4 py-3 bg-gray-800/50 border-b border-gray-700/50 drag-region">
      <div class="flex items-center gap-2">
        <div class="w-7 h-7 rounded-lg bg-primary-500/20 flex items-center justify-center">
          <svg class="w-4 h-4 text-primary-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z" />
          </svg>
        </div>
        <span class="text-sm font-semibold text-gray-200">Privycs VPN</span>
      </div>
      <div class="flex items-center gap-1">
        <span v-if="status?.connection?.connected" class="w-2 h-2 rounded-full bg-green-400 animate-pulse"></span>
        <span v-else class="w-2 h-2 rounded-full bg-gray-500"></span>
      </div>
    </header>

    <!-- Main Content -->
    <main class="flex-1 overflow-y-auto">
      <router-view v-slot="{ Component }">
        <transition name="fade" mode="out-in">
          <component :is="Component" :status="status" @refresh="fetchStatus" />
        </transition>
      </router-view>
    </main>

    <!-- Bottom Navigation -->
    <nav class="flex items-center justify-around py-2 bg-gray-800/50 border-t border-gray-700/50">
      <router-link v-for="item in navItems" :key="item.path" :to="item.path"
        class="flex flex-col items-center gap-0.5 px-3 py-1 rounded-lg transition-colors"
        :class="$route.path === item.path ? 'text-primary-400' : 'text-gray-500 hover:text-gray-300'"
      >
        <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
          <path stroke-linecap="round" stroke-linejoin="round" :d="item.icon" />
        </svg>
        <span class="text-[10px] font-medium">{{ item.label }}</span>
      </router-link>
    </nav>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { daemon, type DaemonStatus } from '@/services/daemon'

const router = useRouter()
const status = ref<DaemonStatus | null>(null)
let pollInterval: number | null = null

const navItems = [
  { path: '/connection', label: 'Connect', icon: 'M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z' },
  { path: '/servers', label: 'Servers', icon: 'M5 12h14M5 12a2 2 0 01-2-2V6a2 2 0 012-2h14a2 2 0 012 2v4a2 2 0 01-2 2M5 12a2 2 0 00-2 2v4a2 2 0 002 2h14a2 2 0 002-2v-4a2 2 0 00-2-2' },
  { path: '/protocol', label: 'Protocol', icon: 'M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z' },
  { path: '/settings', label: 'Settings', icon: 'M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.066 2.573c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.573 1.066c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.066-2.573c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z M15 12a3 3 0 11-6 0 3 3 0 016 0z' },
  { path: '/logs', label: 'Logs', icon: 'M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z' },
]

let daemonAvailable = false
let consecutiveFailures = 0

const daemonNotice = ref('')

function hasLocalConfig(): boolean {
  return !!localStorage.getItem('privycs_vpn_config')
}

async function fetchStatus() {
  try {
    status.value = await daemon.getStatus()
    daemonAvailable = true
    consecutiveFailures = 0
    if (!status.value?.enrolled && !hasLocalConfig() && router.currentRoute.value.path !== '/enrollment') {
      router.push('/enrollment')
    }
  } catch {
    daemonAvailable = false
    consecutiveFailures++
    if (consecutiveFailures >= 2 && pollInterval) {
      clearInterval(pollInterval)
      pollInterval = window.setInterval(fetchStatus, 30000)
    }
    // Only redirect to enrollment if no local config exists
    if (!hasLocalConfig() && router.currentRoute.value.path !== '/enrollment') {
      router.push('/enrollment')
    }
  }
}

onMounted(() => {
  fetchStatus()
  pollInterval = window.setInterval(fetchStatus, 3000)
})

onUnmounted(() => {
  if (pollInterval) clearInterval(pollInterval)
})
</script>

<style>
.drag-region {
  -webkit-app-region: drag;
}
.drag-region button, .drag-region a {
  -webkit-app-region: no-drag;
}
</style>

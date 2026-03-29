<template>
  <div class="min-h-screen bg-gray-900 flex flex-col">
    <!-- Header -->
    <header class="flex items-center justify-between px-4 py-3 bg-gray-800/50 border-b border-gray-700/50 drag-region">
      <div class="flex items-center gap-2">
        <img src="@/assets/logo.png" alt="Privycs" class="w-7 h-7 rounded-lg" />
        <span class="text-sm font-semibold text-gray-200">Privycs VPN</span>
      </div>
      <div class="flex items-center gap-1">
        <span v-if="status?.connected" class="w-2 h-2 rounded-full bg-green-400 animate-pulse"></span>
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
import { vpn, type VpnStatus } from '@/services/daemon'

const router = useRouter()
const status = ref<VpnStatus | null>(null)
let pollInterval: number | null = null

const navItems = [
  { path: '/connection', label: 'Connect', icon: 'M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z' },
  { path: '/settings', label: 'Settings', icon: 'M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.066 2.573c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.573 1.066c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.066-2.573c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z M15 12a3 3 0 11-6 0 3 3 0 016 0z' },
]

async function fetchStatus() {
  try {
    status.value = await vpn.getStatus()
    // If no config loaded, go to connection page (which shows import)
    if (!status.value?.config_loaded && router.currentRoute.value.path !== '/connection') {
      router.push('/connection')
    }
  } catch {
    // Tauri not available (dev mode)
  }
}

onMounted(() => {
  fetchStatus()
  pollInterval = window.setInterval(fetchStatus, 2000)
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

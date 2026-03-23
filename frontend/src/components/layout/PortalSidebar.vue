<template>
  <div class="fixed inset-y-0 left-0 z-40 w-64 bg-surface border-r border-border flex flex-col">
    <!-- Logo -->
    <div class="flex items-center gap-3 px-6 py-5 border-b border-border">
      <img src="/privycs.png" alt="Privycs" class="w-8 h-8" />
      <div>
        <span class="font-semibold text-text">Privycs</span>
        <span class="ml-1.5 text-xs px-1.5 py-0.5 rounded bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-300">Portal</span>
      </div>
    </div>

    <!-- Navigation -->
    <nav class="flex-1 px-3 py-4 space-y-1">
      <router-link
        v-for="item in navItems" :key="item.to"
        :to="item.to"
        class="flex items-center gap-3 px-3 py-2.5 rounded-lg text-sm font-medium transition-colors"
        :class="$route.path === item.to
          ? 'bg-primary-50 dark:bg-primary-900/20 text-primary-700 dark:text-primary-300'
          : 'text-text-secondary hover:bg-surface-hover hover:text-text'"
      >
        <component :is="item.icon" class="w-5 h-5" />
        {{ item.label }}
      </router-link>
    </nav>

    <!-- User Info + Logout -->
    <div class="px-3 py-4 border-t border-border">
      <div class="px-3 py-2 mb-2">
        <p class="text-sm font-medium text-text truncate">{{ userEmail }}</p>
        <p class="text-xs text-text-tertiary">User Account</p>
      </div>
      <button @click="logout"
        class="flex items-center gap-3 w-full px-3 py-2.5 rounded-lg text-sm font-medium text-text-secondary hover:bg-surface-hover hover:text-text transition-colors">
        <ArrowRightOnRectangleIcon class="w-5 h-5" />
        Sign Out
      </button>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { HomeIcon, DevicePhoneMobileIcon, ShieldCheckIcon, ArrowRightOnRectangleIcon } from '@heroicons/vue/24/outline'
import { useAuthStore } from '@/stores/auth'

const authStore = useAuthStore()
const router = useRouter()

const userEmail = computed(() => authStore.user?.email || '')

const navItems = [
  { to: '/portal', label: 'Dashboard', icon: HomeIcon },
  { to: '/portal/devices', label: 'My Devices', icon: DevicePhoneMobileIcon },
  { to: '/portal/security', label: 'Security', icon: ShieldCheckIcon },
]

function logout() {
  authStore.logout()
  router.push('/login')
}
</script>

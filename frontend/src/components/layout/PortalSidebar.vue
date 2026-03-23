<template>
  <nav class="bg-surface border-b border-border">
    <div class="max-w-4xl mx-auto px-6 py-3 flex items-center justify-between">
      <div class="flex items-center gap-6">
        <div class="flex items-center gap-2">
          <img src="/privycs.png" alt="Privycs" class="w-7 h-7" />
          <span class="font-semibold text-text text-sm">Privycs</span>
          <span class="text-xs px-1.5 py-0.5 rounded bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-300">Portal</span>
        </div>
        <div class="flex items-center gap-1">
          <router-link
            v-for="item in navItems" :key="item.to"
            :to="item.to"
            class="flex items-center gap-1.5 px-3 py-1.5 rounded-md text-sm font-medium transition-colors"
            :class="$route.path === item.to
              ? 'bg-primary-50 dark:bg-primary-900/20 text-primary-700 dark:text-primary-300'
              : 'text-text-secondary hover:bg-surface-hover hover:text-text'"
          >
            <component :is="item.icon" class="w-4 h-4" />
            {{ item.label }}
          </router-link>
        </div>
      </div>
      <div class="flex items-center gap-4">
        <span class="text-sm text-text-secondary truncate max-w-[200px]">{{ userEmail }}</span>
        <button @click="logout"
          class="flex items-center gap-1.5 px-3 py-1.5 rounded-md text-sm font-medium text-text-secondary hover:bg-surface-hover hover:text-text transition-colors">
          <ArrowRightOnRectangleIcon class="w-4 h-4" />
          Sign Out
        </button>
      </div>
    </div>
  </nav>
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

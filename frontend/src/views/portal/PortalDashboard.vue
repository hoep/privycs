<template>
  <div class="min-h-screen bg-background">
    <PortalSidebar />
    <div class="lg:pl-64">
      <div class="max-w-4xl mx-auto px-6 py-8">
        <div class="mb-8">
          <h1 class="text-2xl font-bold text-text">Welcome, {{ userName }}</h1>
          <p class="text-sm text-text-secondary mt-1">Manage your VPN devices and security settings</p>
        </div>

        <!-- Quick Stats -->
        <div class="grid grid-cols-1 sm:grid-cols-3 gap-4 mb-8">
          <div class="bg-surface border border-border rounded-xl p-5">
            <p class="text-sm text-text-secondary">Connected Devices</p>
            <p class="text-3xl font-bold text-text mt-1">{{ connectedCount }}</p>
          </div>
          <div class="bg-surface border border-border rounded-xl p-5">
            <p class="text-sm text-text-secondary">Total Devices</p>
            <p class="text-3xl font-bold text-text mt-1">{{ totalDevices }}</p>
          </div>
          <div class="bg-surface border border-border rounded-xl p-5">
            <p class="text-sm text-text-secondary">Active Sessions</p>
            <p class="text-3xl font-bold text-text mt-1">{{ sessionCount }}</p>
          </div>
        </div>

        <!-- Quick Actions -->
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <router-link to="/portal/devices" class="bg-surface border border-border rounded-xl p-5 hover:bg-surface-hover transition-colors group">
            <div class="flex items-center gap-3">
              <DevicePhoneMobileIcon class="w-8 h-8 text-primary-600" />
              <div>
                <p class="font-semibold text-text group-hover:text-primary-600">My Devices</p>
                <p class="text-sm text-text-tertiary">View and manage your VPN connections</p>
              </div>
            </div>
          </router-link>
          <router-link to="/portal/security" class="bg-surface border border-border rounded-xl p-5 hover:bg-surface-hover transition-colors group">
            <div class="flex items-center gap-3">
              <ShieldCheckIcon class="w-8 h-8 text-primary-600" />
              <div>
                <p class="font-semibold text-text group-hover:text-primary-600">Security</p>
                <p class="text-sm text-text-tertiary">Password, passkeys, and sessions</p>
              </div>
            </div>
          </router-link>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { DevicePhoneMobileIcon, ShieldCheckIcon } from '@heroicons/vue/24/outline'
import { useAuthStore } from '@/stores/auth'
import { apiRequest } from '@/config/api'
import PortalSidebar from '@/components/layout/PortalSidebar.vue'

const authStore = useAuthStore()
const devices = ref([])
const sessions = ref([])

const userName = computed(() => {
  const user = authStore.user
  if (user?.firstName || user?.first_name) return user.firstName || user.first_name
  return user?.email?.split('@')[0] || 'User'
})

const totalDevices = computed(() => devices.value.length)
const connectedCount = computed(() => devices.value.filter(d => d.is_connected).length)
const sessionCount = computed(() => sessions.value.length)

onMounted(async () => {
  try {
    const [devData, sessData] = await Promise.all([
      apiRequest('/api/v1/self/devices').catch(() => ({ devices: [] })),
      apiRequest('/api/v1/self/sessions').catch(() => ({ sessions: [] }))
    ])
    devices.value = devData.devices || []
    sessions.value = sessData.sessions || []
  } catch { /* ignore */ }
})
</script>

<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Breadcrumb Navigation -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-4">
        <nav class="flex items-center space-x-2 text-sm">
          <router-link
            to="/sites"
            class="text-text-tertiary hover:text-text-secondary transition-colors"
          >
            Sites
          </router-link>
          <ChevronRightIcon class="h-4 w-4 text-text-tertiary" />
          <span class="text-text font-medium">{{ serverId }}</span>
        </nav>
      </div>
    </div>

    <!-- Server Header -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="w-16 h-16 bg-primary-600 rounded-xl flex items-center justify-center shadow-lg">
              <ServerIcon class="w-8 h-8 text-white" />
            </div>
            <div>
              <h1 class="text-2xl font-bold text-text">
                {{ serverData.agent_hostname || serverId }}
              </h1>
              <p class="text-sm text-text-tertiary">{{ serverId }}</p>
            </div>
          </div>
          <div class="flex items-center space-x-4">
            <div :class="[
              'flex items-center space-x-2 px-3 py-1 rounded-full',
              serverData.status === 'active'
                ? 'bg-primary-100 dark:bg-primary-900/30 text-success-700 dark:text-success-300'
                : 'bg-surface-tertiary text-text-secondary'
            ]">
              <div :class="[
                'w-2 h-2 rounded-full',
                serverData.status === 'active' ? 'bg-success-500 animate-pulse' : 'bg-text-tertiary'
              ]"></div>
              <span class="text-sm font-medium capitalize">{{ serverData.status || 'Unknown' }}</span>
            </div>
          </div>
        </div>

        <!-- Quick Stats Bar. Collapses to 2 columns below md: so IPv4/IPv6/
             FQDN values have room to render without clipping on phones. -->
        <div v-if="!loading" class="grid grid-cols-2 md:grid-cols-4 gap-4 mt-6">
          <div class="bg-surface-secondary rounded-lg p-4">
            <p class="text-xs text-text-tertiary mb-1">Public IPv4</p>
            <p class="text-sm font-semibold text-text">
              {{ serverData.public_ipv4 || 'N/A' }}
            </p>
          </div>
          <div class="bg-surface-secondary rounded-lg p-4">
            <p class="text-xs text-text-tertiary mb-1">Public IPv6</p>
            <p class="text-sm font-semibold text-text">
              {{ serverData.public_ipv6 || 'N/A' }}
            </p>
          </div>
          <div class="bg-surface-secondary rounded-lg p-4">
            <p class="text-xs text-text-tertiary mb-1">FQDN</p>
            <p class="text-sm font-semibold text-text">
              {{ serverData.public_fqdn || 'N/A' }}
            </p>
          </div>
          <div class="bg-surface-secondary rounded-lg p-4">
            <p class="text-xs text-text-tertiary mb-1">Endpoint</p>
            <p class="text-sm font-semibold text-text capitalize">
              {{ serverData.endpoint_preference || 'auto' }}
            </p>
          </div>
        </div>
      </div>
    </div>

    <!-- Tab Navigation -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6">
        <nav class="flex space-x-8">
          <router-link
            v-for="tab in tabs"
            :key="tab.id"
            :to="tab.to"
            class="flex items-center space-x-2 py-4 px-1 border-b-2 transition-colors"
            :class="[
              $route.path.includes(tab.id)
                ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                : 'border-transparent text-text-tertiary hover:text-text-secondary hover:border-border'
            ]"
          >
            <component :is="tab.icon" class="h-5 w-5" />
            <span class="font-medium text-sm">{{ tab.name }}</span>
          </router-link>
        </nav>
      </div>
    </div>

    <!-- Tab Content -->
    <div class="max-w-7xl mx-auto px-6 py-8">
      <router-view :server-id="serverId" :server-data="serverData" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRoute } from 'vue-router'
import {
  ServerIcon,
  ChevronRightIcon,
  Cog6ToothIcon,
  DocumentTextIcon,
  Square3Stack3DIcon,
  MapIcon,
  ArrowUpCircleIcon
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api.js'

const route = useRoute()
const serverId = computed(() => route.params.serverId as string)

const tabs = [
  {
    id: 'overview',
    name: 'Overview',
    icon: Square3Stack3DIcon,
    to: `/sites/${serverId.value}/overview`
  },
  {
    id: 'config',
    name: 'Configuration',
    icon: Cog6ToothIcon,
    to: `/sites/${serverId.value}/config`
  },
  {
    id: 'routing',
    name: 'Routing',
    icon: MapIcon,
    to: `/sites/${serverId.value}/routing`
  },
  {
    id: 'updates',
    name: 'Updates',
    icon: ArrowUpCircleIcon,
    to: `/sites/${serverId.value}/updates`
  },
  {
    id: 'logs',
    name: 'Logs',
    icon: DocumentTextIcon,
    to: `/sites/${serverId.value}/logs`
  }
]

const loading = ref(true)
const serverData = ref({
  agent_id: '',
  agent_hostname: '',
  agent_public_ip: '',
  public_ipv4: '',
  public_ipv6: '',
  public_fqdn: '',
  endpoint_preference: 'auto',
  status: 'unknown'
})

const loadServerData = async () => {
  try {
    loading.value = true
    const response = await apiRequest(`/api/v1/admin/agent/${serverId.value}/config`)
    if (response.agent) {
      serverData.value = response.agent
    }
  } catch (error) {
    console.error('Failed to load server data:', error)
  } finally {
    loading.value = false
  }
}

const handleEndpointConfigUpdate = (event) => {
  if (event.detail.agentId === serverId.value) {
    // Update serverData immediately with the new values
    serverData.value = {
      ...serverData.value,
      public_ipv4: event.detail.public_ipv4,
      public_ipv6: event.detail.public_ipv6,
      public_fqdn: event.detail.public_fqdn,
      endpoint_preference: event.detail.endpoint_preference
    }
  }
}

onMounted(() => {
  loadServerData()
  // Listen for endpoint configuration updates
  window.addEventListener('endpoint-config-updated', handleEndpointConfigUpdate)
})

onUnmounted(() => {
  // Cleanup event listener
  window.removeEventListener('endpoint-config-updated', handleEndpointConfigUpdate)
})
</script>

<template>
  <div class="card">
    <div class="px-5 py-4 border-b border-border">
      <div class="flex items-center gap-2">
        <ServerStackIcon class="h-5 w-5 text-emerald-500" />
        <h3 class="text-sm font-semibold text-text">Sites</h3>
      </div>
    </div>

    <div v-if="loading" class="flex items-center justify-center py-8">
      <div class="h-6 w-6 animate-spin rounded-full border-2 border-emerald-500 border-r-transparent"></div>
    </div>

    <div v-else-if="agents.length === 0" class="text-center py-8">
      <ServerStackIcon class="h-8 w-8 mx-auto text-text-tertiary mb-2 opacity-30" />
      <p class="text-xs text-text-secondary">No sites connected</p>
    </div>

    <div v-else class="p-4 grid grid-cols-1 sm:grid-cols-2 gap-3">
      <div
        v-for="agent in agents"
        :key="agent.id"
        class="p-3 rounded-lg border border-border hover:bg-surface-hover cursor-pointer transition-colors"
        @click="$router.push('/sites/' + agent.id)"
      >
        <div class="flex items-center gap-2 mb-2">
          <span
            class="h-2 w-2 rounded-full"
            :class="agent.status === 'connected' ? 'bg-emerald-500' : 'bg-red-500'"
          />
          <span class="text-sm font-medium text-text truncate">{{ agent.hostname || agent.name || agent.id }}</span>
        </div>
        <div class="grid grid-cols-3 gap-2 text-xs text-text-secondary">
          <div>
            <span class="text-text-tertiary">CPU</span>
            <p class="font-medium text-text tabular-nums">{{ formatMetric(agent.cpu) }}%</p>
          </div>
          <div>
            <span class="text-text-tertiary">MEM</span>
            <p class="font-medium text-text tabular-nums">{{ formatMetric(agent.memory) }}%</p>
          </div>
          <div>
            <span class="text-text-tertiary">Latency</span>
            <p class="font-medium text-text tabular-nums">{{ formatMetric(agent.latency) }}ms</p>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, watch } from 'vue'
import { ServerStackIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'

const props = defineProps({
  recentServers: {
    type: Array,
    default: () => []
  }
})

const agents = ref([])
const loading = ref(true)
let refreshInterval = null

function formatMetric(value) {
  if (value == null || value === undefined || value === '') return '--'
  const num = Number(value)
  if (isNaN(num)) return '--'
  return num.toFixed(1)
}

async function loadAgents() {
  try {
    const data = await apiRequest('/api/servers')
    if (Array.isArray(data)) {
      agents.value = data.map(agent => {
        // Match with recentServers for CPU/memory data
        const match = props.recentServers.find(s => s.id === agent.id)
        return {
          id: agent.id,
          hostname: agent.hostname || agent.id,
          status: agent.authenticated ? 'connected' : 'disconnected',
          cpu: match?.load ?? null,
          memory: null, // not available in recentServers
          latency: null,
          location: agent.location || null,
          version: agent.version || null,
        }
      })
    }
  } catch {
    // Fall back to props
    if (props.recentServers.length) {
      agents.value = props.recentServers.map(s => ({
        id: s.id,
        hostname: s.name || s.id,
        status: s.status || 'disconnected',
        cpu: s.load ?? null,
        memory: null,
        latency: null,
        location: s.location || null,
      }))
    }
  } finally {
    loading.value = false
  }
}

// Sync from props when they change
watch(() => props.recentServers, (newVal) => {
  if (newVal && newVal.length && !agents.value.length) {
    agents.value = newVal.map(s => ({
      id: s.id,
      hostname: s.hostname || s.name,
      name: s.name,
      status: s.status || 'disconnected',
      cpu: s.cpu_usage ?? s.cpu ?? null,
      memory: s.memory_usage ?? s.memory ?? null,
      latency: s.latency ?? s.ping ?? null,
      location: s.location || null
    }))
    loading.value = false
  }
}, { deep: true })

onMounted(() => {
  loadAgents()
  refreshInterval = setInterval(loadAgents, 30000)
})

onUnmounted(() => {
  if (refreshInterval) {
    clearInterval(refreshInterval)
  }
})
</script>

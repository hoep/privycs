<template>
  <div class="agent-system-mini-chart">
    <div v-if="isLoading" class="h-full flex items-center justify-center">
      <div class="text-text-tertiary text-xs">Loading...</div>
    </div>
    <div v-else-if="cpuHistory.length === 0" class="h-full flex items-center justify-center text-text-tertiary">
      <div class="text-xs">No system data</div>
    </div>
    <DualMetricChart
      v-else
      :throughput-data="cpuHistory"
      :latency-data="memoryHistory"
      height="100%"
      throughput-color="var(--color-primary-500)"
      latency-color="var(--color-secondary-500)"
      throughput-unit="%"
      latency-unit="%"
      throughput-label="CPU"
      latency-label="Memory"
      :max-points="30"
    />
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { apiRequest } from '@/config/api.js'
import DualMetricChart from '@/components/charts/DualMetricChart.vue'

const props = defineProps({
  agentId: {
    type: String,
    required: true
  },
  autoRefresh: {
    type: Boolean,
    default: true
  },
  refreshInterval: {
    type: Number,
    default: 10000
  }
})

const isLoading = ref(true)
const cpuHistory = ref([])
const memoryHistory = ref([])
let refreshTimer = null

const latestCpu = computed(() => {
  if (cpuHistory.value.length === 0) return null
  return cpuHistory.value[cpuHistory.value.length - 1]
})

const latestMemory = computed(() => {
  if (memoryHistory.value.length === 0) return null
  return memoryHistory.value[memoryHistory.value.length - 1]
})

defineExpose({ latestCpu, latestMemory })

const fetchData = async () => {
  try {
    const result = await apiRequest(`/api/v1/agents/${props.agentId}/system/history?limit=30`)
    if (result && result.success && result.data && result.data.length > 0) {
      cpuHistory.value = result.data.map(d => d.cpu_usage_percent || 0)
      memoryHistory.value = result.data.map(d => d.memory_used_percent || 0)
    }
  } catch (err) {
    console.warn('Failed to fetch system history:', err)
  } finally {
    isLoading.value = false
  }
}

onMounted(async () => {
  await fetchData()
  if (props.autoRefresh) {
    refreshTimer = setInterval(fetchData, props.refreshInterval)
  }
})

onUnmounted(() => {
  if (refreshTimer) {
    clearInterval(refreshTimer)
    refreshTimer = null
  }
})
</script>

<style scoped>
.agent-system-mini-chart {
  width: 100%;
  height: 100%;
  min-height: 80px;
}
</style>

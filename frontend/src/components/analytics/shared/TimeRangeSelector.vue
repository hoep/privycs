<template>
  <div class="flex items-center gap-3">
    <div class="flex rounded-lg bg-gray-100 dark:bg-gray-700 p-1">
      <button
        v-for="range in timeRanges"
        :key="range.value"
        @click="selectRange(range.value)"
        :class="[
          'px-4 py-2 text-sm font-medium rounded-md transition-all duration-200',
          selectedRange === range.value
            ? 'bg-white dark:bg-gray-600 text-gray-900 dark:text-white shadow-sm'
            : 'text-gray-600 dark:text-gray-300 hover:text-gray-900 dark:hover:text-white'
        ]"
      >
        {{ range.label }}
      </button>
    </div>

    <button
      v-if="showRefresh"
      @click="$emit('refresh')"
      :disabled="isRefreshing"
      :class="[
        'p-2 rounded-lg transition-all duration-200',
        'bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700',
        'hover:bg-gray-50 dark:hover:bg-gray-700',
        'disabled:opacity-50 disabled:cursor-not-allowed'
      ]"
      :title="autoRefresh ? `Auto-refresh: ${autoRefresh}s` : 'Refresh'"
    >
      <ArrowPathIcon
        :class="[
          'h-5 w-5 text-gray-600 dark:text-gray-400',
          { 'animate-spin': isRefreshing }
        ]"
      />
    </button>

    <div v-if="showAutoRefresh" class="flex items-center gap-2 text-sm">
      <label class="flex items-center gap-2 cursor-pointer">
        <input
          type="checkbox"
          v-model="autoRefreshEnabled"
          @change="toggleAutoRefresh"
          class="rounded border-gray-300 dark:border-gray-600 text-info-600 focus:ring-info-500"
        />
        <span class="text-gray-600 dark:text-gray-400">Auto-refresh</span>
      </label>
      <select
        v-if="autoRefreshEnabled"
        v-model="autoRefreshInterval"
        @change="updateAutoRefresh"
        class="text-sm rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800 text-gray-900 dark:text-white"
      >
        <option :value="10">10s</option>
        <option :value="30">30s</option>
        <option :value="60">1m</option>
        <option :value="300">5m</option>
      </select>
    </div>

    <div v-if="metadata" class="ml-auto flex items-center gap-4 text-xs text-gray-500 dark:text-gray-400">
      <div v-if="metadata.table_used" class="flex items-center gap-1">
        <component :is="AdaptiveTableBadge" :table-name="metadata.table_used" />
      </div>
      <div v-if="metadata.rows_returned !== undefined">
        {{ metadata.rows_returned.toLocaleString() }} rows
      </div>
      <div v-if="metadata.query_time_ms !== undefined">
        {{ metadata.query_time_ms }}ms
      </div>
      <div v-if="lastUpdated">
        Updated: {{ formatRelativeTime(lastUpdated) }}
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { ArrowPathIcon } from '@heroicons/vue/24/outline'
import AdaptiveTableBadge from '../../ui/AdaptiveTableBadge.vue'

const props = defineProps({
  modelValue: {
    type: String,
    default: '1h'
  },
  showRefresh: {
    type: Boolean,
    default: true
  },
  showAutoRefresh: {
    type: Boolean,
    default: true
  },
  isRefreshing: {
    type: Boolean,
    default: false
  },
  metadata: {
    type: Object,
    default: null
  },
  lastUpdated: {
    type: Date,
    default: null
  }
})

const emit = defineEmits(['update:modelValue', 'refresh', 'auto-refresh'])

const timeRanges = [
  { label: '1H', value: '1h' },
  { label: '6H', value: '6h' },
  { label: '1D', value: '1d' },
  { label: '1W', value: '1w' },
  { label: '1M', value: '1m' },
  { label: '1Y', value: '1y' }
]

const selectedRange = computed({
  get: () => props.modelValue,
  set: (value) => emit('update:modelValue', value)
})

const autoRefreshEnabled = ref(false)
const autoRefreshInterval = ref(30)
const autoRefreshTimer = ref(null)

function selectRange(range) {
  selectedRange.value = range
}

function toggleAutoRefresh() {
  if (autoRefreshEnabled.value) {
    startAutoRefresh()
  } else {
    stopAutoRefresh()
  }
}

function updateAutoRefresh() {
  if (autoRefreshEnabled.value) {
    stopAutoRefresh()
    startAutoRefresh()
  }
}

function startAutoRefresh() {
  stopAutoRefresh()
  autoRefreshTimer.value = setInterval(() => {
    emit('refresh')
  }, autoRefreshInterval.value * 1000)
  emit('auto-refresh', { enabled: true, interval: autoRefreshInterval.value })
}

function stopAutoRefresh() {
  if (autoRefreshTimer.value) {
    clearInterval(autoRefreshTimer.value)
    autoRefreshTimer.value = null
  }
  emit('auto-refresh', { enabled: false, interval: 0 })
}

function formatRelativeTime(date) {
  const now = new Date()
  const diff = Math.floor((now - date) / 1000)

  if (diff < 60) return `${diff}s ago`
  if (diff < 3600) return `${Math.floor(diff / 60)}m ago`
  if (diff < 86400) return `${Math.floor(diff / 3600)}h ago`
  return `${Math.floor(diff / 86400)}d ago`
}

onMounted(() => {
  // Auto-start auto-refresh if configured
  const savedAutoRefresh = localStorage.getItem('analytics-auto-refresh')
  if (savedAutoRefresh === 'true') {
    autoRefreshEnabled.value = true
    const savedInterval = localStorage.getItem('analytics-auto-refresh-interval')
    if (savedInterval) {
      autoRefreshInterval.value = parseInt(savedInterval)
    }
    startAutoRefresh()
  }
})

onUnmounted(() => {
  stopAutoRefresh()
  // Save auto-refresh state
  localStorage.setItem('analytics-auto-refresh', autoRefreshEnabled.value)
  localStorage.setItem('analytics-auto-refresh-interval', autoRefreshInterval.value)
})
</script>

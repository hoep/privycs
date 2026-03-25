<template>
  <div class="card overflow-hidden">
    <!-- Header - matching LiveActivityCard -->
    <div class="p-6 border-b border-border">
      <div class="flex items-center justify-between">
        <h3 class="text-xl font-semibold text-text flex items-center space-x-3">
          <div class="p-2 rounded-lg bg-primary-600">
            <ShieldExclamationIcon class="h-5 w-5 text-white" />
          </div>
          <span>Security Events</span>
        </h3>
        <!-- Time Range Filters -->
        <div class="flex items-center space-x-2">
          <button
            v-for="range in timeRanges"
            :key="range.value"
            @click="selectedRange = range.value; filterEvents()"
            :class="[
              'px-3 py-1 text-sm font-medium rounded-lg transition-colors',
              selectedRange === range.value
                ? 'bg-primary-600 text-white'
                : 'subcard text-text hover:bg-surface-tertiary'
            ]"
          >
            {{ range.label }}
          </button>
        </div>
      </div>
    </div>

    <!-- Content -->
    <div class="p-6">
      <div v-if="loading" class="text-center py-8">
        <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-amber-500 border-r-transparent"></div>
        <p class="mt-2 text-sm text-text-secondary">Loading events...</p>
      </div>

      <div v-else-if="filteredEvents.length === 0" class="text-center py-12">
        <CheckCircleIcon class="mx-auto h-12 w-12 text-emerald-500" />
        <h3 class="mt-4 text-sm font-medium text-text">No security events</h3>
        <p class="mt-2 text-sm text-text-secondary">
          No threats detected in the selected time range
        </p>
      </div>

      <div v-else class="space-y-3 max-h-96 overflow-y-auto scrollbar-hide">
        <div
          v-for="event in filteredEvents"
          :key="event.id"
          class="flex items-start space-x-3 p-3 rounded-xl subcard hover:bg-card transition-all duration-200 border border-transparent hover:border-border"
        >
          <!-- Severity Icon -->
          <div class="flex-shrink-0">
            <div
              :class="[
                'h-8 w-8 rounded-full flex items-center justify-center',
                severityBgClass(event.severity)
              ]"
            >
              <ShieldExclamationIcon class="h-4 w-4" />
            </div>
          </div>

          <!-- Content -->
          <div class="flex-1 min-w-0">
            <p class="text-sm font-medium text-text">
              {{ event.ip }}
              <span class="ml-1 text-xs font-normal px-1.5 py-0.5 rounded-full"
                :class="severityBadgeClass(event.severity)">
                {{ event.severity }}
              </span>
            </p>
            <div class="flex items-center space-x-2 mt-1">
              <p class="text-xs text-text-secondary truncate max-w-[200px]">
                {{ event.reason }}
              </p>
              <span class="text-xs text-text-tertiary">·</span>
              <p class="text-xs text-text-secondary">
                {{ event.agent_name }}
              </p>
              <span class="text-xs text-text-tertiary">·</span>
              <p class="text-xs text-text-tertiary">
                {{ relativeTime(event.timestamp) }}
              </p>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { ShieldExclamationIcon, CheckCircleIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'

const allEvents = ref([])
const loading = ref(true)
const selectedRange = ref('24h')
let refreshInterval = null

const timeRanges = [
  { label: '1h', value: '1h' },
  { label: '24h', value: '24h' },
  { label: '7d', value: '7d' },
  { label: 'All', value: 'all' }
]

function severityBgClass(severity) {
  switch (severity) {
    case 'critical': return 'bg-error-100 text-error-600 dark:bg-error-900/30 dark:text-error-400'
    case 'high': return 'bg-warning-100 text-warning-600 dark:bg-warning-900/30 dark:text-warning-400'
    case 'medium': return 'bg-warning-100 text-warning-600 dark:bg-warning-900/30 dark:text-warning-400'
    default: return 'bg-primary-100 text-primary-600 dark:bg-primary-900/30 dark:text-primary-400'
  }
}

function severityBadgeClass(severity) {
  switch (severity) {
    case 'critical': return 'bg-error-100 text-error-700 dark:bg-error-900/30 dark:text-error-300'
    case 'high': return 'bg-warning-100 text-warning-700 dark:bg-warning-900/30 dark:text-warning-300'
    case 'medium': return 'bg-warning-100 text-warning-700 dark:bg-warning-900/30 dark:text-warning-300'
    default: return 'bg-primary-100 text-primary-700 dark:bg-primary-900/30 dark:text-primary-300'
  }
}

function relativeTime(timestamp) {
  if (!timestamp) return ''
  const now = Date.now()
  const then = new Date(timestamp).getTime()
  const diff = Math.floor((now - then) / 1000)
  if (diff < 60) return `${diff}s ago`
  if (diff < 3600) return `${Math.floor(diff / 60)}m ago`
  if (diff < 86400) return `${Math.floor(diff / 3600)}h ago`
  return `${Math.floor(diff / 86400)}d ago`
}

function mapSeverity(decision) {
  if (decision.threat_severity) return decision.threat_severity
  const type = (decision.decision_type || decision.type || '').toLowerCase()
  if (type === 'ban') return 'high'
  if (type === 'captcha') return 'medium'
  return 'low'
}

const filteredEvents = computed(() => {
  if (selectedRange.value === 'all') return allEvents.value

  const now = Date.now()
  const cutoffs = { '1h': 3600000, '24h': 86400000, '7d': 604800000 }
  const cutoff = cutoffs[selectedRange.value] || 86400000

  return allEvents.value.filter(e => {
    const ts = new Date(e.timestamp).getTime()
    return (now - ts) <= cutoff
  })
})

function filterEvents() {
  // Reactivity handles it via computed
}

async function loadEvents() {
  try {
    const agents = await apiRequest('/api/servers')
    if (!Array.isArray(agents)) { allEvents.value = []; return }

    const collected = []
    for (const agent of agents) {
      try {
        const resp = await apiRequest(`/api/v1/admin/agent/${agent.id}/crowdsec/decisions`)
        const decisions = resp?.decisions || (Array.isArray(resp) ? resp : [])
        // Take most recent 50 per agent
        const recent = decisions.slice(0, 50)
        for (const d of recent) {
          collected.push({
            id: `${agent.id}-${d.id || d.value}-${d.created_at}`,
            ip: d.ip_address || d.value || d.ip || 'Unknown',
            reason: d.scenario || d.reason || d.decision_type || 'Security event',
            severity: mapSeverity(d),
            timestamp: d.created_at || d.timestamp,
            agent_name: agent.hostname || agent.id,
          })
        }
      } catch { /* skip */ }
    }

    collected.sort((a, b) => new Date(b.timestamp) - new Date(a.timestamp))
    allEvents.value = collected
  } catch {
    allEvents.value = []
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  loadEvents()
  refreshInterval = setInterval(loadEvents, 30000)
})

onUnmounted(() => {
  if (refreshInterval) clearInterval(refreshInterval)
})
</script>

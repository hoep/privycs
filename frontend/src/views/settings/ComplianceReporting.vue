<template>
  <div class="space-y-6">
    <!-- Header -->
    <div>
      <h2 class="text-xl font-semibold text-text">Compliance Reporting</h2>
      <p class="text-sm text-text-secondary mt-1">Configure device posture check intervals, traffic flow collection, and compliance enforcement behavior.</p>
    </div>

    <!-- Posture Check Interval -->
    <div class="card rounded-xl shadow-sm">
      <div class="px-6 py-4 border-b border-border flex items-center justify-between">
        <div class="flex items-center space-x-3">
          <DevicePhoneMobileIcon class="h-5 w-5 text-primary-600 dark:text-primary-400" />
          <h3 class="text-base font-semibold text-text">Device Posture Check Interval</h3>
        </div>
        <span :class="[
          'inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium',
          'bg-success-50 text-success-700 ring-1 ring-inset ring-success-600/20 dark:bg-success-900/20 dark:text-success-300 dark:ring-success-500/20'
        ]">Active</span>
      </div>
      <div class="p-6">
        <p class="text-sm text-text-secondary mb-4">
          How often agents collect and report device posture data (OS version, firewall status, encryption, antivirus, etc.).
          Changes are pushed to all connected agents immediately.
        </p>

        <div class="flex items-center space-x-6">
          <!-- Current interval display -->
          <div class="flex items-center space-x-3">
            <span class="text-4xl font-bold text-text tabular-nums">{{ formatIntervalDisplay(postureInterval) }}</span>
            <span class="text-sm text-text-secondary">{{ postureIntervalUnit }}</span>
          </div>

          <!-- Quick presets -->
          <div class="flex items-center space-x-2">
            <button v-for="preset in posturePresets" :key="preset.value" @click="setPostureInterval(preset.value)"
              :class="[
                'px-3 py-1.5 text-sm rounded-lg font-medium transition-colors',
                postureInterval === preset.value
                  ? 'bg-primary-600 text-white'
                  : 'bg-surface-tertiary text-text-secondary hover:bg-surface-hover hover:text-text'
              ]">
              {{ preset.label }}
            </button>
          </div>
        </div>

        <!-- Custom interval -->
        <div class="mt-4 flex items-center space-x-3">
          <label class="text-sm text-text-secondary">Custom:</label>
          <div class="relative flex items-center rounded-lg ring-1 ring-inset ring-border bg-surface">
            <button @click="customPosture = Math.max(30, customPosture - 30)" type="button"
              class="p-2 text-text-secondary hover:text-text hover:bg-surface-tertiary rounded-l-lg transition-colors">
              <ChevronDownIcon class="h-4 w-4" />
            </button>
            <input v-model.number="customPosture" type="number" min="30" max="86400"
              class="w-20 text-center text-sm font-semibold text-text bg-transparent border-x border-border py-1.5 focus:outline-none tabular-nums" />
            <button @click="customPosture = Math.min(86400, customPosture + 30)" type="button"
              class="p-2 text-text-secondary hover:text-text hover:bg-surface-tertiary rounded-r-lg transition-colors">
              <ChevronUpIcon class="h-4 w-4" />
            </button>
          </div>
          <span class="text-sm text-text-secondary">seconds</span>
          <button @click="setPostureInterval(customPosture)"
            :disabled="customPosture === postureInterval"
            :class="[
              'px-3 py-1.5 text-sm rounded-lg font-medium transition-colors',
              customPosture !== postureInterval
                ? 'bg-primary-600 text-white hover:bg-primary-700'
                : 'bg-surface-tertiary text-text-tertiary cursor-not-allowed'
            ]">
            Apply
          </button>
        </div>

        <p class="text-xs text-text-tertiary mt-3">Min: 30s, Max: 86400s (24h). Default: 300s (5 min).</p>
      </div>
    </div>

    <!-- Traffic Flow Collection Interval -->
    <div class="card rounded-xl shadow-sm">
      <div class="px-6 py-4 border-b border-border flex items-center justify-between">
        <div class="flex items-center space-x-3">
          <ArrowsRightLeftIcon class="h-5 w-5 text-info-600 dark:text-info-400" />
          <h3 class="text-base font-semibold text-text">Traffic Flow Collection Interval</h3>
        </div>
        <span :class="[
          'inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium',
          'bg-success-50 text-success-700 ring-1 ring-inset ring-success-600/20 dark:bg-success-900/20 dark:text-success-300 dark:ring-success-500/20'
        ]">Active</span>
      </div>
      <div class="p-6">
        <p class="text-sm text-text-secondary mb-4">
          How often agents collect network flow data from conntrack/ss. Flows are aggregated and stored in timeseries tables with automatic retention cleanup.
        </p>

        <div class="flex items-center space-x-6">
          <div class="flex items-center space-x-3">
            <span class="text-4xl font-bold text-text tabular-nums">{{ formatIntervalDisplay(trafficInterval) }}</span>
            <span class="text-sm text-text-secondary">{{ trafficIntervalUnit }}</span>
          </div>

          <div class="flex items-center space-x-2">
            <button v-for="preset in trafficPresets" :key="preset.value" @click="setTrafficInterval(preset.value)"
              :class="[
                'px-3 py-1.5 text-sm rounded-lg font-medium transition-colors',
                trafficInterval === preset.value
                  ? 'bg-primary-600 text-white'
                  : 'bg-surface-tertiary text-text-secondary hover:bg-surface-hover hover:text-text'
              ]">
              {{ preset.label }}
            </button>
          </div>
        </div>

        <p class="text-xs text-text-tertiary mt-3">Min: 10s, Max: 3600s (1h). Default: 60s.</p>
      </div>
    </div>

    <!-- Compliance Summary -->
    <div class="card rounded-xl shadow-sm">
      <div class="px-6 py-4 border-b border-border flex items-center justify-between">
        <div class="flex items-center space-x-3">
          <ClipboardDocumentCheckIcon class="h-5 w-5 text-success-600 dark:text-success-400" />
          <h3 class="text-base font-semibold text-text">Current Compliance Status</h3>
        </div>
        <button @click="fetchData"
          class="inline-flex items-center px-3 py-1.5 card border border-border rounded-lg text-xs font-medium text-text hover:bg-surface-tertiary transition-colors">
          <ArrowPathIcon :class="['h-3.5 w-3.5 mr-1.5', refreshing && 'animate-spin']" />
          Refresh
        </button>
      </div>
      <div class="p-6">
        <div class="grid grid-cols-1 md:grid-cols-4 gap-4">
          <div class="p-4 rounded-lg bg-surface-secondary">
            <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Agents</p>
            <p class="text-2xl font-bold text-text mt-1 tabular-nums">{{ summary.total }}</p>
          </div>
          <div class="p-4 rounded-lg bg-success-50 dark:bg-success-900/10">
            <p class="text-xs font-semibold text-success-700 dark:text-success-300 uppercase tracking-wider">Compliant</p>
            <p class="text-2xl font-bold text-success-600 dark:text-success-400 mt-1 tabular-nums">{{ summary.compliant }}</p>
          </div>
          <div class="p-4 rounded-lg bg-error-50 dark:bg-error-900/10">
            <p class="text-xs font-semibold text-error-700 dark:text-error-300 uppercase tracking-wider">Non-compliant</p>
            <p class="text-2xl font-bold text-error-600 dark:text-error-400 mt-1 tabular-nums">{{ summary.non_compliant }}</p>
          </div>
          <div class="p-4 rounded-lg bg-surface-secondary">
            <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Unknown</p>
            <p class="text-2xl font-bold text-text-secondary mt-1 tabular-nums">{{ summary.unknown }}</p>
          </div>
        </div>

        <!-- Active Policies -->
        <div class="mt-6">
          <h4 class="text-sm font-medium text-text-secondary mb-3">Active Posture Policies</h4>
          <div v-if="policies.length > 0" class="space-y-2">
            <div v-for="policy in policies" :key="policy.id"
              class="flex items-center justify-between p-3 rounded-lg bg-surface-secondary">
              <div class="flex items-center space-x-3">
                <span :class="[
                  'inline-block h-2 w-2 rounded-full',
                  policy.enabled ? 'bg-success-500' : 'bg-surface-tertiary'
                ]"></span>
                <span class="text-sm font-medium text-text">{{ policy.name }}</span>
              </div>
              <div class="flex items-center space-x-3">
                <span :class="actionBadgeClass(policy.action)">{{ policy.action }}</span>
                <span class="text-xs text-text-tertiary">Priority: {{ policy.priority }}</span>
                <span class="text-xs text-text-tertiary">{{ policy.rule_count || 0 }} rules</span>
              </div>
            </div>
          </div>
          <p v-else class="text-sm text-text-secondary italic">
            No posture policies defined. Go to Access Control &gt; Device Posture to create policies.
          </p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import {
  DevicePhoneMobileIcon,
  ArrowsRightLeftIcon,
  ClipboardDocumentCheckIcon,
  ArrowPathIcon,
  ChevronDownIcon,
  ChevronUpIcon
} from '@heroicons/vue/24/outline'
import {
  setPostureInterval as apiSetPostureInterval,
  getComplianceSummary,
  listPolicies,
  type ComplianceSummary, type PosturePolicy
} from '@/services/postureApi'
import { apiRequest } from '@/config/api'

const postureInterval = ref(300)
const trafficInterval = ref(60)
const customPosture = ref(300)
const refreshing = ref(false)
const summary = ref<ComplianceSummary>({ compliant: 0, non_compliant: 0, unknown: 0, total: 0 })
const policies = ref<PosturePolicy[]>([])

const posturePresets = [
  { label: '1 min', value: 60 },
  { label: '2 min', value: 120 },
  { label: '5 min', value: 300 },
  { label: '10 min', value: 600 },
  { label: '30 min', value: 1800 }
]

const trafficPresets = [
  { label: '10s', value: 10 },
  { label: '30s', value: 30 },
  { label: '60s', value: 60 },
  { label: '2 min', value: 120 },
  { label: '5 min', value: 300 }
]

const formatIntervalDisplay = (sec: number) => {
  if (sec >= 3600) return String(sec / 3600)
  if (sec >= 60) return String(sec / 60)
  return String(sec)
}

const postureIntervalUnit = computed(() => {
  if (postureInterval.value >= 3600) return 'hours'
  if (postureInterval.value >= 60) return 'minutes'
  return 'seconds'
})

const trafficIntervalUnit = computed(() => {
  if (trafficInterval.value >= 3600) return 'hours'
  if (trafficInterval.value >= 60) return 'minutes'
  return 'seconds'
})

const actionBadgeClass = (action: string) => {
  const base = 'inline-flex items-center rounded-md px-2 py-0.5 text-xs font-bold ring-1 ring-inset'
  switch (action) {
    case 'warn': return `${base} bg-warning-50 text-warning-700 ring-warning-600/20 dark:bg-warning-900/20 dark:text-warning-300`
    case 'block': return `${base} bg-error-50 text-error-700 ring-error-600/20 dark:bg-error-900/20 dark:text-error-300`
    case 'quarantine': return `${base} bg-primary-50 text-primary-700 ring-primary-600/20 dark:bg-primary-900/20 dark:text-primary-300`
    default: return `${base} bg-surface-tertiary text-text-secondary`
  }
}

const setPostureInterval = async (sec: number) => {
  try {
    await apiSetPostureInterval(sec)
    postureInterval.value = sec
    customPosture.value = sec
  } catch (err: any) {
    console.error('Failed to set posture interval:', err)
  }
}

const setTrafficInterval = async (sec: number) => {
  try {
    await apiRequest('/api/v1/traffic-flows/config/interval', {
      method: 'PUT',
      body: JSON.stringify({ interval_seconds: sec })
    })
    trafficInterval.value = sec
  } catch (err: any) {
    console.error('Failed to set traffic interval:', err)
  }
}

const fetchData = async () => {
  refreshing.value = true
  try {
    const [summaryData, policiesData] = await Promise.all([
      getComplianceSummary(),
      listPolicies()
    ])
    summary.value = summaryData
    policies.value = policiesData
  } catch (err: any) {
    console.error('Failed to load compliance data:', err)
  } finally {
    refreshing.value = false
  }
}

onMounted(fetchData)
</script>

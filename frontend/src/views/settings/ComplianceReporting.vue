<template>
  <div class="set-pane">
    <!-- Header -->
    <div class="pane-h">
      <div class="l">
        <span class="pk">[ OPERATIONS ]</span>
        <h2>Compliance Reporting</h2>
        <p>Configure device posture check intervals, traffic flow collection, and compliance enforcement behavior.</p>
      </div>
    </div>

    <!-- Posture Check Interval -->
    <div class="scard">
      <div class="scard-h">
        <span class="ci"><DevicePhoneMobileIcon /></span>
        <b>Device Posture Check Interval</b>
        <span class="st active" style="margin-left:auto">Active</span>
      </div>
      <div class="scard-b">
        <p class="sub" style="margin-bottom:16px">
          How often agents collect and report device posture data (OS version, firewall status, encryption, antivirus, etc.).
          Changes are pushed to all connected agents immediately and kept for agents that connect later.
        </p>

        <div class="stiles" style="margin-bottom:16px">
          <div class="stile">
            <span class="l">Current Interval</span>
            <div class="v teal">{{ formatIntervalDisplay(postureInterval) }}</div>
            <div class="d">{{ postureIntervalUnit }}</div>
          </div>
        </div>

        <!-- Quick presets -->
        <div class="btnbar" style="margin:0 0 16px 0">
          <button v-for="preset in posturePresets" :key="preset.value" @click="setPostureInterval(preset.value)"
            :class="['btn btn-sm', postureInterval === preset.value ? 'btn-primary' : 'btn-ghost']">
            {{ preset.label }}
          </button>
        </div>

        <!-- Custom interval -->
        <div class="fl" style="display:flex;flex-direction:row;align-items:center;gap:12px;flex-wrap:wrap">
          <label class="fh" style="margin:0">Custom</label>
          <div class="set-stepper">
            <button @click="customPosture = Math.max(30, customPosture - 30)" type="button" class="set-stepper-btn">
              <ChevronDownIcon />
            </button>
            <input v-model.number="customPosture" type="number" min="30" max="86400" class="inp mono set-stepper-inp" />
            <button @click="customPosture = Math.min(86400, customPosture + 30)" type="button" class="set-stepper-btn">
              <ChevronUpIcon />
            </button>
          </div>
          <span class="sub">seconds</span>
          <button @click="setPostureInterval(customPosture)"
            :disabled="customPosture === postureInterval"
            class="btn btn-primary btn-sm">
            Apply
          </button>
        </div>

        <p class="sub" style="margin-top:12px">Min: 30s, Max: 86400s (24h). Default: 300s (5 min).</p>
      </div>
    </div>

    <!-- Traffic Flow Collection Interval -->
    <div class="scard">
      <div class="scard-h">
        <span class="ci"><ArrowsRightLeftIcon /></span>
        <b>Traffic Flow Collection Interval</b>
        <span class="st active" style="margin-left:auto">Active</span>
      </div>
      <div class="scard-b">
        <p class="sub" style="margin-bottom:16px">
          How often agents collect network flow data from conntrack/ss. Flows are aggregated and stored in timeseries tables with automatic retention cleanup.
        </p>

        <div class="stiles" style="margin-bottom:16px">
          <div class="stile">
            <span class="l">Current Interval</span>
            <div class="v teal">{{ formatIntervalDisplay(trafficInterval) }}</div>
            <div class="d">{{ trafficIntervalUnit }}</div>
          </div>
        </div>

        <div class="btnbar" style="margin:0">
          <button v-for="preset in trafficPresets" :key="preset.value" @click="setTrafficInterval(preset.value)"
            :class="['btn btn-sm', trafficInterval === preset.value ? 'btn-primary' : 'btn-ghost']">
            {{ preset.label }}
          </button>
        </div>

        <p class="sub" style="margin-top:12px">Min: 10s, Max: 3600s (1h). Default: 60s.</p>
      </div>
    </div>

    <!-- Compliance Summary -->
    <div class="scard">
      <div class="scard-h">
        <span class="ci"><ClipboardDocumentCheckIcon /></span>
        <b>Current Compliance Status</b>
        <button @click="fetchData" class="btn btn-ghost btn-sm" style="margin-left:auto">
          <ArrowPathIcon :class="['h-3.5 w-3.5', refreshing && 'animate-spin']" style="width:14px;height:14px;margin-right:6px" />
          Refresh
        </button>
      </div>
      <div class="scard-b">
        <div class="stiles">
          <div class="stile">
            <span class="l">Total Agents</span>
            <span class="v">{{ summary.total }}</span>
          </div>
          <div class="stile">
            <span class="l">Compliant</span>
            <span class="v teal">{{ summary.compliant }}</span>
          </div>
          <div class="stile">
            <span class="l">Non-compliant</span>
            <span class="v danger">{{ summary.non_compliant }}</span>
          </div>
          <div class="stile">
            <span class="l">Unknown</span>
            <span class="v">{{ summary.unknown }}</span>
          </div>
        </div>

        <!-- Active Policies -->
        <div style="margin-top:24px">
          <h4 class="fh">Active Posture Policies</h4>
          <div v-if="policies.length > 0" class="set-list">
            <div v-for="policy in policies" :key="policy.id" class="prow">
              <span class="pi">
                <span :class="['inline-block h-2 w-2 rounded-full', policy.enabled ? 'bg-success-500' : 'bg-surface-tertiary']"
                  style="width:8px;height:8px;border-radius:9999px"
                  :style="{ background: policy.enabled ? 'var(--ok-fg)' : 'var(--fg-4)' }"></span>
              </span>
              <div class="pm">
                <b>{{ policy.name }}</b>
                <span>Priority: {{ policy.priority }} &middot; {{ policy.rule_count || 0 }} rules</span>
              </div>
              <span :class="actionBadgeClass(policy.action)" style="margin-left:auto">{{ policy.action }}</span>
            </div>
          </div>
          <p v-else class="sub" style="font-style:italic">
            No posture policies defined. Go to Access Control &gt; Device Posture to create policies.
          </p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { tr } from '@/i18n'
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
  getPostureInterval,
  getComplianceSummary,
  listPolicies,
  type ComplianceSummary, type PosturePolicy
} from '@/services/postureApi'
import { apiRequest } from '@/config/api'
import { useToast } from '@/composables/useToast'

const { showToast } = useToast()
const errText = (e: any) => e?.message || tr('Unknown error')

const postureInterval = ref(300)
const trafficInterval = ref(60)
const customPosture = ref(300)
const refreshing = ref(false)
const summary = ref<ComplianceSummary>({ compliant: 0, non_compliant: 0, unknown: 0, total: 0 })
const policies = ref<PosturePolicy[]>([])

const posturePresets = [
  { label: tr('1 min'), value: 60 },
  { label: tr('2 min'), value: 120 },
  { label: tr('5 min'), value: 300 },
  { label: tr('10 min'), value: 600 },
  { label: tr('30 min'), value: 1800 }
]

const trafficPresets = [
  { label: '10s', value: 10 },
  { label: '30s', value: 30 },
  { label: '60s', value: 60 },
  { label: tr('2 min'), value: 120 },
  { label: tr('5 min'), value: 300 }
]

const formatIntervalDisplay = (sec: number) => {
  if (sec >= 3600) return String(sec / 3600)
  if (sec >= 60) return String(sec / 60)
  return String(sec)
}

const postureIntervalUnit = computed(() => {
  if (postureInterval.value >= 3600) return tr('hours')
  if (postureInterval.value >= 60) return tr('minutes')
  return tr('seconds')
})

const trafficIntervalUnit = computed(() => {
  if (trafficInterval.value >= 3600) return tr('hours')
  if (trafficInterval.value >= 60) return tr('minutes')
  return tr('seconds')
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
    showToast(tr('Failed to set posture interval'), errText(err), 'error')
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
    showToast(tr('Failed to set traffic flow interval'), errText(err), 'error')
  }
}

// The stored intervals, which every agent gets when it connects. Loaded on
// their own so a failure here does not blank the compliance status.
const loadIntervals = async () => {
  try {
    const [postureSec, trafficRes] = await Promise.all([
      getPostureInterval(),
      apiRequest('/api/v1/traffic-flows/config/interval')
    ])
    if (postureSec) {
      postureInterval.value = postureSec
      customPosture.value = postureSec
    }
    if (trafficRes?.interval) trafficInterval.value = trafficRes.interval
  } catch (err: any) {
    console.error('Failed to load collection intervals:', err)
    showToast(tr('Failed to load collection intervals'), errText(err), 'error')
  }
}

const fetchData = async () => {
  refreshing.value = true
  try {
    loadIntervals()
    const [summaryData, policiesData] = await Promise.all([
      getComplianceSummary(),
      listPolicies()
    ])
    summary.value = summaryData
    policies.value = policiesData
  } catch (err: any) {
    console.error('Failed to load compliance data:', err)
    showToast(tr('Failed to load compliance data'), errText(err), 'error')
  } finally {
    refreshing.value = false
  }
}

onMounted(fetchData)
</script>

<style scoped>
.set-stepper {
  display: inline-flex;
  align-items: center;
  border: 1px solid var(--line);
  border-radius: 8px;
  background: var(--surface-2);
  overflow: hidden;
}
.set-stepper-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 6px;
  color: var(--fg-3);
  background: transparent;
  border: none;
  cursor: pointer;
  transition: color 0.15s, background 0.15s;
}
.set-stepper-btn:hover {
  color: var(--fg);
  background: var(--surface-3);
}
.set-stepper-btn :deep(svg) {
  width: 16px;
  height: 16px;
}
.set-stepper-inp {
  width: 76px;
  text-align: center;
  border: none;
  border-left: 1px solid var(--line);
  border-right: 1px solid var(--line);
  border-radius: 0;
  background: transparent;
}
</style>

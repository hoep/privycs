<template>
  <div class="ti-box">
    <div class="ti-h">
      <div class="til">
        <span class="tii"><ShieldExclamationIcon /></span>
        <div>
          <b>External Threat Intelligence</b>
          <small>{{ statusText }}</small>
        </div>
      </div>

      <!-- Loading -->
      <div v-if="isLoading" class="ti-loading">
        <svg class="animate-spin h-4 w-4" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
        </svg>
        Checking...
      </div>

      <!-- Configured: enabled-service badges + settings -->
      <div v-else-if="isConfigured && status" class="ti-right">
        <div class="ti-svcs">
          <span v-for="service in status.enabled_services" :key="service">{{ formatServiceName(service) }}</span>
        </div>
        <span v-if="status.cache_size > 0" class="ti-cache">{{ status.cache_size }} cached</span>
        <router-link to="/settings/threat-intel" class="ti-cog"><Cog6ToothIcon /></router-link>
      </div>

      <!-- Not configured: setup prompt -->
      <div v-else class="ti-right">
        <span class="ti-notcfg">Not Configured</span>
        <router-link to="/settings/threat-intel" class="btn btn-sm btn-primary">
          <Cog6ToothIcon class="h-4 w-4" /> Configure
        </router-link>
      </div>
    </div>

    <!-- Service status row (when configured) -->
    <div v-if="isConfigured && !isLoading && status" class="ti-list">
      <span class="ti-svc">
        <span class="dot" :style="serviceEnabled('abuseipdb') ? '' : 'background:var(--fg-4);box-shadow:none'"></span>
        AbuseIPDB <span :class="serviceEnabled('abuseipdb') ? 'a' : 'off'">{{ serviceEnabled('abuseipdb') ? 'Active' : 'Disabled' }}</span>
      </span>
      <span class="ti-svc">
        <span class="dot" :style="serviceEnabled('greynoise') ? '' : 'background:var(--fg-4);box-shadow:none'"></span>
        GreyNoise <span :class="serviceEnabled('greynoise') ? 'a' : 'off'">{{ serviceEnabled('greynoise') ? 'Active' : 'Disabled' }}</span>
      </span>
      <span class="ti-svc">
        <span class="dot" :style="serviceEnabled('otx') ? '' : 'background:var(--fg-4);box-shadow:none'"></span>
        OTX AlienVault <span :class="serviceEnabled('otx') ? 'a' : 'off'">{{ serviceEnabled('otx') ? 'Active' : 'Disabled' }}</span>
      </span>
    </div>

    <!-- Rate limit warning -->
    <div v-if="hasRateLimitWarning && isConfigured && !isLoading" class="ti-warn">
      <ExclamationTriangleIcon /> Some services have low remaining requests. Consider enabling caching.
    </div>
  </div>
</template>

<script setup lang="ts">
import { tr } from '@/i18n'
import { ref, computed, onMounted } from 'vue'
import {
  ShieldExclamationIcon,
  Cog6ToothIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'
import { useThreatIntel, type ThreatIntelStatus } from '@/composables/useThreatIntel'

const {
  threatIntelConfigured,
  checkThreatIntelStatus,
  threatIntelStatus
} = useThreatIntel()

const isLoading = ref(false)
const status = ref<ThreatIntelStatus | null>(null)

const isConfigured = computed(() => threatIntelConfigured.value)

const statusText = computed(() => {
  if (isLoading.value) return tr('Checking service status...')
  if (!isConfigured.value) return tr('Configure API keys for AbuseIPDB, GreyNoise, OTX')

  const count = status.value?.enabled_services?.length || 0
  if (count === 0) return tr('No services enabled')
  if (count === 1) return tr('1 service active')
  return tr('{0} services active', [count])
})

const hasRateLimitWarning = computed(() => {
  if (!status.value?.rate_limits) return false

  return Object.values(status.value.rate_limits).some(
    (limit: { requests_remaining: number }) => limit.requests_remaining < 10
  )
})

// Check if a specific service is enabled
const serviceEnabled = (service: string): boolean => {
  if (!status.value?.enabled_services) return false
  return status.value.enabled_services.includes(service)
}

// Format service name for display
const formatServiceName = (service: string): string => {
  switch (service) {
    case 'abuseipdb':
      return 'AbuseIPDB'
    case 'greynoise':
      return 'GreyNoise'
    case 'otx':
      return tr('OTX')
    default:
      return service
  }
}

// Load status on mount
onMounted(async () => {
  isLoading.value = true
  try {
    await checkThreatIntelStatus()
    status.value = threatIntelStatus.value
  } catch (error) {
    console.error('[ThreatIntelSummary] Failed to load status:', error)
  } finally {
    isLoading.value = false
  }
})
</script>

<style scoped>
/* ===== External Threat Intelligence (mock: Security Center / Audit .ti-box) ===== */
.ti-box{border:1px solid var(--line);border-radius:16px;background:var(--card);overflow:hidden}
:global(body.light) .ti-box{background:#fff}
.ti-h{display:flex;align-items:center;justify-content:space-between;gap:14px;padding:18px 22px;border-bottom:1px solid var(--line);flex-wrap:wrap}
.ti-h .til{display:flex;align-items:center;gap:13px}
.ti-h .tii{width:38px;height:38px;border-radius:11px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;flex:none}
.ti-h .tii svg{width:20px;height:20px}
.ti-h b{font-size:15px;font-weight:600;display:block;color:var(--fg)}
.ti-h small{font-size:12px;color:var(--fg-4)}
.ti-right{display:flex;align-items:center;gap:12px;flex-wrap:wrap}
.ti-svcs{display:flex;gap:10px;font-family:var(--mono);font-size:12px;color:var(--teal);flex-wrap:wrap}
.ti-cache{font-family:var(--mono);font-size:11px;color:var(--fg-4)}
.ti-cog{display:inline-flex;color:var(--fg-4);transition:color .15s}
.ti-cog:hover{color:var(--teal)}
.ti-cog svg{width:16px;height:16px}
.ti-notcfg{font-family:var(--mono);font-size:11px;font-weight:600;color:var(--fg-3);background:var(--surface-2);border:1px solid var(--line);border-radius:9999px;padding:4px 11px}
.ti-loading{display:inline-flex;align-items:center;gap:8px;font-family:var(--mono);font-size:12px;color:var(--fg-3)}
.ti-list{display:grid;grid-template-columns:repeat(3,1fr);gap:14px;padding:16px 22px}
.ti-svc{display:inline-flex;align-items:center;gap:9px;font-family:var(--mono);font-size:12.5px;color:var(--fg-2)}
.ti-svc .dot{width:7px;height:7px;border-radius:50%;background:var(--ok-fg);box-shadow:0 0 6px var(--ok-fg);flex:none}
.ti-svc .a{color:var(--ok-fg)}
.ti-svc .off{color:var(--fg-4)}
.ti-warn{display:flex;align-items:center;gap:7px;padding:13px 22px;border-top:1px solid var(--line);font-size:12px;color:var(--warn-fg)}
.ti-warn svg{width:15px;height:15px;flex:none}
@media(max-width:680px){.ti-list{grid-template-columns:1fr}}
</style>

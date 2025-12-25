<template>
  <Popover v-slot="{ open }" class="relative inline-block">
    <PopoverButton
      ref="buttonRef"
      class="inline-flex items-center space-x-1 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-1 dark:focus:ring-offset-gray-900 rounded"
      @click="handleClickWithPosition"
    >
      <!-- IP Address Display -->
      <span class="font-mono text-sm text-gray-900 dark:text-white hover:text-primary-600 dark:hover:text-primary-400 cursor-pointer">
        {{ ip }}
      </span>

      <!-- Risk Badge (if data is loaded) -->
      <span
        v-if="threatData && !isLoading"
        :class="[
          'inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium',
          getRiskLevelClass(threatData.risk_level)
        ]"
      >
        <component :is="getRiskIcon(threatData.risk_level)" class="h-3 w-3 mr-0.5" />
        {{ threatData.risk_score }}%
      </span>

      <!-- Loading Spinner -->
      <span v-if="isLoading" class="inline-flex items-center">
        <svg class="animate-spin h-3 w-3 text-gray-500" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
        </svg>
      </span>

      <!-- Chevron indicator -->
      <ChevronDownIcon
        :class="[
          'h-3 w-3 text-gray-400 transition-transform',
          open ? 'rotate-180' : ''
        ]"
      />
    </PopoverButton>

    <transition
      enter-active-class="transition duration-200 ease-out"
      enter-from-class="translate-y-1 opacity-0"
      enter-to-class="translate-y-0 opacity-100"
      leave-active-class="transition duration-150 ease-in"
      leave-from-class="translate-y-0 opacity-100"
      leave-to-class="translate-y-1 opacity-0"
    >
      <PopoverPanel
        v-slot="{ close }"
        class="fixed z-[9999] w-96 max-h-[80vh] overflow-y-auto"
        :style="popoverStyle"
      >
        <div class="overflow-hidden rounded-xl bg-white dark:bg-gray-800 shadow-xl ring-1 ring-black/5 dark:ring-white/10">
          <!-- Header with Risk Score -->
          <div :class="[
            'px-4 py-3 border-b',
            getRiskHeaderClass(threatData?.risk_level)
          ]">
            <div class="flex items-center justify-between">
              <div>
                <h3 class="text-sm font-semibold text-gray-900 dark:text-white flex items-center">
                  <ShieldExclamationIcon class="h-4 w-4 mr-1.5" />
                  Threat Intelligence
                </h3>
                <p class="text-xs text-gray-500 dark:text-gray-400 mt-0.5 font-mono">{{ ip }}</p>
              </div>
              <div v-if="threatData" class="text-right">
                <div :class="[
                  'inline-flex items-center px-2 py-1 rounded-lg text-sm font-bold',
                  getRiskLevelClass(threatData.risk_level)
                ]">
                  {{ threatData.risk_score }}%
                </div>
                <div class="text-xs text-gray-500 dark:text-gray-400 mt-0.5">
                  {{ getRiskLevelLabel(threatData.risk_level) }}
                </div>
              </div>
            </div>
          </div>

          <!-- Loading State -->
          <div v-if="isLoading" class="p-6 flex flex-col items-center justify-center">
            <svg class="animate-spin h-8 w-8 text-primary-500 mb-3" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
              <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
              <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
            </svg>
            <span class="text-sm text-gray-500 dark:text-gray-400">Querying threat intelligence...</span>
          </div>

          <!-- Error State -->
          <div v-else-if="error" class="p-6">
            <div class="flex items-center text-error-600 dark:text-error-400 mb-2">
              <ExclamationCircleIcon class="h-5 w-5 mr-2" />
              <span class="text-sm font-medium">Lookup Failed</span>
            </div>
            <p class="text-xs text-gray-500 dark:text-gray-400">{{ error }}</p>
          </div>

          <!-- Not Configured State -->
          <div v-else-if="!isConfigured" class="p-6">
            <div class="flex items-center text-warning-600 dark:text-warning-400 mb-2">
              <InformationCircleIcon class="h-5 w-5 mr-2" />
              <span class="text-sm font-medium">Not Configured</span>
            </div>
            <p class="text-xs text-gray-500 dark:text-gray-400">
              Threat intelligence services are not configured. Go to Settings to add API keys.
            </p>
          </div>

          <!-- Threat Data Content -->
          <div v-else-if="threatData" class="p-4 space-y-4">
            <!-- Quick Facts Summary -->
            <div class="grid grid-cols-3 gap-2">
              <!-- AbuseIPDB Quick Stat -->
              <div v-if="threatData.abuseipdb" class="text-center p-2 rounded-lg bg-gray-50 dark:bg-gray-900/50">
                <div :class="[
                  'text-lg font-bold',
                  getAbuseConfidenceTextClass(threatData.abuseipdb.abuse_confidence_score)
                ]">
                  {{ threatData.abuseipdb.abuse_confidence_score ?? 0 }}%
                </div>
                <div class="text-xs text-gray-500 dark:text-gray-400">Abuse Score</div>
              </div>
              <div v-else-if="threatData.abuseipdb_queried" class="text-center p-2 rounded-lg bg-gray-50 dark:bg-gray-900/50">
                <div class="text-lg font-bold text-gray-400">-</div>
                <div class="text-xs text-gray-500 dark:text-gray-400">Abuse Score</div>
              </div>

              <!-- Reports Quick Stat -->
              <div v-if="threatData.abuseipdb" class="text-center p-2 rounded-lg bg-gray-50 dark:bg-gray-900/50">
                <div class="text-lg font-bold text-gray-900 dark:text-white">
                  {{ threatData.abuseipdb.total_reports ?? 0 }}
                </div>
                <div class="text-xs text-gray-500 dark:text-gray-400">Reports</div>
              </div>
              <div v-else-if="threatData.abuseipdb_queried" class="text-center p-2 rounded-lg bg-gray-50 dark:bg-gray-900/50">
                <div class="text-lg font-bold text-gray-400">-</div>
                <div class="text-xs text-gray-500 dark:text-gray-400">Reports</div>
              </div>

              <!-- OTX Pulses Quick Stat -->
              <div v-if="threatData.otx" class="text-center p-2 rounded-lg bg-gray-50 dark:bg-gray-900/50">
                <div :class="[
                  'text-lg font-bold',
                  (threatData.otx.pulse_count ?? 0) > 0 ? 'text-error-600 dark:text-error-400' : 'text-success-600 dark:text-success-400'
                ]">
                  {{ threatData.otx.pulse_count ?? 0 }}
                </div>
                <div class="text-xs text-gray-500 dark:text-gray-400">Threat Feeds</div>
              </div>
              <div v-else-if="threatData.otx_queried" class="text-center p-2 rounded-lg bg-gray-50 dark:bg-gray-900/50">
                <div class="text-lg font-bold text-gray-400">-</div>
                <div class="text-xs text-gray-500 dark:text-gray-400">Threat Feeds</div>
              </div>
            </div>

            <!-- Threat Summary Text -->
            <div v-if="threatData.threat_summary" class="bg-gray-50 dark:bg-gray-900/50 rounded-lg p-3">
              <p class="text-sm text-gray-700 dark:text-gray-300 break-words whitespace-normal">{{ threatData.threat_summary }}</p>
            </div>

            <!-- Service Results -->
            <div class="space-y-3">
              <!-- AbuseIPDB -->
              <div v-if="threatData.abuseipdb_queried" class="border border-gray-200 dark:border-gray-700 rounded-lg overflow-hidden">
                <div class="flex items-center justify-between px-3 py-2 bg-gray-50 dark:bg-gray-900/50">
                  <div class="flex items-center space-x-2">
                    <div class="w-2 h-2 rounded-full" :class="threatData.abuseipdb ? 'bg-success-500' : 'bg-gray-400'"></div>
                    <span class="text-xs font-semibold text-gray-700 dark:text-gray-300">AbuseIPDB</span>
                  </div>
                  <span v-if="threatData.abuseipdb" :class="[
                    'text-xs font-bold px-1.5 py-0.5 rounded',
                    getAbuseConfidenceClass(threatData.abuseipdb.abuse_confidence_score ?? 0)
                  ]">
                    {{ threatData.abuseipdb.abuse_confidence_score ?? 0 }}% abuse
                  </span>
                </div>
                <div v-if="threatData.abuseipdb" class="px-3 py-2 text-xs space-y-1">
                  <div class="flex justify-between">
                    <span class="text-gray-500 dark:text-gray-400">Reports</span>
                    <span class="font-medium text-gray-900 dark:text-white">{{ threatData.abuseipdb.total_reports ?? 0 }}</span>
                  </div>
                  <div class="flex justify-between">
                    <span class="text-gray-500 dark:text-gray-400">Reporters</span>
                    <span class="font-medium text-gray-900 dark:text-white">{{ threatData.abuseipdb.num_distinct_users ?? 0 }}</span>
                  </div>
                  <div class="flex justify-between">
                    <span class="text-gray-500 dark:text-gray-400">ISP</span>
                    <span class="font-medium text-gray-900 dark:text-white truncate max-w-[180px]">{{ threatData.abuseipdb.isp || 'Unknown' }}</span>
                  </div>
                  <div class="flex justify-between">
                    <span class="text-gray-500 dark:text-gray-400">Location</span>
                    <span class="font-medium text-gray-900 dark:text-white">{{ threatData.abuseipdb.country_name || 'Unknown' }}</span>
                  </div>
                </div>
                <div v-else class="px-3 py-2 text-xs text-gray-500 dark:text-gray-400 italic">
                  No data available
                </div>
              </div>

              <!-- GreyNoise -->
              <div v-if="threatData.greynoise_queried" class="border border-gray-200 dark:border-gray-700 rounded-lg overflow-hidden">
                <div class="flex items-center justify-between px-3 py-2 bg-gray-50 dark:bg-gray-900/50">
                  <div class="flex items-center space-x-2">
                    <div class="w-2 h-2 rounded-full" :class="threatData.greynoise ? 'bg-success-500' : 'bg-gray-400'"></div>
                    <span class="text-xs font-semibold text-gray-700 dark:text-gray-300">GreyNoise</span>
                  </div>
                  <span v-if="threatData.greynoise" :class="[
                    'text-xs font-bold px-1.5 py-0.5 rounded',
                    getGreyNoiseClassificationClass(threatData.greynoise.classification)
                  ]">
                    {{ threatData.greynoise.classification }}
                  </span>
                </div>
                <div v-if="threatData.greynoise" class="px-3 py-2 text-xs space-y-1">
                  <div class="flex justify-between">
                    <span class="text-gray-500 dark:text-gray-400">Internet Noise</span>
                    <span class="font-medium" :class="threatData.greynoise.noise ? 'text-warning-600' : 'text-success-600'">
                      {{ threatData.greynoise.noise ? 'Yes' : 'No' }}
                    </span>
                  </div>
                  <div class="flex justify-between">
                    <span class="text-gray-500 dark:text-gray-400">Known Good (RIOT)</span>
                    <span class="font-medium" :class="threatData.greynoise.riot ? 'text-success-600' : 'text-gray-600'">
                      {{ threatData.greynoise.riot ? 'Yes' : 'No' }}
                    </span>
                  </div>
                  <div v-if="threatData.greynoise.name" class="flex justify-between">
                    <span class="text-gray-500 dark:text-gray-400">Actor</span>
                    <span class="font-medium text-gray-900 dark:text-white">{{ threatData.greynoise.name }}</span>
                  </div>
                  <div v-if="threatData.greynoise.last_seen" class="flex justify-between">
                    <span class="text-gray-500 dark:text-gray-400">Last Seen</span>
                    <span class="font-medium text-gray-900 dark:text-white">{{ formatDate(threatData.greynoise.last_seen) }}</span>
                  </div>
                </div>
                <div v-else class="px-3 py-2 text-xs text-gray-500 dark:text-gray-400 italic">
                  No data available
                </div>
              </div>

              <!-- OTX AlienVault -->
              <div v-if="threatData.otx_queried" class="border border-gray-200 dark:border-gray-700 rounded-lg overflow-hidden">
                <div class="flex items-center justify-between px-3 py-2 bg-gray-50 dark:bg-gray-900/50">
                  <div class="flex items-center space-x-2">
                    <div class="w-2 h-2 rounded-full" :class="threatData.otx ? 'bg-success-500' : 'bg-gray-400'"></div>
                    <span class="text-xs font-semibold text-gray-700 dark:text-gray-300">OTX AlienVault</span>
                  </div>
                  <span v-if="threatData.otx" :class="[
                    'text-xs font-bold px-1.5 py-0.5 rounded',
                    (threatData.otx.pulse_count ?? 0) > 0
                      ? 'bg-error-100 text-error-800 dark:bg-error-900/30 dark:text-error-400'
                      : 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-400'
                  ]">
                    {{ threatData.otx.pulse_count ?? 0 }} pulses
                  </span>
                </div>
                <div v-if="threatData.otx" class="px-3 py-2 text-xs space-y-1">
                  <div class="flex justify-between">
                    <span class="text-gray-500 dark:text-gray-400">Threat Pulses</span>
                    <span class="font-medium" :class="(threatData.otx.pulse_count ?? 0) > 0 ? 'text-error-600' : 'text-success-600'">
                      {{ threatData.otx.pulse_count ?? 0 }}
                    </span>
                  </div>
                  <div class="flex justify-between">
                    <span class="text-gray-500 dark:text-gray-400">Reputation</span>
                    <span class="font-medium text-gray-900 dark:text-white">{{ threatData.otx.reputation ?? 0 }}</span>
                  </div>
                  <div class="flex justify-between">
                    <span class="text-gray-500 dark:text-gray-400">ASN</span>
                    <span class="font-medium text-gray-900 dark:text-white">{{ threatData.otx.asn || 'Unknown' }}</span>
                  </div>
                  <div v-if="threatData.otx.malware_families?.length" class="mt-2">
                    <span class="text-gray-500 dark:text-gray-400 block mb-1">Malware Families</span>
                    <div class="flex flex-wrap gap-1">
                      <span
                        v-for="malware in threatData.otx.malware_families.slice(0, 5)"
                        :key="malware"
                        class="px-1.5 py-0.5 bg-error-100 dark:bg-error-900/30 text-error-800 dark:text-error-400 rounded text-xs"
                      >
                        {{ malware }}
                      </span>
                    </div>
                  </div>
                </div>
                <div v-else class="px-3 py-2 text-xs text-gray-500 dark:text-gray-400 italic">
                  No data available
                </div>
              </div>
            </div>

            <!-- Cache Info Footer -->
            <div class="flex items-center justify-between pt-3 border-t border-gray-200 dark:border-gray-700 text-xs text-gray-500 dark:text-gray-400">
              <span v-if="threatData.cached" class="flex items-center">
                <ClockIcon class="h-3 w-3 mr-1" />
                Cached data
              </span>
              <span v-else class="flex items-center">
                <ArrowPathIcon class="h-3 w-3 mr-1" />
                Fresh lookup
              </span>
              <span>{{ formatDate(threatData.queried_at) }}</span>
            </div>
          </div>
        </div>
      </PopoverPanel>
    </transition>
  </Popover>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, reactive } from 'vue'
import { Popover, PopoverButton, PopoverPanel } from '@headlessui/vue'
import {
  ChevronDownIcon,
  ShieldExclamationIcon,
  ExclamationCircleIcon,
  ExclamationTriangleIcon,
  InformationCircleIcon,
  CheckCircleIcon,
  ClockIcon,
  ArrowPathIcon
} from '@heroicons/vue/24/outline'
import { useThreatIntel, type ThreatIntelResult } from '@/composables/useThreatIntel'

const props = defineProps<{
  ip: string
  autoLoad?: boolean
}>()

const {
  threatIntelConfigured,
  lookupIP,
  checkThreatIntelStatus,
  getRiskLevelClass,
  getRiskLevelLabel
} = useThreatIntel()

const threatData = ref<ThreatIntelResult | null>(null)
const isLoading = ref(false)
const error = ref<string | null>(null)
const isConfigured = computed(() => threatIntelConfigured.value)
const hasLoaded = ref(false)

// Popover positioning for fixed placement (escapes overflow:hidden)
const buttonRef = ref<HTMLElement | null>(null)
const popoverPosition = reactive({ top: 0, left: 0 })

const popoverStyle = computed(() => ({
  top: `${popoverPosition.top}px`,
  left: `${popoverPosition.left}px`,
}))

const updatePopoverPosition = () => {
  if (!buttonRef.value) return
  const rect = buttonRef.value.getBoundingClientRect()
  const popoverWidth = 384 // w-96 = 24rem = 384px
  const popoverMaxHeight = window.innerHeight * 0.8 // max-h-[80vh]

  // Calculate left position (keep within viewport)
  let left = rect.left
  if (left + popoverWidth > window.innerWidth - 16) {
    left = window.innerWidth - popoverWidth - 16
  }
  if (left < 16) left = 16

  // Calculate top position (below button, or above if not enough space)
  let top = rect.bottom + 8
  if (top + popoverMaxHeight > window.innerHeight - 16) {
    // Try above the button
    top = rect.top - popoverMaxHeight - 8
    if (top < 16) {
      // Not enough space above either, just position at top
      top = 16
    }
  }

  popoverPosition.top = top
  popoverPosition.left = left
}

// Load threat data for the IP
const loadThreatData = async () => {
  if (isLoading.value || hasLoaded.value) return

  isLoading.value = true
  error.value = null

  try {
    // Check if service is configured first
    await checkThreatIntelStatus()

    if (!threatIntelConfigured.value) {
      return
    }

    const result = await lookupIP(props.ip)
    if (result) {
      threatData.value = result
    }
  } catch (e) {
    error.value = String(e)
  } finally {
    isLoading.value = false
    hasLoaded.value = true
  }
}

// Handle click on popover button - updates position and loads data
const handleClickWithPosition = (event: MouseEvent) => {
  // Get the button element from the event target
  const button = (event.currentTarget as HTMLElement)
  if (button) {
    buttonRef.value = button
  }
  // Update position for fixed popover
  updatePopoverPosition()
  // Load data if not already loaded
  if (!hasLoaded.value) {
    loadThreatData()
  }
}

// Auto-load on mount if enabled
onMounted(() => {
  if (props.autoLoad) {
    loadThreatData()
  }
})

// Helper functions
const getRiskIcon = (riskLevel: string) => {
  switch (riskLevel) {
    case 'critical':
    case 'high':
      return ExclamationTriangleIcon
    case 'medium':
      return ExclamationCircleIcon
    case 'low':
      return CheckCircleIcon
    default:
      return InformationCircleIcon
  }
}

const getRiskHeaderClass = (riskLevel: string | undefined) => {
  switch (riskLevel) {
    case 'critical':
      return 'bg-error-50 dark:bg-error-900/30 border-error-200 dark:border-error-800/30'
    case 'high':
      return 'bg-warning-50 dark:bg-warning-900/30 border-warning-200 dark:border-warning-800/30'
    case 'medium':
      return 'bg-warning-50 dark:bg-warning-900/30 border-warning-200 dark:border-warning-800/30'
    case 'low':
      return 'bg-success-50 dark:bg-success-900/30 border-success-200 dark:border-success-800/30'
    default:
      return 'bg-gray-50 dark:bg-gray-900/50 border-gray-200 dark:border-gray-700'
  }
}

const getAbuseConfidenceClass = (score: number) => {
  if (score >= 80) return 'bg-error-100 text-error-800 dark:bg-error-900/30 dark:text-error-400'
  if (score >= 50) return 'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-400'
  if (score >= 25) return 'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-400'
  return 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-400'
}

const getAbuseConfidenceTextClass = (score: number | undefined) => {
  const s = score ?? 0
  if (s >= 80) return 'text-error-600 dark:text-error-400'
  if (s >= 50) return 'text-warning-600 dark:text-warning-400'
  if (s >= 25) return 'text-warning-600 dark:text-warning-400'
  return 'text-success-600 dark:text-success-400'
}

const getGreyNoiseClassificationClass = (classification: string) => {
  switch (classification) {
    case 'malicious':
      return 'bg-error-100 text-error-800 dark:bg-error-900/30 dark:text-error-400'
    case 'unknown':
      return 'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-400'
    case 'benign':
      return 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-400'
    default:
      return 'bg-gray-100 text-gray-800 dark:bg-gray-900/30 dark:text-gray-400'
  }
}

const formatDate = (dateStr: string | undefined) => {
  if (!dateStr) return 'N/A'
  try {
    const date = new Date(dateStr)
    return date.toLocaleString()
  } catch {
    return dateStr
  }
}
</script>

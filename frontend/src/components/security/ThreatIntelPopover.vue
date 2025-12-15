<template>
  <Popover v-slot="{ open }" class="relative inline-block">
    <PopoverButton
      class="inline-flex items-center space-x-1 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-1 dark:focus:ring-offset-gray-900 rounded"
      @click="handleClick"
    >
      <!-- IP Address Display -->
      <span class="font-mono text-sm text-gray-900 dark:text-white hover:text-blue-600 dark:hover:text-blue-400 cursor-pointer">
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
      <PopoverPanel class="absolute left-0 z-50 mt-2 w-96 origin-top-left">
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
            <svg class="animate-spin h-8 w-8 text-blue-500 mb-3" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
              <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
              <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
            </svg>
            <span class="text-sm text-gray-500 dark:text-gray-400">Querying threat intelligence...</span>
          </div>

          <!-- Error State -->
          <div v-else-if="error" class="p-6">
            <div class="flex items-center text-red-600 dark:text-red-400 mb-2">
              <ExclamationCircleIcon class="h-5 w-5 mr-2" />
              <span class="text-sm font-medium">Lookup Failed</span>
            </div>
            <p class="text-xs text-gray-500 dark:text-gray-400">{{ error }}</p>
          </div>

          <!-- Not Configured State -->
          <div v-else-if="!isConfigured" class="p-6">
            <div class="flex items-center text-yellow-600 dark:text-yellow-400 mb-2">
              <InformationCircleIcon class="h-5 w-5 mr-2" />
              <span class="text-sm font-medium">Not Configured</span>
            </div>
            <p class="text-xs text-gray-500 dark:text-gray-400">
              Threat intelligence services are not configured. Go to Settings to add API keys.
            </p>
          </div>

          <!-- Threat Data Content -->
          <div v-else-if="threatData" class="p-4 space-y-4">
            <!-- Threat Summary -->
            <div v-if="threatData.threat_summary" class="bg-gray-50 dark:bg-gray-900/50 rounded-lg p-3">
              <p class="text-sm text-gray-700 dark:text-gray-300">{{ threatData.threat_summary }}</p>
            </div>

            <!-- Service Results -->
            <div class="space-y-3">
              <!-- AbuseIPDB -->
              <div v-if="threatData.abuseipdb_queried" class="border border-gray-200 dark:border-gray-700 rounded-lg overflow-hidden">
                <div class="flex items-center justify-between px-3 py-2 bg-gray-50 dark:bg-gray-900/50">
                  <div class="flex items-center space-x-2">
                    <div class="w-2 h-2 rounded-full" :class="threatData.abuseipdb ? 'bg-green-500' : 'bg-gray-400'"></div>
                    <span class="text-xs font-semibold text-gray-700 dark:text-gray-300">AbuseIPDB</span>
                  </div>
                  <span v-if="threatData.abuseipdb" :class="[
                    'text-xs font-bold px-1.5 py-0.5 rounded',
                    getAbuseConfidenceClass(threatData.abuseipdb.abuse_confidence_score)
                  ]">
                    {{ threatData.abuseipdb.abuse_confidence_score }}% abuse
                  </span>
                </div>
                <div v-if="threatData.abuseipdb" class="px-3 py-2 text-xs space-y-1">
                  <div class="flex justify-between">
                    <span class="text-gray-500 dark:text-gray-400">Reports</span>
                    <span class="font-medium text-gray-900 dark:text-white">{{ threatData.abuseipdb.total_reports }}</span>
                  </div>
                  <div class="flex justify-between">
                    <span class="text-gray-500 dark:text-gray-400">Reporters</span>
                    <span class="font-medium text-gray-900 dark:text-white">{{ threatData.abuseipdb.num_distinct_users }}</span>
                  </div>
                  <div v-if="threatData.abuseipdb.isp" class="flex justify-between">
                    <span class="text-gray-500 dark:text-gray-400">ISP</span>
                    <span class="font-medium text-gray-900 dark:text-white truncate max-w-[180px]">{{ threatData.abuseipdb.isp }}</span>
                  </div>
                  <div v-if="threatData.abuseipdb.country_name" class="flex justify-between">
                    <span class="text-gray-500 dark:text-gray-400">Country</span>
                    <span class="font-medium text-gray-900 dark:text-white">{{ threatData.abuseipdb.country_name }}</span>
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
                    <div class="w-2 h-2 rounded-full" :class="threatData.greynoise ? 'bg-green-500' : 'bg-gray-400'"></div>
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
                    <span class="font-medium" :class="threatData.greynoise.noise ? 'text-yellow-600' : 'text-green-600'">
                      {{ threatData.greynoise.noise ? 'Yes' : 'No' }}
                    </span>
                  </div>
                  <div class="flex justify-between">
                    <span class="text-gray-500 dark:text-gray-400">Known Good (RIOT)</span>
                    <span class="font-medium" :class="threatData.greynoise.riot ? 'text-green-600' : 'text-gray-600'">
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
                    <div class="w-2 h-2 rounded-full" :class="threatData.otx ? 'bg-green-500' : 'bg-gray-400'"></div>
                    <span class="text-xs font-semibold text-gray-700 dark:text-gray-300">OTX AlienVault</span>
                  </div>
                  <span v-if="threatData.otx && threatData.otx.pulse_count > 0" class="text-xs font-bold px-1.5 py-0.5 rounded bg-red-100 text-red-800 dark:bg-red-900/30 dark:text-red-400">
                    {{ threatData.otx.pulse_count }} pulses
                  </span>
                </div>
                <div v-if="threatData.otx" class="px-3 py-2 text-xs space-y-1">
                  <div class="flex justify-between">
                    <span class="text-gray-500 dark:text-gray-400">Threat Pulses</span>
                    <span class="font-medium" :class="threatData.otx.pulse_count > 0 ? 'text-red-600' : 'text-green-600'">
                      {{ threatData.otx.pulse_count }}
                    </span>
                  </div>
                  <div v-if="threatData.otx.reputation !== undefined" class="flex justify-between">
                    <span class="text-gray-500 dark:text-gray-400">Reputation</span>
                    <span class="font-medium text-gray-900 dark:text-white">{{ threatData.otx.reputation }}</span>
                  </div>
                  <div v-if="threatData.otx.asn" class="flex justify-between">
                    <span class="text-gray-500 dark:text-gray-400">ASN</span>
                    <span class="font-medium text-gray-900 dark:text-white">{{ threatData.otx.asn }}</span>
                  </div>
                  <div v-if="threatData.otx.malware_families?.length" class="mt-2">
                    <span class="text-gray-500 dark:text-gray-400 block mb-1">Malware Families</span>
                    <div class="flex flex-wrap gap-1">
                      <span
                        v-for="malware in threatData.otx.malware_families.slice(0, 5)"
                        :key="malware"
                        class="px-1.5 py-0.5 bg-red-100 dark:bg-red-900/30 text-red-800 dark:text-red-400 rounded text-xs"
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
import { ref, computed, onMounted } from 'vue'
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

// Handle click on popover button
const handleClick = () => {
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
      return 'bg-red-50 dark:bg-red-900/30 border-red-200 dark:border-red-800/30'
    case 'high':
      return 'bg-orange-50 dark:bg-orange-900/30 border-orange-200 dark:border-orange-800/30'
    case 'medium':
      return 'bg-yellow-50 dark:bg-yellow-900/30 border-yellow-200 dark:border-yellow-800/30'
    case 'low':
      return 'bg-green-50 dark:bg-green-900/30 border-green-200 dark:border-green-800/30'
    default:
      return 'bg-gray-50 dark:bg-gray-900/50 border-gray-200 dark:border-gray-700'
  }
}

const getAbuseConfidenceClass = (score: number) => {
  if (score >= 80) return 'bg-red-100 text-red-800 dark:bg-red-900/30 dark:text-red-400'
  if (score >= 50) return 'bg-orange-100 text-orange-800 dark:bg-orange-900/30 dark:text-orange-400'
  if (score >= 25) return 'bg-yellow-100 text-yellow-800 dark:bg-yellow-900/30 dark:text-yellow-400'
  return 'bg-green-100 text-green-800 dark:bg-green-900/30 dark:text-green-400'
}

const getGreyNoiseClassificationClass = (classification: string) => {
  switch (classification) {
    case 'malicious':
      return 'bg-red-100 text-red-800 dark:bg-red-900/30 dark:text-red-400'
    case 'unknown':
      return 'bg-yellow-100 text-yellow-800 dark:bg-yellow-900/30 dark:text-yellow-400'
    case 'benign':
      return 'bg-green-100 text-green-800 dark:bg-green-900/30 dark:text-green-400'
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

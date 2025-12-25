<template>
  <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 overflow-hidden hover:shadow-md transition-shadow">
    <!-- Card Header -->
    <div class="px-6 py-4 border-b border-gray-200 dark:border-gray-700 bg-gradient-to-r from-secondary-50 to-primary-50 dark:from-secondary-900/20 dark:to-primary-900/20">
      <div class="flex items-center justify-between">
        <div class="flex items-center space-x-3">
          <div class="flex-shrink-0">
            <div class="w-10 h-10 bg-secondary-600 dark:bg-secondary-500 rounded-lg flex items-center justify-center">
              <GlobeAltIcon class="w-6 h-6 text-white" />
            </div>
          </div>
          <div>
            <h3 class="text-lg font-semibold text-gray-900 dark:text-white">
              {{ provider.provider_name }}
            </h3>
            <div class="flex items-center gap-2 mt-1">
              <span class="text-lg">{{ getCountryFlag(provider.country_code) }}</span>
              <span class="text-sm text-gray-600 dark:text-gray-400">{{ provider.country_code }}</span>
            </div>
          </div>
        </div>
        <div>
          <span class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset" :class="getStatusBadgeClass(provider.status)">
            {{ provider.status }}
          </span>
        </div>
      </div>
    </div>

    <!-- Card Body -->
    <div class="px-6 py-4">
      <dl class="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <!-- Endpoint -->
        <div>
          <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Endpoint</dt>
          <dd class="mt-1 text-sm text-gray-900 dark:text-white font-mono">{{ provider.endpoint }}</dd>
        </div>

        <!-- Public Key -->
        <div>
          <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Public Key</dt>
          <dd class="mt-1 text-sm text-gray-900 dark:text-white font-mono truncate" :title="provider.public_key">
            {{ truncateKey(provider.public_key) }}
          </dd>
        </div>

        <!-- Latency -->
        <div>
          <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Latency</dt>
          <dd class="mt-1">
            <span v-if="provider.latency_ms" class="inline-flex items-center gap-x-1.5">
              <div class="flex-none rounded-full p-1" :class="getLatencyIndicatorClass(provider.latency_ms)">
                <div class="h-1.5 w-1.5 rounded-full bg-current"></div>
              </div>
              <span class="text-sm font-medium" :class="getLatencyColor(provider.latency_ms)">
                {{ provider.latency_ms }}ms
              </span>
            </span>
            <span v-else class="text-sm text-gray-400">Not measured</span>
          </dd>
        </div>

        <!-- Health Status -->
        <div>
          <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Health Status</dt>
          <dd class="mt-1">
            <span v-if="provider.health_status" class="inline-flex items-center gap-x-1.5">
              <div class="flex-none rounded-full p-1" :class="getHealthColor(provider.health_status)">
                <div class="h-1.5 w-1.5 rounded-full bg-current"></div>
              </div>
              <span class="text-sm font-medium text-gray-900 dark:text-white capitalize">
                {{ provider.health_status }}
              </span>
            </span>
            <span v-else class="text-sm text-gray-400">Unknown</span>
          </dd>
        </div>

        <!-- Last Health Check -->
        <div class="sm:col-span-2">
          <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Last Health Check</dt>
          <dd class="mt-1 text-sm text-gray-900 dark:text-white">
            <span v-if="provider.last_health_check">
              {{ formatTimestamp(provider.last_health_check) }}
            </span>
            <span v-else class="text-gray-400">Never checked</span>
          </dd>
        </div>

        <!-- Allowed IPs -->
        <div v-if="provider.allowed_ips && provider.allowed_ips.length > 0" class="sm:col-span-2">
          <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Allowed IPs</dt>
          <dd class="mt-1">
            <div class="flex flex-wrap gap-2">
              <span
                v-for="(ip, index) in provider.allowed_ips"
                :key="index"
                class="inline-flex items-center rounded-md bg-gray-100 dark:bg-gray-700 px-2 py-1 text-xs font-medium text-gray-700 dark:text-gray-300"
              >
                {{ ip }}
              </span>
            </div>
          </dd>
        </div>
      </dl>
    </div>

    <!-- Card Footer - Actions -->
    <div class="px-6 py-4 bg-gray-50 dark:bg-gray-900/50 border-t border-gray-200 dark:border-gray-700">
      <div class="flex items-center justify-between gap-3">
        <div class="flex items-center gap-2">
          <button
            @click="$emit('activate', provider)"
            :disabled="provider.status === 'active'"
            class="inline-flex items-center gap-x-1.5 rounded-md bg-success-600 px-3 py-2 text-sm font-semibold text-white hover:bg-success-500 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
          >
            <PlayIcon class="h-4 w-4" />
            Activate
          </button>
          <button
            @click="$emit('health-check', provider)"
            class="inline-flex items-center gap-x-1.5 rounded-md bg-info-600 px-3 py-2 text-sm font-semibold text-white hover:bg-info-500 transition-colors"
          >
            <HeartIcon class="h-4 w-4" />
            Health Check
          </button>
        </div>
        <button
          @click="confirmDelete"
          class="inline-flex items-center gap-x-1.5 rounded-md bg-error-600 px-3 py-2 text-sm font-semibold text-white hover:bg-error-500 transition-colors"
        >
          <TrashIcon class="h-4 w-4" />
          Delete
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import {
  GlobeAltIcon,
  HeartIcon,
  PlayIcon,
  TrashIcon
} from '@heroicons/vue/24/outline'

const props = defineProps({
  provider: {
    type: Object,
    required: true
  }
})

const emit = defineEmits(['activate', 'health-check', 'delete'])

const confirmDelete = () => {
  if (confirm(`Are you sure you want to delete provider "${props.provider.provider_name}"?`)) {
    emit('delete', props.provider)
  }
}

const getCountryFlag = (countryCode) => {
  if (!countryCode || countryCode.length !== 2) return '🌐'
  const codePoints = countryCode
    .toUpperCase()
    .split('')
    .map(char => 127397 + char.charCodeAt(0))
  return String.fromCodePoint(...codePoints)
}

const truncateKey = (key) => {
  if (!key) return 'N/A'
  if (key.length <= 20) return key
  return `${key.substring(0, 10)}...${key.substring(key.length - 10)}`
}

const getLatencyColor = (latency) => {
  if (latency < 50) return 'text-success-600 dark:text-success-400'
  if (latency < 100) return 'text-warning-600 dark:text-warning-400'
  return 'text-error-600 dark:text-error-400'
}

const getLatencyIndicatorClass = (latency) => {
  if (latency < 50) return 'text-success-400 bg-success-400/10'
  if (latency < 100) return 'text-warning-400 bg-warning-400/10'
  return 'text-error-400 bg-error-400/10'
}

const getHealthColor = (healthStatus) => {
  if (healthStatus === 'healthy') return 'text-success-400 bg-success-400/10'
  if (healthStatus === 'degraded') return 'text-warning-400 bg-warning-400/10'
  return 'text-error-400 bg-error-400/10'
}

const getStatusBadgeClass = (status) => {
  const classes = {
    active: 'text-success-700 bg-success-50 ring-success-600/20 dark:text-success-400 dark:bg-success-400/10',
    inactive: 'text-gray-700 bg-gray-50 ring-gray-600/20 dark:text-gray-400 dark:bg-gray-400/10',
    error: 'text-error-700 bg-error-50 ring-error-600/20 dark:text-error-400 dark:bg-error-400/10'
  }
  return classes[status] || classes.inactive
}

const formatTimestamp = (timestamp) => {
  const date = new Date(timestamp)
  const now = new Date()
  const diff = Math.floor((now - date) / 1000)

  if (diff < 60) return `${diff} seconds ago`
  if (diff < 3600) return `${Math.floor(diff / 60)} minutes ago`
  if (diff < 86400) return `${Math.floor(diff / 3600)} hours ago`
  return `${Math.floor(diff / 86400)} days ago`
}
</script>

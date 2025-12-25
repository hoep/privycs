<template>
  <div>
    <!-- Loading State -->
    <div v-if="loading" class="flex justify-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
    </div>

    <div v-else>
      <!-- Summary Cards -->
      <div v-if="summary" class="grid grid-cols-1 md:grid-cols-4 gap-4 mb-6">
        <div class="bg-white dark:bg-gray-800 rounded-lg border border-gray-200 dark:border-gray-700 p-4">
          <div class="flex items-center">
            <div class="flex-shrink-0">
              <div class="w-10 h-10 bg-info-100 dark:bg-info-900 rounded-lg flex items-center justify-center">
                <ServerStackIcon class="w-6 h-6 text-info-600 dark:text-info-400" />
              </div>
            </div>
            <div class="ml-4">
              <p class="text-sm font-medium text-gray-500 dark:text-gray-400">Total Exits</p>
              <p class="text-2xl font-semibold text-gray-900 dark:text-white">{{ summary.total_exits }}</p>
            </div>
          </div>
        </div>

        <div class="bg-white dark:bg-gray-800 rounded-lg border border-gray-200 dark:border-gray-700 p-4">
          <div class="flex items-center">
            <div class="flex-shrink-0">
              <div class="w-10 h-10 bg-secondary-100 dark:bg-secondary-900 rounded-lg flex items-center justify-center">
                <ShieldCheckIcon class="w-6 h-6 text-secondary-600 dark:text-secondary-400" />
              </div>
            </div>
            <div class="ml-4">
              <p class="text-sm font-medium text-gray-500 dark:text-gray-400">WireGuard</p>
              <p class="text-2xl font-semibold text-gray-900 dark:text-white">{{ summary.wireguard_exits }}</p>
            </div>
          </div>
        </div>

        <div class="bg-white dark:bg-gray-800 rounded-lg border border-gray-200 dark:border-gray-700 p-4">
          <div class="flex items-center">
            <div class="flex-shrink-0">
              <div class="w-10 h-10 bg-primary-100 dark:bg-primary-900 rounded-lg flex items-center justify-center">
                <LockClosedIcon class="w-6 h-6 text-primary-600 dark:text-primary-400" />
              </div>
            </div>
            <div class="ml-4">
              <p class="text-sm font-medium text-gray-500 dark:text-gray-400">OpenVPN</p>
              <p class="text-2xl font-semibold text-gray-900 dark:text-white">{{ summary.openvpn_exits }}</p>
            </div>
          </div>
        </div>

        <div class="bg-white dark:bg-gray-800 rounded-lg border border-gray-200 dark:border-gray-700 p-4">
          <div class="flex items-center">
            <div class="flex-shrink-0">
              <div class="w-10 h-10 bg-success-100 dark:bg-success-900 rounded-lg flex items-center justify-center">
                <CheckCircleIcon class="w-6 h-6 text-success-600 dark:text-success-400" />
              </div>
            </div>
            <div class="ml-4">
              <p class="text-sm font-medium text-gray-500 dark:text-gray-400">Active</p>
              <p class="text-2xl font-semibold text-gray-900 dark:text-white">{{ summary.active_exits }}</p>
            </div>
          </div>
        </div>
      </div>

      <!-- Protocol Filter -->
      <div class="mb-4 flex items-center space-x-4">
        <span class="text-sm font-medium text-gray-700 dark:text-gray-300">Filter:</span>
        <div class="flex space-x-2">
          <button
            @click="filterProtocol = 'all'"
            :class="[
              'px-3 py-1.5 text-sm font-medium rounded-lg',
              filterProtocol === 'all'
                ? 'bg-primary-600 text-white'
                : 'bg-gray-100 text-gray-700 hover:bg-gray-200 dark:bg-gray-800 dark:text-gray-300'
            ]"
          >
            All
          </button>
          <button
            @click="filterProtocol = 'wireguard'"
            :class="[
              'px-3 py-1.5 text-sm font-medium rounded-lg',
              filterProtocol === 'wireguard'
                ? 'bg-secondary-600 text-white'
                : 'bg-gray-100 text-gray-700 hover:bg-gray-200 dark:bg-gray-800 dark:text-gray-300'
            ]"
          >
            WireGuard
          </button>
          <button
            @click="filterProtocol = 'openvpn'"
            :class="[
              'px-3 py-1.5 text-sm font-medium rounded-lg',
              filterProtocol === 'openvpn'
                ? 'bg-primary-600 text-white'
                : 'bg-gray-100 text-gray-700 hover:bg-gray-200 dark:bg-gray-800 dark:text-gray-300'
            ]"
          >
            OpenVPN
          </button>
        </div>
      </div>

      <!-- Empty State -->
      <div v-if="filteredExits.length === 0" class="text-center py-12">
        <GlobeAltIcon class="mx-auto h-12 w-12 text-gray-400" />
        <h3 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">No exits available</h3>
        <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
          Configure WireGuard or OpenVPN exits to enable unified routing.
        </p>
      </div>

      <!-- Unified Exits Grid -->
      <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
        <div
          v-for="exit in filteredExits"
          :key="`${exit.protocol}-${exit.id}`"
          class="bg-white dark:bg-gray-800 rounded-lg border border-gray-200 dark:border-gray-700 p-4 hover:shadow-md transition-shadow"
        >
          <div class="flex items-start justify-between">
            <div class="flex items-center space-x-3">
              <div
                class="w-10 h-10 rounded-lg flex items-center justify-center"
                :class="exit.protocol === 'wireguard'
                  ? 'bg-secondary-100 dark:bg-secondary-900'
                  : 'bg-primary-100 dark:bg-primary-900'"
              >
                <ShieldCheckIcon
                  v-if="exit.protocol === 'wireguard'"
                  class="w-6 h-6 text-secondary-600 dark:text-secondary-400"
                />
                <LockClosedIcon
                  v-else
                  class="w-6 h-6 text-primary-600 dark:text-primary-400"
                />
              </div>
              <div>
                <h3 class="text-sm font-medium text-gray-900 dark:text-white">
                  {{ exit.name }}
                </h3>
                <p class="text-xs text-gray-500 dark:text-gray-400">
                  {{ exit.protocol === 'wireguard' ? 'WireGuard' : 'OpenVPN' }}
                </p>
              </div>
            </div>
            <span
              class="inline-flex items-center rounded-full px-2 py-1 text-xs font-medium"
              :class="exit.is_healthy
                ? 'bg-success-100 text-success-700 dark:bg-success-900 dark:text-success-300'
                : 'bg-error-100 text-error-700 dark:bg-error-900 dark:text-error-300'"
            >
              {{ exit.is_healthy ? 'Healthy' : 'Unhealthy' }}
            </span>
          </div>

          <div class="mt-4 grid grid-cols-2 gap-4 text-sm">
            <div>
              <span class="text-gray-500 dark:text-gray-400">Location:</span>
              <div class="flex items-center space-x-1 mt-0.5">
                <span class="text-lg">{{ getCountryFlag(exit.country_code) }}</span>
                <span class="text-gray-900 dark:text-white">{{ exit.country_code }}</span>
              </div>
            </div>
            <div>
              <span class="text-gray-500 dark:text-gray-400">Latency:</span>
              <span class="ml-1 text-gray-900 dark:text-white">
                {{ exit.latency_ms ? `${exit.latency_ms}ms` : 'N/A' }}
              </span>
            </div>
          </div>

          <div v-if="exit.endpoint" class="mt-3 text-xs text-gray-500 dark:text-gray-400 truncate">
            {{ exit.endpoint }}
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import {
  ServerStackIcon,
  ShieldCheckIcon,
  LockClosedIcon,
  CheckCircleIcon,
  GlobeAltIcon
} from '@heroicons/vue/24/outline'

const props = defineProps({
  summary: {
    type: Object,
    default: null
  },
  exits: {
    type: Array,
    default: () => []
  },
  loading: {
    type: Boolean,
    default: false
  }
})

defineEmits(['refresh'])

const filterProtocol = ref('all')

const filteredExits = computed(() => {
  if (filterProtocol.value === 'all') {
    return props.exits
  }
  return props.exits.filter(exit => exit.protocol === filterProtocol.value)
})

function getCountryFlag(countryCode) {
  if (!countryCode || countryCode.length !== 2) return '🌍'
  const codePoints = countryCode
    .toUpperCase()
    .split('')
    .map(char => 127397 + char.charCodeAt(0))
  return String.fromCodePoint(...codePoints)
}
</script>

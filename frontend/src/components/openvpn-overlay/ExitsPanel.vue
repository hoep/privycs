<template>
  <div>
    <!-- No Provider Selected -->
    <div v-if="!provider" class="text-center py-12">
      <GlobeAltIcon class="mx-auto h-12 w-12 text-gray-400" />
      <h3 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">No provider selected</h3>
      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
        Select a provider from the Providers tab to view its exits.
      </p>
    </div>

    <!-- Loading State -->
    <div v-else-if="loading" class="flex justify-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
    </div>

    <!-- Empty State -->
    <div v-else-if="exits.length === 0" class="text-center py-12">
      <MapPinIcon class="mx-auto h-12 w-12 text-gray-400" />
      <h3 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">No exits configured</h3>
      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
        Add an exit to start routing traffic through {{ provider.name }}.
      </p>
    </div>

    <!-- Exits Table -->
    <div v-else class="overflow-hidden shadow ring-1 ring-black ring-opacity-5 rounded-lg">
      <table class="min-w-full divide-y divide-gray-300 dark:divide-gray-700">
        <thead class="bg-gray-50 dark:bg-gray-800">
          <tr>
            <th scope="col" class="py-3.5 pl-4 pr-3 text-left text-sm font-semibold text-gray-900 dark:text-white sm:pl-6">
              Exit Name
            </th>
            <th scope="col" class="px-3 py-3.5 text-left text-sm font-semibold text-gray-900 dark:text-white">
              Location
            </th>
            <th scope="col" class="px-3 py-3.5 text-left text-sm font-semibold text-gray-900 dark:text-white">
              Remote
            </th>
            <th scope="col" class="px-3 py-3.5 text-left text-sm font-semibold text-gray-900 dark:text-white">
              Status
            </th>
            <th scope="col" class="px-3 py-3.5 text-left text-sm font-semibold text-gray-900 dark:text-white">
              Namespace
            </th>
            <th scope="col" class="relative py-3.5 pl-3 pr-4 sm:pr-6">
              <span class="sr-only">Actions</span>
            </th>
          </tr>
        </thead>
        <tbody class="divide-y divide-gray-200 dark:divide-gray-700 bg-white dark:bg-gray-900">
          <tr v-for="exit in exits" :key="exit.id">
            <td class="whitespace-nowrap py-4 pl-4 pr-3 text-sm sm:pl-6">
              <div class="flex items-center">
                <div class="h-10 w-10 flex-shrink-0">
                  <div
                    class="h-10 w-10 rounded-full flex items-center justify-center"
                    :class="getStatusClass(exit.status)"
                  >
                    <SignalIcon class="h-5 w-5" />
                  </div>
                </div>
                <div class="ml-4">
                  <div class="font-medium text-gray-900 dark:text-white">{{ exit.exit_name }}</div>
                  <div class="text-gray-500 dark:text-gray-400">{{ exit.protocol.toUpperCase() }}</div>
                </div>
              </div>
            </td>
            <td class="whitespace-nowrap px-3 py-4 text-sm text-gray-500 dark:text-gray-400">
              <div class="flex items-center space-x-2">
                <span class="text-lg">{{ getCountryFlag(exit.country_code) }}</span>
                <div>
                  <div class="text-gray-900 dark:text-white">{{ exit.country_code }}</div>
                  <div v-if="exit.city" class="text-xs">{{ exit.city }}</div>
                </div>
              </div>
            </td>
            <td class="whitespace-nowrap px-3 py-4 text-sm text-gray-500 dark:text-gray-400">
              <div class="text-gray-900 dark:text-white">{{ exit.remote_host }}</div>
              <div class="text-xs">:{{ exit.remote_port }}</div>
            </td>
            <td class="whitespace-nowrap px-3 py-4 text-sm">
              <span
                class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium"
                :class="getStatusBadgeClass(exit.status)"
              >
                {{ exit.status }}
              </span>
            </td>
            <td class="whitespace-nowrap px-3 py-4 text-sm text-gray-500 dark:text-gray-400">
              <code v-if="exit.namespace_name" class="text-xs bg-gray-100 dark:bg-gray-800 px-2 py-1 rounded">
                {{ exit.namespace_name }}
              </code>
              <span v-else class="text-gray-400">-</span>
            </td>
            <td class="relative whitespace-nowrap py-4 pl-3 pr-4 text-right text-sm font-medium sm:pr-6">
              <div class="flex items-center justify-end space-x-2">
                <button
                  v-if="exit.status !== 'active'"
                  @click="$emit('activate', exit)"
                  class="inline-flex items-center px-2.5 py-1.5 text-xs font-medium rounded text-success-700 bg-success-100 hover:bg-success-200 dark:bg-success-900 dark:text-success-300"
                >
                  <PlayIcon class="w-4 h-4 mr-1" />
                  Activate
                </button>
                <button
                  v-else
                  @click="$emit('deactivate', exit)"
                  class="inline-flex items-center px-2.5 py-1.5 text-xs font-medium rounded text-warning-700 bg-warning-100 hover:bg-warning-200 dark:bg-warning-900 dark:text-warning-300"
                >
                  <StopIcon class="w-4 h-4 mr-1" />
                  Deactivate
                </button>
                <button
                  @click="$emit('delete', exit)"
                  class="inline-flex items-center px-2.5 py-1.5 text-xs font-medium rounded text-error-700 bg-error-100 hover:bg-error-200 dark:bg-error-900 dark:text-error-300"
                >
                  <TrashIcon class="w-4 h-4" />
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup>
import {
  GlobeAltIcon,
  MapPinIcon,
  SignalIcon,
  PlayIcon,
  StopIcon,
  TrashIcon
} from '@heroicons/vue/24/outline'

const props = defineProps({
  provider: {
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

defineEmits(['activate', 'deactivate', 'delete', 'refresh'])

function getStatusClass(status) {
  switch (status) {
    case 'active':
      return 'bg-success-100 text-success-600 dark:bg-success-900 dark:text-success-400'
    case 'connecting':
      return 'bg-warning-100 text-warning-600 dark:bg-warning-900 dark:text-warning-400'
    case 'error':
      return 'bg-error-100 text-error-600 dark:bg-error-900 dark:text-error-400'
    default:
      return 'bg-gray-100 text-gray-600 dark:bg-gray-700 dark:text-gray-400'
  }
}

function getStatusBadgeClass(status) {
  switch (status) {
    case 'active':
      return 'bg-success-100 text-success-700 dark:bg-success-900 dark:text-success-300'
    case 'connecting':
      return 'bg-warning-100 text-warning-700 dark:bg-warning-900 dark:text-warning-300'
    case 'error':
      return 'bg-error-100 text-error-700 dark:bg-error-900 dark:text-error-300'
    default:
      return 'bg-gray-100 text-gray-700 dark:bg-gray-700 dark:text-gray-300'
  }
}

function getCountryFlag(countryCode) {
  if (!countryCode || countryCode.length !== 2) return '🌍'
  const codePoints = countryCode
    .toUpperCase()
    .split('')
    .map(char => 127397 + char.charCodeAt(0))
  return String.fromCodePoint(...codePoints)
}
</script>

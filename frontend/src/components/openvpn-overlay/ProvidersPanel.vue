<template>
  <div>
    <!-- Loading State -->
    <div v-if="loading" class="flex justify-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
    </div>

    <!-- Empty State -->
    <div v-else-if="providers.length === 0" class="text-center py-12">
      <ShieldExclamationIcon class="mx-auto h-12 w-12 text-gray-400" />
      <h3 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">No providers</h3>
      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
        Add an OpenVPN provider to start creating overlay exits.
      </p>
    </div>

    <!-- Providers Grid -->
    <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
      <div
        v-for="provider in providers"
        :key="provider.id"
        class="bg-white dark:bg-gray-800 rounded-lg border border-gray-200 dark:border-gray-700 p-4 hover:shadow-md transition-shadow cursor-pointer"
        :class="{ 'ring-2 ring-primary-500': selectedId === provider.id }"
        @click="$emit('select', provider)"
      >
        <div class="flex items-start justify-between">
          <div class="flex items-center space-x-3">
            <div
              class="w-10 h-10 rounded-lg flex items-center justify-center"
              :class="provider.is_enabled ? 'bg-primary-100 dark:bg-primary-900' : 'bg-gray-100 dark:bg-gray-700'"
            >
              <ShieldCheckIcon
                class="w-6 h-6"
                :class="provider.is_enabled ? 'text-primary-600 dark:text-primary-400' : 'text-gray-400'"
              />
            </div>
            <div>
              <h3 class="text-sm font-medium text-gray-900 dark:text-white">
                {{ provider.name }}
              </h3>
              <p class="text-xs text-gray-500 dark:text-gray-400">
                {{ getProviderTypeLabel(provider.provider_type) }}
              </p>
            </div>
          </div>
          <div class="flex items-center space-x-2">
            <span
              class="inline-flex items-center rounded-full px-2 py-1 text-xs font-medium"
              :class="provider.is_enabled
                ? 'bg-success-100 text-success-700 dark:bg-success-900 dark:text-success-300'
                : 'bg-gray-100 text-gray-600 dark:bg-gray-700 dark:text-gray-400'"
            >
              {{ provider.is_enabled ? 'Enabled' : 'Disabled' }}
            </span>
          </div>
        </div>

        <div class="mt-4 grid grid-cols-2 gap-4 text-sm">
          <div>
            <span class="text-gray-500 dark:text-gray-400">Auth:</span>
            <span class="ml-1 text-gray-900 dark:text-white">{{ getAuthTypeLabel(provider.auth_type) }}</span>
          </div>
          <div>
            <span class="text-gray-500 dark:text-gray-400">Exits:</span>
            <span class="ml-1 text-gray-900 dark:text-white">{{ provider.exit_count || 0 }}</span>
          </div>
        </div>

        <div class="mt-4 flex items-center justify-end space-x-2">
          <button
            @click.stop="$emit('toggle', provider)"
            class="inline-flex items-center px-2.5 py-1.5 text-xs font-medium rounded"
            :class="provider.is_enabled
              ? 'text-error-700 bg-error-100 hover:bg-error-200 dark:bg-error-900 dark:text-error-300'
              : 'text-success-700 bg-success-100 hover:bg-success-200 dark:bg-success-900 dark:text-success-300'"
          >
            {{ provider.is_enabled ? 'Disable' : 'Enable' }}
          </button>
          <button
            @click.stop="$emit('delete', provider)"
            class="inline-flex items-center px-2.5 py-1.5 text-xs font-medium rounded text-error-700 bg-error-100 hover:bg-error-200 dark:bg-error-900 dark:text-error-300"
          >
            <TrashIcon class="w-4 h-4" />
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { ShieldCheckIcon, ShieldExclamationIcon, TrashIcon } from '@heroicons/vue/24/outline'

const props = defineProps({
  providers: {
    type: Array,
    default: () => []
  },
  loading: {
    type: Boolean,
    default: false
  },
  selectedId: {
    type: Number,
    default: null
  }
})

defineEmits(['select', 'toggle', 'delete', 'refresh'])

function getProviderTypeLabel(type) {
  const labels = {
    commercial: 'Commercial VPN',
    self_hosted: 'Self-Hosted',
    p2p: 'Peer-to-Peer'
  }
  return labels[type] || type
}

function getAuthTypeLabel(type) {
  const labels = {
    certificate: 'Certificate',
    userpass: 'Username/Password',
    certificate_userpass: 'Certificate + Password'
  }
  return labels[type] || type
}
</script>

<template>
  <div v-if="open" class="fixed inset-0 z-50 overflow-y-auto" role="dialog">
    <div class="fixed inset-0 bg-black bg-opacity-50" @click="$emit('close')"></div>
    <div class="flex min-h-full items-center justify-center p-4">
      <div class="relative w-full max-w-2xl transform rounded-lg bg-surface shadow-xl border border-border">
        <!-- Header -->
        <div class="px-6 py-4 border-b border-border">
          <div class="flex items-center justify-between">
            <div>
              <h3 class="text-lg font-semibold text-text">{{ service?.service_name }}</h3>
              <p class="mt-1 text-sm text-text-secondary font-mono">{{ service?.dns_name }}</p>
            </div>
            <button @click="$emit('close')" class="text-text-tertiary hover:text-text">
              <svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
              </svg>
            </button>
          </div>
        </div>

        <!-- Content -->
        <div class="px-6 py-4 space-y-6 max-h-[65vh] overflow-y-auto">
          <!-- Service Info -->
          <div class="grid grid-cols-2 gap-4">
            <div>
              <p class="text-xs font-medium text-text-secondary uppercase">Status</p>
              <div class="mt-1 flex items-center space-x-2">
                <span :class="healthDotClass" class="w-2.5 h-2.5 rounded-full"></span>
                <span class="text-sm font-medium text-text capitalize">{{ service?.health_status || 'unknown' }}</span>
              </div>
            </div>
            <div>
              <p class="text-xs font-medium text-text-secondary uppercase">Network</p>
              <p class="mt-1 text-sm text-text">{{ service?.network_name }} ({{ service?.network_cidr }})</p>
            </div>
            <div>
              <p class="text-xs font-medium text-text-secondary uppercase">Address</p>
              <p class="mt-1 text-sm text-text font-mono">{{ service?.internal_ip }}:{{ service?.port }} ({{ service?.protocol?.toUpperCase() }})</p>
            </div>
            <div>
              <p class="text-xs font-medium text-text-secondary uppercase">Health Check</p>
              <p class="mt-1 text-sm text-text">{{ service?.health_check_type || 'none' }}</p>
            </div>
          </div>

          <!-- Tags -->
          <div v-if="service?.tags?.length">
            <p class="text-xs font-medium text-text-secondary uppercase mb-2">Tags</p>
            <div class="flex flex-wrap gap-2">
              <span
                v-for="tag in service.tags"
                :key="tag"
                class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-primary-100 text-primary-700 dark:bg-primary-900/30 dark:text-primary-400"
              >
                {{ tag }}
              </span>
            </div>
          </div>

          <!-- Actions -->
          <div class="flex items-center space-x-3">
            <button
              v-if="service?.health_check_type !== 'none'"
              @click="triggerHealthCheck"
              :disabled="checking"
              class="px-3 py-1.5 text-sm font-medium text-primary-600 bg-primary-50 dark:bg-primary-900/20 rounded-lg hover:bg-primary-100 dark:hover:bg-primary-900/30 transition-colors disabled:opacity-50"
            >
              {{ checking ? 'Checking...' : 'Check Now' }}
            </button>
            <button
              @click="deleteService"
              class="px-3 py-1.5 text-sm font-medium text-error-600 bg-error-50 dark:bg-error-900/20 rounded-lg hover:bg-error-100 dark:hover:bg-error-900/30 transition-colors"
            >
              Delete
            </button>
          </div>

          <!-- Health History -->
          <div v-if="healthHistory.length > 0">
            <p class="text-xs font-medium text-text-secondary uppercase mb-2">Health Check History (last 24h)</p>
            <div class="overflow-x-auto">
              <table class="w-full text-sm">
                <thead>
                  <tr class="border-b border-border">
                    <th class="py-2 text-left text-xs font-medium text-text-secondary">Time</th>
                    <th class="py-2 text-left text-xs font-medium text-text-secondary">Status</th>
                    <th class="py-2 text-left text-xs font-medium text-text-secondary">Response</th>
                    <th class="py-2 text-left text-xs font-medium text-text-secondary">Error</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-border">
                  <tr v-for="entry in healthHistory" :key="entry.id">
                    <td class="py-2 text-text-secondary">{{ formatTime(entry.checked_at) }}</td>
                    <td class="py-2">
                      <span :class="entry.status === 'healthy' ? 'text-success-600' : 'text-error-600'" class="font-medium capitalize">
                        {{ entry.status }}
                      </span>
                    </td>
                    <td class="py-2 text-text-secondary">{{ entry.response_time_ms ? entry.response_time_ms + 'ms' : '--' }}</td>
                    <td class="py-2 text-text-tertiary text-xs truncate max-w-[200px]">{{ entry.error_message || '--' }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
          <div v-else class="text-sm text-text-secondary">
            No health check history available.
          </div>
        </div>

        <!-- Footer -->
        <div class="px-6 py-4 border-t border-border flex justify-end">
          <button
            @click="$emit('close')"
            class="px-4 py-2 text-sm font-medium text-white bg-primary-600 rounded-lg hover:bg-primary-700 transition-colors"
          >
            Close
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { apiRequest } from '@/config/api.js'
import { useToast } from '@/composables/useToast'

const props = defineProps({
  open: { type: Boolean, default: false },
  service: { type: Object, default: null }
})

const emit = defineEmits(['close', 'deleted', 'updated'])
const { addToast } = useToast()
const healthHistory = ref([])
const checking = ref(false)

const healthDotClass = computed(() => {
  switch (props.service?.health_status) {
    case 'healthy': return 'bg-success-500'
    case 'unhealthy': return 'bg-error-500'
    case 'degraded': return 'bg-warning-500'
    default: return 'bg-text-tertiary'
  }
})

const loadHealthHistory = async () => {
  if (!props.service?.id) return
  try {
    const response = await apiRequest(`/api/v1/services/${props.service.id}/health-history?limit=20`)
    healthHistory.value = response.history || []
  } catch (err) {
    console.error('Failed to load health history:', err)
  }
}

const triggerHealthCheck = async () => {
  if (!props.service?.id) return
  checking.value = true
  try {
    await apiRequest(`/api/v1/services/${props.service.id}/check-now`, { method: 'POST' })
    addToast('Health check triggered', 'success')
    // Reload history after a short delay
    setTimeout(loadHealthHistory, 3000)
  } catch (err) {
    addToast(`Failed to trigger health check: ${err.message}`, 'error')
  } finally {
    checking.value = false
  }
}

const deleteService = async () => {
  if (!props.service?.id) return
  try {
    await apiRequest(`/api/v1/services/${props.service.id}`, { method: 'DELETE' })
    addToast('Service deleted successfully', 'success')
    emit('deleted')
    emit('close')
  } catch (err) {
    addToast(`Failed to delete service: ${err.message}`, 'error')
  }
}

const formatTime = (dateStr) => {
  if (!dateStr) return '--'
  return new Date(dateStr).toLocaleTimeString()
}

watch(() => props.open, (val) => {
  if (val && props.service) {
    loadHealthHistory()
  }
})
</script>

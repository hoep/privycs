<template>
  <div v-if="open" class="fixed inset-0 z-50 overflow-y-auto" role="dialog">
    <div class="fixed inset-0 bg-overlay" @click="$emit('close')"></div>
    <div class="flex min-h-full items-center justify-center p-4">
      <div class="relative w-full max-w-2xl transform rounded-lg bg-surface shadow-xl border border-border">
        <!-- Header -->
        <div class="px-6 py-4 border-b border-border">
          <div class="flex items-center justify-between">
            <div>
              <h3 class="text-lg font-semibold text-text">Edit Service</h3>
              <p class="mt-1 text-sm text-text-secondary font-mono">{{ service?.dns_name }}</p>
            </div>
            <div class="flex items-center space-x-2">
              <span :class="healthDotClass" class="w-2.5 h-2.5 rounded-full"></span>
              <span class="text-sm text-text-secondary capitalize">{{ service?.health_status || 'unknown' }}</span>
              <button @click="$emit('close')" class="ml-3 text-text-tertiary hover:text-text">
                <svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
                </svg>
              </button>
            </div>
          </div>
        </div>

        <!-- Form -->
        <div class="px-6 py-4 space-y-4">
          <!-- Service Name & Protocol -->
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium text-text mb-1">Service Name *</label>
              <input
                v-model="form.service_name"
                type="text"
                required
                class="w-full rounded-md border-0 py-1.5 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-primary-600 bg-surface text-sm sm:leading-6"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-text mb-1">Protocol *</label>
              <Listbox v-model="form.protocol" as="div">
                <div class="relative">
                  <ListboxButton class="relative w-full cursor-pointer rounded-md bg-surface py-1.5 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm sm:leading-6">
                    <span class="block truncate uppercase">{{ form.protocol }}</span>
                    <span class="pointer-events-none absolute inset-y-0 right-0 ml-3 flex items-center pr-2">
                      <ChevronUpDownIcon class="h-5 w-5 text-text-secondary" />
                    </span>
                  </ListboxButton>
                  <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                    <ListboxOptions class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                      <ListboxOption v-for="opt in protocolOptions" :key="opt.value" :value="opt.value" v-slot="{ active, selected }" as="template">
                        <li :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-pointer select-none py-2 pl-3 pr-9']">
                          <span :class="[selected ? 'font-semibold' : 'font-normal', 'block truncate']">{{ opt.label }}</span>
                          <span v-if="selected" :class="[active ? 'text-white' : 'text-primary-600']" class="absolute inset-y-0 right-0 flex items-center pr-4">
                            <CheckIcon class="h-5 w-5" />
                          </span>
                        </li>
                      </ListboxOption>
                    </ListboxOptions>
                  </transition>
                </div>
              </Listbox>
            </div>
          </div>

          <!-- IP & Port -->
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium text-text mb-1">Internal IP *</label>
              <input
                v-model="form.internal_ip"
                type="text"
                required
                class="w-full rounded-md border-0 py-1.5 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-primary-600 bg-surface text-sm sm:leading-6 font-mono"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-text mb-1">Port *</label>
              <input
                v-model.number="form.port"
                type="number"
                min="1"
                max="65535"
                required
                class="w-full rounded-md border-0 py-1.5 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-primary-600 bg-surface text-sm sm:leading-6 font-mono"
              />
            </div>
          </div>

          <!-- DNS Name -->
          <div>
            <label class="block text-sm font-medium text-text mb-1">DNS Name</label>
            <input
              v-model="form.dns_name"
              type="text"
              class="w-full rounded-md border-0 py-1.5 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-primary-600 bg-surface text-sm sm:leading-6 font-mono"
            />
          </div>

          <!-- Description -->
          <div>
            <label class="block text-sm font-medium text-text mb-1">Description</label>
            <input
              v-model="form.description"
              type="text"
              class="w-full rounded-md border-0 py-1.5 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-primary-600 bg-surface text-sm sm:leading-6"
            />
          </div>

          <!-- Health Check Section -->
          <div class="border-t border-border pt-4">
            <p class="text-sm font-medium text-text mb-3">Health Check</p>
            <div class="grid grid-cols-2 gap-4">
              <div>
                <label class="block text-xs font-medium text-text-secondary mb-1">Check Type</label>
                <Listbox v-model="form.health_check_type" as="div">
                  <div class="relative">
                    <ListboxButton class="relative w-full cursor-pointer rounded-md bg-surface py-1.5 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm sm:leading-6">
                      <span class="block truncate">{{ selectedCheckTypeLabel }}</span>
                      <span class="pointer-events-none absolute inset-y-0 right-0 ml-3 flex items-center pr-2">
                        <ChevronUpDownIcon class="h-5 w-5 text-text-secondary" />
                      </span>
                    </ListboxButton>
                    <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                      <ListboxOptions class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                        <ListboxOption v-for="opt in checkTypeOptions" :key="opt.value" :value="opt.value" v-slot="{ active, selected }" as="template">
                          <li :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-pointer select-none py-2 pl-3 pr-9']">
                            <span :class="[selected ? 'font-semibold' : 'font-normal', 'block truncate']">{{ opt.label }}</span>
                            <span v-if="selected" :class="[active ? 'text-white' : 'text-primary-600']" class="absolute inset-y-0 right-0 flex items-center pr-4">
                              <CheckIcon class="h-5 w-5" />
                            </span>
                          </li>
                        </ListboxOption>
                      </ListboxOptions>
                    </transition>
                  </div>
                </Listbox>
              </div>
              <div>
                <label class="block text-xs font-medium text-text-secondary mb-1">Interval</label>
                <Listbox v-model="form.health_check_interval_seconds" as="div">
                  <div class="relative">
                    <ListboxButton class="relative w-full cursor-pointer rounded-md bg-surface py-1.5 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm sm:leading-6">
                      <span class="block truncate">{{ selectedIntervalLabel }}</span>
                      <span class="pointer-events-none absolute inset-y-0 right-0 ml-3 flex items-center pr-2">
                        <ChevronUpDownIcon class="h-5 w-5 text-text-secondary" />
                      </span>
                    </ListboxButton>
                    <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                      <ListboxOptions class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                        <ListboxOption v-for="opt in intervalOptions" :key="opt.value" :value="opt.value" v-slot="{ active, selected }" as="template">
                          <li :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-pointer select-none py-2 pl-3 pr-9']">
                            <span :class="[selected ? 'font-semibold' : 'font-normal', 'block truncate']">{{ opt.label }}</span>
                            <span v-if="selected" :class="[active ? 'text-white' : 'text-primary-600']" class="absolute inset-y-0 right-0 flex items-center pr-4">
                              <CheckIcon class="h-5 w-5" />
                            </span>
                          </li>
                        </ListboxOption>
                      </ListboxOptions>
                    </transition>
                  </div>
                </Listbox>
              </div>
            </div>

            <div v-if="['http_get', 'https_get', 'http_head'].includes(form.health_check_type)" class="mt-3">
              <label class="block text-xs font-medium text-text-secondary mb-1">Health Check Path</label>
              <input
                v-model="form.health_check_path"
                type="text"
                placeholder="/healthz"
                class="w-full rounded-md border-0 py-1.5 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-primary-600 bg-surface text-sm sm:leading-6"
              />
            </div>

            <!-- Last error display -->
            <div v-if="service?.health_last_error && service?.health_status !== 'healthy'" class="mt-3 p-3 bg-error-50 dark:bg-error-900/20 rounded-lg">
              <p class="text-xs font-medium text-error-700 dark:text-error-400">Last Error</p>
              <p class="text-xs text-error-600 dark:text-error-300 mt-1">{{ service.health_last_error }}</p>
            </div>
          </div>

          <!-- Tags -->
          <div>
            <label class="block text-sm font-medium text-text mb-1">Tags (comma-separated)</label>
            <input
              v-model="form.tagsInput"
              type="text"
              placeholder="e.g., production, critical"
              class="w-full rounded-md border-0 py-1.5 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-primary-600 bg-surface text-sm sm:leading-6"
            />
          </div>

          <!-- Health History -->
          <div v-if="healthHistory.length > 0" class="border-t border-border pt-4">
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
        </div>

        <!-- Footer -->
        <div class="px-6 py-4 border-t border-border flex items-center justify-between">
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
              @click="confirmDelete"
              class="px-3 py-1.5 text-sm font-medium text-error-600 bg-error-50 dark:bg-error-900/20 rounded-lg hover:bg-error-100 dark:hover:bg-error-900/30 transition-colors"
            >
              Delete
            </button>
          </div>
          <div class="flex items-center space-x-3">
            <button
              @click="$emit('close')"
              class="px-4 py-2 text-sm font-medium text-text-secondary bg-surface border border-border rounded-lg hover:bg-surface-tertiary transition-colors"
            >
              Cancel
            </button>
            <button
              @click="saveService"
              :disabled="!isValid || saving"
              class="px-4 py-2 text-sm font-medium text-white bg-primary-600 rounded-lg hover:bg-primary-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
            >
              {{ saving ? 'Saving...' : 'Save Changes' }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>

  <ConfirmationModal
    :is-open="deleteConfirmOpen"
    title="Delete service"
    :message="`Delete service &quot;${props.service?.service_name || ''}&quot;? This cannot be undone.`"
    confirm-text="Delete"
    variant="danger"
    @confirm="executeDelete"
    @cancel="deleteConfirmOpen = false"
  />
</template>

<script setup>
import { ref, reactive, computed, watch } from 'vue'
import { Listbox, ListboxButton, ListboxOption, ListboxOptions } from '@headlessui/vue'
import { ChevronUpDownIcon, CheckIcon } from '@heroicons/vue/20/solid'
import { apiRequest } from '@/config/api.js'
import { useToast } from '@/composables/useToast'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'

const props = defineProps({
  open: { type: Boolean, default: false },
  service: { type: Object, default: null }
})

const emit = defineEmits(['close', 'deleted', 'updated'])
const { addToast } = useToast()
const healthHistory = ref([])
const checking = ref(false)
const saving = ref(false)

const form = reactive({
  service_name: '',
  dns_name: '',
  description: '',
  protocol: 'https',
  internal_ip: '',
  port: 443,
  health_check_type: 'none',
  health_check_path: '/healthz',
  health_check_interval_seconds: 30,
  health_check_timeout_seconds: 5,
  tagsInput: ''
})

const protocolOptions = [
  { value: 'tcp', label: 'TCP' },
  { value: 'udp', label: 'UDP' },
  { value: 'http', label: 'HTTP' },
  { value: 'https', label: 'HTTPS' },
  { value: 'grpc', label: 'gRPC' }
]

const checkTypeOptions = [
  { value: 'none', label: 'None' },
  { value: 'tcp_port', label: 'TCP Port' },
  { value: 'http_get', label: 'HTTP GET' },
  { value: 'https_get', label: 'HTTPS GET' },
  { value: 'http_head', label: 'HTTP HEAD' },
  { value: 'icmp_ping', label: 'ICMP Ping' }
]

const intervalOptions = [
  { value: 15, label: '15 seconds' },
  { value: 30, label: '30 seconds' },
  { value: 60, label: '1 minute' },
  { value: 300, label: '5 minutes' }
]

const selectedCheckTypeLabel = computed(() => {
  const opt = checkTypeOptions.find(o => o.value === form.health_check_type)
  return opt ? opt.label : 'None'
})

const selectedIntervalLabel = computed(() => {
  const opt = intervalOptions.find(o => o.value === form.health_check_interval_seconds)
  return opt ? opt.label : '30 seconds'
})

const healthDotClass = computed(() => {
  switch (props.service?.health_status) {
    case 'healthy': return 'bg-success-500'
    case 'unhealthy': return 'bg-error-500'
    case 'degraded': return 'bg-warning-500'
    default: return 'bg-text-tertiary'
  }
})

const isValid = computed(() => {
  return form.service_name && form.internal_ip && form.port > 0
})

const populateForm = () => {
  if (!props.service) return
  const s = props.service
  form.service_name = s.service_name || ''
  form.dns_name = s.dns_name || ''
  form.description = s.description || ''
  form.protocol = s.protocol || 'https'
  form.internal_ip = s.internal_ip || ''
  form.port = s.port || 443
  form.health_check_type = s.health_check_type || 'none'
  form.health_check_path = s.health_check_path || '/healthz'
  form.health_check_interval_seconds = s.health_check_interval_seconds || 30
  form.health_check_timeout_seconds = s.health_check_timeout_seconds || 5
  form.tagsInput = (s.tags || []).join(', ')
}

const saveService = async () => {
  if (!props.service?.id || !isValid.value || saving.value) return
  saving.value = true

  try {
    const tags = form.tagsInput
      ? form.tagsInput.split(',').map(t => t.trim()).filter(Boolean)
      : []

    await apiRequest(`/api/v1/services/${props.service.id}`, {
      method: 'PUT',
      data: {
        service_name: form.service_name,
        dns_name: form.dns_name,
        description: form.description,
        protocol: form.protocol,
        port: form.port,
        internal_ip: form.internal_ip,
        health_check_type: form.health_check_type,
        health_check_path: form.health_check_path,
        health_check_interval_seconds: form.health_check_interval_seconds,
        health_check_timeout_seconds: form.health_check_timeout_seconds,
        tags
      }
    })

    addToast('Service updated successfully', 'success')
    emit('updated')
    emit('close')
  } catch (err) {
    addToast(`Failed to update service: ${err.message}`, 'error')
  } finally {
    saving.value = false
  }
}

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
    setTimeout(loadHealthHistory, 3000)
  } catch (err) {
    addToast(`Failed to trigger health check: ${err.message}`, 'error')
  } finally {
    checking.value = false
  }
}

// Delete is now driven by the ConfirmationModal — confirmDelete opens the
// modal, executeDelete runs when the user confirms. Replaces native confirm()
// (v0.9.0.15 Headless-UI sweep).
const deleteConfirmOpen = ref(false)
const confirmDelete = () => {
  if (!props.service?.id) return
  deleteConfirmOpen.value = true
}

const executeDelete = async () => {
  deleteConfirmOpen.value = false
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
    populateForm()
    loadHealthHistory()
  }
})
</script>

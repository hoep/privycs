<template>
  <div v-if="open" class="fixed inset-0 z-50 overflow-y-auto" role="dialog" aria-modal="true">
    <div class="flex min-h-screen items-end justify-center px-4 pb-20 pt-4 text-center sm:block sm:p-0" style="overflow:visible">
      <div class="fixed inset-0 bg-overlay transition-opacity" aria-hidden="true" @click="$emit('close')"></div>

      <span class="hidden sm:inline-block sm:h-screen sm:align-middle" aria-hidden="true">&#8203;</span>

      <div class="relative inline-block transform text-left align-bottom transition-all sm:my-8 sm:w-full sm:max-w-2xl sm:align-middle rounded-2xl bg-surface border border-border shadow-2xl" style="overflow:visible">
        <!-- Header -->
        <div class="px-6 py-4 border-b border-border">
          <div class="flex items-start justify-between">
            <div>
              <div style="font-family:var(--mono);font-size:10px;letter-spacing:.16em;text-transform:uppercase;color:var(--teal);margin-bottom:6px">[ SERVICE ]</div>
              <h3 class="text-lg font-semibold text-text">Edit Service</h3>
              <p class="mt-1 text-sm font-mono" style="color:var(--fg-3)">{{ service?.dns_name }}</p>
            </div>
            <div class="flex items-center gap-3">
              <span class="hd" :class="healthDotKind"></span>
              <span class="text-sm capitalize" style="color:var(--fg-3)">{{ service?.health_status || 'unknown' }}</span>
              <button type="button" class="rounded-[8px] focus:outline-none focus:ring-2 focus:ring-[var(--teal)]" style="color:var(--fg-3)" @mouseover="$event.currentTarget.style.color='var(--fg)'" @mouseout="$event.currentTarget.style.color='var(--fg-3)'" @click="$emit('close')">
                <XMarkIcon class="h-6 w-6" />
              </button>
            </div>
          </div>
        </div>

        <!-- Form -->
        <div class="px-6 py-6">
          <!-- Service Name & Protocol -->
          <div class="grid grid-cols-2 gap-4">
            <div class="lf">
              <label>Service Name *</label>
              <input
                v-model="form.service_name"
                type="text"
                required
                class="linp"
              />
            </div>
            <div class="lf">
              <label>Protocol *</label>
              <Listbox v-model="form.protocol" as="div">
                <div class="relative">
                  <ListboxButton class="linp relative cursor-pointer text-left flex items-center uppercase" style="padding-right:36px">
                    <span class="block truncate uppercase">{{ form.protocol }}</span>
                    <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-3">
                      <ChevronUpDownIcon class="h-5 w-5" style="color:var(--fg-4)" />
                    </span>
                  </ListboxButton>
                  <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                    <ListboxOptions class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto dx-menu">
                      <ListboxOption v-for="opt in protocolOptions" :key="opt.value" :value="opt.value" v-slot="{ active, selected }" as="template">
                        <li :class="{ active }">
                          <span class="flex-1 min-w-0 block truncate">{{ opt.label }}</span>
                          <CheckIcon v-if="selected" class="ml-auto" />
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
            <div class="lf">
              <label>Internal IP *</label>
              <input
                v-model="form.internal_ip"
                type="text"
                required
                class="linp font-mono"
              />
            </div>
            <div class="lf">
              <label>Port *</label>
              <NumberInput
                v-model="form.port"
                :min="1"
                :max="65535"
                input-class="font-mono"
              />
            </div>
          </div>

          <!-- DNS Name -->
          <div class="lf">
            <label>DNS Name</label>
            <input
              v-model="form.dns_name"
              type="text"
              class="linp font-mono"
            />
          </div>

          <!-- Description -->
          <div class="lf">
            <label>Description</label>
            <input
              v-model="form.description"
              type="text"
              class="linp"
            />
          </div>

          <!-- Health Check Section -->
          <div class="border-t border-border pt-4 mt-2">
            <p class="text-sm font-medium text-text mb-3">Health Check</p>
            <div class="grid grid-cols-2 gap-4">
              <div class="lf">
                <label>Check Type</label>
                <Listbox v-model="form.health_check_type" as="div">
                  <div class="relative">
                    <ListboxButton class="linp relative cursor-pointer text-left flex items-center" style="padding-right:36px">
                      <span class="block truncate">{{ selectedCheckTypeLabel }}</span>
                      <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-3">
                        <ChevronUpDownIcon class="h-5 w-5" style="color:var(--fg-4)" />
                      </span>
                    </ListboxButton>
                    <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                      <ListboxOptions class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto dx-menu">
                        <ListboxOption v-for="opt in checkTypeOptions" :key="opt.value" :value="opt.value" v-slot="{ active, selected }" as="template">
                          <li :class="{ active }">
                            <span class="flex-1 min-w-0 block truncate">{{ opt.label }}</span>
                            <CheckIcon v-if="selected" class="ml-auto" />
                          </li>
                        </ListboxOption>
                      </ListboxOptions>
                    </transition>
                  </div>
                </Listbox>
              </div>
              <div class="lf">
                <label>Interval</label>
                <Listbox v-model="form.health_check_interval_seconds" as="div">
                  <div class="relative">
                    <ListboxButton class="linp relative cursor-pointer text-left flex items-center" style="padding-right:36px">
                      <span class="block truncate">{{ selectedIntervalLabel }}</span>
                      <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-3">
                        <ChevronUpDownIcon class="h-5 w-5" style="color:var(--fg-4)" />
                      </span>
                    </ListboxButton>
                    <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                      <ListboxOptions class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto dx-menu">
                        <ListboxOption v-for="opt in intervalOptions" :key="opt.value" :value="opt.value" v-slot="{ active, selected }" as="template">
                          <li :class="{ active }">
                            <span class="flex-1 min-w-0 block truncate">{{ opt.label }}</span>
                            <CheckIcon v-if="selected" class="ml-auto" />
                          </li>
                        </ListboxOption>
                      </ListboxOptions>
                    </transition>
                  </div>
                </Listbox>
              </div>
            </div>

            <div v-if="['http_get', 'https_get', 'http_head'].includes(form.health_check_type)" class="lf">
              <label>Health Check Path</label>
              <input
                v-model="form.health_check_path"
                type="text"
                placeholder="/healthz"
                class="linp"
              />
            </div>

            <div v-if="form.health_check_type === 'https_get'" class="lf">
              <button
                type="button"
                @click="form.health_check_skip_tls = !form.health_check_skip_tls"
                style="display:flex;align-items:center;gap:11px;width:100%;text-align:left;background:transparent;border:none;padding:0;cursor:pointer"
              >
                <span
                  :style="{
                    flex: 'none', width: '40px', height: '23px', borderRadius: '999px',
                    background: form.health_check_skip_tls ? 'var(--teal)' : 'var(--line-2)',
                    position: 'relative', transition: 'background .15s'
                  }"
                >
                  <span
                    :style="{
                      position: 'absolute', top: '2px', left: form.health_check_skip_tls ? '19px' : '2px',
                      width: '19px', height: '19px', borderRadius: '50%', background: '#fff',
                      transition: 'left .15s', boxShadow: '0 1px 3px rgba(0,0,0,.35)'
                    }"
                  ></span>
                </span>
                <span>
                  <span style="display:block;font-size:12.5px;font-weight:500;color:var(--fg-2)">Skip TLS verification</span>
                  <small style="display:block;font-size:11.5px;color:var(--fg-4);margin-top:3px">Accept self-signed / internal-CA certificates for this service's HTTPS health check.</small>
                </span>
              </button>
            </div>

            <!-- Last error display -->
            <div v-if="service?.health_last_error && service?.health_status !== 'healthy'" class="mt-1 p-3 rounded-lg" style="background:rgba(238,66,61,.08);border:1px solid rgba(238,66,61,.22)">
              <p class="text-xs font-medium" style="color:var(--danger-fg)">Last Error</p>
              <p class="text-xs mt-1" style="color:var(--danger-fg);opacity:.85">{{ service.health_last_error }}</p>
            </div>
          </div>

          <!-- Tags -->
          <div class="lf">
            <label>Tags (comma-separated)</label>
            <input
              v-model="form.tagsInput"
              type="text"
              placeholder="e.g., production, critical"
              class="linp"
            />
          </div>

          <!-- Health History -->
          <div v-if="healthHistory.length > 0" class="border-t border-border pt-4 mt-2">
            <p class="text-xs font-medium uppercase mb-2" style="color:var(--fg-3);font-family:var(--mono);letter-spacing:.05em">Health Check History (last 24h)</p>
            <div class="overflow-x-auto">
              <table class="tbl" style="font-size:13px">
                <thead>
                  <tr>
                    <th>Time</th>
                    <th>Status</th>
                    <th>Response</th>
                    <th>Error</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="entry in healthHistory" :key="entry.id">
                    <td class="mono-cell">{{ formatTime(entry.checked_at) }}</td>
                    <td>
                      <span class="font-medium capitalize" :style="{ color: entry.status === 'healthy' ? 'var(--ok-fg)' : 'var(--danger-fg)' }">
                        {{ entry.status }}
                      </span>
                    </td>
                    <td class="mono-cell">{{ entry.response_time_ms ? entry.response_time_ms + 'ms' : '--' }}</td>
                    <td class="text-xs truncate max-w-[200px]" style="color:var(--fg-4)">{{ entry.error_message || '--' }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>

        <!-- Footer -->
        <div class="px-6 py-4 border-t border-border flex items-center justify-between">
          <div class="flex items-center gap-3">
            <button
              v-if="service?.health_check_type !== 'none'"
              @click="triggerHealthCheck"
              :disabled="checking"
              class="btn btn-sm btn-ghost"
            >
              {{ checking ? 'Checking...' : 'Check Now' }}
            </button>
            <button
              @click="confirmDelete"
              class="btn btn-sm btn-danger"
            >
              Delete
            </button>
          </div>
          <div class="flex items-center gap-3">
            <button
              @click="$emit('close')"
              class="btn btn-sm btn-ghost"
            >
              Cancel
            </button>
            <button
              @click="saveService"
              :disabled="!isValid || saving"
              class="btn btn-sm btn-primary"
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
import { XMarkIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api.js'
import { useToast } from '@/composables/useToast'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'
import NumberInput from '@/components/ui/NumberInput.vue'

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
  health_check_skip_tls: false,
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

const healthDotKind = computed(() => {
  switch (props.service?.health_status) {
    case 'healthy': return 'ok'
    case 'unhealthy': return 'bad'
    case 'degraded': return 'warn'
    default: return 'unknown'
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
  form.health_check_skip_tls = s.health_check_skip_tls || false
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
        health_check_skip_tls: form.health_check_skip_tls,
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

<style scoped>
/* ===== form fields (mockup .lf / .linp) ===== */
.lf{margin-bottom:18px}
.lf>label{display:block;font-size:12.5px;font-weight:500;color:var(--fg-2);margin-bottom:7px}
.linp{width:100%;font-family:var(--sans);font-size:14px;color:var(--fg);background:var(--surface-2);border:1px solid var(--line-2);border-radius:10px;padding:11px 13px;transition:border-color .2s,box-shadow .2s;outline:none}
:global(body.light) .linp{background:#fff}
.linp::placeholder{color:var(--fg-4)}
.linp:focus{border-color:var(--teal);box-shadow:0 0 0 3px rgba(0,205,171,.16)}

/* ===== health dot (mockup .hd) ===== */
.hd{width:9px;height:9px;border-radius:50%;flex:none;display:inline-block}
.hd.ok{background:var(--ok-fg);box-shadow:0 0 7px var(--ok-fg)}
.hd.bad{background:var(--danger-fg);box-shadow:0 0 7px var(--danger-fg)}
.hd.warn{background:var(--warn-fg);box-shadow:0 0 7px var(--warn-fg)}
.hd.unknown{background:var(--fg-4)}

/* ===== dropdown menu (mockup .dx-menu) ===== */
.dx-menu{min-width:220px;background:var(--card);border:1px solid var(--line-2);border-radius:12px;box-shadow:0 22px 50px -18px rgba(0,0,0,.6);overflow:hidden;padding:7px}
:global(body.light) .dx-menu{background:#fff}
.dx-menu :deep(li){display:flex;align-items:center;gap:11px;width:100%;font-size:13.5px;color:var(--fg-2);padding:11px 13px;border-radius:9px;background:transparent;cursor:pointer;text-align:left;transition:.15s;list-style:none}
.dx-menu :deep(li.active){background:rgba(0,205,171,.1);color:var(--teal)}
.dx-menu :deep(svg){width:16px;height:16px;flex:none}

/* ===== mono cells in history table ===== */
.mono-cell{font-family:var(--mono);font-size:12.5px;color:var(--fg-2)}
</style>

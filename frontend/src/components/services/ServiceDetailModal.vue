<template>
  <TransitionRoot as="template" :show="open">
    <Dialog as="div" class="relative z-50" @close="$emit('close')">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-overlay transition-opacity" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 overflow-y-auto">
        <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
          <TransitionChild
            as="template"
            enter="ease-out duration-300"
            enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            enter-to="opacity-100 translate-y-0 sm:scale-100"
            leave="ease-in duration-200"
            leave-from="opacity-100 translate-y-0 sm:scale-100"
            leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
          >
            <DialogPanel class="dlg dlg--lg">
              <!-- ================= HEADER ================= -->
              <div class="dlg-head">
                <span class="gi">
                  <ServerStackIcon aria-hidden="true" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> SERVICES <span class="br">]</span></span>
                  <DialogTitle as="h3">Edit Service</DialogTitle>
                  <p class="sub" style="font-family:var(--mono)">{{ service?.dns_name }}</p>
                  <div class="flex items-center gap-2 mt-2">
                    <span class="hd" :class="healthDotKind"></span>
                    <span class="text-sm capitalize" style="color:var(--fg-3)">{{ service?.health_status || 'unknown' }}</span>
                  </div>
                </div>
                <button type="button" class="x" aria-label="Close" @click="$emit('close')">
                  <XMarkIcon aria-hidden="true" />
                </button>
              </div>

              <!-- ================= BODY ================= -->
              <div class="dlg-body">
                <!-- Service Name & Protocol -->
                <div class="f2">
                  <div>
                    <label class="flabel">Service Name <span class="req">*</span></label>
                    <input
                      v-model="form.service_name"
                      type="text"
                      required
                      class="inp"
                    />
                  </div>
                  <div>
                    <label class="flabel">Protocol <span class="req">*</span></label>
                    <Listbox v-model="form.protocol" as="div">
                      <div class="relative">
                        <ListboxButton class="sel selbtn">
                          <span class="truncate uppercase">{{ form.protocol }}</span>
                          <ChevronDownIcon class="selchev" aria-hidden="true" />
                        </ListboxButton>
                        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                          <ListboxOptions class="seldrop">
                            <ListboxOption v-for="opt in protocolOptions" :key="opt.value" :value="opt.value" v-slot="{ active, selected }" as="template">
                              <li :class="['selopt', active ? 'selopt-active' : '', selected ? 'selopt-sel' : '']">
                                <span class="truncate">{{ opt.label }}</span>
                                <CheckIcon v-if="selected" class="selopt-check" aria-hidden="true" />
                              </li>
                            </ListboxOption>
                          </ListboxOptions>
                        </transition>
                      </div>
                    </Listbox>
                  </div>
                </div>

                <!-- IP & Port -->
                <div class="f2">
                  <div>
                    <label class="flabel">Internal IP <span class="req">*</span></label>
                    <input
                      v-model="form.internal_ip"
                      type="text"
                      required
                      class="inp mono"
                    />
                  </div>
                  <div>
                    <label class="flabel">Port <span class="req">*</span></label>
                    <NumberInput
                      v-model="form.port"
                      :min="1"
                      :max="65535"
                      input-class="font-mono"
                    />
                  </div>
                </div>

                <!-- DNS Name -->
                <div style="margin-bottom:18px">
                  <label class="flabel">DNS Name</label>
                  <input
                    v-model="form.dns_name"
                    type="text"
                    class="inp mono"
                  />
                </div>

                <!-- Description -->
                <div style="margin-bottom:18px">
                  <label class="flabel">Description</label>
                  <input
                    v-model="form.description"
                    type="text"
                    class="inp"
                  />
                </div>

                <!-- Health Check Section -->
                <div class="dlg-sec" style="margin-top:26px;padding-top:26px;border-top:1px solid var(--line)">
                  <div class="sec-t">Health Check</div>
                  <div class="f2">
                    <div>
                      <label class="flabel">Check Type</label>
                      <Listbox v-model="form.health_check_type" as="div">
                        <div class="relative">
                          <ListboxButton class="sel selbtn">
                            <span class="truncate">{{ selectedCheckTypeLabel }}</span>
                            <ChevronDownIcon class="selchev" aria-hidden="true" />
                          </ListboxButton>
                          <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                            <ListboxOptions class="seldrop">
                              <ListboxOption v-for="opt in checkTypeOptions" :key="opt.value" :value="opt.value" v-slot="{ active, selected }" as="template">
                                <li :class="['selopt', active ? 'selopt-active' : '', selected ? 'selopt-sel' : '']">
                                  <span class="truncate">{{ opt.label }}</span>
                                  <CheckIcon v-if="selected" class="selopt-check" aria-hidden="true" />
                                </li>
                              </ListboxOption>
                            </ListboxOptions>
                          </transition>
                        </div>
                      </Listbox>
                    </div>
                    <div>
                      <label class="flabel">Interval</label>
                      <Listbox v-model="form.health_check_interval_seconds" as="div">
                        <div class="relative">
                          <ListboxButton class="sel selbtn">
                            <span class="truncate">{{ selectedIntervalLabel }}</span>
                            <ChevronDownIcon class="selchev" aria-hidden="true" />
                          </ListboxButton>
                          <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                            <ListboxOptions class="seldrop">
                              <ListboxOption v-for="opt in intervalOptions" :key="opt.value" :value="opt.value" v-slot="{ active, selected }" as="template">
                                <li :class="['selopt', active ? 'selopt-active' : '', selected ? 'selopt-sel' : '']">
                                  <span class="truncate">{{ opt.label }}</span>
                                  <CheckIcon v-if="selected" class="selopt-check" aria-hidden="true" />
                                </li>
                              </ListboxOption>
                            </ListboxOptions>
                          </transition>
                        </div>
                      </Listbox>
                    </div>
                  </div>

                  <div v-if="['http_get', 'https_get', 'http_head'].includes(form.health_check_type)" style="margin-top:18px">
                    <label class="flabel">Health Check Path</label>
                    <input
                      v-model="form.health_check_path"
                      type="text"
                      placeholder="/healthz"
                      class="inp"
                    />
                  </div>

                  <div v-if="form.health_check_type === 'https_get'" class="flex items-center justify-between" style="margin-top:18px">
                    <div>
                      <p class="text-sm font-medium text-text">Skip TLS verification</p>
                      <p class="fhint" style="margin-top:3px">Accept self-signed / internal-CA certificates for this service's HTTPS health check.</p>
                    </div>
                    <button
                      type="button"
                      role="switch"
                      :aria-checked="form.health_check_skip_tls"
                      :class="['tg', form.health_check_skip_tls ? 'on' : '']"
                      @click="form.health_check_skip_tls = !form.health_check_skip_tls"
                    ></button>
                  </div>

                  <!-- Last error display -->
                  <div v-if="service?.health_last_error && service?.health_status !== 'healthy'" class="mt-3 p-3 rounded-lg" style="background:rgba(238,66,61,.08);border:1px solid rgba(238,66,61,.22)">
                    <p class="text-xs font-medium" style="color:var(--danger-fg)">Last Error</p>
                    <p class="text-xs mt-1" style="color:var(--danger-fg);opacity:.85">{{ service.health_last_error }}</p>
                  </div>
                </div>

                <!-- Access: only what goes through the reverse proxy -->
                <div v-if="!['tcp', 'udp'].includes(form.protocol)" class="dlg-sec" style="margin-top:26px;padding-top:26px;border-top:1px solid var(--line)">
                  <div class="flex items-center justify-between">
                    <div>
                      <p class="text-sm font-medium text-text">Open without an access rule</p>
                      <p class="fhint" style="margin-top:3px">While the network has no rule in Access Control, everyone who reaches the gateway can open this service. Off: nobody can until there is a rule.</p>
                    </div>
                    <button
                      type="button"
                      role="switch"
                      aria-label="Open without an access rule"
                      :aria-checked="form.open_without_rules"
                      :class="['tg', form.open_without_rules ? 'on' : '']"
                      @click="form.open_without_rules = !form.open_without_rules"
                    ></button>
                  </div>
                </div>

                <!-- Tags -->
                <div class="dlg-sec" style="margin-top:26px;padding-top:26px;border-top:1px solid var(--line)">
                  <label class="flabel">Tags <span class="opt">(comma-separated)</span></label>
                  <input
                    v-model="form.tagsInput"
                    type="text"
                    placeholder="e.g., production, critical"
                    class="inp"
                  />
                </div>

                <!-- Health History -->
                <div v-if="healthHistory.length > 0" class="dlg-sec" style="margin-top:26px;padding-top:26px;border-top:1px solid var(--line)">
                  <div class="sec-t">Latest Health Checks</div>
                  <div class="overflow-x-auto">
                    <table class="tbl" style="font-size:13px">
                      <thead>
                        <tr>
                          <th>Time</th>
                          <th>Site</th>
                          <th>Status</th>
                          <th>Response</th>
                          <th>Error</th>
                        </tr>
                      </thead>
                      <tbody>
                        <tr v-for="entry in healthHistory" :key="entry.id">
                          <td class="mono-cell">{{ formatTime(entry.checked_at) }}</td>
                          <td class="mono-cell">{{ entry.agent_id }}</td>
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

              <!-- ================= FOOTER ================= -->
              <div class="dlg-foot">
                <div class="foot-btns">
                  <button
                    v-if="service?.health_check_type !== 'none'"
                    type="button"
                    class="btn btn-ghost"
                    :disabled="checking"
                    @click="triggerHealthCheck"
                  >
                    {{ checking ? 'Checking...' : 'Check Now' }}
                  </button>
                  <button type="button" class="btn btn-danger" @click="confirmDelete">Delete</button>
                </div>
                <div class="foot-btns">
                  <button type="button" class="btn btn-ghost" @click="$emit('close')">Cancel</button>
                  <button
                    type="button"
                    class="btn btn-primary"
                    :disabled="!isValid || saving"
                    :class="!isValid || saving ? 'btn-disabled' : ''"
                    @click="saveService"
                  >
                    {{ saving ? 'Saving...' : 'Save Changes' }}
                  </button>
                </div>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>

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
import { tr } from '@/i18n'
import { showTime } from '@/utils/dateTime'
import { ref, reactive, computed, watch } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot, Listbox, ListboxButton, ListboxOption, ListboxOptions } from '@headlessui/vue'
import { ServerStackIcon, XMarkIcon, ChevronDownIcon, CheckIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api.js'
import { useToast } from '@/composables/useToast'
import { apiErrorText } from '@/utils/apiErrorText'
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
  open_without_rules: false,
  health_check_interval_seconds: 30,
  health_check_timeout_seconds: 5,
  tagsInput: ''
})

const protocolOptions = [
  { value: 'tcp', label: tr('TCP') },
  { value: 'udp', label: tr('UDP') },
  { value: 'http', label: tr('HTTP') },
  { value: 'https', label: tr('HTTPS') },
  { value: 'grpc', label: 'gRPC' }
]

const checkTypeOptions = [
  { value: 'none', label: tr('None') },
  { value: 'tcp_port', label: tr('TCP Port') },
  { value: 'http_get', label: tr('HTTP GET') },
  { value: 'https_get', label: tr('HTTPS GET') },
  { value: 'http_head', label: tr('HTTP HEAD') },
  { value: 'icmp_ping', label: tr('ICMP Ping') }
]

const intervalOptions = [
  { value: 15, label: tr('15 seconds') },
  { value: 30, label: tr('30 seconds') },
  { value: 60, label: tr('1 minute') },
  { value: 300, label: tr('5 minutes') }
]

const selectedCheckTypeLabel = computed(() => {
  const opt = checkTypeOptions.find(o => o.value === form.health_check_type)
  return opt ? opt.label : tr('None')
})

const selectedIntervalLabel = computed(() => {
  const opt = intervalOptions.find(o => o.value === form.health_check_interval_seconds)
  return opt ? opt.label : tr('30 seconds')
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
  form.health_check_path = s.health_check_path || ''
  form.health_check_skip_tls = s.health_check_skip_tls || false
  form.open_without_rules = s.open_without_rules || false
  form.health_check_interval_seconds = s.health_check_interval_seconds || 30
  form.health_check_timeout_seconds = s.health_check_timeout_seconds || 5
  form.tagsInput = (s.tags || []).join(', ')
}

// The service can be saved while the reverse proxy refuses the new configuration.
const reportSaved = (response, message) => {
  if (response?.warning) addToast(response.warning, 'warning')
  else addToast(message, 'success')
}

const saveService = async () => {
  if (!props.service?.id || !isValid.value || saving.value) return
  saving.value = true

  try {
    const tags = form.tagsInput
      ? form.tagsInput.split(',').map(t => t.trim()).filter(Boolean)
      : []

    const response = await apiRequest(`/api/v1/services/${props.service.id}`, {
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
        open_without_rules: form.open_without_rules,
        health_check_interval_seconds: form.health_check_interval_seconds,
        health_check_timeout_seconds: form.health_check_timeout_seconds,
        tags
      }
    })

    reportSaved(response, tr('Service updated successfully'))
    emit('updated')
    emit('close')
  } catch (err) {
    addToast(tr('Failed to update service: {0}', [apiErrorText(err)]), 'error')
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
    addToast(tr('Health check triggered'), 'success')
    setTimeout(loadHealthHistory, 3000)
  } catch (err) {
    addToast(tr('Failed to trigger health check: {0}', [apiErrorText(err)]), 'error')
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
    const response = await apiRequest(`/api/v1/services/${props.service.id}`, { method: 'DELETE' })
    reportSaved(response, tr('Service deleted successfully'))
    emit('deleted')
    emit('close')
  } catch (err) {
    addToast(tr('Failed to delete service: {0}', [apiErrorText(err)]), 'error')
  }
}

const formatTime = (dateStr) => {
  if (!dateStr) return '--'
  return showTime(dateStr)
}

watch(() => props.open, (val) => {
  if (val && props.service) {
    populateForm()
    loadHealthHistory()
  }
})
</script>

<style scoped>
/* ===== health dot (mockup .hd) ===== */
.hd{width:9px;height:9px;border-radius:50%;flex:none;display:inline-block}
.hd.ok{background:var(--ok-fg);box-shadow:0 0 7px var(--ok-fg)}
.hd.bad{background:var(--danger-fg);box-shadow:0 0 7px var(--danger-fg)}
.hd.warn{background:var(--warn-fg);box-shadow:0 0 7px var(--warn-fg)}
.hd.unknown{background:var(--fg-4)}

/* ===== mono cells in history table ===== */
.mono-cell{font-family:var(--mono);font-size:12.5px;color:var(--fg-2)}
</style>

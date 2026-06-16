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
              <h3 class="text-lg font-semibold text-text">Add Service</h3>
              <p class="mt-1 text-sm" style="color:var(--fg-3)">Register a service for health monitoring, split-DNS, and Nginx reverse proxy</p>
            </div>
            <button type="button" class="rounded-[8px] focus:outline-none focus:ring-2 focus:ring-[var(--teal)]" style="color:var(--fg-3)" @mouseover="$event.currentTarget.style.color='var(--fg)'" @mouseout="$event.currentTarget.style.color='var(--fg-3)'" @click="$emit('close')">
              <XMarkIcon class="h-6 w-6" />
            </button>
          </div>
        </div>

        <!-- Form -->
        <form @submit.prevent="handleSubmit" class="px-6 py-6">
          <!-- Network Dropdown -->
          <div class="lf">
            <label>Network *</label>
            <Listbox v-model="form.network_id" as="div">
              <div class="relative">
                <ListboxButton class="linp relative cursor-pointer text-left flex items-center" style="padding-right:36px">
                  <span class="block truncate">{{ selectedNetworkLabel }}</span>
                  <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-3">
                    <ChevronUpDownIcon class="h-5 w-5" style="color:var(--fg-4)" />
                  </span>
                </ListboxButton>
                <transition
                  enter-active-class="transition ease-out duration-100"
                  enter-from-class="transform opacity-0 scale-95"
                  enter-to-class="transform opacity-100 scale-100"
                  leave-active-class="transition ease-in duration-75"
                  leave-from-class="transform opacity-100 scale-100"
                  leave-to-class="transform opacity-0 scale-95"
                >
                  <ListboxOptions class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto dx-menu">
                    <ListboxOption v-for="net in sortedNetworks" :key="net.id" :value="net.id" v-slot="{ active, selected }" as="template">
                      <li :class="{ active }">
                        <span class="flex-1 min-w-0 block truncate">{{ net.name }} ({{ net.cidr }})</span>
                        <CheckIcon v-if="selected" class="ml-auto" />
                      </li>
                    </ListboxOption>
                  </ListboxOptions>
                </transition>
              </div>
            </Listbox>
          </div>

          <div class="grid grid-cols-2 gap-4">
            <div class="lf">
              <label>Service Name *</label>
              <input
                v-model="form.service_name"
                type="text"
                required
                placeholder="e.g., GitLab"
                class="linp"
              />
            </div>
            <!-- Protocol Dropdown -->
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
                  <transition
                    enter-active-class="transition ease-out duration-100"
                    enter-from-class="transform opacity-0 scale-95"
                    enter-to-class="transform opacity-100 scale-100"
                    leave-active-class="transition ease-in duration-75"
                    leave-from-class="transform opacity-100 scale-100"
                    leave-to-class="transform opacity-0 scale-95"
                  >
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

          <div class="grid grid-cols-2 gap-4">
            <div class="lf">
              <label>Internal IP *</label>
              <input
                v-model="form.internal_ip"
                type="text"
                required
                placeholder="e.g., 10.0.1.50"
                class="linp font-mono"
              />
            </div>
            <div class="lf">
              <label>Port *</label>
              <div class="relative">
                <input
                  type="text"
                  inputmode="numeric"
                  :value="form.port"
                  @input="onPortInput($event)"
                  class="linp font-mono [appearance:textfield]"
                  style="padding-right:40px"
                />
                <div class="absolute inset-y-0 right-0 flex flex-col">
                  <button
                    type="button"
                    @click="adjustPort(1)"
                    class="flex-1 flex items-center justify-center px-2 text-text-tertiary hover:text-text transition-colors"
                  >
                    <ChevronUpIcon class="h-3 w-3" />
                  </button>
                  <button
                    type="button"
                    @click="adjustPort(-1)"
                    class="flex-1 flex items-center justify-center px-2 text-text-tertiary hover:text-text transition-colors"
                  >
                    <ChevronDownIcon class="h-3 w-3" />
                  </button>
                </div>
              </div>
            </div>
          </div>

          <!-- DNS Name -->
          <div class="lf">
            <label>DNS Name *</label>
            <div class="flex items-stretch gap-0">
              <input
                v-model="form.dns_hostname"
                type="text"
                required
                placeholder="e.g., gitlab"
                class="linp font-mono"
                style="border-top-right-radius:0;border-bottom-right-radius:0;border-right:0"
              />
              <span class="inline-flex items-center px-2 font-mono text-sm" style="color:var(--fg-3);background:var(--surface-2);border:1px solid var(--line-2);border-left:0;border-right:0">.</span>
              <div class="relative min-w-[180px]">
                <Listbox v-model="form.dns_suffix" as="div">
                  <ListboxButton class="linp relative cursor-pointer text-left flex items-center font-mono h-full" style="padding-right:32px;border-top-left-radius:0;border-bottom-left-radius:0">
                    <span class="block truncate">{{ form.dns_suffix }}</span>
                    <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                      <ChevronUpDownIcon class="h-4 w-4" style="color:var(--fg-4)" />
                    </span>
                  </ListboxButton>
                  <transition
                    enter-active-class="transition ease-out duration-100"
                    enter-from-class="transform opacity-0 scale-95"
                    enter-to-class="transform opacity-100 scale-100"
                    leave-active-class="transition ease-in duration-75"
                    leave-from-class="transform opacity-100 scale-100"
                    leave-to-class="transform opacity-0 scale-95"
                  >
                    <ListboxOptions class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto dx-menu">
                      <ListboxOption v-for="suffix in domainSuffixes" :key="suffix" :value="suffix" v-slot="{ active, selected }" as="template">
                        <li :class="{ active }" class="font-mono">
                          <span class="flex-1 min-w-0 block truncate">{{ suffix }}</span>
                          <CheckIcon v-if="selected" class="ml-auto" />
                        </li>
                      </ListboxOption>
                    </ListboxOptions>
                  </transition>
                </Listbox>
              </div>
            </div>
            <p v-if="computedDNSName" class="mt-1.5 text-xs font-mono" style="color:var(--fg-4)">
              FQDN: {{ computedDNSName }}
            </p>
          </div>

          <div class="lf">
            <label>Description</label>
            <input
              v-model="form.description"
              type="text"
              placeholder="Optional description"
              class="linp"
            />
          </div>

          <!-- Health Check Section -->
          <div class="border-t border-border pt-4 mt-2">
            <p class="text-sm font-medium text-text mb-3">Health Check</p>
            <div class="grid grid-cols-2 gap-4">
              <!-- Check Type Dropdown -->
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
                    <transition
                      enter-active-class="transition ease-out duration-100"
                      enter-from-class="transform opacity-0 scale-95"
                      enter-to-class="transform opacity-100 scale-100"
                      leave-active-class="transition ease-in duration-75"
                      leave-from-class="transform opacity-100 scale-100"
                      leave-to-class="transform opacity-0 scale-95"
                    >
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

              <!-- Interval Dropdown -->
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
                    <transition
                      enter-active-class="transition ease-out duration-100"
                      enter-from-class="transform opacity-0 scale-95"
                      enter-to-class="transform opacity-100 scale-100"
                      leave-active-class="transition ease-in duration-75"
                      leave-from-class="transform opacity-100 scale-100"
                      leave-to-class="transform opacity-0 scale-95"
                    >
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

            <div v-if="form.health_check_type === 'https_get'" class="lf" style="margin-bottom:0">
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
          </div>

          <div class="lf" style="margin-bottom:0">
            <label>Tags (optional, comma-separated)</label>
            <input
              v-model="form.tagsInput"
              type="text"
              placeholder="e.g., production, critical"
              class="linp"
            />
          </div>
        </form>

        <!-- Footer -->
        <div class="px-6 py-4 border-t border-border flex justify-end items-center gap-3">
          <button
            @click="$emit('close')"
            class="btn btn-sm btn-ghost"
          >
            Cancel
          </button>
          <button
            @click="handleSubmit"
            :disabled="!isValid || submitting"
            class="btn btn-sm btn-primary"
          >
            {{ submitting ? 'Creating...' : 'Create Service' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { Listbox, ListboxButton, ListboxOption, ListboxOptions } from '@headlessui/vue'
import { ChevronUpDownIcon, CheckIcon } from '@heroicons/vue/20/solid'
import { ChevronUpIcon, ChevronDownIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api.js'
import { useToast } from '@/composables/useToast'

const props = defineProps({
  open: { type: Boolean, default: false }
})

const emit = defineEmits(['close', 'created'])
const { addToast } = useToast()
const submitting = ref(false)
const networks = ref([])
const domainSuffixes = ref(['privycs.internal'])

const form = reactive({
  network_id: '',
  service_name: '',
  protocol: 'https',
  internal_ip: '',
  port: 443,
  dns_hostname: '',
  dns_suffix: 'privycs.internal',
  description: '',
  health_check_type: 'none',
  health_check_path: '/healthz',
  health_check_skip_tls: false,
  health_check_interval_seconds: 30,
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

const sortedNetworks = computed(() =>
  [...(networks.value ?? [])].sort((a, b) =>
    String(a.name ?? '').localeCompare(String(b.name ?? ''), undefined, { sensitivity: 'base', numeric: true })
  )
)

const selectedNetworkLabel = computed(() => {
  if (!form.network_id) return 'Select a network'
  const net = networks.value.find(n => n.id === form.network_id)
  return net ? `${net.name} (${net.cidr})` : 'Select a network'
})

const selectedCheckTypeLabel = computed(() => {
  const opt = checkTypeOptions.find(o => o.value === form.health_check_type)
  return opt ? opt.label : 'None'
})

const selectedIntervalLabel = computed(() => {
  const opt = intervalOptions.find(o => o.value === form.health_check_interval_seconds)
  return opt ? opt.label : '30 seconds'
})

const computedDNSName = computed(() => {
  if (!form.dns_hostname) return ''
  const hostname = form.dns_hostname.toLowerCase().replace(/[^a-z0-9.-]/g, '-').replace(/-+/g, '-').replace(/^-|-$/g, '')
  return `${hostname}.${form.dns_suffix}`
})

const isValid = computed(() => {
  return form.network_id && form.service_name && form.internal_ip && form.port > 0 && form.dns_hostname
})

// Port controls
const onPortInput = (event) => {
  const val = parseInt(event.target.value, 10)
  if (!isNaN(val) && val >= 1 && val <= 65535) {
    form.port = val
  }
}

const adjustPort = (delta) => {
  const next = form.port + delta
  if (next >= 1 && next <= 65535) {
    form.port = next
  }
}

const loadNetworks = async () => {
  try {
    const response = await apiRequest('/api/v1/networks')
    networks.value = response.networks || response || []
  } catch (err) {
    console.error('Failed to load networks:', err)
  }
}

const loadDomainSuffixes = async () => {
  try {
    const data = await apiRequest('/api/v1/settings/dns')
    if (data?.settings?.domain_suffixes?.length) {
      domainSuffixes.value = data.settings.domain_suffixes
      form.dns_suffix = data.settings.domain_suffixes[0]
    }
  } catch (err) {
    console.error('Failed to load domain suffixes:', err)
  }
}

const handleSubmit = async () => {
  if (!isValid.value || submitting.value) return
  submitting.value = true

  try {
    const tags = form.tagsInput
      ? form.tagsInput.split(',').map(t => t.trim()).filter(Boolean)
      : []

    await apiRequest('/api/v1/services', {
      method: 'POST',
      data: {
        network_id: form.network_id,
        service_name: form.service_name,
        description: form.description,
        protocol: form.protocol,
        port: form.port,
        internal_ip: form.internal_ip,
        dns_name: computedDNSName.value,
        health_check_type: form.health_check_type,
        health_check_path: form.health_check_path,
        health_check_skip_tls: form.health_check_skip_tls,
        health_check_interval_seconds: form.health_check_interval_seconds,
        health_check_timeout_seconds: 5,
        tags
      }
    })

    addToast('Service created successfully', 'success')
    emit('created')
    emit('close')

    // Reset form
    form.service_name = ''
    form.dns_hostname = ''
    form.description = ''
    form.internal_ip = ''
    form.port = 443
    form.tagsInput = ''
    form.health_check_type = 'none'
    form.health_check_skip_tls = false
  } catch (err) {
    addToast(`Failed to create service: ${err.message}`, 'error')
  } finally {
    submitting.value = false
  }
}

onMounted(() => {
  loadNetworks()
  loadDomainSuffixes()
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

/* ===== dropdown menu (mockup .dx-menu) ===== */
.dx-menu{min-width:220px;background:var(--card);border:1px solid var(--line-2);border-radius:12px;box-shadow:0 22px 50px -18px rgba(0,0,0,.6);overflow:hidden;padding:7px}
:global(body.light) .dx-menu{background:#fff}
.dx-menu :deep(li){display:flex;align-items:center;gap:11px;width:100%;font-size:13.5px;color:var(--fg-2);padding:11px 13px;border-radius:9px;background:transparent;cursor:pointer;text-align:left;transition:.15s;list-style:none}
.dx-menu :deep(li.active){background:rgba(0,205,171,.1);color:var(--teal)}
.dx-menu :deep(svg){width:16px;height:16px;flex:none}
</style>

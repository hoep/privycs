<template>
  <div v-if="open" class="fixed inset-0 z-50 overflow-y-auto" role="dialog">
    <div class="fixed inset-0 bg-black bg-opacity-50" @click="$emit('close')"></div>
    <div class="flex min-h-full items-center justify-center p-4">
      <div class="relative w-full max-w-lg transform rounded-lg bg-surface shadow-xl border border-border">
        <!-- Header -->
        <div class="px-6 py-4 border-b border-border">
          <h3 class="text-lg font-semibold text-text">Add Service</h3>
          <p class="mt-1 text-sm text-text-secondary">Register a service for health monitoring, split-DNS, and Nginx reverse proxy</p>
        </div>

        <!-- Form -->
        <form @submit.prevent="handleSubmit" class="px-6 py-4 space-y-4 max-h-[60vh] overflow-y-auto">
          <!-- Network Dropdown -->
          <div>
            <label class="block text-sm font-medium text-text mb-1">Network *</label>
            <Listbox v-model="form.network_id" as="div">
              <div class="relative mt-1">
                <ListboxButton class="relative w-full cursor-pointer rounded-md bg-surface py-1.5 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm sm:leading-6">
                  <span class="block truncate">{{ selectedNetworkLabel }}</span>
                  <span class="pointer-events-none absolute inset-y-0 right-0 ml-3 flex items-center pr-2">
                    <ChevronUpDownIcon class="h-5 w-5 text-text-secondary" />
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
                  <ListboxOptions class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                    <ListboxOption v-for="net in networks" :key="net.id" :value="net.id" v-slot="{ active, selected }" as="template">
                      <li :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-pointer select-none py-2 pl-3 pr-9']">
                        <span :class="[selected ? 'font-semibold' : 'font-normal', 'block truncate']">
                          {{ net.name }} ({{ net.cidr }})
                        </span>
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

          <div class="grid grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium text-text mb-1">Service Name *</label>
              <input
                v-model="form.service_name"
                type="text"
                required
                placeholder="e.g., GitLab"
                class="w-full rounded-md border-0 py-1.5 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-primary-600 bg-surface text-sm sm:leading-6 placeholder-text-tertiary"
              />
            </div>
            <!-- Protocol Dropdown -->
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
                  <transition
                    enter-active-class="transition ease-out duration-100"
                    enter-from-class="transform opacity-0 scale-95"
                    enter-to-class="transform opacity-100 scale-100"
                    leave-active-class="transition ease-in duration-75"
                    leave-from-class="transform opacity-100 scale-100"
                    leave-to-class="transform opacity-0 scale-95"
                  >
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

          <div class="grid grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium text-text mb-1">Internal IP *</label>
              <input
                v-model="form.internal_ip"
                type="text"
                required
                placeholder="e.g., 10.0.1.50"
                class="w-full rounded-md border-0 py-1.5 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-primary-600 bg-surface text-sm sm:leading-6 placeholder-text-tertiary font-mono"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-text mb-1">Port *</label>
              <div class="relative">
                <input
                  type="text"
                  inputmode="numeric"
                  :value="form.port"
                  @input="onPortInput($event)"
                  class="block w-full rounded-md border-0 py-1.5 pl-3 pr-10 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-primary-600 bg-surface font-mono text-sm sm:leading-6 [appearance:textfield]"
                />
                <div class="absolute inset-y-0 right-0 flex flex-col border-l border-border">
                  <button
                    type="button"
                    @click="adjustPort(1)"
                    class="flex-1 flex items-center justify-center px-1.5 text-text-tertiary hover:text-text hover:bg-surface-tertiary rounded-tr-md transition-colors"
                  >
                    <ChevronUpIcon class="h-3 w-3" />
                  </button>
                  <button
                    type="button"
                    @click="adjustPort(-1)"
                    class="flex-1 flex items-center justify-center px-1.5 text-text-tertiary hover:text-text hover:bg-surface-tertiary rounded-br-md border-t border-border transition-colors"
                  >
                    <ChevronDownIcon class="h-3 w-3" />
                  </button>
                </div>
              </div>
            </div>
          </div>

          <!-- DNS Name -->
          <div>
            <label class="block text-sm font-medium text-text mb-1">DNS Name *</label>
            <div class="flex items-center gap-0">
              <input
                v-model="form.dns_hostname"
                type="text"
                required
                placeholder="e.g., gitlab"
                class="flex-1 min-w-0 rounded-l-md border-0 py-1.5 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-primary-600 bg-surface font-mono text-sm sm:leading-6 placeholder-text-tertiary"
              />
              <span class="inline-flex items-center px-2 py-1.5 text-sm text-text-secondary bg-surface-secondary ring-1 ring-inset ring-border font-mono">.</span>
              <div class="relative min-w-[180px]">
                <Listbox v-model="form.dns_suffix" as="div">
                  <ListboxButton class="relative w-full cursor-pointer rounded-r-md bg-surface py-1.5 pl-3 pr-8 text-left text-text ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm sm:leading-6 font-mono">
                    <span class="block truncate">{{ form.dns_suffix }}</span>
                    <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-1.5">
                      <ChevronUpDownIcon class="h-4 w-4 text-text-secondary" />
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
                    <ListboxOptions class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                      <ListboxOption v-for="suffix in domainSuffixes" :key="suffix" :value="suffix" v-slot="{ active, selected }" as="template">
                        <li :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-pointer select-none py-2 pl-3 pr-9 font-mono']">
                          <span :class="[selected ? 'font-semibold' : 'font-normal', 'block truncate']">{{ suffix }}</span>
                          <span v-if="selected" :class="[active ? 'text-white' : 'text-primary-600']" class="absolute inset-y-0 right-0 flex items-center pr-3">
                            <CheckIcon class="h-4 w-4" />
                          </span>
                        </li>
                      </ListboxOption>
                    </ListboxOptions>
                  </transition>
                </Listbox>
              </div>
            </div>
            <p v-if="computedDNSName" class="mt-1.5 text-xs text-text-tertiary font-mono">
              FQDN: {{ computedDNSName }}
            </p>
          </div>

          <div>
            <label class="block text-sm font-medium text-text mb-1">Description</label>
            <input
              v-model="form.description"
              type="text"
              placeholder="Optional description"
              class="w-full rounded-md border-0 py-1.5 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-primary-600 bg-surface text-sm sm:leading-6 placeholder-text-tertiary"
            />
          </div>

          <!-- Health Check Section -->
          <div class="border-t border-border pt-4">
            <p class="text-sm font-medium text-text mb-3">Health Check</p>
            <div class="grid grid-cols-2 gap-4">
              <!-- Check Type Dropdown -->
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
                    <transition
                      enter-active-class="transition ease-out duration-100"
                      enter-from-class="transform opacity-0 scale-95"
                      enter-to-class="transform opacity-100 scale-100"
                      leave-active-class="transition ease-in duration-75"
                      leave-from-class="transform opacity-100 scale-100"
                      leave-to-class="transform opacity-0 scale-95"
                    >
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

              <!-- Interval Dropdown -->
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
                    <transition
                      enter-active-class="transition ease-out duration-100"
                      enter-from-class="transform opacity-0 scale-95"
                      enter-to-class="transform opacity-100 scale-100"
                      leave-active-class="transition ease-in duration-75"
                      leave-from-class="transform opacity-100 scale-100"
                      leave-to-class="transform opacity-0 scale-95"
                    >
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
                class="w-full rounded-md border-0 py-1.5 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-primary-600 bg-surface text-sm sm:leading-6 placeholder-text-tertiary"
              />
            </div>
          </div>

          <div>
            <label class="block text-sm font-medium text-text mb-1">Tags (optional, comma-separated)</label>
            <input
              v-model="form.tagsInput"
              type="text"
              placeholder="e.g., production, critical"
              class="w-full rounded-md border-0 py-1.5 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-primary-600 bg-surface text-sm sm:leading-6 placeholder-text-tertiary"
            />
          </div>
        </form>

        <!-- Footer -->
        <div class="px-6 py-4 border-t border-border flex justify-end space-x-3">
          <button
            @click="$emit('close')"
            class="px-4 py-2 text-sm font-medium text-text-secondary bg-surface border border-border rounded-lg hover:bg-surface-tertiary transition-colors"
          >
            Cancel
          </button>
          <button
            @click="handleSubmit"
            :disabled="!isValid || submitting"
            class="px-4 py-2 text-sm font-medium text-white bg-primary-600 rounded-lg hover:bg-primary-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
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
import { ChevronUpIcon, ChevronDownIcon } from '@heroicons/vue/24/outline'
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

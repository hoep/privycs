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
                  <span class="k"><span class="br">[</span> SERVICES · NEW <span class="br">]</span></span>
                  <DialogTitle as="h3">Add Service</DialogTitle>
                  <p class="sub">Register a service for health monitoring, split-DNS, and Nginx reverse proxy.</p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="$emit('close')">
                  <XMarkIcon aria-hidden="true" />
                </button>
              </div>

              <form @submit.prevent="handleSubmit">
                <div class="dlg-body">
                  <!-- Network Dropdown -->
                  <div style="margin-bottom:18px">
                    <label class="flabel">Network <span class="req">*</span></label>
                    <Listbox v-model="form.network_id" as="div">
                      <div class="relative">
                        <ListboxButton class="sel selbtn">
                          <span class="truncate">{{ selectedNetworkLabel }}</span>
                          <ChevronDownIcon class="selchev" aria-hidden="true" />
                        </ListboxButton>
                        <transition
                          enter-active-class="transition ease-out duration-100"
                          enter-from-class="transform opacity-0 scale-95"
                          enter-to-class="transform opacity-100 scale-100"
                          leave-active-class="transition ease-in duration-75"
                          leave-from-class="transform opacity-100 scale-100"
                          leave-to-class="transform opacity-0 scale-95"
                        >
                          <ListboxOptions class="seldrop">
                            <ListboxOption v-for="net in sortedNetworks" :key="net.id" :value="net.id" v-slot="{ active, selected }" as="template">
                              <li :class="['selopt', active ? 'selopt-active' : '', selected ? 'selopt-sel' : '']">
                                <span class="truncate">{{ net.name }} ({{ net.cidr }})</span>
                                <CheckIcon v-if="selected" class="selopt-check" aria-hidden="true" />
                              </li>
                            </ListboxOption>
                          </ListboxOptions>
                        </transition>
                      </div>
                    </Listbox>
                  </div>

                  <div class="f2">
                    <div>
                      <label class="flabel">Service Name <span class="req">*</span></label>
                      <input
                        v-model="form.service_name"
                        type="text"
                        required
                        placeholder="e.g., GitLab"
                        class="inp"
                      />
                    </div>
                    <!-- Protocol Dropdown -->
                    <div>
                      <label class="flabel">Protocol <span class="req">*</span></label>
                      <Listbox v-model="form.protocol" as="div">
                        <div class="relative">
                          <ListboxButton class="sel selbtn">
                            <span class="truncate uppercase">{{ form.protocol }}</span>
                            <ChevronDownIcon class="selchev" aria-hidden="true" />
                          </ListboxButton>
                          <transition
                            enter-active-class="transition ease-out duration-100"
                            enter-from-class="transform opacity-0 scale-95"
                            enter-to-class="transform opacity-100 scale-100"
                            leave-active-class="transition ease-in duration-75"
                            leave-from-class="transform opacity-100 scale-100"
                            leave-to-class="transform opacity-0 scale-95"
                          >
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

                  <div class="f2">
                    <div>
                      <label class="flabel">Internal IP <span class="req">*</span></label>
                      <input
                        v-model="form.internal_ip"
                        type="text"
                        required
                        placeholder="e.g., 10.0.1.50"
                        class="inp mono"
                      />
                    </div>
                    <div>
                      <label class="flabel">Port <span class="req">*</span></label>
                      <div class="relative">
                        <input
                          type="text"
                          inputmode="numeric"
                          :value="form.port"
                          @input="onPortInput($event)"
                          class="inp mono"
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
                  <div style="margin-bottom:18px">
                    <label class="flabel">DNS Name <span class="req">*</span></label>
                    <div class="flex items-stretch gap-0">
                      <input
                        v-model="form.dns_hostname"
                        type="text"
                        required
                        placeholder="e.g., gitlab"
                        class="inp mono"
                        style="border-top-right-radius:0;border-bottom-right-radius:0;border-right:0"
                      />
                      <span class="inline-flex items-center px-2 font-mono text-sm" style="color:var(--fg-3);background:var(--surface-2);border:1px solid var(--line-2);border-left:0;border-right:0">.</span>
                      <div class="relative min-w-[180px]">
                        <Listbox v-model="form.dns_suffix" as="div">
                          <ListboxButton class="sel selbtn h-full" style="border-top-left-radius:0;border-bottom-left-radius:0;font-family:var(--mono)">
                            <span class="truncate">{{ form.dns_suffix }}</span>
                            <ChevronDownIcon class="selchev" aria-hidden="true" />
                          </ListboxButton>
                          <transition
                            enter-active-class="transition ease-out duration-100"
                            enter-from-class="transform opacity-0 scale-95"
                            enter-to-class="transform opacity-100 scale-100"
                            leave-active-class="transition ease-in duration-75"
                            leave-from-class="transform opacity-100 scale-100"
                            leave-to-class="transform opacity-0 scale-95"
                          >
                            <ListboxOptions class="seldrop">
                              <ListboxOption v-for="suffix in domainSuffixes" :key="suffix" :value="suffix" v-slot="{ active, selected }" as="template">
                                <li :class="['selopt', active ? 'selopt-active' : '', selected ? 'selopt-sel' : '']" style="font-family:var(--mono)">
                                  <span class="truncate">{{ suffix }}</span>
                                  <CheckIcon v-if="selected" class="selopt-check" aria-hidden="true" />
                                </li>
                              </ListboxOption>
                            </ListboxOptions>
                          </transition>
                        </Listbox>
                      </div>
                    </div>
                    <p v-if="computedDNSName" class="fhint">FQDN: {{ computedDNSName }}</p>
                  </div>

                  <div style="margin-bottom:18px">
                    <label class="flabel">Description</label>
                    <input
                      v-model="form.description"
                      type="text"
                      placeholder="Optional description"
                      class="inp"
                    />
                  </div>

                  <!-- Health Check Section -->
                  <div class="dlg-sec" style="margin-top:26px;padding-top:26px;border-top:1px solid var(--line)">
                    <div class="sec-t">Health Check</div>
                    <div class="f2">
                      <!-- Check Type Dropdown -->
                      <div>
                        <label class="flabel">Check Type</label>
                        <Listbox v-model="form.health_check_type" as="div">
                          <div class="relative">
                            <ListboxButton class="sel selbtn">
                              <span class="truncate">{{ selectedCheckTypeLabel }}</span>
                              <ChevronDownIcon class="selchev" aria-hidden="true" />
                            </ListboxButton>
                            <transition
                              enter-active-class="transition ease-out duration-100"
                              enter-from-class="transform opacity-0 scale-95"
                              enter-to-class="transform opacity-100 scale-100"
                              leave-active-class="transition ease-in duration-75"
                              leave-from-class="transform opacity-100 scale-100"
                              leave-to-class="transform opacity-0 scale-95"
                            >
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

                      <!-- Interval Dropdown -->
                      <div>
                        <label class="flabel">Interval</label>
                        <Listbox v-model="form.health_check_interval_seconds" as="div">
                          <div class="relative">
                            <ListboxButton class="sel selbtn">
                              <span class="truncate">{{ selectedIntervalLabel }}</span>
                              <ChevronDownIcon class="selchev" aria-hidden="true" />
                            </ListboxButton>
                            <transition
                              enter-active-class="transition ease-out duration-100"
                              enter-from-class="transform opacity-0 scale-95"
                              enter-to-class="transform opacity-100 scale-100"
                              leave-active-class="transition ease-in duration-75"
                              leave-from-class="transform opacity-100 scale-100"
                              leave-to-class="transform opacity-0 scale-95"
                            >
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
                  </div>

                  <div v-if="!['tcp', 'udp'].includes(form.protocol)" class="flex items-center justify-between">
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

                  <div>
                    <label class="flabel">Tags <span class="opt">(optional, comma-separated)</span></label>
                    <input
                      v-model="form.tagsInput"
                      type="text"
                      placeholder="e.g., production, critical"
                      class="inp"
                    />
                  </div>
                </div>

                <!-- ================= FOOTER ================= -->
                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button type="button" class="btn btn-ghost" @click="$emit('close')">Cancel</button>
                    <button
                      type="submit"
                      class="btn btn-primary"
                      :disabled="!isValid || submitting"
                      :class="!isValid || submitting ? 'btn-disabled' : ''"
                    >
                      {{ submitting ? 'Creating...' : 'Create Service' }}
                    </button>
                  </div>
                </div>
              </form>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, reactive, computed, onMounted } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot, Listbox, ListboxButton, ListboxOption, ListboxOptions } from '@headlessui/vue'
import { ServerStackIcon, XMarkIcon, ChevronDownIcon, ChevronUpIcon, CheckIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api.js'
import { useToast } from '@/composables/useToast'
import { apiErrorText } from '@/utils/apiErrorText'

const props = defineProps({
  open: { type: Boolean, default: false }
})

const emit = defineEmits(['close', 'created'])
const { addToast } = useToast()
const submitting = ref(false)
const networks = ref([])
const domainSuffixes = ref([])

const form = reactive({
  network_id: '',
  service_name: '',
  protocol: 'https',
  internal_ip: '',
  port: 443,
  dns_hostname: '',
  dns_suffix: '',
  description: '',
  health_check_type: 'none',
  health_check_path: '/healthz',
  health_check_skip_tls: false,
  open_without_rules: false,
  health_check_interval_seconds: 30,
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

const sortedNetworks = computed(() =>
  [...(networks.value ?? [])].sort((a, b) =>
    String(a.name ?? '').localeCompare(String(b.name ?? ''), undefined, { sensitivity: 'base', numeric: true })
  )
)

const selectedNetworkLabel = computed(() => {
  if (!form.network_id) return tr('Select a network')
  const net = networks.value.find(n => n.id === form.network_id)
  return net ? `${net.name} (${net.cidr})` : tr('Select a network')
})

const selectedCheckTypeLabel = computed(() => {
  const opt = checkTypeOptions.find(o => o.value === form.health_check_type)
  return opt ? opt.label : tr('None')
})

const selectedIntervalLabel = computed(() => {
  const opt = intervalOptions.find(o => o.value === form.health_check_interval_seconds)
  return opt ? opt.label : tr('30 seconds')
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

    const response = await apiRequest('/api/v1/services', {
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
        open_without_rules: form.open_without_rules,
        health_check_interval_seconds: form.health_check_interval_seconds,
        health_check_timeout_seconds: 5,
        tags
      }
    })

    if (response?.warning) addToast(response.warning, 'warning')
    else addToast(tr('Service created successfully'), 'success')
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
    form.open_without_rules = false
  } catch (err) {
    addToast(tr('Failed to create service: {0}', [apiErrorText(err)]), 'error')
  } finally {
    submitting.value = false
  }
}

onMounted(() => {
  loadNetworks()
  loadDomainSuffixes()
})
</script>

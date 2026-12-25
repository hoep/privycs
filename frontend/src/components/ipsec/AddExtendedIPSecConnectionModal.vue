<template>
  <TransitionRoot as="template" :show="open">
    <Dialog as="div" class="relative z-50" @close="handleClose">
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
              <div class="dlg-head">
                <span class="gi">
                  <LockClosedIcon aria-hidden="true" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> IPSEC CONNECTION <span class="br">]</span></span>
                  <DialogTitle as="h3">Add IPSec Connection (Extended)</DialogTitle>
                  <p class="sub">Full configuration options for IPSec/IKEv2 connection</p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="handleClose">
                  <XMarkIcon aria-hidden="true" />
                </button>
              </div>

              <form @submit.prevent="saveConnection">
                <div class="dlg-body">
                  <div class="tabs2">
                    <button type="button" :class="{ active: page === 0 }" @click="page = 0">Basic &amp; Identity</button>
                    <button type="button" :class="{ active: page === 1 }" @click="page = 1">Network &amp; Auth</button>
                    <button type="button" :class="{ active: page === 2 }" @click="page = 2">Options</button>
                    <button type="button" :class="{ active: page === 3 }" @click="page = 3">Connectivity</button>
                  </div>

                  <div v-show="page === 0" class="space-y-4">
                  <!-- Template-First Mode: Select Template First -->
                  <div v-if="isTemplateFirstMode && templates.length > 0" class="p-4 rounded-lg bg-[rgba(0,205,171,0.08)] border border-[var(--teal)]">
                    <label class="flabel" style="color:var(--teal)">
                      Select Template <span class="req">*</span>
                    </label>
                    <p class="fhint" style="margin:0 0 12px">Choose a template to auto-fill configuration</p>
                    <Menu as="div" class="relative">
                      <MenuButton class="sel selbtn">
                        <span class="truncate">{{ selectedTemplate ? selectedTemplate.template_name : 'Select a template to start' }}</span>
                        <ChevronDownIcon class="selchev" aria-hidden="true" />
                      </MenuButton>
                      <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100">
                        <MenuItems class="seldrop">
                          <MenuItem v-for="template in sortedTemplates" :key="template.id" v-slot="{ active }">
                            <button
                              type="button"
                              @click="applyTemplateAndExitFirstMode(template)"
                              :class="['selopt', active ? 'selopt-active' : '']"
                            >
                              <span class="truncate">
                                <span style="display:block;font-weight:600">{{ template.template_name }}</span>
                                <span style="display:block;font-size:11px;color:var(--fg-3)">{{ getTemplateTypeLabel(template.template_type) }} - {{ getAuthMethodLabel(template.auth_method) }}</span>
                              </span>
                            </button>
                          </MenuItem>
                        </MenuItems>
                      </transition>
                    </Menu>
                  </div>

                  <!-- No templates available in template-first mode -->
                  <div v-else-if="isTemplateFirstMode && templates.length === 0" class="p-4 rounded-lg bg-warning-50 dark:bg-warning-900/20 border border-warning-200 dark:border-warning-800 text-center">
                    <p class="text-sm text-warning-700 dark:text-warning-300">No IPSec templates available</p>
                    <p class="text-xs text-warning-600 dark:text-warning-400 mt-1">Create a template first or continue with manual configuration</p>
                    <button type="button" @click="isTemplateFirstMode = false" class="mt-2 text-xs" style="color:var(--teal)">
                      Continue without template
                    </button>
                  </div>

                  <!-- Interface Selection -->
                  <div>
                    <label class="flabel">
                      IPSec Interface <span class="req">*</span>
                    </label>
                    <Menu as="div" class="relative">
                      <MenuButton class="sel selbtn">
                        <span v-if="selectedInterface" class="truncate">
                          {{ selectedInterface.interface_name }}
                          <span style="color:var(--fg-3);font-size:12px">({{ selectedInterface.agent_id }})</span>
                        </span>
                        <span v-else class="truncate" style="color:var(--fg-4)">Select an interface...</span>
                        <ChevronDownIcon class="selchev" aria-hidden="true" />
                      </MenuButton>
                      <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100">
                        <MenuItems class="seldrop">
                          <MenuItem v-if="interfaces.length === 0" disabled>
                            <div class="fhint" style="padding:9px 11px">No IPSec interfaces available</div>
                          </MenuItem>
                          <MenuItem v-for="iface in sortedInterfaces" :key="iface.id" v-slot="{ active }">
                            <button
                              type="button"
                              @click="selectInterface(iface)"
                              :class="['selopt', active ? 'selopt-active' : '']"
                            >
                              <span class="truncate">{{ iface.interface_name }}</span>
                              <span style="font-size:11px;color:var(--fg-4);margin-left:8px">{{ iface.agent_id }}</span>
                            </button>
                          </MenuItem>
                        </MenuItems>
                      </transition>
                    </Menu>
                    <div class="fhint">The IPSec interface to add this connection to</div>
                  </div>

                  <!-- Optional Template Selector (manual mode) -->
                  <div v-if="!isTemplateFirstMode && availableTemplates.length > 0">
                    <label class="flabel">
                      Use Template <span class="opt">(Optional)</span>
                    </label>
                    <Menu as="div" class="relative">
                      <MenuButton class="sel selbtn">
                        <span class="truncate">{{ selectedTemplate ? selectedTemplate.template_name : 'No template (manual)' }}</span>
                        <ChevronDownIcon class="selchev" aria-hidden="true" />
                      </MenuButton>
                      <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100">
                        <MenuItems class="seldrop">
                          <MenuItem v-slot="{ active }">
                            <button
                              type="button"
                              @click="clearTemplate"
                              :class="['selopt', active ? 'selopt-active' : '']"
                              style="font-style:italic"
                            >
                              No template (manual configuration)
                            </button>
                          </MenuItem>
                          <MenuItem v-for="template in sortedAvailableTemplates" :key="template.id" v-slot="{ active }">
                            <button
                              type="button"
                              @click="applyTemplate(template)"
                              :class="['selopt', active ? 'selopt-active' : '']"
                            >
                              <span class="truncate">
                                <span style="display:block">{{ template.template_name }}</span>
                                <span style="display:block;font-size:11px;color:var(--fg-3)">{{ getTemplateTypeLabel(template.template_type) }} - {{ getAuthMethodLabel(template.auth_method) }}</span>
                              </span>
                            </button>
                          </MenuItem>
                        </MenuItems>
                      </transition>
                    </Menu>
                  </div>

                  <!-- Template Info Badge -->
                  <div v-if="selectedTemplate" class="p-3 rounded-lg bg-[rgba(0,205,171,0.08)] border border-[var(--teal)]">
                    <div class="flex items-center justify-between">
                      <div>
                        <div class="flex items-center gap-2">
                          <span class="text-sm font-medium" style="color:var(--teal)">{{ selectedTemplate.template_name }}</span>
                          <span class="inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium bg-[rgba(0,205,171,0.12)]" style="color:var(--teal)">
                            {{ getTemplateTypeLabel(selectedTemplate.template_type) }}
                          </span>
                          <span class="inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium bg-surface-secondary text-text-secondary">
                            {{ getAuthMethodLabel(selectedTemplate.auth_method) }}
                          </span>
                        </div>
                        <p v-if="selectedTemplate.description" class="text-xs mt-1" style="color:var(--teal)">{{ selectedTemplate.description }}</p>
                        <p v-if="formData.server_networks.length" class="fhint mono">Networks behind the server: {{ formData.server_networks.join(', ') }}</p>
                        <p v-if="formData.peer_networks.length" class="fhint mono">Networks behind the client: {{ formData.peer_networks.join(', ') }}</p>
                      </div>
                      <button type="button" @click="clearTemplate" style="color:var(--teal)">
                        <XMarkIcon class="h-4 w-4" />
                      </button>
                    </div>
                  </div>

                  <!-- Connection Name -->
                  <div>
                    <label class="flabel">
                      Connection Name <span class="req">*</span>
                    </label>
                    <input
                      v-model="formData.connection_name"
                      type="text"
                      required
                      placeholder="site-to-site-office"
                      class="inp"
                    />
                    <div class="fhint">Unique name for this IPSec connection (Child SA)</div>
                  </div>

                  <!-- Remote ID (IKE identity) -->
                  <div>
                    <label class="flabel">Remote ID</label>
                    <input
                      v-model="formData.remote_id"
                      type="text"
                      placeholder="remote@example.com"
                      class="inp"
                    />
                    <div class="fhint">IKE identity of the remote peer</div>
                  </div>
                  </div>

                  <div v-show="page === 1" class="space-y-4">
                  <!-- Remote Address -->
                  <div>
                    <label class="flabel">Remote Address</label>
                    <input
                      v-model="formData.remote_address"
                      type="text"
                      :placeholder="selectedTemplate?.template_type === 'roadwarrior' ? '%any' : '203.0.113.1'"
                      class="inp"
                    />
                    <div class="fhint">IP address or hostname of remote peer (%any for roadwarrior)</div>
                  </div>

                  <!-- User Assignment -->
                  <div>
                    <label class="flabel">
                      Assigned User <span class="opt">(Optional)</span>
                    </label>
                    <Menu as="div" class="relative">
                      <MenuButton class="sel selbtn">
                        <span class="truncate">{{ selectedUserEmail || 'No user assigned' }}</span>
                        <ChevronDownIcon class="selchev" aria-hidden="true" />
                      </MenuButton>
                      <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100">
                        <MenuItems class="seldrop">
                          <MenuItem v-slot="{ active }">
                            <button
                              type="button"
                              @click="formData.user_id = ''"
                              :class="['selopt', active ? 'selopt-active' : '']"
                              style="font-style:italic"
                            >
                              No user assigned
                            </button>
                          </MenuItem>
                          <MenuItem v-for="user in sortedUsers" :key="user.id" v-slot="{ active }">
                            <button
                              type="button"
                              @click="formData.user_id = user.id"
                              :class="['selopt', active ? 'selopt-active' : '']"
                            >
                              <span class="truncate">
                                <span style="display:block">{{ user.email }}</span>
                                <span v-if="user.full_name" style="display:block;font-size:11px;color:var(--fg-3)">{{ user.full_name }}</span>
                              </span>
                            </button>
                          </MenuItem>
                        </MenuItems>
                      </transition>
                    </Menu>
                  </div>

                  <!-- Certificate Selection (shown when auth_method requires certs) -->
                  <div v-if="showCertificateSelector" class="space-y-4 rounded-lg bg-surface-secondary p-4">
                    <h4 class="text-sm font-semibold text-text">Certificate Authentication</h4>
                    <p class="fhint" style="margin-top:-8px">
                      Template uses {{ getAuthMethodLabel(selectedTemplate?.auth_method) }} - select a client certificate
                    </p>

                    <div>
                      <label class="flabel">Client Certificate</label>
                      <Menu as="div" class="relative">
                        <MenuButton class="sel selbtn">
                          <span class="truncate">{{ selectedCertificateLabel }}</span>
                          <ChevronDownIcon class="selchev" aria-hidden="true" />
                        </MenuButton>
                        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100">
                          <MenuItems class="seldrop">
                            <MenuItem v-slot="{ active }">
                              <button
                                type="button"
                                @click="formData.certificate_id = ''"
                                :class="['selopt', active ? 'selopt-active' : '']"
                                style="font-style:italic"
                              >
                                Issue a new certificate
                              </button>
                            </MenuItem>
                            <MenuItem v-for="cert in sortedAvailableCertificates" :key="cert.id" v-slot="{ active }">
                              <button
                                type="button"
                                @click="formData.certificate_id = cert.id"
                                :class="['selopt', active ? 'selopt-active' : '']"
                              >
                                <span class="truncate">
                                  <span style="display:block">{{ cert.common_name || cert.subject }}</span>
                                  <span style="display:block;font-size:11px;color:var(--fg-3)">CA: {{ cert.ca_name || 'Unknown' }} | Expires: {{ formatDate(cert.expires_at) }}</span>
                                </span>
                              </button>
                            </MenuItem>
                            <MenuItem v-if="availableCertificates.length === 0" disabled>
                              <div class="fhint" style="padding:9px 11px">No client certificates available</div>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>
                  </div>

                  </div>

                  <div v-show="page === 2" class="space-y-4">
                  <!-- Access Duration -->
                  <div>
                    <label class="flabel">
                      Access Duration <span class="opt">(Optional)</span>
                    </label>
                    <Menu as="div" class="relative">
                      <MenuButton class="sel selbtn">
                        <span class="truncate">{{ selectedDurationLabel }}</span>
                        <ChevronDownIcon class="selchev" aria-hidden="true" />
                      </MenuButton>
                      <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100">
                        <MenuItems class="seldrop">
                          <MenuItem v-slot="{ active }">
                            <button type="button" @click="formData.expires_in_hours = 0"
                              :class="['selopt', active ? 'selopt-active' : '']">
                              Permanent (no expiry)
                            </button>
                          </MenuItem>
                          <MenuItem v-for="opt in durationOptions" :key="opt.value" v-slot="{ active }">
                            <button type="button" @click="formData.expires_in_hours = opt.value"
                              :class="['selopt', active ? 'selopt-active' : '']">
                              {{ opt.label }}
                            </button>
                          </MenuItem>
                        </MenuItems>
                      </transition>
                    </Menu>
                    <div class="fhint">Connection will be automatically terminated after this duration</div>
                  </div>
                  </div>

                  <!-- PAGE 4: Connectivity -->
                  <div v-show="page === 3" class="space-y-4">
                  <!-- Traffic Selectors -->
                  <div class="f2">
                    <div>
                      <AppTooltip text="IPSec traffic selectors define which network traffic enters the tunnel. Format: CIDR notation (e.g., 10.0.0.0/8).">
                        <label class="flabel">Traffic Selectors (Local)</label>
                      </AppTooltip>
                      <input
                        v-model="formData.local_ts"
                        type="text"
                        placeholder="10.0.0.0/24, 192.168.1.0/24"
                        class="inp mono"
                      />
                      <div class="fhint">Local subnets (comma-separated CIDR)</div>
                    </div>

                    <div>
                      <AppTooltip text="IPSec traffic selectors define which network traffic enters the tunnel. Format: CIDR notation (e.g., 10.0.0.0/8).">
                        <label class="flabel">Traffic Selectors (Remote)</label>
                      </AppTooltip>
                      <input
                        v-model="formData.remote_ts"
                        type="text"
                        placeholder="10.1.0.0/24, 172.16.0.0/16"
                        class="inp mono"
                      />
                      <div class="fhint">Remote subnets (comma-separated CIDR)</div>
                    </div>
                  </div>

                  <!-- Bypass Networks (server-side: route via LAN interface) -->
                  <div v-if="isOverlayClientInterface" class="p-4 rounded-lg border border-warning-200 dark:border-warning-700 bg-[rgba(0,205,171,0.08)]">
                    <BypassNetworkSelector v-model="formData.bypass_networks" />
                  </div>

                  <!-- Excluded Networks (client-side: bypass VPN entirely) -->
                  <div v-if="isOverlayClientInterface" class="p-4 rounded-lg border border-error-200 dark:border-error-700 bg-error-50 dark:bg-error-900/10">
                    <ExcludedNetworkSelector
                      v-model="formData.excluded_networks"
                      label="Excluded Networks"
                      helpText="Networks that bypass the VPN tunnel entirely. The client routes these via its local network instead of through the VPN."
                    />
                  </div>

                  <p v-if="!isOverlayClientInterface" class="fhint" style="padding:8px 0">No connectivity options for this configuration.</p>
                  </div>

                  <!-- Error Message (always visible) -->
                  <div v-if="errorMessage" class="rounded-md bg-error-50 dark:bg-error-900/20 p-4 mt-4">
                    <div class="flex">
                      <ExclamationCircleIcon class="h-5 w-5 text-error-400" />
                      <div class="ml-3">
                        <p class="text-sm text-error-700 dark:text-error-400">{{ errorMessage }}</p>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Action Buttons -->
                <div class="dlg-foot">
                  <span class="foot-hint">step {{ page + 1 }} of 4</span>
                  <div class="foot-btns">
                    <button v-if="page === 0" type="button" @click="handleClose" class="btn btn-ghost">Cancel</button>
                    <button v-else type="button" @click="page--" class="btn btn-ghost">Back</button>
                    <button
                      v-if="page < 3"
                      type="button"
                      @click="page++"
                      class="btn btn-primary"
                    >
                      Continue
                    </button>
                    <button
                      v-else
                      type="submit"
                      :disabled="isSubmitting || !isFormValid"
                      class="btn btn-primary"
                      :class="(isSubmitting || !isFormValid) ? 'btn-disabled' : ''"
                    >
                      <ArrowPathIcon v-if="isSubmitting" class="h-4 w-4 animate-spin" />
                      {{ isSubmitting ? 'Creating...' : 'Create Connection' }}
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
import { showDate } from '@/utils/dateTime'
import { ref, computed, watch, onMounted } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild, Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import { XMarkIcon, ChevronDownIcon, ArrowPathIcon, ExclamationCircleIcon, LockClosedIcon } from '@heroicons/vue/24/outline'
import { useToast } from '@/composables/useToast'
import { apiRequest } from '@/config/api'
import { listIPSecTemplates, TEMPLATE_TYPES, AUTH_METHODS } from '@/services/ipsecTemplatesApi'
import { getIPSecCAs, getIPSecCertificates, addIPSecNetworks } from '@/services/ipsecApi'
import BypassNetworkSelector from '@/components/peers/BypassNetworkSelector.vue'
import ExcludedNetworkSelector from '@/components/peers/ExcludedNetworkSelector.vue'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const props = defineProps({
  open: {
    type: Boolean,
    required: true
  },
  users: {
    type: Array,
    default: () => []
  },
  templateFirstMode: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['close', 'created'])

const { showToast } = useToast()

// State
const isSubmitting = ref(false)
const errorMessage = ref('')
// Multi-page layout: 0 = Basic & Identity, 1 = Network & Auth, 2 = Options.
const page = ref(0)
const interfaces = ref([])
const selectedInterface = ref(null)
const isTemplateFirstMode = ref(false)

// Template state
const templates = ref([])
const selectedTemplate = ref(null)

// Certificate state
const cas = ref([])
const certificates = ref([])

// Access duration options
const durationOptions = [
  { value: 1, label: tr('1 hour') },
  { value: 4, label: tr('4 hours') },
  { value: 8, label: tr('8 hours') },
  { value: 24, label: tr('24 hours') },
  { value: 168, label: tr('7 days') },
  { value: 720, label: tr('30 days') },
]

const selectedDurationLabel = computed(() => {
  if (!formData.value.expires_in_hours) return tr('Permanent (no expiry)')
  const opt = durationOptions.find(o => o.value === formData.value.expires_in_hours)
  return opt ? opt.label : tr('{0} hours', [formData.value.expires_in_hours])
})

// Form state
const formData = ref({
  connection_name: '',
  remote_id: '',
  remote_address: '',
  local_ts: '',
  remote_ts: '',
  user_id: '',
  certificate_id: '',
  bypass_networks: '',
  excluded_networks: '',
  server_networks: [],
  peer_networks: [],
  expires_in_hours: 0,
})

// Computed
const isFormValid = computed(() => {
  return selectedInterface.value && formData.value.connection_name.trim()
})

const isOverlayClientInterface = computed(() => {
  if (!selectedInterface.value) return false
  return selectedInterface.value.interface_role === 'overlay_clients'
})

const selectedUserEmail = computed(() => {
  if (!formData.value.user_id) return ''
  const user = props.users.find(u => u.id === formData.value.user_id)
  return user?.email || ''
})

const availableTemplates = computed(() => {
  if (!selectedInterface.value) return templates.value
  return templates.value.filter(t =>
    !t.interface_id || t.interface_id === selectedInterface.value.id
  )
})

const showCertificateSelector = computed(() => {
  if (!selectedTemplate.value) return false
  const method = selectedTemplate.value.auth_method
  return method === 'pubkey' || method === 'eap-tls'
})

const selectedCertificateLabel = computed(() => {
  if (!formData.value.certificate_id) return tr('Issue a new certificate')
  const cert = availableCertificates.value.find(c => c.id === formData.value.certificate_id)
  return cert ? (cert.common_name || cert.subject) : tr('Issue a new certificate')
})

const availableCertificates = computed(() => {
  const caId = selectedInterface.value?.ca_id
  return certificates.value.filter(c =>
    c.certificate_type === 'client' && !c.revoked_at &&
    (!c.expires_at || new Date(c.expires_at) > new Date()) &&
    (!caId || c.ca_id === caId))
})

// Alphabetically-sorted copies of the entity dropdown collections (A->Z,
// case-insensitive). Each sorts by the same expression shown as the label.
const sortByLabel = (arr, labelFn) =>
  [...(arr ?? [])].sort((a, b) =>
    String(labelFn(a)).localeCompare(String(labelFn(b)), undefined, { sensitivity: 'base', numeric: true })
  )

const sortedTemplates = computed(() => sortByLabel(templates.value, t => t.template_name))
const sortedInterfaces = computed(() => sortByLabel(interfaces.value, i => i.interface_name))
const sortedAvailableTemplates = computed(() => sortByLabel(availableTemplates.value, t => t.template_name))
const sortedUsers = computed(() => sortByLabel(props.users, u => u.email))
const sortedAvailableCertificates = computed(() => sortByLabel(availableCertificates.value, c => c.common_name || c.subject))

// Methods
const getTemplateTypeLabel = (type) => {
  const found = TEMPLATE_TYPES.find(t => t.value === type)
  return found ? found.label : type || tr('Custom')
}

const getAuthMethodLabel = (method) => {
  const found = AUTH_METHODS.find(m => m.value === method)
  return found ? found.label : method || tr('PSK')
}

const formatDate = (dateStr) => {
  if (!dateStr) return 'N/A'
  try {
    return showDate(dateStr)
  } catch {
    return dateStr
  }
}

const selectInterface = (iface) => {
  selectedInterface.value = iface
}

const loadData = async () => {
  await Promise.all([
    fetchInterfaces(),
    fetchTemplates()
  ])
}

const fetchInterfaces = async () => {
  try {
    const data = await apiRequest('/api/v1/ipsec/interfaces')
    interfaces.value = data.interfaces || data || []
  } catch (err) {
    console.error('Failed to fetch IPSec interfaces:', err)
    interfaces.value = []
  }
}

const fetchTemplates = async () => {
  try {
    const response = await listIPSecTemplates()
    templates.value = response?.templates || response || []
  } catch (err) {
    console.error('Failed to fetch IPSec templates:', err)
    templates.value = []
  }
}

const loadCertificates = async () => {
  try {
    const caData = await getIPSecCAs()
    cas.value = caData?.cas || caData || []

    const allCerts = []
    for (const ca of cas.value) {
      try {
        const certData = await getIPSecCertificates(ca.id, { limit: 1000 })
        const certs = certData?.certificates || certData || []
        certs.forEach(c => { c.ca_name = ca.name || ca.common_name })
        allCerts.push(...certs)
      } catch (err) {
        console.error(`Failed to fetch certs for CA ${ca.id}:`, err)
      }
    }
    certificates.value = allCerts
  } catch (err) {
    console.error('Failed to fetch CAs:', err)
    cas.value = []
    certificates.value = []
  }
}

const applyTemplateAndExitFirstMode = (template) => {
  applyTemplate(template)
  isTemplateFirstMode.value = false
}

const toList = (v) => (Array.isArray(v) ? v : String(v || '').split(',')).map(n => n.trim()).filter(n => n)

const applyTemplate = (template) => {
  selectedTemplate.value = template

  // Auto-select interface if template specifies one
  if (template.interface_id) {
    const iface = interfaces.value.find(i => i.id === template.interface_id)
    if (iface) {
      selectedInterface.value = iface
    }
  }

  // Map traffic selectors
  if (template.local_ts?.length) {
    formData.value.local_ts = template.local_ts.join(', ')
  }
  if (template.remote_ts?.length) {
    formData.value.remote_ts = template.remote_ts.join(', ')
  }

  // Smart defaults by template type
  if (template.template_type === 'roadwarrior') {
    if (!formData.value.remote_address) {
      formData.value.remote_address = '%any'
    }
    if (!formData.value.remote_ts) {
      formData.value.remote_ts = '0.0.0.0/0'
    }
  }

  // Map bypass networks from template
  if (template.bypass_networks?.length) {
    formData.value.bypass_networks = Array.isArray(template.bypass_networks)
      ? template.bypass_networks.join(', ')
      : template.bypass_networks
  }

  // Networks behind the server and behind the client go straight to the client
  formData.value.server_networks = toList(template.push_routes)
  formData.value.peer_networks = toList(template.peer_networks)

  // Lazy-load certificates if auth method requires them
  if (template.auth_method === 'pubkey' || template.auth_method === 'eap-tls') {
    loadCertificates()
  }
}

const clearTemplate = () => {
  selectedTemplate.value = null
  formData.value.certificate_id = ''
  formData.value.server_networks = []
  formData.value.peer_networks = []
}

const resetForm = () => {
  formData.value = {
    connection_name: '',
    remote_id: '',
    remote_address: '',
    local_ts: '',
    remote_ts: '',
    user_id: '',
    certificate_id: '',
    bypass_networks: '',
    excluded_networks: '',
    server_networks: [],
    peer_networks: [],
    expires_in_hours: 0,
  }
  selectedInterface.value = null
  selectedTemplate.value = null
  errorMessage.value = ''
  isSubmitting.value = false
  certificates.value = []
  cas.value = []
}

const handleClose = () => {
  resetForm()
  emit('close')
}

const saveConnection = async () => {
  if (!isFormValid.value) return

  isSubmitting.value = true
  errorMessage.value = ''

  try {
    const localTs = formData.value.local_ts
      ? formData.value.local_ts.split(',').map(s => s.trim()).filter(s => s)
      : []
    const remoteTs = formData.value.remote_ts
      ? formData.value.remote_ts.split(',').map(s => s.trim()).filter(s => s)
      : []

    const payload = {
      connection_name: formData.value.connection_name.trim(),
      remote_id: formData.value.remote_id.trim() || null,
      remote_address: formData.value.remote_address.trim() || null,
      local_ts: localTs.length > 0 ? localTs : null,
      remote_ts: remoteTs.length > 0 ? remoteTs : null,
      ...(formData.value.server_networks.length > 0 && { server_networks: formData.value.server_networks }),
      ...(formData.value.peer_networks.length > 0 && { peer_networks: formData.value.peer_networks }),
      user_id: formData.value.user_id || null,
      expires_at: formData.value.expires_in_hours > 0
        ? new Date(Date.now() + formData.value.expires_in_hours * 3600000).toISOString()
        : null,
      remote_cert_id: formData.value.certificate_id ? parseInt(formData.value.certificate_id) : null
    }

    const response = await apiRequest(
      `/api/v1/ipsec/interfaces/${selectedInterface.value.id}/connections`,
      {
        method: 'POST',
        body: JSON.stringify(payload)
      }
    )

    // Bypass (server-side, via the LAN interface) and excluded networks
    // (client-side, past the VPN) are stored one by one after the client.
    const connectionId = response?.id || response?.connection_id
    const failedNetworks = []
    if (isOverlayClientInterface.value && connectionId) {
      const split = (list) => (list || '').split(',').map(n => n.trim()).filter(n => n)
      failedNetworks.push(
        ...await addIPSecNetworks(connectionId, split(formData.value.bypass_networks), 'bypass'),
        ...await addIPSecNetworks(connectionId, split(formData.value.excluded_networks), 'excluded')
      )
    }

    if (failedNetworks.length > 0) {
      showToast(tr('IPSec connection "{0}" was created without these networks: {1}', [formData.value.connection_name, failedNetworks.join(', ')]), 'warning', 10000)
    } else {
      showToast(tr('IPSec connection "{0}" created successfully', [formData.value.connection_name]), 'success')
    }
    emit('created')
    handleClose()
  } catch (err) {
    console.error('Failed to create IPSec connection:', err)
    errorMessage.value = err.message || tr('Failed to create IPSec connection')
    showToast(errorMessage.value, 'error')
  } finally {
    isSubmitting.value = false
  }
}

// Watchers
watch(() => props.open, async (isOpen) => {
  if (isOpen) {
    page.value = 0
    isTemplateFirstMode.value = props.templateFirstMode || false
    resetForm()
    await loadData()
  }
})

onMounted(async () => {
  if (props.open) {
    isTemplateFirstMode.value = props.templateFirstMode || false
    resetForm()
    await loadData()
  }
})
</script>

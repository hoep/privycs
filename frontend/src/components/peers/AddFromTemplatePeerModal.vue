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
        <div class="fixed inset-0 bg-overlay backdrop-blur-sm" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4">
          <TransitionChild
            as="template"
            enter="ease-out duration-300"
            enter-from="opacity-0 scale-95"
            enter-to="opacity-100 scale-100"
            leave="ease-in duration-200"
            leave-from="opacity-100 scale-100"
            leave-to="opacity-0 scale-95"
          >
            <DialogPanel class="relative transform rounded-2xl bg-surface border border-border text-left shadow-2xl transition-all sm:my-8 sm:w-full sm:max-w-3xl">
              <div class="px-6 py-4 border-b border-border">
                <div class="flex items-start justify-between">
                  <div>
                    <div style="font-family:var(--mono);font-size:10px;letter-spacing:.16em;text-transform:uppercase;color:var(--teal);margin-bottom:6px">[ WIREGUARD PEER ]</div>
                    <DialogTitle as="h3" class="text-lg font-semibold text-text">
                      Add WireGuard Peer from Template
                    </DialogTitle>
                    <p class="mt-1 text-sm" style="color:var(--fg-3)">Select a template to create a new peer</p>
                  </div>
                  <button
                    type="button"
                    class="rounded-[8px] focus:outline-none focus:ring-2 focus:ring-[var(--teal)]"
                    style="color:var(--fg-3)"
                    @click="$emit('close')"
                  >
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>
              </div>

              <!-- Step 1: Template Selection -->
              <div v-if="!selectedTemplate" class="px-6 py-5">
                <div v-if="loading" class="flex items-center justify-center py-12">
                  <div class="h-8 w-8 animate-spin rounded-full border-4 border-[var(--teal)] border-t-transparent"></div>
                </div>

                <div v-else-if="templates.length === 0" class="text-center py-12">
                  <DocumentDuplicateIcon class="mx-auto h-12 w-12 text-text-tertiary" />
                  <h3 class="mt-2 text-sm font-medium text-text">No templates available</h3>
                  <p class="mt-1 text-sm text-text-secondary">Create a template first to use this feature.</p>
                  <button
                    @click="$emit('close')"
                    class="mt-4 px-4 py-2 text-sm font-medium text-[var(--teal)] hover:text-[var(--teal)]"
                  >
                    Close
                  </button>
                </div>

                <div v-else class="space-y-3">
                  <p class="text-sm text-text-secondary mb-4">Choose a template to create a new peer:</p>

                  <button
                    v-for="template in sortedTemplates"
                    :key="template.id"
                    @click="selectTemplate(template)"
                    class="w-full p-4 rounded-lg border-2 border-border hover:border-[var(--line-teal)] hover:bg-[rgba(0,205,171,0.08)] transition-all text-left group"
                  >
                    <div class="flex items-start justify-between">
                      <div class="flex-1">
                        <div class="flex items-center gap-2">
                          <span class="font-medium text-text group-hover:text-[var(--teal)]">{{ template.template_name }}</span>
                          <span class="px-2 py-0.5 text-xs rounded-full" :class="template.tunnel_type === 'full' ? 'bg-[rgba(0,205,171,0.12)] text-[var(--teal)]' : 'bg-info-100 text-info-700 dark:bg-info-900/30 dark:text-info-400'">
                            {{ template.tunnel_type === 'full' ? 'Full Tunnel' : 'Split Tunnel' }}
                          </span>
                        </div>
                        <p v-if="template.description" class="mt-1 text-sm text-text-secondary">{{ template.description }}</p>
                        <div class="mt-2 flex items-center gap-4 text-xs text-text-tertiary">
                          <span v-if="template.interface_name">Interface: {{ template.interface_name }}</span>
                          <span v-if="template.peer_type">Type: {{ template.peer_type }}</span>
                        </div>
                      </div>
                      <ChevronRightIcon class="h-5 w-5 text-text-tertiary group-hover:text-[var(--teal)]" />
                    </div>
                  </button>
                </div>
              </div>

              <!-- Step 2: Peer Creation Form -->
              <form v-else @submit.prevent="createPeer">
                <div class="px-6 pt-5">
                  <div class="tabs2">
                    <button type="button" :class="{ active: page === 0 }" @click="page = 0">Basics</button>
                    <button type="button" :class="{ active: page === 1 }" @click="page = 1">Options</button>
                  </div>
                </div>
                <div class="px-6 pb-5 max-h-[75vh] overflow-y-auto">
                <div v-show="page === 0" class="space-y-4">
                <div class="flex items-center gap-2 mb-4 p-3 rounded-lg bg-[rgba(0,205,171,0.08)] border border-[var(--line-teal)]">
                  <DocumentDuplicateIcon class="h-5 w-5 text-[var(--teal)]" />
                  <span class="text-sm text-[var(--teal)]">
                    Using template: <strong>{{ selectedTemplate.template_name }}</strong>
                  </span>
                  <button type="button" @click="selectedTemplate = null" class="ml-auto text-xs text-[var(--teal)] hover:text-[var(--teal)]">
                    Change
                  </button>
                </div>

                <!-- Peer Name -->
                <div>
                  <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                    Peer Name <span class="text-xs text-text-tertiary">(Optional)</span>
                  </label>
                  <div class="mt-1">
                    <input
                      v-model="formData.peer_name"
                      type="text"
                      class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                      placeholder="John's Laptop"
                    />
                  </div>
                </div>

                <!-- Interface (from template or select) -->
                <div>
                  <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                    Interface <span class="text-error-500">*</span>
                  </label>
                  <div class="mt-1">
                    <Menu as="div" class="relative">
                      <MenuButton class="relative w-full cursor-pointer rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] py-2.5 pl-3.5 pr-10 text-left text-sm text-text focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]">
                        <span class="block truncate">{{ selectedInterfaceName || 'Select Interface' }}</span>
                        <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                          <ChevronDownIcon class="h-5 w-5 text-text-secondary" />
                        </span>
                      </MenuButton>
                      <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100">
                        <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                          <MenuItem v-for="iface in sortedInterfaces" :key="iface.id" v-slot="{ active }">
                            <button
                              type="button"
                              @click="formData.interface_id = iface.id"
                              :class="[active ? 'bg-[rgba(0,205,171,0.12)] text-[var(--teal)]' : 'text-text', 'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left']"
                            >
                              {{ iface.interface_name }}
                            </button>
                          </MenuItem>
                        </MenuItems>
                      </transition>
                    </Menu>
                  </div>
                </div>

                <!-- AmneziaWG per-peer Jc/Jmin/Jmax override (only when the
                     selected interface has obfuscation enabled). Templates
                     can target AWG interfaces, so the override surfaces
                     here too. -->
                <PeerObfuscationOverrideSection
                  v-if="selectedInterfaceObfuscation && selectedInterfaceObfuscation.obfuscation_enabled"
                  v-model="formData.obfuscation_overrides"
                  :parent-defaults="selectedInterfaceObfuscation.obfuscation_config || {}"
                />
                </div>

                <div v-show="page === 1" class="space-y-4">
                <!-- Summary of template settings -->
                <div class="rounded-lg bg-surface-secondary p-4 space-y-2">
                  <h4 class="text-sm font-medium text-text">Template Configuration</h4>
                  <div class="grid grid-cols-2 gap-2 text-sm">
                    <div class="text-text-secondary">Tunnel Type:</div>
                    <div class="text-text">{{ selectedTemplate.tunnel_type === 'full' ? 'Full Tunnel' : 'Split Tunnel' }}</div>

                    <div v-if="selectedTemplate.peer_type" class="text-text-secondary">Peer Type:</div>
                    <div v-if="selectedTemplate.peer_type" class="text-text">{{ selectedTemplate.peer_type }}</div>

                    <div v-if="selectedTemplate.allowed_ips?.length" class="text-text-secondary">Allowed IPs:</div>
                    <div v-if="selectedTemplate.allowed_ips?.length" class="text-text font-mono text-xs">{{ selectedTemplate.allowed_ips.join(', ') }}</div>
                  </div>
                </div>

                <!-- PQ-Safe Status Panel -->
                <div
                  class="rounded-lg border p-3 transition-colors"
                  :class="isPqSafe
                    ? 'border-success-500/30 bg-success-50 dark:bg-success-900/10'
                    : 'border-warning-500/40 bg-warning-50 dark:bg-warning-900/10'"
                >
                  <div class="flex items-start justify-between gap-3">
                    <div class="flex items-start gap-2 flex-1 min-w-0">
                      <ShieldCheckIcon v-if="isPqSafe" class="h-4 w-4 text-success-600 dark:text-success-400 mt-0.5 flex-shrink-0" />
                      <ExclamationTriangleIcon v-else class="h-4 w-4 text-warning-600 dark:text-warning-400 mt-0.5 flex-shrink-0" />
                      <div class="min-w-0">
                        <p class="text-xs font-semibold" :class="isPqSafe ? 'text-success-800 dark:text-success-200' : 'text-warning-800 dark:text-warning-200'">
                          {{ isPqSafe ? 'Post-Quantum Secure' : 'PQ-Safety not confirmed' }}
                        </p>
                        <p class="mt-0.5 text-xs" :class="isPqSafe ? 'text-success-700 dark:text-success-300' : 'text-warning-700 dark:text-warning-300'">
                          <span v-if="isOverlayProviderInterface && formData.preshared_key">
                            256-bit PSK from imported config protects this tunnel against "Harvest Now, Decrypt Later" attacks.
                          </span>
                          <span v-else-if="isOverlayProviderInterface">
                            Imported config has no PresharedKey. Without a PSK, traffic recorded today could be decrypted by future quantum computers.
                          </span>
                          <span v-else>
                            A 256-bit preshared key will be auto-generated server-side, protecting this tunnel against future quantum attacks.
                          </span>
                        </p>
                      </div>
                    </div>
                    <button
                      v-if="isOverlayProviderInterface && !formData.preshared_key"
                      type="button"
                      @click="generatePresharedKey"
                      class="inline-flex items-center gap-1 rounded-md bg-warning-600 px-2 py-1 text-xs font-semibold text-white hover:bg-warning-500 transition-colors flex-shrink-0"
                    >
                      <KeyIcon class="h-3 w-3" />
                      Generate PSK
                    </button>
                  </div>
                </div>

                <!-- Access Duration -->
                <div>
                  <!-- VPN Provider Config (overlay_providers only) -->
                  <div v-if="isOverlayProviderInterface" class="rounded-lg border border-[var(--line-teal)] bg-[rgba(0,205,171,0.08)] p-4 space-y-4">
                    <div class="flex items-center gap-2">
                      <CloudArrowUpIcon class="h-5 w-5 text-[var(--teal)]" />
                      <span class="text-sm font-medium text-[var(--teal)]">VPN Provider Configuration</span>
                    </div>

                    <!-- Config File Upload with Drag & Drop -->
                    <div>
                      <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5 mb-2">
                        Import from .conf file <span class="text-xs text-text-tertiary">(Optional)</span>
                      </label>
                      <input ref="configFileInput" type="file" accept=".conf" class="hidden" @change="handleProviderConfigUpload" />
                      <div
                        @dragover.prevent="dragOver = true"
                        @dragleave.prevent="dragOver = false"
                        @drop.prevent="handleConfigDrop"
                        @click="$refs.configFileInput?.click()"
                        :class="[
                          'flex items-center justify-center px-4 py-6 border-2 border-dashed rounded-lg cursor-pointer transition-colors',
                          dragOver ? 'border-[var(--teal)] bg-[rgba(0,205,171,0.12)]' : 'border-border hover:border-[var(--line-teal)] hover:bg-[rgba(0,205,171,0.08)]'
                        ]"
                      >
                        <div class="text-center">
                          <CloudArrowUpIcon class="mx-auto h-8 w-8 text-text-tertiary" />
                          <p class="mt-1 text-sm text-text-secondary">
                            <span class="font-medium text-[var(--teal)]">Click to upload</span> or drag and drop
                          </p>
                          <p class="text-xs text-text-tertiary">.conf file from Mullvad, NordVPN, Surfshark, etc.</p>
                        </div>
                      </div>
                      <div v-if="providerConfigFileName" class="mt-2 flex items-center gap-2 text-sm text-success-600">
                        <CheckCircleIcon class="h-4 w-4" />
                        <span>{{ providerConfigFileName }}</span>
                      </div>
                    </div>

                    <!-- Endpoint (from .conf or manual) -->
                    <div>
                      <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">Endpoint <span class="text-error-500">*</span></label>
                      <input v-model="formData.endpoint" type="text" placeholder="146.70.116.98:51820"
                        class="mt-1 w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm font-mono text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]" />
                      <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">VPN provider server address (auto-filled from .conf)</p>
                    </div>

                    <!-- Country Code + City -->
                    <div class="grid grid-cols-2 gap-4">
                      <div>
                        <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">Country Code <span class="text-xs text-text-tertiary">(e.g., DE, US)</span></label>
                        <input v-model="formData.provider_country_code" type="text" maxlength="2" placeholder="AT"
                          class="mt-1 w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm font-mono uppercase text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                          @input="formData.provider_country_code = formData.provider_country_code.toUpperCase()" />
                      </div>
                      <div>
                        <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">City <span class="text-xs text-text-tertiary">(Optional)</span></label>
                        <input v-model="formData.provider_city" type="text" placeholder="Vienna"
                          class="mt-1 w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]" />
                      </div>
                    </div>

                    <!-- Autostart Toggle -->
                    <div class="flex items-center gap-3">
                      <button type="button" @click="formData.overlay_autostart = !formData.overlay_autostart"
                        :class="[formData.overlay_autostart ? 'bg-[var(--teal)]' : 'bg-surface-tertiary', 'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out']">
                        <span :class="[formData.overlay_autostart ? 'translate-x-5' : 'translate-x-0', 'pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out']" />
                      </button>
                      <span class="text-sm text-text">Autostart on agent boot</span>
                    </div>

                    <p class="text-xs text-[var(--teal)]">
                      VPN Provider peers route traffic through external VPN services. Public key and endpoint are filled from the .conf file.
                    </p>
                  </div>

                  <label v-if="!isOverlayProviderInterface" class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                    Access Duration <span class="text-xs text-text-tertiary">(Optional)</span>
                  </label>
                  <AppListbox
                    v-model="formData.expires_in_hours"
                    :options="EXPIRES_OPTIONS"
                    placeholder="Select duration..."
                    button-class="mt-1"
                  />
                  <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">Peer will be automatically disconnected after this duration</p>
                </div>
                </div>

                </div>
                <!-- Actions -->
                <div class="px-6 py-4 border-t border-border flex items-center justify-between gap-3">
                  <span class="text-[11.5px] font-mono text-[var(--fg-4)]">step {{ page + 1 }} of 2</span>
                  <div class="flex gap-3">
                    <button v-if="page === 0" type="button" @click="selectedTemplate = null" class="btn btn-ghost btn-sm">Back</button>
                    <button v-else type="button" @click="page--" class="btn btn-ghost btn-sm">Back</button>
                    <button
                      v-if="page < 1"
                      type="button"
                      @click="page++"
                      class="btn btn-primary btn-sm"
                    >
                      Continue
                    </button>
                    <button
                      v-else
                      type="submit"
                      :disabled="creating || !formData.interface_id"
                      class="btn btn-primary btn-sm flex items-center gap-2"
                      :style="(creating || !formData.interface_id) ? 'opacity:.5;cursor:not-allowed' : ''"
                    >
                      <span v-if="creating" class="h-4 w-4 animate-spin rounded-full border-2 border-white border-t-transparent"></span>
                      {{ creating ? 'Creating...' : 'Create Peer' }}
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
import { ref, computed, watch, onMounted } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild, Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import { XMarkIcon, ChevronDownIcon, ChevronRightIcon, DocumentDuplicateIcon, CloudArrowUpIcon, CheckCircleIcon, ShieldCheckIcon, ExclamationTriangleIcon, KeyIcon } from '@heroicons/vue/24/outline'
import { useToast } from '@/composables/useToast'
import { apiRequest } from '@/config/api'
import { listPeerTemplates } from '@/services/peerTemplatesApi'
import { addPeerBypassNetwork, addPeerExcludedNetwork } from '@/services/overlayClientRoutingApi.js'
import AppListbox from '@/components/ui/AppListbox.vue'

// v0.9.0.16: shared duration options for expires_in_hours dropdown.
const EXPIRES_OPTIONS = [
  { value: 0, label: 'Permanent (no expiry)' },
  { value: 1, label: '1 hour' },
  { value: 4, label: '4 hours' },
  { value: 8, label: '8 hours' },
  { value: 24, label: '24 hours' },
  { value: 168, label: '7 days' },
  { value: 720, label: '30 days' },
]
import PeerObfuscationOverrideSection from '@/components/peers/PeerObfuscationOverrideSection.vue'

const props = defineProps({
  open: {
    type: Boolean,
    required: true
  },
  interfaces: {
    type: Array,
    default: () => []
  }
})

const emit = defineEmits(['close', 'created'])

const { showToast } = useToast()

// State
const loading = ref(false)
const creating = ref(false)
const templates = ref([])
const selectedTemplate = ref(null)
// Multi-page layout for the configuration form step: 0 = Basics, 1 = Options.
const page = ref(0)

const formData = ref({
  peer_name: '',
  interface_id: null,
  expires_in_hours: 0,
  // VPN Exit Point fields (overlay_providers)
  endpoint: '',
  provider_country_code: '',
  provider_city: '',
  overlay_autostart: true,
  // AmneziaWG per-peer override of Jc/Jmin/Jmax. Only rendered when
  // the selected interface has obfuscation_enabled=true. null means
  // inherit the interface defaults.
  obfuscation_overrides: null,
})

// Alphabetically sorted entity dropdowns (case-insensitive).
const sortedInterfaces = computed(() =>
  [...(props.interfaces ?? [])].sort((a, b) =>
    String(a.interface_name || '').localeCompare(String(b.interface_name || ''), undefined, { sensitivity: 'base', numeric: true })
  )
)

const sortedTemplates = computed(() =>
  [...(templates.value ?? [])].sort((a, b) =>
    String(a.template_name || '').localeCompare(String(b.template_name || ''), undefined, { sensitivity: 'base', numeric: true })
  )
)

// Check if selected interface is overlay_providers
const isOverlayProviderInterface = computed(() => {
  if (!formData.value.interface_id) return false
  const iface = props.interfaces.find(i => i.id === formData.value.interface_id)
  return iface?.interface_role === 'overlay_providers'
})

// Resolve the selected interface's obfuscation state so the per-peer
// override section can render conditionally and use the parent values
// as placeholder hints. Returns null if no interface is selected or
// the interface doesn't have AWG enabled.
const selectedInterfaceObfuscation = computed(() => {
  if (!formData.value.interface_id) return null
  const iface = props.interfaces.find(i => i.id === formData.value.interface_id)
  if (!iface || !iface.obfuscation_enabled) return null
  return {
    obfuscation_enabled: true,
    obfuscation_config: iface.obfuscation_config || {},
  }
})

// VPN provider config upload state
const dragOver = ref(false)
const providerConfigFileName = ref('')
const configFileInput = ref(null)

const handleConfigDrop = (event) => {
  dragOver.value = false
  const file = event.dataTransfer?.files?.[0]
  if (file && file.name.endsWith('.conf')) {
    parseProviderConfig(file)
  }
}

const handleProviderConfigUpload = (event) => {
  const file = event.target?.files?.[0]
  if (file) parseProviderConfig(file)
}

const parseProviderConfig = (file) => {
  providerConfigFileName.value = file.name
  const reader = new FileReader()
  reader.onload = (e) => {
    const content = e.target?.result
    if (!content) return
    const lines = content.split('\n')
    let section = ''
    for (const line of lines) {
      const trimmed = line.trim()
      if (trimmed === '[Interface]') { section = 'interface'; continue }
      if (trimmed === '[Peer]') { section = 'peer'; continue }
      if (!trimmed || trimmed.startsWith('#')) continue
      const [key, ...rest] = trimmed.split('=')
      const value = rest.join('=').trim()
      if (section === 'interface') {
        if (key.trim() === 'PrivateKey') formData.value.provider_private_key = value
        if (key.trim() === 'Address') {
          const addrs = value.split(',').map(a => a.trim())
          formData.value.wg_interface_ip = addrs.find(a => /^\d+\.\d+\.\d+\.\d+\//.test(a)) || ''
          formData.value.wg_interface_ipv6 = addrs.find(a => a.includes(':')) || ''
        }
      }
      if (section === 'peer') {
        if (key.trim() === 'PublicKey') formData.value.public_key = value
        if (key.trim() === 'Endpoint') formData.value.endpoint = value
        if (key.trim() === 'PresharedKey') formData.value.preshared_key = value
      }
    }
    // Extract country code from filename
    const nameMatch = file.name.replace(/\.conf$/i, '')
    const ccMatch = nameMatch.match(/^([a-z]{2})[-_]/i)
    if (ccMatch) formData.value.provider_country_code = ccMatch[1].toUpperCase()
    // Derive peer name from filename
    const peerName = nameMatch.replace(/\s+/g, '-').replace(/[^a-zA-Z0-9-]/g, '').toUpperCase()
    if (peerName) formData.value.peer_name = peerName
  }
  reader.readAsText(file)
}

const selectedInterfaceName = computed(() => {
  if (!formData.value.interface_id) return ''
  const iface = props.interfaces.find(i => i.id === formData.value.interface_id)
  return iface?.interface_name || ''
})

const loadTemplates = async () => {
  loading.value = true
  try {
    const response = await listPeerTemplates()
    // API returns { data: [...] }
    templates.value = response?.data || []
  } catch (error) {
    console.error('Failed to load templates:', error)
    templates.value = []
  } finally {
    loading.value = false
  }
}

const selectTemplate = (template) => {
  selectedTemplate.value = template
  // Pre-fill interface if template has one
  if (template.interface_id) {
    formData.value.interface_id = template.interface_id
  }
}

const createPeer = async () => {
  if (!formData.value.interface_id || !selectedTemplate.value) return

  creating.value = true
  try {
    // For overlay_providers: use public key from .conf file, generate only if not provided
    let publicKey = formData.value.public_key
    let privateKey = formData.value.provider_private_key || null

    if (!publicKey) {
      // Generate keys if not imported from .conf
      const keyResponse = await apiRequest('/api/v1/wireguard/generate-keypair', { method: 'POST' })
      if (!keyResponse.public_key) {
        throw new Error('Failed to generate keys')
      }
      publicKey = keyResponse.public_key
      privateKey = keyResponse.private_key
    }

    const peerData = {
      peer_name: formData.value.peer_name || null,
      peer_type: isOverlayProviderInterface.value ? 'vpn_exit' : (selectedTemplate.value.peer_type || 'other'),
      public_key: publicKey,
      // Backend's AddPeerRequest expects JSON field `private_key` (plaintext;
      // gateway encrypts with agent key before storing). Sending it under
      // `private_key_encrypted` silently dropped the key, leaving the DB
      // column empty and breaking config download for every template-created peer.
      private_key: isOverlayProviderInterface.value ? null : privateKey,
      tunnel_type: selectedTemplate.value.tunnel_type || 'full',
      allowed_ips: isOverlayProviderInterface.value
        ? ['0.0.0.0/0', '::/0']
        : (selectedTemplate.value.allowed_ips && selectedTemplate.value.allowed_ips.length > 0)
          ? selectedTemplate.value.allowed_ips
          : (selectedTemplate.value.tunnel_type === 'full' ? ['0.0.0.0/0', '::/0'] : []),
      server_networks: selectedTemplate.value.server_networks?.join(', ') || null,
      peer_networks: selectedTemplate.value.peer_networks?.join(', ') || null,
      persistent_keepalive: selectedTemplate.value.persistent_keepalive || 25,
      expires_at: formData.value.expires_in_hours > 0
        ? new Date(Date.now() + formData.value.expires_in_hours * 3600000).toISOString()
        : null,
    }

    // Add VPN Exit Point fields for overlay_providers interfaces
    if (isOverlayProviderInterface.value) {
      peerData.endpoint = formData.value.endpoint || null
      peerData.provider_country_code = formData.value.provider_country_code?.toUpperCase() || null
      peerData.provider_city = formData.value.provider_city || null
      peerData.overlay_autostart = formData.value.overlay_autostart !== false
      peerData.wg_interface_ip = formData.value.wg_interface_ip || null
      peerData.wg_interface_ipv6 = formData.value.wg_interface_ipv6 || null
      peerData.preshared_key = formData.value.preshared_key || null
      if (privateKey) {
        peerData.private_key = privateKey
      }
    }

    // AmneziaWG per-peer override of Jc/Jmin/Jmax. Only sent when the
    // operator set at least one override field; null is omitted so the
    // gateway stores SQL NULL and the peer inherits interface defaults.
    if (formData.value.obfuscation_overrides) {
      peerData.obfuscation_overrides = formData.value.obfuscation_overrides
    }

    const response = await apiRequest(
      `/api/v1/interfaces/${formData.value.interface_id}/peers`,
      {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(peerData)
      }
    )

    if (response.ok || response.id || response.peer_id || response.success) {
      // Save bypass networks from template
      const peerId = response.peer_id || response.id
      const bypassNets = selectedTemplate.value.bypass_networks || []
      if (peerId && bypassNets.length > 0) {
        for (const network of bypassNets) {
          try {
            await addPeerBypassNetwork(peerId, network)
          } catch (err) {
            console.error('Failed to add bypass network:', network, err)
          }
        }
      }

      // Save excluded networks from template
      const excludedNets = selectedTemplate.value.excluded_networks || []
      if (peerId && excludedNets.length > 0) {
        for (const network of excludedNets) {
          try {
            await addPeerExcludedNetwork(peerId, network)
          } catch (err) {
            console.error('Failed to add excluded network:', network, err)
          }
        }
      }

      showToast('Peer created successfully from template', 'success')
      emit('created')
    } else {
      throw new Error(response.error || 'Failed to create peer')
    }
  } catch (error) {
    console.error('Failed to create peer:', error)
    showToast(error.message || 'Failed to create peer', 'error')
  } finally {
    creating.value = false
  }
}

const resetForm = () => {
  selectedTemplate.value = null
  providerConfigFileName.value = ''
  formData.value = {
    peer_name: '',
    interface_id: null,
    expires_in_hours: 0,
    endpoint: '',
    provider_country_code: '',
    provider_city: '',
    overlay_autostart: true,
    provider_private_key: '',
    public_key: '',
    preshared_key: '',
    wg_interface_ip: '',
    wg_interface_ipv6: '',
    obfuscation_overrides: null,
  }
}

// PQ-Safe status: true when a PSK will protect the tunnel against quantum attacks.
// For non-overlay peers the backend auto-generates a PSK → always safe.
// For overlay_providers the PSK must come from the imported config or be generated manually.
const isPqSafe = computed(() => {
  if (!isOverlayProviderInterface.value) return true
  return !!formData.value.preshared_key
})

// Manually generate a PSK for overlay_provider imports that didn't bring one
const generatePresharedKey = async () => {
  try {
    const response = await apiRequest('/api/v1/wireguard/generate-psk', { method: 'POST' })
    if (response.preshared_key) {
      formData.value.preshared_key = response.preshared_key
      showToast('Preshared key generated — tunnel is now PQ-Safe', 'success')
    } else {
      showToast('Failed to generate preshared key', 'error')
    }
  } catch (error) {
    console.error('PSK generation failed:', error)
    showToast('Failed to generate preshared key', 'error')
  }
}

watch(() => props.open, (isOpen) => {
  if (isOpen) {
    page.value = 0
    resetForm()
    loadTemplates()
  }
})

onMounted(() => {
  if (props.open) {
    resetForm()
    loadTemplates()
  }
})
</script>

<style scoped>
.tabs2 { display: inline-flex; gap: 4px; padding: 4px; border: 1px solid var(--line-2); border-radius: 12px; background: var(--surface-2); margin-bottom: 18px; flex-wrap: wrap; }
.tabs2 button { font-family: var(--sans); font-size: 13px; font-weight: 600; color: var(--fg-3); background: transparent; border: 0; border-radius: 9px; padding: 8px 16px; cursor: pointer; transition: .2s; }
.tabs2 button:hover { color: var(--fg); }
.tabs2 button.active { color: #04231d; background: var(--teal); }
</style>

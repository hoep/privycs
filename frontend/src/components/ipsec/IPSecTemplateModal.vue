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
              <!-- ================= HEADER ================= -->
              <div class="dlg-head">
                <span class="gi">
                  <DocumentDuplicateIcon aria-hidden="true" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> IPSEC TEMPLATE <span class="br">]</span></span>
                  <DialogTitle as="h3">{{ isEditMode ? 'Edit IPSec Template' : 'Create IPSec Template' }}</DialogTitle>
                  <p class="sub">Reusable configuration for IPSec connections</p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="handleClose">
                  <XMarkIcon aria-hidden="true" />
                </button>
              </div>

              <form @submit.prevent="submitForm">
                <div class="dlg-body">
                  <!-- Section 1: Interface & Basic Info -->
                  <div class="dlg-sec">
                    <div class="sec-t" style="display:flex;align-items:center;gap:8px">
                      <DocumentTextIcon style="width:15px;height:15px;color:var(--teal)" aria-hidden="true" />
                      Interface & Basic Information
                    </div>

                    <div style="margin-top:16px">
                      <label class="flabel">IPSec Interface <span class="req">*</span></label>
                      <AppListbox
                        :model-value="selectedInterface"
                        :options="sortedInterfaces.map(i => ({ value: i, label: `${i.interface_name} (${i.agent_id})` }))"
                        placeholder="Select an interface..."
                        :disabled="loadingInterfaces"
                        @update:model-value="onInterfaceSelected"
                      />
                      <div v-if="loadingInterfaces" class="fhint">Loading interfaces...</div>
                      <div v-else class="fhint">Connections from this template will be added to this interface</div>
                    </div>

                    <!-- Inherited Settings Info -->
                    <div v-if="selectedInterface" style="margin-top:14px;border-radius:11px;background:rgba(0,205,171,.08);border:1px solid var(--line-teal);padding:12px 14px">
                      <p style="font-size:12px;font-weight:600;color:var(--teal);margin:0 0 8px">Settings inherited from interface (can be overridden below):</p>
                      <div class="f3" style="gap:8px;font-size:12px;color:var(--fg-3)">
                        <div>Auth: <b style="color:var(--fg)">{{ getAuthLabel(selectedInterface.auth_method) }}</b></div>
                        <div>IKE: <b style="color:var(--fg)">v{{ getIkeVersion(selectedInterface.interface_mode) }}</b></div>
                        <div>DPD: <b style="color:var(--fg)">{{ selectedInterface.dpd_delay || 30 }}s</b></div>
                      </div>
                    </div>

                    <div class="f2" style="margin-top:16px">
                      <div>
                        <label class="flabel">Template Name <span class="req">*</span></label>
                        <input
                          v-model="formData.template_name"
                          type="text"
                          required
                          maxlength="100"
                          placeholder="My IPSec Template"
                          class="inp"
                        />
                      </div>

                      <div>
                        <label class="flabel">Template Type</label>
                        <AppListbox v-model="formData.template_type" :options="templateTypes" placeholder="Select type..." />
                        <div class="fhint">{{ currentTypeDescription }}</div>
                      </div>
                    </div>

                    <div style="margin-top:16px">
                      <label class="flabel">Description</label>
                      <textarea
                        v-model="formData.description"
                        rows="2"
                        placeholder="Describe the use case for this template..."
                        class="inp"
                      ></textarea>
                    </div>
                  </div>

                  <!-- Section 2: Traffic Selectors -->
                  <div class="dlg-sec">
                    <div class="sec-t" style="display:flex;align-items:center;gap:8px">
                      <GlobeAltIcon style="width:15px;height:15px;color:var(--ok-fg)" aria-hidden="true" />
                      Traffic Selectors
                    </div>

                    <div class="f2" style="margin-top:16px">
                      <!-- Local Traffic Selectors -->
                      <div>
                        <AppTooltip text="IPSec traffic selectors define which network traffic enters the tunnel. Format: CIDR notation (e.g., 10.0.0.0/8).">
                          <label class="flabel">Traffic Selectors (Local)</label>
                        </AppTooltip>
                        <input
                          v-model="localTsInput"
                          type="text"
                          placeholder="10.0.0.0/24, 192.168.1.0/24"
                          class="inp"
                        />
                        <div class="fhint">Networks behind local endpoint (CIDR)</div>
                      </div>

                      <!-- Remote Traffic Selectors -->
                      <div>
                        <AppTooltip text="IPSec traffic selectors define which network traffic enters the tunnel. Format: CIDR notation (e.g., 10.0.0.0/8).">
                          <label class="flabel">Traffic Selectors (Remote)</label>
                        </AppTooltip>
                        <input
                          v-model="remoteTsInput"
                          type="text"
                          placeholder="10.1.0.0/24, 172.16.0.0/16"
                          class="inp"
                        />
                        <div class="fhint">Networks behind remote endpoint (CIDR)</div>
                      </div>
                    </div>

                    <!-- Bypass Networks (only for overlay_clients interfaces) -->
                    <div v-if="isOverlayClientInterface" style="margin-top:16px;padding:14px;border-radius:11px;border:1px solid var(--line-teal);background:rgba(0,205,171,.08)">
                      <BypassNetworkSelector v-model="formData.bypass_networks" />
                    </div>

                    <!-- Server Networks (push_routes) -->
                    <div v-if="isOverlayClientInterface" style="margin-top:16px">
                      <AppTooltip text="Routes pushed to the client. Traffic for these networks goes through the VPN tunnel. Format: one route per line (CIDR or 'route network netmask').">
                        <label class="flabel">Push Routes</label>
                      </AppTooltip>
                      <textarea
                        v-model="formData.push_routes"
                        rows="2"
                        placeholder="10.10.10.0/24, 10.10.20.0/24"
                        class="inp mono"
                      ></textarea>
                      <div class="fhint">CIDR networks reachable through VPN server (comma-separated). Routes only these networks through the tunnel.</div>
                    </div>

                    <!-- Peer Networks -->
                    <div style="margin-top:16px">
                      <AppTooltip text="Networks that exist behind this client (e.g., a branch office LAN). The server routes traffic for these networks through this client's tunnel.">
                        <label class="flabel">Networks Behind Peer</label>
                      </AppTooltip>
                      <textarea
                        v-model="formData.peer_networks"
                        rows="2"
                        placeholder="192.168.1.0/24, 172.16.0.0/16"
                        class="inp mono"
                      ></textarea>
                      <div class="fhint">CIDR networks reachable behind this peer (comma-separated). Used for site-to-site routing.</div>
                    </div>

                    <!-- Full Tunnel Toggle -->
                    <SwitchGroup>
                      <div style="margin-top:16px;display:flex;align-items:center">
                        <AppSwitch v-model="fullTunnel" size="md" />
                        <SwitchLabel style="margin-left:12px;font-size:13.5px;color:var(--fg);cursor:pointer">
                          Full Tunnel (route all traffic: 0.0.0.0/0)
                        </SwitchLabel>
                      </div>
                    </SwitchGroup>
                  </div>

                  <!-- Section 3: Authentication -->
                  <div class="dlg-sec">
                    <div class="sec-t" style="display:flex;align-items:center;gap:8px">
                      <KeyIcon style="width:15px;height:15px;color:var(--warn-fg)" aria-hidden="true" />
                      Authentication
                    </div>

                    <div class="f2" style="margin-top:16px">
                      <!-- Auth Method -->
                      <div>
                        <label class="flabel">Authentication Method</label>
                        <AppListbox v-model="formData.auth_method" :options="authMethods" placeholder="Select method..." />
                        <div class="fhint">{{ currentAuthDescription }}</div>
                      </div>

                      <!-- IKE Version -->
                      <div>
                        <div class="flabel">IKE Version</div>
                        <div class="opt-col">
                          <div :class="['ocard', formData.ike_version === 2 ? 'sel' : '']" @click="formData.ike_version = 2">
                            <span class="radio"></span>
                            <h4>IKEv2 <span style="color:var(--ok-fg);font-weight:400">(Recommended)</span></h4>
                          </div>
                          <div :class="['ocard', formData.ike_version === 1 ? 'sel' : '']" @click="formData.ike_version = 1">
                            <span class="radio"></span>
                            <h4>IKEv1 <span style="color:var(--fg-4);font-weight:400">(Legacy)</span></h4>
                          </div>
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- Section 4: Encryption Proposals -->
                  <div class="dlg-sec">
                    <div class="sec-t" style="display:flex;align-items:center;gap:8px">
                      <ShieldCheckIcon style="width:15px;height:15px;color:var(--teal)" aria-hidden="true" />
                      Encryption Settings
                    </div>

                    <div class="f2" style="margin-top:16px">
                      <!-- IKE Proposals -->
                      <div>
                        <label class="flabel">IKE Proposals (Phase 1)</label>
                        <AppListbox
                          v-model="formData.ike_proposals"
                          :options="ikeProposals"
                          placeholder="Select proposals..."
                          multiple
                        />
                        <div class="fhint">Pick multiple proposals from the dropdown.</div>
                      </div>

                      <!-- ESP Proposals -->
                      <div>
                        <label class="flabel">ESP Proposals (Phase 2)</label>
                        <AppListbox
                          v-model="formData.esp_proposals"
                          :options="espProposals"
                          placeholder="Select proposals..."
                          multiple
                        />
                        <div class="fhint">Pick multiple proposals from the dropdown.</div>
                      </div>
                    </div>

                    <!-- Lifetimes -->
                    <div class="f2" style="margin-top:16px">
                      <div>
                        <label class="flabel">IKE Lifetime</label>
                        <input v-model="formData.ike_lifetime" type="text" placeholder="4h" class="inp" />
                        <div class="fhint">IKE SA lifetime (e.g., 4h, 8h, 1d)</div>
                      </div>

                      <div>
                        <label class="flabel">Child SA Lifetime</label>
                        <input v-model="formData.child_lifetime" type="text" placeholder="1h" class="inp" />
                        <div class="fhint">ESP SA lifetime (e.g., 1h, 2h)</div>
                      </div>
                    </div>
                  </div>

                  <!-- Section 5: DPD & Behavior -->
                  <div class="dlg-sec">
                    <div class="sec-t" style="display:flex;align-items:center;gap:8px">
                      <Cog6ToothIcon style="width:15px;height:15px;color:var(--fg-3)" aria-hidden="true" />
                      Connection Behavior
                    </div>

                    <div class="f3" style="margin-top:16px">
                      <!-- DPD Delay -->
                      <div>
                        <label class="flabel">DPD Delay</label>
                        <input v-model="formData.dpd_delay" type="text" placeholder="30s" class="inp" />
                      </div>

                      <!-- DPD Timeout -->
                      <div>
                        <label class="flabel">DPD Timeout</label>
                        <input v-model="formData.dpd_timeout" type="text" placeholder="120s" class="inp" />
                      </div>

                      <!-- DPD Action -->
                      <div>
                        <label class="flabel">DPD Action</label>
                        <AppListbox v-model="formData.dpd_action" :options="dpdActions" placeholder="Select..." />
                      </div>
                    </div>

                    <div class="f3" style="margin-top:16px">
                      <!-- Start Action -->
                      <div>
                        <label class="flabel">Start Action</label>
                        <AppListbox v-model="formData.start_action" :options="startActionOptions" />
                      </div>

                      <!-- Close Action -->
                      <div>
                        <label class="flabel">Close Action</label>
                        <AppListbox v-model="formData.close_action" :options="closeActionOptions" />
                      </div>

                      <!-- Mode -->
                      <div>
                        <label class="flabel">Mode</label>
                        <AppListbox v-model="formData.mode" :options="modeOptions" />
                      </div>
                    </div>
                  </div>

                  <!-- Error Message -->
                  <div v-if="errorMessage" class="fhint fhint-err" style="display:flex;gap:8px;align-items:flex-start;margin-top:18px;padding:12px 14px;border:1px solid var(--warn-fg);border-radius:11px;background:rgba(245,158,11,.08)">
                    <ExclamationCircleIcon style="width:18px;height:18px;flex:none" aria-hidden="true" />
                    <span>{{ errorMessage }}</span>
                  </div>
                </div>

                <!-- ================= FOOTER ================= -->
                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button type="button" class="btn btn-ghost" @click="handleClose">Cancel</button>
                    <button
                      type="submit"
                      class="btn btn-primary"
                      :disabled="isSubmitting || !isFormValid"
                      :class="(isSubmitting || !isFormValid) ? 'btn-disabled' : ''"
                    >
                      <ArrowPathIcon v-if="isSubmitting" class="animate-spin" style="width:16px;height:16px" aria-hidden="true" />
                      {{ isSubmitting ? 'Saving...' : (isEditMode ? 'Update Template' : 'Create Template') }}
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
import { ref, reactive, computed, watch, onMounted } from 'vue'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionRoot,
  TransitionChild,
  SwitchGroup,
  SwitchLabel
} from '@headlessui/vue'
import {
  XMarkIcon,
  ArrowPathIcon,
  ExclamationCircleIcon,
  DocumentTextIcon,
  DocumentDuplicateIcon,
  GlobeAltIcon,
  KeyIcon,
  ShieldCheckIcon,
  Cog6ToothIcon
} from '@heroicons/vue/24/outline'
import { useToast } from '@/composables/useToast'
import AppListbox from '@/components/ui/AppListbox.vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import {
  createIPSecTemplate,
  updateIPSecTemplate,
  TEMPLATE_TYPES,
  AUTH_METHODS,
  DPD_ACTIONS,
  IKE_PROPOSALS,
  ESP_PROPOSALS,
  DEFAULT_TEMPLATE
} from '@/services/ipsecTemplatesApi'
import { listIPSecInterfaces } from '@/services/ipsecApi'
import BypassNetworkSelector from '@/components/peers/BypassNetworkSelector.vue'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const props = defineProps({
  open: {
    type: Boolean,
    required: true
  },
  template: {
    type: Object,
    default: null
  }
})

const emit = defineEmits(['close', 'saved'])

const { showToast } = useToast()

// State
const isSubmitting = ref(false)
const errorMessage = ref('')
const localTsInput = ref('')
const remoteTsInput = ref('')
const fullTunnel = ref(false)
const interfaces = ref([])
const loadingInterfaces = ref(false)
const selectedInterface = ref(null)

// Form data
const formData = reactive({ ...DEFAULT_TEMPLATE, bypass_networks: '', push_routes: '', peer_networks: '' })

// Constants
const templateTypes = TEMPLATE_TYPES
const authMethods = AUTH_METHODS
const dpdActions = DPD_ACTIONS
const ikeProposals = IKE_PROPOSALS
const espProposals = ESP_PROPOSALS

// Options for Listbox components
const startActionOptions = [
  { value: 'none', label: tr('None (Manual)') },
  { value: 'trap', label: tr('Trap (On-Demand)') },
  { value: 'start', label: tr('Start (Immediate)') }
]

const closeActionOptions = [
  { value: 'none', label: tr('None (Stay Down)') },
  { value: 'trap', label: tr('Trap (On-Demand)') },
  { value: 'restart', label: tr('Restart (Auto-Reconnect)') }
]

const modeOptions = [
  { value: 'tunnel', label: tr('Tunnel (Network-to-Network)') },
  { value: 'transport', label: tr('Transport (Host-to-Host)') }
]

// Label maps for display
const startActionLabels = {
  'none': tr('None (Manual)'),
  'trap': tr('Trap (On-Demand)'),
  'start': tr('Start (Immediate)')
}

const closeActionLabels = {
  'none': tr('None (Stay Down)'),
  'trap': tr('Trap (On-Demand)'),
  'restart': tr('Restart (Auto-Reconnect)')
}

const modeLabels = {
  'tunnel': tr('Tunnel (Network-to-Network)'),
  'transport': tr('Transport (Host-to-Host)')
}

// Computed
const isEditMode = computed(() => props.template !== null)

const selectedTemplateType = computed(() => {
  return templateTypes.find(t => t.value === formData.template_type)
})

const selectedAuthMethod = computed(() => {
  return authMethods.find(m => m.value === formData.auth_method)
})

const selectedDpdAction = computed(() => {
  return dpdActions.find(a => a.value === formData.dpd_action)
})

const currentTypeDescription = computed(() => {
  return selectedTemplateType.value?.description || ''
})

const currentAuthDescription = computed(() => {
  return selectedAuthMethod.value?.description || ''
})

const isFormValid = computed(() => {
  return formData.template_name?.trim() && selectedInterface.value !== null
})

const isOverlayClientInterface = computed(() => {
  if (!selectedInterface.value) return false
  return selectedInterface.value.interface_role === 'overlay_clients'
})

// Alphabetically-sorted copy of the interface list (A->Z, case-insensitive),
// sorted by the same expression shown as the label.
const sortedInterfaces = computed(() =>
  [...(interfaces.value ?? [])].sort((a, b) =>
    String(a.interface_name).localeCompare(String(b.interface_name), undefined, { sensitivity: 'base', numeric: true })
  )
)

// Helper methods for interface info display
const getAuthLabel = (authMethod) => {
  const method = authMethods.find(m => m.value === authMethod)
  return method?.label || authMethod || tr('PSK')
}

const getIkeVersion = (interfaceMode) => {
  // Parse IKE version from interface mode (e.g., 'ikev2' -> '2')
  if (!interfaceMode) return '2'
  if (interfaceMode.toLowerCase().includes('ikev1')) return '1'
  return '2'
}

// Fetch available IPSec interfaces
const fetchInterfaces = async () => {
  loadingInterfaces.value = true
  try {
    const data = await listIPSecInterfaces()
    interfaces.value = data.interfaces || data || []
  } catch (err) {
    console.error('Failed to fetch IPSec interfaces:', err)
    interfaces.value = []
  } finally {
    loadingInterfaces.value = false
  }
}

// Handle interface selection - pre-fill settings from interface
const onInterfaceSelected = (iface) => {
  if (!iface) {
    selectedInterface.value = null
    formData.interface_id = null
    return
  }

  selectedInterface.value = iface
  formData.interface_id = iface.id

  // Auto-suggest template name if empty
  if (!formData.template_name) {
    formData.template_name = `${iface.interface_name} Template`
  }

  // Determine tunnel mode from interface traffic selectors
  const localTs = iface.local_ts || []
  const remoteTs = iface.remote_ts || []
  const isFullTunnelMode = (
    localTs.includes('0.0.0.0/0') ||
    remoteTs.includes('0.0.0.0/0') ||
    localTs.length === 0 // Default to full tunnel if not specified
  )

  if (isFullTunnelMode) {
    fullTunnel.value = true
    localTsInput.value = ''
    remoteTsInput.value = ''
  } else {
    fullTunnel.value = false
    localTsInput.value = localTs.join(', ')
    remoteTsInput.value = remoteTs.join(', ')
  }

  // Pre-fill settings from interface (can be overridden by user)
  if (iface.auth_method) {
    formData.auth_method = iface.auth_method
  }
  if (iface.interface_mode) {
    formData.ike_version = getIkeVersion(iface.interface_mode) === '1' ? 1 : 2
  }
  if (iface.ike_proposals && iface.ike_proposals.length > 0) {
    formData.ike_proposals = [...iface.ike_proposals]
  }
  if (iface.esp_proposals && iface.esp_proposals.length > 0) {
    formData.esp_proposals = [...iface.esp_proposals]
  }
  if (iface.dpd_delay) {
    formData.dpd_delay = iface.dpd_delay
  }
  if (iface.dpd_timeout) {
    formData.dpd_timeout = iface.dpd_timeout
  }
  if (iface.dpd_action) {
    formData.dpd_action = iface.dpd_action
  }
}

// Methods
const resetForm = () => {
  Object.assign(formData, { ...DEFAULT_TEMPLATE, bypass_networks: '' })
  localTsInput.value = ''
  remoteTsInput.value = ''
  fullTunnel.value = false
  errorMessage.value = ''
  isSubmitting.value = false
  selectedInterface.value = null
}

const loadTemplate = (template) => {
  if (!template) {
    resetForm()
    return
  }

  Object.assign(formData, {
    template_name: template.template_name || '',
    interface_id: template.interface_id || null,
    description: template.description || '',
    template_type: template.template_type || 'custom',
    auth_method: template.auth_method || 'psk',
    ike_version: template.ike_version || 2,
    ike_proposals: template.ike_proposals || ['aes256-sha256-modp2048'],
    ike_lifetime: template.ike_lifetime || '4h',
    esp_proposals: template.esp_proposals || ['aes256-sha256'],
    child_lifetime: template.child_lifetime || '1h',
    dpd_delay: template.dpd_delay || '30s',
    dpd_timeout: template.dpd_timeout || '120s',
    dpd_action: template.dpd_action || 'restart',
    start_action: template.start_action || 'none',
    close_action: template.close_action || 'none',
    mode: template.mode || 'tunnel',
    rekey_time: template.rekey_time || '3h',
    reauth_time: template.reauth_time || '0s',
    fragmentation: template.fragmentation || 'yes',
    bypass_networks: Array.isArray(template.bypass_networks) ? template.bypass_networks.join(', ') : (template.bypass_networks || ''),
    push_routes: Array.isArray(template.push_routes) ? template.push_routes.join(', ') : (template.push_routes || ''),
    peer_networks: Array.isArray(template.peer_networks) ? template.peer_networks.join(', ') : (template.peer_networks || '')
  })

  // Find and set the selected interface if interface_id exists
  if (template.interface_id && interfaces.value.length > 0) {
    const iface = interfaces.value.find(i => i.id === template.interface_id)
    if (iface) {
      selectedInterface.value = iface
    }
  }

  // Check if full tunnel
  const localTs = template.local_ts || []
  const remoteTs = template.remote_ts || []
  if (localTs.includes('0.0.0.0/0') && remoteTs.includes('0.0.0.0/0')) {
    fullTunnel.value = true
    localTsInput.value = ''
    remoteTsInput.value = ''
  } else {
    fullTunnel.value = false
    localTsInput.value = localTs.join(', ')
    remoteTsInput.value = remoteTs.join(', ')
  }
}

const handleClose = () => {
  resetForm()
  emit('close')
}

const submitForm = async () => {
  if (!isFormValid.value) return

  isSubmitting.value = true
  errorMessage.value = ''

  try {
    // Parse traffic selectors
    let localTs, remoteTs
    if (fullTunnel.value) {
      localTs = ['0.0.0.0/0', '::/0']
      remoteTs = ['0.0.0.0/0', '::/0']
    } else {
      localTs = localTsInput.value
        ? localTsInput.value.split(',').map(s => s.trim()).filter(s => s)
        : []
      remoteTs = remoteTsInput.value
        ? remoteTsInput.value.split(',').map(s => s.trim()).filter(s => s)
        : []
    }

    const payload = {
      template_name: formData.template_name.trim(),
      interface_id: formData.interface_id || null,
      description: formData.description?.trim() || '',
      template_type: formData.template_type,
      local_ts: localTs,
      remote_ts: remoteTs,
      auth_method: formData.auth_method,
      ike_version: formData.ike_version,
      ike_proposals: formData.ike_proposals,
      ike_lifetime: formData.ike_lifetime,
      esp_proposals: formData.esp_proposals,
      child_lifetime: formData.child_lifetime,
      dpd_delay: formData.dpd_delay,
      dpd_timeout: formData.dpd_timeout,
      dpd_action: formData.dpd_action,
      start_action: formData.start_action,
      close_action: formData.close_action,
      mode: formData.mode,
      rekey_time: formData.rekey_time,
      reauth_time: formData.reauth_time,
      fragmentation: formData.fragmentation,
      bypass_networks: isOverlayClientInterface.value && formData.bypass_networks
        ? formData.bypass_networks.split(',').map(s => s.trim()).filter(s => s)
        : [],
      push_routes: isOverlayClientInterface.value && formData.push_routes
        ? formData.push_routes.split(',').map(s => s.trim()).filter(s => s)
        : [],
      peer_networks: formData.peer_networks
        ? formData.peer_networks.split(',').map(s => s.trim()).filter(s => s)
        : []
    }

    if (isEditMode.value) {
      await updateIPSecTemplate(props.template.id, payload)
      showToast(tr('Template updated successfully'), 'success')
    } else {
      await createIPSecTemplate(payload)
      showToast(tr('Template created successfully'), 'success')
    }

    emit('saved')
    handleClose()
  } catch (err) {
    console.error('Failed to save template:', err)
    errorMessage.value = err.message || tr('Failed to save template')
    showToast(errorMessage.value, 'error')
  } finally {
    isSubmitting.value = false
  }
}

// Watch for template changes
watch(() => props.template, (newTemplate) => {
  loadTemplate(newTemplate)
}, { immediate: true })

// Watch for modal open
watch(() => props.open, async (isOpen) => {
  if (isOpen) {
    // Fetch interfaces first, then load template
    await fetchInterfaces()
    loadTemplate(props.template)
  }
}, { immediate: true })

// Also fetch on mount in case modal is already open
onMounted(async () => {
  if (props.open) {
    await fetchInterfaces()
    loadTemplate(props.template)
  }
})
</script>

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
            <DialogPanel class="dlg dlg--md">
              <!-- Header -->
              <div class="dlg-head">
                <span class="gi">
                  <DocumentDuplicateIcon aria-hidden="true" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> IPSEC TEMPLATE <span class="br">]</span></span>
                  <DialogTitle as="h3">Quick IPSec Template</DialogTitle>
                  <p class="sub">Create a connection template for Child SAs</p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="handleClose">
                  <XMarkIcon aria-hidden="true" />
                </button>
              </div>

              <form @submit.prevent="submitCreate">
                <div class="dlg-body">
                  <div class="dlg-sec" style="margin:0;padding:0;border:0">
                    <!-- Interface Selection (Required) -->
                    <div>
                      <label class="flabel">
                        IPSec Interface <span class="req">*</span>
                      </label>
                      <AppListbox
                        :model-value="selectedInterface?.id ?? null"
                        :options="sortedInterfaces.map(i => ({ value: i.id, label: `${i.interface_name} (${i.agent_id})` }))"
                        :placeholder="loadingInterfaces ? 'Loading interfaces...' : 'Select an interface...'"
                        @update:model-value="onInterfaceIdSelected"
                      />
                      <div class="fhint">The interface this template will create connections for</div>
                    </div>

                    <!-- Inherited Settings Info -->
                    <div v-if="selectedInterface" class="tpl-inherit">
                      <p class="tpl-inherit-t">Settings inherited from interface:</p>
                      <div class="tpl-inherit-grid">
                        <div>Auth: <span class="tpl-inherit-v">{{ getAuthLabel(selectedInterface.auth_method) }}</span></div>
                        <div>IKE: <span class="tpl-inherit-v">v{{ getIkeVersion(selectedInterface.interface_mode) }}</span></div>
                      </div>
                    </div>

                    <!-- Template Name -->
                    <div style="margin-top:18px">
                      <label class="flabel">
                        Template Name <span class="req">*</span>
                      </label>
                      <input
                        v-model="formData.template_name"
                        type="text"
                        required
                        maxlength="100"
                        placeholder="My IPSec Template"
                        class="inp"
                      />
                    </div>

                    <!-- Template Type -->
                    <div style="margin-top:18px">
                      <div class="flabel">Template Type</div>
                      <div class="f2">
                        <div
                          v-for="type in quickTypes"
                          :key="type.value"
                          :class="['ocard', formData.template_type === type.value ? 'sel' : '']"
                          @click="selectType(type.value)"
                        >
                          <span class="radio"></span>
                          <h4>{{ type.label }}</h4>
                          <p>{{ type.description }}</p>
                        </div>
                      </div>
                    </div>

                    <!-- Traffic Selector Mode -->
                    <div style="margin-top:18px">
                      <div class="flabel">Tunnel Mode</div>
                      <div class="f2">
                        <div
                          :class="['ocard', tunnelMode === 'full' ? 'sel' : '']"
                          @click="tunnelMode = 'full'"
                        >
                          <span class="radio"></span>
                          <h4>Full Tunnel</h4>
                        </div>
                        <div
                          :class="['ocard', tunnelMode === 'split' ? 'sel' : '']"
                          @click="tunnelMode = 'split'"
                        >
                          <span class="radio"></span>
                          <h4>Split Tunnel</h4>
                        </div>
                      </div>
                    </div>

                    <!-- Split Tunnel Networks (conditional) -->
                    <div v-if="tunnelMode === 'split'" class="f2" style="margin-top:18px">
                      <div>
                        <AppTooltip text="IPSec traffic selectors define which network traffic enters the tunnel. Format: CIDR notation (e.g., 10.0.0.0/8).">
                          <label class="flabel">Traffic Selectors (Local)</label>
                        </AppTooltip>
                        <input
                          v-model="localTsInput"
                          type="text"
                          placeholder="10.0.0.0/24"
                          class="inp mono"
                        />
                      </div>
                      <div>
                        <AppTooltip text="IPSec traffic selectors define which network traffic enters the tunnel. Format: CIDR notation (e.g., 10.0.0.0/8).">
                          <label class="flabel">Traffic Selectors (Remote)</label>
                        </AppTooltip>
                        <input
                          v-model="remoteTsInput"
                          type="text"
                          placeholder="10.1.0.0/24"
                          class="inp mono"
                        />
                      </div>
                    </div>

                    <!-- Bypass Networks (only for overlay_clients interfaces) -->
                    <div v-if="isOverlayClientInterface" class="p-4 rounded-lg border border-warning-200 dark:border-warning-700 bg-[rgba(0,205,171,0.08)]" style="margin-top:18px">
                      <BypassNetworkSelector v-model="formData.bypass_networks" />
                    </div>

                    <!-- Description (optional) -->
                    <div style="margin-top:18px">
                      <label class="flabel">Description</label>
                      <input
                        v-model="formData.description"
                        type="text"
                        placeholder="Optional description..."
                        class="inp"
                      />
                    </div>

                    <!-- Error Message -->
                    <div v-if="errorMessage" class="rounded-md bg-error-50 dark:bg-error-900/20 p-4" style="margin-top:18px">
                      <div class="flex">
                        <ExclamationCircleIcon class="h-5 w-5 text-error-400" />
                        <div class="ml-3">
                          <p class="text-sm text-error-700 dark:text-error-400">{{ errorMessage }}</p>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Actions -->
                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button
                      type="button"
                      @click="handleClose"
                      class="btn btn-ghost"
                    >
                      Cancel
                    </button>
                    <button
                      type="submit"
                      :disabled="isSubmitting || !isFormValid"
                      class="btn btn-primary"
                      :class="(isSubmitting || !isFormValid) ? 'btn-disabled' : ''"
                    >
                      <ArrowPathIcon v-if="isSubmitting" class="h-4 w-4 mr-2 animate-spin" />
                      {{ isSubmitting ? 'Creating...' : 'Create Template' }}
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
  TransitionChild
} from '@headlessui/vue'
import { XMarkIcon, ArrowPathIcon, ExclamationCircleIcon, DocumentDuplicateIcon } from '@heroicons/vue/24/outline'
import { useToast } from '@/composables/useToast'
import { createIPSecTemplate } from '@/services/ipsecTemplatesApi'
import { listIPSecInterfaces } from '@/services/ipsecApi'
import AppListbox from '@/components/ui/AppListbox.vue'
import BypassNetworkSelector from '@/components/peers/BypassNetworkSelector.vue'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const props = defineProps({
  open: {
    type: Boolean,
    required: true
  }
})

const emit = defineEmits(['close', 'saved'])

const { showToast } = useToast()

// Quick type options
const quickTypes = [
  { value: 'site-to-site', label: tr('Site-to-Site'), description: tr('Network-to-network VPN') },
  { value: 'roadwarrior', label: tr('Road Warrior'), description: tr('Mobile/remote clients') },
  { value: 'hub-spoke', label: tr('Hub & Spoke'), description: tr('Central hub topology') },
  { value: 'custom', label: tr('Custom'), description: tr('Custom configuration') }
]

// State
const isSubmitting = ref(false)
const errorMessage = ref('')
const tunnelMode = ref('full')
const localTsInput = ref('')
const remoteTsInput = ref('')
const interfaces = ref([])
const loadingInterfaces = ref(false)
const selectedInterface = ref(null)

const formData = reactive({
  template_name: '',
  template_type: 'site-to-site',
  description: '',
  interface_id: null,
  bypass_networks: ''
})

// Computed
const isFormValid = computed(() => {
  return formData.template_name?.trim() && selectedInterface.value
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

// Methods
const getAuthLabel = (method) => {
  const labels = {
    psk: tr('Pre-Shared Key'),
    pubkey: tr('Certificate'),
    'eap-mschapv2': tr('EAP-MSCHAPv2'),
    'eap-tls': tr('EAP-TLS'),
    'eap-radius': tr('EAP-RADIUS')
  }
  return labels[method] || method || tr('PSK')
}

const getIkeVersion = (mode) => {
  if (mode === 'ikev1') return '1'
  if (mode === 'ikev2') return '2'
  return '2'
}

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

const onInterfaceSelected = (iface) => {
  if (iface) {
    formData.interface_id = iface.id
    // Auto-generate template name if empty
    if (!formData.template_name) {
      formData.template_name = `${iface.interface_name} Template`
    }

    // Determine tunnel mode from interface traffic selectors
    const localTs = iface.local_ts || []
    const remoteTs = iface.remote_ts || []
    const isFullTunnel = (
      localTs.includes('0.0.0.0/0') ||
      remoteTs.includes('0.0.0.0/0') ||
      localTs.length === 0 // Default to full tunnel if not specified
    )

    if (isFullTunnel) {
      tunnelMode.value = 'full'
      localTsInput.value = ''
      remoteTsInput.value = ''
    } else {
      tunnelMode.value = 'split'
      localTsInput.value = localTs.join(', ')
      remoteTsInput.value = remoteTs.join(', ')
    }
  } else {
    formData.interface_id = null
  }
}

// AppListbox emits the selected interface id (scalar); resolve back to the
// full interface object, keep selectedInterface in sync, then run the same
// side effects as before (auto-name, tunnel mode detection).
const onInterfaceIdSelected = (id) => {
  const iface = interfaces.value.find(i => i.id === id) || null
  selectedInterface.value = iface
  onInterfaceSelected(iface)
}

const selectType = (type) => {
  formData.template_type = type
}

const resetForm = () => {
  formData.template_name = ''
  formData.template_type = 'site-to-site'
  formData.description = ''
  formData.interface_id = null
  formData.bypass_networks = ''
  tunnelMode.value = 'full'
  localTsInput.value = ''
  remoteTsInput.value = ''
  selectedInterface.value = null
  errorMessage.value = ''
  isSubmitting.value = false
}

const handleClose = () => {
  resetForm()
  emit('close')
}

const submitCreate = async () => {
  if (!isFormValid.value) return

  isSubmitting.value = true
  errorMessage.value = ''

  try {
    // Build traffic selectors based on mode
    let localTs, remoteTs
    if (tunnelMode.value === 'full') {
      localTs = ['0.0.0.0/0', '::/0']
      remoteTs = ['0.0.0.0/0', '::/0']
    } else {
      localTs = localTsInput.value
        ? localTsInput.value.split(',').map(s => s.trim()).filter(s => s)
        : ['10.0.0.0/8']
      remoteTs = remoteTsInput.value
        ? remoteTsInput.value.split(',').map(s => s.trim()).filter(s => s)
        : ['10.0.0.0/8']
    }

    // Determine defaults based on type
    let startAction = 'none'
    let closeAction = 'none'

    if (formData.template_type === 'roadwarrior') {
      startAction = 'start'
      closeAction = 'restart'
    } else if (formData.template_type === 'site-to-site') {
      startAction = 'start'
      closeAction = 'restart'
    } else if (formData.template_type === 'hub-spoke') {
      startAction = 'trap'
    }

    // Use settings from interface
    const iface = selectedInterface.value
    const ikeVersion = iface.interface_mode === 'ikev1' ? 1 : 2
    const ikeProposals = iface.ike_proposals
      ? (typeof iface.ike_proposals === 'string' ? iface.ike_proposals.split(',').map(s => s.trim()) : iface.ike_proposals)
      : ['aes256-sha256-modp2048']
    const espProposals = iface.esp_proposals
      ? (typeof iface.esp_proposals === 'string' ? iface.esp_proposals.split(',').map(s => s.trim()) : iface.esp_proposals)
      : ['aes256-sha256']

    const payload = {
      template_name: formData.template_name.trim(),
      interface_id: formData.interface_id,
      description: formData.description?.trim() || '',
      template_type: formData.template_type,
      local_ts: localTs,
      remote_ts: remoteTs,
      auth_method: iface.auth_method || 'psk',
      ike_version: ikeVersion,
      ike_proposals: ikeProposals,
      ike_lifetime: '4h',
      esp_proposals: espProposals,
      child_lifetime: '1h',
      dpd_delay: iface.dpd_delay ? `${iface.dpd_delay}s` : '30s',
      dpd_timeout: iface.dpd_timeout ? `${iface.dpd_timeout}s` : '120s',
      dpd_action: 'restart',
      start_action: startAction,
      close_action: closeAction,
      mode: 'tunnel',
      bypass_networks: isOverlayClientInterface.value && formData.bypass_networks
        ? formData.bypass_networks.split(',').map(s => s.trim()).filter(s => s)
        : []
    }

    await createIPSecTemplate(payload)
    showToast(tr('Template "{0}" created successfully', [formData.template_name]), 'success')
    emit('saved')
    handleClose()
  } catch (err) {
    console.error('Failed to create template:', err)
    errorMessage.value = err.message || tr('Failed to create template')
    showToast(errorMessage.value, 'error')
  } finally {
    isSubmitting.value = false
  }
}

// Watch for modal open
watch(() => props.open, (isOpen) => {
  if (isOpen) {
    fetchInterfaces()
  }
})

onMounted(() => {
  if (props.open) {
    fetchInterfaces()
  }
})
</script>

<style scoped>
.tpl-inherit {
  margin-top: 14px;
  border-radius: 10px;
  padding: 12px;
  background: rgba(0, 205, 171, .08);
  border: 1px solid var(--line-teal);
}

.tpl-inherit-t {
  font-size: 12px;
  font-weight: 600;
  color: var(--teal);
  margin: 0 0 8px;
}

.tpl-inherit-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px;
  font-size: 12px;
  color: var(--teal);
}

.tpl-inherit-v {
  font-weight: 600;
}
</style>

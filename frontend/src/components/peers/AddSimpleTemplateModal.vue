<template>
  <TransitionRoot as="template" :show="open">
    <Dialog as="div" class="relative z-50" @close="handleDialogClose">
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
            <DialogPanel class="dlg dlg--sm">
              <!-- Header -->
              <div class="dlg-head">
                <span class="gi">
                  <DocumentDuplicateIcon aria-hidden="true" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> WIREGUARD TEMPLATE <span class="br">]</span></span>
                  <DialogTitle as="h3">Create Simple Template</DialogTitle>
                  <p class="sub">Quick template creation with essential configuration only</p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="$emit('close')">
                  <XMarkIcon aria-hidden="true" />
                </button>
              </div>

              <form @submit.prevent="saveTemplate">
                <div class="dlg-body">
                  <!-- Template Name -->
                  <div>
                    <label class="flabel">
                      Template Name <span class="req">*</span>
                    </label>
                    <input
                      v-model="formData.template_name"
                      type="text"
                      required
                      class="inp"
                      placeholder="Mobile Full Tunnel"
                    />
                    <div class="fhint">A descriptive name for this template</div>
                  </div>

                  <!-- Description -->
                  <div style="margin-top:18px">
                    <label class="flabel">
                      Description <span class="opt">(Optional)</span>
                    </label>
                    <textarea
                      v-model="formData.description"
                      rows="2"
                      class="inp"
                      placeholder="Template for mobile devices with full tunnel routing"
                    ></textarea>
                  </div>

                  <!-- Interface Selection -->
                  <div style="margin-top:18px">
                    <label class="flabel">
                      Interface <span class="req">*</span>
                    </label>
                    <Menu as="div" class="relative">
                      <MenuButton class="sel selbtn">
                        <span class="truncate">{{ selectedInterfaceName || 'Select Interface' }}</span>
                        <ChevronDownIcon class="selchev" aria-hidden="true" />
                      </MenuButton>
                      <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100">
                        <MenuItems class="seldrop">
                          <MenuItem v-for="iface in sortedInterfaces" :key="iface.id" v-slot="{ active }">
                            <button
                              type="button"
                              @click="formData.interface_id = iface.id"
                              :class="['selopt', active ? 'selopt-active' : '']"
                            >
                              {{ iface.interface_name }}
                            </button>
                          </MenuItem>
                          <div v-if="interfaces.length === 0" class="px-4 py-2 text-sm text-text-secondary">
                            No interfaces available
                          </div>
                        </MenuItems>
                      </transition>
                    </Menu>
                  </div>

                  <!-- Tunnel Type Selector -->
                  <div style="margin-top:18px">
                    <label class="flabel">
                      Tunnel Type <span class="req">*</span>
                    </label>
                    <div class="f2">
                      <div
                        :class="['ocard', formData.tunnel_type === 'full' ? 'sel' : '']"
                        @click="formData.tunnel_type = 'full'"
                      >
                        <span class="radio"></span>
                        <h4>Full Tunnel</h4>
                        <p>Route all traffic</p>
                      </div>

                      <div
                        :class="['ocard', formData.tunnel_type === 'split' ? 'sel' : '']"
                        @click="formData.tunnel_type = 'split'"
                      >
                        <span class="radio"></span>
                        <h4>Split Tunnel</h4>
                        <p>Specific networks only</p>
                      </div>
                    </div>
                  </div>

                  <!-- Allowed IPs (for templates, this defines the peer's allowed_ips pattern) -->
                  <div style="margin-top:18px">
                    <div class="flex items-center justify-between">
                      <AppTooltip text="Defines which traffic is routed through the VPN tunnel. Acts as both routing table and access control. Use 0.0.0.0/0 for full tunnel.">
                      <label class="flabel" style="margin-bottom:0">
                        Allowed IPs Pattern <span class="opt">(Comma-separated)</span>
                      </label>
                      </AppTooltip>
                      <button
                        type="button"
                        @click="generateAllowedIPs"
                        class="inline-flex items-center gap-2 rounded-md bg-[rgba(0,205,171,0.12)] px-3 py-1.5 text-xs font-semibold text-[var(--teal)] shadow-sm hover:bg-[rgba(0,205,171,0.2)] focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--teal)] transition-colors"
                      >
                        <SparklesIcon class="h-4 w-4" />
                        Generate
                      </button>
                    </div>
                    <input
                      v-model="formData.allowed_ips_pattern"
                      type="text"
                      class="inp mono"
                      style="margin-top:8px"
                      :placeholder="formData.tunnel_type === 'full' ? '0.0.0.0/0, ::/0' : '10.0.0.0/8, 192.168.0.0/16'"
                    />
                    <div class="fhint">
                      {{ formData.tunnel_type === 'full' ? 'Full tunnel: routes all traffic through VPN' : 'Split tunnel: only specified networks are routed' }}
                    </div>
                  </div>

                  <!-- Server/Peer Networks (routing, server, client roles — split tunnel only) -->
                  <div v-if="formData.tunnel_type === 'split' && isRoutingLikeInterface" style="margin-top:18px">
                    <AppTooltip text="Routes pushed to the client. Traffic for these networks goes through the VPN tunnel. Format: one route per line (CIDR or 'route network netmask').">
                    <label class="flabel">
                      Networks Behind Server <span class="opt">(Push Routes)</span>
                    </label>
                    </AppTooltip>
                    <input
                      v-model="formData.server_networks"
                      type="text"
                      class="inp mono"
                      placeholder="10.0.0.0/8, 192.168.0.0/16"
                    />
                    <div class="fhint">Networks accessible through this VPN tunnel</div>
                  </div>

                  <!-- Bypass Networks (overlay_clients interfaces only) -->
                  <div v-if="isOverlayClientInterface" style="margin-top:18px">
                    <BypassNetworkSelector
                      v-model="formData.bypass_networks"
                      label="Bypass Networks"
                      helpText="Networks that bypass the overlay/privacy tunnel and go directly to the ISP."
                    />
                  </div>

                  <!-- Excluded Networks (overlay_clients interfaces only) -->
                  <div v-if="isOverlayClientInterface" style="margin-top:18px">
                    <ExcludedNetworkSelector
                      v-model="formData.excluded_networks"
                      label="Excluded Networks"
                      helpText="Networks excluded from the VPN tunnel. Traffic for these networks uses the client's local gateway instead of the VPN."
                    />
                  </div>

                  <!-- Keepalive -->
                  <div style="margin-top:18px">
                    <label class="flabel">
                      Persistent Keepalive <span class="opt">(seconds)</span>
                    </label>
                    <NumberInput
                      v-model="formData.persistent_keepalive"
                      :min="0"
                      :max="300"
                      placeholder="25"
                      inputClass="w-full"
                    />
                    <div class="fhint">
                      {{ keepaliveDescription }}
                    </div>
                  </div>

                  <!-- Error Message -->
                  <div v-if="formError" class="rounded-md bg-[rgba(0,205,171,0.08)] p-4" style="margin-top:18px">
                    <div class="flex">
                      <ExclamationCircleIcon class="h-5 w-5 text-error-400" aria-hidden="true" />
                      <div class="ml-3">
                        <p class="text-sm text-error-700 dark:text-error-200">{{ formError }}</p>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Action Buttons -->
                <div class="dlg-foot">
                  <div class="foot-btns">
                    <button
                      type="button"
                      @click="$emit('close')"
                      class="btn btn-ghost"
                    >
                      Cancel
                    </button>
                    <button
                      type="submit"
                      :disabled="saving || !isFormValid"
                      class="btn btn-primary"
                      :class="(saving || !isFormValid) ? 'btn-disabled' : ''"
                    >
                      <span v-if="saving" class="inline-block h-4 w-4 animate-spin rounded-full border-2 border-solid border-current border-r-transparent"></span>
                      {{ saving ? 'Creating...' : 'Create Template' }}
                    </button>
                  </div>
                </div>
              </form>

              <!-- Allowed IPs Generator — child of DialogPanel so parent's
                   outside-click check recognises clicks inside as "inside". -->
              <AllowedIpsGeneratorModal
                :open="showAllowedIpsGenerator"
                :initial-allowed-ips="formData.allowed_ips_pattern"
                :tunnel-type="formData.tunnel_type"
                :server-network="formData.server_networks"
                @close="showAllowedIpsGenerator = false"
                @apply="handleAllowedIpsGenerated"
              />
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup lang="ts">
import { tr } from '@/i18n'
import { ref, computed, watch, onMounted } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot, Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import { ChevronDownIcon, ExclamationCircleIcon, SparklesIcon, XMarkIcon, DocumentDuplicateIcon } from '@heroicons/vue/24/outline'
import NumberInput from '@/components/ui/NumberInput.vue'
import { getInterfaces } from '@/services/interfacesApi'
import { createPeerTemplate } from '@/services/peerTemplatesApi'
import { useToast } from '@/composables/useToast'
import { clientNetworks, splitNetworks } from '@/utils/newPeer.js'
import AllowedIpsGeneratorModal from '@/components/peers/AllowedIpsGeneratorModal.vue'
import BypassNetworkSelector from '@/components/peers/BypassNetworkSelector.vue'
import ExcludedNetworkSelector from '@/components/peers/ExcludedNetworkSelector.vue'
import AppTooltip from '@/components/ui/AppTooltip.vue'

interface WireguardInterface {
  id: number
  interface_name: string
  interface_role?: string
}

const props = defineProps<{
  open: boolean
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'created'): void
}>()

const toast = useToast()

// State
const interfaces = ref<WireguardInterface[]>([])
const saving = ref(false)
const formError = ref('')
const showAllowedIpsGenerator = ref(false)

// Form data
const formData = ref({
  template_name: '',
  description: '',
  interface_id: null as number | null,
  tunnel_type: 'full',
  allowed_ips_pattern: '',
  server_networks: '',
  persistent_keepalive: 25,
  bypass_networks: '',
  excluded_networks: ''
})

// Computed
// Alphabetically sorted interface dropdown (case-insensitive, A->Z).
const sortedInterfaces = computed(() =>
  [...(interfaces.value ?? [])].sort((a, b) =>
    String(a.interface_name || '').localeCompare(String(b.interface_name || ''), undefined, { sensitivity: 'base', numeric: true })
  )
)

const selectedInterfaceName = computed(() => {
  if (!formData.value.interface_id) return ''
  const iface = interfaces.value.find(i => i.id === formData.value.interface_id)
  return iface?.interface_name || ''
})

const isOverlayProviderInterface = computed(() => {
  if (!formData.value.interface_id) return false
  const iface = interfaces.value.find(i => i.id === formData.value.interface_id)
  return iface?.interface_role === 'overlay_providers'
})

const isOverlayClientInterface = computed(() => {
  if (!formData.value.interface_id) return false
  const iface = interfaces.value.find(i => i.id === formData.value.interface_id)
  return iface?.interface_role === 'overlay_clients'
})

const isRoutingLikeInterface = computed(() => {
  if (!formData.value.interface_id) return false
  const iface = interfaces.value.find(i => i.id === formData.value.interface_id)
  return ['routing', 'server', 'client'].includes(iface?.interface_role)
})

const keepaliveDescription = computed(() => {
  const value = formData.value.persistent_keepalive
  if (value === 0) return tr('Disabled (no keepalive packets)')
  if (value <= 25) return tr('{0}s (recommended for mobile devices and NAT traversal)', [value])
  return tr('{0}s (custom keepalive interval)', [value])
})

const isFormValid = computed(() => {
  return formData.value.template_name.trim() &&
         formData.value.interface_id
})

// Watch for modal open
watch(() => props.open, async (isOpen) => {
  if (isOpen) {
    resetForm()
    await loadInterfaces()
  }
})

// Methods
const resetForm = () => {
  formData.value = {
    template_name: '',
    description: '',
    interface_id: null,
    tunnel_type: 'full',
    allowed_ips_pattern: '',
    server_networks: '',
    persistent_keepalive: 25,
    bypass_networks: '',
    excluded_networks: ''
  }
  formError.value = ''
}

const loadInterfaces = async () => {
  try {
    const response = await getInterfaces()
    let interfaceList: WireguardInterface[] = []
    if (Array.isArray(response)) {
      interfaceList = response
    } else if (response && response.data && Array.isArray(response.data)) {
      interfaceList = response.data
    } else if (response && Array.isArray(response.interfaces)) {
      interfaceList = response.interfaces
    }
    interfaces.value = interfaceList
  } catch (error) {
    console.error('Failed to load interfaces:', error)
    toast.error(tr('Failed to load interfaces'))
  }
}

const generateAllowedIPs = () => {
  // Open the generator modal
  showAllowedIpsGenerator.value = true
}

const handleAllowedIpsGenerated = (generatedIPs: string) => {
  formData.value.allowed_ips_pattern = generatedIPs
  showAllowedIpsGenerator.value = false
}

const handleDialogClose = () => {
  // Only close the parent dialog if the generator modal is not open
  if (!showAllowedIpsGenerator.value) {
    emit('close')
  }
}

const saveTemplate = async () => {
  if (!isFormValid.value) return

  saving.value = true
  formError.value = ''

  try {
    const parseNetworks = splitNetworks

    // Allowed IPs other than "everything" make it a split tunnel.
    const pattern = splitNetworks(clientNetworks(formData.value.allowed_ips_pattern))
    const split = formData.value.tunnel_type === 'split' || pattern.length > 0
    const serverNetworksArray = split
      ? [...new Set([...pattern, ...splitNetworks(isRoutingLikeInterface.value ? formData.value.server_networks : '')])]
      : []
    if (split && !serverNetworksArray.length) {
      formError.value = tr('Split tunnel needs at least one network')
      return
    }

    // Parse excluded networks (only for overlay_clients)
    const excludedNetworksArray = isOverlayClientInterface.value
      ? parseNetworks(formData.value.excluded_networks)
      : []

    const bypassNetworksArray = isOverlayClientInterface.value
      ? parseNetworks(formData.value.bypass_networks)
      : []

    const templateData = {
      template_name: formData.value.template_name,
      description: formData.value.description || '',
      interface_id: formData.value.interface_id,
      tunnel_type: split ? 'split' : 'full',
      server_networks: serverNetworksArray,
      peer_networks: [] as string[],
      persistent_keepalive: formData.value.persistent_keepalive,
      bypass_networks: bypassNetworksArray,
      excluded_networks: excludedNetworksArray
    }

    const result = await createPeerTemplate(templateData)

    if (result.success) {
      toast.success(tr('Template created successfully'))
      emit('created')
    } else {
      formError.value = result.error || tr('Failed to create template')
    }
  } catch (error: any) {
    console.error('Save template failed:', error)
    formError.value = error.message || tr('Failed to create template')
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  if (props.open) {
    loadInterfaces()
  }
})
</script>

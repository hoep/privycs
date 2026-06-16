<template>
  <TransitionRoot as="template" :show="isOpen">
    <Dialog class="relative z-50" @close="closeModal">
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
            <DialogPanel class="relative transform rounded-2xl bg-surface border border-border text-left shadow-2xl transition-all sm:my-8 sm:w-full sm:max-w-4xl">
              <!-- Header -->
              <div class="px-6 py-4 border-b border-border">
                <div class="flex items-start justify-between">
                  <div>
                    <div style="font-family:var(--mono);font-size:10px;letter-spacing:.16em;text-transform:uppercase;color:var(--teal);margin-bottom:6px">[ WIREGUARD TEMPLATE ]</div>
                    <DialogTitle as="h3" class="text-lg font-semibold text-text">
                      {{ isEditMode ? 'Edit Peer Template' : 'Create Peer Template' }}
                    </DialogTitle>
                    <p class="mt-1 text-sm" style="color:var(--fg-3)">
                      {{ isEditMode ? 'Update template configuration for WireGuard peers' : 'Create a reusable configuration template for WireGuard peers' }}
                    </p>
                  </div>
                  <button
                    type="button"
                    class="rounded-[8px] focus:outline-none focus:ring-2 focus:ring-[var(--teal)]"
                    style="color:var(--fg-3)"
                    @click="closeModal"
                  >
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>
              </div>

              <!-- Form -->
              <form @submit.prevent="handleSubmit" class="mt-0">
                <div class="px-6 py-5 space-y-6">
                  <!-- Template Name & Interface -->
                  <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
                    <!-- Template Name -->
                    <div>
                      <label for="template-name" class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                        Template Name
                        <span class="text-error-500">*</span>
                      </label>
                      <input
                        id="template-name"
                        v-model="formData.template_name"
                        type="text"
                        required
                        maxlength="100"
                        placeholder="e.g., Mobile Device Template"
                        class="mt-1 w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                      />
                      <p class="mt-1 text-xs text-text-secondary">
                        Descriptive name for this template (max 100 characters)
                      </p>
                    </div>

                    <!-- Interface Selection (Headless UI Menu) -->
                    <div>
                      <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5 mb-1">
                        Interface
                        <span class="text-error-500">*</span>
                      </label>
                      <Menu as="div" class="relative">
                        <MenuButton :disabled="isEditMode" class="inline-flex w-full justify-between items-center gap-x-1.5 rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm text-text hover:border-[var(--line-teal)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)] disabled:opacity-50 disabled:cursor-not-allowed">
                          <span class="truncate">{{ selectedInterfaceName || 'Select an interface' }}</span>
                          <ChevronDownIcon class="-mr-1 h-5 w-5 text-text-tertiary" aria-hidden="true" />
                        </MenuButton>
                        <transition
                          enter-active-class="transition ease-out duration-100"
                          enter-from-class="transform opacity-0 scale-95"
                          enter-to-class="transform opacity-100 scale-100"
                          leave-active-class="transition ease-in duration-75"
                          leave-from-class="transform opacity-100 scale-100"
                          leave-to-class="transform opacity-0 scale-95"
                        >
                          <MenuItems class="absolute left-0 z-10 mt-2 w-full origin-top-left rounded-md bg-surface border border-border shadow-lg focus:outline-none">
                            <div class="py-1">
                              <MenuItem v-for="iface in sortedInterfaces" :key="iface.id" v-slot="{ active }">
                                <button
                                  type="button"
                                  @click="formData.interface_id = iface.id"
                                  :class="[
                                    active ? 'bg-surface-secondary text-text' : 'text-text',
                                    formData.interface_id === iface.id ? 'font-semibold' : 'font-normal',
                                    'flex items-center px-4 py-2 text-sm w-full text-left'
                                  ]"
                                >
                                  <GlobeAltIcon class="mr-3 h-5 w-5 text-text-tertiary" aria-hidden="true" />
                                  {{ iface.interface_name }}
                                </button>
                              </MenuItem>
                              <div v-if="interfaces.length === 0" class="px-4 py-2 text-sm text-text-secondary">
                                No interfaces available
                              </div>
                            </div>
                          </MenuItems>
                        </transition>
                      </Menu>
                      <p class="mt-1 text-xs text-text-secondary">
                        {{ isEditMode ? 'Interface cannot be changed after creation' : 'Select the interface for this template' }}
                      </p>
                    </div>
                  </div>

                  <!-- Tunnel Type -->
                  <div>
                    <AppRadioGroup
                      v-model="formData.tunnel_type"
                      label="Tunnel Type *"
                      :columns="2"
                      :options="[
                        { value: 'full', label: 'Full Tunnel', description: 'Route all traffic through VPN (0.0.0.0/0)' },
                        { value: 'split', label: 'Split Tunnel', description: 'Route only specific networks' },
                      ]"
                    />
                  </div>

                  <!-- Networks behind server / peer (routing, server, client roles — split tunnel only) -->
                  <div v-if="formData.tunnel_type === 'split' && isRoutingLikeInterface" class="space-y-6">
                    <NetworkSelector
                      v-model:server-networks="formData.server_networks"
                      v-model:peer-networks="formData.peer_networks"
                      server-label="Server Networks"
                      peer-label="Networks Behind Peer"
                      server-help-text="Networks accessible through the VPN server. Added to the peer's AllowedIPs so traffic for these networks is routed through the WireGuard tunnel."
                      peer-help-text="Networks that exist behind this peer (e.g., a branch office LAN). Added to the server's routing table so traffic for these networks is sent through this peer's tunnel."
                    />

                    <div v-if="!formData.server_networks && !formData.peer_networks" class="p-3 bg-[rgba(0,205,171,0.08)] border border-[var(--line-teal)] rounded-md">
                      <p class="text-sm text-[var(--teal)]">
                        Split tunnel requires at least one server or peer network
                      </p>
                    </div>
                  </div>

                  <!-- Persistent Keepalive -->
                  <div>
                    <label for="keepalive" class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                      Persistent Keepalive (seconds)
                    </label>
                    <div class="mt-2 flex items-center gap-4">
                      <AppSlider
                        id="keepalive"
                        v-model.number="formData.persistent_keepalive"
                        :min="0"
                        :max="300"
                        :step="5"
                        class="flex-1"
                      />
                      <NumberInput
                        v-model="formData.persistent_keepalive"
                        :min="0"
                        :max="300"
                        size="sm"
                        input-class="w-20"
                      />
                    </div>
                    <p class="mt-1 text-xs text-text-secondary">
                      {{ keepaliveDescription }}
                    </p>
                  </div>

                  <!-- Overlay Client Settings (only shown for overlay_clients interfaces) -->
                  <div v-if="isOverlayClientInterface" class="space-y-6 border-t border-border pt-6">
                    <div class="flex items-center gap-2">
                      <ShieldCheckIcon class="h-5 w-5 text-[var(--teal)]" />
                      <h4 class="text-sm font-semibold text-text">VPN Exit Routing Settings</h4>
                    </div>

                    <!-- Routing Policy -->
                    <AppRadioGroup
                      v-model="formData.routing_policy"
                      label="Default Routing Policy"
                      :columns="2"
                      :options="routingPolicies.map(p => ({ value: p.value, label: p.name, description: p.description }))"
                    />

                    <!-- Round Robin Settings (only shown when round_robin is selected) -->
                    <div v-if="formData.routing_policy === 'round_robin'" class="grid grid-cols-2 gap-4">
                      <div>
                        <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5 mb-1">Region</label>
                        <ThemedSelect
                          v-model="formData.round_robin_region"
                          :options="regionOptions"
                        />
                      </div>
                      <div>
                        <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5 mb-1">Rotation Interval</label>
                        <ThemedSelect
                          v-model="formData.round_robin_interval"
                          :options="rotationIntervalOptions"
                        />
                      </div>
                    </div>

                    <!-- Bypass Networks -->
                    <BypassNetworkSelector
                      v-model="formData.bypass_networks"
                      label="Bypass Networks"
                      helpText="Networks that bypass the overlay/privacy tunnel and go directly to the ISP. Used for streaming services or geo-dependent content."
                    />

                    <!-- Excluded Networks -->
                    <ExcludedNetworkSelector
                      v-model="formData.excluded_networks"
                      label="Excluded Networks"
                      helpText="Networks excluded from the VPN tunnel. Traffic for these networks uses the client's local gateway instead of the VPN."
                    />
                  </div>

                  <!-- Description -->
                  <div>
                    <label for="description" class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                      Description
                    </label>
                    <textarea
                      id="description"
                      v-model="formData.description"
                      rows="3"
                      placeholder="Template description and use case..."
                      class="mt-1 block w-full rounded-md border border-border bg-surface px-3 py-2 text-sm text-text placeholder-text-tertiary focus:border-[var(--teal)] focus:outline-none focus:ring-1 focus:ring-[var(--teal)]"
                    ></textarea>
                    <p class="mt-1 text-xs text-text-secondary">
                      Optional description to help identify this template's purpose
                    </p>
                  </div>
                </div>

                <!-- Actions -->
                <div class="px-6 py-4 border-t border-border flex justify-end gap-3">
                  <button
                    type="button"
                    @click="closeModal"
                    class="btn btn-ghost btn-sm"
                  >
                    Cancel
                  </button>
                  <button
                    type="submit"
                    :disabled="!isFormValid || isSubmitting"
                    class="btn btn-primary btn-sm"
                    :style="(!isFormValid || isSubmitting) ? 'opacity:.5;cursor:not-allowed' : ''"
                  >
                    <span v-if="!isSubmitting">{{ isEditMode ? 'Update Template' : 'Create Template' }}</span>
                    <span v-else class="flex items-center gap-2">
                      <svg class="animate-spin h-4 w-4 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                      </svg>
                      Saving...
                    </span>
                  </button>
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
import { ref, computed, watch } from 'vue'
import AppRadioGroup from '@/components/ui/AppRadioGroup.vue'
import AppSlider from '@/components/ui/AppSlider.vue'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionRoot,
  TransitionChild,
  Menu,
  MenuButton,
  MenuItem,
  MenuItems
} from '@headlessui/vue'
import {
  ChevronDownIcon,
  GlobeAltIcon,
  ShieldCheckIcon,
  XMarkIcon
} from '@heroicons/vue/24/outline'
import NetworkSelector from './NetworkSelector.vue'
import BypassNetworkSelector from './BypassNetworkSelector.vue'
import ExcludedNetworkSelector from './ExcludedNetworkSelector.vue'
import ThemedSelect from '../ui/ThemedSelect.vue'
import NumberInput from '@/components/ui/NumberInput.vue'
import { getInterfaces } from '../../services/interfacesApi'
import { createPeerTemplate, updatePeerTemplate } from '../../services/peerTemplatesApi'
import { useToast } from '../../composables/useToast'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const regionOptions = [
  { value: 'all', label: 'All Regions' },
  { value: 'europe', label: 'Europe' },
  { value: 'americas', label: 'Americas' },
  { value: 'asia', label: 'Asia' },
  { value: 'oceania', label: 'Oceania' },
  { value: 'africa', label: 'Africa' }
]

const rotationIntervalOptions = [
  { value: 300, label: '5 minutes' },
  { value: 600, label: '10 minutes' },
  { value: 1800, label: '30 minutes' },
  { value: 3600, label: '1 hour' },
  { value: 21600, label: '6 hours' },
  { value: 86400, label: '24 hours' }
]

const props = defineProps({
  isOpen: {
    type: Boolean,
    required: true
  },
  template: {
    type: Object,
    default: null
  }
})

const emit = defineEmits(['close', 'saved'])
const toast = useToast()

// State
const interfaces = ref([])
const isSubmitting = ref(false)
const isEditMode = computed(() => props.template !== null)

// Form data (peer_type removed)
const formData = ref({
  template_name: '',
  interface_id: null,
  tunnel_type: 'full',
  server_networks: '',
  peer_networks: '',
  persistent_keepalive: 0,
  description: '',
  // Overlay client specific fields
  bypass_networks: '',
  excluded_networks: '',
  routing_policy: 'geo_nearest',
  round_robin_region: 'europe',
  round_robin_interval: 300
})

// Routing policies for overlay clients
const routingPolicies = [
  { value: 'geo_nearest', name: 'Geographic', description: 'Closest to client location' },
  { value: 'lowest_latency', name: 'Lowest Latency', description: 'Best performance' },
  { value: 'round_robin', name: 'Round Robin', description: 'Rotate between exits' },
  { value: 'manual', name: 'Manual', description: 'Select specific exit' }
]

// Check if selected interface is overlay_clients
const isOverlayClientInterface = computed(() => {
  if (!formData.value.interface_id) return false
  const iface = interfaces.value.find(i => i.id === formData.value.interface_id)
  return iface?.interface_role === 'overlay_clients'
})

// Check if selected interface is a routing-like role (shows server/peer network fields)
const isRoutingLikeInterface = computed(() => {
  if (!formData.value.interface_id) return false
  const iface = interfaces.value.find(i => i.id === formData.value.interface_id)
  return ['routing', 'server', 'client'].includes(iface?.interface_role)
})

// Computed
// Alphabetically sorted interface dropdown (A->Z, case-insensitive).
const sortedInterfaces = computed(() =>
  [...(interfaces.value ?? [])].sort((a, b) =>
    String(a.interface_name || '').localeCompare(String(b.interface_name || ''), undefined, { sensitivity: 'base', numeric: true })
  )
)

const selectedInterfaceName = computed(() => {
  const iface = interfaces.value.find(i => i.id === formData.value.interface_id)
  return iface ? iface.interface_name : ''
})

const keepaliveDescription = computed(() => {
  const value = formData.value.persistent_keepalive
  if (value === 0) return 'Disabled (no keepalive packets)'
  if (value <= 25) return `${value}s (recommended for mobile devices and NAT traversal)`
  return `${value}s (custom keepalive interval)`
})

const isFormValid = computed(() => {
  if (!formData.value.template_name.trim()) return false
  if (!formData.value.interface_id) return false
  if (formData.value.tunnel_type === 'split') {
    if (!formData.value.server_networks && !formData.value.peer_networks) {
      return false
    }
  }
  return true
})

// Methods
const loadInterfaces = async () => {
  try {
    const response = await getInterfaces()

    // Handle different response formats
    let interfaceList = []
    if (Array.isArray(response)) {
      interfaceList = response
    } else if (response && response.data && Array.isArray(response.data)) {
      interfaceList = response.data
    } else if (response && Array.isArray(response.interfaces)) {
      interfaceList = response.interfaces
    }

    interfaces.value = interfaceList

    if (interfaceList.length === 0) {
      console.warn('[PeerTemplateModal] No interfaces available')
      toast.warning('No interfaces available. Please create an interface first.')
    }
  } catch (error) {
    console.error('[PeerTemplateModal] Failed to load interfaces:', error)
    console.error('[PeerTemplateModal] Error details:', {
      message: error.message,
      status: error.status,
      isAuthError: error.isAuthError
    })
    toast.error(`Failed to load interfaces: ${error.message}`)
  }
}

const loadTemplateData = () => {
  if (props.template) {
    formData.value = {
      template_name: props.template.template_name,
      interface_id: props.template.interface_id,
      tunnel_type: props.template.tunnel_type,
      server_networks: Array.isArray(props.template.server_networks) ? props.template.server_networks.join(',') : (props.template.server_networks || ''),
      peer_networks: Array.isArray(props.template.peer_networks) ? props.template.peer_networks.join(',') : (props.template.peer_networks || ''),
      persistent_keepalive: props.template.persistent_keepalive || 0,
      description: props.template.description || '',
      // Overlay client specific fields
      bypass_networks: Array.isArray(props.template.bypass_networks) ? props.template.bypass_networks.join(',') : (props.template.bypass_networks || ''),
      excluded_networks: Array.isArray(props.template.excluded_networks) ? props.template.excluded_networks.join(',') : (props.template.excluded_networks || ''),
      routing_policy: props.template.routing_policy || 'geo_nearest',
      round_robin_region: props.template.round_robin_region || 'europe',
      round_robin_interval: props.template.round_robin_interval || 300
    }
  }
}

const resetForm = () => {
  formData.value = {
    template_name: '',
    interface_id: null,
    tunnel_type: 'full',
    server_networks: '',
    peer_networks: '',
    persistent_keepalive: 0,
    description: '',
    // Overlay client specific fields
    bypass_networks: '',
    excluded_networks: '',
    routing_policy: 'geo_nearest',
    round_robin_region: 'europe',
    round_robin_interval: 300
  }
}

const handleSubmit = async () => {
  if (!isFormValid.value || isSubmitting.value) return

  isSubmitting.value = true
  try {
    // Convert string networks to arrays for API
    const payload = {
      ...formData.value,
      server_networks: formData.value.server_networks ? formData.value.server_networks.split(',').map(s => s.trim()).filter(s => s) : [],
      peer_networks: formData.value.peer_networks ? formData.value.peer_networks.split(',').map(s => s.trim()).filter(s => s) : [],
      bypass_networks: formData.value.bypass_networks ? formData.value.bypass_networks.split(',').map(s => s.trim()).filter(s => s) : [],
      excluded_networks: formData.value.excluded_networks ? formData.value.excluded_networks.split(',').map(s => s.trim()).filter(s => s) : []
    }

    // Only include overlay client fields if this is an overlay_clients interface
    if (!isOverlayClientInterface.value) {
      delete payload.bypass_networks
      delete payload.excluded_networks
      delete payload.routing_policy
      delete payload.round_robin_region
      delete payload.round_robin_interval
    }

    if (isEditMode.value) {
      await updatePeerTemplate(props.template.id, payload)
      toast.success('Template updated successfully')
    } else {
      await createPeerTemplate(payload)
      toast.success('Template created successfully')
    }
    emit('saved')
    closeModal()
  } catch (error) {
    console.error('Failed to save template:', error)
    toast.error(error.response?.data?.message || 'Failed to save template')
  } finally {
    isSubmitting.value = false
  }
}

const closeModal = () => {
  if (!isSubmitting.value) {
    resetForm()
    emit('close')
  }
}

// Watchers - use immediate: true to ensure loadTemplateData runs when modal is first opened
// This is critical because v-if creates the component fresh each time, so the watcher
// needs to fire immediately when the component mounts with isOpen already true
watch(() => props.isOpen, (newValue) => {
  if (newValue) {
    loadInterfaces()
    if (isEditMode.value) {
      loadTemplateData()
    } else {
      resetForm()
    }
  }
}, { immediate: true })
</script>

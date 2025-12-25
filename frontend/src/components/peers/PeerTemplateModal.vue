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
        <div class="fixed inset-0 bg-gray-500/75 dark:bg-gray-900/75 transition-opacity" />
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
            <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white dark:bg-gray-800 px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-4xl sm:p-6">
              <!-- Header -->
              <div class="sm:flex sm:items-start mb-6">
                <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-primary-100 dark:bg-primary-900/20 sm:mx-0 sm:h-10 sm:w-10">
                  <DocumentDuplicateIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" aria-hidden="true" />
                </div>
                <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left w-full">
                  <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-gray-900 dark:text-white">
                    {{ isEditMode ? 'Edit Peer Template' : 'Create Peer Template' }}
                  </DialogTitle>
                  <div class="mt-2">
                    <p class="text-sm text-gray-500 dark:text-gray-400">
                      {{ isEditMode ? 'Update template configuration for WireGuard peers' : 'Create a reusable configuration template for WireGuard peers' }}
                    </p>
                  </div>
                </div>
              </div>

              <!-- Form -->
              <form @submit.prevent="handleSubmit" class="mt-0">
                <div class="space-y-6">
                  <!-- Template Name & Interface -->
                  <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
                    <!-- Template Name -->
                    <div>
                      <label for="template-name" class="block text-sm font-medium text-gray-900 dark:text-white">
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
                        class="mt-1 block w-full rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 px-3 py-2 text-sm text-gray-900 dark:text-white placeholder-gray-400 dark:placeholder-gray-500 focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                      />
                      <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                        Descriptive name for this template (max 100 characters)
                      </p>
                    </div>

                    <!-- Interface Selection (Headless UI Menu) -->
                    <div>
                      <label class="block text-sm font-medium text-gray-900 dark:text-white mb-1">
                        Interface
                        <span class="text-error-500">*</span>
                      </label>
                      <Menu as="div" class="relative">
                        <MenuButton :disabled="isEditMode" class="inline-flex w-full justify-between items-center gap-x-1.5 rounded-md bg-white dark:bg-gray-700 px-3 py-2 text-sm text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 disabled:opacity-50 disabled:cursor-not-allowed">
                          <span class="truncate">{{ selectedInterfaceName || 'Select an interface' }}</span>
                          <ChevronDownIcon class="-mr-1 h-5 w-5 text-gray-500" aria-hidden="true" />
                        </MenuButton>
                        <transition
                          enter-active-class="transition ease-out duration-100"
                          enter-from-class="transform opacity-0 scale-95"
                          enter-to-class="transform opacity-100 scale-100"
                          leave-active-class="transition ease-in duration-75"
                          leave-from-class="transform opacity-100 scale-100"
                          leave-to-class="transform opacity-0 scale-95"
                        >
                          <MenuItems class="absolute left-0 z-10 mt-2 w-full origin-top-left rounded-md bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700 shadow-lg focus:outline-none">
                            <div class="py-1">
                              <MenuItem v-for="iface in interfaces" :key="iface.id" v-slot="{ active }">
                                <button
                                  type="button"
                                  @click="formData.interface_id = iface.id"
                                  :class="[
                                    active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300',
                                    formData.interface_id === iface.id ? 'font-semibold' : 'font-normal',
                                    'flex items-center px-4 py-2 text-sm w-full text-left'
                                  ]"
                                >
                                  <GlobeAltIcon class="mr-3 h-5 w-5 text-gray-400" aria-hidden="true" />
                                  {{ iface.interface_name }}
                                </button>
                              </MenuItem>
                              <div v-if="interfaces.length === 0" class="px-4 py-2 text-sm text-gray-500 dark:text-gray-400">
                                No interfaces available
                              </div>
                            </div>
                          </MenuItems>
                        </transition>
                      </Menu>
                      <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                        {{ isEditMode ? 'Interface cannot be changed after creation' : 'Select the interface for this template' }}
                      </p>
                    </div>
                  </div>

                  <!-- Tunnel Type -->
                  <div>
                    <label class="block text-sm font-medium text-gray-900 dark:text-white mb-2">
                      Tunnel Type
                      <span class="text-error-500">*</span>
                    </label>
                    <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
                      <label class="flex items-center p-3 border rounded-md cursor-pointer" :class="[
                        formData.tunnel_type === 'full'
                          ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20'
                          : 'border-gray-300 dark:border-gray-600 hover:bg-gray-50 dark:hover:bg-gray-700'
                      ]">
                        <input
                          v-model="formData.tunnel_type"
                          type="radio"
                          value="full"
                          class="h-4 w-4 text-primary-600 focus:ring-primary-500"
                        />
                        <span class="ml-3">
                          <span class="block text-sm font-medium text-gray-900 dark:text-white">Full Tunnel</span>
                          <span class="block text-xs text-gray-500 dark:text-gray-400">Route all traffic through VPN (0.0.0.0/0)</span>
                        </span>
                      </label>
                      <label class="flex items-center p-3 border rounded-md cursor-pointer" :class="[
                        formData.tunnel_type === 'split'
                          ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20'
                          : 'border-gray-300 dark:border-gray-600 hover:bg-gray-50 dark:hover:bg-gray-700'
                      ]">
                        <input
                          v-model="formData.tunnel_type"
                          type="radio"
                          value="split"
                          class="h-4 w-4 text-primary-600 focus:ring-primary-500"
                        />
                        <span class="ml-3">
                          <span class="block text-sm font-medium text-gray-900 dark:text-white">Split Tunnel</span>
                          <span class="block text-xs text-gray-500 dark:text-gray-400">Route only specific networks</span>
                        </span>
                      </label>
                    </div>
                  </div>

                  <!-- Networks (only for split tunnel) -->
                  <div v-if="formData.tunnel_type === 'split'" class="space-y-6">
                    <NetworkSelector
                      v-model:server-networks="formData.server_networks"
                      v-model:peer-networks="formData.peer_networks"
                      server-label="Networks Behind Server"
                      peer-label="Networks Behind Peer"
                      server-help-text="Networks accessible through the VPN server (used in peer AllowedIPs)"
                      peer-help-text="Local networks that should be routed through the tunnel"
                    />

                    <div v-if="!formData.server_networks && !formData.peer_networks" class="p-3 bg-warning-50 dark:bg-warning-900/20 border border-warning-200 dark:border-warning-800 rounded-md">
                      <p class="text-sm text-warning-800 dark:text-warning-200">
                        Split tunnel requires at least one server or peer network
                      </p>
                    </div>
                  </div>

                  <!-- Persistent Keepalive -->
                  <div>
                    <label for="keepalive" class="block text-sm font-medium text-gray-900 dark:text-white">
                      Persistent Keepalive (seconds)
                    </label>
                    <div class="mt-2 flex items-center gap-4">
                      <input
                        id="keepalive"
                        v-model.number="formData.persistent_keepalive"
                        type="range"
                        min="0"
                        max="300"
                        step="5"
                        class="flex-1 h-2 bg-gray-200 dark:bg-gray-700 rounded-lg appearance-none cursor-pointer accent-primary-600"
                      />
                      <input
                        v-model.number="formData.persistent_keepalive"
                        type="number"
                        min="0"
                        max="300"
                        class="w-20 rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 px-3 py-2 text-sm text-gray-900 dark:text-white focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                      />
                    </div>
                    <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                      {{ keepaliveDescription }}
                    </p>
                  </div>

                  <!-- Overlay Client Settings (only shown for overlay_clients interfaces) -->
                  <div v-if="isOverlayClientInterface" class="space-y-6 border-t border-gray-200 dark:border-gray-700 pt-6">
                    <div class="flex items-center gap-2">
                      <ShieldCheckIcon class="h-5 w-5 text-success-600 dark:text-success-400" />
                      <h4 class="text-sm font-semibold text-gray-900 dark:text-white">VPN Exit Routing Settings</h4>
                    </div>

                    <!-- Routing Policy -->
                    <div>
                      <label class="block text-sm font-medium text-gray-900 dark:text-white mb-2">
                        Default Routing Policy
                      </label>
                      <div class="grid grid-cols-2 gap-3">
                        <label
                          v-for="policy in routingPolicies"
                          :key="policy.value"
                          class="flex items-center p-3 border rounded-md cursor-pointer"
                          :class="[
                            formData.routing_policy === policy.value
                              ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20'
                              : 'border-gray-300 dark:border-gray-600 hover:bg-gray-50 dark:hover:bg-gray-700'
                          ]"
                        >
                          <input
                            v-model="formData.routing_policy"
                            type="radio"
                            :value="policy.value"
                            class="h-4 w-4 text-primary-600 focus:ring-primary-500"
                          />
                          <span class="ml-3">
                            <span class="block text-sm font-medium text-gray-900 dark:text-white">{{ policy.name }}</span>
                            <span class="block text-xs text-gray-500 dark:text-gray-400">{{ policy.description }}</span>
                          </span>
                        </label>
                      </div>
                    </div>

                    <!-- Round Robin Settings (only shown when round_robin is selected) -->
                    <div v-if="formData.routing_policy === 'round_robin'" class="grid grid-cols-2 gap-4">
                      <div>
                        <label class="block text-sm font-medium text-gray-900 dark:text-white mb-1">Region</label>
                        <select
                          v-model="formData.round_robin_region"
                          class="block w-full rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 px-3 py-2 text-sm text-gray-900 dark:text-white focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                        >
                          <option value="all">All Regions</option>
                          <option value="europe">Europe</option>
                          <option value="americas">Americas</option>
                          <option value="asia">Asia</option>
                          <option value="oceania">Oceania</option>
                          <option value="africa">Africa</option>
                        </select>
                      </div>
                      <div>
                        <label class="block text-sm font-medium text-gray-900 dark:text-white mb-1">Rotation Interval</label>
                        <select
                          v-model.number="formData.round_robin_interval"
                          class="block w-full rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 px-3 py-2 text-sm text-gray-900 dark:text-white focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                        >
                          <option :value="300">5 minutes</option>
                          <option :value="600">10 minutes</option>
                          <option :value="1800">30 minutes</option>
                          <option :value="3600">1 hour</option>
                          <option :value="21600">6 hours</option>
                          <option :value="86400">24 hours</option>
                        </select>
                      </div>
                    </div>

                    <!-- Bypass Networks -->
                    <div>
                      <label class="block text-sm font-medium text-gray-900 dark:text-white mb-1">
                        VPN Exit Bypass Networks
                      </label>
                      <p class="text-xs text-gray-500 dark:text-gray-400 mb-2">
                        Networks that should NOT be routed through VPN exits (e.g., local networks)
                      </p>
                      <NetworkSelector
                        v-model:server-networks="formData.bypass_networks"
                        server-label=""
                        server-help-text=""
                        :show-peer-networks="false"
                      />
                    </div>
                  </div>

                  <!-- Description -->
                  <div>
                    <label for="description" class="block text-sm font-medium text-gray-900 dark:text-white">
                      Description
                    </label>
                    <textarea
                      id="description"
                      v-model="formData.description"
                      rows="3"
                      placeholder="Template description and use case..."
                      class="mt-1 block w-full rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 px-3 py-2 text-sm text-gray-900 dark:text-white placeholder-gray-400 dark:placeholder-gray-500 focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                    ></textarea>
                    <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                      Optional description to help identify this template's purpose
                    </p>
                  </div>
                </div>

                <!-- Actions -->
                <div class="mt-6 flex items-center justify-end gap-3">
                  <button
                    type="button"
                    @click="closeModal"
                    class="rounded-md bg-white dark:bg-gray-700 px-4 py-2 text-sm font-semibold text-gray-900 dark:text-white shadow-sm border border-gray-300 dark:border-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 dark:focus:ring-offset-gray-800"
                  >
                    Cancel
                  </button>
                  <button
                    type="submit"
                    :disabled="!isFormValid || isSubmitting"
                    class="inline-flex justify-center items-center rounded-md bg-primary-600 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 dark:focus:ring-offset-gray-800 disabled:opacity-50 disabled:cursor-not-allowed"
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
  DocumentDuplicateIcon,
  ChevronDownIcon,
  GlobeAltIcon,
  ShieldCheckIcon
} from '@heroicons/vue/24/outline'
import NetworkSelector from './NetworkSelector.vue'
import { getInterfaces } from '../../services/interfacesApi'
import { createPeerTemplate, updatePeerTemplate } from '../../services/peerTemplatesApi'
import { useToast } from '../../composables/useToast'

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
  routing_policy: 'geo',
  round_robin_region: 'europe',
  round_robin_interval: 300
})

// Routing policies for overlay clients
const routingPolicies = [
  { value: 'geo', name: 'Geographic', description: 'Closest to client location' },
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

// Computed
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
    console.log('[PeerTemplateModal] Loading interfaces...')
    const response = await getInterfaces()
    console.log('[PeerTemplateModal] Raw response:', response)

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
    console.log('[PeerTemplateModal] Loaded interfaces count:', interfaceList.length, interfaceList)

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
      routing_policy: props.template.routing_policy || 'geo',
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
    routing_policy: 'geo',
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
      bypass_networks: formData.value.bypass_networks ? formData.value.bypass_networks.split(',').map(s => s.trim()).filter(s => s) : []
    }

    // Only include overlay client fields if this is an overlay_clients interface
    if (!isOverlayClientInterface.value) {
      delete payload.bypass_networks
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

// Watchers
watch(() => props.isOpen, (newValue) => {
  if (newValue) {
    loadInterfaces()
    if (isEditMode.value) {
      loadTemplateData()
    } else {
      resetForm()
    }
  }
})
</script>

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
            <DialogPanel class="modal relative transform overflow-hidden px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-4xl sm:p-6">
              <!-- Header -->
              <div class="sm:flex sm:items-start mb-6">
                <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-primary-100 dark:bg-primary-900/20 sm:mx-0 sm:h-10 sm:w-10">
                  <DocumentDuplicateIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" aria-hidden="true" />
                </div>
                <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left w-full">
                  <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-text">
                    {{ isEditMode ? 'Edit Client Template' : 'Create Client Template' }}
                  </DialogTitle>
                  <div class="mt-2">
                    <p class="text-sm text-text-secondary">
                      {{ isEditMode ? 'Update template configuration for OpenVPN clients' : 'Create a reusable configuration template for OpenVPN clients' }}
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
                      <label for="template-name" class="block text-sm font-medium text-text">
                        Template Name
                        <span class="text-error-500">*</span>
                      </label>
                      <input
                        id="template-name"
                        v-model="formData.template_name"
                        type="text"
                        required
                        maxlength="100"
                        placeholder="e.g., Remote Access Template"
                        class="mt-1 block w-full rounded-md border border-border bg-background px-3 py-2 text-sm text-text placeholder-text-tertiary focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                      />
                      <p class="mt-1 text-xs text-text-secondary">
                        Descriptive name for this template (max 100 characters)
                      </p>
                    </div>

                    <!-- Interface Selection -->
                    <div>
                      <label class="block text-sm font-medium text-text mb-1">
                        Interface
                        <span class="text-error-500">*</span>
                      </label>
                      <Menu as="div" class="relative">
                        <MenuButton :disabled="isEditMode" class="inline-flex w-full justify-between items-center gap-x-1.5 rounded-md bg-background px-3 py-2 text-sm text-text ring-1 ring-inset ring-border hover:bg-surface-secondary disabled:opacity-50 disabled:cursor-not-allowed">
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
                          <MenuItems class="absolute left-0 z-10 mt-2 w-full origin-top-left rounded-md bg-surface border border-border shadow-lg focus:outline-none max-h-60 overflow-y-auto">
                            <div class="py-1">
                              <MenuItem v-for="iface in interfaces" :key="iface.id" v-slot="{ active }">
                                <button
                                  type="button"
                                  @click="formData.interface_id = iface.id"
                                  :class="[
                                    active ? 'bg-surface-secondary text-text' : 'text-text',
                                    formData.interface_id === iface.id ? 'font-semibold' : 'font-normal',
                                    'flex items-center px-4 py-2 text-sm w-full text-left'
                                  ]"
                                >
                                  <component
                                    :is="iface.interface_role === 'overlay_providers' ? GlobeAltIcon : ServerIcon"
                                    class="mr-3 h-5 w-5 text-text-tertiary"
                                    aria-hidden="true"
                                  />
                                  <span class="flex-1">{{ iface.interface_name }}</span>
                                  <span v-if="iface.interface_role === 'overlay_providers'" class="ml-2 text-xs text-primary-500">VPN Provider</span>
                                </button>
                              </MenuItem>
                              <div v-if="interfaces.length === 0" class="px-4 py-2 text-sm text-text-secondary">
                                No OpenVPN interfaces available
                              </div>
                            </div>
                          </MenuItems>
                        </transition>
                      </Menu>
                      <p class="mt-1 text-xs text-text-secondary">
                        {{ isEditMode ? 'Interface cannot be changed after creation' : 'Select the OpenVPN interface for this template' }}
                      </p>
                    </div>
                  </div>

                  <!-- VPN Provider Exit Point Template Settings (for overlay_providers interfaces) -->
                  <div v-if="isProviderInterface" class="space-y-6">
                    <div class="p-4 rounded-lg border border-primary-200 dark:border-primary-700 bg-primary-50 dark:bg-primary-900/20">
                      <h4 class="text-sm font-semibold text-text flex items-center gap-2 mb-2">
                        <GlobeAltIcon class="h-5 w-5 text-primary-500" />
                        VPN Provider Exit Point Template
                      </h4>
                      <p class="text-xs text-text-secondary mb-4">
                        Define default settings for VPN exit points. These values will be pre-filled when creating new exit points.
                      </p>

                      <!-- Default Provider Credentials -->
                      <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                        <div>
                          <label class="block text-sm font-medium text-text mb-1">
                            Default Username
                            <span class="text-xs text-text-tertiary">(Optional)</span>
                          </label>
                          <input
                            v-model="providerFormData.username"
                            type="text"
                            placeholder="VPN provider username"
                            class="block w-full rounded-md border border-border bg-background px-3 py-2 text-sm text-text placeholder-text-tertiary focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                          />
                          <p class="mt-1 text-xs text-text-secondary">
                            Pre-filled when creating new exit points
                          </p>
                        </div>
                        <div>
                          <label class="block text-sm font-medium text-text mb-1">
                            Default Password
                            <span class="text-xs text-text-tertiary">(Optional)</span>
                          </label>
                          <input
                            v-model="providerFormData.password"
                            type="password"
                            placeholder="VPN provider password"
                            class="block w-full rounded-md border border-border bg-background px-3 py-2 text-sm text-text placeholder-text-tertiary focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                          />
                          <p class="mt-1 text-xs text-text-secondary">
                            Pre-filled when creating new exit points
                          </p>
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- Client Type & Tunnel Type (hidden for overlay_providers) -->
                  <div v-if="!isProviderInterface" class="grid grid-cols-1 md:grid-cols-2 gap-6">
                    <!-- Client Type -->
                    <div>
                      <label class="block text-sm font-medium text-text mb-2">
                        Client Type
                      </label>
                      <ThemedSelect
                        v-model="formData.client_type"
                        :options="clientTypeOptions"
                      />
                    </div>

                    <!-- Tunnel Type -->
                    <div>
                      <label class="block text-sm font-medium text-text mb-2">
                        Tunnel Type
                        <span class="text-error-500">*</span>
                      </label>
                      <div class="flex space-x-4">
                        <label class="flex items-center p-3 border rounded-md cursor-pointer flex-1" :class="[
                          formData.tunnel_type === 'full'
                            ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20'
                            : 'border-border hover:bg-surface-tertiary'
                        ]">
                          <input
                            v-model="formData.tunnel_type"
                            type="radio"
                            value="full"
                            class="h-4 w-4 text-primary-600 focus:ring-primary-500"
                          />
                          <span class="ml-3">
                            <span class="block text-sm font-medium text-text">Full</span>
                          </span>
                        </label>
                        <label class="flex items-center p-3 border rounded-md cursor-pointer flex-1" :class="[
                          formData.tunnel_type === 'split'
                            ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20'
                            : 'border-border hover:bg-surface-tertiary'
                        ]">
                          <input
                            v-model="formData.tunnel_type"
                            type="radio"
                            value="split"
                            class="h-4 w-4 text-primary-600 focus:ring-primary-500"
                          />
                          <span class="ml-3">
                            <span class="block text-sm font-medium text-text">Split</span>
                          </span>
                        </label>
                      </div>
                    </div>
                  </div>

                  <!-- Redirect Gateway (for full tunnel, hidden for overlay_providers) -->
                  <div v-if="formData.tunnel_type === 'full' && !isProviderInterface" class="flex items-center">
                    <input
                      id="redirect-gateway"
                      v-model="formData.redirect_gateway"
                      type="checkbox"
                      class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-border rounded"
                    />
                    <label for="redirect-gateway" class="ml-2 block text-sm text-text">
                      Push redirect-gateway to client (route all traffic through VPN)
                    </label>
                  </div>

                  <!-- Networks (for split tunnel, hidden for overlay_providers) -->
                  <div v-if="formData.tunnel_type === 'split' && !isProviderInterface" class="grid grid-cols-1 md:grid-cols-2 gap-6">
                    <!-- Push Routes -->
                    <div>
                      <div class="flex items-center justify-between mb-1">
                        <label for="push-routes" class="block text-sm font-medium text-text" title="Routes pushed to the client. Traffic for these networks goes through the VPN tunnel. Format: one route per line (CIDR or 'route network netmask').">
                          Push Routes
                        </label>
                        <button type="button" @click.stop="showCalculator = true"
                          class="inline-flex items-center gap-1 text-xs text-primary-600 hover:text-primary-500">
                          <CalculatorIcon class="h-4 w-4" />
                          Calculator
                        </button>
                      </div>
                      <NetworkSelector
                        v-model="formData.push_routes"
                        placeholder="e.g., 10.0.0.0/8, 192.168.0.0/16"
                      />
                      <p class="mt-1 text-xs text-text-secondary">
                        Networks accessible through the VPN (push "route ...")
                      </p>
                    </div>

                    <!-- Networks Behind Peer -->
                    <div>
                      <label for="iroute" class="block text-sm font-medium text-text" title="Networks that exist behind this client (e.g., a branch office LAN). The server routes traffic for these networks through this client's tunnel.">
                        Networks Behind Peer
                      </label>
                      <NetworkSelector
                        v-model="formData.iroute"
                        placeholder="e.g., 192.168.100.0/24"
                      />
                      <p class="mt-1 text-xs text-text-secondary">
                        Networks behind the client (internal routing)
                      </p>
                    </div>
                  </div>

                  <!-- DNS Servers (hidden for overlay_providers) -->
                  <div v-if="!isProviderInterface">
                    <label for="push-dns" class="block text-sm font-medium text-text" title="DNS servers pushed to the client for name resolution through the VPN tunnel.">
                      DNS Servers
                    </label>
                    <input
                      id="push-dns"
                      v-model="formData.push_dns"
                      type="text"
                      placeholder="e.g., 10.100.10.8, 10.100.11.8"
                      class="mt-1 block w-full rounded-md border border-border bg-background px-3 py-2 text-sm text-text placeholder-text-tertiary focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                    />
                    <p class="mt-1 text-xs text-text-secondary">
                      Comma-separated DNS servers to push to client
                    </p>
                  </div>

                  <!-- Bypass Networks (only for overlay_clients interfaces) -->
                  <div v-if="isOverlayClientInterface" class="p-4 rounded-lg border border-warning-200 dark:border-warning-700 bg-primary-50 dark:bg-primary-900/20">
                    <BypassNetworkSelector
                      v-model="formData.bypass_networks"
                      label="Bypass Networks"
                      helpText="Networks that bypass the overlay/privacy tunnel and go directly to the ISP. Used for streaming services or geo-dependent content."
                    />
                  </div>

                  <!-- Excluded Networks (for all non-provider templates) -->
                  <ExcludedNetworkSelector
                    v-if="!isProviderInterface"
                    v-model="formData.excluded_networks"
                    label="Excluded Networks"
                    helpText="Networks routed via the client's local gateway, bypassing the VPN. Required for split-tunnel setups to keep local traffic local."
                  />

                  <!-- Keepalive (hidden for overlay_providers) -->
                  <div v-if="!isProviderInterface" class="grid grid-cols-1 md:grid-cols-2 gap-6">
                    <div>
                      <label for="keepalive-ping" class="block text-sm font-medium text-text">
                        Keepalive Ping (seconds)
                      </label>
                      <NumberInput
                        v-model="formData.keepalive_ping"
                        :min="0"
                        :max="300"
                        class="mt-1"
                      />
                    </div>
                    <div>
                      <label for="keepalive-timeout" class="block text-sm font-medium text-text">
                        Keepalive Timeout (seconds)
                      </label>
                      <NumberInput
                        v-model="formData.keepalive_timeout"
                        :min="0"
                        :max="3600"
                        class="mt-1"
                      />
                    </div>
                  </div>

                  <!-- Push Reset (hidden for overlay_providers) -->
                  <div v-if="!isProviderInterface" class="flex items-center">
                    <input
                      id="push-reset"
                      v-model="formData.push_reset"
                      type="checkbox"
                      class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-border rounded"
                    />
                    <label for="push-reset" class="ml-2 block text-sm text-text">
                      Push Reset (reset server push options for this client)
                    </label>
                  </div>

                  <!-- Description -->
                  <div>
                    <label for="description" class="block text-sm font-medium text-text">
                      Description
                    </label>
                    <textarea
                      id="description"
                      v-model="formData.description"
                      rows="3"
                      placeholder="Template description and use case..."
                      class="mt-1 block w-full rounded-md border border-border bg-surface px-3 py-2 text-sm text-text placeholder-text-secondary focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                    ></textarea>
                    <p class="mt-1 text-xs text-text-secondary">
                      Optional description to help identify this template's purpose
                    </p>
                  </div>
                </div>

                <!-- Actions -->
                <div class="mt-6 flex items-center justify-end gap-3">
                  <button
                    type="button"
                    @click="closeModal"
                    class="rounded-md bg-surface px-4 py-2 text-sm font-semibold text-text shadow-sm border border-border hover:bg-surface-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 dark:focus:ring-offset-surface"
                  >
                    Cancel
                  </button>
                  <button
                    type="submit"
                    :disabled="!isFormValid || isSubmitting"
                    class="inline-flex justify-center items-center rounded-md bg-primary-600 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 dark:focus:ring-offset-surface disabled:opacity-50 disabled:cursor-not-allowed"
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

              <!-- Push Routes Calculator — child of DialogPanel so parent's
                   outside-click check recognises clicks inside as "inside". -->
              <AllowedIpsGeneratorModal
                :open="showCalculator"
                mode="openvpn"
                @close="showCalculator = false"
                @apply="applyCalculatorRoutes"
                @apply-excluded="applyCalculatorExcluded"
              />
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
  ServerIcon,
  GlobeAltIcon
} from '@heroicons/vue/24/outline'
import { CalculatorIcon } from '@heroicons/vue/24/solid'
import NetworkSelector from '../peers/NetworkSelector.vue'
import BypassNetworkSelector from '../peers/BypassNetworkSelector.vue'
import ExcludedNetworkSelector from '../peers/ExcludedNetworkSelector.vue'
import AllowedIpsGeneratorModal from '../peers/AllowedIpsGeneratorModal.vue'
import NumberInput from '@/components/ui/NumberInput.vue'
import { getOpenVPNInterfaces } from '../../services/openvpnApi'
import { createClientTemplate, updateClientTemplate } from '../../services/openvpnClientTemplatesApi'
import { useToast } from '../../composables/useToast'
import ThemedSelect from '../ui/ThemedSelect.vue'

const clientTypeOptions = [
  { value: 'standard', label: 'Standard (Remote Access)' },
  { value: 'site-to-site', label: 'Site-to-Site (Branch Office)' },
  { value: 'mobile', label: 'Mobile (Nomadic)' },
  { value: 'server', label: 'Server (P2P Server)' },
  { value: 'router', label: 'Router (Routing Node)' }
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
const showCalculator = ref(false)

// Form data
const formData = ref({
  template_name: '',
  interface_id: null,
  tunnel_type: 'split',
  redirect_gateway: false,
  push_routes: '',
  iroute: '',
  push_dns: '',
  push_options: '',
  client_type: 'standard',
  keepalive_ping: 10,
  keepalive_timeout: 120,
  push_reset: false,
  description: '',
  bypass_networks: '',
  excluded_networks: ''
})

// Check if selected interface is an overlay_clients interface
const isOverlayClientInterface = computed(() => {
  if (!formData.value.interface_id) return false
  const iface = interfaces.value.find(i => i.id === formData.value.interface_id)
  return iface?.interface_role === 'overlay_clients'
})

// Check if selected interface is an overlay_providers interface (VPN Exit Points)
const isProviderInterface = computed(() => {
  if (!formData.value.interface_id) return false
  const iface = interfaces.value.find(i => i.id === formData.value.interface_id)
  return iface?.interface_role === 'overlay_providers'
})

// VPN Provider template defaults
const providerFormData = ref({
  username: '',
  password: ''
})

// Computed
const selectedInterfaceName = computed(() => {
  const iface = interfaces.value.find(i => i.id === formData.value.interface_id)
  return iface ? iface.interface_name : ''
})

const isFormValid = computed(() => {
  if (!formData.value.template_name.trim()) return false
  if (!formData.value.interface_id) return false

  // For VPN Provider templates, only name and interface required
  if (isProviderInterface.value) {
    return true
  }

  // For regular templates, require networks for split tunnel
  if (formData.value.tunnel_type === 'split') {
    if (!formData.value.push_routes && !formData.value.iroute) {
      return false
    }
  }
  return true
})

// Methods
const loadInterfaces = async () => {
  try {
    const response = await getOpenVPNInterfaces()
    let interfaceList = []
    if (Array.isArray(response)) {
      interfaceList = response
    } else if (response && response.data && Array.isArray(response.data)) {
      interfaceList = response.data
    } else if (response && Array.isArray(response.interfaces)) {
      interfaceList = response.interfaces
    }
    interfaces.value = interfaceList
  } catch (error) {
    console.error('Failed to load OpenVPN interfaces:', error)
    toast.error('Failed to load interfaces')
  }
}

const loadTemplateData = () => {
  if (props.template) {
    formData.value = {
      template_name: props.template.template_name,
      interface_id: props.template.interface_id,
      tunnel_type: props.template.tunnel_type,
      redirect_gateway: props.template.redirect_gateway || false,
      push_routes: Array.isArray(props.template.push_routes) ? props.template.push_routes.join(',') : (props.template.push_routes || ''),
      iroute: Array.isArray(props.template.iroute) ? props.template.iroute.join(',') : (props.template.iroute || ''),
      push_dns: Array.isArray(props.template.push_dns) ? props.template.push_dns.join(',') : (props.template.push_dns || ''),
      push_options: Array.isArray(props.template.push_options) ? props.template.push_options.join(',') : (props.template.push_options || ''),
      client_type: props.template.client_type || 'standard',
      keepalive_ping: props.template.keepalive_ping || 10,
      keepalive_timeout: props.template.keepalive_timeout || 120,
      push_reset: props.template.push_reset || false,
      description: props.template.description || '',
      bypass_networks: Array.isArray(props.template.bypass_networks) ? props.template.bypass_networks.join(',') : (props.template.bypass_networks || ''),
      excluded_networks: Array.isArray(props.template.excluded_networks) ? props.template.excluded_networks.join(',') : (props.template.excluded_networks || '')
    }
    // Load VPN Provider defaults
    providerFormData.value = {
      username: props.template.default_username || '',
      password: props.template.default_password || ''
    }
  }
}

const resetForm = () => {
  formData.value = {
    template_name: '',
    interface_id: null,
    tunnel_type: 'split',
    redirect_gateway: false,
    push_routes: '',
    iroute: '',
    push_dns: '',
    push_options: '',
    client_type: 'standard',
    keepalive_ping: 10,
    keepalive_timeout: 120,
    push_reset: false,
    description: '',
    bypass_networks: '',
    excluded_networks: ''
  }
}

const parseNetworks = (networksStr) => {
  if (!networksStr) return []
  return networksStr.split(',').map(n => n.trim()).filter(n => n)
}

const resetProviderForm = () => {
  providerFormData.value = {
    username: '',
    password: ''
  }
}

const handleSubmit = async () => {
  if (!isFormValid.value) return

  isSubmitting.value = true
  try {
    let templateData

    // For VPN Provider templates, use same structure but with sensible defaults
    if (isProviderInterface.value) {
      templateData = {
        template_name: formData.value.template_name.trim(),
        interface_id: formData.value.interface_id,
        description: formData.value.description.trim(),
        tunnel_type: 'full',
        client_type: 'standard',
        redirect_gateway: false,
        push_routes: [],
        iroute: [],
        push_dns: [],
        push_options: [],
        keepalive_ping: 10,
        keepalive_timeout: 60,
        push_reset: false,
        bypass_networks: [],
        // VPN Provider template defaults
        default_username: providerFormData.value.username.trim(),
        default_password: providerFormData.value.password
      }
    } else {
      templateData = {
        template_name: formData.value.template_name.trim(),
        interface_id: formData.value.interface_id,
        tunnel_type: formData.value.tunnel_type,
        redirect_gateway: formData.value.redirect_gateway,
        push_routes: parseNetworks(formData.value.push_routes),
        iroute: parseNetworks(formData.value.iroute),
        push_dns: parseNetworks(formData.value.push_dns),
        push_options: parseNetworks(formData.value.push_options),
        client_type: formData.value.client_type,
        keepalive_ping: formData.value.keepalive_ping,
        keepalive_timeout: formData.value.keepalive_timeout,
        push_reset: formData.value.push_reset,
        description: formData.value.description.trim(),
        bypass_networks: isOverlayClientInterface.value ? parseNetworks(formData.value.bypass_networks) : [],
        excluded_networks: parseNetworks(formData.value.excluded_networks)
      }
    }

    if (isEditMode.value) {
      await updateClientTemplate(props.template.id, templateData)
      toast.success('Template updated successfully')
    } else {
      await createClientTemplate(templateData)
      toast.success('Template created successfully')
    }

    emit('saved')
  } catch (error) {
    console.error('Failed to save template:', error)
    toast.error(error.response?.data?.message || 'Failed to save template')
  } finally {
    isSubmitting.value = false
  }
}

const closeModal = () => {
  emit('close')
}

const applyCalculatorRoutes = (routes) => {
  formData.value.push_routes = routes
  showCalculator.value = false
}

const applyCalculatorExcluded = (excluded) => {
  formData.value.excluded_networks = excluded
}

// Watchers - use immediate: true to ensure loadTemplateData runs when modal is first opened
// This is critical because v-if creates the component fresh each time, so the watcher
// needs to fire immediately when the component mounts with isOpen already true
watch(() => props.isOpen, (newVal) => {
  if (newVal) {
    loadInterfaces()
    if (props.template) {
      loadTemplateData()
    } else {
      resetForm()
      resetProviderForm()
    }
  }
}, { immediate: true })

watch(() => props.template, () => {
  if (props.isOpen && props.template) {
    loadTemplateData()
  }
})
</script>

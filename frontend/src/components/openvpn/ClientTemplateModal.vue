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
                    <div style="font-family:var(--mono);font-size:10px;letter-spacing:.16em;text-transform:uppercase;color:var(--teal);margin-bottom:6px">[ OPENVPN TEMPLATE ]</div>
                    <DialogTitle as="h3" class="text-lg font-semibold text-text">
                      {{ isEditMode ? 'Edit Client Template' : 'Create Client Template' }}
                    </DialogTitle>
                    <p class="mt-1 text-sm" style="color:var(--fg-3)">
                      {{ isEditMode ? 'Update template configuration for OpenVPN clients' : 'Create a reusable configuration template for OpenVPN clients' }}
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
                        placeholder="e.g., Remote Access Template"
                        class="mt-1 w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                      />
                      <p class="mt-1 text-xs text-text-secondary">
                        Descriptive name for this template (max 100 characters)
                      </p>
                    </div>

                    <!-- Interface Selection -->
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
                          <MenuItems class="absolute left-0 z-10 mt-2 w-full origin-top-left rounded-md bg-surface border border-border shadow-lg focus:outline-none max-h-60 overflow-y-auto">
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
                                  <component
                                    :is="iface.interface_role === 'overlay_providers' ? GlobeAltIcon : ServerIcon"
                                    class="mr-3 h-5 w-5 text-text-tertiary"
                                    aria-hidden="true"
                                  />
                                  <span class="flex-1">{{ iface.interface_name }}</span>
                                  <span v-if="iface.interface_role === 'overlay_providers'" class="ml-2 text-xs text-[var(--teal)]">VPN Provider</span>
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
                    <div class="p-4 rounded-lg border border-[var(--teal)] bg-[rgba(0,205,171,0.08)]">
                      <h4 class="text-sm font-semibold text-text flex items-center gap-2 mb-2">
                        <GlobeAltIcon class="h-5 w-5 text-[var(--teal)]" />
                        VPN Provider Exit Point Template
                      </h4>
                      <p class="text-xs text-text-secondary mb-4">
                        Define default settings for VPN exit points. These values will be pre-filled when creating new exit points.
                      </p>

                      <!-- Default Provider Credentials -->
                      <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                        <div>
                          <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5 mb-1">
                            Default Username
                            <span class="text-xs text-text-tertiary">(Optional)</span>
                          </label>
                          <input
                            v-model="providerFormData.username"
                            type="text"
                            placeholder="VPN provider username"
                            class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                          />
                          <p class="mt-1 text-xs text-text-secondary">
                            Pre-filled when creating new exit points
                          </p>
                        </div>
                        <div>
                          <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5 mb-1">
                            Default Password
                            <span class="text-xs text-text-tertiary">(Optional)</span>
                          </label>
                          <input
                            v-model="providerFormData.password"
                            type="password"
                            placeholder="VPN provider password"
                            class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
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
                      <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5 mb-2">
                        Client Type
                      </label>
                      <ThemedSelect
                        v-model="formData.client_type"
                        :options="clientTypeOptions"
                      />
                    </div>

                    <!-- Tunnel Type -->
                    <AppRadioGroup
                      v-model="formData.tunnel_type"
                      label="Tunnel Type *"
                      :columns="2"
                      :options="[
                        { value: 'full', label: 'Full' },
                        { value: 'split', label: 'Split' },
                      ]"
                    />
                  </div>

                  <!-- Redirect Gateway (for full tunnel, hidden for overlay_providers) -->
                  <div v-if="formData.tunnel_type === 'full' && !isProviderInterface">
                    <AppSwitch
                      v-model="formData.redirect_gateway"
                      label="Push redirect-gateway to client (route all traffic through VPN)"
                    />
                  </div>

                  <!-- Networks (for split tunnel, hidden for overlay_providers) -->
                  <div v-if="formData.tunnel_type === 'split' && !isProviderInterface" class="grid grid-cols-1 md:grid-cols-2 gap-6">
                    <!-- Push Routes -->
                    <div>
                      <div class="flex items-center justify-between mb-1">
                        <AppTooltip text="Routes pushed to the client. Traffic for these networks goes through the VPN tunnel. Format: one route per line (CIDR or 'route network netmask').">
                        <label for="push-routes" class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                          Push Routes
                        </label>
                        </AppTooltip>
                        <button type="button" @click.stop="showCalculator = true"
                          class="inline-flex items-center gap-1 text-xs text-[var(--teal)] hover:text-[var(--line-teal)]">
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
                      <AppTooltip text="Networks that exist behind this client (e.g., a branch office LAN). The server routes traffic for these networks through this client's tunnel.">
                      <label for="iroute" class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                        Networks Behind Peer
                      </label>
                      </AppTooltip>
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
                    <AppTooltip text="DNS servers pushed to the client for name resolution through the VPN tunnel.">
                    <label for="push-dns" class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                      DNS Servers
                    </label>
                    </AppTooltip>
                    <input
                      id="push-dns"
                      v-model="formData.push_dns"
                      type="text"
                      placeholder="e.g., 10.100.10.8, 10.100.11.8"
                      class="mt-1 w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                    />
                    <p class="mt-1 text-xs text-text-secondary">
                      Comma-separated DNS servers to push to client
                    </p>
                  </div>

                  <!-- Bypass Networks (only for overlay_clients interfaces) -->
                  <div v-if="isOverlayClientInterface" class="p-4 rounded-lg border border-warning-200 dark:border-warning-700 bg-[rgba(0,205,171,0.08)]">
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
                      <label for="keepalive-ping" class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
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
                      <label for="keepalive-timeout" class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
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
                  <div v-if="!isProviderInterface">
                    <AppSwitch
                      v-model="formData.push_reset"
                      label="Push Reset (reset server push options for this client)"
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
                      class="mt-1 block w-full rounded-md border border-border bg-surface px-3 py-2 text-sm text-text placeholder-text-secondary focus:border-[var(--teal)] focus:outline-none focus:ring-1 focus:ring-[var(--teal)]"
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
  ChevronDownIcon,
  ServerIcon,
  GlobeAltIcon,
  XMarkIcon
} from '@heroicons/vue/24/outline'
import { CalculatorIcon } from '@heroicons/vue/24/solid'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import AppRadioGroup from '@/components/ui/AppRadioGroup.vue'
import NetworkSelector from '../peers/NetworkSelector.vue'
import BypassNetworkSelector from '../peers/BypassNetworkSelector.vue'
import ExcludedNetworkSelector from '../peers/ExcludedNetworkSelector.vue'
import AllowedIpsGeneratorModal from '../peers/AllowedIpsGeneratorModal.vue'
import NumberInput from '@/components/ui/NumberInput.vue'
import { getOpenVPNInterfaces } from '../../services/openvpnApi'
import { createClientTemplate, updateClientTemplate } from '../../services/openvpnClientTemplatesApi'
import { useToast } from '../../composables/useToast'
import ThemedSelect from '../ui/ThemedSelect.vue'
import AppTooltip from '@/components/ui/AppTooltip.vue'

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

const sortedInterfaces = computed(() =>
  [...(interfaces.value ?? [])].sort((a, b) =>
    String(a.interface_name).localeCompare(String(b.interface_name), undefined, { sensitivity: 'base', numeric: true })
  )
)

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

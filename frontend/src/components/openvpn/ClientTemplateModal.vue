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
            <DialogPanel class="dlg dlg--lg">
              <!-- Header -->
              <div class="dlg-head">
                <span class="gi">
                  <Cog6ToothIcon aria-hidden="true" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> OPENVPN TEMPLATE <span class="br">]</span></span>
                  <DialogTitle as="h3">{{ isEditMode ? 'Edit Client Template' : 'Create Client Template' }}</DialogTitle>
                  <p class="sub">
                    {{ isEditMode ? 'Update template configuration for OpenVPN clients' : 'Create a reusable configuration template for OpenVPN clients' }}
                  </p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="closeModal">
                  <XMarkIcon aria-hidden="true" />
                </button>
              </div>

              <!-- Form -->
              <form @submit.prevent="handleSubmit">
                <div class="dlg-body">
                  <!-- Template Name & Interface -->
                  <div class="f2">
                    <!-- Template Name -->
                    <div>
                      <label for="template-name" class="flabel">Template Name <span class="req">*</span></label>
                      <input
                        id="template-name"
                        v-model="formData.template_name"
                        type="text"
                        required
                        maxlength="100"
                        placeholder="e.g., Remote Access Template"
                        class="inp"
                      />
                      <div class="fhint">Descriptive name for this template (max 100 characters)</div>
                    </div>

                    <!-- Interface Selection -->
                    <div>
                      <label class="flabel">Interface <span class="req">*</span></label>
                      <Menu as="div" class="relative">
                        <MenuButton :disabled="isEditMode" :class="['sel', 'selbtn', isEditMode ? 'opacity-50 cursor-not-allowed' : '']">
                          <span class="truncate">{{ selectedInterfaceName || 'Select an interface' }}</span>
                          <ChevronDownIcon class="selchev" aria-hidden="true" />
                        </MenuButton>
                        <transition
                          enter-active-class="transition ease-out duration-100"
                          enter-from-class="transform opacity-0 scale-95"
                          enter-to-class="transform opacity-100 scale-100"
                          leave-active-class="transition ease-in duration-75"
                          leave-from-class="transform opacity-100 scale-100"
                          leave-to-class="transform opacity-0 scale-95"
                        >
                          <MenuItems class="seldrop">
                            <MenuItem v-for="iface in sortedInterfaces" :key="iface.id" v-slot="{ active }">
                              <button
                                type="button"
                                @click="formData.interface_id = iface.id"
                                :class="['selopt', active ? 'selopt-active' : '', formData.interface_id === iface.id ? 'selopt-sel' : '']"
                              >
                                <span class="flex items-center gap-2 truncate">
                                  <component
                                    :is="iface.interface_role === 'overlay_providers' ? GlobeAltIcon : ServerIcon"
                                    class="h-4 w-4 flex-none"
                                    style="color:var(--fg-4)"
                                    aria-hidden="true"
                                  />
                                  <span class="truncate">{{ iface.interface_name }}</span>
                                </span>
                                <span v-if="iface.interface_role === 'overlay_providers'" style="font-size:11px;color:var(--teal)">VPN Provider</span>
                              </button>
                            </MenuItem>
                            <div v-if="interfaces.length === 0" class="fhint" style="padding:9px 11px">
                              No OpenVPN interfaces available
                            </div>
                          </MenuItems>
                        </transition>
                      </Menu>
                      <div class="fhint">
                        {{ isEditMode ? 'Interface cannot be changed after creation' : 'Select the OpenVPN interface for this template' }}
                      </div>
                    </div>
                  </div>

                  <!-- VPN Provider Exit Point Template Settings (for overlay_providers interfaces) -->
                  <div v-if="isProviderInterface" class="dlg-sec" style="margin-top:22px;padding-top:22px;border-top:1px solid var(--line)">
                    <div class="p-4 rounded-lg" style="border:1px solid var(--line-teal);background:rgba(0,205,171,.08)">
                      <h4 class="flex items-center gap-2" style="font-size:14px;font-weight:600;color:var(--fg);margin:0 0 8px">
                        <GlobeAltIcon class="h-5 w-5" style="color:var(--teal)" />
                        VPN Provider Exit Point Template
                      </h4>
                      <p class="fhint" style="margin:0 0 16px">
                        Define default settings for VPN exit points. These values will be pre-filled when creating new exit points.
                      </p>

                      <!-- Default Provider Credentials -->
                      <div class="f2">
                        <div>
                          <label class="flabel">Default Username <span class="opt">(Optional)</span></label>
                          <input
                            v-model="providerFormData.username"
                            type="text"
                            placeholder="VPN provider username"
                            class="inp"
                          />
                          <div class="fhint">Pre-filled when creating new exit points</div>
                        </div>
                        <div>
                          <label class="flabel">Default Password <span class="opt">(Optional)</span></label>
                          <input
                            v-model="providerFormData.password"
                            type="password"
                            autocomplete="new-password"
                            :placeholder="template?.has_default_password ? 'Stored - leave empty to keep' : 'VPN provider password'"
                            class="inp"
                          />
                          <div class="fhint">Pre-filled when creating new exit points</div>
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- Client Type & Tunnel Type (hidden for overlay_providers) -->
                  <div v-if="!isProviderInterface" class="dlg-sec" style="margin-top:22px;padding-top:22px;border-top:1px solid var(--line)">
                    <div class="f2">
                      <!-- Client Type -->
                      <div>
                        <label class="flabel">Client Type</label>
                        <ThemedSelect
                          v-model="formData.client_type"
                          :options="clientTypeOptions"
                        />
                      </div>

                      <!-- Tunnel Type -->
                      <div>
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
                    </div>
                  </div>

                  <!-- Redirect Gateway (for full tunnel, hidden for overlay_providers) -->
                  <div v-if="formData.tunnel_type === 'full' && !isProviderInterface" style="margin-top:18px">
                    <AppSwitch
                      v-model="formData.redirect_gateway"
                      label="Push redirect-gateway to client (route all traffic through VPN)"
                    />
                  </div>

                  <!-- Networks (for split tunnel, hidden for overlay_providers) -->
                  <div v-if="formData.tunnel_type === 'split' && !isProviderInterface" class="f2" style="margin-top:18px">
                    <!-- Push Routes -->
                    <div>
                      <div class="flex items-center justify-between" style="margin-bottom:8px">
                        <AppTooltip text="Routes pushed to the client. Traffic for these networks goes through the VPN tunnel. Format: one route per line (CIDR or 'route network netmask').">
                          <label for="push-routes" class="flabel" style="margin-bottom:0">Push Routes</label>
                        </AppTooltip>
                        <button type="button" @click.stop="showCalculator = true" class="flex items-center gap-1" style="font-size:12px;color:var(--teal)">
                          <CalculatorIcon class="h-4 w-4" />
                          Calculator
                        </button>
                      </div>
                      <NetworkSelector
                        v-model="formData.push_routes"
                        placeholder="e.g., 10.0.0.0/8, 192.168.0.0/16"
                      />
                      <div class="fhint">Networks accessible through the VPN (push "route ...")</div>
                    </div>

                    <!-- Networks Behind Peer -->
                    <div>
                      <AppTooltip text="Networks that exist behind this client (e.g., a branch office LAN). The server routes traffic for these networks through this client's tunnel.">
                        <label for="iroute" class="flabel">Networks Behind Peer</label>
                      </AppTooltip>
                      <NetworkSelector
                        v-model="formData.iroute"
                        placeholder="e.g., 192.168.100.0/24"
                      />
                      <div class="fhint">Networks behind the client (internal routing)</div>
                    </div>
                  </div>

                  <!-- DNS Servers (hidden for overlay_providers) -->
                  <div v-if="!isProviderInterface" style="margin-top:18px">
                    <AppTooltip text="DNS servers pushed to the client for name resolution through the VPN tunnel.">
                      <label for="push-dns" class="flabel">DNS Servers</label>
                    </AppTooltip>
                    <input
                      id="push-dns"
                      v-model="formData.push_dns"
                      type="text"
                      placeholder="e.g., 10.100.10.8, 10.100.11.8"
                      class="inp mono"
                    />
                    <div class="fhint">Comma-separated DNS servers to push to client</div>
                  </div>

                  <!-- Bypass Networks (only for overlay_clients interfaces) -->
                  <div v-if="isOverlayClientInterface" class="p-4 rounded-lg" style="margin-top:18px;border:1px solid var(--warn-fg);background:rgba(0,205,171,.08)">
                    <BypassNetworkSelector
                      v-model="formData.bypass_networks"
                      label="Bypass Networks"
                      helpText="Networks that bypass the overlay/privacy tunnel and go directly to the ISP. Used for streaming services or geo-dependent content."
                    />
                  </div>

                  <!-- Excluded Networks (for all non-provider templates) -->
                  <div v-if="!isProviderInterface" style="margin-top:18px">
                    <ExcludedNetworkSelector
                      v-model="formData.excluded_networks"
                      label="Excluded Networks"
                      helpText="Networks routed via the client's local gateway, bypassing the VPN. Required for split-tunnel setups to keep local traffic local."
                    />
                  </div>

                  <!-- Keepalive (hidden for overlay_providers) -->
                  <div v-if="!isProviderInterface" class="f2" style="margin-top:18px">
                    <div>
                      <label for="keepalive-ping" class="flabel">Keepalive Ping (seconds)</label>
                      <NumberInput
                        v-model="formData.keepalive_ping"
                        :min="0"
                        :max="300"
                      />
                    </div>
                    <div>
                      <label for="keepalive-timeout" class="flabel">Keepalive Timeout (seconds)</label>
                      <NumberInput
                        v-model="formData.keepalive_timeout"
                        :min="0"
                        :max="3600"
                      />
                    </div>
                  </div>

                  <!-- Push Reset (hidden for overlay_providers) -->
                  <div v-if="!isProviderInterface" style="margin-top:18px">
                    <AppSwitch
                      v-model="formData.push_reset"
                      label="Push Reset (reset server push options for this client)"
                    />
                  </div>

                  <!-- Description -->
                  <div style="margin-top:18px">
                    <label for="description" class="flabel">Description</label>
                    <textarea
                      id="description"
                      v-model="formData.description"
                      rows="3"
                      placeholder="Template description and use case..."
                      class="inp"
                    ></textarea>
                    <div class="fhint">Optional description to help identify this template's purpose</div>
                  </div>
                </div>

                <!-- Actions -->
                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button type="button" class="btn btn-ghost" @click="closeModal">Cancel</button>
                    <button
                      type="submit"
                      :disabled="!isFormValid || isSubmitting"
                      :class="['btn', 'btn-primary', (!isFormValid || isSubmitting) ? 'btn-disabled' : '']"
                    >
                      <span v-if="!isSubmitting">{{ isEditMode ? 'Update Template' : 'Create Template' }}</span>
                      <span v-else class="flex items-center gap-2">
                        <svg class="animate-spin h-4 w-4" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                        </svg>
                        Saving...
                      </span>
                    </button>
                  </div>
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
import { tr } from '@/i18n'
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
  XMarkIcon,
  Cog6ToothIcon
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
  { value: 'standard', label: tr('Standard (Remote Access)') },
  { value: 'site-to-site', label: tr('Site-to-Site (Branch Office)') },
  { value: 'mobile', label: tr('Mobile (Nomadic)') },
  { value: 'server', label: tr('Server (P2P Server)') },
  { value: 'router', label: tr('Router (Routing Node)') }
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
    toast.error(tr('Failed to load interfaces'))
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
      // Write-only: the stored password is never sent to the browser.
      password: ''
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
      toast.success(tr('Template updated successfully'))
    } else {
      await createClientTemplate(templateData)
      toast.success(tr('Template created successfully'))
    }

    emit('saved')
  } catch (error) {
    console.error('Failed to save template:', error)
    toast.error(error.message || tr('Failed to save template'))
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

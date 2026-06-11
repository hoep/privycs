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
            <DialogPanel class="relative transform rounded-lg bg-surface px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
              <div>
                <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-primary-500/10">
                  <BoltIcon class="h-6 w-6 text-primary-600" aria-hidden="true" />
                </div>
                <div class="mt-3 text-center sm:mt-5">
                  <DialogTitle as="h3" class="text-base font-semibold leading-6 text-text">
                    Create Simple Template
                  </DialogTitle>
                  <div class="mt-2">
                    <p class="text-sm text-text-secondary">
                      Quick template creation with essential configuration only
                    </p>
                  </div>
                </div>
              </div>

              <form @submit.prevent="saveTemplate" class="mt-5 sm:mt-6">
                <div class="space-y-4">
                  <!-- Template Name -->
                  <div>
                    <label class="block text-sm font-medium text-text">
                      Template Name <span class="text-error-500">*</span>
                    </label>
                    <div class="mt-1">
                      <input
                        v-model="formData.template_name"
                        type="text"
                        required
                        class="block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                        placeholder="Mobile Full Tunnel"
                      />
                    </div>
                    <p class="mt-1 text-xs text-text-tertiary">A descriptive name for this template</p>
                  </div>

                  <!-- Description -->
                  <div>
                    <label class="block text-sm font-medium text-text">
                      Description <span class="text-xs text-text-tertiary">(Optional)</span>
                    </label>
                    <div class="mt-1">
                      <textarea
                        v-model="formData.description"
                        rows="2"
                        class="block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                        placeholder="Template for mobile devices with full tunnel routing"
                      ></textarea>
                    </div>
                  </div>

                  <!-- Interface Selection -->
                  <div>
                    <label class="block text-sm font-medium text-text">
                      Interface <span class="text-error-500">*</span>
                    </label>
                    <div class="mt-1">
                      <Menu as="div" class="relative">
                        <MenuButton class="relative w-full cursor-default rounded-md bg-background py-2 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm">
                          <span class="block truncate">{{ selectedInterfaceName || 'Select Interface' }}</span>
                          <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                            <ChevronDownIcon class="h-5 w-5 text-text-secondary" />
                          </span>
                        </MenuButton>
                        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100">
                          <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                            <MenuItem v-for="iface in interfaces" :key="iface.id" v-slot="{ active }">
                              <button
                                type="button"
                                @click="formData.interface_id = iface.id"
                                :class="[
                                  active ? 'bg-primary-600 text-white' : 'text-text',
                                  'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left'
                                ]"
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
                  </div>

                  <!-- Tunnel Type Selector -->
                  <div>
                    <label class="block text-sm font-medium text-text mb-2">
                      Tunnel Type <span class="text-error-500">*</span>
                    </label>
                    <div class="grid grid-cols-2 gap-4">
                      <button
                        type="button"
                        @click="formData.tunnel_type = 'full'"
                        :class="[
                          formData.tunnel_type === 'full'
                            ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20 text-primary-700 dark:text-primary-300'
                            : 'border-border hover:border-primary-300 dark:hover:border-primary-600 text-text-secondary',
                          'relative p-4 border-2 rounded-lg transition-all cursor-pointer'
                        ]"
                      >
                        <div class="flex items-center justify-between">
                          <h3 class="text-sm font-semibold">Full Tunnel</h3>
                          <div v-if="formData.tunnel_type === 'full'" class="flex h-5 w-5 items-center justify-center rounded-full bg-primary-600 dark:bg-primary-500">
                            <CheckIcon class="h-3 w-3 text-white" />
                          </div>
                        </div>
                        <p class="mt-1 text-xs text-left">Route all traffic</p>
                      </button>

                      <button
                        type="button"
                        @click="formData.tunnel_type = 'split'"
                        :class="[
                          formData.tunnel_type === 'split'
                            ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20 text-primary-700 dark:text-primary-300'
                            : 'border-border hover:border-primary-300 dark:hover:border-primary-600 text-text-secondary',
                          'relative p-4 border-2 rounded-lg transition-all cursor-pointer'
                        ]"
                      >
                        <div class="flex items-center justify-between">
                          <h3 class="text-sm font-semibold">Split Tunnel</h3>
                          <div v-if="formData.tunnel_type === 'split'" class="flex h-5 w-5 items-center justify-center rounded-full bg-primary-600 dark:bg-primary-500">
                            <CheckIcon class="h-3 w-3 text-white" />
                          </div>
                        </div>
                        <p class="mt-1 text-xs text-left">Specific networks only</p>
                      </button>
                    </div>
                  </div>

                  <!-- Allowed IPs (for templates, this defines the peer's allowed_ips pattern) -->
                  <div>
                    <div class="flex items-center justify-between">
                      <AppTooltip text="Defines which traffic is routed through the VPN tunnel. Acts as both routing table and access control. Use 0.0.0.0/0 for full tunnel.">
                      <label class="block text-sm font-medium text-text">
                        Allowed IPs Pattern <span class="text-xs text-text-tertiary">(Comma-separated)</span>
                      </label>
                      </AppTooltip>
                      <button
                        type="button"
                        @click="generateAllowedIPs"
                        class="inline-flex items-center gap-2 rounded-md bg-primary-600 px-3 py-1.5 text-xs font-semibold text-white shadow-sm hover:bg-primary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600 transition-colors"
                      >
                        <SparklesIcon class="h-4 w-4" />
                        Generate
                      </button>
                    </div>
                    <div class="mt-1">
                      <input
                        v-model="formData.allowed_ips_pattern"
                        type="text"
                        class="block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm font-mono border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                        :placeholder="formData.tunnel_type === 'full' ? '0.0.0.0/0, ::/0' : '10.0.0.0/8, 192.168.0.0/16'"
                      />
                    </div>
                    <p class="mt-1 text-xs text-text-tertiary">
                      {{ formData.tunnel_type === 'full' ? 'Full tunnel: routes all traffic through VPN' : 'Split tunnel: only specified networks are routed' }}
                    </p>
                  </div>

                  <!-- Server/Peer Networks (routing, server, client roles — split tunnel only) -->
                  <div v-if="formData.tunnel_type === 'split' && isRoutingLikeInterface">
                    <AppTooltip text="Routes pushed to the client. Traffic for these networks goes through the VPN tunnel. Format: one route per line (CIDR or 'route network netmask').">
                    <label class="block text-sm font-medium text-text">
                      Networks Behind Server <span class="text-xs text-text-tertiary">(Push Routes)</span>
                    </label>
                    </AppTooltip>
                    <div class="mt-1">
                      <input
                        v-model="formData.server_networks"
                        type="text"
                        class="block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm font-mono border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                        placeholder="10.0.0.0/8, 192.168.0.0/16"
                      />
                    </div>
                    <p class="mt-1 text-xs text-text-tertiary">Networks accessible through this VPN tunnel</p>
                  </div>

                  <!-- Bypass Networks (overlay_clients interfaces only) -->
                  <BypassNetworkSelector
                    v-if="isOverlayClientInterface"
                    v-model="formData.bypass_networks"
                    label="Bypass Networks"
                    helpText="Networks that bypass the overlay/privacy tunnel and go directly to the ISP."
                  />

                  <!-- Excluded Networks (overlay_clients interfaces only) -->
                  <ExcludedNetworkSelector
                    v-if="isOverlayClientInterface"
                    v-model="formData.excluded_networks"
                    label="Excluded Networks"
                    helpText="Networks excluded from the VPN tunnel. Traffic for these networks uses the client's local gateway instead of the VPN."
                  />

                  <!-- Keepalive -->
                  <div>
                    <label class="block text-sm font-medium text-text">
                      Persistent Keepalive <span class="text-xs text-text-tertiary">(seconds)</span>
                    </label>
                    <div class="mt-1">
                      <NumberInput
                        v-model="formData.persistent_keepalive"
                        :min="0"
                        :max="300"
                        placeholder="25"
                        inputClass="w-full"
                      />
                    </div>
                    <p class="mt-1 text-xs text-text-tertiary">
                      {{ keepaliveDescription }}
                    </p>
                  </div>

                  <!-- Error Message -->
                  <div v-if="formError" class="rounded-md bg-primary-50 dark:bg-primary-900/20 p-4">
                    <div class="flex">
                      <ExclamationCircleIcon class="h-5 w-5 text-error-400" aria-hidden="true" />
                      <div class="ml-3">
                        <p class="text-sm text-error-700 dark:text-error-200">{{ formError }}</p>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Action Buttons -->
                <div class="mt-6 flex justify-end gap-3">
                  <button
                    type="button"
                    @click="$emit('close')"
                    class="rounded-md bg-surface px-4 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-secondary"
                  >
                    Cancel
                  </button>
                  <button
                    type="submit"
                    :disabled="saving || !isFormValid"
                    class="inline-flex items-center gap-2 rounded-md bg-primary-600 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600 disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    <span v-if="saving" class="inline-block h-4 w-4 animate-spin rounded-full border-2 border-solid border-current border-r-transparent"></span>
                    {{ saving ? 'Creating...' : 'Create Template' }}
                  </button>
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
import { ref, computed, watch, onMounted } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot, Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import { BoltIcon, ChevronDownIcon, ExclamationCircleIcon, SparklesIcon } from '@heroicons/vue/24/outline'
import NumberInput from '@/components/ui/NumberInput.vue'
import { CheckIcon } from '@heroicons/vue/20/solid'
import { getInterfaces } from '@/services/interfacesApi'
import { createPeerTemplate } from '@/services/peerTemplatesApi'
import { useToast } from '@/composables/useToast'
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
  if (value === 0) return 'Disabled (no keepalive packets)'
  if (value <= 25) return `${value}s (recommended for mobile devices and NAT traversal)`
  return `${value}s (custom keepalive interval)`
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
    toast.error('Failed to load interfaces')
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
    // Parse networks from comma-separated strings to arrays
    const parseNetworks = (networksStr: string): string[] => {
      if (!networksStr) return []
      return networksStr.split(',').map(n => n.trim()).filter(n => n)
    }

    // Determine server_networks based on tunnel type
    let serverNetworksArray: string[] = []
    if (formData.value.tunnel_type === 'split') {
      serverNetworksArray = parseNetworks(formData.value.server_networks)
    } else if (formData.value.allowed_ips_pattern) {
      serverNetworksArray = parseNetworks(formData.value.allowed_ips_pattern)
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
      tunnel_type: formData.value.tunnel_type,
      server_networks: serverNetworksArray,
      peer_networks: [] as string[],
      persistent_keepalive: formData.value.persistent_keepalive,
      bypass_networks: bypassNetworksArray,
      excluded_networks: excludedNetworksArray
    }

    const result = await createPeerTemplate(templateData)

    if (result.success) {
      toast.success('Template created successfully')
      emit('created')
    } else {
      formError.value = result.error || 'Failed to create template'
    }
  } catch (error: any) {
    console.error('Save template failed:', error)
    formError.value = error.message || 'Failed to create template'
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

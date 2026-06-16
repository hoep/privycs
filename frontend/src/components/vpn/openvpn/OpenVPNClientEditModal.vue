<template>
  <!-- OpenVPN Client Edit Modal - COMPLETE version matching OpenVPNClients.vue -->
  <TransitionRoot appear :show="open" as="template">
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
            <DialogPanel class="relative transform rounded-2xl bg-surface border border-border text-left shadow-2xl transition-all sm:my-8 sm:w-full sm:max-w-3xl">
              <!-- Header -->
              <div class="px-6 py-4 border-b border-border">
                <div class="flex items-start justify-between">
                  <div>
                    <div style="font-family:var(--mono);font-size:10px;letter-spacing:.16em;text-transform:uppercase;color:var(--teal);margin-bottom:6px">[ EDIT OPENVPN CLIENT ]</div>
                    <DialogTitle as="h3" class="text-lg font-semibold text-text">
                      Edit Client: {{ client?.client_name || client?.connection_name }}
                    </DialogTitle>
                    <p class="mt-1 text-sm" style="color:var(--fg-3)">
                      Update identity, network and connectivity settings for this client
                    </p>
                  </div>
                  <button
                    type="button"
                    class="rounded-[8px] focus:outline-none focus:ring-2 focus:ring-[var(--teal)]"
                    style="color:var(--fg-3)"
                    @click="handleClose"
                  >
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>
              </div>

              <!-- Loading State -->
              <div v-if="loading" class="flex items-center justify-center py-12">
                <div class="inline-block h-8 w-8 animate-spin rounded-full border-2 border-solid border-[var(--teal)] border-r-transparent"></div>
                <span class="ml-3" style="color:var(--fg-3)">Loading client data...</span>
              </div>

              <form v-else @submit.prevent="handleSubmit">
                <div class="px-6 pt-5">
                  <div class="tabs2">
                    <button type="button" :class="{ active: page === 0 }" @click="page = 0">Identity</button>
                    <button type="button" :class="{ active: page === 1 }" @click="page = 1">Network</button>
                    <button type="button" :class="{ active: page === 2 }" @click="page = 2">Connectivity</button>
                  </div>
                </div>

                <div class="px-6 py-5 max-h-[75vh] overflow-y-auto">
                  <!-- PAGE 1: Identity -->
                  <div v-show="page === 0" class="space-y-4">
                    <!-- Client Name -->
                    <div>
                      <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">Client Name</label>
                      <input
                        v-model="formData.client_name"
                        type="text"
                        class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                        placeholder="e.g., Alices-Laptop"
                      />
                    </div>

                    <!-- Device Type -->
                    <PeerTypeSelector
                      v-model="formData.client_type"
                      label="Device Type"
                      :show-preview="false"
                    />

                    <!-- User Assignment -->
                    <div>
                      <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">Assign to User</label>
                      <Listbox v-model="formData.user_id">
                        <div class="relative">
                          <ListboxButton class="relative w-full cursor-pointer rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] py-2.5 pl-3.5 pr-10 text-left text-sm text-text focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]">
                            <span :class="[formData.user_id ? 'text-text' : 'text-[var(--fg-4)]']">
                              {{ selectedUserLabel }}
                            </span>
                            <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                              <ChevronUpDownIcon class="h-5 w-5 text-text-secondary" aria-hidden="true" />
                            </span>
                          </ListboxButton>
                          <transition
                            enter-active-class="transition ease-out duration-100"
                            enter-from-class="transform opacity-0 scale-95"
                            enter-to-class="transform opacity-100 scale-100"
                            leave-active-class="transition ease-in duration-75"
                            leave-from-class="transform opacity-100 scale-100"
                            leave-to-class="transform opacity-0 scale-95"
                          >
                            <ListboxOptions class="absolute z-[9999] mt-1 max-h-60 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-border focus:outline-none sm:text-sm">
                              <ListboxOption
                                :value="''"
                                v-slot="{ active, selected }"
                                as="template"
                              >
                                <li :class="[
                                  active ? 'bg-[rgba(0,205,171,0.12)] text-[var(--teal)]' : 'text-text',
                                  'relative cursor-pointer select-none py-2 pl-10 pr-4'
                                ]">
                                  <span :class="[selected ? 'font-medium' : 'font-normal', 'block truncate italic']">
                                    No user assigned
                                  </span>
                                  <span v-if="selected" :class="[active ? 'text-[var(--teal)]' : 'text-[var(--teal)]']" class="absolute inset-y-0 left-0 flex items-center pl-3">
                                    <CheckIcon class="h-5 w-5" aria-hidden="true" />
                                  </span>
                                </li>
                              </ListboxOption>
                              <ListboxOption
                                v-for="user in sortedUsers"
                                :key="user.id"
                                :value="user.id"
                                v-slot="{ active, selected }"
                                as="template"
                              >
                                <li :class="[
                                  active ? 'bg-[rgba(0,205,171,0.12)] text-[var(--teal)]' : 'text-text',
                                  'relative cursor-pointer select-none py-2 pl-10 pr-4'
                                ]">
                                  <span :class="[selected ? 'font-medium' : 'font-normal', 'block truncate']">
                                    {{ user.display_name || user.email }}
                                    <span :class="[active ? 'text-[var(--teal)]/70' : 'text-text-secondary']" class="ml-2 text-xs">
                                      {{ user.email }} - {{ user.role }}
                                    </span>
                                  </span>
                                  <span v-if="selected" :class="[active ? 'text-[var(--teal)]' : 'text-[var(--teal)]']" class="absolute inset-y-0 left-0 flex items-center pl-3">
                                    <CheckIcon class="h-5 w-5" aria-hidden="true" />
                                  </span>
                                </li>
                              </ListboxOption>
                            </ListboxOptions>
                          </transition>
                        </div>
                      </Listbox>
                    </div>
                  </div>

                  <!-- PAGE 2: Network -->
                  <div v-show="page === 1" class="space-y-4">
                    <!-- Static IP Assignment -->
                    <div>
                      <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">Static IP Address</label>
                      <input
                        v-model="formData.static_ip"
                        type="text"
                        placeholder="e.g. 10.8.0.10"
                        class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm font-mono text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                      />
                      <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">Optional: Leave empty for automatic IP assignment from the pool</p>
                    </div>

                    <!-- Persistent Tunnel Toggle -->
                    <div class="flex items-start justify-between rounded-lg bg-[rgba(0,205,171,0.08)] border border-[var(--line-teal)] p-4">
                      <div class="flex-1 mr-4">
                        <label class="text-sm font-medium text-text">Persistent Tunnel</label>
                        <p class="mt-1 text-xs" style="color:var(--fg-3)">
                          Keeps the VPN connection active when the device goes to sleep (recommended for mobile devices).
                        </p>
                      </div>
                      <button
                        type="button"
                        @click="formData.persistent_tunnel = !formData.persistent_tunnel"
                        :class="[
                          formData.persistent_tunnel ? 'bg-[var(--teal)]' : 'bg-surface-tertiary',
                          'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-[var(--teal)] focus:ring-offset-2'
                        ]"
                        role="switch"
                        :aria-checked="formData.persistent_tunnel"
                      >
                        <span
                          :class="[
                            formData.persistent_tunnel ? 'translate-x-5' : 'translate-x-0',
                            'pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out'
                          ]"
                        />
                      </button>
                    </div>

                    <!-- Overlay Client Info -->
                    <div v-if="isOverlayClient" class="rounded-lg border border-[var(--line-2)] bg-[var(--surface-2)] p-4">
                      <div class="flex items-start">
                        <GlobeAltIcon class="h-5 w-5 text-[var(--teal)] mt-0.5" />
                        <div class="ml-3">
                          <h4 class="text-sm font-medium text-text">VPN Exit Routing Client</h4>
                          <p class="mt-1 text-xs" style="color:var(--fg-3)">
                            This client is on an overlay clients interface and will be routed through VPN exit points.
                            Traffic routing is managed via the VPN Exit Routing configuration.
                          </p>
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- PAGE 3: Connectivity -->
                  <div v-show="page === 2" class="space-y-4">
                    <!-- Network Configuration (only for non-overlay_clients interfaces) -->
                    <NetworkSelector
                      v-if="!isOverlayClient"
                      v-model:serverNetworks="formData.server_networks"
                      v-model:peerNetworks="formData.peer_networks"
                      serverLabel="Push Routes"
                      peerLabel="Networks Behind Peer"
                      serverHelpText="Routes pushed to the client. Traffic for these networks goes through the VPN tunnel. Format: one route per line (CIDR or 'route network netmask')."
                      peerHelpText="Networks that exist behind this client (e.g., a branch office LAN). The server routes traffic for these networks through this client's tunnel."
                    />

                    <!-- Bypass Networks (only for overlay_clients interfaces) -->
                    <BypassNetworkSelector
                      v-if="isOverlayClient"
                      v-model="formData.bypass_networks"
                      label="Bypass Networks"
                      helpText="Networks that bypass the overlay/privacy tunnel and go directly to the ISP. Used for streaming services or geo-dependent content."
                    />

                    <!-- Excluded Networks (overlay_clients interfaces only) -->
                    <ExcludedNetworkSelector
                      v-if="isOverlayClient"
                      v-model="formData.excluded_networks"
                      :vpn-subnet="interfaceData?.server_network || ''"
                      label="Excluded Networks"
                      helpText="Networks routed via the client's local gateway, bypassing the VPN."
                    />

                    <!-- Push Routes (shown for all clients) -->
                    <div>
                      <div class="flex items-center justify-between mb-2">
                        <AppTooltip text="Routes pushed to the client. Traffic for these networks goes through the VPN tunnel. Format: one route per line (CIDR or 'route network netmask').">
                        <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                          Push Routes
                        </label>
                        </AppTooltip>
                        <button type="button" @click.stop="showCalculator = true"
                          class="inline-flex items-center gap-1 text-xs text-[var(--teal)] hover:text-[var(--teal)]/80">
                          <CalculatorIcon class="h-4 w-4" />
                          Calculator
                        </button>
                      </div>
                      <textarea
                        v-model="formData.push_routes"
                        rows="3"
                        placeholder="route 192.168.1.0 255.255.255.0&#10;route 10.0.0.0 255.0.0.0"
                        class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm font-mono text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                      ></textarea>
                      <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">
                        Client-specific routes (one per line, format: route &lt;network&gt; &lt;netmask&gt;)
                      </p>
                    </div>

                    <!-- Networks Behind Peer (for non-overlay clients with site-to-site capability) -->
                    <div v-if="!isOverlayClient && formData.client_type === 'router'">
                      <AppTooltip text="Networks that exist behind this client (e.g., a branch office LAN). The server routes traffic for these networks through this client's tunnel.">
                      <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                        Networks Behind Peer
                      </label>
                      </AppTooltip>
                      <textarea
                        v-model="formData.iroutes"
                        rows="3"
                        placeholder="192.168.10.0 255.255.255.0&#10;10.10.0.0 255.255.0.0"
                        class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm font-mono text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                      ></textarea>
                      <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">
                        Networks behind this client that the server should route to (one per line, format: network netmask)
                      </p>
                    </div>
                  </div>

                  <!-- Error Message -->
                  <div v-if="formError" class="mt-4 rounded-md bg-error-50 dark:bg-error-900/20 p-4">
                    <div class="flex">
                      <div class="flex-shrink-0">
                        <ExclamationCircleIcon class="h-5 w-5 text-error-400" aria-hidden="true" />
                      </div>
                      <div class="ml-3">
                        <p class="text-sm text-error-700 dark:text-error-400">{{ formError }}</p>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Action Buttons -->
                <div class="px-6 py-4 border-t border-border flex items-center justify-between gap-3">
                  <span class="text-[11.5px] font-mono text-[var(--fg-4)]">step {{ page + 1 }} of 3</span>
                  <div class="flex gap-3">
                    <button v-if="page === 0" type="button" @click="handleClose" class="btn btn-ghost btn-sm">Cancel</button>
                    <button v-else type="button" @click="page--" class="btn btn-ghost btn-sm">Back</button>
                    <button
                      v-if="page < 2"
                      type="button"
                      @click="page++"
                      class="btn btn-primary btn-sm"
                    >
                      Continue
                    </button>
                    <button
                      v-else
                      type="submit"
                      :disabled="saving"
                      class="btn btn-primary btn-sm inline-flex items-center gap-2"
                      :style="saving ? 'opacity:.5;cursor:not-allowed' : ''"
                    >
                      <span v-if="saving" class="inline-block h-4 w-4 animate-spin rounded-full border-2 border-solid border-current border-r-transparent"></span>
                      {{ saving ? 'Saving...' : 'Save Changes' }}
                    </button>
                  </div>
                </div>
              </form>

              <!-- Push Routes Calculator Modal — child of DialogPanel so the parent's
                   panel.contains() recognises clicks inside the calculator and
                   doesn't fire @close (which would unmount both modals). -->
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
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot, Listbox, ListboxButton, ListboxOptions, ListboxOption } from '@headlessui/vue'
import {
  XMarkIcon,
  ExclamationCircleIcon,
  ChevronUpDownIcon,
  CheckIcon,
  GlobeAltIcon
} from '@heroicons/vue/24/outline'
import { CalculatorIcon } from '@heroicons/vue/24/solid'
import { apiRequest } from '@/config/api'
import { listPeerBypassNetworks, addPeerBypassNetwork, deletePeerBypassNetwork, listPeerExcludedNetworks, addPeerExcludedNetwork, deletePeerExcludedNetwork } from '@/services/overlayClientRoutingApi'
import PeerTypeSelector from '@/components/peers/PeerTypeSelector.vue'
import NetworkSelector from '@/components/peers/NetworkSelector.vue'
import BypassNetworkSelector from '@/components/peers/BypassNetworkSelector.vue'
import ExcludedNetworkSelector from '@/components/peers/ExcludedNetworkSelector.vue'
import AllowedIpsGeneratorModal from '@/components/peers/AllowedIpsGeneratorModal.vue'
import { useToast } from '@/composables/useToast'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const props = defineProps({
  open: {
    type: Boolean,
    required: true
  },
  client: {
    type: Object,
    default: null
  },
  interfaceRole: {
    type: String,
    default: ''
  }
})

const emit = defineEmits(['close', 'updated'])

const { showToast } = useToast()
const loading = ref(false)
const saving = ref(false)
// Multi-page layout: 0 = Identity, 1 = Network, 2 = Connectivity.
const page = ref(0)
const formError = ref('')
const users = ref([])
const interfaceData = ref(null)
const showCalculator = ref(false)

const formData = ref({
  client_name: '',
  client_type: 'laptop',
  user_id: '',
  static_ip: '',
  server_networks: '',
  peer_networks: '',
  persistent_tunnel: true,
  bypass_networks: '',
  excluded_networks: '',
  push_routes: '',
  iroutes: ''
})

const isOverlayClient = computed(() => {
  return props.interfaceRole === 'overlay_clients' || interfaceData.value?.interface_role === 'overlay_clients'
})

const sortedUsers = computed(() =>
  [...(users.value ?? [])].sort((a, b) =>
    String(a.display_name || a.email || '').localeCompare(
      String(b.display_name || b.email || ''),
      undefined,
      { sensitivity: 'base', numeric: true }
    )
  )
)

const selectedUserLabel = computed(() => {
  if (!formData.value.user_id) return 'No user assigned'
  const user = users.value.find(u => u.id === formData.value.user_id)
  return user ? (user.display_name || user.email) : 'Unknown user'
})

// Load data when modal opens
watch(() => props.open, async (isOpen) => {
  if (isOpen && props.client) {
    page.value = 0
    loading.value = true
    formError.value = ''
    try {
      // Load users
      const userData = await apiRequest('/api/v1/users')
      users.value = userData.users || []

      // Load interface data if we have interface_id
      if (props.client.interface_id) {
        try {
          const interfaceResponse = await apiRequest(`/api/v1/openvpn/interfaces/${props.client.interface_id}`)
          interfaceData.value = interfaceResponse
        } catch (err) {
          console.warn('Could not load interface data:', err)
        }
      }

      // Populate form - handle both native and unified API field names
      // static_ip can come from: static_ip, assigned_ip, or assigned_networks (unified API)
      const staticIp = props.client.static_ip || props.client.assigned_ip || props.client.assigned_networks || ''

      formData.value = {
        client_name: props.client.client_name || props.client.connection_name || '',
        client_type: props.client.client_type || 'laptop',
        user_id: props.client.user_id || '',
        static_ip: staticIp,
        server_networks: Array.isArray(props.client.push_routes) ? props.client.push_routes.join(', ') : (props.client.push_routes || ''),
        peer_networks: Array.isArray(props.client.iroutes) ? props.client.iroutes.join(', ') : (props.client.iroutes || ''),
        persistent_tunnel: props.client.persistent_tunnel !== false,
        bypass_networks: '',
        excluded_networks: '',
        push_routes: Array.isArray(props.client.push_routes) ? props.client.push_routes.join('\n') : (props.client.push_routes || ''),
        iroutes: Array.isArray(props.client.iroutes) ? props.client.iroutes.join('\n') : ''
      }

      // Load bypass networks for overlay_clients
      if (isOverlayClient.value) {
        try {
          const bypassData = await listPeerBypassNetworks(props.client.id)
          if (bypassData && bypassData.networks && bypassData.networks.length > 0) {
            formData.value.bypass_networks = bypassData.networks.map(n => n.network).join(', ')
          }
        } catch (err) {
          console.warn('Failed to load bypass networks:', err)
        }
      }

      // Load excluded networks (for all OpenVPN clients)
      try {
        const excludedData = await listPeerExcludedNetworks(props.client.id)
        if (excludedData && excludedData.networks && excludedData.networks.length > 0) {
          formData.value.excluded_networks = excludedData.networks.map(n => n.network).join(', ')
        }
      } catch (err) {
        console.warn('Failed to load excluded networks:', err)
      }
    } catch (err) {
      console.error('Failed to load data:', err)
      formError.value = 'Failed to load client data'
    } finally {
      loading.value = false
    }
  }
}, { immediate: true })

const handleClose = () => {
  formError.value = ''
  emit('close')
}

const handleSubmit = async () => {
  if (!props.client?.id) return

  saving.value = true
  formError.value = ''

  try {
    const clientName = formData.value.client_name || props.client.client_name || props.client.connection_name

    const updateData = {
      client_name: clientName,
      client_type: formData.value.client_type,
      user_id: formData.value.user_id || null,
      static_ip: formData.value.static_ip || null,
      persistent_tunnel: formData.value.persistent_tunnel
    }

    // Use push_routes field for all client types, fallback to server_networks
    if (formData.value.push_routes) {
      const pushRoutesArray = formData.value.push_routes
        .split(/[\n,]/).map(r => r.trim()).filter(r => r)
      updateData.push_routes = pushRoutesArray
    } else {
      const serverNetworks = formData.value.server_networks
        ? formData.value.server_networks.split(',').map(n => n.trim()).filter(n => n)
        : []
      updateData.push_routes = serverNetworks

      // For regular clients - peer_networks as iroutes
      const peerNetworks = formData.value.peer_networks
        ? formData.value.peer_networks.split(',').map(n => n.trim()).filter(n => n)
        : []
      updateData.iroutes = peerNetworks
    }

    // Handle iroutes for router type clients
    if (formData.value.client_type === 'router' && !isOverlayClient.value) {
      const iroutesArray = formData.value.iroutes
        ? formData.value.iroutes.split(/[\n,]/).map(r => r.trim()).filter(r => r)
        : []
      updateData.iroutes = iroutesArray
    }

    await apiRequest(`/api/v1/openvpn/clients/${props.client.id}`, {
      method: 'PUT',
      body: JSON.stringify(updateData)
    })

    // Handle bypass networks for overlay clients
    if (isOverlayClient.value) {
      const currentBypass = await listPeerBypassNetworks(props.client.id)
      const currentNetworks = (currentBypass?.networks || []).map(n => n.network)
      const newNetworks = formData.value.bypass_networks
        ? formData.value.bypass_networks.split(',').map(n => n.trim()).filter(n => n)
        : []

      for (const network of currentNetworks) {
        if (!newNetworks.includes(network)) {
          await deletePeerBypassNetwork(props.client.id, network)
        }
      }
      for (const network of newNetworks) {
        if (!currentNetworks.includes(network)) {
          await addPeerBypassNetwork(props.client.id, network)
        }
      }
    }

    // Handle excluded networks (for all OpenVPN clients)
    {
      const currentExcluded = await listPeerExcludedNetworks(props.client.id)
      const currentExclNetworks = (currentExcluded?.networks || []).map(n => n.network)
      const newExclNetworks = formData.value.excluded_networks
        ? formData.value.excluded_networks.split(',').map(n => n.trim()).filter(n => n)
        : []

      for (const network of currentExclNetworks) {
        if (!newExclNetworks.includes(network)) {
          await deletePeerExcludedNetwork(props.client.id, network)
        }
      }
      for (const network of newExclNetworks) {
        if (!currentExclNetworks.includes(network)) {
          await addPeerExcludedNetwork(props.client.id, network)
        }
      }
    }

    showToast(`${clientName} updated successfully`, 'success')
    emit('updated')
    emit('close')
  } catch (err) {
    console.error('Failed to update client:', err)
    formError.value = err.response?.data?.message || err.message || 'Failed to update client'
    showToast(`Failed to update: ${formError.value}`, 'error')
  } finally {
    saving.value = false
  }
}

const applyCalculatorRoutes = (routes) => {
  formData.value.push_routes = routes
  showCalculator.value = false
}

const applyCalculatorExcluded = (excluded) => {
  formData.value.excluded_networks = excluded
}
</script>

<style scoped>
.tabs2 { display: inline-flex; gap: 4px; padding: 4px; border: 1px solid var(--line-2); border-radius: 12px; background: var(--surface-2); margin-bottom: 18px; flex-wrap: wrap; }
.tabs2 button { font-family: var(--sans); font-size: 13px; font-weight: 600; color: var(--fg-3); background: transparent; border: 0; border-radius: 9px; padding: 8px 16px; cursor: pointer; transition: .2s; }
.tabs2 button:hover { color: var(--fg); }
.tabs2 button.active { color: #04231d; background: var(--teal); }
</style>

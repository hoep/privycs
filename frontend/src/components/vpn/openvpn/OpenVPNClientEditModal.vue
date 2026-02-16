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
        <div class="fixed inset-0 bg-black/50 backdrop-blur-sm" />
      </TransitionChild>

      <div class="fixed inset-0 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4">
          <TransitionChild
            as="template"
            enter="ease-out duration-300"
            enter-from="opacity-0 scale-95"
            enter-to="opacity-100 scale-100"
            leave="ease-in duration-200"
            leave-from="opacity-100 scale-100"
            leave-to="opacity-0 scale-95"
          >
            <DialogPanel class="w-full max-w-2xl transform overflow-hidden rounded-xl bg-surface shadow-2xl transition-all">
              <!-- Header - EXACT match to OpenVPNClients.vue -->
              <div class="px-6 py-4 border-b border-border">
                <div class="flex items-center justify-between">
                  <DialogTitle class="text-lg font-medium text-text">
                    Edit Client: {{ client?.client_name || client?.connection_name }}
                  </DialogTitle>
                  <button @click="handleClose" class="text-text-secondary hover:text-text">
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>
              </div>

              <!-- Loading State -->
              <div v-if="loading" class="flex items-center justify-center py-12">
                <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
                <span class="ml-3 text-text-secondary">Loading client data...</span>
              </div>

              <form v-else @submit.prevent="handleSubmit" class="p-6 space-y-6">
                <!-- Error Message -->
                <div v-if="formError" class="rounded-md bg-error-50 dark:bg-error-900/20 p-4">
                  <div class="flex">
                    <div class="flex-shrink-0">
                      <ExclamationCircleIcon class="h-5 w-5 text-error-400" aria-hidden="true" />
                    </div>
                    <div class="ml-3">
                      <p class="text-sm text-error-700 dark:text-error-400">{{ formError }}</p>
                    </div>
                  </div>
                </div>

                <!-- Client Type -->
                <div>
                  <label class="block text-sm font-medium text-text mb-2">
                    Client Type
                  </label>
                  <Listbox v-model="formData.client_type">
                    <div class="relative">
                      <ListboxButton class="relative w-full cursor-pointer rounded-lg bg-surface py-2.5 pl-3 pr-10 text-left ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-500 sm:text-sm">
                        <span class="flex items-center">
                          <PeerAvatar :peer-type="formData.client_type" size="sm" class="mr-2" />
                          <span class="text-text">{{ getClientTypeLabel(formData.client_type) }}</span>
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
                        <ListboxOptions class="absolute z-50 mt-1 max-h-60 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-border focus:outline-none sm:text-sm">
                          <ListboxOption
                            v-for="type in clientTypes"
                            :key="type.value"
                            :value="type.value"
                            v-slot="{ active, selected }"
                            as="template"
                          >
                            <li :class="[
                              active ? 'bg-primary-600 text-white' : 'text-text',
                              'relative cursor-pointer select-none py-2 pl-10 pr-4'
                            ]">
                              <span class="flex items-center">
                                <PeerAvatar :peer-type="type.value" size="sm" class="mr-2" />
                                <span :class="[selected ? 'font-medium' : 'font-normal']">{{ type.label }}</span>
                              </span>
                              <span v-if="selected" :class="[active ? 'text-white' : 'text-primary-600']" class="absolute inset-y-0 left-0 flex items-center pl-3">
                                <CheckIcon class="h-5 w-5" aria-hidden="true" />
                              </span>
                            </li>
                          </ListboxOption>
                        </ListboxOptions>
                      </transition>
                    </div>
                  </Listbox>
                </div>

                <!-- Network Configuration (only for non-overlay_clients interfaces) -->
                <NetworkSelector
                  v-if="!isOverlayClient"
                  v-model:serverNetworks="formData.server_networks"
                  v-model:peerNetworks="formData.peer_networks"
                  serverLabel="Networks Behind Server (Push Routes)"
                  peerLabel="Networks Behind Client (iRoutes)"
                  serverHelpText="Networks this client can reach through the VPN server (pushed to client)"
                  peerHelpText="Networks behind this client that the server should route to (iroutes)"
                />

                <!-- User Assignment -->
                <div>
                  <label class="block text-sm font-medium text-text mb-2">
                    Assign to User
                  </label>
                  <Listbox v-model="formData.user_id">
                    <div class="relative">
                      <ListboxButton class="relative w-full cursor-pointer rounded-lg bg-surface py-2.5 pl-3 pr-10 text-left ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-500 sm:text-sm">
                        <span :class="[formData.user_id ? 'text-text' : 'text-text-secondary']">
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
                        <ListboxOptions class="absolute z-50 mt-1 max-h-60 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-border focus:outline-none sm:text-sm">
                          <ListboxOption
                            :value="''"
                            v-slot="{ active, selected }"
                            as="template"
                          >
                            <li :class="[
                              active ? 'bg-primary-600 text-white' : 'text-text',
                              'relative cursor-pointer select-none py-2 pl-10 pr-4'
                            ]">
                              <span :class="[selected ? 'font-medium' : 'font-normal', 'block truncate italic']">
                                No user assigned
                              </span>
                              <span v-if="selected" :class="[active ? 'text-white' : 'text-primary-600']" class="absolute inset-y-0 left-0 flex items-center pl-3">
                                <CheckIcon class="h-5 w-5" aria-hidden="true" />
                              </span>
                            </li>
                          </ListboxOption>
                          <ListboxOption
                            v-for="user in users"
                            :key="user.id"
                            :value="user.id"
                            v-slot="{ active, selected }"
                            as="template"
                          >
                            <li :class="[
                              active ? 'bg-primary-600 text-white' : 'text-text',
                              'relative cursor-pointer select-none py-2 pl-10 pr-4'
                            ]">
                              <span :class="[selected ? 'font-medium' : 'font-normal', 'block truncate']">
                                {{ user.display_name || user.email }}
                                <span :class="[active ? 'text-primary-200' : 'text-text-secondary']" class="ml-2 text-xs">
                                  {{ user.email }} - {{ user.role }}
                                </span>
                              </span>
                              <span v-if="selected" :class="[active ? 'text-white' : 'text-primary-600']" class="absolute inset-y-0 left-0 flex items-center pl-3">
                                <CheckIcon class="h-5 w-5" aria-hidden="true" />
                              </span>
                            </li>
                          </ListboxOption>
                        </ListboxOptions>
                      </transition>
                    </div>
                  </Listbox>
                </div>

                <!-- Persistent Tunnel Toggle -->
                <div class="flex items-start justify-between p-4 bg-primary-50 dark:bg-primary-900/20 rounded-lg border border-primary-200 dark:border-primary-800">
                  <div class="flex-1 mr-4">
                    <label class="text-sm font-medium text-text">
                      Persistent Tunnel
                    </label>
                    <p class="mt-1 text-xs text-text-secondary">
                      Keeps the VPN connection active when the device goes to sleep (recommended for mobile devices).
                    </p>
                  </div>
                  <button
                    type="button"
                    @click="formData.persistent_tunnel = !formData.persistent_tunnel"
                    :class="[
                      formData.persistent_tunnel ? 'bg-primary-600' : 'bg-surface-tertiary',
                      'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2'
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

                <!-- Static IP Assignment -->
                <div>
                  <label class="block text-sm font-medium text-text mb-2">
                    Static IP Address
                  </label>
                  <input
                    v-model="formData.static_ip"
                    type="text"
                    placeholder="e.g. 10.8.0.10"
                    class="w-full rounded-lg border-0 py-2.5 px-3 text-text bg-surface ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-primary-500 sm:text-sm font-mono"
                  />
                  <p class="mt-1 text-xs text-text-secondary">Optional: Leave empty for automatic IP assignment from the pool</p>
                </div>

                <!-- Overlay Client Info -->
                <div v-if="isOverlayClient" class="rounded-lg border border-info-200 dark:border-info-800 bg-info-50 dark:bg-info-900/20 p-4">
                  <div class="flex items-start">
                    <GlobeAltIcon class="h-5 w-5 text-info-500 mt-0.5" />
                    <div class="ml-3">
                      <h4 class="text-sm font-medium text-info-800 dark:text-info-400">VPN Exit Routing Client</h4>
                      <p class="mt-1 text-xs text-info-700 dark:text-info-300">
                        This client is on an overlay clients interface and will be routed through VPN exit points.
                        Traffic routing is managed via the VPN Exit Routing configuration.
                      </p>
                    </div>
                  </div>
                </div>

                <!-- Bypass Networks (only for overlay_clients interfaces) -->
                <BypassNetworkSelector
                  v-if="isOverlayClient"
                  v-model="formData.bypass_networks"
                />

                <!-- Excluded Networks (for ALL OpenVPN clients - client-side local routing) -->
                <ExcludedNetworkSelector
                  v-model="formData.excluded_networks"
                />

                <!-- Client-specific Push Routes (for overlay_clients) -->
                <div v-if="isOverlayClient">
                  <label class="block text-sm font-medium text-text mb-2">
                    Client Push Routes
                  </label>
                  <textarea
                    v-model="formData.push_routes"
                    rows="3"
                    placeholder="route 192.168.1.0 255.255.255.0&#10;route 10.0.0.0 255.0.0.0"
                    class="w-full rounded-md border-0 py-2.5 px-3 bg-surface text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-primary-500 font-mono text-sm"
                  ></textarea>
                  <p class="mt-1 text-xs text-text-secondary">
                    Client-specific routes (one per line, format: route &lt;network&gt; &lt;netmask&gt;)
                  </p>
                </div>

                <!-- iRoutes (for non-overlay clients with site-to-site capability) -->
                <div v-if="!isOverlayClient && formData.client_type === 'router'">
                  <label class="block text-sm font-medium text-text mb-2">
                    Client iRoutes
                  </label>
                  <textarea
                    v-model="formData.iroutes"
                    rows="3"
                    placeholder="192.168.10.0 255.255.255.0&#10;10.10.0.0 255.255.0.0"
                    class="w-full rounded-md border-0 py-2.5 px-3 bg-surface text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-primary-500 font-mono text-sm"
                  ></textarea>
                  <p class="mt-1 text-xs text-text-secondary">
                    Networks behind this client that the server should route to (one per line, format: network netmask)
                  </p>
                </div>

                <!-- Actions -->
                <div class="flex justify-end space-x-3 pt-4 border-t border-border">
                  <button
                    type="button"
                    @click="handleClose"
                    class="px-4 py-2 text-sm font-medium text-text bg-surface border border-border rounded-lg hover:bg-surface-tertiary transition-colors"
                  >
                    Cancel
                  </button>
                  <button
                    type="submit"
                    :disabled="saving"
                    class="px-4 py-2 text-sm font-medium text-white bg-primary-600 rounded-lg hover:bg-primary-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                  >
                    {{ saving ? 'Saving...' : 'Save Changes' }}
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
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot, Listbox, ListboxButton, ListboxOption, ListboxOptions } from '@headlessui/vue'
import {
  XMarkIcon,
  PencilIcon,
  ChevronUpDownIcon,
  ExclamationCircleIcon,
  GlobeAltIcon
} from '@heroicons/vue/24/outline'
import { CheckIcon } from '@heroicons/vue/20/solid'
import { apiRequest } from '@/config/api'
import { listPeerBypassNetworks, addPeerBypassNetwork, deletePeerBypassNetwork, listPeerExcludedNetworks, addPeerExcludedNetwork, deletePeerExcludedNetwork } from '@/services/overlayClientRoutingApi'
import PeerAvatar from '@/components/peers/PeerAvatar.vue'
import NetworkSelector from '@/components/peers/NetworkSelector.vue'
import BypassNetworkSelector from '@/components/peers/BypassNetworkSelector.vue'
import ExcludedNetworkSelector from '@/components/peers/ExcludedNetworkSelector.vue'
import { useToast } from '@/composables/useToast'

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
const formError = ref('')
const users = ref([])
const interfaceData = ref(null)

const formData = ref({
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

const clientTypes = [
  { value: 'laptop', label: 'Laptop' },
  { value: 'desktop', label: 'Desktop' },
  { value: 'mobile', label: 'Mobile' },
  { value: 'tablet', label: 'Tablet' },
  { value: 'router', label: 'Router' },
  { value: 'server', label: 'Server' },
  { value: 'other', label: 'Other' }
]

const isOverlayClient = computed(() => {
  return props.interfaceRole === 'overlay_clients' || interfaceData.value?.interface_role === 'overlay_clients'
})

const selectedUserLabel = computed(() => {
  if (!formData.value.user_id) return 'No user assigned'
  const user = users.value.find(u => u.id === formData.value.user_id)
  return user ? (user.display_name || user.email) : 'Unknown user'
})

const getClientTypeLabel = (type) => {
  const found = clientTypes.find(t => t.value === type)
  return found ? found.label : type
}

// Load data when modal opens
watch(() => props.open, async (isOpen) => {
  if (isOpen && props.client) {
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
        client_type: props.client.client_type || 'laptop',
        user_id: props.client.user_id || '',
        static_ip: staticIp,
        server_networks: Array.isArray(props.client.push_routes) ? props.client.push_routes.join(', ') : (props.client.push_routes || ''),
        peer_networks: Array.isArray(props.client.iroutes) ? props.client.iroutes.join(', ') : (props.client.iroutes || ''),
        persistent_tunnel: props.client.persistent_tunnel !== false,
        bypass_networks: '',
        excluded_networks: '',
        push_routes: isOverlayClient.value ? (Array.isArray(props.client.push_routes) ? props.client.push_routes.join('\n') : '') : '',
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
    // Handle both native (client_name) and unified (connection_name) field names
    const clientName = props.client.client_name || props.client.connection_name

    const updateData = {
      client_name: clientName,
      client_type: formData.value.client_type,
      user_id: formData.value.user_id || null,
      static_ip: formData.value.static_ip || null,
      persistent_tunnel: formData.value.persistent_tunnel
    }

    if (isOverlayClient.value) {
      // For overlay clients - push_routes as array
      const pushRoutesArray = formData.value.push_routes
        ? formData.value.push_routes.split(/[\n,]/).map(r => r.trim()).filter(r => r)
        : []
      updateData.push_routes = pushRoutesArray
    } else {
      // For regular clients - server_networks as push_routes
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
</script>

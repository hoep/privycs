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
            <DialogPanel class="dlg dlg--lg">
              <!-- ================= HEADER ================= -->
              <div class="dlg-head">
                <span class="gi">
                  <PencilSquareIcon aria-hidden="true" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> OPENVPN · EDIT CLIENT <span class="br">]</span></span>
                  <DialogTitle as="h3">Edit Client: {{ client?.client_name || client?.connection_name }}</DialogTitle>
                  <p class="sub">Update identity, network and connectivity settings for this client</p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="handleClose">
                  <XMarkIcon aria-hidden="true" />
                </button>
              </div>

              <!-- Loading State -->
              <div v-if="loading" class="dlg-body flex items-center justify-center py-12">
                <div class="inline-block h-8 w-8 animate-spin rounded-full border-2 border-solid border-[var(--teal)] border-r-transparent"></div>
                <span class="ml-3" style="color:var(--fg-3)">Loading client data...</span>
              </div>

              <form v-else @submit.prevent="handleSubmit">
                <div class="dlg-body">
                  <div class="tabs2">
                    <button type="button" :class="{ active: page === 0 }" @click="page = 0">Identity</button>
                    <button type="button" :class="{ active: page === 1 }" @click="page = 1">Network</button>
                    <button type="button" :class="{ active: page === 2 }" @click="page = 2">Connectivity</button>
                  </div>

                  <!-- PAGE 1: Identity -->
                  <div v-show="page === 0" class="dlg-sec" style="margin:0;padding:0;border:0">
                    <div class="f2">
                      <!-- Client Name -->
                      <div>
                        <label class="flabel">Client Name</label>
                        <input
                          v-model="formData.client_name"
                          type="text"
                          class="inp"
                          placeholder="e.g., My-Laptop"
                        />
                      </div>

                      <!-- Device Type -->
                      <div>
                        <PeerTypeSelector
                          v-model="formData.client_type"
                          label="Device Type"
                          :show-preview="false"
                        />
                      </div>
                    </div>

                    <!-- User Assignment -->
                    <div style="margin-top:18px;max-width:460px">
                      <label class="flabel">Assign to User</label>
                      <Listbox v-model="formData.user_id">
                        <div class="relative">
                          <ListboxButton class="sel selbtn">
                            <span class="truncate">{{ selectedUserLabel }}</span>
                            <ChevronUpDownIcon class="selchev" aria-hidden="true" />
                          </ListboxButton>
                          <transition
                            enter-active-class="transition ease-out duration-100"
                            enter-from-class="transform opacity-0 scale-95"
                            enter-to-class="transform opacity-100 scale-100"
                            leave-active-class="transition ease-in duration-75"
                            leave-from-class="transform opacity-100 scale-100"
                            leave-to-class="transform opacity-0 scale-95"
                          >
                            <ListboxOptions class="seldrop">
                              <ListboxOption
                                :value="''"
                                v-slot="{ active, selected }"
                                as="template"
                              >
                                <li :class="['selopt', active ? 'selopt-active' : '', selected ? 'selopt-sel' : '']">
                                  <span class="truncate" style="font-style:italic">No user assigned</span>
                                  <CheckIcon v-if="selected" class="selopt-check" aria-hidden="true" />
                                </li>
                              </ListboxOption>
                              <ListboxOption
                                v-for="user in sortedUsers"
                                :key="user.id"
                                :value="user.id"
                                v-slot="{ active, selected }"
                                as="template"
                              >
                                <li :class="['selopt', active ? 'selopt-active' : '', selected ? 'selopt-sel' : '']">
                                  <span class="truncate">
                                    {{ user.display_name || user.email }}
                                    <span style="opacity:.6;font-size:11px;margin-left:6px">{{ user.email }} · {{ user.role }}</span>
                                  </span>
                                  <CheckIcon v-if="selected" class="selopt-check" aria-hidden="true" />
                                </li>
                              </ListboxOption>
                            </ListboxOptions>
                          </transition>
                        </div>
                      </Listbox>
                    </div>

                    <AccessUntilField id="ovpn-access-until" v-model="formData.expires_local" style="margin-top:18px;max-width:460px" />
                  </div>

                  <!-- PAGE 2: Network -->
                  <div v-show="page === 1" class="dlg-sec" style="margin:0;padding:0;border:0">
                    <!-- Static IP Assignment -->
                    <div>
                      <label class="flabel">Static IP Address</label>
                      <input
                        v-model="formData.static_ip"
                        type="text"
                        placeholder="e.g. 10.8.0.10"
                        class="inp mono"
                      />
                      <div class="fhint">Optional: Leave empty for automatic IP assignment from the pool</div>
                    </div>

                    <!-- Persistent Tunnel Toggle -->
                    <div class="flex items-start justify-between rounded-lg bg-[rgba(0,205,171,0.08)] border border-[var(--line-teal)] p-4" style="margin-top:18px">
                      <div class="flex-1 mr-4">
                        <label class="flabel" style="margin-bottom:2px">Persistent Tunnel</label>
                        <p class="fhint" style="margin-top:4px">
                          Keeps the VPN connection active when the device goes to sleep (recommended for mobile devices).
                        </p>
                      </div>
                      <AppSwitch v-model="formData.persistent_tunnel" size="md" />
                    </div>

                    <!-- Overlay Client Info -->
                    <div v-if="isOverlayClient" class="rounded-lg border border-[var(--line-2)] bg-[var(--surface-2)] p-4" style="margin-top:18px">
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
                  <div v-show="page === 2" class="dlg-sec" style="margin:0;padding:0;border:0">
                    <!-- Network Configuration (only for non-overlay_clients interfaces) -->
                    <NetworkSelector
                      v-if="!isOverlayClient"
                      :serverNetworks="formData.push_routes"
                      :peerNetworks="formData.iroutes"
                      @update:serverNetworks="v => (formData.push_routes = onePerLine(v))"
                      @update:peerNetworks="v => (formData.iroutes = onePerLine(v))"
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
                    <div style="margin-top:18px">
                      <div class="flex items-center justify-between" style="margin-bottom:8px">
                        <AppTooltip text="Routes pushed to the client. Traffic for these networks goes through the VPN tunnel. Format: one route per line (CIDR or 'route network netmask').">
                          <label class="flabel" style="margin-bottom:0">Push Routes</label>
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
                        class="inp mono"
                      ></textarea>
                      <div class="fhint">Client-specific routes (one per line, format: route &lt;network&gt; &lt;netmask&gt;)</div>
                    </div>

                    <!-- Networks Behind Peer (for non-overlay clients with site-to-site capability) -->
                    <div v-if="!isOverlayClient && formData.client_type === 'router'" style="margin-top:18px">
                      <AppTooltip text="Networks that exist behind this client (e.g., a branch office LAN). The server routes traffic for these networks through this client's tunnel.">
                        <label class="flabel">Networks Behind Peer</label>
                      </AppTooltip>
                      <textarea
                        v-model="formData.iroutes"
                        rows="3"
                        placeholder="192.168.10.0 255.255.255.0&#10;10.10.0.0 255.255.0.0"
                        class="inp mono"
                      ></textarea>
                      <div class="fhint">Networks behind this client that the server should route to (one per line, format: network netmask)</div>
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

                <!-- ================= FOOTER ================= -->
                <div class="dlg-foot">
                  <span class="foot-hint">step {{ page + 1 }} of 3</span>
                  <div class="foot-btns">
                    <button v-if="page === 0" type="button" class="btn btn-ghost" @click="handleClose">Cancel</button>
                    <button v-else type="button" class="btn btn-ghost" @click="page--">Back</button>
                    <button
                      v-if="page < 2"
                      type="button"
                      class="btn btn-primary"
                      @click="page++"
                    >
                      Continue
                    </button>
                    <button
                      v-else
                      type="submit"
                      :disabled="saving || loadFailed"
                      class="btn btn-primary"
                      :class="(saving || loadFailed) ? 'btn-disabled' : ''"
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
import { tr } from '@/i18n'
import AccessUntilField from '@/components/vpn/AccessUntilField.vue'
import { expiryChange, toLocalInput } from '@/utils/accessUntil.js'
import { ref, computed, watch } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot, Listbox, ListboxButton, ListboxOptions, ListboxOption } from '@headlessui/vue'
import {
  XMarkIcon,
  PencilSquareIcon,
  ExclamationCircleIcon,
  ChevronUpDownIcon,
  CheckIcon,
  GlobeAltIcon
} from '@heroicons/vue/24/outline'
import { CalculatorIcon } from '@heroicons/vue/24/solid'
import { apiRequest } from '@/config/api'
import { listPeerBypassNetworks, replacePeerBypassNetworks, listPeerExcludedNetworks, replacePeerExcludedNetworks } from '@/services/overlayClientRoutingApi'
import PeerTypeSelector from '@/components/peers/PeerTypeSelector.vue'
import NetworkSelector from '@/components/peers/NetworkSelector.vue'
import BypassNetworkSelector from '@/components/peers/BypassNetworkSelector.vue'
import ExcludedNetworkSelector from '@/components/peers/ExcludedNetworkSelector.vue'
import AllowedIpsGeneratorModal from '@/components/peers/AllowedIpsGeneratorModal.vue'
import { useToast } from '@/composables/useToast'
import AppTooltip from '@/components/ui/AppTooltip.vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'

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
// Saving sends the complete settings. What could not be read must not be
// written back as empty.
const loadFailed = ref(false)
const users = ref([])
const interfaceData = ref(null)
const showCalculator = ref(false)
const loadedExpiry = ref('')

const formData = ref({
  client_name: '',
  client_type: 'laptop',
  user_id: '',
  expires_local: '',
  static_ip: '',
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
  if (!formData.value.user_id) return tr('No user assigned')
  const user = users.value.find(u => u.id === formData.value.user_id)
  return user ? (user.display_name || user.email) : tr('Unknown user')
})

const splitList = (text) => (text || '').split(/[\n,]/).map(v => v.trim()).filter(v => v)
const onePerLine = (text) => splitList(text).join('\n')

// The list the client came from does not carry its routes, so everything is
// read fresh.
const loadClient = async () => {
  const id = props.client.id
  // Only labels depend on these two; the client can be edited without them.
  const [userData, iface] = await Promise.all([
    apiRequest('/api/v1/users').catch(err => { console.warn('Could not load users:', err); return null }),
    props.client.interface_id
      ? apiRequest(`/api/v1/openvpn/interfaces/${props.client.interface_id}`).catch(err => { console.warn('Could not load interface data:', err); return null })
      : null
  ])
  users.value = userData?.users || []
  interfaceData.value = iface

  const [client, bypass, excluded] = await Promise.all([
    apiRequest(`/api/v1/openvpn/clients/${id}`),
    isOverlayClient.value ? listPeerBypassNetworks(id, 'openvpn') : null,
    listPeerExcludedNetworks(id, 'openvpn')
  ])
  if (!client?.id) throw new Error(tr('the client could not be read'))
  const networks = (data) => (data?.networks || []).map(n => n.network).join(', ')

  loadedExpiry.value = toLocalInput(client.expires_at)
  formData.value = {
    client_name: client.client_name || '',
    client_type: client.client_type || 'laptop',
    user_id: client.user_id || '',
    expires_local: loadedExpiry.value,
    static_ip: client.assigned_ip || '',
    persistent_tunnel: client.persistent_tunnel !== false,
    bypass_networks: networks(bypass),
    excluded_networks: networks(excluded),
    push_routes: (client.push_routes || []).join('\n'),
    iroutes: (client.iroutes || []).join('\n')
  }
}

// Load data when modal opens
watch(() => props.open, async (isOpen) => {
  if (!isOpen || !props.client) return
  page.value = 0
  loading.value = true
  loadFailed.value = false
  formError.value = ''
  try {
    await loadClient()
  } catch (err) {
    console.error('Failed to load client:', err)
    loadFailed.value = true
    formError.value = tr('Failed to load client data: {0}. Close and reopen this dialog to try again.', [err.message || tr('unknown error')])
  } finally {
    loading.value = false
  }
}, { immediate: true })

const handleClose = () => {
  formError.value = ''
  emit('close')
}

const handleSubmit = async () => {
  if (!props.client?.id || loadFailed.value) return

  saving.value = true
  formError.value = ''

  try {
    const clientName = formData.value.client_name || props.client.client_name || props.client.connection_name

    // An empty value clears the field.
    const updateData = {
      client_name: clientName,
      client_type: formData.value.client_type,
      user_id: formData.value.user_id || '',
      static_ip: formData.value.static_ip.trim(),
      persistent_tunnel: formData.value.persistent_tunnel,
      push_routes: splitList(formData.value.push_routes),
      iroutes: splitList(formData.value.iroutes),
      ...expiryChange(formData.value.expires_local, loadedExpiry.value)
    }

    const saved = await apiRequest(`/api/v1/openvpn/clients/${props.client.id}`, {
      method: 'PUT',
      body: JSON.stringify(updateData)
    })

    // Handle bypass networks for overlay clients. The form holds the DESIRED SET,
    // so it goes as one PUT and the gateway diffs it -- applying the difference one
    // request at a time cost an agent push per difference, because each
    // single-network call pushes the client's complete set and waits.
    if (isOverlayClient.value) {
      const newNetworks = splitList(formData.value.bypass_networks)
      const result = await replacePeerBypassNetworks(props.client.id, 'openvpn', newNetworks)
      if (result?.success === false) {
        throw new Error(result?.message || tr('Failed to update bypass networks'))
      }
    }

    // Handle excluded networks (for all OpenVPN clients) -- one PUT, see above.
    {
      const newExclNetworks = splitList(formData.value.excluded_networks)
      const result = await replacePeerExcludedNetworks(props.client.id, 'openvpn', newExclNetworks)
      if (result?.success === false) {
        throw new Error(result?.message || tr('Failed to update excluded networks'))
      }
    }

    showToast(tr('{0} updated successfully', [clientName]), 'success')
    if (saved?.warning) showToast(saved.warning, 'warning', 15000)
    emit('updated')
    emit('close')
  } catch (err) {
    console.error('Failed to update client:', err)
    formError.value = err.response?.data?.message || err.message || tr('Failed to update client')
    showToast(tr('Failed to update: {0}', [formError.value]), 'error')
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

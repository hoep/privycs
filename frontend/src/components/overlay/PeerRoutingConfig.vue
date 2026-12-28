<template>
  <TransitionRoot as="template" :show="isOpen">
    <Dialog as="div" class="relative z-50" @close="close">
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
            <DialogPanel class="dlg dlg--md">
              <!-- Header -->
              <div class="dlg-head">
                <span class="gi">
                  <GlobeAltIcon aria-hidden="true" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> VPN EXIT ROUTING <span class="br">]</span></span>
                  <DialogTitle as="h2">
                    VPN Exit Routing
                  </DialogTitle>
                  <p class="sub">{{ peer?.peer_name }}</p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="close">
                  <XMarkIcon aria-hidden="true" />
                </button>
              </div>

              <div class="dlg-body">
                <!-- Loading -->
                <div v-if="loading" class="flex items-center justify-center py-12">
                  <div class="inline-block h-8 w-8 animate-spin rounded-full border-2 border-solid border-[var(--teal)] border-r-transparent"></div>
                </div>

                <!-- Content -->
                <div v-else class="space-y-6">
                  <!-- Routing Policy Selection -->
                  <div>
                    <label class="flabel">Routing Policy</label>
                    <RadioGroup v-model="selectedPolicy">
                      <div class="f2">
                        <RadioGroupOption
                          v-for="policy in policies"
                          :key="policy.value"
                          :value="policy.value"
                          v-slot="{ checked }"
                        >
                          <div :class="['ocard', checked ? 'sel' : '']">
                            <span class="radio"></span>
                            <div class="flex items-center gap-2.5">
                              <component
                                :is="policy.icon"
                                class="h-5 w-5 flex-none"
                                :style="checked ? 'color:var(--teal)' : 'color:var(--fg-4)'"
                              />
                              <div>
                                <h4>{{ policy.name }}</h4>
                                <p>{{ policy.description }}</p>
                              </div>
                            </div>
                          </div>
                        </RadioGroupOption>
                      </div>
                    </RadioGroup>
                  </div>

                  <!-- Manual Exit Selection -->
                  <div v-if="selectedPolicy === 'manual'" class="space-y-3">
                    <label class="flabel">Select VPN Exit</label>

                    <!-- Selected exit display -->
                    <div
                      v-if="selectedExit"
                      class="flex items-center justify-between rounded-lg px-4 py-2.5"
                      style="background:rgba(0,205,171,.08);border:1px solid var(--line-teal)"
                    >
                      <div class="flex items-center gap-2">
                        <span class="text-lg">{{ getCountryFlag(selectedExit.exit_country_code) }}</span>
                        <span class="text-sm font-medium" style="color:var(--fg)">{{ selectedExit.exit_peer_name }}</span>
                        <span class="text-xs" style="color:var(--fg-3)">{{ selectedExit.exit_city }}</span>
                        <span class="text-xs" style="color:var(--fg-4)">{{ selectedExit.exit_latency_ms?.toFixed(1) }}ms</span>
                      </div>
                      <button type="button" @click="selectedExit = null" class="x" style="position:static;width:28px;height:28px">
                        <XMarkIcon class="h-4 w-4" />
                      </button>
                    </div>

                    <!-- Search and list -->
                    <div v-else class="space-y-2">
                      <input
                        v-model="exitSearchQuery"
                        type="text"
                        placeholder="Search exits by name, country, city..."
                        class="inp"
                      />
                      <div class="max-h-52 overflow-y-auto rounded-lg" style="background:var(--surface-2);border:1px solid var(--line-2)">
                        <div
                          v-for="exit in sortedFilteredExits"
                          :key="exit.exit_peer_id"
                          @click="selectedExit = exit"
                          class="flex items-center justify-between px-4 py-2 cursor-pointer transition-colors hover:bg-[rgba(0,205,171,.08)]"
                        >
                          <div class="flex items-center gap-2">
                            <span class="text-base">{{ getCountryFlag(exit.exit_country_code) }}</span>
                            <span class="text-sm" style="color:var(--fg)">{{ exit.exit_peer_name }}</span>
                            <span class="text-xs" style="color:var(--fg-3)">{{ exit.exit_city }}</span>
                          </div>
                          <span class="text-xs tabular-nums" style="color:var(--fg-4)">{{ exit.exit_latency_ms?.toFixed(1) }}ms</span>
                        </div>
                        <div v-if="sortedFilteredExits.length === 0" class="px-4 py-6 text-center text-sm" style="color:var(--fg-4)">
                          No exits found
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- Round Robin Configuration -->
                  <div v-if="selectedPolicy === 'round_robin'" class="space-y-4">
                    <div>
                      <label class="flabel">Region</label>
                      <Listbox v-model="roundRobinRegion">
                        <div class="relative">
                          <ListboxButton class="sel selbtn">
                            <span class="truncate">{{ getRegionName(roundRobinRegion) }}</span>
                            <ChevronUpDownIconMini class="selchev" aria-hidden="true" />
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
                                v-for="region in sortedAvailableRegions"
                                :key="region.region_code"
                                :value="region.region_code"
                                v-slot="{ active, selected }"
                                as="template"
                              >
                                <li :class="['selopt', active ? 'selopt-active' : '', selected ? 'selopt-sel' : '']">
                                  <span class="min-w-0 flex justify-between flex-1">
                                    <span class="truncate">{{ region.region_name }}</span>
                                    <span class="text-xs opacity-70">{{ region.exit_count }} exits</span>
                                  </span>
                                  <CheckIcon v-if="selected" class="selopt-check" aria-hidden="true" />
                                </li>
                              </ListboxOption>
                            </ListboxOptions>
                          </transition>
                        </div>
                      </Listbox>
                    </div>

                    <div>
                      <label class="flabel">Rotation Interval</label>
                      <div class="flex items-center gap-3">
                        <NumberInput
                          v-model="roundRobinInterval"
                          :min="60"
                          :max="86400"
                          :step="60"
                          size="sm"
                          input-class="w-28"
                        />
                        <span style="color:var(--fg-3)">seconds</span>
                        <span class="text-sm" style="color:var(--fg-4)">({{ formatDuration(roundRobinInterval) }})</span>
                      </div>
                    </div>
                  </div>

                  <!-- Current Assignment Info -->
                  <div v-if="currentRouting?.configured" class="rounded-lg p-4" style="background:var(--surface-2);border:1px solid var(--line-2)">
                    <h4 class="text-sm font-medium mb-2" style="color:var(--fg-3)">Current Configuration</h4>
                    <div class="grid grid-cols-2 gap-2 text-sm">
                      <div style="color:var(--fg-3)">Policy:</div>
                      <div style="color:var(--fg)">{{ getRoutingPolicyName(currentRouting.routing_policy) }}</div>
                      <div v-if="currentRouting.exit_peer_name" style="color:var(--fg-3)">Exit:</div>
                      <div v-if="currentRouting.exit_peer_name" style="color:var(--fg)">{{ currentRouting.exit_peer_name }}</div>
                      <div v-if="currentRouting.region" style="color:var(--fg-3)">Region:</div>
                      <div v-if="currentRouting.region" style="color:var(--fg)">{{ getRegionName(currentRouting.region) }}</div>
                    </div>
                  </div>

                  <!-- Bypass Networks (Split Tunneling) -->
                  <div class="space-y-3">
                    <div class="flex items-center justify-between">
                      <label class="flabel" style="margin-bottom:0">Bypass Networks</label>
                      <span class="fhint" style="margin-top:0">Networks NOT routed through VPN</span>
                    </div>

                    <!-- Selected bypass networks -->
                    <div v-if="bypassNetworks.length > 0" class="flex flex-wrap gap-2">
                      <span
                        v-for="network in bypassNetworks"
                        :key="getNetworkCidr(network)"
                        class="inline-flex items-center gap-1 px-2 py-1 text-xs font-medium bg-warning-500/20 text-warning-300 rounded-md"
                      >
                        <span v-if="getNetworkName(network)" class="font-medium">{{ getNetworkName(network) }}</span>
                        <span class="font-mono" :class="getNetworkName(network) ? 'text-warning-400/70' : ''">{{ getNetworkCidr(network) }}</span>
                        <button
                          type="button"
                          @click="removeBypassNetwork(getNetworkCidr(network))"
                          class="ml-1 hover:text-error-400"
                        >
                          <XMarkIcon class="h-3 w-3" />
                        </button>
                      </span>
                    </div>
                    <div v-else class="text-sm italic" style="color:var(--fg-4)">
                      No bypass networks configured
                    </div>

                    <!-- Available networks to add -->
                    <div style="border-top:1px solid var(--line);padding-top:12px">
                      <button
                        type="button"
                        @click="showNetworkPicker = !showNetworkPicker"
                        class="text-sm flex items-center gap-1"
                        style="color:var(--teal)"
                      >
                        <PlusIcon class="h-4 w-4" />
                        <span>{{ showNetworkPicker ? 'Hide Networks' : 'Add Networks' }}</span>
                      </button>
                    </div>

                    <!-- Network Picker -->
                    <div v-if="showNetworkPicker" class="rounded-lg p-3 space-y-2 max-h-48 overflow-y-auto" style="background:var(--surface-2);border:1px solid var(--line-2)">
                      <div v-if="loadingNetworks" class="text-center py-2">
                        <div class="inline-block h-5 w-5 animate-spin rounded-full border-2 border-solid border-[var(--teal)] border-r-transparent"></div>
                      </div>
                      <div v-else-if="availableNetworksToAdd.length === 0" class="text-sm text-center py-2" style="color:var(--fg-4)">
                        All networks already added
                      </div>
                      <div v-else class="space-y-1">
                        <button
                          type="button"
                          v-for="network in sortedAvailableNetworksToAdd"
                          :key="network.id"
                          @click="addBypassNetworkFromPicker(network)"
                          class="w-full flex items-center justify-between p-2 rounded text-left hover:bg-[rgba(0,205,171,.08)]"
                        >
                          <div>
                            <p class="text-sm" style="color:var(--fg)">{{ network.network_name }}</p>
                            <p class="text-xs font-mono" style="color:var(--fg-4)">{{ network.network_cidr }}</p>
                          </div>
                          <PlusCircleIcon class="h-5 w-5 text-success-400" />
                        </button>
                      </div>

                      <!-- Manual input -->
                      <div style="border-top:1px solid var(--line);padding-top:8px;margin-top:8px">
                        <p class="text-xs mb-2" style="color:var(--fg-4)">Or enter custom CIDR:</p>
                        <div class="flex gap-2">
                          <input
                            v-model="newBypassNetwork"
                            type="text"
                            placeholder="192.168.1.0/24"
                            class="inp mono flex-1"
                            style="padding:7px 10px;font-size:13px"
                            @keyup.enter="addBypassNetwork"
                          />
                          <button
                            type="button"
                            @click="addBypassNetwork"
                            :disabled="!newBypassNetwork"
                            class="btn btn-primary"
                            style="padding:7px 14px;font-size:12px"
                            :class="!newBypassNetwork ? 'btn-disabled' : ''"
                          >
                            Add
                          </button>
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- Error Message -->
                  <div v-if="error" class="rounded-lg p-4" style="background:rgba(239,68,68,.1);border:1px solid rgba(239,68,68,.2)">
                    <p class="text-sm text-error-400">{{ error }}</p>
                  </div>
                </div>
              </div>

              <!-- Footer -->
              <div class="dlg-foot dlg-foot--end">
                <div class="foot-btns">
                  <button type="button" @click="close" class="btn btn-ghost">
                    Cancel
                  </button>
                  <button
                    type="button"
                    @click="saveRouting"
                    :disabled="saving"
                    class="btn btn-primary"
                    :class="saving ? 'btn-disabled' : ''"
                  >
                    <span v-if="saving" class="flex items-center gap-2">
                      <div class="inline-block h-4 w-4 animate-spin rounded-full border-2 border-solid border-white border-r-transparent"></div>
                      Saving...
                    </span>
                    <span v-else>Save Configuration</span>
                  </button>
                </div>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, watch, computed } from 'vue'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionChild,
  TransitionRoot,
  RadioGroup,
  RadioGroupOption,
  Listbox,
  ListboxButton,
  ListboxOptions,
  ListboxOption
} from '@headlessui/vue'
import {
  GlobeAltIcon,
  XMarkIcon,
  CheckIcon,
  ChevronUpDownIcon,
  ChevronDownIcon,
  MapPinIcon,
  BoltIcon,
  ArrowPathIcon,
  HandRaisedIcon,
  PlusIcon,
  PlusCircleIcon
} from '@heroicons/vue/24/outline'
import { ChevronUpDownIcon as ChevronUpDownIconMini } from '@heroicons/vue/20/solid'
import NumberInput from '@/components/ui/NumberInput.vue'
import {
  listAvailableExits,
  listAvailableRegions,
  getPeerRouting,
  setPeerExit,
  setRoundRobin,
  selectExit,
  getRoutingPolicyName,
  getRegionName as getRegionNameFn,
  listPeerBypassNetworks,
  addPeerBypassNetwork,
  deletePeerBypassNetwork
} from '@/services/overlayClientRoutingApi'
import { apiRequest } from '@/config/api'

const props = defineProps({
  isOpen: Boolean,
  peer: Object,
  // wireguard, openvpn or ipsec: the client's id is only unique within it
  clientProtocol: { type: String, required: true },
  providerInterfaceId: Number,
  serverInterfaceId: Number
})

const emit = defineEmits(['close', 'saved'])

// Support both peer.id (from PeersView) and peer.peer_id (from ActiveShields)
// ActiveShields passes connection objects that have BOTH id (connection ID) and peer_id (wireguard peer ID)
// We need peer_id for API calls, so prefer peer_id if it exists
const peerId = computed(() => props.peer?.peer_id || props.peer?.id)

const loading = ref(true)
const saving = ref(false)
const error = ref('')
const resolvedProviderInterfaceId = ref(null)

const selectedPolicy = ref('lowest_latency')
const selectedExit = ref(null)
const roundRobinRegion = ref('europe')
const roundRobinInterval = ref(300)

const availableExits = ref([])
const availableRegions = ref([])
const currentRouting = ref(null)
const exitSearchQuery = ref('')

// Sorted and filtered exits for manual selection
const sortedFilteredExits = computed(() => {
  let exits = [...availableExits.value]

  // Sort by country code then peer name
  exits.sort((a, b) => {
    const countryA = (a.exit_country_code || '').toLowerCase()
    const countryB = (b.exit_country_code || '').toLowerCase()
    if (countryA !== countryB) return countryA.localeCompare(countryB)
    return (a.exit_peer_name || '').localeCompare(b.exit_peer_name || '')
  })

  // Filter by search query
  if (exitSearchQuery.value) {
    const q = exitSearchQuery.value.toLowerCase()
    exits = exits.filter(e =>
      (e.exit_peer_name || '').toLowerCase().includes(q) ||
      (e.exit_country_code || '').toLowerCase().includes(q) ||
      (e.exit_city || '').toLowerCase().includes(q)
    )
  }

  return exits
})

// Bypass networks
const bypassNetworks = ref([])
const newBypassNetwork = ref('')
const showNetworkPicker = ref(false)
const loadingNetworks = ref(false)
const allNetworks = ref([])

// Helper functions to handle both string and object network formats
const getNetworkCidr = (network) => {
  if (typeof network === 'string') return network
  return network?.network || ''
}

const getNetworkName = (network) => {
  if (typeof network === 'string') return ''
  return network?.network_name || ''
}

// Computed: networks not yet added as bypass
const availableNetworksToAdd = computed(() => {
  const existingCidrs = bypassNetworks.value.map(n => getNetworkCidr(n))
  return allNetworks.value.filter(n => !existingCidrs.includes(n.network_cidr))
})

const localeSort = (a, b) =>
  String(a).localeCompare(String(b), undefined, { sensitivity: 'base', numeric: true })

const sortedAvailableRegions = computed(() =>
  [...(availableRegions.value ?? [])].sort((a, b) => localeSort(a.region_name, b.region_name))
)

const sortedAvailableNetworksToAdd = computed(() =>
  [...(availableNetworksToAdd.value ?? [])].sort((a, b) => localeSort(a.network_name, b.network_name))
)

const policies = [
  {
    value: 'manual',
    name: tr('Manual'),
    description: tr('Select specific exit'),
    icon: HandRaisedIcon
  },
  {
    value: 'geo_nearest',
    name: tr('Geographic'),
    description: tr('Closest to client'),
    icon: MapPinIcon
  },
  {
    value: 'lowest_latency',
    name: tr('Lowest Latency'),
    description: tr('Best performance'),
    icon: BoltIcon
  },
  {
    value: 'round_robin',
    name: tr('Round Robin'),
    description: tr('Rotate exits'),
    icon: ArrowPathIcon
  }
]

// Map legacy 'geo' to canonical 'geo_nearest' (backend converged on geo_nearest)
const normalizePolicy = (policy) => {
  if (policy === 'geo') return 'geo_nearest'
  return policy
}

const getRegionName = (code) => getRegionNameFn(code)

const getCountryFlag = (countryCode) => {
  if (!countryCode || countryCode.length !== 2) return ''
  const codePoints = countryCode
    .toUpperCase()
    .split('')
    .map(char => 127397 + char.charCodeAt(0))
  return String.fromCodePoint(...codePoints)
}

const formatDuration = (seconds) => {
  if (seconds < 60) return `${seconds}s`
  if (seconds < 3600) return `${Math.floor(seconds / 60)}m`
  return `${Math.floor(seconds / 3600)}h ${Math.floor((seconds % 3600) / 60)}m`
}

const loadData = async () => {
  // Check if we have either peer.id OR peer.peer_id
  if (!props.peer?.id && !props.peer?.peer_id) {
    console.error('PeerRoutingConfig: No peer ID provided in peer object:', props.peer)
    error.value = tr('No peer selected')
    loading.value = false
    return
  }

  loading.value = true
  error.value = ''
  resolvedProviderInterfaceId.value = null

  // Resolve provider interface ID if not provided via props
  // Must use the client interface's overlay_provider_interface_id, not just the first provider
  if (!props.providerInterfaceId && props.peer?.interface_id) {
    try {
      const ifaceRes = await apiRequest(`/api/v1/interfaces/${props.peer.interface_id}`, { method: 'GET' })
      if (ifaceRes?.overlay_provider_interface_id) {
        resolvedProviderInterfaceId.value = ifaceRes.overlay_provider_interface_id
      }
    } catch (e) {
      console.warn('Failed to resolve provider interface from client interface:', e)
    }
  }

  try {
    // Load all data in parallel with individual error handling


    // The answer names the provider whose exits the device uses. The page passes
    // the first one it finds, which may belong to another site.
    const routingRes = await getPeerRouting(peerId.value, props.clientProtocol).catch(e => {
      console.error('Failed to load peer routing:', e)
      return { configured: false }
    })
    if (routingRes?.provider_interface_id) resolvedProviderInterfaceId.value = routingRes.provider_interface_id
    const effectiveProvId = resolvedProviderInterfaceId.value || props.providerInterfaceId

    const [exitsRes, regionsRes, bypassRes, networksRes] = await Promise.all([
      listAvailableExits(effectiveProvId).catch(e => {
        console.error('Failed to load exits:', e)
        return { exits: [] }
      }),
      listAvailableRegions(effectiveProvId).catch(e => {
        console.error('Failed to load regions:', e)
        return { regions: [] }
      }),
      listPeerBypassNetworks(peerId.value, props.clientProtocol).catch(e => {
        console.error('Failed to load bypass networks for peer ID:', peerId.value, 'Error:', e)
        console.error('Error status:', e?.status, 'Error message:', e?.message)
        return { networks: [] }
      }),
      apiRequest('/api/v1/networks', { method: 'GET' }).catch(e => {
        console.error('Failed to load networks:', e)
        return { networks: [] }
      })
    ])


    availableExits.value = exitsRes?.exits || []
    availableRegions.value = regionsRes?.regions || []
    bypassNetworks.value = bypassRes?.networks || []
    allNetworks.value = networksRes?.networks || []



    if (routingRes?.configured) {
      currentRouting.value = routingRes
      // Normalize geo_nearest to geo for UI consistency
      selectedPolicy.value = normalizePolicy(routingRes.routing_policy) || 'lowest_latency'

      if (routingRes.exit_peer_id) {
        // exit_peer_id refers to the WireGuard or the OpenVPN exit table, so
        // match the protocol too (an OpenVPN exit id may equal a WireGuard id).
        const proto = routingRes.exit_protocol || 'wireguard'
        selectedExit.value = availableExits.value.find(e =>
          e.exit_peer_id === routingRes.exit_peer_id && (e.exit_protocol || 'wireguard') === proto)
      }

      if (routingRes.region) {
        roundRobinRegion.value = routingRes.region
      }
      if (routingRes.interval_seconds) {
        roundRobinInterval.value = routingRes.interval_seconds
      }
    } else {
    }
  } catch (err) {
    console.error('PeerRoutingConfig loadData error:', err)
    error.value = err.message || tr('Failed to load routing data')
  } finally {
    loading.value = false
  }
}

// Bypass network management
const addBypassNetwork = async () => {
  if (!newBypassNetwork.value || !peerId.value) return

  try {
    await addPeerBypassNetwork(peerId.value, props.clientProtocol, newBypassNetwork.value)
    bypassNetworks.value.push(newBypassNetwork.value)
    newBypassNetwork.value = ''
  } catch (err) {
    error.value = err.message || tr('Failed to add bypass network')
  }
}

const removeBypassNetwork = async (network) => {
  if (!peerId.value) return

  try {
    await deletePeerBypassNetwork(peerId.value, props.clientProtocol, network)
    // Filter out the removed network (compare CIDR strings, not object references)
    bypassNetworks.value = bypassNetworks.value.filter(n => getNetworkCidr(n) !== network)
  } catch (err) {
    error.value = err.message || tr('Failed to remove bypass network')
  }
}

const addBypassNetworkFromPicker = async (network) => {
  if (!peerId.value) return

  try {
    await addPeerBypassNetwork(peerId.value, props.clientProtocol, network.network_cidr)
    bypassNetworks.value.push(network.network_cidr)
  } catch (err) {
    error.value = err.message || tr('Failed to add bypass network')
  }
}

const saveRouting = async () => {
  if (!peerId.value) return

  saving.value = true
  error.value = ''

  try {
    if (selectedPolicy.value === 'manual') {
      if (!selectedExit.value) {
        error.value = tr('Please select a VPN exit')
        return
      }
      await setPeerExit(peerId.value, selectedExit.value.exit_peer_id, props.serverInterfaceId, props.clientProtocol)
    } else if (selectedPolicy.value === 'round_robin') {
      await setRoundRobin(peerId.value, props.serverInterfaceId, roundRobinRegion.value, roundRobinInterval.value, props.clientProtocol)
    } else {
      // For geo and lowest_latency, trigger exit selection and store policy
      const provId = resolvedProviderInterfaceId.value || props.providerInterfaceId
      if (!provId) {
        error.value = tr('Provider interface not found. Cannot save routing policy.')
        return
      }
      await selectExit(peerId.value, selectedPolicy.value, provId, props.serverInterfaceId, props.clientProtocol)
    }

    emit('saved', {
      peerId: peerId.value,
      policy: selectedPolicy.value
    })
    close()
  } catch (err) {
    error.value = err.message || tr('Failed to save routing configuration')
  } finally {
    saving.value = false
  }
}

const close = () => {
  emit('close')
}

watch(() => props.isOpen, (isOpen) => {
  if (isOpen) {
    loadData()
  }
}, { immediate: true })
</script>

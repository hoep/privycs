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
        <div class="fixed inset-0 bg-black/80 transition-opacity" />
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
            <DialogPanel class="modal px-4 pb-4 pt-5 sm:my-8 sm:w-full sm:max-w-2xl sm:p-6">
              <!-- Header -->
              <div class="flex items-center gap-3 border-b border-border pb-4 mb-4">
                <div class="flex h-10 w-10 items-center justify-center rounded-full bg-secondary-500/10">
                  <GlobeAltIcon class="h-6 w-6 text-secondary-400" />
                </div>
                <div>
                  <DialogTitle class="text-lg font-semibold text-white">
                    VPN Exit Routing
                  </DialogTitle>
                  <p class="text-sm text-gray-400">{{ peer?.peer_name }}</p>
                </div>
              </div>

              <!-- Loading -->
              <div v-if="loading" class="flex items-center justify-center py-12">
                <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-500"></div>
              </div>

              <!-- Content -->
              <div v-else class="space-y-6">
                <!-- Routing Policy Selection -->
                <div>
                  <label class="text-sm font-medium text-gray-300 mb-2 block">Routing Policy</label>
                  <RadioGroup v-model="selectedPolicy">
                    <div class="grid grid-cols-2 gap-3">
                      <RadioGroupOption
                        v-for="policy in policies"
                        :key="policy.value"
                        :value="policy.value"
                        v-slot="{ checked }"
                      >
                        <div
                          :class="[
                            checked ? 'border-primary-500 bg-primary-500/10' : 'border-border bg-surface-tertiary',
                            'relative flex cursor-pointer rounded-lg border p-4 focus:outline-none'
                          ]"
                        >
                          <div class="flex w-full items-center justify-between">
                            <div class="flex items-center">
                              <component :is="policy.icon" class="h-5 w-5 mr-3" :class="checked ? 'text-primary-400' : 'text-gray-500'" />
                              <div>
                                <p :class="checked ? 'text-white' : 'text-gray-300'" class="text-sm font-medium">
                                  {{ policy.name }}
                                </p>
                                <p class="text-xs text-gray-500">{{ policy.description }}</p>
                              </div>
                            </div>
                            <CheckCircleIcon v-if="checked" class="h-5 w-5 text-primary-400" />
                          </div>
                        </div>
                      </RadioGroupOption>
                    </div>
                  </RadioGroup>
                </div>

                <!-- Manual Exit Selection -->
                <div v-if="selectedPolicy === 'manual'" class="space-y-3">
                  <label class="text-sm font-medium text-gray-300 block">Select VPN Exit</label>
                  <Listbox v-model="selectedExit">
                    <div class="relative">
                      <ListboxButton class="relative w-full cursor-pointer rounded-lg bg-surface-tertiary py-3 pl-4 pr-10 text-left shadow-sm ring-1 ring-inset border-border focus:outline-none focus:ring-2 focus:ring-primary-500">
                        <span v-if="selectedExit" class="flex items-center gap-2">
                          <span class="text-lg">{{ getCountryFlag(selectedExit.exit_country_code) }}</span>
                          <span class="text-white">{{ selectedExit.exit_peer_name }}</span>
                          <span class="text-gray-400 text-sm">{{ selectedExit.exit_latency_ms?.toFixed(1) }}ms</span>
                        </span>
                        <span v-else class="text-gray-400">Select an exit...</span>
                        <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-3">
                          <ChevronUpDownIconMini class="h-5 w-5 text-gray-400" aria-hidden="true" />
                        </span>
                      </ListboxButton>
                      <ListboxOptions class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-lg bg-surface-tertiary py-1 shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none">
                        <ListboxOption
                          v-for="exit in availableExits"
                          :key="exit.exit_peer_id"
                          :value="exit"
                          v-slot="{ active, selected }"
                        >
                          <li :class="[
                            active ? 'bg-primary-600 text-white' : 'text-gray-200',
                            'relative cursor-pointer select-none py-2 pl-10 pr-4'
                          ]">
                            <div class="flex items-center justify-between">
                              <div class="flex items-center gap-2">
                                <span class="text-lg">{{ getCountryFlag(exit.exit_country_code) }}</span>
                                <span :class="selected ? 'font-semibold' : 'font-normal'">
                                  {{ exit.exit_peer_name }}
                                </span>
                                <span class="text-xs opacity-70">{{ exit.exit_city }}</span>
                              </div>
                              <span class="text-sm opacity-80">{{ exit.exit_latency_ms?.toFixed(1) }}ms</span>
                            </div>
                            <span v-if="selected" class="absolute inset-y-0 left-0 flex items-center pl-3 text-primary-400">
                              <CheckIcon class="h-5 w-5" />
                            </span>
                          </li>
                        </ListboxOption>
                      </ListboxOptions>
                    </div>
                  </Listbox>
                </div>

                <!-- Round Robin Configuration -->
                <div v-if="selectedPolicy === 'round_robin'" class="space-y-4">
                  <div>
                    <label class="text-sm font-medium text-gray-300 block mb-2">Region</label>
                    <Listbox v-model="roundRobinRegion">
                      <div class="relative">
                        <ListboxButton class="relative w-full cursor-pointer rounded-lg bg-surface-tertiary py-3 pl-4 pr-10 text-left shadow-sm ring-1 ring-inset border-border focus:outline-none focus:ring-2 focus:ring-primary-500">
                          <span class="text-white">{{ getRegionName(roundRobinRegion) }}</span>
                          <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-3">
                            <ChevronUpDownIconMini class="h-5 w-5 text-gray-400" aria-hidden="true" />
                          </span>
                        </ListboxButton>
                        <ListboxOptions class="absolute z-10 mt-1 w-full overflow-auto rounded-lg bg-surface-tertiary py-1 shadow-lg">
                          <ListboxOption
                            v-for="region in availableRegions"
                            :key="region.region_code"
                            :value="region.region_code"
                            v-slot="{ active, selected }"
                          >
                            <li :class="[
                              active ? 'bg-primary-600 text-white' : 'text-gray-200',
                              'relative cursor-pointer select-none py-2 pl-10 pr-4'
                            ]">
                              <div class="flex justify-between">
                                <span>{{ region.region_name }}</span>
                                <span class="text-sm opacity-70">{{ region.exit_count }} exits</span>
                              </div>
                              <span v-if="selected" class="absolute inset-y-0 left-0 flex items-center pl-3 text-primary-400">
                                <CheckIcon class="h-5 w-5" />
                              </span>
                            </li>
                          </ListboxOption>
                        </ListboxOptions>
                      </div>
                    </Listbox>
                  </div>

                  <div>
                    <label class="text-sm font-medium text-gray-300 block mb-2">Rotation Interval</label>
                    <div class="flex items-center gap-3">
                      <div class="relative">
                        <input
                          v-model.number="roundRobinInterval"
                          type="number"
                          min="60"
                          max="86400"
                          class="w-28 rounded-lg bg-surface-tertiary ring-1 ring-inset border-border text-white pl-3 pr-8 py-2 focus:ring-2 focus:ring-primary-500 focus:outline-none [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none"
                        />
                        <div class="absolute inset-y-0 right-0 flex flex-col justify-center pr-2">
                          <button type="button" @click="roundRobinInterval = Math.min(86400, roundRobinInterval + 60)" class="text-gray-400 hover:text-white">
                            <ChevronUpIconMini class="h-3 w-3" />
                          </button>
                          <button type="button" @click="roundRobinInterval = Math.max(60, roundRobinInterval - 60)" class="text-gray-400 hover:text-white">
                            <ChevronDownIconMini class="h-3 w-3" />
                          </button>
                        </div>
                      </div>
                      <span class="text-gray-400">seconds</span>
                      <span class="text-gray-500 text-sm">({{ formatDuration(roundRobinInterval) }})</span>
                    </div>
                  </div>
                </div>

                <!-- Current Assignment Info -->
                <div v-if="currentRouting?.configured" class="rounded-lg bg-surface-tertiary p-4">
                  <h4 class="text-sm font-medium text-gray-300 mb-2">Current Configuration</h4>
                  <div class="grid grid-cols-2 gap-2 text-sm">
                    <div class="text-gray-400">Policy:</div>
                    <div class="text-white">{{ getRoutingPolicyName(currentRouting.routing_policy) }}</div>
                    <div v-if="currentRouting.exit_peer_name" class="text-gray-400">Exit:</div>
                    <div v-if="currentRouting.exit_peer_name" class="text-white">{{ currentRouting.exit_peer_name }}</div>
                    <div v-if="currentRouting.region" class="text-gray-400">Region:</div>
                    <div v-if="currentRouting.region" class="text-white">{{ getRegionName(currentRouting.region) }}</div>
                  </div>
                </div>

                <!-- Bypass Networks (Split Tunneling) -->
                <div class="space-y-3">
                  <div class="flex items-center justify-between">
                    <label class="text-sm font-medium text-gray-300">Bypass Networks</label>
                    <span class="text-xs text-gray-500">Networks NOT routed through VPN</span>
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
                        @click="removeBypassNetwork(getNetworkCidr(network))"
                        class="ml-1 hover:text-error-400"
                      >
                        <XMarkIcon class="h-3 w-3" />
                      </button>
                    </span>
                  </div>
                  <div v-else class="text-sm text-gray-500 italic">
                    No bypass networks configured
                  </div>

                  <!-- Available networks to add -->
                  <div class="border-t border-border pt-3">
                    <button
                      @click="showNetworkPicker = !showNetworkPicker"
                      class="text-sm text-secondary-400 hover:text-secondary-300 flex items-center gap-1"
                    >
                      <PlusIcon class="h-4 w-4" />
                      <span>{{ showNetworkPicker ? 'Hide' : 'Add' }} Networks</span>
                    </button>
                  </div>

                  <!-- Network Picker -->
                  <div v-if="showNetworkPicker" class="bg-surface-tertiary rounded-lg p-3 space-y-2 max-h-48 overflow-y-auto">
                    <div v-if="loadingNetworks" class="text-center py-2">
                      <div class="animate-spin rounded-full h-5 w-5 border-b-2 border-primary-500 mx-auto"></div>
                    </div>
                    <div v-else-if="availableNetworksToAdd.length === 0" class="text-sm text-gray-500 text-center py-2">
                      All networks already added
                    </div>
                    <div v-else class="space-y-1">
                      <button
                        v-for="network in availableNetworksToAdd"
                        :key="network.id"
                        @click="addBypassNetworkFromPicker(network)"
                        class="w-full flex items-center justify-between p-2 rounded hover:bg-surface-secondary text-left"
                      >
                        <div>
                          <p class="text-sm text-white">{{ network.network_name }}</p>
                          <p class="text-xs text-gray-400 font-mono">{{ network.network_cidr }}</p>
                        </div>
                        <PlusCircleIcon class="h-5 w-5 text-success-400" />
                      </button>
                    </div>

                    <!-- Manual input -->
                    <div class="border-t border-border pt-2 mt-2">
                      <p class="text-xs text-gray-500 mb-2">Or enter custom CIDR:</p>
                      <div class="flex gap-2">
                        <input
                          v-model="newBypassNetwork"
                          type="text"
                          placeholder="192.168.1.0/24"
                          class="flex-1 rounded bg-surface-tertiary border-border text-white px-2 py-1 text-sm font-mono focus:ring-primary-500 focus:border-primary-500"
                          @keyup.enter="addBypassNetwork"
                        />
                        <button
                          @click="addBypassNetwork"
                          :disabled="!newBypassNetwork"
                          class="rounded bg-primary-600 px-2 py-1 text-xs text-white hover:bg-primary-500 disabled:opacity-50"
                        >
                          Add
                        </button>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Error Message -->
                <div v-if="error" class="rounded-lg bg-error-500/10 border border-error-500/20 p-4">
                  <p class="text-sm text-error-400">{{ error }}</p>
                </div>
              </div>

              <!-- Footer -->
              <div class="mt-6 flex justify-end gap-3">
                <button
                  @click="close"
                  class="rounded-lg bg-surface-tertiary px-4 py-2 text-sm font-medium text-gray-300 hover:bg-surface-secondary"
                >
                  Cancel
                </button>
                <button
                  @click="saveRouting"
                  :disabled="saving"
                  class="rounded-lg bg-primary-600 px-4 py-2 text-sm font-medium text-white hover:bg-primary-500 disabled:opacity-50"
                >
                  <span v-if="saving" class="flex items-center gap-2">
                    <div class="animate-spin rounded-full h-4 w-4 border-b-2 border-white"></div>
                    Saving...
                  </span>
                  <span v-else>Save Configuration</span>
                </button>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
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
  CheckCircleIcon,
  ChevronUpDownIcon,
  ChevronDownIcon,
  MapPinIcon,
  BoltIcon,
  ArrowPathIcon,
  HandRaisedIcon,
  PlusIcon,
  PlusCircleIcon
} from '@heroicons/vue/24/outline'
import { ChevronUpDownIcon as ChevronUpDownIconMini, ChevronUpIcon as ChevronUpIconMini, ChevronDownIcon as ChevronDownIconMini } from '@heroicons/vue/20/solid'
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

const selectedPolicy = ref('lowest_latency')
const selectedExit = ref(null)
const roundRobinRegion = ref('europe')
const roundRobinInterval = ref(300)

const availableExits = ref([])
const availableRegions = ref([])
const currentRouting = ref(null)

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

const policies = [
  {
    value: 'manual',
    name: 'Manual',
    description: 'Select specific exit',
    icon: HandRaisedIcon
  },
  {
    value: 'geo',
    name: 'Geographic',
    description: 'Closest to client',
    icon: MapPinIcon
  },
  {
    value: 'lowest_latency',
    name: 'Lowest Latency',
    description: 'Best performance',
    icon: BoltIcon
  },
  {
    value: 'round_robin',
    name: 'Round Robin',
    description: 'Rotate exits',
    icon: ArrowPathIcon
  }
]

// Map geo_nearest (OpenVPN) to geo for display consistency
const normalizePolicy = (policy) => {
  if (policy === 'geo_nearest') return 'geo'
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
    error.value = 'No peer selected'
    loading.value = false
    return
  }

  loading.value = true
  error.value = ''

  try {
    // Load all data in parallel with individual error handling
    console.log('PeerRoutingConfig: Starting API calls...')

    console.log('PeerRoutingConfig: Using peer ID:', peerId.value, 'from peer object:', props.peer)

    const [exitsRes, regionsRes, routingRes, bypassRes, networksRes] = await Promise.all([
      listAvailableExits(props.providerInterfaceId).catch(e => {
        console.error('Failed to load exits:', e)
        return { exits: [] }
      }),
      listAvailableRegions(props.providerInterfaceId).catch(e => {
        console.error('Failed to load regions:', e)
        return { regions: [] }
      }),
      getPeerRouting(peerId.value).catch(e => {
        console.error('Failed to load peer routing:', e)
        return { configured: false }
      }),
      listPeerBypassNetworks(peerId.value).catch(e => {
        console.error('Failed to load bypass networks for peer ID:', peerId.value, 'Error:', e)
        console.error('Error status:', e?.status, 'Error message:', e?.message)
        return { networks: [] }
      }),
      apiRequest('/api/v1/networks', { method: 'GET' }).catch(e => {
        console.error('Failed to load networks:', e)
        return { networks: [] }
      })
    ])

    console.log('PeerRoutingConfig: API responses:', { exitsRes, regionsRes, routingRes, bypassRes, networksRes })
    console.log('PeerRoutingConfig: Bypass networks raw response:', bypassRes)
    console.log('PeerRoutingConfig: Bypass networks array:', bypassRes?.networks)

    availableExits.value = exitsRes?.exits || []
    availableRegions.value = regionsRes?.regions || []
    bypassNetworks.value = bypassRes?.networks || []
    allNetworks.value = networksRes?.networks || []

    console.log('PeerRoutingConfig: Assigned bypassNetworks.value:', bypassNetworks.value)

    console.log('PeerRoutingConfig: Data loaded:', {
      exits: availableExits.value.length,
      regions: availableRegions.value.length,
      bypass: bypassNetworks.value.length,
      networks: allNetworks.value.length
    })

    if (routingRes?.configured) {
      currentRouting.value = routingRes
      console.log('PeerRoutingConfig: Setting policy from API:', routingRes.routing_policy)
      // Normalize geo_nearest to geo for UI consistency
      selectedPolicy.value = normalizePolicy(routingRes.routing_policy) || 'lowest_latency'
      console.log('PeerRoutingConfig: selectedPolicy after set:', selectedPolicy.value)

      if (routingRes.exit_peer_id) {
        selectedExit.value = availableExits.value.find(e => e.exit_peer_id === routingRes.exit_peer_id)
      }

      if (routingRes.region) {
        roundRobinRegion.value = routingRes.region
      }
      if (routingRes.interval_seconds) {
        roundRobinInterval.value = routingRes.interval_seconds
      }
    } else {
      console.log('PeerRoutingConfig: No routing configured, using default lowest_latency')
    }
  } catch (err) {
    console.error('PeerRoutingConfig loadData error:', err)
    error.value = err.message || 'Failed to load routing data'
  } finally {
    loading.value = false
  }
}

// Bypass network management
const addBypassNetwork = async () => {
  if (!newBypassNetwork.value || !peerId.value) return

  try {
    await addPeerBypassNetwork(peerId.value, newBypassNetwork.value)
    bypassNetworks.value.push(newBypassNetwork.value)
    newBypassNetwork.value = ''
  } catch (err) {
    error.value = err.message || 'Failed to add bypass network'
  }
}

const removeBypassNetwork = async (network) => {
  if (!peerId.value) return

  try {
    await deletePeerBypassNetwork(peerId.value, network)
    // Filter out the removed network (compare CIDR strings, not object references)
    bypassNetworks.value = bypassNetworks.value.filter(n => getNetworkCidr(n) !== network)
  } catch (err) {
    error.value = err.message || 'Failed to remove bypass network'
  }
}

const addBypassNetworkFromPicker = async (network) => {
  if (!peerId.value) return

  try {
    await addPeerBypassNetwork(peerId.value, network.network_cidr)
    bypassNetworks.value.push(network.network_cidr)
  } catch (err) {
    error.value = err.message || 'Failed to add bypass network'
  }
}

const saveRouting = async () => {
  if (!peerId.value) return

  saving.value = true
  error.value = ''

  try {
    if (selectedPolicy.value === 'manual') {
      if (!selectedExit.value) {
        error.value = 'Please select a VPN exit'
        return
      }
      await setPeerExit(peerId.value, selectedExit.value.exit_peer_id, props.serverInterfaceId)
    } else if (selectedPolicy.value === 'round_robin') {
      await setRoundRobin(peerId.value, props.serverInterfaceId, roundRobinRegion.value, roundRobinInterval.value)
    } else {
      // For geo and lowest_latency, trigger exit selection and store policy
      await selectExit(peerId.value, selectedPolicy.value, props.providerInterfaceId, props.serverInterfaceId)
    }

    emit('saved', {
      peerId: peerId.value,
      policy: selectedPolicy.value
    })
    close()
  } catch (err) {
    error.value = err.message || 'Failed to save routing configuration'
  } finally {
    saving.value = false
  }
}

const close = () => {
  emit('close')
}

watch(() => props.isOpen, (isOpen) => {
  if (isOpen) {
    console.log('PeerRoutingConfig: isOpen changed to true, loading data...')
    console.log('Props:', { peer: props.peer, providerInterfaceId: props.providerInterfaceId, serverInterfaceId: props.serverInterfaceId })
    loadData()
  }
}, { immediate: true })
</script>

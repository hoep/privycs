<template>
  <TransitionRoot as="template" :show="isOpen">
    <Dialog as="div" class="relative z-50" @close="$emit('close')">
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
        <div class="flex min-h-full items-center justify-center p-4">
          <TransitionChild
            as="template"
            enter="ease-out duration-300"
            enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            enter-to="opacity-100 translate-y-0 sm:scale-100"
            leave="ease-in duration-200"
            leave-from="opacity-100 translate-y-0 sm:scale-100"
            leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
          >
            <DialogPanel class="relative transform overflow-hidden rounded-xl bg-surface shadow-xl transition-all w-full max-w-3xl">
              <!-- Header -->
              <div class="px-6 py-4 border-b border-border flex items-center justify-between">
                <div class="flex items-center space-x-3">
                  <div class="p-2 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <LinkIcon class="h-5 w-5 text-primary-600 dark:text-primary-400" />
                  </div>
                  <div>
                    <DialogTitle as="h3" class="text-lg font-semibold text-text">
                      Exit Pool Configuration
                    </DialogTitle>
                    <p class="text-sm text-text-secondary">
                      {{ interfaceData?.interface_name || 'Loading...' }}
                    </p>
                  </div>
                </div>
                <button
                  type="button"
                  class="rounded-md text-text-tertiary hover:text-text-secondary transition-colors"
                  @click="$emit('close')"
                >
                  <XMarkIcon class="h-6 w-6" />
                </button>
              </div>

              <!-- Content -->
              <div class="p-6 max-h-[70vh] overflow-y-auto space-y-6">
                <!-- Loading State -->
                <div v-if="loading" class="flex items-center justify-center py-12">
                  <div class="animate-spin h-8 w-8 border-4 border-primary-500 border-t-transparent rounded-full"></div>
                </div>

                <!-- Error State -->
                <div v-else-if="error" class="text-center py-8">
                  <ExclamationTriangleIcon class="h-12 w-12 text-error-500 mx-auto mb-4" />
                  <p class="text-error-600 dark:text-error-400">{{ error }}</p>
                  <button @click="loadInterface" class="mt-4 text-primary-600 hover:underline">
                    Try Again
                  </button>
                </div>

                <!-- Content -->
                <template v-else-if="interfaceData">
                  <!-- Primary Provider Section -->
                  <div class="bg-surface-secondary rounded-xl border border-border">
                    <div class="px-5 py-4 border-b border-border">
                      <div class="flex items-center space-x-3">
                        <div class="p-2 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                          <GlobeAltIcon class="h-5 w-5 text-primary-600 dark:text-primary-400" />
                        </div>
                        <div>
                          <h3 class="text-base font-semibold text-text">Primary Provider</h3>
                          <p class="text-sm text-text-secondary">
                            All exits from this provider are automatically available
                          </p>
                        </div>
                      </div>
                    </div>

                    <div class="p-5">
                      <!-- Loading state -->
                      <div v-if="primaryProviderLoading" class="flex items-center justify-center py-4">
                        <div class="animate-spin h-6 w-6 border-2 border-primary-500 border-t-transparent rounded-full"></div>
                      </div>

                      <!-- No provider linked -->
                      <div v-else-if="!interfaceData.overlay_provider_interface_id" class="text-center py-4">
                        <GlobeAltIcon class="h-10 w-10 text-text-tertiary mx-auto mb-2" />
                        <p class="text-sm text-text-secondary">No primary provider configured</p>
                        <p class="text-xs text-text-tertiary mt-1">
                          Link this client interface to a provider interface to access exits
                        </p>
                      </div>

                      <!-- Provider info -->
                      <div v-else-if="primaryProvider" class="space-y-4">
                        <div class="flex items-center justify-between">
                          <div class="flex items-center space-x-4">
                            <div class="w-12 h-12 bg-primary-600 rounded-lg flex items-center justify-center">
                              <GlobeAltIcon class="w-7 h-7 text-white" />
                            </div>
                            <div>
                              <div class="font-medium text-text text-lg">{{ primaryProvider.interface_name }}</div>
                              <div class="flex items-center space-x-3 text-sm text-text-secondary">
                                <span>{{ primaryProvider.agent_id }}</span>
                                <span class="text-text-tertiary">|</span>
                                <span>{{ getProviderType() }}</span>
                              </div>
                            </div>
                          </div>
                          <button
                            @click="navigateToProvider"
                            class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-50 dark:bg-primary-900/20 px-3 py-2 text-sm font-medium text-primary-600 dark:text-primary-400 hover:bg-[rgba(0,205,171,0.12)] hover:bg-[rgba(0,205,171,0.12)] transition-colors"
                          >
                            <ArrowTopRightOnSquareIcon class="h-4 w-4" />
                            View Provider
                          </button>
                        </div>

                        <!-- Provider stats -->
                        <div class="grid grid-cols-3 gap-4 pt-4 border-t border-border">
                          <div class="text-center">
                            <div class="text-2xl font-bold text-text">{{ getTotalExits() }}</div>
                            <div class="text-xs text-text-secondary">Total Exits</div>
                          </div>
                          <div class="text-center">
                            <div class="text-2xl font-bold text-success-600">{{ getConnectedExits() }}</div>
                            <div class="text-xs text-text-secondary">Connected</div>
                          </div>
                          <div class="text-center">
                            <div class="text-2xl font-bold text-text-tertiary">{{ getTotalExits() - getConnectedExits() }}</div>
                            <div class="text-xs text-text-secondary">Offline</div>
                          </div>
                        </div>

                        <!-- Routing policy -->
                        <div v-if="interfaceData.overlay_routing_policy" class="pt-4 border-t border-border">
                          <div class="flex items-center justify-between">
                            <span class="text-sm text-text-secondary">Routing Policy</span>
                            <span class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium bg-info-50 text-info-700 dark:bg-info-900/20 dark:text-info-400">
                              {{ interfaceData.overlay_routing_policy }}
                            </span>
                          </div>
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- Cross-Protocol Additional Exits Section -->
                  <div class="space-y-3">
                    <div class="flex items-center space-x-2 px-1">
                      <h3 class="text-sm font-medium text-text-secondary">Additional Cross-Protocol Exits</h3>
                      <div class="flex-1 h-px bg-border"></div>
                    </div>
                    <p class="text-xs text-text-tertiary px-1">
                      Assign exits from other providers or protocols to extend your exit pool beyond the primary provider.
                    </p>

                    <!-- ExitAssignmentPanel for cross-protocol assignments -->
                    <ExitAssignmentPanel
                      :interface-id="interfaceData.id"
                      :vpn-type="vpnType"
                      :agent-id="interfaceData.agent_id || ''"
                      :overlay-provider-interface-id="interfaceData.overlay_provider_interface_id || null"
                      @updated="loadInterface"
                    />
                  </div>
                </template>
              </div>

              <!-- Footer -->
              <div class="px-6 py-4 border-t border-border flex justify-end">
                <button
                  type="button"
                  class="rounded-md bg-surface-secondary px-4 py-2 text-sm font-medium text-text hover:bg-surface-tertiary transition-colors"
                  @click="$emit('close')"
                >
                  Close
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
import { ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionChild,
  TransitionRoot
} from '@headlessui/vue'
import {
  XMarkIcon,
  LinkIcon,
  GlobeAltIcon,
  ArrowTopRightOnSquareIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api.js'
import ExitAssignmentPanel from '@/components/overlay/ExitAssignmentPanel.vue'

const props = defineProps({
  isOpen: {
    type: Boolean,
    required: true
  },
  interfaceId: {
    type: Number,
    default: null
  },
  vpnType: {
    type: String,
    default: 'wireguard'
  }
})

const emit = defineEmits(['close', 'updated'])

const router = useRouter()

// State
const loading = ref(false)
const error = ref(null)
const interfaceData = ref(null)
const primaryProvider = ref(null)
const primaryProviderLoading = ref(false)

// Watch for modal open to load data
watch(() => props.isOpen, (newVal) => {
  if (newVal && props.interfaceId) {
    loadInterface()
  }
}, { immediate: true })

// Load interface data
const loadInterface = async () => {
  if (!props.interfaceId) return

  loading.value = true
  error.value = null

  try {
    // Determine API endpoint based on VPN type
    let endpoint
    if (props.vpnType === 'openvpn') {
      endpoint = `/api/v1/openvpn/interfaces/${props.interfaceId}`
    } else if (props.vpnType === 'ipsec') {
      endpoint = `/api/v1/ipsec/interfaces/${props.interfaceId}`
    } else {
      endpoint = `/api/v1/interfaces/${props.interfaceId}`
    }

    const response = await apiRequest(endpoint)
    interfaceData.value = response

    // Load primary provider if linked
    if (response.overlay_provider_interface_id) {
      loadPrimaryProvider()
    }
  } catch (err) {
    console.error('Failed to load interface:', err)
    error.value = err.message || 'Failed to load interface'
  } finally {
    loading.value = false
  }
}

// Load primary provider details.
// The provider's protocol is stored as `overlay_provider_vpn_type` on the
// CLIENT interface (not props.vpnType, which is the client's own type).
// Client and provider can be different protocols — e.g. an OpenVPN shield
// can have a WireGuard overlay provider — so routing the provider lookup
// by props.vpnType fetches from the wrong endpoint and yields 404.
const loadPrimaryProvider = async () => {
  if (!interfaceData.value?.overlay_provider_interface_id) {
    primaryProvider.value = null
    return
  }

  primaryProviderLoading.value = true
  try {
    const providerVpnType = interfaceData.value.overlay_provider_vpn_type || props.vpnType
    const providerId = interfaceData.value.overlay_provider_interface_id
    let providerEndpoint
    if (providerVpnType === 'openvpn') {
      providerEndpoint = `/api/v1/openvpn/interfaces/${providerId}`
    } else if (providerVpnType === 'ipsec') {
      providerEndpoint = `/api/v1/ipsec/interfaces/${providerId}`
    } else {
      // wireguard (or unknown) -> generic interfaces endpoint
      providerEndpoint = `/api/v1/interfaces/${providerId}`
    }
    const response = await apiRequest(providerEndpoint)
    primaryProvider.value = response
  } catch (err) {
    console.error('Failed to load primary provider:', err)
    primaryProvider.value = null
  } finally {
    primaryProviderLoading.value = false
  }
}

// Helper functions.
// The provider's protocol is reliably known from the client-side field
// `overlay_provider_vpn_type`. Do not derive it from primaryProvider's
// `interface_type` field — OpenVPN uses `interface_type` for "server" /
// "p2p" etc., WireGuard uses "overlay_providers" / "overlay_clients". The
// value is never literally "openvpn", so the old check always returned
// "WireGuard" for everything.
const getProviderVpnType = () => {
  return interfaceData.value?.overlay_provider_vpn_type || props.vpnType
}

const getProviderType = () => {
  if (!primaryProvider.value) return ''
  const t = getProviderVpnType()
  if (t === 'openvpn') return 'OpenVPN'
  if (t === 'ipsec') return 'IPSec'
  return 'WireGuard'
}

const getTotalExits = () => {
  if (!primaryProvider.value) return 0
  return primaryProvider.value.peer_count || primaryProvider.value.client_count || 0
}

const getConnectedExits = () => {
  if (!primaryProvider.value) return 0
  return primaryProvider.value.connected_peers || primaryProvider.value.connected_clients || 0
}

// Navigate to provider interface — route by the client's recorded
// overlay_provider_vpn_type, not primaryProvider.interface_type.
const navigateToProvider = () => {
  if (!primaryProvider.value?.id) return

  emit('close')

  const t = getProviderVpnType()
  if (t === 'openvpn') {
    router.push(`/vpn/openvpn/interfaces/${primaryProvider.value.id}`)
  } else if (t === 'ipsec') {
    router.push(`/vpn/ipsec/interfaces/${primaryProvider.value.id}`)
  } else {
    router.push(`/vpn/wireguard/interfaces/${primaryProvider.value.id}`)
  }
}
</script>

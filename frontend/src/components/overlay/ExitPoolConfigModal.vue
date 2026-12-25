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
            <DialogPanel class="dlg dlg--lg">
              <!-- Header -->
              <div class="dlg-head">
                <span class="gi">
                  <LinkIcon aria-hidden="true" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> EXIT POOL <span class="br">]</span></span>
                  <DialogTitle as="h2">Exit Pool Configuration</DialogTitle>
                  <p class="sub">{{ interfaceData?.interface_name || 'Loading...' }}</p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="$emit('close')">
                  <XMarkIcon aria-hidden="true" />
                </button>
              </div>

              <!-- Content -->
              <div class="dlg-body">
                <!-- Loading State -->
                <div v-if="loading" class="flex items-center justify-center py-12">
                  <div class="inline-block h-8 w-8 animate-spin rounded-full border-2 border-solid border-[var(--teal)] border-r-transparent"></div>
                </div>

                <!-- Error State -->
                <div v-else-if="error" class="text-center py-8">
                  <ExclamationTriangleIcon class="h-12 w-12 mx-auto mb-4" style="color:var(--warn-fg)" />
                  <p style="color:var(--warn-fg)">{{ error }}</p>
                  <button @click="loadInterface" class="mt-4 text-sm font-medium hover:underline" style="color:var(--teal)">
                    Try Again
                  </button>
                </div>

                <!-- Content -->
                <template v-else-if="interfaceData">
                  <!-- Primary Provider Section -->
                  <div class="rounded-[13px] border overflow-hidden" style="border-color:var(--line-2);background:var(--surface-2)">
                    <div class="px-5 py-4 flex items-center gap-3" style="border-bottom:1px solid var(--line)">
                      <span
                        class="inline-flex items-center justify-center rounded-[10px] flex-none"
                        style="width:38px;height:38px;background:rgba(0,205,171,.1);border:1px solid var(--line-teal);color:var(--teal)"
                      >
                        <GlobeAltIcon class="h-5 w-5" />
                      </span>
                      <div>
                        <h3 class="text-sm font-semibold" style="color:var(--fg)">Primary Provider</h3>
                        <p class="text-sm" style="color:var(--fg-2)">
                          All exits from this provider are automatically available
                        </p>
                      </div>
                    </div>

                    <div class="p-5">
                      <!-- Loading state -->
                      <div v-if="primaryProviderLoading" class="flex items-center justify-center py-4">
                        <div class="inline-block h-6 w-6 animate-spin rounded-full border-2 border-solid border-[var(--teal)] border-r-transparent"></div>
                      </div>

                      <!-- No provider linked -->
                      <div v-else-if="!interfaceData.overlay_provider_interface_id" class="text-center py-4">
                        <GlobeAltIcon class="h-10 w-10 mx-auto mb-2" style="color:var(--fg-4)" />
                        <p class="text-sm" style="color:var(--fg-2)">No primary provider configured</p>
                        <p class="text-xs mt-1" style="color:var(--fg-4)">
                          Link this client interface to a provider interface to access exits
                        </p>
                      </div>

                      <!-- Provider info -->
                      <div v-else-if="primaryProvider" class="space-y-4">
                        <div class="flex items-center justify-between gap-4">
                          <div class="flex items-center gap-4 min-w-0">
                            <div
                              class="w-12 h-12 rounded-[10px] flex items-center justify-center flex-none"
                              style="background:var(--teal)"
                            >
                              <GlobeAltIcon class="w-7 h-7" style="color:#04231d" />
                            </div>
                            <div class="min-w-0">
                              <div class="font-semibold text-base truncate" style="color:var(--fg)">{{ primaryProvider.interface_name }}</div>
                              <div class="flex items-center gap-3 text-sm" style="color:var(--fg-2)">
                                <span>{{ primaryProvider.agent_id }}</span>
                                <span style="color:var(--fg-4)">|</span>
                                <span>{{ getProviderType() }}</span>
                              </div>
                            </div>
                          </div>
                          <button
                            @click="navigateToProvider"
                            class="btn btn-ghost flex-none"
                          >
                            <ArrowTopRightOnSquareIcon class="h-4 w-4" />
                            View Provider
                          </button>
                        </div>

                        <!-- Provider stats -->
                        <div class="f3 pt-4" style="border-top:1px solid var(--line)">
                          <div class="text-center">
                            <div class="text-xl font-bold" style="color:var(--fg)">{{ getTotalExits() }}</div>
                            <div class="text-xs" style="color:var(--fg-2)">Total Exits</div>
                          </div>
                          <div class="text-center">
                            <div class="text-xl font-bold" style="color:var(--ok-fg)">{{ getConnectedExits() }}</div>
                            <div class="text-xs" style="color:var(--fg-2)">Connected</div>
                          </div>
                          <div class="text-center">
                            <div class="text-xl font-bold" style="color:var(--fg-4)">{{ getTotalExits() - getConnectedExits() }}</div>
                            <div class="text-xs" style="color:var(--fg-2)">Offline</div>
                          </div>
                        </div>

                        <!-- Routing policy -->
                        <div v-if="interfaceData.overlay_routing_policy" class="pt-4" style="border-top:1px solid var(--line)">
                          <div class="flex items-center justify-between">
                            <span class="text-sm" style="color:var(--fg-2)">Routing Policy</span>
                            <span class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium bg-info-50 text-info-700 dark:bg-info-900/20 dark:text-info-400">
                              {{ interfaceData.overlay_routing_policy }}
                            </span>
                          </div>
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- Cross-Protocol Additional Exits Section -->
                  <div class="space-y-3" style="margin-top:22px">
                    <div class="flex items-center gap-2">
                      <h3 class="text-sm font-medium" style="color:var(--fg-2)">Additional Cross-Protocol Exits</h3>
                      <div class="flex-1 h-px" style="background:var(--line)"></div>
                    </div>
                    <p class="text-xs" style="color:var(--fg-4)">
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
              <div class="dlg-foot dlg-foot--end">
                <button type="button" class="btn btn-ghost" @click="$emit('close')">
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
import { tr } from '@/i18n'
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
    error.value = err.message || tr('Failed to load interface')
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
  if (t === 'openvpn') return tr('OpenVPN')
  if (t === 'ipsec') return tr('IPSec')
  return tr('WireGuard')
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

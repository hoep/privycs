<template>
  <div>
    <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5" :title="helpText">
      {{ label }}
      <span v-if="required" class="text-error-500">*</span>
      <span v-else class="text-xs text-text-tertiary ml-1">(Optional)</span>
    </label>
    <div class="border border-[var(--line-2)] rounded-[10px] bg-[var(--surface-2)]">
      <!-- Selected Networks Display -->
      <div class="p-3 min-h-[60px]">
        <div v-if="selectedNetworks.length === 0" class="text-sm text-text-tertiary">
          No excluded networks configured - all traffic enters the VPN tunnel
        </div>
        <div v-else class="flex flex-wrap gap-2">
          <span
            v-for="network in selectedNetworks"
            :key="network.id || network.network_cidr"
            class="inline-flex items-center gap-1 px-2 py-1 text-xs font-medium bg-warning-100 dark:bg-warning-900/30 text-warning-800 dark:text-warning-300 rounded-md"
          >
            <ArrowUturnLeftIcon class="h-3 w-3" />
            <span>{{ network.network_name }}</span>
            <span class="text-warning-600 dark:text-warning-400 font-mono">{{ network.network_cidr }}</span>
            <button
              @click="removeNetwork(network)"
              class="ml-1 hover:text-error-600 dark:hover:text-error-400"
              type="button"
            >
              <XMarkIcon class="h-3 w-3" />
            </button>
          </span>
        </div>
      </div>

      <!-- Add Button -->
      <div class="border-t border-border p-2">
        <button
          @click="showSelector = !showSelector"
          type="button"
          class="text-sm text-[var(--teal)] hover:opacity-80 flex items-center gap-1"
        >
          <PlusIcon class="h-4 w-4" />
          <span>{{ showSelector ? 'Hide Excluded Networks' : 'Add Excluded Networks' }}</span>
        </button>
      </div>

      <!-- Network Picker -->
      <div v-if="showSelector" class="border-t border-border p-3 bg-[rgba(127,127,127,0.06)] max-h-64 overflow-y-auto">
        <div v-if="loading" class="text-center py-4">
          <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-[var(--teal)] mx-auto"></div>
        </div>
        <div v-else-if="availableNetworks.length === 0" class="text-sm text-text-tertiary text-center py-4">
          All networks selected or no networks defined
        </div>
        <div v-else class="space-y-1">
          <button
            v-for="network in availableNetworks"
            :key="network.id"
            @click="addNetwork(network)"
            type="button"
            class="w-full flex items-center justify-between p-2 rounded hover:bg-surface text-left transition-colors"
          >
            <div class="flex items-center gap-2">
              <ArrowUturnLeftIcon class="h-4 w-4 text-warning-500" />
              <div>
                <p class="text-sm font-medium text-text">{{ network.network_name }}</p>
                <p class="text-xs text-text-tertiary font-mono">{{ network.network_cidr }}</p>
              </div>
            </div>
            <PlusCircleIcon class="h-5 w-5 text-[var(--teal)]" />
          </button>
        </div>
      </div>
    </div>
    <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">{{ helpText }}</p>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, computed, watch, onMounted } from 'vue'
import { ArrowUturnLeftIcon, PlusIcon, PlusCircleIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api.js'

const props = defineProps({
  modelValue: {
    type: String,
    default: ''
  },
  label: {
    type: String,
    default: tr('Excluded Networks')
  },
  helpText: {
    type: String,
    default: tr('Networks routed via the client\'s local gateway, bypassing the VPN tunnel entirely. Traffic flow: Client -> local eth0 (never enters VPN). Required after push-reset in split-tunnel setups.')
  },
  required: {
    type: Boolean,
    default: false
  },
  vpnSubnet: {
    type: String,
    default: ''
  }
})

const emit = defineEmits(['update:modelValue'])

const loading = ref(false)
const allNetworks = ref([])
const selectedNetworks = ref([])
const showSelector = ref(false)

// Parse comma-separated CIDRs to network objects
function parseNetworksInput(input) {
  if (!input) return []

  const cidrs = input.split(',').map(c => c.trim()).filter(c => c)

  return cidrs.map(cidr => {
    const known = allNetworks.value.find(n => n.network_cidr === cidr)
    if (known) return known
    return { id: `custom-${cidr}`, network_name: 'Custom', network_cidr: cidr }
  })
}

// Convert network objects to comma-separated CIDR string
function networksToString(networks) {
  if (!networks || networks.length === 0) return ''
  return networks.map(n => n.network_cidr).join(', ')
}

// Available networks (not yet selected)
const availableNetworks = computed(() => {
  const selectedCidrs = selectedNetworks.value.map(n => n.network_cidr)
  return allNetworks.value.filter(n => !selectedCidrs.includes(n.network_cidr))
})

onMounted(async () => {
  await loadNetworks()
  selectedNetworks.value = parseNetworksInput(props.modelValue)
})

// Watch for external changes
watch(() => props.modelValue, (newVal) => {
  selectedNetworks.value = parseNetworksInput(newVal)
})

// Reload available networks when VPN subnet changes (filters update)
watch(() => props.vpnSubnet, () => {
  loadNetworks()
})

// Convert gateway CIDR (e.g., 10.100.121.254/24) to network CIDR (10.100.121.0/24)
function gatewayToNetworkCIDR(gatewayCidr) {
  if (!gatewayCidr) return ''
  const match = gatewayCidr.match(/^(\d+)\.(\d+)\.(\d+)\.(\d+)\/(\d+)$/)
  if (!match) return gatewayCidr
  const octets = [parseInt(match[1]), parseInt(match[2]), parseInt(match[3]), parseInt(match[4])]
  const prefix = parseInt(match[5])
  const mask = ~((1 << (32 - prefix)) - 1) >>> 0
  const ipInt = ((octets[0] << 24) + (octets[1] << 16) + (octets[2] << 8) + octets[3]) >>> 0
  const netInt = (ipInt & mask) >>> 0
  const a = (netInt >>> 24) & 0xFF
  const b = (netInt >>> 16) & 0xFF
  const c = (netInt >>> 8) & 0xFF
  const d = netInt & 0xFF
  return `${a}.${b}.${c}.${d}/${prefix}`
}

async function loadNetworks() {
  loading.value = true
  try {
    const data = await apiRequest('/api/v1/networks', { method: 'GET' })
    const networks = data.networks || []
    const vpnNet = gatewayToNetworkCIDR(props.vpnSubnet)
    // Filter out the client's own VPN tunnel subnet so users don't exclude
    // the very network they are about to tunnel through.
    //
    // IPv6 is intentionally NOT filtered anymore. Both backends handle IPv6
    // excluded networks, with different protocol-level semantics:
    //   WireGuard: calculateExcludedAllowedIPs splits by address family and
    //     subtracts IPv6 CIDRs from ::/0 in the AllowedIPs list — works on
    //     every WireGuard client, fully native.
    //   OpenVPN: agent emits push "route-ipv6 <cidr> net_gateway_ipv6" when
    //     the CIDR contains ':'. This keyword is from OpenVPN community
    //     ticket #1161 / patchwork 20211123083758 and is not yet in mainline
    //     2.6/2.7 (or OpenVPN3-based iOS/Android clients), so on most
    //     clients today the directive is skipped and the prefix falls back
    //     under the catch-all route-ipv6 ::/0 — i.e. through the tunnel
    //     (safe). On patched clients it bypasses the tunnel via the local
    //     v6 default gateway as intended.
    allNetworks.value = networks.filter(n => {
      if (vpnNet && n.network_cidr === vpnNet) return false
      return true
    })
  } catch (err) {
    console.error('Failed to load networks:', err)
    allNetworks.value = []
  } finally {
    loading.value = false
  }
}

function addNetwork(network) {
  selectedNetworks.value.push(network)
  emit('update:modelValue', networksToString(selectedNetworks.value))
}

function removeNetwork(network) {
  selectedNetworks.value = selectedNetworks.value.filter(
    n => n.network_cidr !== network.network_cidr
  )
  emit('update:modelValue', networksToString(selectedNetworks.value))
}
</script>

<template>
  <TransitionRoot as="template" :show="open">
    <Dialog as="div" class="relative z-[60]" @close="handleClose">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-overlay backdrop-blur-sm transition-opacity" />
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
            <DialogPanel class="relative transform rounded-2xl bg-surface border border-border text-left shadow-2xl transition-all sm:my-8 sm:w-full sm:max-w-2xl">
              <!-- Header -->
              <div class="px-6 py-4 border-b border-border">
                <div class="flex items-start justify-between">
                  <div>
                    <div style="font-family:var(--mono);font-size:10px;letter-spacing:.16em;text-transform:uppercase;color:var(--teal);margin-bottom:6px">[ NETWORK CALCULATOR ]</div>
                    <DialogTitle as="h3" class="text-lg font-semibold text-text">
                      {{ mode === 'openvpn' ? 'Generate Push Routes' : 'Generate Allowed IPs' }}
                    </DialogTitle>
                    <p class="mt-1 text-sm" style="color:var(--fg-3)">
                      {{ mode === 'openvpn'
                        ? 'Calculate OpenVPN push routes by excluding specific networks'
                        : 'Calculate Allowed IPs by excluding specific networks from base networks'
                      }}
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

              <div class="px-6 py-5 space-y-5">
                <!-- Quick Presets -->
                <div>
                  <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">Quick Presets</label>
                  <div class="flex flex-wrap gap-2">
                    <button
                      type="button"
                      @click="applyPreset('fullTunnel')"
                      class="inline-flex items-center rounded-[8px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3 py-1.5 text-xs font-medium text-[var(--fg-2)] hover:border-[var(--line-teal)] hover:text-[var(--teal)] transition-colors"
                    >
                      Full Tunnel
                    </button>
                    <button
                      type="button"
                      @click="applyPreset('splitTunnelExcludeLocal')"
                      class="inline-flex items-center rounded-[8px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3 py-1.5 text-xs font-medium text-[var(--fg-2)] hover:border-[var(--line-teal)] hover:text-[var(--teal)] transition-colors"
                    >
                      Split Tunnel (Exclude Local)
                    </button>
                    <button
                      type="button"
                      @click="applyPreset('splitTunnelComprehensive')"
                      class="inline-flex items-center rounded-[8px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3 py-1.5 text-xs font-medium text-[var(--fg-2)] hover:border-[var(--line-teal)] hover:text-[var(--teal)] transition-colors"
                    >
                      Comprehensive Exclusion
                    </button>
                    <button
                      type="button"
                      @click="applyPreset('serverOnly')"
                      class="inline-flex items-center rounded-[8px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3 py-1.5 text-xs font-medium text-[var(--fg-2)] hover:border-[var(--line-teal)] hover:text-[var(--teal)] transition-colors"
                    >
                      Server Network Only
                    </button>
                  </div>
                </div>

                <!-- Allowed IPs (Base) -->
                <div>
                  <label for="allowedIPs" class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                    {{ mode === 'openvpn' ? 'Base Routes (Networks to Route)' : 'Allowed IPs (Base Networks)' }}
                  </label>
                  <textarea
                    id="allowedIPs"
                    v-model="allowedIPs"
                    rows="2"
                    class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm font-mono text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                    :placeholder="mode === 'openvpn' ? '0.0.0.0/0' : '0.0.0.0/0, ::/0'"
                  ></textarea>
                  <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">
                    {{ mode === 'openvpn'
                      ? 'Networks to route through VPN (e.g., 0.0.0.0/0 for all traffic, IPv4 only for OpenVPN)'
                      : 'Networks to include (e.g., 0.0.0.0/0 for all IPv4, ::/0 for all IPv6)'
                    }}
                  </p>
                </div>

                <!-- Excluded IPs -->
                <div>
                  <div class="flex items-center justify-between mb-1.5">
                    <label for="excludedIPs" class="block text-[12.5px] font-medium text-[var(--fg-2)]">
                      Excluded IPs (Networks to Exclude)
                    </label>
                    <div class="relative">
                      <button
                        type="button"
                        @click="showExclusionMenu = !showExclusionMenu"
                        class="inline-flex items-center gap-1 text-xs font-medium text-[var(--teal)] hover:opacity-80"
                      >
                        <PlusIcon class="h-4 w-4" />
                        Add Common Exclusion
                      </button>
                      <div
                        v-if="showExclusionMenu"
                        class="absolute right-0 z-[9999] mt-2 w-56 origin-top-right rounded-[10px] bg-surface border border-border shadow-lg focus:outline-none"
                      >
                        <div class="py-1">
                          <div class="px-3 py-1 text-[11px] font-semibold text-[var(--fg-4)] uppercase">Dual-Stack</div>
                          <button type="button" @click="addExclusionAndClose('privateNetworks')" class="block w-full px-4 py-2 text-left text-sm text-text hover:bg-[rgba(0,205,171,0.08)]">Private Networks (RFC1918 + ULA)</button>
                          <button type="button" @click="addExclusionAndClose('allLocal')" class="block w-full px-4 py-2 text-left text-sm text-text hover:bg-[rgba(0,205,171,0.08)]">All Local Networks</button>
                          <button type="button" @click="addExclusionAndClose('loopback')" class="block w-full px-4 py-2 text-left text-sm text-text hover:bg-[rgba(0,205,171,0.08)]">Loopback</button>
                          <button type="button" @click="addExclusionAndClose('linkLocal')" class="block w-full px-4 py-2 text-left text-sm text-text hover:bg-[rgba(0,205,171,0.08)]">Link-Local</button>
                          <button type="button" @click="addExclusionAndClose('multicast')" class="block w-full px-4 py-2 text-left text-sm text-text hover:bg-[rgba(0,205,171,0.08)]">Multicast</button>
                          <div class="border-t border-border my-1"></div>
                          <div class="px-3 py-1 text-[11px] font-semibold text-[var(--fg-4)] uppercase">IPv4 Only</div>
                          <button type="button" @click="addExclusionAndClose('privateNetworksIPv4')" class="block w-full px-4 py-2 text-left text-sm text-text hover:bg-[rgba(0,205,171,0.08)]">Private Networks (RFC1918)</button>
                          <button type="button" @click="addExclusionAndClose('allLocalIPv4')" class="block w-full px-4 py-2 text-left text-sm text-text hover:bg-[rgba(0,205,171,0.08)]">All Local (IPv4)</button>
                          <div class="border-t border-border my-1"></div>
                          <div class="px-3 py-1 text-[11px] font-semibold text-[var(--fg-4)] uppercase">IPv6 Only</div>
                          <button type="button" @click="addExclusionAndClose('privateNetworksIPv6')" class="block w-full px-4 py-2 text-left text-sm text-text hover:bg-[rgba(0,205,171,0.08)]">ULA (fc00::/7)</button>
                          <button type="button" @click="addExclusionAndClose('allLocalIPv6')" class="block w-full px-4 py-2 text-left text-sm text-text hover:bg-[rgba(0,205,171,0.08)]">All Local (IPv6)</button>
                          <button type="button" @click="addExclusionAndClose('comprehensiveIPv6')" class="block w-full px-4 py-2 text-left text-sm text-text hover:bg-[rgba(0,205,171,0.08)]">All Special-Use (IPv6)</button>
                        </div>
                      </div>
                    </div>
                  </div>
                  <textarea
                    id="excludedIPs"
                    v-model="excludedIPs"
                    rows="3"
                    class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm font-mono text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                    placeholder="10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16"
                  ></textarea>
                  <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">
                    Networks to exclude from allowed IPs (e.g., local networks for split tunneling)
                  </p>

                  <!-- Defined Networks Selector -->
                  <div v-if="definedNetworks.length > 0" class="mt-3">
                    <span class="text-[11.5px] font-medium text-[var(--fg-3)] flex items-center gap-1 mb-1.5">
                      <GlobeAltIcon class="h-3.5 w-3.5" />
                      Add from Defined Networks
                    </span>
                    <div class="flex flex-wrap gap-1.5">
                      <button
                        v-for="net in definedNetworks"
                        :key="net.id"
                        type="button"
                        @click="toggleDefinedNetwork(net)"
                        :class="[
                          'inline-flex items-center gap-1 px-2 py-1 rounded-[8px] text-xs font-mono transition-colors',
                          selectedDefinedNetworks.includes(net.network_cidr)
                            ? 'bg-[rgba(0,205,171,0.12)] text-[var(--teal)] ring-1 ring-[rgba(0,205,171,0.3)]'
                            : 'bg-[var(--surface-2)] text-[var(--fg-3)] ring-1 ring-[var(--line-2)] hover:ring-[var(--line-teal)] hover:text-text'
                        ]"
                        :title="net.network_name"
                      >
                        <span class="text-[var(--fg-4)] text-[10px] max-w-[60px] truncate">{{ net.network_name }}</span>
                        <span>{{ net.network_cidr }}</span>
                      </button>
                    </div>
                  </div>
                </div>

                <!-- Calculate Button -->
                <div class="flex justify-center">
                  <button
                    type="button"
                    @click="calculate"
                    class="btn btn-primary btn-sm inline-flex items-center gap-2"
                  >
                    <CalculatorIcon class="h-5 w-5" />
                    Calculate
                  </button>
                </div>

                <!-- Error Message -->
                <div v-if="error" class="rounded-[10px] border border-[rgba(220,38,38,0.3)] bg-[rgba(220,38,38,0.08)] p-4">
                  <div class="flex">
                    <ExclamationCircleIcon class="h-5 w-5 text-[var(--danger-fg)]" aria-hidden="true" />
                    <div class="ml-3">
                      <p class="text-sm text-[var(--danger-fg)]">{{ error }}</p>
                    </div>
                  </div>
                </div>

                <!-- Result -->
                <div v-if="result" class="rounded-[10px] border border-[var(--line-teal)] bg-[rgba(0,205,171,0.06)] p-4">
                  <div class="flex items-start justify-between">
                    <div class="flex-1">
                      <div class="flex items-center justify-between mb-2">
                        <div class="flex items-center gap-2">
                          <CheckCircleIcon class="h-5 w-5 text-[var(--ok-fg)]" />
                          <h4 class="text-sm font-semibold text-text">
                            {{ mode === 'openvpn' ? 'Calculated Push Routes' : 'Calculated Allowed IPs' }}
                          </h4>
                          <span class="inline-flex items-center rounded-full bg-[rgba(0,205,171,0.16)] px-2 py-0.5 text-xs font-medium text-[var(--teal)]">
                            {{ networkCount }} {{ mode === 'openvpn' ? 'routes' : 'networks' }}
                          </span>
                        </div>
                        <button
                          type="button"
                          @click="copyResult"
                          class="inline-flex items-center gap-1 rounded-[8px] bg-[rgba(0,205,171,0.16)] px-2 py-1 text-xs font-semibold text-[var(--teal)] hover:bg-[rgba(0,205,171,0.24)] transition-colors"
                        >
                          <ClipboardDocumentIcon class="h-4 w-4" />
                          {{ copySuccess ? 'Copied!' : 'Copy' }}
                        </button>
                      </div>
                      <!-- OpenVPN mode hint -->
                      <p v-if="mode === 'openvpn'" class="text-xs text-[var(--fg-4)] mb-2">
                        Format: route &lt;network&gt; &lt;netmask&gt; (ready for OpenVPN config)
                      </p>
                      <textarea
                        :value="result"
                        readonly
                        :rows="mode === 'openvpn' ? 6 : 4"
                        class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm font-mono text-text resize-none focus:outline-none"
                      ></textarea>
                    </div>

                    <!-- Excluded Networks (net_gateway) - shown in OpenVPN mode when exclusions are configured -->
                    <div v-if="mode === 'openvpn' && excludedIPs.trim() && result" class="mt-4">
                      <div class="flex items-center justify-between mb-2">
                        <h4 class="text-sm font-medium text-text">
                          Excluded Networks (net_gateway)
                        </h4>
                        <span class="text-xs text-[var(--fg-4)]">
                          {{ excludedIPs.split(',').filter(s => s.trim()).length }} networks bypass VPN
                        </span>
                      </div>
                      <p class="text-xs text-[var(--warn-fg)] mb-2">
                        These networks will be routed via the client's local gateway, bypassing the VPN tunnel.
                      </p>
                      <textarea
                        :value="excludedIPs.split(',').map(s => s.trim()).filter(s => s).join('\n')"
                        readonly
                        rows="3"
                        class="w-full rounded-[10px] border border-[rgba(245,158,11,0.3)] bg-[rgba(245,158,11,0.08)] px-3.5 py-2.5 text-sm font-mono text-[var(--warn-fg)] resize-none focus:outline-none"
                      ></textarea>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Action Buttons -->
              <div class="px-6 py-4 border-t border-border flex justify-end gap-3">
                <button
                  type="button"
                  @click="handleClose"
                  class="btn btn-ghost btn-sm"
                >
                  Cancel
                </button>
                <button
                  type="button"
                  @click="applyResult"
                  :disabled="!result"
                  class="btn btn-primary btn-sm inline-flex items-center gap-2"
                  :style="!result ? 'opacity:0.5;cursor:not-allowed' : ''"
                >
                  <ArrowDownTrayIcon class="h-4 w-4" />
                  {{ mode === 'openvpn' ? 'Apply Push Routes' : 'Apply to Allowed IPs' }}
                </button>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup lang="ts">
import { ref, watch, onMounted } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import { ExclamationCircleIcon, CheckCircleIcon, PlusIcon, ArrowDownTrayIcon, ClipboardDocumentIcon, GlobeAltIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import { CalculatorIcon } from '@heroicons/vue/24/solid'
import {
  calculateAllowedIPs,
  calculateOpenVPNPushRoutes,
  COMMON_EXCLUSIONS,
  DEFAULT_ALLOWED
} from '@/utils/ipSubnetCalculator'

interface Props {
  open: boolean
  initialAllowedIPs?: string
  tunnelType?: 'full' | 'split'
  serverNetwork?: string
  /** Mode: 'wireguard' for AllowedIPs (CIDR), 'openvpn' for push routes (route X.X.X.X Y.Y.Y.Y) */
  mode?: 'wireguard' | 'openvpn'
}

const props = withDefaults(defineProps<Props>(), {
  initialAllowedIPs: '',
  tunnelType: 'full',
  serverNetwork: '',
  mode: 'wireguard'
})

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'apply', value: string): void
  (e: 'apply-excluded', value: string): void
}>()

// State
const allowedIPs = ref('')
const excludedIPs = ref('')
const result = ref('')
const cidrResult = ref('') // CIDR format for storage (used in OpenVPN mode)
const error = ref('')
const networkCount = ref(0)
const showExclusionMenu = ref(false)
const copySuccess = ref(false)

// Defined networks from /api/v1/networks
const definedNetworks = ref<Array<{id: number, network_name: string, network_cidr: string}>>([])
const selectedDefinedNetworks = ref<string[]>([])

onMounted(async () => {
  try {
    const data = await apiRequest('/api/v1/networks', { method: 'GET' })
    definedNetworks.value = (data.networks || []).filter((n: any) => n.network_cidr)
  } catch (err) {
    console.error('Failed to load defined networks:', err)
  }
})

const toggleDefinedNetwork = (net: {network_cidr: string}) => {
  const idx = selectedDefinedNetworks.value.indexOf(net.network_cidr)
  if (idx >= 0) {
    selectedDefinedNetworks.value.splice(idx, 1)
    const cidrs = excludedIPs.value.split(',').map(s => s.trim()).filter(s => s && s !== net.network_cidr)
    excludedIPs.value = cidrs.join(', ')
  } else {
    selectedDefinedNetworks.value.push(net.network_cidr)
    if (excludedIPs.value.trim()) {
      const existing = excludedIPs.value.split(',').map(s => s.trim())
      if (!existing.includes(net.network_cidr)) {
        excludedIPs.value = [...existing, net.network_cidr].join(', ')
      }
    } else {
      excludedIPs.value = net.network_cidr
    }
  }
}

// Watch for modal open to initialize values
watch(() => props.open, (isOpen) => {
  if (isOpen) {
    // Initialize based on tunnel type and mode
    const defaultAllowed = props.mode === 'openvpn'
      ? DEFAULT_ALLOWED.fullTunnelIPv4Only  // OpenVPN: IPv4 only
      : DEFAULT_ALLOWED.fullTunnel           // WireGuard: IPv4 + IPv6

    if (props.tunnelType === 'full') {
      allowedIPs.value = props.initialAllowedIPs || defaultAllowed
      excludedIPs.value = ''
    } else {
      // Split tunnel - use server network if provided
      allowedIPs.value = props.serverNetwork || props.initialAllowedIPs || ''
      excludedIPs.value = ''
    }
    result.value = ''
    cidrResult.value = ''
    error.value = ''
    showExclusionMenu.value = false
    selectedDefinedNetworks.value = []
  }
}, { immediate: true })

// Apply preset configurations
const applyPreset = (preset: string) => {
  // Use IPv4 only default for OpenVPN mode
  const defaultFull = props.mode === 'openvpn'
    ? DEFAULT_ALLOWED.fullTunnelIPv4Only
    : DEFAULT_ALLOWED.fullTunnel

  switch (preset) {
    case 'fullTunnel':
      allowedIPs.value = defaultFull
      excludedIPs.value = ''
      break
    case 'splitTunnelExcludeLocal':
      allowedIPs.value = defaultFull
      excludedIPs.value = COMMON_EXCLUSIONS.allLocal
      break
    case 'splitTunnelComprehensive':
      allowedIPs.value = defaultFull
      excludedIPs.value = COMMON_EXCLUSIONS.comprehensive
      break
    case 'serverOnly':
      // For server-only, use the server network if provided, otherwise show placeholder
      allowedIPs.value = props.serverNetwork || '10.0.0.0/24'
      excludedIPs.value = ''
      break
  }
  // Auto-calculate after preset
  calculate()
}

// Add a common exclusion to the existing exclusions
const addExclusion = (exclusionKey: keyof typeof COMMON_EXCLUSIONS) => {
  const exclusion = COMMON_EXCLUSIONS[exclusionKey]
  if (excludedIPs.value) {
    // Check if already contains this exclusion
    const existing = excludedIPs.value.split(',').map(s => s.trim())
    const toAdd = exclusion.split(',').map(s => s.trim())
    const unique = toAdd.filter(ip => !existing.includes(ip))
    if (unique.length > 0) {
      excludedIPs.value = [...existing, ...unique].join(', ')
    }
  } else {
    excludedIPs.value = exclusion
  }
}

// Add exclusion and close menu
const addExclusionAndClose = (exclusionKey: keyof typeof COMMON_EXCLUSIONS) => {
  addExclusion(exclusionKey)
  showExclusionMenu.value = false
}

// Calculate the allowed IPs or push routes based on mode
const calculate = () => {
  error.value = ''
  result.value = ''
  cidrResult.value = ''
  networkCount.value = 0

  if (!allowedIPs.value.trim()) {
    error.value = props.mode === 'openvpn' ? 'Please enter base routes' : 'Please enter allowed IPs'
    return
  }

  if (props.mode === 'openvpn') {
    // OpenVPN mode: generate push routes
    const calcResult = calculateOpenVPNPushRoutes(allowedIPs.value, excludedIPs.value)

    if (calcResult.error) {
      error.value = calcResult.error
      return
    }

    if (calcResult.pushRoutes.length === 0) {
      error.value = 'No IPv4 routes calculated (OpenVPN push routes only support IPv4)'
      return
    }

    // Display OpenVPN format for preview (user sees what will be pushed)
    result.value = calcResult.pushRoutes.join('\n')
    // Store CIDR format for backend storage (agent will convert to OpenVPN format)
    cidrResult.value = calcResult.cidrRoutes.join(',')
    networkCount.value = calcResult.pushRoutes.length
  } else {
    // WireGuard mode: generate CIDR allowed IPs
    const calcResult = calculateAllowedIPs(allowedIPs.value, excludedIPs.value)

    if (calcResult.error) {
      error.value = calcResult.error
      return
    }

    result.value = calcResult.result
    networkCount.value = calcResult.networks.length
  }
}

// Apply the result to the parent modal
const applyResult = () => {
  if (result.value) {
    // For OpenVPN mode, emit CIDR format (backend/agent will convert)
    // For WireGuard mode, emit the result as-is (already CIDR)
    const valueToEmit = props.mode === 'openvpn' ? cidrResult.value : result.value
    emit('apply', valueToEmit)

    // For OpenVPN mode, also emit excluded networks as net_gateway routes
    if (props.mode === 'openvpn' && excludedIPs.value.trim()) {
      emit('apply-excluded', excludedIPs.value.trim())
    }
  }
}

// Copy result to clipboard
const copyResult = async () => {
  if (!result.value) return

  try {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(result.value)
    } else {
      // Fallback for HTTP (non-secure context)
      const textArea = document.createElement('textarea')
      textArea.value = result.value
      textArea.style.position = 'fixed'
      textArea.style.left = '-999999px'
      document.body.appendChild(textArea)
      textArea.focus()
      textArea.select()
      document.execCommand('copy')
      textArea.remove()
    }
    copySuccess.value = true
    setTimeout(() => {
      copySuccess.value = false
    }, 2000)
  } catch (err) {
    console.error('Failed to copy:', err)
  }
}

// Handle close - emit close event
const handleClose = () => {
  emit('close')
}
</script>

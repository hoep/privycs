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
            <DialogPanel
              ref="dialogPanelRef"
              class="modal relative transform px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-2xl sm:p-6"
            >
              <div>
                <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-primary-500/10">
                  <CalculatorIcon class="h-6 w-6 text-primary-600" aria-hidden="true" />
                </div>
                <div class="mt-3 text-center sm:mt-5">
                  <DialogTitle as="h3" class="text-base font-semibold leading-6 text-text">
                    {{ mode === 'openvpn' ? 'Generate Push Routes' : 'Generate Allowed IPs' }}
                  </DialogTitle>
                  <div class="mt-2">
                    <p class="text-sm text-text-secondary">
                      {{ mode === 'openvpn'
                        ? 'Calculate OpenVPN push routes by excluding specific networks'
                        : 'Calculate Allowed IPs by excluding specific networks from base networks'
                      }}
                    </p>
                  </div>
                </div>
              </div>

              <div class="mt-5 sm:mt-6 space-y-5">
                <!-- Quick Presets -->
                <div>
                  <label class="block text-sm font-medium text-text mb-2">Quick Presets</label>
                  <div class="flex flex-wrap gap-2">
                    <button
                      type="button"
                      @click="applyPreset('fullTunnel')"
                      class="inline-flex items-center rounded-md bg-primary-50 dark:bg-primary-900/30 px-3 py-1.5 text-xs font-medium text-primary-700 dark:text-primary-300 ring-1 ring-inset ring-primary-600/20 hover:bg-primary-100 dark:hover:bg-primary-900/50 transition-colors"
                    >
                      Full Tunnel
                    </button>
                    <button
                      type="button"
                      @click="applyPreset('splitTunnelExcludeLocal')"
                      class="inline-flex items-center rounded-md bg-primary-50 dark:bg-primary-900/30 px-3 py-1.5 text-xs font-medium text-success-700 dark:text-success-300 ring-1 ring-inset ring-success-600/20 hover:bg-success-100 dark:hover:bg-success-900/50 transition-colors"
                    >
                      Split Tunnel (Exclude Local)
                    </button>
                    <button
                      type="button"
                      @click="applyPreset('splitTunnelComprehensive')"
                      class="inline-flex items-center rounded-md bg-warning-50 dark:bg-warning-900/30 px-3 py-1.5 text-xs font-medium text-warning-700 dark:text-warning-300 ring-1 ring-inset ring-warning-600/20 hover:bg-warning-100 dark:hover:bg-warning-900/50 transition-colors"
                    >
                      Comprehensive Exclusion
                    </button>
                    <button
                      type="button"
                      @click="applyPreset('serverOnly')"
                      class="inline-flex items-center rounded-md bg-primary-50 dark:bg-primary-900/30 px-3 py-1.5 text-xs font-medium text-secondary-700 dark:text-secondary-300 ring-1 ring-inset ring-secondary-600/20 hover:bg-secondary-100 dark:hover:bg-secondary-900/50 transition-colors"
                    >
                      Server Network Only
                    </button>
                  </div>
                </div>

                <!-- Allowed IPs (Base) -->
                <div>
                  <label for="allowedIPs" class="block text-sm font-medium text-text">
                    {{ mode === 'openvpn' ? 'Base Routes (Networks to Route)' : 'Allowed IPs (Base Networks)' }}
                  </label>
                  <div class="mt-1">
                    <textarea
                      id="allowedIPs"
                      v-model="allowedIPs"
                      rows="2"
                      class="block w-full rounded-md border border-border px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm font-mono bg-surface focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                      :placeholder="mode === 'openvpn' ? '0.0.0.0/0' : '0.0.0.0/0, ::/0'"
                    ></textarea>
                  </div>
                  <p class="mt-1 text-xs text-text-tertiary">
                    {{ mode === 'openvpn'
                      ? 'Networks to route through VPN (e.g., 0.0.0.0/0 for all traffic, IPv4 only for OpenVPN)'
                      : 'Networks to include (e.g., 0.0.0.0/0 for all IPv4, ::/0 for all IPv6)'
                    }}
                  </p>
                </div>

                <!-- Excluded IPs -->
                <div>
                  <div class="flex items-center justify-between mb-1">
                    <label for="excludedIPs" class="block text-sm font-medium text-text">
                      Excluded IPs (Networks to Exclude)
                    </label>
                    <div class="relative">
                      <button
                        type="button"
                        @click="showExclusionMenu = !showExclusionMenu"
                        class="inline-flex items-center gap-1 text-xs text-primary-600 hover:text-primary-500"
                      >
                        <PlusIcon class="h-4 w-4" />
                        Add Common Exclusion
                      </button>
                      <div
                        v-if="showExclusionMenu"
                        class="absolute right-0 z-[9999] mt-2 w-56 origin-top-right rounded-md bg-surface shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none"
                      >
                        <div class="py-1">
                          <div class="px-3 py-1 text-xs font-semibold text-text-tertiary uppercase">Dual-Stack</div>
                          <button
                            type="button"
                            @click="addExclusionAndClose('privateNetworks')"
                            class="block w-full px-4 py-2 text-left text-sm text-text hover:bg-surface-secondary"
                          >
                            Private Networks (RFC1918 + ULA)
                          </button>
                          <button
                            type="button"
                            @click="addExclusionAndClose('allLocal')"
                            class="block w-full px-4 py-2 text-left text-sm text-text hover:bg-surface-secondary"
                          >
                            All Local Networks
                          </button>
                          <button
                            type="button"
                            @click="addExclusionAndClose('loopback')"
                            class="block w-full px-4 py-2 text-left text-sm text-text hover:bg-surface-secondary"
                          >
                            Loopback
                          </button>
                          <button
                            type="button"
                            @click="addExclusionAndClose('linkLocal')"
                            class="block w-full px-4 py-2 text-left text-sm text-text hover:bg-surface-secondary"
                          >
                            Link-Local
                          </button>
                          <button
                            type="button"
                            @click="addExclusionAndClose('multicast')"
                            class="block w-full px-4 py-2 text-left text-sm text-text hover:bg-surface-secondary"
                          >
                            Multicast
                          </button>
                          <div class="border-t border-border my-1"></div>
                          <div class="px-3 py-1 text-xs font-semibold text-text-tertiary uppercase">IPv4 Only</div>
                          <button
                            type="button"
                            @click="addExclusionAndClose('privateNetworksIPv4')"
                            class="block w-full px-4 py-2 text-left text-sm text-text hover:bg-surface-secondary"
                          >
                            Private Networks (RFC1918)
                          </button>
                          <button
                            type="button"
                            @click="addExclusionAndClose('allLocalIPv4')"
                            class="block w-full px-4 py-2 text-left text-sm text-text hover:bg-surface-secondary"
                          >
                            All Local (IPv4)
                          </button>
                          <div class="border-t border-border my-1"></div>
                          <div class="px-3 py-1 text-xs font-semibold text-text-tertiary uppercase">IPv6 Only</div>
                          <button
                            type="button"
                            @click="addExclusionAndClose('privateNetworksIPv6')"
                            class="block w-full px-4 py-2 text-left text-sm text-text hover:bg-surface-secondary"
                          >
                            ULA (fc00::/7)
                          </button>
                          <button
                            type="button"
                            @click="addExclusionAndClose('allLocalIPv6')"
                            class="block w-full px-4 py-2 text-left text-sm text-text hover:bg-surface-secondary"
                          >
                            All Local (IPv6)
                          </button>
                          <button
                            type="button"
                            @click="addExclusionAndClose('comprehensiveIPv6')"
                            class="block w-full px-4 py-2 text-left text-sm text-text hover:bg-surface-secondary"
                          >
                            All Special-Use (IPv6)
                          </button>
                        </div>
                      </div>
                    </div>
                  </div>
                  <div class="mt-1">
                    <textarea
                      id="excludedIPs"
                      v-model="excludedIPs"
                      rows="3"
                      class="block w-full rounded-md border border-border px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm font-mono bg-surface focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                      placeholder="10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16"
                    ></textarea>
                  </div>
                  <p class="mt-1 text-xs text-text-tertiary">
                    Networks to exclude from allowed IPs (e.g., local networks for split tunneling)
                  </p>

                  <!-- Defined Networks Selector -->
                  <div v-if="definedNetworks.length > 0" class="mt-2">
                    <span class="text-xs font-medium text-text-secondary flex items-center gap-1 mb-1.5">
                      <GlobeAltIcon class="h-3.5 w-3.5" />
                      Add from Defined Networks
                    </span>
                    <!-- Defensive event isolation: container catches mousedown/
                         pointerdown/click before they bubble to the parent
                         Dialog's outside-click detection. v0.8.1.161 attempt
                         used only @click.stop on the buttons but the parent
                         WireGuard "Add From Template" Dialog still closed when
                         a defined-network was clicked (Issues #5 + #7).
                         Hypothesis: HeadlessUI's outside-click logic uses
                         pointerdown not click, so .stop on @click is too late
                         — the parent dialog's close fires before Vue's click
                         modifier can run. Stopping at the container level for
                         BOTH pointerdown AND mousedown blocks every relevant
                         pointer event, regardless of which one HeadlessUI
                         listens for in this version. -->
                    <div
                      class="flex flex-wrap gap-1.5"
                      @pointerdown.stop
                      @mousedown.stop
                      @click.stop
                    >
                      <button
                        v-for="net in definedNetworks"
                        :key="net.id"
                        type="button"
                        @click.stop="toggleDefinedNetwork(net)"
                        @mousedown.stop
                        @pointerdown.stop
                        :class="[
                          'inline-flex items-center gap-1 px-2 py-1 rounded text-xs font-mono transition-colors',
                          selectedDefinedNetworks.includes(net.network_cidr)
                            ? 'bg-primary-100 dark:bg-primary-900/40 text-primary-800 dark:text-primary-200 ring-1 ring-primary-500/30'
                            : 'bg-surface text-text-secondary ring-1 ring-border hover:ring-primary-400 hover:text-text'
                        ]"
                        :title="net.network_name"
                      >
                        <span class="text-text-tertiary text-[10px] max-w-[60px] truncate">{{ net.network_name }}</span>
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
                    class="inline-flex items-center gap-2 rounded-md bg-primary-600 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600 transition-colors"
                  >
                    <CalculatorIcon class="h-5 w-5" />
                    Calculate
                  </button>
                </div>

                <!-- Error Message -->
                <div v-if="error" class="rounded-md bg-primary-50 dark:bg-primary-900/20 p-4">
                  <div class="flex">
                    <ExclamationCircleIcon class="h-5 w-5 text-error-400" aria-hidden="true" />
                    <div class="ml-3">
                      <p class="text-sm text-error-700 dark:text-error-200">{{ error }}</p>
                    </div>
                  </div>
                </div>

                <!-- Result -->
                <div v-if="result" class="rounded-lg bg-primary-50 dark:bg-primary-900/20 p-4 border border-primary-200 dark:border-primary-800">
                  <div class="flex items-start justify-between">
                    <div class="flex-1">
                      <div class="flex items-center justify-between mb-2">
                        <div class="flex items-center gap-2">
                          <CheckCircleIcon class="h-5 w-5 text-success-500" />
                          <h4 class="text-sm font-semibold text-primary-800 dark:text-primary-200">
                            {{ mode === 'openvpn' ? 'Calculated Push Routes' : 'Calculated Allowed IPs' }}
                          </h4>
                          <span class="inline-flex items-center rounded-full bg-success-100 dark:bg-success-800 px-2 py-0.5 text-xs font-medium text-success-700 dark:text-success-200">
                            {{ networkCount }} {{ mode === 'openvpn' ? 'routes' : 'networks' }}
                          </span>
                        </div>
                        <button
                          type="button"
                          @click="copyResult"
                          class="inline-flex items-center gap-1 rounded-md bg-success-600 px-2 py-1 text-xs font-semibold text-white shadow-sm hover:bg-success-500 transition-colors"
                        >
                          <ClipboardDocumentIcon class="h-4 w-4" />
                          {{ copySuccess ? 'Copied!' : 'Copy' }}
                        </button>
                      </div>
                      <!-- OpenVPN mode hint -->
                      <p v-if="mode === 'openvpn'" class="text-xs text-primary-600 dark:text-primary-400 mb-2">
                        Format: route &lt;network&gt; &lt;netmask&gt; (ready for OpenVPN config)
                      </p>
                      <div class="mt-2">
                        <textarea
                          :value="result"
                          readonly
                          :rows="mode === 'openvpn' ? 6 : 4"
                          class="block w-full rounded-md px-3 py-2 text-success-900 dark:text-success-100 shadow-sm sm:text-sm font-mono bg-success-100 dark:bg-success-900/40 border-success-300 dark:border-success-700 resize-none"
                        ></textarea>
                      </div>
                    </div>

                    <!-- Excluded Networks (net_gateway) - shown in OpenVPN mode when exclusions are configured -->
                    <div v-if="mode === 'openvpn' && excludedIPs.trim() && result" class="mt-4">
                      <div class="flex items-center justify-between mb-2">
                        <h4 class="text-sm font-medium text-text">
                          Excluded Networks (net_gateway)
                        </h4>
                        <span class="text-xs text-text-tertiary">
                          {{ excludedIPs.split(',').filter(s => s.trim()).length }} networks bypass VPN
                        </span>
                      </div>
                      <p class="text-xs text-warning-600 dark:text-warning-400 mb-2">
                        These networks will be routed via the client's local gateway, bypassing the VPN tunnel.
                      </p>
                      <textarea
                        :value="excludedIPs.split(',').map(s => s.trim()).filter(s => s).join('\n')"
                        readonly
                        rows="3"
                        class="block w-full rounded-md px-3 py-2 text-warning-900 dark:text-warning-100 shadow-sm sm:text-sm font-mono bg-warning-100 dark:bg-warning-900/40 border-warning-300 dark:border-warning-700 resize-none"
                      ></textarea>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Action Buttons -->
              <div class="mt-6 flex justify-end gap-3">
                <button
                  type="button"
                  @click="handleClose"
                  class="rounded-md bg-surface px-4 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-secondary"
                >
                  Cancel
                </button>
                <button
                  type="button"
                  @click="applyResult"
                  :disabled="!result"
                  class="inline-flex items-center gap-2 rounded-md bg-primary-600 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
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
import { ref, watch, onMounted, onUnmounted } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import { ExclamationCircleIcon, CheckCircleIcon, PlusIcon, ArrowDownTrayIcon, ClipboardDocumentIcon, GlobeAltIcon } from '@heroicons/vue/24/outline'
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

// === Outer-Dialog isolation ===
// Why this exists: HeadlessUI v1.7's nested-Dialog stack only activates
// when the inner Dialog is rendered as a CHILD (in Vue's component tree)
// of the outer Dialog. AllowedIpsGeneratorModal is rendered as a SIBLING
// of the parent template-modal in 9 different parents — so HeadlessUI's
// inject(DialogContext) returns null for the inner, the stack never
// registers, and the outer's outside-click (a document-level listener)
// fires on every click that isn't physically inside the outer's panel.
// Clicks on inner-modal content (defined-network buttons etc.) trigger
// the outer's @close → both modals close. v0.8.1.161 (@click.stop) and
// v0.8.1.162 (@pointerdown.stop @mousedown.stop) failed because the
// outer's listener is at document level (capture phase) — Vue's
// per-element .stop runs too late in the bubble phase.
//
// Fix: install our OWN document-level listener at capture phase that
// fires BEFORE HeadlessUI's listener. If the click target is inside our
// DialogPanel, call stopImmediatePropagation() to prevent any other
// listener (including HeadlessUI's) from running. This isolates the
// inner modal at the document level instead of relying on per-element
// modifiers — the right scope for the bug.
const dialogPanelRef = ref<any>(null)
const captureClicksOutsideDialog = (e: PointerEvent | MouseEvent) => {
  // HeadlessUI's <DialogPanel> exposes its underlying DOM element via
  // .el (component-level expose). When passed a Vue template ref, the
  // ref captures the COMPONENT INSTANCE, not the raw HTMLElement —
  // so we drill into .$el / .el to get the actual DOM node before
  // calling .contains() on it.
  const panel: HTMLElement | null = dialogPanelRef.value?.$el || dialogPanelRef.value?.el || null
  if (!panel) return
  if (e.target instanceof Node && panel.contains(e.target)) {
    // Click is inside our modal — stop the outer Dialog's outside-click
    // listener from receiving it. .stopImmediatePropagation() is the key:
    // .stopPropagation() only blocks bubble-phase, but document listeners
    // can be at either phase, and stopImmediatePropagation halts everything
    // in the current phase.
    e.stopImmediatePropagation()
  }
}

watch(() => props.open, (isOpen) => {
  // Add the listener when our modal opens, remove when it closes.
  // Capture phase + true so we fire before HeadlessUI's bubble-phase listener.
  if (isOpen) {
    document.addEventListener('pointerdown', captureClicksOutsideDialog, true)
    document.addEventListener('mousedown', captureClicksOutsideDialog, true)
    document.addEventListener('click', captureClicksOutsideDialog, true)
  } else {
    document.removeEventListener('pointerdown', captureClicksOutsideDialog, true)
    document.removeEventListener('mousedown', captureClicksOutsideDialog, true)
    document.removeEventListener('click', captureClicksOutsideDialog, true)
  }
})

// Belt-and-suspenders: ensure listener is removed if the component
// unmounts while open (e.g., Vue route change while modal visible).
onUnmounted(() => {
  document.removeEventListener('pointerdown', captureClicksOutsideDialog, true)
  document.removeEventListener('mousedown', captureClicksOutsideDialog, true)
  document.removeEventListener('click', captureClicksOutsideDialog, true)
})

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

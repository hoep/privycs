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
            <DialogPanel class="dlg dlg--lg">
              <!-- Header -->
              <div class="dlg-head">
                <span class="gi">
                  <CalculatorIcon aria-hidden="true" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> NETWORK CALCULATOR <span class="br">]</span></span>
                  <DialogTitle as="h3">
                    {{ mode === 'openvpn' ? 'Generate Push Routes' : 'Generate Allowed IPs' }}
                  </DialogTitle>
                  <p class="sub">
                    {{ mode === 'openvpn'
                      ? 'Calculate OpenVPN push routes by excluding specific networks'
                      : 'Calculate Allowed IPs by excluding specific networks from base networks'
                    }}
                  </p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="handleClose">
                  <XMarkIcon aria-hidden="true" />
                </button>
              </div>

              <div class="dlg-body">
                <div class="dlg-sec" style="margin:0;padding:0;border:0">
                  <!-- Quick Presets -->
                  <div>
                    <label class="flabel">Quick Presets</label>
                    <div class="flex flex-wrap gap-2">
                      <button
                        type="button"
                        @click="applyPreset('fullTunnel')"
                        class="ag-preset"
                      >
                        Full Tunnel
                      </button>
                      <button
                        type="button"
                        @click="applyPreset('splitTunnelExcludeLocal')"
                        class="ag-preset"
                      >
                        Split Tunnel (Exclude Local)
                      </button>
                      <button
                        type="button"
                        @click="applyPreset('splitTunnelComprehensive')"
                        class="ag-preset"
                      >
                        Comprehensive Exclusion
                      </button>
                      <button
                        type="button"
                        @click="applyPreset('serverOnly')"
                        class="ag-preset"
                      >
                        Server Network Only
                      </button>
                    </div>
                  </div>

                  <!-- Allowed IPs (Base) -->
                  <div style="margin-top:18px">
                    <label for="allowedIPs" class="flabel">
                      {{ mode === 'openvpn' ? 'Base Routes (Networks to Route)' : 'Allowed IPs (Base Networks)' }}
                    </label>
                    <textarea
                      id="allowedIPs"
                      v-model="allowedIPs"
                      rows="2"
                      class="inp mono"
                      :placeholder="mode === 'openvpn' ? '0.0.0.0/0' : '0.0.0.0/0, ::/0'"
                    ></textarea>
                    <p class="fhint">
                      {{ mode === 'openvpn'
                        ? 'Networks to route through VPN (e.g., 0.0.0.0/0 for all traffic, IPv4 only for OpenVPN)'
                        : 'Networks to include (e.g., 0.0.0.0/0 for all IPv4, ::/0 for all IPv6)'
                      }}
                    </p>
                  </div>

                  <!-- Excluded IPs -->
                  <div style="margin-top:18px">
                    <div class="flex items-center justify-between" style="margin-bottom:8px">
                      <label for="excludedIPs" class="flabel" style="margin:0">
                        Excluded IPs (Networks to Exclude)
                      </label>
                      <div class="relative">
                        <button
                          type="button"
                          @click="showExclusionMenu = !showExclusionMenu"
                          class="ag-addexcl"
                        >
                          <PlusIcon class="h-4 w-4" />
                          Add Common Exclusion
                        </button>
                        <div
                          v-if="showExclusionMenu"
                          class="seldrop ag-exclmenu"
                        >
                          <div class="ag-exclgroup">Dual-Stack</div>
                          <button type="button" @click="addExclusionAndClose('privateNetworks')" class="selopt">Private Networks (RFC1918 + ULA)</button>
                          <button type="button" @click="addExclusionAndClose('allLocal')" class="selopt">All Local Networks</button>
                          <button type="button" @click="addExclusionAndClose('loopback')" class="selopt">Loopback</button>
                          <button type="button" @click="addExclusionAndClose('linkLocal')" class="selopt">Link-Local</button>
                          <button type="button" @click="addExclusionAndClose('multicast')" class="selopt">Multicast</button>
                          <div class="ag-exclsep"></div>
                          <div class="ag-exclgroup">IPv4 Only</div>
                          <button type="button" @click="addExclusionAndClose('privateNetworksIPv4')" class="selopt">Private Networks (RFC1918)</button>
                          <button type="button" @click="addExclusionAndClose('allLocalIPv4')" class="selopt">All Local (IPv4)</button>
                          <div class="ag-exclsep"></div>
                          <div class="ag-exclgroup">IPv6 Only</div>
                          <button type="button" @click="addExclusionAndClose('privateNetworksIPv6')" class="selopt">ULA (fc00::/7)</button>
                          <button type="button" @click="addExclusionAndClose('allLocalIPv6')" class="selopt">All Local (IPv6)</button>
                          <button type="button" @click="addExclusionAndClose('comprehensiveIPv6')" class="selopt">All Special-Use (IPv6)</button>
                        </div>
                      </div>
                    </div>
                    <textarea
                      id="excludedIPs"
                      v-model="excludedIPs"
                      rows="3"
                      class="inp mono"
                      placeholder="10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16"
                    ></textarea>
                    <p class="fhint">
                      Networks to exclude from allowed IPs (e.g., local networks for split tunneling)
                    </p>

                    <!-- Defined Networks Selector -->
                    <div v-if="definedNetworks.length > 0" style="margin-top:12px">
                      <span class="fhint" style="display:flex;align-items:center;gap:6px;margin-bottom:8px">
                        <GlobeAltIcon class="h-3.5 w-3.5" />
                        Add from Defined Networks
                      </span>
                      <div class="flex flex-wrap gap-1.5">
                        <button
                          v-for="net in definedNetworks"
                          :key="net.id"
                          type="button"
                          @click="toggleDefinedNetwork(net)"
                          :class="['ag-netchip', selectedDefinedNetworks.includes(net.network_cidr) ? 'ag-netchip--sel' : '']"
                          :title="net.network_name"
                        >
                          <span class="ag-netchip-name">{{ net.network_name }}</span>
                          <span>{{ net.network_cidr }}</span>
                        </button>
                      </div>
                    </div>
                  </div>

                  <!-- Calculate Button -->
                  <div class="flex justify-center" style="margin-top:18px">
                    <button
                      type="button"
                      @click="calculate"
                      class="btn btn-primary"
                    >
                      <CalculatorIcon class="h-5 w-5" />
                      Calculate
                    </button>
                  </div>

                  <!-- Error Message -->
                  <div v-if="error" class="ag-note ag-note--danger" style="margin-top:18px">
                    <ExclamationCircleIcon class="h-5 w-5" aria-hidden="true" />
                    <p class="fhint fhint-err" style="margin:0">{{ error }}</p>
                  </div>

                  <!-- Result -->
                  <div v-if="result" class="ag-note ag-note--ok" style="margin-top:18px;display:block">
                    <div class="flex items-start justify-between">
                      <div class="flex-1">
                        <div class="flex items-center justify-between" style="margin-bottom:8px">
                          <div class="flex items-center gap-2">
                            <CheckCircleIcon class="h-5 w-5" style="color:var(--ok-fg)" />
                            <h4 class="sec-t" style="margin:0;font-size:14px">
                              {{ mode === 'openvpn' ? 'Calculated Push Routes' : 'Calculated Allowed IPs' }}
                            </h4>
                            <span class="ag-countchip">
                              {{ networkCount }} {{ mode === 'openvpn' ? 'routes' : 'networks' }}
                            </span>
                          </div>
                          <button
                            type="button"
                            @click="copyResult"
                            class="ag-copybtn"
                          >
                            <ClipboardDocumentIcon class="h-4 w-4" />
                            {{ copySuccess ? 'Copied!' : 'Copy' }}
                          </button>
                        </div>
                        <!-- OpenVPN mode hint -->
                        <p v-if="mode === 'openvpn'" class="fhint" style="margin-bottom:8px">
                          Format: route &lt;network&gt; &lt;netmask&gt; (ready for OpenVPN config)
                        </p>
                        <textarea
                          :value="result"
                          readonly
                          :rows="mode === 'openvpn' ? 6 : 4"
                          class="inp mono"
                          style="resize:none"
                        ></textarea>
                      </div>
                    </div>

                    <!-- Excluded Networks (net_gateway) - shown in OpenVPN mode when exclusions are configured -->
                    <div v-if="mode === 'openvpn' && excludedIPs.trim() && result" style="margin-top:16px">
                      <div class="flex items-center justify-between" style="margin-bottom:8px">
                        <h4 class="sec-t" style="margin:0;font-size:14px">
                          Excluded Networks (net_gateway)
                        </h4>
                        <span class="fhint" style="margin:0">
                          {{ excludedIPs.split(',').filter(s => s.trim()).length }} networks bypass VPN
                        </span>
                      </div>
                      <p class="fhint fhint-err" style="margin-bottom:8px">
                        These networks will be routed via the client's local gateway, bypassing the VPN tunnel.
                      </p>
                      <textarea
                        :value="excludedIPs.split(',').map(s => s.trim()).filter(s => s).join('\n')"
                        readonly
                        rows="3"
                        class="inp mono"
                        style="resize:none;border-color:rgba(245,158,11,0.3);background:rgba(245,158,11,0.08);color:var(--warn-fg)"
                      ></textarea>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Action Buttons -->
              <div class="dlg-foot dlg-foot--end">
                <div class="foot-btns">
                  <button
                    type="button"
                    @click="handleClose"
                    class="btn btn-ghost"
                  >
                    Cancel
                  </button>
                  <button
                    type="button"
                    @click="applyResult"
                    :disabled="!result"
                    class="btn btn-primary"
                    :class="!result ? 'btn-disabled' : ''"
                  >
                    <ArrowDownTrayIcon class="h-4 w-4" />
                    {{ mode === 'openvpn' ? 'Apply Push Routes' : 'Apply to Allowed IPs' }}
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

<script setup lang="ts">
import { tr } from '@/i18n'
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
    error.value = props.mode === 'openvpn' ? tr('Please enter base routes') : tr('Please enter allowed IPs')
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
      error.value = tr('No IPv4 routes calculated (OpenVPN push routes only support IPv4)')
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

<style scoped>
.ag-preset {
  display: inline-flex;
  align-items: center;
  border-radius: 8px;
  border: 1px solid var(--line-2);
  background: var(--surface-2);
  padding: 6px 12px;
  font-size: 12px;
  font-weight: 500;
  color: var(--fg-2);
  cursor: pointer;
  transition: .16s;
}

.ag-preset:hover {
  border-color: var(--line-teal);
  color: var(--teal);
}

.ag-addexcl {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  font-weight: 500;
  color: var(--teal);
  background: transparent;
  border: 0;
  cursor: pointer;
}

.ag-addexcl:hover {
  opacity: .8;
}

.ag-exclmenu {
  position: absolute;
  right: 0;
  left: auto;
  width: 224px;
  padding: 6px;
}

.ag-exclgroup {
  padding: 4px 10px;
  font-size: 11px;
  font-weight: 600;
  color: var(--fg-4);
  text-transform: uppercase;
}

.ag-exclsep {
  border-top: 1px solid var(--line);
  margin: 4px 0;
}

.ag-netchip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 4px 8px;
  border-radius: 8px;
  font-size: 12px;
  font-family: var(--mono);
  background: var(--surface-2);
  color: var(--fg-3);
  border: 1px solid var(--line-2);
  cursor: pointer;
  transition: .16s;
}

.ag-netchip:hover {
  border-color: var(--line-teal);
  color: var(--fg);
}

.ag-netchip--sel {
  background: rgba(0, 205, 171, .12);
  color: var(--teal);
  border-color: rgba(0, 205, 171, .3);
}

.ag-netchip-name {
  color: var(--fg-4);
  font-size: 10px;
  max-width: 60px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.ag-note {
  display: flex;
  gap: 12px;
  padding: 14px;
  border-radius: 10px;
  border: 1px solid var(--line);
}

.ag-note--danger {
  border-color: rgba(220, 38, 38, .3);
  background: rgba(220, 38, 38, .08);
}

.ag-note--danger svg {
  color: var(--danger-fg);
  flex-shrink: 0;
}

.ag-note--ok {
  border-color: var(--line-teal);
  background: rgba(0, 205, 171, .06);
}

.ag-countchip {
  display: inline-flex;
  align-items: center;
  border-radius: 9999px;
  background: rgba(0, 205, 171, .16);
  padding: 2px 8px;
  font-size: 12px;
  font-weight: 500;
  color: var(--teal);
}

.ag-copybtn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border-radius: 8px;
  background: rgba(0, 205, 171, .16);
  padding: 4px 8px;
  font-size: 12px;
  font-weight: 600;
  color: var(--teal);
  border: 0;
  cursor: pointer;
  transition: .16s;
}

.ag-copybtn:hover {
  background: rgba(0, 205, 171, .24);
}
</style>

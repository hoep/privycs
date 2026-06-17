<template>
  <TransitionRoot as="template" :show="isOpen">
    <Dialog class="relative z-50" @close="$emit('close')">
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

      <div class="fixed inset-0 z-50 overflow-y-auto">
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
            <DialogPanel class="set-scope relative w-full sm:max-w-4xl rounded-2xl bg-surface border border-border shadow-2xl text-left transition-all sm:my-8 max-h-[88vh] overflow-y-auto scrollbar-hide p-6">
              <!-- Header -->
              <div class="flex items-start justify-between mb-6">
                <div class="flex items-center space-x-3">
                  <div class="flex-shrink-0">
                    <div class="w-10 h-10 rounded-xl flex items-center justify-center" style="background:rgba(0,205,171,.1);color:var(--teal)">
                      <ArrowDownTrayIcon class="w-6 h-6" />
                    </div>
                  </div>
                  <div>
                    <div class="kick" style="margin-bottom:4px">[ CLIENT CONFIG ]</div>
                    <DialogTitle class="text-[17px] font-semibold text-text">
                      Client Configuration Download
                    </DialogTitle>
                    <p class="txt-xs text-text-secondary mt-1">
                      {{ peer.peer_name || peer.name || peer.public_key.substring(0, 12) }}
                    </p>
                  </div>
                </div>
                <button
                  @click="$emit('close')"
                  class="rounded-md text-text-tertiary hover:text-text-secondary focus:outline-none"
                >
                  <XMarkIcon class="h-6 w-6" />
                </button>
              </div>

              <!-- Loading State -->
              <div v-if="loading" class="flex items-center justify-center py-12">
                <div class="animate-spin rounded-full h-12 w-12 border-b-2" style="border-color:var(--teal)"></div>
              </div>

              <!-- Error State: Private Key Not Available -->
              <div v-else-if="error && error.includes('private key not available')" class="space-y-6">
                <div class="rounded-xl p-4" style="background:rgba(245,158,11,.1);border:1px solid rgba(245,158,11,.3)">
                  <div class="flex">
                    <div class="flex-shrink-0">
                      <svg class="h-5 w-5" style="color:var(--warn-fg)" viewBox="0 0 20 20" fill="currentColor">
                        <path fill-rule="evenodd" d="M8.257 3.099c.765-1.36 2.722-1.36 3.486 0l5.58 9.92c.75 1.334-.213 2.98-1.742 2.98H4.42c-1.53 0-2.493-1.646-1.743-2.98l5.58-9.92zM11 13a1 1 0 11-2 0 1 1 0 012 0zm-1-8a1 1 0 00-1 1v3a1 1 0 002 0V6a1 1 0 00-1-1z" clip-rule="evenodd" />
                      </svg>
                    </div>
                    <div class="ml-3">
                      <h3 class="ttl" style="color:var(--warn-fg)">
                        Private Key Not Stored
                      </h3>
                      <div class="mt-2 txt" style="color:var(--warn-fg)">
                        <p>This peer was created with a client-generated private key. The server does not store the private key for security reasons.</p>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Setup Instructions -->
                <div class="space-y-4">
                  <h4 class="ttl">Setup Options:</h4>

                  <div class="rounded-xl p-4" style="background:var(--surface-2);border:1px solid var(--line)">
                    <h5 class="ttl mb-2">Option 1: Use Existing Client Configuration</h5>
                    <p class="txt text-text-secondary mb-2">
                      If you have the original client configuration file, use it to connect.
                    </p>
                  </div>

                  <div class="rounded-xl p-4" style="background:var(--surface-2);border:1px solid var(--line)">
                    <h5 class="ttl mb-2">Option 2: Import Private Key</h5>
                    <p class="txt text-text-secondary mb-3">
                      If you have the private key, you can import it to enable config downloads.
                    </p>
                    <button
                      @click="showImportKeyForm = true"
                      class="btn btn-ghost btn-sm"
                    >
                      Import Private Key
                    </button>
                  </div>

                  <div class="rounded-xl p-4" style="background:var(--surface-2);border:1px solid var(--line)">
                    <h5 class="ttl mb-2">Option 3: Create New Peer</h5>
                    <p class="txt text-text-secondary">
                      Create a new peer with server-generated keys to enable automatic config downloads.
                    </p>
                  </div>
                </div>

                <!-- Import Key Form -->
                <div v-if="showImportKeyForm" class="rounded-xl p-4" style="background:var(--card);border:1px solid var(--line)">
                  <h5 class="ttl mb-3">Import Private Key</h5>
                  <div class="space-y-3">
                    <div>
                      <label class="fl">
                        Private Key (base64, 44 characters)
                      </label>
                      <input
                        v-model="importPrivateKey"
                        type="text"
                        placeholder="e.g., oC5kRh8Ajqf5CVO9Ua66KaYxol+KxBPYB/H6V6XX3nA="
                        class="inp mono"
                      />
                    </div>
                    <div>
                      <label class="fl">
                        Preshared Key (optional)
                      </label>
                      <input
                        v-model="importPresharedKey"
                        type="text"
                        placeholder="e.g., SDyespGQHXPNirp0SuvKrjtwMO1uiTglQXmgB1DeceI="
                        class="inp mono"
                      />
                    </div>
                    <div class="btnbar">
                      <span class="sp"></span>
                      <button
                        @click="showImportKeyForm = false; importPrivateKey = ''; importPresharedKey = ''"
                        class="btn btn-ghost btn-sm"
                      >
                        Cancel
                      </button>
                      <button
                        @click="importKey"
                        :disabled="!importPrivateKey || importPrivateKey.length !== 44"
                        class="btn btn-primary btn-sm"
                      >
                        Import & Save
                      </button>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Other Errors -->
              <div v-else-if="error" class="rounded-xl p-4 mb-6" style="background:rgba(238,66,61,.1);border:1px solid rgba(238,66,61,.3)">
                <p class="txt" style="color:var(--danger-fg)">{{ error }}</p>
              </div>

              <!-- Content -->
              <template v-else-if="configData">
                <!-- AmneziaWG status banner — visible only when the parent
                     interface has obfuscation enabled. Vanilla-WG clients
                     can still scan the QR (unknown fields are ignored at
                     parse-time) but they will fail to connect because the
                     server is obfuscating; the banner makes that explicit. -->
                <div
                  v-if="isObfuscatedConfig"
                  class="mb-6 rounded-xl px-4 py-3"
                  style="background:rgba(245,158,11,.1);border:1px solid rgba(245,158,11,.3)"
                >
                  <div class="flex items-start gap-2">
                    <AmneziaWGIcon size-class="h-5 w-5 flex-shrink-0" />
                    <div class="flex-1 txt" style="color:var(--warn-fg)">
                      <p class="font-medium">This config uses AmneziaWG obfuscation.</p>
                      <p class="mt-1 txt-xs" style="color:var(--warn-fg)">
                        Use an AmneziaWG-compatible client. Official apps:
                        <a href="https://apps.apple.com/us/app/amneziawg/id6478942365" target="_blank" rel="noopener" class="underline">iOS App Store</a>,
                        <a href="https://play.google.com/store/apps/details?id=org.amnezia.awg" target="_blank" rel="noopener" class="underline">Google Play</a>.
                        Vanilla WireGuard clients will scan the QR without
                        error but cannot connect because the server is
                        obfuscating.
                      </p>
                      <p v-if="hasObfuscationOverride" class="mt-1 txt-xs" style="color:var(--warn-fg)">
                        Custom junk profile applied for this peer.
                      </p>
                    </div>
                  </div>
                </div>

                <!-- Platform Selection -->
                <div class="mb-6">
                  <label class="fl">
                    Platform
                  </label>
                  <div class="grid grid-cols-4 gap-2">
                    <button
                      v-for="platform in platforms"
                      :key="platform.value"
                      @click="selectedPlatform = platform.value"
                      class="flex flex-col items-center justify-center p-3 rounded-xl cursor-pointer transition-all"
                      :class="selectedPlatform === platform.value ? 'text-text' : 'text-text hover:bg-surface-tertiary'"
                      :style="selectedPlatform === platform.value
                        ? 'background:rgba(0,205,171,.12);border:1px solid var(--line-teal);color:var(--teal)'
                        : 'background:var(--surface-2);border:1px solid var(--line)'"
                    >
                      <component :is="platform.icon" class="w-6 h-6 mb-1" />
                      <span class="txt-xs font-medium">{{ platform.label }}</span>
                    </button>
                  </div>
                </div>

                <!-- Config Preview / QR Code -->
                <div class="grid grid-cols-2 gap-4 mb-6">
                  <!-- Config Preview -->
                  <div>
                    <h4 class="ttl mb-2">
                      Configuration Preview
                    </h4>
                    <div class="codebox h-64">
                      <pre>{{ configContent }}</pre>
                    </div>
                  </div>

                  <!-- QR Code for Mobile -->
                  <div v-if="selectedPlatform === 'android' || selectedPlatform === 'ios'">
                    <h4 class="ttl mb-2 flex items-center gap-2">
                      QR Code (Mobile Import)
                      <span
                        v-if="configData?.obfuscation_enabled"
                        class="inline-flex items-center gap-1 rounded-md px-1.5 py-0.5 text-[10px] font-semibold"
                        style="background:rgba(245,158,11,.14);color:var(--warn-fg);border:1px solid rgba(245,158,11,.3)"
                      >
                        <AmneziaWGIcon size-class="h-3 w-3" />
                        AmneziaWG
                      </span>
                    </h4>
                    <!-- AWG configs roughly double the conf length (Jc/Jmin/
                         Jmax/S1-4/H1-4 lines), so the QR jumps to a denser
                         version. We bump the visible box from 16rem to 20rem
                         when obfuscation is on so the modules stay at a
                         scannable density. -->
                    <div :class="[
                      'rounded-xl p-4 flex items-center justify-center',
                      configData?.obfuscation_enabled ? 'h-80' : 'h-64'
                    ]" style="background:#fff">
                      <canvas v-show="!qrError" ref="qrCanvas" class="max-w-full max-h-full"></canvas>
                      <p v-if="qrError" class="txt text-text-secondary text-center px-4" style="color:#333">{{ qrError }}</p>
                    </div>
                    <p v-if="configData?.obfuscation_enabled" class="mt-2 txt-xs text-text-secondary">
                      Scan with the AmneziaVPN / AmneziaWG mobile app — the
                      vanilla WireGuard app cannot read the obfuscation
                      fields and will fall back to plain WG, which won't
                      connect to this interface.
                    </p>
                  </div>

                  <!-- Platform Instructions for Desktop -->
                  <div v-else>
                    <h4 class="ttl mb-2">
                      Setup Instructions
                    </h4>
                    <div class="rounded-xl p-4 h-64 overflow-auto" style="background:var(--surface-2);border:1px solid var(--line)">
                      <div class="prose prose-sm dark:prose-invert max-w-none">
                        <div class="text-xs space-y-2" v-html="sanitizedPlatformInstructions"></div>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Actions -->
                <div class="btnbar pt-4 border-t border-border">
                  <button
                    @click="$emit('close')"
                    type="button"
                    class="btn btn-ghost btn-sm"
                  >
                    Cancel
                  </button>
                  <span class="sp"></span>
                  <button
                    @click="copyToClipboard"
                    type="button"
                    class="btn btn-ghost btn-sm"
                  >
                    <ClipboardDocumentIcon class="h-4 w-4" />
                    Copy Config
                  </button>
                  <AppTooltip text="Delete imported private and preshared keys">
                  <button
                    @click="deleteKeys"
                    type="button"
                    class="btn btn-danger btn-sm"
                  >
                    <TrashIcon class="h-4 w-4" />
                    Delete Keys
                  </button>
                  </AppTooltip>
                  <button
                    @click="downloadConfiguration"
                    type="button"
                    class="btn btn-primary btn-sm"
                  >
                    <ArrowDownTrayIcon class="h-4 w-4" />
                    Download .conf
                  </button>
                </div>
              </template>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>

  <!-- Delete Confirmation Dialog -->
  <TransitionRoot appear :show="showDeleteConfirmDialog" as="template">
    <Dialog as="div" @close="showDeleteConfirmDialog = false" class="relative z-[60]">
      <TransitionChild
        as="template"
        enter="duration-300 ease-out"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="duration-200 ease-in"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-overlay dark:bg-overlay" />
      </TransitionChild>

      <div class="fixed inset-0 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4 text-center">
          <TransitionChild
            as="template"
            enter="duration-300 ease-out"
            enter-from="opacity-0 scale-95"
            enter-to="opacity-100 scale-100"
            leave="duration-200 ease-in"
            leave-from="opacity-100 scale-100"
            leave-to="opacity-0 scale-95"
          >
            <DialogPanel class="set-scope w-full max-w-md rounded-2xl bg-surface border border-border p-6 text-left align-middle shadow-2xl transition-all">
              <div class="kick danger" style="margin-bottom:10px">[ DELETE KEYS ]</div>
              <div class="flex items-center gap-4">
                <div class="flex h-11 w-11 flex-shrink-0 items-center justify-center rounded-xl bg-error-100 dark:bg-error-900/20">
                  <ExclamationTriangleIcon class="h-6 w-6 text-error-600 dark:text-error-400" />
                </div>
                <div class="flex-1">
                  <DialogTitle as="h3" class="text-[17px] font-semibold text-text">
                    Delete Imported Keys
                  </DialogTitle>
                  <div class="mt-2">
                    <p class="txt text-text-secondary">
                      Are you sure you want to delete the imported private and preshared keys? This action cannot be undone.
                    </p>
                    <p class="mt-2 txt font-medium text-text">
                      You will need to re-import the keys or create a new peer to download configurations again.
                    </p>
                  </div>
                </div>
              </div>

              <div class="btnbar" style="margin-top:22px">
                <button
                  type="button"
                  class="btn btn-ghost btn-sm"
                  @click="showDeleteConfirmDialog = false"
                >
                  Cancel
                </button>
                <span class="sp"></span>
                <button
                  type="button"
                  class="btn btn-danger btn-sm"
                  @click="confirmDeleteKeys"
                >
                  Delete Keys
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
import { ref, computed, watch, nextTick } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import {
  ArrowDownTrayIcon,
  XMarkIcon,
  ClipboardDocumentIcon,
  ComputerDesktopIcon,
  DevicePhoneMobileIcon,
  TrashIcon,
  DeviceTabletIcon,
  ExclamationTriangleIcon,
} from '@heroicons/vue/24/outline'
import AmneziaWGIcon from '@/components/ui/AmneziaWGIcon.vue'
import QRCode from 'qrcode'
import DOMPurify from 'dompurify'
import { useToast } from '@/composables/useToast'
import { apiRequest } from '@/config/api'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const props = defineProps({
  isOpen: {
    type: Boolean,
    required: true
  },
  peer: {
    type: Object,
    required: true
  }
})

const emit = defineEmits(['close'])
const { showToast } = useToast()

const loading = ref(false)
const error = ref(null)
const configData = ref(null)

// AmneziaWG status — derived from the rendered conf-string we received.
// The server's RenderInterfaceFields emits lines like "Jc = 7" inside the
// [Interface] block when the parent interface is AWG-enabled; if we see
// any of those tokens, this is an obfuscated config. peer-specific
// override is detected separately for the optional banner sub-line.
const isObfuscatedConfig = computed(() => {
  const cfg = configData.value?.config || ''
  if (!cfg) return false
  return /\b(Jc|Jmin|Jmax|S1|S2|S3|S4|H1|H2|H3|H4|I[1-5])\s*=/.test(cfg)
})

const hasObfuscationOverride = computed(
  () => !!configData.value?.peer?.obfuscation_overrides,
)
const selectedPlatform = ref('linux')
const qrCanvas = ref(null)
const qrError = ref('')
const showDeleteConfirmDialog = ref(false)
const showImportKeyForm = ref(false)
const importPrivateKey = ref('')
const importPresharedKey = ref('')

// Clear sensitive data when modal closes
watch(() => props.open, (isOpen) => {
  if (!isOpen) {
    importPrivateKey.value = ''
    importPresharedKey.value = ''
  }
})

const platforms = [
  { value: 'linux', label: 'Linux', icon: ComputerDesktopIcon },
  { value: 'windows', label: 'Windows', icon: ComputerDesktopIcon },
  { value: 'android', label: 'Android', icon: DevicePhoneMobileIcon },
  { value: 'ios', label: 'iOS', icon: DeviceTabletIcon }
]

// Fetch config data when modal opens
watch(() => props.isOpen, async (isOpen) => {
  if (isOpen) {
    await fetchConfigData()
  }
}, { immediate: true })

async function fetchConfigData() {
  loading.value = true
  error.value = null


  try {
    const data = await apiRequest(`/api/v1/wireguard/peers/${props.peer.id}/client-config`, {
      method: 'GET'
    })


    // Check for success field in response body
    if (data.success === false || data.error) {
      throw new Error(data.error || 'Failed to fetch configuration data')
    }

    configData.value = data.config
  } catch (err) {
    error.value = err.message
    // Only show toast for non-expected errors
    if (!err.message.includes('private key not available')) {
      showToast('Failed to load configuration', 'error')
    }
  } finally {
    loading.value = false
  }
}

// Generate QR code when platform changes to mobile
watch([selectedPlatform, configData], async ([platform, data]) => {
  if ((platform === 'android' || platform === 'ios') && data) {
    // Wait for DOM to update (v-if renders the canvas element)
    await nextTick()

    // Check if canvas is now available after DOM update
    if (!qrCanvas.value) {
      console.warn('[ClientConfigModal] QR Canvas not ready after nextTick, waiting...')
      // Sometimes need a second tick when v-if is involved
      await nextTick()
    }

    if (qrCanvas.value) {
      // AmneziaWG configs roughly double the conf size. Error-correction "M"
      // keeps moderate/AWG payloads scannable ("H" would push module density
      // too high for mobile cameras); width bumps to 280px for larger payloads
      // so each module stays physically scannable at 20-30cm.
      const isAWG = !!(configData.value?.obfuscation_enabled)
      const cfg = configContent.value
      const isLong = cfg.length > 400
      const renderQR = (ecLevel) => QRCode.toCanvas(qrCanvas.value, cfg, {
        width: isAWG || isLong ? 280 : 220,
        margin: 2,
        errorCorrectionLevel: ecLevel,
        color: {
          dark: '#000000',
          light: '#FFFFFF'
        }
      })
      try {
        qrError.value = ''
        await renderQR(isAWG || isLong ? 'M' : 'L')
      } catch (err) {
        // Retry at "L" (max QR byte capacity ~2953) before giving up: large
        // excluded-network configs overflow "M" first. If even "L" can't hold
        // it, surface a clear fallback to the file download instead of leaving
        // a blank canvas.
        try {
          await renderQR('L')
        } catch (err2) {
          console.error('[ClientConfigModal] Config too large to encode as QR:', err2)
          qrError.value = `Config too large for a QR code (${cfg.length} bytes) — use the file download below.`
        }
      }
    } else {
      console.error('[ClientConfigModal] QR Canvas element not available after DOM updates')
    }
  }
})

// Generate config content based on platform
const configContent = computed(() => {
  if (!configData.value) return ''

  const config = configData.value
  const isLinux = selectedPlatform.value === 'linux'
  const isMac = selectedPlatform.value === 'macos'
  // Endpoint route protection: prevents routing loop when AllowedIPs cover the endpoint IP.
  // Backend provides resolved endpoint IP. Safe to include always (host route never hurts).
  // Works on Linux and macOS (both use wg-quick with PostUp support).
  const needsEndpointRoute = (isLinux || isMac) && config.endpoint_route_ip

  let content = '[Interface]\n'
  content += `PrivateKey = ${config.peer_private_key}\n`

  // Only include Address if peer has a tunnel IP (routers may not have one)
  if (config.peer_address) {
    content += `Address = ${config.peer_address}\n`
  }

  if (config.dns) {
    content += `DNS = ${config.dns}\n`
  }

  if (config.mtu > 0) {
    content += `MTU = ${config.mtu}\n`
  }

  // AmneziaWG obfuscation block — pre-rendered server-side from the
  // merged interface defaults + per-peer Jc/Jmin/Jmax override. Each
  // line is `Jc = 7\n` / `Jmin = 16\n` / etc. Empty string when the
  // parent interface runs vanilla wg-quick (ObfuscationEnabled=false on
  // the API response), so the [Interface] block stays byte-identical
  // to pre-AWG output.
  if (config.obfuscation_enabled && config.obfuscation_config_lines) {
    content += config.obfuscation_config_lines
  }

  // For Linux split-tunnel configs with public IP ranges: add endpoint route
  // to prevent routing loop (encrypted WG packets must bypass the tunnel)
  if (needsEndpointRoute) {
    const endpointIP = config.endpoint_route_ip
    content += `PostUp = ip route add ${endpointIP}/32 $(ip route show default | sed 's/default//') || true\n`
    content += `PreDown = ip route del ${endpointIP}/32 || true\n`
  }

  content += '\n[Peer]\n'
  content += `PublicKey = ${config.server_public_key}\n`

  if (config.preshared_key) {
    content += `PresharedKey = ${config.preshared_key}\n`
  }

  content += `AllowedIPs = ${config.allowed_ips}\n`
  content += `Endpoint = ${config.server_endpoint}:${config.server_port}\n`

  if (config.persistent_keepalive > 0) {
    content += `PersistentKeepalive = ${config.persistent_keepalive}\n`
  }

  return content
})

const platformInstructions = computed(() => {
  const instructions = {
    linux: `
<h3 class="font-bold mb-2">Linux Setup</h3>
<h4 class="font-semibold mt-3 mb-1">1. Install WireGuard</h4>
<pre class="bg-surface-tertiary dark:bg-black text-success-400 p-2 rounded text-xs overflow-x-auto my-2">sudo apt install wireguard  # Ubuntu/Debian
sudo dnf install wireguard-tools  # Fedora/RHEL</pre>

<h4 class="font-semibold mt-3 mb-1">2. Import Configuration</h4>
<pre class="bg-surface-tertiary dark:bg-black text-success-400 p-2 rounded text-xs overflow-x-auto my-2">sudo cp client.conf /etc/wireguard/wg0.conf
sudo chmod 600 /etc/wireguard/wg0.conf</pre>

<h4 class="font-semibold mt-3 mb-1">3. Start VPN</h4>
<pre class="bg-surface-tertiary dark:bg-black text-success-400 p-2 rounded text-xs overflow-x-auto my-2">sudo wg-quick up wg0
sudo systemctl enable wg-quick@wg0  # Start on boot</pre>
`,
    windows: `
<h3 class="font-bold mb-2">Windows Setup</h3>
<h4 class="font-semibold mt-3 mb-1">1. Install WireGuard</h4>
<p class="text-xs">Download from: <strong>https://www.wireguard.com/install/</strong></p>

<h4 class="font-semibold mt-3 mb-1">2. Import Configuration</h4>
<p class="text-xs">1. Open WireGuard GUI<br>
2. Click "Import tunnel(s) from file"<br>
3. Select downloaded .conf file<br>
4. Click "Activate"</p>

<h4 class="font-semibold mt-3 mb-1">3. Enable Kill Switch</h4>
<p class="text-xs">1. Right-click tunnel → "Edit"<br>
2. Check "Block untunneled traffic (kill switch)"<br>
3. Save and reconnect</p>
`,
    android: `
<h3 class="font-bold mb-2">Android Setup</h3>
<h4 class="font-semibold mt-3 mb-1">1. Install WireGuard</h4>
<p class="text-xs">Download from Google Play Store or F-Droid</p>

<h4 class="font-semibold mt-3 mb-1">2. Import Configuration</h4>
<p class="text-xs"><strong>Method 1: QR Code (Easiest)</strong><br>
1. Open WireGuard app<br>
2. Tap "+" → "Scan from QR code"<br>
3. Scan the QR code shown</p>

<h4 class="font-semibold mt-3 mb-1">3. Enable Kill Switch</h4>
<p class="text-xs">1. Open tunnel settings<br>
2. Enable "Block connections without VPN"<br>
3. Android enforces this at system level</p>
`,
    ios: `
<h3 class="font-bold mb-2">iOS/iPadOS Setup</h3>
<h4 class="font-semibold mt-3 mb-1">1. Install WireGuard</h4>
<p class="text-xs">Download from App Store</p>

<h4 class="font-semibold mt-3 mb-1">2. Import Configuration</h4>
<p class="text-xs"><strong>Method 1: QR Code (Easiest)</strong><br>
1. Open WireGuard app<br>
2. Tap "+" → "Create from QR code"<br>
3. Scan the QR code shown</p>

<h4 class="font-semibold mt-3 mb-1">3. Configure On-Demand</h4>
<p class="text-xs">1. Tap "Edit" → "On-Demand Activation"<br>
2. Add rule: "Cellular" → "Connect"<br>
3. Add rule: "Wi-Fi" → "Connect"</p>
`
  }

  return instructions[selectedPlatform.value] || ''
})

const sanitizedPlatformInstructions = computed(() => {
  return DOMPurify.sanitize(platformInstructions.value)
})

function copyToClipboard() {
  if (!configContent.value) return

  if (navigator.clipboard && window.isSecureContext) {
    navigator.clipboard.writeText(configContent.value)
      .then(() => showToast('Configuration copied to clipboard', 'success'))
      .catch(() => showToast('Failed to copy to clipboard', 'error'))
  } else {
    // HTTP fallback
    const textArea = document.createElement('textarea')
    textArea.value = configContent.value
    textArea.style.position = 'fixed'
    textArea.style.left = '-999999px'
    document.body.appendChild(textArea)
    textArea.select()
    try {
      document.execCommand('copy')
      showToast('Configuration copied to clipboard', 'success')
    } catch (err) {
      showToast('Failed to copy to clipboard', 'error')
    }
    document.body.removeChild(textArea)
  }
}

function downloadConfiguration() {
  if (!configContent.value || !configData.value) return

  const filename = `${configData.value.peer_name || 'client'}-${selectedPlatform.value}.conf`
  const blob = new Blob([configContent.value], { type: 'text/plain' })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  URL.revokeObjectURL(url)

  showToast(`Configuration downloaded: ${filename}`, 'success')
}

async function importKey() {
  if (!importPrivateKey.value || importPrivateKey.value.length !== 44) {
    showToast('Invalid private key format', 'error')
    return
  }

  try {
    await apiRequest(`/api/v1/wireguard/peers/${props.peer.id}/import-key`, {
      method: 'POST',
      data: {
        private_key: importPrivateKey.value,
        preshared_key: importPresharedKey.value || null
      }
    })

    showToast('Private key imported successfully', 'success')

    // Reset form
    showImportKeyForm.value = false
    importPrivateKey.value = ''
    importPresharedKey.value = ''

    // Retry fetching config data
    await fetchConfigData()
  } catch (err) {
    console.error('Failed to import key:', err)
    showToast(err.message || 'Failed to import private key', 'error')
  }
}

function deleteKeys() {
  showDeleteConfirmDialog.value = true
}

async function confirmDeleteKeys() {
  showDeleteConfirmDialog.value = false

  try {
    await apiRequest(`/api/v1/wireguard/peers/${props.peer.id}/delete-keys`, {
      method: 'DELETE'
    })

    showToast('Keys deleted successfully', 'success')

    // Clear config data and reload to show import options again
    configData.value = null
    await fetchConfigData()
  } catch (err) {
    console.error('Failed to delete keys:', err)
    showToast(err.message || 'Failed to delete keys', 'error')
  }
}
</script>

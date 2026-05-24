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
            <DialogPanel class="modal relative transform overflow-hidden px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-3xl sm:p-6">
              <!-- Header -->
              <div class="flex items-start justify-between mb-6">
                <div class="flex items-center space-x-3">
                  <div class="flex-shrink-0">
                    <div class="w-10 h-10 rounded-lg bg-primary-600 flex items-center justify-center">
                      <CommandLineIcon class="w-6 h-6 text-white" />
                    </div>
                  </div>
                  <div>
                    <DialogTitle class="text-lg font-semibold text-text">
                      Connect Client Setup
                    </DialogTitle>
                    <p class="text-sm text-text-secondary mt-1">
                      {{ peer.peer_name || peer.name || peer.public_key?.substring(0, 12) }}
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
                <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"></div>
              </div>

              <!-- Error State -->
              <div v-else-if="error" class="bg-error-50 dark:bg-error-900/20 border border-error-200 dark:border-error-800 rounded-md p-4 mb-6">
                <p class="text-sm text-error-700 dark:text-error-300">{{ error }}</p>
              </div>

              <!-- Content -->
              <template v-else>
                <!-- Tab Navigation -->
                <div class="border-b border-border mb-6">
                  <nav class="-mb-px flex space-x-6">
                    <button
                      v-for="tab in tabs"
                      :key="tab.id"
                      @click="activeTab = tab.id"
                      :class="[
                        activeTab === tab.id
                          ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                          : 'border-transparent text-text-tertiary hover:text-text-secondary hover:border-border',
                        'flex items-center gap-2 whitespace-nowrap border-b-2 py-3 px-1 text-sm font-medium transition-colors'
                      ]"
                    >
                      <component :is="tab.icon" class="w-4 h-4" />
                      {{ tab.label }}
                    </button>
                  </nav>
                </div>

                <!-- Tab: Quick Connect -->
                <div v-if="activeTab === 'connect'" class="space-y-5">
                  <!-- Connect Command -->
                  <div>
                    <h4 class="text-sm font-medium text-text mb-2">Connect Command</h4>
                    <p class="text-xs text-text-secondary mb-3">
                      Run this command to connect via NAT traversal proxy. The fallback chain automatically tries Direct UDP, STUN, TURN Relay, and TCP Tunnel.
                    </p>
                    <div class="relative">
                      <pre class="bg-surface-tertiary dark:bg-black rounded-lg p-4 pr-12 font-mono text-xs text-success-400 overflow-x-auto whitespace-pre-wrap break-all">{{ connectCommand }}</pre>
                      <AppTooltip text="Copy command">
                      <button
                        @click="copyText(connectCommand, 'Command copied')"
                        class="absolute top-2 right-2 p-1.5 rounded-md text-text-tertiary hover:text-text hover:bg-surface-secondary transition-colors"
                       
                      >
                        <ClipboardDocumentIcon class="w-4 h-4" />
                      </button>
                      </AppTooltip>
                    </div>
                  </div>

                  <!-- Individual Values -->
                  <div class="grid grid-cols-3 gap-3">
                    <div>
                      <label class="block text-xs font-medium text-text-secondary mb-1">Gateway URL</label>
                      <div class="flex items-center gap-1">
                        <code class="flex-1 text-xs bg-surface-tertiary dark:bg-black rounded px-2 py-1.5 text-text font-mono truncate">{{ gatewayUrl }}</code>
                        <button @click="copyText(gatewayUrl, 'URL copied')" class="p-1 text-text-tertiary hover:text-text">
                          <ClipboardDocumentIcon class="w-3.5 h-3.5" />
                        </button>
                      </div>
                    </div>
                    <div>
                      <label class="block text-xs font-medium text-text-secondary mb-1">Peer ID</label>
                      <div class="flex items-center gap-1">
                        <code class="flex-1 text-xs bg-surface-tertiary dark:bg-black rounded px-2 py-1.5 text-text font-mono">{{ peer.id }}</code>
                        <button @click="copyText(String(peer.id), 'Peer ID copied')" class="p-1 text-text-tertiary hover:text-text">
                          <ClipboardDocumentIcon class="w-3.5 h-3.5" />
                        </button>
                      </div>
                    </div>
                    <div>
                      <label class="block text-xs font-medium text-text-secondary mb-1">Auth Token</label>
                      <div class="flex items-center gap-1">
                        <code class="flex-1 text-xs bg-surface-tertiary dark:bg-black rounded px-2 py-1.5 text-text font-mono truncate">{{ tokenPreview }}</code>
                        <button @click="copyText(authToken, 'Token copied')" class="p-1 text-text-tertiary hover:text-text">
                          <ClipboardDocumentIcon class="w-3.5 h-3.5" />
                        </button>
                      </div>
                    </div>
                  </div>

                  <!-- NAT Traversal Info -->
                  <div v-if="natTraversal" class="bg-surface-secondary border border-border rounded-lg p-4">
                    <h4 class="text-sm font-medium text-text mb-3">NAT Traversal Endpoints</h4>
                    <div class="grid grid-cols-2 gap-x-6 gap-y-2 text-xs">
                      <div v-if="natTraversal.stun_server" class="flex justify-between">
                        <span class="text-text-secondary">STUN Server</span>
                        <span class="text-text font-mono">{{ natTraversal.stun_server }}</span>
                      </div>
                      <div v-if="natTraversal.turn_server" class="flex justify-between">
                        <span class="text-text-secondary">TURN Server</span>
                        <span class="text-text font-mono">{{ natTraversal.turn_server }}</span>
                      </div>
                      <div v-if="natTraversal.tcp_tunnel_host" class="flex justify-between">
                        <span class="text-text-secondary">TCP Tunnel</span>
                        <span class="text-text font-mono">{{ natTraversal.tcp_tunnel_host }}:{{ natTraversal.tcp_tunnel_port }}</span>
                      </div>
                      <div v-if="natTraversal.expires_at" class="flex justify-between">
                        <span class="text-text-secondary">Credentials Expire</span>
                        <span class="text-text">{{ formatExpiry(natTraversal.expires_at) }}</span>
                      </div>
                    </div>
                  </div>

                  <!-- Fallback Chain -->
                  <div class="bg-surface-secondary border border-border rounded-lg p-4">
                    <h4 class="text-sm font-medium text-text mb-3">Connection Fallback Chain</h4>
                    <div class="flex items-center gap-2 text-xs">
                      <span class="inline-flex items-center px-2 py-1 rounded-md bg-success-100 dark:bg-success-900/30 text-success-700 dark:text-success-300 font-medium">1. Direct UDP</span>
                      <ArrowRightIcon class="w-3 h-3 text-text-tertiary" />
                      <span class="inline-flex items-center px-2 py-1 rounded-md bg-info-100 dark:bg-info-900/30 text-info-700 dark:text-info-300 font-medium">2. STUN</span>
                      <ArrowRightIcon class="w-3 h-3 text-text-tertiary" />
                      <span class="inline-flex items-center px-2 py-1 rounded-md bg-warning-100 dark:bg-warning-900/30 text-warning-700 dark:text-warning-300 font-medium">3. TURN Relay</span>
                      <ArrowRightIcon class="w-3 h-3 text-text-tertiary" />
                      <span class="inline-flex items-center px-2 py-1 rounded-md bg-proto-ipsec-100 dark:bg-proto-ipsec-900/30 text-proto-ipsec-700 dark:text-proto-ipsec-300 font-medium">4. TCP Tunnel</span>
                    </div>
                  </div>
                </div>

                <!-- Tab: Download Binary -->
                <div v-if="activeTab === 'download'" class="space-y-5">
                  <p class="text-sm text-text-secondary">
                    Download the <code class="text-xs bg-surface-tertiary dark:bg-black rounded px-1.5 py-0.5 font-mono">privycs-connect</code> binary for your platform.
                  </p>

                  <!-- Platform Grid -->
                  <div class="grid grid-cols-1 gap-3">
                    <div
                      v-for="platform in downloadPlatforms"
                      :key="platform.key"
                      class="flex items-center justify-between p-4 bg-surface-secondary border border-border rounded-lg hover:bg-surface-tertiary transition-colors"
                    >
                      <div class="flex items-center gap-3">
                        <div class="w-8 h-8 rounded-md bg-surface-tertiary flex items-center justify-center">
                          <component :is="platform.icon" class="w-5 h-5 text-text-secondary" />
                        </div>
                        <div>
                          <p class="text-sm font-medium text-text">{{ platform.label }}</p>
                          <p class="text-xs text-text-tertiary">{{ platform.arch }}</p>
                        </div>
                      </div>
                      <a
                        :href="platform.url"
                        target="_blank"
                        rel="noopener"
                        class="inline-flex items-center gap-1.5 px-3 py-1.5 text-sm font-medium text-primary-600 dark:text-primary-400 bg-primary-50 dark:bg-primary-900/20 border border-primary-200 dark:border-primary-800 rounded-md hover:bg-primary-100 dark:hover:bg-primary-900/40 transition-colors"
                      >
                        <ArrowDownTrayIcon class="w-4 h-4" />
                        Download
                      </a>
                    </div>
                  </div>

                  <!-- Manual Install Hint -->
                  <div class="bg-surface-secondary border border-border rounded-lg p-4">
                    <h4 class="text-sm font-medium text-text mb-2">Quick Install (Linux/macOS)</h4>
                    <pre class="bg-surface-tertiary dark:bg-black rounded p-3 font-mono text-xs text-success-400 overflow-x-auto">chmod +x privycs-connect-*
sudo mv privycs-connect-* /usr/local/bin/privycs-connect</pre>
                  </div>
                </div>

                <!-- Tab: WireGuard Config -->
                <div v-if="activeTab === 'config'" class="space-y-5">
                  <p class="text-sm text-text-secondary">
                    Standard WireGuard configuration file. Use this with the native WireGuard client or as input for <code class="text-xs bg-surface-tertiary dark:bg-black rounded px-1.5 py-0.5 font-mono">privycs-connect -config</code>.
                  </p>

                  <!-- Config Preview -->
                  <div v-if="configData">
                    <div class="relative">
                      <pre class="bg-surface-tertiary dark:bg-black rounded-lg p-4 pr-12 font-mono text-xs text-success-400 overflow-auto max-h-72">{{ configContent }}</pre>
                      <button
                        @click="copyText(configContent, 'Config copied')"
                        class="absolute top-2 right-2 p-1.5 rounded-md text-text-tertiary hover:text-text hover:bg-surface-secondary transition-colors"
                      >
                        <ClipboardDocumentIcon class="w-4 h-4" />
                      </button>
                    </div>

                    <div class="flex items-center justify-end gap-3 mt-4">
                      <button
                        @click="downloadConf"
                        class="inline-flex items-center px-4 py-2 text-sm font-medium text-white bg-primary-600 border border-transparent rounded-md hover:bg-primary-700 transition-colors"
                      >
                        <ArrowDownTrayIcon class="-ml-1 mr-2 h-4 w-4" />
                        Download .conf
                      </button>
                    </div>
                  </div>

                  <div v-else class="text-center py-8 text-text-secondary text-sm">
                    Config data not available. The peer may use a client-generated private key.
                  </div>

                  <!-- Usage with privycs-connect -->
                  <div v-if="configData" class="bg-surface-secondary border border-border rounded-lg p-4">
                    <h4 class="text-sm font-medium text-text mb-2">Usage with privycs-connect</h4>
                    <p class="text-xs text-text-secondary mb-2">
                      When using the .conf file directly, only Direct UDP is available. Combine with <code class="bg-surface-tertiary dark:bg-black rounded px-1 py-0.5 font-mono">-gateway</code> for the full NAT traversal fallback chain.
                    </p>
                    <pre class="bg-surface-tertiary dark:bg-black rounded p-3 font-mono text-xs text-success-400 overflow-x-auto">privycs-connect -config {{ peerFilename }}.conf -gateway {{ gatewayUrl }} -token "$TOKEN" -peer {{ peer.id }}</pre>
                  </div>
                </div>
              </template>

              <!-- Footer -->
              <div class="flex items-center justify-end gap-3 pt-5 mt-5 border-t border-border">
                <button
                  @click="$emit('close')"
                  type="button"
                  class="px-4 py-2 text-sm font-medium text-text bg-surface border border-border rounded-md hover:bg-surface-secondary transition-colors"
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
import { ref, computed, watch } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import {
  XMarkIcon,
  CommandLineIcon,
  ClipboardDocumentIcon,
  ArrowDownTrayIcon,
  ArrowRightIcon,
  ComputerDesktopIcon,
  DevicePhoneMobileIcon
} from '@heroicons/vue/24/outline'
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
const natTraversal = ref(null)
const activeTab = ref('connect')

const tabs = [
  { id: 'connect', label: 'Quick Connect', icon: CommandLineIcon },
  { id: 'download', label: 'Download Binary', icon: ArrowDownTrayIcon },
  { id: 'config', label: 'WireGuard Config', icon: ComputerDesktopIcon }
]

const authToken = computed(() => localStorage.getItem('auth-token') || '')
const tokenPreview = computed(() => {
  const t = authToken.value
  if (!t) return 'not authenticated'
  return t.substring(0, 20) + '...' + t.substring(t.length - 8)
})

const gatewayUrl = computed(() => window.location.origin)

const peerFilename = computed(() => {
  const name = props.peer.peer_name || props.peer.name || 'client'
  return name.replace(/[^a-zA-Z0-9_-]/g, '_').toLowerCase()
})

const connectCommand = computed(() => {
  return `privycs-connect \\\n  -gateway ${gatewayUrl.value} \\\n  -token "${authToken.value}" \\\n  -peer ${props.peer.id}`
})

const latestVersion = ref('')

const downloadPlatforms = computed(() => {
  const base = `https://github.com/hoep/privycs/releases/latest/download`
  return [
    { key: 'linux-amd64', label: 'Linux', arch: 'x86_64 (amd64)', icon: ComputerDesktopIcon, url: `${base}/privycs-connect_linux_amd64.tar.gz` },
    { key: 'linux-arm64', label: 'Linux', arch: 'ARM64 (aarch64)', icon: ComputerDesktopIcon, url: `${base}/privycs-connect_linux_arm64.tar.gz` },
    { key: 'darwin-amd64', label: 'macOS', arch: 'Intel (x86_64)', icon: ComputerDesktopIcon, url: `${base}/privycs-connect_darwin_amd64.tar.gz` },
    { key: 'darwin-arm64', label: 'macOS', arch: 'Apple Silicon (M1/M2/M3)', icon: ComputerDesktopIcon, url: `${base}/privycs-connect_darwin_arm64.tar.gz` },
    { key: 'windows-amd64', label: 'Windows', arch: 'x86_64 (amd64)', icon: ComputerDesktopIcon, url: `${base}/privycs-connect_windows_amd64.zip` },
    { key: 'windows-arm64', label: 'Windows', arch: 'ARM64', icon: ComputerDesktopIcon, url: `${base}/privycs-connect_windows_arm64.zip` }
  ]
})

// Generate WireGuard config content
const configContent = computed(() => {
  if (!configData.value) return ''
  const config = configData.value
  let content = '[Interface]\n'
  content += `PrivateKey = ${config.peer_private_key}\n`
  if (config.peer_address) {
    content += `Address = ${config.peer_address}\n`
  }
  if (config.dns) {
    content += `DNS = ${config.dns}\n`
  }
  if (config.mtu > 0) {
    content += `MTU = ${config.mtu}\n`
  }
  content += '\n[Peer]\n'
  content += `PublicKey = ${config.server_public_key}\n`
  if (config.preshared_key) {
    content += `PresharedKey = ${config.preshared_key}\n`
  }
  content += `AllowedIPs = ${config.allowed_ips}\n`
  // Point endpoint to local proxy when using privycs-connect
  content += `# Original: Endpoint = ${config.server_endpoint}:${config.server_port}\n`
  content += `Endpoint = ${config.server_endpoint}:${config.server_port}\n`
  if (config.persistent_keepalive > 0) {
    content += `PersistentKeepalive = ${config.persistent_keepalive}\n`
  }
  return content
})

// Fetch config when modal opens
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

    if (data.success === false && data.error && !data.error.includes('private key')) {
      throw new Error(data.error)
    }

    if (data.config) {
      configData.value = data.config
    }
    if (data.nat_traversal) {
      natTraversal.value = data.nat_traversal
    }
  } catch (err) {
    // Config fetch failure is non-fatal for the connect tab
    console.warn('[ConnectClientSetup] Config fetch:', err.message)
  } finally {
    loading.value = false
  }
}

function formatExpiry(unixTimestamp) {
  if (!unixTimestamp) return 'N/A'
  const date = new Date(unixTimestamp * 1000)
  return date.toLocaleString()
}

function copyText(text, message) {
  if (!text) return
  if (navigator.clipboard && window.isSecureContext) {
    navigator.clipboard.writeText(text)
      .then(() => showToast(message || 'Copied to clipboard', 'success'))
      .catch(() => fallbackCopy(text, message))
  } else {
    fallbackCopy(text, message)
  }
}

function fallbackCopy(text, message) {
  const textArea = document.createElement('textarea')
  textArea.value = text
  textArea.style.position = 'fixed'
  textArea.style.left = '-999999px'
  document.body.appendChild(textArea)
  textArea.select()
  try {
    document.execCommand('copy')
    showToast(message || 'Copied to clipboard', 'success')
  } catch {
    showToast('Failed to copy', 'error')
  }
  document.body.removeChild(textArea)
}

function downloadConf() {
  if (!configContent.value) return
  const filename = `${peerFilename.value}.conf`
  const blob = new Blob([configContent.value], { type: 'text/plain' })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  URL.revokeObjectURL(url)
  showToast(`Downloaded: ${filename}`, 'success')
}
</script>

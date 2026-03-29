<template>
  <div class="p-6 flex flex-col items-center justify-center min-h-[calc(100vh-8rem)]">
    <!-- Logo -->
    <div class="mb-8 text-center">
      <img src="@/assets/logo.png" alt="Privycs" class="w-20 h-20 mx-auto mb-4 rounded-2xl" />
      <h1 class="text-xl font-bold text-white">Welcome to Privycs VPN</h1>
      <p class="text-sm text-gray-400 mt-1">Connect securely to your network</p>
    </div>

    <!-- Enrollment Methods Tabs -->
    <div class="w-full max-w-sm">
      <div class="flex bg-gray-800 rounded-lg p-1 mb-6">
        <button v-for="tab in tabs" :key="tab.id"
          @click="activeTab = tab.id"
          class="flex-1 py-2 text-xs font-medium rounded-md transition-colors"
          :class="activeTab === tab.id ? 'bg-primary-500/20 text-primary-400' : 'text-gray-400 hover:text-gray-300'"
        >{{ tab.label }}</button>
      </div>

      <!-- Token Entry -->
      <div v-if="activeTab === 'token'" class="space-y-4">
        <div>
          <label class="block text-xs font-medium text-gray-400 mb-1">Gateway URL</label>
          <input v-model="gatewayUrl" type="url" placeholder="https://vpn.example.com"
            class="w-full px-3 py-2.5 bg-gray-800 border border-gray-700 rounded-lg text-sm text-white placeholder-gray-500 focus:outline-none focus:border-primary-500 focus:ring-1 focus:ring-primary-500/50" />
        </div>
        <div>
          <label class="block text-xs font-medium text-gray-400 mb-1">Enrollment Token</label>
          <input v-model="enrollToken" type="text" placeholder="Paste your enrollment token"
            class="w-full px-3 py-2.5 bg-gray-800 border border-gray-700 rounded-lg text-sm text-white placeholder-gray-500 focus:outline-none focus:border-primary-500 focus:ring-1 focus:ring-primary-500/50 font-mono" />
        </div>
        <button @click="enrollWithToken" :disabled="enrolling || !gatewayUrl || !enrollToken"
          class="w-full py-3 bg-primary-500 hover:bg-primary-600 disabled:opacity-50 disabled:cursor-not-allowed text-white font-medium rounded-lg transition-colors text-sm">
          {{ enrolling ? 'Enrolling...' : 'Enroll Device' }}
        </button>
      </div>

      <!-- QR Scan -->
      <div v-if="activeTab === 'qr'" class="text-center space-y-4">
        <div class="w-48 h-48 mx-auto bg-gray-800 rounded-xl border-2 border-dashed border-gray-600 flex items-center justify-center">
          <div class="text-center">
            <svg class="w-12 h-12 mx-auto text-gray-500 mb-2" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M12 4v1m6 11h2m-6 0h-2v4m0-11v3m0 0h.01M12 12h4.01M16 20h4M4 12h4m12 0h.01M5 8h2a1 1 0 001-1V5a1 1 0 00-1-1H5a1 1 0 00-1 1v2a1 1 0 001 1zm12 0h2a1 1 0 001-1V5a1 1 0 00-1-1h-2a1 1 0 00-1 1v2a1 1 0 001 1zM5 20h2a1 1 0 001-1v-2a1 1 0 00-1-1H5a1 1 0 00-1 1v2a1 1 0 001 1z" />
            </svg>
            <p class="text-xs text-gray-500">Camera-based QR scan<br>available on mobile</p>
          </div>
        </div>
        <p class="text-xs text-gray-500">Ask your administrator for a QR enrollment code</p>
      </div>

      <!-- Config File Import -->
      <div v-if="activeTab === 'file'" class="space-y-4">
        <!-- Hidden file input -->
        <input ref="fileInput" type="file" class="hidden"
          accept=".conf,.ovpn,.mobileconfig,.sswan"
          @change="handleFileSelect" />

        <div class="border-2 border-dashed border-gray-600 rounded-xl p-8 text-center cursor-pointer hover:border-primary-500/50 hover:bg-primary-500/5 transition-colors"
          @click="($refs.fileInput as HTMLInputElement)?.click()"
          @dragover.prevent="dragActive = true"
          @dragleave.prevent="dragActive = false"
          @drop.prevent="handleDrop"
          :class="{ 'border-primary-500/50 bg-primary-500/5': dragActive }">
          <svg class="w-10 h-10 mx-auto text-gray-500 mb-3" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M7 16a4 4 0 01-.88-7.903A5 5 0 1115.9 6L16 6a5 5 0 011 9.9M15 13l-3-3m0 0l-3 3m3-3v12" />
          </svg>
          <p class="text-sm text-gray-400">Drop config file here or click to browse</p>
          <p class="text-xs text-gray-500 mt-1">.conf (WireGuard), .ovpn (OpenVPN)</p>
        </div>

        <!-- Loaded config preview -->
        <div v-if="loadedConfig" class="bg-gray-800 rounded-xl p-4 space-y-3">
          <div class="flex items-center justify-between">
            <div class="flex items-center space-x-2">
              <div class="w-2 h-2 rounded-full bg-primary-400"></div>
              <span class="text-sm font-medium text-white">{{ loadedFileName }}</span>
            </div>
            <span class="text-[10px] font-medium px-2 py-0.5 rounded-full"
              :class="loadedConfigType === 'wireguard' ? 'bg-purple-500/20 text-purple-300' : 'bg-orange-500/20 text-orange-300'">
              {{ loadedConfigType === 'wireguard' ? 'WireGuard' : 'OpenVPN' }}
            </span>
          </div>

          <!-- WireGuard config details -->
          <div v-if="loadedConfigType === 'wireguard' && parsedWgConfig" class="space-y-1.5">
            <div v-if="parsedWgConfig.address" class="flex justify-between">
              <span class="text-xs text-gray-500">Address</span>
              <span class="text-xs text-gray-300 font-mono">{{ parsedWgConfig.address }}</span>
            </div>
            <div v-if="parsedWgConfig.endpoint" class="flex justify-between">
              <span class="text-xs text-gray-500">Endpoint</span>
              <span class="text-xs text-gray-300 font-mono">{{ parsedWgConfig.endpoint }}</span>
            </div>
            <div v-if="parsedWgConfig.dns" class="flex justify-between">
              <span class="text-xs text-gray-500">DNS</span>
              <span class="text-xs text-gray-300 font-mono">{{ parsedWgConfig.dns }}</span>
            </div>
            <div v-if="parsedWgConfig.allowedIPs" class="flex justify-between">
              <span class="text-xs text-gray-500">AllowedIPs</span>
              <span class="text-xs text-gray-300 font-mono truncate max-w-[200px]">{{ parsedWgConfig.allowedIPs }}</span>
            </div>
          </div>

          <!-- OpenVPN config details -->
          <div v-if="loadedConfigType === 'openvpn' && parsedOvpnConfig" class="space-y-1.5">
            <div v-if="parsedOvpnConfig.remote" class="flex justify-between">
              <span class="text-xs text-gray-500">Remote</span>
              <span class="text-xs text-gray-300 font-mono">{{ parsedOvpnConfig.remote }}</span>
            </div>
            <div v-if="parsedOvpnConfig.protocol" class="flex justify-between">
              <span class="text-xs text-gray-500">Protocol</span>
              <span class="text-xs text-gray-300 font-mono">{{ parsedOvpnConfig.protocol }}</span>
            </div>
          </div>

          <button @click="applyConfig" :disabled="applying"
            class="w-full py-2.5 bg-primary-500 hover:bg-primary-600 disabled:opacity-50 text-white font-medium rounded-lg transition-colors text-sm">
            {{ applying ? 'Applying...' : 'Connect with this config' }}
          </button>
        </div>
      </div>

      <!-- Success message -->
      <p v-if="success" class="mt-3 text-xs text-green-400 text-center">{{ success }}</p>
      <!-- Error message -->
      <p v-if="error" class="mt-3 text-xs text-red-400 text-center">{{ error }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { daemon } from '@/services/daemon'

// Try to use Tauri's drag-drop event (works when browser DnD is blocked by Tauri)
let tauriUnlisten: (() => void) | null = null
async function setupTauriDragDrop(onFile: (content: string, name: string) => void) {
  try {
    const { getCurrentWebviewWindow } = await import('@tauri-apps/api/webviewWindow')
    const win = getCurrentWebviewWindow()
    tauriUnlisten = await win.onDragDropEvent(async (event) => {
      if (event.payload.type === 'drop' && event.payload.paths?.length > 0) {
        const filePath = event.payload.paths[0]
        try {
          const { readTextFile } = await import('@tauri-apps/plugin-fs')
          const content = await readTextFile(filePath)
          const name = filePath.split(/[/\\]/).pop() || 'dropped.conf'
          onFile(content, name)
        } catch {
          // fs plugin not available — try fetch as fallback
          try {
            const { invoke } = await import('@tauri-apps/api/core')
            const content = await invoke<string>('read_dropped_file', { path: filePath })
            const name = filePath.split(/[/\\]/).pop() || 'dropped.conf'
            onFile(content, name)
          } catch {}
        }
      }
    })
  } catch {
    // Not running in Tauri — browser DnD will work
  }
}

const router = useRouter()
const activeTab = ref('token')
const gatewayUrl = ref('')
const enrollToken = ref('')
const enrolling = ref(false)
const error = ref('')
const success = ref('')
const dragActive = ref(false)
const fileInput = ref<HTMLInputElement | null>(null)

// Config file state
const loadedConfig = ref('')
const loadedFileName = ref('')
const loadedConfigType = ref<'wireguard' | 'openvpn'>('wireguard')
const parsedWgConfig = ref<{ address?: string; endpoint?: string; dns?: string; allowedIPs?: string } | null>(null)
const parsedOvpnConfig = ref<{ remote?: string; protocol?: string } | null>(null)
const applying = ref(false)

// Prevent browser default drag behavior
function preventDefaultDrag(e: DragEvent) { e.preventDefault() }

onMounted(() => {
  document.addEventListener('dragover', preventDefaultDrag)
  document.addEventListener('drop', preventDefaultDrag)

  // Setup Tauri native drag-drop (Tauri intercepts drops before WebView)
  setupTauriDragDrop((content: string, name: string) => {
    activeTab.value = 'file'
    processConfigContent(content, name)
  })
})

onUnmounted(() => {
  document.removeEventListener('dragover', preventDefaultDrag)
  document.removeEventListener('drop', preventDefaultDrag)
  if (tauriUnlisten) tauriUnlisten()
})

const tabs = [
  { id: 'token', label: 'Token' },
  { id: 'qr', label: 'QR Code' },
  { id: 'file', label: 'Config File' },
]

async function enrollWithToken() {
  if (!gatewayUrl.value || !enrollToken.value) return
  enrolling.value = true
  error.value = ''
  success.value = ''

  try {
    await daemon.enroll(gatewayUrl.value, enrollToken.value)
    router.push('/connection')
  } catch (e: any) {
    error.value = e?.message || e?.toString() || 'Enrollment failed'
  } finally {
    enrolling.value = false
  }
}

function handleFileSelect(e: Event) {
  const input = e.target as HTMLInputElement
  if (input.files && input.files.length > 0) {
    readConfigFile(input.files[0])
  }
}

function handleDrop(e: DragEvent) {
  dragActive.value = false
  if (e.dataTransfer?.files && e.dataTransfer.files.length > 0) {
    readConfigFile(e.dataTransfer.files[0])
  }
}

function processConfigContent(content: string, name: string) {
  error.value = ''
  success.value = ''
  loadedConfig.value = content
  loadedFileName.value = name
  parsedWgConfig.value = null
  parsedOvpnConfig.value = null

  const lowerName = name.toLowerCase()
  if (lowerName.endsWith('.conf') && content.includes('[Interface]')) {
    loadedConfigType.value = 'wireguard'
    parsedWgConfig.value = parseWireGuardConfig(content)
  } else if (lowerName.endsWith('.ovpn') || content.includes('remote ')) {
    loadedConfigType.value = 'openvpn'
    parsedOvpnConfig.value = parseOpenVPNConfig(content)
  } else {
    loadedConfigType.value = 'wireguard'
    parsedWgConfig.value = parseWireGuardConfig(content)
  }
}

function readConfigFile(file: File) {
  const name = file.name.toLowerCase()
  if (!name.endsWith('.conf') && !name.endsWith('.ovpn') && !name.endsWith('.mobileconfig') && !name.endsWith('.sswan')) {
    error.value = 'Unsupported file type. Use .conf (WireGuard) or .ovpn (OpenVPN).'
    return
  }

  const reader = new FileReader()
  reader.onload = () => processConfigContent(reader.result as string, file.name)
  reader.onerror = () => { error.value = 'Failed to read file' }
  reader.readAsText(file)
}

function parseWireGuardConfig(content: string): { address?: string; endpoint?: string; dns?: string; allowedIPs?: string } {
  const result: any = {}
  for (const line of content.split('\n')) {
    const trimmed = line.trim()
    if (trimmed.startsWith('Address')) {
      result.address = trimmed.split('=').slice(1).join('=').trim()
    } else if (trimmed.startsWith('Endpoint')) {
      result.endpoint = trimmed.split('=').slice(1).join('=').trim()
    } else if (trimmed.startsWith('DNS')) {
      result.dns = trimmed.split('=').slice(1).join('=').trim()
    } else if (trimmed.startsWith('AllowedIPs')) {
      result.allowedIPs = trimmed.split('=').slice(1).join('=').trim()
    }
  }
  return result
}

function parseOpenVPNConfig(content: string): { remote?: string; protocol?: string } {
  const result: any = {}
  for (const line of content.split('\n')) {
    const trimmed = line.trim()
    if (trimmed.startsWith('remote ')) {
      const parts = trimmed.split(/\s+/)
      result.remote = parts.length >= 3 ? `${parts[1]}:${parts[2]}` : parts[1]
    } else if (trimmed.startsWith('proto ')) {
      result.protocol = trimmed.split(/\s+/)[1]
    }
  }
  return result
}

async function applyConfig() {
  if (!loadedConfig.value) return
  applying.value = true
  error.value = ''
  success.value = ''

  try {
    // Try sending to daemon first
    await daemon.importConfig(loadedConfigType.value, loadedConfig.value, loadedFileName.value)
    success.value = `${loadedFileName.value} imported and ready to connect`
    setTimeout(() => router.push('/connection'), 1500)
  } catch {
    // Daemon not running — save config locally via localStorage
    try {
      localStorage.setItem('privycs_vpn_config', JSON.stringify({
        protocol: loadedConfigType.value,
        content: loadedConfig.value,
        filename: loadedFileName.value,
        importedAt: new Date().toISOString(),
      }))
      success.value = `${loadedFileName.value} saved locally. Start the VPN daemon to connect.`
      setTimeout(() => router.push('/connection'), 2000)
    } catch (storageErr: any) {
      error.value = 'Failed to save config: ' + (storageErr?.message || 'unknown error')
    }
  } finally {
    applying.value = false
  }
}
</script>

<template>
  <div class="p-4 overflow-y-auto max-h-[calc(100vh-8rem)]">
    <h2 class="text-sm font-semibold text-gray-300 mb-4">Settings</h2>

    <div class="space-y-4">
      <!-- Kill Switch -->
      <div class="bg-gray-800/50 rounded-xl p-4">
        <div class="flex items-center justify-between">
          <div>
            <h3 class="text-sm font-medium text-white">Kill Switch</h3>
            <p class="text-xs text-gray-500 mt-0.5">Block internet if VPN disconnects</p>
          </div>
          <button @click="toggleKillSwitch"
            class="w-11 h-6 rounded-full transition-colors relative"
            :class="killSwitchEnabled ? 'bg-primary-500' : 'bg-gray-600'">
            <span class="absolute top-0.5 w-5 h-5 rounded-full bg-white shadow transition-transform"
              :class="killSwitchEnabled ? 'translate-x-5' : 'translate-x-0.5'"></span>
          </button>
        </div>
      </div>

      <!-- Auto-Connect -->
      <div class="bg-gray-800/50 rounded-xl p-4 space-y-3">
        <div class="flex items-center justify-between">
          <div>
            <h3 class="text-sm font-medium text-white">Auto-Connect</h3>
            <p class="text-xs text-gray-500 mt-0.5">Connect automatically on triggers</p>
          </div>
          <button @click="autoConfig.enabled = !autoConfig.enabled; saveAutoConnect()"
            class="w-11 h-6 rounded-full transition-colors relative"
            :class="autoConfig.enabled ? 'bg-primary-500' : 'bg-gray-600'">
            <span class="absolute top-0.5 w-5 h-5 rounded-full bg-white shadow transition-transform"
              :class="autoConfig.enabled ? 'translate-x-5' : 'translate-x-0.5'"></span>
          </button>
        </div>

        <div v-if="autoConfig.enabled" class="space-y-2 pt-2 border-t border-gray-700/50">
          <label class="flex items-center justify-between">
            <span class="text-xs text-gray-400">On app start</span>
            <input type="checkbox" v-model="autoConfig.on_app_start" @change="saveAutoConnect"
              class="w-4 h-4 rounded bg-gray-700 border-gray-600 text-primary-500 focus:ring-primary-500 focus:ring-offset-0" />
          </label>
          <label class="flex items-center justify-between">
            <span class="text-xs text-gray-400">On untrusted WiFi</span>
            <input type="checkbox" v-model="autoConfig.on_untrusted_wifi" @change="saveAutoConnect"
              class="w-4 h-4 rounded bg-gray-700 border-gray-600 text-primary-500 focus:ring-primary-500 focus:ring-offset-0" />
          </label>
          <label class="flex items-center justify-between">
            <span class="text-xs text-gray-400">Reconnect on drop</span>
            <input type="checkbox" v-model="autoConfig.reconnect_on_drop" @change="saveAutoConnect"
              class="w-4 h-4 rounded bg-gray-700 border-gray-600 text-primary-500 focus:ring-primary-500 focus:ring-offset-0" />
          </label>
        </div>
      </div>

      <!-- Split Tunnel -->
      <div class="bg-gray-800/50 rounded-xl p-4">
        <h3 class="text-sm font-medium text-white mb-2">Split Tunnel</h3>
        <div class="space-y-2">
          <label v-for="mode in splitModes" :key="mode.id" class="flex items-center gap-3 cursor-pointer">
            <input type="radio" :value="mode.id" v-model="splitMode" name="split"
              class="w-4 h-4 bg-gray-700 border-gray-600 text-primary-500 focus:ring-primary-500 focus:ring-offset-0" />
            <div>
              <span class="text-xs font-medium text-gray-300">{{ mode.label }}</span>
              <p class="text-[10px] text-gray-500">{{ mode.desc }}</p>
            </div>
          </label>
        </div>
      </div>

      <!-- DNS -->
      <div class="bg-gray-800/50 rounded-xl p-4">
        <h3 class="text-sm font-medium text-white mb-2">DNS</h3>
        <select class="w-full px-3 py-2 bg-gray-700 border border-gray-600 rounded-lg text-sm text-white focus:outline-none focus:border-primary-500">
          <option value="auto">Automatic (VPN DNS)</option>
          <option value="cloudflare">Cloudflare (1.1.1.1)</option>
          <option value="google">Google (8.8.8.8)</option>
          <option value="custom">Custom</option>
        </select>
      </div>

      <!-- Appearance -->
      <div class="bg-gray-800/50 rounded-xl p-4">
        <div class="flex items-center justify-between">
          <div>
            <h3 class="text-sm font-medium text-white">Dark Mode</h3>
            <p class="text-xs text-gray-500 mt-0.5">Always on in this version</p>
          </div>
          <span class="px-2 py-0.5 rounded text-[10px] font-medium bg-gray-700 text-gray-400">Dark</span>
        </div>
      </div>

      <!-- Daemon Service -->
      <div class="bg-gray-800/50 rounded-xl p-4">
        <h3 class="text-sm font-medium text-white mb-3">VPN Daemon Service</h3>
        <div class="flex gap-2">
          <button @click="installService"
            class="flex-1 py-2 text-xs font-medium bg-primary-500/20 text-primary-300 hover:bg-primary-500/30 rounded-lg transition-colors">
            Install Service
          </button>
          <button @click="uninstallService"
            class="flex-1 py-2 text-xs font-medium bg-gray-700 text-gray-400 hover:text-gray-300 rounded-lg transition-colors">
            Uninstall Service
          </button>
        </div>
        <p v-if="serviceMessage" class="text-xs mt-2 text-center" :class="serviceError ? 'text-red-400' : 'text-green-400'">{{ serviceMessage }}</p>
      </div>

      <!-- Unenroll -->
      <div class="bg-gray-800/50 rounded-xl p-4">
        <button @click="confirmUnenroll"
          class="w-full py-2 text-sm font-medium text-red-400 hover:text-red-300 transition-colors">
          Remove Enrollment
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { daemon, type DaemonStatus, type AutoConnectConfig } from '@/services/daemon'

const props = defineProps<{ status: DaemonStatus | null }>()
const emit = defineEmits(['refresh'])
const router = useRouter()

const killSwitchEnabled = computed(() => props.status?.kill_switch_enabled ?? false)
const splitMode = ref('full')

const autoConfig = ref<AutoConnectConfig>({
  enabled: props.status?.auto_connect_enabled ?? false,
  on_app_start: false,
  on_untrusted_wifi: true,
  on_cellular: false,
  on_ethernet: false,
  trusted_ssids: [],
  reconnect_on_drop: true,
  reconnect_delay_ms: 5000,
})

const splitModes = [
  { id: 'full', label: 'Full Tunnel', desc: 'All traffic through VPN' },
  { id: 'include', label: 'Include Only', desc: 'Only specified networks through VPN' },
  { id: 'exclude', label: 'Exclude', desc: 'Everything except specified networks' },
]

async function toggleKillSwitch() {
  try {
    await daemon.setKillSwitch(!killSwitchEnabled.value)
    emit('refresh')
  } catch {}
}

async function saveAutoConnect() {
  try {
    await daemon.setAutoConnect(autoConfig.value)
    emit('refresh')
  } catch {}
}

const serviceMessage = ref('')
const serviceError = ref(false)

async function installService() {
  serviceMessage.value = ''
  serviceError.value = false
  try {
    const { invoke } = await import('@tauri-apps/api/core')
    const result = await invoke('install_daemon_service')
    serviceMessage.value = 'Daemon service installed and started'
  } catch (e: any) {
    serviceError.value = true
    serviceMessage.value = e?.message || e?.toString() || 'Install failed'
  }
}

async function uninstallService() {
  serviceMessage.value = ''
  serviceError.value = false
  try {
    const { invoke } = await import('@tauri-apps/api/core')
    const result = await invoke('uninstall_daemon_service')
    serviceMessage.value = 'Daemon service removed'
  } catch (e: any) {
    serviceError.value = true
    serviceMessage.value = e?.message || e?.toString() || 'Uninstall failed'
  }
}

async function confirmUnenroll() {
  if (confirm('Remove enrollment? You will need to re-enroll to connect.')) {
    try {
      await daemon.unenroll()
      router.push('/enrollment')
    } catch {}
  }
}
</script>

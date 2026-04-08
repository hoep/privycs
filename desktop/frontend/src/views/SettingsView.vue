<template>
  <div class="p-4 overflow-y-auto max-h-[calc(100vh-7rem)]">
    <h2 class="text-sm font-semibold text-gray-300 mb-4">Settings</h2>

    <div class="space-y-3">
      <!-- Connection Settings -->
      <div class="bg-gray-800/50 rounded-xl p-4">
        <h3 class="text-xs font-semibold text-gray-400 uppercase tracking-wider mb-3">Connection</h3>
        <div class="space-y-3">
          <div class="flex items-center justify-between">
            <span class="text-sm text-gray-300">Kill Switch</span>
            <button
              @click="toggleSetting('kill_switch_enabled')"
              class="relative w-10 h-5 rounded-full transition-colors"
              :class="settings.kill_switch_enabled ? 'bg-primary-600' : 'bg-gray-600'"
            >
              <span class="absolute left-0.5 top-0.5 w-4 h-4 bg-white rounded-full transition-transform"
                :class="settings.kill_switch_enabled ? 'translate-x-5' : ''" />
            </button>
          </div>
          <div class="flex items-center justify-between">
            <span class="text-sm text-gray-300">Auto-connect on start</span>
            <button
              @click="toggleSetting('auto_connect_on_start')"
              class="relative w-10 h-5 rounded-full transition-colors"
              :class="settings.auto_connect_on_start ? 'bg-primary-600' : 'bg-gray-600'"
            >
              <span class="absolute left-0.5 top-0.5 w-4 h-4 bg-white rounded-full transition-transform"
                :class="settings.auto_connect_on_start ? 'translate-x-5' : ''" />
            </button>
          </div>
          <div class="flex items-center justify-between">
            <span class="text-sm text-gray-300">Minimize to tray</span>
            <button
              @click="toggleSetting('minimize_to_tray')"
              class="relative w-10 h-5 rounded-full transition-colors"
              :class="settings.minimize_to_tray ? 'bg-primary-600' : 'bg-gray-600'"
            >
              <span class="absolute left-0.5 top-0.5 w-4 h-4 bg-white rounded-full transition-transform"
                :class="settings.minimize_to_tray ? 'translate-x-5' : ''" />
            </button>
          </div>
        </div>
      </div>

      <!-- Network -->
      <div class="bg-gray-800/50 rounded-xl p-4">
        <h3 class="text-xs font-semibold text-gray-400 uppercase tracking-wider mb-3">Network</h3>
        <div class="space-y-3">
          <div>
            <label class="text-sm text-gray-300 block mb-1">DNS Override</label>
            <input
              v-model="settings.dns_override"
              @blur="saveSettings"
              type="text"
              placeholder="Leave empty for default"
              class="w-full bg-gray-700/50 border border-gray-600 rounded-lg px-3 py-1.5 text-sm text-white placeholder-gray-500 focus:outline-none focus:border-primary-500"
            />
          </div>
          <div class="flex items-center justify-between">
            <span class="text-sm text-gray-300">Routing Mode</span>
            <select
              v-model="settings.routing_mode"
              @change="saveSettings"
              class="bg-gray-700/50 border border-gray-600 rounded-lg px-2 py-1 text-sm text-white focus:outline-none focus:border-primary-500"
            >
              <option value="full">Full Tunnel</option>
              <option value="split">Split Tunnel</option>
            </select>
          </div>
        </div>
      </div>

      <!-- Logs -->
      <div class="bg-gray-800/50 rounded-xl p-4">
        <h3 class="text-xs font-semibold text-gray-400 uppercase tracking-wider mb-3">Diagnostics</h3>
        <router-link to="/logs"
          class="block w-full py-2 text-center text-xs font-medium bg-gray-700 text-gray-300 hover:text-white rounded-lg transition-colors">
          View Logs
        </router-link>
      </div>

      <!-- About -->
      <div class="bg-gray-800/50 rounded-xl p-4">
        <h3 class="text-xs font-semibold text-gray-400 uppercase tracking-wider mb-3">About</h3>
        <div class="space-y-1">
          <div class="flex justify-between">
            <span class="text-xs text-gray-500">App</span>
            <span class="text-xs text-gray-300">Privycs VPN Client</span>
          </div>
          <div class="flex justify-between">
            <span class="text-xs text-gray-500">Version</span>
            <span class="text-xs text-gray-300">{{ vpn.version || '...' }}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-xs text-gray-500">Protocol</span>
            <span class="text-xs text-gray-300">{{ vpn.status?.active_protocol || '-' }}</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useVpnStore } from '@/stores/vpn'
import { GetSettings, UpdateSettings } from '../../wailsjs/go/main/App'

const vpn = useVpnStore()

const settings = ref<any>({
  kill_switch_enabled: false,
  auto_connect_on_start: false,
  minimize_to_tray: true,
  dns_override: '',
  routing_mode: 'full',
})

async function loadSettings() {
  try {
    settings.value = await GetSettings()
  } catch (e) {
    console.error('Failed to load settings:', e)
  }
}

async function saveSettings() {
  try {
    await UpdateSettings(settings.value)
  } catch (e) {
    console.error('Failed to save settings:', e)
  }
}

function toggleSetting(key: string) {
  (settings.value as any)[key] = !(settings.value as any)[key]
  saveSettings()
}

onMounted(loadSettings)
</script>

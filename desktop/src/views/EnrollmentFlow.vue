<template>
  <div class="p-6 flex flex-col items-center justify-center min-h-[calc(100vh-8rem)]">
    <!-- Logo -->
    <div class="mb-8 text-center">
      <div class="w-20 h-20 mx-auto mb-4 rounded-2xl bg-primary-500/10 flex items-center justify-center">
        <svg class="w-10 h-10 text-primary-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z" />
        </svg>
      </div>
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

      <!-- Config Import -->
      <div v-if="activeTab === 'file'" class="space-y-4">
        <div class="border-2 border-dashed border-gray-600 rounded-xl p-8 text-center cursor-pointer hover:border-gray-500 transition-colors"
          @click="importConfig" @dragover.prevent @drop.prevent="handleDrop">
          <svg class="w-10 h-10 mx-auto text-gray-500 mb-3" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M7 16a4 4 0 01-.88-7.903A5 5 0 1115.9 6L16 6a5 5 0 011 9.9M15 13l-3-3m0 0l-3 3m3-3v12" />
          </svg>
          <p class="text-sm text-gray-400">Drop config file here or click to browse</p>
          <p class="text-xs text-gray-500 mt-1">.conf, .ovpn, .mobileconfig, .sswan</p>
        </div>
      </div>

      <!-- Error message -->
      <p v-if="error" class="mt-3 text-xs text-red-400 text-center">{{ error }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { daemon } from '@/services/daemon'

const router = useRouter()
const activeTab = ref('token')
const gatewayUrl = ref('')
const enrollToken = ref('')
const enrolling = ref(false)
const error = ref('')

const tabs = [
  { id: 'token', label: 'Token' },
  { id: 'qr', label: 'QR Code' },
  { id: 'file', label: 'Config File' },
]

async function enrollWithToken() {
  if (!gatewayUrl.value || !enrollToken.value) return
  enrolling.value = true
  error.value = ''

  try {
    await daemon.enroll(gatewayUrl.value, enrollToken.value)
    router.push('/connection')
  } catch (e: any) {
    error.value = e?.message || e?.toString() || 'Enrollment failed'
  } finally {
    enrolling.value = false
  }
}

function importConfig() {
  // File import will be handled by Tauri's file dialog
  error.value = 'Config file import coming soon'
}

function handleDrop(e: DragEvent) {
  error.value = 'Config file import coming soon'
}
</script>

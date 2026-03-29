<template>
  <div class="p-4 overflow-y-auto max-h-[calc(100vh-7rem)]">
    <h2 class="text-sm font-semibold text-gray-300 mb-4">Settings</h2>

    <div class="space-y-3">
      <!-- Current Config -->
      <div class="bg-gray-800/50 rounded-xl p-4">
        <h3 class="text-sm font-medium text-white mb-2">Current Configuration</h3>
        <div v-if="status?.config_loaded" class="space-y-1.5">
          <div class="flex justify-between">
            <span class="text-xs text-gray-500">File</span>
            <span class="text-xs text-gray-300">{{ status.config_filename || 'privycs0.conf' }}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-xs text-gray-500">Tunnel</span>
            <span class="text-xs text-gray-300">{{ status.tunnel_name }}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-xs text-gray-500">Status</span>
            <span class="text-xs" :class="status.connected ? 'text-green-400' : 'text-gray-400'">
              {{ status.connected ? 'Connected' : 'Disconnected' }}
            </span>
          </div>
          <div class="flex justify-between">
            <span class="text-xs text-gray-500">WireGuard</span>
            <span class="text-xs" :class="status.wireguard_installed ? 'text-green-400' : 'text-red-400'">
              {{ status.wireguard_installed ? 'Installed' : 'Not found' }}
            </span>
          </div>
        </div>
        <p v-else class="text-xs text-gray-500">No configuration loaded</p>
      </div>

      <!-- Change Config -->
      <div class="bg-gray-800/50 rounded-xl p-4">
        <h3 class="text-sm font-medium text-white mb-2">Change Configuration</h3>
        <input ref="fileInput" type="file" class="hidden" accept=".conf" @change="handleFileSelect" />
        <div class="flex gap-2">
          <button @click="($refs.fileInput as HTMLInputElement)?.click()"
            class="flex-1 py-2 text-xs font-medium bg-primary-500/20 text-primary-300 hover:bg-primary-500/30 rounded-lg transition-colors">
            Import New Config
          </button>
          <button @click="clearConfig" :disabled="!status?.config_loaded"
            class="flex-1 py-2 text-xs font-medium bg-gray-700 text-gray-400 hover:text-gray-300 rounded-lg transition-colors disabled:opacity-40">
            Clear Config
          </button>
        </div>
        <p v-if="message" class="text-xs mt-2 text-center" :class="messageError ? 'text-red-400' : 'text-green-400'">{{ message }}</p>
      </div>

      <!-- About -->
      <div class="bg-gray-800/50 rounded-xl p-4">
        <h3 class="text-sm font-medium text-white mb-2">About</h3>
        <div class="space-y-1">
          <div class="flex justify-between">
            <span class="text-xs text-gray-500">App</span>
            <span class="text-xs text-gray-300">Privycs VPN Client</span>
          </div>
          <div class="flex justify-between">
            <span class="text-xs text-gray-500">Version</span>
            <span class="text-xs text-gray-300">0.7.7</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { vpn, type VpnStatus } from '@/services/daemon'

const props = defineProps<{ status: VpnStatus | null }>()
const emit = defineEmits(['refresh'])
const fileInput = ref<HTMLInputElement | null>(null)
const message = ref('')
const messageError = ref(false)

async function clearConfig() {
  message.value = ''
  try {
    if (props.status?.connected) {
      await vpn.disconnect()
    }
    await vpn.clearConfig()
    message.value = 'Configuration cleared'
    messageError.value = false
    emit('refresh')
  } catch (e: any) {
    message.value = e?.toString() || 'Failed'
    messageError.value = true
  }
}

function handleFileSelect(e: Event) {
  const input = e.target as HTMLInputElement
  if (!input.files?.length) return
  const file = input.files[0]
  message.value = ''

  const reader = new FileReader()
  reader.onload = async () => {
    try {
      await vpn.importConfig(reader.result as string, file.name)
      message.value = `Imported: ${file.name}`
      messageError.value = false
      emit('refresh')
    } catch (e: any) {
      message.value = e?.toString() || 'Import failed'
      messageError.value = true
    }
  }
  reader.readAsText(file)
}
</script>

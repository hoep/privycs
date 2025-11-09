<template>
  <div class="bg-white dark:bg-gray-800 rounded-lg shadow border border-gray-200 dark:border-gray-700 p-6">
    <!-- Header -->
    <div class="flex items-center space-x-3 mb-6">
      <div class="flex-shrink-0">
        <div :class="[
          'w-10 h-10 rounded-lg flex items-center justify-center',
          isEnabled ? 'bg-red-600' : 'bg-gray-400 dark:bg-gray-600'
        ]">
          <ShieldExclamationIcon class="w-6 h-6 text-white" />
        </div>
      </div>
      <div>
        <h3 class="text-lg font-semibold text-gray-900 dark:text-white">
          Kill Switch
        </h3>
        <p class="text-sm text-gray-500 dark:text-gray-400">
          {{ isEnabled ? 'Active - Network protected' : 'Inactive' }}
        </p>
      </div>
    </div>

    <!-- Configuration (only shown when configuration exists) -->
    <div v-if="config" class="space-y-4">
      <!-- Mode Selection -->
      <div>
        <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
          Protection Mode
        </label>
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
          <button
            v-for="mode in modes"
            :key="mode.value"
            @click="selectMode(mode.value)"
            :disabled="loading"
            type="button"
            :class="[
              config.mode === mode.value
                ? 'bg-red-50 dark:bg-red-900/20 border-red-600 dark:border-red-500 ring-2 ring-red-600 dark:ring-red-500'
                : 'bg-white dark:bg-gray-700 border-gray-300 dark:border-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600',
              'relative flex cursor-pointer rounded-lg border p-4 focus:outline-none transition-all',
              loading ? 'opacity-50 cursor-not-allowed' : ''
            ]"
          >
            <div class="flex flex-1 flex-col">
              <span :class="[
                config.mode === mode.value ? 'text-red-900 dark:text-red-100' : 'text-gray-900 dark:text-white',
                'block text-sm font-medium'
              ]">
                {{ mode.label }}
              </span>
              <span :class="[
                config.mode === mode.value ? 'text-red-700 dark:text-red-300' : 'text-gray-500 dark:text-gray-400',
                'mt-1 flex items-center text-xs'
              ]">
                {{ mode.description }}
              </span>
            </div>
            <CheckCircleIcon
              v-if="config.mode === mode.value"
              class="h-5 w-5 text-red-600 dark:text-red-400"
              aria-hidden="true"
            />
          </button>
        </div>
      </div>

      <!-- Advanced Settings Toggle -->
      <div class="border-t border-gray-200 dark:border-gray-700 pt-4">
        <button
          @click="showAdvanced = !showAdvanced"
          type="button"
          class="flex items-center justify-between w-full text-sm font-medium text-gray-700 dark:text-gray-300 hover:text-gray-900 dark:hover:text-white transition-colors"
        >
          <span>Advanced Settings</span>
          <ChevronDownIcon
            :class="[
              showAdvanced ? 'rotate-180' : '',
              'h-5 w-5 transition-transform'
            ]"
          />
        </button>

        <!-- Advanced Settings Panel -->
        <Transition
          enter-active-class="transition duration-200 ease-out"
          enter-from-class="transform scale-95 opacity-0"
          enter-to-class="transform scale-100 opacity-100"
          leave-active-class="transition duration-150 ease-in"
          leave-from-class="transform scale-100 opacity-100"
          leave-to-class="transform scale-95 opacity-0"
        >
          <div v-if="showAdvanced" class="mt-4 space-y-4">
            <!-- Protection Options -->
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <label class="relative flex items-start">
                <div class="flex h-6 items-center">
                  <input
                    v-model="config.allow_lan"
                    @change="updateConfig"
                    type="checkbox"
                    class="h-4 w-4 rounded border-gray-300 dark:border-gray-600 text-red-600 focus:ring-red-600 dark:bg-gray-700"
                  />
                </div>
                <div class="ml-3 text-sm leading-6">
                  <span class="font-medium text-gray-900 dark:text-white">Allow LAN</span>
                  <p class="text-gray-500 dark:text-gray-400 text-xs">Local network access</p>
                </div>
              </label>

              <label class="relative flex items-start">
                <div class="flex h-6 items-center">
                  <input
                    v-model="config.leak_protection"
                    @change="updateConfig"
                    type="checkbox"
                    class="h-4 w-4 rounded border-gray-300 dark:border-gray-600 text-red-600 focus:ring-red-600 dark:bg-gray-700"
                  />
                </div>
                <div class="ml-3 text-sm leading-6">
                  <span class="font-medium text-gray-900 dark:text-white">Leak Protection</span>
                  <p class="text-gray-500 dark:text-gray-400 text-xs">Block all leaks</p>
                </div>
              </label>

              <label class="relative flex items-start">
                <div class="flex h-6 items-center">
                  <input
                    v-model="config.ipv6_protection"
                    @change="updateConfig"
                    type="checkbox"
                    class="h-4 w-4 rounded border-gray-300 dark:border-gray-600 text-red-600 focus:ring-red-600 dark:bg-gray-700"
                  />
                </div>
                <div class="ml-3 text-sm leading-6">
                  <span class="font-medium text-gray-900 dark:text-white">IPv6 Protection</span>
                  <p class="text-gray-500 dark:text-gray-400 text-xs">Block IPv6 leaks</p>
                </div>
              </label>

              <label class="relative flex items-start">
                <div class="flex h-6 items-center">
                  <input
                    v-model="config.dns_leak_protection"
                    @change="updateConfig"
                    type="checkbox"
                    class="h-4 w-4 rounded border-gray-300 dark:border-gray-600 text-red-600 focus:ring-red-600 dark:bg-gray-700"
                  />
                </div>
                <div class="ml-3 text-sm leading-6">
                  <span class="font-medium text-gray-900 dark:text-white">DNS Protection</span>
                  <p class="text-gray-500 dark:text-gray-400 text-xs">Block DNS leaks</p>
                </div>
              </label>

              <label class="relative flex items-start">
                <div class="flex h-6 items-center">
                  <input
                    v-model="config.webrtc_protection"
                    @change="updateConfig"
                    type="checkbox"
                    class="h-4 w-4 rounded border-gray-300 dark:border-gray-600 text-red-600 focus:ring-red-600 dark:bg-gray-700"
                  />
                </div>
                <div class="ml-3 text-sm leading-6">
                  <span class="font-medium text-gray-900 dark:text-white">WebRTC Protection</span>
                  <p class="text-gray-500 dark:text-gray-400 text-xs">Block WebRTC leaks</p>
                </div>
              </label>

              <label class="relative flex items-start">
                <div class="flex h-6 items-center">
                  <input
                    v-model="config.auto_reconnect"
                    @change="updateConfig"
                    type="checkbox"
                    class="h-4 w-4 rounded border-gray-300 dark:border-gray-600 text-red-600 focus:ring-red-600 dark:bg-gray-700"
                  />
                </div>
                <div class="ml-3 text-sm leading-6">
                  <span class="font-medium text-gray-900 dark:text-white">Auto Reconnect</span>
                  <p class="text-gray-500 dark:text-gray-400 text-xs">Reconnect automatically</p>
                </div>
              </label>
            </div>

            <!-- Whitelist/Blacklist Management Button -->
            <button
              @click="$emit('show-whitelist')"
              type="button"
              class="w-full inline-flex justify-center items-center px-4 py-2 border border-gray-300 dark:border-gray-600 shadow-sm text-sm font-medium rounded-md text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-700 hover:bg-gray-50 dark:hover:bg-gray-600 focus:outline-none focus:ring-2 focus:ring-offset-2 dark:focus:ring-offset-gray-800 focus:ring-red-500 transition-colors"
            >
              <svg class="mr-2 h-5 w-5" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M9 12h3.75M9 15h3.75M9 18h3.75m3 .75H18a2.25 2.25 0 002.25-2.25V6.108c0-1.135-.845-2.098-1.976-2.192a48.424 48.424 0 00-1.123-.08m-5.801 0c-.065.21-.1.433-.1.664 0 .414.336.75.75.75h4.5a.75.75 0 00.75-.75 2.25 2.25 0 00-.1-.664m-5.8 0A2.251 2.251 0 0113.5 2.25H15c1.012 0 1.867.668 2.15 1.586m-5.8 0c-.376.023-.75.05-1.124.08C9.095 4.01 8.25 4.973 8.25 6.108V8.25m0 0H4.875c-.621 0-1.125.504-1.125 1.125v11.25c0 .621.504 1.125 1.125 1.125h9.75c.621 0 1.125-.504 1.125-1.125V9.375c0-.621-.504-1.125-1.125-1.125H8.25zM6.75 12h.008v.008H6.75V12zm0 3h.008v.008H6.75V15zm0 3h.008v.008H6.75V18z" />
              </svg>
              Manage Whitelist / Blacklist
            </button>
          </div>
        </Transition>
      </div>

      <!-- Apply Button -->
      <div class="flex items-center justify-end gap-3 pt-4 border-t border-gray-200 dark:border-gray-700">
        <button
          v-if="isEnabled"
          @click="disableKillSwitch"
          :disabled="loading"
          type="button"
          class="inline-flex items-center px-4 py-2 border border-gray-300 dark:border-gray-600 shadow-sm text-sm font-medium rounded-md text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-700 hover:bg-gray-50 dark:hover:bg-gray-600 focus:outline-none focus:ring-2 focus:ring-offset-2 dark:focus:ring-offset-gray-800 focus:ring-red-500 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
        >
          <svg class="-ml-1 mr-2 h-5 w-5" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" d="M5.25 5.25l13.5 13.5m-13.5 0l13.5-13.5" />
          </svg>
          Disable Kill Switch
        </button>
        <button
          @click="applySettings"
          :disabled="loading"
          type="button"
          class="inline-flex items-center px-4 py-2 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-red-600 hover:bg-red-700 focus:outline-none focus:ring-2 focus:ring-offset-2 dark:focus:ring-offset-gray-800 focus:ring-red-500 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
        >
          <CheckCircleIcon class="-ml-1 mr-2 h-5 w-5" />
          {{ isEnabled ? 'Apply & Save' : 'Enable & Apply' }}
        </button>
      </div>
    </div>

    <!-- Initial Setup (when no config exists) -->
    <div v-else class="text-center py-8">
      <ShieldExclamationIcon class="mx-auto h-12 w-12 text-gray-400 dark:text-gray-600" />
      <h3 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">No Kill Switch Configuration</h3>
      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
        Create a kill switch configuration to protect your connection
      </p>
      <div class="mt-6">
        <button
          @click="createInitialConfig"
          :disabled="loading"
          type="button"
          class="inline-flex items-center rounded-md bg-red-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-red-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-red-600 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
        >
          <svg class="-ml-0.5 mr-1.5 h-5 w-5" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
            <path d="M10.75 4.75a.75.75 0 00-1.5 0v4.5h-4.5a.75.75 0 000 1.5h4.5v4.5a.75.75 0 001.5 0v-4.5h4.5a.75.75 0 000-1.5h-4.5v-4.5z" />
          </svg>
          Enable Kill Switch
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { ShieldExclamationIcon, CheckCircleIcon, ChevronDownIcon } from '@heroicons/vue/24/outline'
import { useKillSwitchStore } from '@/stores/killSwitch'
import { useToast } from '@/composables/useToast'

const props = defineProps({
  interfaceId: {
    type: String,
    required: true
  }
})

const emit = defineEmits(['show-whitelist', 'config-updated'])

const killSwitchStore = useKillSwitchStore()
const { showToast } = useToast()
const loading = ref(false)
const showAdvanced = ref(false)
const config = ref(null)

const modes = [
  {
    value: 'strict',
    label: 'Strict',
    description: 'Block all non-VPN traffic'
  },
  {
    value: 'relaxed',
    label: 'Relaxed',
    description: 'Allow LAN, block internet'
  },
  {
    value: 'custom',
    label: 'Custom',
    description: 'Custom rules'
  }
]

const isEnabled = computed(() => config.value?.enabled || false)

async function loadConfig() {
  loading.value = true
  try {
    const result = await killSwitchStore.fetchByInterface(props.interfaceId)
    config.value = result
  } catch (error) {
    // 404 is expected when no config exists yet - handle silently
    if (error.response?.status !== 404) {
      console.error('[KillSwitch] Failed to load config:', error)
      showToast(`Failed to load kill switch configuration: ${error.message}`, 'error')
    }
    // For 404: config.value remains null, which is fine
  } finally {
    loading.value = false
  }
}

async function createInitialConfig() {
  loading.value = true
  try {
    console.log('[KillSwitch] Creating initial config for interface:', props.interfaceId)
    const response = await killSwitchStore.createConfiguration({
      interface_id: parseInt(props.interfaceId),
      mode: 'strict',
      enabled: false,
      allow_lan: true,
      allow_loopback: true,
      leak_protection: true,
      ipv6_protection: true,
      dns_leak_protection: true,
      webrtc_protection: false,
      auto_reconnect: false,
      reconnect_interval: 30,
      reconnect_max_attempts: 5,
      allowed_subnets: [],
      blocked_subnets: [],
      allowed_ports: [],
      blocked_ports: [],
      dns_servers: []
    })
    console.log('[KillSwitch] Config created:', response)
    config.value = response.kill_switch_config
    showToast('Kill switch configuration created successfully', 'success')
    emit('config-updated', config.value)
  } catch (error) {
    console.error('[KillSwitch] Failed to create config:', error)
    const errorMsg = error.response?.data?.error || error.message || 'Unknown error'
    showToast(`Failed to create kill switch: ${errorMsg}`, 'error')
  } finally {
    loading.value = false
  }
}

async function applySettings() {
  // If no config exists yet, create it first
  if (!config.value) {
    await createInitialConfig()
    if (!config.value) return // Still no config after creation attempt
  }

  loading.value = true
  try {
    // First update the configuration
    console.log('[KillSwitch] Applying settings:', config.value)
    await killSwitchStore.updateConfiguration(config.value.id, config.value)

    // ALWAYS enable kill switch to ensure iptables rules are applied
    // This is idempotent - it's safe to call even if already enabled
    console.log('[KillSwitch] Enabling kill switch (applying iptables rules)')
    await killSwitchStore.enableKillSwitch(config.value.id)

    if (!isEnabled.value) {
      showToast('Kill switch enabled - Network protected', 'success')
    } else {
      showToast('Kill switch configuration applied successfully', 'success')
    }

    await loadConfig()
    emit('config-updated', config.value)
  } catch (error) {
    console.error('[KillSwitch] Failed to apply settings:', error)
    const errorMsg = error.response?.data?.error || error.message || 'Unknown error'
    showToast(`Failed to apply settings: ${errorMsg}`, 'error')
  } finally {
    loading.value = false
  }
}

async function disableKillSwitch() {
  if (!config.value) return

  loading.value = true
  try {
    console.log('[KillSwitch] Disabling kill switch')
    await killSwitchStore.disableKillSwitch(config.value.id)
    await loadConfig()
    showToast('Kill switch disabled', 'success')
    emit('config-updated', config.value)
  } catch (error) {
    console.error('[KillSwitch] Failed to disable:', error)
    const errorMsg = error.response?.data?.error || error.message || 'Unknown error'
    showToast(`Failed to disable kill switch: ${errorMsg}`, 'error')
  } finally {
    loading.value = false
  }
}

async function selectMode(mode) {
  // If no config exists yet, create it first
  if (!config.value) {
    await createInitialConfig()
    if (!config.value) return // Still no config after creation attempt
  }

  if (config.value.mode === mode) return

  loading.value = true
  try {
    console.log('[KillSwitch] Updating mode to:', mode)
    const updatedConfig = { ...config.value, mode }
    await killSwitchStore.updateConfiguration(config.value.id, updatedConfig)
    await loadConfig()
    showToast(`Mode updated to ${mode}`, 'success')
    emit('config-updated', config.value)
  } catch (error) {
    console.error('[KillSwitch] Failed to update mode:', error)
    const errorMsg = error.response?.data?.error || error.message || 'Unknown error'
    showToast(`Failed to update mode: ${errorMsg}`, 'error')
  } finally {
    loading.value = false
  }
}

async function updateConfig() {
  if (!config.value) return

  loading.value = true
  try {
    console.log('[KillSwitch] Updating config:', config.value)
    await killSwitchStore.updateConfiguration(config.value.id, config.value)
    showToast('Configuration updated', 'success')
    emit('config-updated', config.value)
  } catch (error) {
    console.error('[KillSwitch] Failed to update config:', error)
    const errorMsg = error.response?.data?.error || error.message || 'Unknown error'
    showToast(`Failed to update configuration: ${errorMsg}`, 'error')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  loadConfig()
})
</script>

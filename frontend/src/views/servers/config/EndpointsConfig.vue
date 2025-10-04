<template>
  <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
    <div class="mb-6">
      <h2 class="text-2xl font-bold text-gray-900 dark:text-white">Public Endpoint Configuration</h2>
      <p class="mt-2 text-sm text-gray-600 dark:text-gray-400">
        Configure public IPv4, IPv6 or FQDN for WireGuard peer endpoint generation
      </p>
    </div>

    <div class="space-y-6">
      <!-- Endpoint Fields -->
      <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
        <!-- Public IPv4 -->
        <div>
          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
            Public IPv4 Address
          </label>
          <input
            v-model="endpoints.ipv4"
            type="text"
            placeholder="203.0.113.42"
            class="w-full rounded-lg border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-900 px-4 py-2.5 text-gray-900 dark:text-white focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500/20"
          />
        </div>

        <!-- Public IPv6 -->
        <div>
          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
            Public IPv6 Address
          </label>
          <input
            v-model="endpoints.ipv6"
            type="text"
            placeholder="2001:db8::1"
            class="w-full rounded-lg border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-900 px-4 py-2.5 text-gray-900 dark:text-white focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500/20"
          />
        </div>

        <!-- Public FQDN -->
        <div>
          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
            Public FQDN (Domain Name)
          </label>
          <input
            v-model="endpoints.fqdn"
            type="text"
            placeholder="vpn.example.com"
            class="w-full rounded-lg border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-900 px-4 py-2.5 text-gray-900 dark:text-white focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500/20"
          />
        </div>

        <!-- Endpoint Preference -->
        <div>
          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
            Preferred Endpoint
          </label>
          <select
            v-model="endpoints.preference"
            class="w-full rounded-lg border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-900 px-4 py-2.5 text-gray-900 dark:text-white focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500/20"
          >
            <option value="auto">Auto (Prefer FQDN → IPv4 → IPv6)</option>
            <option value="fqdn">FQDN Only</option>
            <option value="ipv4">IPv4 Only</option>
            <option value="ipv6">IPv6 Only</option>
          </select>
        </div>
      </div>

      <!-- Info Box -->
      <div class="bg-blue-50 dark:bg-blue-900/20 rounded-lg p-4 border border-blue-200 dark:border-blue-800">
        <div class="flex items-start space-x-3">
          <InformationCircleIcon class="w-5 h-5 text-blue-600 dark:text-blue-400 mt-0.5 flex-shrink-0" />
          <div class="text-sm text-blue-700 dark:text-blue-300">
            <p class="font-medium mb-1">Auto-Detection Enabled</p>
            <p>
              These values are used as WireGuard peer endpoints when generating client configurations.
              The agent will auto-detect public IPs on startup and update these values automatically.
            </p>
          </div>
        </div>
      </div>

      <!-- Action Buttons -->
      <div class="flex justify-end space-x-3 pt-4 border-t border-gray-200 dark:border-gray-700">
        <button
          @click="resetToDefaults"
          class="px-4 py-2 border border-gray-300 dark:border-gray-600 rounded-lg text-sm font-medium text-gray-700 dark:text-gray-200 bg-white dark:bg-gray-800 hover:bg-gray-50 dark:hover:bg-gray-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 transition-colors"
        >
          Reset to Defaults
        </button>
        <button
          @click="saveConfiguration"
          :disabled="isSaving"
          class="px-6 py-2 border border-transparent rounded-lg shadow-sm text-sm font-medium text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
        >
          <span v-if="isSaving">Saving...</span>
          <span v-else>Save Configuration</span>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { InformationCircleIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api.js'
import { useToast } from '@/composables/useToast'

const toast = useToast()

const props = defineProps<{
  serverId: string
}>()

const endpoints = ref({
  ipv4: '',
  ipv6: '',
  fqdn: '',
  preference: 'auto'
})

const isSaving = ref(false)

const loadConfiguration = async () => {
  try {
    const response = await apiRequest(`/api/v1/admin/agent/${props.serverId}/config`)
    if (response.agent) {
      endpoints.value = {
        ipv4: response.agent.public_ipv4 || '',
        ipv6: response.agent.public_ipv6 || '',
        fqdn: response.agent.public_fqdn || '',
        preference: response.agent.endpoint_preference || 'auto'
      }
    }
  } catch (error) {
    console.error('Failed to load configuration:', error)
  }
}

const saveConfiguration = async () => {
  isSaving.value = true
  try {
    await apiRequest(`/api/v1/admin/agent/${props.serverId}/endpoints`, {
      method: 'POST',
      data: {
        public_ipv4: endpoints.value.ipv4 || null,
        public_ipv6: endpoints.value.ipv6 || null,
        public_fqdn: endpoints.value.fqdn || null,
        endpoint_preference: endpoints.value.preference || 'auto'
      }
    })

    // Emit event to notify parent component to refresh server data
    window.dispatchEvent(new CustomEvent('endpoint-config-updated', {
      detail: {
        agentId: props.serverId,
        public_ipv4: endpoints.value.ipv4,
        public_ipv6: endpoints.value.ipv6,
        public_fqdn: endpoints.value.fqdn,
        endpoint_preference: endpoints.value.preference
      }
    }))

    toast.success('Configuration saved successfully!')
  } catch (error) {
    console.error('Failed to save configuration:', error)
    toast.error('Failed to save configuration: ' + (error.message || 'Unknown error'))
  } finally {
    isSaving.value = false
  }
}

const resetToDefaults = () => {
  if (confirm('Reset to default values?')) {
    endpoints.value = {
      ipv4: '',
      ipv6: '',
      fqdn: '',
      preference: 'auto'
    }
  }
}

onMounted(() => {
  loadConfiguration()
})
</script>

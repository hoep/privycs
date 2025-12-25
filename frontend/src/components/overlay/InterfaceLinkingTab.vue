<template>
  <div>
    <div class="mb-6">
      <h3 class="text-lg font-medium text-gray-900 dark:text-white">Interface to Provider Linking</h3>
      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
        Link server interfaces to overlay providers for traffic routing.
      </p>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="flex justify-center items-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
    </div>

    <!-- Empty State -->
    <div v-else-if="interfaces.length === 0" class="text-center py-12 bg-white dark:bg-gray-800 rounded-lg border border-gray-200 dark:border-gray-700">
      <ServerIcon class="mx-auto h-12 w-12 text-gray-400" />
      <h3 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">No interfaces</h3>
      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Create an interface with overlay_clients role to get started.</p>
    </div>

    <!-- Interface List -->
    <div v-else class="space-y-4">
      <div
        v-for="iface in interfaces"
        :key="iface.id"
        class="bg-white dark:bg-gray-800 rounded-lg border border-gray-200 dark:border-gray-700 p-4"
      >
        <div class="flex items-center justify-between">
          <div class="flex items-center gap-4">
            <div class="w-10 h-10 bg-secondary-100 dark:bg-secondary-900/30 rounded-lg flex items-center justify-center">
              <ServerIcon class="h-5 w-5 text-secondary-600 dark:text-secondary-400" />
            </div>
            <div>
              <h4 class="font-medium text-gray-900 dark:text-white">{{ iface.interface_name }}</h4>
              <p class="text-sm text-gray-500 dark:text-gray-400">
                {{ iface.agent_id }} - {{ iface.interface_role }}
              </p>
            </div>
          </div>
          <div class="flex items-center gap-3">
            <!-- Current Provider Link -->
            <div v-if="iface.linked_provider" class="flex items-center gap-2 px-3 py-1.5 bg-success-50 dark:bg-success-900/20 rounded-lg">
              <GlobeAltIcon class="h-4 w-4 text-success-600 dark:text-success-400" />
              <span class="text-sm text-success-700 dark:text-success-300">{{ iface.linked_provider.name }}</span>
              <button
                @click="unlinkProvider(iface)"
                class="ml-2 text-success-600 dark:text-success-400 hover:text-success-800"
                title="Unlink"
              >
                <XMarkIcon class="h-4 w-4" />
              </button>
            </div>
            <div v-else class="text-sm text-gray-500 dark:text-gray-400">No provider linked</div>

            <!-- Link Button -->
            <button
              @click="openLinkModal(iface)"
              class="inline-flex items-center px-3 py-1.5 text-sm font-medium rounded-md bg-primary-600 text-white hover:bg-primary-500"
            >
              <LinkIcon class="h-4 w-4 mr-1.5" />
              {{ iface.linked_provider ? 'Change' : 'Link' }}
            </button>
          </div>
        </div>

        <!-- Routing Policy -->
        <div class="mt-4 pt-4 border-t border-gray-200 dark:border-gray-700">
          <div class="flex items-center gap-4">
            <label class="text-sm font-medium text-gray-700 dark:text-gray-300">Routing Policy:</label>
            <select
              v-model="iface.routing_policy"
              @change="updateRoutingPolicy(iface)"
              class="rounded-md border-0 py-1 text-sm text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-primary-600 bg-white dark:bg-gray-700 dark:text-white dark:ring-gray-600"
            >
              <option value="lowest_latency">Lowest Latency</option>
              <option value="round_robin">Round Robin</option>
              <option value="geo_nearest">Geo Nearest</option>
              <option value="manual">Manual</option>
            </select>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import {
  ServerIcon,
  GlobeAltIcon,
  LinkIcon,
  XMarkIcon
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'

const loading = ref(false)
const interfaces = ref([])

const loadInterfaces = async () => {
  loading.value = true
  try {
    // Load WireGuard interfaces with overlay_clients role
    const wgResponse = await apiRequest('/api/v1/wireguard/interfaces?role=overlay_clients')
    const wgInterfaces = (wgResponse.interfaces || []).map(i => ({ ...i, protocol: 'wireguard' }))

    // Load OpenVPN interfaces with overlay_clients role
    let ovpnInterfaces = []
    try {
      const ovpnResponse = await apiRequest('/api/v1/openvpn/interfaces?role=overlay_clients')
      ovpnInterfaces = (ovpnResponse.interfaces || []).map(i => ({ ...i, protocol: 'openvpn' }))
    } catch {
      // OpenVPN API might not support this filter yet
    }

    interfaces.value = [...wgInterfaces, ...ovpnInterfaces]
  } catch (err) {
    console.error('Failed to load interfaces:', err)
    interfaces.value = []
  } finally {
    loading.value = false
  }
}

const openLinkModal = (iface) => {
  console.log('Open link modal for:', iface)
  // TODO: Implement link modal
}

const unlinkProvider = async (iface) => {
  if (!confirm('Unlink this provider?')) return
  try {
    await apiRequest(`/api/v1/overlay/interfaces/${iface.id}/unlink`, { method: 'POST' })
    await loadInterfaces()
  } catch (err) {
    console.error('Failed to unlink provider:', err)
  }
}

const updateRoutingPolicy = async (iface) => {
  try {
    await apiRequest(`/api/v1/overlay/interfaces/${iface.id}/routing-policy`, {
      method: 'PUT',
      body: JSON.stringify({ policy: iface.routing_policy })
    })
  } catch (err) {
    console.error('Failed to update routing policy:', err)
  }
}

onMounted(() => {
  loadInterfaces()
})
</script>

<template>
  <div>
    <div class="mb-6">
      <h3 class="text-lg font-medium text-text">Interface to Provider Linking</h3>
      <p class="mt-1 text-sm text-text-secondary">
        Link server interfaces to overlay providers for traffic routing.
      </p>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="flex justify-center items-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
    </div>

    <!-- Empty State -->
    <div v-else-if="interfaces.length === 0" class="text-center py-12 card">
      <ServerIcon class="mx-auto h-12 w-12 text-text-tertiary" />
      <h3 class="mt-2 text-sm font-semibold text-text">No interfaces</h3>
      <p class="mt-1 text-sm text-text-secondary">Create an interface with overlay_clients role to get started.</p>
    </div>

    <!-- Interface List -->
    <div v-else class="space-y-4">
      <div
        v-for="iface in interfaces"
        :key="iface.id"
        class="card p-4"
      >
        <div class="flex items-center justify-between">
          <div class="flex items-center gap-4">
            <div class="w-10 h-10 bg-primary-100 dark:bg-primary-900/30 rounded-lg flex items-center justify-center">
              <ServerIcon class="h-5 w-5 text-primary-600 dark:text-primary-400" />
            </div>
            <div>
              <h4 class="font-medium text-text">{{ iface.interface_name }}</h4>
              <p class="text-sm text-text-secondary">
                {{ iface.agent_id }} - {{ iface.interface_role }}
              </p>
            </div>
          </div>
          <div class="flex items-center gap-3">
            <!-- Current Provider Link -->
            <div v-if="iface.linked_provider" class="flex items-center gap-2 px-3 py-1.5 bg-primary-50 dark:bg-primary-900/20 rounded-lg">
              <GlobeAltIcon class="h-4 w-4 text-primary-600 dark:text-primary-400" />
              <span class="text-sm text-success-700 dark:text-success-300">{{ iface.linked_provider.name }}</span>
              <AppTooltip text="Unlink">
              <button
                @click="unlinkProvider(iface)"
                class="ml-2 text-primary-600 dark:text-primary-400 hover:text-success-800"
               
              >
                <XMarkIcon class="h-4 w-4" />
              </button>
              </AppTooltip>
            </div>
            <div v-else class="text-sm text-text-secondary">No provider linked</div>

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
        <div class="mt-4 pt-4 border-t border-border">
          <div class="flex items-center gap-4">
            <label class="text-sm font-medium text-text">Routing Policy:</label>
            <AppListbox
              v-model="iface.routing_policy"
              @update:model-value="updateRoutingPolicy(iface)"
              :options="[
                { value: 'lowest_latency', label: 'Lowest Latency' },
                { value: 'round_robin', label: 'Round Robin' },
                { value: 'geo_nearest', label: 'Geo Nearest' },
                { value: 'manual', label: 'Manual' },
              ]"
              placeholder="Select policy..."
              button-class="min-w-[10rem]"
            />
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, onMounted } from 'vue'
import {
  ServerIcon,
  GlobeAltIcon,
  LinkIcon,
  XMarkIcon
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import { useDialog } from '@/composables/useDialog'
import AppListbox from '@/components/ui/AppListbox.vue'
import { useToast } from '@/composables/useToast'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const { showConfirm } = useDialog()
const { showToast } = useToast()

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
  // TODO: Implement link modal
}

const unlinkProvider = async (iface) => {
  const confirmed = await showConfirm({
    title: tr('Unlink Provider'),
    message: tr('Are you sure you want to unlink this provider?'),
    confirmText: tr('Unlink'),
    cancelText: tr('Cancel'),
    danger: true
  })
  if (!confirmed) return
  try {
    await apiRequest(`/api/v1/overlay/interfaces/${iface.id}/unlink`, { method: 'POST' })
    await loadInterfaces()
  } catch (err) {
    console.error('Failed to unlink provider:', err)
    showToast(tr('Failed to unlink provider'), 'error')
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

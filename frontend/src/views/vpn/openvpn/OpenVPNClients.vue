<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <router-link
              to="/vpn"
              class="p-2 hover:bg-gray-100 dark:hover:bg-gray-800 rounded-lg transition-colors"
            >
              <svg class="h-5 w-5 text-gray-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M10.5 19.5L3 12m0 0l7.5-7.5M3 12h18" />
              </svg>
            </router-link>
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-blue-600 rounded-lg flex items-center justify-center">
                <UsersIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
                  OpenVPN Clients
                </h1>
                <p class="text-sm text-gray-600 dark:text-gray-400">
                  Manage OpenVPN client certificates and connections
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <span class="inline-flex items-center rounded-md bg-indigo-50 dark:bg-indigo-900/30 px-2.5 py-1 text-xs font-medium text-indigo-700 dark:text-indigo-300 ring-1 ring-inset ring-indigo-700/10">
              OpenVPN
            </span>
            <button
              @click="showCreateModal = true"
              class="inline-flex items-center gap-x-1.5 rounded-md bg-blue-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-blue-500"
            >
              <PlusIcon class="-ml-0.5 h-5 w-5" />
              Create Client
            </button>
          </div>
        </div>
      </div>
    </div>

    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Stats Cards -->
      <div class="grid grid-cols-1 md:grid-cols-4 gap-6 mb-8">
        <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium text-gray-500 dark:text-gray-400">Total Clients</p>
              <p class="mt-2 text-3xl font-bold text-gray-900 dark:text-white">{{ stats.total }}</p>
            </div>
            <div class="p-2.5 bg-blue-100 dark:bg-blue-900/30 rounded-lg">
              <UsersIcon class="h-7 w-7 text-blue-600 dark:text-blue-400" />
            </div>
          </div>
        </div>

        <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium text-gray-500 dark:text-gray-400">Connected</p>
              <p class="mt-2 text-3xl font-bold text-green-600 dark:text-green-400">{{ stats.connected }}</p>
            </div>
            <div class="p-2.5 bg-green-100 dark:bg-green-900/30 rounded-lg">
              <svg class="h-7 w-7 text-green-600 dark:text-green-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M9 12.75L11.25 15 15 9.75M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
            </div>
          </div>
        </div>

        <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium text-gray-500 dark:text-gray-400">Disconnected</p>
              <p class="mt-2 text-3xl font-bold text-gray-600 dark:text-gray-400">{{ stats.disconnected }}</p>
            </div>
            <div class="p-2.5 bg-gray-100 dark:bg-gray-700 rounded-lg">
              <svg class="h-7 w-7 text-gray-600 dark:text-gray-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M18.364 18.364A9 9 0 005.636 5.636m12.728 12.728A9 9 0 015.636 5.636m12.728 12.728L5.636 5.636" />
              </svg>
            </div>
          </div>
        </div>

        <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm font-medium text-gray-500 dark:text-gray-400">Revoked</p>
              <p class="mt-2 text-3xl font-bold text-red-600 dark:text-red-400">{{ stats.revoked }}</p>
            </div>
            <div class="p-2.5 bg-red-100 dark:bg-red-900/30 rounded-lg">
              <svg class="h-7 w-7 text-red-600 dark:text-red-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M18.364 18.364A9 9 0 005.636 5.636m12.728 12.728A9 9 0 015.636 5.636m12.728 12.728L5.636 5.636" />
              </svg>
            </div>
          </div>
        </div>
      </div>

      <!-- Clients List -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
        <div class="px-6 py-4 border-b border-gray-200 dark:border-gray-700">
          <h2 class="text-lg font-semibold text-gray-900 dark:text-white">Clients</h2>
        </div>

        <div v-if="loading" class="p-12 text-center">
          <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-indigo-600 border-r-transparent"></div>
          <p class="mt-4 text-sm text-gray-500 dark:text-gray-400">Loading clients...</p>
        </div>

        <div v-else-if="clients.length === 0" class="p-12 text-center">
          <UsersIcon class="mx-auto h-12 w-12 text-gray-400" />
          <h3 class="mt-2 text-sm font-medium text-gray-900 dark:text-white">No clients</h3>
          <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">OpenVPN clients will appear here once created on an interface.</p>
        </div>

        <div v-else class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
            <thead class="bg-gray-50 dark:bg-gray-900/50">
              <tr>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Client Name</th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Interface</th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">IP Address</th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Type</th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Connection</th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Status</th>
                <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Actions</th>
              </tr>
            </thead>
            <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
              <tr v-for="client in clients" :key="client.id" class="hover:bg-gray-50 dark:hover:bg-gray-700/50">
                <td class="px-6 py-4 whitespace-nowrap">
                  <router-link :to="`/vpn/openvpn/clients/${client.id}`" class="text-sm font-medium text-indigo-600 dark:text-indigo-400 hover:text-indigo-900">
                    {{ client.client_name }}
                  </router-link>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900 dark:text-gray-300">
                  {{ client.interface_id }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm font-mono text-gray-500 dark:text-gray-400">
                  {{ client.assigned_ip || client.virtual_address || '-' }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500 dark:text-gray-400">
                  {{ client.client_type }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span v-if="client.is_connected" class="inline-flex items-center gap-x-1.5">
                    <div class="flex-none rounded-full bg-green-500/20 p-1">
                      <div class="h-1.5 w-1.5 rounded-full bg-green-500"></div>
                    </div>
                    <p class="text-xs leading-5 text-green-700 dark:text-green-400">Connected</p>
                  </span>
                  <span v-else class="inline-flex items-center gap-x-1.5">
                    <div class="flex-none rounded-full bg-gray-500/20 p-1">
                      <div class="h-1.5 w-1.5 rounded-full bg-gray-500"></div>
                    </div>
                    <p class="text-xs leading-5 text-gray-700 dark:text-gray-400">Disconnected</p>
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span v-if="client.certificate_revoked" class="inline-flex items-center rounded-md bg-red-50 dark:bg-red-900/30 px-2 py-1 text-xs font-medium text-red-700 dark:text-red-300 ring-1 ring-inset ring-red-600/20">
                    Revoked
                  </span>
                  <span v-else class="inline-flex items-center rounded-md bg-green-50 dark:bg-green-900/30 px-2 py-1 text-xs font-medium text-green-700 dark:text-green-300 ring-1 ring-inset ring-green-600/20">
                    Valid
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                  <button class="text-indigo-600 hover:text-indigo-900 dark:text-indigo-400 dark:hover:text-indigo-300">
                    Manage
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>

    <!-- Create Client Modal -->
    <div v-if="showCreateModal" class="fixed inset-0 bg-gray-500 bg-opacity-75 flex items-center justify-center z-50 p-4">
      <div class="bg-white dark:bg-gray-800 rounded-lg max-w-2xl w-full mx-4 max-h-[90vh] overflow-y-auto">
        <div class="sticky top-0 bg-white dark:bg-gray-800 px-6 py-4 border-b border-gray-200 dark:border-gray-700">
          <div class="flex items-center justify-between">
            <h3 class="text-lg font-medium text-gray-900 dark:text-white">Create OpenVPN Client</h3>
            <button @click="closeCreateModal" class="text-gray-400 hover:text-gray-500">
              <XMarkIcon class="h-6 w-6" />
            </button>
          </div>
        </div>

        <form @submit.prevent="submitCreate" class="p-6 space-y-6">
          <!-- Interface Selection -->
          <div>
            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
              Interface <span class="text-red-500">*</span>
            </label>
            <select
              v-model="formData.interface_id"
              required
              class="w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-blue-500 focus:ring-blue-500"
            >
              <option value="">Select interface...</option>
            </select>
            <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Select the OpenVPN interface for this client</p>
          </div>

          <!-- Client Name -->
          <div>
            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
              Client Name <span class="text-red-500">*</span>
            </label>
            <input
              v-model="formData.client_name"
              type="text"
              required
              placeholder="client-laptop"
              class="w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-blue-500 focus:ring-blue-500"
            />
          </div>

          <!-- Client Type -->
          <div>
            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
              Client Type <span class="text-red-500">*</span>
            </label>
            <select
              v-model="formData.client_type"
              required
              class="w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-blue-500 focus:ring-blue-500"
            >
              <option value="client">Standard Client</option>
              <option value="server">Server-to-Server</option>
              <option value="mobile">Mobile Device</option>
            </select>
          </div>

          <!-- Network Configuration -->
          <NetworkSelector
            v-model:serverNetworks="formData.server_networks"
            v-model:peerNetworks="formData.peer_networks"
            serverLabel="Networks Behind Server"
            peerLabel="Networks Behind Client"
            serverHelpText="Networks this client can reach through the VPN server"
            peerHelpText="Networks behind this client that the server can route to"
          />

          <!-- User Assignment -->
          <div>
            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
              User ID
            </label>
            <input
              v-model="formData.user_id"
              type="text"
              placeholder="user@example.com"
              class="w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-blue-500 focus:ring-blue-500"
            />
            <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Optional: Assign to specific user</p>
          </div>

          <!-- IP Assignment -->
          <div>
            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
              Static IP Address
            </label>
            <input
              v-model="formData.assigned_ip"
              type="text"
              placeholder="10.8.0.10"
              class="w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-blue-500 focus:ring-blue-500"
            />
            <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Leave empty for dynamic IP assignment</p>
          </div>

          <!-- Certificate Settings -->
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                Certificate Validity (days)
              </label>
              <input
                v-model.number="formData.cert_validity_days"
                type="number"
                min="1"
                placeholder="365"
                class="w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-blue-500 focus:ring-blue-500"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                Key Size
              </label>
              <select
                v-model.number="formData.key_size"
                class="w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-blue-500 focus:ring-blue-500"
              >
                <option :value="2048">2048 bit</option>
                <option :value="3072">3072 bit</option>
                <option :value="4096">4096 bit</option>
              </select>
            </div>
          </div>

          <!-- Actions -->
          <div class="flex justify-end space-x-3 pt-4 border-t border-gray-200 dark:border-gray-700">
            <button
              type="button"
              @click="closeCreateModal"
              class="px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-700 border border-gray-300 dark:border-gray-600 rounded-md hover:bg-gray-50 dark:hover:bg-gray-600"
            >
              Cancel
            </button>
            <button
              type="submit"
              :disabled="creating"
              class="px-4 py-2 text-sm font-medium text-white bg-blue-600 rounded-md hover:bg-blue-500 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {{ creating ? 'Creating...' : 'Create Client' }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { UsersIcon, PlusIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import { getOpenVPNClients, createOpenVPNClient } from '@/services/openvpnApi'
import NetworkSelector from '@/components/peers/NetworkSelector.vue'

const loading = ref(true)
const clients = ref([])
const showCreateModal = ref(false)
const creating = ref(false)

const formData = ref({
  interface_id: '',
  client_name: '',
  client_type: 'client',
  user_id: '',
  assigned_ip: '',
  server_networks: '',
  peer_networks: '',
  cert_validity_days: 365,
  key_size: 4096
})

const stats = ref({
  total: 0,
  connected: 0,
  disconnected: 0,
  revoked: 0
})

const loadClients = async () => {
  try {
    loading.value = true
    const response = await getOpenVPNClients()

    // OpenVPN API returns data directly (not wrapped)
    if (response && response.clients) {
      clients.value = response.clients || []
      stats.value.total = response.total || 0

      // Calculate stats
      stats.value.connected = clients.value.filter(c => c.is_connected).length
      stats.value.disconnected = clients.value.filter(c => !c.is_connected).length
      stats.value.revoked = clients.value.filter(c => c.certificate_revoked).length
    }
  } catch (error) {
    console.error('Failed to load OpenVPN clients:', error)
  } finally {
    loading.value = false
  }
}

const closeCreateModal = () => {
  showCreateModal.value = false
  // Reset form
  formData.value = {
    interface_id: '',
    client_name: '',
    client_type: 'client',
    user_id: '',
    assigned_ip: '',
    server_networks: '',
    peer_networks: '',
    cert_validity_days: 365,
    key_size: 4096
  }
}

const submitCreate = async () => {
  try {
    creating.value = true

    // Map server_networks and peer_networks to OpenVPN API format
    const payload = {
      ...formData.value,
      push_routes: formData.value.server_networks
        ? formData.value.server_networks.split(',').map(n => n.trim()).filter(n => n)
        : [],
      iroutes: formData.value.peer_networks
        ? formData.value.peer_networks.split(',').map(n => n.trim()).filter(n => n)
        : []
    }

    // Remove the fields that are not part of the API
    delete payload.server_networks
    delete payload.peer_networks

    await createOpenVPNClient(payload)

    // Success - reload clients and close modal
    await loadClients()
    closeCreateModal()
  } catch (error) {
    console.error('Failed to create OpenVPN client:', error)
    alert('Failed to create client: ' + (error.message || 'Unknown error'))
  } finally {
    creating.value = false
  }
}

onMounted(() => {
  loadClients()
})
</script>

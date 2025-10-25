<template>
  <div class="space-y-6">
    <!-- Access Control Matrix -->
    <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
      <div class="p-6 border-b border-gray-200 dark:border-gray-700">
        <div class="flex items-center justify-between">
          <div>
            <h2 class="text-lg font-semibold text-gray-900 dark:text-white">Access Control Matrix</h2>
            <p class="text-sm text-gray-600 dark:text-gray-400 mt-1">
              Unified access control for users and groups to networks and network groups
            </p>
          </div>
          <button
            @click="showGrantModal = true"
            class="inline-flex items-center px-4 py-2 bg-green-600 hover:bg-green-700 text-white text-sm font-medium rounded-lg transition-colors"
          >
            <PlusIcon class="h-5 w-5 mr-2" />
            Grant Access
          </button>
        </div>
      </div>

      <!-- Access Grants Table -->
      <div class="p-6">
        <div v-if="loading" class="text-center py-12">
          <div class="inline-block animate-spin rounded-full h-8 w-8 border-b-2 border-green-600"></div>
          <p class="text-sm text-gray-600 dark:text-gray-400 mt-2">Loading access grants...</p>
        </div>

        <div v-else-if="accessGrants.length === 0" class="text-center py-12">
          <ShieldCheckIcon class="mx-auto h-12 w-12 text-gray-400" />
          <p class="text-sm text-gray-600 dark:text-gray-400 mt-2">No access grants yet</p>
          <p class="text-xs text-gray-500 dark:text-gray-500 mt-1">Grant access to users or groups</p>
        </div>

        <div v-else class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
            <thead class="bg-gray-50 dark:bg-gray-900/50">
              <tr>
                <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  Subject
                </th>
                <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  Object
                </th>
                <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  Access Type
                </th>
                <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  Priority
                </th>
                <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  Expires
                </th>
                <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  Actions
                </th>
              </tr>
            </thead>
            <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
              <tr v-for="grant in accessGrants" :key="grant.id" class="hover:bg-gray-50 dark:hover:bg-gray-900/50">
                <td class="px-4 py-3 whitespace-nowrap">
                  <div class="flex items-center">
                    <UserIcon v-if="grant.user_id" class="h-4 w-4 text-blue-500 mr-2" />
                    <UserGroupIcon v-else-if="grant.user_group_id" class="h-4 w-4 text-green-500 mr-2" />
                    <GlobeAltIcon v-else class="h-4 w-4 text-purple-500 mr-2" />
                    <div>
                      <p class="text-sm font-medium text-gray-900 dark:text-white">
                        {{ getSubjectName(grant) }}
                      </p>
                      <p class="text-xs text-gray-500 dark:text-gray-400">
                        {{ getSubjectType(grant) }}
                      </p>
                    </div>
                  </div>
                </td>
                <td class="px-4 py-3 whitespace-nowrap">
                  <div class="flex items-center">
                    <ServerIcon v-if="grant.network_id" class="h-4 w-4 text-blue-500 mr-2" />
                    <FolderIcon v-else-if="grant.network_group_id" class="h-4 w-4 text-green-500 mr-2" />
                    <GlobeAltIcon v-else class="h-4 w-4 text-purple-500 mr-2" />
                    <div>
                      <p class="text-sm font-medium text-gray-900 dark:text-white">
                        {{ getObjectName(grant) }}
                      </p>
                      <p class="text-xs text-gray-500 dark:text-gray-400">
                        {{ getObjectType(grant) }}
                      </p>
                    </div>
                  </div>
                </td>
                <td class="px-4 py-3 whitespace-nowrap">
                  <span
                    :class="[
                      'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium',
                      grant.access_type === 'full' && 'bg-green-100 text-green-800 dark:bg-green-900/30 dark:text-green-400',
                      grant.access_type === 'restricted' && 'bg-yellow-100 text-yellow-800 dark:bg-yellow-900/30 dark:text-yellow-400',
                      grant.access_type === 'deny' && 'bg-red-100 text-red-800 dark:bg-red-900/30 dark:text-red-400'
                    ]"
                  >
                    {{ grant.access_type }}
                  </span>
                </td>
                <td class="px-4 py-3 whitespace-nowrap text-sm text-gray-900 dark:text-white">
                  {{ grant.priority || 100 }}
                </td>
                <td class="px-4 py-3 whitespace-nowrap text-sm text-gray-500 dark:text-gray-400">
                  {{ grant.expires_at ? formatDate(grant.expires_at) : 'Never' }}
                </td>
                <td class="px-4 py-3 whitespace-nowrap text-right text-sm font-medium">
                  <button
                    @click="revokeAccess(grant)"
                    class="text-red-600 hover:text-red-900 dark:text-red-400 dark:hover:text-red-300"
                  >
                    Revoke
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>

    <!-- Grant Access Modal -->
    <TransitionRoot :show="showGrantModal" as="template">
      <Dialog as="div" class="relative z-50" @close="showGrantModal = false">
        <TransitionChild
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-10 overflow-y-auto">
          <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
            <TransitionChild
              enter="ease-out duration-300"
              enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
              enter-to="opacity-100 translate-y-0 sm:scale-100"
              leave="ease-in duration-200"
              leave-from="opacity-100 translate-y-0 sm:scale-100"
              leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            >
              <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white dark:bg-gray-800 px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-2xl sm:p-6">
                <div>
                  <div class="mt-3 text-center sm:mt-0 sm:text-left">
                    <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-gray-900 dark:text-white">
                      Grant Network Access
                    </DialogTitle>
                    <div class="mt-4 space-y-4">
                      <!-- Subject Selection -->
                      <div class="grid grid-cols-2 gap-4">
                        <div>
                          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                            Subject Type
                          </label>
                          <select
                            v-model="newGrant.subject_type"
                            @change="resetSubject"
                            class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-900 text-gray-900 dark:text-white focus:ring-2 focus:ring-green-500"
                          >
                            <option value="user">User</option>
                            <option value="group">User Group</option>
                            <option value="all">All Users</option>
                          </select>
                        </div>

                        <div v-if="newGrant.subject_type !== 'all'">
                          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                            {{ newGrant.subject_type === 'user' ? 'User' : 'Group' }}
                          </label>
                          <select
                            v-model="newGrant.subject_id"
                            class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-900 text-gray-900 dark:text-white focus:ring-2 focus:ring-green-500"
                          >
                            <option value="">Select...</option>
                            <option
                              v-for="item in newGrant.subject_type === 'user' ? users : userGroups"
                              :key="item.id"
                              :value="item.id"
                            >
                              {{ item.email || item.group_name }}
                            </option>
                          </select>
                        </div>
                      </div>

                      <!-- Object Selection -->
                      <div class="grid grid-cols-2 gap-4">
                        <div>
                          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                            Object Type
                          </label>
                          <select
                            v-model="newGrant.object_type"
                            @change="resetObject"
                            class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-900 text-gray-900 dark:text-white focus:ring-2 focus:ring-green-500"
                          >
                            <option value="network">Network</option>
                            <option value="network_group">Network Group</option>
                            <option value="all">All Networks</option>
                          </select>
                        </div>

                        <div v-if="newGrant.object_type !== 'all'">
                          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                            {{ newGrant.object_type === 'network' ? 'Network' : 'Network Group' }}
                          </label>
                          <select
                            v-model="newGrant.object_id"
                            class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-900 text-gray-900 dark:text-white focus:ring-2 focus:ring-green-500"
                          >
                            <option value="">Select...</option>
                            <option
                              v-for="item in newGrant.object_type === 'network' ? networks : networkGroups"
                              :key="item.id"
                              :value="item.id"
                            >
                              {{ item.network_name || item.group_name }}
                            </option>
                          </select>
                        </div>
                      </div>

                      <!-- Access Details -->
                      <div class="grid grid-cols-2 gap-4">
                        <div>
                          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                            Access Type
                          </label>
                          <select
                            v-model="newGrant.access_type"
                            class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-900 text-gray-900 dark:text-white focus:ring-2 focus:ring-green-500"
                          >
                            <option value="full">Full Access</option>
                            <option value="restricted">Restricted</option>
                            <option value="deny">Deny</option>
                          </select>
                        </div>

                        <div>
                          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                            Priority
                          </label>
                          <input
                            v-model.number="newGrant.priority"
                            type="number"
                            min="1"
                            max="1000"
                            class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-900 text-gray-900 dark:text-white focus:ring-2 focus:ring-green-500"
                          />
                        </div>
                      </div>

                      <!-- Expiration -->
                      <div>
                        <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                          Expires At (optional)
                        </label>
                        <input
                          v-model="newGrant.expires_at"
                          type="datetime-local"
                          class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-900 text-gray-900 dark:text-white focus:ring-2 focus:ring-green-500"
                        />
                      </div>
                    </div>
                  </div>
                </div>
                <div class="mt-5 sm:mt-4 sm:flex sm:flex-row-reverse">
                  <button
                    @click="grantAccess"
                    :disabled="!canGrant"
                    type="button"
                    class="inline-flex w-full justify-center rounded-md bg-green-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-green-500 sm:ml-3 sm:w-auto disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    Grant Access
                  </button>
                  <button
                    @click="showGrantModal = false"
                    type="button"
                    class="mt-3 inline-flex w-full justify-center rounded-md bg-white dark:bg-gray-700 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 sm:mt-0 sm:w-auto"
                  >
                    Cancel
                  </button>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild } from '@headlessui/vue'
import { PlusIcon, ShieldCheckIcon, UserIcon, UserGroupIcon, ServerIcon, GlobeAltIcon, FolderIcon } from '@heroicons/vue/24/outline'
import axios from 'axios'

const API_BASE = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8090'

const accessGrants = ref([])
const users = ref([])
const userGroups = ref([])
const networks = ref([])
const networkGroups = ref([])
const loading = ref(true)
const showGrantModal = ref(false)

const newGrant = ref({
  subject_type: 'user',
  subject_id: '',
  object_type: 'network',
  object_id: '',
  access_type: 'full',
  priority: 100,
  expires_at: ''
})

const canGrant = computed(() => {
  if (newGrant.value.subject_type !== 'all' && !newGrant.value.subject_id) return false
  if (newGrant.value.object_type !== 'all' && !newGrant.value.object_id) return false
  return true
})

const resetSubject = () => {
  newGrant.value.subject_id = ''
}

const resetObject = () => {
  newGrant.value.object_id = ''
}

const getSubjectName = (grant) => {
  if (grant.user_id) return grant.user_email || 'User'
  if (grant.user_group_id) return grant.user_group_name || 'Group'
  if (grant.applies_to_all_users) return 'All Users'
  return 'Unknown'
}

const getSubjectType = (grant) => {
  if (grant.user_id) return 'User'
  if (grant.user_group_id) return 'User Group'
  if (grant.applies_to_all_users) return 'Wildcard'
  return 'Unknown'
}

const getObjectName = (grant) => {
  if (grant.network_id) return grant.network_name || 'Network'
  if (grant.network_group_id) return grant.network_group_name || 'Network Group'
  if (grant.applies_to_all_networks) return 'All Networks'
  return 'Unknown'
}

const getObjectType = (grant) => {
  if (grant.network_id) return 'Network'
  if (grant.network_group_id) return 'Network Group'
  if (grant.applies_to_all_networks) return 'Wildcard'
  return 'Unknown'
}

const formatDate = (dateString) => {
  return new Date(dateString).toLocaleString()
}

const loadAccessGrants = async () => {
  loading.value = true
  try {
    const token = localStorage.getItem('access_token')
    const response = await axios.get(`${API_BASE}/api/v1/access-control`, {
      headers: { Authorization: `Bearer ${token}` }
    })
    accessGrants.value = response.data.data || []
  } catch (error) {
    console.error('Failed to load access grants:', error)
  } finally {
    loading.value = false
  }
}

const loadUsers = async () => {
  try {
    const token = localStorage.getItem('access_token')
    const response = await axios.get(`${API_BASE}/api/v1/users`, {
      headers: { Authorization: `Bearer ${token}` }
    })
    users.value = response.data.users || []
  } catch (error) {
    console.error('Failed to load users:', error)
  }
}

const loadUserGroups = async () => {
  try {
    const token = localStorage.getItem('access_token')
    const response = await axios.get(`${API_BASE}/api/v1/user-groups`, {
      headers: { Authorization: `Bearer ${token}` }
    })
    userGroups.value = response.data.data || []
  } catch (error) {
    console.error('Failed to load user groups:', error)
  }
}

const loadNetworks = async () => {
  try {
    const token = localStorage.getItem('access_token')
    const response = await axios.get(`${API_BASE}/api/v1/networks`, {
      headers: { Authorization: `Bearer ${token}` }
    })
    networks.value = response.data.networks || []
  } catch (error) {
    console.error('Failed to load networks:', error)
  }
}

const loadNetworkGroups = async () => {
  try {
    const token = localStorage.getItem('access_token')
    const response = await axios.get(`${API_BASE}/api/v1/network-groups`, {
      headers: { Authorization: `Bearer ${token}` }
    })
    networkGroups.value = response.data.data || []
  } catch (error) {
    console.error('Failed to load network groups:', error)
  }
}

const grantAccess = async () => {
  try {
    const token = localStorage.getItem('access_token')
    const payload = {
      access_type: newGrant.value.access_type,
      priority: newGrant.value.priority
    }

    // Subject
    if (newGrant.value.subject_type === 'user') {
      payload.user_id = newGrant.value.subject_id
    } else if (newGrant.value.subject_type === 'group') {
      payload.user_group_id = newGrant.value.subject_id
    } else if (newGrant.value.subject_type === 'all') {
      payload.applies_to_all_users = true
    }

    // Object
    if (newGrant.value.object_type === 'network') {
      payload.network_id = newGrant.value.object_id
    } else if (newGrant.value.object_type === 'network_group') {
      payload.network_group_id = newGrant.value.object_id
    } else if (newGrant.value.object_type === 'all') {
      payload.applies_to_all_networks = true
    }

    // Expiration
    if (newGrant.value.expires_at) {
      payload.expires_at = new Date(newGrant.value.expires_at).toISOString()
    }

    await axios.post(`${API_BASE}/api/v1/access-control`, payload, {
      headers: { Authorization: `Bearer ${token}` }
    })

    showGrantModal.value = false
    newGrant.value = {
      subject_type: 'user',
      subject_id: '',
      object_type: 'network',
      object_id: '',
      access_type: 'full',
      priority: 100,
      expires_at: ''
    }
    await loadAccessGrants()
  } catch (error) {
    console.error('Failed to grant access:', error)
    alert('Failed to grant access')
  }
}

const revokeAccess = async (grant) => {
  if (!confirm('Revoke this access grant?')) return
  try {
    const token = localStorage.getItem('access_token')
    await axios.delete(`${API_BASE}/api/v1/access-control/${grant.id}`, {
      headers: { Authorization: `Bearer ${token}` }
    })
    await loadAccessGrants()
  } catch (error) {
    console.error('Failed to revoke access:', error)
    alert('Failed to revoke access')
  }
}

onMounted(() => {
  loadAccessGrants()
  loadUsers()
  loadUserGroups()
  loadNetworks()
  loadNetworkGroups()
})
</script>

<template>
  <div class="space-y-6">
    <!-- Network Groups List -->
    <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
      <div class="p-6 border-b border-gray-200 dark:border-gray-700">
        <div class="flex items-center justify-between">
          <div>
            <h2 class="text-lg font-semibold text-gray-900 dark:text-white">Network Groups</h2>
            <p class="text-sm text-gray-600 dark:text-gray-400 mt-1">
              Organize networks into logical groups for easier access management
            </p>
          </div>
          <button
            @click="showCreateModal = true"
            class="inline-flex items-center px-4 py-2 bg-blue-600 hover:bg-blue-700 text-white text-sm font-medium rounded-lg transition-colors"
          >
            <PlusIcon class="h-5 w-5 mr-2" />
            Create Network Group
          </button>
        </div>
      </div>

      <!-- Groups Grid -->
      <div class="p-6">
        <div v-if="loading" class="text-center py-12">
          <div class="inline-block animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
          <p class="text-sm text-gray-600 dark:text-gray-400 mt-2">Loading network groups...</p>
        </div>

        <div v-else-if="networkGroups.length === 0" class="text-center py-12">
          <ServerIcon class="mx-auto h-12 w-12 text-gray-400" />
          <p class="text-sm text-gray-600 dark:text-gray-400 mt-2">No network groups yet</p>
          <p class="text-xs text-gray-500 dark:text-gray-500 mt-1">Create your first group to get started</p>
        </div>

        <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          <div
            v-for="group in networkGroups"
            :key="group.id"
            class="bg-gray-50 dark:bg-gray-900/50 rounded-lg p-4 border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow"
          >
            <div class="flex items-start justify-between">
              <div class="flex items-center space-x-3">
                <div
                  :style="{ backgroundColor: group.color || '#6B7280' }"
                  class="w-10 h-10 rounded-lg flex items-center justify-center text-white"
                >
                  <component :is="getIcon(group.icon)" class="h-5 w-5" />
                </div>
                <div>
                  <h3 class="font-medium text-gray-900 dark:text-white">{{ group.group_name }}</h3>
                  <p class="text-xs text-gray-600 dark:text-gray-400">{{ group.member_count || 0 }} networks</p>
                </div>
              </div>
              <div class="flex items-center space-x-2">
                <button
                  @click="viewGroup(group)"
                  class="p-1 text-gray-400 hover:text-blue-600 dark:hover:text-blue-400"
                  title="View members"
                >
                  <EyeIcon class="h-4 w-4" />
                </button>
                <button
                  @click="deleteGroup(group)"
                  class="p-1 text-gray-400 hover:text-red-600 dark:hover:text-red-400"
                  title="Delete group"
                >
                  <TrashIcon class="h-4 w-4" />
                </button>
              </div>
            </div>
            <p v-if="group.description" class="text-sm text-gray-600 dark:text-gray-400 mt-2">
              {{ group.description }}
            </p>
          </div>
        </div>
      </div>
    </div>

    <!-- Create Network Group Modal -->
    <TransitionRoot :show="showCreateModal" as="template">
      <Dialog as="div" class="relative z-50" @close="showCreateModal = false">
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
              <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white dark:bg-gray-800 px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
                <div>
                  <div class="mt-3 text-center sm:mt-0 sm:text-left">
                    <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-gray-900 dark:text-white">
                      Create Network Group
                    </DialogTitle>
                    <div class="mt-4 space-y-4">
                      <div>
                        <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                          Group Name *
                        </label>
                        <input
                          v-model="newGroup.group_name"
                          type="text"
                          class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-900 text-gray-900 dark:text-white focus:ring-2 focus:ring-blue-500"
                          placeholder="e.g., Cloud Networks"
                        />
                      </div>

                      <div>
                        <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                          Description
                        </label>
                        <textarea
                          v-model="newGroup.description"
                          rows="3"
                          class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-900 text-gray-900 dark:text-white focus:ring-2 focus:ring-blue-500"
                          placeholder="Optional description"
                        ></textarea>
                      </div>

                      <div class="grid grid-cols-2 gap-4">
                        <div>
                          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                            Color
                          </label>
                          <input
                            v-model="newGroup.color"
                            type="color"
                            class="w-full h-10 rounded-lg cursor-pointer"
                          />
                        </div>

                        <div>
                          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                            Icon
                          </label>
                          <select
                            v-model="newGroup.icon"
                            class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-900 text-gray-900 dark:text-white focus:ring-2 focus:ring-blue-500"
                          >
                            <option value="CloudIcon">Cloud</option>
                            <option value="ServerIcon">Server</option>
                            <option value="GlobeAltIcon">Globe</option>
                            <option value="ShieldCheckIcon">Shield</option>
                          </select>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>
                <div class="mt-5 sm:mt-4 sm:flex sm:flex-row-reverse">
                  <button
                    @click="createGroup"
                    :disabled="!newGroup.group_name"
                    type="button"
                    class="inline-flex w-full justify-center rounded-md bg-blue-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-blue-500 sm:ml-3 sm:w-auto disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    Create Group
                  </button>
                  <button
                    @click="showCreateModal = false"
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

    <!-- View Group Members Modal -->
    <TransitionRoot :show="showViewModal" as="template">
      <Dialog as="div" class="relative z-50" @close="showViewModal = false">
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
                      {{ selectedGroup?.group_name }} - Members
                    </DialogTitle>
                    <div class="mt-4">
                      <div v-if="loadingMembers" class="text-center py-8">
                        <div class="inline-block animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
                      </div>
                      <div v-else-if="groupMembers.length === 0" class="text-center py-8">
                        <p class="text-sm text-gray-600 dark:text-gray-400">No networks in this group</p>
                      </div>
                      <div v-else class="space-y-2">
                        <div
                          v-for="member in groupMembers"
                          :key="member.network_id"
                          class="flex items-center justify-between p-3 bg-gray-50 dark:bg-gray-900/50 rounded-lg"
                        >
                          <div>
                            <p class="font-medium text-gray-900 dark:text-white">{{ member.network_name }}</p>
                            <p class="text-sm text-gray-600 dark:text-gray-400">{{ member.cidr }}</p>
                          </div>
                          <button
                            @click="removeMember(member.network_id)"
                            class="p-1 text-gray-400 hover:text-red-600 dark:hover:text-red-400"
                          >
                            <TrashIcon class="h-4 w-4" />
                          </button>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>
                <div class="mt-5 sm:mt-4">
                  <button
                    @click="showViewModal = false"
                    type="button"
                    class="inline-flex w-full justify-center rounded-md bg-white dark:bg-gray-700 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600"
                  >
                    Close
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
import { ref, onMounted } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild } from '@headlessui/vue'
import { PlusIcon, ServerIcon, EyeIcon, TrashIcon, CloudIcon, GlobeAltIcon, ShieldCheckIcon } from '@heroicons/vue/24/outline'
import axios from 'axios'

const API_BASE = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8090'

const networkGroups = ref([])
const loading = ref(true)
const showCreateModal = ref(false)
const showViewModal = ref(false)
const selectedGroup = ref(null)
const groupMembers = ref([])
const loadingMembers = ref(false)

const newGroup = ref({
  group_name: '',
  description: '',
  color: '#3B82F6',
  icon: 'ServerIcon'
})

const getIcon = (iconName) => {
  const icons = {
    CloudIcon,
    ServerIcon,
    GlobeAltIcon,
    ShieldCheckIcon
  }
  return icons[iconName] || ServerIcon
}

const loadNetworkGroups = async () => {
  loading.value = true
  try {
    const token = localStorage.getItem('access_token')
    const response = await axios.get(`${API_BASE}/api/v1/network-groups`, {
      headers: { Authorization: `Bearer ${token}` }
    })
    networkGroups.value = response.data.data || []
  } catch (error) {
    console.error('Failed to load network groups:', error)
  } finally {
    loading.value = false
  }
}

const createGroup = async () => {
  try {
    const token = localStorage.getItem('access_token')
    await axios.post(`${API_BASE}/api/v1/network-groups`, newGroup.value, {
      headers: { Authorization: `Bearer ${token}` }
    })
    showCreateModal.value = false
    newGroup.value = {
      group_name: '',
      description: '',
      color: '#3B82F6',
      icon: 'ServerIcon'
    }
    await loadNetworkGroups()
  } catch (error) {
    console.error('Failed to create network group:', error)
    alert('Failed to create network group')
  }
}

const viewGroup = async (group) => {
  selectedGroup.value = group
  showViewModal.value = true
  loadingMembers.value = true
  try {
    const token = localStorage.getItem('access_token')
    const response = await axios.get(`${API_BASE}/api/v1/network-groups/${group.id}/members`, {
      headers: { Authorization: `Bearer ${token}` }
    })
    groupMembers.value = response.data.data || []
  } catch (error) {
    console.error('Failed to load group members:', error)
  } finally {
    loadingMembers.value = false
  }
}

const removeMember = async (networkId) => {
  if (!confirm('Remove this network from the group?')) return
  try {
    const token = localStorage.getItem('access_token')
    await axios.delete(`${API_BASE}/api/v1/network-groups/${selectedGroup.value.id}/members/${networkId}`, {
      headers: { Authorization: `Bearer ${token}` }
    })
    await viewGroup(selectedGroup.value)
    await loadNetworkGroups()
  } catch (error) {
    console.error('Failed to remove member:', error)
    alert('Failed to remove network from group')
  }
}

const deleteGroup = async (group) => {
  if (!confirm(`Delete network group "${group.group_name}"?`)) return
  try {
    const token = localStorage.getItem('access_token')
    await axios.delete(`${API_BASE}/api/v1/network-groups/${group.id}`, {
      headers: { Authorization: `Bearer ${token}` }
    })
    await loadNetworkGroups()
  } catch (error) {
    console.error('Failed to delete network group:', error)
    alert('Failed to delete network group')
  }
}

onMounted(() => {
  loadNetworkGroups()
})
</script>

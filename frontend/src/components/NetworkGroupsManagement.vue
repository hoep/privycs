<template>
  <div class="space-y-6">
    <!-- Network Groups List -->
    <div class="card">
      <div class="p-6 border-b border-border">
        <div class="flex items-center justify-between">
          <div>
            <h2 class="text-lg font-semibold text-text">Network Groups</h2>
            <p class="text-sm text-text-secondary mt-1">
              Organize networks into logical groups for easier access management
            </p>
          </div>
          <button
            @click="showCreateModal = true"
            class="inline-flex items-center px-4 py-2 bg-primary-600 hover:bg-primary-700 text-white text-sm font-medium rounded-lg transition-colors"
          >
            <PlusIcon class="h-5 w-5 mr-2" />
            Create Network Group
          </button>
        </div>
      </div>

      <!-- Groups Grid -->
      <div class="p-6">
        <div v-if="loading" class="text-center py-12">
          <div class="inline-block animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
          <p class="text-sm text-text-secondary mt-2">Loading network groups...</p>
        </div>

        <div v-else-if="networkGroups.length === 0" class="text-center py-12">
          <ServerIcon class="mx-auto h-12 w-12 text-text-tertiary" />
          <p class="text-sm text-text-secondary mt-2">No network groups yet</p>
          <p class="text-xs text-text-secondary mt-1">Create your first group to get started</p>
        </div>

        <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          <div
            v-for="group in networkGroups"
            :key="group.id"
            class="bg-surface-secondary/50 rounded-lg p-4 border border-border hover:shadow-md transition-shadow"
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
                  <h3 class="font-medium text-text">{{ group.group_name }}</h3>
                  <p class="text-xs text-text-secondary">{{ group.member_count || 0 }} networks</p>
                </div>
              </div>
              <div class="flex items-center space-x-2">
                <AppTooltip text="View members">
                <button
                  @click="viewGroup(group)"
                  class="p-1 text-text-tertiary hover:text-primary-600 dark:hover:text-primary-400"
                 
                >
                  <EyeIcon class="h-4 w-4" />
                </button>
                </AppTooltip>
                <AppTooltip text="Delete group">
                <button
                  @click="deleteGroup(group)"
                  class="p-1 text-text-tertiary hover:text-error-600 dark:hover:text-error-400"
                 
                >
                  <TrashIcon class="h-4 w-4" />
                </button>
                </AppTooltip>
              </div>
            </div>
            <p v-if="group.description" class="text-sm text-text-secondary mt-2">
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
          <div class="fixed inset-0 bg-overlay transition-opacity" />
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
              <DialogPanel class="relative transform overflow-hidden rounded-lg bg-surface px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
                <div>
                  <div class="mt-3 text-center sm:mt-0 sm:text-left">
                    <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-text">
                      Create Network Group
                    </DialogTitle>
                    <div class="mt-4 space-y-4">
                      <div>
                        <label class="block text-sm font-medium text-text mb-1">
                          Group Name *
                        </label>
                        <input
                          v-model="newGroup.group_name"
                          type="text"
                          class="w-full px-3 py-2 border border-border rounded-lg bg-surface text-text focus:ring-2 focus:ring-primary-500"
                          placeholder="e.g., Cloud Networks"
                        />
                      </div>

                      <div>
                        <label class="block text-sm font-medium text-text mb-1">
                          Description
                        </label>
                        <textarea
                          v-model="newGroup.description"
                          rows="3"
                          class="w-full px-3 py-2 border border-border rounded-lg bg-surface text-text focus:ring-2 focus:ring-primary-500"
                          placeholder="Optional description"
                        ></textarea>
                      </div>

                      <div class="grid grid-cols-2 gap-4">
                        <div>
                          <label class="block text-sm font-medium text-text mb-1">
                            Color
                          </label>
                          <input
                            v-model="newGroup.color"
                            type="color"
                            class="w-full h-10 rounded-lg cursor-pointer"
                          />
                        </div>

                        <div>
                          <label class="block text-sm font-medium text-text mb-1">
                            Icon
                          </label>
                          <AppListbox
                            v-model="newGroup.icon"
                            :options="[
                              { value: 'CloudIcon', label: 'Cloud' },
                              { value: 'ServerIcon', label: 'Server' },
                              { value: 'GlobeAltIcon', label: 'Globe' },
                              { value: 'ShieldCheckIcon', label: 'Shield' },
                            ]"
                            placeholder="Select icon..."
                          />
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
                    class="inline-flex w-full justify-center rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 sm:ml-3 sm:w-auto disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    Create Group
                  </button>
                  <button
                    @click="showCreateModal = false"
                    type="button"
                    class="mt-3 inline-flex w-full justify-center rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-tertiary sm:mt-0 sm:w-auto"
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
          <div class="fixed inset-0 bg-overlay transition-opacity" />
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
              <DialogPanel class="relative transform overflow-hidden rounded-lg bg-surface px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-2xl sm:p-6">
                <div>
                  <div class="mt-3 text-center sm:mt-0 sm:text-left">
                    <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-text">
                      {{ selectedGroup?.group_name }} - Members
                    </DialogTitle>
                    <div class="mt-4">
                      <div v-if="loadingMembers" class="text-center py-8">
                        <div class="inline-block animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
                      </div>
                      <div v-else-if="groupMembers.length === 0" class="text-center py-8">
                        <p class="text-sm text-text-secondary">No networks in this group</p>
                      </div>
                      <div v-else class="space-y-2">
                        <div
                          v-for="member in groupMembers"
                          :key="member.network_id"
                          class="flex items-center justify-between p-3 bg-surface-secondary/50 rounded-lg"
                        >
                          <div>
                            <p class="font-medium text-text">{{ member.network_name }}</p>
                            <p class="text-sm text-text-secondary">{{ member.cidr }}</p>
                          </div>
                          <button
                            @click="removeMember(member.network_id)"
                            class="p-1 text-text-tertiary hover:text-error-600 dark:hover:text-error-400"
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
                    class="inline-flex w-full justify-center rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-tertiary"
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
import { apiRequest, buildApiUrl } from '@/config/api'
import { useDialog } from '@/composables/useDialog'
import { useToast } from '@/composables/useToast'
import AppListbox from '@/components/ui/AppListbox.vue'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const { showConfirm } = useDialog()
const { showToast } = useToast()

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
    const url = buildApiUrl('/api/v1/network-groups')
    const data = await apiRequest(url)
    networkGroups.value = data.data || []
  } catch (error) {
    console.error('Failed to load network groups:', error)
  } finally {
    loading.value = false
  }
}

const createGroup = async () => {
  try {
    const url = buildApiUrl('/api/v1/network-groups')
    await apiRequest(url, {
      method: 'POST',
      body: JSON.stringify(newGroup.value)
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
    showToast('Failed to create network group', 'error')
  }
}

const viewGroup = async (group) => {
  selectedGroup.value = group
  showViewModal.value = true
  loadingMembers.value = true
  try {
    const url = buildApiUrl(`/api/v1/network-groups/${group.id}/members`)
    const data = await apiRequest(url)
    groupMembers.value = data.data || []
  } catch (error) {
    console.error('Failed to load group members:', error)
  } finally {
    loadingMembers.value = false
  }
}

const removeMember = async (networkId) => {
  const confirmed = await showConfirm({
    title: 'Remove Network',
    message: 'Remove this network from the group?',
    confirmText: 'Remove',
    cancelText: 'Cancel',
    danger: true
  })
  if (!confirmed) return
  try {
    const url = buildApiUrl(`/api/v1/network-groups/${selectedGroup.value.id}/members/${networkId}`)
    await apiRequest(url, { method: 'DELETE' })
    await viewGroup(selectedGroup.value)
    await loadNetworkGroups()
  } catch (error) {
    console.error('Failed to remove member:', error)
    showToast('Failed to remove network from group', 'error')
  }
}

const deleteGroup = async (group) => {
  const confirmed = await showConfirm({
    title: 'Delete Network Group',
    message: `Delete network group "${group.group_name}"?`,
    confirmText: 'Delete',
    cancelText: 'Cancel',
    danger: true
  })
  if (!confirmed) return
  try {
    const url = buildApiUrl(`/api/v1/network-groups/${group.id}`)
    await apiRequest(url, { method: 'DELETE' })
    await loadNetworkGroups()
  } catch (error) {
    console.error('Failed to delete network group:', error)
    showToast('Failed to delete network group', 'error')
  }
}

onMounted(() => {
  loadNetworkGroups()
})
</script>

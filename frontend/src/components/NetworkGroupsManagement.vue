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
                  class="p-1 text-text-tertiary hover:text-[var(--teal)] hover:text-[var(--teal)]"
                 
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
          <div class="fixed inset-0 transition-opacity" style="background:rgba(0,0,0,.55)" />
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
              <DialogPanel class="set-scope ngm-panel relative w-full max-w-lg transform transition-all" style="overflow:visible">
                <div class="ngm-body">
                  <div class="kick" style="margin-bottom:6px">[ NETWORK GROUP ]</div>
                  <DialogTitle as="h3" class="ttl ngm-title">
                    Create Network Group
                  </DialogTitle>

                  <div class="ngm-form">
                    <div>
                      <label class="fl">Group Name *</label>
                      <input
                        v-model="newGroup.group_name"
                        type="text"
                        class="inp"
                        placeholder="e.g., Cloud Networks"
                      />
                    </div>

                    <div>
                      <label class="fl">Description</label>
                      <textarea
                        v-model="newGroup.description"
                        rows="3"
                        class="inp"
                        placeholder="Optional description"
                      ></textarea>
                    </div>

                    <div class="sgrid2">
                      <div>
                        <label class="fl">Color</label>
                        <AppColorPicker v-model="newGroup.color" />
                      </div>

                      <div>
                        <label class="fl">Icon</label>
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

                  <div class="ngm-actions">
                    <button
                      @click="showCreateModal = false"
                      type="button"
                      class="btn btn-ghost btn-sm"
                    >
                      Cancel
                    </button>
                    <button
                      @click="createGroup"
                      :disabled="!newGroup.group_name"
                      type="button"
                      class="btn btn-primary btn-sm"
                    >
                      Create Group
                    </button>
                  </div>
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
          <div class="fixed inset-0 transition-opacity" style="background:rgba(0,0,0,.55)" />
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
              <DialogPanel class="set-scope ngm-panel relative w-full max-w-2xl transform transition-all">
                <div class="ngm-body">
                  <div class="kick" style="margin-bottom:6px">[ GROUP MEMBERS ]</div>
                  <DialogTitle as="h3" class="ttl ngm-title">
                    {{ selectedGroup?.group_name }} - Members
                  </DialogTitle>

                  <div>
                    <div v-if="loadingMembers" class="text-center py-8">
                      <div class="inline-block animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
                    </div>
                    <div v-else-if="groupMembers.length === 0" class="ngm-empty">
                      No networks in this group
                    </div>
                    <div v-else class="ngm-memberlist">
                      <div
                        v-for="member in groupMembers"
                        :key="member.network_id"
                        class="ngm-member"
                      >
                        <div>
                          <p class="text-sm font-medium text-text">{{ member.network_name }}</p>
                          <p class="text-xs" style="color:var(--fg-4);font-family:var(--mono)">{{ member.cidr }}</p>
                        </div>
                        <button
                          @click="removeMember(member.network_id)"
                          class="ngm-membtn"
                        >
                          <TrashIcon class="h-4 w-4" />
                        </button>
                      </div>
                    </div>
                  </div>

                  <div class="ngm-actions">
                    <button
                      @click="showViewModal = false"
                      type="button"
                      class="btn btn-ghost btn-sm"
                    >
                      Close
                    </button>
                  </div>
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
import AppColorPicker from '@/components/ui/AppColorPicker.vue'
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

<style scoped>
/* Panel surface — console token styling (no overflow:hidden on the panel). */
.ngm-panel {
  background: var(--card);
  border: 1px solid var(--line);
  border-radius: 16px;
  box-shadow: 0 30px 80px -30px rgba(0, 0, 0, .65);
  max-height: 88vh;
  overflow-y: auto;
  scrollbar-width: none;
}
.ngm-panel::-webkit-scrollbar { width: 0; height: 0; display: none; }
.ngm-body { padding: 24px; }
.ngm-title { font-size: 17px; margin-bottom: 18px; }
.ngm-form { display: flex; flex-direction: column; gap: 16px; }
.ngm-form :deep(textarea.inp) { resize: vertical; min-height: 64px; line-height: 1.5; }

.ngm-actions { display: flex; justify-content: flex-end; gap: 12px; margin-top: 22px; }

/* member list */
.ngm-empty { text-align: center; padding: 28px 16px; font-size: 13px; color: var(--fg-3); }
.ngm-memberlist { display: flex; flex-direction: column; gap: 8px; }
.ngm-member {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 14px;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: var(--surface-2);
}
.ngm-membtn {
  width: 30px;
  height: 30px;
  border-radius: 8px;
  border: 0;
  background: transparent;
  color: var(--danger-fg);
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: .15s;
}
.ngm-membtn:hover { background: rgba(238, 66, 61, .12); }
</style>

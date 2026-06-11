<template>
  <div class="space-y-6">
    <!-- Header with Create Button -->
    <div class="flex items-center justify-between">
      <div>
        <h3 class="text-lg font-semibold text-text">Site-to-Site Links</h3>
        <p class="text-sm text-text-secondary">WireGuard tunnels between agents for inter-site routing</p>
      </div>
      <button @click="showWizard = true"
        class="inline-flex items-center px-4 py-2 bg-primary-600 text-white rounded-lg text-sm font-medium hover:bg-primary-700 transition-colors shadow-sm">
        <PlusIcon class="h-4 w-4 mr-2" />
        New Link
      </button>
    </div>

    <!-- Empty State -->
    <div v-if="!loading && links.length === 0" class="text-center py-12 card rounded-xl">
      <LinkIcon class="h-12 w-12 text-text-tertiary mx-auto mb-3" />
      <h4 class="text-base font-semibold text-text mb-1">No site-to-site links</h4>
      <p class="text-sm text-text-secondary mb-4">Connect two agents with an encrypted tunnel in seconds.</p>
      <button @click="showWizard = true"
        class="inline-flex items-center px-3 py-1.5 bg-primary-600 text-white rounded-lg text-sm font-medium hover:bg-primary-700 transition-colors">
        <PlusIcon class="h-4 w-4 mr-1.5" />
        Create First Link
      </button>
    </div>

    <!-- Links Cards -->
    <div v-else class="grid grid-cols-1 lg:grid-cols-2 gap-4">
      <div v-for="link in links" :key="link.id" class="card rounded-xl shadow-sm hover:shadow-md transition-shadow">
        <div class="p-5">
          <!-- Link Header -->
          <div class="flex items-center justify-between mb-4">
            <div class="flex items-center space-x-2">
              <LinkIcon class="h-4 w-4 text-primary-600 dark:text-primary-400" />
              <span class="text-sm font-semibold text-text">{{ link.link_name }}</span>
            </div>
            <div class="flex items-center space-x-2">
              <span :class="[
                'inline-flex items-center space-x-1.5 rounded-full px-2.5 py-0.5 text-xs font-medium',
                link.status === 'connected' ? 'bg-success-50 text-success-700 dark:bg-success-900/20 dark:text-success-300' :
                link.status === 'deploying' ? 'bg-primary-50 text-primary-700 dark:bg-primary-900/20 dark:text-primary-300' :
                link.status === 'error' ? 'bg-error-50 text-error-700 dark:bg-error-900/20 dark:text-error-300' :
                'bg-surface-tertiary text-text-secondary'
              ]">
                <span :class="[
                  'w-1.5 h-1.5 rounded-full',
                  link.status === 'connected' ? 'bg-success-500 animate-pulse' :
                  link.status === 'deploying' ? 'bg-primary-500 animate-pulse' :
                  link.status === 'error' ? 'bg-error-500' : 'bg-text-tertiary'
                ]"></span>
                <span>{{ link.status }}</span>
              </span>
              <AppTooltip text="Edit link">
                <button @click="openEdit(link)"
                  class="inline-flex items-center text-text-secondary hover:text-primary-600 dark:hover:text-primary-400 transition-colors p-1">
                  <PencilIcon class="h-4 w-4" />
                </button>
              </AppTooltip>
              <AppTooltip text="Delete link">
                <button @click="confirmDelete(link)"
                  class="inline-flex items-center text-error-500 hover:text-error-700 dark:text-error-400 dark:hover:text-error-300 transition-colors p-1">
                  <TrashIcon class="h-4 w-4" />
                </button>
              </AppTooltip>
            </div>
          </div>

          <!-- Visual Diagram -->
          <div class="flex items-center justify-between">
            <div class="text-center flex-1">
              <ServerIcon class="h-6 w-6 text-text-secondary mx-auto mb-1" />
              <p class="text-xs font-semibold text-text">{{ link.site_a_hostname }}</p>
              <p class="text-xs text-text-tertiary font-mono">{{ link.site_a_subnet }}</p>
            </div>
            <div class="px-3">
              <ArrowsRightLeftIcon class="h-5 w-5 text-primary-500" />
            </div>
            <div class="text-center flex-1">
              <ServerIcon class="h-6 w-6 text-text-secondary mx-auto mb-1" />
              <p class="text-xs font-semibold text-text">{{ link.site_b_hostname }}</p>
              <p class="text-xs text-text-tertiary font-mono">{{ link.site_b_subnet }}</p>
            </div>
          </div>

          <!-- Error -->
          <div v-if="link.error_message" class="mt-3 p-2 bg-error-50 dark:bg-error-900/10 rounded text-xs text-error-600 dark:text-error-400">
            {{ link.error_message }}
          </div>
        </div>
      </div>
    </div>

    <!-- Create Wizard Modal -->
    <SiteToSiteLinkWizard
      :is-open="showWizard"
      @close="showWizard = false"
      @created="onCreated"
    />

    <!-- Edit Modal -->
    <div v-if="showEditModal" class="fixed inset-0 z-50 overflow-y-auto">
      <div class="flex min-h-screen items-center justify-center p-4">
        <div class="fixed inset-0 bg-overlay" @click="closeEdit"></div>
        <div class="relative card rounded-xl shadow-xl w-full max-w-2xl">
          <!-- Modal Header -->
          <div class="px-6 py-4 border-b border-border flex items-center justify-between">
            <div class="flex items-center space-x-3">
              <div class="p-2 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                <PencilIcon class="h-5 w-5 text-primary-600 dark:text-primary-400" />
              </div>
              <div>
                <h3 class="text-lg font-semibold text-text">Edit Link</h3>
                <p class="text-xs text-text-secondary">Update subnets and LAN routes</p>
              </div>
            </div>
            <button @click="closeEdit" class="text-text-secondary hover:text-text transition-colors">
              <XMarkIcon class="h-5 w-5" />
            </button>
          </div>

          <!-- Modal Body -->
          <div class="p-6 space-y-5">
            <!-- Link Name -->
            <div>
              <label class="block text-sm font-medium text-text mb-1">Link Name</label>
              <input v-model="editForm.link_name" type="text" placeholder="e.g. HQ-to-Branch"
                class="w-full px-3 py-2 bg-surface border border-border rounded-lg text-text text-sm ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-500 focus:border-primary-500" />
            </div>

            <!-- Read-only Agent IDs -->
            <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div>
                <label class="block text-xs font-medium text-text-secondary mb-1">Site A Agent (read-only)</label>
                <div class="px-3 py-2 bg-surface-secondary border border-border rounded-lg text-text-secondary text-sm font-mono select-all">
                  {{ editTarget?.site_a_agent_id }}
                </div>
              </div>
              <div>
                <label class="block text-xs font-medium text-text-secondary mb-1">Site B Agent (read-only)</label>
                <div class="px-3 py-2 bg-surface-secondary border border-border rounded-lg text-text-secondary text-sm font-mono select-all">
                  {{ editTarget?.site_b_agent_id }}
                </div>
              </div>
            </div>

            <!-- Network Config per Site -->
            <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
              <!-- Site A -->
              <div class="p-4 bg-surface-secondary rounded-lg space-y-3">
                <h4 class="text-sm font-semibold text-text">
                  {{ editTarget?.site_a_hostname || 'Site A' }}
                </h4>
                <div>
                  <label class="block text-xs font-medium text-text-secondary mb-1">VPN Subnet</label>
                  <input v-model="editForm.site_a.subnet" type="text" placeholder="10.100.50.0/24"
                    class="w-full px-3 py-1.5 bg-surface border border-border rounded text-text text-sm ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-500" />
                </div>
                <div>
                  <label class="block text-xs font-medium text-text-secondary mb-1">Routable LAN Networks</label>
                  <p class="text-xs text-text-tertiary mb-1">Comma-separated CIDRs (e.g. 192.168.1.0/24, 10.0.0.0/8)</p>
                  <textarea v-model="editForm.site_a.lan_networks_str" rows="3"
                    placeholder="192.168.1.0/24"
                    class="w-full px-3 py-1.5 bg-surface border border-border rounded text-text text-sm ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-500 resize-none font-mono"></textarea>
                </div>
              </div>

              <!-- Site B -->
              <div class="p-4 bg-surface-secondary rounded-lg space-y-3">
                <h4 class="text-sm font-semibold text-text">
                  {{ editTarget?.site_b_hostname || 'Site B' }}
                </h4>
                <div>
                  <label class="block text-xs font-medium text-text-secondary mb-1">VPN Subnet</label>
                  <input v-model="editForm.site_b.subnet" type="text" placeholder="10.100.51.0/24"
                    class="w-full px-3 py-1.5 bg-surface border border-border rounded text-text text-sm ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-500" />
                </div>
                <div>
                  <label class="block text-xs font-medium text-text-secondary mb-1">Routable LAN Networks</label>
                  <p class="text-xs text-text-tertiary mb-1">Comma-separated CIDRs (e.g. 192.168.2.0/24)</p>
                  <textarea v-model="editForm.site_b.lan_networks_str" rows="3"
                    placeholder="192.168.2.0/24"
                    class="w-full px-3 py-1.5 bg-surface border border-border rounded text-text text-sm ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-500 resize-none font-mono"></textarea>
                </div>
              </div>
            </div>

            <!-- Advanced Options -->
            <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div>
                <label class="block text-xs font-medium text-text-secondary mb-1">Persistent Keepalive (seconds)</label>
                <input v-model.number="editForm.persistent_keepalive" type="number" min="0" max="65535"
                  placeholder="25"
                  class="w-full px-3 py-1.5 bg-surface border border-border rounded text-text text-sm ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-500" />
              </div>
              <div>
                <label class="block text-xs font-medium text-text-secondary mb-1">MTU</label>
                <input v-model.number="editForm.mtu" type="number" min="576" max="9000"
                  placeholder="1420"
                  class="w-full px-3 py-1.5 bg-surface border border-border rounded text-text text-sm ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-500" />
              </div>
            </div>

            <!-- Error -->
            <div v-if="editError" class="p-3 bg-error-50 dark:bg-error-900/10 border border-error-200 dark:border-error-800 rounded-lg">
              <p class="text-sm text-error-700 dark:text-error-300">{{ editError }}</p>
            </div>
          </div>

          <!-- Modal Footer -->
          <div class="px-6 py-4 border-t border-border flex items-center justify-end space-x-3">
            <button @click="closeEdit"
              class="px-4 py-2 border border-border rounded-lg text-text text-sm hover:bg-surface-tertiary transition-colors">
              Cancel
            </button>
            <button @click="saveEdit" :disabled="editSaving || !editFormValid"
              :class="[
                'inline-flex items-center px-4 py-2 rounded-lg text-sm font-medium transition-colors',
                editSaving || !editFormValid
                  ? 'bg-surface-tertiary text-text-tertiary cursor-not-allowed'
                  : 'bg-primary-600 text-white hover:bg-primary-700'
              ]">
              <ArrowPathIcon v-if="editSaving" class="h-4 w-4 mr-2 animate-spin" />
              {{ editSaving ? 'Saving...' : 'Save Changes' }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <ConfirmationModal
      :is-open="deleteConfirmOpen"
      title="Delete site-to-site link"
      :message="`Delete link &quot;${deleteTarget?.link_name || ''}&quot;? This removes interfaces on both agents.`"
      confirm-text="Delete"
      variant="danger"
      @confirm="executeDelete"
      @cancel="deleteConfirmOpen = false"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import {
  PlusIcon,
  LinkIcon,
  ServerIcon,
  ArrowsRightLeftIcon,
  TrashIcon,
  PencilIcon,
  XMarkIcon,
  ArrowPathIcon
} from '@heroicons/vue/24/outline'
import SiteToSiteLinkWizard from '@/components/connectivity/SiteToSiteLinkWizard.vue'
import { listLinks, deleteLink, updateLink, type SiteToSiteLink } from '@/services/siteToSiteApi'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'
import AppTooltip from '@/components/ui/AppTooltip.vue'
import { useToast } from '@/composables/useToast'

const emit = defineEmits(['count-updated'])

const { success: toastSuccess, error: toastError } = useToast()

const links = ref<SiteToSiteLink[]>([])
const loading = ref(true)
const showWizard = ref(false)

const fetchLinks = async () => {
  loading.value = true
  try {
    links.value = await listLinks()
    emit('count-updated', links.value.length)
  } catch (err) {
    console.error('Failed to load S2S links:', err)
  } finally {
    loading.value = false
  }
}

const onCreated = () => {
  setTimeout(fetchLinks, 1000)
}

// ── Delete ────────────────────────────────────────────────────────────────────

const deleteConfirmOpen = ref(false)
const deleteTarget = ref<SiteToSiteLink | null>(null)

const confirmDelete = (link: SiteToSiteLink) => {
  deleteTarget.value = link
  deleteConfirmOpen.value = true
}

const executeDelete = async () => {
  deleteConfirmOpen.value = false
  const t = deleteTarget.value
  if (!t) return
  try {
    await deleteLink(t.id)
    await fetchLinks()
  } catch (err: any) {
    console.error('Failed to delete link:', err)
  } finally {
    deleteTarget.value = null
  }
}

// ── Edit ──────────────────────────────────────────────────────────────────────

const showEditModal = ref(false)
const editTarget = ref<SiteToSiteLink | null>(null)
const editSaving = ref(false)
const editError = ref('')

interface EditForm {
  link_name: string
  site_a: { subnet: string; lan_networks_str: string }
  site_b: { subnet: string; lan_networks_str: string }
  persistent_keepalive: number | null
  mtu: number | null
}

const editForm = ref<EditForm>({
  link_name: '',
  site_a: { subnet: '', lan_networks_str: '' },
  site_b: { subnet: '', lan_networks_str: '' },
  persistent_keepalive: null,
  mtu: null
})

const parseCIDRList = (str: string): string[] =>
  str ? str.split(',').map(s => s.trim()).filter(s => s) : []

const editFormValid = computed(() =>
  editForm.value.link_name.trim() !== '' &&
  editForm.value.site_a.subnet.trim() !== '' &&
  editForm.value.site_b.subnet.trim() !== ''
)

const openEdit = (link: SiteToSiteLink) => {
  editTarget.value = link
  editError.value = ''
  // Populate form — lan_networks is an optional array on the list payload
  const lanA = link.site_a_lan_networks
  const lanB = link.site_b_lan_networks
  editForm.value = {
    link_name: link.link_name,
    site_a: {
      subnet: link.site_a_subnet,
      lan_networks_str: Array.isArray(lanA) ? lanA.join(', ') : ''
    },
    site_b: {
      subnet: link.site_b_subnet,
      lan_networks_str: Array.isArray(lanB) ? lanB.join(', ') : ''
    },
    persistent_keepalive: link.persistent_keepalive ?? null,
    mtu: link.mtu ?? null
  }
  showEditModal.value = true
}

const closeEdit = () => {
  if (editSaving.value) return
  showEditModal.value = false
  editTarget.value = null
  editError.value = ''
}

const saveEdit = async () => {
  if (!editTarget.value || !editFormValid.value) return
  editSaving.value = true
  editError.value = ''
  try {
    await updateLink(editTarget.value.id, {
      link_name: editForm.value.link_name.trim(),
      site_a: {
        subnet: editForm.value.site_a.subnet.trim(),
        lan_networks: parseCIDRList(editForm.value.site_a.lan_networks_str)
      },
      site_b: {
        subnet: editForm.value.site_b.subnet.trim(),
        lan_networks: parseCIDRList(editForm.value.site_b.lan_networks_str)
      },
      ...(editForm.value.persistent_keepalive !== null && { persistent_keepalive: editForm.value.persistent_keepalive }),
      ...(editForm.value.mtu !== null && { mtu: editForm.value.mtu })
    })
    toastSuccess('Link updated successfully')
    showEditModal.value = false
    editTarget.value = null
    await fetchLinks()
  } catch (err: any) {
    const msg = err?.message || 'Failed to save changes'
    editError.value = msg
    toastError(msg)
  } finally {
    editSaving.value = false
  }
}

// ── Lifecycle ─────────────────────────────────────────────────────────────────

watch(() => links.value.length, (count) => {
  emit('count-updated', count)
})

onMounted(fetchLinks)

defineExpose({ refresh: fetchLinks })
</script>

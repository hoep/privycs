<template>
  <div>
    <!-- Stats Cards -->
    <div class="mt-8 grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
      <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Active Tokens</p>
              <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.active }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                <KeyIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">Ready for agent installation</p>
        </div>
        <div class="h-1 bg-primary-500"></div>
      </div>

      <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Enrolled (30d)</p>
              <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.used }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                <CheckCircleIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">Agents enrolled via tokens</p>
        </div>
        <div class="h-1 bg-success-500"></div>
      </div>

      <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Expired</p>
              <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.expired }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-warning-100 dark:bg-warning-900/30 rounded-lg">
                <ClockIcon class="h-7 w-7 text-warning-600 dark:text-warning-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">Tokens past expiry date</p>
        </div>
        <div class="h-1 bg-warning-500"></div>
      </div>

      <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Tokens</p>
              <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ tokens.length }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-surface-tertiary rounded-lg">
                <DocumentTextIcon class="h-7 w-7 text-text-tertiary" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">All enrollment tokens</p>
        </div>
        <div class="h-1 bg-surface-tertiary"></div>
      </div>
    </div>

    <!-- Token List -->
    <div class="bg-surface rounded-xl shadow-sm border border-border">
      <div class="p-6 border-b border-border">
        <div class="flex items-center justify-between">
          <div>
            <h3 class="text-lg font-semibold text-text">Enrollment Tokens</h3>
            <p class="mt-1 text-sm text-text-secondary">Manage agent enrollment tokens</p>
          </div>
          <button
            @click="showCreateModal = true"
            class="inline-flex items-center px-4 py-2 bg-primary-600 hover:bg-primary-700 text-white text-sm font-medium rounded-lg transition-colors"
          >
            <PlusIcon class="h-5 w-5 mr-2" />
            Create Token
          </button>
        </div>
      </div>

      <div class="overflow-x-auto">
        <table class="w-full">
          <thead class="bg-surface-secondary">
            <tr>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="sortBy('label')" class="group inline-flex">
                  Label
                  <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="sortColumn === 'label' && sortOrder === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'label' && sortOrder === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="sortBy('location')" class="group inline-flex">
                  Location
                  <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="sortColumn === 'location' && sortOrder === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'location' && sortOrder === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="sortBy('expires_at')" class="group inline-flex">
                  Expires
                  <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="sortColumn === 'expires_at' && sortOrder === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'expires_at' && sortOrder === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="sortBy('use_count')" class="group inline-flex">
                  Uses
                  <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="sortColumn === 'use_count' && sortOrder === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'use_count' && sortOrder === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="sortBy('status')" class="group inline-flex">
                  Status
                  <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="sortColumn === 'status' && sortOrder === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'status' && sortOrder === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">Actions</th>
            </tr>
          </thead>
          <tbody class="bg-surface divide-y divide-border">
            <tr v-if="loading" class="text-center">
              <td colspan="6" class="px-6 py-8 text-text-secondary">Loading tokens...</td>
            </tr>
            <tr v-else-if="paginatedTokens.length === 0" class="text-center">
              <td colspan="6" class="px-6 py-8 text-text-secondary">No enrollment tokens yet. Create one to get started.</td>
            </tr>
            <tr v-for="token in paginatedTokens" :key="token.id" class="hover:bg-surface-hover transition-colors">
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="text-sm font-medium text-text">{{ token.label }}</div>
                <div v-if="token.used_by_agent_id" class="text-xs text-text-tertiary mt-1">{{ token.used_by_agent_id }}</div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary">{{ token.location || '--' }}</td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary">{{ formatExpiry(token.expires_at) }}</td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary">{{ token.use_count }}/{{ token.max_uses }}</td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span :class="getStatusClasses(token)" class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium">
                  {{ getStatus(token) }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-right">
                <div class="flex items-center justify-end space-x-1">
                  <button
                    v-if="getStatus(token) === 'Active'"
                    @click="showInstallCommand(token)"
                    title="Copy install command"
                    class="p-1.5 text-primary-600 hover:bg-primary-50 dark:hover:bg-primary-900/20 rounded-md transition-colors"
                  >
                    <ClipboardDocumentIcon class="h-5 w-5" />
                  </button>
                  <button
                    v-if="getStatus(token) === 'Active'"
                    @click="revokeToken(token.id)"
                    title="Revoke token"
                    class="p-1.5 text-warning-600 hover:bg-warning-50 dark:hover:bg-warning-900/20 rounded-md transition-colors"
                  >
                    <NoSymbolIcon class="h-5 w-5" />
                  </button>
                  <button
                    v-if="getStatus(token) !== 'Active'"
                    @click="deleteToken(token.id)"
                    title="Delete token permanently"
                    class="p-1.5 text-error-600 hover:bg-error-50 dark:hover:bg-error-900/20 rounded-md transition-colors"
                  >
                    <TrashIcon class="h-5 w-5" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Pagination -->
      <div v-if="totalPages > 1" class="px-6 py-3 border-t border-border flex items-center justify-between">
        <p class="text-sm text-text-secondary">
          Showing {{ (currentPage - 1) * pageSize + 1 }} to {{ Math.min(currentPage * pageSize, sortedTokens.length) }} of {{ sortedTokens.length }} tokens
        </p>
        <div class="flex items-center space-x-2">
          <button
            @click="currentPage = currentPage - 1"
            :disabled="currentPage === 1"
            class="px-3 py-1.5 text-sm font-medium rounded-md border border-border text-text-secondary hover:bg-surface-secondary disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
          >
            Previous
          </button>
          <span class="text-sm text-text-secondary">Page {{ currentPage }} of {{ totalPages }}</span>
          <button
            @click="currentPage = currentPage + 1"
            :disabled="currentPage === totalPages"
            class="px-3 py-1.5 text-sm font-medium rounded-md border border-border text-text-secondary hover:bg-surface-secondary disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
          >
            Next
          </button>
        </div>
      </div>

      <!-- Footer for single page -->
      <div v-else-if="sortedTokens.length > 0" class="px-6 py-3 border-t border-border text-xs text-text-secondary">
        Showing {{ sortedTokens.length }} tokens
      </div>
    </div>

    <!-- Modals -->
    <CreateTokenModal
      :open="showCreateModal"
      @close="showCreateModal = false"
      @created="onTokenCreated"
    />
    <InstallCommandModal
      :open="showInstallModal"
      :token="selectedToken"
      @close="showInstallModal = false"
    />
    <ConfirmationModal
      :isOpen="showDeleteConfirm"
      title="Delete Enrollment Token"
      message="This will permanently delete the token. This action cannot be undone."
      confirmText="Delete"
      cancelText="Cancel"
      variant="danger"
      @confirm="confirmDeleteToken"
      @cancel="showDeleteConfirm = false"
    />
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import {
  KeyIcon,
  CheckCircleIcon,
  ClockIcon,
  PlusIcon,
  DocumentTextIcon,
  ChevronUpIcon,
  ChevronDownIcon,
  ChevronUpDownIcon,
  ClipboardDocumentIcon,
  NoSymbolIcon,
  TrashIcon
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api.js'
import { useToast } from '@/composables/useToast'
import CreateTokenModal from '@/components/enrollment/CreateTokenModal.vue'
import InstallCommandModal from '@/components/enrollment/InstallCommandModal.vue'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'

const { addToast } = useToast()
const loading = ref(true)
const tokens = ref([])
const stats = reactive({ active: 0, used: 0, expired: 0 })
const showCreateModal = ref(false)
const showInstallModal = ref(false)
const selectedToken = ref(null)

// Sorting
const sortColumn = ref(null)
const sortOrder = ref(null)

const sortBy = (column) => {
  if (sortColumn.value === column) {
    if (sortOrder.value === 'asc') sortOrder.value = 'desc'
    else { sortColumn.value = null; sortOrder.value = null }
  } else {
    sortColumn.value = column
    sortOrder.value = 'asc'
  }
}

const sortedTokens = computed(() => {
  if (!sortColumn.value || !sortOrder.value) return tokens.value
  const col = sortColumn.value
  const order = sortOrder.value === 'asc' ? 1 : -1
  return [...tokens.value].sort((a, b) => {
    let aVal, bVal
    if (col === 'status') {
      aVal = getStatus(a)
      bVal = getStatus(b)
    } else if (col === 'expires_at') {
      aVal = new Date(a.expires_at).getTime()
      bVal = new Date(b.expires_at).getTime()
      return (aVal - bVal) * order
    } else if (col === 'use_count') {
      return (a.use_count - b.use_count) * order
    } else {
      aVal = (a[col] || '').toString().toLowerCase()
      bVal = (b[col] || '').toString().toLowerCase()
    }
    if (typeof aVal === 'string') return aVal.localeCompare(bVal) * order
    return (aVal - bVal) * order
  })
})

// Pagination
const currentPage = ref(1)
const pageSize = 20
const totalPages = computed(() => Math.ceil(sortedTokens.value.length / pageSize))
const paginatedTokens = computed(() => {
  const start = (currentPage.value - 1) * pageSize
  return sortedTokens.value.slice(start, start + pageSize)
})

const loadTokens = async () => {
  try {
    loading.value = true
    const response = await apiRequest('/api/v1/admin/enrollment-tokens')
    tokens.value = response.tokens || []
    if (response.stats) {
      stats.active = response.stats.active || 0
      stats.used = response.stats.used || 0
      stats.expired = response.stats.expired || 0
    }
  } catch (err) {
    console.error('Failed to load enrollment tokens:', err)
  } finally {
    loading.value = false
  }
}

const onTokenCreated = (token) => {
  showCreateModal.value = false
  selectedToken.value = token
  showInstallModal.value = true
  loadTokens()
}

const showInstallCommand = (token) => {
  selectedToken.value = token
  showInstallModal.value = true
}

const revokeToken = async (id) => {
  try {
    await apiRequest(`/api/v1/admin/enrollment-tokens/${id}`, { method: 'DELETE' })
    addToast('Token revoked successfully', 'success')
    loadTokens()
  } catch (err) {
    addToast(`Failed to revoke token: ${err.message}`, 'error')
  }
}

const showDeleteConfirm = ref(false)
const deleteTargetId = ref(null)

const deleteToken = (id) => {
  deleteTargetId.value = id
  showDeleteConfirm.value = true
}

const confirmDeleteToken = async () => {
  showDeleteConfirm.value = false
  try {
    await apiRequest(`/api/v1/admin/enrollment-tokens/${deleteTargetId.value}?purge=true`, { method: 'DELETE' })
    addToast('Token permanently deleted', 'success')
    loadTokens()
  } catch (err) {
    addToast(`Failed to delete token: ${err.message}`, 'error')
  }
}

const getStatus = (token) => {
  if (token.is_revoked) return 'Revoked'
  if (new Date(token.expires_at) < new Date()) return 'Expired'
  if (token.use_count >= token.max_uses) return 'Used'
  return 'Active'
}

const getStatusClasses = (token) => {
  const status = getStatus(token)
  switch (status) {
    case 'Active': return 'bg-success-100 text-success-700 dark:bg-success-900/30 dark:text-success-400'
    case 'Used': return 'bg-primary-100 text-primary-700 dark:bg-primary-900/30 dark:text-primary-400'
    case 'Expired': return 'bg-warning-100 text-warning-700 dark:bg-warning-900/30 dark:text-warning-400'
    case 'Revoked': return 'bg-error-100 text-error-700 dark:bg-error-900/30 dark:text-error-400'
    default: return 'bg-surface-tertiary text-text-secondary'
  }
}

const formatExpiry = (dateStr) => {
  if (!dateStr) return 'Unknown'
  const date = new Date(dateStr)
  const now = new Date()
  const diff = date.getTime() - now.getTime()
  const hours = Math.floor(diff / (1000 * 60 * 60))
  const days = Math.floor(hours / 24)

  if (diff <= 0) return 'Expired'
  if (days > 0) return `${days}d ${hours % 24}h left`
  if (hours > 0) return `${hours}h left`
  const mins = Math.floor(diff / (1000 * 60))
  return `${mins}m left`
}

onMounted(loadTokens)
</script>

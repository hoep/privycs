<template>
  <div>
    <!-- KPI cards -->
    <div class="dx-enr">
      <div class="dx-ec" style="border-bottom-color:var(--teal)">
        <div class="top">
          <span class="l">Active Tokens</span>
          <span class="ei" style="color:var(--teal);background:rgba(0,205,171,.12)">
            <KeyIcon />
          </span>
        </div>
        <div class="v">{{ stats.active }}</div>
        <div class="d">Ready for agent installation</div>
      </div>

      <div class="dx-ec" style="border-bottom-color:var(--ok-fg)">
        <div class="top">
          <span class="l">Enrolled (30d)</span>
          <span class="ei" style="color:var(--ok-fg);background:rgba(34,197,94,.12)">
            <CheckCircleIcon />
          </span>
        </div>
        <div class="v">{{ stats.used }}</div>
        <div class="d">Agents enrolled via tokens</div>
      </div>

      <div class="dx-ec" style="border-bottom-color:var(--warn-fg)">
        <div class="top">
          <span class="l">Expired</span>
          <span class="ei" style="color:var(--warn-fg);background:rgba(255,193,7,.12)">
            <ClockIcon />
          </span>
        </div>
        <div class="v">{{ stats.expired }}</div>
        <div class="d">Tokens past expiry date</div>
      </div>

      <div class="dx-ec" style="border-bottom-color:var(--line-2)">
        <div class="top">
          <span class="l">Total Tokens</span>
          <span class="ei" style="color:var(--fg-3);background:rgba(120,130,140,.12)">
            <DocumentTextIcon />
          </span>
        </div>
        <div class="v">{{ tokens.length }}</div>
        <div class="d">All enrollment tokens</div>
      </div>
    </div>

    <!-- Token list -->
    <div class="panel">
      <div class="ph">
        <div>
          <span class="hl"><span class="gi"><KeyIcon /></span> Enrollment Tokens</span>
          <div style="font-size:12px;color:var(--fg-3);margin-top:3px">Manage agent enrollment tokens</div>
        </div>
        <button class="btn btn-primary btn-sm" @click="showCreateModal = true">
          <PlusIcon style="width:15px;height:15px" />
          Create Token
        </button>
      </div>

      <div style="overflow-x:auto">
        <table class="tbl">
          <thead>
            <tr>
              <th>
                <button @click="sortBy('label')" style="display:inline-flex;align-items:center;gap:5px;background:none;border:0;color:inherit;cursor:pointer;font:inherit;padding:0">
                  Label
                  <ChevronDownIcon v-if="sortColumn === 'label' && sortOrder === 'desc'" style="width:13px;height:13px" />
                  <ChevronUpIcon v-else-if="sortColumn === 'label' && sortOrder === 'asc'" style="width:13px;height:13px" />
                  <ChevronUpDownIcon v-else style="width:13px;height:13px;opacity:.4" />
                </button>
              </th>
              <th>
                <button @click="sortBy('location')" style="display:inline-flex;align-items:center;gap:5px;background:none;border:0;color:inherit;cursor:pointer;font:inherit;padding:0">
                  Location
                  <ChevronDownIcon v-if="sortColumn === 'location' && sortOrder === 'desc'" style="width:13px;height:13px" />
                  <ChevronUpIcon v-else-if="sortColumn === 'location' && sortOrder === 'asc'" style="width:13px;height:13px" />
                  <ChevronUpDownIcon v-else style="width:13px;height:13px;opacity:.4" />
                </button>
              </th>
              <th>
                <button @click="sortBy('expires_at')" style="display:inline-flex;align-items:center;gap:5px;background:none;border:0;color:inherit;cursor:pointer;font:inherit;padding:0">
                  Expires
                  <ChevronDownIcon v-if="sortColumn === 'expires_at' && sortOrder === 'desc'" style="width:13px;height:13px" />
                  <ChevronUpIcon v-else-if="sortColumn === 'expires_at' && sortOrder === 'asc'" style="width:13px;height:13px" />
                  <ChevronUpDownIcon v-else style="width:13px;height:13px;opacity:.4" />
                </button>
              </th>
              <th>
                <button @click="sortBy('use_count')" style="display:inline-flex;align-items:center;gap:5px;background:none;border:0;color:inherit;cursor:pointer;font:inherit;padding:0">
                  Uses
                  <ChevronDownIcon v-if="sortColumn === 'use_count' && sortOrder === 'desc'" style="width:13px;height:13px" />
                  <ChevronUpIcon v-else-if="sortColumn === 'use_count' && sortOrder === 'asc'" style="width:13px;height:13px" />
                  <ChevronUpDownIcon v-else style="width:13px;height:13px;opacity:.4" />
                </button>
              </th>
              <th>
                <button @click="sortBy('status')" style="display:inline-flex;align-items:center;gap:5px;background:none;border:0;color:inherit;cursor:pointer;font:inherit;padding:0">
                  Status
                  <ChevronDownIcon v-if="sortColumn === 'status' && sortOrder === 'desc'" style="width:13px;height:13px" />
                  <ChevronUpIcon v-else-if="sortColumn === 'status' && sortOrder === 'asc'" style="width:13px;height:13px" />
                  <ChevronUpDownIcon v-else style="width:13px;height:13px;opacity:.4" />
                </button>
              </th>
              <th style="text-align:right">Actions</th>
            </tr>
          </thead>
          <tbody>
            <!-- Loading state -->
            <tr v-if="loading">
              <td colspan="6" style="text-align:center;padding:32px 18px;color:var(--fg-3)">Loading tokens...</td>
            </tr>
            <!-- Empty state -->
            <tr v-else-if="paginatedTokens.length === 0">
              <td colspan="6" style="padding:0;border:0">
                <div class="empty">
                  <div class="ic">
                    <KeyIcon />
                  </div>
                  <h3>No enrollment tokens</h3>
                  <p>Create a token to enroll your first agent</p>
                </div>
              </td>
            </tr>
            <!-- Data rows -->
            <tr v-for="token in paginatedTokens" :key="token.id">
              <td>
                <div class="dx-tok">
                  <b>{{ token.label }}</b>
                  <small v-if="token.used_by_agent_id">{{ token.used_by_agent_id }}</small>
                </div>
              </td>
              <td class="ip">{{ token.location || '--' }}</td>
              <td class="ip">{{ formatExpiry(token.expires_at) }}</td>
              <td class="ip">{{ token.use_count }}/{{ token.max_uses }}</td>
              <td>
                <span class="pill" :class="{
                  'on':   getStatus(token) === 'Active',
                  'warn': getStatus(token) === 'Expired',
                  'err':  getStatus(token) === 'Revoked',
                  'used': getStatus(token) === 'Used'
                }">
                  <i class="pdot"></i>{{ getStatus(token) }}
                </span>
              </td>
              <td style="text-align:right">
                <div class="rowact" style="justify-content:flex-end">
                  <button
                    v-if="getStatus(token) === 'Active'"
                    @click="showInstallCommand(token)"
                    title="Copy install command"
                  >
                    <ClipboardDocumentIcon />
                  </button>
                  <button
                    v-if="getStatus(token) === 'Active'"
                    @click="revokeToken(token.id)"
                    title="Revoke token"
                  >
                    <NoSymbolIcon />
                  </button>
                  <button
                    v-if="getStatus(token) !== 'Active'"
                    @click="deleteToken(token.id)"
                    title="Delete token permanently"
                  >
                    <TrashIcon />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Pagination -->
      <div v-if="totalPages > 1" style="padding:12px 18px;border-top:1px solid var(--line);display:flex;align-items:center;justify-content:space-between;gap:12px;flex-wrap:wrap">
        <span style="font-family:var(--mono);font-size:11px;color:var(--fg-4)">
          Showing {{ (currentPage - 1) * pageSize + 1 }}–{{ Math.min(currentPage * pageSize, sortedTokens.length) }} of {{ sortedTokens.length }}
        </span>
        <div style="display:flex;align-items:center;gap:8px">
          <button
            @click="currentPage = currentPage - 1"
            :disabled="currentPage === 1"
            class="btn btn-sm"
            style="min-width:80px"
          >Previous</button>
          <span style="font-family:var(--mono);font-size:11px;color:var(--fg-4)">{{ currentPage }} / {{ totalPages }}</span>
          <button
            @click="currentPage = currentPage + 1"
            :disabled="currentPage === totalPages"
            class="btn btn-sm"
            style="min-width:80px"
          >Next</button>
        </div>
      </div>

      <!-- Single-page footer -->
      <div v-else-if="sortedTokens.length > 0" style="padding:10px 18px;border-top:1px solid var(--line);font-family:var(--mono);font-size:11px;color:var(--fg-4)">
        {{ sortedTokens.length }} token{{ sortedTokens.length === 1 ? '' : 's' }}
      </div>
    </div>

    <!-- Modals (untouched) -->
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

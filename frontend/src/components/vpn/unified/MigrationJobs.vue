<template>
  <div>
    <!-- Toolbar -->
    <div class="mb-6 flex flex-wrap items-center justify-between gap-3">
      <div>
        <h2 class="text-lg font-semibold text-text">Migration Jobs</h2>
        <p class="text-sm text-text-secondary">
          Interface migrations and digital-twin clone jobs across all agents
        </p>
      </div>
      <div class="flex items-center gap-3">
        <div class="flex items-center gap-2 text-sm text-text-secondary">
          <div class="w-2 h-2 bg-success-500 rounded-full animate-pulse" />
          <span>Auto-refresh</span>
        </div>
        <button
          type="button" @click="load"
          class="inline-flex items-center gap-x-1.5 rounded-md bg-surface border border-border px-3 py-2 text-sm font-medium text-text hover:bg-surface-tertiary transition-colors"
        >
          <ArrowPathIcon :class="['h-4 w-4', loading ? 'animate-spin' : '']" />
          Refresh
        </button>
      </div>
    </div>

    <!-- Stats Cards -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
      <div
        v-for="card in statCards" :key="card.key"
        class="relative overflow-hidden card hover:shadow-md transition-shadow"
      >
        <div class="p-6 h-[130px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">{{ card.label }}</p>
              <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ card.value }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div :class="['p-2.5 rounded-lg', card.iconWrap]">
                <component :is="card.icon" :class="['h-7 w-7', card.iconColor]" />
              </div>
            </div>
          </div>
        </div>
        <div :class="['h-1', card.accent]" />
      </div>
    </div>

    <!-- Filter + bulk actions -->
    <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
      <Listbox v-model="statusFilter">
        <div class="relative w-56">
          <ListboxButton
            class="relative w-full cursor-pointer rounded-md bg-surface border border-border py-2 pl-3 pr-10 text-left text-sm text-text hover:bg-surface-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500"
          >
            <span class="block truncate">{{ filterLabel }}</span>
            <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
              <ChevronUpDownIcon class="h-5 w-5 text-text-secondary" />
            </span>
          </ListboxButton>
          <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
            <ListboxOptions
              class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-surface border border-border py-1 text-sm shadow-lg focus:outline-none"
            >
              <ListboxOption
                v-for="opt in filterOptions" :key="opt.value" :value="opt.value" v-slot="{ active, selected }"
              >
                <li :class="[active ? 'bg-primary-50 text-primary-700 dark:bg-primary-900/20 dark:text-primary-300' : 'text-text', 'relative cursor-pointer select-none py-2 pl-9 pr-4']">
                  <span :class="['block truncate', selected ? 'font-semibold' : 'font-normal']">{{ opt.label }}</span>
                  <span v-if="selected" class="absolute inset-y-0 left-0 flex items-center pl-3 text-primary-600">
                    <CheckIcon class="h-4 w-4" />
                  </span>
                </li>
              </ListboxOption>
            </ListboxOptions>
          </transition>
        </div>
      </Listbox>
      <div class="flex items-center gap-3">
        <button
          v-if="selectedIds.length > 0"
          type="button" @click="askBulkDelete"
          class="inline-flex items-center gap-x-1.5 rounded-md bg-error-600 px-3 py-2 text-sm font-medium text-white hover:bg-error-700 transition-colors"
        >
          <TrashIcon class="h-4 w-4" />
          Delete selected ({{ selectedIds.length }})
        </button>
        <p class="text-sm text-text-secondary">{{ filteredJobs.length }} of {{ jobs.length }} job(s)</p>
      </div>
    </div>

    <!-- Loading -->
    <div v-if="loading && jobs.length === 0" class="card p-12 text-center">
      <ArrowPathIcon class="h-8 w-8 mx-auto text-text-secondary animate-spin" />
      <p class="mt-3 text-sm text-text-secondary">Loading migration jobs…</p>
    </div>

    <!-- Empty -->
    <div v-else-if="filteredJobs.length === 0" class="card p-12 text-center">
      <ArrowsRightLeftIcon class="h-8 w-8 mx-auto text-text-secondary" />
      <p class="mt-3 text-sm font-medium text-text">No migration jobs</p>
      <p class="mt-1 text-sm text-text-secondary">
        {{ jobs.length === 0 ? 'Migrations and digital-twin clones will appear here.' : 'No jobs match the selected filter.' }}
      </p>
    </div>

    <!-- Table -->
    <div v-else class="bg-surface border border-border rounded-lg overflow-hidden">
      <div class="overflow-x-auto">
        <table class="min-w-full divide-y divide-border">
          <thead class="bg-surface-secondary">
            <tr>
              <th class="px-4 py-3 text-left">
                <input
                  type="checkbox" :checked="allVisibleSelected" @change="toggleSelectAll"
                  class="h-4 w-4 rounded border-border text-primary-600 focus:ring-primary-500"
                  aria-label="Select all jobs"
                />
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Protocol</th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Mode</th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Migration</th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Status</th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Progress</th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Created</th>
              <th class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">Actions</th>
            </tr>
          </thead>
          <tbody class="bg-surface divide-y divide-border">
            <tr
              v-for="job in filteredJobs" :key="job.id"
              :class="['transition-colors', isSelected(job.id) ? 'bg-primary-50 dark:bg-primary-900/20' : 'hover:bg-surface-secondary']"
            >
              <td class="px-4 py-4">
                <input
                  type="checkbox" :checked="isSelected(job.id)" @change="toggleSelect(job.id)"
                  class="h-4 w-4 rounded border-border text-primary-600 focus:ring-primary-500"
                  :aria-label="`Select job ${job.id}`"
                />
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span :class="['inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset', protocolBadgeClass(job.protocol)]">
                  {{ protocolLabel(job.protocol) }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-text capitalize">
                {{ job.migration_mode || '—' }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="flex items-center gap-2 text-sm text-text">
                  <span class="max-w-[9rem] truncate" :title="job.source_agent_id">{{ job.source_agent_id }}</span>
                  <ArrowsRightLeftIcon class="h-3.5 w-3.5 flex-shrink-0 text-text-secondary" />
                  <span class="max-w-[9rem] truncate" :title="job.target_agent_id">{{ job.target_agent_id }}</span>
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span :class="['inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-xs font-medium', statusBadgeClass(job.status)]">
                  <component :is="statusIcon(job.status)" :class="['h-3 w-3', statusKind(job.status) === 'running' ? 'animate-spin' : '']" />
                  {{ statusLabel(job.status) }}
                </span>
              </td>
              <td class="px-6 py-4 min-w-[14rem]">
                <div class="flex items-center gap-2">
                  <div class="h-1.5 flex-1 rounded-full bg-surface-tertiary overflow-hidden">
                    <div
                      :class="['h-full rounded-full transition-all', progressFillClass(job.status)]"
                      :style="{ width: clampPct(job.progress) + '%' }"
                    />
                  </div>
                  <span class="text-xs tabular-nums text-text-secondary w-9 text-right">{{ clampPct(job.progress) }}%</span>
                </div>
                <p class="mt-1 text-xs truncate" :class="statusKind(job.status) === 'failed' ? 'text-error-600 dark:text-error-400' : 'text-text-secondary'"
                   :title="jobDetail(job)">
                  {{ jobDetail(job) }}
                </p>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <p class="text-sm text-text" :title="job.created_at">{{ timeAgo(job.created_at) }}</p>
                <p class="text-xs text-text-secondary truncate max-w-[10rem]">by {{ job.created_by || 'unknown' }}</p>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-right">
                <Menu as="div" class="relative inline-block text-left">
                  <MenuButton class="p-1 rounded-md text-text-secondary hover:bg-surface-tertiary hover:text-text transition-colors">
                    <EllipsisVerticalIcon class="h-5 w-5" />
                  </MenuButton>
                  <transition
                    enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100"
                    leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95"
                  >
                    <MenuItems class="absolute right-0 z-20 mt-1 w-52 origin-top-right divide-y divide-border rounded-md bg-surface border border-border shadow-lg focus:outline-none">
                      <div class="py-1">
                        <MenuItem v-if="canRollback(job)" v-slot="{ active }">
                          <button
                            type="button" @click="askRollback(job)"
                            :class="[active ? 'bg-surface-tertiary' : '', 'flex w-full items-center px-3 py-2 text-sm text-text']"
                          >
                            <ArrowUturnLeftIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-4']" />
                            Roll back migration
                          </button>
                        </MenuItem>
                        <div v-if="!canRollback(job)" class="px-3 py-2 text-xs text-text-secondary">
                          No rollback available
                        </div>
                      </div>
                      <div class="py-1">
                        <MenuItem v-slot="{ active }">
                          <button
                            type="button" @click="askDelete(job)"
                            :class="[active ? 'bg-error-50 dark:bg-error-900/20' : '', 'flex w-full items-center px-3 py-2 text-sm text-error-700 dark:text-error-300']"
                          >
                            <TrashIcon class="mr-3 size-4" />
                            Delete job record
                          </button>
                        </MenuItem>
                      </div>
                    </MenuItems>
                  </transition>
                </Menu>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Confirm Dialog -->
    <TransitionRoot :show="confirmOpen" as="template">
      <Dialog as="div" class="relative z-50" @close="closeConfirm">
        <TransitionChild
          as="template" enter="duration-150 ease-out" enter-from="opacity-0" enter-to="opacity-100"
          leave="duration-100 ease-in" leave-from="opacity-100" leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-black/40" />
        </TransitionChild>
        <div class="fixed inset-0 flex items-center justify-center p-4">
          <TransitionChild
            as="template" enter="duration-150 ease-out" enter-from="opacity-0 scale-95" enter-to="opacity-100 scale-100"
            leave="duration-100 ease-in" leave-from="opacity-100 scale-100" leave-to="opacity-0 scale-95"
          >
            <DialogPanel class="w-full max-w-md rounded-lg bg-surface border border-border shadow-xl">
              <div class="p-6">
                <div class="flex items-start gap-3">
                  <div :class="['flex-shrink-0 rounded-full p-2', pending && pending.kind === 'rollback' ? 'bg-warning-100 dark:bg-warning-900/30' : 'bg-error-100 dark:bg-error-900/30']">
                    <ExclamationTriangleIcon :class="['h-5 w-5', pending && pending.kind === 'rollback' ? 'text-warning-600 dark:text-warning-400' : 'text-error-600 dark:text-error-400']" />
                  </div>
                  <div class="min-w-0">
                    <DialogTitle class="text-base font-semibold text-text">{{ dialogTitle }}</DialogTitle>
                    <p class="mt-1 text-sm text-text-secondary">{{ dialogBody }}</p>
                  </div>
                </div>
                <div class="mt-6 flex justify-end gap-3">
                  <button
                    type="button" :disabled="acting" @click="closeConfirm"
                    class="px-4 py-2 rounded-md text-sm font-medium bg-surface-tertiary text-text hover:bg-surface-secondary disabled:opacity-50 transition-colors"
                  >
                    Cancel
                  </button>
                  <button
                    type="button" :disabled="acting" @click="confirmAction"
                    :class="[
                      pending && pending.kind === 'rollback' ? 'bg-warning-600 hover:bg-warning-700' : 'bg-error-600 hover:bg-error-700',
                      'inline-flex items-center px-4 py-2 rounded-md text-sm font-medium text-white disabled:opacity-50 transition-colors'
                    ]"
                  >
                    <ArrowPathIcon v-if="acting" class="h-4 w-4 mr-2 animate-spin" />
                    {{ pending && pending.kind === 'rollback' ? 'Roll back' : 'Delete' }}
                  </button>
                </div>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </Dialog>
    </TransitionRoot>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import {
  Menu, MenuButton, MenuItems, MenuItem,
  Listbox, ListboxButton, ListboxOptions, ListboxOption,
  Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild,
} from '@headlessui/vue'
import {
  ArrowsRightLeftIcon, ArrowPathIcon, CheckCircleIcon, XCircleIcon, ClockIcon,
  EllipsisVerticalIcon, TrashIcon, ArrowUturnLeftIcon, ChevronUpDownIcon, CheckIcon,
  ExclamationTriangleIcon,
} from '@heroicons/vue/24/outline'
import { getMigrationJobs, rollbackMigration, cancelMigration } from '@/services/migrationApi'
import { useToast } from '@/composables/useToast'

const { showToast } = useToast()

const jobs = ref([])
const loading = ref(true)
const statusFilter = ref('all')
const selectedIds = ref([])
let pollTimer = null

// status -> coarse kind. The migration service emits several in-flight
// strings (pending/running/deploying/...); anything not done/failed/
// rolled-back is treated as still running.
const statusKind = (s) => {
  const v = String(s || '').toLowerCase()
  if (v.includes('complet') || v === 'done' || v === 'success') return 'done'
  if (v.includes('fail') || v.includes('error')) return 'failed'
  if (v.includes('rollback') || v.includes('rolled')) return 'rolledback'
  return 'running'
}

const load = async () => {
  try {
    const res = await getMigrationJobs()
    jobs.value = (Array.isArray(res?.jobs) ? res.jobs : []).filter(Boolean)
    // Drop selections for jobs that no longer exist.
    const live = new Set(jobs.value.map((j) => j.id))
    selectedIds.value = selectedIds.value.filter((id) => live.has(id))
  } catch (e) {
    showToast(e?.message || 'Failed to load migration jobs', 'error')
  } finally {
    loading.value = false
  }
}

const filterOptions = [
  { value: 'all', label: 'All jobs' },
  { value: 'running', label: 'Running' },
  { value: 'done', label: 'Completed' },
  { value: 'failed', label: 'Failed' },
  { value: 'rolledback', label: 'Rolled back' },
]
const filterLabel = computed(() => filterOptions.find((o) => o.value === statusFilter.value)?.label || 'All jobs')

const sortedJobs = computed(() =>
  [...jobs.value].sort((a, b) => String(b.created_at || '').localeCompare(String(a.created_at || '')))
)
const filteredJobs = computed(() =>
  statusFilter.value === 'all'
    ? sortedJobs.value
    : sortedJobs.value.filter((j) => statusKind(j.status) === statusFilter.value)
)

const countOf = (kind) => jobs.value.filter((j) => statusKind(j.status) === kind).length
const statCards = computed(() => [
  { key: 'total', label: 'Total Jobs', value: jobs.value.length, icon: ArrowsRightLeftIcon,
    iconWrap: 'bg-primary-100 dark:bg-primary-900/30', iconColor: 'text-primary-600 dark:text-primary-400', accent: 'bg-primary-500' },
  { key: 'running', label: 'Running', value: countOf('running'), icon: ClockIcon,
    iconWrap: 'bg-info-100 dark:bg-info-900/30', iconColor: 'text-info-600 dark:text-info-400', accent: 'bg-info-500' },
  { key: 'done', label: 'Completed', value: countOf('done'), icon: CheckCircleIcon,
    iconWrap: 'bg-success-100 dark:bg-success-900/30', iconColor: 'text-success-600 dark:text-success-400', accent: 'bg-success-500' },
  { key: 'failed', label: 'Failed', value: countOf('failed'), icon: XCircleIcon,
    iconWrap: 'bg-error-100 dark:bg-error-900/30', iconColor: 'text-error-600 dark:text-error-400', accent: 'bg-error-500' },
])

const clampPct = (p) => Math.max(0, Math.min(100, Math.round(Number(p) || 0)))

const statusLabel = (s) => {
  switch (statusKind(s)) {
    case 'done': return 'Completed'
    case 'failed': return 'Failed'
    case 'rolledback': return 'Rolled back'
    default: return s ? String(s).replace(/_/g, ' ') : 'Running'
  }
}
const statusIcon = (s) => {
  switch (statusKind(s)) {
    case 'done': return CheckCircleIcon
    case 'failed': return XCircleIcon
    case 'rolledback': return ArrowUturnLeftIcon
    default: return ArrowPathIcon
  }
}
const statusBadgeClass = (s) => {
  switch (statusKind(s)) {
    case 'done': return 'bg-success-100 text-success-700 dark:bg-success-900/30 dark:text-success-300'
    case 'failed': return 'bg-error-100 text-error-700 dark:bg-error-900/30 dark:text-error-300'
    case 'rolledback': return 'bg-warning-100 text-warning-700 dark:bg-warning-900/30 dark:text-warning-300'
    default: return 'bg-info-100 text-info-700 dark:bg-info-900/30 dark:text-info-300'
  }
}
const progressFillClass = (s) => {
  switch (statusKind(s)) {
    case 'done': return 'bg-success-500'
    case 'failed': return 'bg-error-500'
    case 'rolledback': return 'bg-warning-500'
    default: return 'bg-primary-500'
  }
}

const protocolLabel = (p) => {
  switch (String(p || '').toLowerCase()) {
    case 'wireguard': return 'WireGuard'
    case 'openvpn': return 'OpenVPN'
    case 'ipsec': return 'IPSec'
    default: return p || 'Unknown'
  }
}
const protocolBadgeClass = (p) => {
  switch (String(p || '').toLowerCase()) {
    case 'wireguard': return 'bg-primary-50 text-primary-700 ring-primary-600/20 dark:bg-primary-900/20 dark:text-primary-300'
    case 'openvpn': return 'bg-warning-50 text-warning-700 ring-warning-600/20 dark:bg-warning-900/20 dark:text-warning-300'
    case 'ipsec': return 'bg-info-50 text-info-700 ring-info-600/20 dark:bg-info-900/20 dark:text-info-300'
    default: return 'bg-surface-tertiary text-text-secondary ring-border'
  }
}

const jobDetail = (job) => {
  if (statusKind(job.status) === 'failed' && job.error_message) return job.error_message
  if (job.progress_detail) return job.progress_detail
  const total = Number(job.items_total) || 0
  if (total > 0) return `${Number(job.items_completed) || 0} of ${total} items`
  return ''
}

// Rollback is only meaningful once a migration has produced a clone to
// undo — completed jobs, or failed jobs that may have deployed partially.
const canRollback = (job) => {
  const k = statusKind(job.status)
  return (k === 'done' || k === 'failed') && !!job.target_interface_id
}

const timeAgo = (iso) => {
  if (!iso) return '—'
  const t = new Date(iso).getTime()
  if (Number.isNaN(t)) return '—'
  const diff = Math.floor((Date.now() - t) / 1000)
  if (diff < 60) return 'just now'
  if (diff < 3600) return `${Math.floor(diff / 60)}m ago`
  if (diff < 86400) return `${Math.floor(diff / 3600)}h ago`
  if (diff < 604800) return `${Math.floor(diff / 86400)}d ago`
  return new Date(iso).toLocaleDateString()
}

// --- selection ---
const isSelected = (id) => selectedIds.value.includes(id)
const toggleSelect = (id) => {
  selectedIds.value = isSelected(id)
    ? selectedIds.value.filter((x) => x !== id)
    : [...selectedIds.value, id]
}
const allVisibleSelected = computed(() =>
  filteredJobs.value.length > 0 && filteredJobs.value.every((j) => isSelected(j.id))
)
const toggleSelectAll = () => {
  const visible = filteredJobs.value.map((j) => j.id)
  if (allVisibleSelected.value) {
    selectedIds.value = selectedIds.value.filter((id) => !visible.includes(id))
  } else {
    selectedIds.value = [...new Set([...selectedIds.value, ...visible])]
  }
}

// --- confirm dialog (rollback / delete / bulk-delete) ---
const confirmOpen = ref(false)
const pending = ref(null) // { kind: 'rollback'|'delete'|'bulk-delete', job?, ids? }
const acting = ref(false)

const askRollback = (job) => { pending.value = { kind: 'rollback', job }; confirmOpen.value = true }
const askDelete = (job) => { pending.value = { kind: 'delete', job }; confirmOpen.value = true }
const askBulkDelete = () => {
  if (selectedIds.value.length === 0) return
  pending.value = { kind: 'bulk-delete', ids: [...selectedIds.value] }
  confirmOpen.value = true
}
const closeConfirm = () => { if (!acting.value) { confirmOpen.value = false; pending.value = null } }

const dialogTitle = computed(() => {
  if (!pending.value) return ''
  if (pending.value.kind === 'rollback') return 'Roll back migration?'
  if (pending.value.kind === 'bulk-delete') return `Delete ${pending.value.ids.length} job record(s)?`
  return 'Delete job record?'
})
const dialogBody = computed(() => {
  if (!pending.value) return ''
  if (pending.value.kind === 'rollback') {
    return 'This reverses the migration: the cloned interface and its entities on the target agent are removed. The source interface is untouched.'
  }
  return 'This removes the job record(s) from the list. It does not undo a completed migration — use Roll back for that.'
})

const confirmAction = async () => {
  if (!pending.value) return
  acting.value = true
  try {
    if (pending.value.kind === 'rollback') {
      await rollbackMigration(pending.value.job.id)
      showToast('Rollback started', 'success')
    } else if (pending.value.kind === 'bulk-delete') {
      let ok = 0
      for (const id of pending.value.ids) {
        try { await cancelMigration(id); ok++ } catch { /* counted below */ }
      }
      selectedIds.value = []
      showToast(`Deleted ${ok} of ${pending.value.ids.length} job record(s)`, ok > 0 ? 'success' : 'error')
    } else {
      await cancelMigration(pending.value.job.id)
      showToast('Migration job record deleted', 'success')
    }
    confirmOpen.value = false
    pending.value = null
    await load()
  } catch (e) {
    showToast(e?.message || 'Action failed', 'error')
  } finally {
    acting.value = false
  }
}

onMounted(() => {
  load()
  // Jobs in progress advance server-side — poll so the table stays live.
  pollTimer = setInterval(load, 5000)
})
onUnmounted(() => {
  if (pollTimer) clearInterval(pollTimer)
})
</script>

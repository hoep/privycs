<template>
  <div>
    <!-- Stats Overview Cards -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
      <div class="relative overflow-hidden card rounded-xl shadow-sm hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Grants</p>
              <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.total }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                <ShieldCheckIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">All access grant connections</p>
        </div>
        <div class="h-1 bg-primary-500"></div>
      </div>

      <div class="relative overflow-hidden card rounded-xl shadow-sm hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Allowed</p>
              <p class="mt-3 text-4xl font-bold text-success-600 dark:text-success-400 tabular-nums leading-tight">{{ stats.allowed }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                <CheckCircleIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">Full, SSH, Web, RDP, Custom</p>
        </div>
        <div class="h-1 bg-success-500"></div>
      </div>

      <div class="relative overflow-hidden card rounded-xl shadow-sm hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Denied</p>
              <p class="mt-3 text-4xl font-bold text-error-600 dark:text-error-400 tabular-nums leading-tight">{{ stats.denied }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-error-100 dark:bg-error-900/30 rounded-lg">
                <XCircleIcon class="h-7 w-7 text-error-600 dark:text-error-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">Explicitly denied access</p>
        </div>
        <div class="h-1 bg-error-500"></div>
      </div>

      <div class="relative overflow-hidden card rounded-xl shadow-sm hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Restricted / Expiring</p>
              <p class="mt-3 text-4xl font-bold text-warning-600 dark:text-warning-400 tabular-nums leading-tight">{{ stats.restricted }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-warning-100 dark:bg-warning-900/30 rounded-lg">
                <ExclamationTriangleIcon class="h-7 w-7 text-warning-600 dark:text-warning-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">Restricted or expiring within 7 days</p>
        </div>
        <div class="h-1 bg-warning-500"></div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="flex items-center justify-center py-24">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-success-600"></div>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="card rounded-xl shadow-sm p-12 text-center">
      <ExclamationTriangleIcon class="h-12 w-12 text-error-500 mx-auto mb-4" />
      <p class="text-text font-medium mb-2">Failed to load topology data</p>
      <p class="text-sm text-text-secondary mb-4">{{ error }}</p>
      <button @click="fetchData" class="px-4 py-2 bg-primary-600 text-white rounded-lg text-sm hover:bg-primary-700 transition-colors">
        Retry
      </button>
    </div>

    <!-- Empty State -->
    <div v-else-if="grants.length === 0 && !loading" class="card rounded-xl shadow-sm p-16 text-center">
      <MapIcon class="h-16 w-16 text-text-tertiary mx-auto mb-4" />
      <p class="text-lg font-medium text-text mb-2">No access grants configured</p>
      <p class="text-sm text-text-secondary">Create access grants in the Network Access tab to see the topology visualization.</p>
    </div>

    <!-- Access Matrix Heatmap -->
    <div v-else class="card rounded-xl shadow-sm overflow-hidden">
      <div class="px-6 pt-5 pb-3 border-b border-border/30 flex items-center justify-between">
        <div>
          <h3 class="text-sm font-semibold text-text">Access Matrix</h3>
          <p class="text-xs text-text-tertiary mt-0.5">{{ matrixUsers.length }} Users &times; {{ matrixNetworks.length }} Networks</p>
        </div>
        <div class="flex items-center space-x-4">
          <label class="flex items-center space-x-2 cursor-pointer">
            <input type="checkbox" v-model="showGroupHeaders" class="rounded border-border text-primary-600 focus:ring-primary-500" />
            <span class="text-xs text-text-secondary">Group headers</span>
          </label>
        </div>
      </div>

      <v-chart
        ref="chartRef"
        class="w-full"
        :style="{ height: chartHeight + 'px' }"
        :option="chartOption"
        :theme="currentTheme"
        autoresize
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import {
  ShieldCheckIcon,
  CheckCircleIcon,
  XCircleIcon,
  ExclamationTriangleIcon,
  MapIcon
} from '@heroicons/vue/24/outline'

import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { HeatmapChart } from 'echarts/charts'
import {
  GridComponent,
  TooltipComponent,
  VisualMapPiecewiseComponent
} from 'echarts/components'
import VChart from 'vue-echarts'
import { useChartTheme } from '@/composables/useChartTheme'

use([
  CanvasRenderer,
  HeatmapChart,
  GridComponent,
  TooltipComponent,
  VisualMapPiecewiseComponent
])

// ── Theme ──

const { currentTheme, tooltipColors, isDarkMode } = useChartTheme()

// Read CSS variable as rgb() color, with hex fallback for ECharts compatibility
function getCssColor(varName: string, fallback: string): string {
  try {
    const val = getComputedStyle(document.documentElement).getPropertyValue(varName).trim()
    if (val) return `rgb(${val})`
  } catch (e) { /* SSR or test env */ }
  return fallback
}

// ── State ──

const loading = ref(false)
const error = ref<string | null>(null)
const grants = ref<any[]>([])
const users = ref<any[]>([])
const networks = ref<any[]>([])
const allPeers = ref<any[]>([])
const rawUserGroups = ref<any[]>([])
const rawNetworkGroups = ref<any[]>([])

const chartRef = ref<InstanceType<typeof VChart> | null>(null)
const showGroupHeaders = ref(true)

// ── Helpers ──

function getUserId(member: any): string {
  return member.user_id || member.id
}

// ── Stats ──

const SEVEN_DAYS_MS = 7 * 24 * 60 * 60 * 1000

const stats = computed(() => {
  const total = grants.value.length
  const denied = grants.value.filter(g => g.access_type === 'deny').length
  const expiringOrRestricted = grants.value.filter(g => {
    if (g.access_type === 'restricted') return true
    if (g.expires_at && new Date(g.expires_at).getTime() < Date.now() + SEVEN_DAYS_MS) return true
    return false
  }).length
  const allowed = total - denied - expiringOrRestricted
  return { total, allowed, denied, restricted: expiringOrRestricted }
})

// ── Access type encoding ──
// Numeric values for heatmap cells, mapped to colors via visualMap

const ACCESS_VALUES: Record<string, number> = {
  full: 5,
  ssh_only: 4,
  web_only: 3,
  rdp_only: 2,
  custom: 1,
  deny: -1,
  restricted: -2
}

const ACCESS_LABELS: Record<number, string> = {
  5: 'Full Access',
  4: 'SSH Only',
  3: 'Web Only',
  2: 'RDP Only',
  1: 'Custom',
  [-1]: 'Denied',
  [-2]: 'Restricted'
}

const ACCESS_COLORS: Record<number, string> = {
  5: 'rgb(var(--color-success-500))',   // ok - full access
  4: 'rgb(var(--color-info-500))',      // ssh
  3: 'rgb(var(--color-warning-500))',   // web
  2: 'rgb(var(--color-primary-500))',   // rdp
  1: 'rgb(var(--color-warning-600, 217 119 6))', // custom
  [-1]: 'rgb(var(--color-error-500))',  // alert - denied
  [-2]: 'rgb(var(--color-error-400, 248 113 113))' // restricted
}

// ── Format helpers ──

function formatDate(dateStr: string): string {
  try {
    return new Date(dateStr).toLocaleDateString(undefined, {
      year: 'numeric', month: 'short', day: 'numeric'
    })
  } catch {
    return dateStr
  }
}

// ── Build effective access matrix ──
// "Explode" group-level grants to individual user-network pairs

interface MatrixUser {
  id: string
  label: string
  groupName: string | null
}

interface MatrixNetwork {
  id: string
  label: string
  groupName: string | null
}

interface MatrixCell {
  userId: string
  networkId: string
  value: number
  accessType: string
  grantSource: string // 'direct' | 'user_group' | 'network_group' | 'both_groups' | 'all_users' | 'all_networks'
  expiresAt: string | null
}

// Build user list sorted by group
const matrixUsers = computed<MatrixUser[]>(() => {
  const result: MatrixUser[] = []
  const seenIds = new Set<string>()

  // Users in groups (sorted by group)
  for (const group of rawUserGroups.value) {
    const groupName = group.group_name || group.name || 'Unnamed Group'
    if (group.members && Array.isArray(group.members)) {
      for (const member of group.members) {
        const uid = getUserId(member)
        if (seenIds.has(uid)) continue
        seenIds.add(uid)
        // Find full user data from users list for better labels
        const fullUser = users.value.find(u => u.id === uid)
        result.push({
          id: uid,
          label: fullUser?.email || member.email || member.name || uid,
          groupName
        })
      }
    }
  }

  // Ungrouped users that have grants
  const grantUserIds = new Set(grants.value.filter(g => g.user_id).map(g => g.user_id))
  for (const user of users.value) {
    if (seenIds.has(user.id)) continue
    if (!grantUserIds.has(user.id) && !grants.value.some(g => g.grant_source === 'all_users')) continue
    seenIds.add(user.id)
    result.push({
      id: user.id,
      label: user.email || user.name || user.id,
      groupName: null
    })
  }

  return result
})

// Build network list sorted by group
const matrixNetworks = computed<MatrixNetwork[]>(() => {
  const result: MatrixNetwork[] = []
  const seenIds = new Set<string>()

  // Networks in groups
  for (const group of rawNetworkGroups.value) {
    const groupName = group.group_name || group.name || 'Unnamed Group'
    if (group.members && Array.isArray(group.members)) {
      for (const network of group.members) {
        if (seenIds.has(network.id)) continue
        seenIds.add(network.id)
        result.push({
          id: network.id,
          label: network.network_name || network.name || network.id,
          groupName
        })
      }
    }
  }

  // Ungrouped networks that have grants
  const grantNetworkIds = new Set(grants.value.filter(g => g.network_id).map(g => g.network_id))
  for (const network of networks.value) {
    if (seenIds.has(network.id)) continue
    if (!grantNetworkIds.has(network.id) && !grants.value.some(g => g.grant_target === 'all_networks')) continue
    seenIds.add(network.id)
    result.push({
      id: network.id,
      label: network.network_name || network.name || network.id,
      groupName: null
    })
  }

  return result
})

// Build the flattened matrix: explode group grants to individual user-network cells
const matrixCells = computed<MatrixCell[]>(() => {
  const cells: MatrixCell[] = []
  // Map for deduplication: "userId|networkId" -> cell (deny takes priority)
  const cellMap = new Map<string, MatrixCell>()

  // Build lookup: user group id -> member user ids
  const userGroupMembers = new Map<string, string[]>()
  for (const group of rawUserGroups.value) {
    if (group.members && Array.isArray(group.members)) {
      userGroupMembers.set(group.id, group.members.map((m: any) => getUserId(m)))
    }
  }

  // Build lookup: network group id -> member network ids
  const networkGroupMembers = new Map<string, string[]>()
  for (const group of rawNetworkGroups.value) {
    if (group.members && Array.isArray(group.members)) {
      networkGroupMembers.set(group.id, group.members.map((m: any) => m.id))
    }
  }

  const allUserIds = matrixUsers.value.map(u => u.id)
  const allNetworkIds = matrixNetworks.value.map(n => n.id)

  for (const grant of grants.value) {
    let accessType = grant.access_type || 'full'
    // Check if expiring soon -> treat as restricted
    if (accessType !== 'deny' && accessType !== 'restricted' && grant.expires_at) {
      if (new Date(grant.expires_at).getTime() < Date.now() + SEVEN_DAYS_MS) {
        accessType = 'restricted'
      }
    }
    const value = ACCESS_VALUES[accessType] ?? ACCESS_VALUES.custom

    // Resolve source user ids
    let sourceUserIds: string[]
    let grantSourceLabel: string
    if (grant.grant_source === 'user_group' && grant.user_group_id) {
      sourceUserIds = userGroupMembers.get(grant.user_group_id) || []
      grantSourceLabel = `via group: ${grant.group_name || 'User Group'}`
    } else if (grant.grant_source === 'all_users') {
      sourceUserIds = allUserIds
      grantSourceLabel = 'via: All Users'
    } else {
      sourceUserIds = grant.user_id ? [grant.user_id] : []
      grantSourceLabel = 'direct grant'
    }

    // Resolve target network ids
    let targetNetworkIds: string[]
    let grantTargetLabel: string
    if (grant.grant_target === 'network_group' && grant.network_group_id) {
      targetNetworkIds = networkGroupMembers.get(grant.network_group_id) || []
      grantTargetLabel = `via group: ${grant.network_group || 'Network Group'}`
    } else if (grant.grant_target === 'all_networks') {
      targetNetworkIds = allNetworkIds
      grantTargetLabel = 'via: All Networks'
    } else {
      targetNetworkIds = grant.network_id ? [grant.network_id] : []
      grantTargetLabel = 'direct grant'
    }

    // Cross-product: create a cell for every user-network pair
    for (const uid of sourceUserIds) {
      for (const nid of targetNetworkIds) {
        const key = `${uid}|${nid}`
        const existing = cellMap.get(key)
        // Deny always wins; otherwise keep highest privilege (highest value)
        if (existing) {
          if (value === ACCESS_VALUES.deny) {
            existing.value = value
            existing.accessType = accessType
            existing.grantSource = `${grantSourceLabel} / ${grantTargetLabel}`
            existing.expiresAt = grant.expires_at || null
          } else if (existing.value !== ACCESS_VALUES.deny && value > existing.value) {
            existing.value = value
            existing.accessType = accessType
            existing.grantSource = `${grantSourceLabel} / ${grantTargetLabel}`
            existing.expiresAt = grant.expires_at || null
          }
        } else {
          cellMap.set(key, {
            userId: uid,
            networkId: nid,
            value,
            accessType,
            grantSource: `${grantSourceLabel} / ${grantTargetLabel}`,
            expiresAt: grant.expires_at || null
          })
        }
      }
    }
  }

  for (const cell of cellMap.values()) {
    cells.push(cell)
  }
  return cells
})

// ── Y-axis labels (users) with optional group separators ──

const yAxisLabels = computed(() => {
  if (!showGroupHeaders.value) {
    return matrixUsers.value.map(u => u.label)
  }
  // Insert group headers as special labels
  const labels: string[] = []
  let currentGroup: string | null | undefined = undefined
  for (const user of matrixUsers.value) {
    if (user.groupName !== currentGroup) {
      currentGroup = user.groupName
      // Group header prefix for styling
      if (currentGroup) {
        labels.push(`\u25B8 ${currentGroup}`)
      } else if (labels.length > 0) {
        labels.push('\u25B8 Ungrouped')
      }
    }
    labels.push(user.label)
  }
  return labels
})

// Map from y-axis index -> user index (skipping group headers)
const yAxisToUserIndex = computed(() => {
  if (!showGroupHeaders.value) {
    return matrixUsers.value.map((_u, i) => i)
  }
  const mapping: (number | null)[] = []
  let currentGroup: string | null | undefined = undefined
  let userIdx = 0
  for (const user of matrixUsers.value) {
    if (user.groupName !== currentGroup) {
      currentGroup = user.groupName
      if (currentGroup || mapping.length > 0) {
        mapping.push(null) // group header row
      }
    }
    mapping.push(userIdx)
    userIdx++
  }
  return mapping
})

// ── X-axis labels (networks) with optional group separators ──

const xAxisLabels = computed(() => {
  if (!showGroupHeaders.value) {
    return matrixNetworks.value.map(n => n.label)
  }
  const labels: string[] = []
  let currentGroup: string | null | undefined = undefined
  for (const net of matrixNetworks.value) {
    if (net.groupName !== currentGroup) {
      currentGroup = net.groupName
      if (currentGroup) {
        labels.push(`\u25B8 ${currentGroup}`)
      } else if (labels.length > 0) {
        labels.push('\u25B8 Ungrouped')
      }
    }
    labels.push(net.label)
  }
  return labels
})

const xAxisToNetIndex = computed(() => {
  if (!showGroupHeaders.value) {
    return matrixNetworks.value.map((_n, i) => i)
  }
  const mapping: (number | null)[] = []
  let currentGroup: string | null | undefined = undefined
  let netIdx = 0
  for (const net of matrixNetworks.value) {
    if (net.groupName !== currentGroup) {
      currentGroup = net.groupName
      if (currentGroup || mapping.length > 0) {
        mapping.push(null) // group header column
      }
    }
    mapping.push(netIdx)
    netIdx++
  }
  return mapping
})

// ── Heatmap data: [xIndex, yIndex, value] ──

const heatmapData = computed(() => {
  const data: [number, number, number | null][] = []
  const yLabels = yAxisLabels.value
  const xLabels = xAxisLabels.value
  const yMapping = yAxisToUserIndex.value
  const xMapping = xAxisToNetIndex.value

  // Build a quick lookup: "userId|networkId" -> cell
  const cellLookup = new Map<string, MatrixCell>()
  for (const cell of matrixCells.value) {
    cellLookup.set(`${cell.userId}|${cell.networkId}`, cell)
  }

  // Fill matrix
  for (let yi = 0; yi < yLabels.length; yi++) {
    const userIdx = yMapping[yi]
    if (userIdx === null) continue // group header row: skip data

    const user = matrixUsers.value[userIdx]
    if (!user) continue

    for (let xi = 0; xi < xLabels.length; xi++) {
      const netIdx = xMapping[xi]
      if (netIdx === null) continue // group header column: skip

      const network = matrixNetworks.value[netIdx]
      if (!network) continue

      const cell = cellLookup.get(`${user.id}|${network.id}`)
      data.push([xi, yi, cell ? cell.value : null])
    }
  }

  return data
})

// ── Dynamic chart height ──

const chartHeight = computed(() => {
  const rows = yAxisLabels.value.length
  // Estimate bottom space needed for 90-degree rotated x-axis labels
  const xLabels = xAxisLabels.value
  const maxXLabelLen = xLabels.length > 0 ? Math.max(...xLabels.map(l => l.length)) : 10
  const bottomSpace = maxXLabelLen * 6 + 60 // ~6px per char at 90deg + legend
  // 28px per row, min 400
  return Math.max(400, rows * 28 + bottomSpace + 40)
})

// ── Left margin: longest user label ──

const leftMargin = computed(() => {
  const labels = yAxisLabels.value
  if (labels.length === 0) return 120
  const maxLen = Math.max(...labels.map(l => l.length))
  // Rough: 6.5px per character, min 120, max 280
  return Math.min(280, Math.max(120, maxLen * 6.5 + 20))
})

// ── ECharts option ──

const chartOption = computed(() => {
  const tt = tooltipColors.value
  const dark = isDarkMode.value
  const yLabels = yAxisLabels.value
  const xLabels = xAxisLabels.value
  const yMapping = yAxisToUserIndex.value

  // Build cell lookup for tooltip
  const cellLookup = new Map<string, MatrixCell>()
  for (const cell of matrixCells.value) {
    cellLookup.set(`${cell.userId}|${cell.networkId}`, cell)
  }

  return {
    backgroundColor: 'transparent',
    tooltip: {
      trigger: 'item',
      backgroundColor: tt.backgroundColor,
      borderColor: tt.borderColor,
      textStyle: { color: tt.textColor, fontSize: 12 },
      formatter: (params: any) => {
        if (!params.data || params.data[2] === null || params.data[2] === undefined) return ''
        const xi = params.data[0]
        const yi = params.data[1]
        const val = params.data[2]

        const userIdx = yAxisToUserIndex.value[yi]
        const netIdx = xAxisToNetIndex.value[xi]
        if (userIdx === null || netIdx === null) return ''

        const user = matrixUsers.value[userIdx]
        const network = matrixNetworks.value[netIdx]
        if (!user || !network) return ''

        const cell = cellLookup.get(`${user.id}|${network.id}`)
        const label = ACCESS_LABELS[val] || 'Unknown'
        const color = ACCESS_COLORS[val] || '#6b7280'
        const dot = `<span style="display:inline-block;width:8px;height:8px;border-radius:50%;background:${color};margin-right:6px;"></span>`

        let html = `<div style="margin-bottom:6px;">${dot}<strong>${label}</strong></div>`
        html += `<div style="font-size:11px;opacity:0.85;margin-bottom:2px;">User: ${user.label}</div>`
        html += `<div style="font-size:11px;opacity:0.85;margin-bottom:2px;">Network: ${network.label}</div>`
        if (cell?.grantSource) html += `<div style="font-size:10px;opacity:0.6;margin-top:4px;">Source: ${cell.grantSource}</div>`
        if (cell?.expiresAt) html += `<div style="font-size:10px;opacity:0.6;">Expires: ${formatDate(cell.expiresAt)}</div>`
        return html
      }
    },
    grid: {
      left: leftMargin.value,
      right: 30,
      top: 10,
      bottom: (() => {
        // Calculate bottom margin for 90-degree labels + visualMap legend
        const maxLen = xLabels.length > 0 ? Math.max(...xLabels.map(l => l.length)) : 10
        return maxLen * 6 + 50
      })()
    },
    xAxis: {
      type: 'category',
      data: xLabels,
      position: 'bottom',
      axisLabel: {
        rotate: 90,
        fontSize: 11,
        color: (value: string) => {
          if (value.startsWith('\u25B8')) return dark ? '#9ca3af' : '#6b7280'
          return tt.textColor
        },
        fontWeight: ((value: string) => value.startsWith('\u25B8') ? 'bold' : 'normal') as any,
        interval: 0
      },
      axisLine: { lineStyle: { color: tt.axisLineColor } },
      axisTick: { show: false },
      splitLine: { show: false }
    },
    yAxis: {
      type: 'category',
      data: yLabels,
      inverse: true,
      axisLabel: {
        fontSize: 11,
        color: (value: string) => {
          if (value.startsWith('\u25B8')) return dark ? '#9ca3af' : '#6b7280'
          return tt.textColor
        },
        fontWeight: ((value: string) => value.startsWith('\u25B8') ? 'bold' : 'normal') as any,
        interval: 0
      },
      axisLine: { lineStyle: { color: tt.axisLineColor } },
      axisTick: { show: false },
      splitLine: { show: false }
    },
    visualMap: {
      type: 'piecewise',
      pieces: [
        { value: 5, label: 'Full Access', color: getCssColor('--color-success-500', '#22c55e') },
        { value: 4, label: 'SSH Only', color: getCssColor('--color-info-500', '#3b82f6') },
        { value: 3, label: 'Web Only', color: getCssColor('--color-warning-500', '#f97316') },
        { value: 2, label: 'RDP Only', color: getCssColor('--color-primary-500', '#00cdab') },
        { value: 1, label: 'Custom', color: getCssColor('--color-warning-600', '#eab308') },
        { value: -1, label: 'Denied', color: getCssColor('--color-error-500', '#ef4444') },
        { value: -2, label: 'Restricted', color: getCssColor('--color-error-400', '#f59e0b') }
      ],
      orient: 'horizontal',
      left: 'center',
      bottom: 0,
      textStyle: { color: tt.axisLabelColor, fontSize: 11 },
      itemWidth: 14,
      itemHeight: 14,
      itemGap: 8
    },
    series: [{
      type: 'heatmap',
      data: heatmapData.value,
      label: {
        show: false
      },
      emphasis: {
        itemStyle: {
          borderColor: dark ? '#f3f4f6' : '#111827',
          borderWidth: 2
        }
      },
      itemStyle: {
        borderColor: dark ? '#1f2937' : '#f9fafb',
        borderWidth: 1,
        borderRadius: 2
      },
      progressive: 1000,
      animation: true,
      animationDuration: 600
    }],
  }
})

// ── Data fetching ──

async function fetchData() {
  loading.value = true
  error.value = null
  try {
    const { apiRequest, buildApiUrl } = await import('@/config/api')
    const [grantsData, usersData, networksData, groupsData, networkGroupsData, peersData] = await Promise.all([
      apiRequest(buildApiUrl('/api/v1/access-control')),
      apiRequest(buildApiUrl('/api/v1/users')),
      apiRequest(buildApiUrl('/api/v1/networks')),
      apiRequest(buildApiUrl('/api/v1/user-groups')),
      apiRequest(buildApiUrl('/api/v1/network-groups')),
      apiRequest(buildApiUrl('/api/v1/peers'))
    ])

    grants.value = grantsData.data || []
    users.value = usersData.users || []
    networks.value = networksData.networks || []
    allPeers.value = Array.isArray(peersData) ? peersData : (peersData.data || peersData.peers || [])
    const userGroupsList = groupsData.data || []
    const networkGroupsList = networkGroupsData.data || []

    // Eagerly load all group members in parallel
    const memberFetches = [
      ...userGroupsList.map(async (group: any) => {
        try {
          const data = await apiRequest(buildApiUrl(`/api/v1/user-groups/${group.id}/members`))
          group.members = data.members || data.data || []
          group.member_count = group.members.length
        } catch {
          group.members = []
        }
      }),
      ...networkGroupsList.map(async (group: any) => {
        try {
          const data = await apiRequest(buildApiUrl(`/api/v1/network-groups/${group.id}/members`))
          group.members = data.members || data.networks || data.data || []
          group.member_count = group.members.length
        } catch {
          group.members = []
        }
      })
    ]
    await Promise.allSettled(memberFetches)

    rawUserGroups.value = userGroupsList
    rawNetworkGroups.value = networkGroupsList
  } catch (err: any) {
    error.value = err.message || 'Failed to load topology data'
  } finally {
    loading.value = false
  }
}

// ── Lifecycle ──

onMounted(() => {
  fetchData()
})
</script>

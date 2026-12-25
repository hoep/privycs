<template>
  <div>
    <!-- KPI strip -->
    <div class="dx-kpis">
      <div class="dx-kpi">
        <div class="top">
          <span class="l">Total Grants</span>
          <span class="mk"><ShieldCheckIcon /></span>
        </div>
        <div class="v">{{ stats.total }}</div>
        <div class="d">All access grant connections</div>
      </div>

      <div class="dx-kpi">
        <div class="top">
          <span class="l">Allowed</span>
          <span class="mk"><CheckCircleIcon /></span>
        </div>
        <div class="v">{{ stats.allowed }}</div>
        <div class="d">Full, SSH, Web, RDP, Custom</div>
      </div>

      <div class="dx-kpi" style="--acc:linear-gradient(90deg,var(--danger-fg),transparent)">
        <div class="top">
          <span class="l">Denied</span>
          <span class="mk" style="background:rgba(238,66,61,.12);color:var(--danger-fg)"><XCircleIcon /></span>
        </div>
        <div class="v">{{ stats.denied }}</div>
        <div class="d">Explicitly denied access</div>
      </div>

      <div class="dx-kpi" style="--acc:linear-gradient(90deg,var(--warn-fg),transparent)">
        <div class="top">
          <span class="l">Restricted / Expiring</span>
          <span class="mk" style="background:rgba(245,158,11,.12);color:var(--warn-fg)"><ExclamationTriangleIcon /></span>
        </div>
        <div class="v">{{ stats.restricted }}</div>
        <div class="d">Restricted or expiring within 7 days</div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="panel" style="margin:0">
      <div class="pb topo-state">
        <div class="topo-spinner"></div>
      </div>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="panel" style="margin:0">
      <div class="pb topo-state">
        <ExclamationTriangleIcon class="topo-state-ic danger" />
        <p class="topo-state-title">Failed to load topology data</p>
        <p class="topo-state-sub">{{ error }}</p>
        <button @click="fetchData" class="btn btn-primary btn-sm" style="margin-top:14px">Retry</button>
      </div>
    </div>

    <!-- Empty State -->
    <div v-else-if="grants.length === 0 && !loading" class="panel" style="margin:0">
      <div class="pb topo-state">
        <MapIcon class="topo-state-ic" />
        <p class="topo-state-title">No access grants configured</p>
        <p class="topo-state-sub">Create access grants in the Network Access tab to see the topology visualization.</p>
      </div>
    </div>

    <!-- Access Matrix Heatmap -->
    <div v-else class="panel" style="margin:0">
      <div class="pb">
        <div class="heat-head">
          <div class="hl">
            <b>Access Matrix</b>
            <small>{{ matrixUsers.length }} Users &times; {{ matrixNetworks.length }} Networks</small>
          </div>
          <label class="gh-tog">
            <AppSwitch v-model="showGroupHeaders" /> Group headers
          </label>
        </div>

        <div class="heat-wrap">
          <div class="heat-grid">
            <template v-for="(user, ui) in matrixUsers" :key="user.rowKey">
              <div
                v-if="showGroupHeaders && isNewUserGroup(ui)"
                class="heat-grouprow"
              >{{ user.groupName || 'Ungrouped' }}</div>
              <div class="heat-row">
                <div class="ru" :title="user.label">{{ user.label }}</div>
                <template v-for="(network, ni) in matrixNetworks" :key="network.id">
                  <div v-if="ni > 0 && isNewNetworkGroup(ni)" class="heat-gap"></div>
                  <div
                    class="heat-cell"
                    :class="cellClass(user.rowKey, network.id)"
                    :title="cellTitle(user, network)"
                  ></div>
                </template>
              </div>
            </template>
          </div>

          <div class="heat-xrow">
            <span class="xpad"></span>
            <div class="heat-xlabels">
              <template v-for="(network, ni) in matrixNetworks" :key="network.id">
                <span v-if="ni > 0 && isNewNetworkGroup(ni)" class="heat-xgap"></span>
                <span class="heat-xl" :title="network.label">{{ network.label }}</span>
              </template>
            </div>
          </div>

          <div class="heat-legend">
            <i class="restricted">Restricted</i>
            <i class="d">Denied</i>
            <i class="custom">Custom</i>
            <i class="rdp">RDP Only</i>
            <i class="web">Web Only</i>
            <i class="ssh">SSH Only</i>
            <i class="a">Full Access</i>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { tr } from '@/i18n'
import { showDate } from '@/utils/dateTime'
import { ref, computed, onMounted } from 'vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'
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
  5: tr('Full Access'),
  4: tr('SSH Only'),
  3: tr('Web Only'),
  2: tr('RDP Only'),
  1: tr('Custom'),
  [-1]: tr('Denied'),
  [-2]: tr('Restricted')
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
    return showDate(dateStr)
  } catch {
    return dateStr
  }
}

// ── Build effective access matrix ──
// "Explode" group-level grants to individual user-network pairs

interface MatrixUser {
  rowKey: string
  id: string
  label: string
  groupName: string | null
  groupId: string | null
}

interface MatrixNetwork {
  id: string
  label: string
  groupName: string | null
}

interface MatrixCell {
  rowKey: string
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
  const usersInAnyGroup = new Set<string>()

  // ONE ROW PER (group, user): a user who belongs to several groups appears under
  // EACH group -- they may carry different rights per group. Dedup only WITHIN a
  // group (so a user listed twice in one group still shows once for that group).
  for (const group of rawUserGroups.value) {
    const groupName = group.group_name || group.name || tr('Unnamed Group')
    if (group.members && Array.isArray(group.members)) {
      const seenInGroup = new Set<string>()
      for (const member of group.members) {
        const uid = getUserId(member)
        if (!uid || seenInGroup.has(uid)) continue
        seenInGroup.add(uid)
        usersInAnyGroup.add(uid)
        // Find full user data from users list for better labels
        const fullUser = users.value.find(u => u.id === uid)
        result.push({
          rowKey: `${group.id}|${uid}`,
          id: uid,
          label: fullUser?.email || member.email || member.name || uid,
          groupName,
          groupId: group.id
        })
      }
    }
  }

  // Ungrouped users (member of NO group) that have a direct grant or an all-users grant.
  const grantUserIds = new Set(grants.value.filter(g => g.user_id).map(g => g.user_id))
  const hasAllUsers = grants.value.some(g => g.grant_source === 'all_users')
  for (const user of users.value) {
    if (usersInAnyGroup.has(user.id)) continue
    if (!grantUserIds.has(user.id) && !hasAllUsers) continue
    result.push({
      rowKey: `_ungrouped|${user.id}`,
      id: user.id,
      label: user.email || user.name || user.id,
      groupName: null,
      groupId: null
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
    const groupName = group.group_name || group.name || tr('Unnamed Group')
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

  const allNetworkIds = matrixNetworks.value.map(n => n.id)

  // Row keys per user id + the full row set. A direct/all-users grant applies to
  // EVERY row of that user (each group context); a group grant applies only to
  // that group's rows. This is what lets a user in two groups show different
  // rights per group instead of being collapsed to one row.
  const userRowKeys = new Map<string, string[]>()
  const allRows: { rowKey: string; uid: string }[] = []
  for (const u of matrixUsers.value) {
    const arr = userRowKeys.get(u.id) || []
    arr.push(u.rowKey)
    userRowKeys.set(u.id, arr)
    allRows.push({ rowKey: u.rowKey, uid: u.id })
  }

  for (const grant of grants.value) {
    let accessType = grant.access_type || 'full'
    // Check if expiring soon -> treat as restricted
    if (accessType !== 'deny' && accessType !== 'restricted' && grant.expires_at) {
      if (new Date(grant.expires_at).getTime() < Date.now() + SEVEN_DAYS_MS) {
        accessType = 'restricted'
      }
    }
    const value = ACCESS_VALUES[accessType] ?? ACCESS_VALUES.custom

    // Resolve source ROWS (group-context aware), not just user ids.
    let sourceRows: { rowKey: string; uid: string }[]
    let grantSourceLabel: string
    if (grant.grant_source === 'user_group' && grant.user_group_id) {
      // Only this group's rows get the grant.
      sourceRows = (userGroupMembers.get(grant.user_group_id) || [])
        .map(uid => ({ rowKey: `${grant.user_group_id}|${uid}`, uid }))
      grantSourceLabel = tr('via group: {0}', [grant.group_name || tr('User Group')])
    } else if (grant.grant_source === 'all_users') {
      sourceRows = allRows
      grantSourceLabel = tr('via: All Users')
    } else {
      // Direct grant: applies to every row of that user (all their groups + ungrouped).
      sourceRows = grant.user_id
        ? (userRowKeys.get(grant.user_id) || []).map(rowKey => ({ rowKey, uid: grant.user_id }))
        : []
      grantSourceLabel = tr('direct grant')
    }

    // Resolve target network ids
    let targetNetworkIds: string[]
    let grantTargetLabel: string
    if (grant.grant_target === 'network_group' && grant.network_group_id) {
      targetNetworkIds = networkGroupMembers.get(grant.network_group_id) || []
      grantTargetLabel = tr('via group: {0}', [grant.network_group || tr('Network Group')])
    } else if (grant.grant_target === 'all_networks') {
      targetNetworkIds = allNetworkIds
      grantTargetLabel = tr('via: All Networks')
    } else {
      targetNetworkIds = grant.network_id ? [grant.network_id] : []
      grantTargetLabel = tr('direct grant')
    }

    // Cross-product: create a cell for every (row, network) pair.
    for (const src of sourceRows) {
      for (const nid of targetNetworkIds) {
        const key = `${src.rowKey}|${nid}`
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
            rowKey: src.rowKey,
            userId: src.uid,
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

// ── O(1) cell lookup for CSS-grid rendering ──
// Map "userId|networkId" -> MatrixCell so cell rendering doesn't scan the array.
const cellLookup = computed<Map<string, MatrixCell>>(() => {
  const lookup = new Map<string, MatrixCell>()
  for (const cell of matrixCells.value) {
    lookup.set(`${cell.rowKey}|${cell.networkId}`, cell)
  }
  return lookup
})

// Map an access type to the mockup's .heat-cell variant class.
const ACCESS_TYPE_CLASS: Record<string, string> = {
  full: 'allow',
  read: 'allow',
  deny: 'deny',
  restricted: 'restricted',
  custom: 'custom',
  rdp: 'rdp',
  rdp_only: 'rdp',
  web: 'web',
  web_only: 'web',
  ssh: 'ssh',
  ssh_only: 'ssh'
}

function cellClass(rowKey: string, networkId: string): string {
  const cell = cellLookup.value.get(`${rowKey}|${networkId}`)
  if (!cell) return ''
  return ACCESS_TYPE_CLASS[cell.accessType] || 'custom'
}

// Tooltip text for a heat cell: User -> Network + accessType (+ grant source).
function cellTitle(user: MatrixUser, network: MatrixNetwork): string {
  const cell = cellLookup.value.get(`${user.rowKey}|${network.id}`)
  const base = `${user.label} → ${network.label}`
  if (!cell) return tr('{0}: no access', [base])
  const accessLabel = ACCESS_LABELS[cell.value] || cell.accessType || tr('Access')
  let title = `${base}: ${accessLabel}`
  if (cell.grantSource) title += ` (${cell.grantSource})`
  if (cell.expiresAt) title += ` · ${tr('expires {0}', [formatDate(cell.expiresAt)])}`
  return title
}

// True when the user at index `ui` begins a new group (for inserting group-header rows).
function isNewUserGroup(ui: number): boolean {
  if (ui === 0) return true
  return matrixUsers.value[ui].groupId !== matrixUsers.value[ui - 1].groupId
}

// True when the network at index `ni` begins a new group (for column gaps + xlabel grouping).
function isNewNetworkGroup(ni: number): boolean {
  if (ni === 0) return true
  return matrixNetworks.value[ni].groupName !== matrixNetworks.value[ni - 1].groupName
}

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
        const label = ACCESS_LABELS[val] || tr('Unknown')
        const color = ACCESS_COLORS[val] || '#6b7280'
        const dot = `<span style="display:inline-block;width:8px;height:8px;border-radius:50%;background:${color};margin-right:6px;"></span>`

        let html = `<div style="margin-bottom:6px;">${dot}<strong>${label}</strong></div>`
        html += `<div style="font-size:11px;opacity:0.85;margin-bottom:2px;">${tr('User:')} ${user.label}</div>`
        html += `<div style="font-size:11px;opacity:0.85;margin-bottom:2px;">${tr('Network:')} ${network.label}</div>`
        if (cell?.grantSource) html += `<div style="font-size:10px;opacity:0.6;margin-top:4px;">${tr('Source:')} ${cell.grantSource}</div>`
        if (cell?.expiresAt) html += `<div style="font-size:10px;opacity:0.6;">${tr('Expires:')} ${formatDate(cell.expiresAt)}</div>`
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
        { value: 5, label: tr('Full Access'), color: getCssColor('--color-success-500', '#22c55e') },
        { value: 4, label: tr('SSH Only'), color: getCssColor('--color-info-500', '#3b82f6') },
        { value: 3, label: tr('Web Only'), color: getCssColor('--color-warning-500', '#f97316') },
        { value: 2, label: tr('RDP Only'), color: getCssColor('--color-primary-500', '#00cdab') },
        { value: 1, label: tr('Custom'), color: getCssColor('--color-warning-600', '#eab308') },
        { value: -1, label: tr('Denied'), color: getCssColor('--color-error-500', '#ef4444') },
        { value: -2, label: tr('Restricted'), color: getCssColor('--color-error-400', '#f59e0b') }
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
    error.value = err.message || tr('Failed to load topology data')
  } finally {
    loading.value = false
  }
}

// ── Lifecycle ──

onMounted(() => {
  fetchData()
})
</script>

<style scoped>
/* ===== KPI sub-elements (mockup .dx-kpi .mk/.v/.d/::after — not in global console-kit) ===== */
.dx-kpi { position: relative; }
.dx-kpi::after { content: ""; position: absolute; left: 0; right: 0; bottom: 0; height: 3px; background: var(--acc, linear-gradient(90deg, var(--teal), transparent)); }
.dx-kpi .mk { width: 34px; height: 34px; border-radius: 10px; background: rgba(0, 205, 171, .1); color: var(--teal); display: flex; align-items: center; justify-content: center; flex: none; }
.dx-kpi .mk :deep(svg) { width: 18px; height: 18px; }
.dx-kpi .v { font-size: 36px; font-weight: 700; letter-spacing: -.03em; line-height: 1; margin: 16px 0 6px; color: var(--fg); }
.dx-kpi .d { font-size: 11.5px; color: var(--fg-4); }

/* ===== topology heatmap (verbatim from mockup) ===== */
.heat-head{display:flex;align-items:center;justify-content:space-between;margin-bottom:18px}
.heat-head .hl b{font-size:16px;font-weight:600}
.heat-head .hl small{font-family:var(--mono);font-size:11.5px;color:var(--fg-3);display:block;margin-top:3px}
.gh-tog{display:inline-flex;align-items:center;gap:10px;font-size:13px;color:var(--fg-2)}
.heat-wrap{overflow:auto;border:1px solid var(--line);border-radius:14px;background:var(--surface-2);padding:18px}
:global(body.light) .heat-wrap{background:#f6faf9}
.heat-grid{display:flex;flex-direction:column;gap:3px;min-width:760px}
.heat-grouprow{font-family:var(--mono);font-size:10.5px;color:var(--fg-3);padding:8px 0 4px;display:flex;align-items:center;gap:7px}
.heat-grouprow::before{content:"▸";color:var(--teal)}
.heat-row{display:flex;align-items:center;gap:3px}
.heat-row .ru{width:200px;flex:none;font-family:var(--mono);font-size:10.5px;color:var(--fg-3);text-align:right;padding-right:12px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.heat-cell{width:14px;height:14px;border-radius:3px;flex:none;background:var(--surface-3)}
.heat-cell.allow{background:#16c79a}
.heat-cell.deny{background:#e0524d}
.heat-cell.restricted{background:#e0524d;opacity:.7}
.heat-cell.custom{background:#16c79a;opacity:.55}
.heat-cell.rdp{background:#16c79a;opacity:.8}
.heat-cell.web{background:#f5b942}
.heat-cell.ssh{background:#16c79a;opacity:.9}
.heat-gap{width:10px;flex:none}
/* column (network) labels */
.heat-xrow{display:flex;align-items:flex-start;gap:3px;margin-top:8px}
.heat-xrow .xpad{width:200px;flex:none}
.heat-xlabels{display:flex;gap:3px}
.heat-xgap{width:10px;flex:none}
.heat-xl{width:14px;flex:none;writing-mode:vertical-rl;transform:rotate(180deg);font-family:var(--mono);font-size:9px;color:var(--fg-3);white-space:nowrap;height:120px;overflow:hidden;text-overflow:ellipsis;line-height:14px}
.heat-grouprow.x{padding:14px 0 4px}
.heat-legend{display:flex;gap:18px;margin-top:14px;justify-content:center;font-family:var(--mono);font-size:11px;color:var(--fg-3);flex-wrap:wrap}
.heat-legend i{display:inline-flex;align-items:center;gap:6px}.heat-legend i::before{content:"";width:11px;height:11px;border-radius:3px}
.heat-legend .restricted::before{background:#e0524d;opacity:.7}
.heat-legend .a::before{background:#16c79a}.heat-legend .d::before{background:#e0524d}
.heat-legend .custom::before{background:#16c79a;opacity:.55}
.heat-legend .rdp::before{background:#16c79a;opacity:.8}
.heat-legend .web::before{background:#f5b942}
.heat-legend .ssh::before{background:#16c79a;opacity:.9}

/* top destinations (verbatim from mockup) */
.topdst{display:flex;flex-direction:column;gap:14px}
.td-row{display:flex;align-items:center;gap:14px}
.td-rank{font-family:var(--mono);font-size:12px;color:var(--fg-4);width:28px;flex:none}
.td-body{flex:1;min-width:0}
.td-head{display:flex;align-items:center;justify-content:space-between;margin-bottom:6px}
.td-ip{font-family:var(--mono);font-size:12.5px;color:var(--fg)}
.td-conns{font-family:var(--mono);font-size:11.5px;color:var(--fg-3)}
.td-bar{height:8px;border-radius:5px;background:rgba(0,205,171,.12);overflow:hidden}
.td-bar i{display:block;height:100%;border-radius:5px;background:linear-gradient(90deg,var(--teal-deep),var(--teal))}

/* ===== loading / error / empty states ===== */
.topo-state{display:flex;flex-direction:column;align-items:center;justify-content:center;text-align:center;padding:56px 24px}
.topo-spinner{width:42px;height:42px;border-radius:50%;border:3px solid var(--line-2);border-top-color:var(--teal);animation:topo-spin .8s linear infinite}
@keyframes topo-spin{to{transform:rotate(360deg)}}
.topo-state-ic{width:46px;height:46px;color:var(--fg-4);margin-bottom:14px}
.topo-state-ic.danger{color:var(--danger-fg)}
.topo-state-title{font-size:15px;font-weight:600;color:var(--fg);margin:0}
.topo-state-sub{font-size:12.5px;color:var(--fg-3);margin-top:6px;max-width:440px}
</style>

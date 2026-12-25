<template>
  <div>
    <!-- KPI strip -->
    <div class="dx-kpis">
      <!-- Total Rules -->
      <div class="dx-kpi">
        <div class="top"><span class="l">Total Rules</span><span class="mk"><FireIcon /></span></div>
        <div class="v">{{ stats.total || 0 }}</div>
        <div class="d">Enforced iptables rules</div>
      </div>

      <!-- Active Rules -->
      <div class="dx-kpi">
        <div class="top"><span class="l">Active Rules</span><span class="mk"><CheckCircleIcon /></span></div>
        <div class="v">{{ stats.active }}</div>
        <div class="d">Currently applied on agents</div>
      </div>

      <!-- Protected Users -->
      <div class="dx-kpi">
        <div class="top"><span class="l">Protected Users</span><span class="mk"><UsersIcon /></span></div>
        <div class="v">{{ stats.users }}</div>
        <div class="d">Users with firewall rules</div>
      </div>

      <!-- Last Sync -->
      <div class="dx-kpi">
        <div class="top"><span class="l">Last Sync</span><span class="mk"><ArrowPathIcon /></span></div>
        <div class="v sm" style="margin-top:18px">{{ stats.lastSync || 'Never' }}</div>
        <div class="d">Firewall rules synced</div>
      </div>
    </div>

    <!-- Toolbar -->
    <div class="dx-tools">
      <!-- Search -->
      <div class="dx-search">
        <MagnifyingGlassIcon />
        <input
          type="text"
          v-model="filters.search"
          placeholder="Search rules, IPs, networks..."
        />
      </div>

      <!-- Action Filter -->
      <Menu as="div" class="relative inline-block">
        <MenuButton class="dx-sel">
          {{ filters.action || 'All Actions' }}
          <ChevronDownIcon aria-hidden="true" />
        </MenuButton>
        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
          <MenuItems class="absolute left-0 z-10 mt-2 w-44 origin-top-left dx-menu">
            <MenuItem v-slot="{ active }">
              <button @click="filters.action = null" :class="[{ active }]">All Actions</button>
            </MenuItem>
            <MenuItem v-slot="{ active }">
              <button @click="filters.action = 'ACCEPT'" :class="[{ active }]">ACCEPT</button>
            </MenuItem>
            <MenuItem v-slot="{ active }">
              <button @click="filters.action = 'DROP'" :class="[{ active }]">DROP</button>
            </MenuItem>
          </MenuItems>
        </transition>
      </Menu>

      <!-- User Filter -->
      <Menu as="div" class="relative inline-block">
        <MenuButton class="dx-sel">
          {{ selectedUserName || 'All Users' }}
          <ChevronDownIcon aria-hidden="true" />
        </MenuButton>
        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
          <MenuItems class="absolute left-0 z-10 mt-2 w-64 origin-top-left dx-menu max-h-64 overflow-y-auto">
            <MenuItem v-slot="{ active }">
              <button @click="filters.user_id = null" :class="[{ active }]">
                <UsersIcon aria-hidden="true" />
                All Users
              </button>
            </MenuItem>
            <MenuItem v-for="user in sortedUniqueUsers" :key="user.id" v-slot="{ active }">
              <button @click="filters.user_id = user.id" :class="[{ active }]">
                <UserIcon aria-hidden="true" />
                {{ user.name || user.email || user.id }}
              </button>
            </MenuItem>
          </MenuItems>
        </transition>
      </Menu>

      <div class="dx-spacer"></div>

      <!-- Sync All Button -->
      <button
        @click="syncAllFirewalls"
        :disabled="syncing"
        class="btn btn-sm btn-primary"
        :style="syncing ? 'opacity:.5;cursor:not-allowed' : ''"
      >
        <ArrowPathIcon :class="{ 'animate-spin': syncing }" aria-hidden="true" />
        {{ syncing ? 'Syncing...' : 'Sync All' }}
      </button>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="panel" style="margin:0">
      <div class="px-4 py-12 text-center">
        <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-r-transparent" style="border-color:var(--teal);border-right-color:transparent"></div>
        <p class="mt-2 text-sm" style="color:var(--fg-3)">Loading firewall rules...</p>
      </div>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="panel" style="margin:0">
      <div class="px-4 py-12 text-center">
        <p class="text-sm" style="color:var(--danger-fg)">{{ error }}</p>
        <button @click="fetchData" class="btn btn-sm btn-primary mt-4">Retry</button>
      </div>
    </div>

    <!-- No Rules State -->
    <div v-else-if="filteredRules.length === 0" class="panel" style="margin:0">
      <div class="px-4 py-12 text-center">
        <FireIcon class="mx-auto h-12 w-12" style="color:var(--fg-4)" />
        <h3 class="mt-2 text-sm font-semibold text-text">No firewall rules</h3>
        <p class="mt-1 text-sm" style="color:var(--fg-3)">Firewall rules are generated automatically from network access grants. Click "Sync All" to generate.</p>
      </div>
    </div>

    <!-- Rules Table -->
    <div v-else class="panel" style="margin:0">
      <div class="ph">
        <div>
          <h3>Firewall Rules</h3>
          <div style="font-size:12px;color:var(--fg-3);margin-top:3px">{{ filteredRules.length }} rule(s)</div>
        </div>
        <!-- Pagination Controls (top) -->
        <div v-if="totalPages > 1" class="pager">
          <button
            @click="currentPage = Math.max(1, currentPage - 1)"
            :disabled="currentPage === 1"
          >
            <ChevronLeftIcon />
          </button>
          <span class="pinfo">Page {{ currentPage }} of {{ totalPages }}</span>
          <button
            @click="currentPage = Math.min(totalPages, currentPage + 1)"
            :disabled="currentPage === totalPages"
          >
            <ChevronRightIcon />
          </button>
        </div>
      </div>

      <div class="overflow-x-auto">
        <table class="tbl">
          <thead>
            <tr>
              <th>
                <button @click="sortBy('user')" class="sorthead">
                  User / Source
                  <ChevronDownIcon v-if="sortColumn === 'user' && sortOrder === 'desc'" class="sorticon" />
                  <ChevronUpIcon v-else-if="sortColumn === 'user' && sortOrder === 'asc'" class="sorticon" />
                  <ChevronUpDownIcon v-else class="sorticon sortable" />
                </button>
              </th>
              <th>
                <button @click="sortBy('destination')" class="sorthead">
                  Destination
                  <ChevronDownIcon v-if="sortColumn === 'destination' && sortOrder === 'desc'" class="sorticon" />
                  <ChevronUpIcon v-else-if="sortColumn === 'destination' && sortOrder === 'asc'" class="sorticon" />
                  <ChevronUpDownIcon v-else class="sorticon sortable" />
                </button>
              </th>
              <th>
                <button @click="sortBy('action')" class="sorthead">
                  Action
                  <ChevronDownIcon v-if="sortColumn === 'action' && sortOrder === 'desc'" class="sorticon" />
                  <ChevronUpIcon v-else-if="sortColumn === 'action' && sortOrder === 'asc'" class="sorticon" />
                  <ChevronUpDownIcon v-else class="sorticon sortable" />
                </button>
              </th>
              <th>Protocol</th>
              <th>
                <button @click="sortBy('applied')" class="sorthead">
                  Applied
                  <ChevronDownIcon v-if="sortColumn === 'applied' && sortOrder === 'desc'" class="sorticon" />
                  <ChevronUpIcon v-else-if="sortColumn === 'applied' && sortOrder === 'asc'" class="sorticon" />
                  <ChevronUpDownIcon v-else class="sorticon sortable" />
                </button>
              </th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="rule in paginatedRules" :key="rule.id || (rule.source_ip + rule.destination_cidr)">
              <td>
                <div class="subj">
                  <span class="si" :class="rule.action === 'DROP' ? 'deny' : ''">
                    <UserIcon />
                  </span>
                  <div>
                    <b>{{ getUserName(rule.user_id) }}</b>
                    <div class="protoline">
                      <!-- Protocol Logo -->
                      <svg v-if="rule.vpn_protocol === 'wireguard'" class="h-4 w-4 flex-shrink-0 fill-proto-wireguard" viewBox="0 0 24 24" >
                        <path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272zM15.703 3.3c.448.017.898.01 1.347.02a2.324 2.324 0 0 1 .334.047 3.249 3.249 0 0 1-.34.434c-.16.15-.341.296-.573.069-.055-.055-.187-.042-.283-.044-.447-.005-.894-.02-1.34-.003a8.323 8.323 0 0 0-1.154.118c-.072.013-.178.25-.146.338.078.207.191.435.359.567.619.49 1.277.928 1.9 1.413.604.472 1.167.99 1.51 1.7.446.928.46 1.9.267 2.877-.322 1.63-1.147 2.98-2.483 3.962-.538.395-1.205.62-1.821.903-.543.25-1.1.465-1.644.712-.98.446-1.53 1.51-1.369 2.615.149 1.015 1.04 1.862 2.059 2.037 1.223.21 2.486-.586 2.785-1.83.336-1.397-.423-2.646-1.845-3.024l-.256-.066c.38-.17.708-.291 1.012-.458q.793-.437 1.558-.925c.15-.096.231-.096.36.014.977.846 1.56 1.898 1.724 3.187.27 2.135-.74 4.096-2.646 5.101-2.948 1.555-6.557-.215-7.208-3.484-.558-2.8 1.418-5.34 3.797-5.83 1.023-.211 1.958-.637 2.685-1.425.47-.508.697-.944.775-1.141a3.165 3.165 0 0 0 .217-1.158 2.71 2.71 0 0 0-.237-.992c-.248-.566-1.2-1.466-1.435-1.656l-2.24-1.754c-.079-.065-.168-.06-.36-.047-.23.016-.815.048-1.067-.018.204-.155.76-.38 1-.56-.726-.49-1.554-.314-2.315-.46.176-.328 1.046-.831 1.541-.888a7.323 7.323 0 0 0-.135-.822c-.03-.111-.154-.22-.263-.283-.262-.154-.541-.281-.843-.434a1.755 1.755 0 0 1 .906-.28 3.385 3.385 0 0 1 .908.088c.54.123.97.042 1.399-.324-.338-.136-.676-.26-1.003-.407a9.843 9.843 0 0 1-.942-.493c.85.118 1.671.437 2.54.32l.022-.118-2.018-.47c1.203-.11 2.323-.128 3.384.388.299.146.61.266.897.432.14.08.233.24.348.365.09.098.164.23.276.29.424.225.89.234 1.366.223l.01-.16c.479.15 1.017.702 1.017 1.105-.776 0-1.55-.003-2.325.004-.083 0-.165.061-.247.094.078.046.155.128.235.131z M14.703 2.153a.118.118 0 0 0-.016.19.179.179 0 0 0 .246.065c.075-.038.148-.078.238-.125-.072-.062-.13-.114-.19-.163-.106-.087-.193-.032-.278.033z"/>
                      </svg>
                      <svg v-else-if="rule.vpn_protocol === 'openvpn'" class="h-4 w-4 flex-shrink-0 fill-proto-openvpn" viewBox="0 0 24 24" >
                        <path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/>
                      </svg>
                      <StrongSwanIcon v-else-if="rule.vpn_protocol === 'ipsec'" class="h-4 w-4 flex-shrink-0 text-proto-ipsec" />
                      <small>{{ rule.peer_name || rule.source_ip }}</small>
                    </div>
                  </div>
                </div>
              </td>
              <td class="mono-cell">{{ rule.destination_cidr }}</td>
              <td>
                <span :class="['atype', rule.action === 'DROP' ? 'deny' : 'full']">
                  {{ rule.action }}
                </span>
              </td>
              <td class="mono-cell">
                {{ rule.protocol || 'all' }}<span v-if="rule.destination_port > 0" style="color:var(--fg-4)">:{{ rule.destination_port }}</span>
              </td>
              <td class="mono-cell">
                {{ rule.applied_at ? formatDate(rule.applied_at) : 'Never' }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Pagination Footer -->
      <div class="tbl-tools" style="border-top:1px solid var(--line);border-bottom:0">
        <span class="mono" style="font-size:11px;color:var(--fg-4)">{{ filteredRules.length }} item(s)</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { tr } from '@/i18n'
import { showDate, showTime } from '@/utils/dateTime'
import { ref, computed, onMounted, watch } from 'vue'
import { Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import {
  FireIcon,
  CheckCircleIcon,
  UsersIcon,
  MagnifyingGlassIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronUpDownIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ArrowPathIcon,
  UserIcon
} from '@heroicons/vue/24/outline'
import StrongSwanIcon from '@/components/icons/StrongSwanIcon.vue'

const loading = ref(false)
const syncing = ref(false)
const error = ref<string | null>(null)
const rules = ref<any[]>([])
const users = ref<any[]>([])

const filters = ref({
  search: '',
  user_id: null as string | null,
  action: null as string | null
})

// Sorting state (matches UsersView pattern)
const sortColumn = ref<string | null>(null)
const sortOrder = ref<'asc' | 'desc' | null>(null)

// Pagination state
const itemsPerPage = 20
const currentPage = ref(1)

const stats = computed(() => ({
  total: rules.value.length,
  active: rules.value.filter(r => r.is_applied).length,
  users: new Set(rules.value.map(r => r.user_id)).size,
  lastSync: rules.value.length > 0 && rules.value[0].applied_at ? formatDate(rules.value[0].applied_at) : null
}))

const uniqueUsers = computed(() => {
  const seen = new Set()
  return rules.value
    .filter(r => {
      if (seen.has(r.user_id)) return false
      seen.add(r.user_id)
      return true
    })
    .map(r => ({
      id: r.user_id,
      name: getUserName(r.user_id),
      email: users.value.find(u => u.id === r.user_id)?.email
    }))
})

const sortedUniqueUsers = computed(() =>
  [...uniqueUsers.value].sort((a, b) =>
    String(a.name || a.email || a.id).localeCompare(String(b.name || b.email || b.id), undefined, { sensitivity: 'base', numeric: true })
  )
)

const selectedUserName = computed(() => {
  if (!filters.value.user_id) return null
  return getUserName(filters.value.user_id)
})

const filteredRules = computed(() => {
  let result = rules.value.filter(rule => {
    if (filters.value.user_id && rule.user_id !== filters.value.user_id) return false
    if (filters.value.action && rule.action !== filters.value.action) return false
    if (filters.value.search) {
      const search = filters.value.search.toLowerCase()
      const src = rule.source_ip?.toLowerCase() || ''
      const dst = rule.destination_cidr?.toLowerCase() || ''
      const content = rule.rule_content?.toLowerCase() || ''
      const userName = getUserName(rule.user_id).toLowerCase()
      if (!src.includes(search) && !dst.includes(search) && !content.includes(search) && !userName.includes(search)) return false
    }
    return true
  })

  // Apply sorting
  if (sortColumn.value && sortOrder.value) {
    result = [...result].sort((a, b) => {
      let valA: string, valB: string
      switch (sortColumn.value) {
        case 'user':
          valA = getUserName(a.user_id).toLowerCase()
          valB = getUserName(b.user_id).toLowerCase()
          break
        case 'destination':
          valA = a.destination_cidr || ''
          valB = b.destination_cidr || ''
          break
        case 'action':
          valA = a.action || ''
          valB = b.action || ''
          break
        case 'applied':
          valA = a.applied_at || ''
          valB = b.applied_at || ''
          break
        default:
          return 0
      }
      const cmp = valA.localeCompare(valB)
      return sortOrder.value === 'desc' ? -cmp : cmp
    })
  }

  return result
})

const totalPages = computed(() => Math.ceil(filteredRules.value.length / itemsPerPage))

const paginatedRules = computed(() => {
  const start = (currentPage.value - 1) * itemsPerPage
  const end = start + itemsPerPage
  return filteredRules.value.slice(start, end)
})

// Reset page to 1 when filters or sort change
watch([() => filters.value.search, () => filters.value.user_id, () => filters.value.action, sortColumn, sortOrder], () => {
  currentPage.value = 1
})

// Sort handler matching UsersView: asc -> desc -> clear
const sortBy = (column: string) => {
  if (sortColumn.value === column) {
    if (sortOrder.value === 'asc') {
      sortOrder.value = 'desc'
    } else if (sortOrder.value === 'desc') {
      sortColumn.value = null
      sortOrder.value = null
    }
  } else {
    sortColumn.value = column
    sortOrder.value = 'asc'
  }
}

const getUserName = (userId: string): string => {
  const user = users.value.find(u => u.id === userId)
  if (!user) return userId?.substring(0, 8) || tr('Unknown')
  return `${user.first_name || ''} ${user.last_name || ''}`.trim() || user.email || userId
}

const formatDate = (dateString: string) => {
  if (!dateString) return tr('Never')
  const date = new Date(dateString)
  return showDate(date) + ' ' + showTime(date)
}

const fetchData = async () => {
  loading.value = true
  error.value = null
  try {
    const { apiRequest, buildApiUrl } = await import('@/config/api')
    const [rulesData, usersData] = await Promise.all([
      apiRequest(buildApiUrl('/api/v1/firewall/rules')),
      apiRequest(buildApiUrl('/api/v1/users'))
    ])

    rules.value = rulesData.data || rulesData.rules || []
    users.value = usersData.data || usersData.users || usersData || []
  } catch (err: any) {
    error.value = err.message || tr('Failed to load firewall rules')
  } finally {
    loading.value = false
  }
}

const syncAllFirewalls = async () => {
  syncing.value = true
  try {
    const { apiRequest, buildApiUrl } = await import('@/config/api')
    await apiRequest(buildApiUrl('/api/v1/network-access/sync'), { method: 'POST' })
    await fetchData()
  } catch (err: any) {
    error.value = err.message || tr('Failed to sync firewalls')
  } finally {
    syncing.value = false
  }
}

onMounted(() => {
  fetchData()
})
</script>

<style scoped>
/* ===== KPI strip children (verbatim from mockup inline style; .dx-kpi shell is global) ===== */
.dx-kpi::after{content:"";position:absolute;left:0;right:0;bottom:0;height:3px;background:var(--acc,linear-gradient(90deg,var(--teal),transparent))}
.dx-kpi .top{display:flex;align-items:flex-start;justify-content:space-between}
.dx-kpi .l{font-family:var(--mono);font-size:11px;letter-spacing:.08em;text-transform:uppercase;color:var(--fg-3)}
.dx-kpi .mk{width:34px;height:34px;border-radius:10px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;flex:none}
.dx-kpi .mk svg{width:18px;height:18px}
.dx-kpi .v{font-size:36px;font-weight:700;letter-spacing:-.03em;line-height:1;margin:16px 0 6px;color:var(--fg)}
.dx-kpi .v.sm{font-size:18px;line-height:1.35;font-weight:600}
.dx-kpi .d{font-size:11.5px;color:var(--fg-4)}

/* ===== toolbar (ported from console mockup .dx-tools / .dx-search / .dx-sel) ===== */
.dx-tools{display:flex;align-items:center;gap:12px;margin-bottom:20px;margin-top:18px;flex-wrap:wrap}
.dx-search{position:relative;flex:1;min-width:200px;max-width:320px}
.dx-search svg{position:absolute;left:14px;top:50%;transform:translateY(-50%);width:16px;height:16px;color:var(--fg-4)}
.dx-search input{width:100%;font-family:var(--sans);font-size:14px;color:var(--fg);background:var(--surface-2);border:1px solid var(--line-2);border-radius:11px;padding:11px 14px 11px 40px;outline:none}
:global(body.light) .dx-search input{background:#fff}
.dx-search input:focus{border-color:var(--teal);box-shadow:0 0 0 3px rgba(0,205,171,.15)}
.dx-sel{display:inline-flex;align-items:center;gap:9px;font-size:14px;color:var(--fg-2);background:var(--surface-2);border:1px solid var(--line-2);border-radius:11px;padding:11px 15px;cursor:pointer;transition:.2s;white-space:nowrap}
:global(body.light) .dx-sel{background:#fff}
.dx-sel:hover{border-color:var(--line-teal)}
.dx-sel svg{width:14px;height:14px;color:var(--fg-4)}
.dx-spacer{flex:1}

/* ===== subject cell + action-type (verbatim from mockup) ===== */
.subj{display:flex;align-items:center;gap:12px}
.subj .si{width:32px;height:32px;border-radius:9px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;flex:none}
.subj .si svg{width:17px;height:17px}
.subj .si.deny{background:rgba(238,66,61,.12);color:var(--danger-fg)}
.subj b{font-size:13.5px;font-weight:600;color:var(--fg);display:block}
.subj small{font-family:var(--mono);font-size:11px;color:var(--fg-4)}
.protoline{display:flex;align-items:center;gap:6px;margin-top:3px}
.protoline svg{width:14px;height:14px;flex:none}
.atype{font-family:var(--mono);font-size:11.5px;font-weight:600;padding:5px 11px;border-radius:8px;border:1px solid;display:inline-block}
.atype.deny{color:var(--danger-fg);background:rgba(238,66,61,.12);border-color:rgba(238,66,61,.3)}
.atype.full{color:var(--teal);background:rgba(0,205,171,.12);border-color:var(--line-teal)}
.atype.read{color:#7fd0ff;background:rgba(59,130,246,.12);border-color:rgba(59,130,246,.3)}
.mono-cell{font-family:var(--mono);font-size:12.5px;color:var(--fg-2)}

/* sortable column header buttons */
.sorthead{display:inline-flex;align-items:center;gap:6px;font-family:var(--mono);font-size:10.5px;letter-spacing:.06em;text-transform:uppercase;color:var(--fg-4);font-weight:500;background:transparent;border:0;cursor:pointer;padding:0}
.sorthead:hover{color:var(--fg-2)}
.sorticon{width:14px;height:14px;color:var(--fg-4)}
.sorticon.sortable{visibility:hidden}
.sorthead:hover .sorticon.sortable{visibility:visible}

/* pager (verbatim from mockup inline style) */
.pager{display:flex;align-items:center;gap:10px}
.pager .pinfo{font-family:var(--mono);font-size:12px;color:var(--fg-3)}
.pager button{width:32px;height:32px;border-radius:9px;border:1px solid var(--line-2);background:transparent;color:var(--fg-3);cursor:pointer;display:flex;align-items:center;justify-content:center;transition:.2s}
.pager button:hover{border-color:var(--line-teal);color:var(--teal)}
.pager button:disabled{opacity:.4;cursor:not-allowed}
.pager button:disabled:hover{border-color:var(--line-2);color:var(--fg-3)}
.pager button svg{width:15px;height:15px}

/* ===== buttons (mockup admin-kit: inline, auto-width — overrides console-kit full-width .btn) ===== */
.btn{width:auto;display:inline-flex;align-items:center;justify-content:center;gap:8px;font-family:var(--sans);font-weight:600;font-size:13.5px;border:0;cursor:pointer;border-radius:11px;padding:10px 17px;transition:.2s;white-space:nowrap}
.btn :deep(svg),.btn svg{width:16px;height:16px;margin:0}
.btn-sm{padding:7px 13px;font-size:12.5px;border-radius:9px}
.btn-primary{background:var(--teal);color:#04231d;box-shadow:0 10px 24px -10px rgba(0,205,171,.6)}
.btn-primary:hover{background:var(--teal-2);transform:translateY(-1px)}

/* ===== Headless-UI dropdown panels — console look (copied from sibling tab) ===== */
.dx-menu{min-width:220px;background:var(--card);border:1px solid var(--line-2);border-radius:12px;box-shadow:0 22px 50px -18px rgba(0,0,0,.6);overflow:hidden;padding:7px}
:global(body.light) .dx-menu{background:#fff}
.dx-menu :deep(button),.dx-menu :deep(a){display:flex;align-items:center;gap:11px;width:100%;font-size:13.5px;color:var(--fg-2);padding:11px 13px;border-radius:9px;background:transparent;border:0;cursor:pointer;text-align:left;transition:.15s;text-decoration:none}
.dx-menu :deep(button:hover),.dx-menu :deep(a:hover),.dx-menu :deep(.active){background:rgba(0,205,171,.1);color:var(--teal)}
.dx-menu :deep(svg){width:16px;height:16px;flex:none}
</style>

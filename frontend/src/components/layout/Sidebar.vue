<template>
  <aside
    :class="[
      'sidebar',
      collapsed ? 'collapsed' : '',
      'transform transition-all duration-300 ease-in-out',
      isMobile ? 'mobile-sidebar' : ''
    ]"
  >
    <!-- Logo Section — enlarged, centered logo + slogan; height matches the
         right-side header (console-strip 28px + header 64px = 92px) so the nav
         menu starts level with the breadcrumb area. -->
    <div class="flex-shrink-0 border-b border-border sidebar-logo" :class="collapsed ? 'collapsed' : ''">
      <img src="/privycs.png" alt="Privycs" class="sidebar-logo-img" />
      <Transition name="fade">
        <div v-if="!collapsed" class="sidebar-logo-text">
          <div class="nm">Privycs</div>
          <div class="tag">Secure<span class="d">.</span> Private<span class="d">.</span> Simple<span class="d">.</span></div>
        </div>
      </Transition>

      <!-- Toggle Button -->
      <button
        @click="emit('toggle')"
        class="sidebar-logo-toggle"
        :title="collapsed ? 'Expand' : 'Collapse'"
      >
        <Bars3Icon v-if="collapsed" class="h-5 w-5" />
        <ChevronLeftIcon v-else class="h-5 w-5" />
      </button>
    </div>

    <!-- Navigation Items (scrollable, takes remaining space) -->
    <nav class="flex-1 min-h-0 px-3 pt-3 pb-5 overflow-y-auto sidebar-scrollbar">
      <template v-for="item in navigationItems" :key="(item.type === 'group' ? 'grp-' : '') + item.name">
        <!-- Console: mono uppercase nav group header -->
        <div
          v-if="item.type === 'group'"
          v-show="!collapsed"
          class="sidebar-group-header"
        >
          <span class="slash">//</span> {{ item.name }}
        </div>

        <!-- External link item -->
        <a
          v-else-if="item.external && !item.children"
          :href="item.href"
          target="_blank"
          rel="noopener noreferrer"
          :class="[
            'sidebar-item group',
            collapsed ? 'justify-center' : ''
          ]"
        >
          <component
            :is="item.icon"
            :class="[
              'flex-shrink-0',
              collapsed ? 'h-6 w-6' : 'h-5 w-5',
              'text-text-secondary'
            ]"
          />
          <Transition name="fade">
            <span v-if="!collapsed" class="ml-3">
              {{ item.name }}
            </span>
          </Transition>
        </a>

        <!-- Regular menu item (no children) -->
        <router-link
          v-else-if="!item.children"
          :to="item.to"
          v-slot="{ isActive }"
          custom
        >
          <a
            :class="[
              'sidebar-item group',
              isActive ? 'active' : '',
              collapsed ? 'justify-center' : ''
            ]"
            @click="handleNavClick(item.to)"
          >
            <component
              :is="item.icon"
              :class="[
                'flex-shrink-0',
                collapsed ? 'h-6 w-6' : 'h-5 w-5',
                isActive ? 'text-primary-500' : 'text-text-secondary'
              ]"
            />
            <Transition name="fade">
              <span v-if="!collapsed" class="ml-3">
                {{ item.name }}
              </span>
            </Transition>

            <!-- Badge for notifications -->
            <Transition name="fade">
              <span
                v-if="!collapsed && item.badge"
                :class="['ml-auto', 'badge', item.badgeClass || 'badge-primary']"
              >
                {{ item.badge }}
              </span>
            </Transition>
          </a>
        </router-link>

        <!-- Expandable menu item (with children) -->
        <div v-else>
          <div
            :class="[
              'sidebar-item group cursor-pointer',
              isVPNRouteActive ? 'active' : '',
              collapsed ? 'justify-center' : ''
            ]"
          >
            <!-- Main VPN link - navigates to overview -->
            <router-link
              :to="item.to || '/vpn'"
              v-slot="{ navigate }"
              custom
              class="flex items-center flex-1"
            >
              <div @click="navigate" class="flex items-center flex-1">
                <component
                  :is="item.icon"
                  :class="[
                    'flex-shrink-0',
                    collapsed ? 'h-6 w-6' : 'h-5 w-5',
                    isVPNRouteActive ? 'text-primary-500' : 'text-text-secondary'
                  ]"
                />
                <Transition name="fade">
                  <span v-if="!collapsed" class="ml-3 flex-1">
                    {{ item.name }}
                  </span>
                </Transition>
              </div>
            </router-link>

            <!-- Chevron toggle - only toggles submenu -->
            <Transition name="fade">
              <button
                v-if="!collapsed"
                @click.stop="toggleVPNMenu"
                class="ml-auto p-1 hover:bg-surface-secondary rounded transition-colors"
              >
                <svg
                  :class="[
                    'h-4 w-4 text-text-secondary transition-transform duration-200',
                    vpnMenuExpanded ? 'rotate-90' : ''
                  ]"
                  fill="none"
                  viewBox="0 0 24 24"
                  stroke-width="1.5"
                  stroke="currentColor"
                >
                  <path stroke-linecap="round" stroke-linejoin="round" d="M8.25 4.5l7.5 7.5-7.5 7.5" />
                </svg>
              </button>
            </Transition>
          </div>

          <!-- Submenu items -->
          <Transition
            name="submenu"
            @enter="onSubmenuEnter"
            @after-enter="onSubmenuAfterEnter"
            @leave="onSubmenuLeave"
            @after-leave="onSubmenuAfterLeave"
          >
            <div v-if="vpnMenuExpanded && !collapsed" class="ml-4 mt-1 space-y-1">
              <template v-for="child in item.children" :key="child.name">
                <router-link
                  :to="child.to"
                  v-slot="{ isActive }"
                  custom
                >
                  <a
                    :class="[
                      'sidebar-item group text-sm',
                      isActive ? 'active' : ''
                    ]"
                    @click="handleNavClick(child.to)"
                  >
                    <component
                      :is="child.icon"
                      :class="[
                        'flex-shrink-0 h-4 w-4',
                        isActive ? 'text-primary-500' : 'text-text-secondary'
                      ]"
                    />
                    <span class="ml-3 truncate">{{ child.name }}</span>
                    <span
                      v-if="child.badge"
                      :class="['ml-auto flex-shrink-0', 'badge', 'text-xs', child.badgeClass || 'badge-primary']"
                    >
                      {{ child.badge }}
                    </span>
                  </a>
                </router-link>
              </template>
            </div>
          </Transition>
        </div>
      </template>
    </nav>

    <!-- Bottom User Section (Fixed at bottom, never shrinks) -->
    <div class="flex-shrink-0 border-t border-border p-2">
      <!-- Server Settings -->
      <router-link
        to="/settings"
        v-slot="{ isActive }"
        custom
      >
        <a
          :class="[
            'sidebar-item group mb-2',
            isActive ? 'active' : '',
            collapsed ? 'justify-center' : ''
          ]"
          @click="handleNavClick('/settings')"
        >
          <Cog6ToothIcon
            :class="[
              'flex-shrink-0',
              collapsed ? 'h-6 w-6' : 'h-5 w-5',
              'text-text-secondary'
            ]"
          />
          <Transition name="fade">
            <span v-if="!collapsed" class="ml-3">Settings</span>
          </Transition>
        </a>
      </router-link>

      <!-- User Profile -->
      <div
        :class="[
          'flex items-center px-3 py-2 rounded-md',
          'hover:bg-surface-tertiary transition-colors cursor-pointer',
          collapsed ? 'justify-center' : ''
        ]"
        @click="handleUserProfileClick"
      >
        <div class="flex-shrink-0">
          <UserAvatar
            :first-name="authStore.user?.firstName || authStore.user?.first_name || ''"
            :last-name="authStore.user?.lastName || authStore.user?.last_name || ''"
            :avatar="authStore.user?.avatar || null"
            size="sm"
          />
        </div>
        <Transition name="fade">
          <div v-if="!collapsed" class="ml-3 flex-1 min-w-0">
            <p class="text-sm font-medium text-text truncate">
              {{ userName }}
            </p>
            <p class="text-xs text-text-secondary truncate">
              {{ userEmail }}
            </p>
          </div>
        </Transition>
      </div>

      <!-- Version Display -->
      <Transition name="fade">
        <div
          v-if="!collapsed"
          class="mt-2 px-3 py-1 text-center border-t border-border/50"
        >
          <p class="text-xs text-text-secondary">
            v{{ appVersion }}
          </p>
        </div>
      </Transition>
    </div>
  </aside>
</template>

<script setup lang="ts">
import { computed, ref, onMounted, onUnmounted, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import UserAvatar from '@/components/ui/UserAvatar.vue'
import { apiRequest, API_MUTATION_EVENT } from '@/config/api'
import { useWebSocket } from '@/composables/useWebSocket'
import {
  HomeIcon,
  ServerIcon,
  UserGroupIcon,
  UsersIcon,
  KeyIcon,
  ChartBarIcon,
  ShieldCheckIcon,
  BellIcon,
  Cog6ToothIcon,
  DocumentTextIcon,
  WrenchScrewdriverIcon,
  GlobeAltIcon,
  Bars3Icon,
  ChevronLeftIcon,
  ArrowsRightLeftIcon,
  LinkIcon,
  DevicePhoneMobileIcon,
  LockClosedIcon,
  CalculatorIcon,
  ComputerDesktopIcon,
  ClipboardDocumentListIcon,
} from '@heroicons/vue/24/outline'
import StrongSwanIcon from '@/components/icons/StrongSwanIcon.vue'
import packageJson from '../../../package.json'

// Props
interface Props {
  collapsed: boolean
  isMobile?: boolean
}

const props = defineProps<Props>()

// Emits
const emit = defineEmits<{
  toggle: []
}>()

// Router
const router = useRouter()
const route = useRoute()

// Auth store
const authStore = useAuthStore()

// App version from package.json
const appVersion = packageJson.version

// VPN Menu state
const vpnMenuExpanded = ref(false)

// Navigation items
// Real counts from API
const serverCount = ref(0)
const userCount = ref(0)
const interfaceCount = ref(0)
const peerCount = ref(0)
const openVPNInterfaceCount = ref(0)
const openVPNClientCount = ref(0)
const pkiCount = ref(0)
const securityAlertsCount = ref(0)
const activeBansCount = ref(0)
const securityNetChange = ref(0) // Net change in last hour (new - expired)
const accessControlMatrixCount = ref(0)
const networksCount = ref(0)
// Web Access resource count
const webAccessCount = ref(0)
// Unified VPN counts (all protocols combined)
const unifiedInterfaceCount = ref(0)
const unifiedConnectionCount = ref(0)
const unifiedExitPointCount = ref(0)
// IPSec counts
const ipsecInterfaceCount = ref(0)
const ipsecConnectionCount = ref(0)
// Site-to-Site link count
const s2sLinkCount = ref(0)
const connectClientCount = ref(0)

// Load server count from API
const loadServerCount = async () => {
  // Only load server count if user is authenticated
  if (!authStore.isAuthenticated) {
    return
  }

  try {
    const data = await apiRequest('/api/servers')
    serverCount.value = data.filter((s: any) => s.connected || s.authenticated || s.status === 'online').length
  } catch (error) {
    console.error('Failed to load server count:', error)
  }
}

// Load security alerts count from API (last 1h across all agents)
const loadSecurityAlertsCount = async () => {
  if (!authStore.isAuthenticated) {
    return
  }

  try {
    const servers = await apiRequest('/api/servers')
    if (!servers || servers.length === 0) {
      securityAlertsCount.value = 0
      return
    }

    let totalAlerts = 0
    const now = new Date()
    const oneHourAgo = now - (60 * 60 * 1000)

    for (const server of servers) {
      // Load CrowdSec alerts
      try {
        const response = await apiRequest(`/api/v1/admin/agent/${server.id}/crowdsec/alerts?limit=100`)
        if (response.success && response.alerts) {
          const recentAlerts = response.alerts.filter(alert => {
            if (!alert.created_at) return false
            const alertDate = new Date(alert.created_at)
            return alertDate >= oneHourAgo
          })
          totalAlerts += recentAlerts.length
        }
      } catch (error) {
        console.error(`Failed to load CrowdSec alerts for agent ${server.id}:`, error)
      }

      // Load Suricata alerts - use API time filter for accuracy
      try {
        const response = await apiRequest(`/api/v1/admin/suricata/alerts?agent_id=${server.id}&time_range=1h&limit=0`)
        if (response.status === 'success' && response.data?.alerts) {
          totalAlerts += response.data.alerts.length
        }
      } catch (error) {
        console.error(`Failed to load Suricata alerts for agent ${server.id}:`, error)
      }
    }

    securityAlertsCount.value = totalAlerts
  } catch (error) {
    console.error('Failed to load security alerts count:', error)
    securityAlertsCount.value = 0
  }
}

// Load active bans count from API (across all agents)
const loadActiveBansCount = async () => {
  // Only load bans count if user is authenticated
  if (!authStore.isAuthenticated) {
    return
  }

  try {
    // Load servers first
    const servers = await apiRequest('/api/servers')
    if (!servers || servers.length === 0) {
      activeBansCount.value = 0
      return
    }

    let totalBans = 0

    // Load statistics from all agents
    for (const server of servers) {
      try {
        const response = await apiRequest(`/api/v1/admin/agent/${server.id}/crowdsec/statistics`)
        if (response.success && response.statistics) {
          totalBans += response.statistics.active_bans || 0
        }
      } catch (error) {
        console.error(`Failed to load statistics for agent ${server.id}:`, error)
      }
    }

    activeBansCount.value = totalBans
  } catch (error) {
    console.error('Failed to load active bans count:', error)
    activeBansCount.value = 0
  }
}

// Load security net change (new bans - expired bans) from last hour
const loadSecurityNetChange = async () => {
  if (!authStore.isAuthenticated) {
    return
  }

  try {
    // Get last hour of history data with hourly interval
    const now = new Date()
    const oneHourAgo = new Date(now.getTime() - 60 * 60 * 1000)

    const url = `/api/v1/admin/crowdsec/decisions/history?from=${oneHourAgo.toISOString()}&to=${now.toISOString()}&interval=1h`

    const response = await apiRequest(url)

    if (response && response.history && response.history.length > 0) {
      // Sum ALL data points in the last hour (not just the last one)
      let totalNewBans = 0
      let totalExpiredBans = 0

      for (const dataPoint of response.history) {
        totalNewBans += dataPoint.new_bans || 0
        totalExpiredBans += dataPoint.expired_bans || 0
      }


      // Calculate net change (positive = more bans added, negative = more bans expired)
      const netChange = totalNewBans - totalExpiredBans

      securityNetChange.value = netChange
    } else {
      securityNetChange.value = 0
    }
  } catch (error) {
    console.error('[Sidebar] Failed to load security net change:', error)
    securityNetChange.value = 0
  }
}

// Load user count from API
const loadUserCount = async () => {
  // Only load user count if user is authenticated
  if (!authStore.isAuthenticated) {
    return
  }

  try {
    const data = await apiRequest('/api/v1/users')
    userCount.value = data.users ? data.users.length : 0
  } catch (error) {
    console.error('Failed to load user count:', error)
  }
}

// Load interface count from API
const loadInterfaceCount = async () => {
  // Only load interface count if user is authenticated
  if (!authStore.isAuthenticated) {
    return
  }

  try {
    const data = await apiRequest('/api/v1/interfaces')
    // API returns array directly (not wrapped in object)
    const interfaces = Array.isArray(data) ? data : (data.interfaces || [])
    interfaceCount.value = interfaces.length
  } catch (error) {
    console.error('Failed to load interface count:', error)
  }
}

// Load peer count from API
const loadPeerCount = async () => {
  // Only load peer count if user is authenticated
  if (!authStore.isAuthenticated) {
    return
  }

  try {
    const response = await apiRequest('/api/v1/peers')
    const peers = Array.isArray(response) ? response : []
    peerCount.value = peers.length
  } catch (error) {
    console.error('Failed to load peer count:', error)
  }
}

// Load OpenVPN interface count from API
const loadOpenVPNInterfaceCount = async () => {
  if (!authStore.isAuthenticated) {
    return
  }

  try {
    const response = await apiRequest('/api/v1/openvpn/interfaces')
    const interfaces = Array.isArray(response) ? response : (response.interfaces || [])
    openVPNInterfaceCount.value = interfaces.length
  } catch (error) {
    console.error('Failed to load OpenVPN interface count:', error)
  }
}

// Load OpenVPN client count from API
const loadOpenVPNClientCount = async () => {
  if (!authStore.isAuthenticated) {
    return
  }

  try {
    const response = await apiRequest('/api/v1/openvpn/clients')
    const clients = Array.isArray(response) ? response : (response.clients || [])
    openVPNClientCount.value = clients.length
  } catch (error) {
    console.error('Failed to load OpenVPN client count:', error)
  }
}

// Load PKI count from API (OpenVPN + IPSec CAs combined)
const loadPKICount = async () => {
  if (!authStore.isAuthenticated) {
    return
  }

  let totalCAs = 0

  // Load OpenVPN CAs
  try {
    const response = await apiRequest('/api/v1/openvpn/pki')
    const cas = Array.isArray(response) ? response : (response.cas || [])
    totalCAs += cas.length
  } catch (error) {
    console.error('Failed to load OpenVPN PKI count:', error)
  }

  // Load IPSec CAs
  try {
    const response = await apiRequest('/api/v1/ipsec/ca')
    const cas = Array.isArray(response) ? response : (response.cas || [])
    totalCAs += cas.length
  } catch (error) {
    console.error('Failed to load IPSec CA count:', error)
  }

  pkiCount.value = totalCAs
}

// Load access control matrix count from API
const loadAccessControlMatrixCount = async () => {
  if (!authStore.isAuthenticated) {
    return
  }

  try {
    const response = await apiRequest('/api/v1/access-control')
    if (response.success && Array.isArray(response.data)) {
      accessControlMatrixCount.value = response.data.length
    } else if (response.count !== undefined) {
      accessControlMatrixCount.value = response.count
    } else {
      accessControlMatrixCount.value = 0
    }
  } catch (error) {
    console.error('Failed to load access control matrix count:', error)
    accessControlMatrixCount.value = 0
  }
}

// Load networks count from API
const loadNetworksCount = async () => {
  if (!authStore.isAuthenticated) {
    return
  }

  try {
    const response = await apiRequest('/api/v1/networks')
    if (response.success && Array.isArray(response.data)) {
      networksCount.value = response.data.length
    } else if (response.count !== undefined) {
      networksCount.value = response.count
    } else {
      networksCount.value = 0
    }
  } catch (error) {
    console.error('Failed to load networks count:', error)
    networksCount.value = 0
  }
}

// Load web access resource count
const loadWebAccessCount = async () => {
  if (!authStore.isAuthenticated) return
  try {
    const response = await apiRequest('/api/v1/web-access/stats')
    webAccessCount.value = response.stats?.total || 0
  } catch (error) {
    webAccessCount.value = 0
  }
}

// Load unified VPN counts from API (all protocols combined)
const loadUnifiedVPNCounts = async () => {
  if (!authStore.isAuthenticated) {
    return
  }

  try {
    // Load interface stats
    const response = await apiRequest('/api/v1/vpn/interfaces/stats')
    if (response) {
      // Backend field names: wireguard_count, openvpn_count, ipsec_count
      const wgCount = response.wireguard_count || 0
      const ovpnCount = response.openvpn_count || 0
      const ipsCount = response.ipsec_count || 0
      unifiedInterfaceCount.value = wgCount + ovpnCount + ipsCount
    }
  } catch (error) {
    console.error('Failed to load unified interface count:', error)
    // Fallback: calculate from individual counts
    unifiedInterfaceCount.value = interfaceCount.value + openVPNInterfaceCount.value + ipsecInterfaceCount.value
  }

  // Load connection count from the unified connections endpoint (excludes exit points)
  try {
    const connResponse = await apiRequest('/api/v1/vpn/connections?page=1&page_size=1')
    if (connResponse && connResponse.total !== undefined) {
      unifiedConnectionCount.value = connResponse.total
    }
  } catch (error) {
    console.error('Failed to load unified connection count:', error)
    // Fallback: calculate from individual counts
    unifiedConnectionCount.value = peerCount.value + openVPNClientCount.value + ipsecConnectionCount.value
  }

  // Load exit point stats separately
  try {
    const exitResponse = await apiRequest('/api/v1/vpn/exits/stats')
    if (exitResponse) {
      unifiedExitPointCount.value = exitResponse.total_exits || 0
    }
  } catch (error) {
    console.error('Failed to load exit point stats:', error)
    unifiedExitPointCount.value = 0
  }
}

// Load IPSec interface count from API
const loadIPSecInterfaceCount = async () => {
  if (!authStore.isAuthenticated) {
    return
  }

  try {
    const response = await apiRequest('/api/v1/ipsec/interfaces')
    const interfaces = Array.isArray(response) ? response : (response.interfaces || [])
    ipsecInterfaceCount.value = interfaces.length
  } catch (error) {
    console.error('Failed to load IPSec interface count:', error)
  }
}

// Load IPSec connection count from API
const loadIPSecConnectionCount = async () => {
  if (!authStore.isAuthenticated) {
    return
  }

  try {
    const response = await apiRequest('/api/v1/ipsec/connections')
    const connections = Array.isArray(response) ? response : (response.connections || [])
    ipsecConnectionCount.value = connections.length
  } catch (error) {
    console.error('Failed to load IPSec connection count:', error)
  }
}

// Load Site-to-Site link count from API
const loadS2SLinkCount = async () => {
  if (!authStore.isAuthenticated) return
  try {
    const response = await apiRequest('/api/v1/site-to-site/links')
    const links = response.links || []
    s2sLinkCount.value = links.length
  } catch (error) {
    // S2S may not be available yet
  }
}

// Load Connect Client count
const loadConnectClientCount = async () => {
  if (!authStore.isAuthenticated) return
  try {
    const r = await apiRequest('/api/v1/vpn/connections', { params: { page: 1, page_size: 500 } })
    const conns = r?.connections || []
    const count = conns.filter(c => c.peer_type === 'connect_client').length
    connectClientCount.value = count
  } catch (e) {
    console.error('[Sidebar] loadConnectClientCount error:', e)
  }
}

const navigationItems = computed(() => [
  { type: 'group', name: 'OVERVIEW' },
  {
    name: 'Dashboard',
    to: '/dashboard',
    icon: HomeIcon,
  },
  {
    name: 'Sites',
    to: '/sites',
    icon: ServerIcon,
    badge: serverCount.value > 0 ? serverCount.value.toString() : null,
  },
  { type: 'group', name: 'VPN' },
  {
    name: 'VPN',
    to: '/vpn',
    icon: KeyIcon,
    children: [
      {
        name: 'All Interfaces',
        to: '/vpn/unified/interfaces',
        icon: GlobeAltIcon,
        badge: unifiedInterfaceCount.value > 0 ? unifiedInterfaceCount.value.toString() : null,
      },
      {
        name: 'All Connections',
        to: '/vpn/unified/connections',
        icon: UsersIcon,
        badge: unifiedConnectionCount.value > 0 ? unifiedConnectionCount.value.toString() : null,
      },
      {
        name: 'Exit Points',
        to: '/vpn/unified/exits',
        icon: GlobeAltIcon,
        badge: unifiedExitPointCount.value > 0 ? unifiedExitPointCount.value.toString() : null,
      },
      {
        name: 'Site-to-Site',
        to: '/vpn/unified/connections/site-to-site',
        icon: LinkIcon,
        badge: s2sLinkCount.value > 0 ? s2sLinkCount.value.toString() : null,
      },
      {
        name: 'Connect Clients',
        to: '/vpn/unified/connections/connect',
        icon: DevicePhoneMobileIcon,
        badge: connectClientCount.value > 0 ? connectClientCount.value.toString() : null,
      },
      {
        name: 'Certificates',
        to: '/vpn/certificates',
        icon: LockClosedIcon,
        badge: pkiCount.value > 0 ? pkiCount.value.toString() : null,
      },
      {
        name: 'WG Interfaces',
        to: '/vpn/wireguard/interfaces',
        icon: GlobeAltIcon,
        badge: interfaceCount.value > 0 ? interfaceCount.value.toString() : null,
      },
      {
        name: 'WG Peers',
        to: '/vpn/wireguard/peers',
        icon: UsersIcon,
        badge: peerCount.value > 0 ? peerCount.value.toString() : null,
      },
      {
        name: 'OpenVPN Interfaces',
        to: '/vpn/openvpn/interfaces',
        icon: GlobeAltIcon,
        badge: openVPNInterfaceCount.value > 0 ? openVPNInterfaceCount.value.toString() : null,
      },
      {
        name: 'OpenVPN Clients',
        to: '/vpn/openvpn/clients',
        icon: UsersIcon,
        badge: openVPNClientCount.value > 0 ? openVPNClientCount.value.toString() : null,
      },
      {
        name: 'IPSec Interfaces',
        to: '/vpn/ipsec/interfaces',
        icon: StrongSwanIcon,
        badge: ipsecInterfaceCount.value > 0 ? ipsecInterfaceCount.value.toString() : null,
      },
      {
        name: 'IPSec Clients',
        to: '/vpn/ipsec/clients',
        icon: ArrowsRightLeftIcon,
        badge: ipsecConnectionCount.value > 0 ? ipsecConnectionCount.value.toString() : null,
      },
    ],
  },
  { type: 'group', name: 'ACCESS' },
  {
    name: 'Users',
    to: '/users',
    icon: UserGroupIcon,
    badge: userCount.value > 0 ? userCount.value.toString() : null,
  },
  {
    name: 'Access Control',
    to: '/access',
    icon: ShieldCheckIcon,
    badge: accessControlMatrixCount.value.toString(),
  },
  {
    name: 'Connectivity',
    to: '/connectivity',
    icon: ArrowsRightLeftIcon,
    badge: networksCount.value.toString(),
  },
  {
    name: 'Web Access',
    to: '/web-access',
    icon: ComputerDesktopIcon,
    badge: webAccessCount.value > 0 ? webAccessCount.value.toString() : null,
  },
  { type: 'group', name: 'SECURITY' },
  {
    name: 'Security',
    to: '/security',
    icon: ShieldCheckIcon,
    badge: securityNetChange.value !== 0 ? formatNetChange(securityNetChange.value) : null,
    badgeClass: securityNetChange.value > 0 ? 'badge-danger' : (securityNetChange.value < 0 ? 'badge-success' : ''),
  },
  {
    name: 'Alerts',
    to: '/alerts',
    icon: BellIcon,
    badge: securityAlertsCount.value > 0 ? securityAlertsCount.value.toString() : null,
  },
  {
    name: 'Audit Log',
    to: '/audit-log',
    icon: ClipboardDocumentListIcon,
  },
  { type: 'group', name: 'SYSTEM' },
  {
    name: 'Analytics',
    to: '/analytics',
    icon: ChartBarIcon,
  },
  {
    name: 'Maintenance',
    to: '/maintenance',
    icon: WrenchScrewdriverIcon,
  },
  {
    name: 'Tools',
    to: '/tools/subnet-calculator',
    icon: CalculatorIcon,
  },
  {
    name: 'Documentation',
    href: 'https://www.privycs.com/docs/overview',
    icon: DocumentTextIcon,
    external: true,
  },
])

// User info from auth store
const userName = computed(() => {
  const user = authStore.user
  if (!user) return 'User'

  // Try different naming conventions (camelCase and snake_case)
  const firstName = user.firstName || user.first_name || ''
  const lastName = user.lastName || user.last_name || ''

  if (firstName && lastName) {
    return `${firstName} ${lastName}`
  } else if (firstName) {
    return firstName
  } else if (user.name) {
    return user.name
  } else if (user.username) {
    return user.username
  } else {
    return 'User'
  }
})
const userEmail = computed(() => {
  return authStore.user?.email || 'user@example.com'
})
const userInitials = computed(() => {
  const name = userName.value
  const names = name.split(' ')
  return names.map(n => n[0]).join('').toUpperCase()
})

// Handle user profile click
const handleUserProfileClick = () => {
  router.push('/user-settings')
}

// VPN Menu helpers
const isVPNRouteActive = computed(() => {
  return route.path.startsWith('/vpn') || route.path.startsWith('/interfaces') || route.path.startsWith('/peers')
})

const toggleVPNMenu = () => {
  vpnMenuExpanded.value = !vpnMenuExpanded.value
}

// Submenu transition handlers
const onSubmenuEnter = (el: Element) => {
  const element = el as HTMLElement
  element.style.height = '0'
  element.style.overflow = 'hidden'

  requestAnimationFrame(() => {
    element.style.transition = 'height 0.2s ease-in-out'
    element.style.height = element.scrollHeight + 'px'
  })
}

const onSubmenuAfterEnter = (el: Element) => {
  const element = el as HTMLElement
  element.style.height = ''
  element.style.overflow = ''
  element.style.transition = ''
}

const onSubmenuLeave = (el: Element) => {
  const element = el as HTMLElement
  element.style.height = element.scrollHeight + 'px'
  element.style.overflow = 'hidden'

  requestAnimationFrame(() => {
    element.style.transition = 'height 0.2s ease-in-out'
    element.style.height = '0'
  })
}

const onSubmenuAfterLeave = (el: Element) => {
  const element = el as HTMLElement
  element.style.height = ''
  element.style.overflow = ''
  element.style.transition = ''
}

// Format net change with compact notation for large numbers
const formatNetChange = (value: number): string => {
  const absValue = Math.abs(value)
  const sign = value > 0 ? '+' : ''

  if (absValue >= 1000) {
    // Format as K for thousands
    const formatted = (value / 1000).toFixed(1)
    return `${sign}${formatted}k`
  }

  return value > 0 ? `+${value}` : value.toString()
}

// Handle navigation click. On mobile the sidebar is a fixed overlay
// drawer, so after the user picks a destination we emit a toggle up to
// the layout to close the drawer. Desktop leaves the sidebar open.
const handleNavClick = (to: string) => {
  router.push(to)
  if (props.isMobile && !props.collapsed) {
    emit('toggle')
  }
}

// Load counts on mount and when auth status changes
onMounted(() => {
  loadServerCount()
  loadUserCount()
  loadInterfaceCount()
  loadPeerCount()
  loadOpenVPNInterfaceCount()
  loadOpenVPNClientCount()
  loadPKICount()
  loadSecurityAlertsCount()
  loadActiveBansCount()
  loadSecurityNetChange()
  loadAccessControlMatrixCount()
  loadNetworksCount()
  loadUnifiedVPNCounts()
  loadIPSecInterfaceCount()
  loadIPSecConnectionCount()
  loadS2SLinkCount()
  loadConnectClientCount()
  loadWebAccessCount()

  // Subscribe to real-time updates via WebSocket
  const { on } = useWebSocket()

  // Subscribe to active bans count updates
  const unsubscribeBanCount = on('security_ban_count_update', (data) => {
    if (data && typeof data.count === 'number') {
      activeBansCount.value = data.count
    }
  })

  // Subscribe to security alerts count updates
  const unsubscribeAlertCount = on('security_alert_count_update', (data) => {
    if (data && typeof data.count === 'number') {
      securityAlertsCount.value = data.count
    }
  })

  // Subscribe to access control matrix count updates
  const unsubscribeAccessControlCount = on('access_control_matrix_update', (data) => {
    if (data && typeof data.count === 'number') {
      accessControlMatrixCount.value = data.count
    } else {
      // Fallback: reload from API
      loadAccessControlMatrixCount()
    }
  })

  // Subscribe to networks count updates
  const unsubscribeNetworksCount = on('networks_update', (data) => {
    if (data && typeof data.count === 'number') {
      networksCount.value = data.count
    } else {
      // Fallback: reload from API
      loadNetworksCount()
    }
  })

  // Subscribe to server count updates (agent connect/disconnect)
  const unsubscribeServerCount = on('server_count_update', (data) => {
    if (data && typeof data.connected_count === 'number') {
      serverCount.value = data.connected_count
    }
  })

  // Subscribe to site-to-site link count updates broadcast by the gateway
  const unsubscribeS2SCount = on('site_to_site_count', (data) => {
    if (data && typeof data.count === 'number') {
      s2sLinkCount.value = data.count
    }
  })

  // Listen for web-access-changed custom event (fired after resource create/delete)
  const handleWebAccessChanged = () => loadWebAccessCount()
  window.addEventListener('web-access-changed', handleWebAccessChanged)

  // Listen for connect-clients-changed custom event (fired after enrollment)
  const handleConnectChanged = () => loadConnectClientCount()
  window.addEventListener('connect-clients-changed', handleConnectChanged)

  // Cleanup on unmount
  onUnmounted(() => {
    unsubscribeBanCount()
    unsubscribeAlertCount()
    unsubscribeAccessControlCount()
    unsubscribeNetworksCount()
    unsubscribeServerCount()
    unsubscribeS2SCount()
    window.removeEventListener('web-access-changed', handleWebAccessChanged)
    window.removeEventListener('connect-clients-changed', handleConnectChanged)
  })
})

// Watch for authentication changes
watch(() => authStore.isAuthenticated, (isAuthenticated) => {
  if (isAuthenticated) {
    loadServerCount()
    loadUserCount()
    loadInterfaceCount()
    loadPeerCount()
    loadOpenVPNInterfaceCount()
    loadOpenVPNClientCount()
    loadPKICount()
    loadSecurityAlertsCount()
    loadActiveBansCount()
    loadSecurityNetChange()
    loadAccessControlMatrixCount()
    loadNetworksCount()
    loadUnifiedVPNCounts()
    loadIPSecInterfaceCount()
    loadIPSecConnectionCount()
    loadS2SLinkCount()
    loadConnectClientCount()
    loadWebAccessCount()
  } else {
    serverCount.value = 0
    userCount.value = 0
    interfaceCount.value = 0
    peerCount.value = 0
    openVPNInterfaceCount.value = 0
    openVPNClientCount.value = 0
    pkiCount.value = 0
    securityAlertsCount.value = 0
    activeBansCount.value = 0
    securityNetChange.value = 0
    accessControlMatrixCount.value = 0
    networksCount.value = 0
    unifiedInterfaceCount.value = 0
    unifiedConnectionCount.value = 0
    unifiedExitPointCount.value = 0
    ipsecInterfaceCount.value = 0
    ipsecConnectionCount.value = 0
    s2sLinkCount.value = 0
    connectClientCount.value = 0
    webAccessCount.value = 0
  }
})

// The sidebar outlives page changes, so counts loaded at mount go stale as
// soon as something is created or deleted on a page ("Users 4" next to a list
// of 5). Counts without a WebSocket push are re-read on every navigation.
const reloadEntityCounts = () => {
  if (!authStore.isAuthenticated) return
  loadUserCount()
  loadInterfaceCount()
  loadPeerCount()
  loadOpenVPNInterfaceCount()
  loadOpenVPNClientCount()
  loadPKICount()
  loadUnifiedVPNCounts()
  loadIPSecInterfaceCount()
  loadIPSecConnectionCount()
  loadConnectClientCount()
  loadWebAccessCount()
}

watch(() => route.path, (newPath, oldPath) => {
  if (oldPath) reloadEntityCounts()
})

// Creating or deleting on the same page does not navigate, so successful write
// requests also trigger a reload. Debounced: a bulk action fires many requests.
let mutationReloadTimer = null
const onApiMutation = () => {
  clearTimeout(mutationReloadTimer)
  mutationReloadTimer = setTimeout(reloadEntityCounts, 800)
}
window.addEventListener(API_MUTATION_EVENT, onApiMutation)
onUnmounted(() => {
  clearTimeout(mutationReloadTimer)
  window.removeEventListener(API_MUTATION_EVENT, onApiMutation)
})

// Watch for VPN route changes to auto-expand menu
watch(() => route.path, (newPath) => {
  if (newPath.startsWith('/vpn') || newPath.startsWith('/interfaces') || newPath.startsWith('/peers')) {
    vpnMenuExpanded.value = true
  }
}, { immediate: true })
</script>

<style scoped>
/* Console teal top accent on the sidebar (matches the design template .side::before).
   The sidebar is position:fixed (main.css), which already establishes a positioning
   context for this absolute ::before — do NOT add position:relative here, it would
   override the fixed positioning and break the layout (double left offset). */
.sidebar::before {
  content: "";
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 2px;
  background: linear-gradient(90deg, var(--teal), transparent 70%);
  opacity: 0.7;
  z-index: 1;
}

/* Enlarged, centered logo block — 92px = right-side console-strip (28px) + header (64px) */
.sidebar-logo {
  height: 92px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 6px;
  position: relative;
  padding: 0 12px;
}
.sidebar-logo.collapsed {
  padding: 0;
  gap: 4px;
}
.sidebar-logo-img {
  width: 40px;
  height: 40px;
  border-radius: 11px;
  flex-shrink: 0;
  box-shadow: 0 0 0 1px var(--line-teal), 0 6px 16px -6px rgba(0, 205, 171, 0.5);
}
.sidebar-logo-text {
  text-align: center;
  line-height: 1;
}
.sidebar-logo-text .nm {
  font-size: 16px;
  font-weight: 700;
  color: var(--fg);
  letter-spacing: -0.01em;
}
.sidebar-logo-text .tag {
  font-size: 9.5px;
  font-weight: 600;
  color: var(--fg-3);
  margin-top: 4px;
  font-family: 'Fira Code', ui-monospace, monospace;
  letter-spacing: 0.02em;
}
.sidebar-logo-text .tag .d {
  color: var(--teal);
}
.sidebar-logo-toggle {
  position: absolute;
  top: 8px;
  right: 8px;
  padding: 6px;
  border-radius: 8px;
  color: var(--fg-3);
  background: transparent;
  border: 0;
  cursor: pointer;
  transition: background 0.16s, color 0.16s;
}
.sidebar-logo-toggle:hover {
  background: rgba(0, 205, 171, 0.08);
  color: var(--teal);
}
.sidebar-logo.collapsed .sidebar-logo-toggle {
  position: static;
  margin-top: 2px;
}

.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.2s ease-in-out;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}

.submenu-enter-active,
.submenu-leave-active {
  transition: height 0.2s ease-in-out, opacity 0.2s ease-in-out;
  overflow: hidden;
}

.submenu-enter-from,
.submenu-leave-to {
  height: 0;
  opacity: 0;
}

/* Sidebar scroll: no visible scrollbar, still scrollable (matches settings nav). */
.sidebar-scrollbar {
  scrollbar-width: none;
  -ms-overflow-style: none;
}

.sidebar-scrollbar::-webkit-scrollbar {
  width: 0;
  height: 0;
  display: none;
}
</style>

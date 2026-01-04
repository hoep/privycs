<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Header -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <router-link
              to="/vpn"
              class="text-text-secondary hover:text-text"
            >
              <ArrowLeftIcon class="h-6 w-6" />
            </router-link>
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
                <ShieldCheckIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-text">
                  Active Shields
                </h1>
                <p class="text-sm text-text-secondary">
                  Real-time overlay client connections
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <!-- Mass Delete Indicator -->
            <MassDeleteIndicator />
            <div class="flex items-center space-x-2 text-sm text-text-secondary">
              <div class="w-2 h-2 bg-success-500 rounded-full animate-pulse"></div>
              <span>Live</span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Stats Cards -->
    <div class="max-w-7xl mx-auto px-6 py-6">
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
        <!-- Active Shields -->
        <div class="stat-card">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Active Shields</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ connections.length }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <ShieldCheckIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Real-time connections</p>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <!-- Avg Latency -->
        <div class="stat-card">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Avg Latency</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ avgLatency.toFixed(1) }}ms</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <BoltIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Average connection speed</p>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <!-- Exit Points -->
        <div class="stat-card">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Exit Points</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ uniqueExitPoints }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <GlobeAltIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Unique exit servers</p>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <!-- Geo Routing -->
        <div class="stat-card">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Geo Routing</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ geoRoutingPercent }}%</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <MapPinIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Using geo-based routing</p>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>
      </div>

      <!-- View Mode Toggle (Below Stats Cards - Left Aligned) -->
      <div class="mb-6">
        <nav class="flex space-x-1" aria-label="View toggle">
          <button
            @click="viewMode = 'both'"
            :class="[
              viewMode === 'both'
                ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
                : 'text-text-secondary hover:text-text',
              'rounded-md px-3 py-2 text-sm font-medium'
            ]"
            title="Map + Table"
          >
            <Square3Stack3DIcon class="h-5 w-5" />
          </button>
          <button
            @click="viewMode = 'map'"
            :class="[
              viewMode === 'map'
                ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
                : 'text-text-secondary hover:text-text',
              'rounded-md px-3 py-2 text-sm font-medium'
            ]"
            title="Map Only"
          >
            <MapIcon class="h-5 w-5" />
          </button>
          <button
            @click="viewMode = 'list'"
            :class="[
              viewMode === 'list'
                ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
                : 'text-text-secondary hover:text-text',
              'rounded-md px-3 py-2 text-sm font-medium'
            ]"
            title="Table Only"
          >
            <TableCellsIcon class="h-5 w-5" />
          </button>
        </nav>
      </div>

      <!-- Main Content -->
      <div class="relative">
        <!-- Loading State -->
        <div v-if="loading" class="flex items-center justify-center h-96 card">
          <div class="text-center">
            <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600 dark:border-info-400 mx-auto mb-4"></div>
            <p class="text-sm text-text-secondary">Loading shields...</p>
          </div>
        </div>

        <!-- Error State -->
        <div v-else-if="error" class="flex items-center justify-center h-96 card">
          <div class="text-center">
            <ExclamationTriangleIcon class="h-12 w-12 text-error-500 mx-auto mb-4" />
            <p class="text-sm text-text font-medium mb-2">Failed to load shields</p>
            <p class="text-xs text-text-secondary mb-4">{{ error }}</p>
            <button
              @click="loadShields"
              class="px-4 py-2 bg-primary-600 text-white rounded-lg hover:bg-primary-700 transition-colors"
            >
              Retry
            </button>
          </div>
        </div>

        <!-- Content Views -->
        <div v-else>
          <!-- Both View (Split) -->
          <div v-if="viewMode === 'both'" class="grid grid-cols-1 lg:grid-cols-3 gap-6">
            <div class="h-[600px]">
              <ShieldMap
                :connections="connections"
                :selected-connection="selectedConnection"
                @connection-click="handleConnectionClick"
              />
            </div>
            <div class="lg:col-span-2 h-[600px] overflow-auto">
              <!-- Connections Table (Access Control Style) -->
              <div class="card overflow-hidden">
                <div class="p-6 border-b border-border">
                  <div class="flex items-center justify-between">
                    <div>
                      <h3 class="text-lg font-semibold text-text">Active Connections</h3>
                      <p class="mt-1 text-sm text-text-secondary">{{ sortedConnections.length }} shield(s)</p>
                    </div>
                  </div>
                </div>
                <div class="overflow-x-auto">
                  <table class="min-w-full divide-y divide-border">
                  <thead class="bg-surface-secondary sticky top-0">
                    <tr>
                      <th class="px-3 py-3 text-left text-xs font-medium text-text-secondary tracking-wider">
                        <button @click="sortBy('peer_name')" class="group inline-flex">
                          Client
                          <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                            <ChevronDownIcon v-if="sortColumn === 'peer_name' && sortOrder === 'desc'" class="h-4 w-4" />
                            <ChevronUpIcon v-else-if="sortColumn === 'peer_name' && sortOrder === 'asc'" class="h-4 w-4" />
                            <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                          </span>
                        </button>
                      </th>
                      <th class="px-3 py-3 text-left text-xs font-medium text-text-secondary tracking-wider">
                        Protocol
                      </th>
                      <th class="px-3 py-3 text-left text-xs font-medium text-text-secondary tracking-wider">
                        Client Location
                      </th>
                      <th class="px-3 py-3 text-left text-xs font-medium text-text-secondary tracking-wider">
                        Exit Location
                      </th>
                      <th class="px-3 py-3 text-left text-xs font-medium text-text-secondary tracking-wider">
                        <button @click="sortBy('routing_policy')" class="group inline-flex">
                          Routing
                          <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                            <ChevronDownIcon v-if="sortColumn === 'routing_policy' && sortOrder === 'desc'" class="h-4 w-4" />
                            <ChevronUpIcon v-else-if="sortColumn === 'routing_policy' && sortOrder === 'asc'" class="h-4 w-4" />
                            <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                          </span>
                        </button>
                      </th>
                      <th class="px-3 py-3 text-left text-xs font-medium text-text-secondary tracking-wider">
                        <button @click="sortBy('latency_ms')" class="group inline-flex">
                          Latency
                          <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                            <ChevronDownIcon v-if="sortColumn === 'latency_ms' && sortOrder === 'desc'" class="h-4 w-4" />
                            <ChevronUpIcon v-else-if="sortColumn === 'latency_ms' && sortOrder === 'asc'" class="h-4 w-4" />
                            <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                          </span>
                        </button>
                      </th>
                      <th class="px-3 py-3 text-right text-xs font-medium text-text-secondary tracking-wider">
                        Actions
                      </th>
                    </tr>
                  </thead>
                  <tbody class="bg-surface divide-y divide-border">
                    <tr v-for="conn in sortedConnections" :key="conn.id + '-' + conn.client_protocol" class="hover:bg-surface-tertiary transition-colors">
                      <td class="whitespace-nowrap px-3 py-4 text-sm">
                        <div class="flex items-center space-x-2">
                          <PeerAvatar :peer-type="conn.client_protocol === 'openvpn' ? 'openvpn_client' : (conn.peer_type || 'other')" size="sm" />
                          <span class="font-medium text-text">{{ conn.peer_name || 'Unnamed Client' }}</span>
                        </div>
                      </td>
                      <td class="whitespace-nowrap px-3 py-4 text-sm">
                        <span :class="getProtocolBadge(conn.client_protocol)" class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium">
                          {{ formatProtocol(conn.client_protocol) }}
                        </span>
                      </td>
                      <td class="whitespace-nowrap px-3 py-4 text-sm">
                        <div class="flex items-center space-x-2">
                          <FlagIcon v-if="conn.client_country_code" :country-code="conn.client_country_code" size="sm" :show-tooltip="false" />
                          <div>
                            <div class="text-text">{{ conn.client_city || 'Unknown' }}</div>
                            <div class="text-xs text-text-secondary font-mono">{{ conn.client_ip }}</div>
                          </div>
                        </div>
                      </td>
                      <td class="whitespace-nowrap px-3 py-4 text-sm">
                        <div class="flex items-center space-x-2">
                          <FlagIcon v-if="conn.exit_country_code" :country-code="conn.exit_country_code" size="sm" :show-tooltip="false" />
                          <div>
                            <div class="text-text">{{ conn.exit_city || 'Unknown' }}</div>
                            <div class="text-xs text-text-secondary">{{ conn.exit_peer_name }}</div>
                          </div>
                        </div>
                      </td>
                      <td class="px-3 py-4 text-sm min-w-[120px]">
                        <div class="flex flex-col gap-0.5">
                          <span :class="getRoutingBadge(conn.routing_policy)" class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium w-fit whitespace-nowrap">
                            {{ formatRoutingPolicy(conn.routing_policy) }}
                          </span>
                          <span v-if="conn.routing_via" class="text-xs text-text-secondary break-words whitespace-normal">via {{ conn.routing_via }}</span>
                        </div>
                      </td>
                      <td class="whitespace-nowrap px-3 py-4 text-sm">
                        <span :class="getLatencyBadge(conn.latency_quality)" class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium">
                          {{ conn.latency_ms ? conn.latency_ms.toFixed(0) + 'ms' : 'N/A' }}
                        </span>
                      </td>
                      <td class="whitespace-nowrap px-3 py-4 text-sm text-right">
                        <div class="flex items-center justify-end gap-1">
                          <button
                            @click="handleManageRouting(conn)"
                            class="p-1 text-primary-600 dark:text-primary-400 hover:text-primary-900 dark:hover:text-primary-300 hover:bg-primary-50 dark:hover:bg-primary-900/20 rounded"
                            title="Manage VPN Exit Routing"
                          >
                            <GlobeAltIcon class="h-4 w-4" />
                          </button>
                          <button
                            @click="handleChangeExit(conn)"
                            class="p-1 text-primary-600 dark:text-primary-400 hover:text-info-900 dark:hover:text-info-300 hover:bg-info-50 dark:hover:bg-info-900/20 rounded"
                            title="Change Exit Point"
                          >
                            <ArrowPathIcon class="h-4 w-4" />
                          </button>
                        </div>
                      </td>
                    </tr>
                  </tbody>
                </table>
                </div>

                <!-- Empty State -->
                <div v-if="sortedConnections.length === 0" class="text-center py-12">
                  <ShieldCheckIcon class="mx-auto h-12 w-12 text-text-secondary" />
                  <h3 class="mt-2 text-sm font-medium text-text">No active shields</h3>
                  <p class="mt-1 text-sm text-text-secondary">No overlay client connections found.</p>
                </div>
              </div>
            </div>
          </div>

          <!-- Map Only View -->
          <div v-else-if="viewMode === 'map'" class="h-[700px]">
            <ShieldMap
              :connections="connections"
              :selected-connection="selectedConnection"
              @connection-click="handleConnectionClick"
            />
          </div>

          <!-- List Only View -->
          <div v-else>
            <!-- Connections Table (Access Control Style) -->
            <div class="card overflow-hidden">
              <div class="p-6 border-b border-border">
                <div class="flex items-center justify-between">
                  <div>
                    <h3 class="text-lg font-semibold text-text">Active Connections</h3>
                    <p class="mt-1 text-sm text-text-secondary">{{ sortedConnections.length }} shield(s)</p>
                  </div>
                </div>
              </div>
              <div class="overflow-x-auto">
                <table class="min-w-full divide-y divide-border">
                <thead class="bg-surface-secondary">
                  <tr>
                    <th class="px-3 py-3 text-left text-xs font-medium text-text-secondary tracking-wider">
                      <button @click="sortBy('peer_name')" class="group inline-flex">
                        Client
                        <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                          <ChevronDownIcon v-if="sortColumn === 'peer_name' && sortOrder === 'desc'" class="h-4 w-4" />
                          <ChevronUpIcon v-else-if="sortColumn === 'peer_name' && sortOrder === 'asc'" class="h-4 w-4" />
                          <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                        </span>
                      </button>
                    </th>
                    <th class="px-3 py-3 text-left text-xs font-medium text-text-secondary tracking-wider">
                      Protocol
                    </th>
                    <th class="px-3 py-3 text-left text-xs font-medium text-text-secondary tracking-wider">
                      Client Location
                    </th>
                    <th class="px-3 py-3 text-left text-xs font-medium text-text-secondary tracking-wider">
                      Exit Location
                    </th>
                    <th class="px-3 py-3 text-left text-xs font-medium text-text-secondary tracking-wider">
                      <button @click="sortBy('routing_policy')" class="group inline-flex">
                        Routing
                        <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                          <ChevronDownIcon v-if="sortColumn === 'routing_policy' && sortOrder === 'desc'" class="h-4 w-4" />
                          <ChevronUpIcon v-else-if="sortColumn === 'routing_policy' && sortOrder === 'asc'" class="h-4 w-4" />
                          <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                        </span>
                      </button>
                    </th>
                    <th class="px-3 py-3 text-left text-xs font-medium text-text-secondary tracking-wider">
                      <button @click="sortBy('latency_ms')" class="group inline-flex">
                        Latency
                        <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                          <ChevronDownIcon v-if="sortColumn === 'latency_ms' && sortOrder === 'desc'" class="h-4 w-4" />
                          <ChevronUpIcon v-else-if="sortColumn === 'latency_ms' && sortOrder === 'asc'" class="h-4 w-4" />
                          <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                        </span>
                      </button>
                    </th>
                    <th class="px-3 py-3 text-right text-xs font-medium text-text-secondary tracking-wider">
                      Actions
                    </th>
                  </tr>
                </thead>
                <tbody class="bg-surface divide-y divide-border">
                  <tr v-for="conn in sortedConnections" :key="conn.id + '-' + conn.client_protocol" class="hover:bg-surface-tertiary transition-colors">
                    <td class="whitespace-nowrap px-3 py-4 text-sm">
                      <div class="flex items-center space-x-2">
                        <PeerAvatar :peer-type="conn.client_protocol === 'openvpn' ? 'openvpn_client' : (conn.peer_type || 'other')" size="sm" />
                        <span class="font-medium text-text">{{ conn.peer_name || 'Unnamed Client' }}</span>
                      </div>
                    </td>
                    <td class="whitespace-nowrap px-3 py-4 text-sm">
                      <span :class="getProtocolBadge(conn.client_protocol)" class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium">
                        {{ formatProtocol(conn.client_protocol) }}
                      </span>
                    </td>
                    <td class="whitespace-nowrap px-3 py-4 text-sm">
                      <div class="flex items-center space-x-2">
                        <FlagIcon v-if="conn.client_country_code" :country-code="conn.client_country_code" size="sm" :show-tooltip="false" />
                        <div>
                          <div class="text-text">{{ conn.client_city || 'Unknown' }}</div>
                          <div class="text-xs text-text-secondary font-mono">{{ conn.client_ip }}</div>
                        </div>
                      </div>
                    </td>
                    <td class="whitespace-nowrap px-3 py-4 text-sm">
                      <div class="flex items-center space-x-2">
                        <FlagIcon v-if="conn.exit_country_code" :country-code="conn.exit_country_code" size="sm" :show-tooltip="false" />
                        <div>
                          <div class="text-text">{{ conn.exit_city || 'Unknown' }}</div>
                          <div class="text-xs text-text-secondary">{{ conn.exit_peer_name }}</div>
                        </div>
                      </div>
                    </td>
                    <td class="px-3 py-4 text-sm min-w-[120px]">
                      <div class="flex flex-col gap-0.5">
                        <span :class="getRoutingBadge(conn.routing_policy)" class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium w-fit whitespace-nowrap">
                          {{ formatRoutingPolicy(conn.routing_policy) }}
                        </span>
                        <span v-if="conn.routing_via" class="text-xs text-text-secondary break-words whitespace-normal">via {{ conn.routing_via }}</span>
                      </div>
                    </td>
                    <td class="whitespace-nowrap px-3 py-4 text-sm">
                      <span :class="getLatencyBadge(conn.latency_quality)" class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium">
                        {{ conn.latency_ms ? conn.latency_ms.toFixed(0) + 'ms' : 'N/A' }}
                      </span>
                    </td>
                    <td class="whitespace-nowrap px-3 py-4 text-sm text-right">
                      <div class="flex items-center justify-end gap-1">
                        <button
                          @click="handleManageRouting(conn)"
                          class="p-1 text-primary-600 dark:text-primary-400 hover:text-primary-900 dark:hover:text-primary-300 hover:bg-primary-50 dark:hover:bg-primary-900/20 rounded"
                          title="Manage VPN Exit Routing"
                        >
                          <GlobeAltIcon class="h-4 w-4" />
                        </button>
                        <button
                          @click="handleChangeExit(conn)"
                          class="p-1 text-primary-600 dark:text-primary-400 hover:text-info-900 dark:hover:text-info-300 hover:bg-info-50 dark:hover:bg-info-900/20 rounded"
                          title="Change Exit Point"
                        >
                          <ArrowPathIcon class="h-4 w-4" />
                        </button>
                      </div>
                    </td>
                  </tr>
                </tbody>
              </table>
              </div>

              <!-- Empty State -->
              <div v-if="sortedConnections.length === 0" class="text-center py-12">
                <ShieldCheckIcon class="mx-auto h-12 w-12 text-text-secondary" />
                <h3 class="mt-2 text-sm font-medium text-text">No active shields</h3>
                <p class="mt-1 text-sm text-text-secondary">No overlay client connections found.</p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Change Exit Point Modal -->
    <ChangeExitModal
      :open="showChangeExitModal"
      :connection="selectedConnectionForModal"
      @close="showChangeExitModal = false"
      @confirm="handleConfirmExitChange"
    />

    <!-- Peer Routing Config Modal -->
    <PeerRoutingConfig
      v-if="selectedConnectionForModal"
      :is-open="showRoutingModal"
      :peer="selectedConnectionForModal"
      :provider-interface-id="overlayProviderInterfaceId"
      :server-interface-id="selectedConnectionForModal.interface_id"
      @close="showRoutingModal = false"
      @saved="handleRoutingUpdated"
    />
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import {
  ArrowLeftIcon,
  ShieldCheckIcon,
  GlobeAltIcon,
  MapPinIcon,
  BoltIcon,
  ExclamationTriangleIcon,
  ArrowPathIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronUpDownIcon,
  Square3Stack3DIcon,
  MapIcon,
  TableCellsIcon
} from '@heroicons/vue/24/outline'
import PeerAvatar from '@/components/peers/PeerAvatar.vue'
import FlagIcon from '@/components/ui/FlagIcon.vue'
import ShieldMap from '@/components/shields/ShieldMap.vue'
import ShieldList from '@/components/shields/ShieldList.vue'
import ChangeExitModal from '@/components/shields/ChangeExitModal.vue'
import PeerRoutingConfig from '@/components/overlay/PeerRoutingConfig.vue'
import { getActiveShields } from '@/services/shieldApi'
import { useWebSocket } from '@/composables/useWebSocket'
import { getInterfaces } from '@/services/interfacesApi'
import MassDeleteIndicator from '@/components/ui/MassDeleteIndicator.vue'

// View mode
const viewMode = ref('both')

// Data
const loading = ref(true)
const error = ref(null)
const connections = ref([])
const selectedConnection = ref(null)
const interfaces = ref([])
const overlayProviderInterfaceId = ref(null)

// Modal states
const showChangeExitModal = ref(false)
const showRoutingModal = ref(false)
const selectedConnectionForModal = ref(null)

// WebSocket for real-time updates
const { on: subscribe, connect: connectWS } = useWebSocket()

// Computed stats
const avgLatency = computed(() => {
  if (connections.value.length === 0) return 0
  const sum = connections.value.reduce((acc, conn) => acc + (conn.latency_ms || 0), 0)
  return sum / connections.value.length
})

const uniqueExitPoints = computed(() => {
  const exitPoints = new Set(connections.value.map(conn => conn.exit_peer_name).filter(Boolean))
  return exitPoints.size
})

const geoRoutingPercent = computed(() => {
  if (connections.value.length === 0) return 0
  // Count both 'geo' (WireGuard) and 'geo_nearest' (OpenVPN) as geographic routing
  const geoCount = connections.value.filter(conn =>
    conn.routing_policy === 'geo' || conn.routing_policy === 'geo_nearest'
  ).length
  return Math.round((geoCount / connections.value.length) * 100)
})

// Sorting (from PeersView)
const sortColumn = ref(null)
const sortOrder = ref(null)

// Computed: Sorted connections
const sortedConnections = computed(() => {
  let sorted = [...connections.value]

  if (sortColumn.value && sortOrder.value) {
    sorted.sort((a, b) => {
      const aVal = a[sortColumn.value]
      const bVal = b[sortColumn.value]

      if (aVal === null || aVal === undefined) return 1
      if (bVal === null || bVal === undefined) return -1

      if (typeof aVal === 'string' && typeof bVal === 'string') {
        return sortOrder.value === 'asc'
          ? aVal.localeCompare(bVal)
          : bVal.localeCompare(aVal)
      }

      if (typeof aVal === 'number' && typeof bVal === 'number') {
        return sortOrder.value === 'asc' ? aVal - bVal : bVal - aVal
      }

      return 0
    })
  }

  return sorted
})

// Sort function
const sortBy = (column) => {
  if (sortColumn.value === column) {
    // Same column clicked: cycle through states
    if (sortOrder.value === 'asc') {
      sortOrder.value = 'desc'
    } else if (sortOrder.value === 'desc') {
      // Third click: clear sorting
      sortColumn.value = null
      sortOrder.value = null
    }
  } else {
    // Different column clicked: start with ascending
    sortColumn.value = column
    sortOrder.value = 'asc'
  }
}

// Load shields from API
async function loadShields() {
  loading.value = true
  error.value = null

  try {
    const response = await getActiveShields()
    connections.value = response.shields || []
  } catch (err) {
    console.error('Failed to load shields:', err)
    error.value = err.message || 'Unknown error occurred'
  } finally {
    loading.value = false
  }
}

// Handle WebSocket shield updates
function handleShieldUpdate(data) {
  console.log('Received shield update:', data)

  if (data.type === 'overlay_shield_update' && data.data) {
    const { connections: newConnections } = data.data

    if (Array.isArray(newConnections)) {
      // Update existing connections or add new ones
      newConnections.forEach(newConn => {
        const existingIndex = connections.value.findIndex(
          conn => conn.peer_public_key === newConn.peer_public_key
        )

        if (existingIndex >= 0) {
          // Update existing
          connections.value[existingIndex] = {
            ...connections.value[existingIndex],
            ...newConn
          }
        } else {
          // Add new
          connections.value.push(newConn)
        }
      })
    }
  }
}

// Connection interaction handlers
function handleConnectionClick(connection) {
  selectedConnection.value = connection
}

function handleChangeExit(connection) {
  selectedConnectionForModal.value = connection
  showChangeExitModal.value = true
}

function handleManageRouting(connection) {
  console.log('handleManageRouting called with connection:', connection)
  selectedConnectionForModal.value = connection
  // Find the overlay_providers interface ID
  const providerInterface = interfaces.value.find(i => i.interface_role === 'overlay_providers')
  overlayProviderInterfaceId.value = providerInterface?.id || null
  console.log('overlay provider interface ID:', overlayProviderInterfaceId.value)
  showRoutingModal.value = true
}

function handleViewDetails(connection) {
  // TODO: Implement details modal
  console.log('View details for:', connection)
}

// Handle change exit confirmation
async function handleConfirmExitChange({ connection, newExitPoint }) {
  console.log('Changing exit point for peer:', connection.peer_id, 'to:', newExitPoint)

  // Close modal
  showChangeExitModal.value = false

  // Reload shields to reflect changes
  await loadShields()
}

// Handle routing policy update
function handleRoutingUpdated() {
  showRoutingModal.value = false
  // Reload shields to reflect changes
  loadShields()
}

// Load interfaces to get overlay_providers interface ID
async function loadInterfaces() {
  try {
    const response = await getInterfaces()
    interfaces.value = response.interfaces || []
  } catch (err) {
    console.error('Failed to load interfaces:', err)
  }
}

// Lifecycle
onMounted(async () => {
  await Promise.all([loadShields(), loadInterfaces()])

  // Subscribe to WebSocket updates (on() returns unsubscribe function)
  const unsubscribeShields = subscribe('overlay_shield_update', handleShieldUpdate)

  // Connect WebSocket if not already connected
  connectWS()

  // Periodic refresh as fallback
  const refreshInterval = setInterval(() => {
    loadShields()
  }, 60000) // Refresh every 60 seconds

  onBeforeUnmount(() => {
    clearInterval(refreshInterval)
    // Call the unsubscribe function returned by on()
    if (unsubscribeShields) {
      unsubscribeShields()
    }
  })
})

// Helper functions for formatting
function formatRoutingPolicy(policy) {
  const policies = {
    manual: 'Manual',
    geo: 'Geographic',
    geo_nearest: 'Geographic',  // OpenVPN uses geo_nearest, same display as WireGuard's geo
    lowest_latency: 'Lowest Latency',
    round_robin: 'Round Robin'
  }
  return policies[policy] || policy
}

function getRoutingBadge(policy) {
  const badges = {
    manual: 'bg-primary-100 dark:bg-primary-900/30 text-info-700 dark:text-info-400 ring-info-600/20',
    geo: 'bg-primary-100 dark:bg-primary-900/30 text-secondary-700 dark:text-secondary-400 ring-secondary-600/20',
    geo_nearest: 'bg-primary-100 dark:bg-primary-900/30 text-secondary-700 dark:text-secondary-400 ring-secondary-600/20',  // Same as geo
    lowest_latency: 'bg-primary-100 dark:bg-primary-900/30 text-success-700 dark:text-success-400 ring-success-600/20',
    round_robin: 'bg-primary-100 dark:bg-primary-900/30 text-warning-700 dark:text-warning-400 ring-warning-600/20'
  }
  return badges[policy] || 'bg-surface-secondary text-text-secondary ring-border'
}

function getLatencyBadge(quality) {
  const badges = {
    excellent: 'bg-primary-100 dark:bg-primary-900/30 text-success-700 dark:text-success-400 ring-success-600/20',
    good: 'bg-primary-100 dark:bg-primary-900/30 text-info-700 dark:text-info-400 ring-info-600/20',
    acceptable: 'bg-primary-100 dark:bg-primary-900/30 text-warning-700 dark:text-warning-400 ring-warning-600/20',
    poor: 'bg-primary-100 dark:bg-primary-900/30 text-error-700 dark:text-error-400 ring-error-600/20'
  }
  return badges[quality] || 'bg-surface-secondary text-text-secondary ring-border'
}

function formatProtocol(protocol) {
  const protocols = {
    wireguard: 'WireGuard',
    openvpn: 'OpenVPN'
  }
  return protocols[protocol] || protocol || 'Unknown'
}

function getProtocolBadge(protocol) {
  // Distinct styling for VPN protocols: WireGuard=error(red), OpenVPN=warning(orange)
  const badges = {
    wireguard: 'bg-error-50 dark:bg-error-900/30 text-error-700 dark:text-error-400 ring-1 ring-inset ring-error-600/20',
    openvpn: 'bg-warning-50 dark:bg-warning-900/30 text-warning-700 dark:text-warning-400 ring-1 ring-inset ring-warning-600/20'
  }
  return badges[protocol] || 'bg-surface-secondary text-text-secondary ring-1 ring-inset ring-border'
}
</script>

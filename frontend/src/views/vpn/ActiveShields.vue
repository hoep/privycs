<template>
  <div class="min-h-screen">
    <!-- Header -->
    <div class="pt-2">
      <div class="py-6">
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
                <span class="ekg">// ACTIVE SHIELDS</span>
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
    <div class="py-6">
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
        <!-- Active Shields -->
        <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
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
        <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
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
        <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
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
        <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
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
          <AppTooltip text="Map + Table">
          <button
            @click="viewMode = 'both'"
            :class="[
              viewMode === 'both'
                ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
                : 'text-text-secondary hover:text-text',
              'rounded-md px-3 py-2 text-sm font-medium'
            ]"
           
          >
            <Square3Stack3DIcon class="h-5 w-5" />
          </button>
          </AppTooltip>
          <AppTooltip text="Map Only">
          <button
            @click="viewMode = 'map'"
            :class="[
              viewMode === 'map'
                ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
                : 'text-text-secondary hover:text-text',
              'rounded-md px-3 py-2 text-sm font-medium'
            ]"
           
          >
            <MapIcon class="h-5 w-5" />
          </button>
          </AppTooltip>
          <AppTooltip text="Table Only">
          <button
            @click="viewMode = 'list'"
            :class="[
              viewMode === 'list'
                ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
                : 'text-text-secondary hover:text-text',
              'rounded-md px-3 py-2 text-sm font-medium'
            ]"
           
          >
            <TableCellsIcon class="h-5 w-5" />
          </button>
          </AppTooltip>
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
                <div class="p-4 border-b border-border">
                  <div class="flex items-center justify-between">
                    <div>
                      <h3 class="text-lg font-semibold text-text">Active Connections</h3>
                      <p class="mt-1 text-sm text-text-secondary">{{ sortedConnections.length }} shield(s)</p>
                    </div>
                  </div>
                </div>
                <div>
                  <table class="min-w-full divide-y divide-border">
                  <thead class="bg-surface-secondary sticky top-0">
                    <tr>
                      <th class="px-3 py-3 text-left text-xs font-medium text-text-secondary tracking-wider whitespace-nowrap">
                        <button @click="sortBy('peer_name')" class="group inline-flex">
                          Client
                          <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                            <ChevronDownIcon v-if="sortColumn === 'peer_name' && sortOrder === 'desc'" class="h-4 w-4" />
                            <ChevronUpIcon v-else-if="sortColumn === 'peer_name' && sortOrder === 'asc'" class="h-4 w-4" />
                            <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                          </span>
                        </button>
                      </th>
                      <th class="px-3 py-3 text-left text-xs font-medium text-text-secondary tracking-wider whitespace-nowrap">
                        Protocol
                      </th>
                      <th class="px-3 py-3 text-left text-xs font-medium text-text-secondary tracking-wider whitespace-nowrap">
                        Client Location
                      </th>
                      <th class="px-3 py-3 text-left text-xs font-medium text-text-secondary tracking-wider whitespace-nowrap">
                        Exit Location
                      </th>
                      <th class="px-3 py-3 text-left text-xs font-medium text-text-secondary tracking-wider whitespace-nowrap">
                        <button @click="sortBy('routing_policy')" class="group inline-flex">
                          Routing
                          <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                            <ChevronDownIcon v-if="sortColumn === 'routing_policy' && sortOrder === 'desc'" class="h-4 w-4" />
                            <ChevronUpIcon v-else-if="sortColumn === 'routing_policy' && sortOrder === 'asc'" class="h-4 w-4" />
                            <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                          </span>
                        </button>
                      </th>
                      <th class="px-3 py-3 text-left text-xs font-medium text-text-secondary tracking-wider whitespace-nowrap">
                        <button @click="sortBy('latency_ms')" class="group inline-flex">
                          Latency
                          <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                            <ChevronDownIcon v-if="sortColumn === 'latency_ms' && sortOrder === 'desc'" class="h-4 w-4" />
                            <ChevronUpIcon v-else-if="sortColumn === 'latency_ms' && sortOrder === 'asc'" class="h-4 w-4" />
                            <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                          </span>
                        </button>
                      </th>
                      <th class="px-3 py-3 text-right text-xs font-medium text-text-secondary tracking-wider whitespace-nowrap">
                        Actions
                      </th>
                    </tr>
                  </thead>
                  <tbody class="bg-surface divide-y divide-border">
                    <tr v-for="conn in sortedConnections" :key="conn.id + '-' + conn.client_protocol" class="hover:bg-surface-tertiary transition-colors">
                      <td class="whitespace-nowrap px-3 py-4 text-sm">
                        <div class="flex items-center space-x-2">
                          <PeerAvatar :peer-type="getConnectionPeerType(conn)" size="sm" />
                          <span class="font-medium text-text">{{ conn.peer_name || 'Unnamed Client' }}</span>
                        </div>
                      </td>
                      <td class="whitespace-nowrap px-3 py-4 text-sm">
                        <div class="flex items-center" :title="formatProtocol(conn.client_protocol)">
                          <!-- WireGuard vs AmneziaWG variant: backend now
                             emits obfuscation_enabled per shield row
                             (cmd/gateway/shield_api.go SELECT joins
                             wireguard_interfaces.obfuscation_enabled). -->
                          <AmneziaWGIcon v-if="conn.client_protocol === 'wireguard' && conn.obfuscation_enabled" size-class="h-5 w-5" />
                          <!-- WireGuard Official Logo (brand color: rgb(var(--color-proto-wireguard))) -->
                          <svg v-else-if="conn.client_protocol === 'wireguard'" class="h-5 w-5 fill-proto-wireguard" viewBox="0 0 24 24" >
                            <path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272zM15.703 3.3c.448.017.898.01 1.347.02a2.324 2.324 0 0 1 .334.047 3.249 3.249 0 0 1-.34.434c-.16.15-.341.296-.573.069-.055-.055-.187-.042-.283-.044-.447-.005-.894-.02-1.34-.003a8.323 8.323 0 0 0-1.154.118c-.072.013-.178.25-.146.338.078.207.191.435.359.567.619.49 1.277.928 1.9 1.413.604.472 1.167.99 1.51 1.7.446.928.46 1.9.267 2.877-.322 1.63-1.147 2.98-2.483 3.962-.538.395-1.205.62-1.821.903-.543.25-1.1.465-1.644.712-.98.446-1.53 1.51-1.369 2.615.149 1.015 1.04 1.862 2.059 2.037 1.223.21 2.486-.586 2.785-1.83.336-1.397-.423-2.646-1.845-3.024l-.256-.066c.38-.17.708-.291 1.012-.458q.793-.437 1.558-.925c.15-.096.231-.096.36.014.977.846 1.56 1.898 1.724 3.187.27 2.135-.74 4.096-2.646 5.101-2.948 1.555-6.557-.215-7.208-3.484-.558-2.8 1.418-5.34 3.797-5.83 1.023-.211 1.958-.637 2.685-1.425.47-.508.697-.944.775-1.141a3.165 3.165 0 0 0 .217-1.158 2.71 2.71 0 0 0-.237-.992c-.248-.566-1.2-1.466-1.435-1.656l-2.24-1.754c-.079-.065-.168-.06-.36-.047-.23.016-.815.048-1.067-.018.204-.155.76-.38 1-.56-.726-.49-1.554-.314-2.315-.46.176-.328 1.046-.831 1.541-.888a7.323 7.323 0 0 0-.135-.822c-.03-.111-.154-.22-.263-.283-.262-.154-.541-.281-.843-.434a1.755 1.755 0 0 1 .906-.28 3.385 3.385 0 0 1 .908.088c.54.123.97.042 1.399-.324-.338-.136-.676-.26-1.003-.407a9.843 9.843 0 0 1-.942-.493c.85.118 1.671.437 2.54.32l.022-.118-2.018-.47c1.203-.11 2.323-.128 3.384.388.299.146.61.266.897.432.14.08.233.24.348.365.09.098.164.23.276.29.424.225.89.234 1.366.223l.01-.16c.479.15 1.017.702 1.017 1.105-.776 0-1.55-.003-2.325.004-.083 0-.165.061-.247.094.078.046.155.128.235.131z M14.703 2.153a.118.118 0 0 0-.016.19.179.179 0 0 0 .246.065c.075-.038.148-.078.238-.125-.072-.062-.13-.114-.19-.163-.106-.087-.193-.032-.278.033z"/>
                          </svg>
                          <!-- OpenVPN Official Logo -->
                          <svg v-else-if="conn.client_protocol === 'openvpn'" class="h-5 w-5 fill-proto-openvpn" viewBox="0 0 24 24" >
                            <path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/>
                          </svg>
                          <!-- IPSec/StrongSwan Logo -->
                          <StrongSwanIcon v-else-if="conn.client_protocol === 'ipsec'" class="h-5 w-5 text-proto-ipsec" />
                          <!-- Fallback icon -->
                          <span v-else class="text-text-secondary text-xs">{{ formatProtocol(conn.client_protocol) }}</span>
                        </div>
                      </td>
                      <td class="whitespace-nowrap px-3 py-4 text-sm">
                        <div class="flex items-center space-x-2">
                          <FlagIcon v-if="conn.client_country_code" :country-code="conn.client_country_code" size="sm" :show-tooltip="false" />
                          <div>
                            <div class="text-text">{{ conn.client_city || 'Unknown' }}</div>
                            <div class="text-xs text-text-secondary font-mono" :title="conn.client_ip">{{ truncateEndpoint(conn.client_ip) }}</div>
                          </div>
                        </div>
                      </td>
                      <td class="whitespace-nowrap px-3 py-4 text-sm">
                        <div class="flex items-center space-x-2">
                          <FlagIcon v-if="conn.exit_country_code" :country-code="conn.exit_country_code" size="sm" :show-tooltip="false" />
                          <div>
                            <div class="text-text">{{ conn.exit_city || 'Unknown' }}</div>
                            <div class="text-xs text-text-secondary" :title="conn.exit_peer_name">{{ conn.exit_peer_name || '-' }}</div>
                          </div>
                        </div>
                      </td>
                      <td class="px-2 py-4 text-sm">
                        <div class="flex flex-col gap-0.5">
                          <span :class="getRoutingBadge(conn.routing_policy)" class="inline-flex items-center rounded-md px-1.5 py-0.5 text-xs font-medium whitespace-nowrap">
                            {{ formatRoutingPolicy(conn.routing_policy) }}
                          </span>
                          <span v-if="conn.routing_via" class="text-xs text-text-secondary whitespace-nowrap">{{ getRoutingInterface(conn) }}</span>
                        </div>
                      </td>
                      <td class="whitespace-nowrap px-3 py-4 text-sm">
                        <span :class="getLatencyBadge(conn.latency_quality)" class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium">
                          {{ conn.latency_ms ? conn.latency_ms.toFixed(0) + 'ms' : 'N/A' }}
                        </span>
                      </td>
                      <td class="whitespace-nowrap px-3 py-4 text-sm text-right">
                        <div class="flex items-center justify-end gap-1">
                          <AppTooltip text="Manage VPN Exit Routing">
                          <button
                            @click="handleManageRouting(conn)"
                            class="p-1.5 text-primary-600 dark:text-primary-400 hover:text-[var(--teal)] hover:text-[var(--teal)] hover:bg-[rgba(0,205,171,0.08)] hover:bg-[rgba(0,205,171,0.12)] rounded"
                           
                          >
                            <GlobeAltIcon class="h-4 w-4" />
                          </button>
                          </AppTooltip>
                          <AppTooltip v-if="canChangeExit(conn)" text="Change Exit Point">
                          <button
                            @click="handleChangeExit(conn)"
                            class="p-1.5 text-primary-600 dark:text-primary-400 hover:text-info-900 dark:hover:text-info-300 hover:bg-info-50 dark:hover:bg-info-900/20 rounded"
                           
                          >
                            <ArrowPathIcon class="h-4 w-4" />
                          </button>
                          </AppTooltip>
                        </div>
                      </td>
                    </tr>
                  </tbody>
                </table>
                <div class="px-6 py-4 border-t border-border">
                  <div class="flex items-center justify-between">
                    <span class="text-sm text-text-secondary">
                      {{ sortedConnections.length }} item(s)
                    </span>
                  </div>
                </div>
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
                        <PeerAvatar :peer-type="getConnectionPeerType(conn)" size="sm" />
                        <span class="font-medium text-text">{{ conn.peer_name || 'Unnamed Client' }}</span>
                      </div>
                    </td>
                    <td class="whitespace-nowrap px-3 py-4 text-sm">
                      <div class="flex items-center" :title="formatProtocol(conn.client_protocol)">
                        <!-- WireGuard vs AmneziaWG variant: backend now
                             emits obfuscation_enabled per shield row. -->
                        <AmneziaWGIcon v-if="conn.client_protocol === 'wireguard' && conn.obfuscation_enabled" size-class="h-5 w-5" />
                        <!-- WireGuard Official Logo (brand color: rgb(var(--color-proto-wireguard))) -->
                        <svg v-else-if="conn.client_protocol === 'wireguard'" class="h-5 w-5 fill-proto-wireguard" viewBox="0 0 24 24" >
                          <path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272zM15.703 3.3c.448.017.898.01 1.347.02a2.324 2.324 0 0 1 .334.047 3.249 3.249 0 0 1-.34.434c-.16.15-.341.296-.573.069-.055-.055-.187-.042-.283-.044-.447-.005-.894-.02-1.34-.003a8.323 8.323 0 0 0-1.154.118c-.072.013-.178.25-.146.338.078.207.191.435.359.567.619.49 1.277.928 1.9 1.413.604.472 1.167.99 1.51 1.7.446.928.46 1.9.267 2.877-.322 1.63-1.147 2.98-2.483 3.962-.538.395-1.205.62-1.821.903-.543.25-1.1.465-1.644.712-.98.446-1.53 1.51-1.369 2.615.149 1.015 1.04 1.862 2.059 2.037 1.223.21 2.486-.586 2.785-1.83.336-1.397-.423-2.646-1.845-3.024l-.256-.066c.38-.17.708-.291 1.012-.458q.793-.437 1.558-.925c.15-.096.231-.096.36.014.977.846 1.56 1.898 1.724 3.187.27 2.135-.74 4.096-2.646 5.101-2.948 1.555-6.557-.215-7.208-3.484-.558-2.8 1.418-5.34 3.797-5.83 1.023-.211 1.958-.637 2.685-1.425.47-.508.697-.944.775-1.141a3.165 3.165 0 0 0 .217-1.158 2.71 2.71 0 0 0-.237-.992c-.248-.566-1.2-1.466-1.435-1.656l-2.24-1.754c-.079-.065-.168-.06-.36-.047-.23.016-.815.048-1.067-.018.204-.155.76-.38 1-.56-.726-.49-1.554-.314-2.315-.46.176-.328 1.046-.831 1.541-.888a7.323 7.323 0 0 0-.135-.822c-.03-.111-.154-.22-.263-.283-.262-.154-.541-.281-.843-.434a1.755 1.755 0 0 1 .906-.28 3.385 3.385 0 0 1 .908.088c.54.123.97.042 1.399-.324-.338-.136-.676-.26-1.003-.407a9.843 9.843 0 0 1-.942-.493c.85.118 1.671.437 2.54.32l.022-.118-2.018-.47c1.203-.11 2.323-.128 3.384.388.299.146.61.266.897.432.14.08.233.24.348.365.09.098.164.23.276.29.424.225.89.234 1.366.223l.01-.16c.479.15 1.017.702 1.017 1.105-.776 0-1.55-.003-2.325.004-.083 0-.165.061-.247.094.078.046.155.128.235.131z M14.703 2.153a.118.118 0 0 0-.016.19.179.179 0 0 0 .246.065c.075-.038.148-.078.238-.125-.072-.062-.13-.114-.19-.163-.106-.087-.193-.032-.278.033z"/>
                        </svg>
                        <!-- OpenVPN Official Logo -->
                        <svg v-else-if="conn.client_protocol === 'openvpn'" class="h-5 w-5 fill-proto-openvpn" viewBox="0 0 24 24" >
                          <path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/>
                        </svg>
                        <!-- IPSec/StrongSwan Logo -->
                        <StrongSwanIcon v-else-if="conn.client_protocol === 'ipsec'" class="h-5 w-5 text-proto-ipsec" />
                        <!-- Fallback icon -->
                        <span v-else class="text-text-secondary text-xs">{{ formatProtocol(conn.client_protocol) }}</span>
                      </div>
                    </td>
                    <td class="whitespace-nowrap px-3 py-4 text-sm">
                      <div class="flex items-center space-x-2">
                        <FlagIcon v-if="conn.client_country_code" :country-code="conn.client_country_code" size="sm" :show-tooltip="false" />
                        <div>
                          <div class="text-text">{{ conn.client_city || 'Unknown' }}</div>
                          <div class="text-xs text-text-secondary font-mono" :title="conn.client_ip">{{ truncateEndpoint(conn.client_ip) }}</div>
                        </div>
                      </div>
                    </td>
                    <td class="whitespace-nowrap px-3 py-4 text-sm">
                      <div class="flex items-center space-x-2">
                        <FlagIcon v-if="conn.exit_country_code" :country-code="conn.exit_country_code" size="sm" :show-tooltip="false" />
                        <div>
                          <div class="text-text">{{ conn.exit_city || 'Unknown' }}</div>
                          <div class="text-xs text-text-secondary" :title="conn.exit_peer_name">{{ conn.exit_peer_name || '-' }}</div>
                        </div>
                      </div>
                    </td>
                    <td class="px-2 py-4 text-sm">
                      <div class="flex flex-col gap-0.5">
                        <span :class="getRoutingBadge(conn.routing_policy)" class="inline-flex items-center rounded-md px-1.5 py-0.5 text-xs font-medium whitespace-nowrap">
                          {{ formatRoutingPolicy(conn.routing_policy) }}
                        </span>
                        <span v-if="conn.routing_via" class="text-xs text-text-secondary whitespace-nowrap">{{ getRoutingInterface(conn) }}</span>
                      </div>
                    </td>
                    <td class="whitespace-nowrap px-3 py-4 text-sm">
                      <span :class="getLatencyBadge(conn.latency_quality)" class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium">
                        {{ conn.latency_ms ? conn.latency_ms.toFixed(0) + 'ms' : 'N/A' }}
                      </span>
                    </td>
                    <td class="whitespace-nowrap px-3 py-4 text-sm text-right">
                      <div class="flex items-center justify-end gap-1">
                        <AppTooltip text="Manage VPN Exit Routing">
                        <button
                          @click="handleManageRouting(conn)"
                          class="p-1.5 text-primary-600 dark:text-primary-400 hover:text-[var(--teal)] hover:text-[var(--teal)] hover:bg-[rgba(0,205,171,0.08)] hover:bg-[rgba(0,205,171,0.12)] rounded"
                         
                        >
                          <GlobeAltIcon class="h-4 w-4" />
                        </button>
                        </AppTooltip>
                        <AppTooltip v-if="canChangeExit(conn)" text="Change Exit Point">
                        <button
                          @click="handleChangeExit(conn)"
                          class="p-1.5 text-primary-600 dark:text-primary-400 hover:text-info-900 dark:hover:text-info-300 hover:bg-info-50 dark:hover:bg-info-900/20 rounded"
                         
                        >
                          <ArrowPathIcon class="h-4 w-4" />
                        </button>
                        </AppTooltip>
                      </div>
                    </td>
                  </tr>
                </tbody>
              </table>
              <div class="px-6 py-4 border-t border-border">
                <div class="flex items-center justify-between">
                  <span class="text-sm text-text-secondary">
                    {{ sortedConnections.length }} item(s)
                  </span>
                </div>
              </div>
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
      :client-protocol="selectedConnectionForModal.client_protocol"
      :provider-interface-id="overlayProviderInterfaceId"
      :server-interface-id="selectedConnectionForModal.interface_id"
      @close="showRoutingModal = false"
      @saved="handleRoutingUpdated"
    />
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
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
import { getOpenVPNClients } from '@/services/openvpnApi'
import MassDeleteIndicator from '@/components/ui/MassDeleteIndicator.vue'
import StrongSwanIcon from '@/components/icons/StrongSwanIcon.vue'
import AmneziaWGIcon from '@/components/ui/AmneziaWGIcon.vue'
import AppTooltip from '@/components/ui/AppTooltip.vue'

// View mode
const viewMode = ref('both')

// Data
const loading = ref(true)
const error = ref(null)
const connections = ref([])
const selectedConnection = ref(null)
const interfaces = ref([])
const overlayProviderInterfaceId = ref(null)

// OpenVPN client type mapping (id -> client_type)
const openvpnClientTypes = ref({})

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
    error.value = err.message || tr('Unknown error occurred')
  } finally {
    loading.value = false
  }
}

// Handle WebSocket shield updates
function handleShieldUpdate(data) {

  if (data.type === 'overlay_shield_update' && data.data) {
    const { connections: reported, agent_id: agentId } = data.data

    if (Array.isArray(reported)) {
      // The same key can be used on several sites and interfaces.
      const rowOf = new Map(connections.value.map((conn, index) =>
        [`${conn.agent_id}|${conn.interface_name}|${conn.peer_public_key}`, index]))
      let unknown = false
      reported.forEach(report => {
        const index = rowOf.get(`${agentId}|${report.interface_name}|${report.peer_public_key}`)
        if (index === undefined) {
          unknown = true
          return
        }
        connections.value[index] = { ...connections.value[index], ...report }
      })
      // A site's report lacks the client's id, protocol and policy, so a new
      // shield comes from the server.
      if (unknown) reloadForNewShield()
    }
  }
}

let lastReload = 0
async function reloadForNewShield() {
  if (Date.now() - lastReload < 30000) return
  lastReload = Date.now()
  try {
    const response = await getActiveShields()
    connections.value = response.shields || []
  } catch (err) {
    console.error('Failed to reload shields:', err)
  }
}

// Only WireGuard clients can have a fixed exit.
function canChangeExit(connection) {
  return connection.client_protocol === 'wireguard'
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
  selectedConnectionForModal.value = connection
  // The exits the client's interface is linked to, else those of its site
  overlayProviderInterfaceId.value = connection.overlay_provider_interface_id ||
    interfaces.value.find(i => i.interface_role === 'overlay_providers' && i.agent_id === connection.agent_id)?.id || null
  showRoutingModal.value = true
}

function handleViewDetails(connection) {
  // TODO: Implement details modal
}

// Handle change exit confirmation
async function handleConfirmExitChange({ connection, newExitPoint }) {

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
    // API returns array directly, not wrapped in { interfaces: [...] }
    interfaces.value = Array.isArray(response) ? response : (response.data || response.interfaces || [])
  } catch (err) {
    console.error('Failed to load interfaces:', err)
  }
}

// Load OpenVPN clients to get their actual client_type for icons
async function loadOpenVPNClientTypes() {
  try {
    const response = await getOpenVPNClients({ page_size: 500 })
    const clients = response?.clients || response || []
    // Create mapping from client ID to client_type
    const mapping = {}
    clients.forEach(client => {
      if (client.id) {
        mapping[client.id] = client.client_type || 'other'
      }
      // Also map by common_name for fallback matching
      if (client.common_name) {
        mapping[`name:${client.common_name}`] = client.client_type || 'other'
      }
    })
    openvpnClientTypes.value = mapping
  } catch (err) {
    console.error('Failed to load OpenVPN client types:', err)
  }
}

// Get correct peer_type for a connection (fixes OpenVPN client icons)
function getConnectionPeerType(conn) {
  // For OpenVPN clients, lookup the actual client_type
  if (conn.client_protocol === 'openvpn' && conn.peer_type === 'openvpn_client') {
    // Try by peer_id first
    if (conn.peer_id && openvpnClientTypes.value[conn.peer_id]) {
      return openvpnClientTypes.value[conn.peer_id]
    }
    // Fallback to name matching
    if (conn.peer_name && openvpnClientTypes.value[`name:${conn.peer_name}`]) {
      return openvpnClientTypes.value[`name:${conn.peer_name}`]
    }
  }
  // Return the peer_type from the shield data
  return conn.peer_type || 'other'
}

// Lifecycle
// Vue ignores a cleanup hook registered after an await: the refresh and the
// subscription went on after the page was left.
let unsubscribeShields = null
let refreshInterval = null
let left = false

onMounted(async () => {
  await Promise.all([loadShields(), loadInterfaces(), loadOpenVPNClientTypes()])
  if (left) return

  // Subscribe to WebSocket updates (on() returns unsubscribe function)
  unsubscribeShields = subscribe('overlay_shield_update', handleShieldUpdate)

  // Connect WebSocket if not already connected
  connectWS()

  // Periodic refresh as fallback
  refreshInterval = setInterval(() => {
    loadShields()
  }, 60000) // Refresh every 60 seconds
})

onBeforeUnmount(() => {
  left = true
  clearInterval(refreshInterval)
  if (unsubscribeShields) unsubscribeShields()
})

// Helper functions for formatting
function formatRoutingPolicy(policy) {
  const policies = {
    manual: tr('Manual'),
    geo: tr('Geographic'),
    geo_nearest: tr('Geographic'),  // OpenVPN uses geo_nearest, same display as WireGuard's geo
    lowest_latency: tr('Lowest Latency'),
    round_robin: tr('Round Robin')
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
    wireguard: tr('WireGuard'),
    openvpn: tr('OpenVPN'),
    ipsec: tr('IPSec/IKEv2')
  }
  return protocols[protocol] || protocol || tr('Unknown')
}

function getProtocolBadge(protocol) {
  // Distinct styling for VPN protocols: WireGuard=error(red), OpenVPN=warning(orange), IPSec=info(blue)
  const badges = {
    wireguard: 'bg-error-50 dark:bg-error-900/30 text-error-700 dark:text-error-400 ring-1 ring-inset ring-error-600/20',
    openvpn: 'bg-warning-50 dark:bg-warning-900/30 text-warning-700 dark:text-warning-400 ring-1 ring-inset ring-warning-600/20',
    ipsec: 'bg-info-50 dark:bg-info-900/30 text-info-700 dark:text-info-400 ring-1 ring-inset ring-info-600/20'
  }
  return badges[protocol] || 'bg-surface-secondary text-text-secondary ring-1 ring-inset ring-border'
}

// Helper to truncate long IPv6 addresses with ellipsis
function truncateEndpoint(endpoint, maxLength = 20) {
  if (!endpoint) return '-'
  if (endpoint.length <= maxLength) return endpoint
  return endpoint.substring(0, 10) + '...' + endpoint.substring(endpoint.length - 6)
}

// Fix routing_via for OpenVPN clients - backend returns "wireguard -> X" but should show interface_name
function formatRoutingVia(conn) {
  if (!conn.routing_via) return null
  // For OpenVPN clients, replace "wireguard" with the actual interface_name
  if (conn.client_protocol === 'openvpn' && conn.routing_via.startsWith('wireguard')) {
    return conn.routing_via.replace('wireguard', conn.interface_name || 'ovnShield')
  }
  return conn.routing_via
}

// Get interface name from routing_via (e.g., "ovnShield1" from "ovnShield1 -> DE-FRA-MV-403")
function getRoutingInterface(conn) {
  const via = formatRoutingVia(conn)
  if (!via) return conn.interface_name || '-'
  const parts = via.split(' -> ')
  return parts[0] || conn.interface_name || '-'
}

// Get exit point from routing_via (e.g., "DE-FRA-MV-403" from "ovnShield1 -> DE-FRA-MV-403")
function getRoutingExitPoint(conn) {
  const via = formatRoutingVia(conn)
  if (!via) return conn.exit_peer_name || '-'
  const parts = via.split(' -> ')
  return parts[1] || conn.exit_peer_name || '-'
}
</script>

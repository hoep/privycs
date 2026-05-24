<template>
  <div>
    <!-- Stats Cards -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
      <!-- Total Connect Clients -->
      <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Connect Clients</p>
              <p class="mt-3 text-4xl font-bold text-primary-600 dark:text-primary-400 tabular-nums leading-tight">{{ stats.total }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-surface-secondary rounded-lg">
                <DevicePhoneMobileIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">Auto-enrolled devices</p>
        </div>
        <div class="h-1 bg-primary-500"></div>
      </div>

      <!-- Connected -->
      <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Connected</p>
              <p class="mt-3 text-4xl font-bold text-success-600 dark:text-success-400 tabular-nums leading-tight">{{ stats.connected }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-surface-secondary rounded-lg">
                <CheckCircleIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">Active connections</p>
        </div>
        <div class="h-1 bg-success-500"></div>
      </div>

      <!-- Disconnected -->
      <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Disconnected</p>
              <p class="mt-3 text-4xl font-bold text-danger-600 dark:text-danger-400 tabular-nums leading-tight">{{ stats.disconnected }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-surface-secondary rounded-lg">
                <XCircleIcon class="h-7 w-7 text-danger-600 dark:text-danger-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">Offline devices</p>
        </div>
        <div class="h-1 bg-danger-500"></div>
      </div>

      <!-- Enrollment Tokens -->
      <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow cursor-pointer" @click="showTokens = !showTokens">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Enrollment Tokens</p>
              <p class="mt-3 text-4xl font-bold text-secondary-600 dark:text-secondary-400 tabular-nums leading-tight">{{ tokenStats.active }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-surface-secondary rounded-lg">
                <KeyIcon class="h-7 w-7 text-secondary-600 dark:text-secondary-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">{{ tokenStats.total }} total, {{ tokenStats.used }} used</p>
        </div>
        <div class="h-1 bg-secondary-500"></div>
      </div>
    </div>

    <!-- Enrollment Tokens Panel (collapsible) -->
    <transition
      enter-active-class="transition-all duration-200 ease-out"
      enter-from-class="opacity-0 max-h-0"
      enter-to-class="opacity-100 max-h-[2000px]"
      leave-active-class="transition-all duration-150 ease-in"
      leave-from-class="opacity-100 max-h-[2000px]"
      leave-to-class="opacity-0 max-h-0"
    >
      <div v-if="showTokens" class="mb-8 overflow-hidden">
        <div class="card rounded-xl shadow-sm">
          <div class="p-6 border-b border-border">
            <div class="flex items-center justify-between">
              <div>
                <h3 class="text-lg font-semibold text-text">Enrollment Tokens</h3>
                <p class="mt-1 text-sm text-text-secondary">Create tokens for one-command device enrollment</p>
              </div>
              <button
                @click="showCreateTokenModal = true"
                class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500"
              >
                <PlusIcon class="-ml-0.5 h-5 w-5" aria-hidden="true" />
                Create Token
              </button>
            </div>
          </div>

          <!-- Tokens Table -->
          <div v-if="tokens.length > 0" class="overflow-x-auto">
            <table class="min-w-full divide-y divide-border">
              <thead class="bg-surface-secondary">
                <tr>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider cursor-pointer select-none hover:text-text" @click="sortTokensBy('label')">
                    Label
                    <span v-if="tokenSortColumn === 'label'" class="ml-1">{{ tokenSortOrder === 'asc' ? '\u25B2' : '\u25BC' }}</span>
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider cursor-pointer select-none hover:text-text" @click="sortTokensBy('interface_name')">
                    Interface
                    <span v-if="tokenSortColumn === 'interface_name'" class="ml-1">{{ tokenSortOrder === 'asc' ? '\u25B2' : '\u25BC' }}</span>
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider cursor-pointer select-none hover:text-text" @click="sortTokensBy('tunnel_type')">
                    Type
                    <span v-if="tokenSortColumn === 'tunnel_type'" class="ml-1">{{ tokenSortOrder === 'asc' ? '\u25B2' : '\u25BC' }}</span>
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider cursor-pointer select-none hover:text-text" @click="sortTokensBy('uses')">
                    Uses
                    <span v-if="tokenSortColumn === 'uses'" class="ml-1">{{ tokenSortOrder === 'asc' ? '\u25B2' : '\u25BC' }}</span>
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider cursor-pointer select-none hover:text-text" @click="sortTokensBy('status')">
                    Status
                    <span v-if="tokenSortColumn === 'status'" class="ml-1">{{ tokenSortOrder === 'asc' ? '\u25B2' : '\u25BC' }}</span>
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider cursor-pointer select-none hover:text-text" @click="sortTokensBy('expires_at')">
                    Expires
                    <span v-if="tokenSortColumn === 'expires_at'" class="ml-1">{{ tokenSortOrder === 'asc' ? '\u25B2' : '\u25BC' }}</span>
                  </th>
                  <th class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">Actions</th>
                </tr>
              </thead>
              <tbody class="bg-surface divide-y divide-border">
                <tr v-for="token in paginatedTokens" :key="token.id" class="hover:bg-surface-secondary transition-colors">
                  <td class="px-6 py-4">
                    <div class="text-sm font-medium text-text">{{ token.label }}</div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-text">{{ token.interface_name || '-' }}</td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <span class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium"
                      :class="token.tunnel_type === 'full' ? 'bg-primary-100 text-primary-700 dark:bg-primary-900/30 dark:text-primary-400' : 'bg-secondary-100 text-secondary-700 dark:bg-secondary-900/30 dark:text-secondary-400'">
                      {{ token.tunnel_type === 'full' ? 'Full Tunnel' : 'Split Tunnel' }}
                    </span>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-text">
                    {{ token.use_count }} / {{ token.max_uses }}
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <span :class="getTokenStatusBadge(token)" class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset">
                      {{ getTokenStatus(token) }}
                    </span>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary">
                    {{ formatDate(token.expires_at) }}
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium space-x-2">
                    <button
                      v-if="getTokenStatus(token) === 'Active'"
                      @click="openSetupModal(token)"
                      class="inline-flex items-center text-primary-600 hover:text-primary-900 dark:text-primary-400 dark:hover:text-primary-300 transition-colors"
                      title="Setup instructions"
                    >
                      <CommandLineIcon class="h-4 w-4" />
                    </button>
                    <button
                      v-if="getTokenStatus(token) === 'Active'"
                      @click="revokeToken(token)"
                      class="inline-flex items-center text-warning-600 hover:text-warning-900 dark:text-warning-400 dark:hover:text-warning-300 transition-colors"
                      title="Revoke token"
                    >
                      <XMarkIcon class="h-4 w-4" />
                    </button>
                    <AppTooltip text="Delete token permanently">
                    <button
                      @click="deleteToken(token)"
                      class="inline-flex items-center text-error-600 hover:text-error-900 dark:text-error-400 dark:hover:text-error-300 transition-colors"
                     
                    >
                      <TrashIcon class="h-4 w-4" />
                    </button>
                    </AppTooltip>
                  </td>
                </tr>
              </tbody>
            </table>
            <!-- Token Pagination Footer -->
            <div class="px-6 py-4 border-t border-border flex items-center justify-between">
              <p class="text-sm text-text-secondary">
                Showing {{ tokenPaginationStart }} to {{ tokenPaginationEnd }} of {{ sortedTokens.length }} token(s)
              </p>
              <div v-if="tokenTotalPages > 1" class="flex items-center space-x-2">
                <button @click="tokenPage--" :disabled="tokenPage <= 1" class="px-3 py-1 text-sm font-medium rounded-md bg-surface border border-border text-text hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed">Previous</button>
                <button @click="tokenPage++" :disabled="tokenPage >= tokenTotalPages" class="px-3 py-1 text-sm font-medium rounded-md bg-surface border border-border text-text hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed">Next</button>
              </div>
            </div>
          </div>

          <!-- Empty Tokens -->
          <div v-else class="px-6 py-12 text-center">
            <KeyIcon class="mx-auto h-12 w-12 text-text-secondary" />
            <h3 class="mt-2 text-sm font-semibold text-text">No enrollment tokens</h3>
            <p class="mt-1 text-sm text-text-secondary">Create a token to enable one-command enrollment for privycs-connect clients</p>
          </div>
        </div>
      </div>
    </transition>

    <!-- View Toggle and Filter Bar -->
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
      <div class="flex items-center space-x-2 flex-wrap gap-2">
        <!-- View Toggle -->
        <nav class="flex space-x-1" aria-label="View toggle">
          <AppTooltip text="Table View">
          <button
            @click="viewMode = 'table'"
            :class="[
              viewMode === 'table'
                ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
                : 'text-text-secondary hover:text-text',
              'rounded-md px-3 py-2 text-sm font-medium'
            ]"
           
          >
            <TableCellsIcon class="h-5 w-5" />
          </button>
          </AppTooltip>
          <AppTooltip text="Card View">
          <button
            @click="viewMode = 'cards'"
            :class="[
              viewMode === 'cards'
                ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
                : 'text-text-secondary hover:text-text',
              'rounded-md px-3 py-2 text-sm font-medium'
            ]"
           
          >
            <Squares2X2Icon class="h-5 w-5" />
          </button>
          </AppTooltip>
          <AppTooltip text="Geo View">
          <button
            @click="viewMode = 'geo'"
            :class="[
              viewMode === 'geo'
                ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
                : 'text-text-secondary hover:text-text',
              'rounded-md px-3 py-2 text-sm font-medium'
            ]"
           
          >
            <GlobeAltIcon class="h-5 w-5" />
          </button>
          </AppTooltip>
        </nav>

        <!-- Interface Filter -->
        <Menu as="div" class="relative inline-block">
          <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-background px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-secondary">
            {{ filters.interface !== 'all' ? filters.interface : 'All Interfaces' }}
            <ChevronDownIcon class="-mr-1 size-5 text-text-tertiary" aria-hidden="true" />
          </MenuButton>
          <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
            <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right divide-y divide-border rounded-md bg-surface border border-border">
              <div class="py-1">
                <MenuItem v-slot="{ active }">
                  <button @click="filters.interface = 'all'" :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    <GlobeAltIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                    All Interfaces
                  </button>
                </MenuItem>
                <MenuItem v-for="iface in availableInterfaces" :key="iface" v-slot="{ active }">
                  <button @click="filters.interface = iface" :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    <GlobeAltIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                    {{ iface }}
                  </button>
                </MenuItem>
              </div>
            </MenuItems>
          </transition>
        </Menu>

        <!-- Status Filter -->
        <Menu as="div" class="relative inline-block">
          <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-background px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-secondary">
            {{ filters.status !== 'all' ? filters.status.charAt(0).toUpperCase() + filters.status.slice(1) : 'All Status' }}
            <ChevronDownIcon class="-mr-1 size-5 text-text-tertiary" aria-hidden="true" />
          </MenuButton>
          <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
            <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right divide-y divide-border rounded-md bg-surface border border-border">
              <div class="py-1">
                <MenuItem v-slot="{ active }">
                  <button @click="filters.status = 'all'" :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    All Status
                  </button>
                </MenuItem>
                <MenuItem v-slot="{ active }">
                  <button @click="filters.status = 'connected'" :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    Connected
                  </button>
                </MenuItem>
                <MenuItem v-slot="{ active }">
                  <button @click="filters.status = 'disconnected'" :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    Disconnected
                  </button>
                </MenuItem>
              </div>
            </MenuItems>
          </transition>
        </Menu>
      </div>
      <!-- Search -->
      <div class="relative">
        <MagnifyingGlassIcon class="pointer-events-none absolute left-3 top-1/2 h-5 w-5 -translate-y-1/2 text-text-tertiary" />
        <input
          v-model="filters.search"
          type="text"
          placeholder="Search connect clients..."
          class="block w-64 rounded-lg border-0 py-2 pl-10 pr-3 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6 bg-background"
        />
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="mt-8 flex justify-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
    </div>

    <!-- Table View -->
    <div v-else-if="viewMode === 'table' && filteredPeers.length > 0" class="mt-8 pb-12">
      <div class="card rounded-xl shadow-sm">
        <div class="p-6 border-b border-border">
          <div class="flex items-center justify-between">
            <div>
              <h3 class="text-lg font-semibold text-text">Connect Clients</h3>
              <p class="mt-1 text-sm text-text-secondary">{{ sortedPeers.length }} device(s) enrolled</p>
            </div>
            <!-- Pagination Controls -->
            <div v-if="totalPages > 1" class="flex items-center space-x-2">
              <button
                @click="currentPage = Math.max(1, currentPage - 1)"
                :disabled="currentPage === 1"
                class="px-2 py-1 text-sm text-text-secondary hover:text-text disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <ChevronLeftIcon class="h-5 w-5" />
              </button>
              <span class="text-sm text-text-secondary">
                Page {{ currentPage }} of {{ totalPages }}
              </span>
              <button
                @click="currentPage = Math.min(totalPages, currentPage + 1)"
                :disabled="currentPage === totalPages"
                class="px-2 py-1 text-sm text-text-secondary hover:text-text disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <ChevronRightIcon class="h-5 w-5" />
              </button>
            </div>
          </div>
        </div>

        <div class="overflow-x-auto">
          <table class="min-w-full divide-y divide-border">
            <thead class="bg-surface-secondary">
              <tr>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="sortBy('peer_name')" class="group inline-flex">
                    Device Name
                    <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                      <ChevronDownIcon v-if="sortColumn === 'peer_name' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'peer_name' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="sortBy('interface_name')" class="group inline-flex">
                    Interface
                    <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                      <ChevronDownIcon v-if="sortColumn === 'interface_name' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'interface_name' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  IP Address
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  Endpoint
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="sortBy('is_connected')" class="group inline-flex">
                    Status
                    <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                      <ChevronDownIcon v-if="sortColumn === 'is_connected' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'is_connected' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  Expires
                </th>
                <th class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">
                  Actions
                </th>
              </tr>
            </thead>
            <tbody class="bg-surface divide-y divide-border">
              <tr v-for="peer in paginatedPeers" :key="peer.id" class="hover:bg-surface-secondary transition-colors">
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="flex items-center space-x-3">
                    <PeerAvatar :peer-type="peer.peer_type || 'connect_client'" size="md" />
                    <div>
                      <div class="text-sm font-medium text-text">{{ peer.peer_name || 'Unnamed Device' }}</div>
                      <div class="text-xs text-text-secondary font-mono">{{ truncateKey(peer.public_key) }}</div>
                    </div>
                  </div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="text-sm text-text">{{ peer.interface_name }}</div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <code class="text-sm font-mono text-text">{{ extractPeerIP(peer) || '-' }}</code>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <div v-if="peer.endpoint" class="flex items-center space-x-2 cursor-pointer"
                    @mouseenter="showTooltip($event, peer.endpoint)"
                    @mouseleave="hideTooltip"
                  >
                    <FlagIcon
                      v-if="(props.geolocationAvailable || geolocationAvailable) && getGeoData(peer.endpoint)"
                      :country-code="getGeoData(peer.endpoint)?.country_code"
                      :show-tooltip="false"
                      size="lg"
                    />
                    <code class="text-sm font-mono text-text">{{ peer.endpoint }}</code>
                  </div>
                  <div v-else class="text-sm text-text-secondary">N/A</div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="flex items-center gap-2">
                    <span :class="getStatusBadge(peer.is_connected)" class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset">
                      {{ peer.is_connected ? 'Connected' : 'Disconnected' }}
                    </span>
                  </div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm">
                  <span v-if="peer.expires_at" :class="isExpiringSoon(peer.expires_at) ? 'text-warning-600 dark:text-warning-400' : 'text-text-secondary'" :title="new Date(peer.expires_at).toLocaleString()">
                    {{ formatTimeRemaining(peer.expires_at) }}
                  </span>
                  <span v-else class="text-text-tertiary">Permanent</span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium space-x-3">
                  <AppTooltip text="Enrolled via privycs-connect">
                  <span
                    class="inline-flex items-center text-text-tertiary"
                   
                  >
                    <CommandLineIcon class="h-4 w-4" />
                  </span>
                  </AppTooltip>
                  <button
                    v-if="isOverlayClientInterface(peer.interface_id)"
                    @click="$emit('manage-routing', peer)"
                    class="inline-flex items-center text-secondary-600 hover:text-secondary-900 dark:text-secondary-400 dark:hover:text-secondary-300 transition-colors"
                    title="Configure VPN exit routing"
                  >
                    <GlobeAltIcon class="h-4 w-4" />
                  </button>
                  <AppTooltip text="Edit device">
                  <button
                    @click="$emit('edit-peer', peer)"
                    class="inline-flex items-center text-secondary-600 hover:text-secondary-900 dark:text-secondary-400 dark:hover:text-secondary-300 transition-colors"
                   
                  >
                    <PencilIcon class="h-4 w-4" />
                  </button>
                  </AppTooltip>
                  <AppTooltip text="Delete device">
                  <button
                    @click="$emit('delete-peer', peer)"
                    class="inline-flex items-center text-error-600 hover:text-error-900 dark:text-error-400 dark:hover:text-error-300 transition-colors"
                   
                  >
                    <TrashIcon class="h-4 w-4" />
                  </button>
                  </AppTooltip>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Bottom Pagination Info -->
        <div class="px-6 py-4 border-t border-border">
          <div class="text-sm text-text-secondary">
            Showing {{ ((currentPage - 1) * perPage) + 1 }} to {{ Math.min(currentPage * perPage, sortedPeers.length) }} of {{ sortedPeers.length }} device(s)
          </div>
        </div>
      </div>
    </div>

    <!-- Card View -->
    <div v-else-if="viewMode === 'cards' && filteredPeers.length > 0" class="mt-8 pb-12">
      <ul role="list" class="grid grid-cols-1 gap-6 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4">
        <li
          v-for="peer in filteredPeers"
          :key="peer.id"
          class="col-span-1 flex flex-col divide-y divide-border/20 card text-center hover:shadow-md transition-all"
        >
          <div class="flex flex-1 flex-col p-6">
            <div class="mx-auto flex-shrink-0">
              <PeerAvatar :peer-type="peer.peer_type || 'connect_client'" size="xl" />
            </div>
            <h3 class="mt-6 text-sm font-semibold text-text">{{ peer.peer_name || 'Unnamed Device' }}</h3>
            <dl class="mt-1 flex grow flex-col justify-between">
              <dt class="sr-only">Interface</dt>
              <dd class="text-xs text-text-secondary flex items-center justify-center space-x-1">
                <GlobeAltIcon class="h-3 w-3" />
                <span>{{ peer.interface_name }}</span>
              </dd>
              <dt class="sr-only">Public Key</dt>
              <dd class="mt-3 text-xs text-text-secondary font-mono">
                {{ truncateKey(peer.public_key) }}
              </dd>
              <dd class="mt-3 flex justify-center items-center gap-2 flex-wrap">
                <span :class="getStatusBadge(peer.is_connected)" class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset">
                  {{ peer.is_connected ? 'Connected' : 'Disconnected' }}
                </span>
              </dd>
              <dd class="mt-3 text-xs text-text-secondary space-y-1">
                <div class="flex items-center justify-center space-x-1 font-mono">
                  <span>{{ peer.allowed_ips && peer.allowed_ips.length > 0 ? peer.allowed_ips[0] : 'No IPs' }}</span>
                </div>
              </dd>
              <dd class="mt-3 text-xs text-text-secondary">
                <div v-if="peer.endpoint" class="flex items-center justify-center space-x-2 cursor-pointer"
                  @mouseenter="showTooltip($event, peer.endpoint)"
                  @mouseleave="hideTooltip"
                >
                  <FlagIcon
                    v-if="(props.geolocationAvailable || geolocationAvailable) && getGeoData(peer.endpoint)"
                    :country-code="getGeoData(peer.endpoint)?.country_code"
                    :show-tooltip="false"
                    size="md"
                  />
                  <code class="font-mono">{{ peer.endpoint }}</code>
                </div>
                <div v-else class="text-text-secondary">No endpoint</div>
              </dd>
            </dl>
          </div>
          <div>
            <div class="-mt-px flex divide-x divide-border/20">
              <div v-if="isOverlayClientInterface(peer.interface_id)" class="flex w-0 flex-1">
                <AppTooltip text="Configure VPN Exit Routing">
                <button
                  type="button"
                  @click="$emit('manage-routing', peer)"
                  class="relative inline-flex w-0 flex-1 items-center justify-center border border-transparent py-4 text-primary-600 dark:text-primary-400 hover:bg-primary-50 dark:hover:bg-primary-900/20 transition-colors"
                 
                >
                  <GlobeAltIcon class="h-5 w-5" aria-hidden="true" />
                </button>
                </AppTooltip>
              </div>
              <div class="flex w-0 flex-1">
                <AppTooltip text="Edit Device">
                <button
                  type="button"
                  @click="$emit('edit-peer', peer)"
                  class="relative inline-flex w-0 flex-1 items-center justify-center border border-transparent py-4 text-primary-600 dark:text-primary-400 hover:bg-primary-50 dark:hover:bg-primary-900/20 transition-colors"
                 
                >
                  <PencilIcon class="h-5 w-5" aria-hidden="true" />
                </button>
                </AppTooltip>
              </div>
              <div class="-ml-px flex w-0 flex-1">
                <AppTooltip text="Delete Device">
                <button
                  type="button"
                  @click="$emit('delete-peer', peer)"
                  class="relative inline-flex w-0 flex-1 items-center justify-center rounded-br-lg border border-transparent py-4 text-primary-600 dark:text-primary-400 hover:bg-error-50 dark:hover:bg-error-900/20 transition-colors"
                 
                >
                  <TrashIcon class="h-5 w-5" aria-hidden="true" />
                </button>
                </AppTooltip>
              </div>
            </div>
          </div>
        </li>
      </ul>
    </div>

    <!-- Geo View -->
    <div v-else-if="viewMode === 'geo'" class="mt-8 pb-12">
      <PeersGeoGraph
        filter="connect_clients"
        title="Connect Clients"
        subtitle="Geographic distribution of auto-enrolled devices - Click on a device to edit"
        :searchTerm="filters.search"
        @peer-click="(peer) => $emit('edit-peer', peer)"
        @interface-click="() => {}"
      />
    </div>

    <!-- Empty State -->
    <div v-else-if="!loading && filteredPeers.length === 0" class="mt-8 pb-12">
      <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
        <div class="px-4 py-12 text-center bg-surface">
          <DevicePhoneMobileIcon class="mx-auto h-12 w-12 text-text-secondary" />
          <h3 class="mt-2 text-sm font-semibold text-text">No connect clients</h3>
          <p class="mt-1 text-sm text-text-secondary">
            {{ filters.interface !== 'all' || filters.status !== 'all' || filters.search
              ? 'Try adjusting your filters'
              : 'Create an enrollment token and run: sudo privycs-connect enroll <gateway-url> <token>' }}
          </p>
          <div v-if="!filters.search && filters.interface === 'all' && filters.status === 'all'" class="mt-6">
            <button
              @click="showTokens = true; showCreateTokenModal = true"
              class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500"
            >
              <PlusIcon class="-ml-0.5 h-5 w-5" aria-hidden="true" />
              Create Enrollment Token
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Create Token Modal -->
    <TransitionRoot :show="showCreateTokenModal" as="template">
      <Dialog as="div" class="relative z-50" @close="showCreateTokenModal = false">
        <TransitionChild
          enter="ease-out duration-300" enter-from="opacity-0" enter-to="opacity-100"
          leave="ease-in duration-200" leave-from="opacity-100" leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-border/75 dark:bg-surface-secondary/75 transition-opacity" />
        </TransitionChild>
        <div class="fixed inset-0 z-50 overflow-y-auto">
          <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
            <TransitionChild
              enter="ease-out duration-300" enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95" enter-to="opacity-100 translate-y-0 sm:scale-100"
              leave="ease-in duration-200" leave-from="opacity-100 translate-y-0 sm:scale-100" leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            >
              <DialogPanel class="relative transform rounded-lg bg-surface px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
                <DialogTitle as="h3" class="text-lg font-semibold text-text mb-4">Create Enrollment Token</DialogTitle>

                <div class="space-y-4">
                  <!-- Label -->
                  <div>
                    <label class="block text-sm font-medium text-text">Label</label>
                    <input v-model="newToken.label" type="text" placeholder="e.g. Office Laptops"
                      class="mt-1 block w-full rounded-md border-0 py-1.5 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-primary-600 sm:text-sm bg-background" />
                  </div>

                  <!-- Interface (HeadlessUI Listbox) -->
                  <div>
                    <label class="block text-sm font-medium text-text">WireGuard Interface</label>
                    <Listbox v-model="newToken.interface_id" class="mt-1">
                      <div class="relative">
                        <ListboxButton class="inline-flex w-full justify-between gap-x-1.5 rounded-lg bg-surface px-3 py-2 text-sm font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-secondary focus:ring-2 focus:ring-primary-500">
                          <span :class="newToken.interface_id ? '' : 'text-text-tertiary'">
                            {{ selectedInterfaceName }}
                          </span>
                          <ChevronUpDownIcon class="-mr-1 size-5 text-text-tertiary" aria-hidden="true" />
                        </ListboxButton>
                        <transition
                          enter-active-class="transition ease-out duration-100"
                          enter-from-class="transform opacity-0 scale-95"
                          enter-to-class="transform opacity-100 scale-100"
                          leave-active-class="transition ease-in duration-75"
                          leave-from-class="transform opacity-100 scale-100"
                          leave-to-class="transform opacity-0 scale-95"
                        >
                          <ListboxOptions class="absolute z-10 mt-2 w-full rounded-md bg-surface border border-border shadow-lg max-h-60 overflow-auto focus:outline-none">
                            <ListboxOption
                              v-for="iface in allInterfaces"
                              :key="iface.id"
                              :value="iface.id"
                              v-slot="{ active, selected }"
                              as="template"
                            >
                              <li :class="[
                                active ? 'bg-surface-secondary' : '',
                                selected ? 'font-semibold' : '',
                                'flex items-center justify-between px-4 py-2.5 text-sm cursor-pointer text-text'
                              ]">
                                <span>{{ iface.interface_name }}</span>
                                <CheckIcon v-if="selected" class="size-4 text-primary-600" />
                              </li>
                            </ListboxOption>
                          </ListboxOptions>
                        </transition>
                      </div>
                    </Listbox>
                  </div>

                  <!-- Tunnel Type (HeadlessUI RadioGroup) -->
                  <div>
                    <RadioGroup v-model="newToken.tunnel_type">
                      <RadioGroupLabel class="block text-sm font-medium text-text">Tunnel Type</RadioGroupLabel>
                      <div class="mt-2 grid grid-cols-2 gap-3">
                        <RadioGroupOption v-for="opt in tunnelTypeOptions" :key="opt.value" :value="opt.value" v-slot="{ checked, active }" as="template">
                          <div :class="[
                            checked ? 'border-primary-600 ring-2 ring-primary-600' : 'border-border',
                            active ? 'border-primary-600 ring-2 ring-primary-600' : '',
                            'relative flex cursor-pointer rounded-lg border bg-surface px-4 py-3 focus:outline-none'
                          ]">
                            <div class="flex w-full items-center justify-between">
                              <div class="flex items-center">
                                <div class="text-sm">
                                  <p :class="checked ? 'text-text' : 'text-text'" class="font-medium">{{ opt.label }}</p>
                                  <p :class="checked ? 'text-text-secondary' : 'text-text-tertiary'" class="text-xs mt-0.5">{{ opt.description }}</p>
                                </div>
                              </div>
                              <div v-show="checked" class="shrink-0 text-primary-600">
                                <CheckCircleIcon class="size-5" />
                              </div>
                            </div>
                          </div>
                        </RadioGroupOption>
                      </div>
                    </RadioGroup>
                  </div>

                  <!-- Server Networks (split tunnel only) -->
                  <transition
                    enter-active-class="transition ease-out duration-200"
                    enter-from-class="opacity-0 -translate-y-1"
                    enter-to-class="opacity-100 translate-y-0"
                    leave-active-class="transition ease-in duration-150"
                    leave-from-class="opacity-100 translate-y-0"
                    leave-to-class="opacity-0 -translate-y-1"
                  >
                    <div v-if="newToken.tunnel_type === 'split'">
                      <label class="block text-sm font-medium text-text">Server Networks</label>
                      <input v-model="newToken.server_networks" type="text" placeholder="10.0.0.0/8, 192.168.0.0/16"
                        class="mt-1 block w-full rounded-md border-0 py-1.5 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-primary-600 sm:text-sm bg-background" />
                      <p class="mt-1 text-xs text-text-secondary">Comma-separated networks to route through VPN</p>
                    </div>
                  </transition>

                  <!-- Expires & Max Uses (HeadlessUI Listbox) -->
                  <div class="grid grid-cols-2 gap-4">
                    <div>
                      <label class="block text-sm font-medium text-text">Expires In</label>
                      <Listbox v-model="newToken.expires_in_hours" class="mt-1">
                        <div class="relative">
                          <ListboxButton class="inline-flex w-full justify-between gap-x-1.5 rounded-lg bg-surface px-3 py-2 text-sm font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-secondary focus:ring-2 focus:ring-primary-500">
                            <span>{{ selectedExpiryLabel }}</span>
                            <ChevronUpDownIcon class="-mr-1 size-5 text-text-tertiary" aria-hidden="true" />
                          </ListboxButton>
                          <transition
                            enter-active-class="transition ease-out duration-100"
                            enter-from-class="transform opacity-0 scale-95"
                            enter-to-class="transform opacity-100 scale-100"
                            leave-active-class="transition ease-in duration-75"
                            leave-from-class="transform opacity-100 scale-100"
                            leave-to-class="transform opacity-0 scale-95"
                          >
                            <ListboxOptions class="absolute z-10 mt-2 w-full rounded-md bg-surface border border-border shadow-lg max-h-60 overflow-auto focus:outline-none">
                              <ListboxOption
                                v-for="opt in expiryOptions"
                                :key="opt.value"
                                :value="opt.value"
                                v-slot="{ active, selected }"
                                as="template"
                              >
                                <li :class="[
                                  active ? 'bg-surface-secondary' : '',
                                  selected ? 'font-semibold' : '',
                                  'flex items-center justify-between px-4 py-2.5 text-sm cursor-pointer text-text'
                                ]">
                                  <span>{{ opt.label }}</span>
                                  <CheckIcon v-if="selected" class="size-4 text-primary-600" />
                                </li>
                              </ListboxOption>
                            </ListboxOptions>
                          </transition>
                        </div>
                      </Listbox>
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-text">Max Uses</label>
                      <Listbox v-model="newToken.max_uses" class="mt-1">
                        <div class="relative">
                          <ListboxButton class="inline-flex w-full justify-between gap-x-1.5 rounded-lg bg-surface px-3 py-2 text-sm font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-secondary focus:ring-2 focus:ring-primary-500">
                            <span>{{ selectedMaxUsesLabel }}</span>
                            <ChevronUpDownIcon class="-mr-1 size-5 text-text-tertiary" aria-hidden="true" />
                          </ListboxButton>
                          <transition
                            enter-active-class="transition ease-out duration-100"
                            enter-from-class="transform opacity-0 scale-95"
                            enter-to-class="transform opacity-100 scale-100"
                            leave-active-class="transition ease-in duration-75"
                            leave-from-class="transform opacity-100 scale-100"
                            leave-to-class="transform opacity-0 scale-95"
                          >
                            <ListboxOptions class="absolute z-10 mt-2 w-full rounded-md bg-surface border border-border shadow-lg max-h-60 overflow-auto focus:outline-none">
                              <ListboxOption
                                v-for="opt in maxUsesOptions"
                                :key="opt.value"
                                :value="opt.value"
                                v-slot="{ active, selected }"
                                as="template"
                              >
                                <li :class="[
                                  active ? 'bg-surface-secondary' : '',
                                  selected ? 'font-semibold' : '',
                                  'flex items-center justify-between px-4 py-2.5 text-sm cursor-pointer text-text'
                                ]">
                                  <span>{{ opt.label }}</span>
                                  <CheckIcon v-if="selected" class="size-4 text-primary-600" />
                                </li>
                              </ListboxOption>
                            </ListboxOptions>
                          </transition>
                        </div>
                      </Listbox>
                    </div>
                  </div>

                  <!-- DNS Override -->
                  <div>
                    <label class="block text-sm font-medium text-text">DNS Override (optional)</label>
                    <input v-model="newToken.dns_override" type="text" placeholder="Leave empty for default"
                      class="mt-1 block w-full rounded-md border-0 py-1.5 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-primary-600 sm:text-sm bg-background" />
                  </div>
                </div>

                <!-- Created Token Result -->
                <div v-if="createdToken" class="mt-6 rounded-md bg-success-50 dark:bg-success-900/20 p-4 border border-success-200 dark:border-success-800">
                  <div class="flex items-center justify-between">
                    <h4 class="text-sm font-semibold text-success-800 dark:text-success-300">Token Created Successfully</h4>
                    <button
                      @click="openSetupFromCreated()"
                      class="inline-flex items-center gap-x-1.5 rounded-md bg-success-600 px-3 py-1.5 text-xs font-semibold text-white shadow-sm hover:bg-success-500"
                    >
                      <CommandLineIcon class="-ml-0.5 h-4 w-4" />
                      View Setup Instructions
                    </button>
                  </div>
                  <p class="mt-2 text-xs text-success-700 dark:text-success-400">
                    Click "View Setup Instructions" for platform-specific enrollment commands.
                  </p>
                </div>

                <!-- Actions -->
                <div class="mt-6 flex justify-end space-x-3">
                  <button @click="showCreateTokenModal = false; createdToken = null"
                    class="rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-secondary">
                    {{ createdToken ? 'Close' : 'Cancel' }}
                  </button>
                  <button v-if="!createdToken" @click="createToken" :disabled="!newToken.label || !newToken.interface_id"
                    class="rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 disabled:opacity-50 disabled:cursor-not-allowed">
                    Create Token
                  </button>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- Token Setup Instructions Modal -->
    <TransitionRoot :show="showSetupModal" as="template">
      <Dialog as="div" class="relative z-50" @close="showSetupModal = false">
        <TransitionChild
          enter="ease-out duration-300" enter-from="opacity-0" enter-to="opacity-100"
          leave="ease-in duration-200" leave-from="opacity-100" leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-border/75 dark:bg-surface-secondary/75 transition-opacity" />
        </TransitionChild>
        <div class="fixed inset-0 z-50 overflow-y-auto">
          <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
            <TransitionChild
              enter="ease-out duration-300" enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95" enter-to="opacity-100 translate-y-0 sm:scale-100"
              leave="ease-in duration-200" leave-from="opacity-100 translate-y-0 sm:scale-100" leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            >
              <DialogPanel class="relative transform rounded-lg bg-surface px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-2xl sm:p-6">
                <!-- Header -->
                <div class="flex items-start justify-between mb-6">
                  <div class="flex items-center space-x-3">
                    <div class="flex-shrink-0">
                      <div class="w-10 h-10 rounded-lg bg-primary-600 flex items-center justify-center">
                        <CommandLineIcon class="w-6 h-6 text-white" />
                      </div>
                    </div>
                    <div>
                      <DialogTitle class="text-lg font-semibold text-text">
                        Setup Instructions
                      </DialogTitle>
                      <p class="text-sm text-text-secondary mt-1">
                        {{ setupToken?.label }}
                      </p>
                    </div>
                  </div>
                  <button
                    @click="showSetupModal = false"
                    class="rounded-md text-text-tertiary hover:text-text-secondary focus:outline-none"
                  >
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>

                <!-- Platform Tabs -->
                <div class="border-b border-border mb-6">
                  <nav class="flex space-x-6" aria-label="Platform">
                    <button
                      @click="setupPlatform = 'linux'"
                      :class="[
                        setupPlatform === 'linux'
                          ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                          : 'border-transparent text-text-secondary hover:text-text hover:border-border',
                        'whitespace-nowrap border-b-2 py-3 px-1 text-sm font-medium transition-colors'
                      ]"
                    >
                      Linux
                    </button>
                    <button
                      @click="setupPlatform = 'macos'"
                      :class="[
                        setupPlatform === 'macos'
                          ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                          : 'border-transparent text-text-secondary hover:text-text hover:border-border',
                        'whitespace-nowrap border-b-2 py-3 px-1 text-sm font-medium transition-colors'
                      ]"
                    >
                      macOS
                    </button>
                    <button
                      @click="setupPlatform = 'windows'"
                      :class="[
                        setupPlatform === 'windows'
                          ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                          : 'border-transparent text-text-secondary hover:text-text hover:border-border',
                        'whitespace-nowrap border-b-2 py-3 px-1 text-sm font-medium transition-colors'
                      ]"
                    >
                      Windows
                    </button>
                  </nav>
                </div>

                <!-- Linux Instructions -->
                <div v-if="setupPlatform === 'linux'" class="space-y-5">
                  <div>
                    <h4 class="text-sm font-semibold text-text mb-2">Option 1: One-liner install + enroll</h4>
                    <p class="text-xs text-text-secondary mb-2">Downloads and installs privycs-connect, then enrolls this device automatically.</p>
                    <div class="relative group">
                      <pre class="bg-surface-secondary border border-border rounded-lg px-4 py-3 text-xs font-mono text-text overflow-x-auto select-all">sudo curl -fsSL {{ gatewayUrl }}/install.sh | bash -s -- {{ setupToken?.token }}</pre>
                      <AppTooltip text="Copy to clipboard">
                      <button
                        @click="copyToClipboard(`sudo curl -fsSL ${gatewayUrl}/install.sh | bash -s -- ${setupToken?.token}`)"
                        class="absolute top-2 right-2 p-1.5 rounded-md bg-surface border border-border text-text-tertiary hover:text-text opacity-0 group-hover:opacity-100 transition-opacity"
                       
                      >
                        <ClipboardDocumentIcon class="h-4 w-4" />
                      </button>
                      </AppTooltip>
                    </div>
                  </div>

                  <div class="border-t border-border pt-5">
                    <h4 class="text-sm font-semibold text-text mb-2">Option 2: Manual install + enroll</h4>
                    <p class="text-xs text-text-secondary mb-3">If privycs-connect is already installed, run the enroll command directly.</p>
                    <div class="relative group">
                      <pre class="bg-surface-secondary border border-border rounded-lg px-4 py-3 text-xs font-mono text-text overflow-x-auto select-all">sudo privycs-connect enroll {{ gatewayUrl }} {{ setupToken?.token }}</pre>
                      <AppTooltip text="Copy to clipboard">
                      <button
                        @click="copyToClipboard(`sudo privycs-connect enroll ${gatewayUrl} ${setupToken?.token}`)"
                        class="absolute top-2 right-2 p-1.5 rounded-md bg-surface border border-border text-text-tertiary hover:text-text opacity-0 group-hover:opacity-100 transition-opacity"
                       
                      >
                        <ClipboardDocumentIcon class="h-4 w-4" />
                      </button>
                      </AppTooltip>
                    </div>
                  </div>

                  <div class="border-t border-border pt-5">
                    <h4 class="text-sm font-semibold text-text mb-2">Connect</h4>
                    <div class="relative group">
                      <pre class="bg-surface-secondary border border-border rounded-lg px-4 py-3 text-xs font-mono text-text overflow-x-auto select-all">sudo privycs-connect up</pre>
                      <AppTooltip text="Copy to clipboard">
                      <button
                        @click="copyToClipboard('sudo privycs-connect up')"
                        class="absolute top-2 right-2 p-1.5 rounded-md bg-surface border border-border text-text-tertiary hover:text-text opacity-0 group-hover:opacity-100 transition-opacity"
                       
                      >
                        <ClipboardDocumentIcon class="h-4 w-4" />
                      </button>
                      </AppTooltip>
                    </div>
                  </div>
                </div>

                <!-- macOS Instructions -->
                <div v-else-if="setupPlatform === 'macos'" class="space-y-5">
                  <div>
                    <h4 class="text-sm font-semibold text-text mb-2">Option 1: One-liner install + enroll</h4>
                    <p class="text-xs text-text-secondary mb-2">Downloads and installs privycs-connect, then enrolls this device automatically.</p>
                    <div class="relative group">
                      <pre class="bg-surface-secondary border border-border rounded-lg px-4 py-3 text-xs font-mono text-text overflow-x-auto select-all">sudo curl -fsSL {{ gatewayUrl }}/install.sh | bash -s -- {{ setupToken?.token }}</pre>
                      <AppTooltip text="Copy to clipboard">
                      <button
                        @click="copyToClipboard(`sudo curl -fsSL ${gatewayUrl}/install.sh | bash -s -- ${setupToken?.token}`)"
                        class="absolute top-2 right-2 p-1.5 rounded-md bg-surface border border-border text-text-tertiary hover:text-text opacity-0 group-hover:opacity-100 transition-opacity"
                       
                      >
                        <ClipboardDocumentIcon class="h-4 w-4" />
                      </button>
                      </AppTooltip>
                    </div>
                  </div>

                  <div class="border-t border-border pt-5">
                    <h4 class="text-sm font-semibold text-text mb-2">Option 2: Manual install + enroll</h4>
                    <p class="text-xs text-text-secondary mb-3">If privycs-connect is already installed, run the enroll command directly.</p>
                    <div class="relative group">
                      <pre class="bg-surface-secondary border border-border rounded-lg px-4 py-3 text-xs font-mono text-text overflow-x-auto select-all">sudo privycs-connect enroll {{ gatewayUrl }} {{ setupToken?.token }}</pre>
                      <AppTooltip text="Copy to clipboard">
                      <button
                        @click="copyToClipboard(`sudo privycs-connect enroll ${gatewayUrl} ${setupToken?.token}`)"
                        class="absolute top-2 right-2 p-1.5 rounded-md bg-surface border border-border text-text-tertiary hover:text-text opacity-0 group-hover:opacity-100 transition-opacity"
                       
                      >
                        <ClipboardDocumentIcon class="h-4 w-4" />
                      </button>
                      </AppTooltip>
                    </div>
                  </div>

                  <div class="border-t border-border pt-5">
                    <h4 class="text-sm font-semibold text-text mb-2">Connect</h4>
                    <div class="relative group">
                      <pre class="bg-surface-secondary border border-border rounded-lg px-4 py-3 text-xs font-mono text-text overflow-x-auto select-all">sudo privycs-connect up</pre>
                      <AppTooltip text="Copy to clipboard">
                      <button
                        @click="copyToClipboard('sudo privycs-connect up')"
                        class="absolute top-2 right-2 p-1.5 rounded-md bg-surface border border-border text-text-tertiary hover:text-text opacity-0 group-hover:opacity-100 transition-opacity"
                       
                      >
                        <ClipboardDocumentIcon class="h-4 w-4" />
                      </button>
                      </AppTooltip>
                    </div>
                  </div>
                </div>

                <!-- Windows Instructions -->
                <div v-else-if="setupPlatform === 'windows'" class="space-y-5">
                  <div>
                    <h4 class="text-sm font-semibold text-text mb-2">Step 1: Download privycs-connect</h4>
                    <p class="text-xs text-text-secondary mb-2">Download the latest Windows release from the Privycs server.</p>
                    <div class="relative group">
                      <pre class="bg-surface-secondary border border-border rounded-lg px-4 py-3 text-xs font-mono text-text overflow-x-auto select-all">Invoke-WebRequest -Uri "{{ gatewayUrl }}/downloads/privycs-connect-windows-amd64.exe" -OutFile "privycs-connect.exe"</pre>
                      <AppTooltip text="Copy to clipboard">
                      <button
                        @click="copyToClipboard(`Invoke-WebRequest -Uri &quot;${gatewayUrl}/downloads/privycs-connect-windows-amd64.exe&quot; -OutFile &quot;privycs-connect.exe&quot;`)"
                        class="absolute top-2 right-2 p-1.5 rounded-md bg-surface border border-border text-text-tertiary hover:text-text opacity-0 group-hover:opacity-100 transition-opacity"
                       
                      >
                        <ClipboardDocumentIcon class="h-4 w-4" />
                      </button>
                      </AppTooltip>
                    </div>
                  </div>

                  <div class="border-t border-border pt-5">
                    <h4 class="text-sm font-semibold text-text mb-2">Step 2: Enroll (Run as Administrator)</h4>
                    <p class="text-xs text-text-secondary mb-2">Open PowerShell as Administrator and run:</p>
                    <div class="relative group">
                      <pre class="bg-surface-secondary border border-border rounded-lg px-4 py-3 text-xs font-mono text-text overflow-x-auto select-all">.\privycs-connect.exe enroll {{ gatewayUrl }} {{ setupToken?.token }}</pre>
                      <AppTooltip text="Copy to clipboard">
                      <button
                        @click="copyToClipboard(`.\\privycs-connect.exe enroll ${gatewayUrl} ${setupToken?.token}`)"
                        class="absolute top-2 right-2 p-1.5 rounded-md bg-surface border border-border text-text-tertiary hover:text-text opacity-0 group-hover:opacity-100 transition-opacity"
                       
                      >
                        <ClipboardDocumentIcon class="h-4 w-4" />
                      </button>
                      </AppTooltip>
                    </div>
                  </div>

                  <div class="border-t border-border pt-5">
                    <h4 class="text-sm font-semibold text-text mb-2">Step 3: Connect</h4>
                    <div class="relative group">
                      <pre class="bg-surface-secondary border border-border rounded-lg px-4 py-3 text-xs font-mono text-text overflow-x-auto select-all">.\privycs-connect.exe up</pre>
                      <AppTooltip text="Copy to clipboard">
                      <button
                        @click="copyToClipboard('.\\privycs-connect.exe up')"
                        class="absolute top-2 right-2 p-1.5 rounded-md bg-surface border border-border text-text-tertiary hover:text-text opacity-0 group-hover:opacity-100 transition-opacity"
                       
                      >
                        <ClipboardDocumentIcon class="h-4 w-4" />
                      </button>
                      </AppTooltip>
                    </div>
                  </div>

                  <div class="mt-4 rounded-md bg-primary-50 dark:bg-primary-900/20 border border-primary-200 dark:border-primary-800 p-3">
                    <p class="text-xs text-primary-700 dark:text-primary-300">
                      <strong>Note:</strong> WireGuard for Windows must be installed before running privycs-connect. Download from
                      <a href="https://www.wireguard.com/install/" target="_blank" class="underline hover:no-underline">wireguard.com/install</a>.
                    </p>
                  </div>
                </div>

                <!-- Close Button -->
                <div class="mt-6 flex justify-end">
                  <button @click="showSetupModal = false"
                    class="rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-secondary">
                    Close
                  </button>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- Geolocation Tooltip -->
    <GeolocationTooltip
      :geo-data="tooltipGeoData"
      :target-element="tooltipTargetElement"
      :is-visible="tooltipVisible"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { Menu, MenuButton, MenuItem, MenuItems, Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot, Listbox, ListboxButton, ListboxOptions, ListboxOption, RadioGroup, RadioGroupLabel, RadioGroupOption } from '@headlessui/vue'
import {
  DevicePhoneMobileIcon,
  CheckCircleIcon,
  XCircleIcon,
  KeyIcon,
  PlusIcon,
  PencilIcon,
  TrashIcon,
  CommandLineIcon,
  GlobeAltIcon,
  TableCellsIcon,
  Squares2X2Icon,
  MagnifyingGlassIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ClipboardDocumentIcon,
  XMarkIcon,
} from '@heroicons/vue/24/outline'
import { ChevronUpDownIcon, CheckIcon } from '@heroicons/vue/20/solid'
import PeerAvatar from '@/components/peers/PeerAvatar.vue'
import PeersGeoGraph from '@/components/peers/PeersGeoGraph.vue'
import FlagIcon from '@/components/ui/FlagIcon.vue'
import GeolocationTooltip from '@/components/ui/GeolocationTooltip.vue'
import { useGeolocation } from '@/composables/useGeolocation'
import { useToast } from '@/composables/useToast'
import { useDialog } from '@/composables/useDialog'
import { getEnrollmentTokens, createEnrollmentToken, revokeEnrollmentToken, deleteEnrollmentToken } from '@/services/connectEnrollmentApi'
import AppTooltip from '@/components/ui/AppTooltip.vue'

interface Peer {
  id: number
  peer_name: string
  peer_type?: string
  public_key: string
  interface_name: string
  interface_id: number
  allowed_ips: string[]
  endpoint: string | null
  is_connected: boolean
  last_handshake_time: string | null
  transfer_rx?: number
  transfer_tx?: number
}

interface EnrollmentToken {
  id: number
  token?: string
  label: string
  interface_id: number
  interface_name?: string
  peer_type: string
  tunnel_type: string
  server_networks: string
  dns_override: string
  expires_at: string
  max_uses: number
  use_count: number
  is_revoked: boolean
  created_at: string
}

interface InterfaceInfo {
  id: number
  interface_name: string
  interface_role?: string
}

const props = defineProps<{
  peers: Peer[]
  interfaces: InterfaceInfo[]
  loading: boolean
  gatewayUrl: string
  geoDataCache?: Map<string, any>
  geolocationAvailable?: boolean
}>()

const emit = defineEmits(['edit-peer', 'delete-peer', 'manage-routing'])

const { geolocationAvailable, lookupIP, batchLookupIPs, checkGeolocationStatus } = useGeolocation()
const { showToast } = useToast()
const { showConfirm } = useDialog()

// Check if interface is overlay_clients (has VPN exit routing)
const isOverlayClientInterface = (interfaceId: number): boolean => {
  const iface = props.interfaces.find(i => i.id === interfaceId)
  return iface?.interface_role === 'overlay_clients'
}

// Geolocation data cache
const geolocationData = ref<Map<string, any>>(new Map())

// State
const viewMode = ref<'table' | 'cards' | 'geo'>('table')
const showTokens = ref(true)
const showCreateTokenModal = ref(false)
const showSetupModal = ref(false)
const setupToken = ref<EnrollmentToken | null>(null)
const setupPlatform = ref<'linux' | 'macos' | 'windows'>('linux')
const tokens = ref<EnrollmentToken[]>([])
const createdToken = ref<EnrollmentToken | null>(null)

// Filters
const filters = ref({
  interface: 'all',
  status: 'all',
  search: ''
})

// Sorting
const sortColumn = ref<string | null>('peer_name')
const sortOrder = ref<'asc' | 'desc' | null>('asc')

// Pagination
const currentPage = ref(1)
const perPage = ref(20)

// Token pagination & sorting
const tokenPage = ref(1)
const tokenPageSize = 20
const tokenSortColumn = ref<string | null>('label')
const tokenSortOrder = ref<'asc' | 'desc' | null>('asc')

// New token form
const newToken = ref({
  label: '',
  interface_id: 0,
  tunnel_type: 'full',
  server_networks: '',
  dns_override: '',
  expires_in_hours: 24,
  max_uses: 10,
})

// Listbox options for Create Token modal
const tunnelTypeOptions = [
  { value: 'full', label: 'Full Tunnel', description: 'All traffic through VPN' },
  { value: 'split', label: 'Split Tunnel', description: 'Only specified networks' },
]

const expiryOptions = [
  { value: 1, label: '1 hour' },
  { value: 4, label: '4 hours' },
  { value: 12, label: '12 hours' },
  { value: 24, label: '24 hours' },
  { value: 48, label: '2 days' },
  { value: 168, label: '7 days' },
  { value: 720, label: '30 days' },
  { value: 8760, label: '1 year' },
]

const maxUsesOptions = [
  { value: 1, label: '1 use' },
  { value: 3, label: '3 uses' },
  { value: 5, label: '5 uses' },
  { value: 10, label: '10 uses' },
  { value: 25, label: '25 uses' },
  { value: 50, label: '50 uses' },
  { value: 100, label: '100 uses' },
  { value: 10000, label: 'Unlimited' },
]

const selectedInterfaceName = computed(() => {
  const iface = allInterfaces.value.find(i => i.id === newToken.value.interface_id)
  return iface ? iface.interface_name : 'Select interface...'
})

const selectedExpiryLabel = computed(() => {
  const opt = expiryOptions.find(o => o.value === newToken.value.expires_in_hours)
  return opt ? opt.label : `${newToken.value.expires_in_hours} hours`
})

const selectedMaxUsesLabel = computed(() => {
  const opt = maxUsesOptions.find(o => o.value === newToken.value.max_uses)
  return opt ? opt.label : `${newToken.value.max_uses} uses`
})

// Computed: connect client peers only
const connectPeers = computed(() => {
  return props.peers.filter(p => p.peer_type === 'connect_client')
})

// Computed: available interfaces for this tab
const availableInterfaces = computed(() => {
  const names = new Set(connectPeers.value.map(p => p.interface_name))
  return Array.from(names).sort()
})

// Computed: all interfaces (for token creation)
const allInterfaces = computed(() => {
  return props.interfaces.filter(i => (i as any).interface_role !== 'overlay_providers')
})

// Computed: filtered peers
const filteredPeers = computed(() => {
  return connectPeers.value.filter(peer => {
    if (filters.value.interface !== 'all' && peer.interface_name !== filters.value.interface) return false
    if (filters.value.status === 'connected' && !peer.is_connected) return false
    if (filters.value.status === 'disconnected' && peer.is_connected) return false
    if (filters.value.search) {
      const search = filters.value.search.toLowerCase()
      return (
        peer.peer_name?.toLowerCase().includes(search) ||
        peer.public_key.toLowerCase().includes(search) ||
        peer.interface_name.toLowerCase().includes(search) ||
        peer.allowed_ips?.some(ip => ip.toLowerCase().includes(search))
      )
    }
    return true
  })
})

// Computed: sorted peers
const sortedPeers = computed(() => {
  let sorted = [...filteredPeers.value]
  if (sortColumn.value && sortOrder.value) {
    sorted.sort((a: any, b: any) => {
      const aVal = a[sortColumn.value!]
      const bVal = b[sortColumn.value!]
      if (aVal === null || aVal === undefined) return 1
      if (bVal === null || bVal === undefined) return -1
      if (typeof aVal === 'string' && typeof bVal === 'string') {
        return sortOrder.value === 'asc' ? aVal.localeCompare(bVal) : bVal.localeCompare(aVal)
      }
      if (typeof aVal === 'boolean' && typeof bVal === 'boolean') {
        return sortOrder.value === 'asc' ? (aVal === bVal ? 0 : aVal ? -1 : 1) : (aVal === bVal ? 0 : aVal ? 1 : -1)
      }
      return 0
    })
  }
  return sorted
})

// Computed: total pages
const totalPages = computed(() => Math.ceil(sortedPeers.value.length / perPage.value))

// Computed: paginated peers
const paginatedPeers = computed(() => {
  const start = (currentPage.value - 1) * perPage.value
  return sortedPeers.value.slice(start, start + perPage.value)
})

// Computed: stats
const stats = computed(() => {
  const total = connectPeers.value.length
  const connected = connectPeers.value.filter(p => p.is_connected).length
  return { total, connected, disconnected: total - connected }
})

// Computed: token stats
const tokenStats = computed(() => {
  const now = new Date()
  let active = 0, used = 0
  for (const t of tokens.value) {
    if (t.is_revoked) continue
    if (new Date(t.expires_at) < now) continue
    if (t.max_uses > 0 && t.use_count >= t.max_uses) { used++; continue }
    active++
  }
  return { total: tokens.value.length, active, used }
})

// Computed: sorted tokens
const sortedTokens = computed(() => {
  const list = [...tokens.value]
  if (!tokenSortColumn.value || !tokenSortOrder.value) return list
  const col = tokenSortColumn.value
  const dir = tokenSortOrder.value === 'asc' ? 1 : -1
  return list.sort((a: any, b: any) => {
    let va = a[col], vb = b[col]
    if (col === 'status') {
      va = getTokenStatus(a)
      vb = getTokenStatus(b)
    }
    if (col === 'uses') {
      va = a.use_count
      vb = b.use_count
    }
    if (va == null) va = ''
    if (vb == null) vb = ''
    if (typeof va === 'string') va = va.toLowerCase()
    if (typeof vb === 'string') vb = vb.toLowerCase()
    if (va < vb) return -1 * dir
    if (va > vb) return 1 * dir
    return 0
  })
})

// Computed: token total pages
const tokenTotalPages = computed(() => Math.ceil(sortedTokens.value.length / tokenPageSize))

// Computed: paginated tokens
const paginatedTokens = computed(() => {
  const start = (tokenPage.value - 1) * tokenPageSize
  return sortedTokens.value.slice(start, start + tokenPageSize)
})

// Computed: token pagination display values
const tokenPaginationStart = computed(() => sortedTokens.value.length === 0 ? 0 : (tokenPage.value - 1) * tokenPageSize + 1)
const tokenPaginationEnd = computed(() => Math.min(tokenPage.value * tokenPageSize, sortedTokens.value.length))

// Token sort function
const sortTokensBy = (column: string) => {
  if (tokenSortColumn.value === column) {
    if (tokenSortOrder.value === 'asc') tokenSortOrder.value = 'desc'
    else if (tokenSortOrder.value === 'desc') { tokenSortColumn.value = null; tokenSortOrder.value = null }
  } else {
    tokenSortColumn.value = column
    tokenSortOrder.value = 'asc'
  }
  tokenPage.value = 1
}

// Reset page on filter change
watch([() => filters.value.interface, () => filters.value.status, () => filters.value.search], () => {
  currentPage.value = 1
})

// Sort function
const sortBy = (column: string) => {
  if (sortColumn.value === column) {
    if (sortOrder.value === 'asc') sortOrder.value = 'desc'
    else if (sortOrder.value === 'desc') { sortColumn.value = null; sortOrder.value = null }
  } else {
    sortColumn.value = column
    sortOrder.value = 'asc'
  }
}

// Helper functions
const truncateKey = (key: string) => key ? key.substring(0, 8) + '...' + key.substring(key.length - 4) : ''

const extractPeerIP = (peer: Peer) => {
  if (peer.allowed_ips && peer.allowed_ips.length > 0) {
    return peer.allowed_ips[0]
  }
  return null
}

const getStatusBadge = (isConnected: boolean) => {
  return isConnected
    ? 'bg-success-50 text-success-700 ring-success-600/20 dark:bg-success-400/10 dark:text-success-400 dark:ring-success-400/30'
    : 'bg-error-50 text-error-700 ring-error-600/20 dark:bg-error-400/10 dark:text-error-400 dark:ring-error-400/30'
}

const getTokenStatus = (token: EnrollmentToken) => {
  if (token.is_revoked) return 'Revoked'
  if (new Date(token.expires_at) < new Date()) return 'Expired'
  if (token.max_uses > 0 && token.use_count >= token.max_uses) return 'Used'
  return 'Active'
}

const getTokenStatusBadge = (token: EnrollmentToken) => {
  const status = getTokenStatus(token)
  switch (status) {
    case 'Active': return 'bg-success-50 text-success-700 ring-success-600/20 dark:bg-success-400/10 dark:text-success-400 dark:ring-success-400/30'
    case 'Used': return 'bg-primary-50 text-primary-700 ring-primary-600/20 dark:bg-primary-400/10 dark:text-primary-400 dark:ring-primary-400/30'
    case 'Expired': return 'bg-warning-50 text-warning-700 ring-warning-600/20 dark:bg-warning-400/10 dark:text-warning-400 dark:ring-warning-400/30'
    case 'Revoked': return 'bg-error-50 text-error-700 ring-error-600/20 dark:bg-error-400/10 dark:text-error-400 dark:ring-error-400/30'
    default: return 'bg-surface-secondary text-text-secondary ring-border'
  }
}

const formatDate = (dateStr: string) => {
  const d = new Date(dateStr)
  return d.toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric', hour: '2-digit', minute: '2-digit' })
}

const isExpiringSoon = (expiresAt: string): boolean => {
  const remaining = new Date(expiresAt).getTime() - Date.now()
  return remaining > 0 && remaining < 3600000 // Less than 1 hour
}

const formatTimeRemaining = (expiresAt: string): string => {
  const remaining = new Date(expiresAt).getTime() - Date.now()
  if (remaining <= 0) return 'Expired'
  const hours = Math.floor(remaining / 3600000)
  const minutes = Math.floor((remaining % 3600000) / 60000)
  if (hours > 48) return `${Math.floor(hours / 24)}d remaining`
  if (hours > 0) return `${hours}h ${minutes}m remaining`
  return `${minutes}m remaining`
}

// Get geolocation data for an endpoint IP
// Tooltip state
const tooltipVisible = ref(false)
const tooltipGeoData = ref<any>(null)
const tooltipTargetElement = ref<any>(null)

const showTooltip = (event: MouseEvent, endpoint: string | null) => {
  const geoData = getGeoData(endpoint)
  if (!geoData) return
  tooltipGeoData.value = geoData
  tooltipTargetElement.value = event.currentTarget
  tooltipVisible.value = true
}

const hideTooltip = () => {
  tooltipVisible.value = false
  tooltipGeoData.value = null
  tooltipTargetElement.value = null
}

const getGeoData = (endpoint: string | null) => {
  if (!endpoint) return null
  let ip = endpoint
  if (ip.startsWith('[')) {
    const match = ip.match(/^\[([^\]]+)\]/)
    if (match) ip = match[1]
  } else {
    const lastColon = ip.lastIndexOf(':')
    if (lastColon !== -1) ip = ip.substring(0, lastColon)
  }
  // Use parent's geo cache if provided (more reliable - already loaded)
  if (props.geoDataCache) {
    return props.geoDataCache.get(ip) || null
  }
  return geolocationData.value.get(ip) || null
}

// Load geolocation data for peer endpoints
const loadGeoData = async () => {
  if (!geolocationAvailable.value) return
  const endpoints = connectPeers.value
    .filter(p => p.endpoint)
    .map(p => {
      let ip = p.endpoint!
      if (ip.startsWith('[')) {
        const match = ip.match(/^\[([^\]]+)\]/)
        if (match) ip = match[1]
      } else {
        const lastColon = ip.lastIndexOf(':')
        if (lastColon !== -1) ip = ip.substring(0, lastColon)
      }
      return ip
    })
    .filter(ip => ip && !geolocationData.value.has(ip))
  if (endpoints.length > 0) {
    const results = await batchLookupIPs(endpoints)
    if (results) {
      for (const [ip, data] of Object.entries(results)) {
        geolocationData.value.set(ip, data)
      }
    }
  }
}

// Token actions
const loadTokens = async () => {
  try {
    const data = await getEnrollmentTokens()
    tokens.value = data || []
  } catch (e) {
    console.error('Failed to load tokens:', e)
  }
}

const createToken = async () => {
  try {
    const result = await createEnrollmentToken(newToken.value)
    createdToken.value = result
    tokens.value.unshift(result)
    showToast('Enrollment token created', 'success')
    window.dispatchEvent(new CustomEvent('connect-clients-changed'))
  } catch (e: any) {
    showToast(e.message || 'Failed to create token', 'error')
  }
}

const revokeToken = async (token: EnrollmentToken) => {
  const confirmed = await showConfirm({
    title: 'Revoke Enrollment Token',
    message: `Are you sure you want to revoke "${token.label}"? Clients will no longer be able to enroll with this token.`,
    confirmText: 'Revoke',
    cancelText: 'Cancel',
    danger: true
  })
  if (!confirmed) return
  try {
    await revokeEnrollmentToken(token.id)
    token.is_revoked = true
    showToast('Token revoked', 'success')
  } catch (e: any) {
    showToast(e.message || 'Failed to revoke token', 'error')
  }
}

const deleteToken = async (token: EnrollmentToken) => {
  const confirmed = await showConfirm({
    title: 'Delete Enrollment Token',
    message: `Are you sure you want to permanently delete "${token.label}"? This cannot be undone.`,
    confirmText: 'Delete',
    cancelText: 'Cancel',
    danger: true
  })
  if (!confirmed) return
  try {
    await deleteEnrollmentToken(token.id)
    tokens.value = tokens.value.filter(t => t.id !== token.id)
    showToast('Token deleted', 'success')
  } catch (e: any) {
    showToast(e.message || 'Failed to delete token', 'error')
  }
}

const openSetupModal = (token: EnrollmentToken) => {
  setupToken.value = token
  setupPlatform.value = 'linux'
  showSetupModal.value = true
}

const openSetupFromCreated = () => {
  const token = createdToken.value
  showCreateTokenModal.value = false
  createdToken.value = null
  if (token) openSetupModal(token)
}

const copyToClipboard = (text: string) => {
  navigator.clipboard.writeText(text).catch(() => {
    const ta = document.createElement('textarea')
    ta.value = text
    document.body.appendChild(ta)
    ta.select()
    document.execCommand('copy')
    document.body.removeChild(ta)
  })
  showToast('Copied to clipboard', 'success')
}

const copyCommand = (tokenValue: string) => {
  const cmd = `sudo privycs-connect enroll ${props.gatewayUrl} ${tokenValue}`
  navigator.clipboard.writeText(cmd).catch(() => {
    const ta = document.createElement('textarea')
    ta.value = cmd
    document.body.appendChild(ta)
    ta.select()
    document.execCommand('copy')
    document.body.removeChild(ta)
  })
  showToast('Enrollment command copied to clipboard', 'success')
}

const copyEnrollCommand = (token: EnrollmentToken) => {
  const cmd = `sudo privycs-connect enroll ${props.gatewayUrl} ${token.token}`
  navigator.clipboard.writeText(cmd).catch(() => {
    const ta = document.createElement('textarea')
    ta.value = cmd
    document.body.appendChild(ta)
    ta.select()
    document.execCommand('copy')
    document.body.removeChild(ta)
  })
  showToast('Enrollment command copied to clipboard', 'success')
}

const copyInstallCommand = (tokenValue: string) => {
  const cmd = `sudo curl -fsSL ${props.gatewayUrl}/install.sh | bash -s -- ${tokenValue}`
  navigator.clipboard.writeText(cmd).catch(() => {
    const ta = document.createElement('textarea')
    ta.value = cmd
    document.body.appendChild(ta)
    ta.select()
    document.execCommand('copy')
    document.body.removeChild(ta)
  })
  showToast('Install command copied to clipboard', 'success')
}

// Load tokens and geo data on mount
onMounted(async () => {
  loadTokens()
  await checkGeolocationStatus()
  if (connectPeers.value.length > 0) {
    loadGeoData()
  }
})

// Reload geo data when peers arrive or change
watch(() => connectPeers.value.length, async (newLen) => {
  if (newLen > 0) {
    if (!geolocationAvailable.value) {
      await checkGeolocationStatus()
    }
    loadGeoData()
  }
})

// Expose methods for parent component
defineExpose({
  openCreateTokenModal() {
    showTokens.value = true
    showCreateTokenModal.value = true
  }
})
</script>

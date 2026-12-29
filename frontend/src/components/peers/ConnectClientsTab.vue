<template>
  <div>
    <!-- Stats Cards -->
    <div class="if-kpis">
      <!-- Total Connect Clients -->
      <div class="if-kpi">
        <div class="top">
          <span class="l">Connect Clients</span>
          <div class="mk" style="background:rgba(0,205,171,.1)">
            <DevicePhoneMobileIcon style="width:20px;height:20px;color:var(--teal)" />
          </div>
        </div>
        <div class="v">{{ stats.total }}</div>
        <div class="d">Auto-enrolled devices</div>
        <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
      </div>

      <!-- Connected -->
      <div class="if-kpi">
        <div class="top">
          <span class="l">Connected</span>
          <div class="mk" style="background:rgba(34,197,94,.12)">
            <CheckCircleIcon style="width:20px;height:20px;color:var(--ok-fg)" />
          </div>
        </div>
        <div class="v">{{ stats.connected }}</div>
        <div class="d">Active connections</div>
        <div class="accent" style="background:linear-gradient(90deg,var(--ok-fg),transparent)"></div>
      </div>

      <!-- Disconnected -->
      <div class="if-kpi">
        <div class="top">
          <span class="l">Disconnected</span>
          <div class="mk" style="background:rgba(238,66,61,.12)">
            <XCircleIcon style="width:20px;height:20px;color:var(--danger-fg)" />
          </div>
        </div>
        <div class="v">{{ stats.disconnected }}</div>
        <div class="d">Offline devices</div>
        <div class="accent" style="background:linear-gradient(90deg,var(--danger-fg),transparent)"></div>
      </div>

      <!-- Enrollment Tokens -->
      <div class="if-kpi cursor-pointer" @click="showTokens = !showTokens">
        <div class="top">
          <span class="l">Enrollment Tokens</span>
          <div class="mk" style="background:rgba(0,205,171,.1)">
            <KeyIcon style="width:20px;height:20px;color:var(--teal)" />
          </div>
        </div>
        <div class="v">{{ tokenStats.active }}</div>
        <div class="d">{{ tokenStats.total }} total, {{ tokenStats.used }} used</div>
        <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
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
      <div v-if="showTokens" class="overflow-hidden">
        <div class="panel">
          <div class="ph">
            <span class="hl"><span class="gi"><KeyIcon /></span> Enrollment Tokens</span>
            <button @click="showCreateTokenModal = true" class="btn btn-primary btn-sm">
              <PlusIcon class="h-4 w-4" aria-hidden="true" />
              Create Token
            </button>
          </div>

          <!-- Tokens Table -->
          <div v-if="tokens.length > 0" class="overflow-x-auto">
            <table class="tbl">
              <thead>
                <tr>
                  <th class="cursor-pointer select-none" @click="sortTokensBy('label')">
                    Label
                    <span v-if="tokenSortColumn === 'label'" class="ml-1">{{ tokenSortOrder === 'asc' ? '\u25B2' : '\u25BC' }}</span>
                  </th>
                  <th class="cursor-pointer select-none" @click="sortTokensBy('interface_name')">
                    Interface
                    <span v-if="tokenSortColumn === 'interface_name'" class="ml-1">{{ tokenSortOrder === 'asc' ? '\u25B2' : '\u25BC' }}</span>
                  </th>
                  <th class="cursor-pointer select-none" @click="sortTokensBy('tunnel_type')">
                    Type
                    <span v-if="tokenSortColumn === 'tunnel_type'" class="ml-1">{{ tokenSortOrder === 'asc' ? '\u25B2' : '\u25BC' }}</span>
                  </th>
                  <th class="cursor-pointer select-none" @click="sortTokensBy('uses')">
                    Uses
                    <span v-if="tokenSortColumn === 'uses'" class="ml-1">{{ tokenSortOrder === 'asc' ? '\u25B2' : '\u25BC' }}</span>
                  </th>
                  <th class="cursor-pointer select-none" @click="sortTokensBy('status')">
                    Status
                    <span v-if="tokenSortColumn === 'status'" class="ml-1">{{ tokenSortOrder === 'asc' ? '\u25B2' : '\u25BC' }}</span>
                  </th>
                  <th class="cursor-pointer select-none" @click="sortTokensBy('expires_at')">
                    Expires
                    <span v-if="tokenSortColumn === 'expires_at'" class="ml-1">{{ tokenSortOrder === 'asc' ? '\u25B2' : '\u25BC' }}</span>
                  </th>
                  <th style="text-align:right">Actions</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="token in paginatedTokens" :key="token.id">
                  <td>
                    <div style="color:var(--fg);font-weight:600">{{ token.label }}</div>
                    <small v-if="token.token_hint" class="ip">{{ token.token_hint }}</small>
                  </td>
                  <td class="ip">{{ token.interface_name || '-' }}</td>
                  <td>
                    <span class="tagp" :class="token.tunnel_type === 'full' ? 'wg' : 'awg'">
                      {{ token.tunnel_type === 'full' ? 'Full Tunnel' : 'Split Tunnel' }}
                    </span>
                  </td>
                  <td class="ip">
                    {{ token.use_count }} / {{ token.max_uses }}
                  </td>
                  <td>
                    <span class="pill" :class="getTokenPillClass(token)">
                      <span class="pdot"></span>
                      {{ getTokenStatus(token) }}
                    </span>
                  </td>
                  <td class="ip">
                    {{ formatDate(token.expires_at) }}
                  </td>
                  <td>
                    <div class="if-acts">
                      <AppTooltip v-if="getTokenStatus(token) === tr('Active')" text="Revoke token">
                        <button type="button" @click="revokeToken(token)">
                          <XMarkIcon class="h-4 w-4" />
                        </button>
                      </AppTooltip>
                      <AppTooltip text="Delete token permanently">
                        <button type="button" class="del" @click="deleteToken(token)">
                          <TrashIcon class="h-4 w-4" />
                        </button>
                      </AppTooltip>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
            <!-- Token Pagination Footer -->
            <div class="flex items-center justify-between" style="padding:14px 18px;border-top:1px solid var(--line)">
              <p style="font-size:12px;color:var(--fg-3);font-family:var(--mono)">
                Showing {{ tokenPaginationStart }} to {{ tokenPaginationEnd }} of {{ sortedTokens.length }} token(s)
              </p>
              <div v-if="tokenTotalPages > 1" class="flex items-center" style="gap:10px">
                <button @click="tokenPage--" :disabled="tokenPage <= 1" class="btn btn-ghost btn-sm" :class="{ 'opacity-40 cursor-not-allowed': tokenPage <= 1 }">Previous</button>
                <button @click="tokenPage++" :disabled="tokenPage >= tokenTotalPages" class="btn btn-ghost btn-sm" :class="{ 'opacity-40 cursor-not-allowed': tokenPage >= tokenTotalPages }">Next</button>
              </div>
            </div>
          </div>

          <!-- Empty Tokens -->
          <div v-else class="empty">
            <div class="ic"><KeyIcon /></div>
            <h3>No enrollment tokens</h3>
            <p>Create a token to enable one-command enrollment for privycs-connect clients</p>
          </div>
        </div>
      </div>
    </transition>

    <!-- View Toggle and Filter Bar -->
    <div class="if-tools">
      <!-- View Toggle -->
      <div class="if-vtog">
        <AppTooltip text="Table View">
          <button @click="viewMode = 'table'" :class="viewMode === 'table' ? 'on' : ''">
            <TableCellsIcon class="h-5 w-5" />
          </button>
        </AppTooltip>
        <AppTooltip text="Card View">
          <button @click="viewMode = 'cards'" :class="viewMode === 'cards' ? 'on' : ''">
            <Squares2X2Icon class="h-5 w-5" />
          </button>
        </AppTooltip>
        <AppTooltip text="Geo View">
          <button @click="viewMode = 'geo'" :class="viewMode === 'geo' ? 'on' : ''">
            <GlobeAltIcon class="h-5 w-5" />
          </button>
        </AppTooltip>
      </div>

      <!-- Search -->
      <div class="if-search">
        <MagnifyingGlassIcon />
        <input
          v-model="filters.search"
          type="text"
          placeholder="Search connect clients..."
        />
      </div>

      <!-- Interface Filter -->
      <Menu as="div" class="relative inline-block">
        <MenuButton class="if-sel">
          {{ filters.interface !== 'all' ? filters.interface : 'All Interfaces' }}
          <ChevronDownIcon aria-hidden="true" />
        </MenuButton>
        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
          <MenuItems class="absolute left-0 z-10 mt-2 w-56 origin-top-left divide-y divide-border rounded-md bg-surface border border-border shadow-lg">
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
        <MenuButton class="if-sel">
          {{ filters.status !== 'all' ? wordTitle(filters.status) : 'All Status' }}
          <ChevronDownIcon aria-hidden="true" />
        </MenuButton>
        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
          <MenuItems class="absolute left-0 z-10 mt-2 w-56 origin-top-left divide-y divide-border rounded-md bg-surface border border-border shadow-lg">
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

    <!-- Loading State -->
    <div v-if="loading" class="mt-8 flex justify-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
    </div>

    <!-- Table View -->
    <div v-else-if="viewMode === 'table' && filteredPeers.length > 0" class="if-table panel" style="margin:0">
      <div class="ph">
        <span class="hl"><span class="gi"><DevicePhoneMobileIcon /></span> Connect Clients</span>
        <div class="flex items-center" style="gap:12px">
          <span style="font-size:11px;color:var(--fg-4);font-family:var(--mono)">{{ sortedPeers.length }} enrolled</span>
          <!-- Pagination Controls -->
          <div v-if="totalPages > 1" class="flex items-center" style="gap:6px">
            <button
              @click="currentPage = Math.max(1, currentPage - 1)"
              :disabled="currentPage === 1"
              class="if-acts"
              style="background:transparent;border:0;cursor:pointer;color:var(--fg-4)"
              :class="{ 'opacity-40 cursor-not-allowed': currentPage === 1 }"
            >
              <ChevronLeftIcon class="h-5 w-5" />
            </button>
            <span style="font-size:12px;color:var(--fg-3);font-family:var(--mono)">
              {{ currentPage }} / {{ totalPages }}
            </span>
            <button
              @click="currentPage = Math.min(totalPages, currentPage + 1)"
              :disabled="currentPage === totalPages"
              class="if-acts"
              style="background:transparent;border:0;cursor:pointer;color:var(--fg-4)"
              :class="{ 'opacity-40 cursor-not-allowed': currentPage === totalPages }"
            >
              <ChevronRightIcon class="h-5 w-5" />
            </button>
          </div>
        </div>
      </div>

      <div class="overflow-x-auto">
        <table class="tbl">
          <thead>
            <tr>
              <th>
                <button @click="sortBy('peer_name')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                  Device Name
                  <span class="ml-1 flex-none">
                    <ChevronDownIcon v-if="sortColumn === 'peer_name' && sortOrder === 'desc'" class="h-4 w-4" />
                    <ChevronUpIcon v-else-if="sortColumn === 'peer_name' && sortOrder === 'asc'" class="h-4 w-4" />
                    <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th>
                <button @click="sortBy('interface_name')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                  Interface
                  <span class="ml-1 flex-none">
                    <ChevronDownIcon v-if="sortColumn === 'interface_name' && sortOrder === 'desc'" class="h-4 w-4" />
                    <ChevronUpIcon v-else-if="sortColumn === 'interface_name' && sortOrder === 'asc'" class="h-4 w-4" />
                    <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th>IP Address</th>
              <th>Endpoint</th>
              <th>
                <button @click="sortBy('is_connected')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                  Status
                  <span class="ml-1 flex-none">
                    <ChevronDownIcon v-if="sortColumn === 'is_connected' && sortOrder === 'desc'" class="h-4 w-4" />
                    <ChevronUpIcon v-else-if="sortColumn === 'is_connected' && sortOrder === 'asc'" class="h-4 w-4" />
                    <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th>Expires</th>
              <th style="text-align:right">Actions</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="peer in paginatedPeers" :key="peer.id">
              <td>
                <div class="entity">
                  <PeerAvatar :peer-type="peer.peer_type || 'connect_client'" size="md" />
                  <div>
                    <b>{{ peer.peer_name || 'Unnamed Device' }}</b>
                    <div class="host">{{ truncateKey(peer.public_key) }}</div>
                  </div>
                </div>
              </td>
              <td>{{ peer.interface_name }}</td>
              <td class="ip">{{ extractPeerIP(peer) || '-' }}</td>
              <td>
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
                  <code class="ip">{{ peer.endpoint }}</code>
                </div>
                <div v-else class="ip">N/A</div>
              </td>
              <td>
                <span class="pill" :class="peer.is_connected ? 'on' : 'err'">
                  <span class="pdot"></span>
                  {{ peer.is_connected ? 'Connected' : 'Disconnected' }}
                </span>
              </td>
              <td>
                <span v-if="peer.expires_at" class="ip" :style="isExpiringSoon(peer.expires_at) ? 'color:var(--warn-fg)' : ''" :title="showDateTime(peer.expires_at)">
                  {{ formatTimeRemaining(peer.expires_at) }}
                </span>
                <span v-else class="ip" style="color:var(--fg-4)">Permanent</span>
              </td>
              <td>
                <div class="if-acts">
                  <AppTooltip text="Enrolled via privycs-connect">
                    <span class="inline-flex items-center" style="width:28px;height:28px;justify-content:center;color:var(--fg-4)">
                      <CommandLineIcon class="h-4 w-4" />
                    </span>
                  </AppTooltip>
                  <AppTooltip v-if="isOverlayClientInterface(peer.interface_id)" text="Configure VPN exit routing">
                    <button type="button" @click="$emit('manage-routing', peer)">
                      <GlobeAltIcon class="h-4 w-4" />
                    </button>
                  </AppTooltip>
                  <AppTooltip text="Edit device">
                    <button type="button" @click="$emit('edit-peer', peer)">
                      <PencilIcon class="h-4 w-4" />
                    </button>
                  </AppTooltip>
                  <AppTooltip text="Delete device">
                    <button type="button" class="del" @click="$emit('delete-peer', peer)">
                      <TrashIcon class="h-4 w-4" />
                    </button>
                  </AppTooltip>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Bottom Pagination Info -->
      <div class="flex items-center" style="padding:14px 18px;border-top:1px solid var(--line)">
        <p style="font-size:12px;color:var(--fg-3);font-family:var(--mono)">
          Showing {{ ((currentPage - 1) * perPage) + 1 }} to {{ Math.min(currentPage * perPage, sortedPeers.length) }} of {{ sortedPeers.length }} device(s)
        </p>
      </div>
    </div>

    <!-- Card View -->
    <div v-else-if="viewMode === 'cards' && filteredPeers.length > 0">
      <div class="if-cards">
        <div
          v-for="peer in filteredPeers"
          :key="peer.id"
          class="if-card"
        >
          <div class="flex flex-1 flex-col w-full items-center">
            <div class="if-ring" style="background:rgba(136,23,26,.14)">
              <PeerAvatar :peer-type="peer.peer_type || 'connect_client'" size="xl" />
            </div>

            <div class="nm">{{ peer.peer_name || 'Unnamed Device' }}</div>

            <div class="agent">
              <ServerIcon class="h-3 w-3" />
              {{ peer.interface_name }}
            </div>

            <span class="ptag" :style="{ color: '#88171A', background: 'rgba(136,23,26,.14)' }">
              WireGuard
            </span>

            <div class="stat">
              <span :class="peer.is_connected ? 'a' : ''">{{ peer.is_connected ? 'Connected' : 'Disconnected' }}</span>
              <span class="c">
                <UsersIcon class="h-3 w-3" />
                {{ peer.allowed_ips && peer.allowed_ips.length > 0 ? peer.allowed_ips.length : 0 }}
              </span>
            </div>

            <div class="agent" style="margin-top:6px">{{ truncateKey(peer.public_key) }}</div>

            <div class="agent" style="margin-top:8px">
              {{ peer.allowed_ips && peer.allowed_ips.length > 0 ? peer.allowed_ips[0] : 'No IPs' }}
            </div>

            <div class="agent" style="margin-top:8px">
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
                <span>{{ peer.endpoint }}</span>
              </div>
              <span v-else>No endpoint</span>
            </div>
          </div>

          <!-- Card Actions -->
          <div class="if-acts" style="margin-top:16px;width:100%;justify-content:center">
            <AppTooltip v-if="isOverlayClientInterface(peer.interface_id)" text="Configure VPN Exit Routing">
              <button type="button" @click="$emit('manage-routing', peer)">
                <GlobeAltIcon class="h-5 w-5" aria-hidden="true" />
              </button>
            </AppTooltip>
            <AppTooltip text="Edit Device">
              <button type="button" @click="$emit('edit-peer', peer)">
                <PencilIcon class="h-5 w-5" aria-hidden="true" />
              </button>
            </AppTooltip>
            <AppTooltip text="Delete Device">
              <button type="button" class="del" @click="$emit('delete-peer', peer)">
                <TrashIcon class="h-5 w-5" aria-hidden="true" />
              </button>
            </AppTooltip>
          </div>
        </div>
      </div>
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
    <div v-else-if="!loading && filteredPeers.length === 0">
      <div class="panel" style="margin:0">
        <div class="empty">
          <div class="ic"><DevicePhoneMobileIcon /></div>
          <h3>No connect clients</h3>
          <p>
            {{ filters.interface !== 'all' || filters.status !== 'all' || filters.search
              ? 'Try adjusting your filters'
              : 'Create an enrollment token and run: sudo privycs-connect enroll <gateway-url> <token>' }}
          </p>
          <div v-if="!filters.search && filters.interface === 'all' && filters.status === 'all'">
            <button
              @click="showTokens = true; showCreateTokenModal = true"
              class="btn btn-primary btn-sm"
            >
              <PlusIcon class="h-4 w-4" aria-hidden="true" />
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
              <DialogPanel class="dlg dlg--md">
                <div class="dlg-head">
                  <span class="gi"><KeyIcon aria-hidden="true" /></span>
                  <div>
                    <span class="k"><span class="br">[</span> CONNECT · ENROLLMENT <span class="br">]</span></span>
                    <DialogTitle as="h2">Create Enrollment Token</DialogTitle>
                    <p class="sub">Generate a one-command enrollment token for privycs-connect clients.</p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="showCreateTokenModal = false">
                    <XMarkIcon class="h-5 w-5" />
                  </button>
                </div>

                <div class="dlg-body">
                <div class="space-y-4">
                  <!-- Label -->
                  <div>
                    <label class="flabel">Label</label>
                    <input v-model="newToken.label" type="text" class="inp" placeholder="e.g. Office Laptops" />
                  </div>

                  <!-- Interface (HeadlessUI Listbox) -->
                  <div>
                    <label class="flabel">WireGuard Interface</label>
                    <Listbox v-model="newToken.interface_id" class="mt-1">
                      <div class="relative">
                        <ListboxButton class="if-sel" style="width:100%;justify-content:space-between">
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
                              v-for="iface in sortedAllInterfaces"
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

                  <!-- Owner: devices enrolled with this token get the user's network grants -->
                  <div>
                    <label class="flabel">User</label>
                    <AppListbox v-model="newToken.user_id" :options="userOptions" placeholder="No user" />
                    <p class="fhint">Devices enrolled with this token belong to this user and get the user's network access. Without a user they reach no internal networks.</p>
                  </div>

                  <!-- Tunnel Type (HeadlessUI RadioGroup) -->
                  <div>
                    <RadioGroup v-model="newToken.tunnel_type">
                      <RadioGroupLabel as="label" class="flabel">Tunnel Type</RadioGroupLabel>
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
                      <label class="flabel">Server Networks <span class="req">*</span></label>
                      <input v-model="newToken.server_networks" type="text" class="inp" placeholder="10.0.0.0/8, 192.168.0.0/16" />
                      <p class="fhint">Comma-separated networks to route through VPN</p>
                    </div>
                  </transition>

                  <!-- Router Mode: this client routes for a downstream LAN -->
                  <div>
                    <label
                      class="relative flex cursor-pointer rounded-lg border bg-surface px-4 py-3 focus:outline-none"
                      :class="newToken.router_mode ? 'border-primary-600 ring-2 ring-primary-600' : 'border-border'"
                    >
                      <input v-model="newToken.router_mode" type="checkbox" class="sr-only" />
                      <div class="flex w-full items-center justify-between">
                        <div class="text-sm">
                          <p class="font-medium text-text">Router mode</p>
                          <p class="text-xs mt-0.5" :class="newToken.router_mode ? 'text-text-secondary' : 'text-text-tertiary'">
                            This client routes for a downstream LAN (reach devices that can't run a client, e.g. a camera behind a Raspberry Pi)
                          </p>
                        </div>
                        <div v-show="newToken.router_mode" class="shrink-0 text-primary-600">
                          <CheckCircleIcon class="size-5" />
                        </div>
                      </div>
                    </label>
                  </div>

                  <!-- Router mode: advertised subnet + NAT option -->
                  <transition
                    enter-active-class="transition ease-out duration-200"
                    enter-from-class="opacity-0 -translate-y-1"
                    enter-to-class="opacity-100 translate-y-0"
                    leave-active-class="transition ease-in duration-150"
                    leave-from-class="opacity-100 translate-y-0"
                    leave-to-class="opacity-0 -translate-y-1"
                  >
                    <div v-if="newToken.router_mode" class="space-y-4">
                      <div>
                        <label class="flabel">Advertised Subnet(s)</label>
                        <input v-model="newToken.advertised_routes" type="text" class="inp" placeholder="192.168.1.0/24, fd00:cafe::/64" />
                        <p class="fhint">LAN subnet(s) behind this client to make reachable over the VPN. IPv4 and IPv6 (comma-separated CIDRs).</p>
                      </div>
                      <div>
                        <label
                          class="relative flex cursor-pointer rounded-lg border bg-surface px-4 py-3 focus:outline-none"
                          :class="newToken.router_nat ? 'border-primary-600 ring-2 ring-primary-600' : 'border-border'"
                        >
                          <input v-model="newToken.router_nat" type="checkbox" class="sr-only" />
                          <div class="flex w-full items-center justify-between">
                            <div class="text-sm">
                              <p class="font-medium text-text">NAT to LAN (masquerade)</p>
                              <p class="text-xs mt-0.5" :class="newToken.router_nat ? 'text-text-secondary' : 'text-text-tertiary'">
                                Off = pure route-only (needs a static return route on the home router). On = the client masquerades so LAN devices answer out-of-the-box.
                              </p>
                            </div>
                            <div v-show="newToken.router_nat" class="shrink-0 text-primary-600">
                              <CheckCircleIcon class="size-5" />
                            </div>
                          </div>
                        </label>
                      </div>
                    </div>
                  </transition>

                  <!-- Expires & Max Uses (HeadlessUI Listbox) -->
                  <div class="grid grid-cols-2 gap-4">
                    <div>
                      <label class="flabel">Expires In</label>
                      <Listbox v-model="newToken.expires_in_hours" class="mt-1">
                        <div class="relative">
                          <ListboxButton class="if-sel" style="width:100%;justify-content:space-between">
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
                      <label class="flabel">Max Uses</label>
                      <Listbox v-model="newToken.max_uses" class="mt-1">
                        <div class="relative">
                          <ListboxButton class="if-sel" style="width:100%;justify-content:space-between">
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
                    <label class="flabel">DNS Override (optional)</label>
                    <input v-model="newToken.dns_override" type="text" class="inp" placeholder="Leave empty for default" />
                  </div>
                </div>

                <!-- Created Token Result -->
                <div v-if="createdToken" class="mt-6 rounded-md bg-success-50 dark:bg-success-900/20 p-4 border border-success-200 dark:border-success-800">
                  <div class="flex items-center justify-between">
                    <h4 class="text-sm font-semibold text-success-800 dark:text-success-300">Token Created Successfully</h4>
                    <button @click="openSetupFromCreated()" class="btn btn-primary btn-sm">
                      <CommandLineIcon class="h-4 w-4" />
                      View Setup Instructions
                    </button>
                  </div>
                  <p class="mt-2 text-xs text-success-700 dark:text-success-400">
                    Click "View Setup Instructions" for platform-specific enrollment commands.
                  </p>
                </div>
                </div>

                <!-- Actions -->
                <div class="dlg-foot dlg-foot--end">
                  <button @click="showCreateTokenModal = false; createdToken = null" class="btn btn-ghost">
                    {{ createdToken ? 'Close' : 'Cancel' }}
                  </button>
                  <button v-if="!createdToken" @click="createToken" :disabled="!canCreateToken"
                    class="btn btn-primary" :class="{ 'btn-disabled': !canCreateToken }">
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
              <DialogPanel class="dlg dlg--lg">
                <!-- Header -->
                <div class="dlg-head">
                  <span class="gi"><CommandLineIcon aria-hidden="true" /></span>
                  <div>
                    <span class="k"><span class="br">[</span> CONNECT · SETUP <span class="br">]</span></span>
                    <DialogTitle as="h2">Setup Instructions</DialogTitle>
                    <p class="sub">{{ setupToken?.label }}</p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="showSetupModal = false">
                    <XMarkIcon class="h-5 w-5" />
                  </button>
                </div>

                <div class="dlg-body">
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
                      <pre class="bg-surface-secondary border border-border rounded-lg px-4 py-3 text-xs font-mono text-text overflow-x-auto select-all">curl -fsSL {{ gatewayUrl }}/install-connect.sh | sudo bash -s -- {{ setupToken?.token }}</pre>
                      <AppTooltip text="Copy to clipboard">
                      <button
                        @click="copyToClipboard(`curl -fsSL ${gatewayUrl}/install-connect.sh | sudo bash -s -- ${setupToken?.token}`)"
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
                      <pre class="bg-surface-secondary border border-border rounded-lg px-4 py-3 text-xs font-mono text-text overflow-x-auto select-all">curl -fsSL {{ gatewayUrl }}/install-connect.sh | sudo bash -s -- {{ setupToken?.token }}</pre>
                      <AppTooltip text="Copy to clipboard">
                      <button
                        @click="copyToClipboard(`curl -fsSL ${gatewayUrl}/install-connect.sh | sudo bash -s -- ${setupToken?.token}`)"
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
                      <pre class="bg-surface-secondary border border-border rounded-lg px-4 py-3 text-xs font-mono text-text overflow-x-auto select-all">Invoke-WebRequest -Uri "{{ gatewayUrl }}/api/v1/connect/download/windows/amd64" -OutFile "privycs-connect.exe"</pre>
                      <AppTooltip text="Copy to clipboard">
                      <button
                        @click="copyToClipboard(`Invoke-WebRequest -Uri &quot;${gatewayUrl}/api/v1/connect/download/windows/amd64&quot; -OutFile &quot;privycs-connect.exe&quot;`)"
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

                </div>

                <!-- Close Button -->
                <div class="dlg-foot dlg-foot--end">
                  <button @click="showSetupModal = false" class="btn btn-ghost">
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
import { tr, wordTitle } from '@/i18n'
import { showDateTime } from '@/utils/dateTime'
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
  ServerIcon,
  UsersIcon,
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
import { apiRequest } from '@/config/api.js'
import AppListbox from '@/components/ui/AppListbox.vue'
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
  token?: string // only in the create response; lists carry token_hint
  token_hint?: string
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
  router_mode?: boolean
  advertised_routes?: string
  router_nat?: boolean
}

interface InterfaceInfo {
  id: number
  interface_name: string
  interface_role?: string
  obfuscation_enabled?: boolean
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
  router_mode: false,
  advertised_routes: '',
  router_nat: false,
  user_id: '',
})

// Users for the token's owner field
const users = ref<Array<{ id: string; email?: string; full_name?: string }>>([])
const userOptions = computed(() => [
  { value: '', label: tr('No user') },
  ...users.value.map((u) => ({
    value: u.id,
    label: u.full_name ? `${u.full_name} (${u.email || u.id})` : (u.email || u.id),
  })),
])
const loadUsers = async () => {
  try {
    const data = await apiRequest('/api/v1/users')
    users.value = data?.users || []
  } catch (e) {
    console.error('Failed to load users:', e)
  }
}

// Listbox options for Create Token modal
const tunnelTypeOptions = [
  { value: 'full', label: tr('Full Tunnel'), description: tr('All traffic through VPN') },
  { value: 'split', label: tr('Split Tunnel'), description: tr('Only specified networks') },
]

const expiryOptions = [
  { value: 1, label: tr('1 hour') },
  { value: 4, label: tr('4 hours') },
  { value: 12, label: tr('12 hours') },
  { value: 24, label: tr('24 hours') },
  { value: 48, label: tr('2 days') },
  { value: 168, label: tr('7 days') },
  { value: 720, label: tr('30 days') },
  { value: 8760, label: tr('1 year') },
]

const maxUsesOptions = [
  { value: 1, label: tr('1 use') },
  { value: 3, label: tr('3 uses') },
  { value: 5, label: tr('5 uses') },
  { value: 10, label: tr('10 uses') },
  { value: 25, label: tr('25 uses') },
  { value: 50, label: tr('50 uses') },
  { value: 100, label: tr('100 uses') },
  { value: 10000, label: tr('Unlimited') },
]

const selectedInterfaceName = computed(() => {
  const iface = allInterfaces.value.find(i => i.id === newToken.value.interface_id)
  return iface ? iface.interface_name : tr('Select interface...')
})

const selectedExpiryLabel = computed(() => {
  const opt = expiryOptions.find(o => o.value === newToken.value.expires_in_hours)
  return opt ? opt.label : tr('{0} hours', [newToken.value.expires_in_hours])
})

const selectedMaxUsesLabel = computed(() => {
  const opt = maxUsesOptions.find(o => o.value === newToken.value.max_uses)
  return opt ? opt.label : tr('{0} uses', [newToken.value.max_uses])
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
  // privycs-connect cannot connect to AmneziaWG interfaces
  return props.interfaces.filter(i => i.interface_role !== 'overlay_providers' && !i.obfuscation_enabled)
})

// Alphabetically sorted interface list for the token-creation Listbox (A->Z, case-insensitive).
const sortedAllInterfaces = computed(() =>
  [...allInterfaces.value].sort((a, b) =>
    String(a.interface_name || '').localeCompare(String(b.interface_name || ''), undefined, { sensitivity: 'base', numeric: true })
  )
)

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
    if (t.use_count > 0) used++
    if (t.is_revoked || new Date(t.expires_at) < now) continue
    if (t.max_uses > 0 && t.use_count >= t.max_uses) continue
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
  if (token.is_revoked) return tr('Revoked')
  if (new Date(token.expires_at) < new Date()) return tr('Expired')
  if (token.max_uses > 0 && token.use_count >= token.max_uses) return tr('Used')
  return tr('Active')
}

const getTokenStatusBadge = (token: EnrollmentToken) => {
  const status = getTokenStatus(token)
  switch (status) {
    case tr('Active'): return 'bg-success-50 text-success-700 ring-success-600/20 dark:bg-success-400/10 dark:text-success-400 dark:ring-success-400/30'
    case tr('Used'): return 'bg-primary-50 text-primary-700 ring-primary-600/20 dark:bg-primary-400/10 dark:text-primary-400 dark:ring-primary-400/30'
    case tr('Expired'): return 'bg-warning-50 text-warning-700 ring-warning-600/20 dark:bg-warning-400/10 dark:text-warning-400 dark:ring-warning-400/30'
    case tr('Revoked'): return 'bg-error-50 text-error-700 ring-error-600/20 dark:bg-error-400/10 dark:text-error-400 dark:ring-error-400/30'
    default: return 'bg-surface-secondary text-text-secondary ring-border'
  }
}

// Console-kit pill modifier for a token's status (.pill on/used/warn/err)
const getTokenPillClass = (token: EnrollmentToken) => {
  const status = getTokenStatus(token)
  switch (status) {
    case tr('Active'): return 'on'
    case tr('Used'): return 'used'
    case tr('Expired'): return 'warn'
    case tr('Revoked'): return 'err'
    default: return 'off'
  }
}

const formatDate = (dateStr: string) => {
  const d = new Date(dateStr)
  return showDateTime(d, { seconds: false })
}

const isExpiringSoon = (expiresAt: string): boolean => {
  const remaining = new Date(expiresAt).getTime() - Date.now()
  return remaining > 0 && remaining < 3600000 // Less than 1 hour
}

const formatTimeRemaining = (expiresAt: string): string => {
  const remaining = new Date(expiresAt).getTime() - Date.now()
  if (remaining <= 0) return tr('Expired')
  const hours = Math.floor(remaining / 3600000)
  const minutes = Math.floor((remaining % 3600000) / 60000)
  if (hours > 48) return tr('{0}d remaining', [Math.floor(hours / 24)])
  if (hours > 0) return tr('{0}h {1}m remaining', [hours, minutes])
  return tr('{0}m remaining', [minutes])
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

const canCreateToken = computed(() =>
  Boolean(newToken.value.label && newToken.value.interface_id &&
    (newToken.value.tunnel_type !== 'split' || newToken.value.server_networks.trim()))
)

const createToken = async () => {
  try {
    const result = await createEnrollmentToken(newToken.value)
    createdToken.value = result
    tokens.value.unshift(result)
    showToast(tr('Enrollment token created'), 'success')
    window.dispatchEvent(new CustomEvent('connect-clients-changed'))
  } catch (e: any) {
    showToast(e.message || tr('Failed to create token'), 'error')
  }
}

const revokeToken = async (token: EnrollmentToken) => {
  const confirmed = await showConfirm({
    title: tr('Revoke Enrollment Token'),
    message: tr('Are you sure you want to revoke "{0}"? Clients will no longer be able to enroll with this token.', [token.label]),
    confirmText: tr('Revoke'),
    cancelText: tr('Cancel'),
    danger: true
  })
  if (!confirmed) return
  try {
    await revokeEnrollmentToken(token.id)
    token.is_revoked = true
    showToast(tr('Token revoked'), 'success')
  } catch (e: any) {
    showToast(e.message || tr('Failed to revoke token'), 'error')
  }
}

const deleteToken = async (token: EnrollmentToken) => {
  const confirmed = await showConfirm({
    title: tr('Delete Enrollment Token'),
    message: tr('Are you sure you want to permanently delete "{0}"? This cannot be undone.', [token.label]),
    confirmText: tr('Delete'),
    cancelText: tr('Cancel'),
    danger: true
  })
  if (!confirmed) return
  try {
    await deleteEnrollmentToken(token.id)
    tokens.value = tokens.value.filter(t => t.id !== token.id)
    showToast(tr('Token deleted'), 'success')
  } catch (e: any) {
    showToast(e.message || tr('Failed to delete token'), 'error')
  }
}

// Setup instructions need the full token, which only the create response
// carries: they are offered right after a token is created.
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
  showToast(tr('Copied to clipboard'), 'success')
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
  showToast(tr('Enrollment command copied to clipboard'), 'success')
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
  showToast(tr('Enrollment command copied to clipboard'), 'success')
}

const copyInstallCommand = (tokenValue: string) => {
  const cmd = `curl -fsSL ${props.gatewayUrl}/install-connect.sh | sudo bash -s -- ${tokenValue}`
  navigator.clipboard.writeText(cmd).catch(() => {
    const ta = document.createElement('textarea')
    ta.value = cmd
    document.body.appendChild(ta)
    ta.select()
    document.execCommand('copy')
    document.body.removeChild(ta)
  })
  showToast(tr('Install command copied to clipboard'), 'success')
}

// Load tokens and geo data on mount
onMounted(async () => {
  loadTokens()
  loadUsers()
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

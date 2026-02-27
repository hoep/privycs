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

    <!-- Legend -->
    <div class="card rounded-xl shadow-sm p-4 mb-8">
      <div class="flex items-center space-x-8">
        <span class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Legend</span>
        <div class="flex items-center space-x-2">
          <svg width="32" height="8"><line x1="0" y1="4" x2="32" y2="4" stroke="rgb(var(--color-success-500))" stroke-width="2.5" /></svg>
          <span class="text-sm text-text-secondary">Allowed</span>
        </div>
        <div class="flex items-center space-x-2">
          <svg width="32" height="8"><line x1="0" y1="4" x2="32" y2="4" stroke="rgb(var(--color-error-500))" stroke-width="2.5" /></svg>
          <span class="text-sm text-text-secondary">Denied</span>
        </div>
        <div class="flex items-center space-x-2">
          <svg width="32" height="8"><line x1="0" y1="4" x2="32" y2="4" stroke="rgb(var(--color-warning-500))" stroke-width="2.5" stroke-dasharray="6 3" /></svg>
          <span class="text-sm text-text-secondary">Restricted / Expiring</span>
        </div>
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

    <!-- Topology Visualization -->
    <div v-else ref="topologyContainerRef" class="card rounded-xl shadow-sm overflow-hidden relative" style="min-height: 400px;" @click="pinnedNode = null">
      <!-- SVG Overlay for connection lines -->
      <svg
        ref="svgOverlayRef"
        class="absolute inset-0 w-full h-full"
        style="z-index: 10; pointer-events: none;"
      >
        <defs>
          <filter id="topo-glow-green" x="-50%" y="-50%" width="200%" height="200%">
            <feGaussianBlur stdDeviation="4" result="blur" />
            <feMerge>
              <feMergeNode in="blur" />
              <feMergeNode in="SourceGraphic" />
            </feMerge>
          </filter>
          <filter id="topo-glow-red" x="-50%" y="-50%" width="200%" height="200%">
            <feGaussianBlur stdDeviation="4" result="blur" />
            <feMerge>
              <feMergeNode in="blur" />
              <feMergeNode in="SourceGraphic" />
            </feMerge>
          </filter>
          <filter id="topo-glow-amber" x="-50%" y="-50%" width="200%" height="200%">
            <feGaussianBlur stdDeviation="4" result="blur" />
            <feMerge>
              <feMergeNode in="blur" />
              <feMergeNode in="SourceGraphic" />
            </feMerge>
          </filter>
        </defs>
        <!-- Connection paths -->
        <g v-for="conn in visibleConnections" :key="conn.id">
          <!-- Invisible wide hit area for hover -->
          <path
            :d="conn.path"
            fill="none"
            stroke="transparent"
            stroke-width="16"
            style="pointer-events: all; cursor: pointer;"
            @mouseenter="onConnectionHover(conn, $event)"
            @mouseleave="onConnectionLeave"
          />
          <!-- Visible path -->
          <path
            :d="conn.path"
            fill="none"
            :stroke="conn.color"
            :stroke-width="hoveredConnection?.id === conn.id ? 3 : (conn._inherited ? 1.2 : 2.5)"
            :stroke-dasharray="conn.dashed ? '8 4' : 'none'"
            :opacity="connectionOpacity(conn)"
            :filter="hoveredConnection?.id === conn.id ? conn.glowFilter : 'none'"
            class="transition-opacity duration-200"
            style="pointer-events: none;"
          />
        </g>
      </svg>

      <!-- Two-column topology grid -->
      <div ref="topologyGridRef" class="grid grid-cols-2 gap-0 p-6 relative" style="z-index: 5;">
        <!-- ═══════════════════════════════════════ -->
        <!-- Left Column: User Groups & Users       -->
        <!-- ═══════════════════════════════════════ -->
        <div class="pr-8 border-r border-border/30">
          <div class="flex items-center space-x-2 mb-6">
            <UsersIcon class="h-5 w-5 text-primary-600 dark:text-primary-400" />
            <h3 class="text-sm font-semibold text-text uppercase tracking-wider">User Groups</h3>
          </div>

          <div class="space-y-1">
            <!-- ── User Group Nodes ── -->
            <template v-for="group in leftNodes" :key="group.id">
              <!-- Group header row -->
              <div
                class="flex items-center justify-between px-3 py-2.5 rounded-lg cursor-pointer transition-all duration-150"
                :class="[
                  activeHighlight && !isNodeRelated(group.nodeId) ? 'opacity-30' : 'opacity-100',
                  pinnedNode === group.nodeId && 'ring-2 ring-primary-500/50',
                  'hover:bg-surface-tertiary'
                ]"
                @click="toggleGroupExpand(group)"
                @mouseenter="onNodeEnter(group.nodeId)"
                @mouseleave="onNodeLeave()"
              >
                <div class="flex items-center space-x-3 min-w-0">
                  <ChevronRightIcon
                    class="h-4 w-4 text-text-tertiary flex-shrink-0 transition-transform duration-200"
                    :class="group.expanded && 'rotate-90'"
                  />
                  <div class="w-8 h-8 bg-primary-100 dark:bg-primary-900/30 rounded-lg flex items-center justify-center flex-shrink-0">
                    <UserGroupIcon class="h-4 w-4 text-primary-600 dark:text-primary-400" />
                  </div>
                  <div class="min-w-0">
                    <p class="text-sm font-medium text-text truncate">{{ group.name }}</p>
                    <p class="text-xs text-text-tertiary">{{ group.memberCount ?? '...' }} members</p>
                  </div>
                </div>
                <!-- Right-side anchor dot -->
                <div
                  :ref="el => setAnchorRef(group.nodeId, el)"
                  class="w-3 h-3 rounded-full border-2 flex-shrink-0 ml-2 transition-colors"
                  :class="getAnchorColorClass(group.nodeId)"
                ></div>
              </div>

              <!-- Expanded group members -->
              <div v-if="group.expanded" class="ml-7 pl-4 border-l-2 border-border/40 space-y-0.5 mb-2">
                <!-- Loading indicator -->
                <div v-if="group.loadingMembers" class="flex items-center space-x-2 px-3 py-2">
                  <div class="animate-spin rounded-full h-3 w-3 border-b-2 border-primary-500"></div>
                  <span class="text-xs text-text-tertiary">Loading members...</span>
                </div>

                <!-- Member (user) nodes -->
                <template v-for="member in (group.members || [])" :key="getUserId(member)">
                  <!-- User row (clickable to expand devices) -->
                  <div
                    class="flex items-center justify-between px-3 py-2 rounded-lg transition-all duration-150 cursor-pointer"
                    :class="[
                      activeHighlight && !isNodeRelated(`user-${getUserId(member)}`) ? 'opacity-30' : 'opacity-100',
                      pinnedNode === `user-${getUserId(member)}` && 'ring-2 ring-primary-500/50',
                      'hover:bg-surface-tertiary'
                    ]"
                    @click.stop="togglePin(`user-${getUserId(member)}`); toggleUserExpand(getUserId(member))"
                    @mouseenter="onNodeEnter(`user-${getUserId(member)}`)"
                    @mouseleave="onNodeLeave()"
                  >
                    <div class="flex items-center space-x-3 min-w-0">
                      <ChevronRightIcon
                        class="h-3.5 w-3.5 text-text-tertiary flex-shrink-0 transition-transform duration-200"
                        :class="expandedUsers[getUserId(member)] && 'rotate-90'"
                      />
                      <div class="w-7 h-7 bg-secondary-100 dark:bg-secondary-900/30 rounded-lg flex items-center justify-center flex-shrink-0">
                        <UserIcon class="h-3.5 w-3.5 text-secondary-600 dark:text-secondary-400" />
                      </div>
                      <div class="min-w-0">
                        <p class="text-sm text-text truncate">{{ member.email || member.name || 'Unknown' }}</p>
                        <p v-if="member.first_name" class="text-xs text-text-tertiary truncate">{{ member.first_name }} {{ member.last_name }}</p>
                      </div>
                    </div>
                    <div
                      :ref="el => setAnchorRef(`user-${getUserId(member)}`, el)"
                      class="w-2.5 h-2.5 rounded-full border-2 flex-shrink-0 ml-2 transition-colors"
                      :class="getAnchorColorClass(`user-${getUserId(member)}`)"
                    ></div>
                  </div>

                  <!-- Expanded devices/peers for this user -->
                  <div v-if="expandedUsers[getUserId(member)]" class="ml-6 pl-3 border-l-2 border-border/30 space-y-0.5 mb-1">
                    <template v-for="peer in getPeersForUser(getUserId(member))" :key="peer.id">
                      <div
                        class="flex items-center justify-between px-3 py-1.5 rounded-lg transition-all duration-150 cursor-pointer"
                        :class="[
                          activeHighlight && !isNodeRelated(`user-${getUserId(member)}`) ? 'opacity-30' : 'opacity-100',
                          pinnedNode === `user-${getUserId(member)}` && 'ring-2 ring-primary-500/50',
                          'hover:bg-surface-tertiary'
                        ]"
                        @click.stop="togglePin(`user-${getUserId(member)}`)"
                        @mouseenter="onNodeEnter(`user-${getUserId(member)}`)"
                        @mouseleave="onNodeLeave()"
                      >
                        <div class="flex items-center space-x-2.5 min-w-0">
                          <div class="w-6 h-6 bg-surface-tertiary rounded-md flex items-center justify-center flex-shrink-0">
                            <DevicePhoneMobileIcon class="h-3 w-3 text-text-tertiary" />
                          </div>
                          <div class="min-w-0">
                            <p class="text-xs text-text truncate">{{ peer.peer_name || 'Unnamed Device' }}</p>
                            <p class="text-xs text-text-tertiary truncate">{{ peer.wg_interface_ip || '' }} {{ peer.interface_name ? '(' + peer.interface_name + ')' : '' }}</p>
                          </div>
                        </div>
                        <div
                          class="w-2 h-2 rounded-full flex-shrink-0 ml-2"
                          :class="peer.is_connected ? 'bg-success-500' : 'bg-border'"
                        ></div>
                      </div>
                    </template>
                    <div v-if="getPeersForUser(getUserId(member)).length === 0" class="px-3 py-1.5">
                      <p class="text-xs text-text-tertiary italic">No devices</p>
                    </div>
                  </div>
                </template>

                <!-- No members -->
                <div v-if="!group.loadingMembers && (!group.members || group.members.length === 0)" class="px-3 py-2">
                  <p class="text-xs text-text-tertiary italic">No members in this group</p>
                </div>
              </div>
            </template>

            <!-- ── Ungrouped users with direct grants ── -->
            <template v-for="user in ungroupedUsers" :key="`direct-${user.id}`">
              <div
                class="flex items-center justify-between px-3 py-2.5 rounded-lg transition-all duration-150 cursor-pointer"
                :class="[
                  activeHighlight && !isNodeRelated(`user-${user.id}`) ? 'opacity-30' : 'opacity-100',
                  pinnedNode === `user-${user.id}` && 'ring-2 ring-primary-500/50',
                  'hover:bg-surface-tertiary'
                ]"
                @click.stop="togglePin(`user-${user.id}`); toggleUserExpand(user.id)"
                @mouseenter="onNodeEnter(`user-${user.id}`)"
                @mouseleave="onNodeLeave()"
              >
                <div class="flex items-center space-x-3 min-w-0">
                  <ChevronRightIcon
                    class="h-4 w-4 text-text-tertiary flex-shrink-0 transition-transform duration-200"
                    :class="expandedUsers[user.id] && 'rotate-90'"
                  />
                  <div class="w-8 h-8 bg-secondary-100 dark:bg-secondary-900/30 rounded-lg flex items-center justify-center flex-shrink-0">
                    <UserIcon class="h-4 w-4 text-secondary-600 dark:text-secondary-400" />
                  </div>
                  <div class="min-w-0">
                    <p class="text-sm font-medium text-text truncate">{{ user.email }}</p>
                    <p class="text-xs text-text-tertiary">Direct grant</p>
                  </div>
                </div>
                <div
                  :ref="el => setAnchorRef(`user-${user.id}`, el)"
                  class="w-3 h-3 rounded-full border-2 flex-shrink-0 ml-2 transition-colors"
                  :class="getAnchorColorClass(`user-${user.id}`)"
                ></div>
              </div>

              <!-- Expanded devices for ungrouped user -->
              <div v-if="expandedUsers[user.id]" class="ml-11 pl-3 border-l-2 border-border/30 space-y-0.5 mb-1">
                <template v-for="peer in getPeersForUser(user.id)" :key="peer.id">
                  <div
                    class="flex items-center justify-between px-3 py-1.5 rounded-lg transition-all duration-150 hover:bg-surface-tertiary cursor-pointer"
                    :class="[
                      activeHighlight && !isNodeRelated(`user-${user.id}`) ? 'opacity-30' : 'opacity-100',
                      pinnedNode === `user-${user.id}` && 'ring-2 ring-primary-500/50'
                    ]"
                    @click.stop="togglePin(`user-${user.id}`)"
                    @mouseenter="onNodeEnter(`user-${user.id}`)"
                    @mouseleave="onNodeLeave()"
                  >
                    <div class="flex items-center space-x-2.5 min-w-0">
                      <div class="w-6 h-6 bg-surface-tertiary rounded-md flex items-center justify-center flex-shrink-0">
                        <DevicePhoneMobileIcon class="h-3 w-3 text-text-tertiary" />
                      </div>
                      <div class="min-w-0">
                        <p class="text-xs text-text truncate">{{ peer.peer_name || 'Unnamed Device' }}</p>
                        <p class="text-xs text-text-tertiary truncate">{{ peer.wg_interface_ip || '' }} {{ peer.interface_name ? '(' + peer.interface_name + ')' : '' }}</p>
                      </div>
                    </div>
                    <div
                      class="w-2 h-2 rounded-full flex-shrink-0 ml-2"
                      :class="peer.is_connected ? 'bg-success-500' : 'bg-border'"
                    ></div>
                  </div>
                </template>
                <div v-if="getPeersForUser(user.id).length === 0" class="px-3 py-1.5">
                  <p class="text-xs text-text-tertiary italic">No devices</p>
                </div>
              </div>
            </template>
          </div>
        </div>

        <!-- ═══════════════════════════════════════ -->
        <!-- Right Column: Network Groups & Networks -->
        <!-- ═══════════════════════════════════════ -->
        <div class="pl-8">
          <div class="flex items-center space-x-2 mb-6">
            <GlobeAltIcon class="h-5 w-5 text-primary-600 dark:text-primary-400" />
            <h3 class="text-sm font-semibold text-text uppercase tracking-wider">Network Groups</h3>
          </div>

          <div class="space-y-1">
            <!-- ── Network Group Nodes ── -->
            <template v-for="group in rightNodes" :key="group.id">
              <!-- Network group header row -->
              <div
                class="flex items-center justify-between px-3 py-2.5 rounded-lg cursor-pointer transition-all duration-150"
                :class="[
                  activeHighlight && !isNodeRelated(group.nodeId) ? 'opacity-30' : 'opacity-100',
                  pinnedNode === group.nodeId && 'ring-2 ring-primary-500/50',
                  'hover:bg-surface-tertiary'
                ]"
                @click="toggleGroupExpand(group)"
                @mouseenter="onNodeEnter(group.nodeId)"
                @mouseleave="onNodeLeave()"
              >
                <!-- Left-side anchor dot -->
                <div
                  :ref="el => setAnchorRef(group.nodeId, el)"
                  class="w-3 h-3 rounded-full border-2 flex-shrink-0 mr-2 transition-colors"
                  :class="getAnchorColorClass(group.nodeId)"
                ></div>
                <div class="flex items-center space-x-3 min-w-0 flex-1">
                  <div class="w-8 h-8 bg-primary-100 dark:bg-primary-900/30 rounded-lg flex items-center justify-center flex-shrink-0">
                    <Square3Stack3DIcon class="h-4 w-4 text-primary-600 dark:text-primary-400" />
                  </div>
                  <div class="min-w-0">
                    <p class="text-sm font-medium text-text truncate">{{ group.name }}</p>
                    <p class="text-xs text-text-tertiary">{{ group.memberCount ?? '...' }} networks</p>
                  </div>
                </div>
                <ChevronRightIcon
                  class="h-4 w-4 text-text-tertiary flex-shrink-0 transition-transform duration-200"
                  :class="group.expanded && 'rotate-90'"
                />
              </div>

              <!-- Expanded network children -->
              <div v-if="group.expanded" class="ml-8 pl-4 border-l-2 border-border/40 space-y-0.5 mb-2">
                <div v-if="group.loadingMembers" class="flex items-center space-x-2 px-3 py-2">
                  <div class="animate-spin rounded-full h-3 w-3 border-b-2 border-primary-500"></div>
                  <span class="text-xs text-text-tertiary">Loading networks...</span>
                </div>

                <template v-for="network in (group.members || [])" :key="network.id">
                  <div
                    class="flex items-center justify-between px-3 py-2 rounded-lg transition-all duration-150 cursor-pointer"
                    :class="[
                      activeHighlight && !isNodeRelated(`network-${network.id}`) ? 'opacity-30' : 'opacity-100',
                      pinnedNode === `network-${network.id}` && 'ring-2 ring-primary-500/50',
                      'hover:bg-surface-tertiary'
                    ]"
                    @click.stop="togglePin(`network-${network.id}`)"
                    @mouseenter="onNodeEnter(`network-${network.id}`)"
                    @mouseleave="onNodeLeave()"
                  >
                    <div
                      :ref="el => setAnchorRef(`network-${network.id}`, el)"
                      class="w-2.5 h-2.5 rounded-full border-2 flex-shrink-0 mr-2 transition-colors"
                      :class="getAnchorColorClass(`network-${network.id}`)"
                    ></div>
                    <div class="flex items-center space-x-3 min-w-0 flex-1">
                      <div class="w-7 h-7 bg-info-100 dark:bg-info-900/30 rounded-lg flex items-center justify-center flex-shrink-0">
                        <GlobeAltIcon class="h-3.5 w-3.5 text-info-600 dark:text-info-400" />
                      </div>
                      <div class="min-w-0">
                        <p class="text-sm text-text truncate">{{ network.network_name || network.name || 'Unnamed' }}</p>
                        <p class="text-xs text-text-tertiary truncate">{{ network.network_cidr || network.cidr || '' }}</p>
                      </div>
                    </div>
                  </div>
                </template>

                <div v-if="!group.loadingMembers && (!group.members || group.members.length === 0)" class="px-3 py-2">
                  <p class="text-xs text-text-tertiary italic">No networks in this group</p>
                </div>
              </div>
            </template>

            <!-- ── Ungrouped networks with direct grants ── -->
            <template v-for="network in ungroupedNetworks" :key="`direct-net-${network.id}`">
              <div
                class="flex items-center justify-between px-3 py-2.5 rounded-lg transition-all duration-150"
                :class="[
                  activeHighlight && !isNodeRelated(`network-${network.id}`) ? 'opacity-30' : 'opacity-100',
                  pinnedNode === `network-${network.id}` && 'ring-2 ring-primary-500/50',
                  'hover:bg-surface-tertiary cursor-pointer'
                ]"
                @click.stop="togglePin(`network-${network.id}`)"
                @mouseenter="onNodeEnter(`network-${network.id}`)"
                @mouseleave="onNodeLeave()"
              >
                <div
                  :ref="el => setAnchorRef(`network-${network.id}`, el)"
                  class="w-3 h-3 rounded-full border-2 flex-shrink-0 mr-2 transition-colors"
                  :class="getAnchorColorClass(`network-${network.id}`)"
                ></div>
                <div class="flex items-center space-x-3 min-w-0 flex-1">
                  <div class="w-8 h-8 bg-info-100 dark:bg-info-900/30 rounded-lg flex items-center justify-center flex-shrink-0">
                    <GlobeAltIcon class="h-4 w-4 text-info-600 dark:text-info-400" />
                  </div>
                  <div class="min-w-0">
                    <p class="text-sm font-medium text-text truncate">{{ network.name || network.network_name }}</p>
                    <p class="text-xs text-text-tertiary">{{ network.cidr || network.network_cidr || 'Direct grant' }}</p>
                  </div>
                </div>
              </div>
            </template>
          </div>
        </div>
      </div>

      <!-- Connection Tooltip -->
      <transition
        enter-active-class="transition-opacity duration-150 ease-out"
        enter-from-class="opacity-0"
        enter-to-class="opacity-100"
        leave-active-class="transition-opacity duration-100 ease-in"
        leave-from-class="opacity-100"
        leave-to-class="opacity-0"
      >
        <div
          v-if="hoveredConnection && tooltipPos"
          class="absolute card rounded-lg shadow-lg border border-border px-4 py-3 text-sm pointer-events-none"
          :style="{ left: tooltipPos.x + 'px', top: tooltipPos.y + 'px', zIndex: 50 }"
        >
          <div class="flex items-center space-x-2 mb-1.5">
            <div class="w-2.5 h-2.5 rounded-full" :style="{ backgroundColor: hoveredConnection.color }"></div>
            <span class="font-semibold text-text">{{ formatAccessType(hoveredConnection.accessType) }}</span>
          </div>
          <div class="text-xs text-text-secondary space-y-0.5">
            <p><span class="text-text-tertiary">From:</span> {{ hoveredConnection.sourceName }}</p>
            <p><span class="text-text-tertiary">To:</span> {{ hoveredConnection.targetName }}</p>
            <p v-if="hoveredConnection.expiresAt">
              <span class="text-text-tertiary">Expires:</span> {{ formatDate(hoveredConnection.expiresAt) }}
            </p>
          </div>
        </div>
      </transition>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, onUnmounted, nextTick, watch } from 'vue'
import {
  ShieldCheckIcon,
  CheckCircleIcon,
  XCircleIcon,
  ExclamationTriangleIcon,
  ChevronRightIcon,
  UsersIcon,
  UserIcon,
  UserGroupIcon,
  GlobeAltIcon,
  MapIcon,
  Square3Stack3DIcon,
  DevicePhoneMobileIcon
} from '@heroicons/vue/24/outline'

// ── Types ──

interface TopoGroup {
  id: string
  nodeId: string
  name: string
  memberCount: number | null
  expanded: boolean
  loadingMembers: boolean
  members: any[]
  side: 'left' | 'right'
}

interface TopoConnection {
  id: string
  sourceNodeId: string
  targetNodeId: string
  sourceName: string
  targetName: string
  accessType: string
  expiresAt: string | null
  color: string
  dashed: boolean
  glowFilter: string
  path: string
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

const leftNodes = ref<TopoGroup[]>([])
const rightNodes = ref<TopoGroup[]>([])

// User device expansion state
const expandedUsers = reactive<Record<string, boolean>>({})

const highlightedNode = ref<string | null>(null)
const pinnedNode = ref<string | null>(null)
const hoveredConnection = ref<TopoConnection | null>(null)
const tooltipPos = ref<{ x: number; y: number } | null>(null)

const topologyContainerRef = ref<HTMLElement | null>(null)
const svgOverlayRef = ref<SVGSVGElement | null>(null)
const topologyGridRef = ref<HTMLElement | null>(null)

const anchorRefs = new Map<string, HTMLElement>()
const pathVersion = ref(0)

let resizeObserver: ResizeObserver | null = null
let intersectionObserver: IntersectionObserver | null = null

// ── Helpers ──

/** Extract actual user_id from a group member record (membership has its own id) */
function getUserId(member: any): string {
  return member.user_id || member.id
}

/** Get peers for a given user_id from the pre-fetched allPeers list */
function getPeersForUser(userId: string): any[] {
  return allPeers.value.filter(p => p.user_id === userId)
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

// ── Connection color logic ──

function getConnectionColor(grant: any): { color: string; dashed: boolean; glowFilter: string } {
  if (grant.access_type === 'deny') {
    return { color: 'rgb(var(--color-error-500))', dashed: false, glowFilter: 'url(#topo-glow-red)' }
  }
  if (grant.access_type === 'restricted') {
    return { color: 'rgb(var(--color-warning-500))', dashed: true, glowFilter: 'url(#topo-glow-amber)' }
  }
  if (grant.expires_at && new Date(grant.expires_at).getTime() < Date.now() + SEVEN_DAYS_MS) {
    return { color: 'rgb(var(--color-warning-500))', dashed: true, glowFilter: 'url(#topo-glow-amber)' }
  }
  return { color: 'rgb(var(--color-success-500))', dashed: false, glowFilter: 'url(#topo-glow-green)' }
}

// ── Node anchor color (matches strongest connection) ──

function getAnchorColorClass(nodeId: string): string {
  const conns = connections.value.filter(c => c.sourceNodeId === nodeId || c.targetNodeId === nodeId)
  if (conns.length === 0) return 'border-border bg-surface'
  const hasDeny = conns.some(c => c.accessType === 'deny')
  if (hasDeny) return 'border-error-500 bg-error-100 dark:bg-error-900/30'
  const hasRestricted = conns.some(c => c.dashed)
  if (hasRestricted) return 'border-warning-500 bg-warning-100 dark:bg-warning-900/30'
  return 'border-success-500 bg-success-100 dark:bg-success-900/30'
}

// ── Build connections from grants (with inherited connections for expanded groups) ──

const connections = computed<TopoConnection[]>(() => {
  const result: TopoConnection[] = []
  const seen = new Set<string>()

  for (let idx = 0; idx < grants.value.length; idx++) {
    const grant = grants.value[idx]
    const { color, dashed, glowFilter } = getConnectionColor(grant)
    const accessType = grant.access_type || 'full'
    const expiresAt = grant.expires_at || null

    // Determine primary source
    let primarySourceId: string
    let primarySourceName: string
    let sourceGroupNode: TopoGroup | undefined
    if (grant.grant_source === 'user_group' && grant.user_group_id) {
      primarySourceId = `ugroup-${grant.user_group_id}`
      primarySourceName = grant.group_name || 'User Group'
      sourceGroupNode = leftNodes.value.find(g => g.id === grant.user_group_id)
    } else if (grant.grant_source === 'all_users') {
      primarySourceId = 'all-users'
      primarySourceName = 'All Users'
    } else {
      primarySourceId = `user-${grant.user_id}`
      primarySourceName = grant.user_email || 'User'
    }

    // Determine primary target
    let primaryTargetId: string
    let primaryTargetName: string
    let targetGroupNode: TopoGroup | undefined
    if (grant.grant_target === 'network_group' && grant.network_group_id) {
      primaryTargetId = `ngroup-${grant.network_group_id}`
      primaryTargetName = grant.network_group || 'Network Group'
      targetGroupNode = rightNodes.value.find(g => g.id === grant.network_group_id)
    } else if (grant.grant_target === 'all_networks') {
      primaryTargetId = 'all-networks'
      primaryTargetName = 'All Networks'
    } else {
      primaryTargetId = `network-${grant.network_id}`
      primaryTargetName = grant.network_name || 'Network'
    }

    // Collect all source node IDs (primary group + expanded members)
    const sources: Array<{ id: string; name: string; isPrimary: boolean }> = [
      { id: primarySourceId, name: primarySourceName, isPrimary: true }
    ]
    if (sourceGroupNode?.expanded && sourceGroupNode.members?.length) {
      for (const member of sourceGroupNode.members) {
        sources.push({
          id: `user-${getUserId(member)}`,
          name: member.email || member.name || 'User',
          isPrimary: false
        })
      }
    }

    // Collect all target node IDs (primary group + expanded members)
    const targets: Array<{ id: string; name: string; isPrimary: boolean }> = [
      { id: primaryTargetId, name: primaryTargetName, isPrimary: true }
    ]
    if (targetGroupNode?.expanded && targetGroupNode.members?.length) {
      for (const network of targetGroupNode.members) {
        targets.push({
          id: `network-${network.id}`,
          name: network.network_name || network.name || 'Network',
          isPrimary: false
        })
      }
    }

    // Generate connections for all source-target combinations
    for (const src of sources) {
      for (const tgt of targets) {
        const key = `${src.id}->${tgt.id}`
        if (seen.has(key)) continue
        seen.add(key)

        const isPrimary = src.isPrimary && tgt.isPrimary

        result.push({
          id: `conn-${grant.id || idx}-${src.id}-${tgt.id}`,
          sourceNodeId: src.id,
          targetNodeId: tgt.id,
          sourceName: src.name,
          targetName: tgt.name,
          accessType,
          expiresAt,
          color,
          dashed,
          glowFilter,
          path: '',
          // Inherited connections are thinner -- used by visibleConnections
          _inherited: !isPrimary
        } as TopoConnection & { _inherited: boolean })
      }
    }
  }

  return result
})

// ── Visible connections = connections with computed SVG paths ──

const visibleConnections = computed(() => {
  // Force dependency on pathVersion so paths recompute
  void pathVersion.value
  return connections.value.map(conn => ({
    ...conn,
    path: computeBezierPath(conn.sourceNodeId, conn.targetNodeId)
  })).filter(conn => conn.path !== '')
})

// ── Ungrouped users/networks (those with direct grants not via groups) ──

const ungroupedUsers = computed(() => {
  return users.value.filter(u => {
    // Must have at least one direct (non-group) grant
    const hasDirectGrant = grants.value.some(g => g.grant_source !== 'user_group' && g.grant_source !== 'all_users' && g.user_id === u.id)
    if (!hasDirectGrant) return false
    // Hide if user is already visible inside an expanded group (use user_id not membership id)
    for (const group of leftNodes.value) {
      if (group.expanded && group.members?.some(m => getUserId(m) === u.id)) return false
    }
    return true
  })
})

const ungroupedNetworks = computed(() => {
  return networks.value.filter(n => {
    const hasDirectGrant = grants.value.some(g => g.grant_target !== 'network_group' && g.grant_target !== 'all_networks' && g.network_id === n.id)
    if (!hasDirectGrant) return false
    for (const group of rightNodes.value) {
      if (group.expanded && group.members?.some(m => m.id === n.id)) return false
    }
    return true
  })
})

// ── SVG path computation ──

function computeBezierPath(sourceId: string, targetId: string): string {
  const sourceEl = anchorRefs.get(sourceId)
  const targetEl = anchorRefs.get(targetId)
  const container = topologyContainerRef.value
  if (!sourceEl || !targetEl || !container) return ''

  const containerRect = container.getBoundingClientRect()
  // If the container is hidden (v-show), all rects are zero -- skip
  if (containerRect.width === 0 && containerRect.height === 0) return ''

  const sourceRect = sourceEl.getBoundingClientRect()
  const targetRect = targetEl.getBoundingClientRect()

  const x1 = sourceRect.left + sourceRect.width / 2 - containerRect.left
  const y1 = sourceRect.top + sourceRect.height / 2 - containerRect.top
  const x2 = targetRect.left + targetRect.width / 2 - containerRect.left
  const y2 = targetRect.top + targetRect.height / 2 - containerRect.top

  // Control point offset: 40% of horizontal distance for smooth S-curves
  const dx = Math.abs(x2 - x1) * 0.4
  const cx1 = x1 + dx
  const cx2 = x2 - dx

  return `M ${x1} ${y1} C ${cx1} ${y1}, ${cx2} ${y2}, ${x2} ${y2}`
}

// ── Interaction helpers ──

/** The active highlight: pinned takes priority, then hover */
const activeHighlight = computed(() => pinnedNode.value || highlightedNode.value)

/** Pin/unpin a node on click */
function togglePin(nodeId: string) {
  pinnedNode.value = pinnedNode.value === nodeId ? null : nodeId
}

/** Hover handlers -- only apply when nothing is pinned */
function onNodeEnter(nodeId: string) {
  if (!pinnedNode.value) highlightedNode.value = nodeId
}
function onNodeLeave() {
  if (!pinnedNode.value) highlightedNode.value = null
}

/** Check if nodeId is related to the active highlight via any connection */
function isNodeRelated(nodeId: string): boolean {
  const hl = activeHighlight.value
  if (!hl) return true
  if (hl === nodeId) return true

  // Direct connection partner
  const isConnected = connections.value.some(c =>
    (c.sourceNodeId === hl && c.targetNodeId === nodeId) ||
    (c.targetNodeId === hl && c.sourceNodeId === nodeId)
  )
  if (isConnected) return true

  // Parent-child: if highlighting a group, also highlight its member nodes
  if (hl.startsWith('ugroup-')) {
    const groupId = hl.replace('ugroup-', '')
    const group = leftNodes.value.find(g => g.id === groupId)
    if (group?.members?.some(m => `user-${getUserId(m)}` === nodeId)) return true
  }
  if (hl.startsWith('ngroup-')) {
    const groupId = hl.replace('ngroup-', '')
    const group = rightNodes.value.find(g => g.id === groupId)
    if (group?.members?.some(m => `network-${m.id}` === nodeId)) return true
  }

  // Child-parent: if highlighting a user, also highlight its parent group
  if (hl.startsWith('user-')) {
    const userId = hl.replace('user-', '')
    for (const group of leftNodes.value) {
      if (group.members?.some(m => getUserId(m) === userId) && nodeId === group.nodeId) return true
    }
  }
  if (hl.startsWith('network-')) {
    const netId = hl.replace('network-', '')
    for (const group of rightNodes.value) {
      if (group.members?.some(m => m.id === netId) && nodeId === group.nodeId) return true
    }
  }

  return false
}

function connectionOpacity(conn: any): number {
  const inherited = conn._inherited
  const hl = activeHighlight.value
  if (!hl) return inherited ? 0.4 : 0.7

  // Direct match: this connection involves the highlighted node
  if (conn.sourceNodeId === hl || conn.targetNodeId === hl) return 1

  // If highlighting a child user, highlight connections from its parent group too
  if (hl.startsWith('user-')) {
    const userId = hl.replace('user-', '')
    for (const group of leftNodes.value) {
      if (group.members?.some(m => getUserId(m) === userId) && conn.sourceNodeId === group.nodeId) return 0.8
    }
  }
  if (hl.startsWith('network-')) {
    const netId = hl.replace('network-', '')
    for (const group of rightNodes.value) {
      if (group.members?.some(m => m.id === netId) && conn.targetNodeId === group.nodeId) return 0.8
    }
  }
  return 0.08
}

function onConnectionHover(conn: TopoConnection, event: MouseEvent) {
  hoveredConnection.value = conn
  const container = topologyContainerRef.value
  if (!container) return
  const rect = container.getBoundingClientRect()
  tooltipPos.value = {
    x: event.clientX - rect.left + 12,
    y: event.clientY - rect.top - 10
  }
}

function onConnectionLeave() {
  hoveredConnection.value = null
  tooltipPos.value = null
}

function setAnchorRef(nodeId: string, el: any) {
  if (el) {
    anchorRefs.set(nodeId, el as HTMLElement)
  }
}

// ── Schedule a path recomputation (debounced via rAF + nextTick) ──

function schedulePathUpdate() {
  nextTick(() => {
    requestAnimationFrame(() => {
      pathVersion.value++
    })
  })
}

// ── Expand/collapse groups ──

async function toggleGroupExpand(group: TopoGroup) {
  group.expanded = !group.expanded

  if (group.expanded && !group.members?.length && !group.loadingMembers) {
    group.loadingMembers = true
    try {
      const { apiRequest, buildApiUrl } = await import('@/config/api')

      if (group.side === 'left') {
        const data = await apiRequest(buildApiUrl(`/api/v1/user-groups/${group.id}/members`))
        group.members = data.members || data.data || []
        group.memberCount = group.members.length
      } else {
        const data = await apiRequest(buildApiUrl(`/api/v1/network-groups/${group.id}/members`))
        group.members = data.members || data.networks || data.data || []
        group.memberCount = group.members.length
      }
    } catch (err) {
      console.error(`Failed to load members for group ${group.id}:`, err)
      group.members = []
    } finally {
      group.loadingMembers = false
    }
  }

  // Recompute paths after DOM updates from expand/collapse
  schedulePathUpdate()
  // Also after CSS transition settles
  setTimeout(() => { pathVersion.value++ }, 350)
}

// ── Expand/collapse user devices ──

function toggleUserExpand(userId: string) {
  expandedUsers[userId] = !expandedUsers[userId]
  schedulePathUpdate()
  setTimeout(() => { pathVersion.value++ }, 350)
}

// ── Format helpers ──

function formatAccessType(type: string): string {
  const map: Record<string, string> = {
    full: 'Full Access',
    deny: 'Deny',
    ssh_only: 'SSH Only',
    web_only: 'Web Only',
    rdp_only: 'RDP Only',
    custom: 'Custom',
    restricted: 'Restricted'
  }
  return map[type] || type
}

function formatDate(dateStr: string): string {
  try {
    return new Date(dateStr).toLocaleDateString(undefined, {
      year: 'numeric', month: 'short', day: 'numeric'
    })
  } catch {
    return dateStr
  }
}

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
    // /api/v1/peers returns a flat array (not wrapped in {data:...})
    allPeers.value = Array.isArray(peersData) ? peersData : (peersData.data || peersData.peers || [])
    rawUserGroups.value = groupsData.data || []
    rawNetworkGroups.value = networkGroupsData.data || []

    // Build left nodes (user groups)
    leftNodes.value = rawUserGroups.value.map(g => ({
      id: g.id,
      nodeId: `ugroup-${g.id}`,
      name: g.group_name || g.name || 'Unnamed Group',
      memberCount: g.member_count ?? null,
      expanded: false,
      loadingMembers: false,
      members: [],
      side: 'left' as const
    }))

    // Build right nodes (network groups)
    rightNodes.value = rawNetworkGroups.value.map(g => ({
      id: g.id,
      nodeId: `ngroup-${g.id}`,
      name: g.group_name || g.name || 'Unnamed Group',
      memberCount: g.member_count ?? null,
      expanded: false,
      loadingMembers: false,
      members: [],
      side: 'right' as const
    }))

    // Recompute paths after initial render
    schedulePathUpdate()
  } catch (err: any) {
    error.value = err.message || 'Failed to load topology data'
  } finally {
    loading.value = false
  }
}

// ── Lifecycle ──

onMounted(async () => {
  await fetchData()

  await nextTick()
  const container = topologyContainerRef.value
  if (container) {
    // ResizeObserver: recompute on layout changes (expand/collapse, window resize)
    resizeObserver = new ResizeObserver(() => {
      pathVersion.value++
    })
    resizeObserver.observe(container)

    // IntersectionObserver: recompute when the tab becomes visible (v-show toggle).
    // ResizeObserver alone is unreliable for display:none -> visible transitions in some browsers.
    intersectionObserver = new IntersectionObserver((entries) => {
      if (entries[0]?.isIntersecting) {
        // Small delay to let the browser finish layout after visibility change
        requestAnimationFrame(() => { pathVersion.value++ })
      }
    }, { threshold: 0.01 })
    intersectionObserver.observe(container)
  }
})

onUnmounted(() => {
  if (resizeObserver) {
    resizeObserver.disconnect()
    resizeObserver = null
  }
  if (intersectionObserver) {
    intersectionObserver.disconnect()
    intersectionObserver = null
  }
  anchorRefs.clear()
})

// Recompute paths when highlight changes (anchor color classes change)
watch(highlightedNode, () => {
  pathVersion.value++
})
</script>

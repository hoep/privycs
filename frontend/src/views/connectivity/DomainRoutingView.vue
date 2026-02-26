<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Connectivity Header with Tabs -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-3">
            <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
              <GlobeAltIcon class="w-6 h-6 text-white" />
            </div>
            <div>
              <h1 class="text-2xl font-semibold text-text">Connectivity</h1>
              <p class="text-sm text-text-secondary">Manage networks, routing templates, and agent assignments</p>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <!-- Agent Selector -->
            <Menu as="div" class="relative inline-block">
              <MenuButton class="inline-flex items-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
                <ServerIcon class="w-4 h-4 text-text-tertiary" />
                {{ selectedAgent ? selectedAgent.hostname : 'Select Agent' }}
                <ChevronDownIcon class="-mr-1 size-5 text-text-tertiary" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right rounded-md bg-surface border border-border shadow-lg">
                  <div class="py-1">
                    <MenuItem v-for="agent in agents" :key="agent.id" v-slot="{ active }">
                      <button @click="selectAgent(agent)" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                        <ServerIcon :class="['w-4 h-4 mr-3 flex-shrink-0', active ? 'text-text-secondary' : 'text-text-tertiary']" />
                        <span class="flex-1">{{ agent.hostname }}</span>
                        <div :class="['w-2 h-2 rounded-full flex-shrink-0', agent.connected ? 'bg-success-500' : 'bg-gray-400']"></div>
                      </button>
                    </MenuItem>
                    <div v-if="agents.length === 0" class="px-4 py-2 text-sm text-text-secondary">No agents found</div>
                  </div>
                </MenuItems>
              </transition>
            </Menu>
          </div>
        </div>

        <!-- Tabs -->
        <div class="mt-6">
          <nav class="flex space-x-8">
            <router-link
              to="/connectivity/networks"
              :class="[
                $route.path === '/connectivity/networks'
                  ? 'text-primary-600 dark:text-primary-400 font-semibold bg-primary-50 dark:bg-primary-900/20'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <GlobeAltIcon class="h-4 w-4" />
              <span>Networks</span>
            </router-link>
            <router-link
              to="/connectivity/network-groups"
              :class="[
                $route.path === '/connectivity/network-groups'
                  ? 'text-primary-600 dark:text-primary-400 font-semibold bg-primary-50 dark:bg-primary-900/20'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <Square3Stack3DIcon class="h-4 w-4" />
              <span>Network Groups</span>
            </router-link>
            <router-link
              to="/connectivity/templates"
              :class="[
                $route.path === '/connectivity/templates'
                  ? 'text-primary-600 dark:text-primary-400 font-semibold bg-primary-50 dark:bg-primary-900/20'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <MapIcon class="h-4 w-4" />
              <span>Route Templates</span>
            </router-link>
            <router-link
              to="/connectivity/groups"
              :class="[
                $route.path === '/connectivity/groups'
                  ? 'text-primary-600 dark:text-primary-400 font-semibold bg-primary-50 dark:bg-primary-900/20'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <ServerIcon class="h-4 w-4" />
              <span>Agent Groups</span>
            </router-link>
            <router-link
              to="/connectivity/assignments"
              :class="[
                $route.path === '/connectivity/assignments'
                  ? 'text-primary-600 dark:text-primary-400 font-semibold bg-primary-50 dark:bg-primary-900/20'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <ArrowsRightLeftIcon class="h-4 w-4" />
              <span>Assignments</span>
            </router-link>
            <router-link
              to="/connectivity/domain-routing"
              :class="[
                $route.path === '/connectivity/domain-routing'
                  ? 'text-primary-600 dark:text-primary-400 font-semibold bg-primary-50 dark:bg-primary-900/20'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <GlobeAltIcon class="h-4 w-4" />
              <span>Domain Routing</span>
            </router-link>
          </nav>
        </div>
      </div>
    </div>

    <!-- Content -->
    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- No Agent Selected -->
      <div v-if="!selectedAgentId" class="text-center py-16">
        <ServerIcon class="mx-auto h-12 w-12 text-text-tertiary" />
        <h3 class="mt-4 text-lg font-medium text-text">Select an Agent</h3>
        <p class="mt-2 text-sm text-text-secondary">Choose an agent from the dropdown above to manage domain routing.</p>
      </div>

      <template v-else>
        <!-- Stats Cards -->
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
          <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Groups</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ groups.length }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <RectangleGroupIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Domain routing groups configured</p>
            </div>
            <div class="h-1 bg-primary-500"></div>
          </div>

          <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Active Groups</p>
                  <p class="mt-3 text-4xl font-bold text-success-600 tabular-nums leading-tight">{{ activeGroups }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                    <CheckCircleIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Currently routing traffic</p>
            </div>
            <div class="h-1 bg-success-500"></div>
          </div>

          <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Domains</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ totalDomains }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-blue-100 dark:bg-blue-900/30 rounded-lg">
                    <GlobeAltIcon class="h-7 w-7 text-blue-600 dark:text-blue-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Domain patterns configured</p>
            </div>
            <div class="h-1 bg-blue-500"></div>
          </div>

          <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Active Exits</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ activeExits }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-violet-100 dark:bg-violet-900/30 rounded-lg">
                    <ArrowsRightLeftIcon class="h-7 w-7 text-violet-600 dark:text-violet-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Unique exit points in use</p>
            </div>
            <div class="h-1 bg-violet-500"></div>
          </div>
        </div>

        <!-- Sub-tabs: Routing Rules / Service Templates -->
        <div class="mb-6">
          <div class="flex items-center justify-between">
            <nav class="-mb-px flex space-x-8" aria-label="Tabs">
              <button @click="activeSubTab = 0"
                :class="[activeSubTab === 0 ? 'border-primary-500 text-primary-600 dark:text-primary-400' : 'border-transparent text-text-secondary hover:border-border hover:text-text', 'whitespace-nowrap border-b-2 py-4 px-1 text-sm font-medium transition-colors']">
                Routing Rules
                <span class="ml-2 rounded-full bg-surface-tertiary px-2 py-0.5 text-xs font-medium text-text-secondary">{{ groups.length }}</span>
              </button>
              <button @click="activeSubTab = 1"
                :class="[activeSubTab === 1 ? 'border-primary-500 text-primary-600 dark:text-primary-400' : 'border-transparent text-text-secondary hover:border-border hover:text-text', 'whitespace-nowrap border-b-2 py-4 px-1 text-sm font-medium transition-colors']">
                Service Templates
                <span class="ml-2 rounded-full bg-surface-tertiary px-2 py-0.5 text-xs font-medium text-text-secondary">{{ templates.length }}</span>
              </button>
            </nav>

            <!-- Action Button -->
            <button v-if="activeSubTab === 0" @click="openCreateRuleModal()" class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white hover:bg-primary-500">
              <PlusIcon class="w-4 h-4" />
              Add Routing Rule
            </button>
            <button v-else @click="openCreateTemplateModal()" class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white hover:bg-primary-500">
              <PlusIcon class="w-4 h-4" />
              Create Template
            </button>
          </div>
        </div>

            <!-- ============================================================ -->
            <!-- Tab A: Routing Rules Table -->
            <!-- ============================================================ -->
            <div v-show="activeSubTab === 0">
              <!-- Loading -->
              <div v-if="loading" class="flex items-center justify-center py-16">
                <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-500"></div>
                <span class="ml-3 text-text-secondary">Loading groups...</span>
              </div>

              <!-- Empty State -->
              <div v-else-if="groups.length === 0" class="text-center py-16">
                <GlobeAltIcon class="mx-auto h-12 w-12 text-text-tertiary" />
                <h3 class="mt-4 text-lg font-medium text-text">No Routing Rules</h3>
                <p class="mt-2 text-sm text-text-secondary max-w-md mx-auto">
                  Add a routing rule to start directing domain traffic through VPN exits or the default gateway.
                </p>
                <button @click="openCreateRuleModal()" class="mt-4 inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white hover:bg-primary-500">
                  <PlusIcon class="w-4 h-4" />
                  Add Routing Rule
                </button>
              </div>

              <!-- Groups Table -->
              <div v-else class="bg-surface rounded-xl shadow-sm border border-border overflow-hidden">
                <table class="w-full table-fixed divide-y divide-border">
                  <colgroup>
                    <col class="w-[20%]" />
                    <col class="w-[16%]" />
                    <col class="w-[14%]" />
                    <col class="w-[25%]" />
                    <col class="w-[10%]" />
                    <col class="w-[15%]" />
                  </colgroup>
                  <thead class="bg-surface-secondary">
                    <tr>
                      <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                        <button @click="sortBy('name')" class="group inline-flex">
                          Service
                          <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                            <ChevronDownIcon v-if="sortColumn === 'name' && sortOrder === 'desc'" class="h-5 w-5" />
                            <ChevronUpIcon v-else-if="sortColumn === 'name' && sortOrder === 'asc'" class="h-5 w-5" />
                            <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                          </span>
                        </button>
                      </th>
                      <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                        <button @click="sortBy('description')" class="group inline-flex">
                          Description
                          <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                            <ChevronDownIcon v-if="sortColumn === 'description' && sortOrder === 'desc'" class="h-5 w-5" />
                            <ChevronUpIcon v-else-if="sortColumn === 'description' && sortOrder === 'asc'" class="h-5 w-5" />
                            <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                          </span>
                        </button>
                      </th>
                      <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Layers</th>
                      <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                        <button @click="sortBy('route')" class="group inline-flex">
                          Route Through
                          <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                            <ChevronDownIcon v-if="sortColumn === 'route' && sortOrder === 'desc'" class="h-5 w-5" />
                            <ChevronUpIcon v-else-if="sortColumn === 'route' && sortOrder === 'asc'" class="h-5 w-5" />
                            <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                          </span>
                        </button>
                      </th>
                      <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                        <button @click="sortBy('status')" class="group inline-flex">
                          Status
                          <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                            <ChevronDownIcon v-if="sortColumn === 'status' && sortOrder === 'desc'" class="h-5 w-5" />
                            <ChevronUpIcon v-else-if="sortColumn === 'status' && sortOrder === 'asc'" class="h-5 w-5" />
                            <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                          </span>
                        </button>
                      </th>
                      <th class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">Actions</th>
                    </tr>
                  </thead>
                  <tbody class="bg-surface divide-y divide-border">
                    <template v-for="group in sortedGroups" :key="group.id">
                      <!-- Main Row -->
                      <tr class="hover:bg-surface-hover transition-colors">
                        <td class="px-6 py-4">
                          <div class="flex items-center space-x-3">
                            <button @click="toggleExpand(group.id)" class="flex-shrink-0">
                              <ChevronRightIcon :class="['w-4 h-4 text-text-tertiary transition-transform', expandedGroups[group.id] ? 'rotate-90' : '']" />
                            </button>
                            <div :class="['w-8 h-8 rounded-lg flex items-center justify-center flex-shrink-0', group.enabled ? 'bg-primary-100 dark:bg-primary-900/30' : 'bg-gray-100 dark:bg-gray-800']">
                              <component :is="getServiceIcon(group)" :class="['w-5 h-5', group.enabled ? 'text-primary-600 dark:text-primary-400' : 'text-gray-400']" />
                            </div>
                            <span class="text-sm font-medium text-text truncate">{{ group.group_name }}</span>
                          </div>
                        </td>
                        <td class="px-6 py-4">
                          <span class="text-sm text-text-secondary truncate block">{{ group.description || '-' }}</span>
                        </td>
                        <td class="px-6 py-4">
                          <div class="flex items-center gap-1 flex-wrap">
                            <span v-if="group.dns_intercept_enabled !== false" class="inline-flex items-center rounded-full bg-blue-50 dark:bg-blue-900/20 px-2 py-0.5 text-xs font-medium text-blue-700 dark:text-blue-300" title="DNS Interception">DNS</span>
                            <span v-if="group.auto_resolve_enabled !== false" class="inline-flex items-center rounded-full bg-green-50 dark:bg-green-900/20 px-2 py-0.5 text-xs font-medium text-green-700 dark:text-green-300" title="Auto DNS Resolution">Resolve</span>
                            <span v-if="group.conntrack_discovery_enabled" class="inline-flex items-center rounded-full bg-amber-50 dark:bg-amber-900/20 px-2 py-0.5 text-xs font-medium text-amber-700 dark:text-amber-300" title="Conntrack Discovery">CT</span>
                          </div>
                        </td>
                        <td class="px-6 py-4">
                          <div class="flex items-center gap-x-2 min-w-0">
                            <ProtocolLogo :protocol="group.exit_protocol" size="sm" :class="protocolLogoColor(group.exit_protocol)" :title="group.exit_protocol" class="flex-shrink-0" />
                            <span class="text-sm text-text font-medium truncate" :title="formatRouteThrough(group)">
                              {{ formatRouteThrough(group) }}
                            </span>
                            <template v-if="resolveExit(group)">
                              <span :class="['inline-block w-1.5 h-1.5 rounded-full flex-shrink-0', resolveExit(group).health_status === 'healthy' ? 'bg-success-500' : resolveExit(group).health_status === 'degraded' ? 'bg-yellow-500' : 'bg-red-500']" :title="resolveExit(group).health_status"></span>
                              <span v-if="resolveExit(group).latency_ms > 0" class="text-xs text-text-tertiary tabular-nums flex-shrink-0">{{ resolveExit(group).latency_ms.toFixed(1) }}ms</span>
                            </template>
                          </div>
                        </td>
                        <td class="px-6 py-4">
                          <Switch
                            :model-value="group.enabled"
                            @update:model-value="toggleGroup(group)"
                            :class="[group.enabled ? 'bg-primary-600' : 'bg-gray-300 dark:bg-gray-600', 'relative inline-flex h-5 w-9 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out']"
                          >
                            <span :class="[group.enabled ? 'translate-x-4' : 'translate-x-0', 'pointer-events-none inline-block h-4 w-4 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out']" />
                          </Switch>
                        </td>
                        <td class="px-6 py-4 text-right">
                          <div class="flex items-center justify-end space-x-1">
                            <button @click="openEditRuleModal(group)" class="p-1.5 rounded-md hover:bg-surface-secondary text-text-tertiary hover:text-text" title="Edit">
                              <PencilIcon class="w-4 h-4" />
                            </button>
                            <button @click="syncGroupToAgent(group.id)" class="p-1.5 rounded-md hover:bg-surface-secondary text-text-tertiary hover:text-text" title="Sync">
                              <ArrowPathIcon class="w-4 h-4" />
                            </button>
                            <button @click="runTestGroup(group)"
                              :disabled="testingGroupId === group.id"
                              class="p-1.5 rounded-md hover:bg-surface-secondary text-text-tertiary hover:text-text"
                              title="Test routing rules">
                              <BeakerIcon v-if="testingGroupId !== group.id" class="w-4 h-4" />
                              <ArrowPathIcon v-else class="w-4 h-4 animate-spin" />
                            </button>
                            <button @click="confirmDeleteGroup(group)" class="p-1.5 rounded-md hover:bg-red-50 dark:hover:bg-red-900/20 text-text-tertiary hover:text-red-600" title="Delete">
                              <TrashIcon class="w-4 h-4" />
                            </button>
                          </div>
                        </td>
                      </tr>

                      <!-- Expanded Row: Domain List -->
                      <tr v-if="expandedGroups[group.id]">
                        <td colspan="6" class="px-6 py-3 bg-surface-secondary/50">
                          <div class="ml-7">
                            <div class="flex flex-wrap gap-1.5 mb-2">
                              <span v-for="rule in (group.rules || [])" :key="rule.id" class="inline-flex items-center gap-x-1 rounded-full bg-background px-2.5 py-1 text-xs font-mono text-text ring-1 ring-inset ring-border group/chip">
                                {{ rule.domain_pattern }}
                                <button @click="removeDomainRule(rule.id)" class="opacity-0 group-hover/chip:opacity-100 -mr-0.5 ml-0.5 text-red-400 hover:text-red-600 transition-opacity">
                                  <XMarkIcon class="w-3 h-3" />
                                </button>
                              </span>
                              <span v-if="(group.rules || []).length === 0" class="text-xs text-text-tertiary">No domains configured</span>
                            </div>
                            <div class="flex items-center space-x-2 mt-2">
                              <input
                                v-model="newDomainInputs[group.id]"
                                @keyup.enter="addDomainToGroup(group.id)"
                                type="text"
                                placeholder="Add domain (e.g., example.com)"
                                class="w-64 rounded-md border border-border bg-background px-2.5 py-1.5 text-xs text-text placeholder-text-tertiary focus:outline-none focus:ring-1 focus:ring-primary-500"
                              />
                              <button @click="addDomainToGroup(group.id)" class="rounded-md bg-primary-600 px-2.5 py-1.5 text-xs font-medium text-white hover:bg-primary-500">
                                Add
                              </button>
                            </div>
                          </div>
                        </td>
                      </tr>
                    </template>
                  </tbody>
                </table>
              </div>
            </div>

            <!-- ============================================================ -->
            <!-- Tab B: Service Templates Table -->
            <!-- ============================================================ -->
            <div v-show="activeSubTab === 1">
              <!-- Loading -->
              <div v-if="templatesLoading" class="flex items-center justify-center py-16">
                <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-500"></div>
                <span class="ml-3 text-text-secondary">Loading templates...</span>
              </div>

              <!-- Empty State -->
              <div v-else-if="templates.length === 0" class="text-center py-16">
                <Square3Stack3DIcon class="mx-auto h-12 w-12 text-text-tertiary" />
                <h3 class="mt-4 text-lg font-medium text-text">No Service Templates</h3>
                <p class="mt-2 text-sm text-text-secondary max-w-md mx-auto">
                  Service templates are domain pools that can be used when creating routing rules. Run migration 108 to seed built-in templates.
                </p>
              </div>

              <!-- Templates Table -->
              <div v-else class="bg-surface rounded-xl shadow-sm border border-border overflow-hidden">
                <table class="w-full table-fixed divide-y divide-border">
                  <colgroup>
                    <col class="w-[30%]" />
                    <col class="w-[18%]" />
                    <col class="w-[17%]" />
                    <col class="w-[17%]" />
                    <col class="w-[18%]" />
                  </colgroup>
                  <thead class="bg-surface-secondary">
                    <tr>
                      <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                        <button @click="templateSortBy('name')" class="group inline-flex">
                          Service
                          <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                            <ChevronDownIcon v-if="templateSortColumn === 'name' && templateSortOrder === 'desc'" class="h-5 w-5" />
                            <ChevronUpIcon v-else-if="templateSortColumn === 'name' && templateSortOrder === 'asc'" class="h-5 w-5" />
                            <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                          </span>
                        </button>
                      </th>
                      <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                        <button @click="templateSortBy('category')" class="group inline-flex">
                          Category
                          <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                            <ChevronDownIcon v-if="templateSortColumn === 'category' && templateSortOrder === 'desc'" class="h-5 w-5" />
                            <ChevronUpIcon v-else-if="templateSortColumn === 'category' && templateSortOrder === 'asc'" class="h-5 w-5" />
                            <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                          </span>
                        </button>
                      </th>
                      <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                        <button @click="templateSortBy('domains')" class="group inline-flex">
                          Domains
                          <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                            <ChevronDownIcon v-if="templateSortColumn === 'domains' && templateSortOrder === 'desc'" class="h-5 w-5" />
                            <ChevronUpIcon v-else-if="templateSortColumn === 'domains' && templateSortOrder === 'asc'" class="h-5 w-5" />
                            <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                          </span>
                        </button>
                      </th>
                      <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                        <button @click="templateSortBy('type')" class="group inline-flex">
                          Type
                          <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                            <ChevronDownIcon v-if="templateSortColumn === 'type' && templateSortOrder === 'desc'" class="h-5 w-5" />
                            <ChevronUpIcon v-else-if="templateSortColumn === 'type' && templateSortOrder === 'asc'" class="h-5 w-5" />
                            <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                          </span>
                        </button>
                      </th>
                      <th class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">Actions</th>
                    </tr>
                  </thead>
                  <tbody class="bg-surface divide-y divide-border">
                    <template v-for="tmpl in sortedTemplates" :key="tmpl.id">
                      <tr class="hover:bg-surface-hover transition-colors">
                        <td class="px-6 py-4 whitespace-nowrap">
                          <div class="flex items-center space-x-3">
                            <button @click="toggleTemplateExpand(tmpl.id)" class="flex-shrink-0">
                              <ChevronRightIcon :class="['w-4 h-4 text-text-tertiary transition-transform', expandedTemplates[tmpl.id] ? 'rotate-90' : '']" />
                            </button>
                            <div class="w-8 h-8 rounded-lg bg-primary-100 dark:bg-primary-900/30 flex items-center justify-center">
                              <component :is="getTemplateIcon(tmpl)" class="w-5 h-5 text-primary-600 dark:text-primary-400" />
                            </div>
                            <div>
                              <span class="text-sm font-medium text-text">{{ tmpl.display_name }}</span>
                              <p class="text-xs text-text-secondary">{{ tmpl.description || '-' }}</p>
                            </div>
                          </div>
                        </td>
                        <td class="px-6 py-4 whitespace-nowrap">
                          <span class="inline-flex items-center rounded-full bg-surface-secondary px-2.5 py-0.5 text-xs font-medium text-text-secondary ring-1 ring-inset ring-border">
                            {{ tmpl.category }}
                          </span>
                        </td>
                        <td class="px-6 py-4 whitespace-nowrap">
                          <span class="inline-flex items-center rounded-full bg-primary-50 dark:bg-primary-900/20 px-2.5 py-0.5 text-xs font-medium text-primary-700 dark:text-primary-300">
                            {{ (tmpl.domains || []).length }} domains
                          </span>
                        </td>
                        <td class="px-6 py-4 whitespace-nowrap">
                          <span v-if="tmpl.is_builtin" class="inline-flex items-center rounded-full bg-blue-50 dark:bg-blue-900/20 px-2.5 py-0.5 text-xs font-medium text-blue-700 dark:text-blue-300 ring-1 ring-inset ring-blue-200 dark:ring-blue-800">
                            Built-in
                          </span>
                          <span v-else class="inline-flex items-center rounded-full bg-gray-50 dark:bg-gray-800 px-2.5 py-0.5 text-xs font-medium text-text-secondary ring-1 ring-inset ring-border">
                            Custom
                          </span>
                        </td>
                        <td class="px-6 py-4 whitespace-nowrap text-right">
                          <div class="flex items-center justify-end space-x-1">
                            <button @click="openEditTemplateModal(tmpl)" class="p-1.5 rounded-md hover:bg-surface-secondary text-text-tertiary hover:text-text" title="Edit">
                              <PencilIcon class="w-4 h-4" />
                            </button>
                            <button v-if="!tmpl.is_builtin" @click="confirmDeleteTemplate(tmpl)" class="p-1.5 rounded-md hover:bg-red-50 dark:hover:bg-red-900/20 text-text-tertiary hover:text-red-600" title="Delete">
                              <TrashIcon class="w-4 h-4" />
                            </button>
                          </div>
                        </td>
                      </tr>

                      <!-- Expanded Row: Template Domains -->
                      <tr v-if="expandedTemplates[tmpl.id]">
                        <td colspan="5" class="px-6 py-3 bg-surface-secondary/50">
                          <div class="ml-7">
                            <div class="flex flex-wrap gap-1.5 mb-2">
                              <span v-for="domain in (tmpl.domains || [])" :key="domain.id" class="inline-flex items-center gap-x-1 rounded-full bg-background px-2.5 py-1 text-xs font-mono text-text ring-1 ring-inset ring-border group/chip">
                                {{ domain.domain_pattern }}
                                <button @click="removeTemplateDomainEntry(domain.id)" class="opacity-0 group-hover/chip:opacity-100 -mr-0.5 ml-0.5 text-red-400 hover:text-red-600 transition-opacity">
                                  <XMarkIcon class="w-3 h-3" />
                                </button>
                              </span>
                              <span v-if="(tmpl.domains || []).length === 0" class="text-xs text-text-tertiary">No domains configured</span>
                            </div>
                            <div class="flex items-center space-x-2 mt-2">
                              <input
                                v-model="newTemplateDomainInputs[tmpl.id]"
                                @keyup.enter="addDomainToTemplate(tmpl.id)"
                                type="text"
                                placeholder="Add domain (e.g., example.com)"
                                class="w-64 rounded-md border border-border bg-background px-2.5 py-1.5 text-xs text-text placeholder-text-tertiary focus:outline-none focus:ring-1 focus:ring-primary-500"
                              />
                              <button @click="addDomainToTemplate(tmpl.id)" class="rounded-md bg-primary-600 px-2.5 py-1.5 text-xs font-medium text-white hover:bg-primary-500">
                                Add
                              </button>
                            </div>
                          </div>
                        </td>
                      </tr>
                    </template>
                  </tbody>
                </table>
              </div>
            </div>
      </template>
    </div>

    <!-- ================================================================ -->
    <!-- Create/Edit Routing Rule Modal -->
    <!-- ================================================================ -->
    <TransitionRoot :show="showRuleModal" as="template">
      <Dialog as="div" class="relative z-50" @close="showRuleModal = false">
        <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0" enter-to="opacity-100" leave="ease-in duration-200" leave-from="opacity-100" leave-to="opacity-0">
          <div class="fixed inset-0 bg-black/50 transition-opacity" />
        </TransitionChild>
        <div class="fixed inset-0 z-50 overflow-y-auto">
          <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
            <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95" enter-to="opacity-100 translate-y-0 sm:scale-100" leave="ease-in duration-200" leave-from="opacity-100 translate-y-0 sm:scale-100" leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95">
              <DialogPanel class="modal relative transform overflow-hidden rounded-lg bg-surface border border-border shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg">
                <div class="p-6">
                  <DialogTitle class="text-lg font-semibold text-text">
                    {{ editingGroupId ? 'Edit Routing Rule' : 'Add Routing Rule' }}
                  </DialogTitle>
                  <p class="mt-1 text-sm text-text-secondary">
                    {{ editingGroupId ? 'Update the routing rule configuration.' : 'Route domain traffic through a VPN exit or the default gateway.' }}
                  </p>

                  <div class="mt-4 space-y-4">
                    <!-- Template Selector (create only) -->
                    <div v-if="!editingGroupId">
                      <label class="block text-sm font-medium text-text mb-1">Service Template</label>
                      <select v-model="ruleForm.templateId" @change="onTemplateSelect" class="w-full rounded-md border border-border bg-background px-3 py-2 text-sm text-text focus:outline-none focus:ring-1 focus:ring-primary-500">
                        <option :value="0">None (custom)</option>
                        <option v-for="tmpl in templates" :key="tmpl.id" :value="tmpl.id">
                          {{ tmpl.display_name }} ({{ (tmpl.domains || []).length }} domains)
                        </option>
                      </select>
                    </div>

                    <div>
                      <label class="block text-sm font-medium text-text mb-1">Name</label>
                      <input v-model="ruleForm.groupName" type="text" placeholder="e.g., Netflix US" class="w-full rounded-md border border-border bg-background px-3 py-2 text-sm text-text placeholder-text-tertiary focus:outline-none focus:ring-1 focus:ring-primary-500" />
                    </div>

                    <div>
                      <label class="block text-sm font-medium text-text mb-1">Description</label>
                      <input v-model="ruleForm.description" type="text" placeholder="Optional description" class="w-full rounded-md border border-border bg-background px-3 py-2 text-sm text-text placeholder-text-tertiary focus:outline-none focus:ring-1 focus:ring-primary-500" />
                    </div>

                    <!-- Route Target -->
                    <div>
                      <label class="block text-sm font-medium text-text mb-2">Route Through</label>
                      <div class="space-y-2">
                        <label class="flex items-center space-x-3 p-3 rounded-lg border cursor-pointer transition-colors" :class="ruleForm.exitProtocol === 'default' ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20' : 'border-border hover:bg-surface-secondary'">
                          <input type="radio" v-model="ruleForm.exitProtocol" value="default" class="text-primary-600 focus:ring-primary-500" />
                          <div>
                            <span class="text-sm font-medium text-text">Default Gateway</span>
                            <p class="text-xs text-text-secondary">Route through the system's default internet connection</p>
                          </div>
                        </label>
                        <label class="flex items-center space-x-3 p-3 rounded-lg border cursor-pointer transition-colors" :class="ruleForm.exitProtocol !== 'default' ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20' : 'border-border hover:bg-surface-secondary'">
                          <input type="radio" v-model="ruleForm.exitProtocol" value="vpn" class="text-primary-600 focus:ring-primary-500" @change="ruleForm.exitProtocol = ''" />
                          <div class="flex-1">
                            <span class="text-sm font-medium text-text">VPN Exit Point</span>
                            <p class="text-xs text-text-secondary">Route through a specific VPN tunnel</p>
                          </div>
                        </label>
                      </div>

                      <!-- VPN Exit Selector (shown when VPN selected) -->
                      <div v-if="ruleForm.exitProtocol !== 'default'" class="mt-2 ml-8">
                        <select v-model="ruleForm.exitSelection" class="w-full rounded-md border border-border bg-background px-3 py-2 text-sm text-text focus:outline-none focus:ring-1 focus:ring-primary-500">
                          <option value="">Select VPN exit...</option>
                          <option v-for="exit in availableExits" :key="`${exit.protocol}-${exit.exit_id}`" :value="`${exit.protocol}:${exit.exit_id}`">
                            {{ formatExitLabel(exit) }}
                          </option>
                        </select>
                      </div>
                    </div>

                    <!-- Domains Preview (when template selected) -->
                    <div v-if="ruleForm.templateId > 0 && selectedTemplateDomains.length > 0 && !editingGroupId">
                      <label class="block text-sm font-medium text-text mb-1">Domains from template</label>
                      <div class="rounded-md bg-surface-secondary p-3 max-h-32 overflow-y-auto">
                        <div class="flex flex-wrap gap-1.5">
                          <span v-for="d in selectedTemplateDomains" :key="d" class="inline-flex items-center rounded-full bg-background px-2 py-0.5 text-xs font-mono text-text ring-1 ring-inset ring-border">
                            {{ d }}
                          </span>
                        </div>
                      </div>
                    </div>

                    <!-- Resolution Methods -->
                    <div>
                      <label class="block text-sm font-medium text-text mb-2">Resolution Methods</label>
                      <p class="text-xs text-text-tertiary mb-3">Configure which IP discovery mechanisms are active for this group.</p>
                      <div class="space-y-3">
                        <label class="flex items-center justify-between p-3 rounded-lg border border-border hover:bg-surface-secondary cursor-pointer transition-colors">
                          <div class="flex-1 mr-3">
                            <span class="text-sm font-medium text-text">DNS Interception</span>
                            <p class="text-xs text-text-secondary">Capture DNS queries via dnsmasq for real-time IP discovery</p>
                          </div>
                          <Switch
                            :model-value="ruleForm.dnsInterceptEnabled"
                            @update:model-value="ruleForm.dnsInterceptEnabled = $event"
                            :class="[ruleForm.dnsInterceptEnabled ? 'bg-primary-600' : 'bg-gray-300 dark:bg-gray-600', 'relative inline-flex h-5 w-9 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out']"
                          >
                            <span :class="[ruleForm.dnsInterceptEnabled ? 'translate-x-4' : 'translate-x-0', 'pointer-events-none inline-block h-4 w-4 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out']" />
                          </Switch>
                        </label>
                        <label class="flex items-center justify-between p-3 rounded-lg border border-border hover:bg-surface-secondary cursor-pointer transition-colors">
                          <div class="flex-1 mr-3">
                            <span class="text-sm font-medium text-text">Auto DNS Resolution</span>
                            <p class="text-xs text-text-secondary">Periodically resolve domains server-side (60s interval)</p>
                          </div>
                          <Switch
                            :model-value="ruleForm.autoResolveEnabled"
                            @update:model-value="ruleForm.autoResolveEnabled = $event"
                            :class="[ruleForm.autoResolveEnabled ? 'bg-primary-600' : 'bg-gray-300 dark:bg-gray-600', 'relative inline-flex h-5 w-9 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out']"
                          >
                            <span :class="[ruleForm.autoResolveEnabled ? 'translate-x-4' : 'translate-x-0', 'pointer-events-none inline-block h-4 w-4 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out']" />
                          </Switch>
                        </label>
                        <label class="flex items-center justify-between p-3 rounded-lg border border-border hover:bg-surface-secondary cursor-pointer transition-colors">
                          <div class="flex-1 mr-3">
                            <span class="text-sm font-medium text-text">Conntrack Discovery</span>
                            <p class="text-xs text-text-secondary">Scan active connections for CDN/OCA IPs via reverse DNS (CPU-intensive)</p>
                          </div>
                          <Switch
                            :model-value="ruleForm.conntrackDiscoveryEnabled"
                            @update:model-value="ruleForm.conntrackDiscoveryEnabled = $event"
                            :class="[ruleForm.conntrackDiscoveryEnabled ? 'bg-primary-600' : 'bg-gray-300 dark:bg-gray-600', 'relative inline-flex h-5 w-9 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out']"
                          >
                            <span :class="[ruleForm.conntrackDiscoveryEnabled ? 'translate-x-4' : 'translate-x-0', 'pointer-events-none inline-block h-4 w-4 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out']" />
                          </Switch>
                        </label>
                      </div>
                    </div>
                  </div>
                </div>

                <div class="bg-surface-secondary px-6 py-3 flex justify-end space-x-3 border-t border-border">
                  <button @click="showRuleModal = false" class="rounded-md px-3 py-2 text-sm font-medium text-text-secondary hover:text-text">Cancel</button>
                  <button @click="saveRule()" :disabled="!canSaveRule || savingRule" class="rounded-md bg-primary-600 px-4 py-2 text-sm font-semibold text-white hover:bg-primary-500 disabled:opacity-50 disabled:cursor-not-allowed">
                    {{ savingRule ? 'Saving...' : (editingGroupId ? 'Update' : 'Create') }}
                  </button>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- ================================================================ -->
    <!-- Create/Edit Template Modal -->
    <!-- ================================================================ -->
    <TransitionRoot :show="showTemplateModal" as="template">
      <Dialog as="div" class="relative z-50" @close="showTemplateModal = false">
        <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0" enter-to="opacity-100" leave="ease-in duration-200" leave-from="opacity-100" leave-to="opacity-0">
          <div class="fixed inset-0 bg-black/50 transition-opacity" />
        </TransitionChild>
        <div class="fixed inset-0 z-50 overflow-y-auto">
          <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
            <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95" enter-to="opacity-100 translate-y-0 sm:scale-100" leave="ease-in duration-200" leave-from="opacity-100 translate-y-0 sm:scale-100" leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95">
              <DialogPanel class="modal relative transform overflow-hidden rounded-lg bg-surface border border-border shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg">
                <div class="p-6">
                  <DialogTitle class="text-lg font-semibold text-text">
                    {{ editingTemplateId ? 'Edit Template' : 'Create Service Template' }}
                  </DialogTitle>
                  <div class="mt-4 space-y-4">
                    <div>
                      <label class="block text-sm font-medium text-text mb-1">Name</label>
                      <input v-model="templateForm.name" type="text" placeholder="e.g., HBO Max" class="w-full rounded-md border border-border bg-background px-3 py-2 text-sm text-text placeholder-text-tertiary focus:outline-none focus:ring-1 focus:ring-primary-500" />
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-text mb-1">Display Name</label>
                      <input v-model="templateForm.displayName" type="text" placeholder="e.g., HBO Max" class="w-full rounded-md border border-border bg-background px-3 py-2 text-sm text-text placeholder-text-tertiary focus:outline-none focus:ring-1 focus:ring-primary-500" />
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-text mb-1">Description</label>
                      <input v-model="templateForm.description" type="text" placeholder="Optional description" class="w-full rounded-md border border-border bg-background px-3 py-2 text-sm text-text placeholder-text-tertiary focus:outline-none focus:ring-1 focus:ring-primary-500" />
                    </div>
                    <div class="grid grid-cols-2 gap-4">
                      <div>
                        <label class="block text-sm font-medium text-text mb-1">Icon</label>
                        <select v-model="templateForm.icon" class="w-full rounded-md border border-border bg-background px-3 py-2 text-sm text-text focus:outline-none focus:ring-1 focus:ring-primary-500">
                          <option value="globe">Globe</option>
                          <option value="film">Film</option>
                          <option value="play">Play</option>
                          <option value="musical-note">Music</option>
                        </select>
                      </div>
                      <div>
                        <label class="block text-sm font-medium text-text mb-1">Category</label>
                        <select v-model="templateForm.category" class="w-full rounded-md border border-border bg-background px-3 py-2 text-sm text-text focus:outline-none focus:ring-1 focus:ring-primary-500">
                          <option value="streaming">Streaming</option>
                          <option value="social">Social</option>
                          <option value="gaming">Gaming</option>
                          <option value="custom">Custom</option>
                        </select>
                      </div>
                    </div>
                  </div>
                </div>

                <div class="bg-surface-secondary px-6 py-3 flex justify-end space-x-3 border-t border-border">
                  <button @click="showTemplateModal = false" class="rounded-md px-3 py-2 text-sm font-medium text-text-secondary hover:text-text">Cancel</button>
                  <button @click="saveTemplate()" :disabled="!templateForm.name || savingTemplate" class="rounded-md bg-primary-600 px-4 py-2 text-sm font-semibold text-white hover:bg-primary-500 disabled:opacity-50 disabled:cursor-not-allowed">
                    {{ savingTemplate ? 'Saving...' : (editingTemplateId ? 'Update' : 'Create') }}
                  </button>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- ================================================================ -->
    <!-- Delete Confirmation Modal -->
    <!-- ================================================================ -->
    <TransitionRoot :show="showDeleteModal" as="template">
      <Dialog as="div" class="relative z-50" @close="showDeleteModal = false">
        <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0" enter-to="opacity-100" leave="ease-in duration-200" leave-from="opacity-100" leave-to="opacity-0">
          <div class="fixed inset-0 bg-black/50 transition-opacity" />
        </TransitionChild>
        <div class="fixed inset-0 z-50 overflow-y-auto">
          <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
            <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95" enter-to="opacity-100 translate-y-0 sm:scale-100" leave="ease-in duration-200" leave-from="opacity-100 translate-y-0 sm:scale-100" leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95">
              <DialogPanel class="modal relative transform overflow-hidden rounded-lg bg-surface border border-border shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-md">
                <div class="p-6">
                  <div class="flex items-center space-x-3">
                    <div class="w-10 h-10 rounded-full bg-red-100 dark:bg-red-900/30 flex items-center justify-center">
                      <ExclamationTriangleIcon class="w-6 h-6 text-red-600" />
                    </div>
                    <div>
                      <DialogTitle class="text-lg font-semibold text-text">{{ deleteType === 'group' ? 'Delete Routing Rule' : 'Delete Template' }}</DialogTitle>
                      <p class="text-sm text-text-secondary">
                        {{ deleteType === 'group'
                          ? `This will remove "${deleteTargetName}" and all its routing rules from the agent.`
                          : `This will permanently delete the "${deleteTargetName}" template.` }}
                      </p>
                    </div>
                  </div>
                </div>
                <div class="bg-surface-secondary px-6 py-3 flex justify-end space-x-3 border-t border-border">
                  <button @click="showDeleteModal = false" class="rounded-md px-3 py-2 text-sm font-medium text-text-secondary hover:text-text">Cancel</button>
                  <button @click="executeDelete()" class="rounded-md bg-red-600 px-4 py-2 text-sm font-semibold text-white hover:bg-red-500">Delete</button>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>
    <!-- ================================================================ -->
    <!-- Test Results Modal -->
    <!-- ================================================================ -->
    <TransitionRoot :show="showTestModal" as="template">
      <Dialog as="div" class="relative z-50" @close="showTestModal = false">
        <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0" enter-to="opacity-100" leave="ease-in duration-200" leave-from="opacity-100" leave-to="opacity-0">
          <div class="fixed inset-0 bg-black/50 transition-opacity" />
        </TransitionChild>
        <div class="fixed inset-0 z-50 overflow-y-auto">
          <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
            <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95" enter-to="opacity-100 translate-y-0 sm:scale-100" leave="ease-in duration-200" leave-from="opacity-100 translate-y-0 sm:scale-100" leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95">
              <DialogPanel class="modal relative transform overflow-hidden rounded-lg bg-surface border border-border shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg">
                <div class="p-6">
                  <!-- Header -->
                  <div class="flex items-center space-x-3 mb-4">
                    <div class="w-10 h-10 rounded-full bg-primary-100 dark:bg-primary-900/30 flex items-center justify-center">
                      <BeakerIcon class="w-6 h-6 text-primary-600" />
                    </div>
                    <div>
                      <DialogTitle class="text-lg font-semibold text-text">Test Results: {{ testGroupName }}</DialogTitle>
                    </div>
                  </div>

                  <!-- Overall Status Banner -->
                  <div v-if="testRunning" class="rounded-lg px-4 py-3 mb-4 text-sm font-medium bg-blue-50 dark:bg-blue-900/20 text-blue-700 dark:text-blue-300 ring-1 ring-blue-200 dark:ring-blue-800 flex items-center gap-2">
                    <ArrowPathIcon class="w-4 h-4 animate-spin flex-shrink-0" />
                    Running checks...
                  </div>
                  <div v-else-if="testResults.length > 0" :class="[
                    'rounded-lg px-4 py-3 mb-4 text-sm font-medium',
                    testAllPassed
                      ? 'bg-green-50 dark:bg-green-900/20 text-green-700 dark:text-green-300 ring-1 ring-green-200 dark:ring-green-800'
                      : 'bg-red-50 dark:bg-red-900/20 text-red-700 dark:text-red-300 ring-1 ring-red-200 dark:ring-red-800'
                  ]">
                    {{ testAllPassed ? (testHasWarnings ? 'All checks passed (with warnings)' : 'All checks passed') : 'Some checks failed' }}
                  </div>

                  <!-- Check List - Step by Step -->
                  <div class="space-y-3 max-h-96 overflow-y-auto">
                    <div v-for="(check, idx) in testResults" :key="idx"
                      class="flex items-start gap-3 p-3 rounded-lg border border-border bg-surface">
                      <!-- Step number circle -->
                      <div :class="[
                        'flex-shrink-0 w-7 h-7 rounded-full flex items-center justify-center text-xs font-bold',
                        check.status === 'warning' ? 'bg-amber-100 dark:bg-amber-900/30 text-amber-600' :
                        check.passed ? 'bg-green-100 dark:bg-green-900/30 text-green-600' :
                        'bg-red-100 dark:bg-red-900/30 text-red-600'
                      ]">{{ idx + 1 }}</div>
                      <!-- Content -->
                      <div class="flex-1 min-w-0">
                        <div class="flex items-center justify-between">
                          <p class="text-sm font-medium text-text">{{ check.label }}</p>
                          <span :class="[
                            'inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-xs font-medium',
                            check.status === 'warning' ? 'bg-amber-50 dark:bg-amber-900/20 text-amber-700 dark:text-amber-300' :
                            check.passed ? 'bg-green-50 dark:bg-green-900/20 text-green-700 dark:text-green-300' :
                            'bg-red-50 dark:bg-red-900/20 text-red-700 dark:text-red-300'
                          ]">
                            <CheckCircleIcon v-if="check.passed && check.status !== 'warning'" class="w-3.5 h-3.5" />
                            <ExclamationTriangleIcon v-else-if="check.status === 'warning'" class="w-3.5 h-3.5" />
                            <XCircleIcon v-else class="w-3.5 h-3.5" />
                            {{ check.status === 'warning' ? 'Warning' : check.passed ? 'Passed' : 'Failed' }}
                          </span>
                        </div>
                        <p class="text-xs text-text-secondary mt-1 break-words font-mono">{{ check.detail }}</p>
                      </div>
                    </div>

                    <!-- Pending placeholder while running -->
                    <div v-if="testRunning" class="flex items-center gap-3 p-3 rounded-lg border border-dashed border-border bg-surface-secondary/50">
                      <div class="flex-shrink-0 w-7 h-7 rounded-full flex items-center justify-center bg-surface-tertiary">
                        <ArrowPathIcon class="w-4 h-4 animate-spin text-text-tertiary" />
                      </div>
                      <p class="text-sm text-text-tertiary">Running next check...</p>
                    </div>
                  </div>
                </div>
                <div class="bg-surface-secondary px-6 py-3 flex justify-end border-t border-border">
                  <button @click="showTestModal = false" class="rounded-md bg-primary-600 px-4 py-2 text-sm font-semibold text-white hover:bg-primary-500">Close</button>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, reactive, watch } from 'vue'
import {
  Menu, MenuButton, MenuItem, MenuItems,
  Switch,
  Dialog, DialogPanel, DialogTitle,
  TransitionRoot, TransitionChild
} from '@headlessui/vue'
import {
  GlobeAltIcon,
  ServerIcon,
  ChevronDownIcon,
  ChevronRightIcon,
  PlusIcon,
  ArrowsRightLeftIcon,
  RectangleGroupIcon,
  CheckCircleIcon,
  ArrowPathIcon,
  TrashIcon,
  XMarkIcon,
  ExclamationTriangleIcon,
  FilmIcon,
  PlayIcon,
  MusicalNoteIcon,
  Square3Stack3DIcon,
  MapIcon,
  PencilIcon,
  BeakerIcon,
  XCircleIcon,
  ChevronUpIcon,
  ChevronUpDownIcon
} from '@heroicons/vue/24/outline'
import ProtocolLogo from '@/components/ui/ProtocolLogo.vue'
import { apiRequest } from '@/config/api'
import { useToast } from '@/composables/useToast'
import { useWebSocket } from '@/composables/useWebSocket'
import domainRoutingApi from '@/services/domainRoutingApi'
import { getUnifiedExits } from '@/services/openvpnOverlayApi'

const { addToast } = useToast()
const { on: wsOn } = useWebSocket()

// ============================================================================
// State
// ============================================================================

const loading = ref(false)
const templatesLoading = ref(false)
const agents = ref([])
const selectedAgentId = ref(null)
const selectedAgent = ref(null)
const groups = ref([])
const templates = ref([])
const availableExits = ref([])
const expandedGroups = reactive({})
const expandedTemplates = reactive({})
const newDomainInputs = reactive({})
const newTemplateDomainInputs = reactive({})
const activeSubTab = ref(0)

// Sort state - Routing Rules
const sortColumn = ref(null)
const sortOrder = ref(null)

const sortBy = (column) => {
  if (sortColumn.value === column) {
    if (sortOrder.value === 'asc') sortOrder.value = 'desc'
    else if (sortOrder.value === 'desc') { sortColumn.value = null; sortOrder.value = null }
  } else {
    sortColumn.value = column
    sortOrder.value = 'asc'
  }
}

// Sort state - Templates
const templateSortColumn = ref(null)
const templateSortOrder = ref(null)

const templateSortBy = (column) => {
  if (templateSortColumn.value === column) {
    if (templateSortOrder.value === 'asc') templateSortOrder.value = 'desc'
    else if (templateSortOrder.value === 'desc') { templateSortColumn.value = null; templateSortOrder.value = null }
  } else {
    templateSortColumn.value = column
    templateSortOrder.value = 'asc'
  }
}

// Rule modal state
const showRuleModal = ref(false)
const editingGroupId = ref(null)
const savingRule = ref(false)
const ruleForm = ref({
  groupName: '',
  description: '',
  exitProtocol: 'default',
  exitSelection: '',
  templateId: 0,
  dnsInterceptEnabled: true,
  autoResolveEnabled: true,
  conntrackDiscoveryEnabled: false
})

// Template modal state
const showTemplateModal = ref(false)
const editingTemplateId = ref(null)
const savingTemplate = ref(false)
const templateForm = ref({
  name: '',
  displayName: '',
  description: '',
  icon: 'globe',
  category: 'custom'
})

// Test modal state
const showTestModal = ref(false)
const testResults = ref([])
const testGroupName = ref('')
const testingGroupId = ref(null)
const testAllPassed = ref(false)
const testRunning = ref(false)
const testHasWarnings = computed(() => testResults.value.some(c => c.status === 'warning'))

// Delete modal state
const showDeleteModal = ref(false)
const deleteType = ref('group')
const deleteTargetId = ref(null)
const deleteTargetName = ref('')

// ============================================================================
// Computed
// ============================================================================

const activeGroups = computed(() => groups.value.filter(g => g.enabled).length)
const totalDomains = computed(() => groups.value.reduce((sum, g) => sum + (g.rules || []).length, 0))
const activeExits = computed(() => {
  const exitSet = new Set()
  groups.value.filter(g => g.enabled).forEach(g => exitSet.add(`${g.exit_protocol}:${g.exit_id}`))
  return exitSet.size
})

const canSaveRule = computed(() => {
  if (!ruleForm.value.groupName) return false
  if (ruleForm.value.exitProtocol === 'default') return true
  return !!ruleForm.value.exitSelection
})

const selectedTemplateDomains = computed(() => {
  if (!ruleForm.value.templateId) return []
  const tmpl = templates.value.find(t => t.id === ruleForm.value.templateId)
  if (!tmpl || !tmpl.domains) return []
  return tmpl.domains.map(d => d.domain_pattern)
})

const sortedGroups = computed(() => {
  if (!sortColumn.value) return groups.value
  const col = sortColumn.value
  const dir = sortOrder.value === 'asc' ? 1 : -1
  return [...groups.value].sort((a, b) => {
    let va, vb
    switch (col) {
      case 'name': va = a.group_name?.toLowerCase() || ''; vb = b.group_name?.toLowerCase() || ''; break
      case 'description': va = a.description?.toLowerCase() || ''; vb = b.description?.toLowerCase() || ''; break
      case 'route': va = formatRouteThrough(a); vb = formatRouteThrough(b); break
      case 'status': va = a.enabled ? 1 : 0; vb = b.enabled ? 1 : 0; break
      default: return 0
    }
    if (va < vb) return -1 * dir
    if (va > vb) return 1 * dir
    return 0
  })
})

const sortedTemplates = computed(() => {
  if (!templateSortColumn.value) return templates.value
  const col = templateSortColumn.value
  const dir = templateSortOrder.value === 'asc' ? 1 : -1
  return [...templates.value].sort((a, b) => {
    let va, vb
    switch (col) {
      case 'name': va = a.display_name?.toLowerCase() || ''; vb = b.display_name?.toLowerCase() || ''; break
      case 'category': va = a.category?.toLowerCase() || ''; vb = b.category?.toLowerCase() || ''; break
      case 'domains': va = (a.domains || []).length; vb = (b.domains || []).length; break
      case 'type': va = a.is_builtin ? 1 : 0; vb = b.is_builtin ? 1 : 0; break
      default: return 0
    }
    if (va < vb) return -1 * dir
    if (va > vb) return 1 * dir
    return 0
  })
})

// ============================================================================
// Data Loading
// ============================================================================

const loadAgents = async () => {
  try {
    const response = await apiRequest('/api/v1/agents')
    agents.value = response.agents || response || []
  } catch (err) {
    console.error('Failed to load agents:', err)
  }
}

const selectAgent = async (agent) => {
  selectedAgentId.value = agent.id
  selectedAgent.value = agent
  await Promise.all([loadGroups(), loadExits()])
}

const loadGroups = async () => {
  if (!selectedAgentId.value) return
  loading.value = true
  try {
    const response = await domainRoutingApi.listGroups(selectedAgentId.value)
    groups.value = response.groups || []
  } catch (err) {
    console.error('Failed to load groups:', err)
    addToast('Error', 'Failed to load domain routing groups', 'error')
  } finally {
    loading.value = false
  }
}

const loadExits = async () => {
  if (!selectedAgentId.value) return
  try {
    const response = await getUnifiedExits(selectedAgentId.value)
    availableExits.value = response.exits || response || []
  } catch (err) {
    console.error('Failed to load exits:', err)
    availableExits.value = []
  }
}

const loadTemplates = async () => {
  templatesLoading.value = true
  try {
    const response = await domainRoutingApi.listTemplates()
    templates.value = response.templates || []
  } catch (err) {
    console.error('Failed to load templates:', err)
    templates.value = []
  } finally {
    templatesLoading.value = false
  }
}

// ============================================================================
// Routing Rules Actions
// ============================================================================

const toggleGroup = async (group) => {
  try {
    await domainRoutingApi.updateGroup(group.id, { enabled: !group.enabled })
    group.enabled = !group.enabled
    addToast('Success', `${group.group_name} ${group.enabled ? 'enabled' : 'disabled'}`, 'success')
  } catch (err) {
    console.error('Failed to toggle group:', err)
    addToast('Error', 'Failed to toggle group', 'error')
  }
}

const toggleExpand = (groupId) => {
  expandedGroups[groupId] = !expandedGroups[groupId]
}

const toggleTemplateExpand = (templateId) => {
  expandedTemplates[templateId] = !expandedTemplates[templateId]
}

const addDomainToGroup = async (groupId) => {
  const domain = (newDomainInputs[groupId] || '').trim().toLowerCase()
  if (!domain) return

  try {
    await domainRoutingApi.addRule(groupId, domain)
    newDomainInputs[groupId] = ''
    await loadGroups()
    addToast('Success', `Added ${domain}`, 'success')
  } catch (err) {
    console.error('Failed to add domain:', err)
    addToast('Error', 'Failed to add domain rule', 'error')
  }
}

const removeDomainRule = async (ruleId) => {
  try {
    await domainRoutingApi.removeRule(ruleId)
    await loadGroups()
    addToast('Success', 'Domain rule removed', 'success')
  } catch (err) {
    console.error('Failed to remove rule:', err)
    addToast('Error', 'Failed to remove domain rule', 'error')
  }
}

const syncGroupToAgent = async (groupId) => {
  try {
    await domainRoutingApi.syncGroup(groupId)
    addToast('Success', 'Sync triggered', 'success')
  } catch (err) {
    console.error('Failed to sync:', err)
    addToast('Error', 'Failed to sync group', 'error')
  }
}

// ============================================================================
// Test Group
// ============================================================================

const runTestGroup = async (group) => {
  testingGroupId.value = group.id
  testGroupName.value = group.group_name
  testResults.value = []
  testAllPassed.value = false
  testRunning.value = true

  // Open modal immediately so user sees live progress
  showTestModal.value = true

  // Subscribe to WebSocket progress messages for live streaming
  const unsubscribe = wsOn('domain_routing_test_progress', (data) => {
    if (data.group_id === group.id && data.check) {
      testResults.value = [...testResults.value, data.check]
    }
  })

  try {
    // HTTP call waits for all checks to finish, returns final summary
    const response = await domainRoutingApi.testGroup(group.id)
    // Use the final response as authoritative (replaces any partial WS data)
    testResults.value = response.checks || []
    testAllPassed.value = response.all_passed === true
  } catch (err) {
    console.error('Failed to test group:', err)
    addToast('Error', err.message || 'Failed to test routing rules', 'error')
    if (testResults.value.length === 0) {
      showTestModal.value = false
    }
  } finally {
    testingGroupId.value = null
    testRunning.value = false
    unsubscribe()
  }
}

// ============================================================================
// Rule Modal
// ============================================================================

const openCreateRuleModal = () => {
  editingGroupId.value = null
  ruleForm.value = {
    groupName: '',
    description: '',
    exitProtocol: 'default',
    exitSelection: '',
    templateId: 0,
    dnsInterceptEnabled: true,
    autoResolveEnabled: true,
    conntrackDiscoveryEnabled: false
  }
  showRuleModal.value = true
}

const openEditRuleModal = (group) => {
  editingGroupId.value = group.id
  const isDefault = group.exit_protocol === 'default'
  ruleForm.value = {
    groupName: group.group_name,
    description: group.description || '',
    exitProtocol: isDefault ? 'default' : group.exit_protocol,
    exitSelection: isDefault ? '' : `${group.exit_protocol}:${group.exit_id}`,
    templateId: group.template_id || 0,
    dnsInterceptEnabled: group.dns_intercept_enabled !== false,
    autoResolveEnabled: group.auto_resolve_enabled !== false,
    conntrackDiscoveryEnabled: group.conntrack_discovery_enabled === true
  }
  showRuleModal.value = true
}

const onTemplateSelect = () => {
  const tmpl = templates.value.find(t => t.id === ruleForm.value.templateId)
  if (tmpl) {
    ruleForm.value.groupName = tmpl.display_name
    ruleForm.value.description = tmpl.description || ''
  }
}

const saveRule = async () => {
  savingRule.value = true
  try {
    let exitProtocol, exitId

    if (ruleForm.value.exitProtocol === 'default') {
      exitProtocol = 'default'
      exitId = 0
    } else {
      const [proto, id] = ruleForm.value.exitSelection.split(':')
      exitProtocol = proto
      exitId = parseInt(id)
    }

    if (editingGroupId.value) {
      // Update existing group
      await domainRoutingApi.updateGroup(editingGroupId.value, {
        group_name: ruleForm.value.groupName,
        description: ruleForm.value.description,
        exit_protocol: exitProtocol,
        exit_id: exitId,
        dns_intercept_enabled: ruleForm.value.dnsInterceptEnabled,
        auto_resolve_enabled: ruleForm.value.autoResolveEnabled,
        conntrack_discovery_enabled: ruleForm.value.conntrackDiscoveryEnabled
      })
      addToast('Success', 'Routing rule updated', 'success')
    } else if (ruleForm.value.templateId > 0) {
      // Create from template
      await domainRoutingApi.createFromPreset(selectedAgentId.value, {
        template_id: ruleForm.value.templateId,
        exit_protocol: exitProtocol,
        exit_id: exitId
      })
      addToast('Success', 'Routing rule created from template', 'success')
    } else {
      // Create custom group
      await domainRoutingApi.createGroup(selectedAgentId.value, {
        group_name: ruleForm.value.groupName,
        description: ruleForm.value.description,
        exit_protocol: exitProtocol,
        exit_id: exitId,
        enabled: true,
        dns_intercept_enabled: ruleForm.value.dnsInterceptEnabled,
        auto_resolve_enabled: ruleForm.value.autoResolveEnabled,
        conntrack_discovery_enabled: ruleForm.value.conntrackDiscoveryEnabled
      })
      addToast('Success', `Routing rule "${ruleForm.value.groupName}" created`, 'success')
    }

    showRuleModal.value = false
    await loadGroups()
  } catch (err) {
    console.error('Failed to save rule:', err)
    addToast('Error', err.message || 'Failed to save routing rule', 'error')
  } finally {
    savingRule.value = false
  }
}

// ============================================================================
// Template Modal
// ============================================================================

const openCreateTemplateModal = () => {
  editingTemplateId.value = null
  templateForm.value = { name: '', displayName: '', description: '', icon: 'globe', category: 'custom' }
  showTemplateModal.value = true
}

const openEditTemplateModal = (tmpl) => {
  editingTemplateId.value = tmpl.id
  templateForm.value = {
    name: tmpl.name,
    displayName: tmpl.display_name,
    description: tmpl.description || '',
    icon: tmpl.icon || 'globe',
    category: tmpl.category || 'custom'
  }
  showTemplateModal.value = true
}

const saveTemplate = async () => {
  savingTemplate.value = true
  try {
    if (editingTemplateId.value) {
      await domainRoutingApi.updateTemplate(editingTemplateId.value, {
        display_name: templateForm.value.displayName,
        description: templateForm.value.description,
        icon: templateForm.value.icon,
        category: templateForm.value.category
      })
      addToast('Success', 'Template updated', 'success')
    } else {
      await domainRoutingApi.createTemplate({
        name: templateForm.value.name,
        display_name: templateForm.value.displayName || templateForm.value.name,
        description: templateForm.value.description,
        icon: templateForm.value.icon,
        category: templateForm.value.category
      })
      addToast('Success', `Template "${templateForm.value.name}" created`, 'success')
    }
    showTemplateModal.value = false
    await loadTemplates()
  } catch (err) {
    console.error('Failed to save template:', err)
    addToast('Error', err.message || 'Failed to save template', 'error')
  } finally {
    savingTemplate.value = false
  }
}

// ============================================================================
// Template Domain Management
// ============================================================================

const addDomainToTemplate = async (templateId) => {
  const domain = (newTemplateDomainInputs[templateId] || '').trim().toLowerCase()
  if (!domain) return

  try {
    await domainRoutingApi.addTemplateDomain(templateId, domain)
    newTemplateDomainInputs[templateId] = ''
    await loadTemplates()
    addToast('Success', `Added ${domain} to template`, 'success')
  } catch (err) {
    console.error('Failed to add template domain:', err)
    addToast('Error', 'Failed to add domain to template', 'error')
  }
}

const removeTemplateDomainEntry = async (domainId) => {
  try {
    await domainRoutingApi.removeTemplateDomain(domainId)
    await loadTemplates()
    addToast('Success', 'Domain removed from template', 'success')
  } catch (err) {
    console.error('Failed to remove template domain:', err)
    addToast('Error', 'Failed to remove domain from template', 'error')
  }
}

// ============================================================================
// Delete
// ============================================================================

const confirmDeleteGroup = (group) => {
  deleteType.value = 'group'
  deleteTargetId.value = group.id
  deleteTargetName.value = group.group_name
  showDeleteModal.value = true
}

const confirmDeleteTemplate = (tmpl) => {
  deleteType.value = 'template'
  deleteTargetId.value = tmpl.id
  deleteTargetName.value = tmpl.display_name
  showDeleteModal.value = true
}

const executeDelete = async () => {
  try {
    if (deleteType.value === 'group') {
      await domainRoutingApi.deleteGroup(deleteTargetId.value)
      await loadGroups()
      addToast('Success', `"${deleteTargetName.value}" deleted`, 'success')
    } else {
      await domainRoutingApi.deleteTemplate(deleteTargetId.value)
      await loadTemplates()
      addToast('Success', `Template "${deleteTargetName.value}" deleted`, 'success')
    }
    showDeleteModal.value = false
  } catch (err) {
    console.error('Failed to delete:', err)
    addToast('Error', err.message || 'Failed to delete', 'error')
  }
}

// ============================================================================
// Helpers
// ============================================================================

const getServiceIcon = (group) => {
  const name = (group.group_name || '').toLowerCase()
  if (name.includes('netflix') || name.includes('disney') || name.includes('prime') || name.includes('hbo')) return FilmIcon
  if (name.includes('youtube')) return PlayIcon
  if (name.includes('spotify') || name.includes('music')) return MusicalNoteIcon
  return GlobeAltIcon
}

const getTemplateIcon = (tmpl) => {
  if (tmpl.icon === 'film') return FilmIcon
  if (tmpl.icon === 'play') return PlayIcon
  if (tmpl.icon === 'musical-note') return MusicalNoteIcon
  return GlobeAltIcon
}

const protocolLogoColor = (protocol) => {
  switch (protocol) {
    case 'wireguard': return 'text-teal-600 dark:text-teal-400'
    case 'openvpn': return 'text-orange-600 dark:text-orange-400'
    case 'ipsec': return 'text-purple-600 dark:text-purple-400'
    default: return 'text-text-tertiary'
  }
}

const protocolBadgeClass = (protocol) => {
  switch (protocol) {
    case 'wireguard': return 'bg-teal-50 dark:bg-teal-900/20 text-teal-700 dark:text-teal-300 ring-teal-200 dark:ring-teal-800'
    case 'openvpn': return 'bg-orange-50 dark:bg-orange-900/20 text-orange-700 dark:text-orange-300 ring-orange-200 dark:ring-orange-800'
    case 'ipsec': return 'bg-purple-50 dark:bg-purple-900/20 text-purple-700 dark:text-purple-300 ring-purple-200 dark:ring-purple-800'
    case 'default': return 'bg-gray-50 dark:bg-gray-800 text-text-secondary ring-border'
    default: return 'bg-gray-50 dark:bg-gray-800 text-text-secondary ring-border'
  }
}

// Build a lookup map from protocol:exit_id -> exit object for fast resolution
const exitLookup = computed(() => {
  const map = {}
  for (const exit of availableExits.value) {
    map[`${exit.protocol}:${exit.exit_id}`] = exit
  }
  return map
})

const resolveExit = (group) => {
  return exitLookup.value[`${group.exit_protocol}:${group.exit_id}`] || null
}

const formatRouteThrough = (group) => {
  if (group.exit_protocol === 'default') return 'Default Gateway'

  const exit = resolveExit(group)
  if (exit) {
    // Show exact exit name: "DE-FRA-MV-403 (Frankfurt, DE)"
    const parts = [exit.exit_name]
    const location = [exit.city, exit.country_code].filter(Boolean).join(', ')
    if (location) parts.push(`(${location})`)
    return parts.join(' ')
  }
  return `${group.exit_protocol} exit #${group.exit_id}`
}

const formatExitLabel = (exit) => {
  // Full label for dropdown: "DE-FRA-MV-403 - Frankfurt, DE (wireguard) [5.8ms]"
  const parts = [exit.exit_name]
  const location = [exit.city, exit.country_code].filter(Boolean).join(', ')
  if (location) parts.push(`- ${location}`)
  parts.push(`(${exit.protocol})`)
  if (exit.latency_ms > 0) parts.push(`[${exit.latency_ms.toFixed(1)}ms]`)
  return parts.join(' ')
}

// ============================================================================
// Lifecycle
// ============================================================================

// Load templates whenever switching to templates tab
watch(activeSubTab, (newVal) => {
  if (newVal === 1 && templates.value.length === 0) {
    loadTemplates()
  }
})

onMounted(async () => {
  await loadAgents()
  await loadTemplates()
})
</script>

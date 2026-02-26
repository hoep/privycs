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
              <MenuButton class="inline-flex items-center gap-x-1.5 rounded-md bg-background px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-secondary">
                <ServerIcon class="w-4 h-4 text-text-tertiary" />
                {{ selectedAgent ? selectedAgent.hostname : 'Select Agent' }}
                <ChevronDownIcon class="-mr-1 size-5 text-text-tertiary" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right rounded-md bg-surface border border-border shadow-lg">
                  <div class="py-1">
                    <MenuItem v-for="agent in agents" :key="agent.id" v-slot="{ active }">
                      <button @click="selectAgent(agent)" :class="[active ? 'bg-surface-secondary' : '', 'block w-full text-left px-4 py-2 text-sm text-text']">
                        <div class="flex items-center justify-between">
                          <span>{{ agent.hostname }}</span>
                          <div :class="['w-2 h-2 rounded-full', agent.connected ? 'bg-success-500' : 'bg-gray-400']"></div>
                        </div>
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
        <TabGroup :selectedIndex="activeSubTab" @change="activeSubTab = $event">
          <div class="flex items-center justify-between mb-6">
            <TabList class="flex space-x-1 rounded-xl bg-surface-tertiary p-1">
              <Tab v-slot="{ selected }" as="template">
                <button :class="[selected ? 'bg-surface shadow-sm text-text' : 'text-text-secondary hover:text-text', 'rounded-lg px-4 py-2 text-sm font-medium transition-colors']">
                  Routing Rules
                </button>
              </Tab>
              <Tab v-slot="{ selected }" as="template">
                <button :class="[selected ? 'bg-surface shadow-sm text-text' : 'text-text-secondary hover:text-text', 'rounded-lg px-4 py-2 text-sm font-medium transition-colors']">
                  Service Templates
                </button>
              </Tab>
            </TabList>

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

          <TabPanels>
            <!-- ============================================================ -->
            <!-- Tab A: Routing Rules Table -->
            <!-- ============================================================ -->
            <TabPanel>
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
                <table class="min-w-full divide-y divide-border">
                  <thead class="bg-surface-secondary">
                    <tr>
                      <th class="px-6 py-3 text-left text-xs font-semibold text-text-secondary uppercase tracking-wider">Service</th>
                      <th class="px-6 py-3 text-left text-xs font-semibold text-text-secondary uppercase tracking-wider">Description</th>
                      <th class="px-6 py-3 text-left text-xs font-semibold text-text-secondary uppercase tracking-wider">Domains</th>
                      <th class="px-6 py-3 text-left text-xs font-semibold text-text-secondary uppercase tracking-wider">Layers</th>
                      <th class="px-6 py-3 text-left text-xs font-semibold text-text-secondary uppercase tracking-wider">Route Through</th>
                      <th class="px-6 py-3 text-left text-xs font-semibold text-text-secondary uppercase tracking-wider">Status</th>
                      <th class="px-6 py-3 text-right text-xs font-semibold text-text-secondary uppercase tracking-wider">Actions</th>
                    </tr>
                  </thead>
                  <tbody class="divide-y divide-border">
                    <template v-for="group in groups" :key="group.id">
                      <!-- Main Row -->
                      <tr class="hover:bg-surface-hover transition-colors">
                        <td class="px-6 py-4 whitespace-nowrap">
                          <div class="flex items-center space-x-3">
                            <button @click="toggleExpand(group.id)" class="flex-shrink-0">
                              <ChevronRightIcon :class="['w-4 h-4 text-text-tertiary transition-transform', expandedGroups[group.id] ? 'rotate-90' : '']" />
                            </button>
                            <div :class="['w-8 h-8 rounded-lg flex items-center justify-center', group.enabled ? 'bg-primary-100 dark:bg-primary-900/30' : 'bg-gray-100 dark:bg-gray-800']">
                              <component :is="getServiceIcon(group)" :class="['w-5 h-5', group.enabled ? 'text-primary-600 dark:text-primary-400' : 'text-gray-400']" />
                            </div>
                            <span class="text-sm font-medium text-text">{{ group.group_name }}</span>
                          </div>
                        </td>
                        <td class="px-6 py-4">
                          <span class="text-sm text-text-secondary">{{ group.description || '-' }}</span>
                        </td>
                        <td class="px-6 py-4 whitespace-nowrap">
                          <span class="inline-flex items-center rounded-full bg-primary-50 dark:bg-primary-900/20 px-2.5 py-0.5 text-xs font-medium text-primary-700 dark:text-primary-300">
                            {{ (group.rules || []).length }} domains
                          </span>
                        </td>
                        <td class="px-6 py-4 whitespace-nowrap">
                          <div class="flex items-center gap-1">
                            <span v-if="group.dns_intercept_enabled !== false" class="inline-flex items-center rounded-full bg-blue-50 dark:bg-blue-900/20 px-2 py-0.5 text-xs font-medium text-blue-700 dark:text-blue-300" title="DNS Interception">DNS</span>
                            <span v-if="group.auto_resolve_enabled !== false" class="inline-flex items-center rounded-full bg-green-50 dark:bg-green-900/20 px-2 py-0.5 text-xs font-medium text-green-700 dark:text-green-300" title="Auto DNS Resolution">Resolve</span>
                            <span v-if="group.conntrack_discovery_enabled" class="inline-flex items-center rounded-full bg-amber-50 dark:bg-amber-900/20 px-2 py-0.5 text-xs font-medium text-amber-700 dark:text-amber-300" title="Conntrack Discovery">CT</span>
                          </div>
                        </td>
                        <td class="px-6 py-4">
                          <div class="flex items-center gap-x-2">
                            <span :class="['inline-flex items-center gap-x-1.5 rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset', protocolBadgeClass(group.exit_protocol)]">
                              {{ group.exit_protocol === 'default' ? 'default' : group.exit_protocol }}
                            </span>
                            <span class="text-sm text-text font-medium truncate max-w-[220px]" :title="formatRouteThrough(group)">
                              {{ formatRouteThrough(group) }}
                            </span>
                            <template v-if="resolveExit(group)">
                              <span :class="['inline-block w-1.5 h-1.5 rounded-full flex-shrink-0', resolveExit(group).health_status === 'healthy' ? 'bg-success-500' : resolveExit(group).health_status === 'degraded' ? 'bg-yellow-500' : 'bg-red-500']" :title="resolveExit(group).health_status"></span>
                              <span v-if="resolveExit(group).latency_ms > 0" class="text-xs text-text-tertiary tabular-nums">{{ resolveExit(group).latency_ms.toFixed(1) }}ms</span>
                            </template>
                          </div>
                        </td>
                        <td class="px-6 py-4 whitespace-nowrap">
                          <Switch
                            :model-value="group.enabled"
                            @update:model-value="toggleGroup(group)"
                            :class="[group.enabled ? 'bg-primary-600' : 'bg-gray-300 dark:bg-gray-600', 'relative inline-flex h-5 w-9 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out']"
                          >
                            <span :class="[group.enabled ? 'translate-x-4' : 'translate-x-0', 'pointer-events-none inline-block h-4 w-4 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out']" />
                          </Switch>
                        </td>
                        <td class="px-6 py-4 whitespace-nowrap text-right">
                          <div class="flex items-center justify-end space-x-1">
                            <button @click="openEditRuleModal(group)" class="p-1.5 rounded-md hover:bg-surface-secondary text-text-tertiary hover:text-text" title="Edit">
                              <PencilIcon class="w-4 h-4" />
                            </button>
                            <button @click="syncGroupToAgent(group.id)" class="p-1.5 rounded-md hover:bg-surface-secondary text-text-tertiary hover:text-text" title="Sync">
                              <ArrowPathIcon class="w-4 h-4" />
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
            </TabPanel>

            <!-- ============================================================ -->
            <!-- Tab B: Service Templates Table -->
            <!-- ============================================================ -->
            <TabPanel>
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
                <table class="min-w-full divide-y divide-border">
                  <thead class="bg-surface-secondary">
                    <tr>
                      <th class="px-6 py-3 text-left text-xs font-semibold text-text-secondary uppercase tracking-wider">Service</th>
                      <th class="px-6 py-3 text-left text-xs font-semibold text-text-secondary uppercase tracking-wider">Category</th>
                      <th class="px-6 py-3 text-left text-xs font-semibold text-text-secondary uppercase tracking-wider">Domains</th>
                      <th class="px-6 py-3 text-left text-xs font-semibold text-text-secondary uppercase tracking-wider">Type</th>
                      <th class="px-6 py-3 text-right text-xs font-semibold text-text-secondary uppercase tracking-wider">Actions</th>
                    </tr>
                  </thead>
                  <tbody class="divide-y divide-border">
                    <template v-for="tmpl in templates" :key="tmpl.id">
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
            </TabPanel>
          </TabPanels>
        </TabGroup>
      </template>
    </div>

    <!-- ================================================================ -->
    <!-- Create/Edit Routing Rule Modal -->
    <!-- ================================================================ -->
    <TransitionRoot :show="showRuleModal" as="template">
      <Dialog as="div" class="relative z-50" @close="showRuleModal = false">
        <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0" enter-to="opacity-100" leave="ease-in duration-200" leave-from="opacity-100" leave-to="opacity-0">
          <div class="fixed inset-0 bg-gray-500/75 dark:bg-gray-900/75 transition-opacity" />
        </TransitionChild>
        <div class="fixed inset-0 z-50 overflow-y-auto">
          <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
            <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95" enter-to="opacity-100 translate-y-0 sm:scale-100" leave="ease-in duration-200" leave-from="opacity-100 translate-y-0 sm:scale-100" leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95">
              <DialogPanel class="relative transform overflow-hidden rounded-lg bg-surface border border-border shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg">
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
          <div class="fixed inset-0 bg-gray-500/75 dark:bg-gray-900/75 transition-opacity" />
        </TransitionChild>
        <div class="fixed inset-0 z-50 overflow-y-auto">
          <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
            <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95" enter-to="opacity-100 translate-y-0 sm:scale-100" leave="ease-in duration-200" leave-from="opacity-100 translate-y-0 sm:scale-100" leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95">
              <DialogPanel class="relative transform overflow-hidden rounded-lg bg-surface border border-border shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg">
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
          <div class="fixed inset-0 bg-gray-500/75 dark:bg-gray-900/75 transition-opacity" />
        </TransitionChild>
        <div class="fixed inset-0 z-50 overflow-y-auto">
          <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
            <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95" enter-to="opacity-100 translate-y-0 sm:scale-100" leave="ease-in duration-200" leave-from="opacity-100 translate-y-0 sm:scale-100" leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95">
              <DialogPanel class="relative transform overflow-hidden rounded-lg bg-surface border border-border shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-md">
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
  </div>
</template>

<script setup>
import { ref, computed, onMounted, reactive, watch } from 'vue'
import {
  Menu, MenuButton, MenuItem, MenuItems,
  Switch,
  Dialog, DialogPanel, DialogTitle,
  TransitionRoot, TransitionChild,
  TabGroup, TabList, Tab, TabPanels, TabPanel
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
  PencilIcon
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import { useToast } from '@/composables/useToast'
import domainRoutingApi from '@/services/domainRoutingApi'
import { getUnifiedExits } from '@/services/openvpnOverlayApi'

const { addToast } = useToast()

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

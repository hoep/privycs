<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Modern Clean Header -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
                <GlobeAltIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-text">
                  Connectivity
                </h1>
                <p class="text-sm text-text-secondary">
                  Manage networks, routing templates, and agent assignments
                </p>
              </div>
            </div>
          </div>
          <button
            @click="openCreateModal"
            class="inline-flex items-center px-4 py-2 border border-transparent rounded-lg text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
          >
            <PlusIcon class="h-5 w-5 mr-2" />
            Create Template
          </button>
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
            <router-link
              to="/connectivity/services"
              :class="[
                $route.path === '/connectivity/services'
                  ? 'text-primary-600 dark:text-primary-400 font-semibold bg-primary-50 dark:bg-primary-900/20'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <CircleStackIcon class="h-4 w-4" />
              <span>Services</span>
            </router-link>
          </nav>
        </div>
      </div>
    </div>

    <!-- Main Content -->
    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Stat Cards -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Templates</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ templates.length }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <DocumentDuplicateIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Route templates defined</p>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Active Templates</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ activeTemplateCount }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-secondary-100 dark:bg-secondary-900/30 rounded-lg">
                  <CheckCircleIcon class="h-7 w-7 text-secondary-600 dark:text-secondary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Templates currently active</p>
          </div>
          <div class="h-1 bg-secondary-500"></div>
        </div>

        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Networks Covered</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ networksCoveredCount }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                  <GlobeAltIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Unique networks referenced by templates</p>
          </div>
          <div class="h-1 bg-success-500"></div>
        </div>
      </div>

      <!-- Persistence-behaviour info -->
      <div class="card bg-surface-secondary border-l-4 border-primary-500 p-4 mb-4">
        <div class="flex items-start space-x-2">
          <InformationCircleIcon class="h-5 w-5 text-primary-500 flex-shrink-0 mt-0.5" />
          <div class="text-xs text-text-secondary">
            Route templates are applied by the connected agents via
            <code class="px-1 bg-surface-tertiary rounded">ip route add</code>.
            They live in the kernel routing table only -- there is no
            <code class="px-1 bg-surface-tertiary rounded">/etc/network/interfaces</code>
            persistence. On agent restart or reboot, the gateway re-pushes every
            active assignment on the agent's re-authentication, so routes come
            back automatically.
            <strong class="text-text">Sync is add-only:</strong> a route deleted
            from a template is removed from the agent only when you delete the
            assignment via this UI (otherwise it stays until the next reboot).
          </div>
        </div>
      </div>

      <!-- Route Templates Table -->
      <div class="card">
        <div class="p-6 border-b border-border">
          <div class="flex items-center justify-between">
            <div>
              <h3 class="text-lg font-semibold text-text">Templates</h3>
              <p class="mt-1 text-sm text-text-secondary">
                {{ templates.length }} template(s) defined
              </p>
            </div>
            <button
              @click="loadTemplates"
              :disabled="loading"
              class="inline-flex items-center px-3 py-2 border border-border rounded-lg text-sm font-medium text-text bg-surface hover:bg-surface-tertiary disabled:opacity-50"
            >
              <ArrowPathIcon :class="['h-4 w-4 mr-2', loading ? 'animate-spin' : '']" />
              Refresh
            </button>
          </div>
        </div>

        <!-- Loading State -->
        <div v-if="loading" class="p-12 text-center">
          <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600 mx-auto"></div>
          <p class="mt-4 text-text-secondary">Loading templates...</p>
        </div>

        <!-- Empty State -->
        <div v-else-if="templates.length === 0" class="p-12 text-center">
          <MapIcon class="mx-auto h-12 w-12 text-text-tertiary" />
          <h3 class="mt-2 text-sm font-semibold text-text">No route templates</h3>
          <p class="mt-1 text-sm text-text-secondary">
            Get started by creating your first route template.
          </p>
          <div class="mt-6">
            <button
              @click="openCreateModal"
              class="inline-flex items-center px-4 py-2 border border-transparent rounded-lg text-sm font-medium text-white bg-primary-600 hover:bg-primary-700"
            >
              <PlusIcon class="h-4 w-4 mr-2" />
              Create First Template
            </button>
          </div>
        </div>

        <!-- Templates Table -->
        <!-- table-fixed + colgroup gives deterministic column widths so the
             body never overflows the header alignment, regardless of cell
             content length. Body cells let long values wrap; the Actions
             column is right-aligned and last so its buttons stay compact. -->
        <div v-else class="overflow-x-auto">
          <table class="min-w-full table-fixed divide-y divide-border">
            <colgroup>
              <col class="w-1/4" /><!-- Template Name + Description -->
              <col class="w-32" /><!-- Destination CIDR -->
              <col class="w-32" /><!-- Gateway -->
              <col class="w-28" /><!-- Interface -->
              <col class="w-16" /><!-- Metric -->
              <col class="w-40" /><!-- Network -->
              <col class="w-32" /><!-- Assignments -->
              <col class="w-24" /><!-- Actions -->
            </colgroup>
            <thead class="bg-surface-secondary">
              <tr>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider whitespace-nowrap">
                  Template Name
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider whitespace-nowrap">
                  Destination
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider whitespace-nowrap">
                  Gateway
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider whitespace-nowrap">
                  Interface
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider whitespace-nowrap">
                  Metric
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider whitespace-nowrap">
                  Network
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider whitespace-nowrap">
                  Assignments
                </th>
                <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider whitespace-nowrap">
                  Actions
                </th>
              </tr>
            </thead>
            <tbody class="bg-surface divide-y divide-border">
              <tr
                v-for="template in templates"
                :key="template.id"
                class="hover:bg-surface-tertiary transition-colors align-top"
              >
                <td class="px-6 py-4">
                  <div class="text-sm font-medium text-text break-words">
                    {{ template.template_name }}
                  </div>
                  <div
                    v-if="template.description"
                    class="text-xs text-text-secondary whitespace-pre-line break-words mt-1"
                  >
                    {{ template.description }}
                  </div>
                </td>
                <td class="px-6 py-4">
                  <code class="text-sm font-mono text-text break-all">
                    {{ template.destination_cidr }}
                  </code>
                </td>
                <td class="px-6 py-4">
                  <code v-if="template.gateway" class="text-sm font-mono text-text break-all">
                    {{ template.gateway }}
                  </code>
                  <span v-else class="text-sm text-text-tertiary italic">N/A</span>
                </td>
                <td class="px-6 py-4">
                  <span v-if="template.interface_name" class="inline-flex items-center px-2.5 py-0.5 rounded-md text-xs font-medium bg-surface-tertiary text-text border border-border break-all">
                    {{ template.interface_name }}
                  </span>
                  <span v-else class="text-sm text-text-tertiary italic">N/A</span>
                </td>
                <td class="px-6 py-4 text-sm text-text">
                  {{ template.metric || '-' }}
                </td>
                <td class="px-6 py-4">
                  <!-- v0.9.0.11: render the multi-network list. Prefer
                       template.network_ids (junction); fall back to the
                       legacy single destination_network_id when junction
                       is empty. Stacks vertically, one network per line,
                       so multi-network templates are immediately visible. -->
                  <template v-if="(template.network_ids?.length || 0) > 0">
                    <div class="flex flex-col gap-0.5">
                      <span
                        v-for="nid in template.network_ids"
                        :key="nid"
                        class="text-sm text-text break-words"
                      >
                        {{ getNetworkName(nid) || nid }}
                      </span>
                    </div>
                  </template>
                  <span v-else-if="getNetworkName(template.destination_network_id)" class="text-sm text-text break-words">
                    {{ getNetworkName(template.destination_network_id) }}
                  </span>
                  <span v-else class="text-sm text-text-tertiary italic">-</span>
                </td>
                <td class="px-6 py-4 text-sm text-text">
                  <!-- v0.9.0.11: column header already says "Assignments";
                       the redundant " assignments" badge text is removed,
                       just the count. Frees horizontal space + stops the
                       badge from spilling into the Network column. -->
                  {{ template.assignment_count || 0 }}
                </td>
                <td class="px-6 py-4 text-right text-sm font-medium space-x-2 whitespace-nowrap">
                  <button
                    @click="openEditModal(template)"
                    class="text-info-600 hover:text-info-900 dark:text-info-400 dark:hover:text-info-300"
                  >
                    <PencilIcon class="h-5 w-5" />
                  </button>
                  <button
                    @click="confirmDelete(template)"
                    class="text-error-600 hover:text-error-900 dark:text-error-400 dark:hover:text-error-300"
                  >
                    <TrashIcon class="h-5 w-5" />
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
          <div class="px-6 py-4 border-t border-border">
            <div class="flex items-center justify-between">
              <span class="text-sm text-text-secondary">
                {{ templates.length }} item(s)
              </span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Validation Error Modal -->
    <TransitionRoot appear :show="showValidationError" as="template">
      <Dialog as="div" @close="showValidationError = false" class="relative z-50">
        <TransitionChild
          as="template"
          enter="duration-300 ease-out"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="duration-200 ease-in"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-overlay" />
        </TransitionChild>

        <div class="fixed inset-0 overflow-y-auto">
          <div class="flex min-h-full items-center justify-center p-4 text-center">
            <TransitionChild
              as="template"
              enter="duration-300 ease-out"
              enter-from="opacity-0 scale-95"
              enter-to="opacity-100 scale-100"
              leave="duration-200 ease-in"
              leave-from="opacity-100 scale-100"
              leave-to="opacity-0 scale-95"
            >
              <DialogPanel class="w-full max-w-md transform overflow-hidden rounded-2xl card p-6 text-left align-middle shadow-xl transition-all">
                <div class="flex items-start space-x-3">
                  <div class="flex-shrink-0">
                    <ExclamationTriangleIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" />
                  </div>
                  <div class="flex-1">
                    <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-text">
                      Validation Error
                    </DialogTitle>
                    <div class="mt-2">
                      <p class="text-sm text-text whitespace-pre-line">
                        {{ validationErrorMessage }}
                      </p>
                    </div>
                  </div>
                </div>

                <div class="mt-6 flex justify-end">
                  <button
                    type="button"
                    @click="showValidationError = false"
                    class="inline-flex items-center px-4 py-2 text-sm font-medium text-white bg-primary-600 border border-transparent rounded-lg hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
                  >
                    OK
                  </button>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- Create/Edit Modal -->
    <TransitionRoot appear :show="isModalOpen" as="template">
      <Dialog as="div" @close="closeModal" class="relative z-50">
        <TransitionChild
          as="template"
          enter="duration-300 ease-out"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="duration-200 ease-in"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-overlay" />
        </TransitionChild>

        <div class="fixed inset-0 overflow-y-auto">
          <div class="flex min-h-full items-center justify-center p-4 text-center">
            <TransitionChild
              as="template"
              enter="duration-300 ease-out"
              enter-from="opacity-0 scale-95"
              enter-to="opacity-100 scale-100"
              leave="duration-200 ease-in"
              leave-from="opacity-100 scale-100"
              leave-to="opacity-0 scale-95"
            >
              <!-- overflow-visible (not overflow-hidden) so the Network
                   Listbox dropdown is not clipped by the panel. Rounded
                   corners are unaffected. -->
              <DialogPanel class="w-full max-w-2xl transform overflow-visible rounded-2xl card p-6 text-left align-middle shadow-xl transition-all">
                <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-text">
                  {{ isEditMode ? 'Edit Route Template' : 'Create Route Template' }}
                </DialogTitle>

                <form @submit.prevent="handleSubmit" class="mt-6 space-y-4">
                  <!-- Template Name -->
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">
                      Template Name <span class="text-error-500">*</span>
                    </label>
                    <input
                      v-model="formData.template_name"
                      type="text"
                      required
                      class="w-full px-3 py-2 border border-border rounded-lg bg-surface text-text focus:ring-2 focus:ring-primary-500 focus:border-transparent"
                      placeholder="e.g., Corporate Network Route"
                    />
                  </div>

                  <!-- Description -->
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">
                      Description
                    </label>
                    <textarea
                      v-model="formData.description"
                      rows="2"
                      class="w-full px-3 py-2 border border-border rounded-lg bg-surface text-text focus:ring-2 focus:ring-primary-500 focus:border-transparent"
                      placeholder="Optional description for this route template"
                    ></textarea>
                  </div>

                  <!-- Networks (multi-select) -- PRIMARY destination picker.
                       When N networks chosen, the template expands to N
                       kernel routes per agent (via route_template_networks
                       junction + agent_routes_expanded view Path A). -->
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">
                      Networks
                    </label>
                    <Listbox v-model="formData.network_ids" multiple>
                      <div class="relative w-full">
                        <ListboxButton class="inline-flex w-full justify-between gap-x-1.5 rounded-lg bg-surface px-3 py-2 text-sm font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary focus:ring-2 focus:ring-primary-500">
                          <span :class="formData.network_ids?.length ? '' : 'text-text-secondary'">
                            {{ getNetworksLabel }}
                          </span>
                          <ChevronDownIcon class="-mr-1 size-5 text-text-secondary" aria-hidden="true" />
                        </ListboxButton>
                        <transition
                          enter-active-class="transition ease-out duration-100"
                          enter-from-class="transform opacity-0 scale-95"
                          enter-to-class="transform opacity-100 scale-100"
                          leave-active-class="transition ease-in duration-75"
                          leave-from-class="transform opacity-100 scale-100"
                          leave-to-class="transform opacity-0 scale-95"
                        >
                          <ListboxOptions class="absolute left-0 right-0 z-10 mt-2 origin-top-left rounded-md card shadow-lg max-h-60 overflow-auto focus:outline-none">
                            <ListboxOption v-for="network in networks" :key="network.id" :value="network.id" v-slot="{ active, selected }">
                              <div :class="[active ? 'bg-surface-tertiary' : '', 'cursor-pointer select-none relative py-2 pl-3 pr-9']">
                                <span :class="[selected ? 'font-semibold' : 'font-normal', 'block truncate']">
                                  {{ network.network_name }} ({{ network.network_cidr }})
                                </span>
                                <CheckIcon v-if="selected" class="absolute inset-y-0 right-0 flex items-center pr-3 h-5 w-5 text-primary-600 dark:text-primary-400" />
                              </div>
                            </ListboxOption>
                          </ListboxOptions>
                        </transition>
                      </div>
                    </Listbox>
                    <p class="mt-1 text-xs text-text-secondary">
                      Pick one or more networks. The template will install one route per network on every assigned agent.
                    </p>
                  </div>

                  <!-- Custom Destination CIDR (FALLBACK, only when no Networks
                       picked). Disambiguates the v0.9.0.10 "is it network or
                       CIDR?" confusion: Networks is the primary mechanism;
                       Custom CIDR exists only for one-off routes that don't
                       fit a defined Network. -->
                  <div v-if="!formData.network_ids?.length">
                    <label class="block text-sm font-medium text-text mb-1">
                      Custom Destination CIDR
                      <span class="text-xs text-text-tertiary font-normal">(only used when no Networks selected)</span>
                    </label>
                    <input
                      v-model="formData.destination_cidr"
                      type="text"
                      class="w-full px-3 py-2 border border-border rounded-lg bg-surface text-text font-mono focus:ring-2 focus:ring-primary-500 focus:border-transparent"
                      placeholder="e.g., 10.0.0.0/8"
                    />
                    <p class="mt-1 text-xs text-text-secondary">
                      Use this for one-off routes (e.g. <code class="px-1 bg-surface-tertiary rounded">192.168.1.0/24</code>) where none of the defined Networks fit.
                    </p>
                  </div>

                  <!-- Gateway IP -->
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">
                      Gateway IP
                    </label>
                    <input
                      v-model="formData.gateway"
                      type="text"
                      :class="[
                        'w-full px-3 py-2 border rounded-lg bg-surface text-text font-mono focus:ring-2 focus:border-transparent',
                        gatewayError ? 'border-error-500 dark:border-error-500 focus:ring-error-500' : 'border-border focus:ring-primary-500'
                      ]"
                      placeholder="e.g., 192.168.1.1 or 2001:db8::1"
                    />
                    <p v-if="gatewayError" class="mt-1 text-xs text-primary-600 dark:text-primary-400">{{ gatewayError }}</p>
                    <p v-else class="mt-1 text-xs text-text-secondary">IPv4 or IPv6 address</p>
                  </div>

                  <!-- Interface Name -->
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">
                      Interface Name
                    </label>
                    <input
                      v-model="formData.interface_name"
                      type="text"
                      class="w-full px-3 py-2 border border-border rounded-lg bg-surface text-text focus:ring-2 focus:ring-primary-500 focus:border-transparent"
                      placeholder="e.g., eth0, wg0"
                    />
                  </div>

                  <!-- Metric -->
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">
                      Metric
                    </label>
                    <NumberInput
                      v-model="formData.metric"
                      :min="0"
                      :max="999"
                      placeholder="0"
                    />
                    <p class="mt-1 text-xs text-text-secondary">Lower values have higher priority (0-999)</p>
                  </div>

                  <!-- (v0.9.0.11) Network selection moved up to the
                       Networks multi-select above; the old single-select
                       Network listbox is removed. Existing templates with a
                       single destination_network_id are backfilled into the
                       multi-select on load. -->


                  <!-- Form Actions -->
                  <div class="mt-6 flex justify-end space-x-3">
                    <button
                      type="button"
                      @click="closeModal"
                      class="px-4 py-2 text-sm font-medium text-text bg-surface border border-border rounded-lg hover:bg-surface-tertiary focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
                    >
                      Cancel
                    </button>
                    <button
                      type="submit"
                      :disabled="isSaving"
                      class="inline-flex items-center px-4 py-2 text-sm font-medium text-white bg-primary-600 border border-transparent rounded-lg hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
                    >
                      <ArrowPathIcon v-if="isSaving" class="h-4 w-4 mr-2 animate-spin" />
                      {{ isSaving ? 'Saving...' : (isEditMode ? 'Update Template' : 'Create Template') }}
                    </button>
                  </div>
                </form>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import {
  listRouteTemplates,
  createRouteTemplate,
  updateRouteTemplate,
  deleteRouteTemplate,
  listNetworks,
  type RouteTemplate,
  type Network
} from '@/services/routingApi'
import { useDialog } from '@/composables/useDialog'
import { useToast } from '@/composables/useToast'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionRoot,
  TransitionChild,
  Listbox,
  ListboxButton,
  ListboxOptions,
  ListboxOption
} from '@headlessui/vue'
import {
  MapIcon,
  PlusIcon,
  ArrowPathIcon,
  PencilIcon,
  TrashIcon,
  GlobeAltIcon,
  ServerIcon,
  ArrowsRightLeftIcon,
  ChevronUpIcon,
  ChevronDownIcon,
  CheckIcon,
  ExclamationTriangleIcon,
  Square3Stack3DIcon,
  CircleStackIcon,
  DocumentDuplicateIcon,
  CheckCircleIcon,
  InformationCircleIcon
} from '@heroicons/vue/24/outline'
import { isValidIP } from '@/utils/ipValidation'
import NumberInput from '@/components/ui/NumberInput.vue'

const { showConfirm } = useDialog()
const { showToast } = useToast()

interface RouteTemplateExtended extends RouteTemplate {
  assignment_count?: number
}

const templates = ref<RouteTemplateExtended[]>([])
const networks = ref<Network[]>([])
const loading = ref(false)
const isSaving = ref(false)
const isModalOpen = ref(false)
const isEditMode = ref(false)
const currentEditId = ref<string | null>(null)

// Validation error modal state
const showValidationError = ref(false)
const validationErrorMessage = ref('')

const formData = ref({
  template_name: '',
  description: '',
  destination_cidr: '',
  gateway: '',
  interface_name: '',
  metric: 0,
  // v0.9.0.11: network_ids is the multi-select destination set. When
  // populated, destination_cidr is ignored on submit. destination_network_id
  // is retained for one-shot back-compat read from older templates but the
  // junction (network_ids -> route_template_networks) is the canonical
  // source written to the backend.
  network_ids: [] as string[],
  destination_network_id: null as string | null,
  routing_table_id: 0, // Main routing table (0-252 allowed by DB constraint)
  failover_enabled: false,
  failover_gateway: '',
  health_check_enabled: false,
  health_check_interval: 30,
  health_check_timeout: 5,
  tags: [] as string[],
  is_active: true
})

// Stat card computeds
const activeTemplateCount = computed(() => templates.value.filter(t => t.is_active !== false).length)
const networksCoveredCount = computed(() => {
  const networkIds = new Set<string>()
  templates.value.forEach(t => {
    // Count both: legacy single destination_network_id AND multi network_ids
    if (t.destination_network_id) networkIds.add(t.destination_network_id)
    ;(t.network_ids || []).forEach((id: string) => networkIds.add(id))
  })
  return networkIds.size
})

// Multi-select label: "Select networks..." | "AcmeLAN" | "AcmeLAN, ProdVPN" |
// "3 networks selected" (>3 abbreviates to a count to keep the button compact).
const getNetworksLabel = computed(() => {
  const ids = formData.value.network_ids || []
  if (!ids.length) return 'Select networks...'
  if (ids.length > 3) return `${ids.length} networks selected`
  return ids
    .map(id => {
      const n = networks.value.find(x => x.id === id)
      return n ? n.network_name : '?'
    })
    .join(', ')
})

// IP validation computed properties
const gatewayError = computed(() => {
  if (!formData.value.gateway || formData.value.gateway.trim() === '') return ''
  return isValidIP(formData.value.gateway) ? '' : 'Invalid IP address (IPv4 or IPv6)'
})

const failoverGatewayError = computed(() => {
  if (!formData.value.failover_gateway || formData.value.failover_gateway.trim() === '') return ''
  return isValidIP(formData.value.failover_gateway) ? '' : 'Invalid IP address (IPv4 or IPv6)'
})

function showValidationModal(message: string) {
  validationErrorMessage.value = message
  showValidationError.value = true
}

function getNetworkName(networkId: string | null | undefined): string {
  if (!networkId) return ''
  const network = networks.value.find(n => n.id === networkId)
  return network?.network_name || ''
}

async function loadTemplates() {
  loading.value = true
  try {
    templates.value = await listRouteTemplates()
  } catch (error) {
    console.error('Failed to load templates:', error)
  } finally {
    loading.value = false
  }
}

async function loadNetworks() {
  try {
    networks.value = await listNetworks()
  } catch (error) {
    console.error('Failed to load networks:', error)
  }
}

function openCreateModal() {
  isEditMode.value = false
  currentEditId.value = null
  formData.value = {
    template_name: '',
    description: '',
    destination_cidr: '',
    gateway: '',
    interface_name: '',
    metric: 0,
    network_ids: [],
    destination_network_id: null,
    routing_table_id: 0, // Main routing table (0-252 allowed by DB constraint)
    failover_enabled: false,
    failover_gateway: '',
    health_check_enabled: false,
    health_check_interval: 30,
    health_check_timeout: 5,
    tags: [],
    is_active: true
  }
  isModalOpen.value = true
}

function openEditModal(template: RouteTemplateExtended) {
  isEditMode.value = true
  currentEditId.value = template.id
  // v0.9.0.11: prefer template.network_ids (junction-hydrated); fall back to
  // the legacy single destination_network_id so older templates still show
  // their network pre-selected in the multi-select.
  const initialNetworkIds: string[] =
    (template.network_ids && template.network_ids.length > 0)
      ? [...template.network_ids]
      : (template.destination_network_id ? [template.destination_network_id] : [])
  formData.value = {
    template_name: template.template_name,
    description: template.description || '',
    destination_cidr: template.destination_cidr || '',
    gateway: template.gateway || '',
    interface_name: template.interface_name || '',
    metric: template.metric,
    network_ids: initialNetworkIds,
    destination_network_id: template.destination_network_id || null,
    routing_table_id: template.routing_table_id || 0, // Main routing table (0-252 allowed by DB constraint)
    failover_enabled: template.failover_enabled || false,
    failover_gateway: template.failover_gateway || '',
    health_check_enabled: template.health_check_enabled || false,
    health_check_interval: template.health_check_interval || 30,
    health_check_timeout: template.health_check_timeout || 5,
    tags: template.tags || [],
    is_active: template.is_active !== undefined ? template.is_active : true
  }
  isModalOpen.value = true
}

function closeModal() {
  isModalOpen.value = false
}

async function handleSubmit() {
  // Validate template name
  if (!formData.value.template_name) {
    showValidationModal('Please fill in Template Name')
    return
  }

  // v0.9.0.11: at least ONE of Networks OR Custom CIDR must be set. Networks
  // wins if both are set (Custom CIDR field is hidden in that case anyway).
  const hasNetworks = (formData.value.network_ids?.length || 0) > 0
  const hasCidr = !!formData.value.destination_cidr && formData.value.destination_cidr.trim() !== ''

  if (!hasNetworks && !hasCidr) {
    showValidationModal('Please pick one or more Networks, or enter a Custom Destination CIDR.\n\nThe template needs at least one destination.')
    return
  }

  // Validate Gateway IP if provided
  if (formData.value.gateway && formData.value.gateway.trim() !== '') {
    if (!isValidIP(formData.value.gateway)) {
      showValidationModal('Invalid Gateway IP address.\n\nPlease enter a valid IPv4 or IPv6 address.')
      return
    }
  }

  // Validate Failover Gateway IP if provided
  if (formData.value.failover_gateway && formData.value.failover_gateway.trim() !== '') {
    if (!isValidIP(formData.value.failover_gateway)) {
      showValidationModal('Invalid Failover Gateway IP address.\n\nPlease enter a valid IPv4 or IPv6 address.')
      return
    }
  }

  isSaving.value = true
  try {
    // v0.9.0.11 payload shape:
    //   - network_ids (multi) is sent if non-empty -> backend writes
    //     route_template_networks junction; view fans out one route per
    //     network per agent assignment.
    //   - destination_network_id is intentionally NOT sent on multi-network
    //     templates (the backend nulls it anyway when network_ids is set,
    //     to keep the agent_routes_expanded Path A/Path B selector clean).
    //   - destination_cidr is only sent when NO networks are picked.
    const payload = {
      template_name: formData.value.template_name,
      description: formData.value.description || '',
      network_ids: hasNetworks ? formData.value.network_ids : [],
      destination_cidr: hasNetworks ? null : (formData.value.destination_cidr || null),
      destination_network_id: null,
      gateway: (formData.value.gateway && formData.value.gateway.trim() !== '') ? formData.value.gateway : null,
      interface_name: (formData.value.interface_name && formData.value.interface_name.trim() !== '') ? formData.value.interface_name : null,
      metric: formData.value.metric || 0,
      routing_table_id: formData.value.routing_table_id,
      failover_enabled: formData.value.failover_enabled,
      failover_gateway: (formData.value.failover_gateway && formData.value.failover_gateway.trim() !== '') ? formData.value.failover_gateway : null,
      health_check_enabled: formData.value.health_check_enabled,
      health_check_interval: formData.value.health_check_interval,
      health_check_timeout: formData.value.health_check_timeout,
      tags: formData.value.tags || [],
      is_active: formData.value.is_active
    }

    if (isEditMode.value && currentEditId.value) {
      await updateRouteTemplate(currentEditId.value, payload)
    } else {
      await createRouteTemplate(payload)
    }
    await loadTemplates()
    closeModal()
  } catch (error) {
    console.error('Failed to save template:', error)
    showValidationModal(`Failed to ${isEditMode.value ? 'update' : 'create'} template.\n\nPlease check the console for details.`)
  } finally {
    isSaving.value = false
  }
}

async function confirmDelete(template: RouteTemplateExtended) {
  const confirmed = await showConfirm({
    title: 'Delete Template',
    message: `Are you sure you want to delete template "${template.template_name}"? This action cannot be undone.`,
    confirmText: 'Delete',
    cancelText: 'Cancel',
    danger: true
  })
  if (!confirmed) return

  try {
    await deleteRouteTemplate(template.id)
    await loadTemplates()
  } catch (error) {
    console.error('Failed to delete template:', error)
    showToast('Failed to delete template', 'error')
  }
}

// REVERTED in v0.9.0.10: the v0.9.0.9 auto-fill watcher copied the chosen
// network's CIDR into destination_cidr, which then collided with the
// "exactly ONE of (network_id, cidr) must be set" validation -> Edit-Save
// always errored. Picking a network is a self-contained choice; the form
// passes destination_network_id and leaves destination_cidr empty.

onMounted(() => {
  loadTemplates()
  loadNetworks()
})
</script>

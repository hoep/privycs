<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Modern Clean Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-gradient-to-br from-info-600 to-cyan-600 rounded-lg flex items-center justify-center">
                <GlobeAltIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
                  Connectivity
                </h1>
                <p class="text-sm text-gray-600 dark:text-gray-400">
                  Manage networks, routing templates, and agent assignments
                </p>
              </div>
            </div>
          </div>
          <button
            @click="openCreateModal"
            class="inline-flex items-center px-4 py-2 border border-transparent rounded-lg text-sm font-medium text-white bg-info-600 hover:bg-info-700"
          >
            <PlusIcon class="h-5 w-5 mr-2" />
            Create Assignment
          </button>
        </div>

        <!-- Tabs -->
        <div class="mt-6">
          <nav class="flex space-x-8">
            <router-link
              to="/connectivity/networks"
              :class="[
                $route.path === '/connectivity/networks'
                  ? 'text-info-600 dark:text-info-400 font-semibold bg-info-50 dark:bg-info-900/20'
                  : 'text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300',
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
                  ? 'text-info-600 dark:text-info-400 font-semibold bg-info-50 dark:bg-info-900/20'
                  : 'text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300',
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
                  ? 'text-info-600 dark:text-info-400 font-semibold bg-info-50 dark:bg-info-900/20'
                  : 'text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300',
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
                  ? 'text-info-600 dark:text-info-400 font-semibold bg-info-50 dark:bg-info-900/20'
                  : 'text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300',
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
                  ? 'text-info-600 dark:text-info-400 font-semibold bg-info-50 dark:bg-info-900/20'
                  : 'text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <ArrowsRightLeftIcon class="h-4 w-4" />
              <span>Assignments</span>
            </router-link>
          </nav>
        </div>
      </div>
    </div>

    <!-- Main Content -->
    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Filters -->
      <div class="bg-white dark:bg-gray-800 rounded-lg shadow-sm border border-gray-200 dark:border-gray-700 p-4 mb-6">
        <div class="grid grid-cols-3 gap-4">
          <!-- Filter by Template -->
          <div>
            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">Filter by Template</label>
            <Listbox v-model="filters.templateId">
              <div class="relative w-full">
                <ListboxButton class="inline-flex w-full justify-between gap-x-1.5 rounded-lg bg-white dark:bg-gray-700 px-3 py-2 text-sm font-medium text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600">
                  <span :class="filters.templateId ? '' : 'text-gray-500 dark:text-gray-400'">
                    {{ getTemplateFilterLabel }}
                  </span>
                  <ChevronDownIcon class="-mr-1 size-5 text-gray-500 dark:text-gray-400" />
                </ListboxButton>
                <transition
                  enter-active-class="transition ease-out duration-100"
                  enter-from-class="transform opacity-0 scale-95"
                  enter-to-class="transform opacity-100 scale-100"
                  leave-active-class="transition ease-in duration-75"
                  leave-from-class="transform opacity-100 scale-100"
                  leave-to-class="transform opacity-0 scale-95"
                >
                  <ListboxOptions class="absolute left-0 right-0 z-10 mt-2 origin-top-left rounded-md bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700 shadow-lg max-h-60 overflow-auto focus:outline-none">
                    <ListboxOption :value="null" v-slot="{ active, selected }">
                      <div :class="[active ? 'bg-gray-100 dark:bg-gray-700' : '', 'cursor-pointer select-none relative py-2 pl-3 pr-9']">
                        <span :class="[selected ? 'font-semibold' : 'font-normal', 'block truncate text-gray-500 dark:text-gray-400']">
                          All Templates
                        </span>
                        <CheckIcon v-if="selected" class="absolute inset-y-0 right-0 flex items-center pr-3 h-5 w-5 text-info-600 dark:text-info-400" />
                      </div>
                    </ListboxOption>
                    <ListboxOption v-for="template in templates" :key="template.id" :value="template.id" v-slot="{ active, selected }">
                      <div :class="[active ? 'bg-gray-100 dark:bg-gray-700' : '', 'cursor-pointer select-none relative py-2 pl-3 pr-9']">
                        <span :class="[selected ? 'font-semibold' : 'font-normal', 'block truncate']">
                          {{ template.template_name }}
                        </span>
                        <CheckIcon v-if="selected" class="absolute inset-y-0 right-0 flex items-center pr-3 h-5 w-5 text-info-600 dark:text-info-400" />
                      </div>
                    </ListboxOption>
                  </ListboxOptions>
                </transition>
              </div>
            </Listbox>
          </div>

          <!-- Filter by Group -->
          <div>
            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">Filter by Group</label>
            <Listbox v-model="filters.groupId">
              <div class="relative w-full">
                <ListboxButton class="inline-flex w-full justify-between gap-x-1.5 rounded-lg bg-white dark:bg-gray-700 px-3 py-2 text-sm font-medium text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600">
                  <span :class="filters.groupId ? '' : 'text-gray-500 dark:text-gray-400'">
                    {{ getGroupFilterLabel }}
                  </span>
                  <ChevronDownIcon class="-mr-1 size-5 text-gray-500 dark:text-gray-400" />
                </ListboxButton>
                <transition
                  enter-active-class="transition ease-out duration-100"
                  enter-from-class="transform opacity-0 scale-95"
                  enter-to-class="transform opacity-100 scale-100"
                  leave-active-class="transition ease-in duration-75"
                  leave-from-class="transform opacity-100 scale-100"
                  leave-to-class="transform opacity-0 scale-95"
                >
                  <ListboxOptions class="absolute left-0 right-0 z-10 mt-2 origin-top-left rounded-md bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700 shadow-lg max-h-60 overflow-auto focus:outline-none">
                    <ListboxOption :value="null" v-slot="{ active, selected }">
                      <div :class="[active ? 'bg-gray-100 dark:bg-gray-700' : '', 'cursor-pointer select-none relative py-2 pl-3 pr-9']">
                        <span :class="[selected ? 'font-semibold' : 'font-normal', 'block truncate text-gray-500 dark:text-gray-400']">
                          All Groups
                        </span>
                        <CheckIcon v-if="selected" class="absolute inset-y-0 right-0 flex items-center pr-3 h-5 w-5 text-info-600 dark:text-info-400" />
                      </div>
                    </ListboxOption>
                    <ListboxOption v-for="group in groups" :key="group.id" :value="group.id" v-slot="{ active, selected }">
                      <div :class="[active ? 'bg-gray-100 dark:bg-gray-700' : '', 'cursor-pointer select-none relative py-2 pl-3 pr-9']">
                        <span :class="[selected ? 'font-semibold' : 'font-normal', 'block truncate']">
                          {{ group.group_name }}
                        </span>
                        <CheckIcon v-if="selected" class="absolute inset-y-0 right-0 flex items-center pr-3 h-5 w-5 text-info-600 dark:text-info-400" />
                      </div>
                    </ListboxOption>
                  </ListboxOptions>
                </transition>
              </div>
            </Listbox>
          </div>

          <!-- Filter by Status -->
          <div class="flex items-end">
            <button @click="applyFilters" class="w-full px-4 py-2 bg-info-600 text-white rounded-lg hover:bg-info-700">
              Apply Filters
            </button>
          </div>
        </div>
      </div>

      <!-- Assignments Table -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
        <div class="p-6 border-b border-gray-200 dark:border-gray-700">
          <div class="flex items-center justify-between">
            <div>
              <h3 class="text-lg font-semibold text-gray-900 dark:text-white">Assignments</h3>
              <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ assignments.length }} assignment(s)</p>
            </div>
            <button @click="loadAssignments" :disabled="loading" class="inline-flex items-center px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-lg text-sm font-medium text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-700 hover:bg-gray-50 dark:hover:bg-gray-600 disabled:opacity-50">
              <ArrowPathIcon :class="['h-4 w-4 mr-2', loading ? 'animate-spin' : '']" />
              Refresh
            </button>
          </div>
        </div>

        <!-- Loading -->
        <div v-if="loading" class="p-12 text-center">
          <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-info-600 mx-auto"></div>
          <p class="mt-4 text-gray-500 dark:text-gray-400">Loading assignments...</p>
        </div>

        <!-- Empty State -->
        <div v-else-if="assignments.length === 0" class="p-12 text-center">
          <ArrowsRightLeftIcon class="mx-auto h-12 w-12 text-gray-400" />
          <h3 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">No route assignments</h3>
          <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Assign route templates to agents or groups.</p>
          <div class="mt-6">
            <button @click="openCreateModal" class="inline-flex items-center px-4 py-2 border border-transparent rounded-lg text-sm font-medium text-white bg-info-600 hover:bg-info-700">
              <PlusIcon class="h-4 w-4 mr-2" />
              Create First Assignment
            </button>
          </div>
        </div>

        <!-- Assignments Table -->
        <div v-else class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
            <thead class="bg-gray-50 dark:bg-gray-900/50">
              <tr>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">Route Template</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">Target Type</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">Target</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">Status</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">Created</th>
                <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">Actions</th>
              </tr>
            </thead>
            <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
              <tr v-for="assignment in assignments" :key="assignment.id" class="hover:bg-gray-50 dark:hover:bg-gray-700/50 transition-colors">
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="text-sm font-medium text-gray-900 dark:text-white">{{ assignment.template_name }}</div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span :class="[
                    'inline-flex items-center px-2.5 py-0.5 rounded-md text-xs font-medium',
                    assignment.target_type === 'agent' ? 'bg-info-100 text-info-800 dark:bg-info-900/30 dark:text-info-300' :
                    'bg-secondary-100 text-secondary-800 dark:bg-secondary-900/30 dark:text-secondary-300'
                  ]">
                    {{ assignment.target_type === 'agent' ? 'Server/Agent' : 'Group' }}
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-700 dark:text-gray-300">
                  {{ assignment.target_name }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span :class="[
                    'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium',
                    assignment.enabled ? 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-300' : 'bg-gray-100 text-gray-800 dark:bg-gray-900/30 dark:text-gray-300'
                  ]">
                    <span :class="['w-1.5 h-1.5 rounded-full mr-1.5', assignment.enabled ? 'bg-success-500' : 'bg-gray-400']"></span>
                    {{ assignment.enabled ? 'Enabled' : 'Disabled' }}
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-xs text-gray-500 dark:text-gray-400">
                  {{ formatDate(assignment.created_at) }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium space-x-2">
                  <button @click="openEditModal(assignment)" class="text-info-600 hover:text-info-900 dark:text-info-400">
                    <PencilIcon class="h-5 w-5" />
                  </button>
                  <button
                    @click="toggleAssignment(assignment.id, !assignment.enabled)"
                    :class="assignment.enabled ? 'text-warning-600 hover:text-warning-900 dark:text-warning-400' : 'text-success-600 hover:text-success-900 dark:text-success-400'"
                    :title="assignment.enabled ? 'Disable assignment' : 'Enable assignment'"
                  >
                    <PauseCircleIcon v-if="assignment.enabled" class="h-5 w-5" />
                    <PlayCircleIcon v-else class="h-5 w-5" />
                  </button>
                  <button @click="confirmDelete(assignment)" class="text-error-600 hover:text-error-900 dark:text-error-400">
                    <TrashIcon class="h-5 w-5" />
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>

    <!-- Create Modal -->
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
          <div class="fixed inset-0 bg-black/30" />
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
              <DialogPanel class="w-full max-w-2xl transform overflow-hidden rounded-2xl bg-white dark:bg-gray-800 p-6 text-left align-middle shadow-xl transition-all">
                <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-gray-900 dark:text-white">
                  {{ isEditMode ? 'Edit Route Assignment' : 'Create Route Assignment' }}
                </DialogTitle>

                <form @submit.prevent="handleSubmit" class="mt-6 space-y-4">
                  <!-- Route Template -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                      Route Template <span class="text-error-500">*</span>
                    </label>
                    <Listbox v-model="formData.route_template_id">
                      <div class="relative w-full">
                        <ListboxButton class="inline-flex w-full justify-between gap-x-1.5 rounded-lg bg-white dark:bg-gray-700 px-3 py-2 text-sm font-medium text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 focus:ring-2 focus:ring-info-500">
                          <span :class="formData.route_template_id ? '' : 'text-gray-500 dark:text-gray-400'">
                            {{ getTemplateLabel }}
                          </span>
                          <ChevronDownIcon class="-mr-1 size-5 text-gray-500 dark:text-gray-400" />
                        </ListboxButton>
                        <transition
                          enter-active-class="transition ease-out duration-100"
                          enter-from-class="transform opacity-0 scale-95"
                          enter-to-class="transform opacity-100 scale-100"
                          leave-active-class="transition ease-in duration-75"
                          leave-from-class="transform opacity-100 scale-100"
                          leave-to-class="transform opacity-0 scale-95"
                        >
                          <ListboxOptions class="absolute left-0 right-0 z-10 mt-2 origin-top-left rounded-md bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700 shadow-lg max-h-60 overflow-auto focus:outline-none">
                            <ListboxOption v-for="template in templates" :key="template.id" :value="template.id" v-slot="{ active, selected }">
                              <div :class="[active ? 'bg-gray-100 dark:bg-gray-700' : '', 'cursor-pointer select-none relative py-2 pl-3 pr-9']">
                                <span :class="[selected ? 'font-semibold' : 'font-normal', 'block truncate']">
                                  {{ template.template_name }}
                                </span>
                                <CheckIcon v-if="selected" class="absolute inset-y-0 right-0 flex items-center pr-3 h-5 w-5 text-info-600 dark:text-info-400" />
                              </div>
                            </ListboxOption>
                          </ListboxOptions>
                        </transition>
                      </div>
                    </Listbox>
                  </div>

                  <!-- Assignment Type -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                      Assignment Type <span class="text-error-500">*</span>
                    </label>
                    <Listbox v-model="formData.target_type">
                      <div class="relative w-full">
                        <ListboxButton class="inline-flex w-full justify-between gap-x-1.5 rounded-lg bg-white dark:bg-gray-700 px-3 py-2 text-sm font-medium text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 focus:ring-2 focus:ring-info-500">
                          <span :class="formData.target_type ? '' : 'text-gray-500 dark:text-gray-400'">
                            {{ formData.target_type === 'agent' ? 'Single Server/Agent' : formData.target_type === 'agent_group' ? 'Agent Group' : 'Select type...' }}
                          </span>
                          <ChevronDownIcon class="-mr-1 size-5 text-gray-500 dark:text-gray-400" />
                        </ListboxButton>
                        <transition
                          enter-active-class="transition ease-out duration-100"
                          enter-from-class="transform opacity-0 scale-95"
                          enter-to-class="transform opacity-100 scale-100"
                          leave-active-class="transition ease-in duration-75"
                          leave-from-class="transform opacity-100 scale-100"
                          leave-to-class="transform opacity-0 scale-95"
                        >
                          <ListboxOptions class="absolute left-0 right-0 z-10 mt-2 origin-top-left rounded-md bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700 shadow-lg focus:outline-none">
                            <ListboxOption value="agent" v-slot="{ active, selected }">
                              <div :class="[active ? 'bg-gray-100 dark:bg-gray-700' : '', 'cursor-pointer select-none relative py-2 pl-3 pr-9']">
                                <span :class="[selected ? 'font-semibold' : 'font-normal', 'block truncate']">
                                  Single Server/Agent
                                </span>
                                <CheckIcon v-if="selected" class="absolute inset-y-0 right-0 flex items-center pr-3 h-5 w-5 text-info-600 dark:text-info-400" />
                              </div>
                            </ListboxOption>
                            <ListboxOption value="agent_group" v-slot="{ active, selected }">
                              <div :class="[active ? 'bg-gray-100 dark:bg-gray-700' : '', 'cursor-pointer select-none relative py-2 pl-3 pr-9']">
                                <span :class="[selected ? 'font-semibold' : 'font-normal', 'block truncate']">
                                  Agent Group
                                </span>
                                <CheckIcon v-if="selected" class="absolute inset-y-0 right-0 flex items-center pr-3 h-5 w-5 text-info-600 dark:text-info-400" />
                              </div>
                            </ListboxOption>
                          </ListboxOptions>
                        </transition>
                      </div>
                    </Listbox>
                  </div>

                  <!-- Agent/Group Selection -->
                  <div v-if="formData.target_type === 'agent_group'">
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                      Agent Group <span class="text-error-500">*</span>
                    </label>
                    <Listbox v-model="formData.target_agent_group_id">
                      <div class="relative w-full">
                        <ListboxButton class="inline-flex w-full justify-between gap-x-1.5 rounded-lg bg-white dark:bg-gray-700 px-3 py-2 text-sm font-medium text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 focus:ring-2 focus:ring-info-500">
                          <span :class="formData.target_agent_group_id ? '' : 'text-gray-500 dark:text-gray-400'">
                            {{ getGroupLabelForm }}
                          </span>
                          <ChevronDownIcon class="-mr-1 size-5 text-gray-500 dark:text-gray-400" />
                        </ListboxButton>
                        <transition
                          enter-active-class="transition ease-out duration-100"
                          enter-from-class="transform opacity-0 scale-95"
                          enter-to-class="transform opacity-100 scale-100"
                          leave-active-class="transition ease-in duration-75"
                          leave-from-class="transform opacity-100 scale-100"
                          leave-to-class="transform opacity-0 scale-95"
                        >
                          <ListboxOptions class="absolute left-0 right-0 z-10 mt-2 origin-top-left rounded-md bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700 shadow-lg max-h-60 overflow-auto focus:outline-none">
                            <ListboxOption v-for="group in groups" :key="group.id" :value="group.id" v-slot="{ active, selected }">
                              <div :class="[active ? 'bg-gray-100 dark:bg-gray-700' : '', 'cursor-pointer select-none relative py-2 pl-3 pr-9']">
                                <span :class="[selected ? 'font-semibold' : 'font-normal', 'block truncate']">
                                  {{ group.group_name }}
                                </span>
                                <CheckIcon v-if="selected" class="absolute inset-y-0 right-0 flex items-center pr-3 h-5 w-5 text-info-600 dark:text-info-400" />
                              </div>
                            </ListboxOption>
                          </ListboxOptions>
                        </transition>
                      </div>
                    </Listbox>
                  </div>

                  <div v-else-if="formData.target_type === 'agent'">
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                      Server/Agent <span class="text-error-500">*</span>
                    </label>
                    <Listbox v-model="formData.target_agent_id">
                      <div class="relative w-full">
                        <ListboxButton class="inline-flex w-full justify-between gap-x-1.5 rounded-lg bg-white dark:bg-gray-700 px-3 py-2 text-sm font-medium text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 focus:ring-2 focus:ring-info-500">
                          <span :class="formData.target_agent_id ? '' : 'text-gray-500 dark:text-gray-400'">
                            {{ getAgentLabel }}
                          </span>
                          <ChevronDownIcon class="-mr-1 size-5 text-gray-500 dark:text-gray-400" />
                        </ListboxButton>
                        <transition
                          enter-active-class="transition ease-out duration-100"
                          enter-from-class="transform opacity-0 scale-95"
                          enter-to-class="transform opacity-100 scale-100"
                          leave-active-class="transition ease-in duration-75"
                          leave-from-class="transform opacity-100 scale-100"
                          leave-to-class="transform opacity-0 scale-95"
                        >
                          <ListboxOptions class="absolute left-0 right-0 z-10 mt-2 origin-top-left rounded-md bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700 shadow-lg max-h-60 overflow-auto focus:outline-none">
                            <ListboxOption v-for="agent in availableAgents" :key="agent.id" :value="agent.id" v-slot="{ active, selected }">
                              <div :class="[active ? 'bg-gray-100 dark:bg-gray-700' : '', 'cursor-pointer select-none relative py-2 pl-3 pr-9']">
                                <span :class="[selected ? 'font-semibold' : 'font-normal', 'block truncate']">
                                  {{ agent.name }}
                                </span>
                                <CheckIcon v-if="selected" class="absolute inset-y-0 right-0 flex items-center pr-3 h-5 w-5 text-info-600 dark:text-info-400" />
                              </div>
                            </ListboxOption>
                          </ListboxOptions>
                        </transition>
                      </div>
                    </Listbox>
                  </div>

                  <!-- Priority -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                      Priority
                    </label>
                    <input
                      v-model.number="formData.priority"
                      type="number"
                      min="0"
                      max="999"
                      class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-700 text-gray-900 dark:text-white focus:ring-2 focus:ring-info-500 focus:border-transparent"
                      placeholder="100"
                    />
                    <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Lower values have higher priority</p>
                  </div>

                  <!-- Enabled Toggle -->
                  <div class="flex items-center">
                    <input
                      v-model="formData.is_enabled"
                      type="checkbox"
                      id="is_enabled"
                      class="h-4 w-4 text-info-600 focus:ring-info-500 border-gray-300 rounded"
                    />
                    <label for="is_enabled" class="ml-2 block text-sm text-gray-700 dark:text-gray-300">
                      Assignment is enabled
                    </label>
                  </div>

                  <!-- Form Actions -->
                  <div class="mt-6 flex justify-end space-x-3">
                    <button
                      type="button"
                      @click="closeModal"
                      class="px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-700 border border-gray-300 dark:border-gray-600 rounded-lg hover:bg-gray-50 dark:hover:bg-gray-600 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-info-500"
                    >
                      Cancel
                    </button>
                    <button
                      type="submit"
                      :disabled="isSaving || !isFormValid"
                      class="inline-flex items-center px-4 py-2 text-sm font-medium text-white bg-info-600 border border-transparent rounded-lg hover:bg-info-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-info-500 disabled:opacity-50 disabled:cursor-not-allowed"
                    >
                      <ArrowPathIcon v-if="isSaving" class="h-4 w-4 mr-2 animate-spin" />
                      {{ isSaving ? (isEditMode ? 'Updating...' : 'Creating...') : (isEditMode ? 'Update Assignment' : 'Create Assignment') }}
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
  listRouteAssignments,
  createRouteAssignment,
  updateRouteAssignment,
  deleteRouteAssignment,
  listRouteTemplates,
  listAgentGroups,
  type RouteAssignment,
  type RouteTemplate,
  type AgentGroup
} from '@/services/routingApi'
import { apiRequest } from '@/config/api'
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
import { PlusIcon, ArrowPathIcon, TrashIcon, PencilIcon, GlobeAltIcon, MapIcon, ServerIcon, ArrowsRightLeftIcon, ChevronDownIcon, CheckIcon, PauseCircleIcon, PlayCircleIcon, Square3Stack3DIcon } from '@heroicons/vue/24/outline'

interface RouteAssignmentExtended extends RouteAssignment {
  template_name?: string
  target_name?: string
}

interface Agent {
  id: string
  name: string
}

const assignments = ref<RouteAssignmentExtended[]>([])
const templates = ref<RouteTemplate[]>([])
const groups = ref<AgentGroup[]>([])
const availableAgents = ref<Agent[]>([])
const loading = ref(false)
const isSaving = ref(false)
const isModalOpen = ref(false)
const isEditMode = ref(false)
const editingAssignmentId = ref<string | null>(null)

const filters = ref({
  templateId: null as string | null,
  groupId: null as string | null
})

const formData = ref({
  route_template_id: '',
  target_type: '' as 'agent' | 'agent_group' | '',
  target_agent_id: '',
  target_agent_group_id: '',
  priority: 100,
  is_enabled: true
})

const getTemplateFilterLabel = computed(() => {
  if (!filters.value.templateId) return 'All Templates'
  const template = templates.value.find(t => t.id === filters.value.templateId)
  return template?.template_name || 'All Templates'
})

const getGroupFilterLabel = computed(() => {
  if (!filters.value.groupId) return 'All Groups'
  const group = groups.value.find(g => g.id === filters.value.groupId)
  return group?.group_name || 'All Groups'
})

const getTemplateLabel = computed(() => {
  if (!formData.value.route_template_id) return 'Select template...'
  const template = templates.value.find(t => t.id === formData.value.route_template_id)
  return template?.template_name || 'Select template...'
})

const getAgentLabel = computed(() => {
  if (!formData.value.target_agent_id) return 'Select agent...'
  const agent = availableAgents.value.find(a => a.id === formData.value.target_agent_id)
  return agent?.name || 'Select agent...'
})

const getGroupLabelForm = computed(() => {
  if (!formData.value.target_agent_group_id) return 'Select group...'
  const group = groups.value.find(g => g.id === formData.value.target_agent_group_id)
  return group?.group_name || 'Select group...'
})

const isFormValid = computed(() => {
  if (!formData.value.route_template_id || !formData.value.target_type) return false
  if (formData.value.target_type === 'agent' && !formData.value.target_agent_id) return false
  if (formData.value.target_type === 'agent_group' && !formData.value.target_agent_group_id) return false
  return true
})

async function loadAssignments() {
  loading.value = true
  try {
    const rawAssignments = await listRouteAssignments()

    // Enrich assignments with template names and target names
    assignments.value = rawAssignments.map((assignment: RouteAssignment) => {
      const template = templates.value.find(t => t.id === assignment.route_template_id)
      let targetName = 'Unknown'

      if (assignment.target_type === 'agent') {
        const agent = availableAgents.value.find(a => a.id === assignment.agent_id)
        targetName = agent?.name || assignment.agent_id || 'Unknown Agent'
      } else if (assignment.target_type === 'agent_group') {
        const group = groups.value.find(g => g.id === assignment.agent_group_id)
        targetName = group?.group_name || 'Unknown Group'
      }

      return {
        ...assignment,
        template_name: template?.template_name || 'Unknown Template',
        target_name: targetName
      } as RouteAssignmentExtended
    })
  } catch (error) {
    console.error('Failed to load assignments:', error)
  } finally {
    loading.value = false
  }
}

async function loadTemplates() {
  try {
    templates.value = await listRouteTemplates()
  } catch (error) {
    console.error('Failed to load templates:', error)
  }
}

async function loadGroups() {
  try {
    groups.value = await listAgentGroups()
  } catch (error) {
    console.error('Failed to load groups:', error)
  }
}

async function loadAvailableAgents() {
  try {
    // Add Gateway/Server as first option for local routing
    availableAgents.value = [
      { id: 'gateway', name: 'Gateway (Local Server)' }
    ]

    // Load real agents from database
    const agentsData = await apiRequest('/api/agents', 'GET')
    const agents = agentsData.map((agent: any) => ({
      id: agent.id,
      name: agent.id
    }))

    availableAgents.value = [...availableAgents.value, ...agents]
  } catch (error) {
    console.error('Failed to load agents:', error)
    // Keep Gateway option even if agent loading fails
    availableAgents.value = [
      { id: 'gateway', name: 'Gateway (Local Server)' }
    ]
  }
}

function applyFilters() {
  loadAssignments()
}

function openCreateModal() {
  isEditMode.value = false
  editingAssignmentId.value = null
  formData.value = {
    route_template_id: '',
    target_type: '',
    target_agent_id: '',
    target_agent_group_id: '',
    priority: 100,
    is_enabled: true
  }
  isModalOpen.value = true
}

function openEditModal(assignment: RouteAssignmentExtended) {
  isEditMode.value = true
  editingAssignmentId.value = assignment.id
  formData.value = {
    route_template_id: assignment.route_template_id,
    target_type: assignment.target_type as 'agent' | 'agent_group',
    target_agent_id: assignment.agent_id || '',
    target_agent_group_id: assignment.agent_group_id || '',
    priority: 100,
    is_enabled: assignment.enabled
  }
  isModalOpen.value = true
}

function closeModal() {
  isModalOpen.value = false
  isEditMode.value = false
  editingAssignmentId.value = null
}

async function handleSubmit() {
  if (!isFormValid.value) return

  isSaving.value = true
  try {
    const payload: Partial<RouteAssignment> = {
      route_template_id: formData.value.route_template_id,
      target_type: formData.value.target_type as 'agent' | 'agent_group',
      agent_id: formData.value.target_type === 'agent' ? formData.value.target_agent_id : null,
      agent_group_id: formData.value.target_type === 'agent_group' ? formData.value.target_agent_group_id : null,
      enabled: formData.value.is_enabled
    }

    if (isEditMode.value && editingAssignmentId.value) {
      await updateRouteAssignment(editingAssignmentId.value, payload)
    } else {
      await createRouteAssignment(payload)
    }

    await loadAssignments()
    closeModal()
  } catch (error) {
    console.error('Failed to save assignment:', error)
    alert('Failed to save assignment. Please check the console for details.')
  } finally {
    isSaving.value = false
  }
}

async function toggleAssignment(id: string, is_enabled: boolean) {
  try {
    await updateRouteAssignment(id, { is_enabled })
    await loadAssignments()
  } catch (error) {
    console.error('Failed to toggle assignment:', error)
    alert('Failed to toggle assignment status.')
  }
}

async function confirmDelete(assignment: RouteAssignmentExtended) {
  if (confirm(`Are you sure you want to delete this assignment?\n\nThis action cannot be undone.`)) {
    try {
      await deleteRouteAssignment(assignment.id)
      await loadAssignments()
    } catch (error) {
      console.error('Failed to delete assignment:', error)
      alert('Failed to delete assignment. Please check the console for details.')
    }
  }
}

function formatDate(date: string): string {
  return new Date(date).toLocaleDateString()
}

onMounted(async () => {
  // Load templates, groups, and agents first (needed for enrichment)
  await Promise.all([
    loadTemplates(),
    loadGroups(),
    loadAvailableAgents()
  ])
  // Then load assignments with enriched data
  await loadAssignments()
})
</script>

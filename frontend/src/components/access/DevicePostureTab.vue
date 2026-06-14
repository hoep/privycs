<template>
  <div class="space-y-8">
    <!-- Section 1: Stat Cards (TOP) -->
    <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
      <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Compliant</p>
              <p class="mt-3 text-4xl font-bold text-success-600 dark:text-success-400 tabular-nums leading-tight">{{ summary.compliant }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                <CheckCircleIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">Devices passing all policy checks</p>
        </div>
        <div class="h-1 bg-success-500"></div>
      </div>
      <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Non-compliant</p>
              <p class="mt-3 text-4xl font-bold text-error-600 dark:text-error-400 tabular-nums leading-tight">{{ summary.non_compliant }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-error-100 dark:bg-error-900/30 rounded-lg">
                <XCircleIcon class="h-7 w-7 text-error-600 dark:text-error-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">Devices with policy violations</p>
        </div>
        <div class="h-1 bg-error-500"></div>
      </div>
      <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Unknown</p>
              <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ summary.unknown }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-surface-tertiary rounded-lg">
                <QuestionMarkCircleIcon class="h-7 w-7 text-text-secondary" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">Devices not yet reporting</p>
        </div>
        <div class="h-1 bg-surface-tertiary"></div>
      </div>
    </div>

    <!-- Section 2: Posture Policies Table -->
    <div class="card rounded-xl shadow-sm">
      <div class="px-6 py-4 border-b border-border flex items-center justify-between">
        <div class="flex items-center space-x-3">
          <ShieldExclamationIcon class="h-5 w-5 text-primary-600 dark:text-primary-400" />
          <h3 class="text-lg font-semibold text-text">Posture Policies</h3>
          <span class="inline-flex items-center rounded-full bg-primary-50 dark:bg-primary-900/20 px-2.5 py-0.5 text-xs font-medium text-primary-700 dark:text-primary-300">
            {{ policies.length }}
          </span>
        </div>
        <div class="flex items-center space-x-2">
          <!-- Pagination (top) -->
          <div v-if="policiesTotalPages > 1" class="flex items-center space-x-1">
            <button @click="policiesPage = Math.max(1, policiesPage - 1)" :disabled="policiesPage === 1"
              class="p-1 rounded text-text-secondary hover:text-text hover:bg-surface-tertiary disabled:opacity-30 disabled:cursor-not-allowed transition-colors">
              <ChevronLeftIcon class="h-5 w-5" />
            </button>
            <span class="text-sm text-text-secondary px-2">
              {{ ((policiesPage - 1) * pageSize) + 1 }}-{{ Math.min(policiesPage * pageSize, sortedPolicies.length) }} of {{ sortedPolicies.length }}
            </span>
            <button @click="policiesPage = Math.min(policiesTotalPages, policiesPage + 1)" :disabled="policiesPage === policiesTotalPages"
              class="p-1 rounded text-text-secondary hover:text-text hover:bg-surface-tertiary disabled:opacity-30 disabled:cursor-not-allowed transition-colors">
              <ChevronRightIcon class="h-5 w-5" />
            </button>
          </div>
          <button @click="showPolicyModal = true; editingPolicy = null; resetPolicyForm()"
            class="inline-flex items-center px-3 py-1.5 bg-primary-600 text-white rounded-lg text-sm font-medium hover:bg-primary-700 transition-colors">
            <PlusIcon class="h-4 w-4 mr-1.5" />
            Add Policy
          </button>
        </div>
      </div>
      <div class="overflow-x-auto">
        <table class="min-w-full divide-y divide-border">
          <thead class="bg-surface-secondary">
            <tr>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="policySortBy('name')" class="group inline-flex">
                  Name
                  <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="policySortCol === 'name' && policySortDir === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="policySortCol === 'name' && policySortDir === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="policySortBy('action')" class="group inline-flex">
                  Action
                  <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="policySortCol === 'action' && policySortDir === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="policySortCol === 'action' && policySortDir === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="policySortBy('rule_count')" class="group inline-flex">
                  Rules
                  <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="policySortCol === 'rule_count' && policySortDir === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="policySortCol === 'rule_count' && policySortDir === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Enabled</th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="policySortBy('priority')" class="group inline-flex">
                  Priority
                  <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="policySortCol === 'priority' && policySortDir === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="policySortCol === 'priority' && policySortDir === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">Actions</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-border">
            <tr v-for="policy in paginatedPolicies" :key="policy.id" class="hover:bg-surface-hover transition-colors">
              <td class="px-6 py-4">
                <div>
                  <div class="text-sm font-medium text-text">{{ policy.name }}</div>
                  <div v-if="policy.description" class="text-xs text-text-secondary mt-0.5">{{ policy.description }}</div>
                </div>
              </td>
              <td class="px-6 py-4">
                <span :class="actionBadgeClass(policy.action)">
                  {{ policy.action }}
                </span>
              </td>
              <td class="px-6 py-4 text-sm text-text-secondary">{{ policy.rule_count || 0 }}</td>
              <td class="px-6 py-4">
                <button @click="togglePolicy(policy)" :class="[
                  'relative inline-flex h-6 w-11 items-center rounded-full transition-colors',
                  policy.enabled ? 'bg-primary-600' : 'bg-surface-tertiary'
                ]">
                  <span :class="[
                    'inline-block h-4 w-4 transform rounded-full bg-white transition-transform',
                    policy.enabled ? 'translate-x-6' : 'translate-x-1'
                  ]" />
                </button>
              </td>
              <td class="px-6 py-4 text-sm text-text-secondary">{{ policy.priority }}</td>
              <td class="px-6 py-4 whitespace-nowrap text-sm font-medium space-x-3 text-right">
                <AppTooltip text="Edit policy">
                <button @click="editPolicy(policy)"
                  class="inline-flex items-center text-secondary-600 hover:text-secondary-900 dark:text-secondary-400 dark:hover:text-secondary-300 transition-colors"
                 >
                  <PencilIcon class="h-4 w-4" />
                </button>
                </AppTooltip>
                <AppTooltip text="Delete policy">
                <button @click="confirmDeletePolicy(policy)"
                  class="inline-flex items-center text-error-600 hover:text-error-900 dark:text-error-400 dark:hover:text-error-300 transition-colors"
                 >
                  <TrashIcon class="h-4 w-4" />
                </button>
                </AppTooltip>
              </td>
            </tr>
            <tr v-if="policies.length === 0">
              <td colspan="6" class="px-6 py-8 text-center text-text-secondary text-sm">
                No posture policies defined. Create one to start enforcing device compliance.
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div class="px-6 py-4 border-t border-border">
        <div class="flex items-center justify-between">
          <span class="text-sm text-text-secondary">
            {{ sortedPolicies.length }} item(s)
          </span>
        </div>
      </div>
    </div>

    <!-- Section 3: Device Compliance Status Table -->
    <div class="card rounded-xl shadow-sm">
      <div class="px-6 py-4 border-b border-border flex items-center justify-between">
        <h3 class="text-lg font-semibold text-text">Device Compliance Status</h3>
        <div v-if="reportsTotalPages > 1" class="flex items-center space-x-1">
          <button @click="reportsPage = Math.max(1, reportsPage - 1)" :disabled="reportsPage === 1"
            class="p-1 rounded text-text-secondary hover:text-text hover:bg-surface-tertiary disabled:opacity-30 disabled:cursor-not-allowed transition-colors">
            <ChevronLeftIcon class="h-5 w-5" />
          </button>
          <span class="text-sm text-text-secondary px-2">
            {{ ((reportsPage - 1) * pageSize) + 1 }}-{{ Math.min(reportsPage * pageSize, sortedReports.length) }} of {{ sortedReports.length }}
          </span>
          <button @click="reportsPage = Math.min(reportsTotalPages, reportsPage + 1)" :disabled="reportsPage === reportsTotalPages"
            class="p-1 rounded text-text-secondary hover:text-text hover:bg-surface-tertiary disabled:opacity-30 disabled:cursor-not-allowed transition-colors">
            <ChevronRightIcon class="h-5 w-5" />
          </button>
        </div>
      </div>
      <div class="overflow-x-auto">
        <table class="min-w-full divide-y divide-border">
          <thead class="bg-surface-secondary">
            <tr>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="reportSortBy('hostname')" class="group inline-flex">
                  Agent / Hostname
                  <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="reportSortCol === 'hostname' && reportSortDir === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="reportSortCol === 'hostname' && reportSortDir === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="reportSortBy('compliance_status')" class="group inline-flex">
                  Status
                  <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="reportSortCol === 'compliance_status' && reportSortDir === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="reportSortCol === 'compliance_status' && reportSortDir === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="reportSortBy('last_checked')" class="group inline-flex">
                  Last Checked
                  <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="reportSortCol === 'last_checked' && reportSortDir === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="reportSortCol === 'last_checked' && reportSortDir === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="reportSortBy('violations')" class="group inline-flex">
                  Violations
                  <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="reportSortCol === 'violations' && reportSortDir === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="reportSortCol === 'violations' && reportSortDir === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">Actions</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-border">
            <tr v-for="report in paginatedReports" :key="report.agent_id" class="hover:bg-surface-hover transition-colors">
              <td class="px-6 py-4">
                <div class="text-sm font-medium text-text">{{ report.hostname }}</div>
                <div class="text-xs text-text-secondary">{{ report.agent_id }}</div>
              </td>
              <td class="px-6 py-4">
                <span class="flex items-center space-x-2">
                  <span :class="[
                    'inline-block h-2.5 w-2.5 rounded-full',
                    report.compliance_status === 'compliant' ? 'bg-success-500 animate-pulse' :
                    report.compliance_status === 'non_compliant' ? 'bg-error-500 animate-pulse' :
                    'bg-surface-tertiary'
                  ]"></span>
                  <span :class="[
                    'text-sm font-medium',
                    report.compliance_status === 'compliant' ? 'text-success-600 dark:text-success-400' :
                    report.compliance_status === 'non_compliant' ? 'text-error-600 dark:text-error-400' :
                    'text-text-secondary'
                  ]">{{ formatStatus(report.compliance_status) }}</span>
                </span>
              </td>
              <td class="px-6 py-4 text-sm text-text-secondary">{{ formatTime(report.last_checked) }}</td>
              <td class="px-6 py-4 text-sm text-text-secondary">{{ report.violations?.length || 0 }}</td>
              <td class="px-6 py-4 whitespace-nowrap text-sm font-medium space-x-3 text-right">
                <button @click="triggerCheck(report.agent_id)"
                  class="inline-flex items-center text-primary-600 hover:text-[var(--teal)] dark:text-primary-400 hover:text-[var(--teal)] transition-colors"
                  :title="'Trigger manual posture check for ' + report.hostname">
                  <ArrowPathIcon class="h-4 w-4" :class="checkingAgents.has(report.agent_id) && 'animate-spin'" />
                </button>
                <AppTooltip text="View posture report">
                <button @click="showReportDetail(report)"
                  class="inline-flex items-center text-info-600 hover:text-info-900 dark:text-info-400 dark:hover:text-info-300 transition-colors"
                 >
                  <EyeIcon class="h-4 w-4" />
                </button>
                </AppTooltip>
              </td>
            </tr>
            <tr v-if="reports.length === 0">
              <td colspan="5" class="px-6 py-8 text-center text-text-secondary text-sm">
                No posture reports received yet. Reports will appear after agents send their first posture check.
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div class="px-6 py-4 border-t border-border">
        <div class="flex items-center justify-between">
          <span class="text-sm text-text-secondary">
            {{ sortedReports.length }} item(s)
          </span>
        </div>
      </div>
    </div>

    <!-- Policy Add/Edit Modal -->
    <div v-if="showPolicyModal" class="fixed inset-0 z-50 overflow-y-auto">
      <div class="flex min-h-screen items-center justify-center p-4">
        <div class="fixed inset-0 bg-overlay" @click="showPolicyModal = false"></div>
        <div class="relative card rounded-xl shadow-xl w-full max-w-lg p-6">
          <h3 class="text-lg font-semibold text-text mb-4">{{ editingPolicy ? 'Edit Policy' : 'Add Policy' }}</h3>

          <div class="space-y-4">
            <div>
              <label class="block text-sm font-medium text-text-secondary mb-1">Name</label>
              <input v-model="policyForm.name" type="text" placeholder="e.g. Firewall Required"
                class="w-full px-3 py-2 bg-surface border border-border rounded-lg text-text text-sm focus:ring-2 focus:ring-primary-500 focus:border-primary-500" />
            </div>
            <div>
              <label class="block text-sm font-medium text-text-secondary mb-1">Description</label>
              <input v-model="policyForm.description" type="text" placeholder="Describe what this policy enforces"
                class="w-full px-3 py-2 bg-surface border border-border rounded-lg text-text text-sm focus:ring-2 focus:ring-primary-500 focus:border-primary-500" />
            </div>

            <!-- Action Dropdown (Users Menu pattern) -->
            <div>
              <label class="block text-sm font-medium text-text-secondary mb-1">Action</label>
              <Menu as="div" class="relative inline-block w-full">
                <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
                  <component :is="actionOptions.find(a => a.value === policyForm.action)?.icon" class="mr-2 size-5 text-text-secondary" />
                  {{ actionOptions.find(a => a.value === policyForm.action)?.label || 'Select Action' }}
                  <ChevronDownIcon class="-mr-1 ml-auto size-5 text-text-tertiary" />
                </MenuButton>
                <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                  <MenuItems class="absolute left-0 z-10 mt-2 w-full origin-top-left divide-y divide-border rounded-md bg-surface border border-border">
                    <div class="py-1">
                      <MenuItem v-for="opt in actionOptions" :key="opt.value" v-slot="{ active }">
                        <button @click="policyForm.action = opt.value"
                          :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                          <component :is="opt.icon" :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" />
                          {{ opt.label }}
                        </button>
                      </MenuItem>
                    </div>
                  </MenuItems>
                </transition>
              </Menu>
            </div>

            <!-- Priority (stepper with chevrons) -->
            <div>
              <label class="block text-sm font-medium text-text-secondary mb-1">Priority</label>
              <p class="text-xs text-text-tertiary mb-1">Higher priority policies are evaluated first. Highest-severity action wins.</p>
              <div class="flex items-center">
                <div class="relative flex items-center rounded-lg ring-1 ring-inset ring-border bg-surface">
                  <button @click="policyForm.priority = Math.max(0, policyForm.priority - 1)" type="button"
                    class="p-2 text-text-secondary hover:text-text hover:bg-surface-tertiary rounded-l-lg transition-colors">
                    <ChevronDownIcon class="h-4 w-4" />
                  </button>
                  <span class="px-4 py-1.5 text-sm font-semibold text-text tabular-nums min-w-[3rem] text-center border-x border-border">
                    {{ policyForm.priority }}
                  </span>
                  <button @click="policyForm.priority = Math.min(100, policyForm.priority + 1)" type="button"
                    class="p-2 text-text-secondary hover:text-text hover:bg-surface-tertiary rounded-r-lg transition-colors">
                    <ChevronUpIcon class="h-4 w-4" />
                  </button>
                </div>
                <!-- Quick presets -->
                <div class="flex items-center ml-3 space-x-1">
                  <button v-for="p in [0, 5, 10, 50, 100]" :key="p" @click="policyForm.priority = p" type="button"
                    :class="[
                      'px-2 py-1 text-xs rounded font-medium transition-colors',
                      policyForm.priority === p
                        ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-300'
                        : 'text-text-secondary hover:bg-surface-tertiary hover:text-text'
                    ]">
                    {{ p }}
                  </button>
                </div>
              </div>
            </div>

            <!-- Rules -->
            <div>
              <div class="flex items-center justify-between mb-2">
                <label class="block text-sm font-medium text-text-secondary">Rules</label>
                <button @click="addRule" class="text-primary-600 hover:text-[var(--teal)] text-xs font-medium">+ Add Rule</button>
              </div>
              <div v-for="(rule, idx) in policyForm.rules" :key="idx" class="flex items-start space-x-2 mb-3">
                <!-- Check Type Dropdown (Users Menu pattern) -->
                <Menu as="div" class="relative inline-block flex-1">
                  <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-xs font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
                    {{ checkTypeLabel(rule.check_type) }}
                    <ChevronDownIcon class="-mr-1 ml-auto size-4 text-text-tertiary" />
                  </MenuButton>
                  <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                    <MenuItems class="absolute left-0 z-20 mt-2 w-56 origin-top-left divide-y divide-border rounded-md bg-surface border border-border max-h-60 overflow-y-auto">
                      <div class="py-1">
                        <MenuItem v-for="ct in checkTypeOptions" :key="ct.value" v-slot="{ active }">
                          <button @click="rule.check_type = ct.value"
                            :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                            <component :is="ct.icon" :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" />
                            {{ ct.label }}
                          </button>
                        </MenuItem>
                      </div>
                    </MenuItems>
                  </transition>
                </Menu>

                <!-- Operator Dropdown (Users Menu pattern) -->
                <Menu as="div" class="relative inline-block w-28">
                  <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-xs font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
                    {{ operatorLabel(rule.operator) }}
                    <ChevronDownIcon class="-mr-1 ml-auto size-4 text-text-tertiary" />
                  </MenuButton>
                  <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                    <MenuItems class="absolute right-0 z-20 mt-2 w-40 origin-top-right rounded-md bg-surface border border-border">
                      <div class="py-1">
                        <MenuItem v-for="op in operatorOptions" :key="op.value" v-slot="{ active }">
                          <button @click="rule.operator = op.value"
                            :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                            <span class="mr-3 text-xs font-mono text-text-secondary w-5">{{ op.symbol }}</span>
                            {{ op.label }}
                          </button>
                        </MenuItem>
                      </div>
                    </MenuItems>
                  </transition>
                </Menu>

                <input v-model="rule.expected_value" type="text" placeholder="Value"
                  class="flex-1 px-3 py-2 bg-surface border border-border rounded-md text-text text-xs ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-500" />
                <AppTooltip text="Remove rule">
                <button @click="policyForm.rules.splice(idx, 1)"
                  class="inline-flex items-center text-error-600 hover:text-error-900 dark:text-error-400 dark:hover:text-error-300 transition-colors p-2"
                 >
                  <TrashIcon class="h-4 w-4" />
                </button>
                </AppTooltip>
              </div>
              <div v-if="policyForm.rules.length === 0" class="text-xs text-text-secondary italic py-2">
                No rules yet. Add rules to define compliance checks.
              </div>
            </div>
          </div>

          <div class="flex justify-end space-x-3 mt-6">
            <button @click="showPolicyModal = false"
              class="px-4 py-2 border border-border rounded-lg text-text text-sm hover:bg-surface-tertiary transition-colors">
              Cancel
            </button>
            <button @click="savePolicy"
              class="px-4 py-2 bg-primary-600 text-white rounded-lg text-sm font-medium hover:bg-primary-700 transition-colors">
              {{ editingPolicy ? 'Update' : 'Create' }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Report Detail Modal -->
    <div v-if="showDetailModal && selectedReport" class="fixed inset-0 z-50 overflow-y-auto">
      <div class="flex min-h-screen items-center justify-center p-4">
        <div class="fixed inset-0 bg-overlay" @click="showDetailModal = false"></div>
        <div class="relative card rounded-xl shadow-xl w-full max-w-lg p-6 max-h-[80vh] overflow-y-auto">
          <h3 class="text-lg font-semibold text-text mb-4">
            Posture Report: {{ selectedReport.hostname }}
          </h3>

          <div class="space-y-3">
            <div v-for="(value, key) in selectedReport.report_data" :key="key"
              class="flex items-center justify-between py-2 border-b border-border last:border-0">
              <span class="text-sm text-text-secondary capitalize">{{ formatCheckType(key as string) }}</span>
              <span class="flex items-center space-x-1.5">
                <CheckCircleIcon v-if="isTruthyValue(value)" class="h-4 w-4 text-success-500" />
                <XCircleIcon v-else class="h-4 w-4 text-error-500" />
                <span class="text-sm text-text font-medium">{{ (key as string) === 'uptime' ? formatUptime(value) : formatValue(value) }}</span>
              </span>
            </div>
          </div>

          <!-- Violations -->
          <div v-if="selectedReport.violations && selectedReport.violations.length > 0" class="mt-4">
            <h4 class="text-sm font-medium text-error-600 dark:text-error-400 mb-2">Violations</h4>
            <div v-for="v in selectedReport.violations" :key="v.check_type"
              class="bg-error-50 dark:bg-error-900/10 border border-error-200 dark:border-error-800 rounded-lg p-3 mb-2">
              <div class="text-sm text-error-700 dark:text-error-300">
                <strong>{{ formatCheckType(v.check_type) }}</strong>: expected {{ v.operator }} "{{ v.expected_value }}", got "{{ v.actual_value }}"
              </div>
              <div class="text-xs text-error-500 mt-1">Policy: {{ v.policy_name }} ({{ v.policy_action }})</div>
            </div>
          </div>

          <div class="flex justify-end mt-6">
            <button @click="showDetailModal = false"
              class="px-4 py-2 border border-border rounded-lg text-text text-sm hover:bg-surface-tertiary transition-colors">
              Close
            </button>
          </div>
        </div>
      </div>
    </div>

    <ConfirmationModal
      :is-open="deletePolicyConfirmOpen"
      title="Delete posture policy"
      :message="`Delete policy &quot;${deletePolicyTarget?.name || ''}&quot;?`"
      confirm-text="Delete"
      variant="danger"
      @confirm="executeDeletePolicy"
      @cancel="deletePolicyConfirmOpen = false"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'
import {
  ShieldExclamationIcon,
  PlusIcon,
  PencilIcon,
  TrashIcon,
  CheckCircleIcon,
  XCircleIcon,
  QuestionMarkCircleIcon,
  EyeIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronUpDownIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ExclamationTriangleIcon,
  ShieldCheckIcon,
  NoSymbolIcon,
  LockClosedIcon,
  CpuChipIcon,
  DevicePhoneMobileIcon,
  FireIcon,
  SignalIcon,
  ServerStackIcon,
  ArrowPathIcon,
  CommandLineIcon,
  ClockIcon,
  CircleStackIcon,
  BoltIcon,
  GlobeAltIcon,
  KeyIcon,
  DocumentMagnifyingGlassIcon,
  ExclamationCircleIcon
} from '@heroicons/vue/24/outline'
import {
  listPolicies, createPolicy, updatePolicy, deletePolicy,
  addPolicyRule, deletePolicyRule, getPolicy,
  listReports, getComplianceSummary, triggerPostureCheck,
  type PosturePolicy, type PostureReport, type ComplianceSummary
} from '@/services/postureApi'

import AppTooltip from '@/components/ui/AppTooltip.vue'
const policies = ref<PosturePolicy[]>([])
const reports = ref<PostureReport[]>([])
const summary = ref<ComplianceSummary>({ compliant: 0, non_compliant: 0, unknown: 0, total: 0 })

const showPolicyModal = ref(false)
const showDetailModal = ref(false)
const editingPolicy = ref<PosturePolicy | null>(null)
const selectedReport = ref<PostureReport | null>(null)

const pageSize = 20

// --- Sorting + Pagination: Policies ---
const policySortCol = ref<string | null>(null)
const policySortDir = ref<'asc' | 'desc' | null>(null)
const policiesPage = ref(1)

const policySortBy = (col: string) => {
  if (policySortCol.value === col) {
    if (policySortDir.value === 'asc') policySortDir.value = 'desc'
    else if (policySortDir.value === 'desc') { policySortCol.value = null; policySortDir.value = null }
  } else {
    policySortCol.value = col; policySortDir.value = 'asc'
  }
  policiesPage.value = 1
}

const sortedPolicies = computed(() => {
  let result = [...policies.value]
  if (policySortCol.value && policySortDir.value) {
    const col = policySortCol.value
    const dir = policySortDir.value === 'asc' ? 1 : -1
    result.sort((a: any, b: any) => {
      const av = a[col] ?? ''
      const bv = b[col] ?? ''
      if (typeof av === 'number' && typeof bv === 'number') return (av - bv) * dir
      return String(av).localeCompare(String(bv)) * dir
    })
  }
  return result
})

const policiesTotalPages = computed(() => Math.ceil(sortedPolicies.value.length / pageSize))
const paginatedPolicies = computed(() => {
  const start = (policiesPage.value - 1) * pageSize
  return sortedPolicies.value.slice(start, start + pageSize)
})

// --- Sorting + Pagination: Reports ---
const reportSortCol = ref<string | null>(null)
const reportSortDir = ref<'asc' | 'desc' | null>(null)
const reportsPage = ref(1)

const reportSortBy = (col: string) => {
  if (reportSortCol.value === col) {
    if (reportSortDir.value === 'asc') reportSortDir.value = 'desc'
    else if (reportSortDir.value === 'desc') { reportSortCol.value = null; reportSortDir.value = null }
  } else {
    reportSortCol.value = col; reportSortDir.value = 'asc'
  }
  reportsPage.value = 1
}

const sortedReports = computed(() => {
  let result = [...reports.value]
  if (reportSortCol.value && reportSortDir.value) {
    const col = reportSortCol.value
    const dir = reportSortDir.value === 'asc' ? 1 : -1
    result.sort((a: any, b: any) => {
      let av: any, bv: any
      if (col === 'violations') {
        av = a.violations?.length || 0
        bv = b.violations?.length || 0
      } else {
        av = a[col] ?? ''
        bv = b[col] ?? ''
      }
      if (typeof av === 'number' && typeof bv === 'number') return (av - bv) * dir
      return String(av).localeCompare(String(bv)) * dir
    })
  }
  return result
})

const reportsTotalPages = computed(() => Math.ceil(sortedReports.value.length / pageSize))
const paginatedReports = computed(() => {
  const start = (reportsPage.value - 1) * pageSize
  return sortedReports.value.slice(start, start + pageSize)
})

// --- Reset pagination on sort change ---
watch(policySortCol, () => { policiesPage.value = 1 })
watch(reportSortCol, () => { reportsPage.value = 1 })

// --- Policy form ---
const policyForm = ref({
  name: '',
  description: '',
  action: 'warn',
  priority: 0,
  rules: [] as { check_type: string; operator: string; expected_value: string }[]
})

const resetPolicyForm = () => {
  policyForm.value = { name: '', description: '', action: 'warn', priority: 0, rules: [] }
}

const addRule = () => {
  policyForm.value.rules.push({ check_type: 'firewall_enabled', operator: 'equals', expected_value: 'true' })
}

// --- Dropdown options ---
const actionOptions = [
  { value: 'warn', label: 'Warn', icon: ExclamationTriangleIcon },
  { value: 'block', label: 'Block', icon: NoSymbolIcon },
  { value: 'quarantine', label: 'Quarantine', icon: LockClosedIcon }
]

const checkTypeOptions = [
  // Security services
  { value: 'firewall_enabled', label: 'Firewall Enabled', icon: FireIcon },
  { value: 'disk_encryption', label: 'Disk Encryption', icon: LockClosedIcon },
  { value: 'antivirus_active', label: 'Antivirus Active', icon: ShieldCheckIcon },
  { value: 'crowdsec_enabled', label: 'CrowdSec Enabled', icon: ShieldExclamationIcon },
  { value: 'suricata_enabled', label: 'Suricata Enabled', icon: SignalIcon },
  { value: 'auditd_enabled', label: 'Audit Daemon Active', icon: DocumentMagnifyingGlassIcon },
  // Installed VPN tooling
  { value: 'wireguard_installed', label: 'WireGuard Installed', icon: ServerStackIcon },
  { value: 'openvpn_installed', label: 'OpenVPN Installed', icon: ServerStackIcon },
  { value: 'strongswan_installed', label: 'strongSwan Installed', icon: LockClosedIcon },
  // Patch + update compliance
  { value: 'auto_updates_enabled', label: 'Auto Updates Enabled', icon: ArrowPathIcon },
  { value: 'security_updates_pending', label: 'Pending Security Updates (count)', icon: ExclamationCircleIcon },
  { value: 'reboot_required', label: 'Reboot Required', icon: ArrowPathIcon },
  { value: 'days_since_last_update', label: 'Days Since Last Update', icon: ClockIcon },
  // Hardening
  { value: 'mac_mode', label: 'SELinux / AppArmor Mode', icon: ShieldCheckIcon },
  { value: 'ssh_root_login_disabled', label: 'SSH Root Login Disabled', icon: KeyIcon },
  // Network + runtime
  { value: 'ip_forwarding_enabled', label: 'IP Forwarding Enabled', icon: GlobeAltIcon },
  { value: 'time_synced', label: 'Time Synchronised (NTP)', icon: ClockIcon },
  { value: 'disk_free_percent_root', label: 'Disk Free % on /', icon: CircleStackIcon },
  { value: 'crowdsec_decision_count', label: 'CrowdSec Active Decisions (count)', icon: BoltIcon },
  { value: 'ssh_bouncer_active', label: 'SSH Bouncer Chain Active', icon: KeyIcon },
  // System identity
  { value: 'os_version', label: 'OS Version', icon: CpuChipIcon },
  { value: 'os_name', label: 'OS Name', icon: DevicePhoneMobileIcon },
  { value: 'kernel_version', label: 'Kernel Version', icon: CommandLineIcon },
  { value: 'client_version', label: 'Client Version', icon: CpuChipIcon }
]

const operatorOptions = [
  { value: 'equals', label: 'Equals', symbol: '=' },
  { value: 'not_equals', label: 'Not Equals', symbol: '!=' },
  { value: 'gte', label: 'At Least', symbol: '>=' },
  { value: 'lte', label: 'At Most', symbol: '<=' },
  { value: 'contains', label: 'Contains', symbol: '~' },
  { value: 'regex', label: 'Regex', symbol: '.*' }
]

const checkTypeLabel = (val: string) => checkTypeOptions.find(c => c.value === val)?.label || val
const operatorLabel = (val: string) => operatorOptions.find(o => o.value === val)?.label || val

// --- Formatting ---
const actionBadgeClass = (action: string) => {
  const base = 'inline-flex items-center rounded-md px-2 py-1 text-xs font-bold ring-1 ring-inset'
  switch (action) {
    case 'warn': return `${base} bg-warning-50 text-warning-700 ring-warning-600/20 dark:bg-warning-900/20 dark:text-warning-300 dark:ring-warning-500/20`
    case 'block': return `${base} bg-error-50 text-error-700 ring-error-600/20 dark:bg-error-900/20 dark:text-error-300 dark:ring-error-500/20`
    case 'quarantine': return `${base} bg-primary-50 text-primary-700 ring-primary-600/20 dark:bg-primary-900/20 dark:text-primary-300 dark:ring-primary-500/20`
    default: return `${base} bg-surface-tertiary text-text-secondary`
  }
}

const formatStatus = (s: string) => {
  const labels: Record<string, string> = { compliant: 'Compliant', non_compliant: 'Non-compliant', unknown: 'Unknown' }
  return labels[s] || s
}

const formatTime = (t: string) => {
  if (!t) return '-'
  return new Date(t).toLocaleString()
}

const formatCheckType = (ct: string) => ct.replace(/_/g, ' ').replace(/\b\w/g, c => c.toUpperCase())

const formatValue = (v: any) => {
  if (typeof v === 'boolean') return v ? 'Yes' : 'No'
  return String(v)
}

const formatUptime = (v: any) => {
  const totalSec = Math.floor(parseFloat(String(v)) || 0)
  const days = Math.floor(totalSec / 86400)
  const hours = Math.floor((totalSec % 86400) / 3600)
  const mins = Math.floor((totalSec % 3600) / 60)
  const secs = totalSec % 60
  const parts = []
  if (days > 0) parts.push(`${days}d`)
  if (hours > 0) parts.push(`${hours}h`)
  if (mins > 0) parts.push(`${mins}m`)
  parts.push(`${secs}s`)
  return parts.join(' ')
}

// --- Manual check ---
const checkingAgents = ref(new Set<string>())

const triggerCheck = async (agentId: string) => {
  checkingAgents.value.add(agentId)
  try {
    await triggerPostureCheck(agentId)
    // Wait a moment for agent to respond, then refresh
    setTimeout(async () => {
      await fetchData()
      checkingAgents.value.delete(agentId)
    }, 3000)
  } catch (err: any) {
    console.error('Failed to trigger posture check:', err)
    checkingAgents.value.delete(agentId)
  }
}

const isTruthyValue = (v: any) => {
  if (typeof v === 'boolean') return v
  if (typeof v === 'string') return v !== '' && v !== 'none' && v !== 'unknown' && v !== 'false' && v !== '0'
  return !!v
}

// --- CRUD actions ---
const editPolicy = async (policy: PosturePolicy) => {
  editingPolicy.value = policy
  const full = await getPolicy(policy.id)
  policyForm.value = {
    name: full.name,
    description: full.description,
    action: full.action,
    priority: full.priority || 0,
    rules: (full.rules || []).map(r => ({
      check_type: r.check_type,
      operator: r.operator,
      expected_value: r.expected_value
    }))
  }
  showPolicyModal.value = true
}

const savePolicy = async () => {
  try {
    if (editingPolicy.value) {
      await updatePolicy(editingPolicy.value.id, {
        name: policyForm.value.name,
        description: policyForm.value.description,
        action: policyForm.value.action,
        priority: policyForm.value.priority
      })
      const existing = await getPolicy(editingPolicy.value.id)
      for (const r of existing.rules || []) {
        await deletePolicyRule(editingPolicy.value.id, r.id)
      }
      for (const r of policyForm.value.rules) {
        await addPolicyRule(editingPolicy.value.id, r)
      }
    } else {
      const id = await createPolicy({
        name: policyForm.value.name,
        description: policyForm.value.description,
        action: policyForm.value.action,
        priority: policyForm.value.priority
      })
      for (const r of policyForm.value.rules) {
        await addPolicyRule(id, r)
      }
    }
    showPolicyModal.value = false
    await fetchData()
  } catch (err: any) {
    console.error('Failed to save policy:', err)
  }
}

const togglePolicy = async (policy: PosturePolicy) => {
  try {
    await updatePolicy(policy.id, { enabled: !policy.enabled })
    policy.enabled = !policy.enabled
  } catch (err: any) {
    console.error('Failed to toggle policy:', err)
  }
}

// v0.9.0.15 Headless-UI sweep: confirm via ConfirmationModal.
const deletePolicyConfirmOpen = ref(false)
const deletePolicyTarget = ref<PosturePolicy | null>(null)
const confirmDeletePolicy = (policy: PosturePolicy) => {
  deletePolicyTarget.value = policy
  deletePolicyConfirmOpen.value = true
}
const executeDeletePolicy = async () => {
  deletePolicyConfirmOpen.value = false
  const p = deletePolicyTarget.value
  if (!p) return
  try {
    await deletePolicy(p.id)
    await fetchData()
  } catch (err: any) {
    console.error('Failed to delete policy:', err)
  } finally {
    deletePolicyTarget.value = null
  }
}

const showReportDetail = (report: PostureReport) => {
  selectedReport.value = report
  showDetailModal.value = true
}

const fetchData = async () => {
  try {
    const [policiesData, reportsData, summaryData] = await Promise.all([
      listPolicies(),
      listReports(),
      getComplianceSummary()
    ])
    policies.value = policiesData
    reports.value = reportsData
    summary.value = summaryData
  } catch (err: any) {
    console.error('Failed to load posture data:', err)
  }
}

onMounted(fetchData)

defineExpose({ refresh: fetchData })
</script>

<template>
  <div>
    <!-- Section 1: KPI strip (TOP) -->
    <div class="dx-kpis" style="grid-template-columns:repeat(3,1fr)">
      <div class="dx-kpi">
        <div class="top">
          <span class="l">Compliant</span>
          <span class="mk"><CheckCircleIcon /></span>
        </div>
        <div class="v">{{ summary.compliant }}</div>
        <div class="d">Devices passing all policy checks</div>
      </div>
      <div class="dx-kpi" style="--acc:linear-gradient(90deg,var(--danger-fg),transparent)">
        <div class="top">
          <span class="l">Non-Compliant</span>
          <span class="mk" style="background:rgba(238,66,61,.12);color:var(--danger-fg)"><XCircleIcon /></span>
        </div>
        <div class="v">{{ summary.non_compliant }}</div>
        <div class="d">Devices with policy violations</div>
      </div>
      <div class="dx-kpi" style="--acc:linear-gradient(90deg,var(--fg-3),transparent)">
        <div class="top">
          <span class="l">Unknown</span>
          <span class="mk" style="background:rgba(120,130,140,.14);color:var(--fg-3)"><QuestionMarkCircleIcon /></span>
        </div>
        <div class="v">{{ summary.unknown }}</div>
        <div class="d">Devices not yet reporting</div>
      </div>
    </div>

    <!-- Section 2: Posture Policies Table -->
    <div class="panel" style="margin:0 0 18px">
      <div class="section-head" style="padding:18px 22px 14px;border-bottom:1px solid var(--line)">
        <div class="sl">
          <span class="sgi"><ShieldExclamationIcon /></span>
          <div>
            <h3>Posture Policies <span style="color:var(--fg-4);font-weight:500">{{ policies.length }}</span></h3>
          </div>
        </div>
        <div style="display:flex;align-items:center;gap:14px">
          <!-- Pagination (top) -->
          <div v-if="policiesTotalPages > 1" class="pager">
            <button @click="policiesPage = Math.max(1, policiesPage - 1)" :disabled="policiesPage === 1">
              <ChevronLeftIcon />
            </button>
            <span class="pinfo">
              {{ ((policiesPage - 1) * pageSize) + 1 }}-{{ Math.min(policiesPage * pageSize, sortedPolicies.length) }} of {{ sortedPolicies.length }}
            </span>
            <button @click="policiesPage = Math.min(policiesTotalPages, policiesPage + 1)" :disabled="policiesPage === policiesTotalPages">
              <ChevronRightIcon />
            </button>
          </div>
          <button @click="showPolicyModal = true; editingPolicy = null; resetPolicyForm()" class="btn btn-primary btn-sm">
            <PlusIcon />
            Add Policy
          </button>
        </div>
      </div>
      <div class="overflow-x-auto"><table class="tbl">
        <thead>
          <tr>
            <th>
              <button @click="policySortBy('name')" class="sortbtn">
                Name
                <ChevronDownIcon v-if="policySortCol === 'name' && policySortDir === 'desc'" class="sortic" />
                <ChevronUpIcon v-else-if="policySortCol === 'name' && policySortDir === 'asc'" class="sortic" />
                <ChevronUpDownIcon v-else class="sortic dim" />
              </button>
            </th>
            <th>
              <button @click="policySortBy('action')" class="sortbtn">
                Action
                <ChevronDownIcon v-if="policySortCol === 'action' && policySortDir === 'desc'" class="sortic" />
                <ChevronUpIcon v-else-if="policySortCol === 'action' && policySortDir === 'asc'" class="sortic" />
                <ChevronUpDownIcon v-else class="sortic dim" />
              </button>
            </th>
            <th>
              <button @click="policySortBy('rule_count')" class="sortbtn">
                Rules
                <ChevronDownIcon v-if="policySortCol === 'rule_count' && policySortDir === 'desc'" class="sortic" />
                <ChevronUpIcon v-else-if="policySortCol === 'rule_count' && policySortDir === 'asc'" class="sortic" />
                <ChevronUpDownIcon v-else class="sortic dim" />
              </button>
            </th>
            <th>Enabled</th>
            <th>
              <button @click="policySortBy('priority')" class="sortbtn">
                Priority
                <ChevronDownIcon v-if="policySortCol === 'priority' && policySortDir === 'desc'" class="sortic" />
                <ChevronUpIcon v-else-if="policySortCol === 'priority' && policySortDir === 'asc'" class="sortic" />
                <ChevronUpDownIcon v-else class="sortic dim" />
              </button>
            </th>
            <th style="text-align:right">Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="policy in paginatedPolicies" :key="policy.id">
            <td>
              <b style="font-size:14px;font-weight:600;color:var(--fg)">{{ policy.name }}</b>
              <div v-if="policy.description" style="font-size:12px;color:var(--fg-3);margin-top:3px">{{ policy.description }}</div>
            </td>
            <td>
              <span :class="['atag', policy.action === 'quarantine' ? 'block' : policy.action]">{{ policy.action === 'quarantine' ? 'block' : policy.action }}</span>
            </td>
            <td class="mono-cell">{{ policy.rule_count || 0 }}</td>
            <td>
              <span class="tog" :class="{ off: !policy.enabled }" role="button" tabindex="0"
                @click="togglePolicy(policy)" @keydown.enter="togglePolicy(policy)" @keydown.space.prevent="togglePolicy(policy)"></span>
            </td>
            <td class="mono-cell">{{ policy.priority }}</td>
            <td>
              <div class="rowacts">
                <AppTooltip text="Edit policy">
                  <button @click="editPolicy(policy)"><PencilIcon /></button>
                </AppTooltip>
                <AppTooltip text="Delete policy">
                  <button class="del" @click="confirmDeletePolicy(policy)"><TrashIcon /></button>
                </AppTooltip>
              </div>
            </td>
          </tr>
          <tr v-if="policies.length === 0">
            <td colspan="6" style="text-align:center;color:var(--fg-3);padding:34px 18px">
              No posture policies defined. Create one to start enforcing device compliance.
            </td>
          </tr>
        </tbody>
      </table></div>
      <div class="tbl-tools" style="border-top:1px solid var(--line);border-bottom:0">
        <span class="mono" style="font-size:11px;color:var(--fg-4)">{{ sortedPolicies.length }} item(s)</span>
      </div>
    </div>

    <!-- Section 3: Device Compliance Status Table -->
    <div class="panel" style="margin:0">
      <div class="ph">
        <h3>Device Compliance Status</h3>
        <div v-if="reportsTotalPages > 1" class="pager">
          <button @click="reportsPage = Math.max(1, reportsPage - 1)" :disabled="reportsPage === 1">
            <ChevronLeftIcon />
          </button>
          <span class="pinfo">
            {{ ((reportsPage - 1) * pageSize) + 1 }}-{{ Math.min(reportsPage * pageSize, sortedReports.length) }} of {{ sortedReports.length }}
          </span>
          <button @click="reportsPage = Math.min(reportsTotalPages, reportsPage + 1)" :disabled="reportsPage === reportsTotalPages">
            <ChevronRightIcon />
          </button>
        </div>
      </div>
      <div class="overflow-x-auto"><table class="tbl">
        <thead>
          <tr>
            <th>
              <button @click="reportSortBy('hostname')" class="sortbtn">
                Agent / Hostname
                <ChevronDownIcon v-if="reportSortCol === 'hostname' && reportSortDir === 'desc'" class="sortic" />
                <ChevronUpIcon v-else-if="reportSortCol === 'hostname' && reportSortDir === 'asc'" class="sortic" />
                <ChevronUpDownIcon v-else class="sortic dim" />
              </button>
            </th>
            <th>
              <button @click="reportSortBy('compliance_status')" class="sortbtn">
                Status
                <ChevronDownIcon v-if="reportSortCol === 'compliance_status' && reportSortDir === 'desc'" class="sortic" />
                <ChevronUpIcon v-else-if="reportSortCol === 'compliance_status' && reportSortDir === 'asc'" class="sortic" />
                <ChevronUpDownIcon v-else class="sortic dim" />
              </button>
            </th>
            <th>
              <button @click="reportSortBy('last_checked')" class="sortbtn">
                Last Checked
                <ChevronDownIcon v-if="reportSortCol === 'last_checked' && reportSortDir === 'desc'" class="sortic" />
                <ChevronUpIcon v-else-if="reportSortCol === 'last_checked' && reportSortDir === 'asc'" class="sortic" />
                <ChevronUpDownIcon v-else class="sortic dim" />
              </button>
            </th>
            <th>
              <button @click="reportSortBy('violations')" class="sortbtn">
                Violations
                <ChevronDownIcon v-if="reportSortCol === 'violations' && reportSortDir === 'desc'" class="sortic" />
                <ChevronUpIcon v-else-if="reportSortCol === 'violations' && reportSortDir === 'asc'" class="sortic" />
                <ChevronUpDownIcon v-else class="sortic dim" />
              </button>
            </th>
            <th style="text-align:right">Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="report in paginatedReports" :key="report.agent_id">
            <td>
              <b style="font-size:13.5px;font-weight:600;color:var(--fg)">{{ report.hostname }}</b>
              <div style="font-family:var(--mono);font-size:11px;color:var(--fg-4);margin-top:2px">{{ report.agent_id }}</div>
            </td>
            <td>
              <span v-if="report.compliance_status === 'compliant'" class="compliant">{{ formatStatus(report.compliance_status) }}</span>
              <span v-else-if="report.compliance_status === 'non_compliant'" class="noncompliant">{{ formatStatus(report.compliance_status) }}</span>
              <span v-else class="unknownstat">{{ formatStatus(report.compliance_status) }}</span>
            </td>
            <td class="mono-cell">{{ formatTime(report.last_checked) }}</td>
            <td class="mono-cell">{{ report.violations?.length || 0 }}</td>
            <td>
              <div class="rowacts">
                <AppTooltip :text="'Trigger manual posture check for ' + report.hostname">
                  <button @click="triggerCheck(report.agent_id)">
                    <ArrowPathIcon :class="checkingAgents.has(report.agent_id) && 'animate-spin'" />
                  </button>
                </AppTooltip>
                <AppTooltip text="View posture report">
                  <button @click="showReportDetail(report)"><EyeIcon /></button>
                </AppTooltip>
              </div>
            </td>
          </tr>
          <tr v-if="reports.length === 0">
            <td colspan="5" style="text-align:center;color:var(--fg-3);padding:34px 18px">
              No posture reports received yet. Reports will appear after agents send their first posture check.
            </td>
          </tr>
        </tbody>
      </table></div>
      <div class="tbl-tools" style="border-top:1px solid var(--line);border-bottom:0">
        <span class="mono" style="font-size:11px;color:var(--fg-4)">{{ sortedReports.length }} item(s)</span>
      </div>
    </div>

    <!-- Policy Add/Edit Modal -->
    <TransitionRoot as="template" :show="showPolicyModal">
      <Dialog as="div" class="relative z-50" @close="showPolicyModal = false">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-overlay transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-10 overflow-y-auto">
          <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
            <TransitionChild
              as="template"
              enter="ease-out duration-300"
              enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
              enter-to="opacity-100 translate-y-0 sm:scale-100"
              leave="ease-in duration-200"
              leave-from="opacity-100 translate-y-0 sm:scale-100"
              leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            >
              <DialogPanel class="dlg dlg--md">
                <!-- ================= HEADER ================= -->
                <div class="dlg-head">
                  <span class="gi"><ShieldExclamationIcon aria-hidden="true" /></span>
                  <div>
                    <span class="k"><span class="br">[</span> POSTURE POLICY <span class="br">]</span></span>
                    <DialogTitle as="h3">{{ editingPolicy ? 'Edit Policy' : 'Add Policy' }}</DialogTitle>
                    <p class="sub">Define device compliance checks and enforcement</p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="showPolicyModal = false">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>

                <div class="dlg-body">
                  <div style="margin-bottom:18px">
                    <label class="flabel">Name</label>
                    <input v-model="policyForm.name" type="text" placeholder="e.g. Firewall Required" class="inp" />
                  </div>
                  <div style="margin-bottom:18px">
                    <label class="flabel">Description</label>
                    <input v-model="policyForm.description" type="text" placeholder="Describe what this policy enforces" class="inp" />
                  </div>

                  <!-- Action Dropdown (Headless Menu, dlg-kit select styling) -->
                  <div style="margin-bottom:18px">
                    <label class="flabel">Action</label>
                    <Menu as="div" class="relative">
                      <MenuButton class="sel selbtn">
                        <span class="truncate" style="display:flex;align-items:center;gap:10px">
                          <component :is="actionOptions.find(a => a.value === policyForm.action)?.icon" class="h-4 w-4 flex-shrink-0" style="color:var(--teal)" aria-hidden="true" />
                          {{ actionOptions.find(a => a.value === policyForm.action)?.label || 'Select Action' }}
                        </span>
                        <ChevronDownIcon class="selchev" aria-hidden="true" />
                      </MenuButton>
                      <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                        <MenuItems class="seldrop">
                          <MenuItem v-for="opt in actionOptions" :key="opt.value" v-slot="{ active }">
                            <button type="button" @click="policyForm.action = opt.value" :class="['selopt', active ? 'selopt-active' : '', policyForm.action === opt.value ? 'selopt-sel' : '']">
                              <span class="truncate" style="display:flex;align-items:center;gap:10px">
                                <component :is="opt.icon" class="h-4 w-4" aria-hidden="true" />
                                {{ opt.label }}
                              </span>
                              <CheckIcon v-if="policyForm.action === opt.value" class="selopt-check" aria-hidden="true" />
                            </button>
                          </MenuItem>
                        </MenuItems>
                      </transition>
                    </Menu>
                  </div>

                  <!-- Priority (stepper with chevrons) -->
                  <div style="margin-bottom:18px">
                    <label class="flabel">Priority</label>
                    <p style="font-size:11.5px;color:var(--fg-4);margin:-2px 0 8px">Higher priority policies are evaluated first. Highest-severity action wins.</p>
                    <div class="flex items-center">
                      <div class="stepper">
                        <button @click="policyForm.priority = Math.max(0, policyForm.priority - 1)" type="button"><ChevronDownIcon /></button>
                        <span class="stepval">{{ policyForm.priority }}</span>
                        <button @click="policyForm.priority = Math.min(100, policyForm.priority + 1)" type="button"><ChevronUpIcon /></button>
                      </div>
                      <!-- Quick presets -->
                      <div class="flex items-center ml-3" style="gap:5px">
                        <button v-for="p in [0, 5, 10, 50, 100]" :key="p" @click="policyForm.priority = p" type="button"
                          class="preset" :class="{ on: policyForm.priority === p }">
                          {{ p }}
                        </button>
                      </div>
                    </div>
                  </div>

                  <!-- Rules -->
                  <div style="margin-bottom:0">
                    <div class="flex items-center justify-between" style="margin-bottom:9px">
                      <label class="flabel" style="margin-bottom:0">Rules</label>
                      <button @click="addRule" type="button" class="addrule">+ Add Rule</button>
                    </div>
                    <div v-for="(rule, idx) in policyForm.rules" :key="idx" class="flex items-start space-x-2 mb-3">
                      <!-- Check Type Dropdown -->
                      <Menu as="div" class="relative flex-1">
                        <MenuButton class="sel selbtn" style="font-size:12.5px;padding:9px 11px">
                          <span class="truncate">{{ checkTypeLabel(rule.check_type) }}</span>
                          <ChevronDownIcon class="selchev" aria-hidden="true" />
                        </MenuButton>
                        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                          <MenuItems class="seldrop" style="width:16rem;max-height:15rem">
                            <MenuItem v-for="ct in checkTypeOptions" :key="ct.value" v-slot="{ active }">
                              <button type="button" @click="rule.check_type = ct.value" :class="['selopt', active ? 'selopt-active' : '', rule.check_type === ct.value ? 'selopt-sel' : '']">
                                <span class="truncate" style="display:flex;align-items:center;gap:10px">
                                  <component :is="ct.icon" class="h-4 w-4" aria-hidden="true" />
                                  {{ ct.label }}
                                </span>
                                <CheckIcon v-if="rule.check_type === ct.value" class="selopt-check" aria-hidden="true" />
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>

                      <!-- Operator Dropdown -->
                      <Menu as="div" class="relative w-28">
                        <MenuButton class="sel selbtn" style="font-size:12.5px;padding:9px 11px">
                          <span class="truncate">{{ operatorLabel(rule.operator) }}</span>
                          <ChevronDownIcon class="selchev" aria-hidden="true" />
                        </MenuButton>
                        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                          <MenuItems class="seldrop" style="width:11rem">
                            <MenuItem v-for="op in operatorOptions" :key="op.value" v-slot="{ active }">
                              <button type="button" @click="rule.operator = op.value" :class="['selopt', active ? 'selopt-active' : '', rule.operator === op.value ? 'selopt-sel' : '']">
                                <span class="truncate" style="display:flex;align-items:center;gap:8px">
                                  <span class="opsym">{{ op.symbol }}</span>
                                  {{ op.label }}
                                </span>
                                <CheckIcon v-if="rule.operator === op.value" class="selopt-check" aria-hidden="true" />
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>

                      <input v-model="rule.expected_value" type="text" placeholder="Value" class="inp flex-1" style="font-size:12.5px;padding:9px 11px" />
                      <AppTooltip text="Remove rule">
                        <button @click="policyForm.rules.splice(idx, 1)" type="button" class="rule-del"><TrashIcon /></button>
                      </AppTooltip>
                    </div>
                    <div v-if="policyForm.rules.length === 0" style="font-size:12px;color:var(--fg-4);font-style:italic;padding:6px 0">
                      No rules yet. Add rules to define compliance checks.
                    </div>
                  </div>
                </div>

                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button type="button" class="btn btn-ghost" @click="showPolicyModal = false">Cancel</button>
                    <button type="button" class="btn btn-primary" @click="savePolicy">{{ editingPolicy ? 'Update' : 'Create' }}</button>
                  </div>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- Report Detail Modal -->
    <TransitionRoot as="template" :show="showDetailModal && !!selectedReport">
      <Dialog as="div" class="relative z-50" @close="showDetailModal = false">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-overlay transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-10 overflow-y-auto">
          <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
            <TransitionChild
              as="template"
              enter="ease-out duration-300"
              enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
              enter-to="opacity-100 translate-y-0 sm:scale-100"
              leave="ease-in duration-200"
              leave-from="opacity-100 translate-y-0 sm:scale-100"
              leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            >
              <DialogPanel v-if="selectedReport" class="dlg dlg--md">
                <!-- ================= HEADER ================= -->
                <div class="dlg-head">
                  <span class="gi"><EyeIcon aria-hidden="true" /></span>
                  <div>
                    <span class="k"><span class="br">[</span> POSTURE REPORT <span class="br">]</span></span>
                    <DialogTitle as="h3">{{ selectedReport.hostname }}</DialogTitle>
                    <p class="sub">Latest device posture check details</p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="showDetailModal = false">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>

                <div class="dlg-body">
                  <div class="space-y-1">
                    <div v-for="row in reportRows(selectedReport)" :key="row.key" class="detail-row">
                      <span style="font-size:13px;color:var(--fg-3)">{{ row.label }}</span>
                      <span class="flex items-center space-x-1.5">
                        <XCircleIcon v-if="row.state === 'violated'" class="h-4 w-4" style="color:var(--danger-fg)" />
                        <CheckCircleIcon v-else-if="row.state === 'good'" class="h-4 w-4" style="color:var(--ok-fg)" />
                        <span style="font-size:13px;color:var(--fg);font-weight:500">{{ row.value }}</span>
                      </span>
                    </div>
                  </div>

                  <!-- Violations -->
                  <div v-if="selectedReport.violations && selectedReport.violations.length > 0" class="mt-5">
                    <h4 style="font-size:12.5px;font-weight:600;color:var(--danger-fg);margin-bottom:10px">Violations</h4>
                    <div v-for="v in selectedReport.violations" :key="v.check_type" class="violation">
                      <div style="font-size:13px;color:var(--danger-fg)">
                        <strong>{{ checkLabel(v.check_type) }}</strong>: expected {{ v.operator }} "{{ v.expected_value }}", got "{{ v.actual_value }}"
                      </div>
                      <div style="font-size:11.5px;color:var(--danger-fg);opacity:.8;margin-top:3px">Policy: {{ v.policy_name }} ({{ v.policy_action }})</div>
                    </div>
                  </div>
                </div>

                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button type="button" class="btn btn-ghost" @click="showDetailModal = false">Close</button>
                  </div>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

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
import { tr } from '@/i18n'
import { showDateTime } from '@/utils/dateTime'
import { ref, computed, onMounted, watch } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot, Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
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
  ExclamationCircleIcon,
  XMarkIcon,
  CheckIcon
} from '@heroicons/vue/24/outline'
import {
  listPolicies, createPolicy, updatePolicy, deletePolicy,
  replacePolicyRules, getPolicy,
  listReports, getComplianceSummary, triggerPostureCheck,
  type PosturePolicy, type PostureReport, type ComplianceSummary
} from '@/services/postureApi'

import AppTooltip from '@/components/ui/AppTooltip.vue'
import { useToast } from '@/composables/useToast'
import { apiErrorText } from '@/utils/apiErrorText'

const { showToast } = useToast()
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
  } else {
    // Sites that break a policy first, then by name: a new check must not
    // move the rows around.
    const rank = (r: any) => (r.compliance_status === 'non_compliant' ? 0 : 1)
    result.sort((a: any, b: any) => rank(a) - rank(b) || String(a.hostname).localeCompare(String(b.hostname)))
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
  { value: 'warn', label: tr('Warn'), icon: ExclamationTriangleIcon },
  { value: 'block', label: tr('Block'), icon: NoSymbolIcon }
]

const checkTypeOptions = [
  // Security services
  { value: 'firewall_enabled', label: tr('Firewall Enabled'), icon: FireIcon },
  { value: 'disk_encryption', label: tr('Disk Encryption'), icon: LockClosedIcon },
  { value: 'antivirus_active', label: tr('Antivirus Active'), icon: ShieldCheckIcon },
  { value: 'crowdsec_enabled', label: tr('CrowdSec Enabled'), icon: ShieldExclamationIcon },
  { value: 'suricata_enabled', label: tr('Suricata Enabled'), icon: SignalIcon },
  { value: 'auditd_enabled', label: tr('Audit Daemon Active'), icon: DocumentMagnifyingGlassIcon },
  // Installed VPN tooling
  { value: 'wireguard_installed', label: tr('WireGuard Installed'), icon: ServerStackIcon },
  { value: 'openvpn_installed', label: tr('OpenVPN Installed'), icon: ServerStackIcon },
  { value: 'strongswan_installed', label: tr('strongSwan Installed'), icon: LockClosedIcon },
  // Patch + update compliance
  { value: 'auto_updates_enabled', label: tr('Auto Updates Enabled'), icon: ArrowPathIcon },
  { value: 'security_updates_pending', label: tr('Pending Security Updates (count)'), icon: ExclamationCircleIcon },
  { value: 'reboot_required', label: tr('Reboot Required'), icon: ArrowPathIcon },
  { value: 'days_since_last_update', label: tr('Days Since Last Update'), icon: ClockIcon },
  // Hardening
  { value: 'mac_mode', label: tr('SELinux / AppArmor Mode'), icon: ShieldCheckIcon },
  { value: 'ssh_root_login_disabled', label: tr('SSH Root Login Disabled'), icon: KeyIcon },
  // Network + runtime
  { value: 'ip_forwarding_enabled', label: tr('IP Forwarding Enabled'), icon: GlobeAltIcon },
  { value: 'time_synced', label: tr('Time Synchronised (NTP)'), icon: ClockIcon },
  { value: 'disk_free_percent_root', label: tr('Disk Free % on /'), icon: CircleStackIcon },
  { value: 'crowdsec_decision_count', label: tr('CrowdSec Active Decisions (count)'), icon: BoltIcon },
  { value: 'ssh_bouncer_active', label: tr('SSH Bouncer Chain Active'), icon: KeyIcon },
  // System identity
  { value: 'os_version', label: tr('OS Version'), icon: CpuChipIcon },
  { value: 'os_name', label: tr('OS Name'), icon: DevicePhoneMobileIcon },
  { value: 'kernel_version', label: tr('Kernel Version'), icon: CommandLineIcon },
  { value: 'client_version', label: tr('Client Version'), icon: CpuChipIcon }
]

const operatorOptions = [
  { value: 'equals', label: tr('Equals'), symbol: '=' },
  { value: 'not_equals', label: tr('Not Equals'), symbol: '!=' },
  { value: 'gte', label: tr('At Least'), symbol: '>=' },
  { value: 'lte', label: tr('At Most'), symbol: '<=' },
  { value: 'contains', label: tr('Contains'), symbol: '~' },
  { value: 'regex', label: tr('Regex'), symbol: '.*' }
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
  const labels: Record<string, string> = { compliant: tr('Compliant'), non_compliant: tr('Non-compliant'), unknown: tr('Unknown') }
  return labels[s] || s
}

const formatTime = (t: string) => {
  if (!t) return '-'
  return showDateTime(t)
}

const formatCheckType = (ct: string) => ct.replace(/_/g, ' ').replace(/\b\w/g, c => c.toUpperCase())

const formatValue = (v: any) => {
  if (typeof v === 'boolean' || v === 'true' || v === 'false') return String(v) === 'true' ? tr('Yes') : tr('No')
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
    showToast(tr('Failed to start the posture check: {0}', [apiErrorText(err)]), 'error')
    checkingAgents.value.delete(agentId)
  }
}

const checkLabel = (key: string) => checkTypeOptions.find(c => c.value === key)?.label || formatCheckType(key)

// Checks where the good answer is not "true".
const goodValues: Record<string, string> = { reboot_required: 'false', security_updates_pending: '0' }

// The rows of a report. A cross marks only what breaks a policy; plain facts
// (versions, counts) carry no mark. Keys with a leading underscore are notes
// of the collector about itself.
const reportRows = (report: PostureReport) => {
  const violated = new Set((report.violations || []).map(v => v.check_type))
  return Object.entries(report.report_data || {})
    .filter(([key]) => !key.startsWith('_'))
    .map(([key, value]) => {
      const good = String(value) === (goodValues[key] ?? 'true')
      return {
        key,
        label: checkLabel(key),
        value: key === 'uptime' ? formatUptime(value) : formatValue(value),
        state: violated.has(key) ? 'violated' : (good ? 'good' : 'plain')
      }
    })
}

// --- CRUD actions ---
const editPolicy = async (policy: PosturePolicy) => {
  editingPolicy.value = policy
  const full = await getPolicy(policy.id)
  policyForm.value = {
    name: full.name,
    description: full.description,
    // Quarantine was removed (it blocked the same traffic); it counts as block.
    action: full.action === 'quarantine' ? 'block' : full.action,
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
      await replacePolicyRules(editingPolicy.value.id, policyForm.value.rules)
    } else {
      const id = await createPolicy({
        name: policyForm.value.name,
        description: policyForm.value.description,
        action: policyForm.value.action,
        priority: policyForm.value.priority
      })
      await replacePolicyRules(id, policyForm.value.rules)
    }
    showPolicyModal.value = false
    await fetchData()
  } catch (err: any) {
    console.error('Failed to save policy:', err)
    showToast(tr('Failed to save the policy: {0}', [apiErrorText(err)]), 'error')
  }
}

const togglePolicy = async (policy: PosturePolicy) => {
  try {
    await updatePolicy(policy.id, { enabled: !policy.enabled })
    policy.enabled = !policy.enabled
  } catch (err: any) {
    console.error('Failed to toggle policy:', err)
    showToast(tr('Failed to switch the policy: {0}', [apiErrorText(err)]), 'error')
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
    showToast(tr('Failed to delete the policy: {0}', [apiErrorText(err)]), 'error')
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

<style scoped>
/* ===== KPI sub-elements (mockup .dx-kpi .mk/.v/.d/::after — not in global console-kit) ===== */
.dx-kpi{padding:20px 20px 22px}
.dx-kpi::after{content:"";position:absolute;left:0;right:0;bottom:0;height:3px;background:var(--acc,linear-gradient(90deg,var(--teal),transparent))}
.dx-kpi .mk{width:34px;height:34px;border-radius:10px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;flex:none}
.dx-kpi .mk :deep(svg){width:18px;height:18px}
.dx-kpi .v{font-size:36px;font-weight:700;letter-spacing:-.03em;line-height:1;margin:16px 0 6px;color:var(--fg)}
.dx-kpi .d{font-size:11.5px;color:var(--fg-4)}

/* ===== section-head (mockup) ===== */
.section-head{display:flex;align-items:center;justify-content:space-between;gap:16px;flex-wrap:wrap}
.section-head .sl{display:flex;align-items:center;gap:13px}
.section-head .sgi{width:40px;height:40px;border-radius:11px;background:var(--teal);color:#04231d;display:flex;align-items:center;justify-content:center;flex:none}
.section-head .sgi :deep(svg){width:20px;height:20px}
.section-head h3{font-size:17px;font-weight:700;margin:0;color:var(--fg)}

/* ===== pager (mockup) ===== */
.pager{display:flex;align-items:center;gap:10px}
.pager button{width:32px;height:32px;border-radius:9px;border:1px solid var(--line-2);background:transparent;color:var(--fg-3);cursor:pointer;display:flex;align-items:center;justify-content:center;transition:.2s}
.pager button:hover:not(:disabled){border-color:var(--line-teal);color:var(--teal)}
.pager button:disabled{opacity:.4;cursor:not-allowed}
.pager button :deep(svg){width:15px;height:15px}
.pager .pinfo{font-family:var(--mono);font-size:12px;color:var(--fg-3)}

/* ===== table sort headers ===== */
.sortbtn{display:inline-flex;align-items:center;gap:6px;background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;letter-spacing:inherit;text-transform:inherit;padding:0}
.sortbtn .sortic{width:14px;height:14px;color:var(--fg-4)}
.sortbtn .sortic.dim{visibility:hidden}
.sortbtn:hover .sortic.dim{visibility:visible}

/* ===== row cells (mockup) ===== */
.mono-cell{font-family:var(--mono);font-size:12.5px;color:var(--fg-2)}
.compliant{display:inline-flex;align-items:center;gap:7px;font-family:var(--mono);font-size:12.5px;font-weight:600;color:var(--ok-fg)}
.compliant::before{content:"";width:7px;height:7px;border-radius:50%;background:var(--ok-fg)}
.noncompliant{display:inline-flex;align-items:center;gap:7px;font-family:var(--mono);font-size:12.5px;font-weight:600;color:var(--danger-fg)}
.noncompliant::before{content:"";width:7px;height:7px;border-radius:50%;background:var(--danger-fg)}
.unknownstat{display:inline-flex;align-items:center;gap:7px;font-family:var(--mono);font-size:12.5px;font-weight:600;color:var(--fg-3)}
.unknownstat::before{content:"";width:7px;height:7px;border-radius:50%;background:var(--fg-3)}

/* action tag (warn/block/quarantine) */
.atag{font-family:var(--mono);font-size:11px;font-weight:600;padding:4px 9px;border-radius:7px;border:1px solid;text-transform:capitalize}
.atag.warn{color:var(--warn-fg);background:rgba(245,158,11,.12);border-color:rgba(245,158,11,.3)}
.atag.block{color:var(--danger-fg);background:rgba(238,66,61,.12);border-color:rgba(238,66,61,.3)}
.atag.quarantine{color:var(--teal);background:rgba(0,205,171,.12);border-color:var(--line-teal)}

/* ===== row action buttons (mockup .rowacts) ===== */
.rowacts{display:flex;align-items:center;gap:3px;justify-content:flex-end}
.rowacts button{width:28px;height:28px;border-radius:7px;border:0;background:transparent;color:var(--fg-4);cursor:pointer;display:flex;align-items:center;justify-content:center;transition:.15s}
.rowacts button :deep(svg){width:15px;height:15px}
.rowacts button:hover{background:rgba(0,205,171,.1);color:var(--teal)}
.rowacts button.del:hover{background:rgba(238,66,61,.12);color:var(--danger-fg)}

/* ===== toggle (mockup .tog — reuse global; ensure svg-free render) ===== */
.tog{outline:none}
.tog:focus-visible{box-shadow:0 0 0 3px rgba(0,205,171,.25)}

/* ===== buttons (mockup admin-kit: inline, auto-width) ===== */
.btn{width:auto;display:inline-flex;align-items:center;justify-content:center;gap:8px;font-family:var(--sans);font-weight:600;font-size:13.5px;border:0;cursor:pointer;border-radius:11px;padding:10px 17px;transition:.2s;white-space:nowrap}
.btn :deep(svg){width:16px;height:16px;margin:0}
.btn-sm{padding:7px 13px;font-size:12.5px;border-radius:9px}
.btn-primary{background:var(--teal);color:#04231d;box-shadow:0 10px 24px -10px rgba(0,205,171,.6)}
.btn-primary:hover{background:var(--teal-2);transform:translateY(-1px)}
.btn-ghost{background:transparent;color:var(--fg);border:1px solid var(--line-2)}
.btn-ghost:hover{border-color:var(--line-teal);background:rgba(0,205,171,.06)}
.btn-danger{background:rgba(238,66,61,.12);color:var(--danger-fg);border:1px solid rgba(238,66,61,.3)}
.btn-danger:hover{background:rgba(238,66,61,.2)}

/* ===== priority stepper ===== */
.stepper{display:flex;align-items:center;border:1px solid var(--line-2);border-radius:10px;background:var(--surface-2);overflow:hidden}
:global(body.light) .stepper{background:#fff}
.stepper button{display:flex;align-items:center;justify-content:center;padding:8px 9px;background:transparent;border:0;cursor:pointer;color:var(--fg-3);transition:.15s}
.stepper button:hover{background:rgba(0,205,171,.1);color:var(--teal)}
.stepper button :deep(svg){width:15px;height:15px}
.stepper .stepval{font-family:var(--mono);font-size:13.5px;font-weight:600;color:var(--fg);min-width:44px;text-align:center;padding:6px 4px;border-left:1px solid var(--line-2);border-right:1px solid var(--line-2)}

/* priority quick presets */
.preset{font-family:var(--mono);font-size:11.5px;font-weight:600;padding:5px 9px;border-radius:8px;border:1px solid var(--line-2);background:transparent;color:var(--fg-3);cursor:pointer;transition:.15s}
.preset:hover{border-color:var(--line-teal);color:var(--teal)}
.preset.on{background:rgba(0,205,171,.12);border-color:var(--line-teal);color:var(--teal)}

/* operator dropdown symbol (used inside the Rules .seldrop options) */
.opsym{font-family:var(--mono);font-size:12px;color:var(--fg-4);width:18px;text-align:center;display:inline-block}

/* add-rule link + rule delete */
.addrule{font-family:var(--sans);font-size:12.5px;font-weight:600;color:var(--teal);background:transparent;border:0;cursor:pointer;transition:.15s}
.addrule:hover{color:var(--teal-2)}
.rule-del{width:36px;height:36px;border-radius:9px;border:1px solid var(--line-2);background:transparent;color:var(--fg-4);cursor:pointer;display:flex;align-items:center;justify-content:center;flex:none;transition:.15s}
.rule-del:hover{border-color:rgba(238,66,61,.4);color:var(--danger-fg);background:rgba(238,66,61,.08)}
.rule-del :deep(svg){width:15px;height:15px}

/* ===== report detail rows + violations ===== */
.detail-row{display:flex;align-items:center;justify-content:space-between;padding:11px 0;border-bottom:1px solid var(--line)}
.detail-row:last-child{border-bottom:0}
.violation{border:1px solid rgba(238,66,61,.3);background:rgba(238,66,61,.06);border-radius:10px;padding:12px 14px;margin-bottom:8px}
</style>

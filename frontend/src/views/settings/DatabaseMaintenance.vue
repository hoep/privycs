<template>
  <div class="set-pane">
    <!-- Header -->
    <div class="pane-h">
      <div class="l">
        <span class="pk">[ DATA ]</span>
        <h2>Database Maintenance</h2>
        <p>Manage database health, run maintenance operations, and configure scheduled tasks</p>
      </div>
      <div class="btnbar" style="margin:0">
        <button
          @click="refreshData"
          :disabled="loading"
          class="btn btn-ghost btn-sm"
        >
          <ArrowPathIcon class="h-4 w-4" :class="{ 'animate-spin': loading }" />
          Refresh
        </button>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="loading && !dbHealth" class="flex justify-center py-12">
      <ArrowPathIcon class="h-8 w-8 animate-spin" style="color:var(--teal)" />
    </div>

    <!-- Content -->
    <div v-else class="space-y-8">
      <!-- Database Overview Cards -->
      <div class="stiles">
        <div class="stile">
          <div class="l">Database Size</div>
          <div class="v teal sm">{{ dbHealth?.database_size_human || '0 B' }}</div>
          <div class="d">On disk</div>
        </div>
        <div class="stile">
          <div class="l">Total Tables</div>
          <div class="v">{{ dbHealth?.total_tables || 0 }}</div>
          <div class="d">Tracked relations</div>
        </div>
        <div class="stile">
          <div class="l">Tables Need Vacuum</div>
          <div class="v" :class="(dbHealth?.tables_need_vacuum || 0) > 0 ? 'warn' : ''">
            {{ dbHealth?.tables_need_vacuum || 0 }}
          </div>
          <div class="d">Pending cleanup</div>
        </div>
        <div class="stile">
          <div class="l">Avg Bloat</div>
          <div class="v" :class="(dbHealth?.avg_bloat_percent || 0) > 20 ? 'danger' : ''">
            {{ (dbHealth?.avg_bloat_percent || 0).toFixed(1) }}%
          </div>
          <div class="d">Across all tables</div>
        </div>
      </div>

      <!-- Maintenance Actions -->
      <div class="scard">
        <div class="scard-h">
          <span class="ci"><CircleStackIcon class="h-5 w-5" /></span>
          <div>
            <b>Maintenance Operations</b>
            <div class="sub">Run database maintenance tasks to optimize performance</div>
          </div>
        </div>
        <div class="scard-b">
          <div class="sgrid2" style="grid-template-columns:repeat(auto-fit,minmax(220px,1fr))">
            <!-- VACUUM Button -->
            <div style="border:1px solid var(--line);border-radius:10px;padding:14px;background:var(--surface-2)">
              <div class="flex items-center justify-between mb-2">
                <div class="t txt mono" style="letter-spacing:.04em">VACUUM</div>
                <span v-if="operations['vacuum']?.status === 'running'" class="st active">Running</span>
              </div>
              <div class="d" style="margin-bottom:12px">Clean up dead tuples and free space</div>
              <button
                @click="runVacuum(false)"
                :disabled="operations['vacuum']?.status === 'running'"
                class="btn btn-primary btn-sm"
                style="width:100%;justify-content:center"
              >
                <PlayIcon class="h-4 w-4" />
                Run VACUUM
              </button>
            </div>

            <!-- VACUUM FULL Button -->
            <div style="border:1px solid var(--line);border-radius:10px;padding:14px;background:var(--surface-2)">
              <div class="flex items-center justify-between mb-2">
                <div class="t txt mono" style="letter-spacing:.04em">VACUUM FULL</div>
                <span v-if="operations['vacuum_full']?.status === 'running'" class="st warn">Running</span>
              </div>
              <div class="d" style="margin-bottom:12px">Reclaim all space (requires lock)</div>
              <button
                @click="confirmVacuumFull"
                :disabled="operations['vacuum_full']?.status === 'running'"
                class="btn btn-primary btn-sm"
                style="width:100%;justify-content:center"
              >
                <PlayIcon class="h-4 w-4" />
                Run VACUUM FULL
              </button>
            </div>

            <!-- ANALYZE Button -->
            <div style="border:1px solid var(--line);border-radius:10px;padding:14px;background:var(--surface-2)">
              <div class="flex items-center justify-between mb-2">
                <div class="t txt mono" style="letter-spacing:.04em">ANALYZE</div>
                <span v-if="operations['analyze']?.status === 'running'" class="st active">Running</span>
              </div>
              <div class="d" style="margin-bottom:12px">Update query planner statistics</div>
              <button
                @click="runAnalyze()"
                :disabled="operations['analyze']?.status === 'running'"
                class="btn btn-primary btn-sm"
                style="width:100%;justify-content:center"
              >
                <PlayIcon class="h-4 w-4" />
                Run ANALYZE
              </button>
            </div>

            <!-- REINDEX Button -->
            <div style="border:1px solid var(--line);border-radius:10px;padding:14px;background:var(--surface-2)">
              <div class="flex items-center justify-between mb-2">
                <div class="t txt mono" style="letter-spacing:.04em">REINDEX</div>
                <span v-if="operations['reindex']?.status === 'running'" class="st active">Running</span>
              </div>
              <div class="d" style="margin-bottom:12px">Rebuild all indexes (concurrent)</div>
              <button
                @click="runReindex()"
                :disabled="operations['reindex']?.status === 'running'"
                class="btn btn-primary btn-sm"
                style="width:100%;justify-content:center"
              >
                <PlayIcon class="h-4 w-4" />
                Run REINDEX
              </button>
            </div>
          </div>

          <!-- pg_repack Section -->
          <div class="mt-6" style="border:1px solid var(--line);border-radius:10px;padding:14px;background:var(--surface-2)">
            <div class="flex items-center justify-between" style="flex-wrap:wrap;gap:12px">
              <div>
                <div class="t txt mono" style="letter-spacing:.04em">pg_repack (Online Reorg)</div>
                <div class="d">Reorganize tables without locks</div>
              </div>
              <div class="flex items-center" style="gap:12px">
                <span v-if="dbHealth?.pg_repack_installed" class="st active">
                  <CheckCircleIcon class="h-4 w-4" />
                  Installed
                </span>
                <span v-else class="st warn">
                  <ExclamationCircleIcon class="h-4 w-4" />
                  Not Installed
                </span>
                <button
                  v-if="dbHealth?.pg_repack_installed"
                  @click="runRepack()"
                  :disabled="operations['repack']?.status === 'running'"
                  class="btn btn-primary btn-sm"
                >
                  <PlayIcon class="h-4 w-4" />
                  Run pg_repack
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Scheduled Maintenance Section -->
      <div class="scard">
        <div class="scard-h">
          <span class="ci"><ArrowPathIcon class="h-5 w-5" /></span>
          <div>
            <b>Scheduled Maintenance</b>
            <div class="sub">Configure automatic maintenance runs</div>
          </div>
          <span class="st" :class="scheduledConfig.enabled ? 'active' : ''" style="margin-left:auto">
            {{ scheduledConfig.enabled ? 'Enabled' : 'Disabled' }}
          </span>
        </div>
        <div class="scard-b">
          <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
            <!-- Configuration -->
            <div class="space-y-4">
              <div class="setrow">
                <div>
                  <div class="t">Enable Scheduled Maintenance</div>
                  <div class="d">Run maintenance on a recurring interval</div>
                </div>
                <AppSwitch :model-value="scheduledConfig.enabled" @update:model-value="toggleScheduledMaintenance" size="md" />
              </div>

              <div>
                <label class="fl">Run Interval (hours)</label>
                <div class="flex items-center space-x-2">
                  <NumberInput
                    v-model="scheduledConfig.interval_hours"
                    @update:modelValue="updateScheduledConfig"
                    :min="1"
                    :max="168"
                    size="sm"
                    inputClass="w-20"
                  />
                  <span class="fh" style="margin:0 0 0 8px">hours</span>
                </div>
              </div>

              <div class="space-y-2">
                <label class="fl">Operations</label>
                <div class="setrow">
                  <div><div class="t">VACUUM ANALYZE</div></div>
                  <AppSwitch v-model="scheduledConfig.vacuum_enabled" @update:model-value="updateScheduledConfig" size="md" />
                </div>
                <div class="setrow">
                  <div><div class="t">ANALYZE only</div><div class="d">If VACUUM disabled</div></div>
                  <AppSwitch v-model="scheduledConfig.analyze_enabled" @update:model-value="updateScheduledConfig" :disabled="scheduledConfig.vacuum_enabled" size="md" />
                </div>
                <div class="setrow">
                  <div><div class="t">REINDEX</div><div class="d">Concurrent</div></div>
                  <AppSwitch v-model="scheduledConfig.reindex_enabled" @update:model-value="updateScheduledConfig" size="md" />
                </div>
              </div>

              <button
                @click="runScheduledNow"
                :disabled="scheduledSaving"
                class="btn btn-primary btn-sm"
              >
                <PlayIcon class="h-4 w-4" />
                Run Now
              </button>
            </div>

            <!-- Status -->
            <div style="border:1px solid var(--line);border-radius:10px;padding:14px;background:var(--surface-2)">
              <div class="t" style="margin-bottom:10px">Status</div>

              <div v-if="scheduledConfig.last_run" class="space-y-2">
                <div class="flex justify-between txt">
                  <span style="color:var(--fg-3)">Last Run:</span>
                  <span style="color:var(--fg)">{{ formatRelativeTime(scheduledConfig.last_run) }}</span>
                </div>
                <div class="flex justify-between txt">
                  <span style="color:var(--fg-3)">Status:</span>
                  <span
                    :style="{
                      color: scheduledConfig.last_run_status === 'success' ? 'var(--ok-fg)'
                        : scheduledConfig.last_run_status === 'partial_failure' ? 'var(--warn-fg)'
                        : scheduledConfig.last_run_status === 'failed' ? 'var(--danger-fg)'
                        : 'var(--fg-2)'
                    }"
                  >
                    {{ scheduledConfig.last_run_status || 'N/A' }}
                  </span>
                </div>
                <div class="flex justify-between txt">
                  <span style="color:var(--fg-3)">Duration:</span>
                  <span style="color:var(--fg)">{{ formatDuration(scheduledConfig.last_run_duration_ms) }}</span>
                </div>
                <div v-if="scheduledConfig.last_run_message" class="txt">
                  <span style="color:var(--fg-3)">Message:</span>
                  <p class="mt-1 txt-xs break-all" style="color:var(--fg)">{{ scheduledConfig.last_run_message }}</p>
                </div>
              </div>
              <div v-else class="txt" style="color:var(--fg-3)">
                No maintenance runs yet
              </div>

              <div v-if="scheduledConfig.enabled && scheduledConfig.next_run" class="pt-3 mt-3" style="border-top:1px solid var(--line)">
                <div class="flex justify-between txt">
                  <span style="color:var(--fg-3)">Next Run:</span>
                  <span style="color:var(--teal);font-weight:600">{{ formatRelativeTime(scheduledConfig.next_run) }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Autovacuum Configuration Section -->
      <div class="scard">
        <div class="scard-h">
          <span class="ci"><ChartPieIcon class="h-5 w-5" /></span>
          <div>
            <b>Autovacuum Configuration</b>
            <div class="sub">Configure PostgreSQL automatic maintenance parameters</div>
          </div>
        </div>
        <div class="scard-b">
          <div class="sgrid3">
            <!-- Vacuum Threshold -->
            <div>
              <div class="flex items-center space-x-2">
                <label class="fl" style="margin:0">Vacuum Threshold</label>
                <AppTooltip :text="autovacuumTooltips.vacuum_threshold">
                  <InformationCircleIcon class="h-4 w-4" style="color:var(--fg-3);cursor:help" />
                </AppTooltip>
              </div>
              <NumberInput
                v-model="autovacuumConfig.autovacuum_vacuum_threshold"
                @update:modelValue="updateAutovacuumConfig"
                :min="0"
                :step="10"
                size="sm"
              />
              <p class="fh">Default: 50 tuples</p>
            </div>

            <!-- Analyze Threshold -->
            <div>
              <div class="flex items-center space-x-2">
                <label class="fl" style="margin:0">Analyze Threshold</label>
                <AppTooltip :text="autovacuumTooltips.analyze_threshold">
                  <InformationCircleIcon class="h-4 w-4" style="color:var(--fg-3);cursor:help" />
                </AppTooltip>
              </div>
              <NumberInput
                v-model="autovacuumConfig.autovacuum_analyze_threshold"
                @update:modelValue="updateAutovacuumConfig"
                :min="0"
                :step="10"
                size="sm"
              />
              <p class="fh">Default: 50 tuples</p>
            </div>

            <!-- Vacuum Scale Factor -->
            <div>
              <div class="flex items-center space-x-2">
                <label class="fl" style="margin:0">Vacuum Scale Factor</label>
                <AppTooltip :text="autovacuumTooltips.vacuum_scale_factor">
                  <InformationCircleIcon class="h-4 w-4" style="color:var(--fg-3);cursor:help" />
                </AppTooltip>
              </div>
              <NumberInput
                v-model="autovacuumConfig.autovacuum_vacuum_scale_factor"
                @update:modelValue="updateAutovacuumConfig"
                :min="0"
                :max="1"
                :step="0.05"
                size="sm"
              />
              <p class="fh">Default: 0.2 (20%)</p>
            </div>

            <!-- Analyze Scale Factor -->
            <div>
              <div class="flex items-center space-x-2">
                <label class="fl" style="margin:0">Analyze Scale Factor</label>
                <AppTooltip :text="autovacuumTooltips.analyze_scale_factor">
                  <InformationCircleIcon class="h-4 w-4" style="color:var(--fg-3);cursor:help" />
                </AppTooltip>
              </div>
              <NumberInput
                v-model="autovacuumConfig.autovacuum_analyze_scale_factor"
                @update:modelValue="updateAutovacuumConfig"
                :min="0"
                :max="1"
                :step="0.05"
                size="sm"
              />
              <p class="fh">Default: 0.1 (10%)</p>
            </div>

            <!-- Naptime -->
            <div>
              <div class="flex items-center space-x-2">
                <label class="fl" style="margin:0">Naptime (seconds)</label>
                <AppTooltip :text="autovacuumTooltips.naptime">
                  <InformationCircleIcon class="h-4 w-4" style="color:var(--fg-3);cursor:help" />
                </AppTooltip>
              </div>
              <NumberInput
                v-model="autovacuumConfig.autovacuum_naptime"
                @update:modelValue="updateAutovacuumConfig"
                :min="1"
                :step="10"
                size="sm"
              />
              <p class="fh">Default: 60 seconds</p>
            </div>
          </div>
        </div>
      </div>

      <!-- Running Operations Status -->
      <div v-if="Object.keys(operations).length > 0" class="scard">
        <div class="scard-h">
          <span class="ci"><ArrowPathIcon class="h-5 w-5" /></span>
          <div>
            <b>Operation Status</b>
            <div class="sub">Live maintenance task progress</div>
          </div>
        </div>
        <div class="scard-b">
          <div class="space-y-3">
            <div
              v-for="(op, key) in operations"
              :key="key"
              class="flex items-center justify-between p-3"
              style="border:1px solid var(--line);border-radius:10px;background:var(--surface-2)"
            >
              <div class="flex items-center space-x-3">
                <ArrowPathIcon v-if="op.status === 'running'" class="h-5 w-5 animate-spin" style="color:var(--teal)" />
                <CheckCircleIcon v-else-if="op.status === 'completed'" class="h-5 w-5" style="color:var(--ok-fg)" />
                <XCircleIcon v-else class="h-5 w-5" style="color:var(--danger-fg)" />
                <div>
                  <p class="font-medium" :style="{ color: op.status === 'running' ? 'var(--teal)' : 'var(--fg)' }">
                    {{ op.operation.toUpperCase().replace('_', ' ') }} is {{ op.status === 'running' ? 'running in background' : op.status }}
                  </p>
                  <p class="txt" style="color:var(--fg-3)">
                    Started {{ formatRelativeTime(op.started_at) }} on all tables
                  </p>
                  <p v-if="op.status === 'running'" class="txt-xs mt-1" style="color:var(--fg-4)">
                    This operation may take several minutes. You can leave this page - the operation will continue.
                  </p>
                </div>
              </div>
              <span class="txt" style="color:var(--fg-3)">
                {{ formatTime(op.started_at) }}
              </span>
            </div>
          </div>
        </div>
      </div>

      <!-- Tables List with Pagination -->
      <div class="scard">
        <div class="scard-h">
          <span class="ci"><TableCellsIcon class="h-5 w-5" /></span>
          <div>
            <b>Table Statistics</b>
            <div class="sub">Health metrics for each table</div>
          </div>
          <span class="st" style="margin-left:auto">
            {{ paginatedTables.length }} of {{ dbHealth?.tables?.length || 0 }}
          </span>
        </div>
        <div class="scard-b" style="padding-left:0;padding-right:0">
          <div class="overflow-x-auto">
            <table class="stbl min-w-full">
              <thead>
                <tr>
                  <th class="px-4 py-2 text-left">Table</th>
                  <th class="px-4 py-2 text-left">Total Size</th>
                  <th class="px-4 py-2 text-left">Live / Dead</th>
                  <th class="px-4 py-2 text-left">Bloat %</th>
                  <th class="px-4 py-2 text-left">Last Vacuum</th>
                  <th class="px-4 py-2 text-left">Last Analyze</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="table in paginatedTables" :key="table.full_table_name">
                  <td class="px-4 py-3 whitespace-nowrap font-medium">
                    {{ table.table_name }}
                  </td>
                  <td class="px-4 py-3 whitespace-nowrap dim">
                    {{ table.total_size_human }}
                  </td>
                  <td class="px-4 py-3 whitespace-nowrap dim">
                    {{ formatNumber(table.live_tuples) }} /
                    <span :style="{ color: table.dead_tuples > 1000 ? 'var(--warn-fg)' : 'var(--fg-3)' }">
                      {{ formatNumber(table.dead_tuples) }}
                    </span>
                  </td>
                  <td class="px-4 py-3 whitespace-nowrap">
                    <span
                      class="st"
                      :class="{
                        'active': table.bloat_percent < 10,
                        'warn': table.bloat_percent >= 10 && table.bloat_percent < 30
                      }"
                      :style="table.bloat_percent >= 30 ? 'color:var(--danger-fg);border-color:var(--danger-fg)' : ''"
                    >
                      {{ table.bloat_percent?.toFixed(1) || '0.0' }}%
                    </span>
                  </td>
                  <td class="px-4 py-3 whitespace-nowrap dim">
                    {{ table.last_vacuum ? formatRelativeTime(table.last_vacuum) : table.last_autovacuum ? formatRelativeTime(table.last_autovacuum) : 'Never' }}
                  </td>
                  <td class="px-4 py-3 whitespace-nowrap dim">
                    {{ table.last_analyze ? formatRelativeTime(table.last_analyze) : table.last_autoanalyze ? formatRelativeTime(table.last_autoanalyze) : 'Never' }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <!-- Pagination -->
          <div class="btnbar" style="margin-top:14px;padding:0 16px">
            <div class="txt" style="color:var(--fg-3)">
              Page {{ currentPage }} of {{ totalPages }}
            </div>
            <div class="sp"></div>
            <button
              @click="currentPage = Math.max(1, currentPage - 1)"
              :disabled="currentPage === 1"
              class="btn btn-ghost btn-sm"
            >
              Previous
            </button>
            <button
              @click="currentPage = Math.min(totalPages, currentPage + 1)"
              :disabled="currentPage === totalPages"
              class="btn btn-ghost btn-sm"
            >
              Next
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- VACUUM FULL Confirmation Modal -->
    <TransitionRoot as="template" :show="showVacuumFullConfirm">
      <Dialog as="div" class="relative z-50" @close="cancelVacuumFull">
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
              <DialogPanel class="dlg dlg--sm">
                <div class="dlg-head">
                  <span class="gi">
                    <ExclamationTriangleIcon aria-hidden="true" />
                  </span>
                  <div>
                    <span class="k"><span class="br">[</span> VACUUM FULL <span class="br">]</span></span>
                    <DialogTitle as="h3">Warning: VACUUM FULL</DialogTitle>
                    <p class="sub">Locks the entire database while it runs — review before continuing.</p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="cancelVacuumFull">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>

                <div class="dlg-body">
                  <p class="txt" style="color:var(--fg-3)">
                    VACUUM FULL will <strong style="color:var(--warn-fg)">lock the entire database</strong> during execution.
                    This means:
                  </p>
                  <ul class="mt-2 txt list-disc list-inside space-y-1" style="color:var(--fg-3)">
                    <li>All read and write operations will be blocked</li>
                    <li>Users may experience connection timeouts</li>
                    <li>The operation can take several minutes for large tables</li>
                    <li>This should only be run during maintenance windows</li>
                  </ul>
                  <p class="mt-3 txt" style="color:var(--fg-3)">
                    Consider using <strong style="color:var(--fg)">pg_repack</strong> instead for online reorganization without locks.
                  </p>
                </div>

                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button type="button" class="btn btn-ghost" @click="cancelVacuumFull">Cancel</button>
                    <button type="button" class="btn btn-danger" @click="executeVacuumFull">Run VACUUM FULL</button>
                  </div>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>
  </div>
</template>

<script setup lang="ts">
import { tr } from '@/i18n'
import { showTime } from '@/utils/dateTime'
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import {
  ArrowPathIcon,
  CircleStackIcon,
  TableCellsIcon,
  ExclamationTriangleIcon,
  ChartPieIcon,
  PlayIcon,
  CheckCircleIcon,
  XCircleIcon,
  ExclamationCircleIcon,
  ChevronUpIcon,
  ChevronDownIcon,
  InformationCircleIcon,
  XMarkIcon
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import { useToast } from '@/composables/useToast'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import AppTooltip from '@/components/ui/AppTooltip.vue'
import NumberInput from '@/components/ui/NumberInput.vue'

interface TableHealth {
  schema_name: string
  table_name: string
  full_table_name: string
  total_size_bytes: number
  total_size_human: string
  live_tuples: number
  dead_tuples: number
  bloat_percent: number
  last_vacuum: string | null
  last_autovacuum: string | null
  last_analyze: string | null
  last_autoanalyze: string | null
}

interface DBHealth {
  database_name: string
  database_size_bytes: number
  database_size_human: string
  total_tables: number
  total_dead_tuples: number
  tables_need_vacuum: number
  tables_high_bloat: number
  avg_bloat_percent: number
  pg_repack_installed: boolean
  tables: TableHealth[]
}

interface Operation {
  id: string
  operation: string
  table_name?: string
  status: 'running' | 'completed' | 'failed'
  started_at: string
  completed_at?: string
  progress?: string
  message?: string
  error?: string
}

const { showToast } = useToast()

const loading = ref(false)
const dbHealth = ref<DBHealth | null>(null)
const operations = ref<Record<string, Operation>>({})
const currentPage = ref(1)
const pageSize = 20
let pollInterval: ReturnType<typeof setInterval> | null = null

// Scheduled maintenance state
interface ScheduledConfig {
  enabled: boolean
  interval_hours: number
  vacuum_enabled: boolean
  analyze_enabled: boolean
  reindex_enabled: boolean
  last_run: string | null
  next_run: string | null
  last_run_status: string | null
  last_run_message: string | null
  last_run_duration_ms: number | null
}

const scheduledConfig = ref<ScheduledConfig>({
  enabled: false,
  interval_hours: 24,
  vacuum_enabled: true,
  analyze_enabled: true,
  reindex_enabled: false,
  last_run: null,
  next_run: null,
  last_run_status: null,
  last_run_message: null,
  last_run_duration_ms: null
})
const scheduledSaving = ref(false)

// VACUUM FULL confirmation modal
const showVacuumFullConfirm = ref(false)

// Autovacuum parameters
interface AutovacuumConfig {
  autovacuum_vacuum_threshold: number
  autovacuum_analyze_threshold: number
  autovacuum_vacuum_scale_factor: number
  autovacuum_analyze_scale_factor: number
  autovacuum_naptime: number
}

const autovacuumConfig = ref<AutovacuumConfig>({
  autovacuum_vacuum_threshold: 50,
  autovacuum_analyze_threshold: 50,
  autovacuum_vacuum_scale_factor: 0.2,
  autovacuum_analyze_scale_factor: 0.1,
  autovacuum_naptime: 60
})

const autovacuumTooltips = {
  vacuum_threshold: tr('Minimum number of dead tuples before VACUUM is triggered. Lower values = more frequent vacuuming.'),
  analyze_threshold: tr('Minimum number of changed tuples before ANALYZE is triggered. Lower values = more frequent statistics updates.'),
  vacuum_scale_factor: tr('Fraction of table size added to vacuum_threshold. E.g., 0.2 = VACUUM when dead tuples > threshold + 20% of table rows.'),
  analyze_scale_factor: tr('Fraction of table size added to analyze_threshold. E.g., 0.1 = ANALYZE when changes > threshold + 10% of table rows.'),
  naptime: tr('Time in seconds between autovacuum runs. Lower = more responsive but more CPU overhead.')
}

// Operation color mapping
const getOperationColors = (operation: string, status: string) => {
  const colorMap: Record<string, { bg: string; text: string; spinner: string }> = {
    vacuum: {
      bg: status === 'running' ? 'bg-primary-50 dark:bg-primary-900/20' : status === 'completed' ? 'bg-primary-50 dark:bg-primary-900/20' : 'bg-primary-50 dark:bg-primary-900/20',
      text: 'text-primary-600 dark:text-primary-400',
      spinner: 'text-info-500'
    },
    vacuum_full: {
      bg: status === 'running' ? 'bg-primary-50 dark:bg-primary-900/20' : status === 'completed' ? 'bg-primary-50 dark:bg-primary-900/20' : 'bg-primary-50 dark:bg-primary-900/20',
      text: 'text-primary-600 dark:text-primary-400',
      spinner: 'text-warning-500'
    },
    analyze: {
      bg: status === 'running' ? 'bg-primary-50 dark:bg-primary-900/20' : status === 'completed' ? 'bg-primary-50 dark:bg-primary-900/20' : 'bg-primary-50 dark:bg-primary-900/20',
      text: 'text-primary-600 dark:text-primary-400',
      spinner: 'text-success-500'
    },
    reindex: {
      bg: status === 'running' ? 'bg-primary-50 dark:bg-primary-900/20' : status === 'completed' ? 'bg-primary-50 dark:bg-primary-900/20' : 'bg-primary-50 dark:bg-primary-900/20',
      text: 'text-primary-600 dark:text-primary-400',
      spinner: 'text-secondary-500'
    },
    repack: {
      bg: status === 'running' ? 'bg-primary-50 dark:bg-primary-900/20' : status === 'completed' ? 'bg-primary-50 dark:bg-primary-900/20' : 'bg-primary-50 dark:bg-primary-900/20',
      text: 'text-primary-600 dark:text-primary-400',
      spinner: 'text-secondary-500'
    }
  }
  return colorMap[operation] || colorMap.vacuum
}

const totalPages = computed(() => {
  if (!dbHealth.value?.tables) return 1
  return Math.ceil(dbHealth.value.tables.length / pageSize)
})

const paginatedTables = computed(() => {
  if (!dbHealth.value?.tables) return []
  const start = (currentPage.value - 1) * pageSize
  return dbHealth.value.tables.slice(start, start + pageSize)
})

const formatNumber = (num: number) => {
  return new Intl.NumberFormat().format(num)
}

const formatTime = (dateStr: string) => {
  if (!dateStr) return ''
  return showTime(dateStr)
}

const formatDuration = (ms: number | null) => {
  if (!ms) return 'N/A'

  const seconds = Math.floor(ms / 1000)
  const minutes = Math.floor(seconds / 60)
  const hours = Math.floor(minutes / 60)

  if (hours > 0) {
    const remainingMinutes = minutes % 60
    const remainingSeconds = seconds % 60
    return `${hours}h ${remainingMinutes}m ${remainingSeconds}s`
  }

  if (minutes > 0) {
    const remainingSeconds = seconds % 60
    return `${minutes}m ${remainingSeconds}s`
  }

  if (seconds > 0) {
    return `${seconds}s`
  }

  return `${ms}ms`
}

const formatRelativeTime = (dateStr: string) => {
  if (!dateStr) return ''
  const date = new Date(dateStr)
  const now = new Date()
  const diffMs = now.getTime() - date.getTime()

  // Handle future dates (negative diff)
  if (diffMs < 0) {
    const futureDiffMs = Math.abs(diffMs)
    const futureMins = Math.floor(futureDiffMs / 60000)
    const futureHours = Math.floor(futureMins / 60)
    const futureDays = Math.floor(futureHours / 24)

    if (futureMins < 1) return tr('In less than 1m')
    if (futureMins < 60) return tr('In {0}m', [futureMins])
    if (futureHours < 24) return tr('In {0}h', [futureHours])
    return tr('In {0}d', [futureDays])
  }

  // Handle past dates (positive diff)
  const diffMins = Math.floor(diffMs / 60000)
  const diffHours = Math.floor(diffMins / 60)
  const diffDays = Math.floor(diffHours / 24)

  if (diffMins < 1) return tr('Just now')
  if (diffMins < 60) return tr('{0}m ago', [diffMins])
  if (diffHours < 24) return tr('{0}h ago', [diffHours])
  return tr('{0}d ago', [diffDays])
}

const fetchDBHealth = async () => {
  try {
    const data = await apiRequest('/api/v1/maintenance/db/health')
    dbHealth.value = data
  } catch (error) {
    console.error('Failed to fetch DB health:', error)
  }
}

const fetchOperations = async () => {
  try {
    const data = await apiRequest('/api/v1/maintenance/db/operations')
    operations.value = data.operations || {}
  } catch (error) {
    console.error('Failed to fetch operations:', error)
  }
}

const refreshData = async () => {
  loading.value = true
  await Promise.all([fetchDBHealth(), fetchOperations()])
  loading.value = false
}

// reportStart shows why an operation did not start. The backend answers
// "already running" with success:false, and failures used to reach only
// the browser console.
const reportStart = (data: any, label: string) => {
  if (data && data.success === false) {
    showToast(data.message || tr('{0} did not start', [label]), 'warning')
  }
}

const reportFailure = (error: any, label: string) => {
  console.error(`Failed to start ${label}:`, error)
  showToast(error?.message || tr('Failed to start {0}', [label]), 'error')
}

const runVacuum = async (full: boolean) => {
  try {
    const data = await apiRequest('/api/v1/maintenance/db/vacuum', {
      method: 'POST',
      body: JSON.stringify({ full, analyze: true })
    })
    reportStart(data, full ? 'VACUUM FULL' : 'VACUUM')
    await fetchOperations()
  } catch (error) {
    reportFailure(error, 'VACUUM')
  }
}

const confirmVacuumFull = () => {
  showVacuumFullConfirm.value = true
}

const executeVacuumFull = async () => {
  showVacuumFullConfirm.value = false
  await runVacuum(true)
}

const cancelVacuumFull = () => {
  showVacuumFullConfirm.value = false
}

// Autovacuum functions
const fetchAutovacuumConfig = async () => {
  try {
    const data = await apiRequest('/api/v1/maintenance/db/autovacuum')
    if (data) {
      autovacuumConfig.value = data
    }
  } catch (error) {
    console.error('Failed to fetch autovacuum config:', error)
  }
}

const updateAutovacuumConfig = async () => {
  try {
    await apiRequest('/api/v1/maintenance/db/autovacuum', {
      method: 'POST',
      body: JSON.stringify(autovacuumConfig.value)
    })
    showToast(tr('Autovacuum settings saved'), 'success')
  } catch (error: any) {
    console.error('Failed to update autovacuum config:', error)
    showToast(error?.message || tr('Failed to save settings'), 'error')
  }
}

const runAnalyze = async () => {
  try {
    const data = await apiRequest('/api/v1/maintenance/db/analyze', { method: 'POST' })
    reportStart(data, 'ANALYZE')
    await fetchOperations()
  } catch (error) {
    reportFailure(error, 'ANALYZE')
  }
}

const runReindex = async () => {
  try {
    const data = await apiRequest('/api/v1/maintenance/db/reindex', { method: 'POST' })
    reportStart(data, 'REINDEX')
    await fetchOperations()
  } catch (error) {
    reportFailure(error, 'REINDEX')
  }
}

const runRepack = async () => {
  try {
    const data = await apiRequest('/api/v1/maintenance/db/repack', {
      method: 'POST',
      body: JSON.stringify({})
    })
    reportStart(data, 'pg_repack')
    await fetchOperations()
  } catch (error) {
    reportFailure(error, 'pg_repack')
  }
}

// Scheduled maintenance functions
const fetchScheduledConfig = async () => {
  try {
    const data = await apiRequest('/api/v1/maintenance/db/scheduled')
    scheduledConfig.value = data
  } catch (error) {
    console.error('Failed to fetch scheduled config:', error)
  }
}

const updateScheduledConfig = async () => {
  scheduledSaving.value = true
  try {
    await apiRequest('/api/v1/maintenance/db/scheduled', {
      method: 'POST',
      body: JSON.stringify(scheduledConfig.value)
    })
  } catch (error: any) {
    console.error('Failed to update scheduled config:', error)
    showToast(error?.message || tr('Failed to save scheduled maintenance'), 'error')
  } finally {
    scheduledSaving.value = false
  }
}

const toggleScheduledMaintenance = async () => {
  scheduledConfig.value.enabled = !scheduledConfig.value.enabled
  await updateScheduledConfig()
  await fetchScheduledConfig()
}

const runScheduledNow = async () => {
  scheduledSaving.value = true
  try {
    await apiRequest('/api/v1/maintenance/db/scheduled/run', { method: 'POST' })
    await fetchScheduledConfig()
  } catch (error: any) {
    console.error('Failed to run scheduled maintenance:', error)
    showToast(error?.message || tr('Failed to start maintenance'), 'error')
  } finally {
    scheduledSaving.value = false
  }
}

onMounted(() => {
  refreshData()
  fetchScheduledConfig()
  fetchAutovacuumConfig()
  // Poll for operation status every 3 seconds
  pollInterval = setInterval(fetchOperations, 3000)
})

onUnmounted(() => {
  if (pollInterval) {
    clearInterval(pollInterval)
  }
})
</script>

<template>
  <div class="min-h-screen">
    <!-- Page header -->
    <div>
      <div>
        <div class="phead">
          <div>
            <span class="k">[ SYSTEM MAINTENANCE ]</span>
            <h1>System Maintenance</h1>
            <p class="sub">Monitor worker health, aggregation completeness, and data gaps.</p>
          </div>
          <div class="phact">
            <span class="dx-live"><span class="pdot"></span> Live</span>
            <button class="btn btn-ghost btn-sm" @click="refreshAll" :disabled="loading">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" style="width:14px;height:14px;vertical-align:-2px;margin-right:6px" :class="loading && 'animate-spin'"><path d="M3 12a9 9 0 0 1 15-6.7L21 8M21 3v5h-5M21 12a9 9 0 0 1-15 6.7L3 16M3 21v-5h5"/></svg>
              Refresh
            </button>
            <!-- Per-tab context button -->
            <button
              v-if="activeTab === 'aggregation'"
              class="btn btn-primary btn-sm"
              @click="backfillAll"
              :disabled="backfillAllLoading || loading || totalGapsCount === 0"
            >
              <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2" style="vertical-align:-2px;margin-right:6px"><path d="M3 12a9 9 0 0 1 15-6.7L21 8M21 3v5h-5"/></svg>
              {{ backfillAllLoading ? 'Backfilling...' : `Backfill All (${totalGapsCount})` }}
            </button>
            <button
              v-else-if="activeTab === 'database'"
              class="btn btn-primary btn-sm"
              @click="refreshDBMaintenance"
              :disabled="dbLoading"
            >
              <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2" style="vertical-align:-2px;margin-right:6px"><path d="M5 12l4-9 6 14 4-5"/></svg>
              Run Maintenance
            </button>
            <button
              v-else
              class="btn btn-primary btn-sm"
              data-testid="header-create-backup"
              @click="backupTab?.createBackup()"
              :disabled="backupTab?.creatingBackup"
            >
              <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2" style="vertical-align:-2px;margin-right:6px"><path d="M12 5v14M5 12h14"/></svg>
              Create Backup
            </button>
          </div>
        </div>

        <!-- Tabs nav -->
        <div class="tabs" style="margin-top:24px">
          <button
            class="tab"
            :class="{ active: activeTab === 'aggregation' }"
            @click="activeTab = 'aggregation'"
          >
            <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="1.7" style="vertical-align:-3px;margin-right:6px"><path d="M4 19V5M4 19h16M8 15v-4M12 15V8M16 15v-6"/></svg>
            Data Aggregation
          </button>
          <button
            class="tab"
            :class="{ active: activeTab === 'database' }"
            @click="activeTab = 'database'"
          >
            <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="1.7" style="vertical-align:-3px;margin-right:6px"><ellipse cx="12" cy="6" rx="8" ry="3"/><path d="M4 6v12c0 1.7 3.6 3 8 3s8-1.3 8-3V6M4 12c0 1.7 3.6 3 8 3s8-1.3 8-3"/></svg>
            DB Maintenance
          </button>
          <button
            class="tab"
            :class="{ active: activeTab === 'backup' }"
            @click="activeTab = 'backup'"
          >
            <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="1.7" style="vertical-align:-3px;margin-right:6px"><path d="M21 8v11a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V8M2 4h20v4H2zM10 12h4"/></svg>
            Backups
          </button>
        </div>
      </div>
    </div>

    <div class="pb-8">
      <!-- Loading State -->
      <div v-if="loading && !workerStatus" class="flex items-center justify-center py-12">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-secondary-600"></div>
      </div>

      <template v-else>
        <!-- ===== TAB 1: DATA AGGREGATION ===== -->
        <div v-show="activeTab === 'aggregation'">
          <!-- ===== KPI Cards: Aggregation ===== -->
          <div class="dx-kpis">
            <!-- Worker Health -->
            <div class="dx-kpi">
              <div class="top">
                <span class="l">Worker Health</span>
                <span class="mk" :style="workerStatus?.overall_health === 'healthy' ? 'background:rgba(0,205,171,.1);color:var(--teal)' : workerStatus?.overall_health === 'degraded' ? 'background:rgba(245,158,11,.12);color:var(--warn-fg)' : 'background:rgba(238,66,61,.12);color:var(--danger-fg)'">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M5 12l5 5L20 7"/></svg>
                </span>
              </div>
              <div class="v" :style="workerStatus?.overall_health === 'healthy' ? 'color:var(--teal)' : workerStatus?.overall_health === 'degraded' ? 'color:var(--warn-fg)' : 'color:var(--danger-fg)'">
                {{ workerStatus?.overall_health ? wordTitle(workerStatus.overall_health) : 'Unknown' }}
              </div>
              <div class="d">{{ workerStatus?.enabled ? 'Worker running' : 'Worker disabled' }}</div>
              <div class="accent" :style="workerStatus?.overall_health === 'healthy' ? 'background:linear-gradient(90deg,var(--teal),transparent)' : workerStatus?.overall_health === 'degraded' ? 'background:linear-gradient(90deg,var(--warn-fg),transparent)' : 'background:linear-gradient(90deg,var(--danger-fg),transparent)'"></div>
            </div>
            <!-- Total Tables -->
            <div class="dx-kpi">
              <div class="top">
                <span class="l">Total Tables</span>
                <span class="mk" style="background:rgba(0,205,171,.1);color:var(--teal)">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><rect x="3" y="4" width="18" height="16" rx="2"/><path d="M3 9h18M3 14h18M9 4v16"/></svg>
                </span>
              </div>
              <div class="v">{{ totalTablesCount }}</div>
              <div class="d">Aggregation tables</div>
              <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
            </div>
            <!-- Complete Tables -->
            <div class="dx-kpi">
              <div class="top">
                <span class="l">Complete Tables</span>
                <span class="mk" style="background:rgba(0,205,171,.1);color:var(--teal)">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M5 12l5 5L20 7"/></svg>
                </span>
              </div>
              <div class="v">{{ completeTablesCount }}</div>
              <div class="d">No gaps found</div>
              <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
            </div>
            <!-- Gaps Found -->
            <div class="dx-kpi">
              <div class="top">
                <span class="l">Gaps Found</span>
                <span class="mk" :style="totalGapsCount === 0 ? 'background:rgba(0,205,171,.1);color:var(--teal)' : 'background:rgba(245,158,11,.12);color:var(--warn-fg)'">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M12 9v4M12 17h.01M10.3 3.9 1.8 18a2 2 0 0 0 1.7 3h17a2 2 0 0 0 1.7-3L13.7 3.9a2 2 0 0 0-3.4 0z"/></svg>
                </span>
              </div>
              <div class="v" :style="totalGapsCount === 0 ? '' : 'color:var(--warn-fg)'">{{ totalGapsCount }}</div>
              <div class="d">Across all tables</div>
              <div class="accent" :style="totalGapsCount === 0 ? 'background:linear-gradient(90deg,var(--teal),transparent)' : 'background:linear-gradient(90deg,var(--warn-fg),transparent)'"></div>
            </div>
          </div>

          <!-- Aggregation Tier Status -->
          <div class="pnl" v-if="workerStatus?.tier_statuses && workerStatus.tier_statuses.length > 0">
            <div class="pnl-h">
              <div>
                <h3>Aggregation Tier Status</h3>
                <div class="sub">Worker runs on configured intervals</div>
              </div>
            </div>
            <div class="pnl-b">
              <div class="tiers">
                <div v-for="tier in workerStatus.tier_statuses" :key="tier.tier_name" class="tier">
                  <div class="th">
                    <span class="tn">{{ tier.tier_name }}</span>
                    <span class="hp">
                      <span class="pdot"></span>
                      {{ tier.status || 'healthy' }}
                    </span>
                  </div>
                  <div class="flow">{{ tier.flow_description || tier.tier_name }}</div>
                  <div class="meta">
                    <span>Last: <b>{{ tier.time_since_last_run || 'N/A' }}</b></span>
                    <span>Expected: <b>{{ tier.expected_interval || 'N/A' }}</b></span>
                  </div>
                  <div class="cl">
                    Data completeness (24h)
                    <b>{{ (tier.data_completeness_percent !== undefined ? Math.min(tier.data_completeness_percent, 100) : 0).toFixed(1) }}%</b>
                  </div>
                  <div class="bar">
                    <i :style="{
                      width: (tier.data_completeness_percent !== undefined ? Math.min(tier.data_completeness_percent, 100) : 0) + '%',
                      background: (tier.data_completeness_percent >= 99) ? 'var(--teal)' : (tier.data_completeness_percent >= 80) ? 'var(--warn-fg)' : 'var(--danger-fg)'
                    }"></i>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Aggregation Tables -->
          <div class="pnl" style="margin:0">
            <div class="pnl-h">
              <div>
                <h3>Aggregation Tables</h3>
                <div class="sub">Per-table completeness and detected gaps</div>
              </div>
              <div v-if="totalPages > 1" class="pg" style="display:flex;align-items:center;gap:6px;font-family:var(--mono);font-size:11.5px;color:var(--fg-4)">
                <button class="pb" @click="currentPage = Math.max(1, currentPage - 1)" :disabled="currentPage === 1" :class="{ on: currentPage === 1 }">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M15 6l-6 6 6 6"/></svg>
                </button>
                Page {{ currentPage }} of {{ totalPages }}
                <button class="pb" @click="currentPage = Math.min(totalPages, currentPage + 1)" :disabled="currentPage === totalPages">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M9 6l6 6-6 6"/></svg>
                </button>
              </div>
            </div>
            <div class="overflow-x-auto"><table class="atbl">
              <thead>
                <tr>
                  <th>
                    <button @click="sortBy('table_name')" style="display:inline-flex;align-items:center;gap:6px;background:none;border:none;color:inherit;cursor:pointer;font:inherit;letter-spacing:inherit;text-transform:inherit">
                      Table
                      <ChevronDownIcon v-if="sortColumn === 'table_name' && sortDirection === 'desc'" class="h-3.5 w-3.5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'table_name' && sortDirection === 'asc'" class="h-3.5 w-3.5" />
                      <ChevronUpDownIcon v-else class="h-3.5 w-3.5" style="opacity:.4" />
                    </button>
                  </th>
                  <th>
                    <button @click="sortBy('completeness_percent')" style="display:inline-flex;align-items:center;gap:6px;background:none;border:none;color:inherit;cursor:pointer;font:inherit;letter-spacing:inherit;text-transform:inherit">
                      Completeness
                      <ChevronDownIcon v-if="sortColumn === 'completeness_percent' && sortDirection === 'desc'" class="h-3.5 w-3.5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'completeness_percent' && sortDirection === 'asc'" class="h-3.5 w-3.5" />
                      <ChevronUpDownIcon v-else class="h-3.5 w-3.5" style="opacity:.4" />
                    </button>
                  </th>
                  <th>
                    <button @click="sortBy('first_data_point')" style="display:inline-flex;align-items:center;gap:6px;background:none;border:none;color:inherit;cursor:pointer;font:inherit;letter-spacing:inherit;text-transform:inherit">
                      Time Range
                      <ChevronDownIcon v-if="sortColumn === 'first_data_point' && sortDirection === 'desc'" class="h-3.5 w-3.5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'first_data_point' && sortDirection === 'asc'" class="h-3.5 w-3.5" />
                      <ChevronUpDownIcon v-else class="h-3.5 w-3.5" style="opacity:.4" />
                    </button>
                  </th>
                  <th>
                    <button @click="sortBy('gap_count')" style="display:inline-flex;align-items:center;gap:6px;background:none;border:none;color:inherit;cursor:pointer;font:inherit;letter-spacing:inherit;text-transform:inherit">
                      Gaps
                      <ChevronDownIcon v-if="sortColumn === 'gap_count' && sortDirection === 'desc'" class="h-3.5 w-3.5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'gap_count' && sortDirection === 'asc'" class="h-3.5 w-3.5" />
                      <ChevronUpDownIcon v-else class="h-3.5 w-3.5" style="opacity:.4" />
                    </button>
                  </th>
                  <th style="text-align:right">Actions</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="table in paginatedTables" :key="table.table_name">
                  <td>
                    <span class="tname">{{ table.table_name }}</span>
                  </td>
                  <td>
                    <div class="cbar">
                      <div class="track">
                        <i :style="{
                          width: table.completeness_percent + '%',
                          background: table.completeness_percent >= 99.9 ? 'var(--teal)' : table.completeness_percent >= 95 ? '#5fe3a0' : 'var(--warn-fg)'
                        }"></i>
                      </div>
                      <span class="pct">{{ table.completeness_percent.toFixed(1) }}%</span>
                    </div>
                  </td>
                  <td class="range">{{ formatTimestamp(table.first_data_point) }} – {{ formatTimestamp(table.last_data_point) }}</td>
                  <td>
                    <span v-if="table.gap_count > 0" class="gp warn">{{ table.gap_count }} gap{{ table.gap_count > 1 ? 's' : '' }}</span>
                    <span v-else class="gp ok">Complete</span>
                  </td>
                  <td style="text-align:right">
                    <button v-if="table.gap_count > 0" class="vgaps" @click="showGaps(table)">View Gaps</button>
                    <span v-else style="color:var(--fg-4)">—</span>
                  </td>
                </tr>
                <tr v-if="!completeness || !completeness.tables || completeness.tables.length === 0">
                  <td colspan="5" style="padding:48px 22px;text-align:center;color:var(--fg-4)">No aggregation data available</td>
                </tr>
              </tbody>
            </table></div>
            <div v-if="sortedTables.length > 0" class="pager">
              <span>Showing {{ paginationStart + 1 }} to {{ paginationEnd }} of {{ sortedTables.length }} table(s)</span>
              <div v-if="totalPages > 1" class="pg">
                <button class="pb" @click="currentPage = Math.max(1, currentPage - 1)" :disabled="currentPage === 1">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M15 6l-6 6 6 6"/></svg>
                </button>
                <template v-for="p in visiblePages" :key="p">
                  <span v-if="p === '...'" class="pb" style="cursor:default">…</span>
                  <button v-else class="pb" :class="{ on: p === currentPage }" @click="currentPage = p">{{ p }}</button>
                </template>
                <button class="pb" @click="currentPage = Math.min(totalPages, currentPage + 1)" :disabled="currentPage === totalPages">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M9 6l6 6-6 6"/></svg>
                </button>
              </div>
            </div>
          </div>
        </div>

        <!-- ===== TAB 2: DB MAINTENANCE ===== -->
        <div v-show="activeTab === 'database'" @vue:mounted="refreshDBMaintenance">
          <!-- Running Operations Banner -->
          <template v-for="(op, opKey) in runningOperations" :key="opKey">
            <div v-if="op && op.status === 'running'" style="margin-bottom:18px;background:rgba(0,205,171,.06);border:1px solid var(--line-teal);border-radius:14px;padding:16px 20px;display:flex;align-items:center;gap:14px">
              <div class="animate-spin rounded-full h-6 w-6 border-b-2" style="border-color:var(--teal)"></div>
              <div>
                <div style="font-size:14px;font-weight:600;color:var(--fg)">{{ operationDisplayNames[opKey] || opKey }} is running in background</div>
                <div style="font-size:12px;color:var(--fg-3);margin-top:3px">
                  Started {{ formatRelativeTime(op.started_at) }}
                  <span v-if="op.table_name"> on {{ op.table_name }}</span>
                  <span v-else> on all tables</span>
                </div>
              </div>
            </div>
          </template>

          <!-- Loading placeholder -->
          <div v-if="dbLoading && !dbHealth" class="flex items-center justify-center py-12">
            <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-secondary-600"></div>
          </div>

          <template v-else>
            <!-- ===== KPI Cards: DB ===== -->
            <div class="dx-kpis">
              <!-- Database Size -->
              <div class="dx-kpi">
                <div class="top">
                  <span class="l">Database Size</span>
                  <span class="mk" style="background:rgba(0,205,171,.1);color:var(--teal)">
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><ellipse cx="12" cy="6" rx="8" ry="3"/><path d="M4 6v12c0 1.7 3.6 3 8 3s8-1.3 8-3V6M4 12c0 1.7 3.6 3 8 3s8-1.3 8-3"/></svg>
                  </span>
                </div>
                <div class="v">{{ dbHealth?.database_size_human || '0 B' }}</div>
                <div class="d">{{ dbHealth?.database_name || 'Unknown' }}</div>
                <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
              </div>
              <!-- Total Tables -->
              <div class="dx-kpi">
                <div class="top">
                  <span class="l">Total Tables</span>
                  <span class="mk" style="background:rgba(0,205,171,.1);color:var(--teal)">
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><rect x="3" y="4" width="18" height="16" rx="2"/><path d="M3 9h18M3 14h18M9 4v16"/></svg>
                  </span>
                </div>
                <div class="v">{{ dbHealth?.total_tables || 0 }}</div>
                <div class="d">User tables in database</div>
                <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
              </div>
              <!-- Dead Tuples -->
              <div class="dx-kpi">
                <div class="top">
                  <span class="l">Dead Tuples</span>
                  <span class="mk" :style="(dbHealth?.total_dead_tuples || 0) > 100000 ? 'background:rgba(245,158,11,.12);color:var(--warn-fg)' : 'background:rgba(0,205,171,.1);color:var(--teal)'">
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M12 9v4M12 17h.01M10.3 3.9 1.8 18a2 2 0 0 0 1.7 3h17a2 2 0 0 0 1.7-3L13.7 3.9a2 2 0 0 0-3.4 0z"/></svg>
                  </span>
                </div>
                <div class="v" :style="(dbHealth?.total_dead_tuples || 0) > 100000 ? 'color:var(--warn-fg)' : ''">
                  {{ (dbHealth?.total_dead_tuples || 0).toLocaleString() }}
                </div>
                <div class="d">{{ dbTablesNeedingAttention }} tables need attention</div>
                <div class="accent" :style="(dbHealth?.total_dead_tuples || 0) > 100000 ? 'background:linear-gradient(90deg,var(--warn-fg),transparent)' : 'background:linear-gradient(90deg,var(--teal),transparent)'"></div>
              </div>
              <!-- Est. Bloat -->
              <div class="dx-kpi">
                <div class="top">
                  <span class="l">Est. Bloat</span>
                  <span class="mk" :style="(dbHealth?.avg_bloat_percent || 0) > 15 ? 'background:rgba(238,66,61,.12);color:var(--danger-fg)' : 'background:rgba(0,205,171,.1);color:var(--teal)'">
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9"/><path d="M15 9l-6 6M9 9l6 6"/></svg>
                  </span>
                </div>
                <div class="v" :style="(dbHealth?.avg_bloat_percent || 0) > 15 ? 'color:var(--danger-fg)' : ''">
                  {{ dbTotalBloatSize }}
                </div>
                <div class="d">Avg {{ (dbHealth?.avg_bloat_percent || 0).toFixed(1) }}% bloat</div>
                <div class="accent" :style="(dbHealth?.avg_bloat_percent || 0) > 15 ? 'background:linear-gradient(90deg,var(--danger-fg),transparent)' : 'background:linear-gradient(90deg,var(--teal),transparent)'"></div>
              </div>
            </div>

            <!-- Maintenance Operations + Storage Health -->
            <div class="row2" style="grid-template-columns:1.55fr 1fr">
              <!-- Maintenance Operations -->
              <div class="pnl">
                <div class="pnl-h">
                  <div>
                    <h3>Maintenance Operations</h3>
                    <div class="sub">Reclaim space &amp; refresh planner statistics</div>
                  </div>
                  <span v-if="pgRepackStatus?.extension_created" class="gp ok">pg_repack active</span>
                </div>
                <div class="pnl-b" style="padding:0">
                  <div class="ops">
                    <!-- Repack (recommended if available) -->
                    <div v-if="pgRepackStatus?.extension_created" class="oprow rec">
                      <span class="oi"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M5 12l4-9 6 14 4-5"/></svg></span>
                      <div class="om">
                        <b>Repack <span class="rectag">Recommended</span></b>
                        <span>Online table reorganization without exclusive locks — safest in production.</span>
                      </div>
                      <div class="or">
                        <button @click="confirmOperation('repack')" :disabled="operationLoading['repack']">
                          {{ operationLoading['repack'] ? 'Running...' : 'Run' }}
                        </button>
                      </div>
                    </div>
                    <!-- Vacuum Analyze -->
                    <div class="oprow">
                      <span class="oi"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M3 12a9 9 0 0 1 15-6.7L21 8M21 3v5h-5"/></svg></span>
                      <div class="om">
                        <b>Vacuum Analyze</b>
                        <span>Reclaim dead tuples and refresh the query planner statistics.</span>
                      </div>
                      <div class="or">
                        <button @click="runQuickVacuum()" :disabled="operationLoading['vacuum']">
                          {{ operationLoading['vacuum'] ? 'Running...' : 'Run' }}
                        </button>
                      </div>
                    </div>
                    <!-- Analyze -->
                    <div class="oprow">
                      <span class="oi"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M4 19V5M4 19h16M8 15v-4M12 15V8M16 15v-6"/></svg></span>
                      <div class="om">
                        <b>Analyze</b>
                        <span>Update statistics only — fast, no table rewrite.</span>
                      </div>
                      <div class="or">
                        <button @click="runQuickAnalyze()" :disabled="operationLoading['analyze']">
                          {{ operationLoading['analyze'] ? 'Running...' : 'Run' }}
                        </button>
                      </div>
                    </div>
                    <!-- Vacuum Full -->
                    <div class="oprow">
                      <span class="oi" style="background:rgba(245,158,11,.12);color:var(--warn-fg)"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M12 9v4M12 17h.01M10.3 3.9 1.8 18a2 2 0 0 0 1.7 3h17a2 2 0 0 0 1.7-3L13.7 3.9a2 2 0 0 0-3.4 0z"/></svg></span>
                      <div class="om">
                        <b>Vacuum Full</b>
                        <span>Maximum space reclaim — acquires an exclusive lock on the table.</span>
                      </div>
                      <div class="or">
                        <button @click="confirmOperation('vacuum_full')" :disabled="operationLoading['vacuum_full']">
                          {{ operationLoading['vacuum_full'] ? 'Running...' : 'Run' }}
                        </button>
                      </div>
                    </div>
                    <!-- Reindex -->
                    <div class="oprow">
                      <span class="oi"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="11" cy="11" r="7"/><path d="M21 21l-4-4"/></svg></span>
                      <div class="om">
                        <b>Reindex</b>
                        <span>Rebuild indexes to remove index bloat and restore performance.</span>
                      </div>
                      <div class="or">
                        <button @click="confirmOperation('reindex')" :disabled="operationLoading['reindex']">
                          {{ operationLoading['reindex'] ? 'Running...' : 'Run' }}
                        </button>
                      </div>
                    </div>
                    <!-- pg_repack install prompt if not installed -->
                    <div v-if="!pgRepackStatus?.extension_created && pgRepackStatus?.installed" class="oprow">
                      <span class="oi"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M12 4v12M7 11l5 5 5-5M5 20h14"/></svg></span>
                      <div class="om">
                        <b>Install pg_repack</b>
                        <span>Create the extension in the database to enable online reorganization.</span>
                      </div>
                      <div class="or">
                        <button @click="handleInstallPgRepack" :disabled="operationLoading['install-pgrepack']">
                          {{ operationLoading['install-pgrepack'] ? 'Installing...' : 'Install' }}
                        </button>
                      </div>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Storage Health -->
              <div class="pnl">
                <div class="pnl-h">
                  <h3>Storage Health</h3>
                  <span v-if="dbTablesNeedingAttention > 0" class="attn-pill">
                    <svg viewBox="0 0 24 24" width="11" height="11" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 9v4M12 17h.01M10.3 3.9 1.8 18a2 2 0 0 0 1.7 3h17a2 2 0 0 0 1.7-3L13.7 3.9a2 2 0 0 0-3.4 0z"/></svg>
                    {{ dbTablesNeedingAttention }} need attention
                  </span>
                </div>
                <div class="pnl-b">
                  <div class="health-wrap">
                    <!-- Donut: healthy vs bloated count -->
                    <div class="donut2" :style="{
                      background: `conic-gradient(var(--teal) 0% ${(dbHealth?.total_tables - dbTablesNeedingAttention) / Math.max(dbHealth?.total_tables || 1, 1) * 100}%, var(--warn-fg) ${(dbHealth?.total_tables - dbTablesNeedingAttention) / Math.max(dbHealth?.total_tables || 1, 1) * 100}% 100%)`
                    }">
                      <div class="c">
                        <span class="n">{{ (dbHealth?.total_tables || 0) - dbTablesNeedingAttention }}</span>
                        <span class="t">healthy</span>
                      </div>
                    </div>
                    <div class="hleg">
                      <span class="hi"><span class="sw" style="background:var(--teal)"></span> Healthy <b>{{ (dbHealth?.total_tables || 0) - dbTablesNeedingAttention }}</b></span>
                      <span class="hi"><span class="sw" style="background:var(--warn-fg)"></span> Bloated <b>{{ dbTablesNeedingAttention }}</b></span>
                    </div>
                    <div class="eng">
                      <div class="er"><span class="k">PostgreSQL</span><span class="v">{{ pgRepackStatus?.postgres_version || 'Unknown' }}</span></div>
                      <div class="er"><span class="k">pg_repack</span><span class="v"><span v-if="pgRepackStatus?.extension_created" class="ok"></span>{{ pgRepackStatus?.version || (pgRepackStatus?.extension_created ? 'Active' : 'Not installed') }}</span></div>
                      <div class="er"><span class="k">Autovacuum</span><span class="v"><span v-if="autovacuumConfig?.enabled" class="ok"></span>{{ autovacuumConfig ? (autovacuumConfig.enabled ? 'Enabled' : 'Disabled') : 'Unknown' }}</span></div>
                      <div class="er"><span class="k">Est. reclaimable</span><span class="v" :style="(dbHealth?.avg_bloat_percent || 0) > 5 ? 'color:var(--warn-fg)' : ''">{{ dbTotalBloatSize }}</span></div>
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <!-- Autovacuum Configuration -->
            <details class="avbox" v-if="autovacuumConfig">
              <summary>
                Autovacuum Configuration
                <span class="gp" :class="autovacuumConfig.enabled ? 'ok' : 'warn'" style="margin-left:0">{{ autovacuumConfig.enabled ? 'Enabled' : 'Disabled' }}</span>
                <svg class="chev" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M6 9l6 6 6-6"/></svg>
              </summary>
              <div class="avb">
                <div class="av-grid" style="padding-top:18px">
                  <div class="kvi">
                    <div class="k" title="Recommended 50 (PostgreSQL default). Minimum number of dead tuples before autovacuum is triggered for a table. On large tables the scale factor dominates, so the default is usually fine.">Vacuum Threshold</div>
                    <input class="av-in mono" type="number" min="0" step="1" v-model.number="avEdit.vacuum_threshold" />
                  </div>
                  <div class="kvi">
                    <div class="k" title="Recommended 10–20% (default 20%). Fraction of the table that must be dead before autovacuum runs. Lower it to 5–10% for very large, high-churn tables so they get vacuumed before bloat builds up.">Vacuum Scale Factor (%)</div>
                    <input class="av-in mono" type="number" min="0" max="100" step="1" v-model.number="avEdit.vacuum_scale_factor_pct" />
                  </div>
                  <div class="kvi">
                    <div class="k" title="Recommended 50 (default). Minimum number of changed tuples before autoanalyze refreshes planner statistics.">Analyze Threshold</div>
                    <input class="av-in mono" type="number" min="0" step="1" v-model.number="avEdit.analyze_threshold" />
                  </div>
                  <div class="kvi">
                    <div class="k" title="Recommended 5–10% (default 10%). Fraction of the table that must change before autoanalyze runs. Lower to 2–5% on large tables to keep query plans accurate.">Analyze Scale Factor (%)</div>
                    <input class="av-in mono" type="number" min="0" max="100" step="1" v-model.number="avEdit.analyze_scale_factor_pct" />
                  </div>
                  <div class="kvi">
                    <div class="k" title="Recommended 30–60s (default 60s). How long the autovacuum launcher sleeps between checks. Lower to 15–30s for write-heavy workloads so vacuum reacts faster; too low wastes CPU.">Naptime (s)</div>
                    <input class="av-in mono" type="number" min="1" step="1" v-model.number="avEdit.naptime_seconds" />
                  </div>
                  <div class="kvi"><div class="k" title="Read-only here: changing autovacuum_max_workers requires a PostgreSQL restart, not just a reload.">Max Workers</div><div class="vv mono">{{ autovacuumConfig.max_workers }}</div></div>
                  <div class="kvi"><div class="k">Cost Delay</div><div class="vv mono">{{ autovacuumConfig.vacuum_cost_delay_ms }}ms</div></div>
                  <div class="kvi"><div class="k">Maintenance Work Mem</div><div class="vv mono">{{ autovacuumConfig.maintenance_work_mem }}</div></div>
                </div>
                <div style="display:flex;align-items:center;justify-content:flex-end;gap:8px;padding-top:14px">
                  <span style="margin-right:auto;color:var(--fg-3);font-size:11px">Applied via ALTER SYSTEM + reload. Hover a label for the recommended value.</span>
                  <button class="btn btn-ghost btn-sm" @click="resetAutovacuum" :disabled="avSaving">Reset</button>
                  <button class="btn btn-primary btn-sm" @click="saveAutovacuum" :disabled="avSaving">{{ avSaving ? 'Applying…' : 'Apply changes' }}</button>
                </div>
              </div>
            </details>

            <!-- Table Statistics -->
            <div class="pnl" style="margin:0">
              <div class="pnl-h">
                <div>
                  <h3>Table Statistics</h3>
                  <div class="sub">Largest tables by size — bloat &amp; dead-tuple ratio</div>
                </div>
                <div v-if="dbTotalPages > 1" class="pg" style="display:flex;align-items:center;gap:6px;font-family:var(--mono);font-size:11.5px;color:var(--fg-4)">
                  <button class="pb" @click="dbCurrentPage = Math.max(1, dbCurrentPage - 1)" :disabled="dbCurrentPage === 1">
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M15 6l-6 6 6 6"/></svg>
                  </button>
                  Page {{ dbCurrentPage }} of {{ dbTotalPages }}
                  <button class="pb" @click="dbCurrentPage = Math.min(dbTotalPages, dbCurrentPage + 1)" :disabled="dbCurrentPage === dbTotalPages">
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M9 6l6 6-6 6"/></svg>
                  </button>
                </div>
              </div>
              <div class="overflow-x-auto"><table class="atbl">
                <thead>
                  <tr>
                    <th>
                      <button @click="sortDbTablesBy('table_name')" style="display:inline-flex;align-items:center;gap:6px;background:none;border:none;color:inherit;cursor:pointer;font:inherit;letter-spacing:inherit;text-transform:inherit">
                        Table
                        <ChevronDownIcon v-if="dbSortColumn === 'table_name' && dbSortOrder === 'desc'" class="h-3.5 w-3.5" />
                        <ChevronUpIcon v-else-if="dbSortColumn === 'table_name' && dbSortOrder === 'asc'" class="h-3.5 w-3.5" />
                        <ChevronUpDownIcon v-else class="h-3.5 w-3.5" style="opacity:.4" />
                      </button>
                    </th>
                    <th>
                      <button @click="sortDbTablesBy('total_size_bytes')" style="display:inline-flex;align-items:center;gap:6px;background:none;border:none;color:inherit;cursor:pointer;font:inherit;letter-spacing:inherit;text-transform:inherit">
                        Size
                        <ChevronDownIcon v-if="dbSortColumn === 'total_size_bytes' && dbSortOrder === 'desc'" class="h-3.5 w-3.5" />
                        <ChevronUpIcon v-else-if="dbSortColumn === 'total_size_bytes' && dbSortOrder === 'asc'" class="h-3.5 w-3.5" />
                        <ChevronUpDownIcon v-else class="h-3.5 w-3.5" style="opacity:.4" />
                      </button>
                    </th>
                    <th>
                      <button @click="sortDbTablesBy('dead_tuples')" style="display:inline-flex;align-items:center;gap:6px;background:none;border:none;color:inherit;cursor:pointer;font:inherit;letter-spacing:inherit;text-transform:inherit">
                        Live / Dead Tuples
                        <ChevronDownIcon v-if="dbSortColumn === 'dead_tuples' && dbSortOrder === 'desc'" class="h-3.5 w-3.5" />
                        <ChevronUpIcon v-else-if="dbSortColumn === 'dead_tuples' && dbSortOrder === 'asc'" class="h-3.5 w-3.5" />
                        <ChevronUpDownIcon v-else class="h-3.5 w-3.5" style="opacity:.4" />
                      </button>
                    </th>
                    <th>
                      <button @click="sortDbTablesBy('bloat_percent')" style="display:inline-flex;align-items:center;gap:6px;background:none;border:none;color:inherit;cursor:pointer;font:inherit;letter-spacing:inherit;text-transform:inherit">
                        Bloat
                        <ChevronDownIcon v-if="dbSortColumn === 'bloat_percent' && dbSortOrder === 'desc'" class="h-3.5 w-3.5" />
                        <ChevronUpIcon v-else-if="dbSortColumn === 'bloat_percent' && dbSortOrder === 'asc'" class="h-3.5 w-3.5" />
                        <ChevronUpDownIcon v-else class="h-3.5 w-3.5" style="opacity:.4" />
                      </button>
                    </th>
                    <th>
                      <button @click="sortDbTablesBy('last_vacuum')" style="display:inline-flex;align-items:center;gap:6px;background:none;border:none;color:inherit;cursor:pointer;font:inherit;letter-spacing:inherit;text-transform:inherit">
                        Last Vacuum
                        <ChevronDownIcon v-if="dbSortColumn === 'last_vacuum' && dbSortOrder === 'desc'" class="h-3.5 w-3.5" />
                        <ChevronUpIcon v-else-if="dbSortColumn === 'last_vacuum' && dbSortOrder === 'asc'" class="h-3.5 w-3.5" />
                        <ChevronUpDownIcon v-else class="h-3.5 w-3.5" style="opacity:.4" />
                      </button>
                    </th>
                    <th style="text-align:right">Actions</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="table in paginatedDbTables" :key="table.full_table_name">
                    <td>
                      <span class="dbsize">{{ table.table_name }}</span>
                      <div class="dbidx">
                        {{ table.schema_name }}
                        <span v-if="(table.dead_tuple_ratio || 0) >= 3 || (table.bloat_percent || 0) >= 5" style="color:var(--warn-fg)"> · needs attention</span>
                      </div>
                    </td>
                    <td>
                      <span class="dbsize">{{ table.total_size_human }}</span>
                      <div class="dbidx">Data: {{ table.table_size_human }} / Idx: {{ table.index_size_human }}</div>
                    </td>
                    <td>
                      <div class="dratio">
                        <div class="dr-top">
                          <span class="live">{{ (table.live_tuples || 0).toLocaleString() }} live</span>
                          <span :style="(table.dead_tuples || 0) > 0 ? 'color:var(--warn-fg)' : 'color:var(--fg-4)'">{{ (table.dead_tuples || 0).toLocaleString() }} dead</span>
                        </div>
                        <div class="track">
                          <i class="lv" :style="{ width: (100 - Math.min(table.dead_tuple_ratio || 0, 100)) + '%' }"></i>
                          <i :style="{ width: Math.min(table.dead_tuple_ratio || 0, 100) + '%', background: 'var(--warn-fg)' }"></i>
                        </div>
                      </div>
                    </td>
                    <td class="bloatcell">
                      <div class="bt">
                        <i :style="{
                          width: Math.min(100, (table.bloat_percent || 0) * 12 + 2) + '%',
                          background: (table.bloat_percent || 0) < 1 ? 'var(--teal)' : (table.bloat_percent || 0) < 4 ? '#5fe3a0' : (table.bloat_percent || 0) < 6 ? 'var(--warn-fg)' : 'var(--danger-fg)'
                        }"></i>
                      </div>
                      <span class="bp" :style="{
                        color: (table.bloat_percent || 0) < 1 ? 'var(--teal)' : (table.bloat_percent || 0) < 4 ? '#5fe3a0' : (table.bloat_percent || 0) < 6 ? 'var(--warn-fg)' : 'var(--danger-fg)'
                      }">{{ (table.bloat_percent || 0).toFixed(1) }}%</span>
                    </td>
                    <td>
                      <span class="range">{{ formatRelativeTime(table.last_autovacuum || table.last_vacuum) }}</span>
                      <div class="dbidx">{{ (table.autovacuum_count || 0) + (table.vacuum_count || 0) }} total</div>
                    </td>
                    <td>
                      <div class="dbact">
                        <button title="Vacuum Analyze" @click="runQuickVacuum(table.full_table_name)" :disabled="operationLoading[`vacuum-${table.full_table_name}`]">
                          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" :class="operationLoading[`vacuum-${table.full_table_name}`] && 'animate-spin'"><path d="M3 12a9 9 0 0 1 15-6.7L21 8M21 3v5h-5"/></svg>
                        </button>
                        <button title="Analyze" @click="runQuickAnalyze(table.full_table_name)" :disabled="operationLoading[`analyze-${table.full_table_name}`]">
                          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M4 19V5M4 19h16M8 15v-4M12 15V8M16 15v-6"/></svg>
                        </button>
                      </div>
                    </td>
                  </tr>
                  <tr v-if="!paginatedDbTables || paginatedDbTables.length === 0">
                    <td colspan="6" style="padding:48px 22px;text-align:center;color:var(--fg-4)">No table data available</td>
                  </tr>
                </tbody>
              </table></div>
              <div v-if="sortedDbTables.length > 0" class="pager">
                <span>Showing {{ dbPaginationStart + 1 }} to {{ dbPaginationEnd }} of {{ sortedDbTables.length }} table(s)</span>
                <div v-if="dbTotalPages > 1" class="pg">
                  <button class="pb" @click="dbCurrentPage = Math.max(1, dbCurrentPage - 1)" :disabled="dbCurrentPage === 1">
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M15 6l-6 6 6 6"/></svg>
                  </button>
                  <button class="pb" :class="{ on: dbCurrentPage === 1 }" @click="dbCurrentPage = 1">1</button>
                  <span v-if="dbCurrentPage > 3" class="pb" style="cursor:default">…</span>
                  <template v-for="p in dbTotalPages" :key="p">
                    <button v-if="p > 1 && p < dbTotalPages && Math.abs(p - dbCurrentPage) <= 1" class="pb" :class="{ on: p === dbCurrentPage }" @click="dbCurrentPage = p">{{ p }}</button>
                  </template>
                  <span v-if="dbCurrentPage < dbTotalPages - 2" class="pb" style="cursor:default">…</span>
                  <button v-if="dbTotalPages > 1" class="pb" :class="{ on: dbCurrentPage === dbTotalPages }" @click="dbCurrentPage = dbTotalPages">{{ dbTotalPages }}</button>
                  <button class="pb" @click="dbCurrentPage = Math.min(dbTotalPages, dbCurrentPage + 1)" :disabled="dbCurrentPage === dbTotalPages">
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M9 6l6 6-6 6"/></svg>
                  </button>
                </div>
              </div>
            </div>
          </template>
        </div>

        <!-- ===== TAB 3: BACKUPS ===== -->
        <div v-show="activeTab === 'backup'">
          <BackupTab ref="backupTab" />
        </div>
      </template>
    </div>

    <!-- ===== MODAL: Gap Details ===== -->
    <TransitionRoot as="template" :show="selectedTable !== null">
      <Dialog as="div" class="relative z-50" @close="selectedTable = null">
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
              <DialogPanel class="dlg dlg--lg">
                <div class="dlg-head">
                  <span class="gi"><TableCellsIcon aria-hidden="true" /></span>
                  <div>
                    <span class="k"><span class="br">[</span> DATA GAPS <span class="br">]</span></span>
                    <DialogTitle as="h3">Gaps in {{ selectedTable?.table_name }}</DialogTitle>
                    <p class="sub">Showing {{ selectedTable?.gaps?.length || 0 }} gaps (limited to 100 most recent)</p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="selectedTable = null">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>
                <div class="dlg-body">
                  <div
                    v-if="selectedTable && selectedTable.gaps && selectedTable.gaps.some(g => g.is_backfillable)"
                    style="display:flex;justify-content:flex-end;margin-bottom:14px"
                  >
                    <button
                      @click="backfillAllGaps"
                      :disabled="backfillAllLoading"
                      class="btn btn-primary btn-sm"
                    >
                      <ArrowPathIcon v-if="backfillAllLoading" class="h-3.5 w-3.5 animate-spin" />
                      <span v-if="backfillAllLoading">Backfilling...</span>
                      <span v-else>Backfill Visible Gaps ({{ selectedTable.gaps.filter(g => g.is_backfillable).length }})</span>
                    </button>
                  </div>
                  <div v-if="selectedTable && selectedTable.gaps && selectedTable.gaps.length > 0" class="overflow-x-auto">
                    <table class="atbl">
                      <thead>
                        <tr>
                          <th>Start Time</th>
                          <th>End Time</th>
                          <th>Duration</th>
                          <th>Status</th>
                          <th style="text-align:right">Action</th>
                        </tr>
                      </thead>
                      <tbody>
                        <tr v-for="(gap, index) in selectedTable.gaps" :key="index">
                          <td class="range">{{ formatTimestamp(gap.start_time) }}</td>
                          <td class="range">{{ formatTimestamp(gap.end_time) }}</td>
                          <td class="range">{{ gap.duration }}</td>
                          <td>
                            <span v-if="gap.is_backfillable" class="gp ok">Backfillable</span>
                            <span v-else class="gp warn" :title="gap.gap_reason">No Source Data</span>
                          </td>
                          <td style="text-align:right">
                            <button
                              v-if="gap.is_backfillable"
                              @click="confirmBackfill(selectedTable.table_name, gap, index)"
                              :disabled="gapBackfillLoading[`${selectedTable.table_name}-${index}`]"
                              class="btn btn-primary btn-sm"
                              style="min-width:124px"
                            >
                              <ArrowPathIcon :class="['h-4 w-4', { 'animate-spin': gapBackfillLoading[`${selectedTable.table_name}-${index}`] }]" />
                              {{ gapBackfillLoading[`${selectedTable.table_name}-${index}`] ? 'Backfilling…' : 'Backfill' }}
                            </button>
                            <span v-else style="color:var(--fg-4)">—</span>
                          </td>
                        </tr>
                      </tbody>
                    </table>
                  </div>
                  <div v-else style="padding:32px 0;text-align:center;color:var(--fg-4);font-size:13px">No gaps found for this table</div>
                </div>
                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button type="button" class="btn btn-ghost" @click="selectedTable = null">Close</button>
                  </div>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- ===== MODAL: Confirm Backfill ===== -->
    <TransitionRoot as="template" :show="confirmBackfillModal.show">
      <Dialog as="div" class="relative z-50" @close="confirmBackfillModal.show = false">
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
                  <span class="gi"><ArrowPathIcon aria-hidden="true" /></span>
                  <div>
                    <span class="k"><span class="br">[</span> BACKFILL <span class="br">]</span></span>
                    <DialogTitle as="h3">Confirm Gap Backfill</DialogTitle>
                    <p class="sub">This operation may take several seconds to complete.</p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="confirmBackfillModal.show = false">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>
                <div class="dlg-body">
                  <p style="font-size:13px;color:var(--fg-2);line-height:1.5">
                    Backfill gap from <strong style="color:var(--fg)">{{ formatTimestamp(confirmBackfillModal.gap?.start_time) }}</strong> to <strong style="color:var(--fg)">{{ formatTimestamp(confirmBackfillModal.gap?.end_time) }}</strong>?
                  </p>
                </div>
                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button type="button" class="btn btn-ghost" @click="confirmBackfillModal.show = false">Cancel</button>
                    <button type="button" class="btn btn-primary" @click="executeBackfill">Confirm Backfill</button>
                  </div>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- ===== MODAL: Confirm DB Operation ===== -->
    <TransitionRoot as="template" :show="confirmOperationModal.show">
      <Dialog as="div" class="relative z-50" @close="confirmOperationModal.show = false">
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
                  <span class="gi"><WrenchScrewdriverIcon aria-hidden="true" /></span>
                  <div>
                    <span class="k">
                      <span class="br">[</span>
                      {{ confirmOperationModal.operation === 'vacuum_full' ? 'VACUUM' : 'MAINTENANCE' }}
                      <span class="br">]</span>
                    </span>
                    <DialogTitle as="h3">
                      Confirm {{ confirmOperationModal.operation?.replace(/_/g, ' ').toUpperCase() }}
                    </DialogTitle>
                    <p class="sub">
                      {{ confirmOperationModal.tableName ? `Run on table: ${confirmOperationModal.tableName}` : 'Run on all tables' }}
                    </p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="confirmOperationModal.show = false">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>
                <div class="dlg-body">
                  <div v-if="confirmOperationModal.warning" style="background:rgba(245,158,11,.08);border:1px solid rgba(245,158,11,.28);border-radius:12px;padding:14px 16px;font-size:13px;color:var(--warn-fg);line-height:1.5">
                    <InformationCircleIcon class="h-4 w-4 inline mr-1.5 align-text-bottom" />
                    {{ confirmOperationModal.warning }}
                  </div>
                </div>
                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button type="button" class="btn btn-ghost" @click="confirmOperationModal.show = false">Cancel</button>
                    <button
                      type="button"
                      :class="confirmOperationModal.operation === 'vacuum_full' ? 'btn btn-danger' : 'btn btn-primary'"
                      @click="executeOperation"
                    >
                      Confirm
                    </button>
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

<script setup>
import { tr, wordTitle } from '@/i18n'
import { showDate, showDateTime } from '@/utils/dateTime'
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  WrenchScrewdriverIcon,
  ArrowPathIcon,
  CheckCircleIcon,
  ExclamationTriangleIcon,
  XCircleIcon,
  TableCellsIcon,
  ChevronUpIcon,
  ChevronDownIcon,
  ChevronUpDownIcon,
  ChartBarIcon,
  RocketLaunchIcon,
  CircleStackIcon,
  CogIcon,
  PlayIcon,
  CommandLineIcon,
  ArrowDownTrayIcon,
  InformationCircleIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ArchiveBoxIcon,
  XMarkIcon,
} from '@heroicons/vue/24/outline'
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild, Popover, PopoverButton, PopoverPanel } from '@headlessui/vue'
import {
  getWorkerStatus,
  getAggregationCompleteness,
  triggerGapBackfill,
  getDBHealth,
  getAutovacuumConfig,
  updateAutovacuumConfig,
  runVacuum,
  runRepack,
  runReindex,
  runAnalyze,
  getPgRepackStatus,
  installPgRepack,
  getMaintenanceOperations
} from '@/services/maintenanceApi'
import { useToast } from '@/composables/useToast'
import BackupTab from '@/components/maintenance/BackupTab.vue'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const { addToast } = useToast()

// Tabs configuration
const maintenanceTabs = [
  {
    id: 'aggregation',
    name: tr('Data Aggregation'),
    icon: ChartBarIcon,
  },
  {
    id: 'database',
    name: tr('DB Maintenance'),
    icon: CircleStackIcon,
  },
  {
    id: 'backup',
    name: tr('Backups'),
    icon: ArchiveBoxIcon,
  },
]

// Active tab (URL-synced via child route path)
const route = useRoute()
const router = useRouter()
const maintenanceTabs2 = ['aggregation', 'database', 'backup']
const getTabFromPath = () => {
  const segment = route.path.split('/').filter(Boolean).pop() || ''
  return maintenanceTabs2.includes(segment) ? segment : 'aggregation'
}
const activeTab = ref(getTabFromPath())
// Backups tab, for the Create Backup button in the page header.
const backupTab = ref(null)
watch(activeTab, (newTab) => {
  const targetPath = `/maintenance/${newTab}`
  if (route.path !== targetPath) router.replace(targetPath)
})
watch(() => route.path, () => {
  const tab = getTabFromPath()
  if (tab !== activeTab.value) activeTab.value = tab
})

const loading = ref(false)
const workerStatus = ref(null)
const completeness = ref(null)
const selectedTable = ref(null)
const gapBackfillLoading = ref({})
const backfillAllLoading = ref(false)
const confirmBackfillModal = ref({
  show: false,
  tableName: null,
  gap: null,
  gapIndex: null,
})

// DB Maintenance state
const dbHealth = ref(null)
const autovacuumConfig = ref(null)
// Editable copy of the 5 tunable autovacuum params (scale factors as whole percent for
// the inputs). Synced from autovacuumConfig on load; mapped back to the autovacuum_*
// API field names on save.
const avEdit = ref({ vacuum_threshold: 0, analyze_threshold: 0, vacuum_scale_factor_pct: 0, analyze_scale_factor_pct: 0, naptime_seconds: 60 })
const avSaving = ref(false)
const syncAvEditFromConfig = () => {
  const c = autovacuumConfig.value
  if (!c) return
  // GET returns the API field names (autovacuum_*), NOT the short display names.
  avEdit.value = {
    vacuum_threshold: c.autovacuum_vacuum_threshold ?? 0,
    analyze_threshold: c.autovacuum_analyze_threshold ?? 0,
    vacuum_scale_factor_pct: Math.round((c.autovacuum_vacuum_scale_factor ?? 0) * 100),
    analyze_scale_factor_pct: Math.round((c.autovacuum_analyze_scale_factor ?? 0) * 100),
    naptime_seconds: c.autovacuum_naptime ?? 60
  }
}
const pgRepackStatus = ref(null)
const dbLoading = ref(false)
const operationLoading = ref({})
const selectedDbTable = ref(null)
const vacuumOptions = ref({
  full: false,
  analyze: true,
  verbose: false
})
const confirmOperationModal = ref({
  show: false,
  operation: null,
  tableName: null,
  warning: null
})

// DB Table Sorting state
const dbSortColumn = ref('total_size_bytes')
const dbSortOrder = ref('desc')
const dbCurrentPage = ref(1)
const dbPageSize = 20

// Running operations state (for async operations like pg_repack)
const runningOperations = ref({})
let operationsPollingInterval = null

// Sorting (3-state cycle: asc -> desc -> null)
const sortColumn = ref('table_name')
const sortDirection = ref('asc')

// Pagination
const currentPage = ref(1)
const pageSize = 20

// Computed properties
const totalTablesCount = computed(() => {
  if (!completeness.value?.tables) return 0
  return completeness.value.tables.length
})

const completeTablesCount = computed(() => {
  if (!completeness.value?.tables) return 0
  return completeness.value.tables.filter(t => !t.gaps || t.gaps.length === 0).length
})

const totalGapsCount = computed(() => {
  if (!completeness.value?.tables) return 0
  return completeness.value.tables.reduce((sum, t) => {
    return sum + (t.gaps ? t.gaps.length : 0)
  }, 0)
})

const tierWarningsCount = computed(() => {
  if (!workerStatus.value?.tier_statuses) return 0
  return workerStatus.value.tier_statuses.filter(t => t.status === 'warning' || t.status === 'critical').length
})

const sortedTables = computed(() => {
  if (!completeness.value?.tables) return []

  const tables = completeness.value.tables.map(t => {
    const gap_count = t.gaps ? t.gaps.length : 0
    const completeness_percent = gap_count === 0 ? 100 : (t.completeness_percent || 0)

    return {
      ...t,
      gap_count,
      completeness_percent
    }
  })

  if (!sortColumn.value || !sortDirection.value) return tables

  return [...tables].sort((a, b) => {
    let aVal = a[sortColumn.value]
    let bVal = b[sortColumn.value]

    // Handle null/undefined
    if (aVal === null || aVal === undefined) return 1
    if (bVal === null || bVal === undefined) return -1

    let result = 0
    if (typeof aVal === 'string' && typeof bVal === 'string') {
      result = aVal.localeCompare(bVal)
    } else if (typeof aVal === 'number' && typeof bVal === 'number') {
      result = aVal - bVal
    } else {
      result = aVal > bVal ? 1 : aVal < bVal ? -1 : 0
    }

    return sortDirection.value === 'asc' ? result : -result
  })
})

// Pagination computeds
const totalPages = computed(() => Math.ceil(sortedTables.value.length / pageSize))

const paginationStart = computed(() => (currentPage.value - 1) * pageSize)

const paginationEnd = computed(() => Math.min(paginationStart.value + pageSize, sortedTables.value.length))

const paginatedTables = computed(() => {
  return sortedTables.value.slice(paginationStart.value, paginationEnd.value)
})

const visiblePages = computed(() => {
  const total = totalPages.value
  const current = currentPage.value
  if (total <= 7) return Array.from({ length: total }, (_, i) => i + 1)

  const pages = []
  pages.push(1)
  if (current > 3) pages.push('...')
  for (let i = Math.max(2, current - 1); i <= Math.min(total - 1, current + 1); i++) {
    pages.push(i)
  }
  if (current < total - 2) pages.push('...')
  pages.push(total)
  return pages
})

// DB Maintenance computed properties
const dbTablesNeedingAttention = computed(() => {
  if (!dbHealth.value?.tables) return 0
  return dbHealth.value.tables.filter(t => t.dead_tuple_ratio > 10).length
})

const dbTotalBloatSize = computed(() => {
  if (!dbHealth.value?.tables) return '0 B'
  const totalBytes = dbHealth.value.tables.reduce((sum, t) => sum + (t.bloat_bytes || 0), 0)
  return formatBytesHuman(totalBytes)
})

const sortedDbTables = computed(() => {
  if (!dbHealth.value?.tables) return []

  // If no sort column set, default sort by size descending
  if (!dbSortColumn.value || !dbSortOrder.value) {
    return [...dbHealth.value.tables].sort((a, b) => b.total_size_bytes - a.total_size_bytes)
  }

  return [...dbHealth.value.tables].sort((a, b) => {
    let aVal = a[dbSortColumn.value]
    let bVal = b[dbSortColumn.value]

    // Handle special cases for date-based sorting
    if (dbSortColumn.value === 'last_vacuum') {
      aVal = a.last_autovacuum || a.last_vacuum
      bVal = b.last_autovacuum || b.last_vacuum
      // Convert to timestamps for comparison
      aVal = aVal ? new Date(aVal).getTime() : 0
      bVal = bVal ? new Date(bVal).getTime() : 0
    }

    // Handle null/undefined values
    if (aVal === null || aVal === undefined) return 1
    if (bVal === null || bVal === undefined) return -1

    // Compare values
    let result = 0
    if (typeof aVal === 'string' && typeof bVal === 'string') {
      result = aVal.localeCompare(bVal)
    } else if (typeof aVal === 'number' && typeof bVal === 'number') {
      result = aVal - bVal
    }

    return dbSortOrder.value === 'asc' ? result : -result
  })
})

// DB Pagination computeds
const dbTotalPages = computed(() => Math.ceil(sortedDbTables.value.length / dbPageSize))
const dbPaginationStart = computed(() => (dbCurrentPage.value - 1) * dbPageSize)
const dbPaginationEnd = computed(() => Math.min(dbPaginationStart.value + dbPageSize, sortedDbTables.value.length))
const paginatedDbTables = computed(() => sortedDbTables.value.slice(dbPaginationStart.value, dbPaginationEnd.value))

// Methods
const sortDbTablesBy = (column) => {
  if (dbSortColumn.value === column) {
    if (dbSortOrder.value === 'asc') {
      dbSortOrder.value = 'desc'
    } else if (dbSortOrder.value === 'desc') {
      dbSortColumn.value = 'total_size_bytes'
      dbSortOrder.value = 'desc'
    }
  } else {
    dbSortColumn.value = column
    dbSortOrder.value = column === 'total_size_bytes' || column === 'dead_tuples' || column === 'bloat_percent' ? 'desc' : 'asc'
  }
  dbCurrentPage.value = 1
}

const sortBy = (column) => {
  if (sortColumn.value === column) {
    if (sortDirection.value === 'asc') {
      sortDirection.value = 'desc'
    } else if (sortDirection.value === 'desc') {
      sortColumn.value = null
      sortDirection.value = null
    }
  } else {
    sortColumn.value = column
    sortDirection.value = 'asc'
  }
  currentPage.value = 1
}

const getHealthBadgeClass = (health) => {
  switch (health) {
    case 'healthy':
      return 'bg-success-100 dark:bg-success-900/30'
    case 'degraded':
      return 'bg-warning-100 dark:bg-warning-900/30'
    case 'critical':
      return 'bg-error-100 dark:bg-error-900/30'
    default:
      return 'bg-surface-secondary'
  }
}

const getHealthGradientClass = (health) => {
  switch (health) {
    case 'healthy':
      return 'bg-success-500'
    case 'degraded':
      return 'bg-warning-500'
    case 'critical':
      return 'bg-error-500'
    default:
      return 'bg-surface-tertiary'
  }
}

const getCompletenessColor = (percent) => {
  if (percent >= 95) return 'bg-success-500'
  if (percent >= 70) return 'bg-warning-500'
  return 'bg-error-500'
}

const getHealthIconClass = (health) => {
  switch (health) {
    case 'healthy':
      return 'text-success-600 dark:text-success-400'
    case 'degraded':
      return 'text-warning-600 dark:text-warning-400'
    case 'critical':
      return 'text-error-600 dark:text-error-400'
    default:
      return 'text-text-tertiary'
  }
}

const getTierBadgeClasses = (status) => {
  switch (status) {
    case 'healthy':
      return {
        badge: 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-400',
        dot: 'bg-success-500'
      }
    case 'warning':
      return {
        badge: 'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-400',
        dot: 'bg-warning-500'
      }
    case 'critical':
      return {
        badge: 'bg-error-100 text-error-800 dark:bg-error-900/30 dark:text-error-400',
        dot: 'bg-error-500'
      }
    default:
      return {
        badge: 'bg-surface-secondary text-text-secondary',
        dot: 'bg-text-tertiary'
      }
  }
}

const getTierProgressColor = (percent) => {
  if (percent >= 95) return 'bg-success-500'
  if (percent >= 70) return 'bg-warning-500'
  return 'bg-error-500'
}

const formatTimestamp = (timestamp) => {
  if (!timestamp) return 'N/A'
  const date = new Date(timestamp)
  if (isNaN(date.getTime())) return 'N/A'
  // Use browser's local timezone (Europe/Vienna for this user)
  return showDateTime(date)
}

const loadWorkerStatus = async () => {
  try {
    workerStatus.value = await getWorkerStatus()
  } catch (error) {
    console.error('Failed to load worker status:', error)
    addToast(tr('Failed to load worker status'), 'error')
  }
}

const loadCompleteness = async () => {
  try {
    completeness.value = await getAggregationCompleteness()
  } catch (error) {
    console.error('Failed to load completeness:', error)
    addToast(tr('Failed to load aggregation completeness'), 'error')
  }
}

const refreshAll = async () => {
  loading.value = true
  await Promise.all([loadWorkerStatus(), loadCompleteness()])
  loading.value = false
}

const backfillAll = async () => {
  if (!completeness.value?.tables) return

  // Collect all backfillable gaps across all tables
  const allGaps = []
  completeness.value.tables.forEach(table => {
    if (table.gaps && table.gaps.length > 0) {
      table.gaps.forEach(gap => {
        if (gap.is_backfillable) {
          allGaps.push({
            tableName: table.table_name,
            gap: gap
          })
        }
      })
    }
  })

  if (allGaps.length === 0) {
    addToast(tr('No backfillable gaps found'), 'info')
    return
  }

  backfillAllLoading.value = true
  let successCount = 0
  let failCount = 0
  let totalRows = 0

  try {
    for (const { tableName, gap } of allGaps) {
      try {
        const result = await triggerGapBackfill(tableName, gap.start_time, gap.end_time)

        if (result.success && result.rows_aggregated > 0) {
          successCount++
          totalRows += result.rows_aggregated
        } else {
          failCount++
        }
      } catch (error) {
        console.error(`Failed to backfill gap in ${tableName}:`, error)
        failCount++
      }
    }

    // Show summary
    if (successCount > 0) {
      addToast(tr('Backfilled {0} gaps ({1} total rows){2}', [successCount, totalRows, failCount > 0 ? tr(', {0} failed', [failCount]) : '']), 'success')
    } else {
      addToast(tr('Failed to backfill all {0} gaps', [failCount]), 'error')
    }

    // Reload data
    await loadCompleteness()
  } finally {
    backfillAllLoading.value = false
  }
}

const showGaps = (table) => {
  selectedTable.value = table
}

const confirmBackfill = (tableName, gap, gapIndex) => {
  if (!gap.is_backfillable) {
    addToast(tr('Cannot backfill gap: {0}', [gap.gap_reason || tr('No source data available')]), 'error')
    return
  }

  confirmBackfillModal.value = {
    show: true,
    tableName,
    gap,
    gapIndex,
  }
}

const executeBackfill = async () => {
  const { tableName, gap, gapIndex } = confirmBackfillModal.value
  confirmBackfillModal.value.show = false

  const gapKey = `${tableName}-${gapIndex}`
  gapBackfillLoading.value[gapKey] = true

  try {
    const result = await triggerGapBackfill(tableName, gap.start_time, gap.end_time)

    if (result.success) {
      // Check if any rows were actually aggregated
      if (result.rows_aggregated > 0) {
        addToast(tr('Gap backfilled: {0} rows in {1}ms', [result.rows_aggregated, result.execution_time_ms]), 'success')
      } else {
        addToast(tr('Backfill completed but no rows aggregated (no source data available)'), 'warning')
      }

      // Reload data immediately and update selectedTable if still open
      await loadCompleteness()

      // Update selectedTable with fresh data if modal is still open
      if (selectedTable.value) {
        const updatedTable = completeness.value?.tables.find(t => t.table_name === selectedTable.value.table_name)
        if (updatedTable) {
          selectedTable.value = updatedTable
        }
      }
    } else {
      addToast(result.message || tr('Gap backfill failed'), 'error')
    }
  } catch (error) {
    addToast(error.message || tr('Gap backfill operation failed'), 'error')
  } finally {
    delete gapBackfillLoading.value[gapKey]
  }
}

const backfillAllGaps = async () => {
  if (!selectedTable.value || !selectedTable.value.gaps) return

  const backfillableGaps = selectedTable.value.gaps.filter(g => g.is_backfillable)

  if (backfillableGaps.length === 0) {
    addToast(tr('No backfillable gaps found'), 'warning')
    return
  }

  backfillAllLoading.value = true

  let successCount = 0
  let failCount = 0
  let noDataCount = 0
  let totalRowsAggregated = 0

  for (const gap of backfillableGaps) {
    try {
      const result = await triggerGapBackfill(selectedTable.value.table_name, gap.start_time, gap.end_time)

      if (result.success) {
        if (result.rows_aggregated > 0) {
          successCount++
          totalRowsAggregated += result.rows_aggregated
        } else {
          noDataCount++
        }
      } else {
        failCount++
      }
    } catch (error) {
      failCount++
    }
  }

  backfillAllLoading.value = false

  // Reload data and update selectedTable
  await loadCompleteness()

  if (selectedTable.value) {
    const updatedTable = completeness.value?.tables.find(t => t.table_name === selectedTable.value.table_name)
    if (updatedTable) {
      selectedTable.value = updatedTable
    }
  }

  // Show detailed summary toast
  if (successCount > 0 && failCount === 0 && noDataCount === 0) {
    addToast(tr('All {0} gaps backfilled successfully ({1} rows)', [successCount, totalRowsAggregated]), 'success')
  } else if (successCount > 0 || noDataCount > 0) {
    const parts = []
    if (successCount > 0) parts.push(tr('{0} backfilled ({1} rows)', [successCount, totalRowsAggregated]))
    if (noDataCount > 0) parts.push(tr('{0} no source data', [noDataCount]))
    if (failCount > 0) parts.push(tr('{0} failed', [failCount]))
    addToast(parts.join(', '), noDataCount > 0 ? 'warning' : 'success')
  } else {
    addToast(tr('All {0} gap backfills failed', [failCount]), 'error')
  }
}

// ============================================================================
// DB MAINTENANCE METHODS
// ============================================================================

const formatBytesHuman = (bytes) => {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i]
}

const loadDBHealth = async () => {
  try {
    dbHealth.value = await getDBHealth()
  } catch (error) {
    console.error('Failed to load DB health:', error)
    addToast(tr('Failed to load database health'), 'error')
  }
}

const loadAutovacuumConfig = async () => {
  try {
    autovacuumConfig.value = await getAutovacuumConfig()
    syncAvEditFromConfig()
  } catch (error) {
    console.error('Failed to load autovacuum config:', error)
    addToast(tr('Failed to load autovacuum configuration'), 'error')
  }
}

const resetAutovacuum = () => syncAvEditFromConfig()

const saveAutovacuum = async () => {
  avSaving.value = true
  try {
    // Map the editable display fields to the API's autovacuum_* names; scale factors
    // back to fractions; clamp to the gateway's validation ranges.
    await updateAutovacuumConfig({
      autovacuum_vacuum_threshold: Math.max(0, Math.round(avEdit.value.vacuum_threshold || 0)),
      autovacuum_analyze_threshold: Math.max(0, Math.round(avEdit.value.analyze_threshold || 0)),
      autovacuum_vacuum_scale_factor: Math.min(1, Math.max(0, (avEdit.value.vacuum_scale_factor_pct || 0) / 100)),
      autovacuum_analyze_scale_factor: Math.min(1, Math.max(0, (avEdit.value.analyze_scale_factor_pct || 0) / 100)),
      autovacuum_naptime: Math.max(1, Math.round(avEdit.value.naptime_seconds || 1))
    })
    addToast(tr('Autovacuum updated and reloaded'), 'success')
    await loadAutovacuumConfig()
  } catch (error) {
    addToast(tr('Failed to update autovacuum: {0}', [(error?.message || error)]), 'error')
  } finally {
    avSaving.value = false
  }
}

const loadPgRepackStatus = async () => {
  try {
    pgRepackStatus.value = await getPgRepackStatus()
  } catch (error) {
    console.error('Failed to load pg_repack status:', error)
  }
}

// Track if we've shown the completed/failed toast to avoid duplicates
const shownOperationToasts = ref(new Set())

// Operation display names
const operationDisplayNames = {
  'vacuum': tr('VACUUM'),
  'vacuum_full': tr('VACUUM FULL'),
  'analyze': tr('ANALYZE'),
  'repack': tr('REPACK'),
  'reindex': tr('REINDEX')
}

// Load running maintenance operations status
const loadMaintenanceOperations = async (isInitialLoad = false) => {
  try {
    const result = await getMaintenanceOperations()
    runningOperations.value = result.operations || {}

    let hasRunningOps = false

    // Check all operation types
    for (const opKey of Object.keys(operationDisplayNames)) {
      const op = runningOperations.value[opKey]
      const displayName = operationDisplayNames[opKey]

      if (op) {
        if (op.status === 'running') {
          hasRunningOps = true
          // Update button loading state
          operationLoading.value[opKey] = true
          // Show toast on initial page load if operation is running
          if (isInitialLoad && !shownOperationToasts.value.has(`${opKey}-running`)) {
            addToast(tr('{0} is currently running in background...', [displayName]), 'info')
            shownOperationToasts.value.add(`${opKey}-running`)
          }
        } else if (op.status === 'completed' && !shownOperationToasts.value.has(op.id)) {
          shownOperationToasts.value.add(op.id)
          addToast(tr('{0} completed successfully: {1}', [displayName, op.message]), 'success')
          // Refresh DB health to show updated stats
          await loadDBHealth()
          clearOperationLoading(opKey)
        } else if (op.status === 'failed' && !shownOperationToasts.value.has(op.id)) {
          shownOperationToasts.value.add(op.id)
          addToast(tr('{0} failed: {1}', [displayName, op.error]), 'error')
          clearOperationLoading(opKey)
        }
      } else {
        // No operation - ensure loading state is cleared
        clearOperationLoading(opKey)
      }
    }

    // Stop polling if no running operations
    if (!hasRunningOps) {
      stopOperationsPolling()
    } else {
      // Ensure polling is running
      startOperationsPolling()
    }
  } catch (error) {
    console.error('Failed to load maintenance operations:', error)
  }
}

// Start polling for operation status
const startOperationsPolling = () => {
  if (operationsPollingInterval) return
  operationsPollingInterval = setInterval(loadMaintenanceOperations, 3000)
}

// Stop polling
const stopOperationsPolling = () => {
  if (operationsPollingInterval) {
    clearInterval(operationsPollingInterval)
    operationsPollingInterval = null
  }
}

const refreshDBMaintenance = async (isInitialLoad = false) => {
  dbLoading.value = true
  await Promise.all([loadDBHealth(), loadAutovacuumConfig(), loadPgRepackStatus(), loadMaintenanceOperations(isInitialLoad)])
  dbLoading.value = false
}

const getBloatColor = (percent) => {
  if (percent < 10) return 'bg-success-500'
  if (percent < 30) return 'bg-warning-500'
  return 'bg-error-500'
}

const getBloatBadgeClass = (percent) => {
  if (percent < 10) return 'bg-success-100 dark:bg-success-900/30 text-success-800 dark:text-success-400'
  if (percent < 30) return 'bg-warning-100 dark:bg-warning-900/30 text-warning-800 dark:text-warning-400'
  return 'bg-error-100 dark:bg-error-900/30 text-error-800 dark:text-error-400'
}

const formatRelativeTime = (timestamp) => {
  if (!timestamp) return tr('Never')
  const date = new Date(timestamp)
  const now = new Date()
  const diffMs = now - date
  const diffMins = Math.floor(diffMs / 60000)
  const diffHours = Math.floor(diffMins / 60)
  const diffDays = Math.floor(diffHours / 24)

  if (diffMins < 1) return tr('Just now')
  if (diffMins < 60) return tr('{0}m ago', [diffMins])
  if (diffHours < 24) return tr('{0}h ago', [diffHours])
  if (diffDays < 7) return tr('{0}d ago', [diffDays])
  return showDate(date)
}

const confirmOperation = (operation, tableName = null, warning = null) => {
  confirmOperationModal.value = {
    show: true,
    operation,
    tableName,
    warning: warning || getOperationWarning(operation)
  }
}

const getOperationWarning = (operation) => {
  switch (operation) {
    case 'vacuum_full':
      return tr('VACUUM FULL requires an exclusive lock and will block all operations on the affected tables. This can take a significant amount of time for large tables.')
    case 'repack':
      return tr('pg_repack will reorganize tables online with minimal locking. This is recommended over VACUUM FULL for production systems.')
    case 'reindex':
      return tr('REINDEX CONCURRENTLY will rebuild indexes without blocking other operations. This may take time for large indexes.')
    default:
      return null
  }
}

// The buttons of single tables have their own flags ("vacuum-peers"); the
// gateway reports the operation as a whole.
const clearOperationLoading = (type) => {
  for (const key of Object.keys(operationLoading.value)) {
    const base = key.split('-')[0]
    if (base === type || (type === 'vacuum' && base === 'vacuum_analyze')) delete operationLoading.value[key]
  }
}

const executeOperation = async () => {
  const { operation, tableName } = confirmOperationModal.value
  confirmOperationModal.value.show = false

  const opKey = tableName ? `${operation}-${tableName}` : operation
  let runsInBackground = false
  operationLoading.value[opKey] = true

  try {
    let result
    switch (operation) {
      case 'vacuum':
        result = await runVacuum({ tableName, analyze: vacuumOptions.value.analyze })
        break
      case 'vacuum_full':
        result = await runVacuum({ tableName, full: true, analyze: vacuumOptions.value.analyze })
        break
      case 'vacuum_analyze':
        result = await runVacuum({ tableName, analyze: true })
        break
      case 'analyze':
        result = await runAnalyze(tableName)
        break
      case 'repack':
        result = await runRepack({ tableName })
        break
      case 'reindex':
        result = await runReindex(tableName)
        break
    }

    // All operations now run asynchronously - start polling for status
    if (result?.async) {
      runsInBackground = true
      const opNames = {
        'vacuum': tr('VACUUM'),
        'vacuum_full': tr('VACUUM FULL'),
        'vacuum_analyze': tr('VACUUM ANALYZE'),
        'analyze': tr('ANALYZE'),
        'repack': tr('REPACK'),
        'reindex': tr('REINDEX')
      }
      addToast(tr('{0} started in background...', [opNames[operation] || operation]), 'info')
      startOperationsPolling()
      // Keep loading state on - it will be cleared by polling
      return
    }

    if (result?.success) {
      addToast(result.message || tr('{0} completed successfully', [operation]), 'success')
      await loadDBHealth()
    } else {
      addToast(result?.message || tr('{0} failed', [operation]), 'error')
    }
  } catch (error) {
    addToast(error.message || tr('{0} failed', [operation]), 'error')
  } finally {
    // A running operation is cleared by polling
    if (!runsInBackground) {
      delete operationLoading.value[opKey]
    }
  }
}

const runQuickVacuum = async (tableName = null) => {
  const opKey = tableName ? `vacuum-${tableName}` : 'vacuum'
  let runsInBackground = false
  operationLoading.value[opKey] = true

  try {
    const result = await runVacuum({ tableName, analyze: true })
    // VACUUM now runs asynchronously
    if (result?.async) {
      runsInBackground = true
      addToast(tr('VACUUM ANALYZE started in background...'), 'info')
      startOperationsPolling()
      return
    }
    if (result?.success) {
      addToast(result.message, 'success')
      await loadDBHealth()
    } else {
      addToast(result?.message || tr('VACUUM failed'), 'error')
    }
  } catch (error) {
    addToast(error.message || tr('VACUUM failed'), 'error')
  } finally {
    // A running operation is cleared by polling
    if (!runsInBackground) {
      delete operationLoading.value[opKey]
    }
  }
}

const runQuickAnalyze = async (tableName = null) => {
  const opKey = tableName ? `analyze-${tableName}` : 'analyze'
  let runsInBackground = false
  operationLoading.value[opKey] = true

  try {
    const result = await runAnalyze(tableName)
    // ANALYZE now runs asynchronously
    if (result?.async) {
      runsInBackground = true
      addToast(tr('ANALYZE started in background...'), 'info')
      startOperationsPolling()
      return
    }
    if (result?.success) {
      addToast(result.message, 'success')
      await loadDBHealth()
    } else {
      addToast(result?.message || tr('ANALYZE failed'), 'error')
    }
  } catch (error) {
    addToast(error.message || tr('ANALYZE failed'), 'error')
  } finally {
    // A running operation is cleared by polling
    if (!runsInBackground) {
      delete operationLoading.value[opKey]
    }
  }
}

const handleInstallPgRepack = async () => {
  operationLoading.value['install-pgrepack'] = true

  try {
    const result = await installPgRepack()
    if (result?.success) {
      addToast(result.message, 'success')
      await loadPgRepackStatus()
    } else {
      addToast(result?.error || result?.message || tr('Installation failed'), 'error')
    }
  } catch (error) {
    addToast(error.message || tr('Installation failed'), 'error')
  } finally {
    delete operationLoading.value['install-pgrepack']
  }
}

const copyToClipboard = async (text) => {
  try {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(text)
    } else {
      const textArea = document.createElement('textarea')
      textArea.value = text
      textArea.style.position = 'fixed'
      textArea.style.left = '-999999px'
      document.body.appendChild(textArea)
      textArea.select()
      document.execCommand('copy')
      document.body.removeChild(textArea)
    }
    addToast(tr('Copied to clipboard'), 'success')
  } catch (error) {
    addToast(tr('Failed to copy'), 'error')
  }
}

// Watch for tab changes to load data when switching to DB maintenance
watch(activeTab, (newTab) => {
  if (newTab === 'database') {
    if (!dbHealth.value) {
      // First time loading this tab
      refreshDBMaintenance(true)
    } else {
      // Tab was visited before - just check for running operations
      loadMaintenanceOperations(true)
    }
  }
})

onMounted(() => {
  refreshAll()
  // Also load DB maintenance data if we're on that tab
  if (activeTab.value === 'database') {
    refreshDBMaintenance(true)
  }
})

// Cleanup polling when component unmounts
onUnmounted(() => {
  stopOperationsPolling()
})
</script>

<style scoped>
.dx-live{display:inline-flex;align-items:center;gap:7px;font-family:var(--mono);font-size:12px;color:var(--ok-fg);border:1px solid rgba(34,197,94,.3);background:rgba(34,197,94,.1);border-radius:9999px;padding:7px 13px}
.dx-live .pdot{width:7px;height:7px;border-radius:50%;background:var(--ok-fg);box-shadow:0 0 8px var(--ok-fg);animation:pulse 2.4s infinite}

/* KPI cards */
.dx-kpis{display:grid;grid-template-columns:repeat(4,1fr);gap:16px;margin-bottom:22px}
.dx-kpi{position:relative;border:1px solid var(--line);border-radius:18px;background:radial-gradient(120% 140% at 100% 0%,rgba(0,205,171,.06),transparent 55%),var(--card);padding:20px 20px 22px;overflow:hidden;transition:.3s}
.dx-kpi:hover{border-color:var(--line-teal);transform:translateY(-2px)}
.dx-kpi .top{display:flex;align-items:flex-start;justify-content:space-between}
.dx-kpi .l{font-family:var(--mono);font-size:10.5px;letter-spacing:.08em;text-transform:uppercase;color:var(--fg-3);line-height:1.4;max-width:9em}
.dx-kpi .mk{width:34px;height:34px;border-radius:10px;display:flex;align-items:center;justify-content:center;flex:none}
.dx-kpi .mk svg{width:18px;height:18px}
.dx-kpi .v{font-size:34px;font-weight:700;letter-spacing:-.03em;line-height:1;margin:16px 0 6px}
.dx-kpi .v small{font-size:16px;color:var(--fg-4);font-weight:500}
.dx-kpi .d{font-size:11.5px;color:var(--fg-4)}
.dx-kpi .accent{position:absolute;left:0;right:0;bottom:0;height:3px}

/* panels */
.pnl{border:1px solid var(--line);border-radius:18px;background:var(--card);overflow:hidden;margin-bottom:18px}
.pnl-h{display:flex;align-items:center;justify-content:space-between;gap:14px;padding:18px 22px;border-bottom:1px solid var(--line)}
.pnl-h h3{font-size:16px;font-weight:700;letter-spacing:-.01em;margin:0}
.pnl-h .sub{font-size:12.5px;color:var(--fg-3);margin-top:3px}
.pnl-b{padding:22px}
.pnl-b.tight{padding:6px 0}

/* tier grid */
.tiers{display:grid;grid-template-columns:repeat(4,1fr);gap:14px}
.tier{border:1px solid var(--line);border-radius:14px;background:var(--surface-2);padding:18px}
.tier .th{display:flex;flex-wrap:wrap;gap:2px 8px;align-items:center;justify-content:space-between;margin-bottom:4px}
.tier .tn{font-family:var(--mono);font-size:10px;letter-spacing:.07em;text-transform:uppercase;color:var(--teal)}
.tier .hp{display:inline-flex;align-items:center;gap:6px;font-family:var(--mono);font-size:11px;color:var(--ok-fg)}
.tier .hp .pdot{width:6px;height:6px;border-radius:50%;background:var(--ok-fg);box-shadow:0 0 6px var(--ok-fg)}
.tier .flow{font-size:15px;font-weight:600;margin:6px 0 12px}
.tier .meta{display:flex;justify-content:space-between;font-family:var(--mono);font-size:11px;color:var(--fg-4);margin-bottom:14px}
.tier .meta b{color:var(--fg-2);font-weight:500}
.tier .cl{display:flex;align-items:center;justify-content:space-between;font-size:11.5px;color:var(--fg-3);margin-bottom:6px}
.tier .cl b{font-family:var(--mono);font-weight:600;color:var(--fg)}
.tier .bar{height:6px;border-radius:4px;background:rgba(255,255,255,.07);overflow:hidden}
.tier .bar i{display:block;height:100%;border-radius:4px}

/* tables */
.atbl{width:100%;border-collapse:collapse;font-size:13px}
.atbl thead th{text-align:left;font-family:var(--mono);font-size:10.5px;letter-spacing:.06em;text-transform:uppercase;color:var(--fg-4);font-weight:500;padding:12px 22px;border-bottom:1px solid var(--line)}
.atbl tbody td{padding:14px 22px;border-bottom:1px solid rgba(255,255,255,.05);vertical-align:middle}
.atbl tbody tr:last-child td{border-bottom:0}
.atbl tbody tr:hover td{background:rgba(255,255,255,.02)}
.tname{font-family:var(--mono);font-size:13px;font-weight:600;color:var(--fg)}
.tsub{font-family:var(--mono);font-size:10.5px;color:var(--fg-4);margin-top:3px}
.cbar{display:flex;align-items:center;gap:11px;min-width:200px}
.cbar .track{flex:1;height:7px;border-radius:4px;background:rgba(255,255,255,.07);overflow:hidden;max-width:200px}
.cbar .track i{display:block;height:100%;border-radius:4px}
.cbar .pct{font-family:var(--mono);font-size:12px;font-weight:600;color:var(--fg);width:48px}
.range{font-family:var(--mono);font-size:11.5px;color:var(--fg-3)}
.gp{display:inline-flex;align-items:center;font-family:var(--mono);font-size:11px;font-weight:600;padding:4px 10px;border-radius:8px}
.gp.ok{color:var(--ok-fg);background:rgba(34,197,94,.1);border:1px solid rgba(34,197,94,.25)}
.gp.warn{color:var(--warn-fg);background:rgba(245,158,11,.12);border:1px solid rgba(245,158,11,.3)}
.vgaps{font-family:var(--mono);font-size:12px;font-weight:600;color:var(--teal);cursor:pointer}
.vgaps:hover{text-decoration:underline}
.pager{display:flex;align-items:center;justify-content:space-between;padding:14px 22px;border-top:1px solid var(--line);font-family:var(--mono);font-size:11.5px;color:var(--fg-4)}
.pager .pg{display:flex;align-items:center;gap:6px}
.pager .pb{width:30px;height:30px;border-radius:8px;border:1px solid var(--line-2);background:transparent;color:var(--fg-3);cursor:pointer;display:flex;align-items:center;justify-content:center}
.pager .pb:hover{border-color:var(--line-teal);color:var(--teal)}.pager .pb svg{width:14px;height:14px}
.pager .pb.on{background:rgba(0,205,171,.1);color:var(--teal);border-color:var(--line-teal)}

/* DB quick actions */
.qa2{display:grid;grid-template-columns:1fr 1fr;gap:12px}
.qab{display:flex;align-items:center;gap:11px;font-family:var(--sans);font-size:14px;font-weight:600;border:1px solid var(--line-2);border-radius:13px;padding:15px 18px;cursor:pointer;transition:.18s;background:var(--surface-2);color:var(--fg)}
.qab:hover{border-color:var(--line-teal);background:rgba(0,205,171,.06)}
.qab svg{width:18px;height:18px;color:var(--teal)}
.qab.prime{grid-column:1/-1;background:var(--teal);color:#04231d;border-color:var(--teal);justify-content:center}
.qab.prime svg{color:#04231d}.qab.prime:hover{background:var(--teal-2)}
/* kv grid */
.kvg{display:grid;grid-template-columns:1fr 1fr;gap:18px 26px}
.kvi .k{font-family:var(--mono);font-size:10.5px;letter-spacing:.05em;text-transform:uppercase;color:var(--fg-4);margin-bottom:5px}
.kvi .vv{font-size:15px;font-weight:600;color:var(--fg)}
.kvi .vv.mono{font-family:var(--mono);font-size:14px}
.av-in{width:100%;background:var(--bg);border:1px solid var(--line);border-radius:8px;padding:6px 9px;color:var(--fg);font-size:14px;outline:none;transition:border-color .15s}
.av-in.mono{font-family:var(--mono)}
.av-in:focus{border-color:var(--teal)}
.kvi .k[title]{cursor:help;text-decoration:underline dotted var(--fg-4);text-underline-offset:3px}
.note{font-size:12.5px;line-height:1.6;color:var(--fg-3);margin-top:18px;padding-top:16px;border-top:1px solid var(--line)}
.note b{color:var(--fg-2);font-weight:600}
.av-grid{display:grid;grid-template-columns:repeat(4,1fr);gap:20px 26px}

/* DB table stats */
.dbsize{font-family:var(--mono);font-size:13px;font-weight:600;color:var(--fg)}
.dbidx{font-family:var(--mono);font-size:10.5px;color:var(--fg-4);margin-top:3px}
.bloatcell{min-width:120px}
.bloatcell .bt{height:6px;border-radius:4px;background:rgba(255,255,255,.07);overflow:hidden;margin-bottom:5px}
.bloatcell .bt i{display:block;height:100%;border-radius:4px}
.bloatcell .bp{font-family:var(--mono);font-size:11.5px;font-weight:600}
.dbact{display:flex;gap:4px;justify-content:flex-end}
.dbact button{width:30px;height:30px;border-radius:8px;border:1px solid var(--line);background:transparent;color:var(--fg-3);cursor:pointer;display:flex;align-items:center;justify-content:center;transition:.15s}
.dbact button:hover{border-color:var(--line-teal);color:var(--teal)}.dbact button svg{width:14px;height:14px}

/* backups */
.row2{display:grid;grid-template-columns:1fr 1fr;gap:18px}
.bk-head{display:flex;align-items:center;gap:14px;padding:18px 22px;border-bottom:1px solid var(--line)}
.bk-head .bi{width:40px;height:40px;border-radius:11px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;flex:none}
.bk-head .bi svg{width:21px;height:21px}
.bk-head .bt b{font-size:16px;font-weight:700}
.bk-head .bt .bs{font-size:12.5px;color:var(--fg-3);margin-top:2px}
.bk-head .tg{margin-left:auto}
.tg{width:46px;height:26px;border-radius:9999px;background:var(--surface-3);position:relative;cursor:pointer;transition:.2s;border:1px solid var(--line);flex:none}
.tg.on{background:var(--teal);border-color:var(--teal)}
.tg::after{content:"";position:absolute;top:2px;left:2px;width:20px;height:20px;border-radius:50%;background:#fff;transition:.2s;box-shadow:0 1px 3px rgba(0,0,0,.4)}
.tg.on::after{left:22px}
.fl{display:block;font-size:13px;font-weight:600;margin-bottom:8px}
.fl .opt{color:var(--fg-4);font-weight:400}
.inp,.sel{width:100%;box-sizing:border-box;font-family:var(--sans);font-size:14px;color:var(--fg);background:var(--surface-2);border:1px solid var(--line-2);border-radius:10px;padding:11px 13px;outline:none;transition:.2s}
.inp.mono{font-family:var(--mono);font-size:13px}
.inp:focus,.sel:focus{border-color:var(--teal);box-shadow:0 0 0 3px rgba(0,205,171,.16)}
.retrow{display:flex;align-items:center;justify-content:space-between;gap:12px;padding:9px 0}
.retrow span{font-size:13.5px;color:var(--fg-2)}
.chiptg{display:flex;align-items:center;gap:10px;font-size:13.5px;color:var(--fg-2);font-weight:500}
.btnrow{display:flex;gap:10px;flex-wrap:wrap;margin-top:18px}
.mounted{display:flex;align-items:center;gap:9px;font-family:var(--mono);font-size:12px;color:var(--ok-fg);background:rgba(34,197,94,.1);border:1px solid rgba(34,197,94,.25);border-radius:10px;padding:11px 14px;margin-top:16px}
.mounted .pdot{width:7px;height:7px;border-radius:50%;background:var(--ok-fg)}
.stcol{display:flex;flex-direction:column;gap:3px}
.stcol .on-agent,.stcol .remote{font-family:var(--mono);font-size:10px;font-weight:600;padding:2px 8px;border-radius:6px;display:inline-block;width:fit-content}
.stcol .on-agent{color:#7fd0ff;background:rgba(59,130,246,.12);border:1px solid rgba(59,130,246,.28)}
.stcol .remote{color:var(--teal);background:rgba(0,205,171,.1);border:1px solid var(--line-teal)}
.bkname{display:flex;align-items:center;gap:10px;font-family:var(--mono);font-size:12.5px;color:var(--fg)}
.bkname .fi{width:26px;height:26px;border-radius:7px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;flex:none}
.bkname .fi svg{width:14px;height:14px}
.agtag{font-family:var(--mono);font-size:11px;color:var(--teal);background:rgba(0,205,171,.08);border:1px solid var(--line-teal);border-radius:7px;padding:4px 9px}

@media(max-width:1100px){.dx-kpis{grid-template-columns:1fr 1fr}.tiers{grid-template-columns:repeat(2,minmax(0,1fr))}.av-grid{grid-template-columns:1fr 1fr}.row2,.kvg,.qa2{grid-template-columns:1fr}}

/* DB operations rows */
.ops{display:flex;flex-direction:column}
.oprow{display:flex;align-items:center;gap:14px;padding:15px 22px;border-bottom:1px solid var(--line);transition:.18s}
.oprow:last-child{border-bottom:0}
.oprow:hover{background:rgba(255,255,255,.02)}
.oprow.rec{background:rgba(0,205,171,.04)}
.oprow .oi{width:38px;height:38px;border-radius:11px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;flex:none}
.oprow .oi svg{width:19px;height:19px}
.oprow .om{flex:1;min-width:0}
.oprow .om b{font-size:14px;font-weight:600;display:flex;align-items:center;gap:9px}
.oprow .om b .rectag{font-family:var(--mono);font-size:9.5px;font-weight:600;color:var(--teal);background:rgba(0,205,171,.12);border:1px solid var(--line-teal);border-radius:6px;padding:2px 7px}
.oprow .om span{font-size:12px;color:var(--fg-3);display:block;margin-top:3px}
.oprow .or{flex:none}
.oprow .or button{font-family:var(--sans);font-size:12.5px;font-weight:600;border-radius:9px;padding:8px 16px;cursor:pointer;transition:.18s;border:1px solid var(--line-2);background:transparent;color:var(--fg)}
.oprow .or button:hover{border-color:var(--line-teal);color:var(--teal)}
.oprow.rec .or button{background:var(--teal);color:#04231d;border-color:var(--teal)}
.oprow.rec .or button:hover{background:var(--teal-2)}
/* storage health donut */
.health-wrap{display:flex;flex-direction:column;align-items:center;text-align:center}
.donut2{width:158px;height:158px;border-radius:50%;position:relative;margin:4px auto 6px;background:conic-gradient(var(--teal) 0% 89.2%, var(--warn-fg) 89.2% 100%)}
.donut2::after{content:"";position:absolute;inset:19px;border-radius:50%;background:var(--card)}
.donut2 .c{position:absolute;inset:0;display:flex;flex-direction:column;align-items:center;justify-content:center;z-index:1}
.donut2 .c .n{font-size:30px;font-weight:700;letter-spacing:-.02em;line-height:1}
.donut2 .c .t{font-family:var(--mono);font-size:9.5px;letter-spacing:.06em;text-transform:uppercase;color:var(--fg-4);margin-top:4px}
.hleg{display:flex;gap:18px;justify-content:center;margin-top:6px}
.hleg .hi{display:flex;align-items:center;gap:7px;font-size:12.5px;color:var(--fg-2)}
.hleg .hi .sw{width:9px;height:9px;border-radius:3px}
.hleg .hi b{font-family:var(--mono);font-weight:600;color:var(--fg)}
.eng{display:flex;flex-direction:column;gap:0;margin-top:18px;padding-top:16px;border-top:1px solid var(--line);width:100%}
.eng .er{display:flex;align-items:center;justify-content:space-between;padding:9px 0;font-size:13px}
.eng .er .k{color:var(--fg-3)}
.eng .er .v{font-family:var(--mono);font-size:12.5px;font-weight:600;color:var(--fg);display:inline-flex;align-items:center;gap:7px}
.eng .er .v .ok{width:7px;height:7px;border-radius:50%;background:var(--ok-fg);box-shadow:0 0 6px var(--ok-fg)}
details.avbox{border:1px solid var(--line);border-radius:18px;background:var(--card);overflow:hidden;margin-bottom:18px}
details.avbox summary{display:flex;align-items:center;justify-content:space-between;gap:14px;padding:18px 22px;cursor:pointer;list-style:none;font-size:16px;font-weight:700}
details.avbox summary::-webkit-details-marker{display:none}
details.avbox summary .chev{width:18px;height:18px;color:var(--fg-3);transition:transform .2s;margin-left:auto}
details.avbox[open] summary .chev{transform:rotate(180deg)}
details.avbox summary .gp{margin-left:0}
details.avbox .avb{padding:0 22px 22px;border-top:1px solid var(--line)}
.dratio{min-width:140px}
.dratio .dr-top{display:flex;align-items:center;justify-content:space-between;font-family:var(--mono);font-size:11px;margin-bottom:5px}
.dratio .dr-top .live{color:var(--fg-2)}
.dratio .track{height:6px;border-radius:4px;background:rgba(255,255,255,.07);overflow:hidden;display:flex}
.dratio .track .lv{background:var(--teal)}
.attn-pill{display:inline-flex;align-items:center;gap:6px;font-family:var(--mono);font-size:10.5px;font-weight:600;color:var(--warn-fg);background:rgba(245,158,11,.12);border:1px solid rgba(245,158,11,.3);border-radius:7px;padding:3px 9px}

/* backup targets */
.sched{display:flex;align-items:center;gap:16px;flex-wrap:wrap;padding:16px 18px;border:1px solid var(--line);border-radius:14px;background:var(--surface-2);margin-bottom:18px}
.sched .si{width:38px;height:38px;border-radius:11px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;flex:none}
.sched .si svg{width:20px;height:20px}
.sched .sl{font-size:13px;color:var(--fg-3)}
.sched .sl b{display:block;font-size:15px;font-weight:600;color:var(--fg);margin-bottom:2px}
.sched .time{display:flex;align-items:center;gap:7px;margin-left:auto}
.sched .time input{width:62px;text-align:center}
.sched .time .cl{color:var(--fg-4);font-weight:600}
.targets{border:1px solid var(--line);border-radius:14px;overflow:hidden}
.tgt{display:flex;align-items:center;gap:14px;padding:15px 18px;border-bottom:1px solid var(--line)}
.tgt:last-child{border-bottom:0}
.tgt .ti{width:36px;height:36px;border-radius:10px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;flex:none}
.tgt .ti svg{width:18px;height:18px}
.tgt .tm{flex:1;min-width:0}
.tgt .tm b{font-size:14px;font-weight:600;display:block}
.tgt .tm span{font-family:var(--mono);font-size:11px;color:var(--fg-4)}
.tgt .tret{display:flex;align-items:center;gap:8px;font-size:12.5px;color:var(--fg-3)}
.tgt .tret select{width:104px;padding:8px 10px;font-size:13px}
.tgt .tlast{font-family:var(--mono);font-size:11px;color:var(--ok-fg);display:inline-flex;align-items:center;gap:6px;width:130px;justify-content:flex-end}
.tgt .tlast .pdot{width:6px;height:6px;border-radius:50%;background:var(--ok-fg)}
.tgt.off{opacity:.5}

/* remote storage status */
.rstat{display:flex;align-items:center;gap:16px;border:1px solid rgba(34,197,94,.28);background:rgba(34,197,94,.07);border-radius:14px;padding:16px 18px;margin-bottom:20px}
.rstat .ri2{width:40px;height:40px;border-radius:11px;background:rgba(34,197,94,.14);color:var(--ok-fg);display:flex;align-items:center;justify-content:center;flex:none}
.rstat .ri2 svg{width:21px;height:21px}
.rstat .rm{flex:1;min-width:0}
.rstat .rm b{font-size:14px;font-weight:600;display:flex;align-items:center;gap:9px}
.rstat .rm b .pdot{width:7px;height:7px;border-radius:50%;background:var(--ok-fg);box-shadow:0 0 7px var(--ok-fg)}
.rstat .rm .rp{font-family:var(--mono);font-size:11px;color:var(--fg-3);margin-top:3px}
.rstat .rfree{text-align:right;flex:none;min-width:150px}
.rstat .rfree .fb{height:6px;border-radius:4px;background:rgba(255,255,255,.1);overflow:hidden;margin-bottom:6px}
.rstat .rfree .fb i{display:block;height:100%;border-radius:4px;background:var(--ok-fg)}
.rstat .rfree .ft{font-family:var(--mono);font-size:11px;color:var(--fg-3)}
.rstat .rfree .ft b{color:var(--fg);font-weight:600}
.fgrid3{display:grid;grid-template-columns:1fr 1fr 1fr;gap:16px}
.fgrid2{display:grid;grid-template-columns:1fr 1fr;gap:16px;margin-top:16px}
.destrow{display:flex;align-items:center;justify-content:space-between;gap:14px;border:1px solid var(--line);border-radius:13px;background:var(--surface-2);padding:14px 18px;margin-top:18px}
.destrow .dm b{font-size:14px;font-weight:600;display:block}
.destrow .dm span{font-size:12px;color:var(--fg-3)}
.destrow select{width:130px}
/* remote storage v2 */
.rhero{display:flex;align-items:center;gap:22px;border:1px solid var(--line-teal);border-radius:16px;background:radial-gradient(120% 160% at 100% 0%,rgba(0,205,171,.08),transparent 55%),var(--surface-2);padding:20px 22px;margin-bottom:24px}
.rhero .rg{width:96px;height:96px;border-radius:50%;flex:none;position:relative;background:conic-gradient(var(--teal) 0% 8%, rgba(255,255,255,.08) 8% 100%)}
.rhero .rg::after{content:"";position:absolute;inset:11px;border-radius:50%;background:var(--card)}
.rhero .rg .rc{position:absolute;inset:0;display:flex;flex-direction:column;align-items:center;justify-content:center;z-index:1}
.rhero .rg .rc .p{font-size:20px;font-weight:700;letter-spacing:-.02em;line-height:1}
.rhero .rg .rc .t{font-family:var(--mono);font-size:8px;letter-spacing:.06em;text-transform:uppercase;color:var(--fg-4);margin-top:2px}
.rhero .rb2{flex:1;min-width:0}
.rhero .rb2 .st{display:inline-flex;align-items:center;gap:8px;font-size:15px;font-weight:700}
.rhero .rb2 .st .pdot{width:8px;height:8px;border-radius:50%;background:var(--ok-fg);box-shadow:0 0 8px var(--ok-fg)}
.rhero .rb2 .pb2{font-family:var(--mono);font-size:11.5px;color:var(--fg-3);margin-top:6px;display:flex;align-items:center;gap:8px;flex-wrap:wrap}
.rhero .rb2 .pb2 .ar{color:var(--fg-4)}
.rhero .rb2 .meta3{display:flex;gap:22px;margin-top:14px;flex-wrap:wrap}
.rhero .rb2 .meta3 .mi .k{font-family:var(--mono);font-size:9.5px;letter-spacing:.05em;text-transform:uppercase;color:var(--fg-4)}
.rhero .rb2 .meta3 .mi .v{font-family:var(--mono);font-size:13px;font-weight:600;color:var(--fg);margin-top:3px}
.rhero .rb2 .meta3 .mi .v.teal{color:var(--teal)}
.subh{display:flex;align-items:center;gap:11px;margin:6px 0 14px}
.subh .sn{font-family:var(--mono);font-size:11px;letter-spacing:.1em;text-transform:uppercase;color:var(--teal)}
.subh .ln{flex:1;height:1px;background:var(--line)}
.fsec{margin-bottom:22px}
.fsec:last-of-type{margin-bottom:0}
.btnbar{display:flex;align-items:center;gap:12px;flex-wrap:wrap;margin-top:22px;padding-top:18px;border-top:1px solid var(--line)}
.btnbar .spacer{flex:1}
.btnbar .grp{display:flex;gap:8px}
@media(max-width:760px){.fgrid3,.fgrid2{grid-template-columns:1fr}.tgt{flex-wrap:wrap}.tgt .tlast{width:auto}}
</style>

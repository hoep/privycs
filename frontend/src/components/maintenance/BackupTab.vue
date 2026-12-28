<template>
  <div>

    <!-- ===== KPI CARDS ===== -->
    <div class="dx-kpis">
      <!-- Total Backups -->
      <div class="dx-kpi">
        <div class="top">
          <span class="l">Total Backups</span>
          <span class="mk" style="background:rgba(0,205,171,.1);color:var(--teal)">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M21 8v11a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V8M2 4h20v4H2zM10 12h4"/></svg>
          </span>
        </div>
        <div class="v">{{ backups.length + gatewayBackups.length + agentBackups.length }}</div>
        <div class="d">{{ backups.length }} DB &middot; {{ gatewayBackups.length }} gateway &middot; {{ agentBackups.length }} agent</div>
        <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
      </div>

      <!-- Storage Used -->
      <div class="dx-kpi">
        <div class="top">
          <span class="l">Storage Used</span>
          <span class="mk" style="background:rgba(0,205,171,.1);color:var(--teal)">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><ellipse cx="12" cy="6" rx="8" ry="3"/><path d="M4 6v12c0 1.7 3.6 3 8 3s8-1.3 8-3V6"/></svg>
          </span>
        </div>
        <div class="v" data-testid="storage-used">{{ storageUsed }}</div>
        <div class="d">
          <template v-if="mount.mounted && mount.free_space">{{ mount.free_space }} remote free</template>
          <template v-else-if="backupLocation">{{ backupLocation }}</template>
          <template v-else>local storage</template>
        </div>
        <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
      </div>

      <!-- Last Backup -->
      <div class="dx-kpi">
        <div class="top">
          <span class="l">Last Backup</span>
          <span class="mk" style="background:rgba(0,205,171,.1);color:var(--teal)">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M5 12l5 5L20 7"/></svg>
          </span>
        </div>
        <div class="v" style="font-size:26px">
          <template v-if="schedule.last_run">
            {{ showTime(schedule.last_run, { seconds: false }) }}
          </template>
          <template v-else>—</template>
        </div>
        <div class="d">
          <template v-if="schedule.last_run">
            {{ schedule.last_status === 'success' ? 'OK' : 'With errors' }} &middot; {{ showDate(schedule.last_run) }}
          </template>
          <template v-else>Never run</template>
        </div>
        <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
      </div>

      <!-- Next Scheduled -->
      <div class="dx-kpi">
        <div class="top">
          <span class="l">Next Scheduled</span>
          <span class="mk" style="background:rgba(0,205,171,.1);color:var(--teal)">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/></svg>
          </span>
        </div>
        <div class="v" style="font-size:26px">
          <template v-if="schedule.enabled">
            {{ String(schedule.schedule_hour).padStart(2, '0') }}:{{ String(schedule.schedule_minute).padStart(2, '0') }}
          </template>
          <template v-else>—</template>
        </div>
        <div class="d">
          <template v-if="schedule.enabled">daily</template>
          <template v-else>disabled</template>
        </div>
        <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
      </div>
    </div>

    <!-- ===== AUTOMATIC BACKUPS PANEL ===== -->
    <div class="pnl">
      <div class="bk-head" style="cursor:pointer" @click="showAutoBackups = !showAutoBackups">
        <span class="bi">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/></svg>
        </span>
        <div class="bt">
          <b>Automatic Backups</b>
          <div class="bs">Schedule daily backups with retention policy</div>
        </div>
        <span class="tg" :class="{ on: schedule.enabled }" @click.stop="schedule.enabled = !schedule.enabled; saveSchedule()"></span>
        <svg class="bk-chev" :class="{ open: showAutoBackups }" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M6 9l6 6 6-6"/></svg>
      </div>
      <div v-show="showAutoBackups" class="pnl-b">
        <!-- Schedule time row -->
        <div class="sched">
          <span class="si">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/></svg>
          </span>
          <div class="sl">
            <b>Daily backup schedule</b>
            <template v-if="schedule.enabled">Runs automatically every day</template>
            <template v-else>Backups are currently disabled</template>
          </div>
          <div class="time">
            <input class="inp mono" type="number" min="0" max="23"
              :value="String(schedule.schedule_hour).padStart(2, '0')"
              @change="schedule.schedule_hour = Number($event.target.value)"
              @blur="saveSchedule" />
            <span class="cl">:</span>
            <input class="inp mono" type="number" min="0" max="59" step="15"
              :value="String(schedule.schedule_minute).padStart(2, '0')"
              @change="schedule.schedule_minute = Number($event.target.value)"
              @blur="saveSchedule" />
          </div>
        </div>

        <!-- Per-target rows -->
        <div class="targets">
          <!-- Database -->
          <div class="tgt" :class="{ off: !schedule.include_db }">
            <span class="ti">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><ellipse cx="12" cy="6" rx="8" ry="3"/><path d="M4 6v12c0 1.7 3.6 3 8 3s8-1.3 8-3V6M4 12c0 1.7 3.6 3 8 3s8-1.3 8-3"/></svg>
            </span>
            <div class="tm">
              <b>Database</b>
              <span>PostgreSQL dump &middot; {{ backups.length }} backup(s)</span>
            </div>
            <div class="tret">
              Keep
              <AppListbox :model-value="schedule.retention_db" :options="retentionListOptions"
                @update:model-value="schedule.retention_db = $event; saveSchedule()" style="width:120px" />
            </div>
            <span class="tlast" v-if="schedule.last_run">
              <span class="pdot" :class="{ bad: targetFailed('db') }"></span>
              {{ targetFailed('db') ? 'Failed' : 'OK' }}
              {{ showTime(schedule.last_run, { seconds: false }) }}
            </span>
            <span class="tg" :class="{ on: schedule.include_db }" @click="schedule.include_db = !schedule.include_db; saveSchedule()"></span>
          </div>

          <!-- DB backup scope (how much metrics history the DB dump keeps) -->
          <div class="sched" v-if="schedule.include_db">
            <span class="si">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M4 7h16M4 12h16M4 17h10"/></svg>
            </span>
            <div class="sl">
              <b>Database backup scope</b>
              {{ dbScopeDescription }}
            </div>
            <div class="time">
              <AppListbox :model-value="schedule.db_backup_scope" :options="dbScopeOptions"
                @update:model-value="schedule.db_backup_scope = $event; saveSchedule()" style="width:230px" />
            </div>
          </div>

          <!-- Configuration snapshot -->
          <div class="tgt" :class="{ off: !schedule.config_snapshot_minutes }">
            <span class="ti">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/></svg>
            </span>
            <div class="sl">
              <b>Configuration snapshot</b>
              {{ snapshotDescription }}
            </div>
            <div class="time">
              <AppListbox :model-value="schedule.config_snapshot_minutes" :options="snapshotIntervalOptions"
                @update:model-value="schedule.config_snapshot_minutes = $event; saveSchedule()" style="width:230px" />
            </div>
            <div class="tret" v-if="schedule.config_snapshot_minutes">
              Keep
              <AppListbox :model-value="schedule.config_retention_days" :options="snapshotRetentionOptions"
                @update:model-value="schedule.config_retention_days = $event; saveSchedule()" style="width:120px" />
            </div>
          </div>

          <!-- Gateway Config -->
          <div class="tgt" :class="{ off: !schedule.include_gateway }">
            <span class="ti">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M12 3l8 3v5c0 5-3.4 8-8 10-4.6-2-8-5-8-10V6z"/><path d="M9 12l2 2 4-4"/></svg>
            </span>
            <div class="tm">
              <b>Gateway Config</b>
              <span>NGINX, SSL, PKI, DNS, firewall &middot; {{ gatewayBackups.length }} backup(s)</span>
            </div>
            <div class="tret">
              Keep
              <AppListbox :model-value="schedule.retention_gateway" :options="retentionListOptions"
                @update:model-value="schedule.retention_gateway = $event; saveSchedule()" style="width:120px" />
            </div>
            <span class="tlast" v-if="schedule.last_run">
              <span class="pdot" :class="{ bad: targetFailed('gateway') }"></span>
              {{ targetFailed('gateway') ? 'Failed' : 'OK' }}
              {{ showTime(schedule.last_run, { seconds: false }) }}
            </span>
            <span class="tg" :class="{ on: schedule.include_gateway }" @click="schedule.include_gateway = !schedule.include_gateway; saveSchedule()"></span>
          </div>

          <!-- Agent Configs -->
          <div class="tgt" :class="{ off: !schedule.include_agents }">
            <span class="ti">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><rect x="4" y="4" width="16" height="7" rx="1.5"/><rect x="4" y="14" width="16" height="6" rx="1.5"/></svg>
            </span>
            <div class="tm">
              <b>Agent Configs</b>
              <span>WireGuard, IPSec, OpenVPN, iptables &middot; {{ agentBackups.length }} backup(s)</span>
            </div>
            <div class="tret">
              Keep
              <AppListbox :model-value="schedule.retention_agents" :options="retentionListOptions"
                @update:model-value="schedule.retention_agents = $event; saveSchedule()" style="width:120px" />
            </div>
            <span class="tlast" v-if="schedule.last_run">
              <span class="pdot" :class="{ bad: targetFailed('sites') }"></span>
              {{ targetFailed('sites') ? 'Failed' : 'OK' }}
              {{ showTime(schedule.last_run, { seconds: false }) }}
            </span>
            <span class="tg" :class="{ on: schedule.include_agents }" @click="schedule.include_agents = !schedule.include_agents; saveSchedule()"></span>
          </div>
        </div>

        <p v-if="schedule.last_error" style="font-size:12px;color:var(--warn-fg);margin-top:10px">{{ schedule.last_error }}</p>

        <div class="btnrow">
          <button class="btn btn-primary btn-sm" @click="saveSchedule" :disabled="savingSchedule">
            {{ savingSchedule ? 'Saving...' : 'Save Settings' }}
          </button>
          <button class="btn btn-ghost btn-sm" @click="runBackupNow" :disabled="runningNow">
            {{ runningNow ? 'Running...' : 'Run Backup Now' }}
          </button>
          <button class="btn btn-ghost btn-sm" @click="runRetentionNow" :disabled="cleaningUp">
            {{ cleaningUp ? 'Cleaning...' : 'Run Retention Cleanup' }}
          </button>
        </div>

        <!-- Inline operation banner (DB ops live here) -->
        <div v-if="runningOperation" class="op-banner" :class="runningOperation.status" style="margin-top:14px">
          <div v-if="runningOperation.status === 'running'" class="op-spin"></div>
          <svg v-else-if="runningOperation.status === 'completed'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:16px;height:16px;color:var(--ok-fg)"><path d="M5 12l5 5L20 7"/></svg>
          <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:16px;height:16px;color:var(--danger-fg)"><circle cx="12" cy="12" r="9"/><path d="M12 8v4M12 16h.01"/></svg>
          <span>{{ getOperationLabel(runningOperation) }}<template v-if="runningOperation.status === 'running'">...</template></span>
          <span v-if="runningOperation.message" style="color:var(--fg-4);margin-left:6px">{{ runningOperation.message }}</span>
          <span v-if="runningOperation.error" style="color:var(--danger-fg);margin-left:6px">{{ runningOperation.error }}</span>
          <button v-if="runningOperation.status !== 'running'" @click="dismissOperation" style="margin-left:auto;background:none;border:none;cursor:pointer;color:var(--fg-4)">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:14px;height:14px"><path d="M18 6L6 18M6 6l12 12"/></svg>
          </button>
        </div>
      </div>
    </div>

    <!-- ===== REMOTE BACKUP STORAGE PANEL ===== -->
    <div class="pnl">
      <div class="bk-head" style="cursor:pointer" @click="showRemoteStorage = !showRemoteStorage">
        <span class="bi">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M4 15a4 4 0 0 0 4 4h9a4 4 0 0 0 1-7.9A6 6 0 0 0 6 9a4 4 0 0 0-2 6z"/></svg>
        </span>
        <div class="bt">
          <b>Remote Backup Storage</b>
          <div class="bs">Mount SMB, NFS, or SFTP shares for off-site backups</div>
        </div>
        <span class="tg" :class="{ on: mount.enabled }" @click.stop="mount.enabled = !mount.enabled; saveMount()"></span>
        <svg class="bk-chev" :class="{ open: showRemoteStorage }" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M6 9l6 6 6-6"/></svg>
      </div>
      <div v-show="showRemoteStorage" class="pnl-b">

        <!-- Usage hero (shown when mounted) -->
        <div v-if="mount.mounted" class="rhero">
          <div class="rg" :style="`background:conic-gradient(var(--teal) 0% ${mount.used_percent || 0}%, var(--line-2) ${mount.used_percent || 0}% 100%)`">
            <div class="rc">
              <span class="p">{{ mount.used_percent || 0 }}%</span>
              <span class="t">used</span>
            </div>
          </div>
          <div class="rb2">
            <span class="st"><span class="pdot"></span> Mounted &amp; healthy</span>
            <div class="pb2">
              <span>{{ mountTypeLabel }}</span>
              <span class="ar">&middot;</span>
              <span>{{ mount.server }}</span>
              <span class="ar">&rarr;</span>
              <span>{{ mount.mount_point }}</span>
            </div>
            <div class="meta3">
              <div class="mi">
                <div class="k">Free</div>
                <div class="v teal">{{ mount.free_space || '—' }}</div>
              </div>
              <div class="mi">
                <div class="k">Used</div>
                <div class="v">{{ mount.used_space || '—' }}</div>
              </div>
              <div class="mi">
                <div class="k">Capacity</div>
                <div class="v">{{ mount.total_space || '—' }}</div>
              </div>
              <div class="mi">
                <div class="k">Mount point</div>
                <div class="v">{{ mount.mount_point }}</div>
              </div>
            </div>
          </div>
        </div>

        <!-- Error/status when not mounted but has error -->
        <div v-else-if="mount.status === 'error'" class="op-banner failed" style="margin-bottom:20px">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:16px;height:16px;color:var(--danger-fg)"><circle cx="12" cy="12" r="9"/><path d="M12 8v4M12 16h.01"/></svg>
          <span style="color:var(--danger-fg)">Mount error: {{ mount.last_error }}</span>
        </div>

        <!-- // Connection -->
        <div class="fsec">
          <div class="subh"><span class="sn">// Connection</span><span class="ln"></span></div>
          <div class="fgrid3">
            <div>
              <label class="fl">Protocol</label>
              <AppListbox v-model="mount.type" :options="mountTypes" />
            </div>
            <div>
              <label class="fl">Server</label>
              <input class="inp mono" v-model="mount.server" type="text" placeholder="192.168.1.100 or nas.local" />
            </div>
            <div>
              <label class="fl">{{ mount.type === 'nfs' ? 'Export Path' : 'Share Name' }}</label>
              <input class="inp mono" v-model="mount.share" type="text" :placeholder="mount.type === 'nfs' ? '/volume1/backups' : 'backups'" />
            </div>
          </div>
          <div v-if="mount.type === 'smb' || mount.type === 'sftp'" class="fgrid2">
            <div>
              <label class="fl">Username</label>
              <input class="inp mono" v-model="mount.username" type="text" placeholder="backup-user" />
            </div>
            <div v-if="mount.type === 'smb'">
              <label class="fl">Password</label>
              <input class="inp" v-model="mount.password" :type="showMountPassword ? 'text' : 'password'"
                :placeholder="mount.has_password ? '(encrypted, enter new to change)' : 'Enter password'" />
            </div>
            <div v-if="mount.type === 'sftp'" style="grid-column:1/-1">
              <label class="fl">SSH Private Key</label>
              <textarea class="inp" v-model="mount.ssh_key" rows="4"
                :placeholder="mount.has_ssh_key ? '(encrypted, paste new to change)' : 'Paste SSH private key (PEM format)'"
                style="font-family:var(--mono);font-size:12px;resize:vertical"></textarea>
            </div>
          </div>
        </div>

        <!-- // Mount & Destination -->
        <div class="fsec">
          <div class="subh"><span class="sn">// Mount &amp; Destination</span><span class="ln"></span></div>
          <div class="fgrid2" style="margin-top:0">
            <div>
              <label class="fl">Local Mount Point</label>
              <input class="inp mono" v-model="mount.mount_point" type="text" placeholder="/mnt/privycs-backup" />
            </div>
            <div>
              <label class="fl">Mount Options <span class="opt">(optional)</span></label>
              <input class="inp mono" v-model="mount.options" type="text" placeholder="vers=3.0,sec=ntlmssp" />
            </div>
          </div>
          <div class="destrow">
            <div class="dm">
              <b>New backups destination</b>
              <span>Where new scheduled DB &amp; gateway backups are stored</span>
            </div>
            <AppListbox :model-value="backupDestination" :options="destinationOptions"
              @update:model-value="setBackupDestination($event)" style="width:130px" />
          </div>
        </div>

        <!-- Feedback message -->
        <p v-if="mountMessage" style="font-size:12.5px;margin-bottom:12px"
          :style="mountMessageSuccess ? 'color:var(--ok-fg)' : 'color:var(--danger-fg)'">
          {{ mountMessage }}
        </p>

        <!-- Button bar -->
        <div class="btnbar">
          <div class="grp">
            <button class="btn btn-primary btn-sm" @click="saveMount" :disabled="savingMount">
              {{ savingMount ? 'Saving...' : 'Save Settings' }}
            </button>
            <button class="btn btn-ghost btn-sm" @click="testMount" :disabled="testingMount || !mount.server">
              {{ testingMount ? 'Testing...' : 'Test Connection' }}
            </button>
          </div>
          <span class="spacer"></span>
          <div class="grp">
            <button v-if="mount.mounted" class="btn btn-ghost btn-sm" @click="migrateBackups('copy')" :disabled="migratingBackups">
              {{ migratingBackups ? 'Copying...' : 'Copy to Remote' }}
            </button>
            <button v-if="mount.mounted" class="btn btn-ghost btn-sm" @click="migrateBackups('move')" :disabled="migratingBackups"
              style="color:var(--warn-fg);border-color:rgba(245,158,11,.32)">
              {{ migratingBackups ? 'Moving...' : 'Move to Remote' }}
            </button>
            <button v-if="!mount.mounted" class="btn btn-ghost btn-sm" @click="doMount" :disabled="mountingStorage || !mount.server"
              style="color:var(--ok-fg);border-color:rgba(34,197,94,.3)">
              {{ mountingStorage ? 'Mounting...' : 'Mount' }}
            </button>
            <button v-if="mount.mounted" class="btn btn-ghost btn-sm" @click="doUnmount" :disabled="mountingStorage"
              style="color:var(--danger-fg);border-color:rgba(238,66,61,.3)">
              {{ mountingStorage ? 'Unmounting...' : 'Unmount' }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- ===== DATABASE BACKUPS TABLE ===== -->
    <div class="pnl">
      <div class="pnl-h">
        <div>
          <h3>Database Backups</h3>
          <div class="sub">
            Create, download, and restore database backups
            <template v-if="backupLocation">&middot; {{ backupLocation }}</template>
          </div>
        </div>
        <div style="display:flex;gap:10px">
          <button class="btn btn-ghost btn-sm" @click="refreshBackups" :disabled="loading">
            <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2.2" style="vertical-align:-1px;margin-right:4px" :class="{ 'animate-spin': loading }"><path d="M3 12a9 9 0 0 1 15-6.7L21 8M21 3v5h-5"/></svg>
            Refresh
          </button>
          <button class="btn btn-primary btn-sm" @click="createBackup" :disabled="creatingBackup">
            <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.2" style="vertical-align:-2px;margin-right:3px"><path d="M12 5v14M5 12h14"/></svg>
            {{ creatingBackup ? 'Creating...' : 'Create Backup' }}
          </button>
        </div>
      </div>

      <!-- DB operation banner -->
      <div v-if="runningOperation && !originalMessage(runningOperation.message).includes('Sending')" class="op-banner" :class="runningOperation.status"
        style="margin:0 22px 14px">
        <div v-if="runningOperation.status === 'running'" class="op-spin"></div>
        <svg v-else-if="runningOperation.status === 'completed'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:15px;height:15px;color:var(--ok-fg)"><path d="M5 12l5 5L20 7"/></svg>
        <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:15px;height:15px;color:var(--danger-fg)"><circle cx="12" cy="12" r="9"/><path d="M12 8v4M12 16h.01"/></svg>
        <span>{{ getOperationLabel(runningOperation) }}<template v-if="runningOperation.status === 'running'">...</template></span>
        <span v-if="runningOperation.error" style="color:var(--danger-fg);margin-left:6px">{{ runningOperation.error }}</span>
        <button v-if="runningOperation.status !== 'running'" @click="dismissOperation" style="margin-left:auto;background:none;border:none;cursor:pointer;color:var(--fg-4)">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:13px;height:13px"><path d="M18 6L6 18M6 6l12 12"/></svg>
        </button>
      </div>

      <!-- Loading state -->
      <div v-if="loading && !backups.length" style="display:flex;align-items:center;justify-content:center;padding:40px">
        <div class="op-spin" style="width:28px;height:28px;border-width:3px"></div>
      </div>

      <!-- Empty state -->
      <div v-else-if="!loading && !backups.length" style="text-align:center;padding:40px 22px;color:var(--fg-4)">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" style="width:40px;height:40px;margin:0 auto 10px;display:block"><path d="M21 8v11a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V8M2 4h20v4H2z"/></svg>
        <p style="font-size:14px;font-weight:600;margin-bottom:4px">No database backups</p>
        <p style="font-size:12.5px">Create your first backup to get started</p>
      </div>

      <!-- Table -->
      <div v-else class="overflow-x-auto"><table class="atbl">
        <thead>
          <tr>
            <th>Name</th>
            <th>Size</th>
            <th>Storage</th>
            <th>Created</th>
            <th style="text-align:right">Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="backup in paginatedDbBackups" :key="backup.name">
            <td>
              <span class="bkname">
                <span class="fi">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M14 3v5h5M14 3H6a1 1 0 0 0-1 1v16a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1V8z"/></svg>
                </span>
                {{ backup.name }}
              </span>
              <span style="display:block;font-size:11px;color:var(--fg-4);margin-top:2px;margin-left:26px">{{ backupScopeLabel(backup.name) }}</span>
            </td>
            <td class="dbsize">{{ backup.size_human }}</td>
            <td>
              <span class="stcol">
                <span v-if="backup.location === 'remote'" class="remote">Remote</span>
                <span v-else class="on-agent">On-Agent</span>
              </span>
            </td>
            <td class="range">{{ formatDate(backup.created_at) }}</td>
            <td>
              <div class="dbact">
                <AppTooltip text="Download">
                  <button @click="downloadBackup(backup.name)" :disabled="downloadingFiles[backup.name]" title="Download">
                    <div v-if="downloadingFiles[backup.name]" class="op-spin" style="width:13px;height:13px;border-width:2px"></div>
                    <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M12 4v12M7 11l5 5 5-5M5 20h14"/></svg>
                  </button>
                </AppTooltip>
                <AppTooltip text="Restore database from this backup">
                  <button @click="confirmRestore(backup.name)" title="Restore">
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M3 12a9 9 0 0 1 15-6.7L21 8M21 3v5h-5"/></svg>
                  </button>
                </AppTooltip>
                <AppTooltip text="Delete this backup">
                  <button @click="confirmDelete(backup.name)" title="Delete" style="color:var(--danger-fg)">
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M5 7h14M9 7V5h6v2M7 7l1 13h8l1-13"/></svg>
                  </button>
                </AppTooltip>
              </div>
            </td>
          </tr>
        </tbody>
      </table></div>

      <!-- Pager -->
      <div v-if="sortedDbBackups.length" class="pager">
        <span>Showing {{ (dbPage - 1) * dbPerPage + 1 }} to {{ Math.min(dbPage * dbPerPage, sortedDbBackups.length) }} of {{ sortedDbBackups.length }} item(s)</span>
        <div v-if="dbTotalPages > 1" class="pg">
          <span v-for="p in dbTotalPages" :key="p" class="pb" :class="{ on: p === dbPage }" @click="dbPage = p">{{ p }}</span>
        </div>
      </div>

      <!-- Restore from file upload -->
      <div style="border-top:1px solid var(--line);padding:14px 22px;display:flex;align-items:center;justify-content:space-between">
        <div>
          <p style="font-size:13px;font-weight:600">Restore from file</p>
          <p style="font-size:11.5px;color:var(--fg-4);margin-top:2px">Upload a .sql or .sql.gz backup file to restore</p>
        </div>
        <label class="btn btn-ghost btn-sm" style="cursor:pointer">
          <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2.2" style="vertical-align:-1px;margin-right:4px"><path d="M12 20V8M7 13l5-5 5 5M5 20h14"/></svg>
          Upload &amp; Restore
          <input type="file" accept=".sql,.sql.gz" class="hidden" @change="handleFileUpload" />
        </label>
      </div>
    </div>

    <!-- ===== GATEWAY CONFIG BACKUPS TABLE ===== -->
    <div class="pnl">
      <div class="pnl-h">
        <div>
          <h3>Gateway Config Backups</h3>
          <div class="sub">NGINX, SSL certs, PKI keys, DNS, firewall &amp; security configs</div>
        </div>
        <div style="display:flex;gap:10px">
          <button class="btn btn-ghost btn-sm" @click="refreshGatewayBackups" :disabled="gatewayLoading">
            <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2.2" style="vertical-align:-1px;margin-right:4px" :class="{ 'animate-spin': gatewayLoading }"><path d="M3 12a9 9 0 0 1 15-6.7L21 8M21 3v5h-5"/></svg>
            Refresh
          </button>
          <button class="btn btn-primary btn-sm" @click="createGatewayBackup" :disabled="creatingGatewayBackup">
            <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.2" style="vertical-align:-2px;margin-right:3px"><path d="M12 3l8 3v5c0 5-3.4 8-8 10-4.6-2-8-5-8-10V6z"/></svg>
            {{ creatingGatewayBackup ? 'Creating...' : 'Create Gateway Backup' }}
          </button>
        </div>
      </div>

      <!-- Gateway operation banner -->
      <div v-if="gatewayRunningOperation" class="op-banner" :class="gatewayRunningOperation.status" style="margin:0 22px 14px">
        <div v-if="gatewayRunningOperation.status === 'running'" class="op-spin"></div>
        <svg v-else-if="gatewayRunningOperation.status === 'completed'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:15px;height:15px;color:var(--ok-fg)"><path d="M5 12l5 5L20 7"/></svg>
        <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:15px;height:15px;color:var(--danger-fg)"><circle cx="12" cy="12" r="9"/><path d="M12 8v4M12 16h.01"/></svg>
        <span>{{ getOperationLabel(gatewayRunningOperation) }}<template v-if="gatewayRunningOperation.status === 'running'">...</template></span>
        <span v-if="gatewayRunningOperation.message" style="color:var(--fg-4);margin-left:6px">{{ gatewayRunningOperation.message }}</span>
        <span v-if="gatewayRunningOperation.error" style="color:var(--danger-fg);margin-left:6px">{{ gatewayRunningOperation.error }}</span>
        <button v-if="gatewayRunningOperation.status !== 'running'" @click="dismissGatewayOperation" style="margin-left:auto;background:none;border:none;cursor:pointer;color:var(--fg-4)">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:13px;height:13px"><path d="M18 6L6 18M6 6l12 12"/></svg>
        </button>
      </div>

      <!-- Loading -->
      <div v-if="gatewayLoading && !gatewayBackups.length" style="display:flex;align-items:center;justify-content:center;padding:40px">
        <div class="op-spin" style="width:28px;height:28px;border-width:3px"></div>
      </div>

      <!-- Empty -->
      <div v-else-if="!gatewayLoading && !gatewayBackups.length" style="text-align:center;padding:40px 22px;color:var(--fg-4)">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" style="width:40px;height:40px;margin:0 auto 10px;display:block"><path d="M12 3l8 3v5c0 5-3.4 8-8 10-4.6-2-8-5-8-10V6z"/></svg>
        <p style="font-size:14px;font-weight:600;margin-bottom:4px">No gateway config backups</p>
        <p style="font-size:12.5px">Create your first gateway backup to protect server configurations</p>
      </div>

      <!-- Table -->
      <div v-else class="overflow-x-auto"><table class="atbl">
        <thead>
          <tr>
            <th>Name</th>
            <th>Size</th>
            <th>Storage</th>
            <th>Created</th>
            <th style="text-align:right">Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="backup in paginatedGwBackups" :key="backup.name">
            <td>
              <span class="bkname">
                <span class="fi">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M12 3l8 3v5c0 5-3.4 8-8 10-4.6-2-8-5-8-10V6z"/><path d="M9 12l2 2 4-4"/></svg>
                </span>
                {{ backup.name }}
              </span>
            </td>
            <td class="dbsize">{{ backup.size_human }}</td>
            <td>
              <span class="stcol">
                <span v-if="backup.location === 'remote'" class="remote">Remote</span>
                <span v-else class="on-agent">On-Agent</span>
              </span>
            </td>
            <td class="range">{{ formatDate(backup.created_at) }}</td>
            <td>
              <div class="dbact">
                <AppTooltip text="Download">
                  <button @click="downloadGatewayBackup(backup.name)" :disabled="downloadingFiles[backup.name]" title="Download">
                    <div v-if="downloadingFiles[backup.name]" class="op-spin" style="width:13px;height:13px;border-width:2px"></div>
                    <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M12 4v12M7 11l5 5 5-5M5 20h14"/></svg>
                  </button>
                </AppTooltip>
                <AppTooltip text="Delete this backup">
                  <button @click="confirmGatewayDelete(backup.name)" title="Delete" style="color:var(--danger-fg)">
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M5 7h14M9 7V5h6v2M7 7l1 13h8l1-13"/></svg>
                  </button>
                </AppTooltip>
              </div>
            </td>
          </tr>
        </tbody>
      </table></div>

      <div v-if="sortedGwBackups.length" class="pager">
        <span>Showing {{ (gwPage - 1) * gwPerPage + 1 }} to {{ Math.min(gwPage * gwPerPage, sortedGwBackups.length) }} of {{ sortedGwBackups.length }} item(s)</span>
        <div v-if="gwTotalPages > 1" class="pg">
          <span v-for="p in gwTotalPages" :key="p" class="pb" :class="{ on: p === gwPage }" @click="gwPage = p">{{ p }}</span>
        </div>
      </div>
    </div>

    <!-- ===== AGENT CONFIG BACKUPS TABLE ===== -->
    <div class="pnl" style="margin:0">
      <div class="pnl-h">
        <div>
          <h3>Agent Config Backups</h3>
          <div class="sub">WireGuard, IPSec/StrongSwan, OpenVPN, iptables, sysctl, DNS &amp; runtime state</div>
        </div>
        <div style="display:flex;gap:10px">
          <button class="btn btn-ghost btn-sm" @click="refreshAgentBackups" :disabled="agentLoading">
            <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2.2" style="vertical-align:-1px;margin-right:4px" :class="{ 'animate-spin': agentLoading }"><path d="M3 12a9 9 0 0 1 15-6.7L21 8M21 3v5h-5"/></svg>
            Refresh
          </button>
          <button class="btn btn-primary btn-sm" @click="createAgentBackup" :disabled="creatingAgentBackup">
            <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2" style="vertical-align:-2px;margin-right:3px"><rect x="4" y="4" width="16" height="7" rx="1.5"/><rect x="4" y="14" width="16" height="6" rx="1.5"/></svg>
            {{ creatingAgentBackup ? 'Creating...' : 'Create Agent Backup' }}
          </button>
        </div>
      </div>

      <!-- Agent operation banner -->
      <div v-if="agentRunningOperation" class="op-banner" :class="agentRunningOperation.status" style="margin:0 22px 14px">
        <div v-if="agentRunningOperation.status === 'running'" class="op-spin"></div>
        <svg v-else-if="agentRunningOperation.status === 'completed'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:15px;height:15px;color:var(--ok-fg)"><path d="M5 12l5 5L20 7"/></svg>
        <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:15px;height:15px;color:var(--danger-fg)"><circle cx="12" cy="12" r="9"/><path d="M12 8v4M12 16h.01"/></svg>
        <span>{{ getOperationLabel(agentRunningOperation) }}<template v-if="agentRunningOperation.status === 'running'">...</template></span>
        <span v-if="agentRunningOperation.message" style="color:var(--fg-4);margin-left:6px">{{ agentRunningOperation.message }}</span>
        <span v-if="agentRunningOperation.error" style="color:var(--danger-fg);margin-left:6px">{{ agentRunningOperation.error }}</span>
        <button v-if="agentRunningOperation.status !== 'running'" @click="dismissAgentOperation" style="margin-left:auto;background:none;border:none;cursor:pointer;color:var(--fg-4)">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:13px;height:13px"><path d="M18 6L6 18M6 6l12 12"/></svg>
        </button>
      </div>

      <!-- Loading -->
      <div v-if="agentLoading && !agentBackups.length" style="display:flex;align-items:center;justify-content:center;padding:40px">
        <div class="op-spin" style="width:28px;height:28px;border-width:3px"></div>
      </div>

      <!-- Empty -->
      <div v-else-if="!agentLoading && !agentBackups.length" style="text-align:center;padding:40px 22px;color:var(--fg-4)">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" style="width:40px;height:40px;margin:0 auto 10px;display:block"><rect x="4" y="4" width="16" height="7" rx="1.5"/><rect x="4" y="14" width="16" height="6" rx="1.5"/></svg>
        <p style="font-size:14px;font-weight:600;margin-bottom:4px">No agent config backups</p>
        <p style="font-size:12.5px">Create your first agent backup to protect VPN configurations</p>
      </div>

      <!-- Table -->
      <div v-else class="overflow-x-auto"><table class="atbl">
        <thead>
          <tr>
            <th>Name</th>
            <th>Agent</th>
            <th>Size</th>
            <th>Storage</th>
            <th>Created</th>
            <th style="text-align:right">Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="backup in paginatedAgBackups" :key="backup.name">
            <td>
              <span class="bkname">
                <span class="fi">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><rect x="4" y="4" width="16" height="7" rx="1.5"/><rect x="4" y="14" width="16" height="6" rx="1.5"/></svg>
                </span>
                {{ backup.name }}
              </span>
            </td>
            <td>
              <span class="agtag">{{ backup.agent_id || 'unknown' }}</span>
            </td>
            <td class="dbsize">{{ backup.size_human }}</td>
            <td>
              <span class="stcol">
                <span class="on-agent">On Agent</span>
                <span v-if="remoteAgentBackups[backup.name]" class="remote">Remote</span>
              </span>
            </td>
            <td class="range">{{ formatDate(backup.created_at) }}</td>
            <td>
              <div class="dbact">
                <AppTooltip text="Download from agent">
                  <button @click="downloadAgentBackup(backup.name, backup.agent_id)" :disabled="downloadingFiles[backup.name]" title="Download">
                    <div v-if="downloadingFiles[backup.name]" class="op-spin" style="width:13px;height:13px;border-width:2px"></div>
                    <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M12 4v12M7 11l5 5 5-5M5 20h14"/></svg>
                  </button>
                </AppTooltip>
                <AppTooltip text="Restore config on agent">
                  <button @click="confirmAgentRestore(backup.name, backup.agent_id)" title="Restore">
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M3 12a9 9 0 0 1 15-6.7L21 8M21 3v5h-5"/></svg>
                  </button>
                </AppTooltip>
                <AppTooltip text="Delete from agent">
                  <button @click="confirmAgentDelete(backup.name, backup.agent_id)" title="Delete" style="color:var(--danger-fg)">
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M5 7h14M9 7V5h6v2M7 7l1 13h8l1-13"/></svg>
                  </button>
                </AppTooltip>
              </div>
            </td>
          </tr>
        </tbody>
      </table></div>

      <div v-if="sortedAgBackups.length" class="pager">
        <span>Showing {{ (agPage - 1) * agPerPage + 1 }} to {{ Math.min(agPage * agPerPage, sortedAgBackups.length) }} of {{ sortedAgBackups.length }} item(s)</span>
        <div v-if="agTotalPages > 1" class="pg">
          <span v-for="p in agTotalPages" :key="p" class="pb" :class="{ on: p === agPage }" @click="agPage = p">{{ p }}</span>
        </div>
      </div>
    </div>

    <!-- ===== CONFIRMATION MODAL (shared .dlg design system) ===== -->
    <TransitionRoot as="template" :show="confirmModal.show">
      <Dialog as="div" class="relative z-50" @close="confirmModal.show = false">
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
                    <TrashIcon v-if="confirmModal.destructive" aria-hidden="true" />
                    <ArrowUturnLeftIcon v-else-if="confirmModal.restore" aria-hidden="true" />
                    <ExclamationCircleIcon v-else aria-hidden="true" />
                  </span>
                  <div>
                    <span class="k">
                      <span class="br">[</span>
                      <template v-if="confirmModal.destructive">DELETE BACKUP</template>
                      <template v-else-if="confirmModal.restore">RESTORE</template>
                      <template v-else>CONFIRM</template>
                      <span class="br">]</span>
                    </span>
                    <DialogTitle as="h3">{{ confirmModal.title }}</DialogTitle>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="confirmModal.show = false">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>

                <div class="dlg-body">
                  <p class="fhint" style="margin-top:0;font-size:13px;color:var(--fg-2)">{{ confirmModal.message }}</p>
                </div>

                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button type="button" class="btn btn-ghost" @click="confirmModal.show = false">Cancel</button>
                    <button
                      type="button"
                      :class="confirmModal.destructive ? 'btn btn-danger' : 'btn btn-primary'"
                      @click="confirmModal.action(); confirmModal.show = false"
                    >{{ confirmModal.confirmText }}</button>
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
import { originalMessage, serverText, tr } from '@/i18n'
import { showDate, showDateTime, showTime } from '@/utils/dateTime'
import { ref, reactive, computed, onMounted, onUnmounted } from 'vue'
import { apiRequest } from '@/config/api'
import { formatBytes } from '@/services/analyticsApi'
import {
  ArrowPathIcon,
  PlusIcon,
  ArrowDownTrayIcon,
  ArrowUpTrayIcon,
  ArrowUturnLeftIcon,
  TrashIcon,
  ArchiveBoxIcon,
  DocumentIcon,
  CheckCircleIcon,
  ExclamationCircleIcon,
  ServerStackIcon,
  ShieldCheckIcon,
  XMarkIcon,
  ClockIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ChevronUpDownIcon,
  CloudArrowUpIcon,
} from '@heroicons/vue/24/outline'
import { Menu, MenuButton, MenuItem, MenuItems, TransitionRoot, Dialog, DialogPanel, DialogTitle, TransitionChild } from '@headlessui/vue'
import { useToast } from '@/composables/useToast'
import { apiErrorText } from '@/utils/apiErrorText'
import AppListbox from '@/components/ui/AppListbox.vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const { showToast } = useToast()

// v0.9.0.16: hour options 0-23 for backup schedule.
const hourOptions = Array.from({ length: 24 }, (_, i) => ({
  value: i,
  label: String(i).padStart(2, '0'),
}))

// ===== AUTO-BACKUP SCHEDULE STATE =====
const retentionOptions = [1, 3, 7, 14, 30, 60, 90, 180, 365]
const retentionListOptions = retentionOptions.map(d => ({ value: String(d), label: tr('{0} days', [d]) }))

const schedule = reactive({
  enabled: false, schedule_hour: 3, schedule_minute: 0,
  retention_db: '30', retention_gateway: '30', retention_agents: '30',
  include_db: true, include_gateway: true, include_agents: true,
  db_backup_scope: 'full',
  config_snapshot_minutes: 0,
  config_retention_days: 7,
  last_run: null, last_status: null, last_error: null,
})

// Database backup scope options + their exact operator-facing explanations.
const dbScopeOptions = [
  { value: 'full', label: tr('Full — all history') },
  { value: 'last_1y', label: tr('Metrics: last 12 months') },
  { value: 'last_1m', label: tr('Metrics: last 1 month') },
  { value: 'last_1w', label: tr('Metrics: last 1 week') },
  { value: 'standard', label: tr('Standard — no metrics') },
  { value: 'config', label: tr('Configuration only') },
]
const dbScopeDescriptions = {
  full: tr('Complete database — every table with its full history, including all traffic metrics and agent logs. Largest and slowest to create and restore. Use only if you need complete historical analytics inside the backup itself.'),
  last_1y: tr('Everything, but traffic metrics and agent logs are trimmed to the most recent 12 months. Config, keys, users, certificates, VPN definitions and all security/audit data are always kept in full. Older telemetry is dropped (it stays in the live database until retention removes it).'),
  last_1m: tr('Same as above, keeping only the last 30 days of traffic metrics and agent logs. A good balance for routine backups.'),
  last_1w: tr('Same as above, keeping only the last 7 days of traffic metrics and agent logs. Small and fast.'),
  standard: tr('Config, keys, users, certificates, VPN definitions and all security/audit data — no traffic-metric history and no agent logs at all. Smallest and fastest backup, restores in minutes. Metrics and logs regenerate from the agents after a restore, so they are not needed for disaster recovery.'),
  config: tr('Configuration and the audit trail only — peers, interfaces, keys, users, routing, certificates. No metrics, no alerts, no agent logs, no history of any kind. Measured here at 39 MB in under 4 seconds, against 4.76 GB and 11 minutes for a full backup. Chosen for the nightly backup it means alerts and metric history are NOT backed up at all; it is meant for the snapshot interval below, alongside a fuller nightly backup.'),
}
const dbScopeDescription = computed(() => dbScopeDescriptions[schedule.db_backup_scope] || dbScopeDescriptions.full)

// Configuration snapshot: a small, frequent dump that runs on its own clock,
// independent of the nightly backup above. It carries configuration and the audit
// trail only, so the recovery point for everything that costs real work to rebuild
// drops from a day to the interval chosen here. It does NOT replace the nightly
// backup: metrics, alerts and history are only in that one.
const snapshotIntervalOptions = [
  { value: 0, label: tr('Off') },
  { value: 15, label: tr('Every 15 minutes') },
  { value: 30, label: tr('Every 30 minutes') },
  { value: 60, label: tr('Hourly') },
  { value: 360, label: tr('Every 6 hours') },
]
const snapshotRetentionOptions = [
  { value: 1, label: tr('1 day') },
  { value: 3, label: tr('3 days') },
  { value: 7, label: tr('7 days') },
  { value: 14, label: tr('14 days') },
]
const snapshotDescription = computed(() => {
  if (!schedule.config_snapshot_minutes) {
    return tr('Off. The most recent configuration you can restore is the last nightly backup, so a change made after it is lost with the database.')
  }
  const opt = snapshotIntervalOptions.find(o => o.value === schedule.config_snapshot_minutes)
  return tr('Configuration and audit trail only, written {0} — roughly 39 MB in under 4 seconds. Kept separately from the nightly backup and pruned on its own schedule.', [opt ? opt.label.charAt(0).toLowerCase() + opt.label.slice(1) : ''])
})

// Parse the scope out of a backup filename: privycs_backup_<YYYYMMDD>_<HHMMSS>_<scope>.sql.gz
// (scope may itself contain an underscore, e.g. last_1w). Legacy files without a
// scope suffix read as "full".
const dbScopeLabels = {
  full: tr('Full — all metrics'),
  standard: tr('Standard — no metrics'),
  last_1w: tr('Metrics: last week'),
  last_1m: tr('Metrics: last month'),
  last_1y: tr('Metrics: last 12 months'),
  config: tr('Configuration only'),
}
function backupScopeLabel(name) {
  if (String(name || '').startsWith('privycs_config_')) return tr('Configuration snapshot')
  const base = String(name || '').replace(/\.sql\.gz$/, '')
  const parts = base.split('_')
  const scope = parts.slice(4).join('_') || 'full'
  return dbScopeLabels[scope] || scope
}

// The nightly run reports its errors as one text: "DB: ...; Gateway: ...;
// <site>: ...". Each row shows its own result.
function targetFailed(target) {
  if (schedule.last_status === 'success' || !schedule.last_error) return false
  const errors = schedule.last_error.split('; ')
  if (target === 'db') return errors.some(e => e.startsWith('DB: '))
  if (target === 'gateway') return errors.some(e => e.startsWith('Gateway: '))
  return errors.some(e => !/^(DB|Gateway): |^Remote storage /.test(e))
}

const runningNow = ref(false)
const cleaningUp = ref(false)
const savingSchedule = ref(false)

const localLocation = ref('')
let runTimer = null

async function loadSchedule() {
  try {
    const { config } = await apiRequest('/api/v1/backup/schedule')
    if (!config) return
    const { running, local_location, ...values } = config
    Object.assign(schedule, values)
    localLocation.value = local_location || ''
    backupDestination.value = (config.location && config.location !== localLocation.value) ? 'remote' : 'local'
    if (running) waitForRun()
  } catch (error) {
    showToast(tr('Failed to load the backup settings: {0}', [apiErrorText(error)]), 'error')
  }
}

async function saveSchedule() {
  savingSchedule.value = true
  try {
    await apiRequest('/api/v1/backup/schedule', { method: 'PUT', data: schedule })
  } catch (error) {
    showToast(tr('Backup settings not saved: {0}', [apiErrorText(error)]), 'error')
  } finally { savingSchedule.value = false }
}

async function runBackupNow() {
  runningNow.value = true
  try {
    await apiRequest('/api/v1/backup/schedule/run-now', { method: 'POST' })
    waitForRun()
  } catch (error) {
    runningNow.value = false
    showToast(tr('Backup not started: {0}', [apiErrorText(error)]), 'error')
  }
}

// waitForRun follows a run until it ends. It reads the result only: the form
// may hold changes that are not saved yet.
function waitForRun() {
  runningNow.value = true
  if (runTimer) return
  runTimer = setInterval(async () => {
    let config
    try {
      config = (await apiRequest('/api/v1/backup/schedule')).config
    } catch { return } // the next attempt follows
    if (!config || config.running || !runTimer) return
    clearInterval(runTimer)
    runTimer = null
    runningNow.value = false
    schedule.last_run = config.last_run
    schedule.last_status = config.last_status
    schedule.last_error = config.last_error
    if (config.last_status === 'success') showToast(tr('Backup completed'), 'success')
    else showToast(tr('Backup completed with errors: {0}', [config.last_error]), 'warning')
    refreshBackups()
    refreshGatewayBackups()
    refreshAgentBackups()
  }, 5000)
}

async function runRetentionNow() {
  cleaningUp.value = true
  try {
    await apiRequest('/api/v1/backup/schedule/retention-now', { method: 'POST' })
    setTimeout(() => {
      refreshBackups()
      refreshGatewayBackups()
      refreshAgentBackups()
      cleaningUp.value = false
    }, 3000)
  } catch (error) {
    cleaningUp.value = false
    showToast(tr('Cleanup not started: {0}', [apiErrorText(error)]), 'error')
  }
}

function formatBackupTime(t) {
  if (!t) return tr('Never')
  const d = new Date(t)
  return showDateTime(d)
}

// ===== TABLE SORT & PAGINATION =====
const dbSort = reactive({ col: 'created_at', dir: 'desc' })
const gwSort = reactive({ col: 'created_at', dir: 'desc' })
const agSort = reactive({ col: 'created_at', dir: 'desc' })
const dbPage = ref(1)
const gwPage = ref(1)
const agPage = ref(1)
const dbPerPage = 20
const gwPerPage = 20
const agPerPage = 20

function toggleSort(table, col) {
  const s = table === 'db' ? dbSort : table === 'gw' ? gwSort : agSort
  const page = table === 'db' ? dbPage : table === 'gw' ? gwPage : agPage
  if (s.col === col) {
    if (s.dir === 'asc') s.dir = 'desc'
    else if (s.dir === 'desc') { s.col = null; s.dir = null }
  } else {
    s.col = col; s.dir = 'asc'
  }
  page.value = 1
}

function sortItems(items, sort) {
  if (!sort.col) return [...items]
  return [...items].sort((a, b) => {
    let va = a[sort.col], vb = b[sort.col]
    if (sort.col === 'created_at') {
      va = new Date(va || 0).getTime(); vb = new Date(vb || 0).getTime()
    } else if (sort.col === 'size') {
      va = va || 0; vb = vb || 0
    } else {
      va = String(va || '').toLowerCase(); vb = String(vb || '').toLowerCase()
    }
    if (va < vb) return sort.dir === 'asc' ? -1 : 1
    if (va > vb) return sort.dir === 'asc' ? 1 : -1
    return 0
  })
}

const sortedDbBackups = computed(() => sortItems(backups.value, dbSort))
const sortedGwBackups = computed(() => sortItems(gatewayBackups.value, gwSort))
const sortedAgBackups = computed(() => sortItems(agentBackups.value, agSort))

const dbTotalPages = computed(() => Math.ceil(sortedDbBackups.value.length / dbPerPage))
const gwTotalPages = computed(() => Math.ceil(sortedGwBackups.value.length / gwPerPage))
const agTotalPages = computed(() => Math.ceil(sortedAgBackups.value.length / agPerPage))

const paginatedDbBackups = computed(() => sortedDbBackups.value.slice((dbPage.value - 1) * dbPerPage, dbPage.value * dbPerPage))
const paginatedGwBackups = computed(() => sortedGwBackups.value.slice((gwPage.value - 1) * gwPerPage, gwPage.value * gwPerPage))
const paginatedAgBackups = computed(() => sortedAgBackups.value.slice((agPage.value - 1) * agPerPage, agPage.value * agPerPage))

// ===== REMOTE MOUNT STATE =====
const mountTypes = [
  { value: 'smb', label: tr('SMB/CIFS') },
  { value: 'nfs', label: tr('NFS') },
  { value: 'sftp', label: tr('SFTP (sshfs)') },
]

const mount = reactive({
  enabled: false, type: 'smb', server: '', share: '',
  username: '', password: '', ssh_key: '',
  mount_point: '/mnt/privycs-backup', options: '',
  status: null, last_error: null, free_space: null,
  total_space: null, used_space: null, used_percent: 0,
  has_password: false, has_ssh_key: false, mounted: false,
})

const savingMount = ref(false)
const testingMount = ref(false)
const mountingStorage = ref(false)
const migratingBackups = ref(false)
const remoteAgentBackups = reactive({})
const backupDestination = ref('remote') // 'local' or 'remote'
const destinationOptions = [{ value: 'remote', label: tr('Remote') }, { value: 'local', label: tr('Local') }]
const showMountPassword = ref(false)
const mountMessage = ref('')
const mountMessageSuccess = ref(false)

// Collapsible config panels (collapsed by default)
const showAutoBackups = ref(false)
const showRemoteStorage = ref(false)

const mountTypeLabel = computed(() =>
  mountTypes.find(t => t.value === mount.type)?.label || tr('Select Protocol')
)

async function loadMount() {
  try {
    const data = await apiRequest('/api/v1/backup/mount')
    if (data.config) {
      mount.enabled = data.config.enabled || false
      mount.type = data.config.type || 'smb'
      mount.server = data.config.server || ''
      mount.share = data.config.share || ''
      mount.username = data.config.username || ''
      mount.options = data.config.options || ''
      mount.mount_point = data.config.mount_point || '/mnt/privycs-backup'
      mount.status = data.config.status || null
      mount.last_error = data.config.last_error || null
      mount.free_space = data.config.free_space || null
      mount.total_space = data.config.total_space || null
      mount.used_space = data.config.used_space || null
      mount.used_percent = data.config.used_percent || 0
      mount.has_password = data.config.has_password || false
      mount.has_ssh_key = data.config.has_ssh_key || false
      mount.mounted = data.config.mounted || false
      // Don't overwrite password/ssh_key fields -- they come back masked
    }
  } catch { /* ignore */ }
}

async function saveMount() {
  savingMount.value = true
  mountMessage.value = ''
  try {
    const payload = {
      enabled: mount.enabled,
      type: mount.type,
      server: mount.server,
      share: mount.share,
      username: mount.username,
      options: mount.options,
      mount_point: mount.mount_point,
    }
    // Only send password/key if user entered a new one
    if (mount.password) payload.password = mount.password
    if (mount.ssh_key) payload.ssh_key = mount.ssh_key

    await apiRequest('/api/v1/backup/mount', { method: 'PUT', data: payload })
    mountMessage.value = tr('Settings saved')
    mountMessageSuccess.value = true
    setTimeout(() => { mountMessage.value = '' }, 3000)
  } catch (e) {
    mountMessage.value = tr('Failed to save: {0}', [apiErrorText(e)])
    mountMessageSuccess.value = false
  } finally { savingMount.value = false }
}

async function testMount() {
  testingMount.value = true
  mountMessage.value = ''
  try {
    const data = await apiRequest('/api/v1/backup/mount/test', { method: 'POST' })
    mountMessage.value = data.message || (data.success ? tr('Test passed') : tr('Test failed'))
    mountMessageSuccess.value = data.success
  } catch (e) {
    mountMessage.value = tr('Test failed: {0}', [apiErrorText(e)])
    mountMessageSuccess.value = false
  } finally { testingMount.value = false }
}

async function doMount() {
  mountingStorage.value = true
  mountMessage.value = ''
  try {
    const data = await apiRequest('/api/v1/backup/mount/mount', { method: 'POST' })
    mountMessage.value = data.message || (data.success ? tr('Mounted') : tr('Mount failed'))
    mountMessageSuccess.value = data.success
    if (data.success) {
      mount.mounted = true
      mount.status = 'mounted'
      mount.free_space = data.free_space
      mount.last_error = null
    }
  } catch (e) {
    mountMessage.value = tr('Mount failed: {0}', [apiErrorText(e)])
    mountMessageSuccess.value = false
  } finally { mountingStorage.value = false }
}

async function doUnmount() {
  mountingStorage.value = true
  mountMessage.value = ''
  try {
    const data = await apiRequest('/api/v1/backup/mount/unmount', { method: 'POST' })
    mountMessage.value = data.message || tr('Unmounted')
    mountMessageSuccess.value = data.success
    if (data.success) {
      mount.mounted = false
      mount.status = 'unmounted'
      mount.free_space = null
    }
  } catch (e) {
    mountMessage.value = tr('Unmount failed: {0}', [apiErrorText(e)])
    mountMessageSuccess.value = false
  } finally { mountingStorage.value = false }
}

async function setBackupDestination(dest) {
  const location = dest === 'remote' ? mount.mount_point : localLocation.value
  try {
    await apiRequest('/api/v1/backup/schedule', {
      method: 'PUT',
      data: { backup_location: location }
    })
    backupDestination.value = dest
  } catch (e) {
    showToast(tr('Backup destination not changed: {0}', [apiErrorText(e)]), 'error')
  }
}

async function loadRemoteFiles() {
  try {
    const data = await apiRequest('/api/v1/backup/mount/remote-files')
    if (data.files) {
      Object.keys(remoteAgentBackups).forEach(k => delete remoteAgentBackups[k])
      Object.assign(remoteAgentBackups, data.files)
    }
  } catch { /* ignore */ }
}

async function migrateBackups(mode = 'copy') {
  migratingBackups.value = true
  mountMessage.value = ''
  try {
    const data = await apiRequest('/api/v1/backup/mount/migrate', { method: 'POST', data: { mode } })
    mountMessage.value = data.message || tr('Migration complete')
    mountMessageSuccess.value = data.success && !data.failed
    if (data.success) {
      // Refresh all backup lists to show updated locations
      refreshBackups()
      refreshGatewayBackups()
      loadRemoteFiles()
    }
  } catch (e) {
    mountMessage.value = tr('Migration failed: {0}', [apiErrorText(e)])
    mountMessageSuccess.value = false
  } finally { migratingBackups.value = false }
}

// ===== DATABASE BACKUP STATE =====
const backups = ref([])
const backupLocation = ref('')
const loading = ref(false)
const creatingBackup = ref(false)
const runningOperation = ref(null)
let pollTimer = null

// ===== GATEWAY BACKUP STATE =====
const gatewayBackups = ref([])
const gatewayLoading = ref(false)
const creatingGatewayBackup = ref(false)
const gatewayRunningOperation = ref(null)

// ===== AGENT BACKUP STATE =====
const agentBackups = ref([])

// Size of all listed backups (database, gateway and site configs). The site
// list reports size_bytes, the other two size.
const storageUsed = computed(() => {
  const all = [...backups.value, ...gatewayBackups.value, ...agentBackups.value]
  const bytes = all.reduce((sum, b) => {
    const n = Number(b?.size ?? b?.size_bytes)
    return sum + (n > 0 ? n : 0)
  }, 0)
  return bytes > 0 ? formatBytes(bytes, 1) : '—'
})
const agentLoading = ref(false)
const creatingAgentBackup = ref(false)
const agentRunningOperation = ref(null)

// ===== SHARED STATE =====
const downloadingFiles = reactive({})

const confirmModal = ref({
  show: false,
  title: '',
  message: '',
  confirmText: '',
  destructive: false,
  action: () => {},
})

function formatDate(dateStr) {
  const date = new Date(dateStr)
  return showDateTime(date, { seconds: false })
}

function getOperationLabel({ operation, status }) {
  if (status !== 'running') {
    switch (operation) {
      case 'backup_create': return tr('Database backup')
      case 'backup_restore': return tr('Database restore')
      case 'gateway_backup_create': return tr('Gateway config backup')
      case 'agent_backup_create': return tr('Agent config backup')
      case 'agent_backup_restore': return tr('Agent config restore')
      default: return tr('Operation')
    }
  }
  switch (operation) {
    case 'backup_create': return tr('Creating Database Backup')
    case 'backup_restore': return tr('Restoring Database')
    case 'gateway_backup_create': return tr('Creating Gateway Config Backup')
    case 'agent_backup_create': return tr('Creating Agent Config Backup')
    case 'agent_backup_restore': return tr('Restoring Agent Configs')
    default: return tr('Operation')
  }
}

function dismissOperation() {
  runningOperation.value = null
}

function dismissAgentOperation() {
  agentRunningOperation.value = null
}

// ===== DATABASE BACKUP FUNCTIONS =====

async function refreshBackups() {
  loading.value = true
  try {
    const response = await apiRequest('/api/v1/backup/list')
    if (response.success) {
      backups.value = response.data || []
      backupLocation.value = response.backup_location || ''
    }
  } catch (error) {
    showToast(tr('Database backups not loaded: {0}', [apiErrorText(error)]), 'error')
  } finally {
    loading.value = false
  }
}

async function createBackup() {
  creatingBackup.value = true
  // Show progress banner immediately
  runningOperation.value = {
    operation: 'backup_create',
    status: 'running',
    message: tr('Sending backup command...'),
  }
  try {
    const response = await apiRequest('/api/v1/backup/create', { method: 'POST' })
    if (response.success) {
      runningOperation.value.message = tr('Backup in progress...')
      startPolling()
    } else {
      runningOperation.value = {
        operation: 'backup_create',
        status: 'failed',
        error: response.message || tr('Failed to start backup'),
      }
    }
  } catch (error) {
    runningOperation.value = {
      operation: 'backup_create',
      status: 'failed',
      error: apiErrorText(error),
    }
  } finally {
    creatingBackup.value = false
  }
}

async function downloadBackup(name) {
  downloadingFiles[name] = true
  try {
    const blob = await apiRequest(`/api/v1/backup/download/${encodeURIComponent(name)}`, {
      responseType: 'blob',
    })

    const link = document.createElement('a')
    link.href = URL.createObjectURL(blob)
    link.download = name
    link.click()
    URL.revokeObjectURL(link.href)
  } catch (error) {
    showToast(tr('Download failed: {0}', [apiErrorText(error)]), 'error')
  } finally {
    delete downloadingFiles[name]
  }
}

function confirmRestore(name) {
  confirmModal.value = {
    show: true,
    title: tr('Restore Database'),
    restore: true,
    message: tr('This will restore the database from "{0}". All current data will be replaced. This action cannot be undone. Are you sure?', [name]),
    confirmText: tr('Restore'),
    destructive: false,
    action: () => restoreFromExisting(name),
  }
}

function confirmDelete(name) {
  confirmModal.value = {
    show: true,
    title: tr('Delete Backup'),
    message: tr('Are you sure you want to delete "{0}"? This cannot be undone.', [name]),
    confirmText: tr('Delete'),
    destructive: true,
    action: () => deleteBackup(name),
  }
}

async function restoreFromExisting(name) {
  await startRestore(tr('Restoring from {0}...', [name]), () =>
    apiRequest(restoreUrl, { method: 'POST', data: { name } }))
}

const restoreUrl = '/api/v1/backup/restore'

async function startRestore(message, send) {
  runningOperation.value = { operation: 'backup_restore', status: 'running', message }
  try {
    await send()
    startPolling()
  } catch (error) {
    runningOperation.value = {
      operation: 'backup_restore',
      status: 'failed',
      error: apiErrorText(error),
    }
  }
}

async function uploadRestore(file) {
  const formData = new FormData()
  formData.append('backup', file)
  const csrfToken = document.cookie.split('; ')
    .find(row => row.startsWith('csrf-token='))
    ?.split('=')[1] || ''
  const response = await fetch(restoreUrl, {
    method: 'POST',
    headers: {
      'X-Requested-With': 'XMLHttpRequest',
      ...(csrfToken && { 'X-CSRF-Token': csrfToken }),
    },
    credentials: 'include',
    body: formData,
  })
  // A proxy in front of the gateway answers with HTML.
  const result = await response.json().catch(() => ({}))
  if (!response.ok) {
    throw new Error(serverText(result.message || result.error) ||
      (response.status === 413 ? tr('The web server does not accept files of this size') : `HTTP ${response.status}`))
  }
}

function handleFileUpload(event) {
  const file = event.target.files[0]
  event.target.value = ''
  if (!file) return

  if (!file.name.endsWith('.sql') && !file.name.endsWith('.sql.gz')) {
    showToast(tr('Please select a .sql or .sql.gz backup file'), 'error')
    return
  }

  confirmModal.value = {
    show: true,
    title: tr('Restore from Upload'),
    restore: true,
    message: tr('This will restore the database from "{0}". All current data will be replaced. This action cannot be undone. Are you sure?', [file.name]),
    confirmText: tr('Restore'),
    destructive: false,
    action: () => startRestore(tr('Uploading and restoring {0}...', [file.name]), () => uploadRestore(file)),
  }
}

async function deleteBackup(name) {
  try {
    await apiRequest(`/api/v1/backup/${encodeURIComponent(name)}`, { method: 'DELETE' })
    await refreshBackups()
  } catch (error) {
    showToast(tr('Backup not deleted: {0}', [apiErrorText(error)]), 'error')
  }
}

// ===== GATEWAY BACKUP FUNCTIONS =====

function dismissGatewayOperation() {
  gatewayRunningOperation.value = null
}

async function refreshGatewayBackups() {
  gatewayLoading.value = true
  try {
    const response = await apiRequest('/api/v1/backup/gateway/list')
    if (response.success) {
      gatewayBackups.value = response.data || []
    }
  } catch (error) {
    showToast(tr('Gateway backups not loaded: {0}', [apiErrorText(error)]), 'error')
  } finally {
    gatewayLoading.value = false
  }
}

async function createGatewayBackup() {
  creatingGatewayBackup.value = true
  gatewayRunningOperation.value = {
    operation: 'gateway_backup_create',
    status: 'running',
    message: tr('Creating gateway config backup...'),
  }
  try {
    const response = await apiRequest('/api/v1/backup/gateway/create', { method: 'POST' })
    if (response.success) {
      gatewayRunningOperation.value.message = tr('Archiving gateway configs...')
      startPolling()
    } else {
      gatewayRunningOperation.value = {
        operation: 'gateway_backup_create',
        status: 'failed',
        error: response.message || tr('Failed to start gateway backup'),
      }
    }
  } catch (error) {
    gatewayRunningOperation.value = {
      operation: 'gateway_backup_create',
      status: 'failed',
      error: apiErrorText(error),
    }
  } finally {
    creatingGatewayBackup.value = false
  }
}

async function downloadGatewayBackup(name) {
  downloadingFiles[name] = true
  try {
    const blob = await apiRequest(`/api/v1/backup/gateway/download/${encodeURIComponent(name)}`, {
      responseType: 'blob',
    })

    const link = document.createElement('a')
    link.href = URL.createObjectURL(blob)
    link.download = name
    link.click()
    URL.revokeObjectURL(link.href)
  } catch (error) {
    showToast(tr('Download failed: {0}', [apiErrorText(error)]), 'error')
  } finally {
    delete downloadingFiles[name]
  }
}

function confirmGatewayDelete(name) {
  confirmModal.value = {
    show: true,
    title: tr('Delete Gateway Backup'),
    message: tr('Are you sure you want to delete "{0}"? This cannot be undone.', [name]),
    confirmText: tr('Delete'),
    destructive: true,
    action: () => deleteGatewayBackup(name),
  }
}

async function deleteGatewayBackup(name) {
  try {
    await apiRequest(`/api/v1/backup/gateway/${encodeURIComponent(name)}`, { method: 'DELETE' })
    await refreshGatewayBackups()
  } catch (error) {
    showToast(tr('Backup not deleted: {0}', [apiErrorText(error)]), 'error')
  }
}

// ===== AGENT BACKUP FUNCTIONS =====

async function refreshAgentBackups() {
  agentLoading.value = true
  try {
    // Use ?wait=true so the backend waits until all agents have reported (up to 10s)
    const response = await apiRequest('/api/v1/backup/agent/list?wait=true')
    if (response.success) {
      agentBackups.value = response.data || []
    }
  } catch (error) {
    showToast(tr('Site backups not loaded: {0}', [apiErrorText(error)]), 'error')
  } finally {
    agentLoading.value = false
  }
}

async function createAgentBackup() {
  creatingAgentBackup.value = true
  // Show progress banner immediately
  agentRunningOperation.value = {
    operation: 'agent_backup_create',
    status: 'running',
    message: tr('Sending backup command to agent...'),
  }
  try {
    const response = await apiRequest('/api/v1/backup/agent/create', { method: 'POST' })
    if (response.success) {
      agentRunningOperation.value.message = tr('Agent collecting config files...')
      startPolling()
    } else {
      agentRunningOperation.value = {
        operation: 'agent_backup_create',
        status: 'failed',
        error: response.message || tr('Failed to start agent backup'),
      }
    }
  } catch (error) {
    agentRunningOperation.value = {
      operation: 'agent_backup_create',
      status: 'failed',
      error: apiErrorText(error),
    }
  } finally {
    creatingAgentBackup.value = false
  }
}

async function downloadAgentBackup(name, agentId) {
  downloadingFiles[name] = true
  try {
    const params = agentId ? { agent_id: agentId } : {}
    const blob = await apiRequest(`/api/v1/backup/agent/download/${encodeURIComponent(name)}`, {
      responseType: 'blob',
      params,
    })

    const link = document.createElement('a')
    link.href = URL.createObjectURL(blob)
    link.download = name
    link.click()
    URL.revokeObjectURL(link.href)
  } catch (error) {
    showToast(tr('Download failed: {0}', [apiErrorText(error)]), 'error')
  } finally {
    delete downloadingFiles[name]
  }
}

function confirmAgentRestore(name, agentId) {
  confirmModal.value = {
    show: true,
    title: tr('Restore Agent Configs'),
    restore: true,
    message: tr('This will restore all VPN and system configurations from "{0}". Affected services (WireGuard, StrongSwan, OpenVPN, iptables) will be restarted. Are you sure?', [name]),
    confirmText: tr('Restore'),
    destructive: false,
    action: () => restoreAgentBackup(name, agentId),
  }
}

function confirmAgentDelete(name, agentId) {
  confirmModal.value = {
    show: true,
    title: tr('Delete Agent Backup'),
    message: tr('Are you sure you want to delete "{0}"? This cannot be undone.', [name]),
    confirmText: tr('Delete'),
    destructive: true,
    action: () => deleteAgentBackup(name, agentId),
  }
}

async function restoreAgentBackup(name, agentId) {
  agentRunningOperation.value = {
    operation: 'agent_backup_restore',
    status: 'running',
    message: tr('Restoring configs from {0}...', [name]),
  }
  try {
    const restoreData = { filename: name }
    if (agentId) restoreData.agent_id = agentId
    const response = await apiRequest('/api/v1/backup/agent/restore', {
      method: 'POST',
      data: restoreData,
    })
    if (response.success) {
      startPolling()
    } else {
      agentRunningOperation.value = {
        operation: 'agent_backup_restore',
        status: 'failed',
        error: response.message || tr('Restore failed'),
      }
    }
  } catch (error) {
    agentRunningOperation.value = {
      operation: 'agent_backup_restore',
      status: 'failed',
      error: apiErrorText(error),
    }
  }
}

async function deleteAgentBackup(name, agentId) {
  try {
    const params = agentId ? { agent_id: agentId } : {}
    await apiRequest(`/api/v1/backup/agent/${encodeURIComponent(name)}`, { method: 'DELETE', params })
    await refreshAgentBackups()
  } catch (error) {
    showToast(tr('Backup not deleted: {0}', [apiErrorText(error)]), 'error')
  }
}

// ===== OPERATION POLLING (shared for both DB and agent operations) =====

// newestOperation picks what to show: a finished one stays listed for minutes
// and must not hide the one that is running now.
function newestOperation(...ops) {
  return ops.filter(Boolean).sort((a, b) =>
    (b.status === 'running') - (a.status === 'running') ||
    new Date(b.started_at || 0) - new Date(a.started_at || 0))[0]
}

async function pollOperations() {
  try {
    const response = await apiRequest('/api/v1/maintenance/db/operations')
    // The endpoint returns { operations: { key: {...}, ... } } - a map, not an array
    const ops = response.operations || response.data || {}

    // Check for DB backup/restore operations
    const dbOp = newestOperation(ops['backup_create'], ops['backup_restore'])
    if (dbOp) {
      runningOperation.value = dbOp
      if (dbOp.status !== 'running') {
        await refreshBackups()
      }
    }

    // Check for gateway backup operations
    const gatewayOp = ops['gateway_backup_create']
    if (gatewayOp) {
      gatewayRunningOperation.value = gatewayOp
      if (gatewayOp.status !== 'running') {
        await refreshGatewayBackups()
      }
    }

    // Check for agent backup/restore operations
    const agentOp = newestOperation(ops['agent_backup_create'], ops['agent_backup_restore'])
    if (agentOp) {
      agentRunningOperation.value = agentOp
      if (agentOp.status !== 'running') {
        await refreshAgentBackups()
      }
    }

    // Stop polling when no operations are running
    const hasRunning = Object.values(ops).some(
      (op) => op.status === 'running' && (
        op.operation === 'backup_create' || op.operation === 'backup_restore' ||
        op.operation === 'gateway_backup_create' ||
        op.operation === 'agent_backup_create' || op.operation === 'agent_backup_restore'
      )
    )
    if (!hasRunning) {
      stopPolling()
    }
  } catch (error) {
    // Silently ignore poll errors
  }
}

function startPolling() {
  if (pollTimer) clearInterval(pollTimer)
  pollTimer = setInterval(pollOperations, 2000)
  pollOperations()
}

function stopPolling() {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

onMounted(() => {
  loadSchedule()
  loadMount()
  loadRemoteFiles()
  refreshBackups()
  refreshGatewayBackups()
  refreshAgentBackups()
})

onUnmounted(() => {
  stopPolling()
  clearInterval(runTimer)
  runTimer = null
})

// The page header of the maintenance view has its own Create Backup button.
defineExpose({ createBackup, creatingBackup })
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
.tier .th{display:flex;align-items:center;justify-content:space-between;margin-bottom:4px}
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
.bk-chev{width:18px;height:18px;color:var(--fg-3);flex:none;margin-left:2px;transition:transform .2s}
.bk-chev.open{transform:rotate(180deg)}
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

@media(max-width:1100px){.dx-kpis{grid-template-columns:1fr 1fr}.tiers{grid-template-columns:1fr 1fr}.av-grid{grid-template-columns:1fr 1fr}.row2,.kvg,.qa2{grid-template-columns:1fr}}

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
.tgt .tlast .pdot.bad{background:var(--danger-fg)}
.tgt.off{opacity:.5}
/* Compact AppListbox triggers in the auto-backup section so they match the
   surrounding 12.5-13px density (the shared component defaults to 14px). The
   teleported option menu keeps its own size. */
.tgt .tret :deep(button),
.sched .time :deep(button),
.destrow :deep(button){font-size:13px;padding-top:7px;padding-bottom:7px}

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

/* inline operation status banner */
.op-banner{display:flex;align-items:center;gap:8px;padding:10px 14px;border-radius:10px;font-family:var(--mono);font-size:12px;border:1px solid var(--line);background:var(--surface-2)}
.op-banner.running{border-color:rgba(0,205,171,.3);background:rgba(0,205,171,.06)}
.op-banner.completed{border-color:rgba(34,197,94,.3);background:rgba(34,197,94,.07)}
.op-banner.failed{border-color:rgba(238,66,61,.3);background:rgba(238,66,61,.06)}
.op-spin{width:14px;height:14px;border-radius:50%;border:2px solid rgba(0,205,171,.3);border-top-color:var(--teal);animation:spin .7s linear infinite;flex:none}
@keyframes spin{to{transform:rotate(360deg)}}

/* opt label */
.opt{color:var(--fg-4);font-weight:400}
</style>

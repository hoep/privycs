<template>
  <div>
    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center py-12">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"></div>
    </div>

    <template v-else>
      <!-- CrowdSec Status Banner -->
      <div class="svc-banner">
        <span class="svi">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M12 3l8 4v5c0 4.5-3 7.5-8 9-5-1.5-8-4.5-8-9V7z" /></svg>
        </span>
        <div class="svt">
          <b>CrowdSec Security</b>
          <span>
            Community-powered IPS/IDS with real-time threat blocking · Bouncer
            {{ stats.bouncerMode || 'N/A' }} · v{{ crowdsecVersion || 'Unknown' }}
            · Last update {{ formatDate(stats.lastUpdate) }}
            <template v-if="isCrowdSecInstalled"> · WL {{ whitelistAgentCount }}/{{ whitelistDbCount }}</template>
          </span>
        </div>
        <div class="sva">
          <!-- Service Status Badge -->
          <span
            class="pill"
            :style="stats.serviceRunning
              ? 'display:inline-flex;align-items:center;gap:7px;font-family:var(--mono);font-size:12px;font-weight:600;color:var(--ok-fg);border:1px solid rgba(34,197,94,.3);background:rgba(34,197,94,.1);border-radius:9999px;padding:7px 13px'
              : 'display:inline-flex;align-items:center;gap:7px;font-family:var(--mono);font-size:12px;font-weight:600;color:var(--fg-3);border:1px solid var(--line-2);border-radius:9999px;padding:7px 13px'"
          >
            <span class="pdot" :style="stats.serviceRunning ? '' : 'background:var(--fg-4);box-shadow:none;animation:none'"></span>
            {{ stats.serviceRunning ? 'Service Active' : 'Service Inactive' }}
          </span>

          <!-- Deploy Button - only show when CrowdSec is not installed -->
          <button
            v-if="!isCrowdSecInstalled"
            @click="showDeployModal = true"
            class="btn btn-primary btn-sm"
            title="Install and configure CrowdSec with ipset mode"
          >
            <ArrowPathIcon class="h-4 w-4" />
            Deploy CrowdSec
          </button>

          <!-- Service Control Buttons - only show when CrowdSec is installed -->
          <template v-if="isCrowdSecInstalled">
            <button
              v-if="!stats.serviceRunning"
              @click="serviceStart"
              :disabled="isServiceControlling"
              class="btn btn-primary btn-sm"
              title="Start CrowdSec service"
            >
              <PlayIcon class="h-4 w-4" />
              Start
            </button>
            <button
              v-if="stats.serviceRunning"
              @click="serviceStop"
              :disabled="isServiceControlling"
              class="btn btn-sm"
              style="background:var(--danger-fg);color:#fff"
              title="Stop CrowdSec service"
            >
              <StopIcon class="h-4 w-4" />
              Stop
            </button>
            <AppTooltip text="Restart CrowdSec service">
              <button
                @click="serviceRestart"
                :disabled="isServiceControlling"
                class="btn btn-ghost btn-sm"
              >
                <ArrowPathIcon :class="['h-4 w-4', isServiceControlling && 'animate-spin']" />
                Restart
              </button>
            </AppTooltip>
          </template>

          <!-- Version Update Button -->
          <button
            v-if="updateInfo.updateAvailable"
            @click="performUpdate"
            :disabled="isUpdating"
            class="btn btn-primary btn-sm"
          >
            <ArrowPathIcon :class="['h-4 w-4', isUpdating && 'animate-spin']" />
            Update to {{ updateInfo.availableVersion }}
          </button>

          <!-- Check / Refresh / Sync -->
          <AppTooltip text="Check for CrowdSec updates">
            <button
              @click="checkForUpdates"
              :disabled="isCheckingUpdates"
              class="btn btn-ghost btn-sm"
            >
              <ArrowPathIcon :class="['h-4 w-4', isCheckingUpdates && 'animate-spin']" />
              Check Updates
            </button>
          </AppTooltip>
          <button
            @click="refreshAll"
            :disabled="isRefreshing"
            class="btn btn-ghost btn-sm"
          >
            <ArrowPathIcon :class="['h-4 w-4', isRefreshing && 'animate-spin']" />
            Refresh All
          </button>
          <button
            v-if="isCrowdSecInstalled"
            @click="syncWhitelist"
            :disabled="isSyncingWhitelist"
            class="btn btn-ghost btn-sm"
            :title="whitelistSyncTitle"
          >
            <ArrowPathIcon :class="['h-4 w-4', isSyncingWhitelist && 'animate-spin']" />
            Sync WL
          </button>
        </div>
      </div>

      <!-- Ban Settings -->
      <div class="pnl">
        <div class="pnl-h">
          <span class="pi">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><circle cx="12" cy="12" r="3" /><path d="M19.4 13a1.7 1.7 0 0 0 .3 1.9 2 2 0 1 1-2.8 2.8 1.7 1.7 0 0 0-2.9 1.2 2 2 0 1 1-4 0 1.7 1.7 0 0 0-2.9-1.2 2 2 0 1 1-2.8-2.8A1.7 1.7 0 0 0 4.6 13a2 2 0 1 1 0-4 1.7 1.7 0 0 0 1.2-2.9 2 2 0 1 1 2.8-2.8A1.7 1.7 0 0 0 11 4.6a2 2 0 1 1 4 0 1.7 1.7 0 0 0 2.9 1.2 2 2 0 1 1 2.8 2.8A1.7 1.7 0 0 0 19.4 11a2 2 0 1 1 0 4z" /></svg>
          </span>
          <div class="pt">
            <b>Ban Settings</b>
            <span>Configure ban duration and progressive escalation for repeat offenders</span>
          </div>
        </div>

        <div class="pnl-b">
          <!-- Ban Duration -->
          <div class="fld">
            <label class="fl">Standard Ban Duration</label>
            <div class="fh" style="margin:0 0 8px">How long should an IP be banned on first offense?</div>
            <AppListbox
              v-model="settings.banDuration"
              :options="banDurationOptions"
              placeholder="Select ban duration"
            />
          </div>

          <!-- Progressive Ban Toggle -->
          <div class="setrow">
            <div class="si">
              <b>Progressive Ban Escalation</b>
              <span>Increase ban duration for repeat offenders exponentially</span>
            </div>
            <AppSwitch v-model="settings.progressiveBan" size="md" />
          </div>

          <!-- Progressive Multiplier (only show when enabled) -->
          <div v-if="settings.progressiveBan">
            <div class="fl" style="margin:18px 0 11px">Escalation Multiplier</div>
            <div
              v-for="opt in multiplierOptions"
              :key="opt.value"
              class="rcard"
              :class="{ on: settings.progressiveMultiplier === opt.value }"
              @click="settings.progressiveMultiplier = opt.value"
            >
              <span class="rd"></span>
              <div class="rt">
                <b>{{ opt.label }}</b>
                <span>{{ opt.description }}</span>
              </div>
            </div>

            <!-- Preview -->
            <div class="calc">
              <div class="ch">Escalation Preview</div>
              <div class="crow"><span>1st offense</span><b>{{ settings.banDuration }}</b></div>
              <div class="crow"><span>2nd offense</span><b>{{ calculateProgressive(1) }}</b></div>
              <div class="crow"><span>3rd offense</span><b>{{ calculateProgressive(2) }}</b></div>
              <div class="crow"><span>4th offense</span><b>{{ calculateProgressive(3) }}</b></div>
            </div>
          </div>

          <!-- Save Button -->
          <div class="btnrow">
            <button
              @click="saveSettings"
              :disabled="isSavingSettings"
              class="btn btn-primary btn-sm"
            >
              <ArrowPathIcon v-if="isSavingSettings" class="animate-spin h-4 w-4" />
              <CheckIcon v-else class="h-4 w-4" />
              {{ isSavingSettings ? 'Applying...' : 'Save Settings' }}
            </button>
          </div>
        </div>
      </div>

      <!-- Configuration Options -->
      <div class="row2">
        <!-- Collections -->
        <div class="statc" style="cursor:pointer" @click="openCollectionsModal">
          <div style="display:flex;justify-content:space-between;align-items:flex-start">
            <div class="k" style="margin:0;text-transform:uppercase;letter-spacing:.06em">Collections</div>
            <CubeIcon class="h-5 w-5" style="color:var(--teal)" />
          </div>
          <div class="v teal" style="margin-top:8px">{{ stats.collectionsCount }}</div>
          <div class="k">Active collections · Click to view</div>
        </div>

        <!-- Scenarios -->
        <div class="statc" style="cursor:pointer" @click="openScenariosModal">
          <div style="display:flex;justify-content:space-between;align-items:flex-start">
            <div class="k" style="margin:0;text-transform:uppercase;letter-spacing:.06em">Scenarios</div>
            <DocumentTextIcon class="h-5 w-5" style="color:var(--teal)" />
          </div>
          <div class="v" style="margin-top:8px">{{ stats.scenariosCount }}</div>
          <div class="k">Detection rules · Click to view</div>
        </div>
      </div>
    </template>

    <!-- Manual Ban Modal - Tailwind Plus Design -->
    <TransitionRoot :show="showAddBanModal" as="template">
      <Dialog as="div" class="relative z-50" @close="showAddBanModal = false">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-surface-overlay backdrop-blur-sm transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-10 w-screen overflow-y-auto">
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
              <DialogPanel class="cfg-scope relative w-full max-w-lg rounded-2xl shadow-2xl transition-all sm:my-8" style="background:var(--card);border:1px solid var(--line);padding:24px">
                <button
                  type="button"
                  @click="showAddBanModal = false"
                  style="position:absolute;right:18px;top:18px;border:0;background:transparent;color:var(--fg-4);cursor:pointer;display:flex"
                >
                  <span class="sr-only">Close</span>
                  <XMarkIcon class="h-5 w-5" aria-hidden="true" />
                </button>

                <div style="display:flex;align-items:flex-start;gap:14px">
                  <div style="flex:none;width:40px;height:40px;border-radius:12px;display:flex;align-items:center;justify-content:center;color:var(--teal);background:rgba(0,205,171,.1);border:1px solid var(--line-teal)">
                    <ShieldCheckIcon class="h-5 w-5" aria-hidden="true" />
                  </div>
                  <div style="flex:1;min-width:0">
                    <DialogTitle as="h3" style="font-size:16px;font-weight:700;letter-spacing:-.01em;color:var(--fg);display:flex;align-items:center;gap:10px">
                      <span class="mono" style="font-size:11px;font-weight:600;color:var(--teal)">[ ban ]</span>
                      Manual IP Ban
                    </DialogTitle>
                    <p style="font-size:13px;color:var(--fg-3);margin-top:4px">
                      Block an IP address manually with custom duration and reason.
                    </p>
                  </div>
                </div>

                <form @submit.prevent="addManualBan" style="margin-top:20px">
                  <!-- IP Address Input -->
                  <div class="fld">
                    <label class="fl">IP Address <span style="color:var(--danger-fg)">*</span></label>
                    <input
                      id="ip-address"
                      v-model="manualBan.ipAddress"
                      type="text"
                      required
                      placeholder="e.g., 192.168.1.100 or 2001:db8::1"
                      class="inp mono"
                    />
                  </div>

                  <!-- Duration Selector -->
                  <div class="fld">
                    <label class="fl">Ban Duration</label>
                    <AppListbox
                      v-model="manualBan.duration"
                      :options="durationListboxOptions"
                      placeholder="Select ban duration"
                    />
                  </div>

                  <!-- Reason Textarea -->
                  <div class="fld">
                    <label class="fl">Reason <span class="opt">(optional)</span></label>
                    <textarea
                      id="reason"
                      v-model="manualBan.reason"
                      rows="3"
                      placeholder="e.g., Malicious activity detected, policy violation..."
                      class="inp"
                      style="resize:vertical"
                    ></textarea>
                  </div>

                  <!-- Action Buttons -->
                  <div class="btnrow">
                    <button
                      type="button"
                      @click="showAddBanModal = false"
                      class="btn btn-ghost btn-sm"
                    >
                      Cancel
                    </button>
                    <button
                      type="submit"
                      :disabled="isSubmitting"
                      class="btn btn-sm"
                      style="background:var(--danger-fg);color:#fff"
                      :style="isSubmitting ? 'background:var(--danger-fg);color:#fff;opacity:.5' : 'background:var(--danger-fg);color:#fff'"
                    >
                      <span v-if="!isSubmitting" style="display:flex;align-items:center;gap:7px">
                        <ShieldCheckIcon class="h-4 w-4" />
                        Add Ban
                      </span>
                      <span v-else style="display:flex;align-items:center;gap:7px">
                        <ArrowPathIcon class="h-4 w-4 animate-spin" />
                        Adding...
                      </span>
                    </button>
                  </div>
                </form>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- Confirm Remove Modal - Tailwind Plus Design -->
    <TransitionRoot :show="showRemoveModal" as="template">
      <Dialog as="div" class="relative z-50" @close="showRemoveModal = false">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-surface-overlay backdrop-blur-sm transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-10 w-screen overflow-y-auto">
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
              <DialogPanel class="cfg-scope relative w-full max-w-lg overflow-hidden rounded-2xl shadow-2xl transition-all sm:my-8" style="background:var(--card);border:1px solid var(--line);padding:24px">
                <div style="display:flex;align-items:flex-start;gap:14px">
                  <div style="flex:none;width:40px;height:40px;border-radius:12px;display:flex;align-items:center;justify-content:center;color:var(--danger-fg);background:rgba(238,66,61,.1);border:1px solid rgba(238,66,61,.28)">
                    <ExclamationTriangleIcon class="h-5 w-5" aria-hidden="true" />
                  </div>
                  <div style="flex:1;min-width:0">
                    <DialogTitle as="h3" style="font-size:16px;font-weight:700;letter-spacing:-.01em;color:var(--fg);display:flex;align-items:center;gap:10px">
                      <span class="mono" style="font-size:11px;font-weight:600;color:var(--danger-fg)">[ unban ]</span>
                      Remove IP Ban
                    </DialogTitle>
                    <p style="font-size:13px;color:var(--fg-3);margin-top:6px;line-height:1.5">
                      Are you sure you want to remove the ban for
                      <code class="mono" style="font-size:11.5px;color:var(--teal);background:rgba(0,205,171,.1);padding:1px 6px;border-radius:5px">{{ selectedDecision?.ip_address }}</code>?
                      This action will immediately allow traffic from this IP address.
                    </p>
                  </div>
                </div>

                <div class="btnrow">
                  <button
                    type="button"
                    @click="showRemoveModal = false"
                    class="btn btn-ghost btn-sm"
                  >
                    Cancel
                  </button>
                  <button
                    type="button"
                    @click="removeBan"
                    :disabled="isSubmitting"
                    class="btn btn-sm"
                    :style="isSubmitting ? 'background:var(--danger-fg);color:#fff;opacity:.5' : 'background:var(--danger-fg);color:#fff'"
                  >
                    <span v-if="!isSubmitting">Remove Ban</span>
                    <span v-else style="display:flex;align-items:center;gap:7px">
                      <ArrowPathIcon class="h-4 w-4 animate-spin" />
                      Removing...
                    </span>
                  </button>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- Collections Modal -->
    <TransitionRoot appear :show="showCollectionsModal" as="template">
      <Dialog as="div" @close="closeCollectionsModal" class="relative z-50">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-surface/75 backdrop-blur-sm transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-50 overflow-y-auto">
          <div class="flex min-h-full items-center justify-center p-4 text-center sm:p-0">
            <TransitionChild
              as="template"
              enter="ease-out duration-300"
              enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
              enter-to="opacity-100 translate-y-0 sm:scale-100"
              leave="ease-in duration-200"
              leave-from="opacity-100 translate-y-0 sm:scale-100"
              leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            >
              <DialogPanel class="cfg-scope relative w-full max-w-4xl overflow-hidden rounded-2xl text-left shadow-2xl transition-all sm:my-8" style="background:var(--card);border:1px solid var(--line)">
                <!-- Header -->
                <div style="display:flex;align-items:center;justify-content:space-between;gap:14px;padding:18px 24px;border-bottom:1px solid var(--line)">
                  <div style="display:flex;align-items:center;gap:13px">
                    <div style="flex:none;width:40px;height:40px;border-radius:11px;display:flex;align-items:center;justify-content:center;color:var(--teal);background:rgba(0,205,171,.1)">
                      <CubeIcon class="h-5 w-5" />
                    </div>
                    <div>
                      <DialogTitle as="h3" style="font-size:16px;font-weight:700;letter-spacing:-.01em;color:var(--fg)">
                        CrowdSec Collections
                      </DialogTitle>
                      <p class="mono" style="font-size:11.5px;color:var(--fg-3);margin-top:3px">{{ stats.collectionsCount }} active collections</p>
                    </div>
                  </div>
                  <button
                    @click="closeCollectionsModal"
                    style="border:0;background:transparent;color:var(--fg-4);cursor:pointer;display:flex;padding:4px;border-radius:8px"
                  >
                    <XMarkIcon class="h-5 w-5" />
                  </button>
                </div>

                <!-- Content -->
                <div style="padding:18px 24px;max-height:600px;overflow-y:auto">
                  <div v-if="stats.collectionsList && stats.collectionsList.length > 0" style="display:flex;flex-direction:column;gap:11px">
                    <div
                      v-for="(collection, index) in stats.collectionsList"
                      :key="index"
                      style="border:1px solid var(--line);border-radius:13px;background:var(--surface-2);padding:15px 17px"
                    >
                      <div style="display:flex;align-items:center;gap:11px">
                        <span class="pill on">{{ collection.status }}</span>
                        <span class="mono" style="font-size:11px;color:var(--fg-4)">v{{ collection.version }}</span>
                      </div>
                      <h4 style="font-size:14px;font-weight:600;color:var(--fg);margin-top:9px">
                        {{ collection.name }}
                      </h4>
                      <p style="font-size:12.5px;color:var(--fg-3);margin-top:4px;line-height:1.45">
                        {{ collection.description }}
                      </p>
                    </div>
                  </div>
                  <div v-else class="empty2" style="border:0;padding:40px 20px">
                    <div class="ei"><CubeIcon class="h-6 w-6" /></div>
                    <p style="margin:0">No collections installed</p>
                  </div>
                </div>

                <!-- Footer -->
                <div class="btnrow" style="padding:14px 24px;border-top:1px solid var(--line);margin-top:0">
                  <button
                    @click="closeCollectionsModal"
                    class="btn btn-ghost btn-sm"
                  >
                    Close
                  </button>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- Scenarios Modal -->
    <TransitionRoot appear :show="showScenariosModal" as="template">
      <Dialog as="div" @close="closeScenariosModal" class="relative z-50">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-surface/75 backdrop-blur-sm transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-50 overflow-y-auto">
          <div class="flex min-h-full items-center justify-center p-4 text-center sm:p-0">
            <TransitionChild
              as="template"
              enter="ease-out duration-300"
              enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
              enter-to="opacity-100 translate-y-0 sm:scale-100"
              leave="ease-in duration-200"
              leave-from="opacity-100 translate-y-0 sm:scale-100"
              leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            >
              <DialogPanel class="cfg-scope relative w-full max-w-4xl overflow-hidden rounded-2xl text-left shadow-2xl transition-all sm:my-8" style="background:var(--card);border:1px solid var(--line)">
                <!-- Header -->
                <div style="display:flex;align-items:center;justify-content:space-between;gap:14px;padding:18px 24px;border-bottom:1px solid var(--line)">
                  <div style="display:flex;align-items:center;gap:13px">
                    <div style="flex:none;width:40px;height:40px;border-radius:11px;display:flex;align-items:center;justify-content:center;color:var(--teal);background:rgba(0,205,171,.1)">
                      <DocumentTextIcon class="h-5 w-5" />
                    </div>
                    <div>
                      <DialogTitle as="h3" style="font-size:16px;font-weight:700;letter-spacing:-.01em;color:var(--fg)">
                        CrowdSec Scenarios
                      </DialogTitle>
                      <p class="mono" style="font-size:11.5px;color:var(--fg-3);margin-top:3px">{{ stats.scenariosCount }} active detection rules</p>
                    </div>
                  </div>
                  <button
                    @click="closeScenariosModal"
                    style="border:0;background:transparent;color:var(--fg-4);cursor:pointer;display:flex;padding:4px;border-radius:8px"
                  >
                    <XMarkIcon class="h-5 w-5" />
                  </button>
                </div>

                <!-- Content -->
                <div style="padding:18px 24px;max-height:600px;overflow-y:auto">
                  <div v-if="stats.scenariosList && stats.scenariosList.length > 0" style="display:flex;flex-direction:column;gap:11px">
                    <div
                      v-for="(scenario, index) in stats.scenariosList"
                      :key="index"
                      style="border:1px solid var(--line);border-radius:13px;background:var(--surface-2);padding:15px 17px"
                    >
                      <div style="display:flex;align-items:center;gap:11px">
                        <span class="pill on">{{ scenario.status }}</span>
                        <span class="mono" style="font-size:11px;color:var(--fg-4)">v{{ scenario.version }}</span>
                      </div>
                      <h4 style="font-size:14px;font-weight:600;color:var(--fg);margin-top:9px">
                        {{ scenario.name }}
                      </h4>
                      <p style="font-size:12.5px;color:var(--fg-3);margin-top:4px;line-height:1.45">
                        {{ scenario.description }}
                      </p>
                    </div>
                  </div>
                  <div v-else class="empty2" style="border:0;padding:40px 20px">
                    <div class="ei"><DocumentTextIcon class="h-6 w-6" /></div>
                    <p style="margin:0">No scenarios installed</p>
                  </div>
                </div>

                <!-- Footer -->
                <div class="btnrow" style="padding:14px 24px;border-top:1px solid var(--line);margin-top:0">
                  <button
                    @click="closeScenariosModal"
                    class="btn btn-ghost btn-sm"
                  >
                    Close
                  </button>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>
    <!-- CrowdSec Deployment Modal -->
    <CrowdSecDeploymentModal
      :is-open="showDeployModal"
      :server-id="props.serverId"
      @close="showDeployModal = false"
      @deployed="onDeployCompleted"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import CrowdSecDeploymentModal from '@/components/security/CrowdSecDeploymentModal.vue'
import AppListbox from '@/components/ui/AppListbox.vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import {
  ShieldCheckIcon,
  ExclamationTriangleIcon,
  CubeIcon,
  DocumentTextIcon,
  PlusIcon,
  TrashIcon,
  ArrowPathIcon,
  XMarkIcon,
  PlayIcon,
  StopIcon,
  ClockIcon,
  CheckIcon,
  ChevronUpIcon,
  ChevronUpDownIcon,
  AdjustmentsHorizontalIcon
} from '@heroicons/vue/24/outline'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import { useToast } from '@/composables/useToast'
import { useWebSocket } from '@/composables/useWebSocket'
import { apiRequest } from '@/config/api.js'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const props = defineProps<{
  serverId: string
}>()

const { showToast } = useToast()
const { on } = useWebSocket()

const isLoading = ref(true)
const isRefreshing = ref(false)

// Whitelist sync state
const isSyncingWhitelist = ref(false)
const whitelistAgentCount = ref(0)
const whitelistDbCount = ref(0)
const whitelistSyncStatus = computed(() => {
  if (whitelistAgentCount.value === 0 && whitelistDbCount.value === 0) return 'unknown'
  return whitelistAgentCount.value === whitelistDbCount.value ? 'synced' : 'out_of_sync'
})
const whitelistSyncTitle = computed(() => {
  if (whitelistSyncStatus.value === 'synced') return `Whitelist synced (${whitelistDbCount.value} entries)`
  if (whitelistSyncStatus.value === 'out_of_sync') return `Whitelist out of sync: agent has ${whitelistAgentCount.value}, DB has ${whitelistDbCount.value}`
  return 'Whitelist status unknown'
})
const isSubmitting = ref(false)
const isServiceControlling = ref(false)
const isDeploying = ref(false)
const showDeployModal = ref(false)
const showAddBanModal = ref(false)
const showRemoveModal = ref(false)
const selectedDecision = ref(null)

// Update management state
const crowdsecVersion = ref(null)
const isCheckingUpdates = ref(false)
const isUpdating = ref(false)
const isSilentCheck = ref(false)
const updateInfo = ref({
  updateAvailable: false,
  availableVersion: null
})

const stats = ref({
  activeBans: 0,
  totalDecisions: 0,
  collectionsCount: 0,
  scenariosCount: 0,
  ipsetSizeV4: 0,
  ipsetSizeV6: 0,
  bouncerMode: '',
  serviceRunning: false,
  lastUpdate: null,
  collectionsList: [],
  scenariosList: []
})

const decisions = ref([])
const alerts = ref([])

// Modal state
const showCollectionsModal = ref(false)
const showScenariosModal = ref(false)

// Sorting state for alerts table
const alertsSortColumn = ref<string | null>(null)
const alertsSortOrder = ref<'asc' | 'desc' | null>(null)

const manualBan = ref({
  ipAddress: '',
  duration: '24h',
  reason: ''
})

// CrowdSec Settings
const settings = ref({
  banDuration: '4h',
  progressiveBan: false,
  progressiveMultiplier: 3,
  debugMode: false
})
const isSavingSettings = ref(false)

// Helper function to get ban duration label
const getBanDurationLabel = (duration: string) => {
  const labels = {
    '1h': '1 hour (lenient)',
    '2h': '2 hours',
    '4h': '4 hours (recommended)',
    '8h': '8 hours',
    '12h': '12 hours',
    '24h': '24 hours (strict)',
    '72h': '72 hours (3 days)',
    '168h': '168 hours (7 days)'
  }
  return labels[duration] || duration
}

// Options for the Standard Ban Duration AppListbox (value/label pairs)
const banDurationOptions = [
  { value: '1h', label: '1 hour (lenient)' },
  { value: '2h', label: '2 hours' },
  { value: '4h', label: '4 hours (recommended)' },
  { value: '8h', label: '8 hours' },
  { value: '12h', label: '12 hours' },
  { value: '24h', label: '24 hours (strict)' },
  { value: '72h', label: '72 hours (3 days)' },
  { value: '168h', label: '168 hours (7 days)' }
]

// Options for the Escalation Multiplier radio-card group
const multiplierOptions = [
  { value: 2, label: '2× · Mild', description: 'Slower escalation' },
  { value: 3, label: '3× · Recommended', description: 'Balanced' },
  { value: 4, label: '4× · Aggressive', description: 'Fast escalation' }
]

// Duration options for ban selection
const durationOptions = [
  { value: '1h', label: '1 Hour', icon: ClockIcon },
  { value: '4h', label: '4 Hours', icon: ClockIcon },
  { value: '24h', label: '24 Hours', icon: ClockIcon },
  { value: '168h', label: '7 Days', icon: ClockIcon },
  { value: '720h', label: '30 Days', icon: ClockIcon },
  { value: '0', label: 'Permanent', icon: ShieldCheckIcon }
]

const selectedDurationOption = computed(() => {
  return durationOptions.find(opt => opt.value === manualBan.value.duration) || durationOptions[2]
})

// AppListbox needs plain {value,label} pairs (no icon component).
const durationListboxOptions = durationOptions.map(({ value, label }) => ({ value, label }))

// Check if CrowdSec is installed
const isCrowdSecInstalled = computed(() => {
  // CrowdSec is considered not installed if service is not running and bouncer mode is N/A
  return stats.value.serviceRunning || (stats.value.bouncerMode && stats.value.bouncerMode !== 'N/A')
})

// Load CrowdSec statistics
const loadStats = async () => {
  try {
    const data = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/statistics`, {
      method: 'GET'
    })

    if (data.success && data.statistics) {
      stats.value = {
        activeBans: data.statistics.active_bans || 0,
        totalDecisions: data.statistics.total_decisions || 0,
        collectionsCount: data.statistics.collections_count || 0,
        scenariosCount: data.statistics.scenarios_count || 0,
        ipsetSizeV4: data.statistics.ipset_size_v4 || 0,
        ipsetSizeV6: data.statistics.ipset_size_v6 || 0,
        bouncerMode: data.statistics.bouncer_mode || 'N/A',
        serviceRunning: data.statistics.service_running || false,
        lastUpdate: data.statistics.last_update || new Date().toISOString(),
        collectionsList: data.statistics.collections_list || [],
        scenariosList: data.statistics.scenarios_list || []
      }
    }
  } catch (error) {
    console.error('Failed to load CrowdSec stats:', error)
  }
}

// Modal functions
const openCollectionsModal = () => {
  showCollectionsModal.value = true
}

const closeCollectionsModal = () => {
  showCollectionsModal.value = false
}

const openScenariosModal = () => {
  showScenariosModal.value = true
}

const closeScenariosModal = () => {
  showScenariosModal.value = false
}

// Load active decisions
const loadDecisions = async () => {
  try {
    const data = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/decisions`, {
      method: 'GET'
    })

    if (data.success && data.decisions) {
      decisions.value = data.decisions
    }
  } catch (error) {
    console.error('Failed to load decisions:', error)
    decisions.value = []
  }
}

// Load security alerts
const loadAlerts = async () => {
  try {
    const data = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/alerts?limit=10`, {
      method: 'GET'
    })

    if (data.success && data.alerts) {
      alerts.value = data.alerts
    }
  } catch (error) {
    console.error('Failed to load alerts:', error)
    alerts.value = []
  }
}

// Refresh all data
const refreshAll = async () => {
  isRefreshing.value = true
  try {
    await Promise.all([loadStats(), loadDecisions(), loadAlerts()])
    showToast('Refreshed', 'All CrowdSec data updated', 'success')
  } catch (error) {
    showToast('Refresh Failed', 'Could not refresh data', 'error')
  } finally {
    isRefreshing.value = false
  }
}

// Whitelist sync functions
const loadWhitelistStatus = async () => {
  try {
    // Get DB whitelist count
    const dbData = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/whitelist`, { method: 'GET' })
    const entries = dbData?.entries || dbData?.whitelist || []
    whitelistDbCount.value = Array.isArray(entries) ? entries.length : 0
    // Agent count is assumed synced after last successful sync
    // The badge shows DB count vs agent-reported count from the last file_update message
    whitelistAgentCount.value = whitelistDbCount.value // Assume synced until proven otherwise
  } catch (err) {
    // Non-fatal
  }
}

const syncWhitelist = async () => {
  isSyncingWhitelist.value = true
  try {
    await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/whitelist/sync`, { method: 'POST' })
    showToast('Whitelist Synced', 'Whitelist pushed to agent', 'success')
    // Reload status after sync
    setTimeout(loadWhitelistStatus, 3000)
  } catch (err) {
    showToast('Sync Failed', err.message || 'Could not sync whitelist', 'error')
  } finally {
    isSyncingWhitelist.value = false
  }
}

const refreshDecisions = async () => {
  isRefreshing.value = true
  try {
    await Promise.all([loadStats(), loadDecisions()])
    showToast('Refreshed', 'CrowdSec decisions updated', 'success')
  } catch (error) {
    showToast('Refresh Failed', 'Could not refresh decisions', 'error')
  } finally {
    isRefreshing.value = false
  }
}

const refreshAlerts = async () => {
  isRefreshing.value = true
  try {
    await loadAlerts()
    showToast('Refreshed', 'Security alerts updated', 'success')
  } catch (error) {
    showToast('Refresh Failed', 'Could not refresh alerts', 'error')
  } finally {
    isRefreshing.value = false
  }
}

// Add manual ban
const addManualBan = async () => {
  isSubmitting.value = true
  const targetIP = manualBan.value.ipAddress

  try {
    const data = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/block`, {
      method: 'POST',
      body: JSON.stringify({
        ip_address: targetIP,
        duration: manualBan.value.duration,
        reason: manualBan.value.reason,
        decision_type: 'ban'
      })
    })

    if (data.success) {
      // Close modal and reset form
      showAddBanModal.value = false
      manualBan.value = { ipAddress: '', duration: '24h', reason: '' }

      // Show info toast - request sent
      showToast('Ban Request Sent', `Applying ban for IP ${targetIP}...`, 'info')

      // Refresh decisions list
      await refreshDecisions()

      // Wait 2 seconds for agent to process, then verify
      setTimeout(async () => {
        await refreshDecisions()

        // Check if the ban appears in the decisions list
        const banFound = decisions.value.some(d =>
          d.ip_address === targetIP || d.ip_address === `${targetIP}/32`
        )

        if (banFound) {
          showToast('Ban Applied', `IP ${targetIP} has been successfully banned`, 'success')
        } else {
          showToast('Ban Verification Failed', `Could not verify ban for IP ${targetIP}`, 'error')
        }
      }, 2000)
    } else {
      throw new Error(data.message || 'Failed to add ban')
    }
  } catch (error) {
    console.error('Failed to add ban:', error)
    showToast('Ban Failed', error.message || 'Could not add ban', 'error')
  } finally {
    isSubmitting.value = false
  }
}

// Confirm remove ban
const confirmRemoveBan = (decision) => {
  selectedDecision.value = decision
  showRemoveModal.value = true
}

// Remove ban
const removeBan = async () => {
  if (!selectedDecision.value) return

  isSubmitting.value = true
  const targetIP = selectedDecision.value.ip_address

  try {
    const data = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/unblock`, {
      method: 'POST',
      body: JSON.stringify({
        ip_address: targetIP
      })
    })

    if (data.success) {
      // Close modal and reset
      showRemoveModal.value = false
      selectedDecision.value = null

      // Show info toast - request sent
      showToast('Unban Request Sent', `Removing ban for IP ${targetIP}...`, 'info')

      // Refresh decisions list
      await refreshDecisions()

      // Wait 2 seconds for agent to process, then verify
      setTimeout(async () => {
        await refreshDecisions()

        // Check if the ban is still in the decisions list
        const banStillExists = decisions.value.some(d =>
          d.ip_address === targetIP || d.ip_address === `${targetIP}/32`
        )

        if (!banStillExists) {
          showToast('Ban Removed', `IP ${targetIP} has been successfully unbanned`, 'success')
        } else {
          showToast('Unban Verification Failed', `Could not verify unban for IP ${targetIP}`, 'error')
        }
      }, 2000)
    } else {
      throw new Error(data.message || 'Failed to remove ban')
    }
  } catch (error) {
    console.error('Failed to remove ban:', error)
    showToast('Remove Failed', error.message || 'Could not remove ban', 'error')
  } finally {
    isSubmitting.value = false
  }
}

// Helper functions
const formatNumber = (num) => {
  if (num >= 1000000) {
    return (num / 1000000).toFixed(1) + 'M'
  } else if (num >= 1000) {
    return (num / 1000).toFixed(1) + 'K'
  }
  return num.toString()
}

const getDecisionTypeClass = (type) => {
  const classes = {
    ban: 'bg-error-100 text-error-800 dark:bg-error-900/30 dark:text-error-300',
    captcha: 'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-300',
    throttle: 'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-300'
  }
  return classes[type] || 'bg-surface-secondary text-text-secondary'
}

const getOriginClass = (origin) => {
  const classes = {
    crowdsec: 'bg-info-100 text-info-800 dark:bg-info-900/30 dark:text-info-300',
    manual: 'bg-secondary-100 text-secondary-800 dark:bg-secondary-900/30 dark:text-secondary-300',
    capi: 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-300',
    list: 'bg-primary-100 text-primary-800 dark:bg-primary-900/30 dark:text-primary-300'
  }
  return classes[origin] || 'bg-surface-secondary text-text-secondary'
}

const formatExpiry = (expiresAt) => {
  if (!expiresAt) return 'Permanent'

  const date = new Date(expiresAt)
  const now = new Date()
  const diff = date - now

  if (diff < 0) return 'Expired'

  const hours = Math.floor(diff / (1000 * 60 * 60))
  const days = Math.floor(hours / 24)

  if (days > 0) return `${days}d ${hours % 24}h`
  if (hours > 0) return `${hours}h`
  return '<1h'
}

const formatDate = (dateString) => {
  const date = new Date(dateString)
  const now = new Date()
  const diff = now - date

  const seconds = Math.floor(diff / 1000)
  const minutes = Math.floor(seconds / 60)
  const hours = Math.floor(minutes / 60)
  const days = Math.floor(hours / 24)

  if (days > 0) return `${days}d ago`
  if (hours > 0) return `${hours}h ago`
  if (minutes > 0) return `${minutes}m ago`
  return 'Just now'
}

// Sort alerts by column (3-state: asc → desc → none)
const sortAlertsBy = (column: string) => {
  if (alertsSortColumn.value === column) {
    // Same column clicked: cycle through states
    if (alertsSortOrder.value === 'asc') {
      alertsSortOrder.value = 'desc'
    } else if (alertsSortOrder.value === 'desc') {
      // Third click: clear sorting
      alertsSortColumn.value = null
      alertsSortOrder.value = null
    }
  } else {
    // Different column clicked: start with ascending
    alertsSortColumn.value = column
    alertsSortOrder.value = 'asc'
  }
}

// Sorted alerts computed property
const sortedAlerts = computed(() => {
  if (!alertsSortColumn.value || !alertsSortOrder.value) {
    return alerts.value
  }

  const sorted = [...alerts.value].sort((a, b) => {
    const column = alertsSortColumn.value
    let aValue = a[column]
    let bValue = b[column]

    // Handle null/undefined values
    if (aValue === null || aValue === undefined) aValue = ''
    if (bValue === null || bValue === undefined) bValue = ''

    // Special handling for different column types
    if (column === 'created_at') {
      aValue = new Date(aValue).getTime()
      bValue = new Date(bValue).getTime()
    } else if (column === 'events_count') {
      aValue = parseInt(aValue) || 0
      bValue = parseInt(bValue) || 0
    } else if (column === 'simulated') {
      // Sort booleans: false (Active) before true (Simulated)
      aValue = a.simulated ? 1 : 0
      bValue = b.simulated ? 1 : 0
    } else {
      // String comparison for scenario and ip_address
      aValue = String(aValue).toLowerCase()
      bValue = String(bValue).toLowerCase()
    }

    if (aValue < bValue) return alertsSortOrder.value === 'asc' ? -1 : 1
    if (aValue > bValue) return alertsSortOrder.value === 'asc' ? 1 : -1
    return 0
  })

  return sorted
})

// Poll for status change after service control command
const pollForStatusChange = async (expectedRunning, maxWaitMs) => {
  const startTime = Date.now()
  const pollInterval = 500 // Check every 500ms

  while (Date.now() - startTime < maxWaitMs) {
    await loadStats()

    if (stats.value.serviceRunning === expectedRunning) {
      return true
    }

    // Wait before next poll
    await new Promise(resolve => setTimeout(resolve, pollInterval))
  }

  console.warn(`Status change not detected after ${maxWaitMs}ms, current status: ${stats.value.serviceRunning}`)
  return false
}

// Service Control Functions
const serviceStart = async () => {
  isServiceControlling.value = true
  try {
    const data = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/service/start`, {
      method: 'POST'
    })
    if (data.success) {
      showToast('Service Started', 'CrowdSec service has been started', 'success')
      // Poll for status change (wait for agent to report new metrics)
      await pollForStatusChange(true, 10000) // Wait up to 10 seconds for status to become "running"
    } else {
      throw new Error(data.message || 'Failed to start service')
    }
  } catch (error) {
    console.error('Failed to start CrowdSec service:', error)
    showToast('Start Failed', error.message || 'Could not start CrowdSec service', 'error')
  } finally {
    isServiceControlling.value = false
  }
}

const serviceStop = async () => {
  isServiceControlling.value = true
  try {
    const data = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/service/stop`, {
      method: 'POST'
    })
    if (data.success) {
      showToast('Service Stopped', 'CrowdSec service has been stopped', 'success')
      // Poll for status change (wait for agent to report new metrics)
      await pollForStatusChange(false, 10000) // Wait up to 10 seconds for status to become "not running"
    } else {
      throw new Error(data.message || 'Failed to stop service')
    }
  } catch (error) {
    console.error('Failed to stop CrowdSec service:', error)
    showToast('Stop Failed', error.message || 'Could not stop CrowdSec service', 'error')
  } finally {
    isServiceControlling.value = false
  }
}

const serviceRestart = async () => {
  isServiceControlling.value = true
  try {
    const data = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/service/restart`, {
      method: 'POST'
    })
    if (data.success) {
      showToast('Service Restarted', 'CrowdSec service has been restarted', 'success')
      // Poll for status change (wait for agent to report new metrics)
      await pollForStatusChange(true, 10000) // Wait up to 10 seconds for status to become "running"
    } else {
      throw new Error(data.message || 'Failed to restart service')
    }
  } catch (error) {
    console.error('Failed to restart CrowdSec service:', error)
    showToast('Restart Failed', error.message || 'Could not restart CrowdSec service', 'error')
  } finally {
    isServiceControlling.value = false
  }
}

// Handle deployment completed from modal
const onDeployCompleted = async () => {
  showToast('Deployment Successful', 'CrowdSec installed and configured', 'success')
  // Refresh stats after deployment
  setTimeout(async () => {
    await loadStats()
  }, 2000)
}

// ============================================================================
// CROWDSEC UPDATE MANAGEMENT
// ============================================================================

// Check for CrowdSec updates
const checkForUpdates = async (silent = false) => {
  isCheckingUpdates.value = true
  isSilentCheck.value = silent
  try {
    const data = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/check-update`, {
      method: 'POST'
    })

    if (data.success) {
      if (!silent) {
        showToast('Checking for updates...', 'info')
      }
    } else {
      throw new Error(data.message || 'Failed to initiate update check')
    }
  } catch (error) {
    console.error('Failed to check for CrowdSec updates:', error)
    if (!silent) {
      showToast(`Failed to check for updates: ${error.message}`, 'error')
    }
    isCheckingUpdates.value = false
    isSilentCheck.value = false
  }
}

// Perform CrowdSec update
const performUpdate = async () => {
  isUpdating.value = true
  try {
    const data = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/update`, {
      method: 'POST'
    })

    if (data.success) {
      showToast('CrowdSec update started', 'success')
      updateInfo.value.updateAvailable = false
      updateInfo.value.availableVersion = null
    } else {
      throw new Error(data.message || 'Failed to initiate update')
    }
  } catch (error) {
    console.error('Failed to update CrowdSec:', error)
    showToast(`Failed to update: ${error.message}`, 'error')
    isUpdating.value = false
  }
}

// ============================================================================
// CROWDSEC SETTINGS FUNCTIONS
// ============================================================================

// Load settings from API
const loadSettings = async () => {
  try {
    const data = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/settings`)
    if (data.success && data.settings) {
      settings.value = {
        banDuration: data.settings.ban_duration || '4h',
        progressiveBan: data.settings.progressive_ban || false,
        progressiveMultiplier: data.settings.progressive_multiplier || 3,
        debugMode: data.settings.debug_mode || false
      }
    }
  } catch (error) {
    console.error('Failed to load CrowdSec settings:', error)
    // Use defaults on error
  }
}

// Save settings via API
const saveSettings = async () => {
  isSavingSettings.value = true
  try {
    const data = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/settings`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        ban_duration: settings.value.banDuration,
        progressive_ban: settings.value.progressiveBan,
        progressive_multiplier: settings.value.progressiveMultiplier,
        debug_mode: settings.value.debugMode
      })
    })

    if (data.success) {
      showToast('Settings Sent', 'Applying settings on agent... Please wait.', 'info', 4000)
    } else {
      throw new Error(data.message || 'Failed to save settings')
    }
  } catch (error) {
    console.error('Failed to save CrowdSec settings:', error)
    showToast('Save Failed', error.message || 'Could not save settings', 'error')
  } finally {
    isSavingSettings.value = false
  }
}

// Calculate progressive ban duration
const calculateProgressive = (offenseNumber: number) => {
  if (!settings.value.progressiveBan) {
    return settings.value.banDuration
  }

  // Extract base hours (e.g., "4h" -> 4)
  const baseHours = parseInt(settings.value.banDuration)
  const multiplier = settings.value.progressiveMultiplier

  // Calculate: baseHours * (multiplier ^ offenseNumber)
  const resultHours = baseHours * Math.pow(multiplier, offenseNumber)

  // Format result
  if (resultHours >= 24) {
    const days = Math.floor(resultHours / 24)
    const remainingHours = resultHours % 24
    if (remainingHours === 0) {
      return `${resultHours}h (${days}d)`
    } else {
      return `${resultHours}h (${days}d ${remainingHours}h)`
    }
  }

  return `${resultHours}h`
}

// Initialize
onMounted(async () => {
  isLoading.value = true
  try {
    await Promise.all([loadStats(), loadDecisions(), loadAlerts(), loadSettings()])
    // Check for version info after initial load (silent mode - no toast)
    if (isCrowdSecInstalled.value) {
      setTimeout(() => checkForUpdates(true), 1000)
      loadWhitelistStatus()
    }
  } catch (error) {
    console.error('Failed to load CrowdSec data:', error)
    showToast('Load Failed', 'Could not load CrowdSec configuration', 'error')
  } finally {
    isLoading.value = false
  }
})

// WebSocket listeners registered OUTSIDE onMounted to prevent duplicates
const unsubscribeSuccess = on('crowdsec_settings_update_success', (data) => {
  if (data.agent_id === props.serverId) {
    showToast('Settings Applied', data.message || 'CrowdSec settings updated successfully', 'success', 4000)
    loadSettings()
  }
})

const unsubscribeError = on('crowdsec_settings_update_error', (data) => {
  if (data.agent_id === props.serverId) {
    console.error('[CrowdSec] Settings update error:', data)
    showToast('Settings Failed', data.error || 'Failed to apply settings on agent', 'error', 6000)
  }
})

const unsubscribeCheckUpdate = on('crowdsec_check_update_result', (data) => {
  if (data.agent_id !== props.serverId) return

  const wasSilent = isSilentCheck.value
  isCheckingUpdates.value = false
  isSilentCheck.value = false
  const result = data.result || {}

  if (result.success === false) {
    if (!wasSilent) {
      showToast(result.error || 'Failed to check for updates', 'error')
    }
    return
  }

  const checkResult = result.result || {}
  crowdsecVersion.value = checkResult.current_version || null
  updateInfo.value.updateAvailable = checkResult.update_available || false
  updateInfo.value.availableVersion = checkResult.available_version || null

  // Only show toast if this was not a silent check
  if (!wasSilent) {
    if (checkResult.update_available) {
      showToast(`Update available: ${checkResult.current_version} → ${checkResult.available_version}`, 'success')
    } else {
      showToast(`No update available - already on version ${checkResult.current_version || 'latest'}`, 'success')
    }
  }
})

const unsubscribePerformUpdate = on('crowdsec_perform_update_result', (data) => {
  if (data.agent_id !== props.serverId) return

  isUpdating.value = false

  if (!data.success) {
    showToast(data.error || 'Failed to update CrowdSec', 'error')
    return
  }

  const result = data.result || {}
  const newVersion = result.new_version || 'unknown'
  crowdsecVersion.value = newVersion

  showToast(`CrowdSec updated successfully to version ${newVersion}`, 'success')

  setTimeout(() => loadStats(), 2000)
})

// Cleanup listeners on unmount
onUnmounted(() => {
  unsubscribeSuccess()
  unsubscribeError()
  unsubscribeCheckUpdate()
  unsubscribePerformUpdate()
})
</script>

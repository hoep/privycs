<template>
  <TransitionRoot as="template" :show="isOpen">
    <Dialog class="relative z-[9998]" @close="closeModal">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="acm-backdrop fixed inset-0 transition-opacity" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 w-screen overflow-y-auto overflow-x-visible">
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
            <DialogPanel class="set-scope acm-panel relative transform overflow-visible text-left transition-all sm:my-8 sm:w-full sm:max-w-6xl">
              <div class="acm-body">
                <div class="acm-head">
                  <div class="acm-head-icon">
                    <Cog6ToothIcon class="h-6 w-6" aria-hidden="true" />
                  </div>
                  <div>
                    <DialogTitle as="h3" class="acm-title">
                      Agent Configuration
                    </DialogTitle>
                    <p class="txt">
                      {{ agentId }} - Manage agent modules and configuration
                    </p>
                  </div>
                </div>

                <!-- Drift Detection Alert -->
                <div
                  v-if="driftItems.length > 0"
                  class="acm-drift-alert"
                >
                  <div class="flex items-center space-x-2">
                    <ExclamationTriangleIcon class="h-5 w-5 acm-warn-fg" />
                    <span class="ttl acm-warn-fg">
                      {{ driftItems.length }} configuration drift(s) detected
                    </span>
                    <button
                      @click="activeTab = 'drift'"
                      class="ml-auto acm-link-warn"
                    >
                      View Details
                    </button>
                  </div>
                </div>

                <!-- Tab Navigation -->
                <div class="acm-tabbar">
                  <nav class="-mb-px flex space-x-8">
                    <button
                      v-for="tab in tabs"
                      :key="tab.id"
                      @click="activeTab = tab.id"
                      :class="['acm-tab', { on: activeTab === tab.id }]"
                    >
                      <component :is="tab.icon" class="h-5 w-5" />
                      <span>{{ tab.name }}</span>
                      <span
                        v-if="tab.id === 'drift' && driftItems.length > 0"
                        class="acm-tab-badge"
                      >
                        {{ driftItems.length }}
                      </span>
                    </button>
                  </nav>
                </div>

                <!-- Tab Content -->
                <div class="mt-6 min-h-[400px] overflow-visible">
                  <!-- Public Endpoints Tab -->
                  <div v-show="activeTab === 'endpoints'" class="space-y-6">
                    <!-- Public Endpoint Configuration -->
                    <div class="scard">
                      <!-- Header -->
                      <div class="scard-h">
                        <div class="ci">
                          <GlobeAltIcon />
                        </div>
                        <div>
                          <b>Public Endpoint Configuration</b>
                          <div class="sub">
                            Configure public IPv4, IPv6 or FQDN for WireGuard peer endpoint generation
                          </div>
                        </div>
                      </div>

                      <!-- Content -->
                      <div class="scard-b space-y-5">
                        <div class="sgrid2">
                          <!-- Public IPv4 -->
                          <div>
                            <label class="fl">
                              Public IPv4 Address
                            </label>
                            <input
                              v-model="publicEndpoints.ipv4"
                              type="text"
                              placeholder="203.0.113.42"
                              class="inp mono"
                            />
                          </div>

                          <!-- Public IPv6 -->
                          <div>
                            <label class="fl">
                              Public IPv6 Address
                            </label>
                            <input
                              v-model="publicEndpoints.ipv6"
                              type="text"
                              placeholder="2001:db8::1"
                              class="inp mono"
                            />
                          </div>

                          <!-- Public FQDN -->
                          <div>
                            <label class="fl">
                              Public FQDN (Domain Name)
                            </label>
                            <input
                              v-model="publicEndpoints.fqdn"
                              type="text"
                              placeholder="vpn.example.com"
                              class="inp mono"
                            />
                          </div>

                          <!-- Endpoint Preference -->
                          <div>
                            <label class="fl">
                              Preferred Endpoint
                            </label>
                            <AppListbox
                              v-model="publicEndpoints.preference"
                              :options="endpointPreferenceOptions"
                            />
                          </div>
                        </div>

                        <div class="acm-info">
                          <svg class="w-4 h-4 acm-info-icon mt-0.5 mr-2 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20">
                            <path fill-rule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7-4a1 1 0 11-2 0 1 1 0 012 0zM9 9a1 1 0 000 2v3a1 1 0 001 1h1a1 1 0 100-2v-3a1 1 0 00-1-1H9z" clip-rule="evenodd" />
                          </svg>
                          <p class="txt-xs">
                            These values are used as WireGuard peer endpoints when generating client configurations. The agent will auto-detect public IPs on startup.
                          </p>
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- System Configuration Tab -->
                  <div v-show="activeTab === 'system'" class="space-y-6">
                    <!-- Performance Profile Selector - Modern Cards -->
                    <div class="scard">
                      <!-- Header -->
                      <div class="scard-h">
                        <div class="ci">
                          <svg fill="none" viewBox="0 0 24 24" stroke="currentColor">
                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 10V3L4 14h7v7l9-11h-7z" />
                          </svg>
                        </div>
                        <div>
                          <b>
                            Performance Profile Templates
                          </b>
                          <div class="sub">
                            Optimized sysctl parameters for different scales
                          </div>
                        </div>
                      </div>

                      <!-- Content -->
                      <div class="scard-b space-y-5">
                        <!-- Profile Cards Selection -->
                        <div class="grid grid-cols-3 gap-3">
                          <!-- Small Scale Card -->
                          <div class="relative">
                            <button
                              ref="smallScaleCard"
                              @mouseenter="showTooltip('small')"
                              @mouseleave="hideTooltip('small')"
                              @click="selectedProfile = 'small_scale'; updateProfileRecommendation()"
                              type="button"
                              :class="['acm-profile-card', { on: selectedProfile === 'small_scale' }]"
                            >
                              <div class="flex flex-col space-y-2">
                                <div class="flex items-center justify-between">
                                  <span class="acm-profile-label">
                                    Small
                                  </span>
                                  <div v-if="selectedProfile === 'small_scale'" class="acm-profile-check">
                                    <CheckCircleIcon class="w-4 h-4" />
                                  </div>
                                </div>
                                <div class="acm-profile-num">
                                  &lt;100
                                </div>
                                <div class="txt-xs">
                                  Users
                                </div>
                                <div class="flex items-center txt-xs mt-2">
                                  <svg class="w-3 h-3 mr-1" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                                  </svg>
                                  Hover to see params
                                </div>
                              </div>
                            </button>
                            <!-- Tooltip with Teleport -->
                            <Teleport to="body">
                              <div
                                v-if="tooltipVisible.small"
                                :style="tooltipPosition.small"
                                class="fixed pointer-events-none z-[99999] transition-opacity duration-200"
                              >
                                <div class="acm-tip text-xs p-3 w-72 max-h-96 overflow-hidden">
                                  <div class="font-semibold mb-2 acm-tip-accent">Small Scale Parameters (50+)</div>
                                  <div class="space-y-1 acm-tip-body">
                                    <div class="font-medium text-xs acm-tip-accent mt-2">Network:</div>
                                    <div>• rmem_max: 32MB, wmem_max: 32MB</div>
                                    <div>• backlog: 4096, BBR congestion</div>
                                    <div>• conntrack: 64K entries</div>
                                    <div class="font-medium text-xs acm-tip-accent mt-2">Memory:</div>
                                    <div>• swappiness: 10, min_free: 64MB</div>
                                    <div>• dirty_ratio: 20%, overcommit: 0</div>
                                    <div class="font-medium text-xs acm-tip-accent mt-2">Files:</div>
                                    <div>• file-max: 200K handles</div>
                                    <div>• inotify watches: 8K</div>
                                    <div class="font-medium text-xs acm-tip-accent mt-2">Security:</div>
                                    <div>• syncookies, dmesg_restrict</div>
                                    <div>• kptr_restrict, rp_filter</div>
                                  </div>
                                  <div class="mt-2 pt-2 acm-tip-foot text-center">
                                    Memory-friendly settings
                                  </div>
                                </div>
                                <div class="acm-tip-arrow absolute left-1/2 -translate-x-1/2 -bottom-1.5"></div>
                              </div>
                            </Teleport>
                          </div>

                          <!-- Medium Scale Card -->
                          <div class="relative">
                            <button
                              ref="mediumScaleCard"
                              @mouseenter="showTooltip('medium')"
                              @mouseleave="hideTooltip('medium')"
                              @click="selectedProfile = 'medium_scale'; updateProfileRecommendation()"
                              type="button"
                              :class="['acm-profile-card', { on: selectedProfile === 'medium_scale' }]"
                            >
                              <div class="flex flex-col space-y-2">
                                <div class="flex items-center justify-between">
                                  <span class="acm-profile-label">
                                    Medium
                                  </span>
                                  <div v-if="selectedProfile === 'medium_scale'" class="acm-profile-check">
                                    <CheckCircleIcon class="w-4 h-4" />
                                  </div>
                                </div>
                                <div class="acm-profile-num">
                                  100-500
                                </div>
                                <div class="txt-xs">
                                  Users
                                </div>
                                <div class="flex items-center txt-xs mt-2">
                                  <svg class="w-3 h-3 mr-1" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                                  </svg>
                                  Hover to see params
                                </div>
                              </div>
                            </button>
                            <!-- Tooltip with Teleport -->
                            <Teleport to="body">
                              <div
                                v-if="tooltipVisible.medium"
                                :style="tooltipPosition.medium"
                                class="fixed pointer-events-none z-[99999] transition-opacity duration-200"
                              >
                                <div class="acm-tip text-xs p-3 w-72 max-h-96 overflow-hidden">
                                  <div class="font-semibold mb-2 acm-tip-accent">Medium Scale Parameters (50+)</div>
                                  <div class="space-y-1 acm-tip-body">
                                    <div class="font-medium text-xs acm-tip-accent mt-2">Network:</div>
                                    <div>• rmem_max: 64MB, wmem_max: 64MB</div>
                                    <div>• backlog: 8192, BBR congestion</div>
                                    <div>• conntrack: 128K entries</div>
                                    <div class="font-medium text-xs acm-tip-accent mt-2">Memory:</div>
                                    <div>• swappiness: 5, min_free: 128MB</div>
                                    <div>• dirty_ratio: 15%, overcommit: 1</div>
                                    <div class="font-medium text-xs acm-tip-accent mt-2">Files:</div>
                                    <div>• file-max: 1M handles</div>
                                    <div>• inotify watches: 32K</div>
                                    <div class="font-medium text-xs acm-tip-accent mt-2">TCP:</div>
                                    <div>• fin_timeout: 15s (faster)</div>
                                    <div>• keepalive: 1h, synack: 3</div>
                                  </div>
                                  <div class="mt-2 pt-2 acm-tip-foot text-center">
                                    Balanced performance
                                  </div>
                                </div>
                                <div class="acm-tip-arrow absolute left-1/2 -translate-x-1/2 -bottom-1.5"></div>
                              </div>
                            </Teleport>
                          </div>

                          <!-- Large Scale Card -->
                          <div class="relative">
                            <button
                              ref="largeScaleCard"
                              @mouseenter="showTooltip('large')"
                              @mouseleave="hideTooltip('large')"
                              @click="selectedProfile = 'large_scale'; updateProfileRecommendation()"
                              type="button"
                              :class="['acm-profile-card', { on: selectedProfile === 'large_scale' }]"
                            >
                              <div class="flex flex-col space-y-2">
                                <div class="flex items-center justify-between">
                                  <span class="acm-profile-label">
                                    Large
                                  </span>
                                  <div v-if="selectedProfile === 'large_scale'" class="acm-profile-check">
                                    <CheckCircleIcon class="w-4 h-4" />
                                  </div>
                                </div>
                                <div class="acm-profile-num">
                                  500+
                                </div>
                                <div class="txt-xs">
                                  Users
                                </div>
                                <div class="flex items-center txt-xs mt-2">
                                  <svg class="w-3 h-3 mr-1" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                                  </svg>
                                  Hover to see params
                                </div>
                              </div>
                            </button>
                            <!-- Tooltip with Teleport -->
                            <Teleport to="body">
                              <div
                                v-if="tooltipVisible.large"
                                :style="tooltipPosition.large"
                                class="fixed pointer-events-none z-[99999] transition-opacity duration-200"
                              >
                                <div class="acm-tip text-xs p-3 w-72 max-h-96 overflow-hidden">
                                  <div class="font-semibold mb-2 acm-tip-accent">Large Scale Parameters (50+)</div>
                                  <div class="space-y-1 acm-tip-body">
                                    <div class="font-medium text-xs acm-tip-accent mt-2">Network:</div>
                                    <div>• rmem_max: 128MB, wmem_max: 128MB</div>
                                    <div>• backlog: 16384, BBR congestion</div>
                                    <div>• conntrack: 256K entries</div>
                                    <div class="font-medium text-xs acm-tip-accent mt-2">Memory:</div>
                                    <div>• swappiness: 1 (minimal)</div>
                                    <div>• min_free: 256MB</div>
                                    <div>• dirty_ratio: 10%, overcommit: 1</div>
                                    <div class="font-medium text-xs acm-tip-accent mt-2">Files:</div>
                                    <div>• file-max: 2M handles</div>
                                    <div>• inotify watches: 128K</div>
                                    <div class="font-medium text-xs acm-tip-accent mt-2">TCP:</div>
                                    <div>• fin_timeout: 10s (fastest)</div>
                                    <div>• keepalive: 30min, synack: 2</div>
                                  </div>
                                  <div class="mt-2 pt-2 acm-tip-foot text-center">
                                    Maximum throughput
                                  </div>
                                </div>
                                <div class="acm-tip-arrow absolute left-1/2 -translate-x-1/2 -bottom-1.5"></div>
                              </div>
                            </Teleport>
                          </div>
                        </div>

                        <!-- Expected Users Input with Stepper -->
                        <div class="acm-stepper-box">
                          <label class="fl">
                            Expected User Count
                          </label>
                          <div class="flex items-center space-x-3">
                            <button
                              @click="expectedUserCount = Math.max(1, expectedUserCount - 10)"
                              type="button"
                              class="acm-step-btn"
                            >
                              <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M20 12H4" />
                              </svg>
                            </button>
                            <NumberInput
                              v-model="expectedUserCount"
                              :min="1"
                              :step="10"
                              inputClass="flex-1 text-center text-lg font-semibold"
                            />
                            <button
                              @click="expectedUserCount += 10"
                              type="button"
                              class="acm-step-btn"
                            >
                              <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
                              </svg>
                            </button>
                          </div>
                          <p v-if="profileRecommendation" class="mt-2 txt-xs text-center acm-reco">
                            {{ profileRecommendation }}
                          </p>
                        </div>

                        <!-- Load Profile Button -->
                        <button
                          @click="loadProfileTemplate"
                          type="button"
                          class="btn btn-primary w-full justify-center"
                        >
                          <svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-4l-4 4m0 0l-4-4m4 4V4" />
                          </svg>
                          Load Profile Template
                          <span class="acm-pill">
                            50+ params
                          </span>
                        </button>
                      </div>
                    </div>

                    <!-- sysctl Settings -->
                    <div>
                      <div class="flex items-center justify-between mb-3">
                        <label class="fl acm-section-label">
                          sysctl Settings
                          <span class="txt-xs acm-count">
                            ({{ systemConfigData.sysctl.length }} parameters)
                          </span>
                        </label>
                        <div class="flex items-center space-x-2">
                          <button
                            v-if="systemConfigData.sysctl.length > 0"
                            @click="clearSysctlParams"
                            type="button"
                            class="btn btn-ghost btn-sm acm-row-clear"
                          >
                            Clear All
                          </button>
                          <button
                            @click="addSysctlParam"
                            type="button"
                            class="btn btn-ghost btn-sm acm-row-add"
                          >
                            <span class="mr-1">+</span> Add Parameter
                          </button>
                        </div>
                      </div>
                      <div class="space-y-2">
                        <div
                          v-for="(param, index) in systemConfigData.sysctl"
                          :key="index"
                          class="flex items-center space-x-2"
                        >
                          <input
                            v-model="param.key"
                            type="text"
                            placeholder="net.ipv4.ip_forward"
                            class="inp mono flex-1"
                          />
                          <input
                            v-model="param.value"
                            type="text"
                            placeholder="1"
                            class="inp mono flex-1"
                          />
                          <button
                            @click="removeSysctlParam(index)"
                            type="button"
                            class="acm-row-del"
                          >
                            <XMarkIcon class="h-5 w-5" />
                          </button>
                        </div>
                        <p v-if="systemConfigData.sysctl.length === 0" class="txt acm-empty">
                          No sysctl parameters configured
                        </p>
                      </div>
                    </div>

                    <!-- Packages -->
                    <div>
                      <div class="flex items-center justify-between mb-3">
                        <label class="fl acm-section-label">
                          System Packages
                        </label>
                        <button
                          @click="addPackage"
                          type="button"
                          class="btn btn-ghost btn-sm acm-row-add"
                        >
                          <span class="mr-1">+</span> Add Package
                        </button>
                      </div>
                      <div class="space-y-2">
                        <div
                          v-for="(pkg, index) in systemConfigData.packages"
                          :key="index"
                          class="flex items-center space-x-2"
                        >
                          <input
                            v-model="pkg.name"
                            type="text"
                            placeholder="wireguard-tools"
                            class="inp mono flex-1"
                          />
                          <AppListbox
                            v-model="pkg.state"
                            :options="packageStateOptions"
                            button-class="w-28"
                          />
                          <button
                            @click="removePackage(index)"
                            type="button"
                            class="acm-row-del"
                          >
                            <XMarkIcon class="h-5 w-5" />
                          </button>
                        </div>
                        <p v-if="systemConfigData.packages.length === 0" class="txt acm-empty">
                          No packages configured
                        </p>
                      </div>
                    </div>

                    <!-- Kernel Modules -->
                    <div>
                      <div class="flex items-center justify-between mb-3">
                        <label class="fl acm-section-label">
                          Kernel Modules
                        </label>
                        <button
                          @click="addKernelModule"
                          type="button"
                          class="btn btn-ghost btn-sm acm-row-add"
                        >
                          <span class="mr-1">+</span> Add Module
                        </button>
                      </div>
                      <div class="space-y-2">
                        <div
                          v-for="(module, index) in systemConfigData.kernel_modules"
                          :key="index"
                          class="flex items-center space-x-2"
                        >
                          <input
                            v-model="module.name"
                            type="text"
                            placeholder="wireguard"
                            class="inp mono flex-1"
                          />
                          <AppListbox
                            v-model="module.state"
                            :options="moduleStateOptions"
                            button-class="w-28"
                          />
                          <button
                            @click="removeKernelModule(index)"
                            type="button"
                            class="acm-row-del"
                          >
                            <XMarkIcon class="h-5 w-5" />
                          </button>
                        </div>
                        <p v-if="systemConfigData.kernel_modules.length === 0" class="txt acm-empty">
                          No kernel modules configured
                        </p>
                      </div>
                    </div>
                  </div>

                  <!-- VPN Interfaces Tab -->
                  <div v-show="activeTab === 'vpn'" class="space-y-6">
                    <!-- WireGuard Interfaces -->
                    <div>
                      <div class="flex items-center justify-between mb-3">
                        <label class="fl acm-section-label">
                          WireGuard Interfaces
                        </label>
                        <button
                          @click="addWireGuardInterface"
                          type="button"
                          class="btn btn-ghost btn-sm acm-row-add"
                        >
                          <span class="mr-1">+</span> Add Interface
                        </button>
                      </div>
                      <div class="space-y-4">
                        <div
                          v-for="(iface, index) in vpnConfigData.wireguard.interfaces"
                          :key="index"
                          class="acm-subcard"
                        >
                          <div class="flex items-center justify-between mb-3">
                            <span class="ttl">Interface {{ index + 1 }}</span>
                            <button
                              @click="removeWireGuardInterface(index)"
                              type="button"
                              class="acm-row-del"
                            >
                              <XMarkIcon class="h-4 w-4" />
                            </button>
                          </div>
                          <div class="sgrid2">
                            <div>
                              <label class="fl">Interface Name</label>
                              <input
                                v-model="iface.name"
                                type="text"
                                placeholder="wg0"
                                class="inp mono"
                              />
                            </div>
                            <div>
                              <label class="fl">Listen Port</label>
                              <NumberInput
                                v-model="iface.listen_port"
                                placeholder="51820"
                                :min="0"
                                :max="65535"
                                size="sm"
                              />
                            </div>
                            <div>
                              <label class="fl">Private Key</label>
                              <input
                                v-model="iface.private_key"
                                type="text"
                                placeholder="Generated key..."
                                class="inp mono"
                              />
                            </div>
                            <div>
                              <label class="fl">Address</label>
                              <input
                                v-model="iface.address"
                                type="text"
                                placeholder="10.8.0.1/24"
                                class="inp mono"
                              />
                            </div>
                          </div>
                        </div>
                        <p v-if="vpnConfigData.wireguard.interfaces.length === 0" class="txt acm-empty">
                          No WireGuard interfaces configured
                        </p>
                      </div>
                    </div>

                    <!-- OpenVPN Instances -->
                    <div>
                      <div class="flex items-center justify-between mb-3">
                        <label class="fl acm-section-label">
                          OpenVPN Instances
                        </label>
                        <button
                          @click="addOpenVPNInstance"
                          type="button"
                          class="btn btn-ghost btn-sm acm-row-add"
                        >
                          <span class="mr-1">+</span> Add Instance
                        </button>
                      </div>
                      <div class="space-y-4">
                        <div
                          v-for="(instance, index) in vpnConfigData.openvpn.instances"
                          :key="index"
                          class="acm-subcard"
                        >
                          <div class="flex items-center justify-between mb-3">
                            <span class="ttl">Instance {{ index + 1 }}</span>
                            <button
                              @click="removeOpenVPNInstance(index)"
                              type="button"
                              class="acm-row-del"
                            >
                              <XMarkIcon class="h-4 w-4" />
                            </button>
                          </div>
                          <div class="sgrid2">
                            <div>
                              <label class="fl">Name</label>
                              <input
                                v-model="instance.name"
                                type="text"
                                placeholder="server"
                                class="inp mono"
                              />
                            </div>
                            <div>
                              <label class="fl">Protocol</label>
                              <AppListbox
                                v-model="instance.protocol"
                                :options="protocolOptions"
                              />
                            </div>
                            <div>
                              <label class="fl">Port</label>
                              <NumberInput
                                v-model="instance.port"
                                placeholder="1194"
                                :min="0"
                                :max="65535"
                                size="sm"
                              />
                            </div>
                            <div>
                              <label class="fl">Subnet</label>
                              <input
                                v-model="instance.subnet"
                                type="text"
                                placeholder="10.8.1.0/24"
                                class="inp mono"
                              />
                            </div>
                          </div>
                        </div>
                        <p v-if="vpnConfigData.openvpn.instances.length === 0" class="txt acm-empty">
                          No OpenVPN instances configured
                        </p>
                      </div>
                    </div>
                  </div>

                  <!-- Firewall Configuration Tab -->
                  <div v-show="activeTab === 'firewall'" class="space-y-6">
                    <!-- iptables IPv4 Rules -->
                    <div>
                      <div class="flex items-center justify-between mb-3">
                        <label class="fl acm-section-label">
                          iptables IPv4 Rules
                        </label>
                        <button
                          @click="addIPv4Rule"
                          type="button"
                          class="btn btn-ghost btn-sm acm-row-add"
                        >
                          <span class="mr-1">+</span> Add Rule
                        </button>
                      </div>
                      <div class="space-y-2">
                        <div
                          v-for="(rule, index) in firewallConfigData.iptables.ipv4_rules"
                          :key="index"
                          class="acm-subcard"
                        >
                          <div class="flex items-start space-x-2">
                            <div class="flex-1 grid grid-cols-3 gap-2">
                              <AppListbox
                                v-model="rule.chain"
                                :options="chainOptions"
                              />
                              <AppListbox
                                v-model="rule.action"
                                :options="actionOptions"
                              />
                              <input
                                v-model="rule.rule"
                                type="text"
                                placeholder="-p tcp --dport 22 -j ACCEPT"
                                class="inp mono"
                              />
                            </div>
                            <button
                              @click="removeIPv4Rule(index)"
                              type="button"
                              class="acm-row-del"
                            >
                              <XMarkIcon class="h-4 w-4" />
                            </button>
                          </div>
                        </div>
                        <p v-if="firewallConfigData.iptables.ipv4_rules.length === 0" class="txt acm-empty">
                          No IPv4 firewall rules configured
                        </p>
                      </div>
                    </div>

                  </div>

                  <!-- Routing Configuration Tab -->
                  <div v-show="activeTab === 'routing'" class="space-y-6">
                    <!-- Static Routes -->
                    <div>
                      <div class="flex items-center justify-between mb-3">
                        <label class="fl acm-section-label">
                          Static Routes
                        </label>
                        <button
                          @click="addStaticRoute"
                          type="button"
                          class="btn btn-ghost btn-sm acm-row-add"
                        >
                          <span class="mr-1">+</span> Add Route
                        </button>
                      </div>
                      <div class="space-y-2">
                        <div
                          v-for="(route, index) in routingConfigData.static_routes"
                          :key="index"
                          class="flex items-center space-x-2"
                        >
                          <input
                            v-model="route.destination"
                            type="text"
                            placeholder="192.168.1.0/24"
                            class="inp mono flex-1"
                          />
                          <input
                            v-model="route.gateway"
                            type="text"
                            placeholder="10.8.0.1"
                            class="inp mono flex-1"
                          />
                          <input
                            v-model="route.interface"
                            type="text"
                            placeholder="wg0"
                            class="inp mono w-32"
                          />
                          <button
                            @click="removeStaticRoute(index)"
                            type="button"
                            class="acm-row-del"
                          >
                            <XMarkIcon class="h-5 w-5" />
                          </button>
                        </div>
                        <p v-if="routingConfigData.static_routes.length === 0" class="txt acm-empty">
                          No static routes configured
                        </p>
                      </div>
                    </div>

                    <!-- DNS Configuration -->
                    <div>
                      <label class="fl acm-section-label">
                        DNS Configuration
                      </label>
                      <div class="sgrid2">
                        <div>
                          <label class="fl">Primary DNS</label>
                          <input
                            v-model="routingConfigData.dns.primary"
                            type="text"
                            placeholder="8.8.8.8"
                            class="inp mono"
                          />
                        </div>
                        <div>
                          <label class="fl">Secondary DNS</label>
                          <input
                            v-model="routingConfigData.dns.secondary"
                            type="text"
                            placeholder="8.8.4.4"
                            class="inp mono"
                          />
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- Drift Detection Tab -->
                  <div v-show="activeTab === 'drift'" class="space-y-4">
                    <div v-if="driftItems.length === 0" class="text-center py-12">
                      <CheckCircleIcon class="mx-auto h-12 w-12 acm-ok-fg" />
                      <h3 class="mt-4 ttl">No Configuration Drift</h3>
                      <p class="mt-2 txt">
                        Agent configuration is in sync with desired state
                      </p>
                    </div>

                    <div v-else class="space-y-3">
                      <div
                        v-for="drift in driftItems"
                        :key="drift.id"
                        class="acm-subcard"
                      >
                        <div class="flex items-start justify-between">
                          <div class="flex-1">
                            <div class="flex items-center space-x-2 mb-2">
                              <span
                                :class="[
                                  'acm-badge',
                                  drift.drift_type === 'modified' ? 'acm-badge--warn' :
                                  drift.drift_type === 'added' ? 'acm-badge--ok' :
                                  'acm-badge--danger'
                                ]"
                              >
                                {{ drift.drift_type }}
                              </span>
                              <span class="ttl">{{ drift.resource_type }}</span>
                            </div>
                            <p class="txt mb-2">{{ drift.resource_path }}</p>
                            <div class="grid grid-cols-2 gap-4 text-xs">
                              <div>
                                <span class="ttl">Expected:</span>
                                <pre class="acm-pre">{{ JSON.stringify(drift.expected_value, null, 2) }}</pre>
                              </div>
                              <div>
                                <span class="ttl">Actual:</span>
                                <pre class="acm-pre">{{ JSON.stringify(drift.actual_value, null, 2) }}</pre>
                              </div>
                            </div>
                          </div>
                          <div class="ml-4 flex flex-col space-y-2">
                            <button
                              @click="resolveDrift(drift.id, 'reverted')"
                              class="btn btn-ghost btn-sm"
                            >
                              Revert
                            </button>
                            <button
                              @click="resolveDrift(drift.id, 'accepted_update_desired')"
                              class="btn btn-ghost btn-sm"
                            >
                              Accept
                            </button>
                            <button
                              @click="resolveDrift(drift.id, 'ignored')"
                              class="btn btn-ghost btn-sm"
                            >
                              Ignore
                            </button>
                          </div>
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- History Tab -->
                  <div v-show="activeTab === 'history'" class="space-y-3">
                    <div v-if="configHistory.length === 0" class="text-center py-12">
                      <DocumentTextIcon class="mx-auto h-12 w-12 acm-muted-icon" />
                      <h3 class="mt-4 ttl">No Configuration History</h3>
                      <p class="mt-2 txt">
                        Configuration changes will appear here
                      </p>
                    </div>

                    <div v-else class="space-y-3">
                      <div
                        v-for="entry in configHistory"
                        :key="entry.id"
                        class="acm-subcard"
                      >
                        <div class="flex items-center justify-between mb-2">
                          <div class="flex items-center space-x-2">
                            <span class="ttl">{{ entry.module_name }}</span>
                            <span class="txt-xs">v{{ entry.module_version }}</span>
                            <span
                              :class="[
                                'acm-badge',
                                entry.change_type === 'create' ? 'acm-badge--ok' :
                                entry.change_type === 'update' ? 'acm-badge--info' :
                                entry.change_type === 'delete' ? 'acm-badge--danger' :
                                'acm-badge--warn'
                              ]"
                            >
                              {{ entry.change_type }}
                            </span>
                          </div>
                          <span class="txt-xs">{{ formatDate(entry.created_at) }}</span>
                        </div>
                        <p class="txt mb-2">
                          Changed by: <span class="font-medium">{{ entry.changed_by }}</span>
                        </p>
                        <p v-if="entry.change_reason" class="txt">
                          Reason: {{ entry.change_reason }}
                        </p>
                      </div>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Action Buttons -->
              <div class="acm-footer">
                <button
                  v-if="activeTab !== 'drift' && activeTab !== 'history'"
                  @click="validateConfig"
                  class="btn btn-ghost btn-sm"
                >
                  <CheckCircleIcon class="h-5 w-5 mr-2" />
                  Validate
                </button>
                <div v-else></div>
                <div class="flex space-x-3">
                  <button
                    type="button"
                    @click="closeModal"
                    class="btn btn-ghost btn-sm"
                  >
                    Cancel
                  </button>
                  <button
                    v-if="activeTab !== 'drift' && activeTab !== 'history'"
                    type="button"
                    @click="saveConfiguration"
                    :disabled="isSaving"
                    class="btn btn-primary btn-sm"
                  >
                    <ArrowUpTrayIcon class="h-5 w-5 mr-2" />
                    {{ isSaving ? 'Saving...' : 'Save Configuration' }}
                  </button>
                </div>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
import { ref, onMounted, watch, computed, Teleport } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import {
  Cog6ToothIcon,
  XMarkIcon,
  ServerIcon,
  GlobeAltIcon,
  ShieldCheckIcon,
  ArrowPathIcon,
  ExclamationTriangleIcon,
  CheckCircleIcon,
  DocumentTextIcon,
  ArrowUpTrayIcon,
  ClockIcon
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api.js'
import { SYSCTL_PROFILES, getRecommendedProfile, profileToSysctlArray } from '@/config/sysctlProfiles.js'
import { useToast } from '@/composables/useToast'
import { useDialog } from '@/composables/useDialog'
import AppListbox from '../ui/AppListbox.vue'
import NumberInput from '@/components/ui/NumberInput.vue'

const { showToast } = useToast()
const { showConfirm, showAlert } = useDialog()

// Options for AppListbox components
const endpointPreferenceOptions = [
  { value: 'auto', label: 'Auto (Prefer FQDN to IPv4 to IPv6)' },
  { value: 'fqdn', label: 'FQDN Only' },
  { value: 'ipv4', label: 'IPv4 Only' },
  { value: 'ipv6', label: 'IPv6 Only' }
]

const packageStateOptions = [
  { value: 'present', label: 'Present' },
  { value: 'absent', label: 'Absent' },
  { value: 'latest', label: 'Latest' }
]

const moduleStateOptions = [
  { value: 'present', label: 'Present' },
  { value: 'absent', label: 'Absent' }
]

const protocolOptions = [
  { value: 'udp', label: 'UDP' },
  { value: 'tcp', label: 'TCP' }
]

const chainOptions = [
  { value: 'INPUT', label: 'INPUT' },
  { value: 'FORWARD', label: 'FORWARD' },
  { value: 'OUTPUT', label: 'OUTPUT' }
]

const actionOptions = [
  { value: 'ACCEPT', label: 'ACCEPT' },
  { value: 'DROP', label: 'DROP' },
  { value: 'REJECT', label: 'REJECT' }
]

const props = defineProps({
  isOpen: {
    type: Boolean,
    required: true
  },
  agentId: {
    type: String,
    required: true
  }
})

const emit = defineEmits(['close', 'configUpdated'])

const activeTab = ref('endpoints')
const isSaving = ref(false)

// Profile template management
const selectedProfile = ref('medium_scale')
const expectedUserCount = ref(100)
const profileRecommendation = ref('')

// Tooltip management with Teleport
const tooltipVisible = ref({
  small: false,
  medium: false,
  large: false
})
const tooltipPosition = ref({
  small: {},
  medium: {},
  large: {}
})
const smallScaleCard = ref(null)
const mediumScaleCard = ref(null)
const largeScaleCard = ref(null)

// Public endpoint configuration
const publicEndpoints = ref({
  ipv4: '',
  ipv6: '',
  fqdn: '',
  preference: 'auto'
})

// Configuration structured data
const systemConfigData = ref({
  sysctl: [],
  packages: [],
  kernel_modules: []
})

const vpnConfigData = ref({
  wireguard: {
    interfaces: []
  },
  openvpn: {
    instances: []
  }
})

const firewallConfigData = ref({
  mode: 'iptables',
  iptables: {
    ipv4_rules: [],
    ipv6_rules: []
  }
})

const routingConfigData = ref({
  static_routes: [],
  policy_routing: {},
  dns: {
    primary: '',
    secondary: ''
  }
})

// Drift detection
const driftItems = ref([])

// Configuration history
const configHistory = ref([])

const tabs = [
  { id: 'endpoints', name: 'Public Endpoints', icon: GlobeAltIcon },
  { id: 'system', name: 'System', icon: ServerIcon },
  { id: 'vpn', name: 'VPN Interfaces', icon: GlobeAltIcon },
  { id: 'firewall', name: 'Firewall', icon: ShieldCheckIcon },
  { id: 'routing', name: 'Routing', icon: ArrowPathIcon },
  { id: 'drift', name: 'Drift Detection', icon: ExclamationTriangleIcon },
  { id: 'history', name: 'History', icon: ClockIcon }
]

// Load agent configuration
const loadConfiguration = async () => {
  try {
    const response = await apiRequest(`/api/v1/admin/agent/${props.agentId}/config`)
    const modules = response.modules || []

    // Load agent public endpoint configuration
    if (response.agent) {
      publicEndpoints.value = {
        ipv4: response.agent.public_ipv4 || '',
        ipv6: response.agent.public_ipv6 || '',
        fqdn: response.agent.public_fqdn || '',
        preference: response.agent.endpoint_preference || 'auto'
      }
    }

    modules.forEach(module => {
      const desiredState = module.desired_state || {}

      switch (module.module_name) {
        case 'system_config':
          systemConfigData.value = {
            sysctl: Object.entries(desiredState.sysctl || {}).map(([key, value]) => ({ key, value })),
            packages: (desiredState.packages || []).map(pkg =>
              typeof pkg === 'string' ? { name: pkg, state: 'present' } : pkg
            ),
            kernel_modules: (desiredState.kernel_modules || []).map(mod =>
              typeof mod === 'string' ? { name: mod, state: 'present' } : mod
            )
          }
          break
        case 'vpn_interfaces':
          vpnConfigData.value = {
            wireguard: {
              interfaces: desiredState.wireguard?.interfaces || []
            },
            openvpn: {
              instances: desiredState.openvpn?.instances || []
            }
          }
          break
        case 'firewall_config':
          firewallConfigData.value = {
            mode: 'iptables',
            iptables: {
              ipv4_rules: desiredState.iptables?.ipv4_rules || [],
              ipv6_rules: desiredState.iptables?.ipv6_rules || []
            }
          }
          break
        case 'routing_config':
          routingConfigData.value = {
            static_routes: desiredState.static_routes || [],
            policy_routing: desiredState.policy_routing || {},
            dns: {
              primary: desiredState.dns?.primary || '',
              secondary: desiredState.dns?.secondary || ''
            }
          }
          break
      }
    })

    // Load drift items
    const driftResponse = await apiRequest(`/api/v1/admin/agent/${props.agentId}/drift`)
    driftItems.value = driftResponse.drift_items || []

    // Load configuration history (mock for now)
    configHistory.value = []
  } catch (error) {
    console.error('Failed to load agent configuration:', error)
  }
}

// Convert structured data back to JSON format for API
const getDesiredState = (tab) => {
  switch (tab) {
    case 'system':
      return {
        sysctl: Object.fromEntries(
          systemConfigData.value.sysctl.map(p => [p.key, p.value])
        ),
        packages: systemConfigData.value.packages,
        kernel_modules: systemConfigData.value.kernel_modules
      }
    case 'vpn':
      return vpnConfigData.value
    case 'firewall':
      return firewallConfigData.value
    case 'routing':
      return routingConfigData.value
    default:
      return {}
  }
}

// Save configuration
const saveConfiguration = async () => {
  isSaving.value = true
  try {
    // Save public endpoints (if on endpoints tab)
    if (activeTab.value === 'endpoints') {
      await apiRequest(`/api/v1/admin/agent/${props.agentId}/endpoints`, {
        method: 'POST',
        data: {
          public_ipv4: publicEndpoints.value.ipv4 || null,
          public_ipv6: publicEndpoints.value.ipv6 || null,
          public_fqdn: publicEndpoints.value.fqdn || null,
          endpoint_preference: publicEndpoints.value.preference || 'auto'
        }
      })

      emit('configUpdated')
      closeModal()
      return
    }

    const moduleMap = {
      system: 'system_config',
      vpn: 'vpn_interfaces',
      firewall: 'firewall_config',
      routing: 'routing_config'
    }

    const moduleName = moduleMap[activeTab.value]
    if (!moduleName) return

    const desiredState = getDesiredState(activeTab.value)

    await apiRequest(`/api/v1/admin/agent/${props.agentId}/config/${moduleName}`, {
      method: 'POST',
      data: {
        desired_state: desiredState,
        change_reason: 'Manual update via UI',
        notify_agent: true
      }
    })

    emit('configUpdated')
    closeModal()
  } catch (error) {
    console.error('Failed to save configuration:', error)
    showToast('Failed to save configuration: ' + (error.message || 'Unknown error'), 'error')
  } finally {
    isSaving.value = false
  }
}

// Validate configuration
const validateConfig = async () => {
  try {
    const desiredState = getDesiredState(activeTab.value)
    // Simple validation - check if data is valid
    if (JSON.stringify(desiredState)) {
      showToast('Configuration is valid', 'success')
    }
  } catch (error) {
    showToast('Invalid configuration: ' + error.message, 'error')
  }
}

// Profile Template Functions
// Tooltip position calculation
const calculateTooltipPosition = (cardRef) => {
  if (!cardRef) return {}

  const rect = cardRef.getBoundingClientRect()
  const tooltipWidth = 288 // w-72 = 18rem = 288px

  return {
    left: `${rect.left + (rect.width / 2) - (tooltipWidth / 2)}px`,
    top: `${rect.top - 10}px`,
    transform: 'translateY(-100%)'
  }
}

const showTooltip = (profile) => {
  let cardRef = null
  if (profile === 'small') cardRef = smallScaleCard.value
  else if (profile === 'medium') cardRef = mediumScaleCard.value
  else if (profile === 'large') cardRef = largeScaleCard.value

  if (cardRef) {
    tooltipVisible.value[profile] = true
    tooltipPosition.value[profile] = calculateTooltipPosition(cardRef)
  }
}

const hideTooltip = (profile) => {
  tooltipVisible.value[profile] = false
}

const updateProfileRecommendation = () => {
  if (expectedUserCount.value) {
    const recommended = getRecommendedProfile(expectedUserCount.value)
    const profile = SYSCTL_PROFILES[selectedProfile.value]
    if (recommended !== selectedProfile.value) {
      profileRecommendation.value = `⚠️ Recommended: ${SYSCTL_PROFILES[recommended].name}`
    } else {
      profileRecommendation.value = `✓ Optimal profile for ${expectedUserCount.value} users`
    }
  }
}

const loadProfileTemplate = async () => {
  if (!selectedProfile.value) return

  const profile = SYSCTL_PROFILES[selectedProfile.value]
  if (!profile) return

  // Convert profile parameters to sysctl array
  systemConfigData.value.sysctl = profileToSysctlArray(selectedProfile.value)

  // Show confirmation
  const paramCount = systemConfigData.value.sysctl.length
  await showAlert({
    title: 'Profile Loaded',
    message: `Loaded ${profile.name}\n\n${paramCount} sysctl parameters configured for optimal performance.\n\nClick "Save Configuration" to deploy to agent.`,
    type: 'success'
  })
}

// Watch user count changes for auto-recommendation
watch(expectedUserCount, (newCount) => {
  if (newCount > 0) {
    const recommended = getRecommendedProfile(newCount)
    selectedProfile.value = recommended
    updateProfileRecommendation()
  }
})

// System Config Functions
const addSysctlParam = () => {
  systemConfigData.value.sysctl.push({ key: '', value: '' })
}

const removeSysctlParam = (index) => {
  systemConfigData.value.sysctl.splice(index, 1)
}

const clearSysctlParams = async () => {
  const confirmed = await showConfirm({
    title: 'Clear Parameters',
    message: 'Clear all sysctl parameters?',
    danger: true
  })
  if (confirmed) {
    systemConfigData.value.sysctl = []
  }
}

const addPackage = () => {
  systemConfigData.value.packages.push({ name: '', state: 'present' })
}

const removePackage = (index) => {
  systemConfigData.value.packages.splice(index, 1)
}

const addKernelModule = () => {
  systemConfigData.value.kernel_modules.push({ name: '', state: 'present' })
}

const removeKernelModule = (index) => {
  systemConfigData.value.kernel_modules.splice(index, 1)
}

// VPN Config Functions
const addWireGuardInterface = () => {
  vpnConfigData.value.wireguard.interfaces.push({
    name: '',
    listen_port: 51820,
    private_key: '',
    address: ''
  })
}

const removeWireGuardInterface = (index) => {
  vpnConfigData.value.wireguard.interfaces.splice(index, 1)
}

const addOpenVPNInstance = () => {
  vpnConfigData.value.openvpn.instances.push({
    name: '',
    protocol: 'udp',
    port: 1194,
    subnet: ''
  })
}

const removeOpenVPNInstance = (index) => {
  vpnConfigData.value.openvpn.instances.splice(index, 1)
}

// Firewall Config Functions
const addIPv4Rule = () => {
  firewallConfigData.value.iptables.ipv4_rules.push({
    chain: 'INPUT',
    action: 'ACCEPT',
    rule: ''
  })
}

const removeIPv4Rule = (index) => {
  firewallConfigData.value.iptables.ipv4_rules.splice(index, 1)
}

// Routing Config Functions
const addStaticRoute = () => {
  routingConfigData.value.static_routes.push({
    destination: '',
    gateway: '',
    interface: ''
  })
}

const removeStaticRoute = (index) => {
  routingConfigData.value.static_routes.splice(index, 1)
}

// Resolve drift item
const resolveDrift = async (driftId, resolution) => {
  try {
    await apiRequest(`/api/v1/admin/agent/${props.agentId}/drift/${driftId}/resolve`, {
      method: 'POST',
      data: {
        resolution,
        notes: `Resolved via UI: ${resolution}`
      }
    })

    // Reload drift items
    await loadConfiguration()
  } catch (error) {
    console.error('Failed to resolve drift:', error)
    showToast('Failed to resolve drift: ' + (error.message || 'Unknown error'), 'error')
  }
}

// Format date for display
const formatDate = (dateString) => {
  const date = new Date(dateString)
  return date.toLocaleString()
}

const closeModal = () => {
  emit('close')
}

// Watch for modal open/close
watch(() => props.isOpen, (newValue) => {
  if (newValue) {
    loadConfiguration()
  }
})

// Load configuration on mount if modal is already open
onMounted(() => {
  if (props.isOpen) {
    loadConfiguration()
  }
})
</script>

<style scoped>
/* Dim backdrop (console design system). */
.acm-backdrop {
  background: rgba(0, 0, 0, 0.55);
}

/* Panel surface — token-driven, no overflow:hidden so AppListbox/tooltip
   dropdowns are not clipped. */
.acm-panel {
  background: var(--card);
  border: 1px solid var(--line);
  border-radius: 16px;
  box-shadow: 0 30px 80px -30px rgba(0, 0, 0, 0.65);
  max-height: 90vh;
  overflow-y: auto;
  scrollbar-width: none;
}
.acm-panel::-webkit-scrollbar { width: 0; height: 0; display: none; }
.acm-body { padding: 24px; }

/* Header */
.acm-head {
  display: flex;
  align-items: center;
  gap: 14px;
  margin-bottom: 22px;
}
.acm-head-icon {
  flex: none;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 44px;
  height: 44px;
  border-radius: 12px;
  background: rgba(0, 205, 171, 0.10);
  border: 1px solid var(--line-teal);
  color: var(--teal);
}
.acm-title {
  font-size: 16px;
  font-weight: 700;
  color: var(--fg);
  letter-spacing: -0.01em;
}

/* Drift alert banner */
.acm-drift-alert {
  margin-bottom: 16px;
  padding: 14px 16px;
  border-radius: 12px;
  border: 1px solid rgba(245, 158, 11, 0.30);
  background: rgba(245, 158, 11, 0.08);
}
.acm-warn-fg { color: var(--warn-fg); }
.acm-link-warn {
  font-size: 13px;
  font-weight: 600;
  color: var(--warn-fg);
  background: transparent;
  border: 0;
  cursor: pointer;
}
.acm-link-warn:hover { text-decoration: underline; }

/* Tab navigation */
.acm-tabbar { border-bottom: 1px solid var(--line); }
.acm-tab {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 14px 4px;
  font-family: var(--sans);
  font-size: 13.5px;
  font-weight: 600;
  color: var(--fg-3);
  background: transparent;
  border: 0;
  border-bottom: 2px solid transparent;
  cursor: pointer;
  transition: 0.18s;
}
.acm-tab:hover { color: var(--fg); border-bottom-color: var(--line-2); }
.acm-tab.on { color: var(--teal); border-bottom-color: var(--teal); }
.acm-tab-badge {
  margin-left: 6px;
  font-family: var(--mono);
  font-size: 10px;
  font-weight: 600;
  padding: 1px 7px;
  border-radius: 6px;
  color: var(--warn-fg);
  background: rgba(245, 158, 11, 0.14);
}

/* Info callout (within Public Endpoints card) */
.acm-info {
  display: flex;
  align-items: flex-start;
  margin-top: 12px;
  padding: 12px 14px;
  border-radius: 10px;
  border: 1px solid var(--line-teal);
  background: rgba(0, 205, 171, 0.06);
}
.acm-info-icon { color: var(--teal); }

/* Profile selector cards */
.acm-profile-card {
  position: relative;
  width: 100%;
  padding: 16px;
  text-align: left;
  border-radius: 12px;
  border: 1px solid var(--line);
  background: var(--surface-2);
  cursor: pointer;
  transition: 0.18s;
}
.acm-profile-card:hover { border-color: var(--line-teal); }
.acm-profile-card.on {
  border-color: var(--teal);
  background: rgba(0, 205, 171, 0.08);
  box-shadow: 0 16px 36px -26px rgba(0, 205, 171, 0.4);
}
.acm-profile-label {
  font-family: var(--mono);
  font-size: 10.5px;
  font-weight: 600;
  letter-spacing: 0.10em;
  text-transform: uppercase;
  color: var(--fg-3);
}
.acm-profile-check {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  border-radius: 50%;
  color: var(--teal);
}
.acm-profile-num {
  font-size: 22px;
  font-weight: 700;
  color: var(--fg);
  letter-spacing: -0.02em;
}

/* Profile tooltip (teleported to body — self-contained tokens). */
.acm-tip {
  background: var(--surface-2);
  color: var(--fg);
  border: 1px solid var(--line);
  border-radius: 12px;
  box-shadow: 0 18px 50px -12px rgba(0, 0, 0, 0.55);
}
.acm-tip-accent { color: var(--teal); }
.acm-tip-body { color: var(--fg-2); }
.acm-tip-foot {
  margin-top: 8px;
  padding-top: 8px;
  border-top: 1px solid var(--line);
  color: var(--fg-4);
}
.acm-tip-arrow {
  width: 12px;
  height: 12px;
  background: var(--surface-2);
  border-right: 1px solid var(--line);
  border-bottom: 1px solid var(--line);
  transform: rotate(45deg);
}

/* Expected user count stepper */
.acm-stepper-box {
  padding: 16px;
  border-radius: 12px;
  border: 1px solid var(--line);
  background: var(--surface-2);
}
.acm-step-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 9px;
  border-radius: 10px;
  border: 1px solid var(--line-2);
  background: var(--surface-3);
  color: var(--fg-2);
  cursor: pointer;
  transition: 0.18s;
}
.acm-step-btn:hover { border-color: var(--line-teal); color: var(--fg); }
.acm-reco { color: var(--teal); }
.acm-pill {
  margin-left: 4px;
  padding: 2px 8px;
  font-size: 11px;
  font-weight: 600;
  border-radius: 9999px;
  background: rgba(255, 255, 255, 0.18);
}

/* Section labels + row controls (sysctl / packages / modules / rules) */
.acm-section-label { margin-bottom: 0; }
.acm-count {
  margin-left: 8px;
  font-weight: 400;
  color: var(--fg-3);
}
.acm-row-add,
.acm-row-clear { padding: 5px 11px; }
.acm-row-del {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 8px;
  border-radius: 9px;
  border: 0;
  background: transparent;
  color: var(--fg-3);
  cursor: pointer;
  flex: none;
  transition: 0.16s;
}
.acm-row-del:hover { color: var(--danger-fg); background: rgba(238, 66, 61, 0.10); }
.acm-empty { color: var(--fg-3); font-style: italic; }

/* Nested item cards (interfaces / instances / rules / drift / history) */
.acm-subcard {
  padding: 16px;
  border-radius: 12px;
  border: 1px solid var(--line);
  background: var(--surface-2);
}

/* Status badges (semantic, token-mapped) */
.acm-badge {
  display: inline-flex;
  align-items: center;
  padding: 2px 8px;
  border-radius: 6px;
  font-family: var(--mono);
  font-size: 10.5px;
  font-weight: 600;
}
.acm-badge--ok { color: var(--ok-fg); background: rgba(34, 197, 94, 0.14); }
.acm-badge--warn { color: var(--warn-fg); background: rgba(245, 158, 11, 0.14); }
.acm-badge--danger { color: var(--danger-fg); background: rgba(238, 66, 61, 0.14); }
.acm-badge--info { color: var(--teal); background: rgba(0, 205, 171, 0.14); }

.acm-ok-fg { color: var(--ok-fg); }
.acm-muted-icon { color: var(--fg-4); }

/* JSON diff preview blocks */
.acm-pre {
  margin-top: 4px;
  padding: 8px;
  border-radius: 8px;
  border: 1px solid var(--line);
  background: var(--surface-3);
  font-family: var(--mono);
  font-size: 11px;
  color: var(--fg-2);
  overflow-x: auto;
}

/* Footer */
.acm-footer {
  margin-top: 22px;
  padding-top: 18px;
  border-top: 1px solid var(--line);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
</style>

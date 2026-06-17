<template>
  <div class="min-h-screen">
    <!-- Header -->
    <div class="pt-2">
      <div class="py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <router-link
              to="/vpn/openvpn/pki"
              class="p-2 hover:bg-surface-hover rounded-lg transition-colors"
            >
              <ArrowLeftIcon class="h-5 w-5 text-text-secondary" />
            </router-link>
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
                <LockClosedIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <span class="ekg">// CA  CANAME  LOADING</span>
              <h1 class="text-2xl font-semibold text-text">
                  {{ ca ? ca.name : 'Loading...' }}
                </h1>
                <p class="text-sm text-text-secondary">
                  Certificate Authority Management
                </p>
              </div>
            </div>
          </div>
          <span class="inline-flex items-center rounded-md bg-primary-50 dark:bg-primary-900/30 px-2.5 py-1 text-xs font-medium text-primary-700 dark:text-primary-300 ring-1 ring-inset ring-primary-700/10">
            OpenVPN PKI
          </span>
        </div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="py-8">
      <div class="text-center py-12">
        <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-secondary-600 border-r-transparent"></div>
        <p class="mt-4 text-sm text-text-secondary">Loading CA details...</p>
      </div>
    </div>

    <!-- Main Content -->
    <div v-else-if="ca" class="py-8">
      <!-- Stats Cards -->
      <div class="grid grid-cols-1 md:grid-cols-4 gap-6 mb-8">
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[130px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Issued</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.totalIssued }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <DocumentTextIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[130px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Active</p>
                <p class="mt-3 text-4xl font-bold text-primary-600 dark:text-primary-400 tabular-nums leading-tight">{{ stats.active }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <CheckCircleIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[130px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Revoked</p>
                <p class="mt-3 text-4xl font-bold text-primary-600 dark:text-primary-400 tabular-nums leading-tight">{{ stats.revoked }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <XCircleIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[130px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">CRL Updated</p>
                <p class="mt-3 text-lg font-bold text-text-secondary leading-tight">{{ formatDate(ca.crl_updated_at) }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-surface-secondary rounded-lg">
                  <ClockIcon class="h-7 w-7 text-text-secondary" />
                </div>
              </div>
            </div>
          </div>
          <div class="h-1 bg-text-tertiary"></div>
        </div>
      </div>

      <div class="grid grid-cols-1 lg:grid-cols-3 gap-8">
        <!-- Main Content Area -->
        <div class="lg:col-span-2 space-y-6">
          <!-- Tabs -->
          <div class="card">
            <div class="border-b border-border">
              <nav class="flex -mb-px">
                <button
                  @click="activeTab = 'overview'"
                  :class="[
                    activeTab === 'overview'
                      ? 'border-secondary-500 text-primary-600 dark:text-primary-400'
                      : 'border-transparent text-text-secondary hover:text-text hover:border-border',
                    'w-1/3 py-4 px-1 text-center border-b-2 font-medium text-sm'
                  ]"
                >
                  Overview
                </button>
                <button
                  @click="activeTab = 'certificates'"
                  :class="[
                    activeTab === 'certificates'
                      ? 'border-secondary-500 text-primary-600 dark:text-primary-400'
                      : 'border-transparent text-text-secondary hover:text-text hover:border-border',
                    'w-1/3 py-4 px-1 text-center border-b-2 font-medium text-sm'
                  ]"
                >
                  Issued Certificates
                </button>
                <button
                  @click="activeTab = 'security'"
                  :class="[
                    activeTab === 'security'
                      ? 'border-secondary-500 text-primary-600 dark:text-primary-400'
                      : 'border-transparent text-text-secondary hover:text-text hover:border-border',
                    'w-1/3 py-4 px-1 text-center border-b-2 font-medium text-sm'
                  ]"
                >
                  CRL & Security
                </button>
              </nav>
            </div>

            <!-- Tab Content -->
            <div class="p-6">
              <!-- Overview Tab -->
              <div v-if="activeTab === 'overview'" class="space-y-6">
                <div>
                  <h3 class="text-lg font-medium text-text mb-4">CA Information</h3>
                  <dl class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                    <div>
                      <dt class="text-sm font-medium text-text-secondary">CA Name</dt>
                      <dd class="mt-1 text-sm text-text">{{ ca.name }}</dd>
                    </div>
                    <div>
                      <dt class="text-sm font-medium text-text-secondary">Agent ID</dt>
                      <dd class="mt-1 text-sm text-text">{{ ca.agent_id }}</dd>
                    </div>
                    <div>
                      <dt class="text-sm font-medium text-text-secondary">Key Size</dt>
                      <dd class="mt-1 text-sm text-text">{{ ca.key_size }} bit</dd>
                    </div>
                    <div>
                      <dt class="text-sm font-medium text-text-secondary">Digest Algorithm</dt>
                      <dd class="mt-1 text-sm text-text">{{ ca.digest }}</dd>
                    </div>
                    <div>
                      <dt class="text-sm font-medium text-text-secondary">Serial Number</dt>
                      <dd class="mt-1 text-sm font-mono text-text">#{{ ca.ca_serial }}</dd>
                    </div>
                    <div>
                      <dt class="text-sm font-medium text-text-secondary">Days Valid</dt>
                      <dd class="mt-1 text-sm text-text">{{ ca.days_valid }} days</dd>
                    </div>
                    <div>
                      <dt class="text-sm font-medium text-text-secondary">Created</dt>
                      <dd class="mt-1 text-sm text-text">{{ formatDate(ca.created_at) }}</dd>
                    </div>
                    <div>
                      <dt class="text-sm font-medium text-text-secondary">Last Updated</dt>
                      <dd class="mt-1 text-sm text-text">{{ formatDate(ca.updated_at) }}</dd>
                    </div>
                  </dl>
                </div>

                <div v-if="ca.ca_cert">
                  <h3 class="text-lg font-medium text-text mb-4">Certificate Details</h3>
                  <div class="bg-surface-secondary rounded-lg p-4 border border-border">
                    <pre class="text-xs text-text overflow-x-auto">{{ formatCertificate(ca.ca_cert) }}</pre>
                  </div>
                </div>
              </div>

              <!-- Issued Certificates Tab -->
              <div v-else-if="activeTab === 'certificates'">
                <h3 class="text-lg font-medium text-text mb-4">Certificates Issued by This CA</h3>

                <div v-if="issuedCerts.length === 0" class="text-center py-12">
                  <DocumentTextIcon class="mx-auto h-12 w-12 text-text-secondary" />
                  <h3 class="mt-2 text-sm font-medium text-text">No certificates issued</h3>
                  <p class="mt-1 text-sm text-text-secondary">Certificates will appear here once issued by this CA.</p>
                </div>

                <div v-else class="overflow-hidden shadow ring-1 ring-border rounded-lg">
                  <table class="min-w-full divide-y divide-border">
                    <thead class="bg-surface-secondary">
                      <tr>
                        <th scope="col" class="py-3.5 pl-4 pr-3 text-left text-sm font-semibold text-text">Common Name</th>
                        <th scope="col" class="px-3 py-3.5 text-left text-sm font-semibold text-text">Serial</th>
                        <th scope="col" class="px-3 py-3.5 text-left text-sm font-semibold text-text">Issued</th>
                        <th scope="col" class="px-3 py-3.5 text-left text-sm font-semibold text-text">Expires</th>
                        <th scope="col" class="px-3 py-3.5 text-left text-sm font-semibold text-text">Status</th>
                      </tr>
                    </thead>
                    <tbody class="divide-y divide-border bg-surface">
                      <tr v-for="cert in issuedCerts" :key="cert.serial">
                        <td class="whitespace-nowrap py-4 pl-4 pr-3 text-sm font-medium text-text">{{ cert.cn }}</td>
                        <td class="whitespace-nowrap px-3 py-4 text-sm font-mono text-text-secondary">{{ cert.serial }}</td>
                        <td class="whitespace-nowrap px-3 py-4 text-sm text-text-secondary">{{ formatDate(cert.issued_at) }}</td>
                        <td class="whitespace-nowrap px-3 py-4 text-sm text-text-secondary">{{ formatDate(cert.expires_at) }}</td>
                        <td class="whitespace-nowrap px-3 py-4 text-sm">
                          <span v-if="cert.revoked" class="inline-flex items-center rounded-md bg-error-50 dark:bg-error-900/30 px-2 py-1 text-xs font-medium text-primary-700 dark:text-primary-300 ring-1 ring-inset ring-error-600/20">
                            Revoked
                          </span>
                          <span v-else class="inline-flex items-center rounded-md bg-primary-50 dark:bg-primary-900/30 px-2 py-1 text-xs font-medium text-success-700 dark:text-success-300 ring-1 ring-inset ring-success-600/20">
                            Valid
                          </span>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                  <div class="px-6 py-4 border-t border-border">
                    <div class="flex items-center justify-between">
                      <span class="text-sm text-text-secondary">
                        {{ issuedCerts.length }} item(s)
                      </span>
                    </div>
                  </div>
                </div>
              </div>

              <!-- CRL & Security Tab -->
              <div v-else-if="activeTab === 'security'">
                <div class="space-y-6">
                  <div>
                    <h3 class="text-lg font-medium text-text mb-4">Certificate Revocation List (CRL)</h3>
                    <div v-if="crl" class="bg-surface-secondary rounded-lg p-4 border border-border">
                      <pre class="text-xs text-text overflow-x-auto max-h-96">{{ crl }}</pre>
                    </div>
                    <div v-else class="text-center py-8 bg-surface-secondary rounded-lg border border-border">
                      <p class="text-sm text-text-secondary">No CRL data available. CRL is automatically generated when certificates are revoked.</p>
                    </div>
                  </div>

                  <div>
                    <h3 class="text-lg font-medium text-text mb-4">Diffie-Hellman Parameters</h3>
                    <div class="bg-surface-secondary rounded-lg p-4 border border-border">
                      <p class="text-sm text-text mb-2">Key Size: {{ ca.key_size }} bit</p>
                      <p class="text-sm text-text-secondary">DH parameters enhance Perfect Forward Secrecy (PFS) in OpenVPN connections.</p>
                    </div>
                  </div>

                  <div>
                    <h3 class="text-lg font-medium text-text mb-4">TLS-Auth Key</h3>
                    <div class="bg-surface-secondary rounded-lg p-4 border border-border">
                      <p class="text-sm text-text-secondary">TLS-Auth adds an additional layer of HMAC authentication to all SSL/TLS handshake packets for extra security.</p>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Actions Sidebar -->
        <div class="lg:col-span-1">
          <div class="card p-6 sticky top-6">
            <h3 class="text-lg font-medium text-text mb-4">Quick Actions</h3>
            <div class="space-y-3">
              <button
                @click="downloadCACert"
                class="btn btn-primary w-full"
              >
                <ArrowDownTrayIcon class="h-5 w-5 mr-2" />
                Download CA Certificate
              </button>

              <button
                @click="viewCRL"
                class="btn btn-secondary w-full"
              >
                <EyeIcon class="h-5 w-5 mr-2" />
                View CRL
              </button>

              <button
                @click="generateDHParams"
                class="btn btn-secondary w-full"
              >
                <KeyIcon class="h-5 w-5 mr-2" />
                Generate DH Params
              </button>

              <button
                @click="generateTLSAuth"
                class="btn btn-secondary w-full"
              >
                <ShieldCheckIcon class="h-5 w-5 mr-2" />
                Generate TLS-Auth Key
              </button>

              <button
                @click="openRenameModal"
                class="btn btn-secondary w-full"
              >
                <PencilIcon class="h-5 w-5 mr-2" />
                Rename CA
              </button>

              <div class="pt-3 border-t border-border">
                <button
                  @click="deleteCA"
                  class="btn btn-danger w-full"
                >
                  <TrashIcon class="h-5 w-5 mr-2" />
                  Delete CA
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Error State -->
    <div v-else class="py-8">
      <div class="text-center py-12">
        <ExclamationTriangleIcon class="mx-auto h-12 w-12 text-error-400" />
        <h3 class="mt-2 text-sm font-medium text-text">Failed to load CA</h3>
        <p class="mt-1 text-sm text-text-secondary">The Certificate Authority could not be loaded.</p>
        <div class="mt-6">
          <router-link
            to="/vpn/openvpn/pki"
            class="btn-primary inline-flex items-center"
          >
            Back to PKI
          </router-link>
        </div>
      </div>
    </div>

    <!-- Confirm Dialog -->
    <TransitionRoot as="template" :show="showConfirmDialog">
      <Dialog class="relative z-50" @close="showConfirmDialog = false">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 transition-opacity" style="background:rgba(0,0,0,.55)" />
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
              <DialogPanel
                class="set-scope relative text-left transition-all sm:my-8 sm:w-full sm:max-w-lg p-6"
                style="background:var(--card);border:1px solid var(--line);border-radius:16px"
              >
                <div class="sm:flex sm:items-start">
                  <div :class="[
                    'mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full sm:mx-0 sm:h-10 sm:w-10',
                    dialogConfig.variant === 'danger' ? 'bg-error-100 dark:bg-error-900/20' : 'bg-warning-100 dark:bg-warning-900/20'
                  ]">
                    <ExclamationTriangleIcon :class="[
                      'h-6 w-6',
                      dialogConfig.variant === 'danger' ? 'text-primary-600 dark:text-primary-400' : 'text-primary-600 dark:text-primary-400'
                    ]" />
                  </div>
                  <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left flex-1">
                    <div class="kick" :class="{ danger: dialogConfig.variant === 'danger' }" style="margin-bottom:6px">[ {{ dialogConfig.variant === 'danger' ? 'CONFIRM' : 'CONFIRM' }} ]</div>
                    <DialogTitle as="h3" class="text-[16px] font-bold text-text">
                      {{ dialogConfig.title }}
                    </DialogTitle>
                    <div class="mt-2">
                      <p class="txt">
                        {{ dialogConfig.message }}
                      </p>
                    </div>
                  </div>
                </div>
                <div class="flex justify-end gap-3 pt-5" style="margin-top:6px;border-top:1px solid var(--line)">
                  <button
                    type="button"
                    @click="showConfirmDialog = false"
                    class="btn btn-ghost btn-sm"
                  >
                    {{ dialogConfig.cancelText }}
                  </button>
                  <button
                    type="button"
                    @click="handleConfirm"
                    :class="['btn btn-sm', dialogConfig.variant === 'danger' ? 'btn-danger' : 'btn-primary']"
                  >
                    {{ dialogConfig.confirmText }}
                  </button>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- Alert Dialog -->
    <TransitionRoot as="template" :show="showAlertDialog">
      <Dialog class="relative z-50" @close="showAlertDialog = false">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 transition-opacity" style="background:rgba(0,0,0,.55)" />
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
              <DialogPanel
                class="set-scope relative text-left transition-all sm:my-8 sm:w-full sm:max-w-sm p-6"
                style="background:var(--card);border:1px solid var(--line);border-radius:16px"
              >
                <div>
                  <div :class="[
                    'mx-auto flex h-12 w-12 items-center justify-center rounded-full',
                    alertConfig.variant === 'success' ? 'bg-success-100 dark:bg-success-900/20' : 'bg-error-100 dark:bg-error-900/20'
                  ]">
                    <CheckCircleIcon v-if="alertConfig.variant === 'success'" class="h-6 w-6 text-primary-600 dark:text-primary-400" />
                    <XCircleIcon v-else class="h-6 w-6 text-primary-600 dark:text-primary-400" />
                  </div>
                  <div class="mt-3 text-center sm:mt-5">
                    <DialogTitle as="h3" class="text-[16px] font-bold text-text">
                      {{ alertConfig.title }}
                    </DialogTitle>
                    <div class="mt-2">
                      <p class="txt">
                        {{ alertConfig.message }}
                      </p>
                    </div>
                  </div>
                </div>
                <div class="flex justify-center pt-5" style="margin-top:6px;border-top:1px solid var(--line)">
                  <button
                    type="button"
                    @click="showAlertDialog = false"
                    class="btn btn-primary btn-sm"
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

    <!-- Rename Modal -->
    <TransitionRoot as="template" :show="showRenameModal">
      <Dialog class="relative z-50" @close="closeRenameModal">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 transition-opacity" style="background:rgba(0,0,0,.55)" />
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
              <DialogPanel
                class="set-scope relative text-left transition-all sm:my-8 sm:w-full sm:max-w-md p-6"
                style="background:var(--card);border:1px solid var(--line);border-radius:16px"
              >
                <div>
                  <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-primary-100 dark:bg-primary-900/20">
                    <PencilIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" />
                  </div>
                  <div class="mt-3 text-center sm:mt-5">
                    <DialogTitle as="h3" class="text-[16px] font-bold text-text">
                      Rename Certificate Authority
                    </DialogTitle>
                    <div class="mt-4 text-left">
                      <label for="ca-name" class="fl">
                        New Name
                      </label>
                      <input
                        id="ca-name"
                        v-model="newCAName"
                        type="text"
                        class="inp"
                        placeholder="Enter new CA name"
                        maxlength="64"
                        @keyup.enter="handleRename"
                      />
                      <p class="fh">
                        This only changes the display name in the database. It does not affect any certificate files.
                      </p>
                    </div>
                  </div>
                </div>
                <div class="flex justify-end gap-3 pt-5" style="margin-top:6px;border-top:1px solid var(--line)">
                  <button
                    type="button"
                    @click="closeRenameModal"
                    :disabled="renaming"
                    class="btn btn-ghost btn-sm"
                  >
                    Cancel
                  </button>
                  <button
                    type="button"
                    @click="handleRename"
                    :disabled="renaming || !newCAName.trim()"
                    class="btn btn-primary btn-sm disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    {{ renaming ? 'Renaming...' : 'Rename' }}
                  </button>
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
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import {
  ExclamationTriangleIcon,
  CheckCircleIcon,
  XCircleIcon,
  ArrowLeftIcon,
  LockClosedIcon,
  DocumentTextIcon,
  ClockIcon,
  ArrowDownTrayIcon,
  EyeIcon,
  KeyIcon,
  ShieldCheckIcon,
  TrashIcon,
  PencilIcon
} from '@heroicons/vue/24/outline'
import {
  getOpenVPNCA,
  getOpenVPNInterfaces,
  getOpenVPNClients,
  getOpenVPNCRL,
  generateOpenVPNDH,
  generateOpenVPNTLSAuth,
  deleteOpenVPNCA as deleteCAApi,
  renameOpenVPNCA
} from '@/services/openvpnApi'

const route = useRoute()
const router = useRouter()

const caId = route.params.id
const loading = ref(true)
const ca = ref(null)
const crl = ref(null)
const activeTab = ref('overview')
const issuedCerts = ref([])

// Dialog state
const showConfirmDialog = ref(false)
const showAlertDialog = ref(false)
const dialogConfig = ref({
  title: '',
  message: '',
  confirmText: 'Confirm',
  cancelText: 'Cancel',
  variant: 'warning', // 'warning', 'danger', 'success', 'error'
  onConfirm: null
})
const alertConfig = ref({
  title: '',
  message: '',
  variant: 'success' // 'success', 'error'
})

// Rename modal state
const showRenameModal = ref(false)
const newCAName = ref('')
const renaming = ref(false)

// Dialog helper functions
const showConfirm = (title, message, onConfirm, options = {}) => {
  dialogConfig.value = {
    title,
    message,
    confirmText: options.confirmText || 'Confirm',
    cancelText: options.cancelText || 'Cancel',
    variant: options.variant || 'warning',
    onConfirm
  }
  showConfirmDialog.value = true
}

const showAlert = (title, message, variant = 'success') => {
  alertConfig.value = { title, message, variant }
  showAlertDialog.value = true
}

const handleConfirm = () => {
  showConfirmDialog.value = false
  if (dialogConfig.value.onConfirm) {
    dialogConfig.value.onConfirm()
  }
}

// Rename modal functions
const openRenameModal = () => {
  newCAName.value = ca.value?.name || ''
  showRenameModal.value = true
}

const closeRenameModal = () => {
  showRenameModal.value = false
  newCAName.value = ''
  renaming.value = false
}

const handleRename = async () => {
  if (!newCAName.value.trim()) {
    showAlert('Validation Error', 'CA name cannot be empty', 'error')
    return
  }

  if (newCAName.value.trim() === ca.value.name) {
    closeRenameModal()
    return
  }

  try {
    renaming.value = true
    await renameOpenVPNCA(caId, newCAName.value.trim())
    showAlert('Success', `CA renamed to "${newCAName.value.trim()}"`, 'success')
    closeRenameModal()
    await loadCA() // Reload CA data
  } catch (error) {
    console.error('Failed to rename CA:', error)
    showAlert('Rename Failed', error.message || 'Failed to rename CA', 'error')
  } finally {
    renaming.value = false
  }
}

const stats = ref({
  totalIssued: 0,
  active: 0,
  revoked: 0
})

const loadCA = async () => {
  try {
    loading.value = true
    const response = await getOpenVPNCA(caId)

    // API returns CA object directly, or wrapped in { status, data }
    if (response) {
      ca.value = response.data || response

      // Load real statistics by aggregating client certificates
      await loadCAStatistics()
    }
  } catch (error) {
    console.error('Failed to load CA:', error)
  } finally {
    loading.value = false
  }
}

const loadCAStatistics = async () => {
  try {
    // Get all interfaces using this CA
    const interfacesResponse = await getOpenVPNInterfaces()
    const interfacesWithCA = interfacesResponse.data?.interfaces || interfacesResponse.interfaces || []
    const caInterfaces = interfacesWithCA.filter(iface => iface.ca_id === parseInt(caId))

    // Get all clients for interfaces using this CA
    const allClients = []
    for (const iface of caInterfaces) {
      const clientsResponse = await getOpenVPNClients({ interface_id: iface.id })
      const clients = clientsResponse.data?.clients || clientsResponse.clients || []
      allClients.push(...clients)
    }

    // Calculate real statistics from client certificates
    stats.value.totalIssued = allClients.length
    stats.value.active = allClients.filter(client => !client.certificate_revoked).length
    stats.value.revoked = allClients.filter(client => client.certificate_revoked).length

    // Store issued certificates for the Certificates tab
    issuedCerts.value = allClients.map(client => ({
      cn: client.client_name,
      serial: client.certificate_serial || 'N/A',
      issued_at: client.certificate_issued_at,
      expires_at: client.certificate_expires_at,
      revoked: client.certificate_revoked,
      client_id: client.id,
      interface_id: client.interface_id
    }))
  } catch (error) {
    console.error('Failed to load CA statistics:', error)
    // Fallback to CA serial if statistics loading fails
    stats.value.totalIssued = ca.value.ca_serial || 0
    stats.value.active = 0
    stats.value.revoked = 0
    issuedCerts.value = []
  }
}

const viewCRL = async () => {
  try {
    activeTab.value = 'security'
    // Don't use format=pem, get JSON response instead
    const response = await getOpenVPNCRL(caId)

    if (response) {
      crl.value = response.crl_pem || response.data?.crl_pem || response
    }
  } catch (error) {
    // 404 means CRL not generated yet - this is expected, not an error
    if (error.message?.includes('404') || error.status === 404) {
      crl.value = null
      // No error logging or alert for expected 404
      return
    }
    // Only log and alert for unexpected errors
    console.error('Failed to load CRL:', error)
    showAlert('CRL Load Failed', 'Failed to load Certificate Revocation List', 'error')
  }
}

const downloadCACert = async () => {
  if (!ca.value || !ca.value.ca_cert) {
    showAlert('Download Failed', 'No CA certificate available', 'error')
    return
  }

  // Create blob and download
  const blob = new Blob([ca.value.ca_cert], { type: 'application/x-pem-file' })
  const url = window.URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `${ca.value.name}-ca.crt`
  document.body.appendChild(a)
  a.click()
  window.URL.revokeObjectURL(url)
  document.body.removeChild(a)
}

const generateDHParams = () => {
  showConfirm(
    'Generate DH Parameters',
    `Generate Diffie-Hellman parameters for ${ca.value.key_size} bit key size? This may take several minutes.`,
    async () => {
      try {
        const response = await generateOpenVPNDH(caId, ca.value.key_size)
        if (response) {
          showAlert('Success', 'DH parameters generated successfully', 'success')
          await loadCA()
        }
      } catch (error) {
        console.error('Failed to generate DH params:', error)
        showAlert('Generation Failed', 'Failed to generate DH parameters: ' + (error.message || 'Unknown error'), 'error')
      }
    },
    { confirmText: 'Generate', variant: 'warning' }
  )
}

const generateTLSAuth = () => {
  showConfirm(
    'Generate TLS-Auth Key',
    'Generate new TLS-Auth key? This will invalidate existing configurations using the old key.',
    async () => {
      try {
        const response = await generateOpenVPNTLSAuth(caId)
        if (response) {
          showAlert('Success', 'TLS-Auth key generated successfully', 'success')
          await loadCA()
        }
      } catch (error) {
        console.error('Failed to generate TLS-Auth key:', error)
        showAlert('Generation Failed', 'Failed to generate TLS-Auth key: ' + (error.message || 'Unknown error'), 'error')
      }
    },
    { confirmText: 'Generate', variant: 'warning' }
  )
}

const deleteCA = async () => {
  // First check if any interfaces are using this CA
  try {
    const interfaces = await getOpenVPNInterfaces()
    const dependentInterfaces = interfaces.filter(iface => iface.ca_id === parseInt(caId))

    if (dependentInterfaces.length > 0) {
      const interfaceNames = dependentInterfaces.map(i => `"${i.interface_name}"`).join(', ')
      showAlert(
        'Cannot Delete CA',
        `This CA is currently in use by the following interface(s): ${interfaceNames}. Please delete or unlink these interfaces first before deleting the CA.`,
        'error'
      )
      return
    }
  } catch (error) {
    console.error('Failed to check interface dependencies:', error)
    // Continue with deletion attempt - backend will also check
  }

  // No dependencies found, proceed with confirmation
  showConfirm(
    'Delete Certificate Authority',
    `Are you sure you want to delete CA "${ca.value.name}"? This action cannot be undone and will invalidate all certificates issued by this CA.`,
    () => {
      // Second confirmation
      showConfirm(
        'Final Warning',
        'This is your final warning. All data will be permanently deleted. Continue?',
        async () => {
          try {
            const response = await deleteCAApi(caId)
            if (response) {
              showAlert('Success', 'CA deleted successfully', 'success')
              setTimeout(() => router.push('/vpn/openvpn/pki'), 1500)
            }
          } catch (error) {
            console.error('Failed to delete CA:', error)
            showAlert('Deletion Failed', 'Failed to delete CA: ' + (error.message || 'Unknown error'), 'error')
          }
        },
        { confirmText: 'Delete Permanently', variant: 'danger' }
      )
    },
    { confirmText: 'Continue', variant: 'danger' }
  )
}

const formatDate = (date) => {
  if (!date) return 'N/A'
  return new Date(date).toLocaleString()
}

const formatCertificate = (cert) => {
  if (!cert) return 'No certificate data'

  // Extract key information from PEM
  const lines = cert.split('\n')
  const filtered = lines.filter(line =>
    !line.includes('BEGIN CERTIFICATE') &&
    !line.includes('END CERTIFICATE')
  )

  return `-----BEGIN CERTIFICATE-----\n${filtered.slice(0, 10).join('\n')}\n... (truncated) ...\n-----END CERTIFICATE-----`
}

onMounted(() => {
  loadCA()
})
</script>

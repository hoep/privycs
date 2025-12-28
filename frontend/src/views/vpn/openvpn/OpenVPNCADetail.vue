<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <router-link
              to="/vpn/openvpn/pki"
              class="p-2 hover:bg-gray-100 dark:hover:bg-gray-800 rounded-lg transition-colors"
            >
              <svg class="h-5 w-5 text-gray-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M10.5 19.5L3 12m0 0l7.5-7.5M3 12h18" />
              </svg>
            </router-link>
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-secondary-600 rounded-lg flex items-center justify-center">
                <svg class="w-6 h-6 text-white" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" d="M16.5 10.5V6.75a4.5 4.5 0 10-9 0v3.75m-.75 11.25h10.5a2.25 2.25 0 002.25-2.25v-6.75a2.25 2.25 0 00-2.25-2.25H6.75a2.25 2.25 0 00-2.25 2.25v6.75a2.25 2.25 0 002.25 2.25z" />
                </svg>
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
                  {{ ca ? ca.name : 'Loading...' }}
                </h1>
                <p class="text-sm text-gray-600 dark:text-gray-400">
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
    <div v-if="loading" class="max-w-7xl mx-auto px-6 py-8">
      <div class="text-center py-12">
        <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-secondary-600 border-r-transparent"></div>
        <p class="mt-4 text-sm text-gray-500 dark:text-gray-400">Loading CA details...</p>
      </div>
    </div>

    <!-- Main Content -->
    <div v-else-if="ca" class="max-w-7xl mx-auto px-6 py-8">
      <!-- Stats Cards -->
      <div class="grid grid-cols-1 md:grid-cols-4 gap-6 mb-8">
        <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
          <div class="p-6 h-[130px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Total Issued</p>
                <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ stats.totalIssued }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-info-100 dark:bg-info-900/30 rounded-lg">
                  <svg class="h-7 w-7 text-info-600 dark:text-info-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M19.5 14.25v-2.625a3.375 3.375 0 00-3.375-3.375h-1.5A1.125 1.125 0 0113.5 7.125v-1.5a3.375 3.375 0 00-3.375-3.375H8.25m0 12.75h7.5m-7.5 3H12M10.5 2.25H5.625c-.621 0-1.125.504-1.125 1.125v17.25c0 .621.504 1.125 1.125 1.125h12.75c.621 0 1.125-.504 1.125-1.125V11.25a9 9 0 00-9-9z" />
                  </svg>
                </div>
              </div>
            </div>
          </div>
          <div class="h-1 bg-gradient-to-r from-info-500 to-info-600"></div>
        </div>

        <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
          <div class="p-6 h-[130px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Active</p>
                <p class="mt-3 text-4xl font-bold text-success-600 dark:text-success-400 tabular-nums leading-tight">{{ stats.active }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                  <svg class="h-7 w-7 text-success-600 dark:text-success-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M9 12.75L11.25 15 15 9.75M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                  </svg>
                </div>
              </div>
            </div>
          </div>
          <div class="h-1 bg-gradient-to-r from-success-500 to-success-600"></div>
        </div>

        <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
          <div class="p-6 h-[130px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Revoked</p>
                <p class="mt-3 text-4xl font-bold text-error-600 dark:text-error-400 tabular-nums leading-tight">{{ stats.revoked }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-error-100 dark:bg-error-900/30 rounded-lg">
                  <svg class="h-7 w-7 text-error-600 dark:text-error-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M18.364 18.364A9 9 0 005.636 5.636m12.728 12.728A9 9 0 015.636 5.636m12.728 12.728L5.636 5.636" />
                  </svg>
                </div>
              </div>
            </div>
          </div>
          <div class="h-1 bg-gradient-to-r from-error-500 to-error-600"></div>
        </div>

        <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
          <div class="p-6 h-[130px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">CRL Updated</p>
                <p class="mt-3 text-lg font-bold text-gray-600 dark:text-gray-400 leading-tight">{{ formatDate(ca.crl_updated_at) }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-gray-100 dark:bg-gray-700 rounded-lg">
                  <svg class="h-7 w-7 text-gray-600 dark:text-gray-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M12 6v6h4.5m4.5 0a9 9 0 11-18 0 9 9 0 0118 0z" />
                  </svg>
                </div>
              </div>
            </div>
          </div>
          <div class="h-1 bg-gradient-to-r from-gray-400 to-gray-500"></div>
        </div>
      </div>

      <div class="grid grid-cols-1 lg:grid-cols-3 gap-8">
        <!-- Main Content Area -->
        <div class="lg:col-span-2 space-y-6">
          <!-- Tabs -->
          <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
            <div class="border-b border-gray-200 dark:border-gray-700">
              <nav class="flex -mb-px">
                <button
                  @click="activeTab = 'overview'"
                  :class="[
                    activeTab === 'overview'
                      ? 'border-secondary-500 text-secondary-600 dark:text-secondary-400'
                      : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300 dark:text-gray-400 dark:hover:text-gray-300',
                    'w-1/3 py-4 px-1 text-center border-b-2 font-medium text-sm'
                  ]"
                >
                  Overview
                </button>
                <button
                  @click="activeTab = 'certificates'"
                  :class="[
                    activeTab === 'certificates'
                      ? 'border-secondary-500 text-secondary-600 dark:text-secondary-400'
                      : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300 dark:text-gray-400 dark:hover:text-gray-300',
                    'w-1/3 py-4 px-1 text-center border-b-2 font-medium text-sm'
                  ]"
                >
                  Issued Certificates
                </button>
                <button
                  @click="activeTab = 'security'"
                  :class="[
                    activeTab === 'security'
                      ? 'border-secondary-500 text-secondary-600 dark:text-secondary-400'
                      : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300 dark:text-gray-400 dark:hover:text-gray-300',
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
                  <h3 class="text-lg font-medium text-gray-900 dark:text-white mb-4">CA Information</h3>
                  <dl class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                    <div>
                      <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">CA Name</dt>
                      <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ ca.name }}</dd>
                    </div>
                    <div>
                      <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Agent ID</dt>
                      <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ ca.agent_id }}</dd>
                    </div>
                    <div>
                      <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Key Size</dt>
                      <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ ca.key_size }} bit</dd>
                    </div>
                    <div>
                      <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Digest Algorithm</dt>
                      <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ ca.digest }}</dd>
                    </div>
                    <div>
                      <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Serial Number</dt>
                      <dd class="mt-1 text-sm font-mono text-gray-900 dark:text-gray-300">#{{ ca.ca_serial }}</dd>
                    </div>
                    <div>
                      <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Days Valid</dt>
                      <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ ca.days_valid }} days</dd>
                    </div>
                    <div>
                      <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Created</dt>
                      <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ formatDate(ca.created_at) }}</dd>
                    </div>
                    <div>
                      <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Last Updated</dt>
                      <dd class="mt-1 text-sm text-gray-900 dark:text-gray-300">{{ formatDate(ca.updated_at) }}</dd>
                    </div>
                  </dl>
                </div>

                <div v-if="ca.ca_cert">
                  <h3 class="text-lg font-medium text-gray-900 dark:text-white mb-4">Certificate Details</h3>
                  <div class="bg-gray-50 dark:bg-gray-900 rounded-lg p-4 border border-gray-200 dark:border-gray-700">
                    <pre class="text-xs text-gray-700 dark:text-gray-300 overflow-x-auto">{{ formatCertificate(ca.ca_cert) }}</pre>
                  </div>
                </div>
              </div>

              <!-- Issued Certificates Tab -->
              <div v-else-if="activeTab === 'certificates'">
                <h3 class="text-lg font-medium text-gray-900 dark:text-white mb-4">Certificates Issued by This CA</h3>

                <div v-if="issuedCerts.length === 0" class="text-center py-12">
                  <svg class="mx-auto h-12 w-12 text-gray-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M19.5 14.25v-2.625a3.375 3.375 0 00-3.375-3.375h-1.5A1.125 1.125 0 0113.5 7.125v-1.5a3.375 3.375 0 00-3.375-3.375H8.25m0 12.75h7.5m-7.5 3H12M10.5 2.25H5.625c-.621 0-1.125.504-1.125 1.125v17.25c0 .621.504 1.125 1.125 1.125h12.75c.621 0 1.125-.504 1.125-1.125V11.25a9 9 0 00-9-9z" />
                  </svg>
                  <h3 class="mt-2 text-sm font-medium text-gray-900 dark:text-white">No certificates issued</h3>
                  <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Certificates will appear here once issued by this CA.</p>
                </div>

                <div v-else class="overflow-hidden shadow ring-1 ring-black ring-opacity-5 rounded-lg">
                  <table class="min-w-full divide-y divide-gray-300 dark:divide-gray-700">
                    <thead class="bg-gray-50 dark:bg-gray-900">
                      <tr>
                        <th scope="col" class="py-3.5 pl-4 pr-3 text-left text-sm font-semibold text-gray-900 dark:text-white">Common Name</th>
                        <th scope="col" class="px-3 py-3.5 text-left text-sm font-semibold text-gray-900 dark:text-white">Serial</th>
                        <th scope="col" class="px-3 py-3.5 text-left text-sm font-semibold text-gray-900 dark:text-white">Issued</th>
                        <th scope="col" class="px-3 py-3.5 text-left text-sm font-semibold text-gray-900 dark:text-white">Expires</th>
                        <th scope="col" class="px-3 py-3.5 text-left text-sm font-semibold text-gray-900 dark:text-white">Status</th>
                      </tr>
                    </thead>
                    <tbody class="divide-y divide-gray-200 dark:divide-gray-800 bg-white dark:bg-gray-800">
                      <tr v-for="cert in issuedCerts" :key="cert.serial">
                        <td class="whitespace-nowrap py-4 pl-4 pr-3 text-sm font-medium text-gray-900 dark:text-white">{{ cert.cn }}</td>
                        <td class="whitespace-nowrap px-3 py-4 text-sm font-mono text-gray-500 dark:text-gray-400">{{ cert.serial }}</td>
                        <td class="whitespace-nowrap px-3 py-4 text-sm text-gray-500 dark:text-gray-400">{{ formatDate(cert.issued_at) }}</td>
                        <td class="whitespace-nowrap px-3 py-4 text-sm text-gray-500 dark:text-gray-400">{{ formatDate(cert.expires_at) }}</td>
                        <td class="whitespace-nowrap px-3 py-4 text-sm">
                          <span v-if="cert.revoked" class="inline-flex items-center rounded-md bg-error-50 dark:bg-error-900/30 px-2 py-1 text-xs font-medium text-error-700 dark:text-error-300 ring-1 ring-inset ring-error-600/20">
                            Revoked
                          </span>
                          <span v-else class="inline-flex items-center rounded-md bg-success-50 dark:bg-success-900/30 px-2 py-1 text-xs font-medium text-success-700 dark:text-success-300 ring-1 ring-inset ring-success-600/20">
                            Valid
                          </span>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                </div>
              </div>

              <!-- CRL & Security Tab -->
              <div v-else-if="activeTab === 'security'">
                <div class="space-y-6">
                  <div>
                    <h3 class="text-lg font-medium text-gray-900 dark:text-white mb-4">Certificate Revocation List (CRL)</h3>
                    <div v-if="crl" class="bg-gray-50 dark:bg-gray-900 rounded-lg p-4 border border-gray-200 dark:border-gray-700">
                      <pre class="text-xs text-gray-700 dark:text-gray-300 overflow-x-auto max-h-96">{{ crl }}</pre>
                    </div>
                    <div v-else class="text-center py-8 bg-gray-50 dark:bg-gray-900 rounded-lg border border-gray-200 dark:border-gray-700">
                      <p class="text-sm text-gray-500 dark:text-gray-400">No CRL data available. CRL is automatically generated when certificates are revoked.</p>
                    </div>
                  </div>

                  <div>
                    <h3 class="text-lg font-medium text-gray-900 dark:text-white mb-4">Diffie-Hellman Parameters</h3>
                    <div class="bg-gray-50 dark:bg-gray-900 rounded-lg p-4 border border-gray-200 dark:border-gray-700">
                      <p class="text-sm text-gray-600 dark:text-gray-400 mb-2">Key Size: {{ ca.key_size }} bit</p>
                      <p class="text-sm text-gray-500 dark:text-gray-500">DH parameters enhance Perfect Forward Secrecy (PFS) in OpenVPN connections.</p>
                    </div>
                  </div>

                  <div>
                    <h3 class="text-lg font-medium text-gray-900 dark:text-white mb-4">TLS-Auth Key</h3>
                    <div class="bg-gray-50 dark:bg-gray-900 rounded-lg p-4 border border-gray-200 dark:border-gray-700">
                      <p class="text-sm text-gray-500 dark:text-gray-500">TLS-Auth adds an additional layer of HMAC authentication to all SSL/TLS handshake packets for extra security.</p>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Actions Sidebar -->
        <div class="lg:col-span-1">
          <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6 sticky top-6">
            <h3 class="text-lg font-medium text-gray-900 dark:text-white mb-4">Quick Actions</h3>
            <div class="space-y-3">
              <button
                @click="downloadCACert"
                class="w-full flex items-center justify-center gap-x-2 rounded-lg bg-secondary-600 px-4 py-2.5 text-sm font-semibold text-white shadow-sm hover:bg-secondary-500 transition-colors"
              >
                <svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" d="M3 16.5v2.25A2.25 2.25 0 005.25 21h13.5A2.25 2.25 0 0021 18.75V16.5M16.5 12L12 16.5m0 0L7.5 12m4.5 4.5V3" />
                </svg>
                Download CA Certificate
              </button>

              <button
                @click="viewCRL"
                class="w-full flex items-center justify-center gap-x-2 rounded-lg border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 px-4 py-2.5 text-sm font-semibold text-gray-900 dark:text-white shadow-sm hover:bg-gray-50 dark:hover:bg-gray-600 transition-colors"
              >
                <svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" d="M2.036 12.322a1.012 1.012 0 010-.639C3.423 7.51 7.36 4.5 12 4.5c4.638 0 8.573 3.007 9.963 7.178.07.207.07.431 0 .639C20.577 16.49 16.64 19.5 12 19.5c-4.638 0-8.573-3.007-9.963-7.178z" />
                  <path stroke-linecap="round" stroke-linejoin="round" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
                </svg>
                View CRL
              </button>

              <button
                @click="generateDHParams"
                class="w-full flex items-center justify-center gap-x-2 rounded-lg border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 px-4 py-2.5 text-sm font-semibold text-gray-900 dark:text-white shadow-sm hover:bg-gray-50 dark:hover:bg-gray-600 transition-colors"
              >
                <svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" d="M15.75 5.25a3 3 0 013 3m3 0a6 6 0 01-7.029 5.912c-.563-.097-1.159.026-1.563.43L10.5 17.25H8.25v2.25H6v2.25H2.25v-2.818c0-.597.237-1.17.659-1.591l6.499-6.499c.404-.404.527-1 .43-1.563A6 6 0 1121.75 8.25z" />
                </svg>
                Generate DH Params
              </button>

              <button
                @click="generateTLSAuth"
                class="w-full flex items-center justify-center gap-x-2 rounded-lg border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 px-4 py-2.5 text-sm font-semibold text-gray-900 dark:text-white shadow-sm hover:bg-gray-50 dark:hover:bg-gray-600 transition-colors"
              >
                <svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" d="M9 12.75L11.25 15 15 9.75m-3-7.036A11.959 11.959 0 013.598 6 11.99 11.99 0 003 9.749c0 5.592 3.824 10.29 9 11.623 5.176-1.332 9-6.03 9-11.622 0-1.31-.21-2.571-.598-3.751h-.152c-3.196 0-6.1-1.248-8.25-3.285z" />
                </svg>
                Generate TLS-Auth Key
              </button>

              <div class="pt-3 border-t border-gray-200 dark:border-gray-700">
                <button
                  @click="deleteCA"
                  class="w-full flex items-center justify-center gap-x-2 rounded-lg bg-error-600 px-4 py-2.5 text-sm font-semibold text-white shadow-sm hover:bg-error-500 transition-colors"
                >
                  <svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M14.74 9l-.346 9m-4.788 0L9.26 9m9.968-3.21c.342.052.682.107 1.022.166m-1.022-.165L18.16 19.673a2.25 2.25 0 01-2.244 2.077H8.084a2.25 2.25 0 01-2.244-2.077L4.772 5.79m14.456 0a48.108 48.108 0 00-3.478-.397m-12 .562c.34-.059.68-.114 1.022-.165m0 0a48.11 48.11 0 013.478-.397m7.5 0v-.916c0-1.18-.91-2.164-2.09-2.201a51.964 51.964 0 00-3.32 0c-1.18.037-2.09 1.022-2.09 2.201v.916m7.5 0a48.667 48.667 0 00-7.5 0" />
                  </svg>
                  Delete CA
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Error State -->
    <div v-else class="max-w-7xl mx-auto px-6 py-8">
      <div class="text-center py-12">
        <svg class="mx-auto h-12 w-12 text-error-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" d="M12 9v3.75m-9.303 3.376c-.866 1.5.217 3.374 1.948 3.374h14.71c1.73 0 2.813-1.874 1.948-3.374L13.949 3.378c-.866-1.5-3.032-1.5-3.898 0L2.697 16.126zM12 15.75h.007v.008H12v-.008z" />
        </svg>
        <h3 class="mt-2 text-sm font-medium text-gray-900 dark:text-white">Failed to load CA</h3>
        <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">The Certificate Authority could not be loaded.</p>
        <div class="mt-6">
          <router-link
            to="/vpn/openvpn/pki"
            class="inline-flex items-center rounded-md bg-secondary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-secondary-500"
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
          <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" />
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
              <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white dark:bg-gray-800 px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6 border border-gray-200 dark:border-gray-700">
                <div class="sm:flex sm:items-start">
                  <div :class="[
                    'mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full sm:mx-0 sm:h-10 sm:w-10',
                    dialogConfig.variant === 'danger' ? 'bg-error-100 dark:bg-error-900/20' : 'bg-warning-100 dark:bg-warning-900/20'
                  ]">
                    <ExclamationTriangleIcon :class="[
                      'h-6 w-6',
                      dialogConfig.variant === 'danger' ? 'text-error-600 dark:text-error-400' : 'text-warning-600 dark:text-warning-400'
                    ]" />
                  </div>
                  <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left flex-1">
                    <DialogTitle as="h3" class="text-base font-semibold leading-6 text-gray-900 dark:text-white">
                      {{ dialogConfig.title }}
                    </DialogTitle>
                    <div class="mt-2">
                      <p class="text-sm text-gray-500 dark:text-gray-400">
                        {{ dialogConfig.message }}
                      </p>
                    </div>
                  </div>
                </div>
                <div class="mt-5 sm:mt-4 sm:flex sm:flex-row-reverse sm:gap-3">
                  <button
                    type="button"
                    @click="handleConfirm"
                    :class="[
                      'inline-flex w-full justify-center rounded-md px-3 py-2 text-sm font-semibold text-white shadow-sm sm:w-auto transition-colors',
                      dialogConfig.variant === 'danger'
                        ? 'bg-error-600 hover:bg-error-500'
                        : 'bg-warning-600 hover:bg-warning-500'
                    ]"
                  >
                    {{ dialogConfig.confirmText }}
                  </button>
                  <button
                    type="button"
                    @click="showConfirmDialog = false"
                    class="mt-3 inline-flex w-full justify-center rounded-md bg-white dark:bg-gray-700 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-gray-100 shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 sm:mt-0 sm:w-auto transition-colors"
                  >
                    {{ dialogConfig.cancelText }}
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
          <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" />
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
              <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white dark:bg-gray-800 px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-sm sm:p-6 border border-gray-200 dark:border-gray-700">
                <div>
                  <div :class="[
                    'mx-auto flex h-12 w-12 items-center justify-center rounded-full',
                    alertConfig.variant === 'success' ? 'bg-success-100 dark:bg-success-900/20' : 'bg-error-100 dark:bg-error-900/20'
                  ]">
                    <CheckCircleIcon v-if="alertConfig.variant === 'success'" class="h-6 w-6 text-success-600 dark:text-success-400" />
                    <XCircleIcon v-else class="h-6 w-6 text-error-600 dark:text-error-400" />
                  </div>
                  <div class="mt-3 text-center sm:mt-5">
                    <DialogTitle as="h3" class="text-base font-semibold leading-6 text-gray-900 dark:text-white">
                      {{ alertConfig.title }}
                    </DialogTitle>
                    <div class="mt-2">
                      <p class="text-sm text-gray-500 dark:text-gray-400">
                        {{ alertConfig.message }}
                      </p>
                    </div>
                  </div>
                </div>
                <div class="mt-5 sm:mt-6">
                  <button
                    type="button"
                    @click="showAlertDialog = false"
                    :class="[
                      'inline-flex w-full justify-center rounded-md px-3 py-2 text-sm font-semibold text-white shadow-sm transition-colors',
                      alertConfig.variant === 'success'
                        ? 'bg-success-600 hover:bg-success-500'
                        : 'bg-error-600 hover:bg-error-500'
                    ]"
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
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import { ExclamationTriangleIcon, CheckCircleIcon, XCircleIcon } from '@heroicons/vue/24/outline'
import {
  getOpenVPNCA,
  getOpenVPNInterfaces,
  getOpenVPNClients,
  getOpenVPNCRL,
  generateOpenVPNDH,
  generateOpenVPNTLSAuth,
  deleteOpenVPNCA as deleteCAApi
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

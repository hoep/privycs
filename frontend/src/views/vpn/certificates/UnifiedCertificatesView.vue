<template>
  <div class="min-h-screen">
    <!-- Header -->
    <div>
      <div>
        <div class="phead">
          <div class="flex items-center space-x-4">
            <router-link
              to="/vpn"
              class="p-2 hover:bg-surface-hover rounded-lg transition-colors"
            >
              <ArrowLeftIcon class="h-5 w-5 text-text-secondary" />
            </router-link>
            <div>
              <span class="k">[ VPN · CERTIFICATES ]</span>
              <h1>VPN Certificates</h1>
              <p class="sub">Unified PKI Management for OpenVPN and IPSec</p>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <button @click="openCreateCAModal" class="btn btn-primary btn-sm">
              <PlusIcon class="h-4 w-4" aria-hidden="true" />
              Create CA
            </button>
          </div>
        </div>
      </div>
    </div>

    <div class="pb-8">
      <!-- KPI STRIP -->
      <div class="if-kpis">
        <!-- Total CAs -->
        <div class="if-kpi">
          <div class="top">
            <span class="l">Certificate Authorities</span>
            <div class="mk" style="background:rgba(0,205,171,.1)">
              <LockClosedIcon style="width:20px;height:20px;color:var(--teal)" />
            </div>
          </div>
          <div class="v">{{ stats.totalCAs }}</div>
          <div class="d">
            <span class="text-proto-openvpn-500">{{ stats.openVPNCAs }} OpenVPN</span>
            <span class="text-text-secondary"> | </span>
            <span class="text-proto-ipsec">{{ stats.ipsecCAs }} IPSec</span>
          </div>
          <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
        </div>

        <!-- Certificates Issued -->
        <div class="if-kpi">
          <div class="top">
            <span class="l">Certificates Issued</span>
            <div class="mk" style="background:rgba(34,197,94,.12)">
              <CheckCircleIcon style="width:20px;height:20px;color:var(--ok-fg)" />
            </div>
          </div>
          <div class="v" style="color:var(--ok-fg)">{{ stats.totalIssued }}</div>
          <div class="d">Total issued</div>
          <div class="accent" style="background:linear-gradient(90deg,var(--ok-fg),transparent)"></div>
        </div>

        <!-- Active Certificates -->
        <div class="if-kpi">
          <div class="top">
            <span class="l">Active</span>
            <div class="mk" style="background:rgba(0,205,171,.1)">
              <ShieldCheckIcon style="width:20px;height:20px;color:var(--teal)" />
            </div>
          </div>
          <div class="v" style="color:var(--teal)">{{ stats.totalActive }}</div>
          <div class="d">Currently valid</div>
          <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
        </div>

        <!-- Revoked -->
        <div class="if-kpi">
          <div class="top">
            <span class="l">Revoked</span>
            <div class="mk" style="background:rgba(238,66,61,.12)">
              <XCircleIcon style="width:20px;height:20px;color:var(--danger-fg)" />
            </div>
          </div>
          <div class="v" style="color:var(--danger-fg)">{{ stats.totalRevoked }}</div>
          <div class="d">Revoked certificates</div>
          <div class="accent" style="background:linear-gradient(90deg,var(--danger-fg),transparent)"></div>
        </div>
      </div>

      <!-- TOOLBAR: Tab Toggle + Search + Protocol Filter -->
      <div class="if-tools">
        <!-- Tab Toggle (CAs / Certificates) -->
        <div class="if-vtog">
          <AppTooltip text="Certificate Authorities">
            <button @click="activeTab = 'cas'" :class="activeTab === 'cas' ? 'on' : ''">
              <LockClosedIcon class="h-5 w-5" />
            </button>
          </AppTooltip>
          <AppTooltip text="Certificates">
            <button @click="activeTab = 'certificates'" :class="activeTab === 'certificates' ? 'on' : ''">
              <DocumentIcon class="h-5 w-5" />
            </button>
          </AppTooltip>
        </div>

        <!-- Search -->
        <div class="if-search">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="7"/><path d="M21 21l-4-4"/></svg>
          <input
            type="text"
            v-model="searchQuery"
            placeholder="Search certificates..."
          />
        </div>

        <!-- Protocol Filter -->
        <Menu as="div" class="relative inline-block">
          <MenuButton class="if-sel">
            {{ protocolLabel }}
            <ChevronDownIcon aria-hidden="true" />
          </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute left-0 z-10 mt-2 w-48 origin-top-left divide-y divide-border rounded-md bg-surface border border-border shadow-lg">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="selectedProtocol = 'all'" :class="[active ? 'bg-[rgba(0,205,171,0.1)] text-[var(--teal)]' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <GlobeAltIcon :class="[active ? 'text-[var(--teal)]' : 'text-text-secondary', 'mr-3 size-5']" />
                      All Protocols
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="selectedProtocol = 'openvpn'" :class="[active ? 'bg-[rgba(0,205,171,0.1)] text-[var(--teal)]' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <ProtocolLogo protocol="openvpn" size="md" class="mr-3" />
                      OpenVPN
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="selectedProtocol = 'ipsec'" :class="[active ? 'bg-[rgba(0,205,171,0.1)] text-[var(--teal)]' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <ProtocolLogo protocol="ipsec" size="md" class="mr-3" />
                      IPSec
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>
      </div>

      <!-- Loading State -->
      <div v-if="loading" class="mt-8 pb-12">
        <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
          <div class="px-4 py-12 text-center bg-surface">
            <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
            <p class="mt-2 text-sm text-text-secondary">Loading certificates...</p>
          </div>
        </div>
      </div>

      <!-- Certificate Authorities Tab -->
      <div v-else-if="activeTab === 'cas'" class="mt-8 pb-12">
        <div v-if="filteredCAs.length === 0" class="panel" style="margin:0">
          <div class="empty">
            <div class="ic"><LockClosedIcon /></div>
            <h3>No Certificate Authorities</h3>
            <p>Get started by creating a new CA.</p>
            <button @click="openCreateCAModal" class="btn btn-primary btn-sm">
              <PlusIcon class="h-4 w-4" aria-hidden="true" />
              Create CA
            </button>
          </div>
        </div>

        <div v-else class="if-table panel" style="margin:0">
          <div class="ph">
            <span class="hl"><span class="gi"><LockClosedIcon /></span> Certificate Authorities</span>
            <span style="font-size:11px;color:var(--fg-4);font-family:var(--mono)">{{ filteredCAs.length }} total</span>
          </div>
          <div class="overflow-x-auto">
            <table class="tbl">
              <thead>
                <tr>
                  <th style="width:40px;text-align:center">Protocol</th>
                  <th>
                    <button @click="sortCABy('name')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                      CA Name
                      <span class="ml-1 flex-none">
                        <ChevronDownIcon v-if="caSortColumn === 'name' && caSortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="caSortColumn === 'name' && caSortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th>
                    <button @click="sortCABy('common_name')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                      Common Name
                      <span class="ml-1 flex-none">
                        <ChevronDownIcon v-if="caSortColumn === 'common_name' && caSortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="caSortColumn === 'common_name' && caSortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th>
                    <button @click="sortCABy('agent_id')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                      Agent
                      <span class="ml-1 flex-none">
                        <ChevronDownIcon v-if="caSortColumn === 'agent_id' && caSortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="caSortColumn === 'agent_id' && caSortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th>Key</th>
                  <th>
                    <button @click="sortCABy('certificate_count')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                      Certificates
                      <span class="ml-1 flex-none">
                        <ChevronDownIcon v-if="caSortColumn === 'certificate_count' && caSortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="caSortColumn === 'certificate_count' && caSortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th>
                    <button @click="sortCABy('expires_at')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                      Expires
                      <span class="ml-1 flex-none">
                        <ChevronDownIcon v-if="caSortColumn === 'expires_at' && caSortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="caSortColumn === 'expires_at' && caSortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th style="text-align:right">Actions</th>
                </tr>
              </thead>
              <tbody class="bg-surface divide-y divide-border">
                <tr v-for="ca in paginatedCAs" :key="`${ca.protocol}-${ca.id}`" class="hover:bg-surface-secondary transition-colors">
                  <td style="text-align:center">
                    <ProtocolLogo :protocol="ca.protocol" size="md" class="mx-auto" />
                  </td>
                  <td>
                    <button
                      @click="openCADetail(ca)"
                      class="text-sm font-medium text-primary-600 dark:text-primary-400 hover:underline"
                    >
                      {{ ca.name }}
                    </button>
                  </td>
                  <td>
                    {{ ca.common_name || ca.commonName || '-' }}
                  </td>
                  <td class="ip">
                    {{ ca.agent_id }}
                  </td>
                  <td class="ip">
                    {{ ca.key_type?.toUpperCase() || 'RSA' }} {{ ca.key_size || 4096 }}
                  </td>
                  <td>
                    {{ ca.certificate_count || ca.certificates_issued || 0 }}
                  </td>
                  <td>
                    <span class="pill" :class="caExpiryPillClass(ca.expires_at || ca.not_after)">
                      {{ formatExpiry(ca.expires_at || ca.not_after) }}
                    </span>
                  </td>
                  <td>
                    <div class="if-acts">
                      <AppTooltip text="View Details">
                        <button @click="openCADetail(ca)">
                          <EyeIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                      <AppTooltip text="Issue Certificate">
                        <button @click="openIssueCertModal(ca)">
                          <DocumentPlusIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                      <AppTooltip text="Delete CA">
                        <button class="del" @click="confirmDeleteCA(ca)">
                          <TrashIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <!-- CA Footer -->
          <div class="flex items-center justify-between" style="padding:14px 18px;border-top:1px solid var(--line)">
            <p style="font-size:12px;color:var(--fg-3);font-family:var(--mono)">
              Showing {{ filteredCAs.length > 0 ? (caPage - 1) * pageSize + 1 : 0 }} to {{ Math.min(caPage * pageSize, filteredCAs.length) }} of {{ filteredCAs.length }} CA(s)
            </p>
            <div v-if="caTotalPages > 1" class="flex items-center" style="gap:10px">
              <button
                @click="caPage = Math.max(1, caPage - 1)"
                :disabled="caPage <= 1"
                class="btn btn-ghost btn-sm"
                :class="{ 'opacity-40 cursor-not-allowed': caPage <= 1 }"
              >Previous</button>
              <span style="font-size:12px;color:var(--fg-3);font-family:var(--mono)">{{ caPage }} / {{ caTotalPages }}</span>
              <button
                @click="caPage = Math.min(caTotalPages, caPage + 1)"
                :disabled="caPage >= caTotalPages"
                class="btn btn-ghost btn-sm"
                :class="{ 'opacity-40 cursor-not-allowed': caPage >= caTotalPages }"
              >Next</button>
            </div>
          </div>
        </div>
      </div>

      <!-- Certificates Tab -->
      <div v-else-if="activeTab === 'certificates'" class="mt-8 pb-12">
        <div v-if="filteredCertificates.length === 0" class="panel" style="margin:0">
          <div class="empty">
            <div class="ic"><DocumentIcon /></div>
            <h3>No Certificates</h3>
            <p>Issue certificates from a Certificate Authority.</p>
          </div>
        </div>

        <div v-else class="if-table panel" style="margin:0">
          <div class="ph">
            <span class="hl"><span class="gi"><DocumentIcon /></span> Certificates</span>
            <span style="font-size:11px;color:var(--fg-4);font-family:var(--mono)">{{ filteredCertificates.length }} total</span>
          </div>
          <div class="overflow-x-auto">
            <table class="tbl">
              <thead>
                <tr>
                  <th style="width:40px;text-align:center">Protocol</th>
                  <th>
                    <button @click="sortCertBy('common_name')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                      Common Name
                      <span class="ml-1 flex-none">
                        <ChevronDownIcon v-if="certSortColumn === 'common_name' && certSortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="certSortColumn === 'common_name' && certSortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th>
                    <button @click="sortCertBy('certificate_type')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                      Type
                      <span class="ml-1 flex-none">
                        <ChevronDownIcon v-if="certSortColumn === 'certificate_type' && certSortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="certSortColumn === 'certificate_type' && certSortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th>
                    <button @click="sortCertBy('ca_name')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                      CA
                      <span class="ml-1 flex-none">
                        <ChevronDownIcon v-if="certSortColumn === 'ca_name' && certSortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="certSortColumn === 'ca_name' && certSortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th>Serial</th>
                  <th>
                    <button @click="sortCertBy('status')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                      Status
                      <span class="ml-1 flex-none">
                        <ChevronDownIcon v-if="certSortColumn === 'status' && certSortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="certSortColumn === 'status' && certSortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th>
                    <button @click="sortCertBy('expires_at')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                      Expires
                      <span class="ml-1 flex-none">
                        <ChevronDownIcon v-if="certSortColumn === 'expires_at' && certSortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="certSortColumn === 'expires_at' && certSortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th style="text-align:right">Actions</th>
                </tr>
              </thead>
              <tbody class="bg-surface divide-y divide-border">
                <tr v-for="cert in paginatedCertificates" :key="`${cert.protocol}-${cert.id}`" class="hover:bg-surface-secondary transition-colors">
                  <td style="text-align:center">
                    <ProtocolLogo :protocol="cert.protocol" size="md" class="mx-auto" />
                  </td>
                  <td>
                    <b style="color:var(--fg);font-weight:600">{{ cert.common_name }}</b>
                  </td>
                  <td class="capitalize">
                    {{ cert.certificate_type || cert.type || 'client' }}
                  </td>
                  <td>
                    {{ cert.ca_name || '-' }}
                  </td>
                  <td class="ip">
                    <template v-if="cert.serial_number">{{ cert.serial_number.slice(0, 12) }}...</template>
                    <span v-else class="text-text-tertiary">-</span>
                  </td>
                  <td>
                    <span class="pill" :class="cert.revoked_at ? 'err' : 'on'">
                      {{ cert.revoked_at ? 'Revoked' : 'Active' }}
                    </span>
                  </td>
                  <td>
                    <span class="pill" :class="caExpiryPillClass(cert.expires_at)">
                      {{ formatExpiry(cert.expires_at) }}
                    </span>
                  </td>
                  <td>
                    <div class="if-acts">
                      <AppTooltip text="Regenerate Certificate (revokes old, issues new with current extensions)">
                        <button
                          v-if="!cert.revoked_at && cert.protocol === 'ipsec'"
                          @click="confirmRegenerateCert(cert)"
                        >
                          <ArrowPathIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                      <AppTooltip text="Revoke Certificate">
                        <button
                          v-if="!cert.revoked_at"
                          class="del"
                          @click="confirmRevokeCert(cert)"
                        >
                          <NoSymbolIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                      <AppTooltip text="Download PEM Bundle">
                        <button
                          v-if="cert.protocol === 'ipsec'"
                          @click="downloadCert(cert)"
                        >
                          <ArrowDownTrayIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <!-- Certificates Pagination -->
          <div v-if="certTotalPages > 1" class="flex items-center justify-between" style="padding:14px 18px;border-top:1px solid var(--line)">
            <p style="font-size:12px;color:var(--fg-3);font-family:var(--mono)">
              Showing {{ (certPage - 1) * pageSize + 1 }} to {{ Math.min(certPage * pageSize, filteredCertificates.length) }} of {{ filteredCertificates.length }}
            </p>
            <div class="flex items-center" style="gap:10px">
              <button
                @click="certPage = Math.max(1, certPage - 1)"
                :disabled="certPage <= 1"
                class="btn btn-ghost btn-sm"
                :class="{ 'opacity-40 cursor-not-allowed': certPage <= 1 }"
              >Previous</button>
              <span style="font-size:12px;color:var(--fg-3);font-family:var(--mono)">{{ certPage }} / {{ certTotalPages }}</span>
              <button
                @click="certPage = Math.min(certTotalPages, certPage + 1)"
                :disabled="certPage >= certTotalPages"
                class="btn btn-ghost btn-sm"
                :class="{ 'opacity-40 cursor-not-allowed': certPage >= certTotalPages }"
              >Next</button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- ================================================================== -->
    <!-- CREATE CA MODAL (Headless UI)                                      -->
    <!-- ================================================================== -->
    <TransitionRoot as="template" :show="showCreateCAModal">
      <Dialog as="div" class="relative z-50" @close="closeCreateCAModal">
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
                <div class="dlg-head">
                  <span class="gi"><LockClosedIcon aria-hidden="true" /></span>
                  <div>
                    <span class="k"><span class="br">[</span> VPN · NEW CA <span class="br">]</span></span>
                    <DialogTitle as="h3">Create Certificate Authority</DialogTitle>
                    <p class="sub">Create a new CA for OpenVPN or IPSec</p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="closeCreateCAModal">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>

                <form @submit.prevent="submitCreateCA">
                  <div class="dlg-body">
                    <!-- Protocol Selection -->
                    <div style="margin-bottom:18px">
                      <label class="flabel">Protocol <span class="req">*</span></label>
                      <div class="f2">
                        <div :class="['ocard', caForm.protocol === 'openvpn' ? 'sel' : '']" @click="caForm.protocol = 'openvpn'">
                          <span class="radio"></span>
                          <h4>OpenVPN</h4>
                          <p>TLS-based tunnel protocol</p>
                        </div>
                        <div :class="['ocard', caForm.protocol === 'ipsec' ? 'sel' : '']" @click="caForm.protocol = 'ipsec'">
                          <span class="radio"></span>
                          <h4>IPSec/IKEv2</h4>
                          <p>Native OS VPN protocol</p>
                        </div>
                      </div>
                    </div>

                    <!-- Agent Selection -->
                    <div style="margin-bottom:18px">
                      <label class="flabel">Agent <span class="req">*</span></label>
                      <AppListbox
                        v-model="caForm.agent_id"
                        :options="sortedAgentOptions"
                        placeholder="Select agent..."
                      />
                    </div>

                    <!-- CA Name -->
                    <div style="margin-bottom:18px">
                      <label class="flabel">CA Name <span class="req">*</span></label>
                      <input
                        v-model="caForm.name"
                        type="text"
                        required
                        :placeholder="caForm.protocol === 'openvpn' ? 'Privycs OpenVPN CA' : 'Privycs IPSec CA'"
                        class="inp"
                      />
                    </div>

                    <!-- Common Name -->
                    <div style="margin-bottom:18px">
                      <label class="flabel">Common Name <span class="req">*</span></label>
                      <input
                        v-model="caForm.common_name"
                        type="text"
                        required
                        placeholder="ca.vpn.example.com"
                        class="inp mono"
                      />
                    </div>

                    <!-- Organization Details -->
                    <div class="f2" style="margin-bottom:18px">
                      <div>
                        <label class="flabel">Organization <span class="opt">(optional)</span></label>
                        <input
                          v-model="caForm.organization"
                          type="text"
                          placeholder="Your Company"
                          class="inp"
                        />
                      </div>
                      <div>
                        <label class="flabel">Country <span class="opt">(optional)</span></label>
                        <input
                          v-model="caForm.country"
                          type="text"
                          maxlength="2"
                          placeholder="US"
                          class="inp"
                        />
                        <p class="fhint">2-letter code</p>
                      </div>
                    </div>

                    <div v-if="caForm.protocol === 'openvpn'" class="f2" style="margin-bottom:18px">
                      <div>
                        <label class="flabel">Organizational Unit</label>
                        <input v-model="caForm.organizational_unit" type="text" maxlength="64" class="inp" />
                      </div>
                      <div>
                        <label class="flabel">State/Province</label>
                        <input v-model="caForm.state" type="text" maxlength="64" placeholder="California" class="inp" />
                      </div>
                      <div>
                        <label class="flabel">City</label>
                        <input v-model="caForm.locality" type="text" maxlength="64" placeholder="San Francisco" class="inp" />
                      </div>
                      <div>
                        <label class="flabel">Email</label>
                        <input v-model="caForm.email" type="text" maxlength="64" placeholder="admin@example.com" class="inp" />
                      </div>
                    </div>

                    <!-- Key Settings -->
                    <div class="f2" style="margin-bottom:18px">
                      <div>
                        <label class="flabel">Key Type</label>
                        <AppListbox
                          v-model="caForm.key_type"
                          :options="keyTypeOptions"
                          placeholder="Select key type..."
                        />
                      </div>
                      <div>
                        <label class="flabel">Key Size</label>
                        <AppListbox
                          v-model="caForm.key_size"
                          :options="keySizeOptions"
                          placeholder="Select key size..."
                        />
                      </div>
                    </div>

                    <!-- Validity -->
                    <div>
                      <label class="flabel">Validity (days)</label>
                      <NumberInput
                        v-model="caForm.validity_days"
                        :min="1"
                        :max="7300"
                      />
                      <p class="fhint">Default: 3650 days (10 years)</p>
                    </div>
                  </div>

                  <div class="dlg-foot dlg-foot--end">
                    <div class="foot-btns">
                      <button type="button" @click="closeCreateCAModal" class="btn btn-ghost">
                        Cancel
                      </button>
                      <button
                        type="submit"
                        :disabled="creatingCA || !caForm.protocol || !caForm.agent_id || !caForm.name || !caForm.common_name"
                        :class="['btn btn-primary', (creatingCA || !caForm.protocol || !caForm.agent_id || !caForm.name || !caForm.common_name) ? 'btn-disabled' : '']"
                      >
                        {{ creatingCA ? 'Creating...' : 'Create CA' }}
                      </button>
                    </div>
                  </div>
                </form>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- ================================================================== -->
    <!-- ISSUE CERTIFICATE MODAL (Headless UI)                              -->
    <!-- ================================================================== -->
    <TransitionRoot as="template" :show="showIssueCertModal">
      <Dialog as="div" class="relative z-50" @close="closeIssueCertModal">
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
                  <span class="gi"><DocumentPlusIcon aria-hidden="true" /></span>
                  <div>
                    <span class="k"><span class="br">[</span> VPN · CERTIFICATE <span class="br">]</span></span>
                    <DialogTitle as="h3">Issue Certificate</DialogTitle>
                    <p class="sub">Issue from {{ selectedCAForCert?.name }}</p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="closeIssueCertModal">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>

                <form @submit.prevent="submitIssueCert">
                  <div class="dlg-body">
                    <div style="margin-bottom:18px">
                      <label class="flabel">Common Name <span class="req">*</span></label>
                      <input
                        v-model="certForm.common_name"
                        type="text"
                        required
                        placeholder="user@example.com or server.vpn.local"
                        class="inp mono"
                      />
                    </div>

                    <div style="margin-bottom:18px">
                      <label class="flabel">Certificate Type <span class="req">*</span></label>
                      <div class="f2">
                        <div :class="['ocard', certForm.certificate_type === 'client' ? 'sel' : '']" @click="certForm.certificate_type = 'client'">
                          <span class="radio"></span>
                          <h4>Client</h4>
                        </div>
                        <div :class="['ocard', certForm.certificate_type === 'server' ? 'sel' : '']" @click="certForm.certificate_type = 'server'">
                          <span class="radio"></span>
                          <h4>Server</h4>
                        </div>
                      </div>
                    </div>

                    <div>
                      <label class="flabel">Validity (days)</label>
                      <NumberInput
                        v-model="certForm.validity_days"
                        :min="1"
                        :max="3650"
                      />
                    </div>
                  </div>

                  <div class="dlg-foot dlg-foot--end">
                    <div class="foot-btns">
                      <button type="button" @click="closeIssueCertModal" class="btn btn-ghost">
                        Cancel
                      </button>
                      <button
                        type="submit"
                        :disabled="issuingCert || !certForm.common_name"
                        :class="['btn btn-primary', (issuingCert || !certForm.common_name) ? 'btn-disabled' : '']"
                      >
                        {{ issuingCert ? 'Issuing...' : 'Issue Certificate' }}
                      </button>
                    </div>
                  </div>
                </form>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- ================================================================== -->
    <!-- CA DETAIL MODAL (OpenVPN + IPSec) - Headless UI                    -->
    <!-- ================================================================== -->
    <TransitionRoot as="template" :show="showCADetailModal">
      <Dialog as="div" class="relative z-50" @close="closeCADetailModal">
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
                  <span class="gi"><LockClosedIcon aria-hidden="true" /></span>
                  <div>
                    <span class="k"><span class="br">[</span> CERTIFICATE AUTHORITY <span class="br">]</span></span>
                    <DialogTitle as="h3">{{ detailCA?.name || 'Certificate Authority' }}</DialogTitle>
                    <p class="sub">{{ detailCA?.protocol === 'openvpn' ? 'OpenVPN' : 'IPSec/IKEv2' }} PKI</p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="closeCADetailModal">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>

                <!-- Loading -->
                <div v-if="detailLoading" class="flex items-center justify-center py-16">
                  <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-[var(--teal)] border-r-transparent"></div>
                  <p class="ml-4 text-sm" style="color:var(--fg-3)">Loading CA details...</p>
                </div>

                <!-- Content -->
                <div v-else class="dlg-body">
                  <!-- Stats Row -->
                  <div class="grid grid-cols-3 gap-4 pb-3">
                    <div class="bg-[var(--surface-2)] border border-[var(--line-2)] rounded-[10px] p-4 text-center">
                      <p class="text-[11.5px] font-medium uppercase tracking-wider" style="color:var(--fg-4)">Issued</p>
                      <p class="mt-1 text-2xl font-bold text-text tabular-nums">{{ detailStats.totalIssued }}</p>
                    </div>
                    <div class="bg-[var(--surface-2)] border border-[var(--line-2)] rounded-[10px] p-4 text-center">
                      <p class="text-[11.5px] font-medium uppercase tracking-wider" style="color:var(--fg-4)">Active</p>
                      <p class="mt-1 text-2xl font-bold text-success-600 dark:text-success-400 tabular-nums">{{ detailStats.active }}</p>
                    </div>
                    <div class="bg-[var(--surface-2)] border border-[var(--line-2)] rounded-[10px] p-4 text-center">
                      <p class="text-[11.5px] font-medium uppercase tracking-wider" style="color:var(--fg-4)">Revoked</p>
                      <p class="mt-1 text-2xl font-bold text-error-600 dark:text-error-400 tabular-nums">{{ detailStats.revoked }}</p>
                    </div>
                  </div>

                  <!-- Tabs -->
                  <div class="border-b border-border">
                    <nav class="flex -mb-px space-x-6">
                      <button
                        v-for="tab in detailTabs"
                        :key="tab.id"
                        @click="detailActiveTab = tab.id"
                        :class="[
                          detailActiveTab === tab.id
                            ? 'border-[var(--teal)] text-[var(--teal)]'
                            : 'border-transparent text-text-secondary hover:text-text hover:border-border',
                          'py-3 border-b-2 font-medium text-sm transition-colors whitespace-nowrap'
                        ]"
                      >
                        {{ tab.name }}
                      </button>
                    </nav>
                  </div>

                  <!-- Tab Content -->
                  <div class="py-5">
                    <!-- Overview Tab -->
                    <div v-if="detailActiveTab === 'overview'" class="space-y-6">
                      <div>
                        <h4 class="text-sm font-semibold text-text mb-4">CA Information</h4>
                        <dl class="grid grid-cols-1 sm:grid-cols-2 gap-x-6 gap-y-4">
                          <div>
                            <dt class="text-[12.5px] font-medium text-[var(--fg-2)]">CA Name</dt>
                            <dd v-if="newCAName === null" class="mt-1 flex items-center gap-2 text-sm text-text">
                              {{ detailCAData?.name || '-' }}
                              <AppTooltip v-if="detailCA?.protocol === 'openvpn'" text="Rename">
                                <button type="button" aria-label="Rename" class="text-[var(--fg-3)] hover:text-[var(--teal)]" @click="newCAName = detailCAData?.name || ''">
                                  <PencilIcon class="h-4 w-4" />
                                </button>
                              </AppTooltip>
                            </dd>
                            <dd v-else class="mt-1">
                              <form class="flex items-center gap-2" @submit.prevent="renameDetailCA">
                                <input v-model="newCAName" type="text" maxlength="64" class="inp" aria-label="New Name" />
                                <button type="submit" class="btn btn-primary btn-sm" :disabled="detailBusy !== '' || !newCAName.trim()">Rename</button>
                                <button type="button" class="btn btn-ghost btn-sm" @click="newCAName = null">Cancel</button>
                              </form>
                              <p class="fhint">This only changes the display name in the database. It does not affect any certificate files.</p>
                            </dd>
                          </div>
                          <div>
                            <dt class="text-[12.5px] font-medium text-[var(--fg-2)]">Common Name</dt>
                            <dd class="mt-1 text-sm text-text">{{ detailCAData?.common_name || detailCAData?.commonName || '-' }}</dd>
                          </div>
                          <div>
                            <dt class="text-[12.5px] font-medium text-[var(--fg-2)]">Agent ID</dt>
                            <dd class="mt-1 text-sm text-text">{{ detailCAData?.agent_id || '-' }}</dd>
                          </div>
                          <div>
                            <dt class="text-[12.5px] font-medium text-[var(--fg-2)]">Key</dt>
                            <dd class="mt-1 text-sm text-text">{{ (detailCAData?.key_type || 'RSA').toUpperCase() }} {{ detailCAData?.key_size || 4096 }} bit</dd>
                          </div>
                          <div>
                            <dt class="text-[12.5px] font-medium text-[var(--fg-2)]">Digest</dt>
                            <dd class="mt-1 text-sm text-text">{{ detailCAData?.digest || detailCAData?.digest_algorithm || 'SHA256' }}</dd>
                          </div>
                          <div>
                            <dt class="text-[12.5px] font-medium text-[var(--fg-2)]">Serial</dt>
                            <dd class="mt-1 text-sm font-mono text-text">{{ detailCAData?.ca_serial || detailCAData?.serial_number || '-' }}</dd>
                          </div>
                          <div>
                            <dt class="text-[12.5px] font-medium text-[var(--fg-2)]">Validity</dt>
                            <dd class="mt-1 text-sm text-text">{{ detailCAData?.days_valid || detailCAData?.validity_days || '-' }} days</dd>
                          </div>
                          <div>
                            <dt class="text-[12.5px] font-medium text-[var(--fg-2)]">Created</dt>
                            <dd class="mt-1 text-sm text-text">{{ formatDate(detailCAData?.created_at) }}</dd>
                          </div>
                          <div v-if="detailCAData?.updated_at">
                            <dt class="text-[12.5px] font-medium text-[var(--fg-2)]">Last Updated</dt>
                            <dd class="mt-1 text-sm text-text">{{ formatDate(detailCAData.updated_at) }}</dd>
                          </div>
                          <div v-if="detailCA?.protocol === 'openvpn'">
                            <dt class="text-[12.5px] font-medium text-[var(--fg-2)]">Interfaces</dt>
                            <dd class="mt-1 text-sm text-text">{{ detailCAData?.interface_count ?? 0 }}</dd>
                          </div>
                          <div v-if="detailCAData?.organization">
                            <dt class="text-[12.5px] font-medium text-[var(--fg-2)]">Organization</dt>
                            <dd class="mt-1 text-sm text-text">{{ detailCAData.organization }}</dd>
                          </div>
                          <div v-if="detailCAData?.country">
                            <dt class="text-[12.5px] font-medium text-[var(--fg-2)]">Country</dt>
                            <dd class="mt-1 text-sm text-text">{{ detailCAData.country }}</dd>
                          </div>
                          <div v-if="detailCAData?.organizational_unit">
                            <dt class="text-[12.5px] font-medium text-[var(--fg-2)]">Organizational Unit</dt>
                            <dd class="mt-1 text-sm text-text">{{ detailCAData.organizational_unit }}</dd>
                          </div>
                          <div v-if="detailCAData?.state">
                            <dt class="text-[12.5px] font-medium text-[var(--fg-2)]">State/Province</dt>
                            <dd class="mt-1 text-sm text-text">{{ detailCAData.state }}</dd>
                          </div>
                          <div v-if="detailCAData?.locality">
                            <dt class="text-[12.5px] font-medium text-[var(--fg-2)]">City</dt>
                            <dd class="mt-1 text-sm text-text">{{ detailCAData.locality }}</dd>
                          </div>
                          <div v-if="detailCAData?.email">
                            <dt class="text-[12.5px] font-medium text-[var(--fg-2)]">Email</dt>
                            <dd class="mt-1 text-sm text-text">{{ detailCAData.email }}</dd>
                          </div>
                        </dl>
                      </div>

                      <!-- Certificate PEM Preview -->
                      <div v-if="detailCAData?.ca_cert || detailCACertPEM">
                        <h4 class="text-sm font-semibold text-text mb-3">CA Certificate</h4>
                        <div class="bg-[var(--surface-2)] border border-[var(--line-2)] rounded-[10px] p-4">
                          <pre class="text-xs text-text overflow-x-auto font-mono leading-relaxed">{{ formatCertificate(detailCAData?.ca_cert || detailCACertPEM) }}</pre>
                        </div>
                      </div>
                    </div>

                    <!-- Certificates Tab -->
                    <div v-else-if="detailActiveTab === 'certificates'">
                      <div v-if="detailCerts.length === 0" class="text-center py-10">
                        <DocumentIcon class="mx-auto h-10 w-10" style="color:var(--fg-4)" />
                        <p class="mt-2 text-[11.5px]" style="color:var(--fg-4)">No certificates issued by this CA yet.</p>
                      </div>
                      <div v-else class="overflow-hidden rounded-[10px] border border-[var(--line-2)]">
                        <table class="min-w-full divide-y divide-border">
                          <thead class="bg-[var(--surface-2)]">
                            <tr>
                              <th class="py-3 pl-4 pr-3 text-left text-[11.5px] font-medium uppercase tracking-wider" style="color:var(--fg-4)">Common Name</th>
                              <th class="px-3 py-3 text-left text-[11.5px] font-medium uppercase tracking-wider" style="color:var(--fg-4)">Type</th>
                              <th class="px-3 py-3 text-left text-[11.5px] font-medium uppercase tracking-wider" style="color:var(--fg-4)">Serial</th>
                              <th class="px-3 py-3 text-left text-[11.5px] font-medium uppercase tracking-wider" style="color:var(--fg-4)">Expires</th>
                              <th class="px-3 py-3 text-left text-[11.5px] font-medium uppercase tracking-wider" style="color:var(--fg-4)">Status</th>
                            </tr>
                          </thead>
                          <tbody class="divide-y divide-border">
                            <tr v-for="cert in detailCerts" :key="cert.id || cert.serial" class="hover:bg-surface-hover">
                              <td class="whitespace-nowrap py-3 pl-4 pr-3 text-sm font-medium text-text">
                                {{ cert.cn || cert.common_name }}
                              </td>
                              <td class="whitespace-nowrap px-3 py-3 text-sm text-text-secondary capitalize">
                                {{ cert.certificate_type || cert.type || 'client' }}
                              </td>
                              <td class="whitespace-nowrap px-3 py-3 text-sm font-mono text-text-secondary">
                                {{ (cert.serial || cert.serial_number || '-').toString().slice(0, 16) }}
                              </td>
                              <td class="whitespace-nowrap px-3 py-3 text-sm text-text-secondary">
                                {{ formatDate(cert.expires_at || cert.not_after) }}
                              </td>
                              <td class="whitespace-nowrap px-3 py-3 text-sm">
                                <span
                                  :class="[
                                    (cert.revoked || cert.revoked_at)
                                      ? 'bg-error-100 dark:bg-error-900/30 text-error-700 dark:text-error-300'
                                      : 'bg-success-100 dark:bg-success-900/30 text-success-700 dark:text-success-300',
                                    'inline-flex items-center rounded-full px-2 py-0.5 text-[11px] font-medium'
                                  ]"
                                >
                                  {{ (cert.revoked || cert.revoked_at) ? 'Revoked' : 'Valid' }}
                                </span>
                              </td>
                            </tr>
                          </tbody>
                        </table>
                      </div>
                    </div>

                    <!-- CRL & Security Tab -->
                    <div v-else-if="detailActiveTab === 'security'" class="space-y-6">
                      <div>
                        <h4 class="text-sm font-semibold text-text mb-3">Certificate Revocation List (CRL)</h4>
                        <div v-if="detailCRL" class="bg-[var(--surface-2)] border border-[var(--line-2)] rounded-[10px] p-4">
                          <pre class="text-xs text-text overflow-x-auto max-h-64 font-mono">{{ detailCRL }}</pre>
                        </div>
                        <div v-else class="text-center py-6 bg-[var(--surface-2)] border border-[var(--line-2)] rounded-[10px]">
                          <p class="text-[11.5px]" style="color:var(--fg-4)">No CRL data available.</p>
                        </div>
                      </div>

                      <!-- OpenVPN-specific: DH & TLS-Auth -->
                      <div v-if="detailCA?.protocol === 'openvpn'">
                        <h4 class="text-sm font-semibold text-text mb-3">Diffie-Hellman Parameters</h4>
                        <div class="bg-[var(--surface-2)] border border-[var(--line-2)] rounded-[10px] p-4">
                          <p class="text-[11.5px]" style="color:var(--fg-4)">
                            Key Size: {{ detailCAData?.key_size || 4096 }} bit. DH parameters enhance Perfect Forward Secrecy (PFS).
                          </p>
                        </div>
                      </div>

                      <div v-if="detailCA?.protocol === 'openvpn'">
                        <h4 class="text-sm font-semibold text-text mb-3">TLS-Auth Key</h4>
                        <div class="bg-[var(--surface-2)] border border-[var(--line-2)] rounded-[10px] p-4">
                          <p class="text-[11.5px]" style="color:var(--fg-4)">
                            TLS-Auth adds an additional HMAC layer to SSL/TLS handshake packets for extra security.
                          </p>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Footer Actions -->
                <div class="dlg-foot">
                  <div class="foot-btns">
                    <button
                      @click="downloadCADetailCert"
                      class="btn btn-ghost"
                    >
                      <ArrowDownTrayIcon class="h-4 w-4" />
                      Download CA Cert
                    </button>
                    <button
                      v-if="detailCA?.protocol === 'openvpn'"
                      type="button"
                      :disabled="detailBusy !== ''"
                      @click="generateDetailDH"
                      class="btn btn-ghost"
                    >
                      <KeyIcon class="h-4 w-4" />
                      {{ detailBusy === 'dh' ? 'Generating...' : 'Generate DH' }}
                    </button>
                    <button
                      v-if="detailCA?.protocol === 'openvpn'"
                      type="button"
                      :disabled="detailBusy !== ''"
                      @click="generateDetailTLSAuth"
                      class="btn btn-ghost"
                    >
                      <KeyIcon class="h-4 w-4" />
                      {{ detailBusy === 'tls' ? 'Generating...' : 'Generate TLS-Auth Key' }}
                    </button>
                  </div>
                  <button
                    @click="closeCADetailModal"
                    class="btn btn-primary"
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

    <!-- ================================================================== -->
    <!-- CONFIRM DELETE MODAL (Headless UI)                                  -->
    <!-- ================================================================== -->
    <TransitionRoot as="template" :show="showConfirmDialog">
      <Dialog as="div" class="relative z-[60]" @close="showConfirmDialog = false">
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
                    <TrashIcon v-if="confirmConfig.kind === 'delete'" aria-hidden="true" />
                    <NoSymbolIcon v-else-if="confirmConfig.kind === 'revoke'" aria-hidden="true" />
                    <ArrowPathIcon v-else-if="confirmConfig.kind === 'regenerate'" aria-hidden="true" />
                    <ExclamationTriangleIcon v-else aria-hidden="true" />
                  </span>
                  <div>
                    <span class="k"><span class="br">[</span> CONFIRM ACTION <span class="br">]</span></span>
                    <DialogTitle as="h3">{{ confirmConfig.title }}</DialogTitle>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="showConfirmDialog = false">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>

                <div class="dlg-body">
                  <p class="fhint" style="margin-top:0;font-size:13px;color:var(--fg-2)">{{ confirmConfig.message }}</p>
                </div>

                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button
                      type="button"
                      @click="showConfirmDialog = false"
                      class="btn btn-ghost"
                    >
                      Cancel
                    </button>
                    <button
                      type="button"
                      @click="handleConfirmAction"
                      class="btn btn-danger"
                    >
                      {{ confirmConfig.confirmText || 'Delete' }}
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
import { tr } from '@/i18n'
import { showDateTime } from '@/utils/dateTime'
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  ArrowLeftIcon,
  PlusIcon,
  LockClosedIcon,
  CheckCircleIcon,
  XCircleIcon,
  EyeIcon,
  TrashIcon,
  DocumentPlusIcon,
  DocumentIcon,
  NoSymbolIcon,
  ArrowDownTrayIcon,
  ArrowPathIcon,
  ShieldCheckIcon,
  KeyIcon,
  PencilIcon,
  XMarkIcon,
  ExclamationTriangleIcon,
  GlobeAltIcon
} from '@heroicons/vue/24/outline'
import { ChevronDownIcon, ChevronUpIcon, ChevronUpDownIcon } from '@heroicons/vue/20/solid'
import StrongSwanIcon from '@/components/icons/StrongSwanIcon.vue'
import ProtocolLogo from '@/components/ui/ProtocolLogo.vue'
import { Menu, MenuButton, MenuItems, MenuItem, Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import { useToast } from '@/composables/useToast'
import { apiRequest } from '@/config/api'
import AppListbox from '@/components/ui/AppListbox.vue'
import NumberInput from '@/components/ui/NumberInput.vue'

// OpenVPN API
import {
  getOpenVPNCAs,
  createOpenVPNCA,
  getOpenVPNCA,
  getOpenVPNInterfaces,
  getOpenVPNClients,
  getOpenVPNCRL,
  generateOpenVPNDH,
  generateOpenVPNTLSAuth,
  renameOpenVPNCA,
  deleteOpenVPNCA,
  downloadOpenVPNClientConfig,
  revokeOpenVPNClientCert
} from '@/services/openvpnApi'

// IPSec API
import {
  getIPSecCAs,
  createIPSecCA,
  getIPSecCA,
  getIPSecCertificates,
  issueIPSecCertificate,
  getIPSecCACertificate,
  getIPSecCRL,
  deleteIPSecCA,
  downloadIPSecCertificate,
  revokeIPSecCertificate,
  regenerateIPSecCertificate
} from '@/services/ipsecApi'

import AppTooltip from '@/components/ui/AppTooltip.vue'
const { showToast } = useToast()

// Active tab (URL-synced via child route path)
const route = useRoute()
const router = useRouter()
const certPathToTab = { 'cas': 'cas', 'list': 'certificates' }
const certTabToPath = { 'cas': 'cas', 'certificates': 'list' }
const getTabFromPath = () => {
  const segment = route.path.split('/').filter(Boolean).pop() || ''
  return certPathToTab[segment] || 'cas'
}
const activeTab = ref(getTabFromPath())
watch(activeTab, (newTab) => {
  const pathSegment = certTabToPath[newTab] || newTab
  const targetPath = `/vpn/certificates/${pathSegment}`
  if (route.path !== targetPath) router.replace(targetPath)
})
watch(() => route.path, () => {
  const tab = getTabFromPath()
  if (tab !== activeTab.value) activeTab.value = tab
})

// State
const loading = ref(true)
const selectedProtocol = ref('all')
const searchQuery = ref('')

// Sorting state (separate per tab)
const caSortColumn = ref(null)
const caSortOrder = ref(null)
const certSortColumn = ref(null)
const certSortOrder = ref(null)

// Pagination state
const caPage = ref(1)
const certPage = ref(1)
const pageSize = ref(10)

// Protocol label for dropdown
const protocolLabel = computed(() => {
  if (selectedProtocol.value === 'openvpn') return tr('OpenVPN')
  if (selectedProtocol.value === 'ipsec') return tr('IPSec')
  return tr('All Protocols')
})

// 3-state sort toggle (asc -> desc -> clear)
const sortCABy = (column) => {
  if (caSortColumn.value === column) {
    if (caSortOrder.value === 'asc') caSortOrder.value = 'desc'
    else { caSortColumn.value = null; caSortOrder.value = null }
  } else {
    caSortColumn.value = column
    caSortOrder.value = 'asc'
  }
  caPage.value = 1
}

const sortCertBy = (column) => {
  if (certSortColumn.value === column) {
    if (certSortOrder.value === 'asc') certSortOrder.value = 'desc'
    else { certSortColumn.value = null; certSortOrder.value = null }
  } else {
    certSortColumn.value = column
    certSortOrder.value = 'asc'
  }
  certPage.value = 1
}

// Data
const openVPNCAs = ref([])
const ipsecCAs = ref([])
const openVPNCertificates = ref([])
const ipsecCertificates = ref([])
const availableAgents = ref([])

// Agent dropdown options sorted alphabetically (A->Z, case-insensitive)
const sortedAgentOptions = computed(() =>
  [...(availableAgents.value ?? [])]
    .sort((a, b) => String(a).localeCompare(String(b), undefined, { sensitivity: 'base', numeric: true }))
    .map(a => ({ value: a, label: a }))
)

// Modals
const showCreateCAModal = ref(false)
const showIssueCertModal = ref(false)
const selectedCAForCert = ref(null)
const creatingCA = ref(false)
const issuingCert = ref(false)

// CA Detail Modal
const showCADetailModal = ref(false)
const detailCA = ref(null)
const detailCAData = ref(null)
const detailLoading = ref(false)
const detailActiveTab = ref('overview')
const detailCerts = ref([])
const detailCRL = ref(null)
const detailCACertPEM = ref(null)
const newCAName = ref(null) // null = not renaming
const detailBusy = ref('') // what the site is generating or saving
const detailStats = ref({ totalIssued: 0, active: 0, revoked: 0 })

// Confirm Dialog
const showConfirmDialog = ref(false)
const confirmConfig = ref({ title: '', message: '', confirmText: 'Delete', onConfirm: null })

// Forms
const caForm = ref({
  protocol: 'openvpn',
  agent_id: '',
  name: '',
  common_name: '',
  organization: '',
  country: '',
  organizational_unit: '',
  state: '',
  locality: '',
  email: '',
  key_type: 'rsa',
  key_size: 4096,
  validity_days: 3650
})

// v0.9.0.16: key_size options depend on key_type. RSA -> bit count,
// ECDSA -> NIST curve identifier. Computed so the AppListbox swaps
// options automatically when the user flips key_type.
const keyTypeOptions = computed(() => [
  { value: 'rsa', label: tr('RSA') },
  ...(caForm.value.protocol === 'ipsec' ? [{ value: 'ecdsa', label: tr('ECDSA') }] : []),
])
const keySizeOptions = computed(() => {
  if (caForm.value.protocol === 'openvpn') {
    return [
      { value: 2048, label: tr('2048 bit') },
      { value: 4096, label: tr('4096 bit') },
    ]
  }
  if (caForm.value.key_type === 'rsa') {
    return [
      { value: 2048, label: tr('2048 bit') },
      { value: 3072, label: tr('3072 bit') },
      { value: 4096, label: tr('4096 bit') },
    ]
  }
  return [
    { value: 256, label: 'P-256' },
    { value: 384, label: 'P-384' },
    { value: 521, label: 'P-521' },
  ]
})

const certForm = ref({
  common_name: '',
  certificate_type: 'client',
  validity_days: 365
})

// Detail tabs
const detailTabs = [
  { id: 'overview', name: tr('Overview') },
  { id: 'certificates', name: tr('Issued Certificates') },
  { id: 'security', name: tr('CRL & Security') }
]

// Combined CAs
const allCAs = computed(() => {
  const openvpn = openVPNCAs.value.map(ca => ({ ...ca, protocol: 'openvpn' }))
  const ipsec = ipsecCAs.value.map(ca => ({ ...ca, protocol: 'ipsec' }))
  return [...openvpn, ...ipsec]
})

// Filtered CAs (with sorting)
const filteredCAs = computed(() => {
  let cas = allCAs.value
  if (selectedProtocol.value !== 'all') {
    cas = cas.filter(ca => ca.protocol === selectedProtocol.value)
  }
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    cas = cas.filter(ca =>
      ca.name?.toLowerCase().includes(query) ||
      ca.common_name?.toLowerCase().includes(query) ||
      ca.agent_id?.toLowerCase().includes(query)
    )
  }
  // Apply sorting
  if (caSortColumn.value && caSortOrder.value) {
    cas = [...cas].sort((a, b) => {
      let aVal = a[caSortColumn.value]
      let bVal = b[caSortColumn.value]
      // Handle certificate_count alias
      if (caSortColumn.value === 'certificate_count') {
        aVal = a.certificate_count || a.certificates_issued || 0
        bVal = b.certificate_count || b.certificates_issued || 0
      }
      // Handle expires alias
      if (caSortColumn.value === 'expires_at') {
        aVal = a.expires_at || a.not_after || ''
        bVal = b.expires_at || b.not_after || ''
      }
      if (aVal == null) aVal = ''
      if (bVal == null) bVal = ''
      if (typeof aVal === 'string') aVal = aVal.toLowerCase()
      if (typeof bVal === 'string') bVal = bVal.toLowerCase()
      if (aVal < bVal) return caSortOrder.value === 'asc' ? -1 : 1
      if (aVal > bVal) return caSortOrder.value === 'asc' ? 1 : -1
      return 0
    })
  }
  return cas
})

// Paginated CAs
const caTotalPages = computed(() => Math.max(1, Math.ceil(filteredCAs.value.length / pageSize.value)))
const paginatedCAs = computed(() => {
  const start = (caPage.value - 1) * pageSize.value
  return filteredCAs.value.slice(start, start + pageSize.value)
})

// All Certificates
const allCertificates = computed(() => {
  const openvpn = openVPNCertificates.value.map(cert => ({ ...cert, protocol: 'openvpn' }))
  const ipsec = ipsecCertificates.value.map(cert => ({ ...cert, protocol: 'ipsec' }))
  return [...openvpn, ...ipsec]
})

// Filtered Certificates (with sorting)
const filteredCertificates = computed(() => {
  let certs = allCertificates.value
  if (selectedProtocol.value !== 'all') {
    certs = certs.filter(cert => cert.protocol === selectedProtocol.value)
  }
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    certs = certs.filter(cert =>
      cert.common_name?.toLowerCase().includes(query) ||
      cert.ca_name?.toLowerCase().includes(query)
    )
  }
  // Apply sorting
  if (certSortColumn.value && certSortOrder.value) {
    certs = [...certs].sort((a, b) => {
      let aVal = a[certSortColumn.value]
      let bVal = b[certSortColumn.value]
      // Handle status sorting (revoked_at presence)
      if (certSortColumn.value === 'status') {
        aVal = a.revoked_at ? 'revoked' : 'active'
        bVal = b.revoked_at ? 'revoked' : 'active'
      }
      // Handle type alias
      if (certSortColumn.value === 'certificate_type') {
        aVal = a.certificate_type || a.type || 'client'
        bVal = b.certificate_type || b.type || 'client'
      }
      if (aVal == null) aVal = ''
      if (bVal == null) bVal = ''
      if (typeof aVal === 'string') aVal = aVal.toLowerCase()
      if (typeof bVal === 'string') bVal = bVal.toLowerCase()
      if (aVal < bVal) return certSortOrder.value === 'asc' ? -1 : 1
      if (aVal > bVal) return certSortOrder.value === 'asc' ? 1 : -1
      return 0
    })
  }
  return certs
})

// Paginated Certificates
const certTotalPages = computed(() => Math.max(1, Math.ceil(filteredCertificates.value.length / pageSize.value)))
const paginatedCertificates = computed(() => {
  const start = (certPage.value - 1) * pageSize.value
  return filteredCertificates.value.slice(start, start + pageSize.value)
})

// Stats
const stats = computed(() => ({
  totalCAs: allCAs.value.length,
  openVPNCAs: openVPNCAs.value.length,
  ipsecCAs: ipsecCAs.value.length,
  totalIssued: allCAs.value.reduce((sum, ca) =>
    sum + (ca.certificate_count || ca.certificates_issued || 0), 0),
  totalActive: allCertificates.value.filter(c => !c.revoked_at).length,
  totalRevoked: allCertificates.value.filter(c => c.revoked_at).length
}))

// Helpers
const formatExpiry = (date) => {
  if (!date) return '-'
  const d = new Date(date)
  const now = new Date()
  const daysUntil = Math.ceil((d - now) / (1000 * 60 * 60 * 24))
  if (daysUntil < 0) return tr('Expired')
  if (daysUntil < 30) return tr('{0} days', [daysUntil])
  if (daysUntil < 365) return tr('{0} months', [Math.floor(daysUntil / 30)])
  return tr('{0} years', [Math.floor(daysUntil / 365)])
}

// Console-kit .pill modifier for expiry status: err (expired), warn (<30d), off (default)
const caExpiryPillClass = (date) => {
  if (!date) return 'off'
  const d = new Date(date)
  const now = new Date()
  const daysUntil = Math.ceil((d - now) / (1000 * 60 * 60 * 24))
  if (daysUntil < 0) return 'err'
  if (daysUntil < 30) return 'warn'
  return 'off'
}

const formatDate = (date) => {
  if (!date) return 'N/A'
  return showDateTime(date)
}

const formatCertificate = (cert) => {
  if (!cert) return tr('No certificate data')
  const lines = cert.split('\n')
  const filtered = lines.filter(line =>
    !line.includes('BEGIN CERTIFICATE') &&
    !line.includes('END CERTIFICATE')
  )
  return `-----BEGIN CERTIFICATE-----\n${filtered.slice(0, 8).join('\n')}\n... (truncated) ...\n-----END CERTIFICATE-----`
}

// Load Data
const loadData = async () => {
  loading.value = true
  try {
    // Phase 1: Load CAs and agents in parallel
    await Promise.all([
      loadOpenVPNCAs(),
      loadIPSecCAs(),
      loadAgents()
    ])
    // Phase 2: Load certificates (depends on CAs being loaded first)
    await Promise.all([
      loadOpenVPNCertificates(),
      loadIPSecCertificates()
    ])
  } finally {
    loading.value = false
  }
}

// The lists come in pages; a certificate missing here could not be revoked.
const PAGE = 1000
const loadAllPages = async (load, key, params = {}) => {
  const items = []
  for (;;) {
    const response = await load({ ...params, limit: PAGE, offset: items.length })
    const page = response?.data?.[key] || response?.[key] || (Array.isArray(response) ? response : [])
    items.push(...page)
    if (page.length < PAGE) return items
  }
}

const loadOpenVPNCAs = async () => {
  try {
    const response = await getOpenVPNCAs()
    openVPNCAs.value = response.cas || response || []
  } catch (error) {
    console.error('Failed to load OpenVPN CAs:', error)
    showToast(tr('The OpenVPN certificate authorities could not be loaded'), 'error')
  }
}

const loadIPSecCAs = async () => {
  try {
    ipsecCAs.value = await loadAllPages(getIPSecCAs, 'cas')
  } catch (error) {
    console.error('Failed to load IPSec CAs:', error)
    showToast(tr('The IPSec certificate authorities could not be loaded'), 'error')
  }
}

const loadOpenVPNCertificates = async () => {
  try {
    const allClients = []
    if (openVPNCAs.value.length === 0) {
      openVPNCertificates.value = []
      return
    }
    const allInterfaces = await loadAllPages(getOpenVPNInterfaces, 'interfaces')
    for (const ca of openVPNCAs.value) {
      try {
        const caInterfaces = allInterfaces.filter(iface => iface.ca_id === ca.id)

        for (const iface of caInterfaces) {
          const clients = await loadAllPages(getOpenVPNClients, 'clients', { interface_id: iface.id })
          clients.forEach(client => {
            allClients.push({
              id: client.id,
              common_name: client.client_name || client.common_name,
              certificate_type: 'client',
              serial_number: client.certificate_serial || '',
              ca_name: ca.name,
              expires_at: client.certificate_expires_at,
              revoked_at: client.certificate_revoked ? client.certificate_revoked_at || true : null
            })
          })
        }
      } catch (err) {
        console.warn(`Failed to load OpenVPN certificates for CA ${ca.id}:`, err)
        showToast(tr('The certificates of "{0}" could not be loaded', [ca.name]), 'error')
      }
    }
    openVPNCertificates.value = allClients
  } catch (error) {
    console.error('Failed to load OpenVPN certificates:', error)
  }
}

const loadIPSecCertificates = async () => {
  try {
    const allCerts = []
    for (const ca of ipsecCAs.value) {
      try {
        const certs = await loadAllPages(params => getIPSecCertificates(ca.id, params), 'certificates')
        certs.forEach(cert => { cert.ca_name = ca.name })
        allCerts.push(...certs)
      } catch (err) {
        console.warn(`Failed to load certificates for CA ${ca.id}:`, err)
        showToast(tr('The certificates of "{0}" could not be loaded', [ca.name]), 'error')
      }
    }
    ipsecCertificates.value = allCerts
  } catch (error) {
    console.error('Failed to load IPSec certificates:', error)
  }
}

const loadAgents = async () => {
  try {
    const response = await apiRequest('/api/v1/agents')
    const agents = response.agents || response || []
    availableAgents.value = agents.map(a => a.id || a.agent_id).filter(Boolean)
    if (availableAgents.value.length === 0) {
      availableAgents.value = []
    }
  } catch (error) {
    console.error('Failed to load agents:', error)
    availableAgents.value = []
  }
}

// Create CA Modal
const openCreateCAModal = () => { showCreateCAModal.value = true }
const closeCreateCAModal = () => {
  showCreateCAModal.value = false
  caForm.value = {
    protocol: 'openvpn', agent_id: '', name: '', common_name: '',
    organization: '', country: '', organizational_unit: '', state: '', locality: '', email: '', key_type: 'rsa', key_size: 4096, validity_days: 3650
  }
}

const submitCreateCA = async () => {
  creatingCA.value = true
  try {
    const data = {
      agent_id: caForm.value.agent_id,
      name: caForm.value.name,
      common_name: caForm.value.common_name,
      organization: caForm.value.organization || undefined,
      country: caForm.value.country || undefined,
      key_type: caForm.value.key_type,
      key_size: caForm.value.key_size,
      validity_days: caForm.value.validity_days
    }
    if (caForm.value.protocol === 'openvpn') {
      for (const field of ['organizational_unit', 'state', 'locality', 'email']) {
        if (caForm.value[field]) data[field] = caForm.value[field]
      }
      await createOpenVPNCA(data)
    } else {
      await createIPSecCA(data)
    }
    showToast(tr('CA "{0}" created successfully', [data.name]), 'success')
    closeCreateCAModal()
    await loadData()
  } catch (error) {
    console.error('Failed to create CA:', error)
    showToast(error.message || tr('Failed to create CA'), 'error')
  } finally {
    creatingCA.value = false
  }
}

// Issue Certificate Modal
const openIssueCertModal = async (ca) => {
  selectedCAForCert.value = ca
  showIssueCertModal.value = true
  try {
    const { config } = await apiRequest('/api/v1/settings/device-certificates')
    certForm.value.validity_days = config.validity_years * 365
  } catch {
    // The field keeps its preset; it can be changed by hand.
  }
}

const closeIssueCertModal = () => {
  showIssueCertModal.value = false
  selectedCAForCert.value = null
  certForm.value = { common_name: '', certificate_type: 'client', validity_days: 365 }
}

const submitIssueCert = async () => {
  if (!selectedCAForCert.value) return
  issuingCert.value = true
  try {
    const data = {
      common_name: certForm.value.common_name,
      certificate_type: certForm.value.certificate_type,
      validity_days: certForm.value.validity_days
    }
    if (selectedCAForCert.value.protocol === 'ipsec') {
      await issueIPSecCertificate(selectedCAForCert.value.id, data)
    } else {
      showToast(tr('OpenVPN certificate issuance not yet implemented'), 'warning')
      closeIssueCertModal()
      return
    }
    showToast(tr('Certificate for "{0}" issued successfully', [data.common_name]), 'success')
    closeIssueCertModal()
    await loadData()
  } catch (error) {
    console.error('Failed to issue certificate:', error)
    showToast(error.message || tr('Failed to issue certificate'), 'error')
  } finally {
    issuingCert.value = false
  }
}

// CA Detail Modal
const openCADetail = async (ca) => {
  detailCA.value = ca
  newCAName.value = null
  detailActiveTab.value = 'overview'
  detailCAData.value = null
  detailCerts.value = []
  detailCRL.value = null
  detailCACertPEM.value = null
  detailStats.value = { totalIssued: 0, active: 0, revoked: 0 }
  showCADetailModal.value = true
  detailLoading.value = true

  try {
    if (ca.protocol === 'openvpn') {
      await loadOpenVPNCADetail(ca.id)
    } else {
      await loadIPSecCADetail(ca.id)
    }
  } catch (error) {
    console.error('Failed to load CA detail:', error)
    showToast(tr('Failed to load CA details'), 'error')
  } finally {
    detailLoading.value = false
  }
}

const loadOpenVPNCADetail = async (caId) => {
  const response = await getOpenVPNCA(caId)
  detailCAData.value = response.data || response

  // Load certificates from interfaces using this CA
  try {
    const allInterfaces = await loadAllPages(getOpenVPNInterfaces, 'interfaces')
    const caInterfaces = allInterfaces.filter(iface => iface.ca_id === parseInt(caId))

    const allClients = []
    for (const iface of caInterfaces) {
      const clients = await loadAllPages(getOpenVPNClients, 'clients', { interface_id: iface.id })
      allClients.push(...clients)
    }

    detailCerts.value = allClients.map(client => ({
      cn: client.client_name,
      serial: client.certificate_serial || 'N/A',
      issued_at: client.certificate_issued_at,
      expires_at: client.certificate_expires_at,
      revoked: client.certificate_revoked
    }))

    detailStats.value = {
      totalIssued: allClients.length,
      active: allClients.filter(c => !c.certificate_revoked).length,
      revoked: allClients.filter(c => c.certificate_revoked).length
    }
  } catch (error) {
    console.warn('Failed to load OpenVPN CA statistics:', error)
  }

  // Load CRL
  try {
    const crlResponse = await getOpenVPNCRL(caId)
    detailCRL.value = crlResponse?.crl_pem || crlResponse?.data?.crl_pem || null
  } catch (error) {
    if (!error.message?.includes('404') && error.status !== 404) {
      console.warn('Failed to load CRL:', error)
    }
  }
}

const loadIPSecCADetail = async (caId) => {
  const response = await getIPSecCA(caId)
  detailCAData.value = response.data || response

  // Load certificate PEM
  try {
    const certResponse = await getIPSecCACertificate(caId)
    detailCACertPEM.value = certResponse?.certificate || certResponse?.ca_cert || certResponse?.data?.certificate || null
  } catch (error) {
    console.warn('Failed to load IPSec CA certificate:', error)
  }

  // Load certificates
  try {
    const certs = await loadAllPages(params => getIPSecCertificates(caId, params), 'certificates')
    detailCerts.value = certs

    detailStats.value = {
      totalIssued: certs.length,
      active: certs.filter(c => !c.revoked_at).length,
      revoked: certs.filter(c => c.revoked_at).length
    }
  } catch (error) {
    console.warn('Failed to load IPSec certificates:', error)
  }

  // Load CRL
  try {
    const crlResponse = await getIPSecCRL(caId)
    detailCRL.value = crlResponse?.crl_pem || crlResponse?.data?.crl_pem || null
  } catch (error) {
    if (!error.message?.includes('404') && error.status !== 404) {
      console.warn('Failed to load IPSec CRL:', error)
    }
  }
}

const closeCADetailModal = () => {
  showCADetailModal.value = false
  detailCA.value = null
  detailCAData.value = null
}

const downloadCADetailCert = () => {
  const certPEM = detailCAData.value?.ca_cert || detailCACertPEM.value
  if (!certPEM) {
    showToast(tr('No CA certificate available for download'), 'warning')
    return
  }
  savePEM(certPEM, `${detailCA.value?.name || 'ca'}-certificate.crt`)
  showToast(tr('CA certificate downloaded'), 'success')
}

const savePEM = (text, filename) => {
  const url = window.URL.createObjectURL(new Blob([text], { type: 'application/x-pem-file' }))
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  document.body.appendChild(a)
  a.click()
  window.URL.revokeObjectURL(url)
  document.body.removeChild(a)
}

const renameDetailCA = async () => {
  const ca = detailCA.value
  const name = newCAName.value.trim()
  if (!name) return
  if (name === detailCAData.value?.name) {
    newCAName.value = null
    return
  }
  detailBusy.value = 'rename'
  try {
    await renameOpenVPNCA(ca.id, name)
    showToast(tr('CA renamed to "{0}"', [name]), 'success')
    if (detailCA.value?.id === ca.id) {
      detailCA.value = { ...ca, name }
      detailCAData.value = { ...detailCAData.value, name }
      newCAName.value = null
    }
    await loadData()
  } catch (error) {
    console.error('Failed to rename CA:', error)
    showToast(error.message || tr('Failed to rename CA'), 'error')
  } finally {
    detailBusy.value = ''
  }
}

// The site generates the parameters or the key; they are only downloaded.
const generateDetailDH = async () => {
  const { id, name } = detailCA.value
  detailBusy.value = 'dh'
  showToast(tr('The site generates the DH parameters. This can take several minutes; leave this page open.'), 'info')
  try {
    const response = await generateOpenVPNDH(id, detailCAData.value?.key_size || 2048)
    const params = response?.data?.result?.dh_params
    if (!params) throw new Error(tr('The site returned no parameters'))
    savePEM(params, `${name}-dh.pem`)
    showToast(tr('The DH parameters were generated and downloaded. They are not applied to any interface.'), 'success')
  } catch (error) {
    console.error('Failed to generate DH params:', error)
    showToast(error.message || tr('Failed to generate DH parameters'), 'error')
  } finally {
    detailBusy.value = ''
  }
}

const generateDetailTLSAuth = async () => {
  const { id, name } = detailCA.value
  detailBusy.value = 'tls'
  try {
    const response = await generateOpenVPNTLSAuth(id)
    const key = response?.data?.result?.tls_auth_key
    if (!key) throw new Error(tr('The site returned no key'))
    savePEM(key, `${name}-ta.key`)
    showToast(tr('The TLS-Auth key was generated and downloaded. It is not applied to any interface.'), 'success')
  } catch (error) {
    console.error('Failed to generate TLS-Auth key:', error)
    showToast(error.message || tr('Failed to generate TLS-Auth key'), 'error')
  } finally {
    detailBusy.value = ''
  }
}

// Delete CA
const confirmDeleteCA = (ca) => {
  confirmConfig.value = {
    kind: 'delete',
    title: tr('Delete {0} CA', [ca.protocol === 'openvpn' ? tr('OpenVPN') : tr('IPSec')]),
    message: tr('Are you sure you want to delete CA "{0}"? This action cannot be undone and will invalidate all certificates issued by this CA.', [ca.name]),
    confirmText: tr('Delete CA'),
    onConfirm: async () => {
      try {
        if (ca.protocol === 'openvpn') {
          await deleteOpenVPNCA(ca.id)
        } else {
          await deleteIPSecCA(ca.id)
        }
        showToast(tr('CA "{0}" deleted successfully', [ca.name]), 'success')
        await loadData()
      } catch (error) {
        console.error('Failed to delete CA:', error)
        showToast(error.message || tr('Failed to delete CA'), 'error')
      }
    }
  }
  showConfirmDialog.value = true
}

const handleConfirmAction = () => {
  showConfirmDialog.value = false
  if (confirmConfig.value.onConfirm) {
    confirmConfig.value.onConfirm()
  }
}

const confirmRevokeCert = (cert) => {
  const protocolLabel = cert.protocol === 'openvpn' ? tr('OpenVPN') : tr('IPSec')
  confirmConfig.value = {
    kind: 'revoke',
    title: tr('Revoke {0} Certificate', [protocolLabel]),
    message: tr('Are you sure you want to revoke "{0}"? This will permanently invalidate the certificate and disconnect any active VPN sessions using it. This action cannot be undone.', [cert.common_name]),
    confirmText: tr('Revoke Certificate'),
    onConfirm: async () => {
      try {
        if (cert.protocol === 'openvpn') {
          await revokeOpenVPNClientCert(cert.id)
        } else {
          const result = await revokeIPSecCertificate(cert.id)
          if (result?.warning) showToast(result.warning, 'warning', 15000)
        }
        showToast(tr('Certificate "{0}" has been revoked', [cert.common_name]), 'success')
        await loadData()
      } catch (error) {
        console.error('Failed to revoke certificate:', error)
        showToast(error.message || tr('Failed to revoke certificate'), 'error')
      }
    }
  }
  showConfirmDialog.value = true
}

// Regenerate an IPSec client certificate. This revokes the existing one and
// issues a fresh cert with the same CN / SANs / validity window but built by
// the current gateway code path, so it gets all extensions Windows IKEv2
// requires (Enhanced Key Usage: Client Authentication, CRL DP, KeyUsage).
// Users need to re-download the .sswan profile after regenerate to pick up
// the new cert on their device.
const confirmRegenerateCert = (cert) => {
  confirmConfig.value = {
    kind: 'regenerate',
    title: tr('Regenerate IPSec Certificate'),
    message: tr('Regenerate "{0}"? The current certificate will be revoked and a fresh one issued with the same identity but current extensions. Any active VPN session using the old certificate will be disconnected, and the user must re-download their .sswan profile to connect again.', [cert.common_name]),
    confirmText: tr('Regenerate Certificate'),
    onConfirm: async () => {
      try {
        const result = await regenerateIPSecCertificate(cert.id)
        if (result?.warning) showToast(result.warning, 'warning', 15000)
        showToast(tr('Certificate "{0}" regenerated — user needs to re-download the profile', [cert.common_name]), 'success')
        await loadData()
      } catch (error) {
        console.error('Failed to regenerate certificate:', error)
        showToast(error.message || tr('Failed to regenerate certificate'), 'error')
      }
    }
  }
  showConfirmDialog.value = true
}

const downloadCert = async (cert) => {
  try {
    // Route download by protocol
    if (cert.protocol === 'openvpn') {
      // downloadOpenVPNClientConfig returns the .ovpn text; it was fetched
      // and discarded here, so "downloaded" was reported but no file saved.
      const config = await downloadOpenVPNClientConfig(cert.id)
      const url = URL.createObjectURL(new Blob([config], { type: 'application/x-openvpn-profile' }))
      const a = document.createElement('a')
      a.href = url
      a.download = `${cert.common_name || 'client'}.ovpn`
      document.body.appendChild(a)
      a.click()
      document.body.removeChild(a)
      URL.revokeObjectURL(url)
      showToast(tr('Configuration for "{0}" downloaded', [cert.common_name]), 'success')
      return
    }

    // IPSec: download PEM bundle
    const bundle = await downloadIPSecCertificate(cert.id)

    // Build PEM bundle content
    let content = ''
    if (bundle.certificate) {
      content += `# Client Certificate: ${bundle.common_name}\n`
      content += bundle.certificate + '\n'
    }
    if (bundle.private_key) {
      content += `# Private Key: ${bundle.common_name}\n`
      content += bundle.private_key + '\n'
    }
    if (bundle.ca_certificate) {
      content += `# CA Certificate: ${bundle.ca_name}\n`
      content += bundle.ca_certificate + '\n'
    }

    // Trigger browser download
    const blob = new Blob([content], { type: 'application/x-pem-file' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `${cert.common_name || 'certificate'}.pem`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)

    showToast(tr('Certificate "{0}" downloaded', [cert.common_name]), 'success')
  } catch (err) {
    console.error('Failed to download certificate:', err)
    showToast(tr('Failed to download certificate: {0}', [(err.message || tr('Unknown error'))]), 'error')
  }
}

// Reset pagination when filters change
watch([selectedProtocol, searchQuery], () => {
  caPage.value = 1
  certPage.value = 1
})

// Watch for key type changes to adjust key size
watch(() => caForm.value.protocol, (protocol) => {
  if (protocol !== 'openvpn') return
  caForm.value.key_type = 'rsa'
  if (caForm.value.key_size !== 2048) caForm.value.key_size = 4096
})
watch(() => caForm.value.key_type, (newType) => {
  if (newType === 'rsa') {
    caForm.value.key_size = 4096
  } else {
    caForm.value.key_size = 384
  }
})

onMounted(() => {
  loadData()
})
</script>

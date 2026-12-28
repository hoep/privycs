<template>
  <div class="min-h-screen">
    <!-- Header -->
    <div class="pt-2">
      <div class="py-6">
        <div class="flex flex-wrap items-center justify-between gap-4">
          <div class="flex items-center space-x-4">
            <router-link
              to="/vpn"
              class="p-2 hover:bg-surface-hover rounded-lg transition-colors"
            >
              <ArrowLeftIcon class="h-5 w-5 text-text-secondary" />
            </router-link>
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
                <LockClosedIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <span class="ekg">// PKI MANAGEMENT</span>
              <h1 class="text-2xl font-semibold text-text">
                  PKI Management
                </h1>
                <p class="text-sm text-text-secondary">
                  Manage Certificate Authorities and PKI infrastructure
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <span class="inline-flex items-center rounded-md bg-primary-50 dark:bg-primary-900/30 px-2.5 py-1 text-xs font-medium text-primary-700 dark:text-primary-300 ring-1 ring-inset ring-primary-700/10">
              OpenVPN
            </span>
            <button
              @click="openCreateModal"
              class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-700"
            >
              <PlusIcon class="-ml-0.5 h-5 w-5" />
              Create CA
            </button>
          </div>
        </div>
      </div>
    </div>

    <div class="py-8">
      <!-- Stats Cards -->
      <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Certificate Authorities</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.total }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <LockClosedIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Certificates Issued</p>
                <p class="mt-3 text-4xl font-bold text-primary-600 dark:text-primary-400 tabular-nums leading-tight">{{ stats.issued }}</p>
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
          <div class="p-6 h-[150px] flex flex-col justify-between">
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
      </div>

      <!-- CAs Table -->
      <div class="card overflow-hidden">
        <div class="px-6 py-4 border-b border-border">
          <h2 class="text-lg font-semibold text-text">Certificate Authorities</h2>
        </div>

        <div v-if="loading" class="p-12 text-center">
          <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-secondary-600 border-r-transparent"></div>
          <p class="mt-4 text-sm text-text-secondary">Loading CAs...</p>
        </div>

        <div v-else-if="cas.length === 0" class="p-12 text-center">
          <LockClosedIcon class="mx-auto h-12 w-12 text-text-secondary" />
          <h3 class="mt-2 text-sm font-medium text-text">No Certificate Authorities</h3>
          <p class="mt-1 text-sm text-text-secondary">Get started by creating a new CA.</p>
          <div class="mt-6">
            <button
              @click="openCreateModal"
              class="inline-flex items-center rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-700"
            >
              <PlusIcon class="-ml-0.5 mr-1.5 h-5 w-5" />
              Create CA
            </button>
          </div>
        </div>

        <div v-else class="overflow-x-auto">
          <table class="min-w-full divide-y divide-border">
            <thead class="bg-surface-secondary">
              <tr>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="sortBy('name')" class="group inline-flex">
                    CA Name
                    <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text">
                      <ChevronDownIcon v-if="sortColumn === 'name' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'name' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="sortBy('agent_id')" class="group inline-flex">
                    Agent
                    <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text">
                      <ChevronDownIcon v-if="sortColumn === 'agent_id' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'agent_id' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="sortBy('key_size')" class="group inline-flex">
                    Key Size
                    <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text">
                      <ChevronDownIcon v-if="sortColumn === 'key_size' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'key_size' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="sortBy('ca_serial')" class="group inline-flex">
                    Serial
                    <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text">
                      <ChevronDownIcon v-if="sortColumn === 'ca_serial' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'ca_serial' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="sortBy('certificates_issued')" class="group inline-flex">
                    Issued
                    <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text">
                      <ChevronDownIcon v-if="sortColumn === 'certificates_issued' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'certificates_issued' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">Actions</th>
              </tr>
            </thead>
            <tbody class="bg-surface divide-y divide-border">
              <tr v-for="ca in sortedCAs" :key="ca.id" class="hover:bg-surface-hover">
                <td class="px-6 py-4 whitespace-nowrap">
                  <router-link
                    :to="`/vpn/openvpn/pki/cas/${ca.id}`"
                    class="text-sm font-medium text-primary-600 dark:text-primary-400 hover:text-[var(--teal)] hover:underline"
                  >
                    {{ ca.name }}
                  </router-link>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-text">
                  {{ ca.agent_id }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-text">
                  {{ ca.key_size }} bit
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary">
                  #{{ ca.ca_serial }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-text">
                  {{ ca.certificates_issued || 0 }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right text-sm">
                  <AppTooltip text="Quick View">
                  <button
                    @click="openCADetail(ca)"
                    class="p-1.5 text-text-secondary hover:text-[var(--teal)] hover:text-[var(--teal)] hover:bg-surface-hover rounded-md transition-colors"
                   
                  >
                    <EyeIcon class="h-5 w-5" />
                  </button>
                  </AppTooltip>
                </td>
              </tr>
            </tbody>
          </table>
          <div class="px-6 py-4 border-t border-border">
            <div class="flex items-center justify-between">
              <span class="text-sm text-text-secondary">
                {{ sortedCAs.length }} item(s)
              </span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Create CA Modal -->
    <TransitionRoot as="template" :show="showCreateModal">
      <Dialog class="relative z-50" @close="closeCreateModal">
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
              <DialogPanel class="dlg dlg--md">
                <form @submit.prevent="submitCreate">
                  <!-- ================= HEADER ================= -->
                  <div class="dlg-head">
                    <span class="gi">
                      <LockClosedIcon aria-hidden="true" />
                    </span>
                    <div>
                      <span class="k"><span class="br">[</span> CREATE CERTIFICATE AUTHORITY <span class="br">]</span></span>
                      <DialogTitle as="h2">Create Certificate Authority</DialogTitle>
                    </div>
                    <button type="button" class="x" aria-label="Close" @click="closeCreateModal">
                      <XMarkIcon class="h-5 w-5" />
                    </button>
                  </div>

                  <div class="dlg-body">
                    <div class="space-y-6">
                      <!-- Agent Selection -->
                      <div>
                        <label class="flabel">Agent <span class="req">*</span></label>
                        <AppListbox
                          v-model="selectedAgent"
                          :options="availableAgents"
                          placeholder="Select agent..."
                        />
                      </div>

                      <!-- CA Name -->
                      <div>
                        <label class="flabel">CA Name <span class="req">*</span></label>
                        <input
                          v-model="formData.name"
                          type="text"
                          required
                          placeholder="Privycs OpenVPN CA"
                          class="inp"
                        />
                      </div>

                      <!-- Organization Details -->
                      <div class="f2">
                        <div>
                          <label class="flabel">Organization</label>
                          <input
                            v-model="formData.organization"
                            type="text"
                            placeholder="Privycs Inc"
                            class="inp"
                          />
                        </div>
                        <div>
                          <label class="flabel">Organizational Unit</label>
                          <input
                            v-model="formData.organizational_unit"
                            type="text"
                            placeholder="IT Security"
                            class="inp"
                          />
                        </div>
                      </div>

                      <!-- Location -->
                      <div class="f3">
                        <div>
                          <label class="flabel">Country</label>
                          <input
                            v-model="formData.country"
                            type="text"
                            maxlength="2"
                            placeholder="US"
                            class="inp"
                          />
                          <p class="fhint">2-letter code</p>
                        </div>
                        <div>
                          <label class="flabel">State/Province</label>
                          <input
                            v-model="formData.state"
                            type="text"
                            placeholder="California"
                            class="inp"
                          />
                        </div>
                        <div>
                          <label class="flabel">City</label>
                          <input
                            v-model="formData.city"
                            type="text"
                            placeholder="San Francisco"
                            class="inp"
                          />
                        </div>
                      </div>

                      <!-- Email -->
                      <div>
                        <label class="flabel">Email</label>
                        <input
                          v-model="formData.email"
                          type="email"
                          placeholder="admin@example.com"
                          class="inp"
                        />
                      </div>

                      <!-- Key Settings -->
                      <div class="f2">
                        <div>
                          <label class="flabel">Key Size <span class="req">*</span></label>
                          <AppListbox
                            v-model="formData.key_size"
                            :options="keySizeOptions"
                          />
                        </div>
                        <div>
                          <label class="flabel">Validity (days) <span class="req">*</span></label>
                          <NumberInput
                            v-model="formData.validity_days"
                            :min="1"
                            placeholder="3650"
                          />
                          <p class="fhint">Default: 10 years</p>
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- ================= FOOTER ================= -->
                  <div class="dlg-foot dlg-foot--end">
                    <div class="foot-btns">
                      <button
                        type="button"
                        @click="closeCreateModal"
                        class="btn btn-ghost"
                      >
                        Cancel
                      </button>
                      <button
                        type="submit"
                        :disabled="creating || !formData.name || !formData.agent_id"
                        class="btn btn-primary"
                        :class="(creating || !formData.name || !formData.agent_id) ? 'btn-disabled' : ''"
                      >
                        {{ creating ? 'Creating CA...' : 'Create CA' }}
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

    <!-- CA Detail Modal -->
    <TransitionRoot as="template" :show="showDetailModal && !!selectedCA">
      <Dialog class="relative z-50" @close="closeCADetail">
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
              <DialogPanel class="dlg dlg--lg">
                <!-- ================= HEADER ================= -->
                <div class="dlg-head">
                  <span class="gi">
                    <LockClosedIcon aria-hidden="true" />
                  </span>
                  <div>
                    <span class="k"><span class="br">[</span> CERTIFICATE AUTHORITY DETAILS <span class="br">]</span></span>
                    <DialogTitle as="h2">{{ selectedCA?.name }}</DialogTitle>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="closeCADetail">
                    <XMarkIcon class="h-5 w-5" />
                  </button>
                </div>

                <!-- ================= BODY ================= -->
                <div class="dlg-body space-y-6">
                  <!-- Basic Information -->
                  <div>
                    <div class="sec-t" style="margin-bottom:12px">Basic Information</div>
                    <dl class="f2">
                      <div>
                        <dt class="flabel" style="margin-bottom:4px">CA Name</dt>
                        <dd style="color:var(--fg);font-size:14px">{{ selectedCA?.name }}</dd>
                      </div>
                      <div>
                        <dt class="flabel" style="margin-bottom:4px">Agent ID</dt>
                        <dd style="color:var(--fg);font-size:14px">{{ selectedCA?.agent_id }}</dd>
                      </div>
                      <div>
                        <dt class="flabel" style="margin-bottom:4px">Serial Number</dt>
                        <dd style="color:var(--fg);font-size:14px;font-family:var(--mono)">#{{ selectedCA?.ca_serial }}</dd>
                      </div>
                      <div>
                        <dt class="flabel" style="margin-bottom:4px">Key Size</dt>
                        <dd style="color:var(--fg);font-size:14px">{{ selectedCA?.key_size }} bit</dd>
                      </div>
                      <div v-if="selectedCA?.key_algorithm">
                        <dt class="flabel" style="margin-bottom:4px">Algorithm</dt>
                        <dd style="color:var(--fg);font-size:14px">{{ selectedCA.key_algorithm }}</dd>
                      </div>
                      <div v-if="selectedCA?.digest_algorithm">
                        <dt class="flabel" style="margin-bottom:4px">Digest</dt>
                        <dd style="color:var(--fg);font-size:14px">{{ selectedCA.digest_algorithm }}</dd>
                      </div>
                    </dl>
                  </div>

                  <!-- Certificate Statistics -->
                  <div>
                    <div class="sec-t" style="margin-bottom:12px">Certificate Statistics</div>
                    <div v-if="loadingStats" class="flex items-center justify-center py-4">
                      <div class="h-5 w-5 animate-spin rounded-full border-2 border-secondary-600 border-r-transparent"></div>
                      <span class="ml-2" style="color:var(--fg-2);font-size:14px">Loading statistics...</span>
                    </div>
                    <dl v-else class="f2" style="grid-template-columns:repeat(4,1fr)">
                      <div style="border:1px solid var(--line);border-radius:11px;background:var(--surface-2);padding:12px 14px">
                        <dt style="font-size:11px;text-transform:uppercase;letter-spacing:.06em;color:var(--fg-3)">Interfaces</dt>
                        <dd style="font-size:20px;font-weight:700;color:var(--fg);margin-top:4px">{{ caStats.interfaces }}</dd>
                      </div>
                      <div style="border:1px solid var(--line);border-radius:11px;background:var(--surface-2);padding:12px 14px">
                        <dt style="font-size:11px;text-transform:uppercase;letter-spacing:.06em;color:var(--fg-3)">Clients Issued</dt>
                        <dd style="font-size:20px;font-weight:700;color:var(--teal);margin-top:4px">{{ caStats.clientsIssued }}</dd>
                      </div>
                      <div style="border:1px solid var(--line);border-radius:11px;background:var(--surface-2);padding:12px 14px">
                        <dt style="font-size:11px;text-transform:uppercase;letter-spacing:.06em;color:var(--fg-3)">Active</dt>
                        <dd style="font-size:20px;font-weight:700;color:var(--teal);margin-top:4px">{{ caStats.clientsActive }}</dd>
                      </div>
                      <div style="border:1px solid var(--line);border-radius:11px;background:var(--surface-2);padding:12px 14px">
                        <dt style="font-size:11px;text-transform:uppercase;letter-spacing:.06em;color:var(--fg-3)">Revoked</dt>
                        <dd style="font-size:20px;font-weight:700;color:var(--fg);margin-top:4px">{{ caStats.clientsRevoked }}</dd>
                      </div>
                    </dl>
                  </div>

                  <!-- Organization Details -->
                  <div v-if="selectedCA?.organization || selectedCA?.country">
                    <div class="sec-t" style="margin-bottom:12px">Organization</div>
                    <dl class="f2">
                      <div v-if="selectedCA?.organization">
                        <dt class="flabel" style="margin-bottom:4px">Organization</dt>
                        <dd style="color:var(--fg);font-size:14px">{{ selectedCA.organization }}</dd>
                      </div>
                      <div v-if="selectedCA?.organizational_unit">
                        <dt class="flabel" style="margin-bottom:4px">Organizational Unit</dt>
                        <dd style="color:var(--fg);font-size:14px">{{ selectedCA.organizational_unit }}</dd>
                      </div>
                      <div v-if="selectedCA?.country">
                        <dt class="flabel" style="margin-bottom:4px">Country</dt>
                        <dd style="color:var(--fg);font-size:14px">{{ selectedCA.country }}</dd>
                      </div>
                      <div v-if="selectedCA?.state">
                        <dt class="flabel" style="margin-bottom:4px">State/Province</dt>
                        <dd style="color:var(--fg);font-size:14px">{{ selectedCA.state }}</dd>
                      </div>
                      <div v-if="selectedCA?.locality">
                        <dt class="flabel" style="margin-bottom:4px">City/Locality</dt>
                        <dd style="color:var(--fg);font-size:14px">{{ selectedCA.locality }}</dd>
                      </div>
                      <div v-if="selectedCA?.email">
                        <dt class="flabel" style="margin-bottom:4px">Email</dt>
                        <dd style="color:var(--fg);font-size:14px">{{ selectedCA.email }}</dd>
                      </div>
                    </dl>
                  </div>

                  <!-- Validity Period -->
                  <div>
                    <div class="sec-t" style="margin-bottom:12px">Validity Period</div>
                    <dl class="f2">
                      <div v-if="selectedCA?.not_before">
                        <dt class="flabel" style="margin-bottom:4px">Valid From</dt>
                        <dd style="color:var(--fg);font-size:14px">{{ showDateTime(selectedCA.not_before) }}</dd>
                      </div>
                      <div v-if="selectedCA?.not_after">
                        <dt class="flabel" style="margin-bottom:4px">Valid Until</dt>
                        <dd style="color:var(--fg);font-size:14px">{{ showDateTime(selectedCA.not_after) }}</dd>
                      </div>
                      <div v-if="selectedCA?.created_at">
                        <dt class="flabel" style="margin-bottom:4px">Created At</dt>
                        <dd style="color:var(--fg);font-size:14px">{{ showDateTime(selectedCA.created_at) }}</dd>
                      </div>
                      <div v-if="selectedCA?.updated_at">
                        <dt class="flabel" style="margin-bottom:4px">Last Updated</dt>
                        <dd style="color:var(--fg);font-size:14px">{{ showDateTime(selectedCA.updated_at) }}</dd>
                      </div>
                    </dl>
                  </div>

                  <!-- File Paths -->
                  <div v-if="selectedCA?.ca_cert_path || selectedCA?.ca_key_path">
                    <div class="sec-t" style="margin-bottom:12px">File Locations</div>
                    <dl class="grid grid-cols-1 gap-y-3">
                      <div v-if="selectedCA?.ca_cert_path">
                        <dt class="flabel" style="margin-bottom:6px">Certificate Path</dt>
                        <dd style="font-family:var(--mono);font-size:12px;color:var(--fg-2);background:var(--surface-2);border:1px solid var(--line);border-radius:9px;padding:9px 11px;word-break:break-all">{{ selectedCA.ca_cert_path }}</dd>
                      </div>
                      <div v-if="selectedCA?.ca_key_path">
                        <dt class="flabel" style="margin-bottom:6px">Private Key Path</dt>
                        <dd style="font-family:var(--mono);font-size:12px;color:var(--fg-2);background:var(--surface-2);border:1px solid var(--line);border-radius:9px;padding:9px 11px;word-break:break-all">{{ selectedCA.ca_key_path }}</dd>
                      </div>
                    </dl>
                  </div>
                </div>

                <!-- ================= FOOTER ================= -->
                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button
                      type="button"
                      @click="closeCADetail"
                      class="btn btn-ghost"
                    >
                      Close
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
import { ref, computed, onMounted } from 'vue'
import { PlusIcon, EyeIcon, ArrowLeftIcon, LockClosedIcon, CheckCircleIcon, XCircleIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import { ChevronUpDownIcon, ChevronDownIcon, ChevronUpIcon } from '@heroicons/vue/20/solid'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import { getOpenVPNCAs, createOpenVPNCA, getOpenVPNInterfaces, getOpenVPNClients } from '@/services/openvpnApi'
import { apiRequest } from '@/config/api'
import { useToast } from '@/composables/useToast'
import NumberInput from '@/components/ui/NumberInput.vue'
import AppTooltip from '@/components/ui/AppTooltip.vue'
import AppListbox from '@/components/ui/AppListbox.vue'

const { showToast } = useToast()

const loading = ref(true)
const cas = ref([])
const showCreateModal = ref(false)
const showDetailModal = ref(false)
const selectedCA = ref(null)
const creating = ref(false)
const availableAgents = ref([])
const sortColumn = ref(null)
const sortOrder = ref(null)

// CA Detail Statistics
const loadingStats = ref(false)
const caStats = ref({
  interfaces: 0,
  clientsIssued: 0,
  clientsRevoked: 0,
  clientsActive: 0
})

const formData = ref({
  agent_id: '',
  name: '',
  organization: '',
  organizational_unit: '',
  country: '',
  state: '',
  city: '',
  email: '',
  key_size: 4096,
  validity_days: 3650
})

// Computed stats from CA data
const stats = computed(() => {
  const total = cas.value.length
  // Count CAs with certificates_issued > 0 (if available)
  const issued = cas.value.reduce((sum, ca) => sum + (ca.certificates_issued || 0), 0)
  // Count CAs with certificates_revoked > 0 (if available)
  const revoked = cas.value.reduce((sum, ca) => sum + (ca.certificates_revoked || 0), 0)

  return {
    total,
    issued,
    revoked
  }
})

// Sorted CAs
const sortedCAs = computed(() => {
  let sorted = [...cas.value]

  if (sortColumn.value && sortOrder.value) {
    sorted.sort((a, b) => {
      const aVal = a[sortColumn.value]
      const bVal = b[sortColumn.value]

      if (aVal === null || aVal === undefined) return 1
      if (bVal === null || bVal === undefined) return -1

      if (typeof aVal === 'string' && typeof bVal === 'string') {
        return sortOrder.value === 'asc'
          ? aVal.localeCompare(bVal)
          : bVal.localeCompare(aVal)
      }

      if (typeof aVal === 'number' && typeof bVal === 'number') {
        return sortOrder.value === 'asc' ? aVal - bVal : bVal - aVal
      }

      return 0
    })
  }

  return sorted
})

// Sort function
const sortBy = (column) => {
  if (sortColumn.value === column) {
    // Same column clicked: cycle through states
    if (sortOrder.value === 'asc') {
      sortOrder.value = 'desc'
    } else if (sortOrder.value === 'desc') {
      // Third click: clear sorting
      sortColumn.value = null
      sortOrder.value = null
    }
  } else {
    // Different column clicked: start with ascending
    sortColumn.value = column
    sortOrder.value = 'asc'
  }
}

// Key size options
const keySizeOptions = [
  { value: 2048, label: tr('2048 bit') },
  { value: 3072, label: tr('3072 bit') },
  { value: 4096, label: tr('4096 bit (recommended)') }
]

const selectedKeySize = computed({
  get: () => keySizeOptions.find(opt => opt.value === formData.value.key_size) || keySizeOptions[2],
  set: (option) => { formData.value.key_size = option.value }
})

const selectedAgent = computed({
  get: () => formData.value.agent_id,
  set: (agentId) => { formData.value.agent_id = agentId }
})

const loadCAs = async () => {
  try {
    loading.value = true
    const response = await getOpenVPNCAs()

    // API returns { cas: [...], total: X }
    if (response && response.cas) {
      cas.value = response.cas || []
    } else if (response && Array.isArray(response)) {
      // Fallback if API returns array directly
      cas.value = response
    }
  } catch (error) {
    console.error('Failed to load OpenVPN CAs:', error)
    showToast(tr('Failed to load Certificate Authorities'), 'error')
  } finally {
    loading.value = false
  }
}

// Load the connected sites. A CA is generated on its site, so every connected
// site is a valid choice -- also one without OpenVPN yet, where the first CA is
// created. This used to list the sites of existing OpenVPN interfaces and read
// them from response.data, which that endpoint does not have
// ({interfaces, total, ...}): "t.map is not a function", and the list was
// always empty.
const loadAvailableAgents = async () => {
  try {
    const response = await apiRequest('/api/v1/agents')
    const list = Array.isArray(response) ? response : (response?.agents || response?.data || [])
    const agents = new Set(list.map(a => a.agent_id || a.id).filter(Boolean))
    availableAgents.value = Array.from(agents).sort()

    // If no agents, add default
    if (availableAgents.value.length === 0) {
      availableAgents.value = []
    }
  } catch (error) {
    console.error('Failed to load agents:', error)
    // Fallback to default agent
    availableAgents.value = []
  }
}

const closeCreateModal = () => {
  showCreateModal.value = false
  // Reset form
  formData.value = {
    agent_id: '',
    name: '',
    organization: '',
    organizational_unit: '',
    country: '',
    state: '',
    city: '',
    email: '',
    key_size: 4096,
    validity_days: 3650
  }
}

const openCreateModal = () => {
  showCreateModal.value = true
  loadAvailableAgents()
}

const openCADetail = async (ca) => {
  selectedCA.value = ca
  showDetailModal.value = true
  // Reset and load statistics
  caStats.value = { interfaces: 0, clientsIssued: 0, clientsRevoked: 0, clientsActive: 0 }
  await loadCAStatistics(ca.id)
}

const closeCADetail = () => {
  showDetailModal.value = false
  selectedCA.value = null
  caStats.value = { interfaces: 0, clientsIssued: 0, clientsRevoked: 0, clientsActive: 0 }
}

// Load statistics for a specific CA (interfaces and client certificates)
const loadCAStatistics = async (caId) => {
  try {
    loadingStats.value = true

    // Get all interfaces
    const interfacesResponse = await getOpenVPNInterfaces()
    const allInterfaces = interfacesResponse.data?.interfaces || interfacesResponse.interfaces || interfacesResponse.data || []

    // Filter interfaces using this CA
    const caInterfaces = allInterfaces.filter(iface => iface.ca_id === parseInt(caId))
    caStats.value.interfaces = caInterfaces.length

    // Get all clients for interfaces using this CA
    let totalIssued = 0
    let totalRevoked = 0

    for (const iface of caInterfaces) {
      try {
        const clientsResponse = await getOpenVPNClients({ interface_id: iface.id })
        const clients = clientsResponse.data?.clients || clientsResponse.clients || []

        totalIssued += clients.length
        totalRevoked += clients.filter(c => c.certificate_revoked).length
      } catch (err) {
        console.warn(`Failed to load clients for interface ${iface.id}:`, err)
      }
    }

    caStats.value.clientsIssued = totalIssued
    caStats.value.clientsRevoked = totalRevoked
    caStats.value.clientsActive = totalIssued - totalRevoked

  } catch (error) {
    console.error('Failed to load CA statistics:', error)
  } finally {
    loadingStats.value = false
  }
}

const submitCreate = async () => {
  try {
    creating.value = true

    // Prepare data (remove empty optional fields)
    const data = {
      agent_id: formData.value.agent_id,
      name: formData.value.name,
      key_size: formData.value.key_size,
      days_valid: formData.value.validity_days
    }

    if (formData.value.organization) data.organization = formData.value.organization
    if (formData.value.organizational_unit) data.organizational_unit = formData.value.organizational_unit
    if (formData.value.country) data.country = formData.value.country
    if (formData.value.state) data.state = formData.value.state
    if (formData.value.city) data.locality = formData.value.city
    if (formData.value.email) data.email = formData.value.email

    await createOpenVPNCA(data)

    showToast(tr('CA "{0}" created successfully', [data.name]), 'success')

    // Reload CAs and close modal
    await loadCAs()
    closeCreateModal()
  } catch (error) {
    console.error('Failed to create OpenVPN CA:', error)
    showToast(error.message || tr('Failed to create Certificate Authority'), 'error')
  } finally {
    creating.value = false
  }
}

onMounted(() => {
  loadCAs()
})
</script>

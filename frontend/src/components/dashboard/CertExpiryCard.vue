<template>
  <div class="card overflow-hidden">
    <div class="px-4 py-3 border-b border-border">
      <h3 class="text-base font-semibold text-text flex items-center space-x-2">
        <div class="p-1.5 rounded-lg bg-primary-600">
          <LockClosedIcon class="h-4 w-4 text-white" />
        </div>
        <span>Certificates</span>
      </h3>
    </div>

    <div v-if="loading" class="flex items-center justify-center py-12">
      <div class="h-8 w-8 animate-spin rounded-full border-4 border-primary-500 border-r-transparent"></div>
    </div>

    <div v-else class="p-4 overflow-y-auto max-h-[300px] space-y-2">
      <div v-for="cert in sortedCerts" :key="cert.domain"
        class="px-3 py-2.5 rounded-lg subcard border border-transparent hover:border-border transition-all">
        <div class="flex items-center justify-between mb-1.5">
          <div class="flex items-center gap-2 min-w-0">
            <span class="h-2 w-2 rounded-full flex-shrink-0" :class="dotColor(cert.daysUntilExpiry)" />
            <span class="text-sm font-medium text-text truncate">{{ cert.wildcard ? '*.'+cert.domain : cert.domain }}</span>
          </div>
          <span class="text-sm font-bold tabular-nums flex-shrink-0 ml-3" :class="daysColor(cert.daysUntilExpiry)">
            {{ cert.daysUntilExpiry }}d
          </span>
        </div>
        <div class="flex items-center gap-2">
          <div class="h-1.5 rounded-full bg-surface-secondary overflow-hidden flex-1">
            <div
              class="h-full rounded-full transition-all duration-500"
              :class="barColor(cert.daysUntilExpiry)"
              :style="{ width: Math.min(cert.daysUntilExpiry / 90 * 100, 100) + '%' }"
            />
          </div>
          <span class="text-[11px] text-text-tertiary flex-shrink-0">{{ cert.issuer || 'Unknown' }}</span>
          <span v-if="cert.autoRenewal" class="text-[11px] text-success-500 font-medium flex-shrink-0">Auto</span>
        </div>
      </div>

      <div v-if="!certs.length" class="text-center py-8">
        <LockClosedIcon class="mx-auto h-10 w-10 text-text-tertiary" />
        <h3 class="mt-3 text-sm font-medium text-text">No certificates</h3>
        <p class="mt-1 text-sm text-text-secondary">Configure SSL under Settings</p>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { LockClosedIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'

const certs = ref([])
const loading = ref(true)

const sortedCerts = computed(() => {
  return [...certs.value].sort((a, b) => a.daysUntilExpiry - b.daysUntilExpiry)
})

function barColor(days) {
  if (days > 30) return 'bg-success-500'
  if (days > 7) return 'bg-warning-500'
  return 'bg-error-500'
}

function dotColor(days) {
  if (days > 30) return 'bg-success-500'
  if (days > 7) return 'bg-warning-500'
  return 'bg-error-500'
}

function daysColor(days) {
  if (days > 30) return 'text-success-600 dark:text-success-400'
  if (days > 7) return 'text-warning-600 dark:text-warning-400'
  return 'text-error-600 dark:text-error-400'
}

async function loadCerts() {
  // Discover domain names from SSL config API (scans /etc/letsencrypt/live/)
  let domainNames = []

  try {
    const resp = await apiRequest('/api/v1/ssl/config')
    if (resp?.certificate_domains?.length) {
      domainNames = resp.certificate_domains
    }
  } catch { /* ignore */ }

  // Step 2: Check each domain's certificate status
  const results = []
  for (const domain of domainNames) {
    try {
      const status = await apiRequest(`/api/v1/ssl/certificate/${domain}/status`)
      if (status && status.exists) {
        results.push({
          domain: status.domain || domain,
          daysUntilExpiry: status.daysUntilExpiry ?? status.daysLeft ?? 0,
          issuer: status.issuer || '',
          isValid: status.isValid ?? true,
          autoRenewal: true,
          wildcard: status.wildcard || false,
        })
      }
    } catch { /* skip */ }
  }

  certs.value = results
  loading.value = false
}

onMounted(() => {
  loadCerts()
})
</script>

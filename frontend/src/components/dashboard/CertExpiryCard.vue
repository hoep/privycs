<template>
  <div class="card overflow-hidden">
    <div class="p-6 border-b border-border">
      <h3 class="text-xl font-semibold text-text flex items-center space-x-3">
        <div class="p-2 rounded-lg bg-primary-600">
          <LockClosedIcon class="h-5 w-5 text-white" />
        </div>
        <span>Certificates</span>
      </h3>
    </div>

    <div v-if="loading" class="flex items-center justify-center py-12">
      <div class="h-8 w-8 animate-spin rounded-full border-4 border-primary-500 border-r-transparent"></div>
    </div>

    <div v-else class="p-6 space-y-5">
      <div v-for="cert in sortedCerts" :key="cert.domain"
        class="p-3 rounded-xl subcard border border-transparent hover:border-border transition-all">
        <div class="flex items-center justify-between mb-2">
          <div class="flex items-center gap-2">
            <span class="h-2 w-2 rounded-full flex-shrink-0" :class="dotColor(cert.daysUntilExpiry)" />
            <span class="text-sm font-medium text-text">{{ cert.wildcard ? '*.'+cert.domain : cert.domain }}</span>
          </div>
          <span class="text-sm font-bold tabular-nums" :class="daysColor(cert.daysUntilExpiry)">
            {{ cert.daysUntilExpiry }}d
          </span>
        </div>
        <div class="h-2 rounded-full bg-surface-secondary overflow-hidden">
          <div
            class="h-full rounded-full transition-all duration-500"
            :class="barColor(cert.daysUntilExpiry)"
            :style="{ width: Math.min(cert.daysUntilExpiry / 90 * 100, 100) + '%' }"
          />
        </div>
        <div class="flex items-center justify-between mt-2">
          <span class="text-xs text-text-tertiary">Issuer: {{ cert.issuer || 'Unknown' }}</span>
          <span v-if="cert.autoRenewal" class="text-xs text-emerald-500 font-medium">Auto-renew</span>
        </div>
      </div>

      <div v-if="!certs.length" class="text-center py-12">
        <LockClosedIcon class="mx-auto h-12 w-12 text-text-tertiary" />
        <h3 class="mt-4 text-sm font-medium text-text">No certificates</h3>
        <p class="mt-2 text-sm text-text-secondary">Configure SSL under Settings</p>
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
  // Step 1: Discover domain names from various sources
  let domainNames = []

  try {
    const configs = await apiRequest('/api/v1/ssl/configs')
    const configList = Array.isArray(configs) ? configs : (configs?.data || [])
    domainNames = configList.map(c => c.domain).filter(Boolean)
  } catch { /* ignore */ }

  if (domainNames.length === 0) {
    try {
      const certList = await apiRequest('/api/v1/ssl/certificates')
      if (Array.isArray(certList)) {
        domainNames = certList.map(c => c.domain).filter(Boolean)
      }
    } catch { /* ignore */ }
  }

  // Fallback to known domains
  if (domainNames.length === 0) {
    domainNames = ['privycs.com', 'vpn1.example.com']
  }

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

<template>
  <div class="panel" style="position:relative">
    <div class="ph">
      <span class="hl"><span class="gi"><LockClosedIcon /></span> Certificates</span>
    </div>

    <div v-if="loading" class="flex items-center justify-center py-12">
      <div class="h-8 w-8 animate-spin rounded-full border-4 border-primary-500 border-r-transparent"></div>
    </div>

    <div v-else ref="scrollEl" class="pb" style="overflow-y:auto;max-height:300px">
      <template v-if="certs.length">
        <div v-for="cert in sortedCerts" :key="cert.domain" class="dx-cert">
          <div class="r1">
            <span class="cdot" :style="{ background: cert.daysUntilExpiry > 30 ? 'var(--teal)' : cert.daysUntilExpiry > 7 ? 'var(--warn-fg)' : 'var(--danger-fg)' }"></span>
            <span class="dom">{{ cert.wildcard ? '*.' + cert.domain : cert.domain }}</span>
            <span class="days" :style="{ color: cert.daysUntilExpiry > 30 ? 'var(--teal)' : cert.daysUntilExpiry > 7 ? 'var(--warn-fg)' : 'var(--danger-fg)' }">{{ cert.daysUntilExpiry }}d</span>
          </div>
          <div class="bar">
            <i :style="{ width: Math.min(cert.daysUntilExpiry / 90 * 100, 100) + '%', background: cert.daysUntilExpiry > 30 ? 'var(--teal)' : cert.daysUntilExpiry > 7 ? 'var(--warn-fg)' : 'var(--danger-fg)' }"></i>
          </div>
          <div class="meta">
            <span>{{ cert.issuer || 'Unknown' }}</span>
            <span>{{ cert.autoRenewal ? 'Auto' : 'Manual' }}</span>
          </div>
        </div>
      </template>

      <div v-if="!certs.length" class="empty">
        <div class="ic">
          <LockClosedIcon />
        </div>
        <h3>No certificates</h3>
        <p>Configure SSL under Settings</p>
      </div>
    </div>

    <!-- Scrollable affordance -->
    <template v-if="showHint">
      <div class="scroll-hint-fade"></div>
      <div class="scroll-hint" aria-hidden="true"><ChevronDownIcon /></div>
    </template>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { LockClosedIcon, ChevronDownIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import { useScrollHint } from '@/composables/useScrollHint'

const certs = ref([])
const loading = ref(true)

const scrollEl = ref(null)
const { showHint } = useScrollHint(scrollEl)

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

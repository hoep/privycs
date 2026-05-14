<script setup>
import { ref, computed, onMounted } from 'vue'
import { Disclosure, DisclosureButton, DisclosurePanel } from '@headlessui/vue'
import {
  CheckCircleIcon,
  XCircleIcon,
  ExclamationTriangleIcon,
  ArrowPathIcon,
  ChevronDownIcon,
  ChevronLeftIcon,
  ServerStackIcon,
  GlobeAltIcon,
  ShieldCheckIcon,
  InformationCircleIcon,
  SunIcon,
  MoonIcon,
} from '@heroicons/vue/24/outline'

// Local theme toggle mirroring App.vue's logic (reads/writes the same
// localStorage key and toggles .dark on <html>), so the on-page button
// stays in sync with the global header toggle.
const THEME_KEY = 'privycs-docs-theme'
const isDark = ref(false)

function applyTheme() {
  if (isDark.value) document.documentElement.classList.add('dark')
  else document.documentElement.classList.remove('dark')
}

function toggleTheme() {
  isDark.value = !isDark.value
  applyTheme()
  localStorage.setItem(THEME_KEY, isDark.value ? 'dark' : 'light')
}

function initTheme() {
  // Honour an existing class on <html> first (the global toggle may have
  // already set it), otherwise fall through to localStorage, then to OS
  // preference. Same precedence as App.vue.
  if (document.documentElement.classList.contains('dark')) {
    isDark.value = true
    return
  }
  const saved = localStorage.getItem(THEME_KEY)
  if (saved === 'dark') { isDark.value = true; applyTheme(); return }
  if (saved === 'light') { isDark.value = false; applyTheme(); return }
  if (window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches) {
    isDark.value = true
    applyTheme()
  }
}

// =============================================================================
// IPv6 connectivity test page — analogue to test-ipv6.run / test-ipv6.com.
// Performs the standard battery of tests by fetching ipify.org's family of
// dual / v4-only / v6-only endpoints and ipapi.co for ISP detection.
//
// No globe visualisation, no country statistics — only the tests + display
// per the project requirements.
// =============================================================================

const STATUS = {
  PENDING: 'pending',
  RUNNING: 'running',
  PASS: 'pass',
  FAIL: 'fail',
  WARN: 'warn',
}

// Each test is a small object: { id, label, status, detail, durationMs }.
const tests = ref([
  { id: 'ipv4', label: 'IPv4 reachable', status: STATUS.PENDING, detail: '', durationMs: null },
  { id: 'ipv6', label: 'IPv6 reachable', status: STATUS.PENDING, detail: '', durationMs: null },
  { id: 'dualstack', label: 'Dual-stack preference', status: STATUS.PENDING, detail: '', durationMs: null },
  { id: 'aaaa_dns', label: 'AAAA DNS resolution', status: STATUS.PENDING, detail: '', durationMs: null },
  { id: 'isp_v4', label: 'IPv4 ISP / ASN lookup', status: STATUS.PENDING, detail: '', durationMs: null },
  { id: 'isp_v6', label: 'IPv6 ISP / ASN lookup', status: STATUS.PENDING, detail: '', durationMs: null },
])

const ipv4Info = ref(null) // { ip, isp, asn, country, city, reverseDns }
const ipv6Info = ref(null) // { ip, isp, asn, country, city, reverseDns, prefixLength }
const preferredStack = ref(null) // 'ipv4' | 'ipv6' | null
const running = ref(false)
const lastRunAt = ref(null)

// -----------------------------------------------------------------------------
// Two scores, 0–10 each, mirroring test-ipv6.com's grading.
//
//   IPv4 score:
//     * +6  if IPv4 reachable (most basic — without this nothing works)
//     * +3  if IPv4 ISP/ASN lookup succeeded
//     * +1  if dual-stack and browser prefers IPv4 (defensive baseline)
//
//   IPv6 score:
//     * +5  if IPv6 reachable
//     * +3  if AAAA DNS resolution works
//     * +1  if dual-stack and browser prefers IPv6
//     * +1  if IPv6 ISP/ASN lookup succeeded
//
// IPv4 score reflects "connectivity at all"; IPv6 score reflects
// "IPv6 readiness". Both can be 10/10 on a healthy dual-stack network.

const get = (id) => tests.value.find((t) => t.id === id)

// Per-side scoring breakdown — each rule carries its point weight, a
// short label, a current pass/fail/running status (so the row can be
// coloured), and an optional detail line (the test's own detail string
// for transport tests, a synthesized line for the dual-stack rule).
// Drives both the score (sum of points where status === PASS) AND the
// two-column breakdown table further down. Without this structure the
// user sees "9/10" with no way to find the missing point.
const ipv4Breakdown = computed(() => {
  const ipv4 = get('ipv4')
  const isp = get('isp_v4')
  const ds = get('dualstack')
  const dsStatus = ds?.status === STATUS.RUNNING
    ? STATUS.RUNNING
    : preferredStack.value === 'ipv4'
      ? STATUS.PASS
      : ds?.status === STATUS.PENDING ? STATUS.PENDING : STATUS.FAIL
  return [
    { points: 6, label: 'IPv4 reachable', status: ipv4?.status, detail: ipv4?.detail, durationMs: ipv4?.durationMs },
    { points: 3, label: 'IPv4 ISP / ASN lookup', status: isp?.status, detail: isp?.detail, durationMs: isp?.durationMs },
    { points: 1, label: 'Browser prefers IPv4 (dual-stack)', status: dsStatus,
      detail: ds?.detail ? `Reported preference: ${preferredStack.value || 'none'} (${ds.detail})` : 'Pending', durationMs: ds?.durationMs },
  ]
})

const ipv6Breakdown = computed(() => {
  const ipv6 = get('ipv6')
  const dns = get('aaaa_dns')
  const ds = get('dualstack')
  const isp = get('isp_v6')
  const dsStatus = ds?.status === STATUS.RUNNING
    ? STATUS.RUNNING
    : preferredStack.value === 'ipv6'
      ? STATUS.PASS
      : ds?.status === STATUS.PENDING ? STATUS.PENDING : STATUS.FAIL
  return [
    { points: 5, label: 'IPv6 reachable', status: ipv6?.status, detail: ipv6?.detail, durationMs: ipv6?.durationMs },
    { points: 3, label: 'AAAA DNS resolution', status: dns?.status, detail: dns?.detail, durationMs: dns?.durationMs },
    { points: 1, label: 'Browser prefers IPv6 (dual-stack)', status: dsStatus,
      detail: ds?.detail ? `Reported preference: ${preferredStack.value || 'none'} (${ds.detail})` : 'Pending', durationMs: ds?.durationMs },
    { points: 1, label: 'IPv6 ISP / ASN lookup', status: isp?.status, detail: isp?.detail, durationMs: isp?.durationMs },
  ]
})

const ipv4Score = computed(() =>
  ipv4Breakdown.value.reduce((s, r) => r.status === STATUS.PASS ? s + r.points : s, 0)
)

const ipv6Score = computed(() =>
  ipv6Breakdown.value.reduce((s, r) => r.status === STATUS.PASS ? s + r.points : s, 0)
)

// Backwards-compat for the legacy single-score recommendation logic below
const score = computed(() => ipv6Score.value)

function scoreColorFor(s) {
  if (s >= 9) return 'text-primary-600 dark:text-primary-400'
  if (s >= 5) return 'text-warning-600 dark:text-warning-400'
  if (s > 0) return 'text-warning-700 dark:text-warning-300'
  return 'text-danger-600 dark:text-danger-400'
}

function scoreLabelFor(s) {
  if (s >= 9) return 'Excellent'
  if (s >= 5) return 'Partial'
  if (s > 0) return 'Limited'
  return 'No connectivity'
}

const scoreColor = computed(() => scoreColorFor(ipv6Score.value))
const scoreLabel = computed(() => {
  if (ipv6Score.value >= 9) return 'Excellent IPv6 readiness'
  if (ipv6Score.value >= 5) return 'Partial IPv6 support'
  if (ipv6Score.value > 0) return 'Limited IPv6 support'
  return 'IPv4-only connection'
})

const recommendation = computed(() => {
  const ipv6Pass = tests.value.find((t) => t.id === 'ipv6')?.status === STATUS.PASS
  const dnsPass = tests.value.find((t) => t.id === 'aaaa_dns')?.status === STATUS.PASS
  if (ipv6Pass && dnsPass && preferredStack.value === 'ipv6') {
    return 'Your network is fully IPv6-ready. You will reach IPv6-only services without fallback latency.'
  }
  if (!ipv6Pass) {
    return 'Your ISP does not appear to provide IPv6. Some modern services (Apple, GitHub) may add fallback latency when you visit them. Ask your ISP whether native IPv6 is available, or use a tunnel broker.'
  }
  if (!dnsPass) {
    return 'IPv6 transport works, but your DNS resolver did not return an AAAA record. Check the resolver configuration — most modern resolvers (1.1.1.1, 8.8.8.8, your router) return AAAA records by default.'
  }
  return 'IPv6 works but the browser preferred IPv4 in the dual-stack test. This is usually benign and often caused by Happy Eyeballs reporting on whichever first responded.'
})

// -----------------------------------------------------------------------------
// Helpers

const TIMEOUT_MS = 6000

async function fetchWithTimeout(url, timeout = TIMEOUT_MS) {
  const ctrl = new AbortController()
  const t = setTimeout(() => ctrl.abort(), timeout)
  try {
    const res = await fetch(url, { signal: ctrl.signal, cache: 'no-store' })
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    return await res.text()
  } finally {
    clearTimeout(t)
  }
}

async function fetchJSONWithTimeout(url, timeout = TIMEOUT_MS) {
  const txt = await fetchWithTimeout(url, timeout)
  try { return JSON.parse(txt) } catch { return null }
}

function setTest(id, patch) {
  const idx = tests.value.findIndex((t) => t.id === id)
  if (idx >= 0) tests.value[idx] = { ...tests.value[idx], ...patch }
}

function resetTests() {
  tests.value.forEach((t) => {
    t.status = STATUS.PENDING
    t.detail = ''
    t.durationMs = null
  })
  ipv4Info.value = null
  ipv6Info.value = null
  preferredStack.value = null
}

// -----------------------------------------------------------------------------
// Individual tests

async function testIPv4() {
  setTest('ipv4', { status: STATUS.RUNNING })
  const t0 = performance.now()
  try {
    const data = await fetchJSONWithTimeout('https://api.ipify.org?format=json')
    const ip = data?.ip || ''
    if (!ip || ip.includes(':')) throw new Error('endpoint returned no IPv4')
    setTest('ipv4', {
      status: STATUS.PASS,
      detail: ip,
      durationMs: Math.round(performance.now() - t0),
    })
    ipv4Info.value = { ip }
  } catch (err) {
    setTest('ipv4', {
      status: STATUS.FAIL,
      detail: 'No IPv4 connectivity (' + (err.message || 'fetch failed') + ')',
      durationMs: Math.round(performance.now() - t0),
    })
  }
}

async function testIPv6() {
  setTest('ipv6', { status: STATUS.RUNNING })
  const t0 = performance.now()
  try {
    const data = await fetchJSONWithTimeout('https://api6.ipify.org?format=json')
    const ip = data?.ip || ''
    if (!ip || !ip.includes(':')) throw new Error('endpoint returned no IPv6')
    setTest('ipv6', {
      status: STATUS.PASS,
      detail: ip,
      durationMs: Math.round(performance.now() - t0),
    })
    ipv6Info.value = { ip }
  } catch (err) {
    setTest('ipv6', {
      status: STATUS.FAIL,
      detail: 'No IPv6 connectivity (' + (err.message || 'fetch failed') + ')',
      durationMs: Math.round(performance.now() - t0),
    })
  }
}

async function testDualStack() {
  setTest('dualstack', { status: STATUS.RUNNING })
  const t0 = performance.now()
  try {
    const data = await fetchJSONWithTimeout('https://api64.ipify.org?format=json')
    const ip = data?.ip || ''
    if (!ip) throw new Error('empty response')
    const isIPv6 = ip.includes(':')
    preferredStack.value = isIPv6 ? 'ipv6' : 'ipv4'
    setTest('dualstack', {
      status: STATUS.PASS,
      detail: `Browser chose ${isIPv6 ? 'IPv6' : 'IPv4'} (${ip})`,
      durationMs: Math.round(performance.now() - t0),
    })
  } catch (err) {
    setTest('dualstack', {
      status: STATUS.FAIL,
      detail: 'Dual-stack endpoint unreachable (' + (err.message || 'fetch failed') + ')',
      durationMs: Math.round(performance.now() - t0),
    })
  }
}

// AAAA DNS resolution: fetch a hostname that ONLY has an AAAA record. If
// the fetch succeeds, the resolver returned a usable AAAA and the network
// could reach it. ipv6.google.com is a stable, AAAA-only public host.
async function testAAAADNS() {
  setTest('aaaa_dns', { status: STATUS.RUNNING })
  const t0 = performance.now()
  try {
    // Use generate_204 endpoint — tiny payload, 204 response, no body parsing.
    // generate_204 is HTTPS-redirected by Google to v6 only on ipv6.google.com.
    const ctrl = new AbortController()
    const tm = setTimeout(() => ctrl.abort(), TIMEOUT_MS)
    const res = await fetch('https://ipv6.google.com/generate_204', {
      method: 'GET',
      signal: ctrl.signal,
      mode: 'no-cors',
      cache: 'no-store',
    })
    clearTimeout(tm)
    // With mode:'no-cors' we cannot read status but the promise resolving
    // means the request reached the server — i.e. DNS + IPv6 transport ok.
    setTest('aaaa_dns', {
      status: STATUS.PASS,
      detail: 'ipv6.google.com reachable',
      durationMs: Math.round(performance.now() - t0),
    })
  } catch (err) {
    setTest('aaaa_dns', {
      status: STATUS.FAIL,
      detail: 'ipv6.google.com unreachable (' + (err.message || 'fetch failed') + ')',
      durationMs: Math.round(performance.now() - t0),
    })
  }
}

// ISP/ASN lookup via ipapi.co. Two separate requests, one with the v4
// address as path, one with the v6 — independent results.
async function testISP(ipVersion) {
  const ip = ipVersion === 4 ? ipv4Info.value?.ip : ipv6Info.value?.ip
  const testId = ipVersion === 4 ? 'isp_v4' : 'isp_v6'
  if (!ip) {
    setTest(testId, {
      status: STATUS.WARN,
      detail: `No IPv${ipVersion} address detected — skipped`,
    })
    return
  }
  setTest(testId, { status: STATUS.RUNNING })
  const t0 = performance.now()
  try {
    const data = await fetchJSONWithTimeout(`https://ipapi.co/${ip}/json/`)
    if (!data || data.error) throw new Error(data?.reason || 'lookup failed')
    const info = {
      ip,
      isp: data.org || '—',
      asn: data.asn || '—',
      country: data.country_name || '—',
      city: data.city || '—',
      countryCode: (data.country_code || '').toUpperCase(),
    }
    if (ipVersion === 4) {
      ipv4Info.value = { ...(ipv4Info.value || {}), ...info }
    } else {
      ipv6Info.value = { ...(ipv6Info.value || {}), ...info }
    }
    setTest(testId, {
      status: STATUS.PASS,
      detail: `${info.isp} (${info.asn})`,
      durationMs: Math.round(performance.now() - t0),
    })
  } catch (err) {
    setTest(testId, {
      status: STATUS.FAIL,
      detail: 'ipapi.co lookup failed (' + (err.message || 'fetch failed') + ')',
      durationMs: Math.round(performance.now() - t0),
    })
  }
}

// -----------------------------------------------------------------------------
// Orchestration

async function runAll() {
  if (running.value) return
  running.value = true
  resetTests()
  // Run the three reachability tests in parallel — they are independent.
  await Promise.all([testIPv4(), testIPv6(), testDualStack(), testAAAADNS()])
  // ISP lookups need the addresses, so run them after.
  await Promise.all([testISP(4), testISP(6)])
  lastRunAt.value = new Date()
  running.value = false
}

onMounted(() => {
  initTheme()
  // Auto-run on first paint after a short delay so the page renders first.
  setTimeout(runAll, 250)
})

function statusIcon(status) {
  if (status === STATUS.PASS) return CheckCircleIcon
  if (status === STATUS.FAIL) return XCircleIcon
  if (status === STATUS.WARN) return ExclamationTriangleIcon
  if (status === STATUS.RUNNING) return ArrowPathIcon
  return InformationCircleIcon
}

function statusColor(status) {
  if (status === STATUS.PASS) return 'text-primary-600 dark:text-primary-400'
  if (status === STATUS.FAIL) return 'text-danger-600 dark:text-danger-400'
  if (status === STATUS.WARN) return 'text-warning-600 dark:text-warning-400'
  if (status === STATUS.RUNNING) return 'text-secondary-600 dark:text-secondary-400 animate-spin'
  return 'text-slate-400'
}

// Bolder colored borders so status is readable at a glance — uses
// border-l-4 for a strong left accent plus a thicker overall border in
// the active color. Backgrounds stay subtle to keep card harmony.
function statusBadgeBg(status) {
  if (status === STATUS.PASS) return 'bg-primary-50 dark:bg-primary-900/25 border-2 border-primary-400 dark:border-primary-500 border-l-4 border-l-primary-500 dark:border-l-primary-400'
  if (status === STATUS.FAIL) return 'bg-danger-50 dark:bg-danger-900/25 border-2 border-danger-400 dark:border-danger-500 border-l-4 border-l-danger-500 dark:border-l-danger-400'
  if (status === STATUS.WARN) return 'bg-warning-50 dark:bg-warning-900/25 border-2 border-warning-400 dark:border-warning-500 border-l-4 border-l-warning-500 dark:border-l-warning-400'
  if (status === STATUS.RUNNING) return 'bg-secondary-50 dark:bg-secondary-900/25 border-2 border-secondary-400 dark:border-secondary-500 border-l-4 border-l-secondary-500 dark:border-l-secondary-400'
  return 'bg-slate-50 dark:bg-slate-900/30 border-2 border-slate-300 dark:border-slate-600'
}
</script>

<template>
  <div class="min-h-screen bg-white dark:bg-slate-900">
    <div class="mx-auto max-w-5xl px-4 py-12 sm:px-6 lg:px-8">
      <!-- Toolbar: back-to-docs link + on-page theme toggle. Mirrors the
           global header toggle so the page works standalone too. -->
      <div class="flex items-center justify-between gap-3 mb-8">
        <router-link
          to="/docs/overview"
          class="inline-flex items-center gap-1.5 rounded-md px-3 py-1.5 text-sm font-medium text-slate-700 dark:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 transition-colors"
        >
          <ChevronLeftIcon class="h-4 w-4" />
          Back to Documentation
        </router-link>
        <button
          type="button"
          :title="isDark ? 'Switch to light mode' : 'Switch to dark mode'"
          class="inline-flex items-center gap-1.5 rounded-md p-2 text-slate-700 dark:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 transition-colors"
          @click="toggleTheme"
        >
          <MoonIcon v-if="!isDark" class="h-5 w-5" />
          <SunIcon v-else class="h-5 w-5" />
        </button>
      </div>

      <!-- Header -->
      <div class="text-center">
        <h1 class="text-4xl font-bold tracking-tight text-slate-900 dark:text-white sm:text-5xl">
          IPv6 connectivity test
        </h1>
        <p class="mx-auto mt-3 max-w-2xl text-base text-slate-600 dark:text-slate-300">
          Privycs checks IPv4 / IPv6 reachability, AAAA DNS resolution and reports
          your ISP and ASN for both protocols. No data is sent to Privycs servers —
          all tests run directly from your browser against public endpoints.
        </p>
      </div>

      <!-- Score card — IPv4 + IPv6 side by side, each 0/10 -->
      <div class="mt-10 rounded-2xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 p-8 shadow-sm">
        <div class="grid grid-cols-1 gap-6 sm:grid-cols-2">
          <!-- IPv4 score -->
          <div class="flex items-center gap-5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900/40 p-5">
            <ServerStackIcon class="h-10 w-10 flex-shrink-0 text-slate-500 dark:text-slate-400" />
            <div class="flex-1 min-w-0">
              <p class="text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400">
                IPv4 score
              </p>
              <p class="mt-0.5 text-sm font-medium text-slate-900 dark:text-white">
                {{ scoreLabelFor(ipv4Score) }}
              </p>
            </div>
            <div class="flex items-baseline gap-1.5">
              <span :class="['text-5xl font-bold tabular-nums', scoreColorFor(ipv4Score)]">{{ ipv4Score }}</span>
              <span class="text-lg font-medium text-slate-400 dark:text-slate-500">/ 10</span>
            </div>
          </div>

          <!-- IPv6 score -->
          <div class="flex items-center gap-5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900/40 p-5">
            <GlobeAltIcon class="h-10 w-10 flex-shrink-0 text-slate-500 dark:text-slate-400" />
            <div class="flex-1 min-w-0">
              <p class="text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400">
                IPv6 score
              </p>
              <p class="mt-0.5 text-sm font-medium text-slate-900 dark:text-white">
                {{ scoreLabelFor(ipv6Score) }}
              </p>
            </div>
            <div class="flex items-baseline gap-1.5">
              <span :class="['text-5xl font-bold tabular-nums', scoreColorFor(ipv6Score)]">{{ ipv6Score }}</span>
              <span class="text-lg font-medium text-slate-400 dark:text-slate-500">/ 10</span>
            </div>
          </div>
        </div>
        <div class="mt-6 flex flex-wrap items-center justify-center gap-3 sm:justify-end">
          <button
            type="button"
            :disabled="running"
            class="inline-flex items-center gap-2 rounded-md bg-primary-600 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-700 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600 disabled:opacity-50 disabled:cursor-not-allowed"
            @click="runAll"
          >
            <ArrowPathIcon :class="['h-4 w-4', running ? 'animate-spin' : '']" />
            {{ running ? 'Running tests...' : 'Re-run tests' }}
          </button>
          <span v-if="lastRunAt && !running" class="text-xs text-slate-500 dark:text-slate-400">
            Last run: {{ lastRunAt.toLocaleTimeString() }}
          </span>
        </div>
      </div>

      <!-- Score breakdown — two columns, IPv4 left, IPv6 right.
           Replaces the previous flat list of 6 tests. Each row maps to
           exactly one scoring rule with its point weight, so a non-10
           score immediately tells the user which rule is missing the
           point and what the test reported. The Dual-stack-preference
           rule appears in BOTH columns (each side gets +1 when the
           browser prefers it, so it's a single test but contributes
           to whichever side wins). -->
      <div class="mt-8">
        <h2 class="text-base font-semibold leading-7 text-slate-900 dark:text-white">
          Score breakdown
        </h2>
        <p class="mt-1 text-sm text-slate-600 dark:text-slate-400">
          Each row is one scoring rule. The number on the left is the points it
          contributes when it passes; failing rows tell you exactly which point is
          missing from the score above.
        </p>

        <div class="mt-4 grid grid-cols-1 gap-6 lg:grid-cols-2">
          <!-- IPv4 breakdown -->
          <div>
            <div class="flex items-center gap-2 mb-3">
              <ServerStackIcon class="h-5 w-5 text-slate-500 dark:text-slate-400" />
              <h3 class="text-sm font-semibold text-slate-900 dark:text-white">IPv4 ({{ ipv4Score }}/10)</h3>
            </div>
            <ul role="list" class="space-y-3">
              <li
                v-for="(row, i) in ipv4Breakdown"
                :key="`v4-${i}`"
                :class="['flex items-start gap-3 rounded-lg border p-4 transition-colors', statusBadgeBg(row.status)]"
              >
                <component :is="statusIcon(row.status)" :class="['h-6 w-6 flex-shrink-0 mt-0.5', statusColor(row.status)]" />
                <div class="min-w-0 flex-1">
                  <div class="flex items-center justify-between gap-2">
                    <p class="text-sm font-semibold text-slate-900 dark:text-white">
                      <span class="inline-block min-w-[2.5rem] text-center mr-1 rounded bg-slate-200 dark:bg-slate-700 px-1.5 py-0.5 text-xs font-mono tabular-nums text-slate-700 dark:text-slate-200">+{{ row.points }}</span>
                      {{ row.label }}
                    </p>
                    <span
                      v-if="row.durationMs !== null && row.status === 'pass'"
                      class="flex-shrink-0 text-xs text-slate-700 dark:text-slate-300 tabular-nums"
                    >
                      {{ row.durationMs }} ms
                    </span>
                  </div>
                  <p v-if="row.detail" class="mt-1 text-sm text-slate-800 dark:text-slate-200 font-mono break-all">
                    {{ row.detail }}
                  </p>
                </div>
              </li>
            </ul>
          </div>

          <!-- IPv6 breakdown -->
          <div>
            <div class="flex items-center gap-2 mb-3">
              <GlobeAltIcon class="h-5 w-5 text-slate-500 dark:text-slate-400" />
              <h3 class="text-sm font-semibold text-slate-900 dark:text-white">IPv6 ({{ ipv6Score }}/10)</h3>
            </div>
            <ul role="list" class="space-y-3">
              <li
                v-for="(row, i) in ipv6Breakdown"
                :key="`v6-${i}`"
                :class="['flex items-start gap-3 rounded-lg border p-4 transition-colors', statusBadgeBg(row.status)]"
              >
                <component :is="statusIcon(row.status)" :class="['h-6 w-6 flex-shrink-0 mt-0.5', statusColor(row.status)]" />
                <div class="min-w-0 flex-1">
                  <div class="flex items-center justify-between gap-2">
                    <p class="text-sm font-semibold text-slate-900 dark:text-white">
                      <span class="inline-block min-w-[2.5rem] text-center mr-1 rounded bg-slate-200 dark:bg-slate-700 px-1.5 py-0.5 text-xs font-mono tabular-nums text-slate-700 dark:text-slate-200">+{{ row.points }}</span>
                      {{ row.label }}
                    </p>
                    <span
                      v-if="row.durationMs !== null && row.status === 'pass'"
                      class="flex-shrink-0 text-xs text-slate-700 dark:text-slate-300 tabular-nums"
                    >
                      {{ row.durationMs }} ms
                    </span>
                  </div>
                  <p v-if="row.detail" class="mt-1 text-sm text-slate-800 dark:text-slate-200 font-mono break-all">
                    {{ row.detail }}
                  </p>
                </div>
              </li>
            </ul>
          </div>
        </div>
      </div>

      <!-- IPv4 + IPv6 detail panels -->
      <div class="mt-10 grid grid-cols-1 gap-6 lg:grid-cols-2">
        <!-- IPv4 panel -->
        <div class="rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 p-6 shadow-sm">
          <div class="flex items-center gap-2 border-b border-slate-200 dark:border-slate-700 pb-3">
            <ServerStackIcon class="h-5 w-5 text-slate-500 dark:text-slate-400" />
            <h3 class="text-base font-semibold text-slate-900 dark:text-white">IPv4</h3>
            <span
              v-if="ipv4Info?.ip"
              class="ml-auto inline-flex items-center rounded-md bg-primary-50 dark:bg-primary-900/20 px-2 py-1 text-xs font-medium text-primary-700 dark:text-primary-400"
            >
              Reachable
            </span>
            <span
              v-else
              class="ml-auto inline-flex items-center rounded-md bg-slate-100 dark:bg-slate-700 px-2 py-1 text-xs font-medium text-slate-600 dark:text-slate-300"
            >
              Unknown
            </span>
          </div>
          <dl class="mt-4 grid grid-cols-1 gap-y-3 text-sm">
            <div class="flex justify-between gap-3">
              <dt class="text-slate-500 dark:text-slate-400">Address</dt>
              <dd class="font-mono text-slate-900 dark:text-white text-right break-all">
                {{ ipv4Info?.ip || '—' }}
              </dd>
            </div>
            <div class="flex justify-between gap-3">
              <dt class="text-slate-500 dark:text-slate-400">ISP / Org</dt>
              <dd class="text-slate-900 dark:text-white text-right">{{ ipv4Info?.isp || '—' }}</dd>
            </div>
            <div class="flex justify-between gap-3">
              <dt class="text-slate-500 dark:text-slate-400">ASN</dt>
              <dd class="font-mono text-slate-900 dark:text-white text-right">{{ ipv4Info?.asn || '—' }}</dd>
            </div>
            <div class="flex justify-between gap-3">
              <dt class="text-slate-500 dark:text-slate-400">Location</dt>
              <dd class="text-slate-900 dark:text-white text-right">
                <span v-if="ipv4Info?.city || ipv4Info?.country">
                  {{ ipv4Info?.city || '' }}{{ ipv4Info?.city && ipv4Info?.country ? ', ' : '' }}{{ ipv4Info?.country || '' }}
                </span>
                <span v-else>—</span>
              </dd>
            </div>
          </dl>
        </div>

        <!-- IPv6 panel -->
        <div class="rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 p-6 shadow-sm">
          <div class="flex items-center gap-2 border-b border-slate-200 dark:border-slate-700 pb-3">
            <GlobeAltIcon class="h-5 w-5 text-slate-500 dark:text-slate-400" />
            <h3 class="text-base font-semibold text-slate-900 dark:text-white">IPv6</h3>
            <span
              v-if="ipv6Info?.ip"
              class="ml-auto inline-flex items-center rounded-md bg-primary-50 dark:bg-primary-900/20 px-2 py-1 text-xs font-medium text-primary-700 dark:text-primary-400"
            >
              Reachable
            </span>
            <span
              v-else
              class="ml-auto inline-flex items-center rounded-md bg-danger-50 dark:bg-danger-900/20 px-2 py-1 text-xs font-medium text-danger-700 dark:text-danger-400"
            >
              Not reachable
            </span>
          </div>
          <dl class="mt-4 grid grid-cols-1 gap-y-3 text-sm">
            <div class="flex justify-between gap-3">
              <dt class="text-slate-500 dark:text-slate-400">Address</dt>
              <dd class="font-mono text-slate-900 dark:text-white text-right break-all">
                {{ ipv6Info?.ip || '—' }}
              </dd>
            </div>
            <div class="flex justify-between gap-3">
              <dt class="text-slate-500 dark:text-slate-400">ISP / Org</dt>
              <dd class="text-slate-900 dark:text-white text-right">{{ ipv6Info?.isp || '—' }}</dd>
            </div>
            <div class="flex justify-between gap-3">
              <dt class="text-slate-500 dark:text-slate-400">ASN</dt>
              <dd class="font-mono text-slate-900 dark:text-white text-right">{{ ipv6Info?.asn || '—' }}</dd>
            </div>
            <div class="flex justify-between gap-3">
              <dt class="text-slate-500 dark:text-slate-400">Location</dt>
              <dd class="text-slate-900 dark:text-white text-right">
                <span v-if="ipv6Info?.city || ipv6Info?.country">
                  {{ ipv6Info?.city || '' }}{{ ipv6Info?.city && ipv6Info?.country ? ', ' : '' }}{{ ipv6Info?.country || '' }}
                </span>
                <span v-else>—</span>
              </dd>
            </div>
          </dl>
        </div>
      </div>

      <!-- Recommendation -->
      <div class="mt-8 rounded-xl border-l-4 border-primary-500 bg-primary-50 dark:bg-primary-900/10 p-5">
        <div class="flex gap-3">
          <InformationCircleIcon class="h-6 w-6 flex-shrink-0 text-primary-600 dark:text-primary-400" />
          <div>
            <p class="font-medium text-slate-900 dark:text-white">Recommendation</p>
            <p class="mt-1 text-sm text-slate-700 dark:text-slate-300">{{ recommendation }}</p>
          </div>
        </div>
      </div>

      <!-- Technical details (collapsed by default) -->
      <Disclosure v-slot="{ open }" class="mt-8">
        <DisclosureButton
          class="flex w-full items-center justify-between rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 px-4 py-3 text-left text-sm font-medium text-slate-900 dark:text-white hover:bg-slate-50 dark:hover:bg-slate-700"
        >
          <span>Technical details &amp; methodology</span>
          <ChevronDownIcon :class="['h-5 w-5 text-slate-400 transition-transform', open ? 'rotate-180' : '']" />
        </DisclosureButton>
        <DisclosurePanel class="mt-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 p-5 text-sm text-slate-700 dark:text-slate-300 space-y-3">
          <p>
            <strong class="text-slate-900 dark:text-white">IPv4 reachable</strong> —
            <code class="font-mono text-xs">GET https://api.ipify.org?format=json</code> resolves
            via A record only. Success means your browser has IPv4 transport.
          </p>
          <p>
            <strong class="text-slate-900 dark:text-white">IPv6 reachable</strong> —
            <code class="font-mono text-xs">GET https://api6.ipify.org?format=json</code> resolves
            via AAAA record only. Success means native IPv6 transport works end-to-end.
          </p>
          <p>
            <strong class="text-slate-900 dark:text-white">Dual-stack preference</strong> —
            <code class="font-mono text-xs">GET https://api64.ipify.org?format=json</code> serves
            both A + AAAA records. The reported IP shows which stack your browser's
            Happy-Eyeballs algorithm preferred.
          </p>
          <p>
            <strong class="text-slate-900 dark:text-white">AAAA DNS resolution</strong> —
            <code class="font-mono text-xs">GET https://ipv6.google.com/generate_204</code>.
            <code class="font-mono text-xs">ipv6.google.com</code> has only AAAA records, so
            success requires both an AAAA-capable DNS resolver and working IPv6 transport.
          </p>
          <p>
            <strong class="text-slate-900 dark:text-white">ISP / ASN</strong> —
            <code class="font-mono text-xs">GET https://ipapi.co/{IP}/json/</code> for each
            address. ipapi.co's free tier is rate-limited; persistent failures usually mean
            you exceeded the unauthenticated quota.
          </p>
          <p class="pt-2 text-xs text-slate-500 dark:text-slate-400 border-t border-slate-200 dark:border-slate-700">
            All requests are made from your browser directly to the test endpoints. Privycs
            does not see or store the results.
          </p>
        </DisclosurePanel>
      </Disclosure>
    </div>
  </div>
</template>

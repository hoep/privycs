<script setup>
import { computed, ref, onMounted, onBeforeUnmount, watch, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import { buildAppPage } from '../lib/appDownload/build.js'
import '../lib/appDownload/pvdl.css'

// `os` is constrained by the route regex (android|ios|windows|macos|linux).
// isDark/toggleTheme are passed by App.vue's <router-view>; the console design
// owns its own dark/light state (shared with /app via the same storage key),
// so we accept but don't use them here.
const props = defineProps({
  os: { type: String, required: true },
  isDark: { type: Boolean, default: false },
})
defineEmits(['toggleTheme'])

const router = useRouter()

// SSR-safe: pure string builder, no browser APIs. vite-ssg pre-renders this
// into the static HTML so the content is crawlable without JS.
const pageHtml = computed(() => buildAppPage(props.os))

// Defensive: an unknown platform (shouldn't happen — route regex guards it).
if (!pageHtml.value) {
  router.replace('/app')
}

const THEME_KEY = 'privycs-theme-app'
const light = ref(false)
const rootEl = ref(null)

const SUN = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="4"/><path d="M12 2v2m0 16v2M4.9 4.9l1.4 1.4m11.3 11.3l1.4 1.4M2 12h2m16 0h2M6.3 17.7l-1.4 1.4M19.1 4.9l-1.4 1.4"/></svg>'
const MOON = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12.8A9 9 0 1111.2 3 7 7 0 0021 12.8z"/></svg>'

function syncThemeIcon() {
  const btn = rootEl.value && rootEl.value.querySelector('#themeTgl')
  if (btn) btn.innerHTML = light.value ? SUN : MOON
}

// Reveal-on-scroll. Content is visible by default (CSS); adding `.anim` engages
// the hidden→reveal animation, so no-JS / pre-hydration users always see it.
let io = null
function initReveal() {
  if (!rootEl.value) return
  if (io) { io.disconnect(); io = null }
  const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  if (reduce) { rootEl.value.classList.remove('anim'); return }
  rootEl.value.classList.add('anim')
  const revs = Array.from(rootEl.value.querySelectorAll('.reveal'))
  const vh = window.innerHeight
  revs.forEach((e) => { if (e.getBoundingClientRect().top < vh * 0.98) e.classList.add('in') })
  io = new IntersectionObserver((entries) => {
    entries.forEach((en) => { if (en.isIntersecting) { en.target.classList.add('in'); io.unobserve(en.target) } })
  }, { threshold: 0.12 })
  revs.forEach((e) => { if (!e.classList.contains('in')) io.observe(e) })
}

// Scroll progress bar (#scrollProg lives inside the built HTML).
function updateProgress() {
  const bar = rootEl.value && rootEl.value.querySelector('#scrollProg')
  if (!bar) return
  const doc = document.documentElement
  const max = doc.scrollHeight - doc.clientHeight
  const y = doc.scrollTop || window.pageYOffset
  bar.style.width = (max > 0 ? (y / max) * 100 : 0).toFixed(2) + '%'
}

// Single delegated click handler: theme toggle, in-page anchors and SPA nav.
function onRootClick(e) {
  const themeBtn = e.target.closest && e.target.closest('#themeTgl')
  if (themeBtn) {
    e.preventDefault()
    light.value = !light.value
    return
  }
  const a = e.target.closest && e.target.closest('a')
  if (!a) return
  const href = a.getAttribute('href') || ''
  if (a.target === '_blank' || href.startsWith('http') || href.startsWith('mailto:')) return
  if (href.startsWith('#')) {
    e.preventDefault()
    const el = rootEl.value && rootEl.value.querySelector(href)
    if (el) el.scrollIntoView({ behavior: 'smooth' })
    return
  }
  if (href.startsWith('/')) {
    e.preventDefault()
    router.push(href)
  }
}

function enhance() {
  syncThemeIcon()
  initReveal()
  updateProgress()
}

watch(light, (v) => {
  try { localStorage.setItem(THEME_KEY, v ? 'light' : 'dark') } catch (_) { /* ignore */ }
  syncThemeIcon()
})

// Re-enhance after a platform switch re-renders the v-html content.
watch(() => props.os, () => nextTick(enhance))

onMounted(() => {
  try { if (localStorage.getItem(THEME_KEY) === 'light') light.value = true } catch (_) { /* ignore */ }
  if (rootEl.value) rootEl.value.addEventListener('click', onRootClick)
  window.addEventListener('scroll', updateProgress, { passive: true })
  window.addEventListener('resize', updateProgress)
  nextTick(enhance)
})

onBeforeUnmount(() => {
  if (rootEl.value) rootEl.value.removeEventListener('click', onRootClick)
  window.removeEventListener('scroll', updateProgress)
  window.removeEventListener('resize', updateProgress)
  if (io) { io.disconnect(); io = null }
})
</script>

<template>
  <div ref="rootEl" class="pvdl" :class="{ light }" v-html="pageHtml"></div>
</template>

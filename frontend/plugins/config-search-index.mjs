// Vite plugin: auto-build a search index of the in-page agent-config settings.
//
// Exposes a virtual module `virtual:config-search-index` whose default export
// maps each config section id -> array of human-readable phrases scraped from
// that section's component <template> (field labels, panel titles, headings,
// placeholders). Regenerates on every build (and on HMR of a scanned file), so
// the agent Configuration search always reflects the real UI.
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { dirname, resolve } from 'node:path'

const here = dirname(fileURLToPath(import.meta.url))
const cfgDir = resolve(here, '../src/views/servers/config')

// section id -> component file(s) (mirrors router /sites/:serverId/config/* and
// ServerConfigLayout sections). EXTRA folds embedded sub-components into a section.
const SECTION_FILES = {
  endpoints: ['EndpointsConfig.vue'],
  dns: ['DnsConfig.vue'],
  'nat-traversal': ['NatTraversalConfig.vue'],
  overlay: ['OverlayConfig.vue'],
  routing: ['RoutingConfig.vue'],
  'vpn-software': ['VpnSoftwareConfig.vue'],
  firewall: ['FirewallConfig.vue'],
  security: ['SecurityConfig.vue', 'security/CrowdSecConfig.vue', 'security/SuricataConfig.vue', 'security/WhitelistConfig.vue'],
  drift: ['DriftConfig.vue'],
  system: ['SystemConfig.vue'],
  monitoring: ['MonitoringConfig.vue'],
  'log-rotation': ['security/LogRotationConfig.vue'],
  logging: ['LoggingConfig.vue'],
  history: ['HistoryConfig.vue'],
}

const VIRTUAL_ID = 'virtual:config-search-index'
const RESOLVED_ID = '\0' + VIRTUAL_ID

function cleanPhrase(raw) {
  return raw
    .replace(/\{\{[\s\S]*?\}\}/g, ' ')
    .replace(/<[^>]+>/g, ' ')
    .replace(/&amp;/g, '&').replace(/&lt;/g, '<').replace(/&gt;/g, '>').replace(/&nbsp;/g, ' ')
    .replace(/&[a-z]+;/gi, ' ')
    .replace(/\s+/g, ' ')
    .trim()
}

function isUsefulPhrase(p) {
  if (!p) return false
  if (p.length < 2 || p.length > 48) return false
  if (!/[a-zA-Z]/.test(p)) return false
  if (/^[-+:.,/]+$/.test(p)) return false
  if (/["<>={}$`]/.test(p)) return false
  return true
}

function templateRegion(content) {
  const scriptIdx = content.search(/<script[\s>]/)
  return scriptIdx > -1 ? content.slice(0, scriptIdx) : content
}

const PATTERNS = [
  /<label[^>]*>([\s\S]*?)<\/label>/gi,
  /<h[1-4][^>]*>([\s\S]*?)<\/h[1-4]>/gi,
  /class="[^"]*\bpt\b[^"]*"[^>]*>\s*<b[^>]*>([\s\S]*?)<\/b>/gi, // .pnl-h .pt b panel titles
  /<b[^>]*>([\s\S]*?)<\/b>/gi,
  /class="[^"]*\bfl\b[^"]*"[^>]*>([\s\S]*?)</gi,
  /placeholder="([^"]*)"/gi,
]

function phrasesForFile(absPath) {
  let content
  try { content = readFileSync(absPath, 'utf8') } catch { return [] }
  const tpl = templateRegion(content)
  const seen = new Set()
  const out = []
  for (const re of PATTERNS) {
    let m
    re.lastIndex = 0
    while ((m = re.exec(tpl)) !== null) {
      const p = cleanPhrase(m[1] || '')
      if (!isUsefulPhrase(p)) continue
      const k = p.toLowerCase()
      if (seen.has(k)) continue
      seen.add(k)
      out.push(p)
    }
  }
  return out
}

function buildIndex() {
  const index = {}
  for (const [id, files] of Object.entries(SECTION_FILES)) {
    const seen = new Set()
    const phrases = []
    for (const f of files) {
      for (const p of phrasesForFile(resolve(cfgDir, f))) {
        const k = p.toLowerCase()
        if (seen.has(k)) continue
        seen.add(k)
        phrases.push(p)
      }
    }
    index[id] = phrases
  }
  return index
}

export default function configSearchIndexPlugin() {
  const scannedAbs = new Set(
    Object.values(SECTION_FILES).flat().map(f => resolve(cfgDir, f))
  )
  let server
  return {
    name: 'privycs-config-search-index',
    resolveId(id) { return id === VIRTUAL_ID ? RESOLVED_ID : null },
    load(id) { return id === RESOLVED_ID ? `export default ${JSON.stringify(buildIndex())}` : null },
    configureServer(s) { server = s },
    handleHotUpdate(ctx) {
      if (!scannedAbs.has(ctx.file)) return
      const mod = server?.moduleGraph.getModuleById(RESOLVED_ID)
      if (mod) server.moduleGraph.invalidateModule(mod)
    },
  }
}

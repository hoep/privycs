// Vite plugin: auto-build a search index of the in-page settings.
//
// Exposes a virtual module `virtual:settings-search-index` whose default export
// maps each /settings/* route -> array of human-readable phrases scraped from
// that page's <template> (field labels, section titles, headings, placeholders).
// This regenerates on every build (and on HMR of a scanned file in dev), so the
// settings search always reflects the actual UI -- no hand-maintained list.
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { dirname, resolve } from 'node:path'

const here = dirname(fileURLToPath(import.meta.url))
const viewsDir = resolve(here, '../src/views')

// route path -> component file (mirrors router/index.ts settings children).
const ROUTE_FILES = {
  '/settings/ssl': 'settings/SSLConfiguration.vue',
  '/settings/oauth': 'settings/OAuthProviders.vue',
  '/settings/threat-intel': 'settings/ThreatIntelSettings.vue',
  '/settings/encryption': 'settings/EncryptionSettings.vue',
  '/settings/system': 'UnifiedSettingsView.vue',
  '/settings/updates': 'settings/SystemUpdates.vue',
  '/settings/email': 'settings/EmailSettings.vue',
  '/settings/dns': 'settings/DnsSettingsView.vue',
  '/settings/nat-traversal': 'settings/NATTraversalSettings.vue',
  '/settings/data-retention': 'settings/DataRetention.vue',
  '/settings/maintenance': 'settings/DatabaseMaintenance.vue',
  '/settings/disk-cleanup': 'settings/DiskCleanupSettings.vue',
  '/settings/log-rotation': 'settings/LogRotationSettings.vue',
  '/settings/tools': 'settings/ToolsSettings.vue',
  '/settings/web-access': 'settings/WebAccessSettings.vue',
  '/settings/digital-twin': 'settings/DigitalTwinSettings.vue',
  '/settings/compliance': 'settings/ComplianceReporting.vue',
}

// The System Config page embeds AutoUpdateSettings.vue, so fold its phrases in.
const EXTRA_FILES = {
  '/settings/system': ['settings/AutoUpdateSettings.vue'],
  '/settings/ssl': ['../components/settings/DeviceCertificateSettings.vue'],
}

const VIRTUAL_ID = 'virtual:settings-search-index'
const RESOLVED_ID = '\0' + VIRTUAL_ID

function cleanPhrase(raw) {
  return raw
    .replace(/\{\{[\s\S]*?\}\}/g, ' ') // drop {{ interpolations }}
    .replace(/<[^>]+>/g, ' ')          // strip nested tags
    .replace(/&amp;/g, '&')
    .replace(/&lt;/g, '<')
    .replace(/&gt;/g, '>')
    .replace(/&nbsp;/g, ' ')
    .replace(/&[a-z]+;/gi, ' ')
    .replace(/\s+/g, ' ')
    .trim()
}

function isUsefulPhrase(p) {
  if (!p) return false
  if (p.length < 2 || p.length > 48) return false
  if (!/[a-zA-Z]/.test(p)) return false          // must contain letters
  if (/^[-+:.,/]+$/.test(p)) return false
  // Leftover markup/JS chars => a bad capture (attribute soup, template
  // literals, bound expressions). Clean UI labels never contain these.
  if (/["<>={}$`]/.test(p)) return false
  return true
}

function extractTemplate(content) {
  // The SFC top-level <template> is everything before the first <script ...>.
  const scriptIdx = content.search(/<script[\s>]/)
  const region = scriptIdx > -1 ? content.slice(0, scriptIdx) : content
  // Strip the opening/closing top-level <template> wrapper tags themselves.
  return region
}

// Patterns that capture discrete, user-facing setting labels.
const PATTERNS = [
  /<label[^>]*>([\s\S]*?)<\/label>/gi,          // field labels
  /<h[1-4][^>]*>([\s\S]*?)<\/h[1-4]>/gi,        // section headings
  /<b[^>]*>([\s\S]*?)<\/b>/gi,                   // .scard-h card titles
  /class="[^"]*\bfl\b[^"]*"[^>]*>([\s\S]*?)</gi, // .fl labels (non-<label>)
  /class="[^"]*\bt\b[^"]*"[^>]*>([\s\S]*?)</gi,  // .setrow .t titles
  /class="[^"]*\bl\b[^"]*"[^>]*>([\s\S]*?)</gi,  // .stile .l labels
  /placeholder="([^"]*)"/gi,                     // input placeholders
]

function phrasesForFile(absPath) {
  let content
  try {
    content = readFileSync(absPath, 'utf8')
  } catch {
    return []
  }
  const tpl = extractTemplate(content)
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
  for (const [route, rel] of Object.entries(ROUTE_FILES)) {
    const files = [rel, ...(EXTRA_FILES[route] || [])]
    const seen = new Set()
    const phrases = []
    for (const f of files) {
      for (const p of phrasesForFile(resolve(viewsDir, f))) {
        const k = p.toLowerCase()
        if (seen.has(k)) continue
        seen.add(k)
        phrases.push(p)
      }
    }
    index[route] = phrases
  }
  return index
}

export default function settingsSearchIndexPlugin() {
  const scannedAbs = new Set(
    Object.entries(ROUTE_FILES).flatMap(([route, rel]) =>
      [rel, ...(EXTRA_FILES[route] || [])].map(f => resolve(viewsDir, f))
    )
  )
  let server
  return {
    name: 'privycs-settings-search-index',
    resolveId(id) {
      if (id === VIRTUAL_ID) return RESOLVED_ID
      return null
    },
    load(id) {
      if (id !== RESOLVED_ID) return null
      return `export default ${JSON.stringify(buildIndex())}`
    },
    configureServer(s) {
      server = s
    },
    handleHotUpdate(ctx) {
      // When a scanned settings page changes in dev, invalidate the virtual
      // module so the index is rebuilt and the search reflects the edit.
      if (!scannedAbs.has(ctx.file)) return
      const mod = server?.moduleGraph.getModuleById(RESOLVED_ID)
      if (mod) server.moduleGraph.invalidateModule(mod)
    },
  }
}

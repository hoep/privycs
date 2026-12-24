// @vitest-environment jsdom
/**
 * CertExpiryCard — unit tests
 *
 * On mount the card discovers SSL domains, fetches each cert status, then
 * renders a row per cert sorted ascending by daysUntilExpiry. The row color
 * (dot / bar / days text) buckets on >30 (teal) / >7 (warn) / else (danger),
 * the wildcard prefix is display-driven. We mock
 * @/config/api so apiRequest is deterministic, stub the global v-scroll-hint
 * directive, and assert sort order, color buckets, the empty state and the
 * loading->loaded transition.
 */
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({ apiRequest: (...a) => apiRequest(...a) }))

import CertExpiryCard from './CertExpiryCard.vue'

// v-scroll-hint is a globally-registered directive; provide a no-op so the
// component template resolves it in isolation.
const noopDirective = { mounted() {}, unmounted() {} }

function mountCard() {
  return mount(CertExpiryCard, {
    global: { directives: { 'scroll-hint': noopDirective } },
  })
}

// Build the two-stage API responses: config -> per-domain status.
function wireApi(domains, statuses) {
  apiRequest.mockImplementation((url) => {
    if (url === '/api/v1/ssl/config') {
      return Promise.resolve({ certificate_domains: domains })
    }
    const match = url.match(/\/api\/v1\/ssl\/certificate\/(.+)\/status/)
    if (match) {
      const domain = match[1]
      return Promise.resolve(statuses[domain])
    }
    return Promise.resolve(null)
  })
}

beforeEach(() => {
  apiRequest.mockReset()
})

describe('CertExpiryCard', () => {
  it('shows the loading spinner before the API resolves', () => {
    apiRequest.mockReturnValue(new Promise(() => {})) // never resolves
    const wrapper = mountCard()
    expect(wrapper.find('.animate-spin').exists()).toBe(true)
  })

  it('renders one row per existing cert after load', async () => {
    wireApi(['a.example', 'b.example'], {
      'a.example': { exists: true, domain: 'a.example', daysUntilExpiry: 50 },
      'b.example': { exists: true, domain: 'b.example', daysUntilExpiry: 10 },
    })
    const wrapper = mountCard()
    await flushPromises()
    expect(wrapper.text()).toContain('a.example')
    expect(wrapper.text()).toContain('b.example')
    expect(wrapper.find('.animate-spin').exists()).toBe(false)
  })

  it('sorts certs ascending by days until expiry', async () => {
    wireApi(['a.example', 'b.example'], {
      'a.example': { exists: true, domain: 'a.example', daysUntilExpiry: 50 },
      'b.example': { exists: true, domain: 'b.example', daysUntilExpiry: 10 },
    })
    const wrapper = mountCard()
    await flushPromises()
    const rows = wrapper.findAll('.dx-cert')
    // b.example (10d) sorts before a.example (50d)
    expect(rows[0].text()).toContain('b.example')
    expect(rows[1].text()).toContain('a.example')
  })

  it('color-buckets days: >30 teal, >7 warn, else danger', async () => {
    wireApi(['ok.example', 'soon.example', 'crit.example'], {
      'ok.example': { exists: true, domain: 'ok.example', daysUntilExpiry: 60 },
      'soon.example': { exists: true, domain: 'soon.example', daysUntilExpiry: 20 },
      'crit.example': { exists: true, domain: 'crit.example', daysUntilExpiry: 3 },
    })
    const wrapper = mountCard()
    await flushPromises()
    const html = wrapper.html()
    expect(html).toContain('var(--teal)')
    expect(html).toContain('var(--warn-fg)')
    expect(html).toContain('var(--danger-fg)')
  })

  it('prefixes wildcard certs', async () => {
    wireApi(['wild.example'], {
      'wild.example': { exists: true, domain: 'wild.example', daysUntilExpiry: 40, wildcard: true, issuer: "Let's Encrypt" },
    })
    const wrapper = mountCard()
    await flushPromises()
    expect(wrapper.text()).toContain('*.wild.example')
    expect(wrapper.text()).toContain("Let's Encrypt")
  })

  it('skips certs whose status reports exists=false', async () => {
    wireApi(['gone.example', 'live.example'], {
      'gone.example': { exists: false },
      'live.example': { exists: true, domain: 'live.example', daysUntilExpiry: 25 },
    })
    const wrapper = mountCard()
    await flushPromises()
    expect(wrapper.text()).toContain('live.example')
    expect(wrapper.text()).not.toContain('gone.example')
  })

  it('renders the empty state when no domains are discovered', async () => {
    wireApi([], {})
    const wrapper = mountCard()
    await flushPromises()
    expect(wrapper.text()).toContain('No certificates')
    expect(wrapper.text()).toContain('Configure SSL under Settings')
  })

  it('falls back to a daysLeft alias and defaults issuer to Unknown', async () => {
    wireApi(['alias.example'], {
      'alias.example': { exists: true, domain: 'alias.example', daysLeft: 15 },
    })
    const wrapper = mountCard()
    await flushPromises()
    expect(wrapper.text()).toContain('15d')
    expect(wrapper.text()).toContain('Unknown')
  })

  it('names a failed request instead of "No certificates"', async () => {
    apiRequest.mockRejectedValue(new Error('HTTP 500: boom'))
    const wrapper = mountCard()
    await flushPromises()
    expect(wrapper.text()).toContain('could not be loaded')
    expect(wrapper.text()).not.toContain('No certificates')
  })
})

// @vitest-environment jsdom
/**
 * DocumentationView — unit tests
 *
 * Logic under test (script-side, read from source):
 *   - onMounted auto-selects the first help document and fetches it
 *   - currentDocuments switches between help and technical lists by mode
 *   - filteredDocuments filters by title / description / file, case-insensitive
 *   - switchMode resets the search, re-selects the first doc and refetches
 *   - selectDocument -> loadDocument fetches /{folder}/{file}, sanitises via
 *     marked + DOMPurify into markdownContent, and surfaces fetch failures as
 *     an error string
 *
 * marked / DOMPurify are SHARED libs and NOT mocked. The v-scroll-hint
 * directive is registered as a no-op stub (it is a global app directive, not a
 * shared npm lib). global.fetch is snapshotted and restored around every test.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import DocumentationView from './DocumentationView.vue'

const scrollHintStub = { mounted() {}, updated() {}, unmounted() {} }

let origFetch
function setFetch(impl) {
  global.fetch = vi.fn(impl)
}

async function mountView() {
  const wrapper = mount(DocumentationView, {
    global: { directives: { 'scroll-hint': scrollHintStub } },
  })
  await flushPromises()
  return wrapper
}

describe('DocumentationView', () => {
  beforeEach(() => {
    origFetch = global.fetch
    setFetch(() =>
      Promise.resolve({
        ok: true,
        statusText: 'OK',
        text: () => Promise.resolve('# Title\n\nSome **markdown** body.'),
      })
    )
  })

  afterEach(() => {
    global.fetch = origFetch
    vi.clearAllMocks()
  })

  it('auto-selects and fetches the first help document on mount', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.selectedDocument.file).toBe('00_START.md')
    expect(global.fetch).toHaveBeenCalledWith('/help/00_START.md')
    expect(wrapper.vm.markdownContent).toContain('markdown')
    expect(wrapper.vm.loading).toBe(false)
    expect(wrapper.vm.error).toBe('')
  })

  it('currentDocuments reflects the active mode', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.currentMode).toBe('help')
    expect(wrapper.vm.currentDocuments.some((d) => d.file === '00_START.md')).toBe(true)
    wrapper.vm.switchMode('docs')
    await flushPromises()
    expect(wrapper.vm.currentMode).toBe('docs')
    expect(wrapper.vm.currentDocuments.some((d) => d.file === 'INDEX.md')).toBe(true)
  })

  it('filteredDocuments returns all docs when the query is blank', async () => {
    const wrapper = await mountView()
    wrapper.vm.searchQuery = '   '
    await flushPromises()
    expect(wrapper.vm.filteredDocuments.length).toBe(wrapper.vm.currentDocuments.length)
  })

  it('filteredDocuments matches title, description or file case-insensitively', async () => {
    const wrapper = await mountView()
    wrapper.vm.searchQuery = 'DASHBOARD'
    await flushPromises()
    const files = wrapper.vm.filteredDocuments.map((d) => d.file)
    expect(files).toContain('01_DASHBOARD.md')
    expect(wrapper.vm.filteredDocuments.length).toBeLessThan(wrapper.vm.currentDocuments.length)
  })

  it('filteredDocuments is empty for a non-matching query', async () => {
    const wrapper = await mountView()
    wrapper.vm.searchQuery = 'zzz-no-such-doc-zzz'
    await flushPromises()
    expect(wrapper.vm.filteredDocuments).toHaveLength(0)
  })

  it('switchMode resets search and selects the first doc of the new mode', async () => {
    const wrapper = await mountView()
    wrapper.vm.searchQuery = 'something'
    global.fetch.mockClear()
    wrapper.vm.switchMode('docs')
    await flushPromises()
    expect(wrapper.vm.searchQuery).toBe('')
    expect(wrapper.vm.selectedDocument.file).toBe('INDEX.md')
    expect(global.fetch).toHaveBeenCalledWith('/doku/INDEX.md')
  })

  it('surfaces a fetch failure as an error and clears content', async () => {
    const wrapper = await mountView()
    setFetch(() =>
      Promise.resolve({ ok: false, statusText: 'Not Found', text: () => Promise.resolve('') })
    )
    await wrapper.vm.selectDocument({ file: '02_SERVERS.md', title: 'X', description: '' })
    await flushPromises()
    expect(wrapper.vm.error).toContain('Not Found')
    expect(wrapper.vm.markdownContent).toBe('')
    expect(wrapper.vm.loading).toBe(false)
  })
})

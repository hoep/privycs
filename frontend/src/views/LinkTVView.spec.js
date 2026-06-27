// @vitest-environment jsdom
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import LinkTVView from './LinkTVView.vue'

// apiRequest is an app-local module -- safe to vi.mock (reset every test).
const apiRequest = vi.fn()
vi.mock('@/config/api.js', () => ({
  apiRequest: (...args) => apiRequest(...args)
}))

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/link-tv', name: 'link-tv', component: { template: '<div/>' } }]
  })
}

async function mountView(query = {}) {
  const router = makeRouter()
  router.push({ path: '/link-tv', query })
  await router.isReady()
  const wrapper = mount(LinkTVView, {
    global: { plugins: [router] }
  })
  await flushPromises()
  return wrapper
}

describe('LinkTVView.vue', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    apiRequest.mockResolvedValue({ label: 'Living Room TV' })
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('renders the entry form when not yet linked', async () => {
    const wrapper = await mountView()
    expect(wrapper.text()).toContain('Link your TV')
    expect(wrapper.find('#tv-code').exists()).toBe(true)
  })

  it('prefills and uppercases the code from the ?code= query param', async () => {
    const wrapper = await mountView({ code: 'ab12-cd34' })
    expect(wrapper.vm.code).toBe('AB12-CD34')
  })

  it('submit POSTs the trimmed user_code and flips to the linked state', async () => {
    const wrapper = await mountView()
    wrapper.vm.code = '  WXYZ-7890  '
    await wrapper.vm.submit()
    const [url, opts] = apiRequest.mock.calls[0]
    expect(url).toBe('/api/v1/tv/device/approve')
    expect(opts.method).toBe('POST')
    expect(JSON.parse(opts.body)).toEqual({ user_code: 'WXYZ-7890' })
    expect(wrapper.vm.linked).toBe(true)
    expect(wrapper.vm.linkedLabel).toBe('Living Room TV')
  })

  it('falls back to "TV" label when the response omits a label', async () => {
    apiRequest.mockResolvedValueOnce({})
    const wrapper = await mountView()
    wrapper.vm.code = 'AAAA-BBBB'
    await wrapper.vm.submit()
    expect(wrapper.vm.linkedLabel).toBe('TV')
  })

  it('maps gateway error messages to friendly text', async () => {
    const wrapper = await mountView()
    wrapper.vm.code = 'AAAA-BBBB'

    apiRequest.mockRejectedValueOnce(new Error('code not found'))
    await wrapper.vm.submit()
    expect(wrapper.vm.error).toContain("wasn't found")

    apiRequest.mockRejectedValueOnce(new Error('token expired'))
    await wrapper.vm.submit()
    expect(wrapper.vm.error).toContain('expired')

    apiRequest.mockRejectedValueOnce(new Error('already used'))
    await wrapper.vm.submit()
    expect(wrapper.vm.error).toContain('already used')

    apiRequest.mockRejectedValueOnce(new Error('boom'))
    await wrapper.vm.submit()
    expect(wrapper.vm.error).toBe('boom')
  })

  it('clears loading after submit completes (success and failure)', async () => {
    const wrapper = await mountView()
    wrapper.vm.code = 'AAAA-BBBB'
    await wrapper.vm.submit()
    expect(wrapper.vm.loading).toBe(false)

    apiRequest.mockRejectedValueOnce(new Error('boom'))
    await wrapper.vm.submit()
    expect(wrapper.vm.loading).toBe(false)
  })

  it('resetForAnother clears the form and returns to the entry view', async () => {
    const wrapper = await mountView()
    wrapper.vm.code = 'AAAA-BBBB'
    await wrapper.vm.submit()
    expect(wrapper.vm.linked).toBe(true)

    wrapper.vm.resetForAnother()
    expect(wrapper.vm.linked).toBe(false)
    expect(wrapper.vm.code).toBe('')
    expect(wrapper.vm.error).toBe('')
  })
})

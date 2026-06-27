// @vitest-environment jsdom
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import OverlayProvidersUnified from './OverlayProvidersUnified.vue'

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/', name: 'home', component: { template: '<div/>' } }]
  })
}

// Heavy app-local child components are stubbed at mount scope (not vi.mock'd).
const childStubs = {
  ProviderPoolTab: { template: '<div class="stub-pool" />' },
  InterfaceLinkingTab: { template: '<div class="stub-link" />' },
  HistoryTab: { template: '<div class="stub-hist" />' },
  ImportProviderModal: { props: ['show'], template: '<div class="stub-wg" />' },
  ImportOpenVPNProviderModal: { props: ['show'], template: '<div class="stub-ovpn" />' }
}

async function mountView() {
  const router = makeRouter()
  router.push('/')
  await router.isReady()
  const wrapper = mount(OverlayProvidersUnified, {
    global: {
      plugins: [router],
      stubs: childStubs
    }
  })
  await flushPromises()
  return wrapper
}

describe('OverlayProvidersUnified.vue', () => {
  beforeEach(() => {})
  afterEach(() => {
    vi.clearAllMocks()
  })

  it('renders the page header and import button', async () => {
    const wrapper = await mountView()
    expect(wrapper.text()).toContain('Overlay Providers')
    expect(wrapper.text()).toContain('Import Provider')
  })

  it('defaults activeTab to providers', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.activeTab).toBe('providers')
  })

  it('handleTabChange maps the tab index to the named tab', async () => {
    const wrapper = await mountView()
    wrapper.vm.handleTabChange(1)
    expect(wrapper.vm.activeTab).toBe('linking')
    wrapper.vm.handleTabChange(2)
    expect(wrapper.vm.activeTab).toBe('history')
    wrapper.vm.handleTabChange(0)
    expect(wrapper.vm.activeTab).toBe('providers')
  })

  it('starts with both import modals hidden', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.showWireGuardImport).toBe(false)
    expect(wrapper.vm.showOpenVPNImport).toBe(false)
  })

  it('handleProviderImported closes both import modals', async () => {
    const wrapper = await mountView()
    wrapper.vm.showWireGuardImport = true
    wrapper.vm.showOpenVPNImport = true
    wrapper.vm.handleProviderImported({ ok: true })
    expect(wrapper.vm.showWireGuardImport).toBe(false)
    expect(wrapper.vm.showOpenVPNImport).toBe(false)
  })

  it('mounts the three tab panels and the two import modal stubs', async () => {
    const wrapper = await mountView()
    expect(wrapper.find('.stub-pool').exists()).toBe(true)
    expect(wrapper.find('.stub-wg').exists()).toBe(true)
    expect(wrapper.find('.stub-ovpn').exists()).toBe(true)
  })
})

// @vitest-environment jsdom
/**
 * SecurityConfig — unit tests
 *
 * Logic under test (script-side, read from source):
 *   - activeTab defaults to 'crowdsec'
 *   - the securityTabs descriptor exposes the 3 expected tabs (crowdsec/suricata/whitelist)
 *   - clicking a sub-tab button updates activeTab and the v-show panes follow
 *   - the serverId prop is forwarded to the active child config component
 *
 * No SHARED lib is mocked. The three heavy child config components
 * (CrowdSec/Suricata/Whitelist) are pass-through stubs that echo the
 * server-id prop so we can assert prop forwarding without their internals.
 */
import { describe, it, expect, vi, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import SecurityConfig from './SecurityConfig.vue'

const childStubs = {
  CrowdSecConfig: {
    name: 'CrowdSecConfig',
    props: ['serverId'],
    template: '<div class="stub-crowdsec">{{ serverId }}</div>',
  },
  SuricataConfig: {
    name: 'SuricataConfig',
    props: ['serverId'],
    template: '<div class="stub-suricata">{{ serverId }}</div>',
  },
  WhitelistConfig: {
    name: 'WhitelistConfig',
    props: ['serverId'],
    template: '<div class="stub-whitelist">{{ serverId }}</div>',
  },
}

function mountView(props = {}) {
  return mount(SecurityConfig, {
    props: { serverId: 'srv-42', ...props },
    global: { stubs: childStubs },
  })
}

describe('SecurityConfig', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('defaults activeTab to crowdsec', () => {
    const wrapper = mountView()
    expect(wrapper.vm.activeTab).toBe('crowdsec')
  })

  it('exposes the three security tab descriptors in order', () => {
    const wrapper = mountView()
    expect(wrapper.vm.securityTabs.map((t) => t.id)).toEqual([
      'crowdsec',
      'suricata',
      'whitelist',
    ])
  })

  it('renders all three sub-tab buttons with their names', () => {
    const wrapper = mountView()
    const text = wrapper.text()
    expect(text).toContain('CrowdSec')
    expect(text).toContain('Suricata IDS')
    expect(text).toContain('Manage Whitelist')
  })

  it('clicking the Suricata sub-tab switches activeTab', async () => {
    const wrapper = mountView()
    const buttons = wrapper.findAll('button.subtab')
    await buttons[1].trigger('click')
    expect(wrapper.vm.activeTab).toBe('suricata')
  })

  it('marks only the active sub-tab button with the on class', async () => {
    const wrapper = mountView()
    const buttons = wrapper.findAll('button.subtab')
    expect(buttons[0].classes()).toContain('on')
    await buttons[2].trigger('click')
    await flushPromises()
    const after = wrapper.findAll('button.subtab')
    expect(after[2].classes()).toContain('on')
    expect(after[0].classes()).not.toContain('on')
  })

  it('forwards the serverId prop to every child config component', () => {
    const wrapper = mountView({ serverId: 'srv-99' })
    expect(wrapper.get('.stub-crowdsec').text()).toBe('srv-99')
    expect(wrapper.get('.stub-suricata').text()).toBe('srv-99')
    expect(wrapper.get('.stub-whitelist').text()).toBe('srv-99')
  })

  it('renders the section header', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('Security Configuration')
  })
})

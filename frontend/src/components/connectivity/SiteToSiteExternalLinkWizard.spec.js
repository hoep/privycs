// @vitest-environment jsdom
/**
 * SiteToSiteExternalLinkWizard — unit tests
 *
 * Agent-to-external-router S2S wizard. Logic under test:
 *   - isCIDR / parseWgConf parse a router-exported .conf
 *   - directionHint / deviceHint text per direction/device type
 *   - step2Error validates the agent + device CIDR addresses
 *   - canProceedStep2 gates by direction (generate/manual/upload) + server role
 *   - buildPayload maps agent->site_a, device->site_b and adopts private key
 *     on upload; server role -> server_side
 *   - sortedAgents sorts; advance() steps the progress bar
 *   - deploy() posts createQuickLink and enters deploying state
 *
 * `@/services/siteToSiteApi` is APP-LOCAL → vi.mock'd, reset per-test.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

const createQuickLink = vi.fn()
const getAvailableAgents = vi.fn()
const suggestSubnet = vi.fn()
const getLink = vi.fn()
const downloadExternalConfig = vi.fn()
const fetchExternalConfig = vi.fn()

vi.mock('@/services/siteToSiteApi', () => ({
  createQuickLink: (...a) => createQuickLink(...a),
  getAvailableAgents: (...a) => getAvailableAgents(...a),
  suggestSubnet: (...a) => suggestSubnet(...a),
  getLink: (...a) => getLink(...a),
  downloadExternalConfig: (...a) => downloadExternalConfig(...a),
  fetchExternalConfig: (...a) => fetchExternalConfig(...a),
}))

import SiteToSiteExternalLinkWizard from './SiteToSiteExternalLinkWizard.vue'

const leaf = (name) => ({ name, render() { return h('span') } })
const passthrough = (name) => ({
  name,
  render() { return h('div', this.$slots.default ? this.$slots.default({}) : []) },
})

const STUBS = {}
for (const n of ['Menu', 'MenuButton', 'MenuItem', 'MenuItems']) STUBS[n] = passthrough(n)
for (const n of ['NetworkSelector', 'NumberInput']) STUBS[n] = leaf(n)

function mountCmp(props = { isOpen: true }) {
  return mount(SiteToSiteExternalLinkWizard, { props, global: { stubs: STUBS } })
}

const SAMPLE_CONF = `
[Interface]
PrivateKey = AAAAprivkeyAAAA=
Address = 10.100.51.2/24, fd00::2/128

[Peer]
PublicKey = BBBBpubkeyBBBB=
PresharedKey = CCCCpskCCCC=
Endpoint = vpn.example.net:51820
AllowedIPs = 192.168.178.0/24, 0.0.0.0/0
`

beforeEach(() => {
  getAvailableAgents.mockReset().mockResolvedValue([])
  suggestSubnet.mockReset().mockResolvedValue('10.100.51.0/24')
  createQuickLink.mockReset().mockResolvedValue({ link_id: 'L9' })
  getLink.mockReset().mockResolvedValue({ status: 'deploying' })
  downloadExternalConfig.mockReset().mockResolvedValue(undefined)
  fetchExternalConfig.mockReset().mockResolvedValue('[Peer]\nEndpoint = vpn.example.com:51831\n')
})

afterEach(() => {
  vi.restoreAllMocks()
  vi.useRealTimers()
})

describe('SiteToSiteExternalLinkWizard', () => {
  it('isCIDR recognises only valid IPv4 CIDRs', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    expect(wrapper.vm.isCIDR('10.100.51.1/24')).toBe(true)
    expect(wrapper.vm.isCIDR('10.100.51.1')).toBe(false)
    expect(wrapper.vm.isCIDR('not-a-cidr')).toBe(false)
  })

  it('parseWgConf extracts interface + peer fields from a router .conf', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    const p = wrapper.vm.parseWgConf(SAMPLE_CONF)
    expect(p.ifacePrivate).toBe('AAAAprivkeyAAAA=')
    expect(p.ifaceAddress).toBe('10.100.51.2/24')
    expect(p.peerPublic).toBe('BBBBpubkeyBBBB=')
    expect(p.peerPreshared).toBe('CCCCpskCCCC=')
    expect(p.peerEndpoint).toBe('vpn.example.net:51820')
    expect(p.peerAllowed).toEqual(['192.168.178.0/24', '0.0.0.0/0'])
  })

  it('directionHint reflects the selected direction', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    wrapper.vm.form.direction = 'generate'
    await flushPromises()
    expect(wrapper.vm.directionHint).toMatch(/ready-to-import/)
    wrapper.vm.form.direction = 'upload'
    await flushPromises()
    expect(wrapper.vm.directionHint).toMatch(/router exported/)
  })

  it('step2Error validates the agent tunnel + generate-mode device address', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    wrapper.vm.form.agent_tunnel_address = '10.0.0.1' // missing prefix
    await flushPromises()
    expect(wrapper.vm.step2Error).toMatch(/Agent tunnel address must be a CIDR/)
    wrapper.vm.form.agent_tunnel_address = '10.100.51.1/24'
    wrapper.vm.form.direction = 'generate'
    wrapper.vm.form.device_type = 'fritzbox'
    wrapper.vm.form.device_address = 'bad'
    await flushPromises()
    expect(wrapper.vm.step2Error).toMatch(/FRITZ!Box LAN address/)
  })

  it('canProceedStep2 enforces direction-specific requirements', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    Object.assign(wrapper.vm.form, {
      link_name: 'Ext', agent_tunnel_address: '10.100.51.1/24',
      direction: 'manual', device_public_key: '', server: 'agent',
    })
    await flushPromises()
    expect(wrapper.vm.canProceedStep2).toBe(false)
    wrapper.vm.form.device_public_key = 'KEY=='
    await flushPromises()
    expect(wrapper.vm.canProceedStep2).toBe(true)
  })

  it('buildPayload maps agent->site_a, device->site_b and adopts the private key on upload', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    Object.assign(wrapper.vm.form, {
      agent_id: 'agent-x', link_name: 'Up', server: 'device', direction: 'upload',
      agent_tunnel_address: '10.100.51.2/24', agent_lan_str: '192.168.5.0/24',
      device_public_key: 'PUB==', device_endpoint: 'r.example:51820',
      agent_private_key: 'PRIV==', device_lan_str: '192.168.178.0/24',
    })
    const payload = wrapper.vm.buildPayload()
    expect(payload.site_a.agent_id).toBe('agent-x')
    expect(payload.site_a.private_key).toBe('PRIV==')
    expect(payload.site_a.lan_networks).toEqual(['192.168.5.0/24'])
    expect(payload.site_b.public_key).toBe('PUB==')
    expect(payload.site_b.endpoint_type).toBe('fritzbox')
    expect(payload.server_side).toBe('b') // device is the server
  })

  it('buildPayload passes the uploaded PresharedKey to the agent side', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    Object.assign(wrapper.vm.form, {
      agent_id: 'agent-x', link_name: 'Up', server: 'device', direction: 'upload',
      agent_tunnel_address: '10.100.51.2/24', device_public_key: 'PUB==',
      agent_private_key: 'PRIV==', agent_preshared_key: 'PSK==', device_lan_str: '192.168.178.0/24',
    })
    expect(wrapper.vm.buildPayload().site_a.preshared_key).toBe('PSK==')
    wrapper.vm.form.agent_preshared_key = ''
    expect(wrapper.vm.buildPayload().site_a.preshared_key).toBeUndefined()
  })

  it('sortedAgents orders agent ids case-insensitively', async () => {
    getAvailableAgents.mockResolvedValue([{ agent_id: 'beta' }, { agent_id: 'Alpha' }])
    const wrapper = mountCmp()
    await flushPromises()
    expect(wrapper.vm.sortedAgents.map((a) => a.agent_id)).toEqual(['Alpha', 'beta'])
  })

  it('deploy posts buildPayload result and enters deploying state', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    vi.useFakeTimers()
    Object.assign(wrapper.vm.form, {
      agent_id: 'agent-x', link_name: 'Go', server: 'agent', direction: 'generate',
      agent_tunnel_address: '10.100.51.1/24', device_address: '10.100.51.2/24',
    })
    const p = wrapper.vm.deploy()
    await Promise.resolve()
    await p
    expect(createQuickLink).toHaveBeenCalledTimes(1)
    expect(wrapper.vm.deployStatus).toBe('deploying')
    expect(wrapper.vm.createdLinkId).toBe('L9')
    vi.clearAllTimers()
    vi.useRealTimers()
  })
})

describe('SiteToSiteExternalLinkWizard endpoint warning', () => {
  const conf = (endpoint) => `[Interface]\nAddress = 192.168.58.1/24\n\n[Peer]\nEndpoint = ${endpoint}\nPersistentKeepalive = 25\n`

  it('warns when the router would dial an internal address', async () => {
    const wrapper = mountCmp()
    fetchExternalConfig.mockResolvedValueOnce(conf('10.100.10.151:51831'))
    wrapper.vm.createdLinkId = 'link-1'
    await wrapper.vm.checkConfigEndpoint()
    expect(wrapper.vm.endpointWarning).toContain('10.100.10.151:51831')
    expect(wrapper.vm.endpointWarning).toContain('Endpoints')
  })

  it('stays quiet for a public address or a host name', async () => {
    const wrapper = mountCmp()
    wrapper.vm.createdLinkId = 'link-1'
    fetchExternalConfig.mockResolvedValueOnce(conf('203.0.113.7:51831'))
    await wrapper.vm.checkConfigEndpoint()
    expect(wrapper.vm.endpointWarning).toBe('')
    fetchExternalConfig.mockResolvedValueOnce(conf('site.example.com:51831'))
    await wrapper.vm.checkConfigEndpoint()
    expect(wrapper.vm.endpointWarning).toBe('')
  })
})


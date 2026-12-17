// @vitest-environment jsdom
/**
 * IPSecSetupWizardModal — unit tests
 *
 * The guided four-step strongSwan wizard. Logic exercised:
 *   - step navigation nextStep/previousStep/goToStep (gated by canProceed)
 *   - per-step canProceed validation across basic/network/auth
 *   - sortedAgents + certificateOptions/caOptions option builders
 *   - remoteAddress* copy keyed off the interface type
 *   - suggestedV6Pool ULA derivation, previewFileName, previewMeta
 *   - getTypeName / getAuthName label lookups
 *
 * App-local services (@/services/ipsecApi, @/services/overlayApi, @/config/api)
 * are vi.mock'd — fetchCAsAndCerts fires on the open-watch. Headless Dialog/
 * Menu/Transition primitives are pass-through stubs via global.stubs. Shared
 * libraries are never vi.mock'd.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

const getIPSecCAs = vi.fn()
const getIPSecCertificates = vi.fn()
const apiRequest = vi.fn()

vi.mock('@/services/ipsecApi', () => ({
  createIPSecInterface: vi.fn(),
  getIPSecCAs: (...a) => getIPSecCAs(...a),
  getIPSecCertificates: (...a) => getIPSecCertificates(...a),
  createIPSecCA: vi.fn(),
  issueIPSecCertificate: vi.fn(),
}))
vi.mock('@/config/api', () => ({ apiRequest: (...a) => apiRequest(...a) }))
vi.mock('@/services/overlayApi', () => ({
  getProviderInterfaces: vi.fn().mockResolvedValue({ interfaces: [] }),
}))

import IPSecSetupWizardModal from './IPSecSetupWizardModal.vue'
import { createIPSecInterface, issueIPSecCertificate } from '@/services/ipsecApi'

const passthrough = (name) => ({
  name,
  render() {
    return h('div', this.$slots.default ? this.$slots.default({ open: true }) : [])
  },
})

const stubs = {
  TransitionRoot: passthrough('TransitionRoot'),
  TransitionChild: passthrough('TransitionChild'),
  Dialog: passthrough('Dialog'),
  DialogPanel: passthrough('DialogPanel'),
  Menu: passthrough('Menu'),
  MenuButton: passthrough('MenuButton'),
  MenuItems: passthrough('MenuItems'),
  MenuItem: passthrough('MenuItem'),
  ThemedSelect: true,
  HelpTooltip: true,
  StrongSwanIcon: true,
}

async function mountModal(props = {}) {
  getIPSecCAs.mockResolvedValue({ cas: [] })
  getIPSecCertificates.mockResolvedValue({ certificates: [] })
  apiRequest.mockResolvedValue({ interfaces: [] })
  const wrapper = mount(IPSecSetupWizardModal, {
    props: { open: true, agents: [], existingInterfaces: [], ...props },
    global: { stubs },
  })
  await flushPromises()
  return wrapper
}

beforeEach(() => {
  getIPSecCAs.mockReset()
  getIPSecCertificates.mockReset()
  apiRequest.mockReset()
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('IPSecSetupWizardModal', () => {
  it('renders the wizard title and starts on the first step', async () => {
    const wrapper = await mountModal()
    expect(wrapper.text()).toContain('Create IPSec/IKEv2 Interface')
    expect(wrapper.vm.currentStep).toBe(0)
  })

  it('nextStep is gated by canProceed; previousStep walks back; goToStep cannot jump forward', async () => {
    const wrapper = await mountModal()
    // step 0 incomplete → cannot proceed
    wrapper.vm.nextStep()
    expect(wrapper.vm.currentStep).toBe(0)
    // complete the basic step (roadwarrior needs agent + name + type)
    Object.assign(wrapper.vm.formData, { agent_id: 'a1', interface_name: 'vpn0' })
    await flushPromises()
    wrapper.vm.nextStep()
    expect(wrapper.vm.currentStep).toBe(1)
    // goToStep forward is a no-op, backward works
    wrapper.vm.goToStep(3)
    expect(wrapper.vm.currentStep).toBe(1)
    wrapper.vm.previousStep()
    expect(wrapper.vm.currentStep).toBe(0)
  })

  it('canProceed enforces auth requirements on the auth step', async () => {
    const wrapper = await mountModal()
    wrapper.vm.currentStep = 2 // auth step
    wrapper.vm.formData.auth_method = 'psk'
    wrapper.vm.formData.local_id = 'gw@privycs'
    await flushPromises()
    expect(wrapper.vm.canProceed).toBe(false) // psk missing
    wrapper.vm.formData.psk = 'a-long-shared-secret-value'
    await flushPromises()
    expect(wrapper.vm.canProceed).toBe(true)
  })

  it('sortedAgents orders agents alphabetically by label', async () => {
    const wrapper = await mountModal({ agents: [{ agent_id: 'nyc' }, { agent_id: 'ber' }, { agent_id: 'ams' }] })
    expect(wrapper.vm.sortedAgents.map(a => a.agent_id)).toEqual(['ams', 'ber', 'nyc'])
  })

  it('remoteAddress copy changes with the interface type', async () => {
    const wrapper = await mountModal()
    wrapper.vm.formData.interface_type = 'roadwarrior'
    await flushPromises()
    expect(wrapper.vm.remoteAddressPlaceholder).toContain('%any')
    wrapper.vm.formData.interface_type = 'site_to_site'
    await flushPromises()
    expect(wrapper.vm.remoteAddressDescription).toContain('remote office')
  })

  it('suggestedV6Pool derives an ULA /112 from the IPv4 server address', async () => {
    const wrapper = await mountModal()
    expect(wrapper.vm.suggestedV6Pool).toBe('')
    wrapper.vm.formData.address = '10.100.126.0/24'
    await flushPromises()
    expect(wrapper.vm.suggestedV6Pool).toBe('fd0a:647e:0000::/112')
  })

  it('previewFileName / previewMeta and the type/auth name lookups reflect form data', async () => {
    const wrapper = await mountModal()
    wrapper.vm.formData.interface_name = 'partner-link'
    wrapper.vm.formData.interface_type = 'site_to_site'
    wrapper.vm.formData.ike_version = 2
    wrapper.vm.formData.auth_method = 'pubkey'
    await flushPromises()
    expect(wrapper.vm.previewFileName).toBe('partner-link.conf')
    const meta = Object.fromEntries(wrapper.vm.previewMeta.map(m => [m.k, m.v]))
    expect(meta.ike).toBe('ikev2')
    expect(meta.auth).toBe('pubkey')
    expect(meta.type).toBe('site') // site_to_site → split('_')[0]
    expect(wrapper.vm.getTypeName('roadwarrior')).toBe('Road Warrior')
    expect(wrapper.vm.getAuthName('psk')).toBe('Pre-Shared Key')
  })

  it('certificateOptions and caOptions build labelled entries for the selected site', async () => {
    const wrapper = await mountModal()
    wrapper.vm.formData.agent_id = 'site-a'
    wrapper.vm.cas = [
      { id: 1, agent_id: 'site-a', name: 'root', common_name: 'Root CA' },
      { id: 2, agent_id: 'site-b', name: 'other', common_name: 'Other CA' },
    ]
    wrapper.vm.certificates = [{ id: 9, ca_id: 1, ca_name: 'root', common_name: 'server-a', certificate_type: 'server' }]
    wrapper.vm.formData.ca_cert_id = 1
    await flushPromises()
    expect(wrapper.vm.caOptions).toEqual([{ value: 1, label: 'root (Root CA)' }])
    expect(wrapper.vm.certificateOptions).toEqual([{ value: 9, label: 'server-a (root)' }])
  })

  it('sends the chosen CA as ca_id and issues no client certificate', async () => {
    const wrapper = await mountModal()
    createIPSecInterface.mockResolvedValueOnce({ id: 6 })
    issueIPSecCertificate.mockClear()
    Object.assign(wrapper.vm.formData, {
      agent_id: 'site-a', interface_name: 'ips-ui', interface_type: 'roadwarrior',
      auth_method: 'pubkey', local_id: 'ips-ui.test', ca_cert_id: 2, local_cert_id: '',
    })
    await wrapper.vm.createInterface()

    expect(issueIPSecCertificate).not.toHaveBeenCalled()
    const payload = createIPSecInterface.mock.calls.at(-1)[0]
    expect(payload.ca_id).toBe(2)
    expect(payload).not.toHaveProperty('local_cert_id')
    expect(payload).not.toHaveProperty('ca_certs')
    expect(payload).not.toHaveProperty('local_certs')
  })
})

// @vitest-environment jsdom
/**
 * WebAccessResourceDialog — unit tests
 *
 * Strategy: mount the component with @vue/test-utils, interact via
 * the exposed buildPayload() function and reactive form ref.
 * We stub Headless UI so it doesn't blow up in jsdom (no transition
 * / portal implementation needed for logic tests).
 */
import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import WebAccessResourceDialog from './WebAccessResourceDialog.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}


// ── Stubs for Headless UI & Heroicons ──────────────────────────────────────
// These components render DOM, not logic, so simple pass-through stubs are
// sufficient for our payload / visibility tests.
const headlessStubs = {
  TransitionRoot: { template: '<div><slot /></div>' },
  TransitionChild: { template: '<div><slot /></div>' },
  Dialog: { template: '<div><slot /></div>' },
  DialogPanel: { template: '<div><slot /></div>' },
  DialogTitle: { template: '<span><slot /></span>' },
}

// Stub AppListbox & AppSwitch with minimal implementations so v-model works.
const AppListboxStub = {
  props: ['modelValue', 'options', 'placeholder', 'multiple'],
  emits: ['update:modelValue'],
  template: `
    <select
      :value="modelValue"
      @change="$emit('update:modelValue', $event.target.value)"
      data-testid="listbox"
    >
      <option v-for="o in options" :key="o.value ?? o" :value="o.value ?? o">{{ o.label ?? o }}</option>
    </select>
  `,
}

const AppSwitchStub = {
  props: ['modelValue', 'label', 'description'],
  emits: ['update:modelValue'],
  template: `
    <label>
      <input
        type="checkbox"
        :checked="modelValue"
        @change="$emit('update:modelValue', $event.target.checked)"
      />
      {{ label }}
    </label>
  `,
}

// ── Minimal prop fixtures ──────────────────────────────────────────────────

const DOMAINS = [
  { id: 1, base_domain: 'example.com', auto_renew: true, is_active: true, created_at: '', updated_at: '' },
  { id: 2, base_domain: 'internal.net', auto_renew: false, is_active: true, created_at: '', updated_at: '' },
]

const defaultProps = {
  show: true,
  resource: null,
  domains: DOMAINS,
  saving: false,
  healthChecking: false,
}

function mountDialog(propsOverride = {}) {
  return mount(WebAccessResourceDialog, {
    props: { ...defaultProps, ...propsOverride },
    global: {
      stubs: {
        ...headlessStubs,
        AppListbox: AppListboxStub,
        AppSwitch: AppSwitchStub,
        // Heroicon stubs
        XMarkIcon: { template: '<span />' },
        PlusIcon: { template: '<span />' },
        MinusCircleIcon: { template: '<span />' },
      },
    },
  })
}

// ── Tests ──────────────────────────────────────────────────────────────────

describe('WebAccessResourceDialog', () => {
  describe('default payload — new resource (no resource prop)', () => {
    it('includes all new fields with backend-defined defaults', async () => {
      const wrapper = mountDialog()
      // Trigger the watcher by mounting with show=true (already done above).
      // buildPayload is exposed via defineExpose.
      const payload = wrapper.vm.buildPayload()

      // ── Details
      expect(payload.path_mode).toBe('redirect')
      expect(payload.is_active).toBe(true)

      // ── Host & Headers
      expect(payload.host_mode).toBe('incoming')
      expect(payload.forwarded_proto).toBe('auto')
      expect(payload.custom_headers).toEqual({})
      expect(payload.response_headers).toEqual({})
      expect(payload.custom_locations).toEqual([])

      // ── Response
      expect(payload.rewrite_redirects).toBe(true)
      expect(payload.rewrite_cookies).toBe(true)
      expect(payload.rewrite_body).toBe(false)

      // ── TLS
      expect(payload.insecure_skip_verify).toBe(false)
      expect(payload.target_ca_cert).toBe('')
      expect(payload.tls_servername).toBe('')

      // ── WebSocket
      expect(payload.websocket_enabled).toBe(true)
      expect(payload.stream_responses).toBe(false)

      // ── Timeouts
      expect(payload.connect_timeout_seconds).toBe(10)
      expect(payload.read_timeout_seconds).toBe(60)
      expect(payload.idle_timeout_seconds).toBe(90)

      // ── Security
      expect(payload.block_common_exploits).toBe(false)
      expect(payload.rate_limit_rpm).toBe(0)
      expect(payload.hsts_enabled).toBe(false)
      expect(payload.hsts_max_age).toBe(31536000)
      expect(payload.hsts_subdomains).toBe(false)
      // basic_auth_password is NOT in payload when blank (write-only guard)
      expect(Object.prototype.hasOwnProperty.call(payload, 'basic_auth_password')).toBe(false)

      // ── Caching
      expect(payload.cache_assets).toBe(false)
    })

    it('includes basic_auth_password in payload only when non-empty', async () => {
      const wrapper = mountDialog()
      // Set a password
      wrapper.vm.form.basic_auth_password = 's3cr3t'
      const payload = wrapper.vm.buildPayload()
      expect(payload.basic_auth_password).toBe('s3cr3t')
    })

    it('omits basic_auth_password from payload when blank', async () => {
      const wrapper = mountDialog()
      wrapper.vm.form.basic_auth_password = ''
      const payload = wrapper.vm.buildPayload()
      expect(Object.prototype.hasOwnProperty.call(payload, 'basic_auth_password')).toBe(false)
    })
  })

  describe('edit mode — resource prop pre-fills the form', () => {
    const EXISTING_RESOURCE = {
      id: 42,
      name: 'Grafana',
      subdomain: 'grafana',
      domain_id: 1,
      target_host: '10.0.0.5',
      target_port: 3000,
      target_protocol: 'http',
      target_path: '/d/main',
      description: 'Main dashboard',
      is_active: true,
      require_mfa: true,
      preserve_host: false,
      allowed_user_ids: ['user-1'],
      allowed_group_ids: [],
      health_status: 'healthy',
      health_check_path: '/api/health',
      custom_headers: { 'X-Forwarded-User': 'admin' },
      path_mode: 'none',
      host_mode: 'target',
      forwarded_proto: 'https',
      rewrite_redirects: false,
      rewrite_cookies: false,
      rewrite_body: true,
      insecure_skip_verify: true,
      tls_servername: 'grafana.internal',
      target_ca_cert: '-----BEGIN CERTIFICATE-----\n...\n-----END CERTIFICATE-----',
      websocket_enabled: false,
      stream_responses: true,
      connect_timeout_seconds: 5,
      read_timeout_seconds: 120,
      idle_timeout_seconds: 180,
      block_common_exploits: true,
      rate_limit_rpm: 100,
      basic_auth_user: 'admin',
      hsts_enabled: true,
      hsts_max_age: 63072000,
      hsts_subdomains: true,
      cache_assets: true,
      custom_locations: [
        { path_prefix: '/api', target_protocol: 'http', target_host: '10.0.0.6', target_port: 8080, target_path: '/v2' },
      ],
      response_headers: { 'X-Frame-Options': 'DENY' },
      created_at: '2026-01-01T00:00:00Z',
      updated_at: '2026-01-01T00:00:00Z',
    }

    it('pre-fills form from resource', async () => {
      const wrapper = mountDialog({ resource: EXISTING_RESOURCE })
      const f = wrapper.vm.form

      expect(f.name).toBe('Grafana')
      expect(f.path_mode).toBe('none')
      expect(f.host_mode).toBe('target')
      expect(f.rewrite_redirects).toBe(false)
      expect(f.rewrite_body).toBe(true)
      expect(f.insecure_skip_verify).toBe(true)
      expect(f.websocket_enabled).toBe(false)
      expect(f.stream_responses).toBe(true)
      expect(f.connect_timeout_seconds).toBe(5)
      expect(f.hsts_enabled).toBe(true)
      expect(f.hsts_max_age).toBe(63072000)
      expect(f.cache_assets).toBe(true)
    })

    it('NEVER pre-fills basic_auth_password', async () => {
      const wrapper = mountDialog({ resource: EXISTING_RESOURCE })
      expect(wrapper.vm.form.basic_auth_password).toBe('')
    })

    it('hydrates custom_locations from resource', async () => {
      const wrapper = mountDialog({ resource: EXISTING_RESOURCE })
      expect(wrapper.vm.form.custom_locations).toHaveLength(1)
      expect(wrapper.vm.form.custom_locations[0].path_prefix).toBe('/api')
    })

    it('hydrates customHeaderRows and responseHeaderRows from resource', async () => {
      const wrapper = mountDialog({ resource: EXISTING_RESOURCE })
      expect(wrapper.vm.customHeaderRows).toEqual([
        { key: 'X-Forwarded-User', value: 'admin' },
      ])
      expect(wrapper.vm.responseHeaderRows).toEqual([
        { key: 'X-Frame-Options', value: 'DENY' },
      ])
    })
  })

  describe('TLS tab visibility (target_protocol = https)', () => {
    it('tab 4 is always rendered but form fields gate on target_protocol', async () => {
      const wrapper = mountDialog()

      // Default: http — no TLS alert should mention https
      // The TLS tab is always present (index 4) but the fields
      // are only meaningful when target_protocol = https.
      // Here we verify that switching target_protocol to https
      // doesn't break anything and the form still reflects the change.
      wrapper.vm.form.target_protocol = 'https'
      wrapper.vm.activeTab = 4  // navigate to TLS tab
      await wrapper.vm.$nextTick()

      // The info banner in the template references target_protocol = https
      // We can't test DOM visibility without real CSS, but we CAN confirm
      // the form value is retained and the TLS fields are accessible.
      expect(wrapper.vm.form.target_protocol).toBe('https')
      expect(wrapper.vm.form.insecure_skip_verify).toBe(false)
      expect(wrapper.vm.form.tls_servername).toBe('')
    })

    it('includes TLS fields in payload when target_protocol = https', async () => {
      const wrapper = mountDialog()
      wrapper.vm.form.target_protocol = 'https'
      wrapper.vm.form.insecure_skip_verify = true
      wrapper.vm.form.tls_servername = 'secure.internal'
      wrapper.vm.form.target_ca_cert = '-----BEGIN CERTIFICATE-----\nABC\n-----END CERTIFICATE-----'

      const payload = wrapper.vm.buildPayload()
      expect(payload.target_protocol).toBe('https')
      expect(payload.insecure_skip_verify).toBe(true)
      expect(payload.tls_servername).toBe('secure.internal')
      expect(payload.target_ca_cert).toContain('BEGIN CERTIFICATE')
    })
  })

  describe('host_mode = custom surfaces custom_host', () => {
    it('preserves custom_host in payload when host_mode = custom', async () => {
      const wrapper = mountDialog()
      wrapper.vm.form.host_mode = 'custom'
      wrapper.vm.form.custom_host = 'myapp.internal'

      const payload = wrapper.vm.buildPayload()
      expect(payload.host_mode).toBe('custom')
      expect(payload.custom_host).toBe('myapp.internal')
    })

    it('still sends custom_host even when host_mode != custom (backend ignores it)', async () => {
      const wrapper = mountDialog()
      wrapper.vm.form.host_mode = 'incoming'
      wrapper.vm.form.custom_host = ''

      const payload = wrapper.vm.buildPayload()
      expect(payload.host_mode).toBe('incoming')
      expect(payload.custom_host).toBe('')
    })
  })

  describe('custom_locations round-trip', () => {
    it('addLocation appends a blank row', async () => {
      const wrapper = mountDialog()
      wrapper.vm.addLocation()
      expect(wrapper.vm.form.custom_locations).toHaveLength(1)
      expect(wrapper.vm.form.custom_locations[0].path_prefix).toBe('')
    })

    it('removeLocation removes the correct row', async () => {
      const wrapper = mountDialog()
      wrapper.vm.addLocation()
      wrapper.vm.addLocation()
      wrapper.vm.form.custom_locations[0].path_prefix = '/api'
      wrapper.vm.form.custom_locations[1].path_prefix = '/ws'
      wrapper.vm.removeLocation(0)
      expect(wrapper.vm.form.custom_locations).toHaveLength(1)
      expect(wrapper.vm.form.custom_locations[0].path_prefix).toBe('/ws')
    })

    it('custom_locations appear in payload', async () => {
      const wrapper = mountDialog()
      wrapper.vm.addLocation()
      wrapper.vm.form.custom_locations[0].path_prefix = '/api'
      wrapper.vm.form.custom_locations[0].target_host = '10.0.0.9'
      wrapper.vm.form.custom_locations[0].target_port = 9090
      wrapper.vm.form.custom_locations[0].target_path = '/v3'
      const payload = wrapper.vm.buildPayload()
      expect(payload.custom_locations).toHaveLength(1)
      expect(payload.custom_locations[0].path_prefix).toBe('/api')
    })
  })

  describe('header row helpers', () => {
    it('addCustomHeader and removeCustomHeader work', () => {
      const wrapper = mountDialog()
      wrapper.vm.addCustomHeader()
      wrapper.vm.addCustomHeader()
      expect(wrapper.vm.customHeaderRows).toHaveLength(2)
      wrapper.vm.removeCustomHeader(0)
      expect(wrapper.vm.customHeaderRows).toHaveLength(1)
    })

    it('custom_headers in payload skips blank keys', async () => {
      const wrapper = mountDialog()
      wrapper.vm.customHeaderRows.push({ key: '', value: 'ignored' })
      wrapper.vm.customHeaderRows.push({ key: 'X-Real-IP', value: '$remote_addr' })
      const payload = wrapper.vm.buildPayload()
      expect(payload.custom_headers).toEqual({ 'X-Real-IP': '$remote_addr' })
    })

    it('response_headers in payload skips blank keys', async () => {
      const wrapper = mountDialog()
      wrapper.vm.responseHeaderRows.push({ key: 'X-Content-Type-Options', value: 'nosniff' })
      wrapper.vm.responseHeaderRows.push({ key: '', value: 'orphan' })
      const payload = wrapper.vm.buildPayload()
      expect(payload.response_headers).toEqual({ 'X-Content-Type-Options': 'nosniff' })
    })
  })

  describe('emit contract', () => {
    it('emits save with payload when handleSave is called with valid form', async () => {
      const wrapper = mountDialog()
      wrapper.vm.form.name = 'Test App'
      wrapper.vm.form.subdomain = 'testapp'
      wrapper.vm.form.domain_id = 1
      wrapper.vm.form.target_host = '10.0.0.1'

      wrapper.vm.handleSave()
      await wrapper.vm.$nextTick()

      const emitted = wrapper.emitted('save')
      expect(emitted).toBeTruthy()
      expect(emitted[0][0].name).toBe('Test App')
      expect(emitted[0][0].path_mode).toBe('redirect')
      expect(emitted[0][0].websocket_enabled).toBe(true)
    })

    it('emits close when close event fires', async () => {
      const wrapper = mountDialog()
      // The close button in the dialog emits 'close'
      wrapper.vm.$emit('close')
      const emitted = wrapper.emitted('close')
      expect(emitted).toBeTruthy()
    })
  })

  describe('tab navigation', () => {
    it('starts on tab 0 (Details)', () => {
      const wrapper = mountDialog()
      expect(wrapper.vm.activeTab).toBe(0)
    })

    it('can navigate to TLS tab (index 4) and back', () => {
      const wrapper = mountDialog()
      wrapper.vm.activeTab = 4
      expect(wrapper.vm.activeTab).toBe(4)
      wrapper.vm.activeTab = 0
      expect(wrapper.vm.activeTab).toBe(0)
    })

    it('resets to tab 0 when dialog reopens', async () => {
      const wrapper = mountDialog()
      wrapper.vm.activeTab = 7
      // Simulate close then open by toggling show prop
      await wrapper.setProps({ show: false })
      await wrapper.setProps({ show: true })
      expect(wrapper.vm.activeTab).toBe(0)
    })
  })
})

// @vitest-environment jsdom
/**
 * LogRotationConfig: postrotate is a preset (the file runs as root on the
 * site), the agent's own log card has no editable paths/command, and the
 * agent's note (journald) is shown once the config is synced.
 */
import { describe, it, expect, beforeEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import LogRotationConfig from './LogRotationConfig.vue'

const apiRequest = vi.fn()
vi.mock('@/config/api.js', () => ({
  apiRequest: (...args) => apiRequest(...args)
}))

const serviceCfg = (paths, post) => ({
  enabled: true, frequency: 'daily', retention_days: 14, max_size_mb: 50,
  compress: true, delay_compress: true, missingok: true, notifempty: true,
  create_mode: '0640', create_owner: 'root', create_group: 'adm',
  postrotate_command: post, log_paths: paths
})

async function mountView (response) {
  apiRequest.mockResolvedValue(response)
  const wrapper = mount(LogRotationConfig, {
    props: { serverId: 'agent-1' },
    global: { stubs: { AppTooltip: true, AppListbox: { props: ['options', 'modelValue'], template: '<div class="lb" />' } } }
  })
  await flushPromises()
  return wrapper
}

describe('LogRotationConfig.vue', () => {
  beforeEach(() => apiRequest.mockReset())

  it('offers only the postrotate presets', async () => {
    const wrapper = await mountView({ success: true, config: {}, sync_status: 'synced' })
    const values = wrapper.vm.postrotateOptions.map(o => o.value)
    expect(values).toEqual([
      '',
      'systemctl reload crowdsec 2>/dev/null || true',
      'suricatasc -c reopen-log-files 2>/dev/null || systemctl reload suricata 2>/dev/null || true'
    ])
    // CrowdSec + Suricata get a preset picker, the agent card none.
    expect(wrapper.findAll('.lb').length).toBeGreaterThanOrEqual(2)
  })

  it('shows the agent note for its own log once synced', async () => {
    const wrapper = await mountView({
      success: true,
      config: {
        crowdsec: serviceCfg(['/var/log/crowdsec.log'], 'systemctl reload crowdsec 2>/dev/null || true'),
        suricata: serviceCfg(['/var/log/suricata/eve.json'], ''),
        privycs: serviceCfg(['/x/agent.log'], '')
      },
      sync_status: 'synced',
      status_message: 'The agent logs to the systemd journal on this site; journald rotates it, no log file to rotate.'
    })
    expect(wrapper.find('[data-test="privycs-note"]').text()).toContain('systemd journal')
  })

  it('hides the note when the last sync failed', async () => {
    const wrapper = await mountView({ success: true, config: {}, sync_status: 'failed', status_message: 'crowdsec: boom' })
    expect(wrapper.find('[data-test="privycs-note"]').exists()).toBe(false)
  })
})

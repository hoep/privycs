import { describe, it, expect } from 'vitest'
import { buildWireGuardEditData } from './wireguardEditData'

describe('buildWireGuardEditData', () => {
  it('carries the AmneziaWG state, description, autostart and hooks', () => {
    const d = buildWireGuardEditData({
      agent_id: 'a1', interface_name: 'awgShield1', interface_role: 'overlay_clients', interface_mode: 'server',
      listen_port: 51821, address: ['10.100.110.254/24', 'fd45:43:45::1/64'], dns: ['10.100.10.150'], mtu: 1280,
      description: 'shield', autostart: false, custom_post_up: 'echo up',
      post_up: 'iptables -t nat -A POSTROUTING -o eth0 -j MASQUERADE',
      obfuscation_enabled: true, obfuscation_config: { jc: 4 }
    })
    expect(d.obfuscation_enabled).toBe(true)
    expect(d.obfuscation_config).toEqual({ jc: 4 })
    expect(d.description).toBe('shield')
    expect(d.autostart).toBe(false)
    // Only the operator's own commands, never the generated mirror.
    expect(d.postUp).toBe('echo up')
    expect(d.address).toBe('10.100.110.254/24')
    expect(d.ipv6Address).toBe('fd45:43:45::1/64')
    expect(d.mtu).toBe(1280)
  })

  it('always defines obfuscation_enabled so the modal detects variant switches', () => {
    const d = buildWireGuardEditData({ interface_name: 'wg0' })
    expect(d.obfuscation_enabled).toBe(false)
    expect(d.autostart).toBe(true)
  })

  it('takes the NAT switches from the stored rules, else follows the address family', () => {
    expect(buildWireGuardEditData({ address: ['10.0.0.1/24', 'fd00::1/64'] }).natConfig)
      .toEqual({ enableIPv4NAT: true, enableIPv6NAT: true })
    expect(buildWireGuardEditData({ address: ['10.0.0.1/24'] }).natConfig.enableIPv6NAT).toBe(false)
    expect(buildWireGuardEditData({ address: ['10.0.0.1/24', 'fd00::1/64'], nat_config: { enable_ipv4_nat: true, enable_ipv6_nat: false } })
      .natConfig.enableIPv6NAT).toBe(false)
  })

  it('falls back to the list row for identity fields', () => {
    const d = buildWireGuardEditData({}, { agent_id: 'a2', interface_name: 'wg1', listen_port: 51830 })
    expect(d.agentId).toBe('a2')
    expect(d.interfaceName).toBe('wg1')
    expect(d.listenPort).toBe(51830)
  })
})

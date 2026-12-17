import { describe, it, expect } from 'vitest'
import { findPortConflict, isSameInterface } from './interfaceConflicts'

const list = [
  { id: 1, protocol: 'ipsec', interface_name: 'ips-office', agent_id: 'site-a', listen_port: 500 },
  { id: 6, protocol: 'ipsec', interface_name: 'ips-ui', agent_id: 'site-a', listen_port: 500 },
  { id: 6, protocol: 'wireguard', interface_name: 'wg6', agent_id: 'site-a', listen_port: 51820 },
  { id: 9, protocol: 'openvpn', interface_name: 'ovpn9', agent_id: 'site-b', listen_port: 1194 },
]

describe('findPortConflict', () => {
  it('lets IPsec interfaces share port 500', () => {
    expect(findPortConflict(list, { port: 500, agentId: 'site-a', protocol: 'ipsec', id: 6 })).toBeUndefined()
  })

  it('still keeps other protocols off the IPsec port', () => {
    expect(findPortConflict(list, { port: 500, agentId: 'site-a', protocol: 'wireguard', id: 3 })?.interface_name).toBe('ips-office')
  })

  it('does not treat another protocol’s interface with the same id as itself', () => {
    // IPsec interface 6 moving to 51820 collides with WireGuard interface 6.
    expect(findPortConflict(list, { port: 51820, agentId: 'site-a', protocol: 'ipsec', id: 6 })?.interface_name).toBe('wg6')
  })

  it('ignores the interface itself and other sites', () => {
    expect(findPortConflict(list, { port: 51820, agentId: 'site-a', protocol: 'wireguard', id: 6 })).toBeUndefined()
    expect(findPortConflict(list, { port: 1194, agentId: 'site-a', protocol: 'openvpn', id: 2 })).toBeUndefined()
  })
})

describe('isSameInterface', () => {
  it('needs protocol and id to match', () => {
    expect(isSameInterface(list[1], 'ipsec', 6)).toBe(true)
    expect(isSameInterface(list[2], 'ipsec', 6)).toBe(false)
  })
})

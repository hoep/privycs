import { describe, it, expect } from 'vitest'
import { ref } from 'vue'
import { cidrOverlap, useInterfaceValidation } from './useInterfaceValidation'

// ---------------------------------------------------------------------------
// cidrOverlap is the pure heart of the validator: it must answer "do these two
// CIDR ranges share any address" for IPv4, IPv6, bare IPs, and reject mixed
// families / garbage conservatively.
// ---------------------------------------------------------------------------
describe('cidrOverlap (IPv4)', () => {
  it('detects same-subnet overlap regardless of host position', () => {
    expect(cidrOverlap('10.0.0.1/24', '10.0.0.254/24')).toBe(true)
  })

  it('reports no overlap for adjacent but disjoint /24s', () => {
    expect(cidrOverlap('10.0.0.0/24', '10.0.1.0/24')).toBe(false)
  })

  it('detects a /24 contained inside a wider /16', () => {
    expect(cidrOverlap('10.0.0.0/16', '10.0.5.0/24')).toBe(true)
  })

  it('treats a bare IPv4 as a /32 host', () => {
    expect(cidrOverlap('10.0.0.5', '10.0.0.0/24')).toBe(true)
    expect(cidrOverlap('10.0.1.5', '10.0.0.0/24')).toBe(false)
  })

  it('trims surrounding whitespace', () => {
    expect(cidrOverlap('  10.0.0.1/24 ', ' 10.0.0.2/24 ')).toBe(true)
  })
})

describe('cidrOverlap (IPv6)', () => {
  it('detects overlap of compressed-notation prefixes', () => {
    expect(cidrOverlap('fd00::1/64', 'fd00::abcd/64')).toBe(true)
  })

  it('reports no overlap between distinct /64 prefixes', () => {
    expect(cidrOverlap('fd00:1::/64', 'fd00:2::/64')).toBe(false)
  })
})

describe('cidrOverlap (edge cases)', () => {
  it('never overlaps across mixed families', () => {
    expect(cidrOverlap('10.0.0.0/24', 'fd00::/64')).toBe(false)
  })

  it('returns false (conservative) for empty or malformed input', () => {
    expect(cidrOverlap('', '10.0.0.0/24')).toBe(false)
    expect(cidrOverlap(null, '10.0.0.0/24')).toBe(false)
    expect(cidrOverlap('not-an-ip', '10.0.0.0/24')).toBe(false)
    expect(cidrOverlap('10.0.0.0/99', '10.0.0.0/24')).toBe(false)
  })
})

// ---------------------------------------------------------------------------
// Name validation.
// ---------------------------------------------------------------------------
describe('useInterfaceValidation.validateInterfaceName', () => {
  it('requires a non-empty name', () => {
    const { validateInterfaceName } = useInterfaceValidation()
    expect(validateInterfaceName('')).toBe('Interface name is required')
    expect(validateInterfaceName('   ')).toBe('Interface name is required')
  })

  it('rejects illegal characters', () => {
    const { validateInterfaceName } = useInterfaceValidation()
    expect(validateInterfaceName('wg 0')).toMatch(/alphanumeric/)
    expect(validateInterfaceName('wg.0')).toMatch(/alphanumeric/)
  })

  it('rejects names longer than the 15-char Linux limit', () => {
    const { validateInterfaceName } = useInterfaceValidation()
    expect(validateInterfaceName('a'.repeat(16))).toMatch(/15 characters/)
  })

  it('accepts a clean, unique name', () => {
    const { validateInterfaceName } = useInterfaceValidation()
    expect(validateInterfaceName('wg0')).toBe('')
    expect(validateInterfaceName('wg-vpn_1')).toBe('')
  })

  it('flags a duplicate name on the same agent but allows the original when editing', () => {
    const existing = ref([{ interface_name: 'wg0', agent_id: 'a1' }])
    const { validateInterfaceName } = useInterfaceValidation(existing, 'a1')
    expect(validateInterfaceName('wg0')).toMatch(/already in use/)
    // Original name unchanged during edit is allowed
    expect(validateInterfaceName('wg0', 'wg0')).toBe('')
  })

  it('scopes name uniqueness per-agent (same name on another agent is fine)', () => {
    const existing = ref([{ interface_name: 'wg0', agent_id: 'a1' }])
    const { validateInterfaceName } = useInterfaceValidation(existing, 'a2')
    expect(validateInterfaceName('wg0')).toBe('')
  })
})

// ---------------------------------------------------------------------------
// Listen-port validation.
// ---------------------------------------------------------------------------
describe('useInterfaceValidation.validateListenPort', () => {
  it('allows 0 (client mode) and empty input', () => {
    const { validateListenPort } = useInterfaceValidation()
    expect(validateListenPort(0)).toBe('')
    expect(validateListenPort(null)).toBe('')
    expect(validateListenPort('')).toBe('')
  })

  it('rejects out-of-range ports', () => {
    const { validateListenPort } = useInterfaceValidation()
    expect(validateListenPort(70000)).toMatch(/between 1 and 65535/)
    expect(validateListenPort(-1)).toMatch(/between 1 and 65535/)
  })

  it('warns about privileged ports below 1024', () => {
    const { validateListenPort } = useInterfaceValidation()
    expect(validateListenPort(80)).toMatch(/root privileges/)
  })

  it('detects a port conflict on the same agent and suggests an alternative', () => {
    const existing = ref([
      { interface_name: 'wg0', listen_port: 51820, agent_id: 'a1' }
    ])
    const { validateListenPort } = useInterfaceValidation(existing, 'a1')
    const msg = validateListenPort(51820, null, 'wg9', 'a1')
    expect(msg).toMatch(/already in use/)
    expect(msg).toMatch(/Suggested: 51821/)
  })

  it('does not conflict against the interface being edited', () => {
    const existing = ref([
      { interface_name: 'wg0', listen_port: 51820, agent_id: 'a1' }
    ])
    const { validateListenPort } = useInterfaceValidation(existing, 'a1')
    expect(validateListenPort(51820, null, 'wg0', 'a1')).toBe('')
  })
})

// ---------------------------------------------------------------------------
// Address validation.
// ---------------------------------------------------------------------------
describe('useInterfaceValidation.validateIPv4Address', () => {
  it('requires an address', () => {
    const { validateIPv4Address } = useInterfaceValidation()
    expect(validateIPv4Address('')).toMatch(/required/)
  })

  it('rejects a non-CIDR or malformed address', () => {
    const { validateIPv4Address } = useInterfaceValidation()
    expect(validateIPv4Address('10.8.0.1')).toMatch(/CIDR/)
    expect(validateIPv4Address('999.0.0.1/24')).toMatch(/CIDR/)
  })

  it('rejects the network and broadcast addresses of a subnet', () => {
    const { validateIPv4Address } = useInterfaceValidation()
    expect(validateIPv4Address('10.8.0.0/24')).toMatch(/network address/)
    expect(validateIPv4Address('10.8.0.255/24')).toMatch(/broadcast/)
  })

  it('accepts a valid host address', () => {
    const { validateIPv4Address } = useInterfaceValidation()
    expect(validateIPv4Address('10.8.0.1/24')).toBe('')
  })

  it('flags an overlap against an existing interface address on the same agent', () => {
    const existing = ref([
      { address: ['10.8.0.1/24'], agent_id: 'a1' }
    ])
    const { validateIPv4Address } = useInterfaceValidation(existing, 'a1')
    expect(validateIPv4Address('10.8.0.5/24')).toMatch(/overlaps/)
  })

  it('also checks OpenVPN server_network and IPSec virtual_ip_pool fields', () => {
    const existing = ref([
      { server_network: '10.9.0.0/24', agent_id: 'a1' }
    ])
    const { validateIPv4Address } = useInterfaceValidation(existing, 'a1')
    expect(validateIPv4Address('10.9.0.10/24')).toMatch(/overlaps/)
  })
})

describe('useInterfaceValidation.validateIPv6Address', () => {
  it('treats IPv6 as optional', () => {
    const { validateIPv6Address } = useInterfaceValidation()
    expect(validateIPv6Address('')).toBe('')
  })

  it('rejects malformed IPv6 CIDR and accepts a valid one', () => {
    const { validateIPv6Address } = useInterfaceValidation()
    expect(validateIPv6Address('fd00::1')).toMatch(/Invalid IPv6/)
    expect(validateIPv6Address('fd00::1/64')).toBe('')
  })
})

// ---------------------------------------------------------------------------
// DNS + MTU validation.
// ---------------------------------------------------------------------------
describe('useInterfaceValidation.validateDNS', () => {
  it('treats DNS as optional', () => {
    const { validateDNS } = useInterfaceValidation()
    expect(validateDNS('')).toBe('')
  })

  it('accepts a comma-separated list of IPv4 and IPv6 servers', () => {
    const { validateDNS } = useInterfaceValidation()
    expect(validateDNS('1.1.1.1, 8.8.8.8')).toBe('')
    expect(validateDNS('fd00::1')).toBe('')
  })

  it('rejects a malformed server entry', () => {
    const { validateDNS } = useInterfaceValidation()
    expect(validateDNS('1.1.1.1, not-an-ip')).toMatch(/Invalid DNS server/)
  })
})

describe('useInterfaceValidation.validateMTU', () => {
  it('treats MTU as optional', () => {
    const { validateMTU } = useInterfaceValidation()
    expect(validateMTU('')).toBe('')
    expect(validateMTU(null)).toBe('')
  })

  it('rejects values outside the hard 1280-9000 range', () => {
    const { validateMTU } = useInterfaceValidation()
    expect(validateMTU(1000)).toMatch(/between 1280 and 9000/)
    expect(validateMTU(10000)).toMatch(/between 1280 and 9000/)
  })

  it('accepts the Shield MTUs below 1420 (no false error)', () => {
    const { validateMTU } = useInterfaceValidation()
    expect(validateMTU(1280)).toBe('')
    expect(validateMTU(1320)).toBe('')
  })

  it('accepts a value in the recommended window', () => {
    const { validateMTU } = useInterfaceValidation()
    expect(validateMTU(1420)).toBe('')
    expect(validateMTU(1500)).toBe('')
  })
})

// ---------------------------------------------------------------------------
// Suggesters + aggregate validation.
// ---------------------------------------------------------------------------
describe('useInterfaceValidation suggesters', () => {
  it('suggests the first free port from 51820 on the given agent', () => {
    const existing = ref([
      { listen_port: 51820, agent_id: 'a1' },
      { listen_port: 51821, agent_id: 'a1' }
    ])
    const { suggestAvailablePort } = useInterfaceValidation(existing, 'a1')
    expect(suggestAvailablePort('a1')).toBe(51822)
  })

  it('suggests the first free wgN interface name', () => {
    const existing = ref([
      { interface_name: 'wg0', agent_id: 'a1' },
      { interface_name: 'wg1', agent_id: 'a1' }
    ])
    const { suggestAvailableInterfaceName } = useInterfaceValidation(existing, 'a1')
    expect(suggestAvailableInterfaceName()).toBe('wg2')
  })
})

describe('useInterfaceValidation.validateAll', () => {
  it('returns true and leaves errors empty for a valid form', () => {
    const { validateAll, errors } = useInterfaceValidation()
    const ok = validateAll({
      interfaceName: 'wg0',
      listenPort: 51820,
      address: '10.8.0.1/24',
      dns: '1.1.1.1',
      agentId: 'a1'
    })
    expect(ok).toBe(true)
    expect(errors.value.interfaceName).toBe('')
    expect(errors.value.address).toBe('')
  })

  it('returns false and populates errors for an invalid form', () => {
    const { validateAll, errors } = useInterfaceValidation()
    const ok = validateAll({
      interfaceName: '',
      listenPort: 70000,
      address: 'bad',
      dns: 'nope'
    })
    expect(ok).toBe(false)
    expect(errors.value.interfaceName).not.toBe('')
    expect(errors.value.listenPort).not.toBe('')
  })

  it('clearErrors resets every field to empty', () => {
    const { validateAll, clearErrors, errors } = useInterfaceValidation()
    validateAll({ interfaceName: '', listenPort: 70000, address: 'bad', dns: 'nope' })
    clearErrors()
    expect(Object.values(errors.value).every((e) => e === '')).toBe(true)
  })
})

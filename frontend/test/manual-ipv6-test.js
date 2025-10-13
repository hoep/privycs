/**
 * Manual IPv6 Validation Test
 * Tests the comprehensive IPv6 regex pattern directly
 */

// Comprehensive IPv6 pattern from whitelistApi.js
const ipv6Pattern = /^(([0-9a-fA-F]{1,4}:){7}[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,7}:|([0-9a-fA-F]{1,4}:){1,6}:[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,5}(:[0-9a-fA-F]{1,4}){1,2}|([0-9a-fA-F]{1,4}:){1,4}(:[0-9a-fA-F]{1,4}){1,3}|([0-9a-fA-F]{1,4}:){1,3}(:[0-9a-fA-F]{1,4}){1,4}|([0-9a-fA-F]{1,4}:){1,2}(:[0-9a-fA-F]{1,4}){1,5}|[0-9a-fA-F]{1,4}:((:[0-9a-fA-F]{1,4}){1,6})|:((:[0-9a-fA-F]{1,4}){1,7}|:)|fe80:(:[0-9a-fA-F]{0,4}){0,4}%[0-9a-zA-Z]{1,}|::(ffff(:0{1,4}){0,1}:){0,1}((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])|([0-9a-fA-F]{1,4}:){1,4}:((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9]))$/

const testCases = [
  // Valid IPv6 formats
  { ip: '2001:db8::1', expected: true, description: 'Compressed notation' },
  { ip: 'fe80::1', expected: true, description: 'Link-local' },
  { ip: '::1', expected: true, description: 'Loopback' },
  { ip: '::', expected: true, description: 'All zeros' },
  { ip: '::ffff:192.0.2.1', expected: true, description: 'IPv4-mapped IPv6' },
  { ip: '2001:db8::8a2e:370:7334', expected: true, description: 'Compressed middle' },
  { ip: '2001:0db8:0000:0000:0000:0000:0000:0001', expected: true, description: 'Full notation' },
  { ip: '2001:db8:0:0:0:0:0:1', expected: true, description: 'Full without leading zeros' },
  { ip: '::ffff:192.168.1.1', expected: true, description: 'Mixed notation' },
  { ip: 'ff02::1', expected: true, description: 'Multicast' },
  { ip: 'fc00::1', expected: true, description: 'Unique local' },

  // Invalid IPv6 formats
  { ip: '2001:0db8:0000:0000:0000:0000:0000:0001:ffff', expected: false, description: 'Too many groups' },
  { ip: '2001:xyz::1', expected: false, description: 'Invalid hex' },
  { ip: '2001::db8::1', expected: false, description: 'Too many compressions' },
  { ip: 'not-an-ip', expected: false, description: 'Not an IP' }
]

console.log('Testing IPv6 Pattern Validation\n' + '='.repeat(50))

let passed = 0
let failed = 0

testCases.forEach(({ ip, expected, description }) => {
  const result = ipv6Pattern.test(ip)
  const status = result === expected ? '✓ PASS' : '✗ FAIL'

  if (result === expected) {
    passed++
  } else {
    failed++
  }

  console.log(`${status} | ${description}`)
  console.log(`        Input: ${ip}`)
  console.log(`        Expected: ${expected}, Got: ${result}`)
  console.log('')
})

console.log('='.repeat(50))
console.log(`Summary: ${passed} passed, ${failed} failed`)
console.log('='.repeat(50))

process.exit(failed > 0 ? 1 : 0)

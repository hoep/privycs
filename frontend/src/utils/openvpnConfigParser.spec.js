import { describe, it, expect } from 'vitest'
import {
  parseOpenVPNConfig,
  detectProvider,
  extractGeoFromHostname,
  generateExitName,
  detectAuthType,
  validateConfig,
  extractProviderData,
  extractExitData,
  analyzeOpenVPNConfig,
  PROVIDER_AUTH_HINTS
} from './openvpnConfigParser'

const MULLVAD_CONF = `
client
dev tun
proto udp
remote at-vie-ovpn-002.relays.mullvad.net 1194
resolv-retry infinite
nobind
remote-cert-tls server
cipher AES-256-GCM
auth SHA512
verb 3
<ca>
-----BEGIN CERTIFICATE-----
MIIBfakeCA
-----END CERTIFICATE-----
</ca>
<tls-crypt>
-----BEGIN OpenVPN tls-crypt key-----
tlscryptkey
-----END OpenVPN tls-crypt key-----
</tls-crypt>
auth-user-pass
`

describe('openvpnConfigParser', () => {
  describe('parseOpenVPNConfig', () => {
    it('parses core connection options and inline blocks', () => {
      const cfg = parseOpenVPNConfig(MULLVAD_CONF)
      expect(cfg.deviceType).toBe('tun')
      expect(cfg.protocol).toBe('udp')
      expect(cfg.remotes).toHaveLength(1)
      expect(cfg.remotes[0]).toEqual({ host: 'at-vie-ovpn-002.relays.mullvad.net', port: 1194, proto: 'udp' })
      expect(cfg.cipher).toBe('AES-256-GCM')
      expect(cfg.auth).toBe('SHA512')
      expect(cfg.remoteCertTls).toBe('server')
      expect(cfg.nobind).toBe(true)
      expect(cfg.ca.inline).toContain('MIIBfakeCA')
      expect(cfg.tlsCrypt.inline).toContain('tlscryptkey')
      // auth-user-pass with no cert -> userpass
      expect(cfg.authType).toBe('userpass')
    })

    it('takes port/protocol from the first remote', () => {
      const cfg = parseOpenVPNConfig('remote host.example.com 443 tcp\n')
      expect(cfg.port).toBe(443)
      expect(cfg.protocol).toBe('tcp')
      expect(cfg.remotes[0].proto).toBe('tcp')
    })

    it('parses verify-x509-name with explicit type', () => {
      const cfg = parseOpenVPNConfig('verify-x509-name stealth.example.com name-prefix\n')
      expect(cfg.verifyX509Name).toBe('stealth.example.com')
      expect(cfg.verifyX509NameType).toBe('name-prefix')
    })

    it('defaults verify-x509-name type to name', () => {
      const cfg = parseOpenVPNConfig('verify-x509-name server\n')
      expect(cfg.verifyX509NameType).toBe('name')
    })

    it('parses tls-auth file with direction and key-direction', () => {
      const cfg1 = parseOpenVPNConfig('tls-auth ta.key 1\n')
      expect(cfg1.tlsAuth.file).toBe('ta.key')
      expect(cfg1.tlsAuth.direction).toBe(1)

      const cfg2 = parseOpenVPNConfig('key-direction 0\n')
      expect(cfg2.tlsAuth.direction).toBe(0)
    })

    it('sets boolean flags', () => {
      const cfg = parseOpenVPNConfig('persist-key\npersist-tun\nremote-random\nblock-outside-dns\n')
      expect(cfg.persistKey).toBe(true)
      expect(cfg.persistTun).toBe(true)
      expect(cfg.remoteRandom).toBe(true)
      expect(cfg.blockOutsideDns).toBe(true)
    })

    it('skips comments and semicolon comments', () => {
      const cfg = parseOpenVPNConfig('# hash comment\n; semicolon comment\nproto tcp\n')
      expect(cfg.protocol).toBe('tcp')
    })

    it('collects unknown options into extraOptions', () => {
      const cfg = parseOpenVPNConfig('fast-io\nmssfix 1400\n')
      expect(cfg.extraOptions).toContain('fast-io')
      expect(cfg.extraOptions).toContain('mssfix 1400')
    })

    it('sets certificate_userpass when cert precedes auth-user-pass', () => {
      const cfg = parseOpenVPNConfig('cert client.crt\nauth-user-pass creds.txt\n')
      expect(cfg.authType).toBe('certificate_userpass')
      expect(cfg.authUserPassFile).toBe('creds.txt')
    })
  })

  describe('detectProvider', () => {
    it('detects Mullvad from hostname', () => {
      const p = detectProvider('at-vie.relays.mullvad.net')
      expect(p.type).toBe('mullvad')
      expect(p.name).toBe('Mullvad')
      expect(p.detectedFrom).toBe('hostname')
    })

    it('detects from verify-x509-name (stealth domain)', () => {
      const p = detectProvider('stealth.cloudfront.net', 'something.windscribe.com')
      expect(p.type).toBe('windscribe')
      expect(p.detectedFrom).toBe('verify-x509-name')
    })

    it('falls back to custom for unknown hosts', () => {
      expect(detectProvider('vpn.mycorp.example')).toEqual({ type: 'custom', name: 'Custom Provider' })
    })

    it('returns custom when nothing supplied', () => {
      expect(detectProvider(null, null)).toEqual({ type: 'custom', name: 'Custom Provider' })
    })
  })

  describe('extractGeoFromHostname', () => {
    it('extracts country and city', () => {
      const geo = extractGeoFromHostname('at-vie-ovpn-002.relays.mullvad.net')
      expect(geo.countryCode).toBe('AT')
      expect(geo.countryName).toBe('Austria')
      expect(geo.city).toBe('Vienna')
    })

    it('maps uk- alias to GB', () => {
      expect(extractGeoFromHostname('uk-lon-001.example.com').countryCode).toBe('GB')
    })

    it('returns nulls for empty hostname', () => {
      expect(extractGeoFromHostname('')).toEqual({ countryCode: null, countryName: null, city: null })
    })

    it('returns nulls when no patterns match', () => {
      expect(extractGeoFromHostname('serverxyz.example.org')).toEqual({
        countryCode: null,
        countryName: null,
        city: null
      })
    })
  })

  describe('generateExitName', () => {
    it('strips ovpn markers and lowercases', () => {
      // The -ovpn- substitution is case-sensitive and runs before toLowerCase,
      // so it only strips already-lowercase markers.
      expect(generateExitName('at-vie-ovpn-002.relays.mullvad.net')).toBe('at-vie-002')
      expect(generateExitName('US-NYC.example.com')).toBe('us-nyc')
    })

    it('returns unknown for empty input', () => {
      expect(generateExitName('')).toBe('unknown')
    })
  })

  describe('detectAuthType', () => {
    it('returns certificate when only cert present', () => {
      const cfg = parseOpenVPNConfig('cert c.crt\n')
      expect(detectAuthType(cfg)).toBe('certificate')
    })

    it('returns userpass when only auth-user-pass', () => {
      const cfg = parseOpenVPNConfig('auth-user-pass\n')
      expect(detectAuthType(cfg)).toBe('userpass')
    })

    it('returns certificate_userpass when both', () => {
      const cfg = parseOpenVPNConfig('cert c.crt\nauth-user-pass\n')
      expect(detectAuthType(cfg)).toBe('certificate_userpass')
    })

    it('defaults to certificate when neither', () => {
      const cfg = parseOpenVPNConfig('proto udp\n')
      expect(detectAuthType(cfg)).toBe('certificate')
    })
  })

  describe('validateConfig', () => {
    it('valid for a complete inline config', () => {
      const cfg = parseOpenVPNConfig(MULLVAD_CONF)
      const v = validateConfig(cfg)
      expect(v.valid).toBe(true)
      expect(v.errors).toEqual([])
    })

    it('errors when no remote and no CA', () => {
      const v = validateConfig(parseOpenVPNConfig('proto udp\n'))
      expect(v.valid).toBe(false)
      expect(v.errors).toContain('No remote server specified')
      expect(v.errors.some(e => e.includes('CA certificate'))).toBe(true)
    })

    it('warns and flags external files', () => {
      const cfg = parseOpenVPNConfig('remote h 1194\nca ca.crt\nauth-user-pass creds.txt\n')
      const v = validateConfig(cfg)
      expect(v.hasExternalFiles).toBe(true)
      expect(v.warnings.some(w => w.includes('External CA file'))).toBe(true)
      expect(v.warnings.some(w => w.includes('External auth file'))).toBe(true)
    })

    it('warns about weak cipher', () => {
      const cfg = parseOpenVPNConfig('remote h 1194\n<ca>\nX\n</ca>\ncipher BF-CBC\n')
      const v = validateConfig(cfg)
      expect(v.warnings.some(w => w.includes('may not be optimal'))).toBe(true)
    })
  })

  describe('extractProviderData', () => {
    it('builds provider data from the parsed config', () => {
      const cfg = parseOpenVPNConfig(MULLVAD_CONF)
      const data = extractProviderData(cfg)
      expect(data.provider_type).toBe('mullvad')
      expect(data.name).toBe('Mullvad')
      expect(data.ca_certificate).toContain('MIIBfakeCA')
      expect(data.tls_crypt_key).toContain('tlscryptkey')
      expect(data.default_cipher).toBe('AES-256-GCM')
      expect(data.use_dco).toBe(true)
      expect(data.enabled).toBe(true)
    })

    it('applies overrides', () => {
      const cfg = parseOpenVPNConfig(MULLVAD_CONF)
      const data = extractProviderData(cfg, { name: 'My VPN', description: 'desc' })
      expect(data.name).toBe('My VPN')
      expect(data.description).toBe('desc')
    })

    it('defaults cipher/auth when absent', () => {
      const cfg = parseOpenVPNConfig('remote h 1194\n')
      const data = extractProviderData(cfg)
      expect(data.default_cipher).toBe('AES-256-GCM')
      expect(data.default_auth).toBe('SHA512')
    })
  })

  describe('extractExitData', () => {
    it('produces one exit per remote with geo', () => {
      const cfg = parseOpenVPNConfig(MULLVAD_CONF)
      const exits = extractExitData(cfg, 7)
      expect(exits).toHaveLength(1)
      expect(exits[0].provider_id).toBe(7)
      expect(exits[0].server_hostname).toBe('at-vie-ovpn-002.relays.mullvad.net')
      expect(exits[0].country_code).toBe('AT')
      expect(exits[0].city).toBe('Vienna')
      expect(exits[0].weight).toBe(100)
      expect(exits[0].autostart).toBe(false)
    })

    it('applies overrides including autostart', () => {
      const cfg = parseOpenVPNConfig(MULLVAD_CONF)
      const exits = extractExitData(cfg, 1, { exitName: 'custom', autostart: true, city: 'Graz' })
      expect(exits[0].exit_name).toBe('custom')
      expect(exits[0].autostart).toBe(true)
      expect(exits[0].city).toBe('Graz')
    })
  })

  describe('analyzeOpenVPNConfig', () => {
    it('returns config, validation, provider, geo and summary', () => {
      const a = analyzeOpenVPNConfig(MULLVAD_CONF)
      expect(a.provider.type).toBe('mullvad')
      expect(a.geo.countryCode).toBe('AT')
      expect(a.validation.valid).toBe(true)
      expect(a.summary.serverCount).toBe(1)
      expect(a.summary.protocol).toBe('udp')
      expect(a.summary.hasInlineCA).toBe(true)
      expect(a.summary.hasInlineTlsCrypt).toBe(true)
      // no verify-x509-name present -> the expression short-circuits to null
      expect(a.summary.usesStealthDomain).toBeFalsy()
    })

    it('flags stealth domain when verify-x509-name differs from host', () => {
      const conf = 'remote edge.cloudfront.net 443\nverify-x509-name real.windscribe.com\n<ca>\nX\n</ca>\n'
      const a = analyzeOpenVPNConfig(conf)
      expect(a.summary.usesStealthDomain).toBe(true)
      expect(a.provider.type).toBe('windscribe')
    })
  })

  describe('PROVIDER_AUTH_HINTS', () => {
    it('exposes per-provider auth hints', () => {
      expect(PROVIDER_AUTH_HINTS.mullvad.name).toBe('Mullvad')
      expect(PROVIDER_AUTH_HINTS.custom.usernameLabel).toBe('Username')
    })
  })
})

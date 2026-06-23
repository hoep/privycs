// OpenVPN version parsing helpers.
//
// The agent vpn-software/status endpoint returns a `version` string such as
// "OpenVPN 2.7_rc3 x86_64-pc-linux-gnu [SSL (OpenSSL)] ...". tls-crypt-v2
// requires OpenVPN >= 2.5, so the create/edit forms use these helpers to
// decide whether the tls-crypt-v2 TLS-Protection option may be offered.

/**
 * Parse the OpenVPN version token from a version string.
 * Reads the token immediately after "OpenVPN " and takes the leading digits
 * of the first two dotted parts (e.g. "2.7_rc3" -> {major:2, minor:7},
 * "2.4.7" -> {major:2, minor:4}).
 * @param {string} versionString
 * @returns {{major:number, minor:number}|null}
 */
export function parseOpenVPNVersion(versionString) {
  if (!versionString || typeof versionString !== 'string') return null

  const match = versionString.match(/OpenVPN\s+(\d[^\s]*)/i)
  if (!match) return null

  const token = match[1]
  const parts = token.split('.')

  const major = parseInt((parts[0] || '').match(/^\d+/)?.[0] ?? '', 10)
  if (Number.isNaN(major)) return null

  const minorMatch = (parts[1] || '').match(/^\d+/)
  const minor = minorMatch ? parseInt(minorMatch[0], 10) : 0

  return { major, minor }
}

/**
 * Whether the given OpenVPN version supports tls-crypt-v2 (>= 2.5).
 * Defaults to TRUE when the string is empty or unparseable — the UI must not
 * false-block; the agent-side backstop catches a genuinely old agent. The UI
 * only hides the option when we POSITIVELY know the version is below 2.5.
 * @param {string} versionString
 * @returns {boolean}
 */
export function supportsTLSCryptV2(versionString) {
  const parsed = parseOpenVPNVersion(versionString)
  if (!parsed) return true
  return parsed.major > 2 || (parsed.major === 2 && parsed.minor >= 5)
}

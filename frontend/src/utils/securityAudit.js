// Scores the security of the sites from what they and the database report.

const names = (sites) => sites.map(site => site.id).join(', ')
const clamp = (score) => Math.max(0, Math.min(100, Math.round(score)))

/** Whether both engines run on the site. */
export const isProtected = (site) => site.crowdsec === true && site.suricata === true

/**
 * @param {Object} input
 * @param {{id: string, crowdsec: ?boolean, suricata: ?boolean}[]} input.sites whether the
 *   engines run, null when that could not be determined
 * @param {{total: number, critical: number, high: number}} input.alerts of the last 7 days
 * @param {{total: number, by_origin: Object}} input.bans in force
 * @param {number} input.attackers addresses that raised alerts in the last 7 days
 * @param {number} input.banned how many of them were banned
 */
export function scoreSecurity ({ sites, alerts, bans, attackers, banned }) {
  const findings = []
  const result = { checksPerformed: 0, passed: 0, warnings: 0, failed: 0 }
  const check = (outcome, finding) => {
    result.checksPerformed++
    result[outcome]++
    if (finding) findings.push(finding)
  }

  const coverage = attackers > 0 ? Math.round((banned / attackers) * 100) : 100
  const suricataSites = sites.filter(site => site.suricata === true)
  const suricataBans = bans.by_origin?.suricata || 0
  const crowdsecBans = (bans.by_origin?.crowdsec || 0) + (bans.by_origin?.capi || 0)

  // Detection: sites with a running engine (30), alerts (20), attackers banned (50)
  let detection = sites.length ? 30 * suricataSites.length / sites.length : 0
  const withoutDetection = sites.filter(site => site.suricata === false)
  if (withoutDetection.length || !sites.length) {
    check('failed', {
      type: 'error',
      title: 'Suricata Not Running',
      description: withoutDetection.length ? `No intrusion detection on: ${names(withoutDetection)}` : 'No site is monitored',
      priority: 'critical'
    })
  } else {
    check('passed')
  }
  if (alerts.total > 0) {
    detection += 20
    check('passed')
  } else {
    check('warnings', {
      type: 'info',
      title: 'No Alerts Detected',
      description: 'No alerts in 7 days - either no threats or Suricata does not see the traffic',
      priority: 'low'
    })
  }
  detection += coverage * 0.5
  const lowCoverage = coverage < 50 && attackers > 10
  if (lowCoverage) {
    check('warnings', {
      type: 'warning',
      title: 'Low Ban Coverage',
      description: `Only ${coverage}% of the attacking addresses were banned - consider stricter auto-ban rules`,
      priority: 'medium'
    })
  } else {
    check('passed')
  }
  if (alerts.critical > 0) {
    findings.push({
      type: 'error',
      title: 'Critical Alerts Require Attention',
      description: `${alerts.critical.toLocaleString()} critical severity alerts in 7 days - review and respond`,
      priority: 'critical'
    })
  }
  if (alerts.high > 100) {
    findings.push({
      type: 'warning',
      title: 'High Volume of Threats',
      description: `${alerts.high.toLocaleString()} high severity alerts - consider additional protection`,
      priority: 'high'
    })
  }

  // Prevention
  let prevention = 100
  if (alerts.total > 0 && suricataBans === 0) {
    prevention -= 25
    check('failed', {
      type: 'error',
      title: 'Suricata Auto-Ban Not Active',
      description: 'Alerts detected but no automatic bans from Suricata - check the auto-ban settings',
      priority: 'high'
    })
  } else {
    check('passed')
  }
  if (lowCoverage) prevention -= 20

  // Correlation: both engines contribute
  let correlation = 100
  if (!crowdsecBans && !suricataBans) {
    correlation -= 30
    check('failed', {
      type: 'error',
      title: 'No Security Decisions Active',
      description: 'Neither CrowdSec nor Suricata have active bans - check service status',
      priority: 'critical'
    })
  } else if (!crowdsecBans || !suricataBans) {
    const missing = crowdsecBans ? 'Suricata' : 'CrowdSec'
    correlation -= 15
    check('warnings', {
      type: 'warning',
      title: `${missing} Not Contributing`,
      description: `No active bans from ${missing} - verify the service is running`,
      priority: 'medium'
    })
  } else {
    check('passed')
  }

  // System health: sites on which both engines run
  const protectedSites = sites.filter(isProtected)
  const systemHealth = sites.length ? 100 * protectedSites.length / sites.length : 0
  const withoutCrowdSec = sites.filter(site => site.crowdsec === false)
  if (withoutCrowdSec.length) {
    check('failed', {
      type: 'error',
      title: 'CrowdSec Not Running',
      description: `Attackers are not banned on: ${names(withoutCrowdSec)}`,
      priority: 'critical'
    })
  } else {
    check('passed')
  }
  const unknown = sites.filter(site => site.crowdsec === null || site.suricata === null)
  if (unknown.length) {
    check('warnings', {
      type: 'warning',
      title: 'Status Unknown',
      description: `The state of the services could not be determined for: ${names(unknown)}`,
      priority: 'high'
    })
  }

  const categories = {
    detection: clamp(detection),
    prevention: clamp(prevention),
    correlation: clamp(correlation),
    systemHealth: clamp(systemHealth)
  }
  const order = { critical: 0, high: 1, medium: 2, low: 3 }
  findings.sort((a, b) => order[a.priority] - order[b.priority])

  return {
    ...result,
    overallScore: Math.round(categories.detection * 0.3 + categories.prevention * 0.3 +
      categories.correlation * 0.2 + categories.systemHealth * 0.2),
    categories,
    findings,
    detectionDetails: {
      sites: sites.length,
      sitesRunning: suricataSites.length,
      alertsDetected: alerts.total,
      criticalAlerts: alerts.critical,
      uniqueAttackers: attackers,
      bannedAttackers: banned,
      responseRate: coverage
    },
    summary: {
      suricataAlerts: alerts.total,
      suricataCritical: alerts.critical,
      suricataHigh: alerts.high,
      activeBans: bans.total,
      autoBans: suricataBans,
      banCoverage: coverage,
      unbannedAttackers: attackers - banned,
      agentsProtected: protectedSites.length
    }
  }
}

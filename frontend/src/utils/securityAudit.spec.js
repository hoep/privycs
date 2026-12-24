import { describe, expect, it } from 'vitest'
import { scoreSecurity } from './securityAudit'

const good = {
  sites: [{ id: 'a', crowdsec: true, suricata: true }, { id: 'b', crowdsec: true, suricata: true }],
  alerts: { total: 50, critical: 0, high: 5 },
  bans: { total: 30, by_origin: { suricata: 10, capi: 20 } },
  attackers: 20,
  banned: 20
}
const titles = (result) => result.findings.map(f => f.title)

describe('scoreSecurity', () => {
  it('gives 100 when everything runs', () => {
    expect(scoreSecurity(good)).toMatchObject({ overallScore: 100, findings: [], failed: 0, warnings: 0 })
  })

  it('counts every site, not only the first one that runs', () => {
    const result = scoreSecurity({ ...good, sites: [good.sites[0], { id: 'b', crowdsec: false, suricata: false }] })
    expect(result.categories.systemHealth).toBe(50)
    expect(result.categories.detection).toBe(85)
    expect(titles(result)).toEqual(expect.arrayContaining(['Suricata Not Running', 'CrowdSec Not Running']))
    expect(result.findings[0].description).toContain('b')
  })

  it('says that a state is unknown instead of calling it stopped', () => {
    const result = scoreSecurity({ ...good, sites: [good.sites[0], { id: 'b', crowdsec: null, suricata: null }] })
    expect(titles(result)).toEqual(['Status Unknown'])
  })

  it('reports missing bans and critical alerts first', () => {
    const result = scoreSecurity({ ...good, alerts: { total: 500, critical: 3, high: 200 }, bans: { total: 0, by_origin: {} }, banned: 2 })
    expect(result.findings[0].priority).toBe('critical')
    expect(titles(result)).toEqual(expect.arrayContaining(['Critical Alerts Require Attention', 'Low Ban Coverage', 'No Security Decisions Active']))
    expect(result.summary).toMatchObject({ banCoverage: 10, unbannedAttackers: 18 })
  })
})

import { describe, expect, it } from 'vitest'
import { firewallLive } from './liveData'

describe('firewallLive', () => {
  it('keeps a valid live response unchanged', () => {
    const at = '2026-12-17T04:00:00Z'
    expect(firewallLive({ firewall: 'FGT-100F', at, interfaces: [{ name: 'wan1', up: true, speedMbps: 1000, rxBps: 12 }], tunnels: [], vpnUsers: [], cpu: 12, memory: 34, sessions: 56, problems: [] })).toMatchObject({
      firewall: 'FGT-100F', at, interfaces: [{ name: 'wan1', up: true, speedMbps: 1000, rxBps: 12 }], cpu: 12, memory: 34, sessions: 56,
    })
  })

  it('turns malformed nested values into render-safe defaults', () => {
    const result = firewallLive({ at: { invalid: true }, interfaces: { name: 'wan1' }, tunnels: [null], vpnUsers: [null], cpu: '90', problems: [null, 'VPN users unavailable'] })
    expect(Number.isFinite(Date.parse(result.at))).toBe(true)
    expect(result.interfaces).toEqual([])
    expect(result.tunnels[0]).toMatchObject({ name: '', phaseUp: 0, rxBps: null })
    expect(result.vpnUsers[0]).toMatchObject({ kind: 'ipsec', user: '' })
    expect(result.cpu).toBeNull()
    expect(result.problems).toEqual(['VPN users unavailable'])
  })
})

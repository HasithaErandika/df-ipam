import { describe, expect, it } from 'vitest'
import type { FirewallLive, MapNode, MapSegment } from '../../lib/types'
import { groupSegments, nodeState, typeCounts } from './mapModel'

const node = (over: Partial<MapNode>): MapNode => ({
  id: 'n', ip: '10.0.0.5', mac: '00:11:22:33:44:55', name: '', hostname: '', vendor: '', nicVendor: '', maker: '', model: '', deviceKind: '', osHint: '',
  openPorts: null, source: 'arp', platform: '', online: true, isGateway: false, isPrivateMac: false, registered: false, deviceStatus: 'approved', known: true, alerting: false, ...over,
})
const segment = (id: string, gateway: string | null, nodes: MapNode[]): MapSegment => ({ id, name: id, kind: 'dhcp', vlan: null, network: '10.0.0.0/24', gateway, total: nodes.length, nodes })
const firewall = { firewall: 'FGT-HQ', interfaces: [{ name: 'port3', alias: 'LAN', ip: '10.0.1.1 255.255.255.0', up: true }] } as unknown as FirewallLive

describe('Network map', () => {
  it('ranks alerts over undecided devices over known ones', () => {
    expect(nodeState(node({ alerting: true, deviceStatus: null }))).toBe('alerting')
    expect(nodeState(node({ deviceStatus: null, known: false }))).toBe('undecided')
    expect(nodeState(node({ deviceStatus: null, isPrivateMac: true, known: false }))).toBe('unregistered')
    expect(nodeState(node({}))).toBe('known')
  })
  it('hangs a segment on the firewall interface that is its gateway, and groups the rest by gateway MAC', () => {
    const gw = (ip: string, mac: string) => node({ ip, mac, isGateway: true })
    const groups = groupSegments([
      segment('lan', '10.0.1.1', [gw('10.0.1.1', 'aa:aa:aa:aa:aa:01')]),
      segment('wifi', null, [gw('10.0.2.1', 'bb:bb:bb:bb:bb:01')]),
      segment('guest', null, [gw('10.0.3.1', 'bb:bb:bb:bb:bb:01')]),
      segment('dark', null, []),
    ], firewall)
    expect(groups.map((g) => [g.kind, g.rows.map((r) => r.segment.id)])).toEqual([
      ['firewall', ['lan']], ['router', ['wifi', 'guest']], ['none', ['dark']],
    ])
    expect(groups[0].rows[0].via).toEqual({ name: 'LAN', up: true })
  })
  it('without a firewall, groups only by gateway MAC', () => {
    expect(groupSegments([segment('lan', '10.0.1.1', [node({ isGateway: true })])], null).map((g) => g.kind)).toEqual(['router'])
  })
  it('counts devices by type, with those needing attention', () => {
    const rows = typeCounts([node({ platform: 'printer' }), node({ platform: 'printer', alerting: true }), node({})])
    expect(rows[0]).toMatchObject({ code: 'printer', count: 2, attention: 1 })
  })
})

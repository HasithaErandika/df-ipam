import { deviceIcon, platformName } from '../../lib/platforms'
import type { FirewallLive, MapNode, MapSegment } from '../../lib/types'
import { iconEvidence } from './deviceInfo'

/** What a node on the map shows: alerts outrank an undecided device, which outranks a known one. */
export type NodeState = 'alerting' | 'undecided' | 'known' | 'unregistered'

export function nodeState(n: MapNode): NodeState {
  if (n.alerting) return 'alerting'
  // The same rule as the server's "undecided": a MAC with no approval, private MACs only once recorded.
  if (n.mac && (!n.isPrivateMac || n.deviceStatus !== null) && n.deviceStatus !== 'approved') return 'undecided'
  return n.known ? 'known' : 'unregistered'
}

export const nodeIcon = (n: MapNode) =>
  deviceIcon(iconEvidence({ ...n, openPorts: n.openPorts ?? [], platform: n.platform, isGateway: n.isGateway, deviceName: n.name }))

/** Where segments hang on the map: the firewall interface that is their gateway, a router seen by its MAC, or nothing seen. */
export interface MapGroup {
  key: string
  kind: 'firewall' | 'router' | 'none'
  title: string
  detail: string
  rows: { segment: MapSegment; gateway: MapNode | null; via: { name: string; up: boolean } | null }[]
}

const host = (ip: string) => ip.split(/[/\s]/)[0]

/**
 * Groups segments by what routes them. A segment whose gateway address is a
 * firewall interface's own address hangs on the firewall, with that interface.
 * Others group by the gateway's MAC: segments that share one share a router.
 * The rest have no gateway seen yet.
 */
export function groupSegments(segments: MapSegment[], firewall?: FirewallLive | null): MapGroup[] {
  const ifaces = new Map((firewall?.interfaces ?? []).filter((i) => i.ip).map((i) => [host(i.ip), i]))
  const fw: MapGroup = { key: 'firewall', kind: 'firewall', title: firewall?.firewall ?? 'Firewall', detail: 'Connected FortiGate', rows: [] }
  const routers = new Map<string, MapGroup>()
  const none: MapGroup = { key: 'none', kind: 'none', title: 'Gateway not seen', detail: 'No gateway seen yet', rows: [] }
  for (const segment of segments) {
    const gateway = segment.nodes.find((n) => n.isGateway) ?? null
    const ip = segment.gateway ?? gateway?.ip
    const iface = ip ? ifaces.get(ip) : undefined
    if (iface) {
      fw.rows.push({ segment, gateway, via: { name: iface.alias || iface.name, up: iface.up } })
    } else if (gateway?.mac) {
      const g = routers.get(gateway.mac) ?? { key: gateway.mac, kind: 'router' as const, title: gateway.name || gateway.maker || 'Router', detail: gateway.mac, rows: [] }
      g.rows.push({ segment, gateway, via: null })
      routers.set(gateway.mac, g)
    } else {
      none.rows.push({ segment, gateway, via: null })
    }
  }
  return [fw, ...routers.values(), none].filter((g) => g.rows.length > 0)
}

/** A segment's devices counted by type, most first, for the By type view. */
export function typeCounts(nodes: MapNode[]): { code: string | null; label: string; count: number; attention: number }[] {
  const out = new Map<string, { code: string | null; label: string; count: number; attention: number }>()
  for (const n of nodes) {
    const code = nodeIcon(n)?.code ?? null
    const key = code ?? ''
    const row = out.get(key) ?? { code, label: code ? platformName(code) : 'Not identified', count: 0, attention: 0 }
    row.count++
    if (nodeState(n) === 'alerting' || nodeState(n) === 'undecided') row.attention++
    out.set(key, row)
  }
  return [...out.values()].sort((a, b) => b.count - a.count || a.label.localeCompare(b.label))
}

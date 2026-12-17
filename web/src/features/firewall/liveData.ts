import type { FirewallLinkRef, FirewallLive, FirewallVPNUser } from '../../lib/types'

type RecordValue = Record<string, unknown>

const record = (value: unknown): RecordValue | null => value && typeof value === 'object' && !Array.isArray(value) ? value as RecordValue : null
const text = (value: unknown): string => typeof value === 'string' ? value : ''
const number = (value: unknown, fallback = 0): number => typeof value === 'number' && Number.isFinite(value) ? value : fallback
const nullableNumber = (value: unknown): number | null => typeof value === 'number' && Number.isFinite(value) ? value : null
const flag = (value: unknown): boolean => value === true

function timestamp(value: unknown): string {
  return typeof value === 'string' && Number.isFinite(Date.parse(value)) ? value : new Date().toISOString()
}

function link(value: unknown): FirewallLinkRef | null {
  const v = record(value)
  if (!v) return null
  return { id: text(v.id), code: text(v.code), name: text(v.name), downMbps: nullableNumber(v.downMbps), upMbps: nullableNumber(v.upMbps) }
}

function iface(value: unknown): FirewallLive['interfaces'][number] {
  const v = record(value) ?? {}
  return {
    name: text(v.name), alias: text(v.alias), ip: text(v.ip), role: text(v.role), up: flag(v.up), speedMbps: number(v.speedMbps),
    rxBps: nullableNumber(v.rxBps), txBps: nullableNumber(v.txBps), rxBytes: number(v.rxBytes), txBytes: number(v.txBytes), errors: number(v.errors), link: link(v.link),
  }
}

function tunnel(value: unknown): FirewallLive['tunnels'][number] {
  const v = record(value) ?? {}
  return {
    name: text(v.name), gateway: text(v.gateway), phaseUp: number(v.phaseUp), phases: number(v.phases), rxBps: nullableNumber(v.rxBps), txBps: nullableNumber(v.txBps), comments: text(v.comments), link: link(v.link),
    dialUp: flag(v.dialUp), user: text(v.user), group: text(v.group), parent: text(v.parent), inBytes: number(v.inBytes), outBytes: number(v.outBytes),
  }
}

function vpnUser(value: unknown): FirewallVPNUser {
  const v = record(value) ?? {}
  return { user: text(v.user), group: text(v.group), kind: v.kind === 'ssl' ? 'ssl' : 'ipsec', tunnel: text(v.tunnel), from: text(v.from), tunnelIp: text(v.tunnelIp), since: text(v.since),
    connectedAt: typeof v.connectedAt === 'string' && Number.isFinite(Date.parse(v.connectedAt)) ? v.connectedAt : null, bytesIn: number(v.bytesIn), bytesOut: number(v.bytesOut) }
}

const rows = (value: unknown): unknown[] => Array.isArray(value) ? value : []

/**
 * The firewall is outside DF-Atlas's control. Keep unexpected fields in its
 * live response from crashing the shared Firewall Live and Monitor screens.
 */
export function firewallLive(value: unknown): FirewallLive {
  const v = record(value) ?? {}
  return {
    firewall: text(v.firewall) || 'FortiGate', at: timestamp(v.at), interfaces: rows(v.interfaces).map(iface), tunnels: rows(v.tunnels).map(tunnel), vpnUsers: rows(v.vpnUsers).map(vpnUser), dialUps: number(v.dialUps),
    cpu: nullableNumber(v.cpu), memory: nullableNumber(v.memory), sessions: nullableNumber(v.sessions), problems: rows(v.problems).filter((p): p is string => typeof p === 'string'),
  }
}

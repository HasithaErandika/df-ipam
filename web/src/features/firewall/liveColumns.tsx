import { none, StateBadge, type Column } from '../../components/ui'
import { formatCount } from '../../lib/format'
import type { FirewallLive } from '../../lib/types'
import { LinkCell, RateCell } from './LiveParts'

type Iface = FirewallLive['interfaces'][number]
type Tunnel = FirewallLive['tunnels'][number]
type VPNUser = FirewallLive['vpnUsers'][number]

const mono = (v: string) => <span className="font-mono text-[12.5px]">{v}</span>

export const tunnelState = (t: Tunnel) => (t.phaseUp === 0 ? 'down' : t.phaseUp < t.phases ? 'partly' : 'up')

export const ifaceColumns: Column<Iface>[] = [
  { key: 'name', header: 'Interface', cell: (i) => <div><div className="font-medium text-ink">{i.name}</div>{i.alias && <div className="text-[12px] text-ink-3">{i.alias}</div>}</div> },
  { key: 'status', header: 'Status', cell: (i) => <StateBadge tone={i.up ? 'ok' : 'danger'}>{i.up ? 'Up' : 'Down'}</StateBadge> },
  { key: 'ip', header: 'Address', hideBelow: 'md', cell: (i) => (i.ip && i.ip !== '0.0.0.0' ? mono(i.ip) : none) },
  { key: 'role', header: 'Role', hideBelow: 'lg', cell: (i) => (i.role ? i.role.toUpperCase() : none) },
  { key: 'down', header: 'Download', cell: (i) => <RateCell bps={i.rxBps} of={i.speedMbps || null} /> },
  { key: 'up', header: 'Upload', cell: (i) => <RateCell bps={i.txBps} of={i.speedMbps || null} /> },
  { key: 'speed', header: 'Port speed', hideBelow: 'xl', cell: (i) => (i.speedMbps ? `${formatCount(i.speedMbps)} Mbps` : none) },
  { key: 'errors', header: 'Errors', hideBelow: 'xl', className: 'tabular-nums', cell: (i) => (i.errors ? <span className="text-warn">{formatCount(i.errors)}</span> : '0') },
]

export const tunnelColumns: Column<Tunnel>[] = [
  { key: 'name', header: 'Tunnel', cell: (t) => <div><div className="font-medium text-ink">{t.name}</div>{t.comments && <div className="text-[12px] text-ink-3">{t.comments}</div>}</div> },
  { key: 'status', header: 'Status', cell: (t) => {
    const s = tunnelState(t)
    return <StateBadge tone={s === 'down' ? 'danger' : s === 'partly' ? 'warn' : 'ok'} title={`${t.phaseUp} of ${t.phases} phase 2 selectors up`}>{s === 'down' ? 'Down' : s === 'partly' ? `Partly up (${t.phaseUp}/${t.phases})` : 'Up'}</StateBadge>
  } },
  { key: 'gw', header: 'Remote gateway', hideBelow: 'md', cell: (t) => (t.gateway ? mono(t.gateway) : none) },
  { key: 'in', header: 'In', cell: (t) => <RateCell bps={t.rxBps} /> },
  { key: 'out', header: 'Out', cell: (t) => <RateCell bps={t.txBps} /> },
  { key: 'link', header: 'Network link', hideBelow: 'lg', cell: (t) => <LinkCell link={t.link} /> },
]

export const vpnColumns: Column<VPNUser>[] = [
  { key: 'user', header: 'User', cell: (u) => <span className="font-medium text-ink">{u.user || '—'}</span> },
  { key: 'kind', header: 'VPN', cell: (u) => (u.kind === 'ssl' ? 'SSL VPN' : `IPsec${u.tunnel ? ` · ${u.tunnel}` : ''}`) },
  { key: 'ip', header: 'Tunnel address', cell: (u) => (u.tunnelIp ? mono(u.tunnelIp) : none) },
  { key: 'from', header: 'Connected from', hideBelow: 'md', cell: (u) => (u.from ? mono(u.from) : none) },
  { key: 'since', header: 'Since', hideBelow: 'lg', cell: (u) => u.since || none },
]

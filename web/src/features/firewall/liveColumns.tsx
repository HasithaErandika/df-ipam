import { Link } from 'react-router'
import { none, Stack, StateBadge, type Column } from '../../components/ui'
import { formatCount, formatDateTime } from '../../lib/format'
import { formatBytes, formatDuration, secondsSince } from './format'
import { FromTo, vpnKind } from './vpnColumns'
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
  { key: 'name', header: 'Tunnel', cell: (t) => <div><div className="font-medium break-all text-ink">{t.name}</div>{t.comments && <div className="text-[12px] text-ink-3">{t.comments}</div>}</div> },
  { key: 'type', header: 'Type', cell: (t) => (t.dialUp
    ? <Stack main="Dial-up" sub={t.parent ? `of ${t.parent}` : undefined} />
    : 'Site-to-site') },
  { key: 'user', header: 'Username', hideBelow: 'md', cell: (t) => (t.user ? <Stack main={<span className="break-all">{t.user}</span>} sub={t.group || undefined} /> : none) },
  { key: 'status', header: 'Status', cell: (t) => {
    const s = tunnelState(t)
    return <StateBadge tone={s === 'down' ? 'danger' : s === 'partly' ? 'warn' : 'ok'} title={`${t.phaseUp} of ${t.phases} phase 2 selectors up`}>{s === 'down' ? 'Down' : s === 'partly' ? `Partly up (${t.phaseUp}/${t.phases})` : 'Up'}</StateBadge>
  } },
  { key: 'gw', header: 'Remote gateway', hideBelow: 'md', cell: (t) => (t.gateway ? mono(t.gateway) : none) },
  { key: 'in', header: 'In', cell: (t) => <RateCell bps={t.rxBps} /> },
  { key: 'out', header: 'Out', cell: (t) => <RateCell bps={t.txBps} /> },
  { key: 'total', header: 'Total', hideBelow: 'xl', className: 'tabular-nums whitespace-nowrap', cell: (t) => (t.inBytes || t.outBytes ? <Stack main={`in ${formatBytes(t.inBytes)}`} sub={`out ${formatBytes(t.outBytes)}`} /> : none) },
  { key: 'link', header: 'Network link', hideBelow: 'lg', cell: (t) => <LinkCell link={t.link} /> },
]

/** People connected now: who, from where to which address, for how long and how much. */
export const vpnColumns: Column<VPNUser>[] = [
  { key: 'user', header: 'Username', cell: (u) => (u.user
    ? <Stack main={<Link className="font-medium break-all text-ink hover:text-accent hover:underline" to={`/firewall/vpn?person=${encodeURIComponent(u.user)}`} title="Their VPN history">{u.user}</Link>}
        sub={u.group || undefined} />
    : <span className="text-ink-3" title="The firewall lists this connection without a username">No username</span>) },
  { key: 'path', header: 'From → to', cell: (u) => <Stack main={<FromTo from={u.from || null} to={u.tunnelIp || null} />} sub={vpnKind(u.kind, u.tunnel)} /> },
  { key: 'since', header: 'Connected for', hideBelow: 'md', className: 'whitespace-nowrap',
    cell: (u) => (u.connectedAt ? <Stack main={formatDuration(secondsSince(u.connectedAt))} sub={`since ${formatDateTime(u.connectedAt)}`} /> : u.since || none) },
  { key: 'traffic', header: 'Traffic', hideBelow: 'lg', className: 'tabular-nums whitespace-nowrap',
    cell: (u) => (u.bytesIn || u.bytesOut ? <Stack main={`↓ ${formatBytes(u.bytesOut)}`} sub={`↑ ${formatBytes(u.bytesIn)}`} /> : none) },
]

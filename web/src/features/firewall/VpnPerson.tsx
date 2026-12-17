import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router'
import { Badge, Button, DataTable, Details, ErrorState, Modal, Notice, SkeletonRows, StateBadge, Stack, none, type Column } from '../../components/ui'
import { get } from '../../lib/api'
import { formatAgo, formatDateTime } from '../../lib/format'
import type { VPNPerson, VPNPersonDevice, VPNSession } from '../../lib/types'
import { Section } from '../shared/DetailParts'
import { formatBytes, formatDuration } from './format'
import { FromTo, mono, vpnKind } from './vpnColumns'

const complianceTone = (c: string) => (c === 'compliant' ? 'ok' : c === 'noncompliant' ? 'danger' : 'neutral')

const deviceColumns: Column<VPNPersonDevice>[] = [
  { key: 'device', header: 'Device', cell: (d) => <Stack main={<span className="font-medium">{d.device}</span>} sub={[d.maker, d.model].filter(Boolean).join(' ') || d.os} /> },
  { key: 'state', header: 'Intune', cell: (d) => <Stack main={<StateBadge tone={complianceTone(d.compliance)}>{d.compliance === 'compliant' ? 'Compliant' : d.compliance === 'noncompliant' ? 'Not compliant' : d.compliance || 'Unknown'}</StateBadge>}
    sub={d.encrypted === false ? 'Disk not encrypted' : d.lastSync ? `Checked in ${formatAgo(d.lastSync)}` : undefined} /> },
  { key: 'seen', header: 'Last seen on the network', hideBelow: 'md', cell: (d) => <Stack main={<Link className="font-mono text-[12.5px] hover:text-accent hover:underline" to={`/discovery?q=${encodeURIComponent(d.ip)}`}>{d.ip}</Link>}
    sub={[d.segment, formatAgo(d.lastSeen)].filter(Boolean).join(' · ')} /> },
  { key: 'decision', header: 'DF-Atlas', hideBelow: 'lg', cell: (d) => (d.status
    ? <Link to={`/devices?device=${d.deviceId}`}><Badge tone={d.status === 'approved' ? 'ok' : d.status === 'rejected' ? 'danger' : 'warn'}>{d.status === 'approved' ? 'Approved' : d.status === 'rejected' ? 'Rejected' : 'Pending'}</Badge></Link>
    : none) },
]

const recentColumns: Column<VPNSession>[] = [
  { key: 'when', header: 'Connected', cell: (s) => <Stack main={formatDateTime(s.startedAt)} sub={s.active ? 'still connected' : `until ${formatDateTime(s.endedAt ?? s.lastSeenAt)}`} /> },
  { key: 'path', header: 'From → to', cell: (s) => <Stack main={<FromTo from={s.from} to={s.tunnelIp} />} sub={vpnKind(s.kind, s.tunnel)} /> },
  { key: 'length', header: 'Length', className: 'tabular-nums whitespace-nowrap', cell: (s) => formatDuration(s.seconds) },
  { key: 'traffic', header: 'Traffic', hideBelow: 'md', className: 'tabular-nums whitespace-nowrap', cell: (s) => (s.bytesIn || s.bytesOut ? `↓ ${formatBytes(s.bytesOut)} · ↑ ${formatBytes(s.bytesIn)}` : none) },
]

/** Everything about one VPN user: who they are, their Intune devices, and their VPN use. */
export function VpnPerson({ user, onClose }: { user: string; onClose: () => void }) {
  const q = useQuery({ queryKey: ['/vpn/person', user], queryFn: () => get<VPNPerson>(`/vpn/person?user=${encodeURIComponent(user)}`) })
  const p = q.data
  return (
    <Modal open onClose={onClose} size="lg" title={p?.personName || user} subtitle={p?.personName ? user : 'VPN user'}
      footer={<Button variant="ghost" onClick={onClose}>Close</Button>}>
      {q.isPending ? <SkeletonRows rows={6} /> : q.isError ? <ErrorState error={q.error} onRetry={() => void q.refetch()} /> : p && (
        <div className="space-y-5">
          {p.devices.length === 0 && <Notice tone="warn">No Intune device has this person as its primary user, so the device they connect from can't be named. It may be a personal device, or the VPN account isn't their Microsoft sign-in name.</Notice>}
          <Section title="Who">
            <Details items={[
              ['Name', p.personName || 'Not in Intune or Entra ID'],
              ['Department', p.department || null],
              ['VPN account', mono(p.user)],
              ['DF-Atlas account', p.account ? <span key="a">{p.account.email}{p.account.active ? '' : ' (deactivated)'}</span> : 'None'],
            ]} />
          </Section>
          <Section title="VPN use in the last 30 days">
            <Details items={[
              ['Sessions', String(p.stats.sessions30d)],
              ['Time connected', `${p.stats.hours30d} h`],
              ['Public addresses used', String(p.stats.addresses30d)],
              ['Last connected', p.stats.lastConnected ? `${formatDateTime(p.stats.lastConnected)} (${formatAgo(p.stats.lastConnected)})` : 'Never recorded'],
            ]} />
            {p.addresses.length > 0 && <div className="mt-3 flex flex-wrap gap-1.5">{p.addresses.map((a) => (
              <span key={a.ip} className="rounded-[4px] border border-line bg-surface-2 px-2 py-0.5 text-[12px]" title={`Last ${formatDateTime(a.lastAt)}`}>
                {mono(a.ip)} <span className="text-ink-3">· {a.sessions} session{a.sessions === 1 ? '' : 's'}</span></span>))}</div>}
          </Section>
          <Section title={`Intune devices (${p.devices.length})`}>
            <div className="rounded-md border border-line"><DataTable columns={deviceColumns} rows={p.devices} query={q} rowKey={(d) => d.device} empty={{ title: 'No Intune devices' }} /></div>
          </Section>
          <Section title="Recent sessions">
            <div className="rounded-md border border-line"><DataTable columns={recentColumns} rows={p.recent} query={q} rowKey={(s) => s.id} empty={{ title: 'No sessions recorded yet' }} /></div>
          </Section>
        </div>
      )}
    </Modal>
  )
}

import { useQuery } from '@tanstack/react-query'
import { Button, DataTable, Details, ErrorState, Modal, SkeletonRows, Stack, none, type Column } from '../../components/ui'
import { get } from '../../lib/api'
import { formatAgo, formatDateTime } from '../../lib/format'
import type { VPNPerson, VPNSession } from '../../lib/types'
import { Section } from '../shared/DetailParts'
import { formatBytes, formatDuration } from './format'
import { FromTo, mono, vpnKind } from './vpnColumns'

const recentColumns: Column<VPNSession>[] = [
  { key: 'when', header: 'Connected', cell: (s) => <Stack main={formatDateTime(s.startedAt)} sub={s.active ? 'still connected' : `until ${formatDateTime(s.endedAt ?? s.lastSeenAt)}`} /> },
  { key: 'path', header: 'From → to', cell: (s) => <Stack main={<FromTo from={s.from} to={s.tunnelIp} />} sub={vpnKind(s.kind, s.tunnel)} /> },
  { key: 'length', header: 'Length', className: 'tabular-nums whitespace-nowrap', cell: (s) => formatDuration(s.seconds) },
  { key: 'traffic', header: 'Traffic', hideBelow: 'md', className: 'tabular-nums whitespace-nowrap', cell: (s) => (s.bytesIn || s.bytesOut ? `↓ ${formatBytes(s.bytesOut)} · ↑ ${formatBytes(s.bytesIn)}` : none) },
]

/** One VPN user's use, as the firewall reported it. */
export function VpnPerson({ user, onClose }: { user: string; onClose: () => void }) {
  const q = useQuery({ queryKey: ['/vpn/person', user], queryFn: () => get<VPNPerson>(`/vpn/person?user=${encodeURIComponent(user)}`) })
  const p = q.data
  return (
    <Modal open onClose={onClose} size="lg" title={user} subtitle="VPN user, as the FortiGate names them"
      footer={<Button variant="ghost" onClick={onClose}>Close</Button>}>
      {q.isPending ? <SkeletonRows rows={6} /> : q.isError ? <ErrorState error={q.error} onRetry={() => void q.refetch()} /> : p && (
        <div className="space-y-5">
          <Section title="Account">
            <Details items={[
              ['Username', mono(p.user)],
              ['Group', p.recent.find((s) => s.group)?.group || null],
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
          <Section title="Recent sessions">
            <div className="rounded-md border border-line"><DataTable columns={recentColumns} rows={p.recent} query={q} rowKey={(s) => s.id} empty={{ title: 'No sessions recorded yet' }} /></div>
          </Section>
        </div>
      )}
    </Modal>
  )
}

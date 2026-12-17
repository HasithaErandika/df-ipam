import { ArrowRight } from 'lucide-react'
import { none, StateBadge, Stack, type Column } from '../../components/ui'
import { formatDateTime } from '../../lib/format'
import type { VPNSession } from '../../lib/types'
import { formatBytes, formatDuration } from './format'

export const mono = (v: string) => <span className="font-mono text-[12.5px]">{v}</span>

/** SSL VPN, or IPsec with the tunnel's name. */
export const vpnKind = (kind: string, tunnel: string) => (kind === 'ssl' ? 'SSL VPN' : `IPsec${tunnel ? ` · ${tunnel}` : ' dial-up'}`)

/** Public address → tunnel address: where the person came from, and the address they were given. */
export function FromTo({ from, to }: { from: string | null; to: string | null }) {
  return (
    <span className="inline-flex items-center gap-1.5 whitespace-nowrap" title="From the public address the session came from, to the address the firewall gave it">
      {from ? mono(from) : <span className="text-ink-3">unknown</span>}
      <ArrowRight size={13} className="text-ink-3" aria-hidden />
      {to ? mono(to) : <span className="text-ink-3">no tunnel address</span>}
    </span>
  )
}

/** The user name exactly as the firewall gives it. */
export function Person({ user, onOpen }: { user: string; onOpen?: () => void }) {
  if (!user) return <span className="text-ink-3" title="The firewall lists this connection without a user name">No user name</span>
  return onOpen
    ? <button type="button" onClick={onOpen} className="cursor-pointer text-left font-medium break-all text-ink hover:text-accent hover:underline">{user}</button>
    : <span className="font-medium break-all text-ink">{user}</span>
}

export function sessionColumns(open: (user: string) => void): Column<VPNSession>[] {
  return [
    { key: 'user', header: 'User', cell: (s) => <Person user={s.user} onOpen={s.user ? () => open(s.user) : undefined} /> },
    { key: 'status', header: 'Status', cell: (s) => (s.active
      ? <StateBadge tone="ok" title={`Listed by the firewall at ${formatDateTime(s.lastSeenAt)}`}>Connected</StateBadge>
      : <StateBadge tone="neutral" title="Ended: the firewall no longer lists it">Ended</StateBadge>) },
    { key: 'path', header: 'From → to', cell: (s) => <Stack main={<FromTo from={s.from} to={s.tunnelIp} />} sub={[vpnKind(s.kind, s.tunnel), s.segment].filter(Boolean).join(' · ')} /> },
    { key: 'when', header: 'Connected', hideBelow: 'md', cell: (s) => <Stack main={formatDateTime(s.startedAt)}
      sub={s.active ? `still connected · ${formatDuration(s.seconds)}` : `until ${formatDateTime(s.endedAt ?? s.lastSeenAt)}`} /> },
    { key: 'length', header: 'Length', hideBelow: 'lg', className: 'tabular-nums whitespace-nowrap', cell: (s) => formatDuration(s.seconds) },
    { key: 'traffic', header: 'Traffic', hideBelow: 'xl', className: 'tabular-nums whitespace-nowrap',
      cell: (s) => (s.bytesIn || s.bytesOut ? <Stack main={`↓ ${formatBytes(s.bytesOut)}`} sub={`↑ ${formatBytes(s.bytesIn)}`} /> : none) },
  ]
}

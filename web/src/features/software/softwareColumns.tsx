import { Badge, EnvironmentBadge, none, Stack, StateBadge, type Column } from '../../components/ui'
import { formatAgo, formatDateTime } from '../../lib/format'
import type { SoftwareHit, SoftwareServer } from '../../lib/types'
import { categoryTone, kindHints, kindNames } from './kinds'

const mono = (v: string) => <span className="font-mono text-[12.5px]">{v}</span>

/** Read, out of date (30 days), or never read. */
export function ReadState({ s }: { s: SoftwareServer }) {
  if (!s.readAt) return <StateBadge tone="warn">Never read</StateBadge>
  const old = Date.now() - Date.parse(s.readAt) > 30 * 86_400_000
  return <Stack main={<StateBadge tone={old ? 'warn' : 'ok'} title={formatDateTime(s.readAt)}>{old ? 'Out of date' : 'Read'} · {formatAgo(s.readAt)}</StateBadge>}
    sub={[s.readBy && `by ${s.readBy}`, s.sshUser && `as ${s.sshUser}`].filter(Boolean).join(' ') || undefined} />
}

export function serverColumns(open: (s: SoftwareServer) => void, select?: { has: (id: string) => boolean; toggle: (s: SoftwareServer) => void }): Column<SoftwareServer>[] {
  const cols: Column<SoftwareServer>[] = [
    { key: 'server', header: 'Server', cell: (s) => <Stack main={<button type="button" className="cursor-pointer text-left font-medium text-ink hover:text-accent hover:underline" onClick={() => open(s)}>{s.name || s.hostname || 'Unnamed'}</button>}
      sub={<span>{mono(s.ip)} · {s.segment}</span>} /> },
    { key: 'env', header: 'Environment', hideBelow: 'lg', cell: (s) => <EnvironmentBadge name={s.environment} colour={s.environmentColour} /> },
    { key: 'os', header: 'System', hideBelow: 'md', cell: (s) => (s.os ? <Stack main={s.os} sub={s.deviceKind || undefined} /> : s.deviceKind ? <span className="text-ink-2">{s.deviceKind}</span> : none) },
    { key: 'state', header: 'Last read', cell: (s) => <ReadState s={s} /> },
    { key: 'security', header: 'Security software', hideBelow: 'lg', cell: (s) => (s.readAt == null ? none
      : s.security ? <span className="text-ok" title={s.security}>{s.security}</span>
      : <span className="text-warn" title="No antivirus or endpoint protection was found at the last read">None found</span>) },
    { key: 'items', header: 'Software', className: 'whitespace-nowrap', cell: (s) => (s.packageCount == null ? none : <Stack main={`${s.packageCount} items`}
      sub={s.added + s.removed + s.changed ? <span className="text-accent">+{s.added} −{s.removed} ~{s.changed} at last read</span> : undefined} />) },
    { key: 'access', header: 'Remote access', hideBelow: 'xl', cell: (s) => (s.sshOpen == null ? <span className="text-[12px] text-ink-3" title="The scanner hasn't checked this server's ports">Not checked</span>
      : <Stack main={<StateBadge tone={s.sshOpen || s.winrmOpen ? 'ok' : 'neutral'} title="At the last port check">{[s.sshOpen && 'SSH', s.winrmOpen && 'WinRM'].filter(Boolean).join(' · ') || 'Neither open'}</StateBadge>}
          sub={s.method ? `read over ${s.method === 'ssh' ? 'SSH' : 'WinRM'}` : undefined} />) },
  ]
  if (!select) return cols
  return [{ key: 'pick', header: <span className="sr-only">Select</span>, className: 'w-8', cell: (s) => (
    <input type="checkbox" aria-label={`Select ${s.name || s.ip}`} className="size-4 cursor-pointer accent-[var(--color-accent)]" checked={select.has(s.id)} onChange={() => select.toggle(s)} />) }, ...cols]
}

export function hitColumns(open: (id: string) => void): Column<SoftwareHit>[] {
  return [
    { key: 'name', header: 'Software', cell: (h) => <Stack main={<span className="font-medium">{h.name}</span>} sub={h.publisher || undefined} /> },
    { key: 'version', header: 'Version', cell: (h) => (h.version ? mono(h.version) : none) },
    { key: 'category', header: 'Category', hideBelow: 'md', cell: (h) => <Badge tone={categoryTone(h.category)}>{h.category || 'Other'}</Badge> },
    { key: 'kind', header: 'Found in', hideBelow: 'xl', cell: (h) => (h.kind ? <span title={kindHints[h.kind]} className="text-[12px] text-ink-2">{kindNames[h.kind]}</span> : none) },
    { key: 'server', header: 'Server', cell: (h) => <Stack main={<button type="button" className="cursor-pointer text-left text-ink hover:text-accent hover:underline" onClick={() => open(h.id)}>{h.server || h.ip}</button>}
      sub={<span>{mono(h.ip)}{h.os ? ` · ${h.os}` : ''}</span>} /> },
    { key: 'read', header: 'Read', hideBelow: 'lg', cell: (h) => <span title={formatDateTime(h.readAt)}>{formatAgo(h.readAt)}</span> },
  ]
}

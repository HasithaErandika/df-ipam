import { ChevronDown, Router, ShieldCheck, Unplug } from 'lucide-react'
import { useState } from 'react'
import { Link } from 'react-router'
import { PlatformIcon } from '../../components/PlatformIcon'
import { cx } from '../../components/ui/cx'
import { formatCount } from '../../lib/format'
import { label, segmentKinds } from '../../lib/labels'
import { type MapGroup, nodeState, typeCounts } from './mapModel'
import { NodeChip, nodeMatches } from './MapNodes'

type Row = MapGroup['rows'][number]
const line = 'border-line-strong'
/** Chips shown before "Show all", so a busy floor doesn't push the rest of the map away. */
const preview = 48

const groupIcon = { firewall: ShieldCheck, router: Router, none: Unplug }

/** The root of a branch: the firewall, a router known by its MAC, or segments with no gateway seen. */
function Root({ g }: { g: MapGroup }) {
  const Icon = groupIcon[g.kind]
  const devices = g.rows.reduce((n, r) => n + r.segment.total, 0)
  const down = g.rows.filter((r) => r.via && !r.via.up).length
  const dark = g.kind !== 'none'
  return (
    <div className={cx('w-full rounded-lg border p-3 shadow-sm lg:w-56', dark ? 'border-transparent bg-[var(--addr-gateway)] text-white' : 'border-dashed border-line-strong bg-surface-2 text-ink')}>
      <div className="flex items-center gap-2.5">
        <span className={cx('grid size-9 shrink-0 place-items-center rounded-md', dark ? 'bg-white/12' : 'bg-surface text-ink-3')}><Icon size={18} aria-hidden /></span>
        <div className="min-w-0">
          <p className="truncate text-[14px] font-semibold">{g.title}</p>
          <p className={cx('truncate font-mono text-[11px]', dark ? 'text-white/70' : 'text-ink-3')}>{g.detail}</p>
        </div>
      </div>
      <p className={cx('mt-2.5 flex flex-wrap gap-x-3 text-[12px]', dark ? 'text-white/80' : 'text-ink-3')}>
        <span>{g.rows.length} segment{g.rows.length === 1 ? '' : 's'}</span><span>{formatCount(devices)} seen</span>
        {down > 0 && <span className="font-semibold text-danger-soft">{down} interface{down === 1 ? '' : 's'} down</span>}
      </p>
    </div>
  )
}

function SegmentCard({ r }: { r: Row }) {
  const s = r.segment
  const unknown = s.nodes.filter((n) => nodeState(n) === 'undecided').length
  const alerts = s.nodes.filter((n) => nodeState(n) === 'alerting').length
  return (
    <div className={cx('w-full shrink-0 rounded-md border bg-surface px-3 py-2.5 shadow-xs lg:w-64', r.via && !r.via.up ? 'border-danger' : 'border-line')}>
      <div className="flex items-start justify-between gap-2">
        <Link to={`/segments/${s.id}`} className="min-w-0 truncate text-[13.5px] font-semibold text-ink hover:text-accent">{s.name}</Link>
        <span className="shrink-0 rounded-[3px] bg-surface-2 px-1.5 text-[10.5px] leading-[18px] font-medium text-ink-3">{label(segmentKinds, s.kind)}{s.vlan != null && ` · VLAN ${s.vlan}`}</span>
      </div>
      <p className="truncate font-mono text-[11.5px] text-ink-3">{s.network} · gw {s.gateway ?? r.gateway?.ip ?? 'not set'}</p>
      <div className="mt-1.5 flex flex-wrap items-center gap-x-3 gap-y-1 text-[11.5px]">
        {r.via && <span className="inline-flex items-center gap-1 font-medium text-ink-2"><span aria-hidden className={cx('size-2 rounded-full', r.via.up ? 'bg-ok' : 'bg-danger')} />{r.via.name} {r.via.up ? 'up' : 'down'}</span>}
        <span className="text-ink-3">{formatCount(s.total)} seen</span>
        {unknown > 0 && <span className="font-medium text-warn">{unknown} unknown</span>}
        {alerts > 0 && <span className="font-medium text-danger">{alerts} alerting</span>}
      </div>
    </div>
  )
}

function Devices({ r, q }: { r: Row; q: string }) {
  const [all, setAll] = useState(false)
  const s = r.segment
  if (s.nodes.length === 0) return <p className="py-2 text-[12.5px] text-ink-3 lg:pl-2">Nothing seen in this window.</p>
  const shown = all ? s.nodes : s.nodes.slice(0, preview)
  const hidden = s.nodes.length - shown.length
  return (
    <div className="flex flex-wrap items-center gap-1 rounded-md border border-line bg-surface-2/60 p-1.5">
      {shown.map((n) => <NodeChip key={n.id} n={n} hit={nodeMatches(n, q)} />)}
      {hidden > 0 && <button type="button" onClick={() => setAll(true)} className="inline-flex h-8 cursor-pointer items-center gap-1 rounded-[6px] px-2 text-[12px] font-medium text-accent hover:bg-accent-soft">+{hidden}<ChevronDown size={13} aria-hidden /></button>}
      {s.total > s.nodes.length && <Link to={`/segments/${s.id}`} className="px-2 text-[12px] font-medium text-accent hover:underline">{formatCount(s.total - s.nodes.length)} more on the segment page</Link>}
    </div>
  )
}

function Types({ r }: { r: Row }) {
  const rows = typeCounts(r.segment.nodes)
  if (rows.length === 0) return <p className="py-2 text-[12.5px] text-ink-3 lg:pl-2">Nothing seen in this window.</p>
  return (
    <ul className="flex flex-wrap gap-1.5 rounded-md border border-line bg-surface-2/60 p-1.5">
      {rows.map((t) => (
        <li key={t.label} title={t.attention ? `${t.attention} need attention` : undefined}
          className={cx('inline-flex h-8 items-center gap-1.5 rounded-[6px] border px-2 text-[12.5px]', t.attention ? 'border-warn bg-warn-soft' : 'border-line bg-surface')}>
          <PlatformIcon platform={t.code} size={15} /><span className="text-ink-2">{t.label}</span><span className="font-semibold text-ink tabular-nums">{formatCount(t.count)}</span>
        </li>
      ))}
    </ul>
  )
}

/**
 * One segment as a branch. On wide screens the tree runs left to right: a spine
 * from the root, a stub to the segment, a stub on to its devices. On narrow ones
 * it runs down, with the line on the left. A down interface draws its stub red.
 */
function Branch({ r, first, last, view, q }: { r: Row; first: boolean; last: boolean; view: string; q: string }) {
  const stub = r.via && !r.via.up ? 'border-danger border-dashed' : line
  return (
    <li className="relative py-1.5 pl-7 lg:flex lg:items-center lg:pl-9">
      <span aria-hidden className={cx('absolute left-0 border-l-2 lg:hidden', line, last ? 'top-0 h-8' : 'inset-y-0')} />
      <span aria-hidden className={cx('absolute top-8 left-0 w-6 border-t-2 lg:hidden', stub)} />
      {!first && <span aria-hidden className={cx('absolute top-0 left-0 hidden h-1/2 border-l-2 lg:block', line)} />}
      {!last && <span aria-hidden className={cx('absolute top-1/2 left-0 hidden h-1/2 border-l-2 lg:block', line)} />}
      <span aria-hidden className={cx('absolute top-1/2 left-0 hidden w-9 border-t-2 lg:block', stub)} />
      <div className="flex flex-col gap-1.5 lg:flex-row lg:items-center lg:gap-0">
        <SegmentCard r={r} />
        <span aria-hidden className={cx('hidden w-6 shrink-0 border-t-2 lg:block', line)} />
        <div className="min-w-0 flex-1">{view === 'types' ? <Types r={r} /> : <Devices r={r} q={q} />}</div>
      </div>
    </li>
  )
}

/** A root and its segments: the firewall or a router, with everything it routes. */
export function MapTree({ g, view, q }: { g: MapGroup; view: string; q: string }) {
  return (
    // A long branch keeps its root in view while scrolling; a short one centres it.
    <section aria-label={g.title} className={cx('flex flex-col gap-2 lg:flex-row lg:gap-0', g.rows.length > 3 ? 'lg:items-start' : 'lg:items-center')}>
      <div className={cx('flex shrink-0 items-center', g.rows.length > 3 && 'lg:sticky lg:top-4 lg:pt-3')}>
        <Root g={g} />
        <span aria-hidden className={cx('hidden w-8 shrink-0 border-t-2 lg:block', line)} />
      </div>
      <ul className="ml-4 min-w-0 flex-1 lg:ml-0">
        {g.rows.map((r, i) => <Branch key={r.segment.id} r={r} first={i === 0} last={i === g.rows.length - 1} view={view} q={q} />)}
      </ul>
    </section>
  )
}

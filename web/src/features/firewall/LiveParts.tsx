import { Link } from 'react-router'
import { StateBadge } from '../../components/ui'
import { cx } from '../../components/ui/cx'
import { formatCount } from '../../lib/format'
import type { FirewallLinkRef, FirewallLive } from '../../lib/types'
import { formatRate, share } from './format'
import type { Sample } from './liveHistory'
import { TrafficChart } from './TrafficChart'

type Iface = FirewallLive['interfaces'][number]

/** A rate with a bar against the link's bandwidth, when the link has one. */
export function RateCell({ bps, of }: { bps: number | null; of?: number | null }) {
  const pct = share(bps, of)
  return (
    <div className="min-w-24">
      <div className="tabular-nums">{formatRate(bps)}</div>
      {pct != null && <div className="mt-0.5 h-1.5 rounded-full bg-track" title={`${pct.toFixed(0)}% of ${of} Mbps`}>
        <div className={`h-1.5 rounded-full ${pct > 85 ? 'bg-danger' : pct > 60 ? 'bg-warn' : 'bg-accent'}`} style={{ width: `${Math.max(pct, 2)}%` }} /></div>}
    </div>
  )
}

/** A count of things up, such as "2 of 2" WAN lines, coloured by how many are down. */
export function UpTile({ label, up, total, hint }: { label: string; up: number; total: number; hint: string }) {
  const tone = total === 0 ? 'text-ink-3' : up === total ? 'text-ok' : up === 0 ? 'text-danger' : 'text-warn'
  const body = (
    <>
      <div className="text-[12px] font-medium text-ink-3">{label}</div>
      <div className="mt-1 flex items-baseline gap-1.5 tabular-nums">
        <span className={cx('text-[22px] leading-none font-semibold', tone)}>{total ? up : '—'}</span>
        {total > 0 && <span className="text-[13px] text-ink-3">of {total} up</span>}
      </div>
      <div className="mt-1.5 text-[12px] text-ink-3">{hint}</div>
    </>
  )
  return <div className="rounded-md border border-line bg-surface px-4 py-3">{body}</div>
}

/** CPU or memory: the figure and a bar, amber from 70% and red from 85%. */
export function LoadTile({ label, pct, hint }: { label: string; pct: number | null; hint?: string }) {
  const fill = pct == null ? '' : pct >= 85 ? 'bg-danger' : pct >= 70 ? 'bg-[var(--meter-warning)]' : 'bg-accent'
  return (
    <div className="rounded-md border border-line bg-surface px-4 py-3">
      <div className="text-[12px] font-medium text-ink-3">{label}</div>
      <div className={cx('mt-1 text-[22px] leading-none font-semibold tabular-nums', pct != null && pct >= 85 ? 'text-danger' : 'text-ink')}>{pct == null ? '—' : `${pct}%`}</div>
      <div role="meter" aria-label={label} aria-valuenow={pct ?? 0} aria-valuemin={0} aria-valuemax={100} className="mt-2 h-1.5 overflow-hidden rounded-full bg-track">
        {pct != null && <div className={cx('h-full rounded-full', fill)} style={{ width: `${Math.max(pct, 2)}%` }} />}
      </div>
      {hint && <div className="mt-1.5 text-[12px] text-ink-3">{hint}</div>}
    </div>
  )
}

/** The network link an interface or tunnel belongs to, or a quiet "not recorded". */
export function LinkCell({ link }: { link: FirewallLinkRef | null }) {
  return link
    ? <Link to={`/network-links/${link.id}`} className="text-accent hover:underline"><span className="font-mono text-[12px]">{link.code}</span> {link.name}</Link>
    : <span className="text-ink-3">Not recorded</span>
}

/** One direction of a WAN line: a coloured key, the rate, and its share of the bandwidth. */
function Direction({ label, keyClass, bps, mbps }: { label: string; keyClass: string; bps: number | null; mbps: number | null }) {
  const pct = share(bps, mbps)
  return (
    <div className="min-w-0">
      <div className="flex items-center gap-1.5 text-[12px] text-ink-3"><span aria-hidden className={cx('size-2 rounded-full', keyClass)} />{label}</div>
      <div className="mt-0.5 text-[17px] font-semibold text-ink tabular-nums">{formatRate(bps)}</div>
      <div className="text-[12px] text-ink-3 tabular-nums">{pct == null ? (mbps ? `of ${formatCount(mbps)} Mbps` : 'Bandwidth not recorded') : `${pct.toFixed(0)}% of ${formatCount(mbps!)} Mbps`}</div>
    </div>
  )
}

/** A WAN line or recorded interface: state, address, link, both directions and the last few minutes. */
export function WanCard({ i, samples }: { i: Iface; samples: Sample[] }) {
  const down = i.link?.downMbps ?? (i.speedMbps || null)
  const up = i.link?.upMbps ?? (i.speedMbps || null)
  return (
    <section className={cx('rounded-md border bg-surface', i.up ? 'border-line' : 'border-danger/40')}>
      <header className="flex items-start justify-between gap-3 border-b border-line px-4 py-3">
        <div className="min-w-0">
          <div className="flex items-center gap-2">
            <h3 className="truncate text-[14px] font-semibold text-ink">{i.alias || i.name}</h3>
            {i.role && <span className="rounded bg-surface-2 px-1.5 py-0.5 text-[11px] font-medium text-ink-2 uppercase">{i.role}</span>}
          </div>
          <div className="mt-0.5 truncate text-[12px] text-ink-3">
            <span className="font-mono">{i.name}</span>{i.ip && i.ip !== '0.0.0.0' && <> · <span className="font-mono">{i.ip}</span></>}
            {i.speedMbps > 0 && <> · port {formatCount(i.speedMbps)} Mbps</>}
          </div>
        </div>
        <StateBadge tone={i.up ? 'ok' : 'danger'}>{i.up ? 'Up' : 'Down'}</StateBadge>
      </header>
      <div className="space-y-3 px-4 py-3">
        <div className="grid grid-cols-2 gap-3">
          <Direction label="Download" keyClass="bg-chart-down" bps={i.rxBps} mbps={down} />
          <Direction label="Upload" keyClass="bg-chart-up" bps={i.txBps} mbps={up} />
        </div>
        <TrafficChart samples={samples} label={i.alias || i.name} capacityBps={down ? down * 1e6 : null} />
        <div className="flex flex-wrap items-center justify-between gap-2 text-[12px]">
          <LinkCell link={i.link} />
          <span className={i.errors ? 'text-warn' : 'text-ink-3'}>{i.errors ? `${formatCount(i.errors)} errors` : 'No errors'}</span>
        </div>
      </div>
    </section>
  )
}

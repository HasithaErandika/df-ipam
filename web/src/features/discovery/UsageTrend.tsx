import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { Card, ErrorState, SkeletonRows } from '../../components/ui'
import { get } from '../../lib/api'
import { formatCount } from '../../lib/format'
import { niceTicks } from '../../lib/scale'
import { cx } from '../../components/ui/cx'

interface UsageDay { day: string; registered: number; seen: number; poolSize: number | null; poolUsed: number | null }

const ranges = [30, 90, 365] as const
const dayLabel = new Intl.DateTimeFormat('en-GB', { day: 'numeric', month: 'short', timeZone: 'UTC' })
const fullDay = new Intl.DateTimeFormat('en-GB', { weekday: 'short', day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' })

/**
 * A segment's address use per day, at each day's peak: DHCP pool use as a share
 * of the pool where it has one, otherwise how many addresses answered.
 */
export function UsageTrend({ segmentId }: { segmentId: string }) {
  const [days, setDays] = useState<(typeof ranges)[number]>(90)
  const q = useQuery({ queryKey: [`/segments/${segmentId}/usage`, days], queryFn: () => get<UsageDay[]>(`/segments/${segmentId}/usage?days=${days}`) })
  const pool = q.data?.some((d) => d.poolSize)
  return (
    <Card className="mt-4" title="Address use over time" subtitle={pool ? 'Highest share of the DHCP pool in use each day.' : 'Most addresses answering at once each day.'}
      action={<div className="flex gap-1" role="group" aria-label="Days shown">{ranges.map((r) => (
        <button key={r} type="button" aria-pressed={days === r} onClick={() => setDays(r)}
          className={cx('rounded px-2 py-0.5 text-[12.5px]', days === r ? 'bg-accent-soft font-medium text-accent' : 'text-ink-3 hover:text-ink')}>{r === 365 ? '1 year' : `${r} days`}</button>
      ))}</div>}>
      <div className="p-4">
        {q.isPending ? <SkeletonRows rows={3} /> : q.isError ? <ErrorState error={q.error} onRetry={() => void q.refetch()} />
          : q.data.length === 0 ? <p className="text-[13px] text-ink-3">Nothing recorded yet. A day is added after each scan, from today.</p>
          : <Bars data={q.data} days={days} pool={Boolean(pool)} />}
      </div>
    </Card>
  )
}

function Bars({ data, days, pool }: { data: UsageDay[]; days: number; pool: boolean }) {
  const [at, setAt] = useState<number | null>(null)
  const value = (d: UsageDay) => (pool ? (d.poolSize ? (100 * (d.poolUsed ?? 0)) / d.poolSize : 0) : d.seen)
  const w = 600, h = 180
  const pad = { l: 44, r: 8, t: 8, b: 22 }
  const ticks = pool ? [0, 25, 50, 75, 100] : niceTicks(Math.max(...data.map(value), 1))
  const max = ticks[ticks.length - 1]
  const end = Date.parse(data[data.length - 1].day)
  const slot = (w - pad.l - pad.r) / days
  const x = (d: UsageDay) => pad.l + (days - 1 - (end - Date.parse(d.day)) / 86_400_000) * slot
  const y = (v: number) => pad.t + (1 - v / max) * (h - pad.t - pad.b)
  const bar = Math.max(slot - 2, 1) // a 2px gap between days
  const labelled = [0, Math.floor(data.length / 2), data.length - 1].filter((i, k, a) => a.indexOf(i) === k)
  const fmt = (v: number) => (pool ? `${Math.round(v)}%` : formatCount(v))
  const d = at == null ? null : data[at]
  return (
    <div className="relative">
      <svg viewBox={`0 0 ${w} ${h}`} className="w-full" role="img" aria-label={`Address use per day, last ${days} days`} onMouseLeave={() => setAt(null)}>
        {ticks.map((t) => (
          <g key={t}>
            <line x1={pad.l} x2={w - pad.r} y1={y(t)} y2={y(t)} stroke="var(--line)" strokeWidth="1" />
            <text x={pad.l - 6} y={y(t) + 4} textAnchor="end" fontSize="11" fill="var(--ink-3)">{fmt(t)}</text>
          </g>
        ))}
        {data.map((u, i) => {
          const v = value(u)
          const top = y(v)
          return (
            <g key={u.day} onMouseEnter={() => setAt(i)}>
              <rect x={x(u)} y={pad.t} width={Math.max(slot, 1)} height={h - pad.t - pad.b} fill="transparent" />
              <rect x={x(u)} y={top} width={bar} height={Math.max(y(0) - top, v > 0 ? 1 : 0)} rx={Math.min(2, bar / 2)}
                fill={pool && v >= 90 ? 'var(--danger)' : 'var(--accent)'} opacity={at == null || at === i ? 1 : 0.55} />
            </g>
          )
        })}
        {labelled.map((i) => (
          <text key={i} x={x(data[i]) + bar / 2} y={h - 5} textAnchor={i === 0 ? 'start' : i === data.length - 1 ? 'end' : 'middle'} fontSize="11" fill="var(--ink-3)">{dayLabel.format(Date.parse(data[i].day))}</text>
        ))}
      </svg>
      {d && (
        <div className="pointer-events-none absolute top-1 right-2 rounded-md border border-line bg-surface px-2.5 py-1.5 text-[12.5px] shadow-sm">
          <div className="text-ink-3">{fullDay.format(Date.parse(d.day))}</div>
          {d.poolSize != null && <div>DHCP pool: <span className="font-medium tabular-nums">{formatCount(d.poolUsed ?? 0)} of {formatCount(d.poolSize)} ({fmt(value(d))})</span></div>}
          <div>Answering: <span className="font-medium tabular-nums">{formatCount(d.seen)}</span></div>
          <div>Register entries: <span className="font-medium tabular-nums">{formatCount(d.registered)}</span></div>
        </div>
      )}
      {pool && <p className="mt-1 text-[12px] text-ink-3">Days at 90% or more of the pool are red. The Address use over time report lists every day.</p>}
    </div>
  )
}

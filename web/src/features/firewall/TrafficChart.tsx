import { useState } from 'react'
import { nearest, readoutClock, runs, tickClock, timeTicks } from '../../lib/timeAxis'
import { formatRate } from './format'
import { historyLength, type Sample } from './liveHistory'

const W = 300
const H = 64
/** The window shown: as long as the history kept, a reading every 10 seconds. */
const windowMs = historyLength * 10_000
/** A reading later than this after the one before means some were missed: the line breaks. */
const gapMs = 25_000

/**
 * Download and upload over the last 15 minutes, true to the clock: each reading
 * sits at the time the firewall gave it, the window ends at the latest one, and
 * missed readings leave a gap. One scale: the line's bandwidth when known
 * (dashed), otherwise the busiest reading. Hover shows the reading nearest the pointer.
 */
export function TrafficChart({ samples, capacityBps, label }: { samples: Sample[]; capacityBps: number | null; label: string }) {
  const [hover, setHover] = useState<number | null>(null)
  const times = samples.map((s) => s.at)
  if (samples.filter((s) => s.rx != null || s.tx != null).length < 2) {
    return <div className="flex h-16 items-center justify-center rounded bg-surface-2 text-[12px] text-ink-3">Collecting the last 15 minutes of traffic…</div>
  }
  const end = times[times.length - 1]
  const start = end - windowMs
  const top = Math.max(capacityBps ?? 0, ...samples.filter((s) => s.at >= start).flatMap((s) => [s.rx ?? 0, s.tx ?? 0]), 1)
  const x = (t: number) => ((t - start) / windowMs) * W
  const y = (v: number) => H - 2 - (v / top) * (H - 4)
  const path = (vals: (number | null)[]) => runs(times, vals, gapMs).map((r) => r.filter((p) => p.t >= start)
    .map((p, i) => `${i ? 'L' : 'M'}${x(p.t).toFixed(1)},${y(p.v).toFixed(1)}`).join(' ')).join(' ')
  const ticks = timeTicks(start, end, 5 * 60_000) // round five minutes: 14:05, 14:10
  const h = hover == null ? null : samples[hover]
  const pct = (t: number) => `${(x(t) / W) * 100}%`
  return (
    <div>
      <div className="relative">
        <svg viewBox={`0 0 ${W} ${H}`} preserveAspectRatio="none" role="img" aria-label={`${label}: download and upload over the last 15 minutes`}
          className="h-16 w-full cursor-crosshair overflow-visible"
          onMouseMove={(e) => { const b = e.currentTarget.getBoundingClientRect(); setHover(nearest(times, start + ((e.clientX - b.left) / b.width) * windowMs)) }}
          onMouseLeave={() => setHover(null)}>
          {ticks.map((t) => <line key={t} x1={x(t)} x2={x(t)} y1={0} y2={H - 2} className="stroke-line" strokeWidth={1} vectorEffect="non-scaling-stroke" />)}
          <line x1={0} x2={W} y1={H - 2} y2={H - 2} className="stroke-line-strong" strokeWidth={1} vectorEffect="non-scaling-stroke" />
          {capacityBps != null && <line x1={0} x2={W} y1={2} y2={2} className="stroke-line-strong" strokeDasharray="3 3" strokeWidth={1} vectorEffect="non-scaling-stroke" />}
          <path d={path(samples.map((s) => s.tx))} fill="none" className="stroke-chart-up" strokeWidth={2} strokeLinejoin="round" strokeLinecap="round" vectorEffect="non-scaling-stroke" />
          <path d={path(samples.map((s) => s.rx))} fill="none" className="stroke-chart-down" strokeWidth={2} strokeLinejoin="round" strokeLinecap="round" vectorEffect="non-scaling-stroke" />
          {h && <line x1={x(h.at)} x2={x(h.at)} y1={0} y2={H} className="stroke-ink-3" strokeWidth={1} vectorEffect="non-scaling-stroke" />}
        </svg>
        {h && (
          <div className="pointer-events-none absolute -top-2 z-10 rounded-md border border-line bg-surface px-2.5 py-1.5 text-[12px] whitespace-nowrap shadow-md"
            style={{ left: `clamp(70px, ${pct(h.at)}, calc(100% - 70px))`, transform: 'translate(-50%, -100%)' }}>
            <div className="font-medium text-ink">{readoutClock.format(h.at)}</div>
            <div className="flex items-center gap-1.5 text-ink-2"><span className="size-2 rounded-full bg-chart-down" aria-hidden />Download {formatRate(h.rx)}</div>
            <div className="flex items-center gap-1.5 text-ink-2"><span className="size-2 rounded-full bg-chart-up" aria-hidden />Upload {formatRate(h.tx)}</div>
          </div>
        )}
      </div>
      <div className="relative mt-1 h-4 text-[11px] text-ink-3 tabular-nums" aria-hidden>
        {ticks.map((t) => <span key={t} className="absolute -translate-x-1/2" style={{ left: pct(t) }}>{tickClock.format(t)}</span>)}
      </div>
    </div>
  )
}

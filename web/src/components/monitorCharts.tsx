import { useState } from 'react'
import { niceTicks } from '../lib/scale'
import { nearest, readoutClock, runs, tickClock, timeTicks } from '../lib/timeAxis'

/** One slice or series: its name, value(s) and colour token. */
export interface Slice { key: string; label: string; value: number; color: string }

/**
 * A donut for a few parts of one whole, with the total in the middle and a
 * legend that names each part with its count. Hover a part for its share.
 */
export function Donut({ parts, center, caption, size = 168 }: { parts: Slice[]; center: React.ReactNode; caption: string; size?: number }) {
  const [hover, setHover] = useState<string | null>(null)
  const total = parts.reduce((n, p) => n + p.value, 0)
  const r = 15.9155 // a circle of circumference 100
  let offset = 25
  return (
    <div className="flex flex-wrap items-center gap-6">
      <div className="relative" style={{ width: size, height: size }}>
        <svg viewBox="0 0 36 36" width={size} height={size} role="img" aria-label={`${caption}: ${parts.map((p) => `${p.label} ${p.value}`).join(', ')}`}>
          <circle cx="18" cy="18" r={r} fill="none" stroke="var(--track)" strokeWidth="3.2" />
          {total > 0 && parts.filter((p) => p.value > 0).map((p) => {
            const len = (p.value / total) * 100
            const gap = parts.filter((x) => x.value > 0).length > 1 ? 0.8 : 0
            const el = (
              <circle key={p.key} cx="18" cy="18" r={r} fill="none" stroke={p.color} strokeWidth={hover === p.key ? 4.2 : 3.2}
                strokeDasharray={`${Math.max(len - gap, 0.1)} ${100 - Math.max(len - gap, 0.1)}`} strokeDashoffset={offset}
                onMouseEnter={() => setHover(p.key)} onMouseLeave={() => setHover(null)} className="cursor-default transition-[stroke-width]">
                <title>{`${p.label}: ${p.value} (${Math.round(len)}%)`}</title>
              </circle>
            )
            offset -= len
            return el
          })}
        </svg>
        <div className="pointer-events-none absolute inset-0 grid place-items-center text-center">{center}</div>
      </div>
      <ul className="space-y-2">
        {parts.map((p) => (
          <li key={p.key} className={`flex items-center gap-2 text-[13px] ${hover && hover !== p.key ? 'opacity-50' : ''}`} onMouseEnter={() => setHover(p.key)} onMouseLeave={() => setHover(null)}>
            <span aria-hidden className="size-2.5 rounded-[3px]" style={{ backgroundColor: p.color }} />
            <span className="text-ink-2">{p.label}</span>
            <span className="ml-auto pl-4 font-semibold text-ink tabular-nums">{p.value}</span>
          </li>
        ))}
      </ul>
    </div>
  )
}

export interface Series { key: string; label: string; color: string; values: (number | null)[] }

/**
 * Lines over time on one axis. Readings sit at the time they were taken, over a
 * fixed window ending at the latest one, so the chart is true to the clock: a
 * missed reading leaves a gap instead of squeezing time together. Ticks fall on
 * round Sri Lanka times; a crosshair shows every series at the reading nearest the pointer.
 */
export function LineChart({ series, times, format, tickFormat = format, height = 180, caption, windowMs = 15 * 60_000, gapMs = 25_000, tickMs = 5 * 60_000 }: {
  series: Series[]; times: number[]; format: (v: number) => string; tickFormat?: (v: number) => string; height?: number; caption: string
  windowMs?: number; gapMs?: number; tickMs?: number
}) {
  const [at, setAt] = useState<number | null>(null)
  const w = 600
  const pad = { l: 78, r: 12, t: 10, b: 22 }
  const n = times.length
  if (n < 2) return <p className="grid place-items-center text-[14px] text-ink-3" style={{ height }}>Collecting samples…</p>
  const end = times[n - 1]
  const start = end - windowMs
  const all = series.flatMap((s) => s.values.filter((v, i): v is number => v != null && times[i] >= start))
  const ticks = niceTicks(Math.max(...all, 0)) // round steps: 0, 200, 400, 600 Mbps
  const max = ticks[ticks.length - 1]
  const x = (t: number) => pad.l + ((t - start) / windowMs) * (w - pad.l - pad.r)
  const y = (v: number) => pad.t + (1 - v / max) * (height - pad.t - pad.b)
  const path = (vals: (number | null)[]) => runs(times, vals, gapMs).map((r) => r.filter((p) => p.t >= start)
    .map((p, i) => `${i ? 'L' : 'M'}${x(p.t).toFixed(1)},${y(p.v).toFixed(1)}`).join('')).join('')
  const move = (e: React.MouseEvent<SVGSVGElement>) => {
    const box = e.currentTarget.getBoundingClientRect()
    const t = start + ((((e.clientX - box.left) / box.width) * w - pad.l) / (w - pad.l - pad.r)) * windowMs
    setAt(nearest(times, t))
  }
  return (
    <div className="relative">
      <svg viewBox={`0 0 ${w} ${height}`} className="w-full" role="img" aria-label={caption} onMouseMove={move} onMouseLeave={() => setAt(null)}>
        {ticks.map((t) => (
          <g key={t}>
            <line x1={pad.l} x2={w - pad.r} y1={y(t)} y2={y(t)} stroke="var(--line)" strokeWidth="1" />
            <text x={pad.l - 8} y={y(t) + 4} textAnchor="end" fontSize="11" fill="var(--ink-3)">{tickFormat(t)}</text>
          </g>
        ))}
        {timeTicks(start, end, tickMs).map((t) => (
          <text key={t} x={x(t)} y={height - 4} textAnchor="middle" fontSize="11" fill="var(--ink-3)">{tickClock.format(t)}</text>
        ))}
        {series.map((s) => <path key={s.key} d={path(s.values)} fill="none" stroke={s.color} strokeWidth="2" strokeLinejoin="round" strokeLinecap="round" />)}
        {at != null && <>
          <line x1={x(times[at])} x2={x(times[at])} y1={pad.t} y2={height - pad.b} stroke="var(--ink-3)" strokeWidth="1" strokeDasharray="3 3" />
          {series.map((s) => s.values[at] != null && <circle key={s.key} cx={x(times[at])} cy={y(s.values[at]!)} r="4" fill={s.color} stroke="var(--surface)" strokeWidth="2" />)}
        </>}
      </svg>
      {at != null && (
        <div className="pointer-events-none absolute top-1 right-2 rounded-md border border-line bg-surface px-2.5 py-1.5 text-[12.5px] shadow-sm">
          <div className="text-ink-3">{readoutClock.format(times[at])}</div>
          {series.map((s) => <div key={s.key} className="flex items-center gap-2"><span className="size-2 rounded-full" style={{ backgroundColor: s.color }} />{s.label}: <span className="font-medium tabular-nums">{s.values[at] == null ? '—' : format(s.values[at]!)}</span></div>)}
        </div>
      )}
      <div className="mt-1 flex gap-4 text-[12.5px] text-ink-2">
        {series.map((s) => <span key={s.key} className="flex items-center gap-1.5"><span className="h-0.5 w-4 rounded" style={{ backgroundColor: s.color }} />{s.label}</span>)}
      </div>
    </div>
  )
}

/** A share of something, coloured by how close it is to full, with its label. */
export function UseBar({ label, pct, detail }: { label: string; pct: number; detail: string }) {
  const tone = pct >= 90 ? 'var(--danger)' : pct >= 75 ? 'var(--meter-warning)' : 'var(--ok)'
  const word = pct >= 90 ? 'Nearly full' : pct >= 75 ? 'Filling' : ''
  return (
    <div title={`${label}: ${pct.toFixed(0)}% · ${detail}`}>
      <div className="mb-1 flex items-baseline justify-between gap-3 text-[14px]">
        <span className="truncate text-ink">{label}</span>
        <span className="shrink-0 text-ink-2 tabular-nums">{word && <span className={pct >= 90 ? 'text-danger' : 'text-warn'}>{word} · </span>}{pct.toFixed(0)}%</span>
      </div>
      <div className="h-2.5 rounded-full bg-track"><div className="h-2.5 rounded-full" style={{ width: `${Math.max(Math.min(pct, 100), 1.5)}%`, backgroundColor: tone }} /></div>
      <div className="mt-0.5 text-[12px] text-ink-3">{detail}</div>
    </div>
  )
}

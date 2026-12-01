import { formatCount } from '../../lib/format'
import type { FirewallLive } from '../../lib/types'
import { formatRate, share } from '../firewall/format'
import { Traffic } from './MonitorPanels'
import type { TrafficPoint } from './useMonitorData'

/** A count with what it is out of, coloured by how many are down. */
function Count({ label, value, of, hint }: { label: string; value: number; of?: number; hint?: string }) {
  const tone = of == null || of === 0 ? 'text-ink' : value === of ? 'text-ok' : value === 0 ? 'text-danger' : 'text-warn'
  return (
    <div className="min-w-0 rounded-lg bg-surface-2 px-2.5 py-1.5">
      <div className="truncate text-[11px] text-ink-3">{label}</div>
      <div className="flex items-baseline gap-1 tabular-nums">
        <span className={`text-[20px] leading-tight font-semibold ${tone}`}>{formatCount(value)}</span>
        {of != null && <span className="text-[11.5px] text-ink-3">/ {of}</span>}
      </div>
      {hint && <div className="truncate text-[11px] text-ink-3">{hint}</div>}
    </div>
  )
}

/** CPU or memory as a short bar: blue, amber from 70%, red from 85%. */
function Load({ label, pct }: { label: string; pct: number | null }) {
  const fill = pct == null ? '' : pct >= 85 ? 'var(--danger)' : pct >= 70 ? 'var(--meter-warning)' : 'var(--accent)'
  return (
    <div className="min-w-0">
      <div className="flex items-baseline justify-between text-[12px]"><span className="text-ink-2">{label}</span><span className="font-semibold text-ink tabular-nums">{pct == null ? '—' : `${pct}%`}</span></div>
      <div role="meter" aria-label={label} aria-valuenow={pct ?? 0} aria-valuemin={0} aria-valuemax={100} className="mt-1 h-2 rounded-full bg-track">
        {pct != null && <div className="h-2 rounded-full" style={{ width: `${Math.max(pct, 2)}%`, backgroundColor: fill }} />}
      </div>
    </div>
  )
}

/** Each WAN line once: up or down, traffic now, and download against its bandwidth (busiest first). */
function WanLines({ wans }: { wans: FirewallLive['interfaces'] }) {
  const rows = wans.map((i) => ({ i, name: i.link?.name || i.alias || i.name, pct: share(i.rxBps, i.link?.downMbps ?? (i.speedMbps || null)) }))
    .sort((a, b) => (b.pct ?? -1) - (a.pct ?? -1))
  if (rows.length === 0) return null
  return (
    <div className="border-t border-line px-1 pt-2">
      <div className="mb-1 text-[11.5px] font-medium text-ink-2">WAN lines <span className="font-normal text-ink-3">· {wans.filter((i) => i.up).length} of {wans.length} up</span></div>
      <ul className="space-y-1.5">
        {rows.map(({ i, name, pct }) => (
          <li key={i.name} className="text-[12px]">
            <div className="flex justify-between gap-2"><span className="truncate text-ink">{name}</span>
              <span className="shrink-0 text-ink-2 tabular-nums">{!i.up ? <span className="font-semibold text-danger">Down</span> : <>↓ {formatRate(i.rxBps)} · ↑ {formatRate(i.txBps)}{pct != null && <span className="text-ink-3"> · {pct.toFixed(0)}%</span>}</>}</span></div>
            <div className="h-1.5 rounded-full bg-track">{pct != null && i.up && <div className="h-1.5 rounded-full" style={{ width: `${Math.max(pct, 2)}%`, backgroundColor: pct >= 85 ? 'var(--danger)' : pct >= 70 ? 'var(--meter-warning)' : 'var(--chart-down)' }} />}</div>
          </li>
        ))}
      </ul>
    </div>
  )
}

/** The firewall in brief: who is on VPN, what is up, traffic now and load. Counts only, no names: it is on a wall. */
export function FirewallSummary({ fw }: { fw: FirewallLive }) {
  const wans = fw.interfaces.filter((i) => i.role === 'wan' || i.link)
  const sum = (k: 'rxBps' | 'txBps') => (wans.some((i) => i[k] != null) ? wans.reduce((n, i) => n + (i[k] ?? 0), 0) : null)
  const ssl = fw.vpnUsers.filter((u) => u.kind === 'ssl').length
  return (
    <div className="space-y-2">
      <div className="grid grid-cols-2 gap-2">
        <Count label="VPN users online" value={fw.vpnUsers.length} hint={`${ssl} SSL · ${fw.vpnUsers.length - ssl} IPsec`} />
        <Count label="IPsec tunnels up" value={fw.tunnels.filter((t) => t.phaseUp > 0).length} of={fw.tunnels.length} />
      </div>
      <div className="grid grid-cols-2 gap-2 rounded-lg bg-surface-2 px-3 py-1.5 text-[11.5px] text-ink-3">
        <div><div className="flex items-center gap-1.5"><span aria-hidden className="size-2 rounded-full bg-chart-down" />Download now</div><div className="text-[15px] font-semibold text-ink tabular-nums">{formatRate(sum('rxBps'))}</div></div>
        <div><div className="flex items-center gap-1.5"><span aria-hidden className="size-2 rounded-full bg-chart-up" />Upload now</div><div className="text-[15px] font-semibold text-ink tabular-nums">{formatRate(sum('txBps'))}</div></div>
      </div>
      <div className="grid grid-cols-2 gap-3 px-1">
        <Load label="CPU" pct={fw.cpu} />
        <Load label="Memory" pct={fw.memory} />
      </div>
      {fw.sessions != null && <div className="px-1 text-[11.5px] text-ink-3"><span className="font-medium text-ink-2 tabular-nums">{formatCount(fw.sessions)}</span> sessions open</div>}
      <WanLines wans={wans} />
    </div>
  )
}

/** WAN traffic over the last 15 minutes beside the firewall in brief. */
export function FirewallLivePanel({ points, fw }: { points: TrafficPoint[]; fw: FirewallLive }) {
  return (
    <div className="grid h-full min-h-0 gap-4 2xl:grid-cols-[minmax(0,1fr)_19rem]">
      <div className="min-w-0"><Traffic points={points} /></div>
      <div className="min-w-0"><FirewallSummary fw={fw} /></div>
    </div>
  )
}

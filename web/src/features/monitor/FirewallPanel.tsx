import { UseBar } from '../../components/monitorCharts'
import { formatCount } from '../../lib/format'
import type { FirewallLive } from '../../lib/types'
import { formatRate } from '../firewall/format'
import { Traffic } from './MonitorPanels'
import type { TrafficPoint } from './useMonitorData'

/** A count with what it is out of, coloured by how many are down. */
function Count({ label, value, of, hint }: { label: string; value: number; of?: number; hint?: string }) {
  const tone = of == null || of === 0 ? 'text-ink' : value === of ? 'text-ok' : value === 0 ? 'text-danger' : 'text-warn'
  return (
    <div className="rounded-lg bg-surface-2 px-3 py-2">
      <div className="text-[11.5px] text-ink-3">{label}</div>
      <div className="flex items-baseline gap-1 tabular-nums">
        <span className={`text-[22px] leading-tight font-semibold ${tone}`}>{formatCount(value)}</span>
        {of != null && <span className="text-[12px] text-ink-3">of {of} up</span>}
      </div>
      {hint && <div className="truncate text-[11.5px] text-ink-3">{hint}</div>}
    </div>
  )
}

/** The firewall in brief: who is on VPN, what is up, traffic now and load. Counts only, no names: it is on a wall. */
export function FirewallSummary({ fw }: { fw: FirewallLive }) {
  const wans = fw.interfaces.filter((i) => i.role === 'wan' || i.link)
  const sum = (k: 'rxBps' | 'txBps') => (wans.some((i) => i[k] != null) ? wans.reduce((n, i) => n + (i[k] ?? 0), 0) : null)
  const ssl = fw.vpnUsers.filter((u) => u.kind === 'ssl').length
  return (
    <div className="space-y-2.5">
      <Count label="VPN users online" value={fw.vpnUsers.length} hint={`${ssl} SSL · ${fw.vpnUsers.length - ssl} IPsec`} />
      <div className="grid grid-cols-2 gap-2">
        <Count label="WAN lines" value={wans.filter((i) => i.up).length} of={wans.length} />
        <Count label="IPsec tunnels" value={fw.tunnels.filter((t) => t.phaseUp > 0).length} of={fw.tunnels.length} />
      </div>
      <div className="grid grid-cols-2 gap-2 rounded-lg bg-surface-2 px-3 py-2 text-[12px] text-ink-3">
        <div><div className="flex items-center gap-1.5"><span aria-hidden className="size-2 rounded-full bg-chart-down" />Download now</div><div className="text-[16px] font-semibold text-ink tabular-nums">{formatRate(sum('rxBps'))}</div></div>
        <div><div className="flex items-center gap-1.5"><span aria-hidden className="size-2 rounded-full bg-chart-up" />Upload now</div><div className="text-[16px] font-semibold text-ink tabular-nums">{formatRate(sum('txBps'))}</div></div>
      </div>
      {fw.cpu != null && <UseBar label="CPU" pct={fw.cpu} detail="Last minute" />}
      {fw.memory != null && <UseBar label="Memory" pct={fw.memory} detail={fw.sessions == null ? 'In use' : `${formatCount(fw.sessions)} sessions open`} />}
    </div>
  )
}

/** WAN traffic over the last 15 minutes beside the firewall in brief. */
export function FirewallLivePanel({ points, fw }: { points: TrafficPoint[]; fw: FirewallLive }) {
  return (
    <div className="grid h-full min-h-0 gap-4 2xl:grid-cols-[minmax(0,1fr)_17rem]">
      <div className="min-w-0"><Traffic points={points} live={fw} /></div>
      <div className="min-w-0 overflow-hidden"><FirewallSummary fw={fw} /></div>
    </div>
  )
}

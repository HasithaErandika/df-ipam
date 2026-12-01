import { AlertTriangle, Cloud, Server, ShieldCheck, Wifi, type LucideIcon } from 'lucide-react'
import { formatCount } from '../../lib/format'
import type { Dashboard, Segment } from '../../lib/types'
import { attention } from '../network/segmentList'

const kinds: { kind: Segment['kind']; title: string; icon: LucideIcon; tint: string }[] = [
  { kind: 'dhcp', title: 'DHCP networks', icon: Wifi, tint: 'bg-accent-soft text-accent' },
  { kind: 'server', title: 'Server networks', icon: Server, tint: 'bg-ok-soft text-ok' },
  { kind: 'cloud', title: 'Cloud networks', icon: Cloud, tint: 'bg-surface-2 text-ink-2' },
  { kind: 'vpn', title: 'VPN client pools', icon: ShieldCheck, tint: 'bg-surface-2 text-ink-2' },
]

/** Every network by type, with what is online, registered and usable, as on the dashboard. */
export function NetworksByKind({ segments, d }: { segments: Segment[]; d: Dashboard }) {
  return (
    <div className="space-y-3">
    <div className="grid grid-cols-2 gap-2.5">
      {kinds.map(({ kind, title, icon: Icon, tint }) => {
        const rows = segments.filter((s) => s.kind === kind)
        const sum = (f: (s: Segment) => number) => rows.reduce((n, s) => n + f(s), 0)
        const needs = rows.filter((s) => attention(s)).length
        return (
          <div key={kind} className="rounded-lg border border-line p-3">
            <div className="flex items-center gap-2">
              <span aria-hidden className={`grid size-7 place-items-center rounded-md ${tint}`}><Icon size={14} /></span>
              <span className="min-w-0 flex-1 truncate text-[12px] text-ink-3">{title}</span>
              <span className="text-[18px] font-semibold text-ink tabular-nums">{formatCount(rows.length)}</span>
            </div>
            <dl className="mt-2 grid grid-cols-3 gap-1 text-center">
              {([['Online', sum((s) => s.online)], ['Registered', sum((s) => s.registered)], ['Usable', sum((s) => s.usableSize)]] as const).map(([k, v]) => (
                <div key={k} className="rounded-md bg-surface-2 py-1"><dt className="text-[10.5px] text-ink-3">{k}</dt><dd className="text-[13px] font-semibold text-ink tabular-nums">{formatCount(v)}</dd></div>
              ))}
            </dl>
            {needs > 0 && <p className="mt-1.5 flex items-center gap-1 text-[11.5px] text-warn"><AlertTriangle size={11} aria-hidden />{needs} need attention</p>}
          </div>
        )
      })}
    </div>
    <AddressSpace segments={segments} d={d} />
    </div>
  )
}

/** All networks together: what is online, how full the register is, and what nobody has approved. */
function AddressSpace({ segments, d }: { segments: Segment[]; d: Dashboard }) {
  const usable = segments.reduce((n, s) => n + s.usableSize, 0)
  const registered = segments.reduce((n, s) => n + s.registered, 0)
  const pct = usable ? (registered / usable) * 100 : 0
  const figures: [string, number, string][] = [['Online now', d.totals.online, 'text-ink'], ['Unknown devices', d.totals.unknownDevices, d.totals.unknownDevices ? 'text-warn' : 'text-ink'], ['New in the last hour', d.totals.newLastHour, 'text-ink']]
  return (
    <div className="rounded-lg border border-line p-3">
      <div className="grid grid-cols-3 gap-2 text-center">
        {figures.map(([k, v, tone]) => <div key={k} className="rounded-md bg-surface-2 py-1.5"><div className="truncate text-[10.5px] text-ink-3">{k}</div><div className={`text-[16px] font-semibold tabular-nums ${tone}`}>{formatCount(v)}</div></div>)}
      </div>
      <div className="mt-2.5 flex items-baseline justify-between text-[12px]"><span className="text-ink-2">Registered of usable addresses</span><span className="text-ink tabular-nums"><span className="font-semibold">{formatCount(registered)}</span> of {formatCount(usable)} · {pct.toFixed(pct < 10 ? 1 : 0)}%</span></div>
      <div className="mt-1 h-2 rounded-full bg-track"><div className="h-2 rounded-full bg-accent" style={{ width: `${Math.max(Math.min(pct, 100), 1)}%` }} /></div>
    </div>
  )
}

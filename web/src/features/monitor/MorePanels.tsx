import type { LinkDashboard, LinkSettings } from '../../lib/types'
import { formatMoney, linkStatuses, typeName } from '../links/labels'

const statusColor: Record<string, string> = { active: 'var(--ok)', pending: 'var(--meter-warning)', inactive: 'var(--line-strong)', terminated: 'var(--danger)' }

/** Network links: by status and type, providers and sites, and contracts. In service is the tile; tunnels up are in Firewall live. */
export function LinksSummary({ l, settings }: { l: LinkDashboard; settings?: LinkSettings }) {
  const types = [...l.byType].sort((a, b) => b.count - a.count).slice(0, 4)
  const max = Math.max(...types.map((t) => t.count), 1)
  return (
    <div className="space-y-3">
      <div>
        <div className="flex h-2.5 gap-[2px] overflow-hidden rounded-full bg-track" role="img" aria-label={l.byStatus.map((s) => `${linkStatuses[s.key]} ${s.count}`).join(', ')}>
          {l.byStatus.map((s) => <div key={s.key} title={`${linkStatuses[s.key]}: ${s.count}`} style={{ flex: s.count, backgroundColor: statusColor[s.key] }} />)}
        </div>
        <div className="mt-1.5 flex flex-wrap gap-x-3 gap-y-0.5 text-[11.5px] text-ink-2">
          {l.byStatus.map((s) => <span key={s.key} className="flex items-center gap-1"><span className="size-2 rounded-[2px]" style={{ backgroundColor: statusColor[s.key] }} />{linkStatuses[s.key]} {s.count}</span>)}
        </div>
      </div>
      <ul className="space-y-1.5">
        {types.map((t) => (
          <li key={t.key} className="text-[12.5px]">
            <div className="flex justify-between gap-2"><span className="truncate text-ink">{typeName(settings, t.key)}</span><span className="text-ink-2 tabular-nums">{t.count}</span></div>
            <div className="h-1.5 rounded-full bg-track"><div className="h-1.5 rounded-full bg-accent" style={{ width: `${(t.count / max) * 100}%` }} /></div>
          </li>
        ))}
      </ul>
      <div className="grid grid-cols-2 gap-3 border-t border-line pt-2 text-[12px]">
        {([['Top providers', l.byProvider], ['Sites', l.bySite]] as const).map(([title, list]) => (
          <div key={title} className="min-w-0">
            <div className="mb-1 font-medium text-ink-2">{title}</div>
            {list.length === 0 ? <div className="text-ink-3">None recorded</div>
              : [...list].sort((a, b) => b.count - a.count).slice(0, 3).map((x) => (
                <div key={x.key} className="flex justify-between gap-2"><span className="truncate text-ink">{x.label || x.key}</span><span className="text-ink-2 tabular-nums">{x.count}</span></div>
              ))}
          </div>
        ))}
      </div>
      {!l.commercialHidden && <p className="text-[12.5px] text-ink-2">Contracts ending in 90 days: <span className={`font-semibold ${l.totals.expiring ? 'text-warn' : 'text-ink'}`}>{l.totals.expiring}</span></p>}
      {!l.commercialHidden && (l.monthlyByCurrency ?? []).length > 0 && (
        <p className="border-t border-line pt-2 text-[12.5px] text-ink-2">Monthly cost: <span className="font-medium text-ink">{l.monthlyByCurrency!.map((m) => formatMoney(m.amount, m.currency)).join(' + ')}</span></p>
      )}
    </div>
  )
}

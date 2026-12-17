import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { Card, DataTable, EmptyState, ErrorState, Notice, SkeletonRows, Switch } from '../../components/ui'
import { ApiError, get } from '../../lib/api'
import { formatAgo, formatCount } from '../../lib/format'
import { ifaceColumns, tunnelColumns, tunnelState, vpnColumns } from './liveColumns'
import { firewallLive } from './liveData'
import { useLiveHistory } from './liveHistory'
import { LoadTile, UpTile, WanCard } from './LiveParts'

export { RateCell } from './LiveParts'

/** True when the answer means no firewall is connected, rather than a failure. */
export const notConnected = (e: unknown) => e instanceof ApiError && e.code === 'FIREWALL_NOT_CONNECTED'

/**
 * The live firewall data, shared by the Firewall page, each link's page and the
 * monitor. Without a connected firewall it stops asking instead of every 10 seconds.
 */
export const useFirewallLive = (enabled = true) => useQuery({
  queryKey: ['/network-links', 'firewall', 'live'], queryFn: () => get<unknown>('/firewall/live').then(firewallLive),
  refetchInterval: (q) => (notConnected(q.state.error) ? false : 10_000), enabled, retry: false,
})

/** A soft pulsing dot and when the firewall was last read. */
function LiveBadge({ at, fetching }: { at: string; fetching: boolean }) {
  return (
    <span className="inline-flex items-center gap-2 rounded-full border border-line bg-surface px-3 py-1 text-[12px] text-ink-2">
      <span className="relative flex size-2" aria-hidden>
        <span className={`absolute inline-flex size-full rounded-full bg-ok opacity-60 ${fetching ? 'animate-ping' : ''}`} />
        <span className="relative inline-flex size-2 rounded-full bg-ok" />
      </span>
      Live · updated {formatAgo(at)}
    </span>
  )
}

/** What the firewall says right now, refreshed every 10 seconds. Nothing is stored. */
export function LiveView() {
  const q = useFirewallLive()
  const history = useLiveHistory(q.data)
  const [all, setAll] = useState(false)
  if (q.isPending) return <Card><SkeletonRows rows={8} /></Card>
  if (q.isError) {
    return <Card>{notConnected(q.error)
      ? <EmptyState title="No firewall connected" body="An administrator connects the FortiGate in System > FortiGate, with its address and a read-only API token whose profile can read System, Network and VPN." />
      : <ErrorState error={q.error} onRetry={() => void q.refetch()} />}</Card>
  }
  const v = q.data
  const wans = v.interfaces.filter((i) => i.link || i.role === 'wan')
  const others = v.interfaces.filter((i) => !wans.includes(i))
  const tunnels = [...v.tunnels].sort((a, b) => Number(tunnelState(a) === 'up') - Number(tunnelState(b) === 'up'))
  const tunnelsUp = v.tunnels.filter((t) => t.phaseUp > 0).length
  const ssl = v.vpnUsers.filter((u) => u.kind === 'ssl').length
  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="min-w-0">
          <h2 className="truncate text-[15px] font-semibold text-ink">{v.firewall}</h2>
          <p className="text-[12px] text-ink-3">Read every 10 seconds while this page is open. Nothing here is stored.</p>
        </div>
        <LiveBadge at={v.at} fetching={q.isFetching} />
      </div>
      <div className="grid grid-cols-2 gap-3 md:grid-cols-3 xl:grid-cols-6">
        <UpTile label="WAN lines" up={wans.filter((i) => i.up).length} total={wans.length} hint="Internet and leased lines" />
        <UpTile label="IPsec tunnels" up={tunnelsUp} total={v.tunnels.length} hint="Site-to-site and dial-up" />
        <div className="rounded-md border border-line bg-surface px-4 py-3">
          <div className="text-[12px] font-medium text-ink-3">VPN users</div>
          <div className="mt-1 text-[22px] leading-none font-semibold text-ink tabular-nums">{formatCount(v.vpnUsers.length)}</div>
          <div className="mt-1.5 text-[12px] text-ink-3">{ssl} SSL · {v.vpnUsers.length - ssl} IPsec</div>
        </div>
        <LoadTile label="CPU" pct={v.cpu} hint="Last minute" />
        <LoadTile label="Memory" pct={v.memory} />
        <div className="rounded-md border border-line bg-surface px-4 py-3">
          <div className="text-[12px] font-medium text-ink-3">Sessions</div>
          <div className="mt-1 text-[22px] leading-none font-semibold text-ink tabular-nums">{v.sessions == null ? '—' : formatCount(v.sessions)}</div>
          <div className="mt-1.5 text-[12px] text-ink-3">Open connections</div>
        </div>
      </div>
      {v.problems.length > 0 && <Notice tone="warn">Not everything could be read: {v.problems.join(' · ')}. Check the API token's admin profile.</Notice>}
      <section className="space-y-2">
        <h3 className="text-[13px] font-semibold text-ink">WAN lines <span className="font-normal text-ink-3">· download is what the firewall receives; bars and the dashed line are the line's bandwidth</span></h3>
        {wans.length
          ? <div className="grid gap-3 lg:grid-cols-2">{wans.map((i) => <WanCard key={i.name} i={i} samples={history[i.name] ?? []} />)}</div>
          : <Card><EmptyState title="No WAN interfaces" body="The firewall reports no interface with the WAN role, and none is recorded as a network link." /></Card>}
      </section>
      <Card title="IPsec tunnels" subtitle={v.tunnels.length ? `${tunnelsUp} of ${v.tunnels.length} up · down ones first` : undefined}>
        <DataTable columns={tunnelColumns} rows={tunnels} query={q} rowKey={(t) => t.name} empty={{ title: 'No IPsec tunnels on this firewall' }} />
      </Card>
      <Card title="VPN users" subtitle={`${v.vpnUsers.length} connected now over SSL or dial-up IPsec`}>
        <DataTable columns={vpnColumns} rows={v.vpnUsers} query={q} rowKey={(u) => u.kind + u.user + u.tunnelIp} empty={{ title: 'Nobody is connected over VPN' }} />
      </Card>
      <Card title="Other interfaces" subtitle={`${others.length} LAN, DMZ, VLAN and management interfaces`}
        action={<Switch id="fw-all" checked={all} onChange={setAll} label="Show" />}>
        {all
          ? <DataTable columns={ifaceColumns} rows={others} query={q} rowKey={(i) => i.name} empty={{ title: 'No other interfaces' }} />
          : <p className="px-4 py-3 text-[12.5px] text-ink-3">Hidden. Switch on Show to list them with their traffic.</p>}
      </Card>
    </div>
  )
}

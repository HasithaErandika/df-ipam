import { useQuery } from '@tanstack/react-query'
import { useNavigate } from 'react-router'
import { Card, EmptyState, ErrorState, Notice, SearchInput, Segmented, SkeletonRows, Stat, Switch } from '../../components/ui'
import { get } from '../../lib/api'
import { formatAgo, formatCount } from '../../lib/format'
import { useFilters } from '../../lib/listing'
import type { MapSegment } from '../../lib/types'
import { useFirewallLive } from '../firewall/LiveView'
import { groupSegments, nodeState } from './mapModel'
import { MapLegend, nodeMatches } from './MapNodes'
import { MapTree } from './MapTree'

const windows = [{ value: 'now', text: 'Connected now' }, { value: '24h', text: '24 h' }, { value: '7d', text: '7 days' }]
const views = [{ value: '', text: 'Devices' }, { value: 'types', text: 'By type' }]
const kinds = [{ value: '', text: 'All' }, { value: 'dhcp', text: 'DHCP' }, { value: 'server', text: 'Server' }, { value: 'cloud', text: 'Cloud' }, { value: 'vpn', text: 'VPN' }]

const needsAttention = (s: MapSegment) => s.nodes.some((n) => ['alerting', 'undecided'].includes(nodeState(n)))

/** Segments that pass the filters: type, attention, and a search on the segment or any address on it. */
function filterSegments(all: MapSegment[], kind: string, attention: boolean, q: string) {
  return all.filter((s) => (!kind || s.kind === kind) && (!attention || needsAttention(s))
    && (!q || s.name.toLowerCase().includes(q) || s.network.includes(q) || String(s.vlan ?? '') === q || s.nodes.some((n) => nodeMatches(n, q))))
}

/**
 * The network as the scanner sees it, as a tree from left to right: what routes
 * each segment (the firewall interface that is its gateway, or a router known
 * by its MAC), then the segment, then every address seen on it. Evidence only,
 * and no cabling: the scanner never asks switches.
 */
export function NetworkMap() {
  const navigate = useNavigate()
  const f = useFilters(['seen', 'show', 'kind', 'q', 'attention'] as const)
  const seen = f.values.seen || 'now'
  const q = useQuery({ queryKey: ['/discovery', 'map', seen], queryFn: () => get<MapSegment[]>(`/discovery/map?seen=${seen}`), refetchInterval: 30_000 })
  const fw = useFirewallLive()
  if (q.isPending) return <Card><SkeletonRows rows={8} /></Card>
  if (q.isError) return <Card><ErrorState error={q.error} onRetry={() => void q.refetch()} /></Card>
  if (q.data.length === 0) return <Card><EmptyState title="No segments yet" body="Add each network in Network setup > Segments and scan it: the map draws what the scanner sees." /></Card>
  const text = f.values.q.trim().toLowerCase()
  const shown = filterSegments(q.data, f.values.kind, f.values.attention === '1', text)
  const groups = groupSegments(shown, fw.data ?? null)
  const nodes = shown.flatMap((s) => s.nodes)
  const count = (state: string) => nodes.filter((n) => nodeState(n) === state).length
  const findings = (kind: string) => () => void navigate(`/discovery?seen=${seen}&kind=${kind}`)
  return (
    <div className="space-y-4">
      <div className="grid grid-cols-2 gap-3 md:grid-cols-4">
        <Stat label="Segments" value={formatCount(shown.length)} hint={fw.data ? `Via ${fw.data.firewall}, read ${formatAgo(fw.data.at)}` : 'No firewall connected'} />
        <Stat label="Addresses seen" value={formatCount(shown.reduce((n, s) => n + s.total, 0))} hint={seen === 'now' ? 'Answering now' : `Within ${windows.find((w) => w.value === seen)?.text}`} />
        <Stat label="Unknown devices" value={formatCount(count('undecided'))} tone={count('undecided') ? 'warn' : undefined} onClick={findings('unknown')} />
        <Stat label="With open alerts" value={formatCount(count('alerting'))} tone={count('alerting') ? 'danger' : undefined} onClick={findings('alerting')} />
      </div>
      <Card>
        <div className="space-y-3 border-b border-line px-4 py-3">
          <div className="flex flex-wrap items-center gap-2">
            <SearchInput value={f.values.q} onChange={(v) => f.set('q', v)} placeholder="Find a segment, IP, MAC or name" />
            <Segmented label="Show" value={f.values.show} onChange={(v) => f.set('show', v)} options={views} />
            <Segmented label="Segment type" value={f.values.kind} onChange={(v) => f.set('kind', v)} options={kinds} />
            <Switch id="map-attention" checked={f.values.attention === '1'} onChange={(on) => f.set('attention', on ? '1' : '')} label="Needs attention only" />
            <div className="ml-auto"><Segmented label="Seen within" value={seen} onChange={(v) => f.set('seen', v === 'now' ? '' : v)} options={windows} /></div>
          </div>
          <MapLegend />
          <p className="text-[12px] text-ink-3">A logical map from scans: segments hang on the firewall interface that is their gateway, or on the router whose MAC answers there. It doesn’t show cabling or switch ports. Select an icon to see what was seen.</p>
        </div>
        {shown.length === 0
          ? <EmptyState title="Nothing matches" body="Change the search or the filters." />
          : <div className="space-y-8 p-4">{groups.map((g) => <MapTree key={g.key} g={g} view={f.values.show} q={text} />)}</div>}
      </Card>
      {nodes.length === 0 && shown.length > 0 && <Notice>Nothing answered in this window. Choose a longer window, or start a scan.</Notice>}
    </div>
  )
}

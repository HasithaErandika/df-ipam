import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Download, RefreshCw } from 'lucide-react'
import { Button, Card, DataTable, FilterBar, Notice, SearchInput, Segmented, Select } from '../../components/ui'
import { download, get, post } from '../../lib/api'
import { useDialogParam } from '../../lib/dialogParam'
import { formatAgo, formatCount } from '../../lib/format'
import { useFilters, usePagedList } from '../../lib/listing'
import { useCan } from '../../lib/session'
import type { VPNSession, VPNSummary } from '../../lib/types'
import { sessionColumns } from './vpnColumns'
import { VpnPerson } from './VpnPerson'

function Tile({ label, value, hint }: { label: string; value: string; hint: string }) {
  return (
    <div className="rounded-md border border-line bg-surface px-4 py-3">
      <div className="text-[12px] font-medium text-ink-3">{label}</div>
      <div className="mt-1 text-[22px] leading-none font-semibold text-ink tabular-nums">{value}</div>
      <div className="mt-1.5 text-[12px] text-ink-3">{hint}</div>
    </div>
  )
}

const periods = [
  { value: '', text: 'Any time' }, { value: '0', text: 'Today' }, { value: '7', text: 'Last 7 days' }, { value: '30', text: 'Last 30 days' }, { value: '90', text: 'Last 90 days' },
]

/** A date in Sri Lanka time, days ago, as YYYY-MM-DD. */
const daysAgo = (n: number) => new Date(Date.now() - n * 86_400_000).toLocaleDateString('en-CA', { timeZone: 'Asia/Colombo' })

/** Who is connected over VPN, and every session before: from where, to which address, when, for how long. */
export function VpnView() {
  const f = useFilters(['q', 'status', 'kind', 'period'] as const)
  const [person, setPerson] = useDialogParam('person')
  const summary = useQuery({ queryKey: ['/vpn/summary'], queryFn: () => get<VPNSummary>('/vpn/summary'), refetchInterval: 60_000 })
  const filters = { q: f.values.q, status: f.values.status, kind: f.values.kind, from: f.values.period ? daysAgo(Number(f.values.period)) : '' }
  const list = usePagedList<VPNSession>('/vpn/sessions', filters, { refetchInterval: 60_000 })
  const s = summary.data
  const qc = useQueryClient()
  const canRead = useCan('vpn:read')
  const readNow = useMutation({
    mutationFn: () => post('/vpn/read'), meta: { success: 'Read the VPN sessions from the FortiGate.' },
    onSuccess: () => { void qc.invalidateQueries({ queryKey: ['/vpn/sessions'] }); void qc.invalidateQueries({ queryKey: ['/vpn/summary'] }) },
  })
  const qs = new URLSearchParams(Object.entries(filters).filter(([, v]) => v)).toString()
  return (
    <div className="space-y-4">
      {s && !s.reader.lastRun && !s.oldest && <Notice tone="neutral">The history starts once the FortiGate is connected and its scheduled read is on (System › FortiGate). Sessions are then read every {s.everyMinutes} minutes.</Notice>}
      {s?.reader.error && <Notice tone="danger">The last VPN read failed: {s.reader.error}. Sessions stay as they were until a read works again.{canRead && <> <button type="button" className="cursor-pointer font-medium underline" onClick={() => readNow.mutate()}>Retry now</button></>}</Notice>}
      <div className="grid grid-cols-2 gap-3 md:grid-cols-3 xl:grid-cols-5">
        <Tile label="Connected now" value={s ? formatCount(s.active) : '—'} hint={s ? `${s.activeSsl} SSL · ${s.activeIpsec} IPsec` : 'Loading…'} />
        <Tile label="People today" value={s ? formatCount(s.peopleToday) : '—'} hint={s ? `${formatCount(s.sessionsToday)} sessions since midnight` : ''} />
        <Tile label="People this week" value={s ? formatCount(s.people7d) : '—'} hint={s ? `${formatCount(s.sessions7d)} sessions in 7 days` : ''} />
        <Tile label="Average session" value={s ? `${Math.round(s.avgMinutes7d)} min` : '—'} hint="Ended sessions, last 7 days" />
        <Tile label="Last read" value={s?.reader.lastOk ? formatAgo(s.reader.lastOk) : '—'} hint={s ? `Every ${s.everyMinutes} min, ended within that` : ''} />
      </div>
      <Card title="Sessions" subtitle="Usernames and groups as the FortiGate gives them. Connected first, then the newest. Select a user for their history."
        action={<div className="flex gap-2">
          {canRead && <Button busy={readNow.isPending} onClick={() => readNow.mutate()}><RefreshCw size={14} aria-hidden />Read now</Button>}
          <Button onClick={() => void download(`/vpn/sessions/export?format=xlsx${qs ? `&${qs}` : ''}`, 'vpn-sessions.xlsx')}><Download size={14} aria-hidden />Export</Button>
        </div>}>
        <FilterBar active={f.active} onClear={f.clear}>
          <SearchInput value={f.values.q} onChange={(v) => f.set('q', v)} placeholder="Username, group, public or tunnel address, tunnel" className="w-80 max-sm:w-full" />
          <Segmented label="Status" value={f.values.status} onChange={(v) => f.set('status', v)}
            options={[{ value: '', text: 'All' }, { value: 'active', text: 'Connected' }, { value: 'ended', text: 'Ended' }]} />
          <Segmented label="VPN" value={f.values.kind} onChange={(v) => f.set('kind', v)}
            options={[{ value: '', text: 'Both' }, { value: 'ssl', text: 'SSL' }, { value: 'ipsec', text: 'IPsec' }]} />
          <Select aria-label="Period" value={f.values.period} onChange={(e) => f.set('period', e.target.value)}>
            {periods.map((p) => <option key={p.value} value={p.value}>{p.text}</option>)}
          </Select>
        </FilterBar>
        <DataTable columns={sessionColumns(setPerson)} rows={list.rows} query={list.query} rowKey={(r) => r.id} meta={list.meta} paging={list.paging}
          rowClassName={(r) => (r.active ? 'bg-ok-soft/30' : undefined)} filtered={{ active: f.active, clear: f.clear }}
          empty={{ title: 'No VPN sessions recorded yet', body: 'Sessions appear here a few minutes after people connect, once the FortiGate schedule is on.' }} />
      </Card>
      {person && <VpnPerson user={person} onClose={() => setPerson(null)} />}
    </div>
  )
}

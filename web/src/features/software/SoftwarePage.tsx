import { useQuery } from '@tanstack/react-query'
import { FileSpreadsheet, RefreshCw, ScanSearch } from 'lucide-react'
import { useState } from 'react'
import { Button, Card, DataTable, ErrorState, FilterBar, Modal, Notice, PageHeader, PathTabs, SearchInput, Segmented, Select, SkeletonRows, toast } from '../../components/ui'
import { download, errorMessage, get } from '../../lib/api'
import { useDialogParam } from '../../lib/dialogParam'
import { formatAgo, formatCount } from '../../lib/format'
import { useFilters, usePagedList } from '../../lib/listing'
import { useCan } from '../../lib/session'
import { useRouteTab } from '../../lib/tabs'
import type { SoftwareCategory, SoftwareHit, SoftwareRead, SoftwareServer, SoftwareSummary } from '../../lib/types'
import { ReadDialog, type Target } from './ReadDialog'
import { hitColumns, serverColumns } from './softwareColumns'
import { SoftwareReport } from './SoftwareReport'
import { kindNames } from './kinds'

function Tile({ label, value, hint, tone }: { label: string; value: string; hint: string; tone?: string }) {
  return (
    <div className="rounded-md border border-line bg-surface px-4 py-3">
      <div className="text-[12px] font-medium text-ink-3">{label}</div>
      <div className={`mt-1 text-[22px] leading-none font-semibold tabular-nums ${tone ?? 'text-ink'}`}>{value}</div>
      <div className="mt-1.5 text-[12px] text-ink-3">{hint}</div>
    </div>
  )
}

/** Downloads a list as an Excel file, with the filters it shows. */
function ExcelButton({ path, filters, name }: { path: string; filters: Record<string, string>; name: string }) {
  const [busy, setBusy] = useState(false)
  const qs = new URLSearchParams(Object.entries({ ...filters, format: 'xlsx' }).filter(([, v]) => v)).toString()
  const save = async () => {
    setBusy(true)
    try {
      await download(`${path}?${qs}`, `${name}.xlsx`)
      toast.success('Exported to Excel.')
    } catch (e) {
      toast.error(errorMessage(e))
    } finally {
      setBusy(false)
    }
  }
  return <Button busy={busy} onClick={() => void save()}>{!busy && <FileSpreadsheet size={14} aria-hidden />}Export to Excel</Button>
}

/** One server's last read, in a dialog. */
function ServerSoftware({ id, canEdit, onRead, onClose }: { id: string; canEdit: boolean; onRead: (t: Target) => void; onClose: () => void }) {
  const read = useQuery({ queryKey: ['/ip-addresses', id, 'software'], queryFn: () => get<SoftwareRead | null>(`/ip-addresses/${id}/software`) })
  const s = read.data
  const title = s?.facts?.hostname || 'Installed software'
  return (
    <Modal open onClose={onClose} size="lg" title={title} subtitle={s ? s.os : undefined}
      footer={<>
        <Button variant="ghost" onClick={onClose}>Close</Button>
        {s && <ExcelButton path="/software/packages/export" filters={{ serverId: id }} name={`software-${(s.facts?.hostname || id).toLowerCase()}`} />}
        {canEdit && <Button variant="primary" onClick={() => onRead({ id, ip: '', name: title })}><RefreshCw size={14} aria-hidden />{s ? 'Read again' : 'Read now'}</Button>}
      </>}>
      {read.isPending ? <SkeletonRows rows={6} /> : read.isError ? <ErrorState error={read.error} onRetry={() => void read.refetch()} />
        : s ? <SoftwareReport s={s} prefix="d" /> : <Notice tone="neutral">This server hasn't been read yet.{canEdit ? ' Read it with an account that can sign in over SSH.' : ''}</Notice>}
    </Modal>
  )
}

function ServersTab({ canEdit, open, readMany }: { canEdit: boolean; open: (id: string) => void; readMany: (t: Target[]) => void }) {
  const f = useFilters(['q', 'state'] as const)
  const list = usePagedList<SoftwareServer>('/software/servers', { q: f.values.q, state: f.values.state })
  const [picked, setPicked] = useState<Map<string, Target>>(new Map())
  const toggle = (s: SoftwareServer) => setPicked((m) => { const n = new Map(m); if (n.has(s.id)) n.delete(s.id); else n.set(s.id, { id: s.id, ip: s.ip, name: s.name || s.hostname }); return n })
  return (
    <Card title="Servers" subtitle="Every server that can be read: Server entries, and addresses on server or cloud networks. The most recently read first, then those never read. Select a server for its full list."
      action={<div className="flex gap-2">
        {canEdit && picked.size > 0 && <Button variant="primary" onClick={() => { readMany([...picked.values()]); setPicked(new Map()) }}>Read {picked.size} selected</Button>}
        <ExcelButton path="/software/servers/export" filters={{ q: f.values.q, state: f.values.state }} name="software-servers" />
      </div>}>
      <FilterBar active={f.active} onClear={f.clear}>
        <SearchInput value={f.values.q} onChange={(v) => f.set('q', v)} placeholder="Name, IP, host name, system or network" className="w-80 max-sm:w-full" />
        <Segmented label="State" value={f.values.state} onChange={(v) => f.set('state', v)} options={[{ value: '', text: 'All' }, { value: 'unread', text: 'Never read' },
          { value: 'stale', text: 'Out of date' }, { value: 'changed', text: 'Changed' }, { value: 'read', text: 'Read' }]} />
      </FilterBar>
      <DataTable columns={serverColumns((s) => open(s.id), canEdit ? { has: (id) => picked.has(id), toggle } : undefined)} rows={list.rows} query={list.query}
        rowKey={(s) => s.id} meta={list.meta} paging={list.paging} filtered={{ active: f.active, clear: f.clear }}
        empty={{ title: 'No servers to read', body: 'Register servers in Servers (type Server), or add server networks in Network setup.' }} />
    </Card>
  )
}

function FindTab({ open }: { open: (id: string) => void }) {
  const f = useFilters(['q', 'version', 'kind', 'category'] as const)
  const list = usePagedList<SoftwareHit>('/software/packages', { q: f.values.q, version: f.values.version, kind: f.values.kind, category: f.values.category })
  const cats = useQuery({ queryKey: ['/software/categories'], queryFn: () => get<SoftwareCategory[]>('/software/categories') })
  return (
    <Card title="All software" subtitle="Everything read on every server, by name. Search to see which servers have a program, and which version: Kaspersky, OpenSSL, SQL Server, Java…"
      action={<ExcelButton path="/software/packages/export" filters={{ q: f.values.q, version: f.values.version, kind: f.values.kind, category: f.values.category }} name="software" />}>
      <FilterBar active={f.active} onClear={f.clear}>
        <SearchInput value={f.values.q} onChange={(v) => f.set('q', v)} placeholder="Software or publisher" className="w-80 max-sm:w-full" />
        <SearchInput value={f.values.version} onChange={(v) => f.set('version', v)} placeholder="Version contains" className="w-40" />
        <Select aria-label="Category" value={f.values.category} onChange={(e) => f.set('category', e.target.value)}>
          <option value="">Every category</option>
          {(cats.data ?? []).map((c) => <option key={c.category} value={c.category}>{c.category} ({formatCount(c.items)} on {c.servers} server{c.servers === 1 ? '' : 's'})</option>)}
        </Select>
        <Select aria-label="Found in" value={f.values.kind} onChange={(e) => f.set('kind', e.target.value)}>
          <option value="">Found anywhere</option>
          {(['program', 'package', 'manual', 'role', 'snap', 'flatpak'] as const).map((k) => <option key={k} value={k}>{kindNames[k]}</option>)}
        </Select>
      </FilterBar>
      <DataTable columns={hitColumns(open)} rows={list.rows} query={list.query} rowKey={(h) => `${h.id}\t${h.kind}\t${h.name}\t${h.version}`} meta={list.meta} paging={list.paging}
        pageSizes={[25, 50, 100, 200]} filtered={{ active: f.active, clear: f.clear }}
        empty={{ title: 'No software read yet', body: 'Read a server in the Servers tab, or with Read a server above, and its software is listed here.' }} />
    </Card>
  )
}

/** Installed software on the servers, read over SSH when someone asks, and searchable across all of them. */
export function SoftwarePage() {
  const tab = useRouteTab(['servers', 'find'])
  const canEdit = useCan('inventory:edit')
  const [openId, setOpen] = useDialogParam('server')
  const [reading, setReading] = useState<Target[] | null>(null)
  const summary = useQuery({ queryKey: ['/software/summary'], queryFn: () => get<SoftwareSummary>('/software/summary') })
  const s = summary.data
  return <>
    <PageHeader title="Software" description="What is installed on each server: programs, packages and roles, read over SSH with an account you type each time (never stored). Each read records the system's details and what changed since the read before."
      actions={canEdit && <Button variant="primary" onClick={() => setReading([])}><ScanSearch size={14} aria-hidden />Read a server</Button>} />
    <div className="mb-4 grid grid-cols-2 gap-3 md:grid-cols-3 xl:grid-cols-5">
      <Tile label="Servers" value={s ? formatCount(s.servers) : '—'} hint="That can be read" />
      <Tile label="Read" value={s ? formatCount(s.read) : '—'} hint={s?.lastRead ? `Last ${formatAgo(s.lastRead)}` : 'None yet'} tone="text-ok" />
      <Tile label="Never read" value={s ? formatCount(s.servers - s.read) : '—'} hint="Read them to see their software" tone={s && s.servers - s.read > 0 ? 'text-warn' : undefined} />
      <Tile label="Out of date" value={s ? formatCount(s.stale) : '—'} hint="Read over 30 days ago" />
      <Tile label="Items recorded" value={s ? formatCount(s.packages) : '—'} hint={s ? `${s.changed} servers changed at their last read` : ''} />
    </div>
    <PathTabs base="/software" tabs={[{ key: 'servers', label: 'Servers' }, { key: 'find', label: 'All software' }]} />
    {tab === 'servers' ? <ServersTab canEdit={canEdit} open={setOpen} readMany={setReading} /> : <FindTab open={setOpen} />}
    {openId && <ServerSoftware id={openId} canEdit={canEdit} onClose={() => setOpen(null)} onRead={(t) => { setOpen(null); setReading([t]) }} />}
    {reading && <ReadDialog initial={reading} onClose={() => setReading(null)} />}
  </>
}

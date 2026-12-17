import { useState } from 'react'
import { Badge, DataTable, Details, FilterBar, SearchInput, Select, type Column } from '../../components/ui'
import { formatAgo, formatDateTime } from '../../lib/format'
import { useLocalPages } from '../../lib/paging'
import type { SoftwareItem, SoftwareKind, SoftwareRead } from '../../lib/types'
import { formatDuration } from '../firewall/format'
import { Section } from '../shared/DetailParts'
import { categoryTone, kindHints, kindNames, kindOf, methodName, sourceNames } from './kinds'

const columns = (source: string): Column<SoftwareItem>[] => [
  { key: 'name', header: 'Name', cell: (p) => <span className="font-medium break-all text-ink">{p.name}</span> },
  { key: 'category', header: 'Category', cell: (p) => <Badge tone={categoryTone(p.category)}>{p.category || 'Other'}</Badge> },
  { key: 'version', header: 'Version', cell: (p) => (p.version ? <span className="font-mono text-[12.5px] break-all">{p.version}</span> : <span className="text-ink-3">—</span>) },
  { key: 'kind', header: 'Found in', hideBelow: 'lg', cell: (p) => { const k = kindOf(p.kind, source); return <span title={kindHints[k]}><Badge tone={k === 'package' || k === 'program' ? 'neutral' : 'accent'}>{kindNames[k]}</Badge></span> } },
  { key: 'publisher', header: 'Publisher', hideBelow: 'lg', cell: (p) => p.publisher || <span className="text-ink-3">—</span> },
]

/** The system's facts, as people read them. */
function facts(s: SoftwareRead): [string, React.ReactNode][] {
  const f = s.facts ?? {}
  const mem = Number(f.memoryMb)
  return [
    ['Operating system', s.os || f.os || 'Not reported'],
    ['Host name', f.hostname ? <span key="h">{f.hostname}{f.domain ? ` · ${f.domain}` : ''}</span> : null],
    ['Kernel or build', f.kernel || null],
    ['Architecture', f.arch || null],
    ['Processors', f.cpus ? `${f.cpus} logical` : null],
    ['Memory', mem ? `${(mem / 1024).toFixed(mem >= 10240 ? 0 : 1)} GB` : null],
    ['Up for', f.uptimeSeconds ? `${formatDuration(Number(f.uptimeSeconds))} at the read` : null],
    ['Read from', sourceNames[s.source] ?? 'No package manager found'],
    ['Read', <span key="r">{formatDateTime(s.readAt)} ({formatAgo(s.readAt)}){s.readBy ? ` by ${s.readBy}` : ''}, as {s.sshUser} over {methodName(s.method)} on port {s.sshPort}</span>],
    [s.method === 'winrm-https' ? 'Certificate' : 'SSH key', s.hostKey ? <span key="k" className="font-mono text-[12px] break-all">{s.hostKey}</span>
      : s.method === 'winrm' ? 'None: WinRM over HTTP has no server key (NTLM-encrypted)' : null],
  ]
}

/** What changed since the read before. */
function ChangesList({ s }: { s: SoftwareRead }) {
  const c = s.changes ?? {}
  if (!c.since) return <p className="text-[12.5px] text-ink-3">The first read of this server: nothing to compare with yet. The next read shows what was added, removed or updated.</p>
  const n = (c.added?.length ?? 0) + (c.removed?.length ?? 0) + (c.changed?.length ?? 0)
  if (n === 0) return <p className="text-[12.5px] text-ink-3">Nothing changed since the read on {formatDateTime(c.since)}.</p>
  return (
    <div className="space-y-2 text-[12.5px]">
      <p className="text-ink-2">Since the read on {formatDateTime(c.since)}:</p>
      {[['Added', c.added?.map((p) => `${p.name} ${p.version}`), 'ok'], ['Removed', c.removed?.map((p) => `${p.name} ${p.version}`), 'danger'],
        ['Updated', c.changed?.map((p) => `${p.name} ${p.from} → ${p.to}`), 'accent']].map(([label, list, tone]) => (list as string[] | undefined)?.length ? (
        <div key={label as string}>
          <div className="mb-1 font-medium text-ink">{label as string} ({(list as string[]).length})</div>
          <div className="flex max-h-40 flex-wrap gap-1 overflow-auto">{(list as string[]).map((x) => <Badge key={x} tone={tone as 'ok' | 'danger' | 'accent'}>{x}</Badge>)}</div>
        </div>) : null)}
    </div>
  )
}

/** Everything one software read found: the system, what changed, and every item, searchable. */
export function SoftwareReport({ s, prefix = 'sw' }: { s: SoftwareRead; prefix?: string }) {
  const [q, setQ] = useState('')
  const [kind, setKind] = useState('')
  const [category, setCategory] = useState('')
  const kinds = [...new Set(s.packages.map((p) => kindOf(p.kind, s.source)))]
  const counts = new Map<string, number>()
  for (const p of s.packages) counts.set(p.category || 'Other', (counts.get(p.category || 'Other') ?? 0) + 1)
  const categories = [...counts.entries()].sort((a, b) => b[1] - a[1])
  const shown = s.packages.filter((p) => (!kind || kindOf(p.kind, s.source) === kind) && (!category || (p.category || 'Other') === category)
    && (!q || `${p.name} ${p.version} ${p.publisher ?? ''}`.toLowerCase().includes(q.toLowerCase())))
  const active = (q ? 1 : 0) + (kind ? 1 : 0) + (category ? 1 : 0)
  const clear = () => { setQ(''); setKind(''); setCategory('') }
  const page = useLocalPages(shown, prefix, 25)
  const query = { isPending: false, isError: false, error: null, refetch: () => Promise.resolve() as never, isFetching: false, isPlaceholderData: false }
  return (
    <div className="space-y-5">
      <Section title="System"><Details items={facts(s)} /></Section>
      <Section title="Changes"><ChangesList s={s} /></Section>
      <Section title={`Installed software (${s.packageCount})`}>
        <div className="mb-2 flex flex-wrap gap-1.5" role="group" aria-label="Categories">
          {categories.map(([c, n]) => (
            <button key={c} type="button" aria-pressed={category === c} onClick={() => setCategory(category === c ? '' : c)}
              className={`cursor-pointer rounded-full border px-2.5 py-0.5 text-[12px] ${category === c ? 'border-accent bg-accent-soft text-accent' : 'border-line bg-surface text-ink-2 hover:border-accent'}`}>
              {c} <span className="tabular-nums text-ink-3">{n}</span></button>))}
        </div>
        <div className="rounded-md border border-line">
          <FilterBar active={active} onClear={clear}>
            <SearchInput value={q} onChange={setQ} placeholder="Name, version or publisher (Kaspersky, openssl…)" className="w-72 max-sm:w-full" />
            {kinds.length > 1 && <Select aria-label="Type" value={kind} onChange={(e) => setKind(e.target.value)}>
              <option value="">Found anywhere</option>
              {kinds.map((k) => <option key={k} value={k}>{kindNames[k as SoftwareKind]} ({s.packages.filter((p) => kindOf(p.kind, s.source) === k).length})</option>)}
            </Select>}
          </FilterBar>
          <DataTable columns={columns(s.source)} rows={page.rows} query={query} rowKey={(p) => `${p.kind}\t${p.name}\t${p.version}`} meta={page.meta} paging={page.paging}
            pageSizes={[25, 50, 100, 200]} filtered={{ active, clear }}
            empty={{ title: 'Nothing was listed', body: 'The account may not be allowed to list software, or the server has no package manager DF-Atlas knows.' }} />
        </div>
      </Section>
    </div>
  )
}

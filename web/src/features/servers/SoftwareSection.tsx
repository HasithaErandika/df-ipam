import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'
import { ApiError, get, post } from '../../lib/api'
import { Button, Details, ErrorState, Field, FormError, Input, Notice, SkeletonRows } from '../../components/ui'
import { Section, when } from '../shared/DetailParts'

interface Pkg { name: string; version: string; publisher?: string }
interface Software {
  os: string; source: string; packages: Pkg[]; packageCount: number
  sshUser: string; sshPort: number; hostKey: string; readAt: string; readBy: string
}

const sourceNames: Record<string, string> = { dpkg: 'Debian packages (dpkg)', rpm: 'RPM packages', apk: 'Alpine packages (apk)', windows: 'Windows installed programs' }

/** The username and password are kept only in this form, sent for one read, then cleared. */
function ReadForm({ id, last, onDone }: { id: string; last: Software | null; onDone: () => void }) {
  const qc = useQueryClient()
  const [form, setForm] = useState({ username: last?.sshUser ?? '', password: '', port: String(last?.sshPort ?? 22) })
  const read = useMutation({
    mutationFn: (trustNewKey: boolean) => post<Software>(`/ip-addresses/${id}/software`, { username: form.username, password: form.password, port: Number(form.port), trustNewKey }),
    meta: { inlineError: true, success: (_trust: boolean, s: Software) => `Read ${s.packageCount} installed package${s.packageCount === 1 ? '' : 's'}.` },
    onSettled: () => setForm((f) => ({ ...f, password: '' })),
    onSuccess: (s) => { qc.setQueryData(['/ip-addresses', id, 'software'], s); onDone() },
  })
  const keyChanged = read.error instanceof ApiError && read.error.code === 'SSH_HOST_KEY_CHANGED'
  const port = Number(form.port)
  const ok = form.username.trim() !== '' && form.password !== '' && Number.isInteger(port) && port >= 1 && port <= 65535
  const submit = (e: FormEvent) => { e.preventDefault(); if (ok) read.mutate(false) }
  return (
    <form onSubmit={submit} className="space-y-3 rounded-md border border-line p-3" autoComplete="off">
      <p className="text-[12.5px] text-ink-2">Signs in over SSH and lists installed software with read-only commands. The password is used for this read only: it is never stored.</p>
      <div className="grid gap-3 sm:grid-cols-[1fr_1fr_90px]">
        <Field label="Username" htmlFor="sw-user"><Input id="sw-user" value={form.username} autoComplete="off" onChange={(e) => setForm((f) => ({ ...f, username: e.target.value }))} /></Field>
        <Field label="Password" htmlFor="sw-pass"><Input id="sw-pass" type="password" value={form.password} autoComplete="new-password" onChange={(e) => setForm((f) => ({ ...f, password: e.target.value }))} /></Field>
        <Field label="Port" htmlFor="sw-port"><Input id="sw-port" inputMode="numeric" value={form.port} onChange={(e) => setForm((f) => ({ ...f, port: e.target.value }))} /></Field>
      </div>
      {keyChanged
        ? <Notice tone="danger">{read.error?.message} Type the password again to trust the new key.</Notice>
        : <FormError error={read.error} />}
      <div className="flex flex-wrap gap-2">
        {keyChanged
          ? <Button type="button" variant="danger" disabled={!ok} busy={read.isPending} onClick={() => read.mutate(true)}>Trust the new key and read</Button>
          : <Button type="submit" variant="primary" disabled={!ok} busy={read.isPending}>Read software</Button>}
        <Button type="button" variant="ghost" onClick={onDone}>Cancel</Button>
      </div>
    </form>
  )
}

function PackageList({ list }: { list: Pkg[] }) {
  const [q, setQ] = useState('')
  const shown = q ? list.filter((p) => `${p.name} ${p.version} ${p.publisher ?? ''}`.toLowerCase().includes(q.toLowerCase())) : list
  return (
    <div className="mt-3 space-y-2">
      <Input aria-label="Filter software" placeholder="Filter by name, version or publisher" value={q} onChange={(e) => setQ(e.target.value)} />
      <div className="max-h-72 overflow-auto rounded-md border border-line">
        <table className="w-full text-[12.5px]">
          <thead className="sticky top-0 bg-surface-2 text-left text-ink-3"><tr><th className="px-3 py-1.5 font-medium">Name</th><th className="px-3 py-1.5 font-medium">Version</th><th className="hidden px-3 py-1.5 font-medium sm:table-cell">Publisher</th></tr></thead>
          <tbody>
            {shown.map((p) => <tr key={`${p.name}\t${p.version}`} className="border-t border-line"><td className="px-3 py-1 break-all">{p.name}</td><td className="px-3 py-1 font-mono break-all">{p.version}</td><td className="hidden px-3 py-1 sm:table-cell">{p.publisher}</td></tr>)}
          </tbody>
        </table>
        {shown.length === 0 && <p className="px-3 py-4 text-center text-ink-3">Nothing matches.</p>}
      </div>
    </div>
  )
}

/** A server's installed software, read over SSH when someone asks. */
export function SoftwareSection({ id, canEdit }: { id: string; canEdit: boolean }) {
  const q = useQuery({ queryKey: ['/ip-addresses', id, 'software'], queryFn: () => get<Software | null>(`/ip-addresses/${id}/software`) })
  const [reading, setReading] = useState(false)
  const s = q.data ?? null
  return (
    <Section title="Installed software">
      {q.isPending ? <SkeletonRows rows={2} />
        : q.isError ? <ErrorState error={q.error} onRetry={() => void q.refetch()} />
        : <>
            {s ? <>
              <Details items={[
                ['Operating system', s.os || 'Not reported'],
                ['From', sourceNames[s.source] ?? 'No package manager found'],
                ['Packages', String(s.packageCount)],
                ['Read', <span key="r">{when(s.readAt)}{s.readBy ? ` by ${s.readBy}` : ''}, as {s.sshUser}</span>],
                ['SSH key', <span key="k" className="font-mono text-[12px] break-all">{s.hostKey}</span>],
              ]} />
              {s.packages.length > 0 && <PackageList list={s.packages} />}
            </> : <p className="text-[13px] text-ink-2">Not read yet.{canEdit ? ' Read it over SSH with an account on the server.' : ''}</p>}
            {canEdit && (reading
              ? <div className="mt-3"><ReadForm id={id} last={s} onDone={() => setReading(false)} /></div>
              : <Button className="mt-3" onClick={() => setReading(true)}>{s ? 'Read again' : 'Read software over SSH'}</Button>)}
          </>}
    </Section>
  )
}

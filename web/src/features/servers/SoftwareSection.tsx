import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'
import { ApiError, get, post } from '../../lib/api'
import { Button, ErrorState, Select, Field, FormError, Input, Notice, SkeletonRows } from '../../components/ui'
import { Link } from 'react-router'
import type { SoftwareRead } from '../../lib/types'
import { Section } from '../shared/DetailParts'
import { SoftwareReport } from '../software/SoftwareReport'
import { methods, sourceNames } from '../software/kinds'

type Software = SoftwareRead

/** What changed at the last read, in a few words. */
function changeText(s: Software): string {
  const c = s.changes ?? {}
  if (!c.since) return 'First read'
  const [a, r, u] = [c.added?.length ?? 0, c.removed?.length ?? 0, c.changed?.length ?? 0]
  return a + r + u ? `${a} added, ${r} removed, ${u} updated` : 'Nothing'
}

/** The username and password are kept only in this form, sent for one read, then cleared. */
function ReadForm({ id, last, onDone }: { id: string; last: Software | null; onDone: () => void }) {
  const qc = useQueryClient()
  const [form, setForm] = useState({ username: last?.sshUser ?? '', password: '', port: String(last?.sshPort ?? 22), method: last?.method ?? 'ssh' })
  const read = useMutation({
    mutationFn: (trustNewKey: boolean) => post<Software>(`/ip-addresses/${id}/software`, { username: form.username, password: form.password, port: Number(form.port), method: form.method, trustNewKey }),
    meta: { inlineError: true, success: (_trust: boolean, s: Software) => `Read ${s.packageCount} installed item${s.packageCount === 1 ? '' : 's'}.` },
    onSettled: () => setForm((f) => ({ ...f, password: '' })),
    onSuccess: (s) => {
      qc.setQueryData(['/ip-addresses', id, 'software'], s)
      void qc.invalidateQueries({ queryKey: ['/software/servers'] })
      void qc.invalidateQueries({ queryKey: ['/software/summary'] })
      void qc.invalidateQueries({ queryKey: ['/software/categories'] })
      void qc.invalidateQueries({ queryKey: ['/software/packages'] })
      onDone()
    },
  })
  const keyChanged = read.error instanceof ApiError && read.error.code === 'SSH_HOST_KEY_CHANGED'
  const port = Number(form.port)
  const ok = form.username.trim() !== '' && form.password !== '' && Number.isInteger(port) && port >= 1 && port <= 65535
  const submit = (e: FormEvent) => { e.preventDefault(); if (ok) read.mutate(false) }
  return (
    <form onSubmit={submit} className="space-y-3 rounded-md border border-line p-3" autoComplete="off">
      <p className="text-[12.5px] text-ink-2">Signs in and lists installed programs, packages and roles with read-only commands. The password is used for this read only: it is never stored.</p>
      <Field label="How to connect" htmlFor="sw-method" hint={methods.find((m) => m.value === form.method)?.hint}>
        <Select id="sw-method" value={form.method} onChange={(e) => {
          const m = methods.find((x) => x.value === e.target.value)!
          setForm((f) => ({ ...f, method: m.value, port: String(m.port) }))
        }}>{methods.map((m) => <option key={m.value} value={m.value}>{m.text} (port {m.port})</option>)}</Select>
      </Field>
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
            {canEdit && (reading
              ? <div className="mb-4"><ReadForm id={id} last={s} onDone={() => setReading(false)} /></div>
              : <Button className="mb-4" onClick={() => setReading(true)}>{s ? 'Read again' : 'Read software over SSH'}</Button>)}
            {s ? <>
              <p className="mb-3 text-[12.5px] text-ink-2">{s.packageCount} items from {sourceNames[s.source] ?? 'no package manager'} · changed since the read before: {changeText(s)} ·{' '}
                <Link className="font-medium text-accent hover:underline" to={`/software?server=${id}`}>Open on the Software page</Link></p>
              <SoftwareReport s={s} prefix="sw" />
            </> : <p className="text-[13px] text-ink-2">Not read yet.{canEdit ? ' Read it over SSH with an account on the server.' : ''}</p>}
          </>}
    </Section>
  )
}

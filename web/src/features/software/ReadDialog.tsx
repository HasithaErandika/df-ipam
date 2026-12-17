import { useQuery, useQueryClient } from '@tanstack/react-query'
import { CheckCircle2, CircleAlert, Loader2, X } from 'lucide-react'
import { useState, type FormEvent } from 'react'
import { Link } from 'react-router'
import { Button, Field, Input, Modal, Notice, SearchInput, Select, toast } from '../../components/ui'
import { ApiError, errorMessage, list, post } from '../../lib/api'
import type { ReadMethod, SoftwareRead, SoftwareServer } from '../../lib/types'
import { methods } from './kinds'

export type Target = Pick<SoftwareServer, 'id' | 'ip' | 'name'>

type Result = { state: 'waiting' | 'reading' | 'ok' | 'failed'; message?: string; keyChanged?: boolean }

const label = (t: Target) => (t.name ? `${t.name} · ${t.ip}` : t.ip)

/** Find servers by name or address, to add them to the read. */
function Picker({ chosen, onAdd }: { chosen: Target[]; onAdd: (t: Target) => void }) {
  const [q, setQ] = useState('')
  const found = useQuery({ queryKey: ['/software/servers', 'pick', q], queryFn: () => list<SoftwareServer>(`/software/servers?pageSize=8&q=${encodeURIComponent(q)}`) })
  const rows = (found.data?.data ?? []).filter((s) => !chosen.some((c) => c.id === s.id))
  const looksLikeIP = /^\d{1,3}(\.\d{1,3}){3}$/.test(q)
  return (
    <div className="space-y-2">
      <SearchInput value={q} onChange={setQ} placeholder="Type a server name or IP address" className="w-full" />
      <div className="max-h-52 overflow-auto rounded-md border border-line">
        {found.isPending ? <p className="px-3 py-3 text-[12.5px] text-ink-3">Searching…</p>
          : found.isError ? <p className="px-3 py-3 text-[12.5px] text-danger">{errorMessage(found.error)}</p>
          : rows.length === 0 ? <p className="px-3 py-3 text-[12.5px] text-ink-3">{looksLikeIP
            ? <>No server in the register at {q}. For safety, passwords are only sent to registered servers: <Link className="text-accent underline" to="/servers">register it as a Server</Link> first.</>
            : 'No matching server. Only Server entries, and addresses on server or cloud networks, can be read.'}</p>
          : rows.map((s) => (
            <button key={s.id} type="button" onClick={() => onAdd(s)} className="flex w-full cursor-pointer items-center justify-between gap-3 border-b border-line px-3 py-2 text-left last:border-0 hover:bg-surface-2">
              <span className="min-w-0"><span className="block truncate font-medium text-ink">{s.name || s.hostname || 'Unnamed'}</span>
                <span className="block truncate text-[12px] text-ink-3"><span className="font-mono">{s.ip}</span> · {s.segment}{s.os ? ` · ${s.os}` : ''}</span></span>
              <span className="shrink-0 text-[12px] text-ink-3">{s.readAt ? `Read before (${s.method === 'ssh' || !s.method ? 'SSH' : 'WinRM'})` : s.winrmOpen ? 'WinRM open' : s.sshOpen ? 'SSH open' : 'Never read'}</span>
            </button>))}
      </div>
    </div>
  )
}

/**
 * Reads installed software from one or more servers with one account. The
 * password lives only in this dialog while it is open and is sent to each
 * server once; DF-Atlas never stores it.
 */
export function ReadDialog({ initial, onClose }: { initial: Target[]; onClose: () => void }) {
  const qc = useQueryClient()
  const [targets, setTargets] = useState<Target[]>(initial)
  const [form, setForm] = useState({ username: '', password: '', port: '22', method: 'ssh' as ReadMethod })
  const [results, setResults] = useState<Record<string, Result>>({})
  const [running, setRunning] = useState(false)
  const port = Number(form.port)
  const ok = targets.length > 0 && form.username.trim() !== '' && form.password !== '' && Number.isInteger(port) && port >= 1 && port <= 65535
  const set = (id: string, r: Result) => setResults((all) => ({ ...all, [id]: r }))

  const readOne = async (t: Target, trustNewKey: boolean): Promise<boolean> => {
    set(t.id, { state: 'reading' })
    try {
      const s = await post<SoftwareRead>(`/ip-addresses/${t.id}/software`, { username: form.username, password: form.password, port, method: form.method, trustNewKey })
      const c = s.changes?.since ? (s.changes.added?.length ?? 0) + (s.changes.removed?.length ?? 0) + (s.changes.changed?.length ?? 0) : null
      set(t.id, { state: 'ok', message: `${s.packageCount} items${c === null ? ', first read' : c ? `, ${c} changed since the last read` : ', nothing changed'}` })
      qc.setQueryData(['/ip-addresses', t.id, 'software'], s)
      return true
    } catch (e) {
      set(t.id, { state: 'failed', message: errorMessage(e), keyChanged: e instanceof ApiError && e.code === 'SSH_HOST_KEY_CHANGED' })
      return false
    }
  }

  const run = async (list: Target[], trustNewKey = false) => {
    setRunning(true)
    for (const t of list) set(t.id, { state: 'waiting' })
    let ok = 0
    for (const t of list) if (await readOne(t, trustNewKey)) ok++ // one at a time: the server allows four reads at once across everyone
    setRunning(false)
    setForm((f) => ({ ...f, password: '' }))
    void qc.invalidateQueries({ queryKey: ['/software/servers'] })
    void qc.invalidateQueries({ queryKey: ['/software/summary'] })
    void qc.invalidateQueries({ queryKey: ['/software/categories'] })
    void qc.invalidateQueries({ queryKey: ['/software/packages'] })
    // One message: success only when every server was read, otherwise the failures.
    if (ok === list.length) toast.success(list.length === 1 ? `Read ${label(list[0])}.` : `Read all ${list.length} servers.`)
    else toast.error(list.length === 1 ? `Couldn't read ${label(list[0])}. See the reason below.` : `${list.length - ok} of ${list.length} servers couldn't be read. See the reasons below.`)
  }
  const submit = (e: FormEvent) => { e.preventDefault(); if (ok && !running) void run(targets.filter((t) => results[t.id]?.state !== 'ok')) }
  const close = () => { setForm({ username: '', password: '', port: '22', method: 'ssh' }); onClose() }
  const failed = targets.filter((t) => results[t.id]?.state === 'failed' && !results[t.id]?.keyChanged)
  const done = targets.length > 0 && targets.every((t) => results[t.id]?.state === 'ok')

  return (
    <Modal open onClose={running ? () => undefined : close} size="lg" title="Read installed software"
      subtitle="With read-only commands. Linux over SSH: packages, snaps, Flatpaks and software installed by hand. Windows over WinRM (or SSH with OpenSSH): installed programs and server roles."
      footer={<>
        <Button variant="ghost" disabled={running} onClick={close}>{done ? 'Close' : 'Cancel'}</Button>
        {failed.length > 0 && !running && <Button disabled={!ok} onClick={() => void run(failed)} title={ok ? undefined : 'Type the password again to retry'}>Retry {failed.length} failed</Button>}
        {!done && <Button variant="primary" type="submit" form="sw-read" disabled={!ok || running} busy={running}>
          {targets.length > 1 ? `Read ${targets.length} servers` : 'Read software'}</Button>}
      </>}>
      <form id="sw-read" onSubmit={submit} autoComplete="off" className="space-y-4">
        <div>
          <div className="mb-1.5 text-[12.5px] font-medium text-ink">Servers</div>
          {targets.length > 0 && <ul className="mb-2 space-y-1">{targets.map((t) => {
            const r = results[t.id]
            return (
              <li key={t.id} className="flex items-start justify-between gap-3 rounded-md border border-line px-3 py-2 text-[13px]">
                <span className="min-w-0">
                  <span className="block truncate font-medium text-ink">{label(t)}</span>
                  {r?.message && <span className={`block text-[12px] ${r.state === 'ok' ? 'text-ok' : 'text-danger'}`}>{r.message}</span>}
                  {r?.keyChanged && <Button className="mt-1.5" variant="danger" disabled={!form.password || running} onClick={() => void run([t], true)}>Trust the new key and read{form.password ? '' : ' (type the password again)'}</Button>}
                </span>
                <span className="flex shrink-0 items-center gap-2">
                  {r?.state === 'reading' && <Loader2 size={15} className="animate-spin text-accent" aria-label="Reading" />}
                  {r?.state === 'waiting' && <span className="text-[12px] text-ink-3">Waiting</span>}
                  {r?.state === 'ok' && <CheckCircle2 size={15} className="text-ok" aria-label="Read" />}
                  {r?.state === 'failed' && <CircleAlert size={15} className="text-danger" aria-label="Failed" />}
                  {!running && <button type="button" aria-label={`Remove ${label(t)}`} className="cursor-pointer text-ink-3 hover:text-ink" onClick={() => setTargets((all) => all.filter((x) => x.id !== t.id))}><X size={14} /></button>}
                </span>
              </li>)
          })}</ul>}
          {!running && <Picker chosen={targets} onAdd={(t) => setTargets((all) => [...all, t])} />}
        </div>
        <Field label="How to connect" htmlFor="sw-method" hint={methods.find((m) => m.value === form.method)?.hint}>
          <Select id="sw-method" value={form.method} onChange={(e) => {
            const m = methods.find((x) => x.value === e.target.value)!
            setForm((f) => ({ ...f, method: m.value, port: String(m.port) }))
          }}>{methods.map((m) => <option key={m.value} value={m.value}>{m.text} (port {m.port})</option>)}</Select>
        </Field>
        <div className="grid gap-3 sm:grid-cols-[1fr_1fr_90px]">
          <Field label="Username" htmlFor="sw-user" hint={form.method === 'ssh' ? "An account that can sign in over SSH. Root isn't needed." : 'DOMAIN\\user or user@domain. An account in Remote Management Users or Administrators on the server.'}><Input id="sw-user" value={form.username} autoComplete="off" onChange={(e) => setForm((f) => ({ ...f, username: e.target.value }))} /></Field>
          <Field label="Password" htmlFor="sw-pass" hint="Used for this read only. Never stored."><Input id="sw-pass" type="password" value={form.password} autoComplete="new-password" onChange={(e) => setForm((f) => ({ ...f, password: e.target.value }))} /></Field>
          <Field label="Port" htmlFor="sw-port"><Input id="sw-port" inputMode="numeric" value={form.port} onChange={(e) => setForm((f) => ({ ...f, port: e.target.value }))} /></Field>
        </div>
        {targets.length > 1 && <Notice tone="neutral">The same account is used for each server, one after another. Each read, and each refused read, is in the audit log under your name.</Notice>}
      </form>
    </Modal>
  )
}

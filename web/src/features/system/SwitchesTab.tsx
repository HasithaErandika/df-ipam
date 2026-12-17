import { useMutation, useQuery } from '@tanstack/react-query'
import { Plus, RefreshCw } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Button, Card, Details, ErrorState, Field, FormError, Input, Notice, SkeletonRows, StateBadge, Switch, useConfirm, useConfirmSave } from '../../components/ui'
import { del, get, post, put } from '../../lib/api'
import { listChanges } from '../../lib/changes'
import { formatAgo } from '../../lib/format'
import { useInvalidate } from '../../lib/queries'
import { SwitchForm, type SwitchRow } from './SwitchForm'
import { useReadOutcome } from './useReadOutcome'

interface Snmp {
  config: { enabled: boolean; intervalMinutes: number }
  status?: { running: boolean; lastRun: string | null; lastOk: string | null; error: string; switches: number; failed: number }
  switches: SwitchRow[]
  running: boolean
  canStoreSecrets: boolean
}

/** Switches read over SNMP: their ARP tables, MAC tables and LLDP neighbours. */
export function SwitchesTab() {
  const q = useQuery({ queryKey: ['/integrations/snmp'], queryFn: () => get<Snmp>('/integrations/snmp'), refetchInterval: (x) => (x.state.data?.status?.running ? 3_000 : 30_000) })
  const refresh = useInvalidate('/integrations/snmp', '/discovery')
  const confirmSave = useConfirmSave()
  const confirm = useConfirm()
  const [form, setForm] = useState({ enabled: false, intervalMinutes: '15' })
  const [editing, setEditing] = useState<SwitchRow | null | 'new'>(null)
  const [tested, setTested] = useState<Record<string, string>>({})
  const saved = q.data ? JSON.stringify(q.data.config) : ''
  useEffect(() => { if (q.data) setForm({ enabled: q.data.config.enabled, intervalMinutes: String(q.data.config.intervalMinutes) }) }, [saved])
  const save = useMutation({ mutationFn: () => put('/integrations/snmp', { enabled: form.enabled, intervalMinutes: Number(form.intervalMinutes) }),
    meta: { inlineError: true, success: 'Switch reading saved.' }, onSuccess: () => void refresh() })
  // One message when the read ends, success or the error: not "reading now" followed by a failure.
  const outcome = useReadOutcome(q.data?.status, '/integrations/snmp', 'Reading the switches')
  const sync = useMutation({ mutationFn: () => post('/integrations/snmp/sync'), onSuccess: () => { outcome.started(); void refresh() } })
  const test = useMutation({ mutationFn: (id: string) => post<{ ok: boolean; sysName?: string; error?: string }>(`/integrations/switches/${id}/test`),
    onSuccess: (r, id) => setTested((t) => ({ ...t, [id]: r.ok ? `Answered as ${r.sysName || 'a switch with no name'}.` : `No: ${r.error}` })) })
  const remove = useMutation({ mutationFn: (s: SwitchRow) => del(`/integrations/switches/${s.id}`), meta: { success: 'Switch removed.' }, onSuccess: () => void refresh() })
  if (q.isPending) return <Card><SkeletonRows rows={4} /></Card>
  if (q.isError) return <Card><ErrorState error={q.error} onRetry={() => void q.refetch()} /></Card>
  const { config, status, switches } = q.data
  const interval = Number(form.intervalMinutes)
  const bad = !Number.isInteger(interval) || interval < 5 || interval > 1440
  const changes = listChanges({ enabled: config.enabled, intervalMinutes: String(config.intervalMinutes) }, form, { enabled: 'Read on a schedule', intervalMinutes: 'Read every (minutes)' })
  return (
    <div className="grid gap-4 xl:grid-cols-[1fr_380px]">
      <div className="space-y-4">
        <Card title="Switches" subtitle="Optional and read-only. Each device's switch port from the MAC address tables, more MAC addresses from the ARP tables of layer 3 switches, and LLDP neighbours."
          action={<Button variant="primary" disabled={!q.data.canStoreSecrets} onClick={() => setEditing('new')}><Plus size={14} aria-hidden />Add switch</Button>}>
          <div className="space-y-3 p-4">
            {!q.data.canStoreSecrets && <Notice tone="warn">Set SECRET_ENCRYPTION_KEY in api/.env first: SNMP credentials are stored encrypted with it.</Notice>}
            {switches.length === 0 ? <p className="text-[13px] text-ink-3">No switches yet. Ask the network team for read-only SNMPv3 (or a v2c read-only community) on the core and floor switches, allowed from this server.</p>
              : <ul className="divide-y divide-line">{switches.map((s) => (
                  <li key={s.id} className="py-3 first:pt-0">
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <div className="min-w-0">
                        <div className="text-[13.5px] font-medium text-ink">{s.name} <span className="font-mono text-[12.5px] font-normal text-ink-3">{s.address}</span></div>
                        <div className="text-[12.5px] text-ink-3">SNMPv{s.version}{s.enabled ? '' : ' · not read'} · {s.lastOkAt ? `read ${formatAgo(s.lastOkAt)}: ${s.macs} MACs, ${s.arpEntries} ARP entries, ${s.placed} devices placed` : 'not read yet'}</div>
                      </div>
                      <div className="flex gap-2">
                        <Button busy={test.isPending && test.variables === s.id} onClick={() => test.mutate(s.id)}>Test</Button>
                        <Button onClick={() => setEditing(s)}>Edit</Button>
                        <Button variant="danger" onClick={async () => { if (await confirm({ title: `Remove ${s.name}?`, body: 'Devices it placed lose their switch port. Its evidence stays.', confirmLabel: 'Remove switch' })) remove.mutate(s) }}>Remove</Button>
                      </div>
                    </div>
                    {s.lastError && <div className="mt-2"><Notice tone="danger">{s.lastError}</Notice></div>}
                    {tested[s.id] && <p className="mt-1 text-[12.5px] text-ink-2">{tested[s.id]}</p>}
                    {s.neighbours.length > 0 && <p className="mt-1 text-[12.5px] text-ink-3">LLDP: {s.neighbours.slice(0, 6).map((n) => `${n.port} → ${n.name}`).join(' · ')}{s.neighbours.length > 6 ? ` and ${s.neighbours.length - 6} more` : ''}</p>}
                  </li>
                ))}</ul>}
          </div>
        </Card>
        <Card title="Schedule">
          <div className="space-y-4 p-4">
            <Switch id="snmp-on" checked={form.enabled} onChange={(v) => setForm((x) => ({ ...x, enabled: v }))} label="Read the switches on a schedule" hint="Off by default. “Read now” works while it is off, so you can try it first." />
            <Field label="Read every" htmlFor="snmp-int" error={bad ? 'From 5 to 1440 minutes.' : undefined}>
              <div className="flex items-center gap-2"><Input id="snmp-int" inputMode="numeric" className="w-24" value={form.intervalMinutes} onChange={(e) => setForm((x) => ({ ...x, intervalMinutes: e.target.value }))} /><span className="text-[13px] text-ink-2">minutes</span></div>
            </Field>
            <FormError error={save.error} />
            <div className="flex flex-wrap gap-2 border-t border-line pt-4">
              <Button variant="primary" disabled={bad || changes.length === 0} busy={save.isPending} onClick={() => void confirmSave('switch reading', () => save.mutate(), 'Saved settings take effect on the next read and are recorded in the audit log.', changes)}>Save</Button>
              <Button disabled={!q.data.running || switches.length === 0 || status?.running} busy={sync.isPending || status?.running} onClick={() => sync.mutate()}>{!status?.running && <RefreshCw size={14} aria-hidden />}Read now</Button>
            </div>
          </div>
        </Card>
      </div>
      <div className="space-y-4">
        <Card title="Last read">
          <div className="space-y-3 p-4">
            {status?.running ? <StateBadge tone="accent">Reading now…</StateBadge>
              : status?.error ? <Notice tone="danger">{status.error}.</Notice>
              : status?.lastOk ? <StateBadge tone="ok">Read {formatAgo(status.lastOk)}</StateBadge>
              : <p className="text-[13px] text-ink-3">Not read since the server started.</p>}
            <Details items={[['Switches read', status?.switches ?? 0], ['Didn’t answer', status?.failed ?? 0], ['Last attempt', status?.lastRun ? formatAgo(status.lastRun) : '—']]} />
          </div>
        </Card>
        <Card title="Setting it up">
          <ul className="list-disc space-y-1.5 py-3 pr-4 pl-8 text-[12.5px] text-ink-2">
            <li>On each switch, add a read-only SNMPv3 user (SHA256 and AES) or a v2c read-only community, allowed only from this server's address.</li>
            <li>DF-Atlas reads the bridge MAC table (Q-BRIDGE, or BRIDGE-MIB when there is none), port names, the ARP table on layer 3 switches, and LLDP neighbours.</li>
            <li>Each device is placed on the port with the fewest MACs that has no neighbour switch, so uplinks never count as a device's port. The port shows in the device's details in Discovery.</li>
            <li>Cisco switches without Q-BRIDGE keep a MAC table per VLAN: only the default VLAN is read with a plain community.</li>
            <li>Nothing on a switch is ever changed.</li>
          </ul>
        </Card>
      </div>
      <SwitchForm open={editing !== null} row={editing === 'new' ? null : editing} onClose={() => setEditing(null)} />
    </div>
  )
}

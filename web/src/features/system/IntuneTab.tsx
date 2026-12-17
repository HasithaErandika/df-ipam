import { useMutation, useQuery } from '@tanstack/react-query'
import { RefreshCw } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Button, Card, Details, ErrorState, Field, FormError, Input, Notice, SkeletonRows, StateBadge, Switch, useConfirmSave } from '../../components/ui'
import { get, post, put } from '../../lib/api'
import { formatAgo } from '../../lib/format'
import { useInvalidate } from '../../lib/queries'
import { listChanges } from '../../lib/changes'
import { useReadOutcome } from './useReadOutcome'

interface Config { enabled: boolean; intervalMinutes: number; autoApprove: boolean; syncOwners: boolean; disableLeavers: boolean }

const labels = {
  enabled: 'Read on a schedule', intervalMinutes: 'Read every (minutes)', autoApprove: 'Approve Intune devices automatically',
  syncOwners: 'Keep owners and departments in step', disableLeavers: 'Deactivate people disabled in Entra ID',
}

interface Intune {
  config: Config
  status: { running: boolean; lastRun: string | null; lastOk: string | null; error: string; devices: number; matched: number; entraError: string; entraDevices: number; entraMatched: number; usersError: string; users: number; deactivated: number }
  configured: boolean
}

/**
 * The optional Microsoft Intune connection, which also reads Entra ID. It
 * names the person who uses each discovered device and adds Intune's record of
 * it. Evidence only, unless an Admin turns on automatic approval of pending
 * devices Intune lists with a primary user.
 */
export function IntuneTab() {
  const q = useQuery({ queryKey: ['/integrations/intune'], queryFn: () => get<Intune>('/integrations/intune'), refetchInterval: (x) => (x.state.data?.status.running ? 3_000 : 30_000) })
  const refresh = useInvalidate('/integrations/intune', '/discovery', '/devices', '/users')
  const confirmSave = useConfirmSave()
  const [form, setForm] = useState({ enabled: false, intervalMinutes: '15', autoApprove: false, syncOwners: false, disableLeavers: false })
  // Seed from the saved settings only when they change, not on every status poll.
  const saved = q.data ? JSON.stringify(q.data.config) : ''
  useEffect(() => { if (q.data) setForm({ ...q.data.config, intervalMinutes: String(q.data.config.intervalMinutes) }) }, [saved])
  const save = useMutation({
    mutationFn: () => put('/integrations/intune', { ...form, intervalMinutes: Number(form.intervalMinutes) }),
    meta: { inlineError: true, success: 'Intune settings saved.' }, onSuccess: () => void refresh(),
  })
  // One message when the read ends, success or the error: not "reading now" followed by a failure.
  const outcome = useReadOutcome(q.data?.status, '/integrations/intune', 'Reading Intune and Entra ID')
  const sync = useMutation({ mutationFn: () => post('/integrations/intune/sync'), onSuccess: () => { outcome.started(); void refresh() } })
  if (q.isPending) return <Card><SkeletonRows rows={4} /></Card>
  if (q.isError) return <Card><ErrorState error={q.error} onRetry={() => void q.refetch()} /></Card>
  const { status, config, configured } = q.data
  const interval = Number(form.intervalMinutes)
  const bad = !Number.isInteger(interval) || interval < 15 || interval > 1440
  const changes = listChanges({ ...config, intervalMinutes: String(config.intervalMinutes) }, form, labels)

  return (
    <div className="grid gap-4 xl:grid-cols-[1fr_380px]">
      <Card title="Microsoft Intune" subtitle="Optional and read-only. Shows who uses each discovered device, and its serial, model, compliance and encryption, from Intune through Microsoft Graph. Devices only in Entra ID get their registered owner.">
        <div className="space-y-4 p-4">
          {!configured && <Notice tone="warn">The Entra app isn't set up in api/.env (ENTRA_TENANT_ID, ENTRA_CLIENT_ID, ENTRA_CLIENT_SECRET), so Intune and Entra ID can't be read.</Notice>}
          <Switch id="in-on" checked={form.enabled} onChange={(v) => setForm((f) => ({ ...f, enabled: v }))} label="Read Intune on a schedule" hint="Off by default. “Read now” works while it is off, so you can try it first." />
          <Field label="Read every" htmlFor="in-int" hint="15 minutes by default, as often as user networks are scanned. Between reads, the last read is applied after every scan and FortiGate read." error={bad ? 'From 15 to 1440 minutes.' : undefined}>
            <div className="flex items-center gap-2"><Input id="in-int" inputMode="numeric" className="w-24" value={form.intervalMinutes} onChange={(e) => setForm((f) => ({ ...f, intervalMinutes: e.target.value }))} /><span className="text-[13px] text-ink-2">minutes</span></div>
          </Field>
          <Switch id="in-auto" checked={form.autoApprove} onChange={(v) => setForm((f) => ({ ...f, autoApprove: v }))} label="Approve Intune devices automatically"
            hint="Off by default. A pending device that Intune lists with a primary user is approved right after the next Intune read or scan, as a Laptop (a Phone for iOS and Android), named and owned as in Intune, with the owner's Entra ID department when Departments has it. Rejected devices stay rejected, and each approval is in the audit log." />
          <Switch id="in-owners" checked={form.syncOwners} onChange={(v) => setForm((f) => ({ ...f, syncOwners: v }))} label={labels.syncOwners}
            hint="Off by default. When a laptop's Intune primary user changes, its owner follows, and its department follows the person's Entra ID department when Departments has one by that name. Each change is in the audit log." />
          <Switch id="in-leavers" checked={form.disableLeavers} onChange={(v) => setForm((f) => ({ ...f, disableLeavers: v }))} label={labels.disableLeavers}
            hint="Off by default. After each read, anyone whose Microsoft account is disabled loses access here and is signed out. Turn them back on in Users and roles. Needs User.Read.All." />
          <FormError error={save.error} />
          <div className="flex flex-wrap gap-2 border-t border-line pt-4">
            <Button variant="primary" disabled={bad || changes.length === 0} busy={save.isPending} onClick={() => void confirmSave('the Intune connection', () => save.mutate(), 'Saving starts a read when reading on a schedule is on. Changes are recorded in the audit log.', changes)}>Save</Button>
            <Button disabled={!configured || status.running} busy={sync.isPending || status.running} onClick={() => sync.mutate()}>{!status.running && <RefreshCw size={14} aria-hidden />}Read now</Button>
          </div>
        </div>
      </Card>
      <div className="space-y-4">
        <Card title="Last read">
          <div className="space-y-3 p-4">
            {status.running ? <StateBadge tone="accent">Reading now…</StateBadge>
              : status.error || status.entraError || status.usersError ? <>
                  {status.error && <Notice tone="danger">Intune: {status.error}.</Notice>}
                  {status.entraError && <Notice tone="danger">Entra ID: {status.entraError}.</Notice>}
                  {status.usersError && <Notice tone="danger">Entra ID people: {status.usersError}.</Notice>}
                </>
              : status.lastOk ? <StateBadge tone="ok">Read {formatAgo(status.lastOk)}</StateBadge>
              : <p className="text-[13px] text-ink-3">Not read since the server started.</p>}
            <Details items={[['Intune devices', status.devices], ['Discovered devices found in Intune', status.matched], ['Entra ID devices', status.entraDevices], ['Discovered devices found in Entra ID', status.entraMatched], ['Entra ID people', status.users], ['People deactivated in the last read', status.deactivated], ['Last attempt', status.lastRun ? formatAgo(status.lastRun) : '—']]} />
          </div>
        </Card>
        <Card title="Setting it up">
          <ul className="list-disc space-y-1.5 py-3 pr-4 pl-8 text-[12.5px] text-ink-2">
            <li>In Entra ID, give DF-Atlas's app registration the Microsoft Graph <strong className="text-ink">application</strong> permission <span className="font-mono">DeviceManagementManagedDevices.Read.All</span>, then <strong className="text-ink">Grant admin consent</strong>. A tenant administrator does this once.</li>
            <li>For devices in Entra ID but not in Intune, also give it <span className="font-mono">Device.Read.All</span> and <span className="font-mono">User.Read.All</span>. Without them Intune is still read, and Entra ID shows an error here.</li>
            <li>It uses the same app and secret as sign-in. No new secret is stored.</li>
            <li>Each Intune device is matched by Wi-Fi or Ethernet MAC, or by computer name when only one Intune device has it. Discovery then shows its primary user, serial number, maker and model, OS, compliance, disk encryption and last check-in.</li>
            <li>Entra ID keeps no MAC addresses, so its devices match by computer name only, and only those with a registered owner give a user. PCs joined from the office domain (hybrid joined) often have no owner. Intune's user wins where both have one.</li>
            <li>Departments and disabled accounts come from Entra ID's people, with <span className="font-mono">User.Read.All</span>. Without it the rest still works.</li>
            <li>An approved device that drops out of Intune but is still on the network raises a <strong className="text-ink">Device left Intune</strong> alert. A device Intune calls non-compliant, or without disk encryption, raises <strong className="text-ink">Not compliant in Intune</strong>.</li>
            <li>With automatic approval on, being in Intune with a primary user is enough: compliance isn't checked. A device matched only by computer name is approved too, so keep Intune device names unique.</li>
            <li>Only GET requests are sent. Nothing in Intune or Entra is changed.</li>
            <li>A device that isn't in Intune, such as a personal laptop or phone, shows none of this. It is still found and flagged as unknown.</li>
          </ul>
        </Card>
      </div>
    </div>
  )
}

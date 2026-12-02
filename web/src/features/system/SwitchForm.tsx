import { useMutation } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { Button, Field, FormError, Input, Modal, Select, Switch } from '../../components/ui'
import { post, put } from '../../lib/api'
import { useInvalidate } from '../../lib/queries'

export interface SwitchRow {
  id: string; name: string; address: string; port: number; version: '2c' | '3'; username: string; authProtocol: string; privProtocol: string
  enabled: boolean; lastReadAt: string | null; lastOkAt: string | null; lastError: string; macs: number; arpEntries: number
  neighbours: { port: string; name: string }[]; placed: number
}

const blank = { name: '', address: '', port: '161', version: '3', username: '', authProtocol: 'SHA256', privProtocol: 'AES', enabled: true, community: '', authPass: '', privPass: '' }

/** Adds or changes a switch. Secrets are never shown again; left blank on a change, they stay as stored. */
export function SwitchForm({ open, row, onClose }: { open: boolean; row: SwitchRow | null; onClose: () => void }) {
  const [f, setF] = useState(blank)
  const set = (k: keyof typeof blank) => (v: string | boolean) => setF((x) => ({ ...x, [k]: v }))
  const refresh = useInvalidate('/integrations/snmp')
  const save = useMutation({
    mutationFn: () => {
      const body = { ...f, port: Number(f.port) }
      return row ? put(`/integrations/switches/${row.id}`, body) : post('/integrations/switches', body)
    },
    meta: { inlineError: true, success: row ? 'Switch saved.' : 'Switch added. Test it, then read the switches.' },
    onSuccess: () => { void refresh(); onClose() },
  })
  useEffect(() => {
    if (!open) return
    save.reset()
    setF(row ? { ...blank, name: row.name, address: row.address, port: String(row.port), version: row.version, username: row.username,
      authProtocol: row.authProtocol || 'SHA256', privProtocol: row.privProtocol || 'AES', enabled: row.enabled } : blank)
  }, [open, row])
  const keep = row ? 'Leave blank to keep the stored one.' : undefined
  const v3 = f.version === '3'
  return (
    <Modal open={open} onClose={onClose} title={row ? `Edit ${row.name}` : 'Add switch'} subtitle="Read-only SNMP. DF-Atlas only sends GET and GETBULK requests."
      footer={<><Button onClick={onClose}>Cancel</Button><Button variant="primary" busy={save.isPending} disabled={!f.name.trim() || !f.address.trim()} onClick={() => save.mutate()}>{row ? 'Save switch' : 'Add switch'}</Button></>}>
      <div className="space-y-4">
        <div className="grid gap-4 sm:grid-cols-2">
          <Field label="Name" htmlFor="sw-name"><Input id="sw-name" value={f.name} maxLength={120} onChange={(e) => set('name')(e.target.value)} placeholder="Core switch" /></Field>
          <Field label="Management address" htmlFor="sw-addr"><Input id="sw-addr" value={f.address} onChange={(e) => set('address')(e.target.value)} placeholder="10.0.0.2" /></Field>
          <Field label="SNMP version" htmlFor="sw-ver" hint="Version 3 encrypts the credentials and the answers; prefer it.">
            <Select id="sw-ver" value={f.version} onChange={(e) => set('version')(e.target.value)}><option value="3">SNMPv3</option><option value="2c">SNMPv2c</option></Select>
          </Field>
          <Field label="Port" htmlFor="sw-port"><Input id="sw-port" inputMode="numeric" value={f.port} onChange={(e) => set('port')(e.target.value)} /></Field>
        </div>
        {v3 ? (
          <div className="grid gap-4 sm:grid-cols-2">
            <Field label="User" htmlFor="sw-user"><Input id="sw-user" autoComplete="off" value={f.username} onChange={(e) => set('username')(e.target.value)} /></Field>
            <div />
            <Field label="Authentication" htmlFor="sw-auth"><Select id="sw-auth" value={f.authProtocol} onChange={(e) => set('authProtocol')(e.target.value)}>{['SHA', 'SHA256', 'SHA512'].map((p) => <option key={p}>{p}</option>)}</Select></Field>
            <Field label="Authentication passphrase" htmlFor="sw-ap" hint={keep}><Input id="sw-ap" type="password" autoComplete="new-password" value={f.authPass} onChange={(e) => set('authPass')(e.target.value)} /></Field>
            <Field label="Privacy (encryption)" htmlFor="sw-priv"><Select id="sw-priv" value={f.privProtocol} onChange={(e) => set('privProtocol')(e.target.value)}>{['AES', 'AES256'].map((p) => <option key={p}>{p}</option>)}</Select></Field>
            <Field label="Privacy passphrase" htmlFor="sw-pp" hint={keep}><Input id="sw-pp" type="password" autoComplete="new-password" value={f.privPass} onChange={(e) => set('privPass')(e.target.value)} /></Field>
          </div>
        ) : (
          <Field label="Read-only community" htmlFor="sw-comm" hint={keep ?? 'A read-only community. Never a read-write one.'}>
            <Input id="sw-comm" type="password" autoComplete="new-password" value={f.community} onChange={(e) => set('community')(e.target.value)} />
          </Field>
        )}
        <Switch id="sw-on" checked={f.enabled} onChange={set('enabled')} label="Read this switch" hint="Off keeps it listed without reading it." />
        <FormError error={save.error} />
      </div>
    </Modal>
  )
}

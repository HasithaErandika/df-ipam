import { useMutation } from '@tanstack/react-query'
import { Plus } from 'lucide-react'
import { useState } from 'react'
import { Button, Field, Input, Select } from '../../components/ui'
import { errorMessage, fieldIssues, put } from '../../lib/api'
import { useInvalidate } from '../../lib/queries'
import { useCan } from '../../lib/session'
import type { LinkSettings } from '../../lib/types'
import type { SectionProps } from './formParts'

/** The link form's source location field. */
export function SiteField({ p, settings }: { p: SectionProps; settings?: LinkSettings }) {
  return <SitePicker id="link-sourceSite" value={p.f.sourceSite} onChange={(v) => p.set('sourceSite', v)} error={p.errors.sourceSite} settings={settings} />
}

/**
 * A source location: Head Office, a branch, the BCP site. People who set up
 * the network can add a location here; it joins the list in Network setup >
 * Locations. Used by the link form and by Firewall > Import.
 */
export function SitePicker({ id, value, onChange, error, settings }: { id: string; value: string; onChange: (v: string) => void; error?: string; settings?: LinkSettings }) {
  const canAdd = useCan('network:manage')
  const [adding, setAdding] = useState(false)
  const [name, setName] = useState('')
  const [issue, setIssue] = useState('')
  const refresh = useInvalidate('/link-settings')
  const listed = settings?.sites ?? []
  // A location removed from the list stays on the link that already has it.
  const sites = [...listed, ...(value && !listed.includes(value) ? [value] : [])]
  const add = useMutation({
    mutationFn: (site: string) => put('/link-settings', { ...settings, sites: [...listed, site] }),
    meta: { inlineError: true, success: 'Location added.' },
    onSuccess: (_: unknown, site: string) => { void refresh(); onChange(site); setAdding(false); setName('') },
    onError: (e) => setIssue(fieldIssues(e).sites ?? errorMessage(e)),
  })
  const submit = () => {
    const site = name.trim()
    const existing = listed.find((x) => x.toLowerCase() === site.toLowerCase())
    if (!site) setIssue('Enter the location’s name.')
    else if (site.length > 120) setIssue('A location can be at most 120 characters.')
    else if (existing) { onChange(existing); setAdding(false); setName('') }
    else if (settings) { setIssue(''); add.mutate(site) }
  }
  const hint = canAdd ? 'Where the link starts. Add a location if it isn’t listed.' : 'Where the link starts. Administrators add locations in Network setup > Locations.'
  return (
    <div className="space-y-2">
      <Field label="Source location *" htmlFor={id} error={error} hint={adding ? undefined : hint}>
        <div className="flex gap-2">
          <Select id={id} className="min-w-0 flex-1" value={value} onChange={(e) => onChange(e.target.value)}>
            <option value="">Choose…</option>
            {sites.map((x) => <option key={x} value={x}>{x}</option>)}
          </Select>
          {canAdd && !adding && <Button aria-label="New location" title="New location" onClick={() => { setAdding(true); setIssue('') }}><Plus size={14} aria-hidden /></Button>}
        </div>
      </Field>
      {adding && (
        <Field label="New location" htmlFor={`${id}-new`} error={issue}>
          <div className="flex gap-2">
            <Input id={`${id}-new`} autoFocus className="min-w-0 flex-1" placeholder="BCP - Nugegoda" value={name} onChange={(e) => setName(e.target.value)}
              onKeyDown={(e) => { if (e.key === 'Enter') { e.preventDefault(); submit() } if (e.key === 'Escape') { e.stopPropagation(); setAdding(false) } }} />
            <Button variant="primary" busy={add.isPending} onClick={submit}>Add</Button>
            <Button onClick={() => setAdding(false)}>Cancel</Button>
          </div>
        </Field>
      )}
    </div>
  )
}

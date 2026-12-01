import { useMutation } from '@tanstack/react-query'
import { MapPin, Pencil, Plus, Trash2 } from 'lucide-react'
import { useState } from 'react'
import { Button, Card, EmptyState, ErrorState, Field, FormError, Input, Modal, Notice, RowMenu, SkeletonRows, useConfirm, useConfirmSave } from '../../components/ui'
import { fieldIssues, put } from '../../lib/api'
import { listChanges } from '../../lib/changes'
import { useInvalidate } from '../../lib/queries'
import type { LinkSettings } from '../../lib/types'
import { useLinkSettings } from '../links/queries'

/** Saves the location list, keeping the rest of the network link settings as they are. */
function useSaveSites(settings?: LinkSettings) {
  const refresh = useInvalidate('/link-settings', '/network-links')
  return useMutation({
    mutationFn: (v: { sites: string[]; done: string }) => put('/link-settings', { ...settings, sites: v.sites }),
    meta: { inlineError: true, success: (v: { done: string }) => v.done },
    onSuccess: () => void refresh(),
  })
}

function LocationForm({ open, settings, location, onClose }: { open: boolean; settings: LinkSettings; location?: string; onClose: () => void }) {
  const [name, setName] = useState(location ?? '')
  const save = useSaveSites(settings)
  const confirmSave = useConfirmSave()
  const v = name.trim()
  const taken = settings.sites.some((s) => s !== location && s.toLowerCase() === v.toLowerCase())
  const issue = !v ? 'Enter the location’s name.' : v.length > 120 ? 'Keep it under 120 characters.' : taken ? 'That location is already listed.' : undefined
  const submit = () => {
    if (!location) {
      save.mutate({ sites: [...settings.sites, v], done: `${v} added.` }, { onSuccess: onClose })
      return
    }
    void confirmSave(location, () => save.mutate({ sites: settings.sites.map((s) => (s === location ? v : s)), done: `${v} saved.` }, { onSuccess: onClose }),
      undefined, listChanges({ name: location }, { name: v }, { name: 'Name' }))
  }
  return (
    <Modal open={open} onClose={onClose} title={location ? `Rename ${location}` : 'Add a location'} subtitle="Where network links start: head office, a branch, the BCP site."
      footer={<><Button onClick={onClose}>Cancel</Button><Button variant="primary" disabled={Boolean(issue) || v === location} busy={save.isPending} onClick={submit}>{location ? 'Save changes' : 'Add location'}</Button></>}>
      <div className="space-y-4">
        <Field label="Name" htmlFor="loc-name" error={name && issue ? issue : fieldIssues(save.error).sites}>
          <Input id="loc-name" autoFocus value={name} maxLength={120} placeholder="Branch - Kandy" onChange={(e) => setName(e.target.value)}
            onKeyDown={(e) => { if (e.key === 'Enter' && !issue && v !== location) submit() }} />
        </Field>
        {location && <Notice>Links already recorded at {location} keep that name until someone edits them.</Notice>}
        <FormError error={save.error} />
      </div>
    </Modal>
  )
}

/** Network setup > Locations: the places network links start from. */
export function LocationsTab() {
  const q = useLinkSettings()
  const confirm = useConfirm()
  const [form, setForm] = useState<{ location?: string } | null>(null)
  const remove = useSaveSites(q.data)
  if (q.isPending) return <Card><SkeletonRows rows={4} /></Card>
  if (q.isError) return <Card><ErrorState error={q.error} onRetry={() => void q.refetch()} /></Card>
  const sites = q.data.sites
  const onRemove = async (s: string) => {
    if (await confirm({ title: `Remove ${s}?`, body: 'New links can no longer choose it. Links already recorded there keep it.', confirmLabel: 'Remove location' })) {
      remove.mutate({ sites: sites.filter((x) => x !== s), done: `${s} removed.` })
    }
  }
  return (
    <Card title="Locations" subtitle="Where network links start. People pick one when they add a link or import it from the firewall. At least one is needed."
      action={<Button variant="primary" onClick={() => setForm({})}><Plus size={14} aria-hidden />Add location</Button>}>
      {sites.length === 0 ? <EmptyState title="No locations yet" body="Add the head office and each branch, so links can say where they start." /> : (
        <ul className="divide-y divide-line">
          {sites.map((s) => (
            <li key={s} className="flex items-center gap-3 px-4 py-2.5">
              <span className="grid size-7 shrink-0 place-items-center rounded-[5px] bg-accent-soft text-accent"><MapPin size={14} aria-hidden /></span>
              <span className="min-w-0 flex-1 truncate text-[13.5px] font-medium text-ink">{s}</span>
              <RowMenu actions={[
                { label: 'Rename', icon: <Pencil size={14} aria-hidden />, onSelect: () => setForm({ location: s }) },
                { label: 'Remove', icon: <Trash2 size={14} aria-hidden />, danger: true, hidden: sites.length === 1, onSelect: () => void onRemove(s) },
              ]} />
            </li>
          ))}
        </ul>
      )}
      <div className="px-4 pb-3"><FormError error={remove.error} /></div>
      {form && <LocationForm key={form.location ?? 'new'} open settings={q.data} location={form.location} onClose={() => setForm(null)} />}
    </Card>
  )
}

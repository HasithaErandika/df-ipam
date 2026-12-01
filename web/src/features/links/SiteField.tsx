import { Field, Select } from '../../components/ui'
import type { LinkSettings } from '../../lib/types'
import type { SectionProps } from './formParts'

/** The link form's source location field. */
export function SiteField({ p, settings }: { p: SectionProps; settings?: LinkSettings }) {
  return <SitePicker id="link-sourceSite" value={p.f.sourceSite} onChange={(v) => p.set('sourceSite', v)} error={p.errors.sourceSite} settings={settings} />
}

/**
 * A source location: Head Office, a branch, the BCP site, chosen from the list
 * kept in Network setup > Locations. Used by the link form and by Firewall > Import.
 */
export function SitePicker({ id, value, onChange, error, settings }: { id: string; value: string; onChange: (v: string) => void; error?: string; settings?: LinkSettings }) {
  const listed = settings?.sites ?? []
  // A location removed from the list stays on the link that already has it.
  const sites = [...listed, ...(value && !listed.includes(value) ? [value] : [])]
  return (
    <Field label="Source location *" htmlFor={id} error={error} hint="Where the link starts. Administrators add locations in Network setup > Locations.">
      <Select id={id} value={value} onChange={(e) => onChange(e.target.value)}>
        <option value="">Choose…</option>
        {sites.map((x) => <option key={x} value={x}>{x}</option>)}
      </Select>
    </Field>
  )
}

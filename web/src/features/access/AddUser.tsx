import { useMutation } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { Button, Field, FormError, Input, Modal, Select } from '../../components/ui'
import { post } from '../../lib/api'
import { useInvalidate, useRoles } from '../../lib/queries'

/**
 * Adds a person before their first sign-in, with a role. Their first Microsoft
 * sign-in with that email takes the account over.
 */
export function AddUser({ open, onClose }: { open: boolean; onClose: () => void }) {
  const roles = useRoles()
  const [email, setEmail] = useState('')
  const [name, setName] = useState('')
  const [role, setRole] = useState('')
  const refresh = useInvalidate('/users')
  const add = useMutation({
    mutationFn: () => post('/users', { email, displayName: name, role }),
    meta: { inlineError: true, success: 'Person added. They get this role when they first sign in with Microsoft.' },
    onSuccess: () => { void refresh(); onClose() },
  })
  useEffect(() => { if (open) { setEmail(''); setName(''); setRole(''); add.reset() } }, [open])
  const chosen = roles.data?.find((r) => r.key === role)
  return (
    <Modal open={open} onClose={onClose} title="Add person" subtitle="Give someone a role before they first sign in."
      footer={<><Button onClick={onClose}>Cancel</Button><Button variant="primary" busy={add.isPending} disabled={!email.trim() || !role} onClick={() => add.mutate()}>Add person</Button></>}>
      <div className="space-y-4">
        <Field label="Work email" htmlFor="nu-email" hint="The address they sign in to Microsoft with.">
          <Input id="nu-email" type="email" autoComplete="off" value={email} maxLength={254} onChange={(e) => setEmail(e.target.value)} placeholder="name@dialogfinance.lk" />
        </Field>
        <Field label="Display name" htmlFor="nu-name" hint="Optional. Their Microsoft name is used when this is blank.">
          <Input id="nu-name" value={name} maxLength={120} onChange={(e) => setName(e.target.value)} />
        </Field>
        <Field label="Role" htmlFor="nu-role" hint={chosen?.description}>
          <Select id="nu-role" value={role} disabled={roles.isPending} onChange={(e) => setRole(e.target.value)}>
            <option value="">Choose a role</option>{roles.data?.map((r) => <option key={r.key} value={r.key}>{r.name}</option>)}
          </Select>
        </Field>
        <FormError error={add.error} />
      </div>
    </Modal>
  )
}

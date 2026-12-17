import { describe, expect, it } from 'vitest'
import { fortiGateTestMessage } from './fortigateTestResult'

describe('fortiGateTestMessage', () => {
  it('shows a successful test response', () => {
    expect(fortiGateTestMessage({ ok: true, firewall: 'FGT-100F' })).toEqual({ tone: 'ok', text: 'Connected to FGT-100F.' })
  })

  it('turns malformed failure details into a safe message', () => {
    expect(fortiGateTestMessage({ ok: false, error: { message: 'denied' } })).toEqual({
      tone: 'danger', text: 'The FortiGate did not accept the connection. Check the address, token and certificate settings.',
    })
  })

  it('ignores a non-object response', () => {
    expect(fortiGateTestMessage('unavailable')).toBeNull()
  })
})

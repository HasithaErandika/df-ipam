export interface FortiGateTestResult {
  ok?: unknown
  firewall?: unknown
  error?: unknown
}

export interface TestMessage {
  tone: 'ok' | 'danger'
  text: string
}

/**
 * Treat the test endpoint as an external boundary. A reverse proxy or an old
 * API process can return a differently-shaped JSON body; never pass it
 * directly to React, where an object would crash the whole page.
 */
export function fortiGateTestMessage(result: unknown): TestMessage | null {
  if (!result || typeof result !== 'object') return null
  const { ok, firewall, error } = result as FortiGateTestResult
  if (ok === true) return { tone: 'ok', text: `Connected to ${text(firewall, 'the FortiGate')}.` }
  return { tone: 'danger', text: text(error, 'The FortiGate did not accept the connection. Check the address, token and certificate settings.') }
}

function text(value: unknown, fallback: string): string {
  return typeof value === 'string' && value.trim() ? value : fallback
}

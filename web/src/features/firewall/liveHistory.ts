import { useEffect, useState } from 'react'
import type { FirewallLive } from '../../lib/types'

/** One reading of an interface's traffic. */
export interface Sample { at: number; rx: number | null; tx: number | null }

/** Readings kept per interface: 90 at one every 10 seconds is the last 15 minutes, as on the Monitor. */
export const historyLength = 90

/**
 * The last few minutes of traffic per interface, gathered in the browser from
 * the live readings while the page is open. Nothing is stored on the server.
 */
export function useLiveHistory(v: FirewallLive | undefined): Record<string, Sample[]> {
  const [history, setHistory] = useState<Record<string, Sample[]>>({})
  useEffect(() => {
    if (!v) return
    const at = Date.parse(v.at)
    setHistory((prev) => {
      const next: Record<string, Sample[]> = {}
      for (const i of v.interfaces) {
        const old = prev[i.name] ?? []
        next[i.name] = old.length && old[old.length - 1].at === at
          ? old
          : [...old, { at, rx: i.rxBps, tx: i.txBps }].slice(-historyLength)
      }
      return next
    })
  }, [v])
  return history
}

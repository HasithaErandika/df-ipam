import type { Query } from '@tanstack/react-query'

/**
 * Counts shown beside menu items, on the bell and on tabs: unread
 * notifications, open alerts, devices and IP requests waiting for a decision.
 * They change when anyone acts, here or elsewhere, so they refresh every 30
 * seconds, when the person comes back to the tab, and after every change.
 */
export const countOptions = { refetchInterval: 30_000, refetchOnWindowFocus: true, staleTime: 0 } as const

/** The queries that hold counts, and the dashboard, which is made of them. */
export function isCountQuery(q: Query): boolean {
  const [first, second] = q.queryKey
  return first === '/notifications/unread-count' || first === '/alerts/summary' || second === 'pending-count'
    || (typeof first === 'string' && (first.startsWith('/dashboard') || first === '/notifications'))
}

import type { Query } from '@tanstack/react-query'
import { describe, expect, it } from 'vitest'
import { isCountQuery } from './counts'

const q = (...key: unknown[]) => ({ queryKey: key }) as unknown as Query

describe('counts refresh after any change', () => {
  it('covers the bell, the badges and the dashboard', () => {
    for (const key of [['/notifications/unread-count'], ['/notifications', 'bell'], ['/alerts/summary'], ['/devices', 'pending-count'], ['/ip-requests', 'pending-count'], ['/dashboard']]) {
      expect(isCountQuery(q(...key))).toBe(true)
    }
  })
  it('leaves other lists alone', () => {
    expect(isCountQuery(q('/devices', '?page=2'))).toBe(false)
    expect(isCountQuery(q('/software/servers', ''))).toBe(false)
  })
})
